package testebanco_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"alcance/internal/repositorio"
	"alcance/internal/testebanco"
)

// Testes da migração 000016 (contrato M8, seção 3): parte aditiva do perfil de avaliação.

func existeColuna(t *testing.T, banco *repositorio.Banco, tabela, coluna string) bool {
	t.Helper()
	return contar(t, banco, `SELECT count(*) FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2`, tabela, coluna) == 1
}

// conferirEsquema16 confere o que a 000016 acrescenta.
func conferirEsquema16(t *testing.T, banco *repositorio.Banco) {
	t.Helper()
	for _, tb := range []string{"perfil_avaliacao", "perfil_avaliacao_serie", "nota_final_ajuste"} {
		if !existeTabela(t, banco, tb) {
			t.Errorf("tabela %s ausente", tb)
		}
	}
	colunas := map[string][]string{
		"perfil_avaliacao": {"id", "ano_letivo_id", "modelo_origem", "versao", "travado_em", "escala_minima",
			"escala_maxima", "casas_decimais", "conversao", "faixas_conversao", "criterio_denominador",
			"criterio_media_anual", "media_final", "nota_aprovacao", "base_aprovacao", "permite_reprovacao",
			"frequencia_minima", "falta_justificada_conta", "expressao", "conceitos", "ajuste_final",
			"ajuste_final_limite", "alterado_por", "alterado_em"},
		"perfil_avaliacao_serie": {"id", "perfil_avaliacao_id", "nome", "nivel_ensino", "ano_de", "ano_ate",
			"nota_aprovacao", "base_aprovacao", "permite_reprovacao", "expressao", "conceitos", "ajuste_final",
			"ajuste_final_limite"},
		"nota_final_ajuste": {"id", "turma_disciplina_id", "aluno_id", "nota", "nota_calculada", "justificativa",
			"ajustado_por", "ajustado_em"},
		"periodo":    {"peso"},
		"turma":      {"nivel_ensino", "ano_serie"},
		"fechamento": {"perfil_versao", "perfil_efetivo"},
	}
	for tb, cols := range colunas {
		for _, c := range cols {
			if !existeColuna(t, banco, tb, c) {
				t.Errorf("coluna %s.%s ausente", tb, c)
			}
		}
	}
	// A 000016 é aditiva: a escola ainda tem os parâmetros (saem na 000017).
	for _, c := range []string{"media_minima", "frequencia_minima", "casas_decimais_nota", "criterio_denominador", "criterio_media_anual"} {
		if !existeColuna(t, banco, "escola", c) {
			t.Errorf("escola.%s não deveria ter saído na 000016", c)
		}
	}
}

func conferirEsquema16Ausente(t *testing.T, banco *repositorio.Banco) {
	t.Helper()
	for _, tb := range []string{"perfil_avaliacao", "perfil_avaliacao_serie", "nota_final_ajuste"} {
		if existeTabela(t, banco, tb) {
			t.Errorf("depois do down, %s não deveria existir", tb)
		}
	}
	for tb, c := range map[string]string{"periodo": "peso", "turma": "nivel_ensino", "fechamento": "perfil_efetivo"} {
		if existeColuna(t, banco, tb, c) {
			t.Errorf("depois do down, %s.%s não deveria existir", tb, c)
		}
	}
	if existeColuna(t, banco, "turma", "ano_serie") || existeColuna(t, banco, "fechamento", "perfil_versao") {
		t.Error("depois do down, turma.ano_serie e fechamento.perfil_versao não deveriam existir")
	}
}

// TestMigracao16Reversivel: up, down, up, sem erro e com o esquema esperado.
func TestMigracao16Reversivel(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	// A 000017 (escola sem parâmetros) vem depois: o teste olha o esquema da 000016.
	if err := repositorio.MigrarPara(url, 16); err != nil {
		t.Fatalf("descer à 000016: %v", err)
	}
	conferirEsquema16(t, banco)

	if err := repositorio.MigrarPara(url, 15); err != nil {
		t.Fatalf("down: %v", err)
	}
	conferirEsquema16Ausente(t, banco)
	// O período volta ao limite de 4 e a nota fechada a numeric(4,1).
	if _, err := banco.Pool.Exec(context.Background(),
		`INSERT INTO ano_letivo (ano) VALUES (2030)`); err != nil {
		t.Fatalf("ano: %v", err)
	}
	if _, err := banco.Pool.Exec(context.Background(),
		`INSERT INTO periodo (ano_letivo_id, numero, inicio, fim) SELECT id, 5, '2030-01-01', '2030-02-01' FROM ano_letivo`); err == nil {
		t.Error("depois do down, período 5 deveria ser recusado")
	}

	if err := repositorio.MigrarPara(url, 16); err != nil {
		t.Fatalf("up: %v", err)
	}
	conferirEsquema16(t, banco)
	// O ano criado antes do up ganhou perfil.
	if n := contar(t, banco, `SELECT count(*) FROM perfil_avaliacao`); n != 1 {
		t.Errorf("perfis depois do up: %d, esperado 1", n)
	}
}

