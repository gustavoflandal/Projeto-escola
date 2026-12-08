package testebanco_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"alcance/internal/repositorio"
	"alcance/internal/testebanco"
)

// Testes da migração 000020 (M9b, contrato do M9, 4.2; CT-M9-59 e CT-M9-62 na parte do banco).
// Os cenários vêm de semear19 (esquema_notas_test.go): a 000020 só acrescenta ao que a 000019 criou.

var colunasPerfil20 = []string{
	"recuperacao_periodo", "recuperacao_teto", "recuperacao_peso_periodo", "recuperacao_peso_recuperacao",
	"recuperacao_elegibilidade", "exame_oportunidades", "exame_nota_final", "exame_nota_aprovacao",
	"exame_peso_media", "exame_peso_exame",
}

func conferirEsquema20(t *testing.T, banco *repositorio.Banco) {
	t.Helper()
	for _, tb := range []string{"perfil_avaliacao", "perfil_avaliacao_serie"} {
		for _, c := range colunasPerfil20 {
			if !existeColuna(t, banco, tb, c) {
				t.Errorf("coluna %s.%s ausente", tb, c)
			}
		}
	}
	for _, c := range []string{"recuperacao_numerador", "recuperacao_denominador"} {
		if !existeColuna(t, banco, "nota_fechada", c) {
			t.Errorf("coluna nota_fechada.%s ausente", c)
		}
	}
	if !existeColuna(t, banco, "instrumento", "oportunidade") {
		t.Error("coluna instrumento.oportunidade ausente")
	}
	// Restrito ao esquema do teste: os testes em paralelo criam as mesmas restrições nos esquemas deles.
	for _, ck := range []string{"ck_perfil_recuperacao", "ck_perfil_recuperacao_teto", "ck_perfil_exame_pesos_forma",
		"ck_perfil_serie_recuperacao_bloco", "ck_perfil_serie_exame_bloco", "ck_perfil_serie_algum",
		"ck_instrumento_exame_sem_periodo", "ck_instrumento_rec_exame_ausencia_fora",
		"ck_nota_fechada_recuperacao_fracao", "ck_nota_fechada_recuperacao_objetivos"} {
		if contar(t, banco, `SELECT count(*) FROM pg_constraint c JOIN pg_namespace n ON n.oid = c.connamespace
			WHERE n.nspname = current_schema() AND c.conname = $1`, ck) != 1 {
			t.Errorf("restrição %s ausente", ck)
		}
	}
	if contar(t, banco, `SELECT count(*) FROM pg_indexes WHERE schemaname = current_schema()
		AND indexname = 'uq_instrumento_exame_oportunidade'`) != 1 {
		t.Error("índice uq_instrumento_exame_oportunidade ausente")
	}
	// A fração da recuperação é numeric sem precisão, como a das notas (CT-M9-40).
	var precisao *int
	if err := banco.Pool.QueryRow(context.Background(), `SELECT numeric_precision FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'nota_fechada' AND column_name = 'recuperacao_denominador'`).Scan(&precisao); err != nil {
		t.Fatal(err)
	}
	if precisao != nil {
		t.Errorf("recuperacao_denominador deveria ser numeric sem precisão, tem %d", *precisao)
	}
}

func conferirEsquema20Ausente(t *testing.T, banco *repositorio.Banco) {
	t.Helper()
	for _, tb := range []string{"perfil_avaliacao", "perfil_avaliacao_serie"} {
		for _, c := range colunasPerfil20 {
			if existeColuna(t, banco, tb, c) {
				t.Errorf("depois do down, %s.%s não deveria existir", tb, c)
			}
		}
	}
	for tb, c := range map[string]string{"nota_fechada": "recuperacao_numerador", "instrumento": "oportunidade"} {
		if existeColuna(t, banco, tb, c) {
			t.Errorf("depois do down, %s.%s não deveria existir", tb, c)
		}
	}
	if contar(t, banco, `SELECT count(*) FROM pg_indexes WHERE schemaname = current_schema()
		AND indexname = 'uq_instrumento_exame_oportunidade'`) != 0 {
		t.Error("o down deveria remover o índice do exame")
	}
	if contar(t, banco, `SELECT count(*) FROM pg_constraint c JOIN pg_namespace n ON n.oid = c.connamespace
		WHERE n.nspname = current_schema() AND c.conname LIKE 'ck_perfil_serie_recuperacao%'`) != 0 {
		t.Error("o down deveria remover as restrições do bloco da recuperação")
	}
}

