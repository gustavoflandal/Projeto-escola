package testebanco_test

import (
	"context"
	"math/big"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"alcance/internal/repositorio"
	"alcance/internal/servico/calculo"
	"alcance/internal/testebanco"
)

// Testes da migração 000019 (M9a, contrato do M9, 4.1; CT-M9-40).

// cenario19 é uma turma com um vínculo, um período, um aluno e um fechamento, para os testes da 000019.
type cenario19 struct {
	usuario, ano, periodo, turma, td, aluno, fechamento string
}

// semear19 cria o cenário no esquema atual. O perfil do ano só é criado quando comPerfil.
func semear19(t *testing.T, banco *repositorio.Banco, comPerfil bool) cenario19 {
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
	var c cenario19
	c.usuario = q(`INSERT INTO usuario (nome, email, senha_hash, perfil) VALUES ('Prof', 'prof19@escola.br', 'x', 'professor') RETURNING id`)
	c.ano = q(`INSERT INTO ano_letivo (ano) VALUES (2031) RETURNING id`)
	c.periodo = q(`INSERT INTO periodo (ano_letivo_id, numero, inicio, fim) VALUES ($1, 1, '2031-02-01', '2031-04-30') RETURNING id`, c.ano)
	c.turma = q(`INSERT INTO turma (ano_letivo_id, nome, turno, regente_id) VALUES ($1, '8ºA', 'manha', $2) RETURNING id`, c.ano, c.usuario)
	disc := q(`INSERT INTO disciplina (nome) VALUES ('Ciências M9') RETURNING id`)
	c.td = q(`INSERT INTO turma_disciplina (turma_id, disciplina_id) VALUES ($1, $2) RETURNING id`, c.turma, disc)
	c.aluno = q(`INSERT INTO aluno (turma_id, numero, nome, data_nascimento) VALUES ($1, 1, 'Aluno', '2017-01-01') RETURNING id`, c.turma)
	c.fechamento = q(`INSERT INTO fechamento (turma_disciplina_id, periodo_id, fechado_por, fechado_em, perfil_versao, perfil_efetivo)
		VALUES ($1, $2, $3, now(), 1, '{}') RETURNING id`, c.td, c.periodo, c.usuario)
	if comPerfil {
		if _, err := banco.Pool.Exec(ctx, `INSERT INTO perfil_avaliacao (ano_letivo_id) VALUES ($1)`, c.ano); err != nil {
			t.Fatalf("semear perfil: %v", err)
		}
	}
	return c
}

// paraVersao19 leva o esquema à 000019: a 000020 (recuperação e exame) vem depois, e o down testado aqui é o da 000019.
func paraVersao19(t *testing.T, url string) {
	t.Helper()
	if err := repositorio.MigrarPara(url, 19); err != nil {
		t.Fatalf("para 19: %v", err)
	}
}

func conferirEsquema19(t *testing.T, banco *repositorio.Banco) {
	t.Helper()
	for _, tb := range []string{"modalidade_periodo", "instrumento", "nota_lancada"} {
		if !existeTabela(t, banco, tb) {
			t.Errorf("tabela %s ausente", tb)
		}
	}
	colunas := map[string][]string{
		"perfil_avaliacao": {"modalidades", "modalidade_padrao", "mista_peso_objetivos", "mista_peso_notas"},
		"nota_fechada": {"modalidade", "peso_objetivos", "peso_notas", "notas_numerador", "notas_denominador",
			"instrumentos_avaliados"},
		"nota_lancada": {"valor", "ausente", "dispensado"},
	}
	for tb, cols := range colunas {
		for _, c := range cols {
			if !existeColuna(t, banco, tb, c) {
				t.Errorf("coluna %s.%s ausente", tb, c)
			}
		}
	}
	for _, c := range []string{"modalidade", "peso_objetivos", "peso_notas"} {
		if existeColuna(t, banco, "turma_disciplina", c) {
			t.Errorf("turma_disciplina.%s deveria ter saído na 000019", c)
		}
	}
	for _, g := range []string{"tg_nota_ate_o_maximo", "tg_instrumento_maximo_ate_a_nota"} {
		// Restrito ao esquema do teste: os testes em paralelo criam o mesmo gatilho nos esquemas deles.
		if contar(t, banco, `SELECT count(*) FROM pg_trigger tg
			JOIN pg_class c ON c.oid = tg.tgrelid JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = current_schema() AND tg.tgname = $1 AND NOT tg.tgisinternal`, g) != 1 {
			t.Errorf("gatilho %s ausente", g)
		}
	}
	// A fração é numeric sem precisão (CT-M9-40): sem limite de dígitos.
	var precisao *int
	if err := banco.Pool.QueryRow(context.Background(), `SELECT numeric_precision FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'nota_fechada' AND column_name = 'notas_denominador'`).Scan(&precisao); err != nil {
		t.Fatal(err)
	}
	if precisao != nil {
		t.Errorf("notas_denominador deveria ser numeric sem precisão, tem %d", *precisao)
	}
}