// cenario16 é o estado da 000015 com dados: uma escola configurada e cinco anos.
type cenario16 struct {
	anoA, anoNA, anoNAV, anoVazio, anoFechado string // ids dos anos
	fechamentoID                              string
}

func semearAno(t *testing.T, banco *repositorio.Banco, usuario string, ano int, estado string, fechar bool) (anoID, fechamentoID string) {
	t.Helper()
	ctx := context.Background()
	q := func(sql string, args ...any) string {
		var id string
		if err := banco.Pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("semear %d: %v", ano, err)
		}
		return id
	}
	anoID = q(`INSERT INTO ano_letivo (ano) VALUES ($1) RETURNING id`, ano)
	periodoID := q(`INSERT INTO periodo (ano_letivo_id, numero, inicio, fim)
		VALUES ($1, 1, make_date($2, 2, 1), make_date($2, 4, 30)) RETURNING id`, anoID, ano)
	turmaID := q(`INSERT INTO turma (ano_letivo_id, nome, turno, regente_id) VALUES ($1, '4ºB', 'manha', $2) RETURNING id`, anoID, usuario)
	tdID := q(`INSERT INTO turma_disciplina (turma_id, disciplina_id) SELECT $1, id FROM disciplina LIMIT 1 RETURNING id`, turmaID)
	alunoID := q(`INSERT INTO aluno (turma_id, numero, nome, data_nascimento) VALUES ($1, 1, 'Aluno', '2016-01-01') RETURNING id`, turmaID)
	if estado != "" {
		objID := q(`INSERT INTO objetivo_turma (turma_disciplina_id, periodo_id, descricao, ordem, criado_por)
			VALUES ($1, $2, 'Objetivo', 1, $3) RETURNING id`, tdID, periodoID, usuario)
		if _, err := banco.Pool.Exec(ctx, `INSERT INTO avaliacao (objetivo_turma_id, aluno_id, estado) VALUES ($1, $2, $3)`,
			objID, alunoID, estado); err != nil {
			t.Fatalf("avaliação %d: %v", ano, err)
		}
	}
	if fechar {
		fechamentoID = q(`INSERT INTO fechamento (turma_disciplina_id, periodo_id, fechado_por, fechado_em)
			VALUES ($1, $2, $3, now()) RETURNING id`, tdID, periodoID, usuario)
		if _, err := banco.Pool.Exec(ctx, `INSERT INTO nota_fechada (fechamento_id, aluno_id, nota, nota_exata, atingidos, avaliados, cadastrados, criterio_denominador)
			VALUES ($1, $2, 7.4, 7.3684, 14, 19, 19, 'cadastrados')`, fechamentoID, alunoID); err != nil {
			t.Fatalf("nota fechada %d: %v", ano, err)
		}
	}
	return anoID, fechamentoID
}

func semear16(t *testing.T, banco *repositorio.Banco) cenario16 {
	t.Helper()
	ctx := context.Background()
	if _, err := banco.Pool.Exec(ctx, `UPDATE escola SET media_minima = 7, frequencia_minima = 80,
		casas_decimais_nota = 2, criterio_denominador = 'avaliados', criterio_media_anual = 'nota_arredondada'`); err != nil {
		t.Fatalf("escola: %v", err)
	}
	var usuario string
	if err := banco.Pool.QueryRow(ctx, `INSERT INTO usuario (nome, email, senha_hash, perfil)
		VALUES ('Regente', 'regente@escola.br', 'x', 'professor') RETURNING id`).Scan(&usuario); err != nil {
		t.Fatalf("usuário: %v", err)
	}
	var c cenario16
	c.anoA, _ = semearAno(t, banco, usuario, 2024, "A", false)
	c.anoNA, _ = semearAno(t, banco, usuario, 2025, "NA", false)
	c.anoNAV, _ = semearAno(t, banco, usuario, 2026, "NAV", false)
	c.anoVazio, _ = semearAno(t, banco, usuario, 2027, "", false)
	c.anoFechado, c.fechamentoID = semearAno(t, banco, usuario, 2028, "", true)
	return c
}