// perfilId devolve o id do perfil do ano do cenário.
func perfilId(t *testing.T, banco *repositorio.Banco, ano string) string {
	t.Helper()
	var id string
	if err := banco.Pool.QueryRow(context.Background(), `SELECT id FROM perfil_avaliacao WHERE ano_letivo_id = $1`, ano).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// TestMigracao20Reversivel (CT-M9-59): up, down e up. O down devolve o esquema da 000019 (inclusive o
// ck_perfil_serie_algum original e instrumento com período e peso obrigatórios), e o up preenche o que já
// existe com o padrão: recuperação 'nenhuma', sem exame, sem fração de recuperação.
func TestMigracao20Reversivel(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	conferirEsquema20(t, banco)

	if err := repositorio.Migrar(url, "down"); err != nil {
		t.Fatalf("down: %v", err)
	}
	conferirEsquema20Ausente(t, banco)
	conferirEsquema19(t, banco) // o esquema anterior continua inteiro

	ctx := context.Background()
	c := semear19(t, banco, true)
	perfil := perfilId(t, banco, c.ano)
	if _, err := banco.Pool.Exec(ctx, `INSERT INTO nota_fechada
		(fechamento_id, aluno_id, atingidos, avaliados, cadastrados, criterio_denominador)
		VALUES ($1, $2, 7, 10, 10, 'cadastrados')`, c.fechamento, c.aluno); err != nil {
		t.Fatal(err)
	}
	if _, err := banco.Pool.Exec(ctx, `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, nota_aprovacao)
		VALUES ($1, 'Anos iniciais', 'fundamental', 1, 5, 5.0)`, perfil); err != nil {
		t.Fatal(err)
	}
	// Depois do down vale o ck_perfil_serie_algum original: ajuste vazio continua recusado.
	if _, err := banco.Pool.Exec(ctx, `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate)
		VALUES ($1, 'Vazio', 'fundamental', 1, 5)`, perfil); err == nil {
		t.Error("o down deveria manter a restrição de ajuste vazio")
	}

	if err := repositorio.Migrar(url, "up"); err != nil {
		t.Fatalf("up: %v", err)
	}
	conferirEsquema20(t, banco)

	var forma, elegib, notaFinal string
	var teto, notaPropria, recNum *string
	var pp, pr, oport, pm, pe int
	if err := banco.Pool.QueryRow(ctx, `SELECT recuperacao_periodo, recuperacao_teto::text, recuperacao_peso_periodo,
		recuperacao_peso_recuperacao, recuperacao_elegibilidade, exame_oportunidades, exame_nota_final,
		exame_nota_aprovacao::text, exame_peso_media, exame_peso_exame FROM perfil_avaliacao WHERE id = $1`, perfil).
		Scan(&forma, &teto, &pp, &pr, &elegib, &oport, &notaFinal, &notaPropria, &pm, &pe); err != nil {
		t.Fatal(err)
	}
	if forma != "nenhuma" || teto != nil || pp != 1 || pr != 1 || elegib != "todos" || oport != 0 ||
		notaFinal != "nota_do_exame" || notaPropria != nil || pm != 1 || pe != 1 {
		t.Errorf("perfil existente fora do padrão: %s %v %d %d %s %d %s %v %d %d", forma, teto, pp, pr, elegib, oport, notaFinal, notaPropria, pm, pe)
	}
	if err := banco.Pool.QueryRow(ctx, `SELECT recuperacao_numerador::text FROM nota_fechada WHERE fechamento_id = $1`, c.fechamento).Scan(&recNum); err != nil {
		t.Fatal(err)
	}
	if recNum != nil {
		t.Errorf("nota fechada existente não deveria ter fração de recuperação: %v", *recNum)
	}
	var serieRec *string
	if err := banco.Pool.QueryRow(ctx, `SELECT recuperacao_periodo FROM perfil_avaliacao_serie WHERE perfil_avaliacao_id = $1 AND nome = 'Anos iniciais'`, perfil).Scan(&serieRec); err != nil {
		t.Fatal(err)
	}
	if serieRec != nil {
		t.Errorf("ajuste por série existente deveria herdar o bloco da recuperação, tem %q", *serieRec)
	}
}

// TestMigracao20DownRecusaDadoQuePerderia (CT-M9-59): o down recusa, com mensagem clara, o que perderia dado.
func TestMigracao20DownRecusaDadoQuePerderia(t *testing.T) {
	const instrRec = `INSERT INTO instrumento (turma_disciplina_id, periodo_id, tipo, descricao, peso, valor_maximo, data, politica_ausencia, criado_por)
		VALUES ($1, $2, 'recuperacao', 'Recuperação', 1.0, 10, '2031-05-10', 'fora', $3)`
	const instrExame = `INSERT INTO instrumento (turma_disciplina_id, tipo, oportunidade, descricao, valor_maximo, data, politica_ausencia, criado_por)
		VALUES ($1, 'exame', 1, 'Exame', 10, '2032-02-10', 'fora', $2)`
	const serie = `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, `

	casos := []struct {
		nome string
		sql  string                  // parametrizado ($1..): os argumentos vêm de args
		args func(c cenario19) []any // o que o SQL usa do cenário (perfil: o id do perfil do ano, em c.ano resolvido abaixo)
		quer string
	}{
		{"instrumento de recuperação", instrRec,
			func(c cenario19) []any { return []any{c.td, c.periodo, c.usuario} }, "instrumento de recuperação ou de exame"},
		{"instrumento de exame", instrExame,
			func(c cenario19) []any { return []any{c.td, c.usuario} }, "instrumento de recuperação ou de exame"},
		{"instrumento de exame desativado", `INSERT INTO instrumento (turma_disciplina_id, tipo, oportunidade, descricao, valor_maximo, data, politica_ausencia, criado_por, ativo)
			VALUES ($1, 'exame', 1, 'Exame', 10, '2032-02-10', 'fora', $2, false)`,
			func(c cenario19) []any { return []any{c.td, c.usuario} }, "instrumento de recuperação ou de exame"},
		{"forma da recuperação", `UPDATE perfil_avaliacao SET recuperacao_periodo = 'paralela' WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "perfil com item de recuperação ou de exame fora do padrão"},
		{"teto da recuperação", `UPDATE perfil_avaliacao SET recuperacao_periodo = 'substitutiva', recuperacao_teto = 6 WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "perfil com item de recuperação ou de exame fora do padrão"},
		{"pesos da recuperação", `UPDATE perfil_avaliacao SET recuperacao_periodo = 'media', recuperacao_peso_periodo = 2 WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "perfil com item de recuperação ou de exame fora do padrão"},
		{"elegibilidade da recuperação", `UPDATE perfil_avaliacao SET recuperacao_periodo = 'media', recuperacao_elegibilidade = 'abaixo_da_aprovacao' WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "perfil com item de recuperação ou de exame fora do padrão"},
		{"oportunidades do exame", `UPDATE perfil_avaliacao SET exame_oportunidades = 1 WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "perfil com item de recuperação ou de exame fora do padrão"},
		{"forma da nota final do exame", `UPDATE perfil_avaliacao SET exame_nota_final = 'limitada_a_aprovacao' WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "perfil com item de recuperação ou de exame fora do padrão"},
		{"nota própria do exame", `UPDATE perfil_avaliacao SET exame_nota_aprovacao = 5 WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "perfil com item de recuperação ou de exame fora do padrão"},
		{"pesos do exame", `UPDATE perfil_avaliacao SET exame_nota_final = 'media_com_exame', exame_peso_exame = 4 WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "perfil com item de recuperação ou de exame fora do padrão"},
		{"fração de recuperação congelada", `INSERT INTO nota_fechada (fechamento_id, aluno_id, atingidos, avaliados, cadastrados, criterio_denominador,
			modalidade, recuperacao_numerador, recuperacao_denominador) VALUES ($1, $2, 0, 0, 0, 'cadastrados', 'notas', 3, 4)`,
			func(c cenario19) []any { return []any{c.fechamento, c.aluno} }, "fração de recuperação congelada"},
		{"fechamento com instantâneo no formato 2", `UPDATE fechamento SET perfil_efetivo = '{"formato": 2}' WHERE id = $1`,
			func(c cenario19) []any { return []any{c.fechamento} }, "formato 2"},
	}
	// Ajuste por série: cada coluna nova sozinha (ou o bloco de que ela faz parte).
	colunasSerie := []struct{ nome, colunas, valores string }{
		{"forma da recuperação", "recuperacao_periodo, recuperacao_peso_periodo, recuperacao_peso_recuperacao, recuperacao_elegibilidade", "'nenhuma', 1, 1, 'todos'"},
		{"teto da recuperação", "recuperacao_periodo, recuperacao_peso_periodo, recuperacao_peso_recuperacao, recuperacao_elegibilidade, recuperacao_teto", "'substitutiva', 1, 1, 'todos', 6"},
		{"bloco do exame", "exame_oportunidades, exame_nota_final, exame_peso_media, exame_peso_exame", "0, 'nota_do_exame', 1, 1"},
		{"nota própria do exame", "exame_oportunidades, exame_nota_final, exame_peso_media, exame_peso_exame, exame_nota_aprovacao", "2, 'nota_do_exame', 1, 1, 5"},
	}
	for _, k := range colunasSerie {
		casos = append(casos, struct {
			nome string
			sql  string
			args func(c cenario19) []any
			quer string
		}{"ajuste por série com " + k.nome, serie + k.colunas + `) SELECT id, 'Série', 'fundamental', 1, 5, ` + k.valores + ` FROM perfil_avaliacao WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "ajuste por série com item de recuperação ou de exame preenchido"})
	}
	for _, c := range casos {
		t.Run("CT-M9-59 "+c.nome, func(t *testing.T) {
			banco, url := testebanco.NovoComURL(t)
			s := semear19(t, banco, true)
			if _, err := banco.Pool.Exec(context.Background(), c.sql, c.args(s)...); err != nil {
				t.Fatal(err)
			}
			err := repositorio.Migrar(url, "down")
			if err == nil || !strings.Contains(err.Error(), c.quer) {
				t.Fatalf("o down deveria recusar com %q, veio: %v", c.quer, err)
			}
		})
	}

	for _, k := range []struct{ nome, tipo, sql string }{
		{"recuperação", "recuperação", instrRec},
		{"exame", "exame", instrExame},
	} {
		t.Run("CT-M9-59 nota lançada de "+k.nome, func(t *testing.T) {
			banco, url := testebanco.NovoComURL(t)
			s := semear19(t, banco, true)
			ctx := context.Background()
			var instr string
			var err error
			if k.tipo == "exame" {
				err = banco.Pool.QueryRow(ctx, k.sql+" RETURNING id", s.td, s.usuario).Scan(&instr)
			} else {
				err = banco.Pool.QueryRow(ctx, k.sql+" RETURNING id", s.td, s.periodo, s.usuario).Scan(&instr)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := banco.Pool.Exec(ctx, `INSERT INTO nota_lancada (instrumento_id, aluno_id, valor, lancado_por) VALUES ($1, $2, 7.5, $3)`,
				instr, s.aluno, s.usuario); err != nil {
				t.Fatal(err)
			}
			err = repositorio.Migrar(url, "down")
			if err == nil || !strings.Contains(err.Error(), "nota lançada de recuperação ou de exame") {
				t.Fatalf("o down deveria recusar com a nota lançada, veio: %v", err)
			}
		})
	}

	t.Run("CT-M9-59 o padrão não impede o down", func(t *testing.T) {
		banco, url := testebanco.NovoComURL(t)
		s := semear19(t, banco, true)
		ctx := context.Background()
		perfil := perfilId(t, banco, s.ano)
		// Instantâneo no formato 1, ajuste por série só com itens antigos, instrumento comum, fechamento sem fração.
		if _, err := banco.Pool.Exec(ctx, `UPDATE fechamento SET perfil_efetivo = '{"formato": 1}' WHERE id = $1`, s.fechamento); err != nil {
			t.Fatal(err)
		}
		if _, err := banco.Pool.Exec(ctx, `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, nota_aprovacao)
			VALUES ($1, 'Anos iniciais', 'fundamental', 1, 5, 5.0)`, perfil); err != nil {
			t.Fatal(err)
		}
		if _, err := banco.Pool.Exec(ctx, `INSERT INTO instrumento (turma_disciplina_id, periodo_id, tipo, descricao, peso, valor_maximo, data, politica_ausencia, criado_por)
			VALUES ($1, $2, 'prova', 'Prova 1', 1.0, 10, '2031-03-01', 'zero', $3)`, s.td, s.periodo, s.usuario); err != nil {
			t.Fatal(err)
		}
		if _, err := banco.Pool.Exec(ctx, `INSERT INTO nota_fechada (fechamento_id, aluno_id, atingidos, avaliados, cadastrados, criterio_denominador)
			VALUES ($1, $2, 7, 10, 10, 'cadastrados')`, s.fechamento, s.aluno); err != nil {
			t.Fatal(err)
		}
		if err := repositorio.Migrar(url, "down"); err != nil {
			t.Fatalf("down: %v", err)
		}
		conferirEsquema20Ausente(t, banco)
		conferirEsquema19(t, banco)
	})
}

// TestMigracao20Restricoes (CT-M9-59): cada CHECK aceita o válido e recusa o inválido, numa transação desfeita.
func TestMigracao20Restricoes(t *testing.T) {
	banco := testebanco.Novo(t)
	s := semear19(t, banco, true)
	perfil := perfilId(t, banco, s.ano)
	ctx := context.Background()

	comTx := func(t *testing.T, fn func(exec func(sql string, args ...any) error)) {
		t.Helper()
		tx, err := banco.Pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx) //nolint:errcheck
		fn(func(sql string, args ...any) error {
			_, err := tx.Exec(ctx, sql, args...)
			return err
		})
	}
	// confere compara o nome exato da restrição violada (entre aspas, como o PostgreSQL a cita), porque vários
	// nomes têm outro como prefixo (ck_perfil_recuperacao_teto e ck_perfil_recuperacao_teto_escala).
	confere := func(t *testing.T, err error, quer string) {
		t.Helper()
		if quer == "" && err != nil {
			t.Errorf("deveria aceitar: %v", err)
		}
		if quer != "" && (err == nil || !strings.Contains(err.Error(), `"`+quer+`"`)) {
			t.Errorf("esperava violação de %s, veio: %v", quer, err)
		}
	}

	t.Run("perfil_avaliacao", func(t *testing.T) {
		casos := []struct {
			nome string
			set  []par
			quer string
		}{
			// Recuperação: forma, teto, pesos, elegibilidade.
			{"CT-M9-59 forma substitutiva com teto", []par{{"recuperacao_periodo", "substitutiva", ""}, {"recuperacao_teto", "6", ""}}, ""},
			{"CT-M9-59 forma media com teto e pesos 2 e 1", []par{{"recuperacao_periodo", "media", ""}, {"recuperacao_teto", "6", ""}, {"recuperacao_peso_periodo", "2", ""}}, ""},
			{"CT-M9-59 pesos 10 e 10 na media", []par{{"recuperacao_periodo", "media", ""}, {"recuperacao_peso_periodo", "10", ""}, {"recuperacao_peso_recuperacao", "10", ""}}, ""},
			{"CT-M9-59 forma paralela", []par{{"recuperacao_periodo", "paralela", ""}}, ""},
			{"CT-M9-59 teto no limite da escala (0 e 10)", []par{{"recuperacao_periodo", "substitutiva", ""}, {"recuperacao_teto", "10", ""}}, ""},
			{"CT-M9-59 teto zero (limite inferior da escala)", []par{{"recuperacao_periodo", "substitutiva", ""}, {"recuperacao_teto", "0", ""}}, ""},
			{"CT-M9-59 abaixo da aprovação com uma forma", []par{{"recuperacao_periodo", "paralela", ""}, {"recuperacao_elegibilidade", "abaixo_da_aprovacao", ""}}, ""},
			{"CT-M9-59 forma inexistente", []par{{"recuperacao_periodo", "soma", ""}}, "ck_perfil_recuperacao"},
			{"CT-M9-59 teto com forma nenhuma", []par{{"recuperacao_teto", "6", ""}}, "ck_perfil_recuperacao_teto"},
			{"CT-M9-59 teto com forma paralela", []par{{"recuperacao_periodo", "paralela", ""}, {"recuperacao_teto", "6", ""}}, "ck_perfil_recuperacao_teto"},
			{"CT-M9-59 teto acima da escala", []par{{"recuperacao_periodo", "substitutiva", ""}, {"recuperacao_teto", "10.01", ""}}, "ck_perfil_recuperacao_teto_escala"},
			{"CT-M9-59 teto abaixo da escala", []par{{"recuperacao_periodo", "substitutiva", ""}, {"recuperacao_teto", "-0.01", ""}}, "ck_perfil_recuperacao_teto_escala"},
			{"CT-M9-59 peso do período 0", []par{{"recuperacao_periodo", "media", ""}, {"recuperacao_peso_periodo", "0", ""}}, "ck_perfil_recuperacao_pesos"},
			{"CT-M9-59 peso da recuperação 11", []par{{"recuperacao_periodo", "media", ""}, {"recuperacao_peso_recuperacao", "11", ""}}, "ck_perfil_recuperacao_pesos"},
			{"CT-M9-59 pesos 2 e 1 na substitutiva", []par{{"recuperacao_periodo", "substitutiva", ""}, {"recuperacao_peso_periodo", "2", ""}}, "ck_perfil_recuperacao_pesos_forma"},
			{"CT-M9-59 pesos 1 e 3 na paralela", []par{{"recuperacao_periodo", "paralela", ""}, {"recuperacao_peso_recuperacao", "3", ""}}, "ck_perfil_recuperacao_pesos_forma"},
			{"CT-M9-59 pesos 2 e 1 com a forma nenhuma", []par{{"recuperacao_peso_periodo", "2", ""}}, "ck_perfil_recuperacao_pesos_forma"},
			{"CT-M9-59 elegibilidade inexistente", []par{{"recuperacao_periodo", "media", ""}, {"recuperacao_elegibilidade", "ninguem", ""}}, "ck_perfil_recuperacao_elegibilidade"},
			{"CT-M9-59 abaixo da aprovação com a forma nenhuma", []par{{"recuperacao_elegibilidade", "abaixo_da_aprovacao", ""}}, "ck_perfil_recuperacao_elegibilidade_forma"},
			// Exame: oportunidades, forma, nota própria, pesos.
			{"CT-M9-59 exame com 3 oportunidades", []par{{"exame_oportunidades", "3", ""}}, ""},
			{"CT-M9-59 exame media_com_exame, nota própria 5 e pesos 6 e 4", []par{{"exame_oportunidades", "2", ""}, {"exame_nota_final", "media_com_exame", ""}, {"exame_nota_aprovacao", "5", ""}, {"exame_peso_media", "6", ""}, {"exame_peso_exame", "4", ""}}, ""},
			{"CT-M9-59 exame nota_do_exame com nota própria", []par{{"exame_nota_aprovacao", "5", ""}}, ""},
			{"CT-M9-59 exame limitada_a_aprovacao sem nota própria", []par{{"exame_nota_final", "limitada_a_aprovacao", ""}}, ""},
			{"CT-M9-59 nota própria no limite da escala", []par{{"exame_nota_aprovacao", "10", ""}}, ""},
			{"CT-M9-59 oportunidades 4", []par{{"exame_oportunidades", "4", ""}}, "ck_perfil_exame_oportunidades"},
			{"CT-M9-59 oportunidades negativas", []par{{"exame_oportunidades", "-1", ""}}, "ck_perfil_exame_oportunidades"},
			{"CT-M9-59 forma do exame inexistente", []par{{"exame_nota_final", "soma", ""}}, "ck_perfil_exame_nota_final"},
			{"CT-M9-59 nota própria com limitada_a_aprovacao", []par{{"exame_nota_final", "limitada_a_aprovacao", ""}, {"exame_nota_aprovacao", "5", ""}}, "ck_perfil_exame_nota_aprovacao"},
			{"CT-M9-59 nota própria acima da escala", []par{{"exame_nota_aprovacao", "10.5", ""}}, "ck_perfil_exame_nota_aprovacao_escala"},
			{"CT-M9-59 nota própria abaixo da escala", []par{{"exame_nota_aprovacao", "-1", ""}}, "ck_perfil_exame_nota_aprovacao_escala"},
			{"CT-M9-59 peso da média 0", []par{{"exame_nota_final", "media_com_exame", ""}, {"exame_peso_media", "0", ""}}, "ck_perfil_exame_pesos"},
			{"CT-M9-59 peso do exame 11", []par{{"exame_nota_final", "media_com_exame", ""}, {"exame_peso_exame", "11", ""}}, "ck_perfil_exame_pesos"},
			{"CT-M9-59 pesos 2 e 1 na nota_do_exame", []par{{"exame_peso_media", "2", ""}}, "ck_perfil_exame_pesos_forma"},
			{"CT-M9-59 pesos 1 e 2 na limitada_a_aprovacao", []par{{"exame_nota_final", "limitada_a_aprovacao", ""}, {"exame_peso_exame", "2", ""}}, "ck_perfil_exame_pesos_forma"},
		}
		for _, k := range casos {
			t.Run(k.nome, func(t *testing.T) {
				comTx(t, func(exec func(string, ...any) error) {
					atribuicoes, args := montarAtribuicoes(k.set)
					args = append(args, s.ano)
					confere(t, exec(`UPDATE perfil_avaliacao SET `+atribuicoes+` WHERE ano_letivo_id = $`+strconv.Itoa(len(args)), args...), k.quer)
				})
			})
		}
	})

	t.Run("perfil_avaliacao_serie", func(t *testing.T) {
		const (
			rp  = "recuperacao_periodo"
			rt  = "recuperacao_teto"
			rpp = "recuperacao_peso_periodo"
			rpr = "recuperacao_peso_recuperacao"
			re  = "recuperacao_elegibilidade"
			eo  = "exame_oportunidades"
			en  = "exame_nota_final"
			ea  = "exame_nota_aprovacao"
			epm = "exame_peso_media"
			epe = "exame_peso_exame"
		)
		blocoRec := func(forma, p, r, elegib string) []par {
			return []par{{rp, forma, ""}, {rpp, p, ""}, {rpr, r, ""}, {re, elegib, ""}}
		}
		blocoExame := func(op, forma, pm, pe string) []par {
			return []par{{eo, op, ""}, {en, forma, ""}, {epm, pm, ""}, {epe, pe, ""}}
		}
		junta := func(gs ...[]par) []par {
			var r []par
			for _, g := range gs {
				r = append(r, g...)
			}
			return r
		}
		casos := []struct {
			nome    string
			valores []par
			quer    string
		}{
			{"CT-M9-59 bloco da recuperação: nenhuma", blocoRec("nenhuma", "1", "1", "todos"), ""},
			{"CT-M9-59 bloco da recuperação: substitutiva com teto", append(blocoRec("substitutiva", "1", "1", "todos"), par{rt, "6", ""}), ""},
			{"CT-M9-59 bloco da recuperação: substitutiva sem teto (não herda o teto)", blocoRec("substitutiva", "1", "1", "abaixo_da_aprovacao"), ""},
			{"CT-M9-59 bloco da recuperação: media 2 e 1", blocoRec("media", "2", "1", "todos"), ""},
			{"CT-M9-59 bloco do exame sem nota própria", blocoExame("1", "nota_do_exame", "1", "1"), ""},
			{"CT-M9-59 bloco do exame com nota própria", append(blocoExame("2", "media_com_exame", "6", "4"), par{ea, "5", ""}), ""},
			{"CT-M9-59 bloco do exame zero oportunidades", blocoExame("0", "nota_do_exame", "1", "1"), ""},
			{"CT-M9-59 os dois blocos", junta(blocoRec("paralela", "1", "1", "todos"), blocoExame("1", "limitada_a_aprovacao", "1", "1")), ""},
			{"CT-M9-59 só um bloco herda o outro (item antigo mais um bloco)", junta([]par{{"nota_aprovacao", "5", ""}}, blocoExame("1", "nota_do_exame", "1", "1")), ""},
			{"CT-M9-59 sem nenhum item", nil, "ck_perfil_serie_algum"},
			{"CT-M9-59 recuperação: só a forma", []par{{rp, "media", ""}}, "ck_perfil_serie_recuperacao_bloco"},
			{"CT-M9-59 recuperação: três dos quatro", []par{{rp, "media", ""}, {rpp, "1", ""}, {rpr, "1", ""}}, "ck_perfil_serie_recuperacao_bloco"},
			{"CT-M9-59 recuperação: só a elegibilidade", []par{{re, "todos", ""}}, "ck_perfil_serie_recuperacao_bloco"},
			{"CT-M9-59 teto sem o bloco", []par{{"nota_aprovacao", "5", ""}, {rt, "6", ""}}, "ck_perfil_serie_recuperacao_teto_bloco"},
			{"CT-M9-59 teto com a forma paralela", append(blocoRec("paralela", "1", "1", "todos"), par{rt, "6", ""}), "ck_perfil_serie_recuperacao_teto"},
			{"CT-M9-59 forma da recuperação inexistente", blocoRec("soma", "1", "1", "todos"), "ck_perfil_serie_recuperacao"},
			{"CT-M9-59 peso 0 na série", blocoRec("media", "0", "1", "todos"), "ck_perfil_serie_recuperacao_pesos"},
			{"CT-M9-59 peso 11 na série", blocoRec("media", "1", "11", "todos"), "ck_perfil_serie_recuperacao_pesos"},
			{"CT-M9-59 pesos 2 e 1 na substitutiva da série", blocoRec("substitutiva", "2", "1", "todos"), "ck_perfil_serie_recuperacao_pesos_forma"},
			{"CT-M9-59 elegibilidade inexistente na série", blocoRec("media", "1", "1", "ninguem"), "ck_perfil_serie_recuperacao_elegibilidade"},
			{"CT-M9-59 abaixo da aprovação com a forma nenhuma na série", blocoRec("nenhuma", "1", "1", "abaixo_da_aprovacao"), "ck_perfil_serie_recuperacao_elegibilidade_forma"},
			{"CT-M9-59 exame: só as oportunidades", []par{{eo, "1", ""}}, "ck_perfil_serie_exame_bloco"},
			{"CT-M9-59 exame: três dos quatro", []par{{eo, "1", ""}, {en, "nota_do_exame", ""}, {epm, "1", ""}}, "ck_perfil_serie_exame_bloco"},
			{"CT-M9-59 nota própria sem o bloco do exame", []par{{"nota_aprovacao", "5", ""}, {ea, "5", ""}}, "ck_perfil_serie_exame_nota_aprovacao_bloco"},
			{"CT-M9-59 nota própria com limitada_a_aprovacao na série", append(blocoExame("1", "limitada_a_aprovacao", "1", "1"), par{ea, "5", ""}), "ck_perfil_serie_exame_nota_aprovacao"},
			{"CT-M9-59 oportunidades 4 na série", blocoExame("4", "nota_do_exame", "1", "1"), "ck_perfil_serie_exame_oportunidades"},
			{"CT-M9-59 forma do exame inexistente na série", blocoExame("1", "soma", "1", "1"), "ck_perfil_serie_exame_nota_final"},
			{"CT-M9-59 peso do exame 0 na série", blocoExame("1", "media_com_exame", "1", "0"), "ck_perfil_serie_exame_pesos"},
			{"CT-M9-59 pesos 1 e 2 na nota_do_exame da série", blocoExame("1", "nota_do_exame", "1", "2"), "ck_perfil_serie_exame_pesos_forma"},
		}
		for _, k := range casos {
			t.Run(k.nome, func(t *testing.T) {
				comTx(t, func(exec func(string, ...any) error) {
					sql := `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate`
					marcas := ` VALUES ($1, 'Série', 'fundamental', 1, 5`
					args := []any{perfil}
					if len(k.valores) > 0 {
						colunas, ms, as := montarInsercao(k.valores, 1)
						sql += ", " + colunas
						marcas += ", " + ms
						args = append(args, as...)
					}
					confere(t, exec(sql+")"+marcas+")", args...), k.quer)
				})
			})
		}
	})

	novoInstrumento := func(exec func(string, ...any) error, tipo string, periodo, peso, oportunidade any, politica string, ativo bool) error {
		return exec(`INSERT INTO instrumento (turma_disciplina_id, periodo_id, tipo, descricao, peso, valor_maximo, data, politica_ausencia, criado_por, oportunidade, ativo)
			VALUES ($1, $2, $3, 'Instrumento', $4, 10, '2031-03-01', $5, $6, $7, $8)`,
			s.td, periodo, tipo, peso, politica, s.usuario, oportunidade, ativo)
	}
	t.Run("instrumento", func(t *testing.T) {
		casos := []struct {
			nome                    string
			tipo                    string
			periodo, peso, oportuni any
			politica, quer          string
		}{
			{"CT-M9-59 recuperação com período, peso e ausência fora", "recuperacao", s.periodo, "2.0", nil, "fora", ""},
			{"CT-M9-59 exame sem período, sem peso, oportunidade 1", "exame", nil, nil, 1, "fora", ""},
			{"CT-M9-59 exame na oportunidade 3", "exame", nil, nil, 3, "fora", ""},
			{"CT-M9-59 prova com ausência zero continua válida", "prova", s.periodo, "1.0", nil, "zero", ""},
			{"CT-M9-59 recuperação com ausência zero", "recuperacao", s.periodo, "1.0", nil, "zero", "ck_instrumento_rec_exame_ausencia_fora"},
			{"CT-M9-59 exame com ausência zero", "exame", nil, nil, 1, "zero", "ck_instrumento_rec_exame_ausencia_fora"},
			{"CT-M9-59 exame com período", "exame", s.periodo, nil, 1, "fora", "ck_instrumento_exame_sem_periodo"},
			{"CT-M9-59 prova sem período", "prova", nil, "1.0", nil, "fora", "ck_instrumento_exame_sem_periodo"},
			{"CT-M9-59 recuperação sem período", "recuperacao", nil, "1.0", nil, "fora", "ck_instrumento_exame_sem_periodo"},
			{"CT-M9-59 exame com peso", "exame", nil, "1.0", 1, "fora", "ck_instrumento_exame_sem_peso"},
			{"CT-M9-59 prova sem peso", "prova", s.periodo, nil, nil, "fora", "ck_instrumento_exame_sem_peso"},
			{"CT-M9-59 recuperação sem peso", "recuperacao", s.periodo, nil, nil, "fora", "ck_instrumento_exame_sem_peso"},
			{"CT-M9-59 exame sem oportunidade", "exame", nil, nil, nil, "fora", "ck_instrumento_exame_oportunidade"},
			{"CT-M9-59 prova com oportunidade", "prova", s.periodo, "1.0", 1, "fora", "ck_instrumento_exame_oportunidade"},
			{"CT-M9-59 oportunidade 4", "exame", nil, nil, 4, "fora", "ck_instrumento_oportunidade_faixa"},
			{"CT-M9-59 oportunidade 0", "exame", nil, nil, 0, "fora", "ck_instrumento_oportunidade_faixa"},
			{"CT-M9-59 tipo inexistente", "oral", s.periodo, "1.0", nil, "fora", "ck_instrumento_tipo"},
			{"CT-M9-59 recuperação com peso 0", "recuperacao", s.periodo, "0.0", nil, "fora", "ck_instrumento_peso"},
		}
		for _, k := range casos {
			t.Run(k.nome, func(t *testing.T) {
				comTx(t, func(exec func(string, ...any) error) {
					confere(t, novoInstrumento(exec, k.tipo, k.periodo, k.peso, k.oportuni, k.politica, true), k.quer)
				})
			})
		}
		t.Run("CT-M9-59 oportunidades diferentes no mesmo vínculo", func(t *testing.T) {
			comTx(t, func(exec func(string, ...any) error) {
				confere(t, novoInstrumento(exec, "exame", nil, nil, 1, "fora", true), "")
				confere(t, novoInstrumento(exec, "exame", nil, nil, 2, "fora", true), "")
			})
		})
		t.Run("CT-M9-59 oportunidade repetida é recusada", func(t *testing.T) {
			comTx(t, func(exec func(string, ...any) error) {
				if err := novoInstrumento(exec, "exame", nil, nil, 1, "fora", true); err != nil {
					t.Fatal(err)
				}
				confere(t, novoInstrumento(exec, "exame", nil, nil, 1, "fora", true), "uq_instrumento_exame_oportunidade")
			})
		})
		t.Run("CT-M9-59 oportunidade repetida com o anterior desativado é aceita", func(t *testing.T) {
			comTx(t, func(exec func(string, ...any) error) {
				if err := novoInstrumento(exec, "exame", nil, nil, 1, "fora", false); err != nil {
					t.Fatal(err)
				}
				confere(t, novoInstrumento(exec, "exame", nil, nil, 1, "fora", true), "")
			})
		})
		t.Run("CT-M9-59 várias recuperações no mesmo período", func(t *testing.T) {
			comTx(t, func(exec func(string, ...any) error) {
				confere(t, novoInstrumento(exec, "recuperacao", s.periodo, "1.0", nil, "fora", true), "")
				confere(t, novoInstrumento(exec, "recuperacao", s.periodo, "1.0", nil, "fora", true), "")
			})
		})
	})

	t.Run("nota_fechada", func(t *testing.T) {
		const (
			mod = "modalidade"
			rn  = "recuperacao_numerador"
			rd  = "recuperacao_denominador"
			pob = "peso_objetivos"
			pno = "peso_notas"
		)
		grande := "1" + strings.Repeat("0", 60) // 61 dígitos: numeric sem precisão
		casos := []struct {
			nome    string
			valores []par
			quer    string
		}{
			{"CT-M9-59 por notas com fração de recuperação", []par{{mod, "notas", ""}, {rn, "3", ""}, {rd, "4", ""}}, ""},
			{"CT-M9-59 mista com fração de recuperação", []par{{mod, "mista", ""}, {pob, "0.5", ""}, {pno, "0.5", ""}, {rn, "1", ""}, {rd, "2", ""}}, ""},
			{"CT-M9-59 fração zero é válida", []par{{mod, "notas", ""}, {rn, "0", ""}, {rd, "1", ""}}, ""},
			{"CT-M9-59 fração igual a 1", []par{{mod, "notas", ""}, {rn, "4", ""}, {rd, "4", ""}}, ""},
			{"CT-M9-59 denominador de 61 dígitos", []par{{mod, "notas", ""}, {rn, "1", ""}, {rd, grande, ""}}, ""},
			{"CT-M9-59 sem fração de recuperação", []par{{mod, "notas", ""}}, ""},
			{"CT-M9-59 numerador fracionário", []par{{mod, "notas", ""}, {rn, "1.5", ""}, {rd, "4", ""}}, "ck_nota_fechada_recuperacao_fracao"},
			{"CT-M9-59 denominador fracionário", []par{{mod, "notas", ""}, {rn, "1", ""}, {rd, "4.5", ""}}, "ck_nota_fechada_recuperacao_fracao"},
			{"CT-M9-59 denominador zero", []par{{mod, "notas", ""}, {rn, "0", ""}, {rd, "0", ""}}, "ck_nota_fechada_recuperacao_fracao"},
			{"CT-M9-59 numerador negativo", []par{{mod, "notas", ""}, {rn, "-1", ""}, {rd, "4", ""}}, "ck_nota_fechada_recuperacao_fracao"},
			{"CT-M9-59 numerador maior que o denominador", []par{{mod, "notas", ""}, {rn, "5", ""}, {rd, "4", ""}}, "ck_nota_fechada_recuperacao_fracao"},
			{"CT-M9-59 só o numerador", []par{{mod, "notas", ""}, {rn, "1", ""}}, "ck_nota_fechada_recuperacao_fracao"},
			{"CT-M9-59 só o denominador", []par{{mod, "notas", ""}, {rd, "4", ""}}, "ck_nota_fechada_recuperacao_fracao"},
			{"CT-M9-59 período por objetivos com fração de recuperação", []par{{mod, "objetivos", ""}, {rn, "1", ""}, {rd, "2", ""}}, "ck_nota_fechada_recuperacao_objetivos"},
		}
		for _, k := range casos {
			t.Run(k.nome, func(t *testing.T) {
				comTx(t, func(exec func(string, ...any) error) {
					colunas, marcas, args := montarInsercao(k.valores, 2)
					confere(t, exec(`INSERT INTO nota_fechada (fechamento_id, aluno_id, atingidos, avaliados, cadastrados, criterio_denominador, `+colunas+`)
						VALUES ($1, $2, 0, 0, 0, 'cadastrados', `+marcas+`)`, append([]any{s.fechamento, s.aluno}, args...)...), k.quer)
				})
			})
		}
	})
}
