package testebanco_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/repositorio"
	"alcance/internal/servico/perfil"
	"alcance/internal/testebanco"
)

// Testes da migração 000017 (contrato do M8, 3.7 e 3.8): a escola perde os parâmetros de avaliação, que
// são do perfil, e o instantâneo do fechamento passa a ser obrigatório.

var colunasDaEscolaRemovidas = []string{"media_minima", "frequencia_minima", "casas_decimais_nota", "criterio_denominador", "criterio_media_anual"}

func ehNulavel(t *testing.T, banco *repositorio.Banco, tabela, coluna string) bool {
	t.Helper()
	var nulavel string
	if err := banco.Pool.QueryRow(context.Background(), `SELECT is_nullable FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2`, tabela, coluna).Scan(&nulavel); err != nil {
		t.Fatalf("coluna %s.%s: %v", tabela, coluna, err)
	}
	return nulavel == "YES"
}

// conferirEsquema17 confere o que a 000017 muda: a escola sem os parâmetros (e com o que ficou) e o
// instantâneo obrigatório.
func conferirEsquema17(t *testing.T, banco *repositorio.Banco) {
	t.Helper()
	for _, c := range colunasDaEscolaRemovidas {
		if existeColuna(t, banco, "escola", c) {
			t.Errorf("escola.%s deveria ter saído na 000017", c)
		}
	}
	for _, c := range []string{"id", "unica", "nome", "cnpj", "endereco", "permitir_aula_extra"} {
		if !existeColuna(t, banco, "escola", c) {
			t.Errorf("escola.%s deveria continuar", c)
		}
	}
	for _, c := range []string{"perfil_versao", "perfil_efetivo"} {
		if ehNulavel(t, banco, "fechamento", c) {
			t.Errorf("fechamento.%s deveria ser NOT NULL na 000017", c)
		}
	}
}

// TestMigracao17Reversivel (T10): up, down e up. O down recria as colunas da escola e libera o
// instantâneo; o up de novo as remove.
func TestMigracao17Reversivel(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	// A 000018 (frequência fechada) vem depois: o teste olha o esquema da 000017.
	if err := repositorio.MigrarPara(url, 17); err != nil {
		t.Fatalf("descer à 000017: %v", err)
	}
	conferirEsquema17(t, banco)

	if err := repositorio.Migrar(url, "down"); err != nil {
		t.Fatalf("down: %v", err)
	}
	conferirEsquema16(t, banco) // a escola ainda tem os parâmetros na 000016
	for _, c := range []string{"perfil_versao", "perfil_efetivo"} {
		if !ehNulavel(t, banco, "fechamento", c) {
			t.Errorf("depois do down, fechamento.%s deveria aceitar nulo (000016)", c)
		}
	}
	// Sem ano letivo, a escola volta com os padrões do M7 (e as restrições de antes).
	var minima, freq float64
	var casas int
	var denominador, media string
	if err := banco.Pool.QueryRow(context.Background(), `SELECT media_minima, frequencia_minima, casas_decimais_nota,
		criterio_denominador::text, criterio_media_anual::text FROM escola`).Scan(&minima, &freq, &casas, &denominador, &media); err != nil {
		t.Fatal(err)
	}
	if minima != 6 || freq != 75 || casas != 1 || denominador != "cadastrados" || media != "nota_exata" {
		t.Errorf("padrões recriados: %v %v %v %s %s", minima, freq, casas, denominador, media)
	}
	if _, err := banco.Pool.Exec(context.Background(), `UPDATE escola SET media_minima = 11`); err == nil {
		t.Error("o down deveria recriar a restrição de 0 a 10 da média mínima")
	}

	if err := repositorio.MigrarPara(url, 17); err != nil {
		t.Fatalf("up: %v", err)
	}
	conferirEsquema17(t, banco)
}