// TestMigracao16CopiaParametros: os parâmetros da escola viram um perfil por ano (casas = 1 sempre),
// os anos com avaliação A/NA ou fechamento ficam travados e o instantâneo dos fechamentos é preenchido.
func TestMigracao16CopiaParametros(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	ctx := context.Background()
	if err := repositorio.MigrarPara(url, 15); err != nil {
		t.Fatalf("down: %v", err)
	}
	c := semear16(t, banco)
	if err := repositorio.MigrarPara(url, 16); err != nil {
		t.Fatalf("up: %v", err)
	}

	if n := contar(t, banco, `SELECT count(*) FROM perfil_avaliacao`); n != 5 {
		t.Fatalf("perfis: %d, esperado 5 (um por ano)", n)
	}
	if n := contar(t, banco, `SELECT count(*) FROM perfil_avaliacao WHERE modelo_origem = 'brasil' AND versao = 1
		AND nota_aprovacao = 7 AND frequencia_minima = 80 AND criterio_denominador = 'avaliados'
		AND criterio_media_anual = 'nota_arredondada' AND casas_decimais = 1
		AND escala_minima = 0 AND escala_maxima = 10 AND conversao = 'proporcional' AND faixas_conversao = '[]'
		AND media_final = 'simples' AND base_aprovacao = 'exibida' AND permite_reprovacao
		AND falta_justificada_conta AND expressao = 'numero' AND conceitos = '[]'
		AND ajuste_final = 'desligado' AND ajuste_final_limite IS NULL AND alterado_por IS NULL`); n != 5 {
		t.Errorf("perfis com os valores copiados: %d, esperado 5", n)
	}

	travado := func(ano string) bool {
		var em *string
		if err := banco.Pool.QueryRow(ctx, `SELECT travado_em::text FROM perfil_avaliacao WHERE ano_letivo_id = $1`, ano).Scan(&em); err != nil {
			t.Fatalf("travado_em: %v", err)
		}
		return em != nil
	}
	casos := []struct {
		nome string
		ano  string
		quer bool
	}{
		{"avaliação A", c.anoA, true},
		{"avaliação NA", c.anoNA, true},
		{"só NAV", c.anoNAV, false},
		{"sem nada", c.anoVazio, false},
		{"fechamento", c.anoFechado, true},
	}
	for _, k := range casos {
		if got := travado(k.ano); got != k.quer {
			t.Errorf("ano com %s: travado = %v, esperado %v", k.nome, got, k.quer)
		}
	}

	// Instantâneo do fechamento existente (formato 1, contrato M8 3.5).
	var versao *int
	var bruto []byte
	if err := banco.Pool.QueryRow(ctx, `SELECT perfil_versao, perfil_efetivo FROM fechamento WHERE id = $1`,
		c.fechamentoID).Scan(&versao, &bruto); err != nil {
		t.Fatalf("instantâneo: %v", err)
	}
	if versao == nil || *versao != 1 {
		t.Errorf("perfil_versao = %v, esperado 1", versao)
	}
	var obtido map[string]any
	if err := json.Unmarshal(bruto, &obtido); err != nil {
		t.Fatalf("instantâneo inválido: %v", err)
	}
	esperado := map[string]any{
		"formato": float64(1), "escalaMinima": "0", "escalaMaxima": "10", "casas": float64(1),
		"conversao": "proporcional", "faixas": []any{}, "denominador": "avaliados",
		"mediaAnual": "nota_arredondada", "mediaFinal": "simples", "notaAprovacao": "7",
		"baseAprovacao": "exibida", "permiteReprovacao": true, "frequenciaMinima": "80",
		"faltaJustificadaConta": true, "expressao": "numero", "conceitos": []any{},
		"ajuste": "desligado", "limiteAjuste": nil,
	}
	if !reflect.DeepEqual(obtido, esperado) {
		t.Errorf("instantâneo = %s\nesperado  = %v", bruto, esperado)
	}

	// A nota fechada não foi tocada (D-63) e agora cabe numeric(5,2).
	if n := contar(t, banco, `SELECT count(*) FROM nota_fechada WHERE nota = 7.4 AND nota_exata = 7.3684
		AND atingidos = 14 AND avaliados = 19 AND cadastrados = 19`); n != 1 {
		t.Error("nota_fechada alterada pela migração")
	}
	if _, err := banco.Pool.Exec(ctx, `UPDATE nota_fechada SET nota = 99.95`); err != nil {
		t.Errorf("nota_fechada.nota deveria aceitar 99.95: %v", err)
	}
}

