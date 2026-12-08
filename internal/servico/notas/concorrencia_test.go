package notas_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// Concorrência com duas transações reais (M9a, bloco 3; contrato do M9, 6.3). Uma transação à parte segura a linha
// do vínculo em turma_disciplina no modo de quem está no meio de um lançamento (FOR SHARE) ou de um fechamento ou
// troca de modalidade (FOR UPDATE). O serviço testado roda em outra conexão e precisa ESPERAR a trava (o teste
// confere no próprio PostgreSQL, em pg_stat_activity, que a consulta ficou esperando um bloqueio). Sem a trava no
// serviço, ele termina antes e o teste falha. Nada de time.Sleep para "dar tempo": a espera termina quando o
// banco informa o bloqueio.

// vinculoMat é o id do vínculo de Matemática no 7ºA.
func (f *fixtura) vinculoMat() uuid.UUID {
	f.t.Helper()
	td, err := f.banco.Repos().BuscarTurmaDisciplina(ctx, f.turma, f.mat)
	f.ok(err)
	return td
}

// seguraVinculo abre uma transação e trava a linha do vínculo no modo pedido ("SHARE" ou "UPDATE").
func (f *fixtura) seguraVinculo(modo string) pgx.Tx {
	f.t.Helper()
	tx, err := f.banco.Pool.Begin(ctx)
	f.ok(err)
	f.t.Cleanup(func() { _ = tx.Rollback(ctx) }) // no-op depois de commit ou rollback
	var id uuid.UUID
	f.ok(tx.QueryRow(ctx, `SELECT id FROM turma_disciplina WHERE id = $1 FOR `+modo, f.vinculoMat()).Scan(&id))
	// O processo que segura a linha: só a espera por ELE conta (pg_blocking_pids), e não a de outro pacote de teste que
	// rode em paralelo no mesmo banco.
	f.ok(tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&f.pidQueSegura))
	return tx
}

