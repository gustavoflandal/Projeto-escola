package testebanco_test

import (
	"context"
	"encoding/json"
	"sort"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/testebanco"
)

// semeado18 migra até a 000017, semeia o cenário (fechamentos incluídos) e sobe para a 000018: o preenchimento
// da migração é o que os testes abaixo conferem.
func semeado18(t *testing.T) (*repositorio.Banco, cenario18) {
	t.Helper()
	banco, url := testebanco.NovoComURL(t)
	if err := repositorio.MigrarPara(url, 17); err != nil {
		t.Fatalf("descer à 000017: %v", err)
	}
	c := semear18(t, banco)
	if err := repositorio.MigrarPara(url, 18); err != nil {
		t.Fatalf("subir à 000018: %v", err)
	}
	return banco, c
}

// linhaFreq é uma linha de frequencia_fechada, comparável.
type linhaFreq struct {
	aluno  uuid.UUID
	escopo dominio.EscopoFrequencia
	aulas  int
	inj    int
	just   int
}

func lerFrequenciaFechada(t *testing.T, banco *repositorio.Banco, fechamentoID string) []linhaFreq {
	t.Helper()
	rows, err := banco.Pool.Query(context.Background(), `
		SELECT aluno_id, escopo, aulas_dadas, faltas_injustificadas, faltas_justificadas
		FROM frequencia_fechada WHERE fechamento_id = $1`, fechamentoID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []linhaFreq
	for rows.Next() {
		var l linhaFreq
		var e string
		if err := rows.Scan(&l.aluno, &e, &l.aulas, &l.inj, &l.just); err != nil {
			t.Fatal(err)
		}
		l.escopo = dominio.EscopoFrequencia(e)
		out = append(out, l)
	}
	ordenarLinhas(out)
	return out
}

func ordenarLinhas(l []linhaFreq) {
	sort.Slice(l, func(i, j int) bool {
		if l[i].aluno != l[j].aluno {
			return l[i].aluno.String() < l[j].aluno.String()
		}
		return l[i].escopo < l[j].escopo
	})
}

func deContagens(cs []dominio.FrequenciaFechada) []linhaFreq {
	var out []linhaFreq
	for _, c := range cs {
		out = append(out, linhaFreq{c.AlunoID, c.Escopo, c.Aulas, c.FaltasInjustificadas, c.FaltasJustificadas})
	}
	ordenarLinhas(out)
	return out
}

func igualLinhas(a, b []linhaFreq) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// CT-M8b-10 TestMigracao18PreencheIgualAoFechamento: os fechamentos criados antes da 000018 (turma com
// aulas de disciplina e da turma, um aluno inativo, um dia não letivo e um fechamento reaberto) ganham
// as linhas que ContagensParaFechamento devolve hoje; o reaberto fica sem linha.
func TestMigracao18PreencheIgualAoFechamento(t *testing.T) {
	banco, c := semeado18(t)
	ctx := context.Background()
	ativo, inativo := uuid.MustParse(c.alunoAtivo), uuid.MustParse(c.alunoInativo)

	casos := []struct {
		nome       string
		fechamento string
		td         string
		periodo    string
		quer       []linhaFreq
	}{
		{"CT-M8b-10 MAT do período 1", c.fechMat1, c.tdMat, c.periodo1, []linhaFreq{
			{ativo, dominio.EscopoDisciplina, 2, 1, 0}, // o F do dia não letivo não conta
			{ativo, dominio.EscopoTurma, 2, 0, 1},
			{inativo, dominio.EscopoDisciplina, 2, 0, 0},
			{inativo, dominio.EscopoTurma, 2, 0, 0},
		}},
		{"CT-M8b-10 LP do período 1", c.fechLP1, c.tdLP, c.periodo1, []linhaFreq{
			{ativo, dominio.EscopoDisciplina, 1, 0, 0},
			{ativo, dominio.EscopoTurma, 2, 0, 1},
			{inativo, dominio.EscopoDisciplina, 1, 1, 0},
			{inativo, dominio.EscopoTurma, 2, 0, 0},
		}},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			ordenarLinhas(k.quer)
			gravado := lerFrequenciaFechada(t, banco, k.fechamento)
			if !igualLinhas(gravado, k.quer) {
				t.Errorf("preenchido pela migração:\n got  %+v\n want %+v", gravado, k.quer)
			}
			hoje, err := banco.Repos().ContagensParaFechamento(ctx, uuid.MustParse(k.td), uuid.MustParse(k.periodo))
			if err != nil {
				t.Fatal(err)
			}
			if !igualLinhas(deContagens(hoje), gravado) {
				t.Errorf("ContagensParaFechamento difere da migração:\n got  %+v\n want %+v", deContagens(hoje), gravado)
			}
			// Revisão do bloco 1 (M-7): a terceira fonte, ChamadaDaTurma, dá a mesma contagem. Disciplina e turma
			// do fechamento são a soma dos grupos dela (aluno × período × dono da aula).
			grupos, err := banco.Repos().ChamadaDaTurma(ctx, uuid.MustParse(c.turmaID))
			if err != nil {
				t.Fatal(err)
			}
			var daChamada []linhaFreq
			for _, g := range grupos {
				if g.PeriodoID.String() != k.periodo {
					continue
				}
				switch {
				case g.TurmaDisciplinaID == nil:
					daChamada = append(daChamada, linhaFreq{g.AlunoID, dominio.EscopoTurma, g.Aulas, g.Injustificadas, g.Justificadas})
				case g.TurmaDisciplinaID.String() == k.td:
					daChamada = append(daChamada, linhaFreq{g.AlunoID, dominio.EscopoDisciplina, g.Aulas, g.Injustificadas, g.Justificadas})
				}
			}
			ordenarLinhas(daChamada)
			if !igualLinhas(daChamada, gravado) {
				t.Errorf("ChamadaDaTurma difere do congelado:\n got  %+v\n want %+v", daChamada, gravado)
			}
		})
	}
	t.Run("CT-M8b-10 o reaberto fica sem linha", func(t *testing.T) {
		if n := contar(t, banco, `SELECT count(*) FROM frequencia_fechada WHERE fechamento_id = $1`, c.fechMat2); n != 0 {
			t.Errorf("fechamento reaberto com %d linhas", n)
		}
	})
}

