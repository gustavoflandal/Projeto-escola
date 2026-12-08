package testebanco_test

import (
	"context"
	"strings"
	"testing"

	"alcance/internal/repositorio"
	"alcance/internal/testebanco"
)

// cenario18 é um estado da 000017 com chamada e fechamentos: uma turma, duas disciplinas, dois alunos
// (um deles desativado), dois períodos, aulas das disciplinas e aulas da turma (sem disciplina).
type cenario18 struct {
	turmaID, periodo1, periodo2 string
	tdMat, tdLP                 string
	alunoAtivo, alunoInativo    string
	fechMat1, fechLP1, fechMat2 string // MAT e LP do período 1 fechados; MAT do período 2 reaberto
}

// semear18 cria o cenário. Dados da chamada (período 1):
//
//	dia 1: MAT, LP e uma aula da turma; dia 2: MAT e uma aula da turma; dia 3 NÃO letivo: uma aula de MAT.
//
// Aluno ativo: P em tudo, exceto F na aula de MAT do dia 1, FJ na aula da turma do dia 1 e F no dia não letivo
// (que não conta). Aluno inativo: F na aula de LP do dia 1 e P no resto. No período 2 há uma aula de MAT com F.
func semear18(t *testing.T, banco *repositorio.Banco) cenario18 {
	t.Helper()
	ctx := context.Background()
	q := func(sql string, args ...any) string {
		t.Helper()
		var id string
		if err := banco.Pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("semear: %v\n%s", err, sql)
		}
		return id
	}
	ex := func(sql string, args ...any) {
		t.Helper()
		if _, err := banco.Pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("semear: %v\n%s", err, sql)
		}
	}
	var c cenario18
	usuario := q(`INSERT INTO usuario (nome, email, senha_hash, perfil) VALUES ('Regente', 'regente@escola.br', 'x', 'professor') RETURNING id`)
	ano := q(`INSERT INTO ano_letivo (ano) VALUES (2029) RETURNING id`)
	c.periodo1 = q(`INSERT INTO periodo (ano_letivo_id, numero, inicio, fim) VALUES ($1, 1, '2029-02-01', '2029-04-30') RETURNING id`, ano)
	c.periodo2 = q(`INSERT INTO periodo (ano_letivo_id, numero, inicio, fim) VALUES ($1, 2, '2029-05-01', '2029-07-31') RETURNING id`, ano)
	c.turmaID = q(`INSERT INTO turma (ano_letivo_id, nome, turno, regente_id) VALUES ($1, '7ºA', 'manha', $2) RETURNING id`, ano, usuario)
	mat := q(`INSERT INTO disciplina (nome) VALUES ('Matemática M8b') RETURNING id`)
	lp := q(`INSERT INTO disciplina (nome) VALUES ('Língua Portuguesa M8b') RETURNING id`)
	c.tdMat = q(`INSERT INTO turma_disciplina (turma_id, disciplina_id) VALUES ($1, $2) RETURNING id`, c.turmaID, mat)
	c.tdLP = q(`INSERT INTO turma_disciplina (turma_id, disciplina_id) VALUES ($1, $2) RETURNING id`, c.turmaID, lp)
	c.alunoAtivo = q(`INSERT INTO aluno (turma_id, numero, nome, data_nascimento) VALUES ($1, 1, 'Ativo', '2016-01-01') RETURNING id`, c.turmaID)
	c.alunoInativo = q(`INSERT INTO aluno (turma_id, numero, nome, data_nascimento, ativo, data_saida)
		VALUES ($1, 2, 'Inativo', '2016-01-01', false, '2029-06-01') RETURNING id`, c.turmaID)

	dia := func(data, periodo string, letivo bool) string {
		if letivo {
			return q(`INSERT INTO dia_letivo (turma_id, data, periodo_id) VALUES ($1, $2, $3) RETURNING id`, c.turmaID, data, periodo)
		}
		return q(`INSERT INTO dia_letivo (turma_id, data, periodo_id, letivo, motivo_nao_letivo) VALUES ($1, $2, $3, false, 'feriado') RETURNING id`,
			c.turmaID, data, periodo)
	}
	aula := func(diaID string, ordem int, td string) string {
		if td == "" {
			return q(`INSERT INTO aula (dia_letivo_id, ordem) VALUES ($1, $2) RETURNING id`, diaID, ordem)
		}
		return q(`INSERT INTO aula (dia_letivo_id, ordem, turma_disciplina_id) VALUES ($1, $2, $3) RETURNING id`, diaID, ordem, td)
	}
	marca := func(aulaID, alunoID, estado string) {
		if estado == "FJ" {
			ex(`INSERT INTO chamada (aula_id, aluno_id, estado, justificativa, lancado_por)
				SELECT $1, $2, 'FJ', 'atestado', id FROM usuario LIMIT 1`, aulaID, alunoID)
			return
		}
		ex(`INSERT INTO chamada (aula_id, aluno_id, estado, lancado_por) SELECT $1, $2, $3, id FROM usuario LIMIT 1`, aulaID, alunoID, estado)
	}
	d1 := dia("2029-02-05", c.periodo1, true)
	a1mat, a1lp, a1turma := aula(d1, 1, c.tdMat), aula(d1, 2, c.tdLP), aula(d1, 3, "")
	d2 := dia("2029-02-06", c.periodo1, true)
	a2mat, a2turma := aula(d2, 1, c.tdMat), aula(d2, 2, "")
	d3 := dia("2029-02-07", c.periodo1, false)
	a3mat := aula(d3, 1, c.tdMat)
	for aulaID, estado := range map[string]string{a1mat: "F", a1lp: "P", a1turma: "FJ", a2mat: "P", a2turma: "P", a3mat: "F"} {
		marca(aulaID, c.alunoAtivo, estado)
	}
	for aulaID, estado := range map[string]string{a1mat: "P", a1lp: "F", a1turma: "P", a2mat: "P", a2turma: "P"} {
		marca(aulaID, c.alunoInativo, estado)
	}
	d4 := dia("2029-05-10", c.periodo2, true)
	a4mat := aula(d4, 1, c.tdMat)
	marca(a4mat, c.alunoAtivo, "F")

	fecha := func(td, periodo, situacao string) string {
		if situacao == "reaberto" {
			return q(`INSERT INTO fechamento (turma_disciplina_id, periodo_id, fechado_por, fechado_em, situacao, reaberto_por, reaberto_em, perfil_versao, perfil_efetivo)
				VALUES ($1, $2, $3, now(), 'reaberto', $3, now(), 1, '{}') RETURNING id`, td, periodo, usuario)
		}
		return q(`INSERT INTO fechamento (turma_disciplina_id, periodo_id, fechado_por, fechado_em, perfil_versao, perfil_efetivo)
			VALUES ($1, $2, $3, now(), 1, '{}') RETURNING id`,
			td, periodo, usuario)
	}
	c.fechMat1 = fecha(c.tdMat, c.periodo1, "fechado")
	c.fechLP1 = fecha(c.tdLP, c.periodo1, "fechado")
	c.fechMat2 = fecha(c.tdMat, c.periodo2, "reaberto")
	return c
}