// TestMigracao16CasasSempreUma: o perfil copiado usa casas = 1 mesmo quando a escola guardava
// outro valor, porque o cálculo sempre arredondou a uma casa (contrato M8 3.8, passo 3).
func TestMigracao16CasasSempreUma(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	if err := repositorio.MigrarPara(url, 15); err != nil {
		t.Fatalf("down: %v", err)
	}
	semear16(t, banco)
	if err := repositorio.MigrarPara(url, 16); err != nil {
		t.Fatalf("up: %v", err)
	}
	if n := contar(t, banco, `SELECT count(*) FROM perfil_avaliacao WHERE casas_decimais <> 1`); n != 0 {
		t.Errorf("perfis com casas diferente de 1: %d", n)
	}
}

// TestMigracao16DownRecusaDadoQuePerderia: período 5 e nota fechada com 2 casas impedem o down.
func TestMigracao16DownRecusaDadoQuePerderia(t *testing.T) {
	t.Run("periodo 5", func(t *testing.T) {
		banco, url := testebanco.NovoComURL(t)
		if err := repositorio.MigrarPara(url, 16); err != nil {
			t.Fatal(err)
		}
		if _, err := banco.Pool.Exec(context.Background(), `INSERT INTO ano_letivo (ano) VALUES (2030)`); err != nil {
			t.Fatal(err)
		}
		if _, err := banco.Pool.Exec(context.Background(), `INSERT INTO periodo (ano_letivo_id, numero, inicio, fim)
			SELECT id, 5, '2030-10-01', '2030-11-30' FROM ano_letivo`); err != nil {
			t.Fatalf("período 5 deveria caber depois do up: %v", err)
		}
		err := repositorio.Migrar(url, "down")
		if err == nil || !strings.Contains(err.Error(), "período de número 5 ou 6") {
			t.Fatalf("down deveria falhar com mensagem clara sobre o período, veio: %v", err)
		}
	})
	t.Run("nota com duas casas", func(t *testing.T) {
		banco, url := testebanco.NovoComURL(t)
		if err := repositorio.MigrarPara(url, 15); err != nil {
			t.Fatal(err)
		}
		semear16(t, banco)
		if err := repositorio.MigrarPara(url, 16); err != nil {
			t.Fatal(err)
		}
		if _, err := banco.Pool.Exec(context.Background(), `UPDATE nota_fechada SET nota = 7.45`); err != nil {
			t.Fatal(err)
		}
		err := repositorio.Migrar(url, "down")
		if err == nil || !strings.Contains(err.Error(), "mais de uma casa decimal") {
			t.Fatalf("down deveria falhar com mensagem clara sobre a nota, veio: %v", err)
		}
	})
}