// CT-M8b-02i (repositório) TestChamadaDaTurma: as contagens ao vivo por aluno × período × dono da aula,
// com alunos inativos e sem os dias não letivos.
func TestChamadaDaTurma(t *testing.T) {
	banco, c := semeado18(t)
	ativo, inativo := uuid.MustParse(c.alunoAtivo), uuid.MustParse(c.alunoInativo)
	mat, lp := uuid.MustParse(c.tdMat), uuid.MustParse(c.tdLP)
	p1, p2 := uuid.MustParse(c.periodo1), uuid.MustParse(c.periodo2)

	got, err := banco.Repos().ChamadaDaTurma(context.Background(), uuid.MustParse(c.turmaID))
	if err != nil {
		t.Fatal(err)
	}
	type chave struct {
		aluno, periodo uuid.UUID
		td             uuid.UUID // Nil = aula da turma
	}
	obtido := map[chave][3]int{}
	for _, l := range got {
		var td uuid.UUID
		if l.TurmaDisciplinaID != nil {
			td = *l.TurmaDisciplinaID
		}
		obtido[chave{l.AlunoID, l.PeriodoID, td}] = [3]int{l.Aulas, l.Injustificadas, l.Justificadas}
	}
	quer := map[chave][3]int{
		{ativo, p1, mat}:        {2, 1, 0},
		{ativo, p1, lp}:         {1, 0, 0},
		{ativo, p1, uuid.Nil}:   {2, 0, 1},
		{ativo, p2, mat}:        {1, 1, 0},
		{inativo, p1, mat}:      {2, 0, 0},
		{inativo, p1, lp}:       {1, 1, 0},
		{inativo, p1, uuid.Nil}: {2, 0, 0},
	}
	if len(got) != len(quer) {
		t.Errorf("%d grupos, esperados %d: %+v", len(got), len(quer), got)
	}
	for k, v := range quer {
		if obtido[k] != v {
			t.Errorf("grupo %+v: obteve %v, esperado %v", k, obtido[k], v)
		}
	}
}

// TestFrequenciasFechadasDaTurma: só os fechamentos em vigor, com o vínculo, o período e o momento.
func TestFrequenciasFechadasDaTurma(t *testing.T) {
	banco, c := semeado18(t)
	ctx := context.Background()
	turma := uuid.MustParse(c.turmaID)

	// Uma linha num fechamento reaberto (a leitura ignora) e outra turma sem fechamento algum.
	if _, err := banco.Pool.Exec(ctx, `INSERT INTO frequencia_fechada VALUES ($1, $2, 'disciplina', 5, 1, 0)`,
		c.fechMat2, c.alunoAtivo); err != nil {
		t.Fatal(err)
	}
	got, err := banco.Repos().FrequenciasFechadasDaTurma(ctx, turma)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 8 {
		t.Fatalf("%d linhas, esperadas 8 (4 por fechamento em vigor): %+v", len(got), got)
	}
	porFechamento := map[uuid.UUID]int{}
	for _, l := range got {
		porFechamento[l.FechamentoID]++
		switch l.FechamentoID.String() {
		case c.fechMat1:
			if l.TurmaDisciplinaID.String() != c.tdMat || l.PeriodoID.String() != c.periodo1 {
				t.Errorf("fechamento de MAT com vínculo ou período errado: %+v", l)
			}
		case c.fechLP1:
			if l.TurmaDisciplinaID.String() != c.tdLP || l.PeriodoID.String() != c.periodo1 {
				t.Errorf("fechamento de LP com vínculo ou período errado: %+v", l)
			}
		default:
			t.Errorf("linha de um fechamento que não está em vigor: %+v", l)
		}
		if l.FechadoEm.IsZero() {
			t.Errorf("fechado_em ausente: %+v", l)
		}
	}
	if porFechamento[uuid.MustParse(c.fechMat1)] != 4 || porFechamento[uuid.MustParse(c.fechLP1)] != 4 {
		t.Errorf("linhas por fechamento: %v", porFechamento)
	}

	// Outra turma não vê nada.
	vazio, err := banco.Repos().FrequenciasFechadasDaTurma(ctx, uuid.New())
	if err != nil || len(vazio) != 0 {
		t.Errorf("turma sem fechamento: %v, %v", vazio, err)
	}
}

