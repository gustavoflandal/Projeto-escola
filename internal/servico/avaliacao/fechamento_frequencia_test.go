package avaliacao_test

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/avaliacao"
)

// linhaCongelada é uma linha de frequencia_fechada, para comparar com valores feitos à mão.
type linhaCongelada struct {
	aluno  uuid.UUID
	escopo dominio.EscopoFrequencia
	aulas  int
	inj    int
	just   int
}

func ordenarCongeladas(l []linhaCongelada) {
	sort.Slice(l, func(i, j int) bool {
		if l[i].aluno != l[j].aluno {
			return l[i].aluno.String() < l[j].aluno.String()
		}
		return l[i].escopo < l[j].escopo
	})
}

func (f *fixtura) td(turma, disciplina uuid.UUID) uuid.UUID {
	f.t.Helper()
	id, err := f.banco.Repos().BuscarTurmaDisciplina(ctx, turma, disciplina)
	f.ok(err)
	return id
}

// diaLetivo cria um dia letivo da turma no período (data de 2026) e devolve o seu id.
func (f *fixtura) diaLetivo(turma, periodo uuid.UUID, mes time.Month, dia int, letivo bool) uuid.UUID {
	f.t.Helper()
	data := time.Date(2026, mes, dia, 0, 0, 0, 0, time.UTC)
	var id uuid.UUID
	var err error
	if letivo {
		err = f.banco.Pool.QueryRow(ctx, `INSERT INTO dia_letivo (turma_id, data, periodo_id) VALUES ($1, $2, $3) RETURNING id`,
			turma, data, periodo).Scan(&id)
	} else {
		err = f.banco.Pool.QueryRow(ctx, `INSERT INTO dia_letivo (turma_id, data, periodo_id, letivo, motivo_nao_letivo)
			VALUES ($1, $2, $3, false, 'feriado') RETURNING id`, turma, data, periodo).Scan(&id)
	}
	f.ok(err)
	return id
}

// aula cria uma aula do dia letivo (td uuid.Nil = aula da turma, sem disciplina) e marca o estado de cada aluno.
func (f *fixtura) aula(diaID uuid.UUID, ordem int, td uuid.UUID, marcas map[uuid.UUID]string) uuid.UUID {
	f.t.Helper()
	var id uuid.UUID
	if td == uuid.Nil {
		f.ok(f.banco.Pool.QueryRow(ctx, `INSERT INTO aula (dia_letivo_id, ordem) VALUES ($1, $2) RETURNING id`, diaID, ordem).Scan(&id))
	} else {
		f.ok(f.banco.Pool.QueryRow(ctx, `INSERT INTO aula (dia_letivo_id, ordem, turma_disciplina_id) VALUES ($1, $2, $3) RETURNING id`,
			diaID, ordem, td).Scan(&id))
	}
	for aluno, estado := range marcas {
		f.marcar(id, aluno, estado)
	}
	return id
}

func (f *fixtura) marcar(aulaID, alunoID uuid.UUID, estado string) {
	f.t.Helper()
	var just *string
	if estado == "FJ" {
		j := "atestado"
		just = &j
	}
	_, err := f.banco.Pool.Exec(ctx, `
		INSERT INTO chamada (aula_id, aluno_id, estado, justificativa, lancado_por) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (aula_id, aluno_id) DO UPDATE SET estado = EXCLUDED.estado, justificativa = EXCLUDED.justificativa`,
		aulaID, alunoID, estado, just, f.laura.UsuarioID)
	f.ok(err)
}

func (f *fixtura) congeladas(fechamentoID uuid.UUID) []linhaCongelada {
	f.t.Helper()
	rows, err := f.banco.Pool.Query(ctx, `
		SELECT aluno_id, escopo, aulas_dadas, faltas_injustificadas, faltas_justificadas
		FROM frequencia_fechada WHERE fechamento_id = $1`, fechamentoID)
	f.ok(err)
	defer rows.Close()
	var out []linhaCongelada
	for rows.Next() {
		var l linhaCongelada
		var e string
		f.ok(rows.Scan(&l.aluno, &e, &l.aulas, &l.inj, &l.just))
		l.escopo = dominio.EscopoFrequencia(e)
		out = append(out, l)
	}
	f.ok(rows.Err())
	ordenarCongeladas(out)
	return out
}