func conferirEsquema19Ausente(t *testing.T, banco *repositorio.Banco) {
	t.Helper()
	for _, tb := range []string{"modalidade_periodo", "instrumento", "nota_lancada"} {
		if existeTabela(t, banco, tb) {
			t.Errorf("depois do down, %s não deveria existir", tb)
		}
	}
	for tb, cols := range map[string][]string{
		"perfil_avaliacao": {"modalidades", "modalidade_padrao", "mista_peso_objetivos", "mista_peso_notas"},
		"nota_fechada":     {"modalidade", "notas_numerador", "notas_denominador", "instrumentos_avaliados"},
	} {
		for _, c := range cols {
			if existeColuna(t, banco, tb, c) {
				t.Errorf("depois do down, %s.%s não deveria existir", tb, c)
			}
		}
	}
	for _, c := range []string{"modalidade", "peso_objetivos", "peso_notas"} {
		if !existeColuna(t, banco, "turma_disciplina", c) {
			t.Errorf("depois do down, turma_disciplina.%s deveria voltar", c)
		}
	}
	if contar(t, banco, `SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = current_schema() AND p.proname IN ('nota_ate_o_maximo', 'instrumento_maximo_ate_a_nota')`) != 0 {
		t.Error("o down deveria remover as funções dos gatilhos")
	}
}

// TestMigracao19Reversivel: up, down e up. O down devolve o esquema da 000018 (com as colunas do M1 em
// turma_disciplina) e o up preenche o que já existe com o padrão: perfil com as três modalidades e padrão
// "objetivos", nota fechada "objetivos" sem fração e sem instrumento.
func TestMigracao19Reversivel(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	// A 000020 (recuperação e exame) vem depois: o teste olha o esquema da 000019.
	if err := repositorio.MigrarPara(url, 19); err != nil {
		t.Fatalf("para 19: %v", err)
	}
	conferirEsquema19(t, banco)

	if err := repositorio.Migrar(url, "down"); err != nil {
		t.Fatalf("down: %v", err)
	}
	conferirEsquema19Ausente(t, banco)
	conferirEsquema18(t, banco) // o esquema anterior continua inteiro

	// A turma_disciplina do M1 só aceita "objetivos".
	c := semear19(t, banco, true)
	if _, err := banco.Pool.Exec(context.Background(), `UPDATE turma_disciplina SET modalidade = 'notas' WHERE id = $1`, c.td); err == nil {
		t.Error("o down deveria recriar a restrição modalidade = 'objetivos'")
	}
	if _, err := banco.Pool.Exec(context.Background(), `INSERT INTO nota_fechada
		(fechamento_id, aluno_id, nota, nota_exata, atingidos, avaliados, cadastrados, criterio_denominador)
		VALUES ($1, $2, 7.0, 7.0, 7, 10, 10, 'cadastrados')`, c.fechamento, c.aluno); err != nil {
		t.Fatal(err)
	}

	if err := repositorio.MigrarPara(url, 19); err != nil {
		t.Fatalf("up: %v", err)
	}
	conferirEsquema19(t, banco)

	var modalidade string
	var instrumentos int
	var numerador *string
	if err := banco.Pool.QueryRow(context.Background(), `SELECT modalidade::text, instrumentos_avaliados, notas_numerador::text
		FROM nota_fechada WHERE fechamento_id = $1`, c.fechamento).Scan(&modalidade, &instrumentos, &numerador); err != nil {
		t.Fatal(err)
	}
	if modalidade != "objetivos" || instrumentos != 0 || numerador != nil {
		t.Errorf("nota fechada existente: %s %d %v", modalidade, instrumentos, numerador)
	}
	var permitidas, padrao, po, pn string
	if err := banco.Pool.QueryRow(context.Background(), `SELECT modalidades::text, modalidade_padrao::text,
		mista_peso_objetivos::text, mista_peso_notas::text FROM perfil_avaliacao WHERE ano_letivo_id = $1`, c.ano).Scan(&permitidas, &padrao, &po, &pn); err != nil {
		t.Fatal(err)
	}
	if permitidas != "{objetivos,notas,mista}" || padrao != "objetivos" || po != "0.50" || pn != "0.50" {
		t.Errorf("perfil existente: %s %s %s %s", permitidas, padrao, po, pn)
	}
}