func conferirEsquema18(t *testing.T, banco *repositorio.Banco) {
	t.Helper()
	if !existeTabela(t, banco, "frequencia_fechada") {
		t.Fatal("tabela frequencia_fechada ausente")
	}
	for _, col := range []string{"fechamento_id", "aluno_id", "escopo", "aulas_dadas", "faltas_injustificadas", "faltas_justificadas"} {
		if !existeColuna(t, banco, "frequencia_fechada", col) {
			t.Errorf("coluna frequencia_fechada.%s ausente", col)
		}
		if ehNulavel(t, banco, "frequencia_fechada", col) {
			t.Errorf("coluna frequencia_fechada.%s deveria ser NOT NULL", col)
		}
	}
	for _, ck := range []string{"ck_frequencia_fechada_escopo", "ck_frequencia_fechada_aulas", "ck_frequencia_fechada_faltas"} {
		if contar(t, banco, `SELECT count(*) FROM pg_constraint c JOIN pg_namespace n ON n.oid = c.connamespace
			WHERE n.nspname = current_schema() AND c.conname = $1`, ck) != 1 {
			t.Errorf("restrição %s ausente", ck)
		}
	}
	if contar(t, banco, `SELECT count(*) FROM pg_indexes WHERE schemaname = current_schema()
		AND indexname = 'ix_frequencia_fechada_aluno'`) != 1 {
		t.Error("índice ix_frequencia_fechada_aluno ausente")
	}
}

// TestMigracao18Reversivel (P4): up, down e up, com o esquema esperado. O down remove a tabela, e o up
// de novo a recria e preenche os fechamentos que existem.
func TestMigracao18Reversivel(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	// A 000019 (avaliação por notas) vem depois: o teste olha o esquema da 000018.
	if err := repositorio.MigrarPara(url, 18); err != nil {
		t.Fatalf("descer à 000018: %v", err)
	}
	conferirEsquema18(t, banco)

	if err := repositorio.Migrar(url, "down"); err != nil {
		t.Fatalf("down: %v", err)
	}
	if existeTabela(t, banco, "frequencia_fechada") {
		t.Fatal("depois do down, frequencia_fechada não deveria existir")
	}
	conferirEsquema17(t, banco) // o esquema anterior continua inteiro

	c := semear18(t, banco)
	if err := repositorio.Migrar(url, "up"); err != nil {
		t.Fatalf("up: %v", err)
	}
	conferirEsquema18(t, banco)
	if n := contar(t, banco, `SELECT count(*) FROM frequencia_fechada WHERE fechamento_id = $1`, c.fechMat1); n == 0 {
		t.Error("o up deveria preencher o fechamento existente")
	}
}