func conferirCongeladas(t *testing.T, nome string, got, want []linhaCongelada) {
	t.Helper()
	ordenarCongeladas(want)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s:\n got  %+v\n want %+v", nome, got, want)
	}
}

func (f *fixtura) contar(sql string, args ...any) int {
	f.t.Helper()
	var n int
	f.ok(f.banco.Pool.QueryRow(ctx, sql, args...).Scan(&n))
	return n
}

// semearChamada7 cria, no 7ºA (por disciplina), o período 1 com uma aula de cada tipo:
//
//	dia 1: MAT, LP e uma aula da turma; dia 2: MAT; dia 3 NÃO letivo: MAT (não conta).
//
// Davi: F na MAT do dia 1, P na LP, FJ na aula da turma, P na MAT do dia 2, F no dia não letivo.
// Elisa: presente em tudo.
func (f *fixtura) semearChamada7() (tdMat, tdLP uuid.UUID) {
	f.t.Helper()
	tdMat, tdLP = f.td(f.turma7, f.mat), f.td(f.turma7, f.lp)
	davi, elisa := f.alunos7[0].ID, f.alunos7[1].ID
	d1 := f.diaLetivo(f.turma7, f.per1, time.February, 10, true)
	f.aula(d1, 1, tdMat, map[uuid.UUID]string{davi: "F", elisa: "P"})
	f.aula(d1, 2, tdLP, map[uuid.UUID]string{davi: "P", elisa: "P"})
	f.aula(d1, 3, uuid.Nil, map[uuid.UUID]string{davi: "FJ", elisa: "P"})
	d2 := f.diaLetivo(f.turma7, f.per1, time.February, 11, true)
	f.aula(d2, 1, tdMat, map[uuid.UUID]string{davi: "P", elisa: "P"})
	d3 := f.diaLetivo(f.turma7, f.per1, time.February, 12, false)
	f.aula(d3, 1, tdMat, map[uuid.UUID]string{davi: "F", elisa: "P"})
	return tdMat, tdLP
}

// TestFechamentoGravaFrequenciaNaTransacao (T5, I-1 da revisão do bloco 1): fechar pelo serviço grava em
// frequencia_fechada as contagens do vínculo e do período certos, iguais a valores feitos à mão e a
// ContagensParaFechamento. O teste falha se os argumentos (tdID, periodoID) forem trocados, se a gravação
// for removida ou se um fechamento levar as contagens do outro.
func TestFechamentoGravaFrequenciaNaTransacao(t *testing.T) {
	f := novaFixtura(t)
	tdMat, tdLP := f.semearChamada7()
	davi, elisa := f.alunos7[0].ID, f.alunos7[1].ID

	// O aluno desativado que também congela (CT-M8b-11) é coberto em TestAlunoInativoCongelado (apuracao).
	fechMat, err := f.svc.FecharPeriodo(ctx, f.laura, f.turma7, f.mat, f.per1)
	f.ok(err)
	fechLP, err := f.svc.FecharPeriodo(ctx, f.otavio, f.turma7, f.lp, f.per1)
	f.ok(err)

	t.Run("CT-M8b-03 valores à mão: MAT", func(t *testing.T) {
		conferirCongeladas(t, "MAT", f.congeladas(fechMat.ID), []linhaCongelada{
			{davi, dominio.EscopoDisciplina, 2, 1, 0}, // o F do dia não letivo não conta
			{davi, dominio.EscopoTurma, 1, 0, 1},
			{elisa, dominio.EscopoDisciplina, 2, 0, 0},
			{elisa, dominio.EscopoTurma, 1, 0, 0},
		})
	})
	t.Run("CT-M8b-03 valores à mão: LP", func(t *testing.T) {
		conferirCongeladas(t, "LP", f.congeladas(fechLP.ID), []linhaCongelada{
			{davi, dominio.EscopoDisciplina, 1, 0, 0},
			{davi, dominio.EscopoTurma, 1, 0, 1},
			{elisa, dominio.EscopoDisciplina, 1, 0, 0},
			{elisa, dominio.EscopoTurma, 1, 0, 0},
		})
	})
	t.Run("CT-M8b-03 igual a ContagensParaFechamento", func(t *testing.T) {
		for _, c := range []struct {
			nome string
			fech uuid.UUID
			td   uuid.UUID
		}{{"MAT", fechMat.ID, tdMat}, {"LP", fechLP.ID, tdLP}} {
			hoje, err := f.banco.Repos().ContagensParaFechamento(ctx, c.td, f.per1)
			f.ok(err)
			var quer []linhaCongelada
			for _, h := range hoje {
				quer = append(quer, linhaCongelada{h.AlunoID, h.Escopo, h.Aulas, h.FaltasInjustificadas, h.FaltasJustificadas})
			}
			if len(quer) == 0 {
				t.Fatalf("%s: ContagensParaFechamento vazio, o cenário não tem chamada", c.nome)
			}
			conferirCongeladas(t, c.nome, f.congeladas(c.fech), quer)
		}
	})
	t.Run("CT-M8b-03 o fechamento do outro período não leva a chamada deste", func(t *testing.T) {
		// Período 2 sem chamada: fechar MAT nele não grava linha nenhuma.
		fech2, err := f.svc.FecharPeriodo(ctx, f.laura, f.turma7, f.mat, f.per2)
		f.ok(err)
		if got := f.congeladas(fech2.ID); len(got) != 0 {
			t.Errorf("período 2 sem chamada, e o fechamento gravou %+v", got)
		}
	})
}