// esperaTrava roda chamada em outra goroutine e confere que ela fica esperando um bloqueio do banco. Quando o
// bloqueio aparece, executa liberar (commit ou rollback da transação que segura a linha) e devolve o erro da
// chamada. Se a chamada termina sem esperar, a trava não existe: falha.
func (f *fixtura) esperaTrava(nome string, chamada func() error, liberar func()) error {
	f.t.Helper()
	feito := make(chan error, 1)
	go func() { feito <- chamada() }()

	limite := time.After(15 * time.Second)
	tique := time.NewTicker(5 * time.Millisecond)
	defer tique.Stop()
	for {
		select {
		case err := <-feito:
			liberar()
			f.t.Errorf("%s: a operação terminou sem esperar a trava do vínculo (err=%v)", nome, err)
			return err
		case <-limite:
			liberar()
			f.t.Fatalf("%s: o banco nunca informou a espera por um bloqueio", nome)
		case <-tique.C:
			var esperando int
			f.ok(f.banco.Pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
				WHERE datname = current_database() AND wait_event_type = 'Lock' AND pid <> pg_backend_pid()`).Scan(&esperando))
			if esperando == 0 {
				continue
			}
			liberar()
			return <-feito
		}
	}
}

// Lançamento de nota contra fechamento: o fechamento em andamento (FOR UPDATE) faz o lançamento esperar (mata o
// mutante "LancarNotas sem FOR SHARE"), e o lançamento em andamento (FOR SHARE) faz o fechamento esperar e então
// congelar a nota gravada (mata o mutante "FecharPeriodo sem FOR UPDATE").
func TestConcorrenciaLancamentoContraFechamento(t *testing.T) {
	f := novaFixtura(t)
	d, e, g := f.alunos[0], f.alunos[1], f.alunos[2]
	f.modalidade(0, "notas")
	p1 := f.instrumento(0, "P1", "1", "10", "fora")
	_, err := f.lancar(f.laura, 0, nota(p1, d, "7"), nota(p1, e, "8"))
	f.ok(err)

	t.Run("fechamento em andamento: o lançamento espera e depois grava", func(t *testing.T) {
		tx := f.seguraVinculo("UPDATE")
		err := f.esperaTrava("lançamento", func() error {
			_, err := f.lancar(f.laura, 0, nota(p1, g, "6"))
			return err
		}, func() { f.ok(tx.Rollback(ctx)) })
		if err != nil {
			t.Fatalf("o lançamento liberado grava: %v", err)
		}
		if n := f.contar(`SELECT count(*) FROM nota_lancada WHERE aluno_id = $1`, g.ID); n != 1 {
			t.Errorf("nota do Fábio: %d", n)
		}
	})

	t.Run("lançamento em andamento: o fechamento espera e congela a nota gravada", func(t *testing.T) {
		f.ok2(f.lancar(f.laura, 0, limpar(p1, g)))
		tx := f.seguraVinculo("SHARE")
		// O lançamento em andamento grava a nota do Fábio e confirma; o fechamento, que esperava, já a enxerga.
		_, err := tx.Exec(ctx, `INSERT INTO nota_lancada (instrumento_id, aluno_id, valor, lancado_por) VALUES ($1, $2, 6, $3)`,
			p1, g.ID, f.laura.UsuarioID)
		f.ok(err)
		var fech *dominio.Fechamento
		err = f.esperaTrava("fechamento", func() error {
			var err error
			fech, err = f.fechar(0)
			return err
		}, func() { f.ok(tx.Commit(ctx)) })
		if err != nil {
			t.Fatalf("o fechamento liberado conclui: %v", err)
		}
		if l := f.notasFechadas(fech.ID)[g.ID]; sv(l.nota) != "6.00" || sv(l.numerador) != "3" {
			t.Errorf("a nota lançada antes do fechamento entra na nota congelada: %+v", l)
		}
	})
}

// Troca de modalidade contra lançamento de objetivos. Os dois sentidos da corrida do achado I-1:
//   - o lançamento de A em andamento (FOR SHARE) faz a troca esperar, e a troca então vê o lançamento e recusa;
//   - a troca em andamento (FOR UPDATE) faz o PUT /avaliacoes esperar, e ele então vê o período por notas e recusa,
//     sem gravar o A.
func TestConcorrenciaTrocaDeModalidadeContraObjetivos(t *testing.T) {
	f := novaFixtura(t)
	d := f.alunos[0]
	objs, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[0], DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}}})
	f.ok(err)

	t.Run("A em andamento: a troca para notas espera e recusa com MODALIDADE_COM_LANCAMENTO", func(t *testing.T) {
		tx := f.seguraVinculo("SHARE")
		_, err := tx.Exec(ctx, `INSERT INTO avaliacao (objetivo_turma_id, aluno_id, estado, avaliado_por, avaliado_em)
			VALUES ($1, $2, 'A', $3, now())`, objs[0].ID, d.ID, f.laura.UsuarioID)
		f.ok(err)
		err = f.esperaTrava("troca de modalidade", func() error {
			_, err := f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.mat, alteracaoModalidade(f.per[0], "notas"))
			return err
		}, func() { f.ok(tx.Commit(ctx)) })
		quer(t, "troca depois do A", err, dominio.TipoRegraViolada, "MODALIDADE_COM_LANCAMENTO")
		if n := f.contar(`SELECT count(*) FROM modalidade_periodo`); n != 0 {
			t.Errorf("a troca não gravou: %d", n)
		}
	})

	t.Run("troca em andamento: o PUT /avaliacoes espera e recusa com MODALIDADE_INCOMPATIVEL", func(t *testing.T) {
		objs2, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[1], DisciplinaID: f.mat,
			Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Geometria"}}})
		f.ok(err)
		tx := f.seguraVinculo("UPDATE")
		// A troca em andamento já conferiu "sem lançamento" e grava a modalidade por notas.
		_, err = tx.Exec(ctx, `INSERT INTO modalidade_periodo (turma_disciplina_id, periodo_id, modalidade, alterado_por)
			VALUES ($1, $2, 'notas', $3)`, f.vinculoMat(), f.per[1], f.admin.UsuarioID)
		f.ok(err)
		err = f.esperaTrava("PUT /avaliacoes", func() error {
			_, err := f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[1],
				Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs2[0].ID, AlunoID: d.ID, Estado: dominio.EstadoA}}})
			return err
		}, func() { f.ok(tx.Commit(ctx)) })
		quer(t, "A depois da troca", err, dominio.TipoRegraViolada, "MODALIDADE_INCOMPATIVEL")
		if n := f.contar(`SELECT count(*) FROM avaliacao WHERE objetivo_turma_id = $1`, objs2[0].ID); n != 0 {
			t.Errorf("o A não pode ser gravado: %d", n)
		}
	})
}

// Dois lançamentos na mesma célula (achado Importante da T10): o primeiro lançamento em andamento é simulado por
// uma transação à parte que segura o instrumento com FOR SHARE (o que o lançamento tinha antes da correção) e já
// gravou a célula, sem confirmar. O serviço testado precisa esperar o instrumento e, depois, ler o valor que o
// primeiro gravou: a auditoria guarda "8 -> 9" (e não "7 -> 9") e, na célula nova, uma alteração com o id da linha
// real (e não um cadastro com id que não existe). Sem a trava do instrumento no serviço (FOR NO KEY UPDATE), o
// serviço lê a célula antes do commit do primeiro e o teste falha na auditoria.
func (f *fixtura) primeiroLancamentoEmAndamento(instrumento uuid.UUID, sqlGrava string, args ...any) pgx.Tx {
	f.t.Helper()
	tx, err := f.banco.Pool.Begin(ctx)
	f.ok(err)
	f.t.Cleanup(func() { _ = tx.Rollback(ctx) })
	var id uuid.UUID
	f.ok(tx.QueryRow(ctx, `SELECT id FROM instrumento WHERE id = $1 FOR SHARE`, instrumento).Scan(&id))
	_, err = tx.Exec(ctx, sqlGrava, args...)
	f.ok(err)
	return tx
}

// auditoriaDaNota devolve ação, entidade_id, valor anterior e valor novo (em texto) da auditoria da célula.
func (f *fixtura) auditoriaDasNotas() (acoes []string, ids []uuid.UUID, antes, depois []string) {
	f.t.Helper()
	rows, err := f.banco.Pool.Query(ctx, `SELECT acao, entidade_id, coalesce(valor_anterior->>'valor', ''), coalesce(valor_novo->>'valor', '')
		FROM auditoria WHERE entidade = 'nota_lancada' ORDER BY ocorrido_em, id`)
	f.ok(err)
	defer rows.Close()
	for rows.Next() {
		var a, x, y string
		var id uuid.UUID
		f.ok(rows.Scan(&a, &id, &x, &y))
		acoes, ids, antes, depois = append(acoes, a), append(ids, id), append(antes, x), append(depois, y)
	}
	f.ok(rows.Err())
	return
}

func TestConcorrenciaLancamentoNaMesmaCelula(t *testing.T) {
	t.Run("RN-07 (M9a T10) alteração simultânea audita o valor que o outro gravou", func(t *testing.T) {
		f := novaFixtura(t)
		d := f.alunos[0]
		f.modalidade(0, "notas")
		p1 := f.instrumento(0, "P1", "1", "10", "fora")
		f.ok2(f.lancar(f.laura, 0, nota(p1, d, "7")))
		tx := f.primeiroLancamentoEmAndamento(p1, `UPDATE nota_lancada SET valor = 8 WHERE instrumento_id = $1 AND aluno_id = $2`, p1, d.ID)
		err := f.esperaTrava("segundo lançamento", func() error {
			_, err := f.lancar(f.laura, 0, nota(p1, d, "9"))
			return err
		}, func() { f.ok(tx.Commit(ctx)) })
		if err != nil {
			t.Fatalf("o segundo lançamento grava: %v", err)
		}
		var final string
		f.ok(f.banco.Pool.QueryRow(ctx, `SELECT valor::text FROM nota_lancada WHERE instrumento_id = $1 AND aluno_id = $2`, p1, d.ID).Scan(&final))
		if final != "9.00" && final != "9" {
			t.Errorf("a célula final é 9: %s", final)
		}
		acoes, _, antes, depois := f.auditoriaDasNotas()
		// A primeira linha é o cadastro do 7 (o 7 -> 8 do primeiro lançamento simulado não passa pelo serviço).
		n := len(acoes)
		if n != 2 || acoes[1] != "alteracao" || !dec(antes[1]).Equal(dec("8")) || !dec(depois[1]).Equal(dec("9")) {
			t.Errorf("a auditoria do segundo lançamento é 8 -> 9: acoes=%v antes=%v depois=%v", acoes, antes, depois)
		}
	})

	t.Run("RN-07 (M9a T10) célula nova simultânea vira alteração com o id da linha real", func(t *testing.T) {
		f := novaFixtura(t)
		d := f.alunos[0]
		f.modalidade(0, "notas")
		p1 := f.instrumento(0, "P1", "1", "10", "fora")
		real := uuid.New()
		tx := f.primeiroLancamentoEmAndamento(p1, `INSERT INTO nota_lancada (id, instrumento_id, aluno_id, valor, lancado_por) VALUES ($1, $2, $3, 8, $4)`,
			real, p1, d.ID, f.laura.UsuarioID)
		err := f.esperaTrava("segundo lançamento", func() error {
			_, err := f.lancar(f.laura, 0, nota(p1, d, "9"))
			return err
		}, func() { f.ok(tx.Commit(ctx)) })
		if err != nil {
			t.Fatalf("o segundo lançamento grava: %v", err)
		}
		acoes, ids, antes, depois := f.auditoriaDasNotas()
		if len(acoes) != 1 || acoes[0] != "alteracao" || ids[0] != real || !dec(antes[0]).Equal(dec("8")) || !dec(depois[0]).Equal(dec("9")) {
			t.Errorf("alteração 8 -> 9 com o id da linha real %s: acoes=%v ids=%v antes=%v depois=%v", real, acoes, ids, antes, depois)
		}
		if n := f.contar(`SELECT count(*) FROM nota_lancada WHERE instrumento_id = $1`, p1); n != 1 {
			t.Errorf("uma linha só: %d", n)
		}
	})
}

// O mesmo defeito no PUT /avaliacoes (dívida M3): o primeiro lote em andamento é uma transação à parte que segura o
// objetivo com FOR SHARE (o que o lote tinha antes da correção: nada) e já gravou a célula. O segundo lote precisa
// esperar o objetivo (FOR NO KEY UPDATE) e auditar o estado que o primeiro gravou.
func TestConcorrenciaAvaliacaoNaMesmaCelula(t *testing.T) {
	casos := []struct {
		nome       string
		semeia     dominio.EstadoAvaliacao // estado já gravado antes (vazio: célula nova)
		primeiro   string
		segundo    dominio.EstadoAvaliacao
		anteriorEm string
	}{
		{"RN-07 (M9a T10) avaliação: alteração simultânea audita o estado que o outro gravou", dominio.EstadoNA, "A", dominio.EstadoNAV, "A"},
		{"RN-07 (M9a T10) avaliação: célula nova simultânea audita o estado que o outro gravou", "", "A", dominio.EstadoNA, "A"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			f := novaFixtura(t)
			d := f.alunos[0]
			objs, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[0], DisciplinaID: f.mat,
				Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}}})
			f.ok(err)
			obj := objs[0].ID
			grava := func(e dominio.EstadoAvaliacao) error {
				_, err := f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[0],
					Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: obj, AlunoID: d.ID, Estado: e}}})
				return err
			}
			if c.semeia != "" {
				f.ok(grava(c.semeia))
			}
			tx, err := f.banco.Pool.Begin(ctx)
			f.ok(err)
			t.Cleanup(func() { _ = tx.Rollback(ctx) })
			var id uuid.UUID
			f.ok(tx.QueryRow(ctx, `SELECT id FROM objetivo_turma WHERE id = $1 FOR SHARE`, obj).Scan(&id))
			if c.semeia != "" {
				_, err = tx.Exec(ctx, `UPDATE avaliacao SET estado = $3 WHERE objetivo_turma_id = $1 AND aluno_id = $2`, obj, d.ID, c.primeiro)
			} else {
				_, err = tx.Exec(ctx, `INSERT INTO avaliacao (objetivo_turma_id, aluno_id, estado, avaliado_por, avaliado_em) VALUES ($1, $2, $3, $4, now())`,
					obj, d.ID, c.primeiro, f.laura.UsuarioID)
			}
			f.ok(err)
			err = f.esperaTrava("segundo lote", func() error { return grava(c.segundo) }, func() { f.ok(tx.Commit(ctx)) })
			if err != nil {
				t.Fatalf("o segundo lote grava: %v", err)
			}
			var final, anterior, novo string
			f.ok(f.banco.Pool.QueryRow(ctx, `SELECT estado FROM avaliacao WHERE objetivo_turma_id = $1 AND aluno_id = $2`, obj, d.ID).Scan(&final))
			f.ok(f.banco.Pool.QueryRow(ctx, `SELECT valor_anterior->>'estado', valor_novo->>'estado' FROM auditoria
				WHERE entidade = 'avaliacao' ORDER BY ocorrido_em DESC, id LIMIT 1`).Scan(&anterior, &novo))
			if final != string(c.segundo) || anterior != c.anteriorEm || novo != string(c.segundo) {
				t.Errorf("final=%s, auditoria %s -> %s; quer %s, %s -> %s", final, anterior, novo, c.segundo, c.anteriorEm, c.segundo)
			}
		})
	}
}

// ok2 confere só o erro de uma chamada que devolve resultado.
func (f *fixtura) ok2(_ any, err error) {
	f.t.Helper()
	f.ok(err)
}