// TestMigracao16Restricoes: os CHECK críticos recusam dado inválido e aceitam o válido.
func TestMigracao16Restricoes(t *testing.T) {
	banco := testebanco.Novo(t)
	ctx := context.Background()
	var ano string
	if err := banco.Pool.QueryRow(ctx, `INSERT INTO ano_letivo (ano) VALUES (2031) RETURNING id`).Scan(&ano); err != nil {
		t.Fatal(err)
	}
	var perfil string
	if err := banco.Pool.QueryRow(ctx, `SELECT id FROM perfil_avaliacao WHERE ano_letivo_id = $1`, ano).Scan(&perfil); err == nil {
		t.Fatal("a 000016 não cria perfil para ano novo (isso é do serviço, T9)")
	}
	if err := banco.Pool.QueryRow(ctx, `INSERT INTO perfil_avaliacao (ano_letivo_id) VALUES ($1) RETURNING id`, ano).Scan(&perfil); err != nil {
		t.Fatalf("perfil com os padrões do modelo Brasil: %v", err)
	}

	recusa := func(nome, sql string, args ...any) {
		t.Helper()
		if _, err := banco.Pool.Exec(ctx, sql, args...); err == nil {
			t.Errorf("%s: deveria ser recusado", nome)
		}
	}
	// Segundo perfil no mesmo ano.
	recusa("perfil duplicado no ano", `INSERT INTO perfil_avaliacao (ano_letivo_id) VALUES ($1)`, ano)
	// Cada ano precisa de um perfil próprio; os próximos testes usam UPDATE no perfil existente.
	recusa("tabela com faixas vazias", `UPDATE perfil_avaliacao SET conversao = 'tabela' WHERE id = $1`, perfil)
	recusa("faixas sem tabela", `UPDATE perfil_avaliacao SET faixas_conversao = '[{"percentualDe":0,"nota":1}]' WHERE id = $1`, perfil)
	recusa("limitado sem limite", `UPDATE perfil_avaliacao SET ajuste_final = 'limitado' WHERE id = $1`, perfil)
	recusa("limite sem limitado", `UPDATE perfil_avaliacao SET ajuste_final_limite = 1 WHERE id = $1`, perfil)
	recusa("conceito sem lista", `UPDATE perfil_avaliacao SET expressao = 'conceito' WHERE id = $1`, perfil)
	recusa("aprovação fora da escala", `UPDATE perfil_avaliacao SET nota_aprovacao = 11 WHERE id = $1`, perfil)
	recusa("escala invertida", `UPDATE perfil_avaliacao SET escala_minima = 10 WHERE id = $1`, perfil)
	recusa("escala acima de 100", `UPDATE perfil_avaliacao SET escala_maxima = 101 WHERE id = $1`, perfil)
	recusa("casas 3", `UPDATE perfil_avaliacao SET casas_decimais = 3 WHERE id = $1`, perfil)
	recusa("modelo desconhecido", `UPDATE perfil_avaliacao SET modelo_origem = 'chile' WHERE id = $1`, perfil)
	recusa("faixas não são lista", `UPDATE perfil_avaliacao SET faixas_conversao = '{}' WHERE id = $1`, perfil)
	recusa("versão zero", `UPDATE perfil_avaliacao SET versao = 0 WHERE id = $1`, perfil)
	recusa("frequência acima de 100", `UPDATE perfil_avaliacao SET frequencia_minima = 100.5 WHERE id = $1`, perfil)

	// Combinações válidas.
	if _, err := banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET escala_minima = 1, escala_maxima = 5, nota_aprovacao = 3,
		conversao = 'tabela', faixas_conversao = '[{"percentualDe":0,"nota":1},{"percentualDe":60,"nota":3}]',
		expressao = 'numero_e_conceito', conceitos = '[{"notaDe":1,"rotulo":"Básico"}]',
		ajuste_final = 'limitado', ajuste_final_limite = 0.5 WHERE id = $1`, perfil); err != nil {
		t.Errorf("perfil Paraguai-like deveria ser aceito: %v", err)
	}

	// Ajuste por série.
	recusa("ajuste por série sem nenhum item", `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate)
		VALUES ($1, '1º ciclo', 'fundamental', 1, 3)`, perfil)
	recusa("série com ano_ate menor", `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, nota_aprovacao)
		VALUES ($1, 'x', 'fundamental', 3, 1, 5)`, perfil)
	recusa("série com ano_ate 10", `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, nota_aprovacao)
		VALUES ($1, 'x', 'fundamental', 1, 10, 5)`, perfil)
	recusa("série com nível desconhecido", `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, nota_aprovacao)
		VALUES ($1, 'x', 'superior', 1, 3, 5)`, perfil)
	recusa("série com limitado sem limite", `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, ajuste_final)
		VALUES ($1, 'x', 'fundamental', 1, 3, 'limitado')`, perfil)
	recusa("série com limite sem ajuste", `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, nota_aprovacao, ajuste_final_limite)
		VALUES ($1, 'x', 'fundamental', 1, 3, 5, 1)`, perfil)
	if _, err := banco.Pool.Exec(ctx, `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, permite_reprovacao)
		VALUES ($1, '1º ciclo', 'fundamental', 1, 3, false)`, perfil); err != nil {
		t.Fatalf("ajuste por série válido: %v", err)
	}
	recusa("nome de série repetido (sem distinguir caixa)", `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, permite_reprovacao)
		VALUES ($1, '1º CICLO', 'fundamental', 4, 6, false)`, perfil)

	// Período: 6 aceito, 7 recusado, peso inválido recusado.
	periodo := func(n int, peso string) error {
		_, err := banco.Pool.Exec(ctx, `INSERT INTO periodo (ano_letivo_id, numero, inicio, fim, peso)
			VALUES ($1, $2, '2031-01-01', '2031-02-01', $3::numeric)`, ano, n, peso)
		return err
	}
	if err := periodo(6, "2.5"); err != nil {
		t.Errorf("período 6 com peso 2,5 deveria ser aceito: %v", err)
	}
	if err := periodo(7, "1"); err == nil {
		t.Error("período 7 deveria ser recusado")
	}
	if err := periodo(5, "0"); err == nil {
		t.Error("peso 0 deveria ser recusado")
	}
	if err := periodo(5, "10.5"); err == nil {
		t.Error("peso acima de 10 deveria ser recusado")
	}
	if n := contar(t, banco, `SELECT count(*) FROM periodo WHERE ano_letivo_id = $1 AND numero = 6 AND peso = 2.5`, ano); n != 1 {
		t.Error("peso não gravado")
	}

	// Série da turma: nível e ano andam juntos.
	var usuario string
	if err := banco.Pool.QueryRow(ctx, `INSERT INTO usuario (nome, email, senha_hash, perfil)
		VALUES ('R', 'r@escola.br', 'x', 'professor') RETURNING id`).Scan(&usuario); err != nil {
		t.Fatal(err)
	}
	turma := func(nome string, nivel, anoSerie any) error {
		_, err := banco.Pool.Exec(ctx, `INSERT INTO turma (ano_letivo_id, nome, turno, regente_id, nivel_ensino, ano_serie)
			VALUES ($1, $2, 'manha', $3, $4, $5)`, ano, nome, usuario, nivel, anoSerie)
		return err
	}
	if err := turma("sem série", nil, nil); err != nil {
		t.Errorf("turma sem série deveria ser aceita: %v", err)
	}
	if err := turma("4º ano", "fundamental", 4); err != nil {
		t.Errorf("turma com série deveria ser aceita: %v", err)
	}
	if err := turma("só nível", "fundamental", nil); err == nil {
		t.Error("nível sem ano deveria ser recusado")
	}
	if err := turma("só ano", nil, 4); err == nil {
		t.Error("ano sem nível deveria ser recusado")
	}
	if err := turma("ano 10", "medio", 10); err == nil {
		t.Error("ano 10 deveria ser recusado")
	}

	// Ajuste da nota final: justificativa em branco recusada; uma linha por aluno × disciplina.
	var td, aluno string
	if err := banco.Pool.QueryRow(ctx, `INSERT INTO turma_disciplina (turma_id, disciplina_id)
		SELECT t.id, d.id FROM turma t, disciplina d WHERE t.nome = '4º ano' LIMIT 1 RETURNING id`).Scan(&td); err != nil {
		t.Fatal(err)
	}
	if err := banco.Pool.QueryRow(ctx, `INSERT INTO aluno (turma_id, numero, nome, data_nascimento)
		SELECT id, 1, 'A', '2016-01-01' FROM turma WHERE nome = '4º ano' RETURNING id`).Scan(&aluno); err != nil {
		t.Fatal(err)
	}
	ajuste := func(just string) error {
		_, err := banco.Pool.Exec(ctx, `INSERT INTO nota_final_ajuste (turma_disciplina_id, aluno_id, nota, nota_calculada, justificativa, ajustado_por, ajustado_em)
			VALUES ($1, $2, 6, 5.5, $3, $4, now())`, td, aluno, just, usuario)
		return err
	}
	if err := ajuste("   "); err == nil {
		t.Error("justificativa em branco deveria ser recusada")
	}
	if err := ajuste("Recuperou o conteúdo"); err != nil {
		t.Errorf("ajuste válido: %v", err)
	}
	if err := ajuste("Outra"); err == nil {
		t.Error("segundo ajuste do mesmo aluno × disciplina deveria ser recusado")
	}
}