// TestFechamentoComFalhaNaFrequenciaDesfazTudo (regra 9): se a gravação das contagens falha, o fechamento, as
// notas, as contagens e a auditoria voltam atrás.
func TestFechamentoComFalhaNaFrequenciaDesfazTudo(t *testing.T) {
	f := novaFixtura(t)
	tdMat, _ := f.semearChamada7()
	objs := f.criarObjetivos(f.laura, f.turma7, f.mat, f.per1, "Obj 1")
	_, err := f.svc.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma7, DisciplinaID: f.mat, PeriodoID: f.per1,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos7[0].ID, Estado: dominio.EstadoA},
			{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos7[1].ID, Estado: dominio.EstadoA},
		}})
	f.ok(err)
	antesAuditoria := f.auditorias("fechamento")

	svc := avaliacao.Novo(armazemContagemInvalida{aplicacao.ArmazemAvaliacao{Banco: f.banco}})
	_, err = svc.FecharPeriodo(ctx, f.laura, f.turma7, f.mat, f.per1)
	if err == nil {
		t.Fatal("a gravação inválida das contagens deveria falhar o fechamento")
	}
	for nome, n := range map[string]int{
		"fechamento":         f.contar(`SELECT count(*) FROM fechamento WHERE turma_disciplina_id = $1`, tdMat),
		"nota_fechada":       f.contar(`SELECT count(*) FROM nota_fechada`),
		"frequencia_fechada": f.contar(`SELECT count(*) FROM frequencia_fechada`),
	} {
		if n != 0 {
			t.Errorf("CT-M8b-03 %s: %d linha(s) sobraram depois da falha", nome, n)
		}
	}
	if depois := f.auditorias("fechamento"); depois != antesAuditoria {
		t.Errorf("auditoria do fechamento: %d, esperava %d", depois, antesAuditoria)
	}
	// O mesmo fechamento, sem a falha, funciona: a falha não deixou o período preso.
	if _, err := f.svc.FecharPeriodo(ctx, f.laura, f.turma7, f.mat, f.per1); err != nil {
		t.Errorf("fechar de novo, sem falha: %v", err)
	}
}

// armazemContagemInvalida devolve, no lugar da contagem real, uma linha que viola o CHECK (aulas > 0): a
// gravação de frequencia_fechada falha dentro da transação do fechamento.
type armazemContagemInvalida struct{ aplicacao.ArmazemAvaliacao }

type dadosContagemInvalida struct{ avaliacao.Dados }

func (d dadosContagemInvalida) ContagensParaFechamento(ctx context.Context, td, periodo uuid.UUID) ([]dominio.FrequenciaFechada, error) {
	reais, err := d.Dados.ContagensParaFechamento(ctx, td, periodo)
	if err != nil {
		return nil, err
	}
	if len(reais) == 0 {
		return nil, errors.New("o cenário deveria ter chamada")
	}
	reais[len(reais)-1].Aulas = 0
	return reais, nil
}

func (a armazemContagemInvalida) Dados() avaliacao.Dados {
	return dadosContagemInvalida{a.ArmazemAvaliacao.Dados()}
}