// TestMigracao19DownRecusaDadoQuePerderia: o down recusa, com mensagem clara, o que perderia dado.
func TestMigracao19DownRecusaDadoQuePerderia(t *testing.T) {
	casos := []struct {
		nome string
		sql  string                  // parametrizado ($1..): os argumentos vêm de args
		args func(c cenario19) []any // o que o SQL usa do cenário
		quer string
	}{
		{"instrumento", `INSERT INTO instrumento (turma_disciplina_id, periodo_id, tipo, descricao, peso, valor_maximo, data, politica_ausencia, criado_por)
			VALUES ($1, $2, 'prova', 'Prova 1', 1.0, 10, '2031-03-01', 'fora', $3)`,
			func(c cenario19) []any { return []any{c.td, c.periodo, c.usuario} }, "há instrumento"},
		{"modalidade diferente de objetivos", `INSERT INTO modalidade_periodo (turma_disciplina_id, periodo_id, modalidade, alterado_por)
			VALUES ($1, $2, 'notas', $3)`,
			func(c cenario19) []any { return []any{c.td, c.periodo, c.usuario} }, "modalidade diferente de objetivos"},
		{"padrão do perfil diferente de objetivos", `UPDATE perfil_avaliacao SET modalidade_padrao = 'notas' WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "modalidade padrão diferente de objetivos"},
		{"pesos padrão da mista diferentes de 0,5", `UPDATE perfil_avaliacao SET mista_peso_objetivos = 0.30, mista_peso_notas = 0.70
			WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "pesos padrão da mista"},
		{"modalidades permitidas diferentes do padrão", `UPDATE perfil_avaliacao SET modalidades = '{objetivos}' WHERE ano_letivo_id = $1`,
			func(c cenario19) []any { return []any{c.ano} }, "modalidades permitidas diferentes do padrão"},
		{"nota fechada por notas", `INSERT INTO nota_fechada (fechamento_id, aluno_id, atingidos, avaliados, cadastrados, criterio_denominador, modalidade)
			VALUES ($1, $2, 0, 0, 0, 'cadastrados', 'notas')`,
			func(c cenario19) []any { return []any{c.fechamento, c.aluno} }, "nota fechada com modalidade"},
	}
	for _, c := range casos {
		t.Run("CT-M9-40 "+c.nome, func(t *testing.T) {
			banco, url := testebanco.NovoComURL(t)
			paraVersao19(t, url)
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

	t.Run("CT-M9-40 nota lançada", func(t *testing.T) {
		banco, url := testebanco.NovoComURL(t)
		paraVersao19(t, url)
		s := semear19(t, banco, true)
		ctx := context.Background()
		var instr string
		if err := banco.Pool.QueryRow(ctx, `INSERT INTO instrumento (turma_disciplina_id, periodo_id, tipo, descricao, peso, valor_maximo, data, politica_ausencia, criado_por)
			VALUES ($1, $2, 'prova', 'Prova 1', 1.0, 10, '2031-03-01', 'fora', $3) RETURNING id`, s.td, s.periodo, s.usuario).Scan(&instr); err != nil {
			t.Fatal(err)
		}
		if _, err := banco.Pool.Exec(ctx, `INSERT INTO nota_lancada (instrumento_id, aluno_id, valor, lancado_por) VALUES ($1, $2, 7.5, $3)`,
			instr, s.aluno, s.usuario); err != nil {
			t.Fatal(err)
		}
		// O instrumento sozinho já impede o down; a nota lançada fica sob o mesmo guarda.
		if err := repositorio.Migrar(url, "down"); err == nil {
			t.Fatal("o down deveria recusar com nota lançada")
		}
	})

	t.Run("CT-M9-40 a linha de objetivos não impede o down", func(t *testing.T) {
		banco, url := testebanco.NovoComURL(t)
		paraVersao19(t, url)
		s := semear19(t, banco, true)
		if _, err := banco.Pool.Exec(context.Background(), `INSERT INTO modalidade_periodo (turma_disciplina_id, periodo_id, modalidade, alterado_por)
			VALUES ($1, $2, 'objetivos', $3)`, s.td, s.periodo, s.usuario); err != nil {
			t.Fatal(err)
		}
		if err := repositorio.Migrar(url, "down"); err != nil {
			t.Fatalf("down: %v", err)
		}
		conferirEsquema19Ausente(t, banco)
	})
}

// TestMigracao19Restricoes: os CHECK e os gatilhos recusam o inválido e aceitam o válido. Cada caso roda
// numa transação desfeita no fim.
func TestMigracao19Restricoes(t *testing.T) {
	banco := testebanco.Novo(t)
	s := semear19(t, banco, true)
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
	confere := func(t *testing.T, err error, quer string) {
		t.Helper()
		if quer == "" && err != nil {
			t.Errorf("deveria aceitar: %v", err)
		}
		if quer != "" && (err == nil || !strings.Contains(err.Error(), quer)) {
			t.Errorf("esperava violação de %s, veio: %v", quer, err)
		}
	}

	t.Run("modalidade_periodo", func(t *testing.T) {
		casos := []struct{ nome, modalidade, po, pn, quer string }{
			{"CT-M9-40 notas sem pesos", "notas", "NULL", "NULL", ""},
			{"CT-M9-40 objetivos sem pesos", "objetivos", "NULL", "NULL", ""},
			{"CT-M9-40 mista 0,5 e 0,5", "mista", "0.5", "0.5", ""},
			{"CT-M9-40 mista 0,01 e 0,99", "mista", "0.01", "0.99", ""},
			{"CT-M9-40 mista sem pesos", "mista", "NULL", "NULL", "ck_modalidade_periodo_pesos"},
			{"CT-M9-40 notas com pesos", "notas", "0.5", "0.5", "ck_modalidade_periodo_pesos"},
			{"CT-M9-40 mista 0,6 e 0,6", "mista", "0.6", "0.6", "ck_modalidade_periodo_pesos"},
			{"CT-M9-40 mista 0 e 1", "mista", "0", "1", "ck_modalidade_periodo_pesos"},
			{"CT-M9-40 mista só um peso", "mista", "0.5", "NULL", "ck_modalidade_periodo_pesos"},
		}
		for _, k := range casos {
			t.Run(k.nome, func(t *testing.T) {
				comTx(t, func(exec func(string, ...any) error) {
					confere(t, exec(`INSERT INTO modalidade_periodo (turma_disciplina_id, periodo_id, modalidade, peso_objetivos, peso_notas, alterado_por)
						VALUES ($1, $2, $3, $4, $5, $6)`, s.td, s.periodo, k.modalidade, nuloSeNULL(k.po), nuloSeNULL(k.pn), s.usuario), k.quer)
				})
			})
		}
		t.Run("CT-M9-40 uma linha por vínculo e período", func(t *testing.T) {
			comTx(t, func(exec func(string, ...any) error) {
				ins := `INSERT INTO modalidade_periodo (turma_disciplina_id, periodo_id, modalidade, alterado_por) VALUES ($1, $2, 'notas', $3)`
				confere(t, exec(ins, s.td, s.periodo, s.usuario), "")
				confere(t, exec(ins, s.td, s.periodo, s.usuario), "uq_modalidade_periodo")
			})
		})
	})

	novoInstrumento := func(exec func(string, ...any) error, tipo, descricao, peso, maximo, politica string) error {
		return exec(`INSERT INTO instrumento (turma_disciplina_id, periodo_id, tipo, descricao, peso, valor_maximo, data, politica_ausencia, criado_por)
			VALUES ($1, $2, $3, $4, $5, $6, '2031-03-01', $7, $8)`, s.td, s.periodo, tipo, descricao, peso, maximo, politica, s.usuario)
	}
	t.Run("instrumento", func(t *testing.T) {
		casos := []struct{ nome, tipo, descricao, peso, maximo, politica, quer string }{
			{"CT-M9-40 válido", "prova", "Prova 1", "1.0", "10", "fora", ""},
			{"CT-M9-40 peso mínimo e máximo máximo", "projeto", "Projeto", "0.1", "1000", "zero", ""},
			{"CT-M9-40 peso 10", "outro", "Outro", "10.0", "0.01", "fora", ""},
			{"CT-M9-40 tipo inexistente", "oral", "Rec", "1.0", "10", "fora", "ck_instrumento_tipo"},
			{"CT-M9-40 descrição só com espaços", "prova", "   ", "1.0", "10", "fora", "ck_instrumento_descricao"},
			{"CT-M9-40 peso 0", "prova", "P", "0.0", "10", "fora", "ck_instrumento_peso"},
			{"CT-M9-40 peso 10,1", "prova", "P", "10.1", "10", "fora", "ck_instrumento_peso"},
			{"CT-M9-40 máximo 0", "prova", "P", "1.0", "0", "fora", "ck_instrumento_valor_maximo"},
			{"CT-M9-40 máximo 1000,01", "prova", "P", "1.0", "1000.01", "fora", "ck_instrumento_valor_maximo"},
			{"CT-M9-40 política inválida", "prova", "P", "1.0", "10", "meia", "ck_instrumento_politica"},
		}
		for _, k := range casos {
			t.Run(k.nome, func(t *testing.T) {
				comTx(t, func(exec func(string, ...any) error) {
					confere(t, novoInstrumento(exec, k.tipo, k.descricao, k.peso, k.maximo, k.politica), k.quer)
				})
			})
		}
	})

	t.Run("nota_lancada", func(t *testing.T) {
		casos := []struct{ nome, valor, ausente, dispensado, quer string }{
			{"CT-M9-40 só valor", "7.5", "false", "false", ""},
			{"CT-M9-40 valor zero", "0", "false", "false", ""},
			{"CT-M9-40 valor igual ao máximo", "10", "false", "false", ""},
			{"CT-M9-40 só ausente", "NULL", "true", "false", ""},
			{"CT-M9-40 só dispensado", "NULL", "false", "true", ""},
			{"CT-M9-40 nada", "NULL", "false", "false", "ck_nota_lancada_situacao"},
			{"CT-M9-40 valor e ausente", "7.5", "true", "false", "ck_nota_lancada_situacao"},
			{"CT-M9-40 valor e dispensado", "7.5", "false", "true", "ck_nota_lancada_situacao"},
			{"CT-M9-40 ausente e dispensado", "NULL", "true", "true", "ck_nota_lancada_situacao"},
			{"CT-M9-40 valor negativo", "-1", "false", "false", "ck_nota_lancada_valor"},
			{"CT-M9-40 gatilho: valor acima do máximo", "10.01", "false", "false", "acima do valor máximo"},
		}
		for _, k := range casos {
			t.Run(k.nome, func(t *testing.T) {
				comTx(t, func(exec func(string, ...any) error) {
					if err := novoInstrumento(exec, "prova", "Prova", "1.0", "10", "fora"); err != nil {
						t.Fatal(err)
					}
					confere(t, exec(`INSERT INTO nota_lancada (instrumento_id, aluno_id, valor, ausente, dispensado, lancado_por)
						SELECT id, $1, $2::numeric, $3::boolean, $4::boolean, $5 FROM instrumento WHERE turma_disciplina_id = $6`,
						s.aluno, nuloSeNULL(k.valor), k.ausente == "true", k.dispensado == "true", s.usuario, s.td), k.quer)
				})
			})
		}
		t.Run("CT-M9-40 gatilho: UPDATE do valor acima do máximo", func(t *testing.T) {
			comTx(t, func(exec func(string, ...any) error) {
				if err := novoInstrumento(exec, "prova", "Prova", "1.0", "10", "fora"); err != nil {
					t.Fatal(err)
				}
				if err := exec(`INSERT INTO nota_lancada (instrumento_id, aluno_id, valor, lancado_por)
					SELECT id, $1, 9, $2 FROM instrumento`, s.aluno, s.usuario); err != nil {
					t.Fatal(err)
				}
				confere(t, exec(`UPDATE nota_lancada SET valor = 11`), "acima do valor máximo")
			})
		})
		t.Run("CT-M9-40 gatilho: reduzir o máximo abaixo de uma nota", func(t *testing.T) {
			comNota := func(t *testing.T, fn func(exec func(string, ...any) error)) {
				comTx(t, func(exec func(string, ...any) error) {
					if err := novoInstrumento(exec, "prova", "Prova", "1.0", "10", "fora"); err != nil {
						t.Fatal(err)
					}
					if err := exec(`INSERT INTO nota_lancada (instrumento_id, aluno_id, valor, lancado_por)
						SELECT id, $1, 9, $2 FROM instrumento`, s.aluno, s.usuario); err != nil {
						t.Fatal(err)
					}
					fn(exec)
				})
			}
			comNota(t, func(exec func(string, ...any) error) {
				confere(t, exec(`UPDATE instrumento SET valor_maximo = 8`), "abaixo de uma nota lançada")
			})
			comNota(t, func(exec func(string, ...any) error) {
				confere(t, exec(`UPDATE instrumento SET valor_maximo = 9`), "")
			})
			comNota(t, func(exec func(string, ...any) error) {
				confere(t, exec(`UPDATE instrumento SET valor_maximo = 20`), "")
			})
		})
		t.Run("CT-M9-40 uma situação por instrumento e aluno", func(t *testing.T) {
			comTx(t, func(exec func(string, ...any) error) {
				if err := novoInstrumento(exec, "prova", "Prova", "1.0", "10", "fora"); err != nil {
					t.Fatal(err)
				}
				ins := `INSERT INTO nota_lancada (instrumento_id, aluno_id, ausente, lancado_por) SELECT id, $1, true, $2 FROM instrumento`
				confere(t, exec(ins, s.aluno, s.usuario), "")
				confere(t, exec(ins, s.aluno, s.usuario), "uq_nota_lancada")
			})
		})
	})

	t.Run("perfil_avaliacao", func(t *testing.T) {
		casos := []struct {
			nome string
			set  []par
			quer string
		}{
			{"CT-M9-40 só uma modalidade permitida", []par{{"modalidades", "{objetivos}", "modalidade_avaliacao[]"}}, ""},
			{"CT-M9-40 padrão mista com a mista permitida", []par{{"modalidade_padrao", "mista", ""}}, ""},
			{"CT-M9-40 pesos 0,3 e 0,7", []par{{"mista_peso_objetivos", "0.3", ""}, {"mista_peso_notas", "0.7", ""}}, ""},
			{"CT-M9-40 nenhuma modalidade", []par{{"modalidades", "{}", "modalidade_avaliacao[]"}}, "ck_perfil_modalidade"},
			{"CT-M9-40 padrão fora das permitidas", []par{{"modalidades", "{objetivos}", "modalidade_avaliacao[]"}, {"modalidade_padrao", "notas", ""}}, "ck_perfil_modalidade_padrao"},
			{"CT-M9-40 pesos 0,6 e 0,6", []par{{"mista_peso_objetivos", "0.6", ""}, {"mista_peso_notas", "0.6", ""}}, "ck_perfil_mista_pesos"},
			{"CT-M9-40 peso 0", []par{{"mista_peso_objetivos", "0", ""}, {"mista_peso_notas", "1", ""}}, "ck_perfil_mista_pesos"},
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

	t.Run("nota_fechada", func(t *testing.T) {
		const (
			mod = "modalidade"
			num = "notas_numerador"
			den = "notas_denominador"
			ins = "instrumentos_avaliados"
			pob = "peso_objetivos"
			pno = "peso_notas"
		)
		casos := []struct {
			nome    string
			valores []par
			quer    string
		}{
			{"CT-M9-40 por notas com fração e 3 instrumentos", []par{{mod, "notas", ""}, {num, "31", ""}, {den, "50", ""}, {ins, "3", ""}}, ""},
			{"CT-M9-40 por notas sem fração e sem instrumento", []par{{mod, "notas", ""}}, ""},
			{"CT-M9-40 mista com pesos e fração", []par{{mod, "mista", ""}, {pob, "0.5", ""}, {pno, "0.5", ""}, {num, "5", ""}, {den, "8", ""}, {ins, "1", ""}}, ""},
			{"CT-M9-40 mista reduzida: fração nula e zero instrumentos", []par{{mod, "mista", ""}, {pob, "0.5", ""}, {pno, "0.5", ""}}, ""},
			{"CT-M9-40 fração zero é válida", []par{{mod, "notas", ""}, {num, "0", ""}, {den, "1", ""}, {ins, "1", ""}}, ""},
			{"CT-M9-40 numerador fracionário", []par{{mod, "notas", ""}, {num, "1.5", ""}, {den, "4", ""}, {ins, "1", ""}}, "ck_nota_fechada_fracao"},
			{"CT-M9-40 denominador fracionário", []par{{mod, "notas", ""}, {num, "1", ""}, {den, "4.5", ""}, {ins, "1", ""}}, "ck_nota_fechada_fracao"},
			{"CT-M9-40 denominador zero", []par{{mod, "notas", ""}, {num, "0", ""}, {den, "0", ""}, {ins, "1", ""}}, "ck_nota_fechada_fracao"},
			{"CT-M9-40 numerador negativo", []par{{mod, "notas", ""}, {num, "-1", ""}, {den, "4", ""}, {ins, "1", ""}}, "ck_nota_fechada_fracao"},
			{"CT-M9-40 numerador maior que o denominador", []par{{mod, "notas", ""}, {num, "5", ""}, {den, "4", ""}, {ins, "1", ""}}, "ck_nota_fechada_fracao"},
			{"CT-M9-40 só o numerador", []par{{mod, "notas", ""}, {num, "1", ""}, {ins, "1", ""}}, "ck_nota_fechada_fracao"},
			{"CT-M9-40 fração nula com instrumento avaliado", []par{{mod, "notas", ""}, {ins, "2", ""}}, "ck_nota_fechada_fracao_instrumentos"},
			{"CT-M9-40 fração com zero instrumento", []par{{mod, "notas", ""}, {num, "1", ""}, {den, "2", ""}}, "ck_nota_fechada_fracao_instrumentos"},
			{"CT-M9-40 instrumentos negativos", []par{{mod, "notas", ""}, {num, "1", ""}, {den, "2", ""}, {ins, "-1", ""}}, "ck_nota_fechada_instrumentos"},
			{"CT-M9-40 objetivos com fração", []par{{mod, "objetivos", ""}, {num, "1", ""}, {den, "2", ""}, {ins, "1", ""}}, "ck_nota_fechada_objetivos_sem_notas"},
			{"CT-M9-40 mista sem pesos", []par{{mod, "mista", ""}}, "ck_nota_fechada_pesos"},
			{"CT-M9-40 notas com pesos", []par{{mod, "notas", ""}, {pob, "0.5", ""}, {pno, "0.5", ""}}, "ck_nota_fechada_pesos"},
			{"CT-M9-40 pesos que não somam 1", []par{{mod, "mista", ""}, {pob, "0.6", ""}, {pno, "0.6", ""}}, "ck_nota_fechada_pesos"},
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

// par é uma coluna, o valor (texto, convertido pelo servidor) e o tipo para o cast, quando o servidor
// não o infere. Os nomes de coluna são constantes dos testes, e passam por pgx.Identifier mesmo assim.
type par struct{ coluna, valor, tipo string }

func marca(p par, n int) string {
	m := "$" + strconv.Itoa(n)
	if p.tipo != "" {
		m += "::" + p.tipo
	}
	return m
}

// montarAtribuicoes monta "col = $1, col2 = $2" (SET) com os valores como parâmetros.
func montarAtribuicoes(ps []par) (string, []any) {
	var partes []string
	var args []any
	for i, p := range ps {
		partes = append(partes, pgx.Identifier{p.coluna}.Sanitize()+" = "+marca(p, i+1))
		args = append(args, p.valor)
	}
	return strings.Join(partes, ", "), args
}

// montarInsercao devolve a lista de colunas, a de marcas e os argumentos; os parâmetros começam depois de jaUsados.
func montarInsercao(ps []par, jaUsados int) (colunas, marcas string, args []any) {
	var cs, ms []string
	for i, p := range ps {
		cs = append(cs, pgx.Identifier{p.coluna}.Sanitize())
		ms = append(ms, marca(p, jaUsados+i+1))
		args = append(args, p.valor)
	}
	return strings.Join(cs, ", "), strings.Join(ms, ", "), args
}

// nuloSeNULL converte o texto "NULL" dos casos em nil (NULL do banco).
func nuloSeNULL(v string) any {
	if v == "NULL" {
		return nil
	}
	return v
}

// primosAte devolve, em ordem decrescente, os n maiores primos não maiores que limite.
func primosAte(limite int64, n int) []int64 {
	var ps []int64
	for v := limite; len(ps) < n; v-- {
		if big.NewInt(v).ProbablyPrime(20) {
			ps = append(ps, v)
		}
	}
	return ps
}

// TestMigracao19FracaoGrande (CT-M9-40): a fração de P_notas com o mmc de 12 máximos primos grava em
// nota_fechada e volta igual. Com numeric(40,0) o INSERT estouraria e o período não fecharia.
func TestMigracao19FracaoGrande(t *testing.T) {
	// 12 máximos primos inteiros até 1000: denominador de cerca de 37 dígitos.
	inteiros := []int64{997, 991, 983, 977, 971, 967, 953, 947, 941, 937, 929, 919}
	// 12 máximos de 2 casas cujos centésimos são primos distintos perto de 100.000: cerca de 61 dígitos.
	var duasCasas []string
	for _, p := range primosAte(100000, 12) {
		duasCasas = append(duasCasas, new(big.Rat).SetFrac64(p, 100).FloatString(2))
	}
	var maximosInteiros []string
	for _, m := range inteiros {
		maximosInteiros = append(maximosInteiros, big.NewInt(m).String())
	}

	casos := []struct {
		nome       string
		maximos    []string
		valor      string // o valor lançado em cada instrumento
		minDigitos int
	}{
		{"CT-M9-40 12 máximos primos inteiros (37 dígitos)", maximosInteiros, "1", 36},
		{"CT-M9-40 12 máximos de 2 casas com centésimos primos (61 dígitos)", duasCasas, "0.01", 60},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			banco := testebanco.Novo(t)
			s := semear19(t, banco, false)

			var is []calculo.Instrumento
			for _, m := range k.maximos {
				v, mx := dec19(k.valor), dec19(m)
				is = append(is, calculo.Instrumento{Peso: dec19("1"), ValorMaximo: mx, Ausencia: calculo.AusenciaFora, Aplicado: true,
					Lancamento: calculo.Lancamento{Valor: &v}})
			}
			pn := calculo.PercentualInstrumentos(is, calculo.PerfilEfetivo{})
			num, den := calculo.FracaoCongelada(pn.Valor)
			if len(den.String()) < k.minDigitos {
				t.Fatalf("o denominador deveria ter ao menos %d dígitos, tem %d", k.minDigitos, len(den.String()))
			}

			ctx := context.Background()
			if _, err := banco.Pool.Exec(ctx, `INSERT INTO nota_fechada (fechamento_id, aluno_id, atingidos, avaliados, cadastrados,
				criterio_denominador, modalidade, notas_numerador, notas_denominador, instrumentos_avaliados)
				VALUES ($1, $2, 0, 0, 0, 'cadastrados', 'notas', $3::numeric, $4::numeric, $5)`,
				s.fechamento, s.aluno, num.String(), den.String(), len(is)); err != nil {
				t.Fatalf("gravar a fração de %d dígitos: %v", len(den.String()), err)
			}
			var n, d string
			if err := banco.Pool.QueryRow(ctx, `SELECT notas_numerador::text, notas_denominador::text FROM nota_fechada
				WHERE fechamento_id = $1`, s.fechamento).Scan(&n, &d); err != nil {
				t.Fatal(err)
			}
			bn, ok1 := new(big.Int).SetString(n, 10)
			bd, ok2 := new(big.Int).SetString(d, 10)
			if !ok1 || !ok2 {
				t.Fatalf("a fração voltou em formato inesperado: %s / %s", n, d)
			}
			if new(big.Rat).SetFrac(bn, bd).Cmp(pn.Valor) != 0 {
				t.Fatalf("a fração voltou diferente: %s/%s", n, d)
			}
		})
	}
}

func dec19(s string) decimal.Decimal { return decimal.RequireFromString(s) }