// TestCriarFechamentoGravaFrequencias: CriarFechamento grava as contagens com o fechamento, e a falha
// delas desfaz o fechamento inteiro (regra 9).
func TestCriarFechamentoGravaFrequencias(t *testing.T) {
	banco, c := semeado18(t)
	ctx := context.Background()
	td, periodo2 := uuid.MustParse(c.tdLP), uuid.MustParse(c.periodo2)
	var autor uuid.UUID
	if err := banco.Pool.QueryRow(ctx, `SELECT id FROM usuario LIMIT 1`).Scan(&autor); err != nil {
		t.Fatal(err)
	}
	ativo := uuid.MustParse(c.alunoAtivo)
	instantaneo := json.RawMessage(`{}`)

	t.Run("grava as contagens e a leitura as devolve", func(t *testing.T) {
		quer := []dominio.FrequenciaFechada{
			{AlunoID: ativo, Escopo: dominio.EscopoDisciplina, Aulas: 4, FaltasInjustificadas: 1, FaltasJustificadas: 1},
			{AlunoID: ativo, Escopo: dominio.EscopoTurma, Aulas: 3},
		}
		var fechID uuid.UUID
		err := banco.EmTransacao(ctx, func(r *repositorio.Repos) error {
			f, err := r.CriarFechamento(ctx, td, periodo2, autor, 1, instantaneo, nil, quer)
			if f != nil {
				fechID = f.ID
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		gravado := lerFrequenciaFechada(t, banco, fechID.String())
		want := deContagens(quer)
		if !igualLinhas(gravado, want) {
			t.Errorf("gravado %+v, esperado %+v", gravado, want)
		}
		lidas, err := banco.Repos().FrequenciasFechadasDaTurma(ctx, uuid.MustParse(c.turmaID))
		if err != nil {
			t.Fatal(err)
		}
		achou := 0
		for _, l := range lidas {
			if l.FechamentoID == fechID {
				achou++
			}
		}
		if achou != 2 {
			t.Errorf("a leitura devolveu %d linhas do novo fechamento, esperadas 2", achou)
		}
	})

	t.Run("sem contagens, o fechamento grava só a nota", func(t *testing.T) {
		antes := contar(t, banco, `SELECT count(*) FROM frequencia_fechada`)
		err := banco.EmTransacao(ctx, func(r *repositorio.Repos) error {
			// MAT do período 2 estava reaberto: pode fechar de novo.
			_, err := r.CriarFechamento(ctx, uuid.MustParse(c.tdMat), periodo2, autor, 1, instantaneo, nil, nil)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if depois := contar(t, banco, `SELECT count(*) FROM frequencia_fechada`); depois != antes {
			t.Errorf("linhas de frequência: %d antes, %d depois", antes, depois)
		}
	})

	t.Run("falha nas contagens desfaz o fechamento", func(t *testing.T) {
		antes := contar(t, banco, `SELECT count(*) FROM fechamento`)
		invalida := []dominio.FrequenciaFechada{{AlunoID: ativo, Escopo: dominio.EscopoDisciplina, Aulas: 2, FaltasInjustificadas: 3}}
		// Disciplina nova, para o índice de fechamento em vigor não mascarar a falha.
		var tdNovo uuid.UUID
		if err := banco.Pool.QueryRow(ctx, `INSERT INTO turma_disciplina (turma_id, disciplina_id)
			SELECT $1, id FROM disciplina WHERE nome NOT LIKE '%M8b' LIMIT 1 RETURNING id`, c.turmaID).Scan(&tdNovo); err != nil {
			t.Fatal(err)
		}
		err := banco.EmTransacao(ctx, func(r *repositorio.Repos) error {
			_, err := r.CriarFechamento(ctx, tdNovo, uuid.MustParse(c.periodo1), autor, 1, instantaneo, nil, invalida)
			return err
		})
		if err == nil {
			t.Fatal("faltas acima das aulas deveriam falhar")
		}
		if depois := contar(t, banco, `SELECT count(*) FROM fechamento`); depois != antes {
			t.Errorf("fechamentos: %d antes, %d depois da falha; deveria ter desfeito", antes, depois)
		}
	})
}