func (a armazemContagemInvalida) EmTransacao(ctx context.Context, fn func(avaliacao.Dados) error) error {
	return a.ArmazemAvaliacao.EmTransacao(ctx, func(d avaliacao.Dados) error { return fn(dadosContagemInvalida{d}) })
}

// CT-M8b-03 / 03b / 11 no banco: corrigir a chamada depois do fechamento não muda o congelado; reabrir e
// fechar de novo congela os valores daquele momento, e as linhas do fechamento reaberto continuam.
// O aluno desativado depois do fechamento tem linha congelada.
func TestFrequenciaCongeladaFicaAposCorrecaoEReabertura(t *testing.T) {
	f := novaFixtura(t)
	tdMat, _ := f.semearChamada7()
	davi, elisa := f.alunos7[0].ID, f.alunos7[1].ID

	fech, err := f.svc.FecharPeriodo(ctx, f.laura, f.turma7, f.mat, f.per1)
	f.ok(err)
	antes := f.congeladas(fech.ID)

	// Correção depois do fechamento: a falta do Davi vira presença e uma aula nova entra na data do período.
	var aulaF uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT c.aula_id FROM chamada c JOIN aula a ON a.id = c.aula_id
		JOIN dia_letivo dl ON dl.id = a.dia_letivo_id WHERE c.aluno_id = $1 AND c.estado = 'F' AND dl.letivo AND a.turma_disciplina_id = $2`,
		davi, tdMat).Scan(&aulaF))
	f.marcar(aulaF, davi, "P")
	d := f.diaLetivo(f.turma7, f.per1, time.February, 13, true)
	f.aula(d, 1, tdMat, map[uuid.UUID]string{davi: "P", elisa: "P"})

	t.Run("CT-M8b-03 a correção não muda o congelado", func(t *testing.T) {
		conferirCongeladas(t, "depois da correção", f.congeladas(fech.ID), antes)
		ao, err := f.banco.Repos().ContagensParaFechamento(ctx, tdMat, f.per1)
		f.ok(err)
		for _, l := range ao {
			if l.AlunoID == davi && l.Escopo == dominio.EscopoDisciplina && (l.Aulas != 3 || l.FaltasInjustificadas != 0) {
				t.Errorf("ao vivo: %+v, esperava 3 aulas e 0 falta", l)
			}
		}
	})

	t.Run("CT-M8b-03b reabrir mantém as linhas e fechar de novo congela o novo valor", func(t *testing.T) {
		f.ok(f.svc.ReabrirPeriodo(ctx, f.coord, fech.ID))
		conferirCongeladas(t, "fechamento reaberto", f.congeladas(fech.ID), antes)
		novo, err := f.svc.FecharPeriodo(ctx, f.laura, f.turma7, f.mat, f.per1)
		f.ok(err)
		conferirCongeladas(t, "novo fechamento", f.congeladas(novo.ID), []linhaCongelada{
			{davi, dominio.EscopoDisciplina, 3, 0, 0},
			{davi, dominio.EscopoTurma, 1, 0, 1},
			{elisa, dominio.EscopoDisciplina, 3, 0, 0},
			{elisa, dominio.EscopoTurma, 1, 0, 0},
		})
		if n := f.contar(`SELECT count(*) FROM frequencia_fechada WHERE fechamento_id = $1`, fech.ID); n != len(antes) {
			t.Errorf("o fechamento reaberto ficou com %d linhas, esperava %d", n, len(antes))
		}
	})

	t.Run("CT-M8b-11 aluno desativado depois do fechamento tem linha congelada", func(t *testing.T) {
		_, err := f.banco.Pool.Exec(ctx, `UPDATE aluno SET ativo = false, data_saida = '2026-03-01' WHERE id = $1`, davi)
		f.ok(err)
		var novo uuid.UUID
		f.ok(f.banco.Pool.QueryRow(ctx, `SELECT id FROM fechamento WHERE turma_disciplina_id = $1 AND situacao = 'fechado'`, tdMat).Scan(&novo))
		if n := f.contar(`SELECT count(*) FROM frequencia_fechada WHERE fechamento_id = $1 AND aluno_id = $2`, novo, davi); n != 2 {
			t.Errorf("aluno desativado com %d linhas congeladas, esperava 2 (disciplina e turma)", n)
		}
	})
}