// TestMigracao17DownRecriaOsParametrosDoPerfil: o down devolve à escola os valores do perfil do ano mais
// recente (contrato do M8, 3.8). Um perfil fora do que o M7 guardava (aprovação acima de 10, numa escala
// de 0 a 100) volta ao padrão, em vez de violar a restrição da coluna.
func TestMigracao17DownRecriaOsParametrosDoPerfil(t *testing.T) {
	casos := []struct {
		nome    string
		perfil  string // regrava o perfil do ano mais recente (2028)
		minima  float64
		freq    float64
		casas   int
		criterD string
		criterM string
	}{
		{"valores do ano mais recente", `UPDATE perfil_avaliacao SET nota_aprovacao = 6.5, frequencia_minima = 80, casas_decimais = 2,
			criterio_denominador = 'cadastrados', criterio_media_anual = 'nota_exata'`, 6.5, 80, 2, "cadastrados", "nota_exata"},
		{"aprovação de duas casas é arredondada a uma", `UPDATE perfil_avaliacao SET nota_aprovacao = 6.25, frequencia_minima = 75,
			casas_decimais = 2`, 6.3, 75, 2, "avaliados", "nota_arredondada"},
		{"aprovação fora do que o M7 guardava", `UPDATE perfil_avaliacao SET escala_maxima = 100, nota_aprovacao = 60,
			frequencia_minima = 70.5, casas_decimais = 0`, 6, 70.5, 0, "avaliados", "nota_arredondada"},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			banco, url := testebanco.NovoComURL(t)
			ctx := context.Background()
			if err := repositorio.MigrarPara(url, 15); err != nil {
				t.Fatal(err)
			}
			semear16(t, banco) // cinco anos, de 2024 a 2028, todos com os valores da escola (7, 80, avaliados...)
			if err := repositorio.MigrarPara(url, 17); err != nil {
				t.Fatal(err)
			}
			// O ano mais recente (2028) ganha os valores do caso; os outros ficam com os copiados da escola.
			if _, err := banco.Pool.Exec(ctx, k.perfil+` WHERE ano_letivo_id = (SELECT id FROM ano_letivo ORDER BY ano DESC LIMIT 1)`); err != nil {
				t.Fatal(err)
			}
			if err := repositorio.Migrar(url, "down"); err != nil {
				t.Fatalf("down: %v", err)
			}
			var minima, freq float64
			var casas int
			var denominador, media string
			if err := banco.Pool.QueryRow(ctx, `SELECT media_minima, frequencia_minima, casas_decimais_nota,
				criterio_denominador::text, criterio_media_anual::text FROM escola`).Scan(&minima, &freq, &casas, &denominador, &media); err != nil {
				t.Fatal(err)
			}
			if minima != k.minima || freq != k.freq || casas != k.casas || denominador != k.criterD || media != k.criterM {
				t.Errorf("escola depois do down: %v %v %v %s %s; esperado %v %v %v %s %s",
					minima, freq, casas, denominador, media, k.minima, k.freq, k.casas, k.criterD, k.criterM)
			}
		})
	}
}