// TestMigracao18Restricoes: os CHECK de escopo, aulas e faltas recusam o inválido, e a chave primária
// recusa a linha repetida.
func TestMigracao18Restricoes(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	if err := repositorio.MigrarPara(url, 17); err != nil {
		t.Fatal(err)
	}
	c := semear18(t, banco)
	if err := repositorio.MigrarPara(url, 18); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	casos := []struct {
		nome                 string
		escopo               string
		aulas, injust, justi int
		quer                 string // "" = aceita; senão, trecho do erro
	}{
		{"CT-M8b escopo disciplina", "disciplina", 10, 2, 1, ""},
		{"CT-M8b escopo turma", "turma", 10, 0, 0, ""},
		{"CT-M8b faltas iguais às aulas", "disciplina", 3, 2, 1, ""},
		{"CT-M8b escopo inválido", "escola", 10, 0, 0, "ck_frequencia_fechada_escopo"},
		{"CT-M8b zero aula", "disciplina", 0, 0, 0, "ck_frequencia_fechada_aulas"},
		{"CT-M8b aula negativa", "disciplina", -1, 0, 0, "ck_frequencia_fechada_aulas"},
		{"CT-M8b falta injustificada negativa", "disciplina", 10, -1, 0, "ck_frequencia_fechada_faltas"},
		{"CT-M8b falta justificada negativa", "disciplina", 10, 0, -1, "ck_frequencia_fechada_faltas"},
		{"CT-M8b faltas maiores que as aulas", "disciplina", 3, 2, 2, "ck_frequencia_fechada_faltas"},
	}
	// Cada caso roda numa transação desfeita no fim (o TRUNCATE de frequencia_fechada é bloqueado por gatilho).
	// O fechamento reaberto (fechMat2) não tem linhas congeladas, então não colide com as que o up gravou.
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			tx, err := banco.Pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx) //nolint:errcheck
			_, err = tx.Exec(ctx, `INSERT INTO frequencia_fechada
				(fechamento_id, aluno_id, escopo, aulas_dadas, faltas_injustificadas, faltas_justificadas)
				VALUES ($1, $2, $3, $4, $5, $6)`, c.fechMat2, c.alunoAtivo, k.escopo, k.aulas, k.injust, k.justi)
			if k.quer == "" && err != nil {
				t.Errorf("deveria aceitar: %v", err)
			}
			if k.quer != "" && (err == nil || !strings.Contains(err.Error(), k.quer)) {
				t.Errorf("esperava violação de %s, veio: %v", k.quer, err)
			}
		})
	}
	t.Run("CT-M8b chave repetida", func(t *testing.T) {
		ins := `INSERT INTO frequencia_fechada (fechamento_id, aluno_id, escopo, aulas_dadas, faltas_injustificadas, faltas_justificadas)
			VALUES ($1, $2, 'disciplina', 5, 0, 0)`
		tx, err := banco.Pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx) //nolint:errcheck
		if _, err := tx.Exec(ctx, ins, c.fechMat2, c.alunoAtivo); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, ins, c.fechMat2, c.alunoAtivo); err == nil {
			t.Error("a mesma chave (fechamento, aluno, escopo) deveria ser recusada")
		}
	})
}

// TestMigracao18SomenteInsercao (revisão do bloco 1, M-8): frequencia_fechada aceita só inserção no banco,
// como a auditoria. UPDATE e DELETE falham, e a linha fica como estava.
func TestMigracao18SomenteInsercao(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	if err := repositorio.MigrarPara(url, 17); err != nil {
		t.Fatal(err)
	}
	c := semear18(t, banco)
	if err := repositorio.MigrarPara(url, 18); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	casos := []struct{ nome, sql string }{
		{"CT-M8b UPDATE falha", `UPDATE frequencia_fechada SET aulas_dadas = aulas_dadas + 1 WHERE fechamento_id = $1`},
		{"CT-M8b DELETE falha", `DELETE FROM frequencia_fechada WHERE fechamento_id = $1`},
		// M-2: o TRUNCATE, direto ou em cascata a partir de fechamento, também é recusado (como na auditoria).
		{"CT-M8b TRUNCATE falha", `TRUNCATE frequencia_fechada`},
		{"CT-M8b TRUNCATE em cascata falha", `TRUNCATE fechamento CASCADE`},
	}
	soma := `SELECT sum(aulas_dadas) FROM frequencia_fechada WHERE fechamento_id = $1`
	antes := contar(t, banco, soma, c.fechMat1)
	if antes == 0 {
		t.Fatal("o cenário deveria ter linhas congeladas")
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			args := []any{c.fechMat1}
			if strings.HasPrefix(k.sql, "TRUNCATE") {
				args = nil
			}
			_, err := banco.Pool.Exec(ctx, k.sql, args...)
			if err == nil || !strings.Contains(err.Error(), "apenas inserção") {
				t.Errorf("esperava recusa por somente inserção, veio: %v", err)
			}
		})
	}
	if depois := contar(t, banco, soma, c.fechMat1); depois != antes {
		t.Errorf("as linhas mudaram: %d -> %d", antes, depois)
	}
	// O down remove também a função do gatilho.
	if err := repositorio.Migrar(url, "down"); err != nil {
		t.Fatal(err)
	}
	if n := contar(t, banco, `SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = current_schema() AND p.proname = 'frequencia_fechada_so_insercao'`); n != 0 {
		t.Error("o down deveria remover a função do gatilho")
	}
}