// TestMigracao17PreencheOInstantaneoNulo: os fechamentos feitos entre a 000016 e a 000017 não têm
// instantâneo. A 000017 monta o perfil EFETIVO da turma (ano mais o ajuste da série) e o JSON é igual,
// chave a chave, ao que o Go grava (perfil.CodificarInstantaneo sobre perfil.Efetivo).
func TestMigracao17PreencheOInstantaneoNulo(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	ctx := context.Background()
	if err := repositorio.MigrarPara(url, 15); err != nil {
		t.Fatal(err)
	}
	c := semear16(t, banco)
	if err := repositorio.MigrarPara(url, 16); err != nil {
		t.Fatal(err)
	}
	anoID := uuid.MustParse(c.anoFechado)
	var turmaID uuid.UUID
	if err := banco.Pool.QueryRow(ctx, `SELECT id FROM turma WHERE ano_letivo_id = $1`, anoID).Scan(&turmaID); err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nome string
		sql  []string // prepara o perfil, a série e os ajustes do ano do fechamento
	}{
		{"sem série: o perfil do ano", nil},
		{"série fora das faixas: o perfil do ano", []string{
			`UPDATE turma SET nivel_ensino = 'fundamental', ano_serie = 9`,
			`INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, nota_aprovacao)
				SELECT id, 'ciclo 1', 'fundamental', 1, 3, 4 FROM perfil_avaliacao`}},
		{"ajuste que herda os conceitos", []string{
			`UPDATE perfil_avaliacao SET escala_minima = 1, escala_maxima = 10, casas_decimais = 2, expressao = 'numero_e_conceito',
				conceitos = '[{"notaDe":1,"rotulo":"Básico \"x\" ç"},{"notaDe":6,"rotulo":"Ótimo"}]', ajuste_final = 'limitado', ajuste_final_limite = 1.25`,
			`UPDATE turma SET nivel_ensino = 'fundamental', ano_serie = 4`,
			`INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, nota_aprovacao, base_aprovacao, permite_reprovacao)
				SELECT id, 'ciclo 2', 'fundamental', 4, 6, 7.25, 'exata', false FROM perfil_avaliacao`}},
		{"ajuste com lista vazia de conceitos e ajuste livre", []string{
			`UPDATE perfil_avaliacao SET expressao = 'numero_e_conceito', conceitos = '[{"notaDe":0,"rotulo":"Único"},{"notaDe":5,"rotulo":"Dois"}]',
				ajuste_final = 'limitado', ajuste_final_limite = 1`,
			`UPDATE turma SET nivel_ensino = 'medio', ano_serie = 2`,
			`INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, expressao, conceitos, ajuste_final)
				SELECT id, 'médio', 'medio', 1, 3, 'numero', '[]', 'livre' FROM perfil_avaliacao`}},
		{"ajuste com lista de conceitos e tabela de faixas no ano", []string{
			`UPDATE perfil_avaliacao SET escala_minima = 1, escala_maxima = 5, casas_decimais = 0, conversao = 'tabela',
				faixas_conversao = '[{"percentualDe":0,"nota":1},{"percentualDe":62.5,"nota":3},{"percentualDe":90,"nota":5}]',
				nota_aprovacao = 3, media_final = 'ponderada'`,
			`UPDATE turma SET nivel_ensino = 'fundamental', ano_serie = 5`,
			`INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, expressao, conceitos, ajuste_final, ajuste_final_limite)
				SELECT id, 'conceitos', 'fundamental', 5, 5, 'conceito', '[{"notaDe":1,"rotulo":"No alcanzó"},{"notaDe":3,"rotulo":"Alcanzado"}]', 'limitado', 2 FROM perfil_avaliacao`}},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			// Volta ao estado da 000016, com um fechamento sem instantâneo e o perfil do caso.
			if err := repositorio.MigrarPara(url, 16); err != nil {
				t.Fatal(err)
			}
			for _, comando := range []string{`DELETE FROM perfil_avaliacao_serie`, `UPDATE turma SET nivel_ensino = NULL, ano_serie = NULL`} {
				if _, err := banco.Pool.Exec(ctx, comando); err != nil {
					t.Fatal(err)
				}
			}
			for _, comando := range k.sql {
				if _, err := banco.Pool.Exec(ctx, comando); err != nil {
					t.Fatalf("%s: %v", comando, err)
				}
			}
			if _, err := banco.Pool.Exec(ctx, `UPDATE fechamento SET perfil_versao = NULL, perfil_efetivo = NULL`); err != nil {
				t.Fatal(err)
			}
			if err := repositorio.MigrarPara(url, 17); err != nil {
				t.Fatalf("up da 000017 com instantâneo nulo: %v", err)
			}

			versao, doSQL, err := banco.Repos().InstantaneoDoFechamento(ctx, uuid.MustParse(c.fechamentoID))
			if err != nil || versao == nil || doSQL == nil {
				t.Fatalf("instantâneo preenchido ausente: %v %s %v", versao, doSQL, err)
			}
			// O leitor do repositório é o do esquema atual: sobe até a última migração (a 000019 acrescenta colunas
			// ao perfil) antes de ler o perfil. O instantâneo já foi lido no esquema da 000017.
			if err := repositorio.Migrar(url, "up"); err != nil {
				t.Fatal(err)
			}
			pt, err := banco.Repos().PerfilDaTurma(ctx, turmaID)
			if err != nil {
				t.Fatal(err)
			}
			if *versao != pt.Perfil.Versao {
				t.Errorf("perfil_versao = %d, a versão do perfil é %d", *versao, pt.Perfil.Versao)
			}
			doGo, err := perfil.CodificarInstantaneo(perfil.Efetivo(pt.Perfil, pt.Serie))
			if err != nil {
				t.Fatal(err)
			}
			var a, b map[string]any
			if err := json.Unmarshal(doSQL, &a); err != nil {
				t.Fatalf("JSON do SQL: %v", err)
			}
			if err := json.Unmarshal(doGo, &b); err != nil {
				t.Fatalf("JSON do Go: %v", err)
			}
			if !reflect.DeepEqual(a, b) {
				t.Errorf("instantâneo montado pela 000017 difere do do Go\n SQL: %s\n  Go: %s", doSQL, doGo)
			}
			if _, err := perfil.DecodificarInstantaneo(doSQL); err != nil {
				t.Errorf("a leitura estrita do Go recusa o JSON do SQL: %v", err)
			}
		})
	}
}

// TestMigracao17NaoMexeNoQueJaTemInstantaneo: o instantâneo que o fechamento já gravou é um fato
// histórico e não é refeito.
func TestMigracao17NaoMexeNoQueJaTemInstantaneo(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	ctx := context.Background()
	if err := repositorio.MigrarPara(url, 15); err != nil {
		t.Fatal(err)
	}
	c := semear16(t, banco)
	if err := repositorio.MigrarPara(url, 16); err != nil {
		t.Fatal(err)
	}
	const antigo = `{"formato": 1, "marca": "gravado no fechamento"}`
	if _, err := banco.Pool.Exec(ctx, `UPDATE fechamento SET perfil_versao = 9, perfil_efetivo = $1::jsonb`, antigo); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.MigrarPara(url, 17); err != nil {
		t.Fatal(err)
	}
	versao, raw, err := banco.Repos().InstantaneoDoFechamento(ctx, uuid.MustParse(c.fechamentoID))
	if err != nil || versao == nil || *versao != 9 {
		t.Fatalf("versão do instantâneo: %v %v", versao, err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || m["marca"] != "gravado no fechamento" {
		t.Errorf("o instantâneo gravado foi refeito: %s", raw)
	}
}
