package testebanco_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/repositorio"
	"alcance/internal/servico/perfil"
	"alcance/internal/testebanco"
	"alcance/migracoes"
)

// passo6 é o SQL da 000016 que monta o instantâneo dos fechamentos (formato 1, contrato do M8, 3.5),
// extraído do próprio arquivo da migração para que o teste rode exatamente o que foi migrado.
func passo6(t *testing.T) string {
	t.Helper()
	b, err := migracoes.Arquivos.ReadFile("000016_perfil_de_avaliacao.up.sql")
	if err != nil {
		t.Fatalf("ler a migração: %v", err)
	}
	s := string(b)
	i := strings.Index(s, "-- Formato 1 do instantâneo")
	if i < 0 {
		t.Fatal("marcador do passo 6 não encontrado na 000016")
	}
	return s[i:]
}

// TestInstantaneoMigradoIgualAoDoGo (contrato do M8, 13.3, veio da T4): o JSON que a 000016 montou
// para um fechamento migrado é igual, chave a chave, ao do servico/perfil.CodificarInstantaneo sobre
// o mesmo perfil lido pelo repositório. Os valores copiados da escola só exercitam o padrão; por isso
// o teste regrava o perfil com faixas, conceitos e limite de ajuste preenchidos e roda de novo o SQL
// do passo 6 sobre eles.
func TestInstantaneoMigradoIgualAoDoGo(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	ctx := context.Background()
	if err := repositorio.MigrarPara(url, 15); err != nil {
		t.Fatalf("down: %v", err)
	}
	c := semear16(t, banco)
	if err := repositorio.MigrarPara(url, 16); err != nil {
		t.Fatalf("up: %v", err)
	}
	anoID := uuid.MustParse(c.anoFechado)

	casos := []struct {
		nome string
		sql  string // regrava o perfil do ano; vazio mantém o copiado da escola
	}{
		{"valores copiados da escola", ""},
		{"faixas, conceitos e limite de ajuste", `UPDATE perfil_avaliacao SET
			escala_minima = 1, escala_maxima = 10, casas_decimais = 2, conversao = 'tabela',
			faixas_conversao = '[{"percentualDe":0,"nota":1},{"percentualDe":62.5,"nota":2.25},{"percentualDe":90,"nota":10}]',
			criterio_denominador = 'avaliados', criterio_media_anual = 'nota_arredondada', media_final = 'ponderada',
			nota_aprovacao = 6.50, base_aprovacao = 'exata', permite_reprovacao = false, frequencia_minima = 82.5,
			falta_justificada_conta = false, expressao = 'numero_e_conceito',
			conceitos = '[{"notaDe":1,"rotulo":"Insuficiente"},{"notaDe":4.5,"rotulo":"Básico \"x\" ç"},{"notaDe":8,"rotulo":"Ótimo"}]',
			ajuste_final = 'limitado', ajuste_final_limite = 1.25, versao = 7`},
		{"tabela 1 a 5 sem casas e ajuste livre", `UPDATE perfil_avaliacao SET
			escala_minima = 1, escala_maxima = 5, casas_decimais = 0, conversao = 'tabela',
			faixas_conversao = '[{"percentualDe":0,"nota":1},{"percentualDe":60,"nota":3},{"percentualDe":80,"nota":5}]',
			criterio_denominador = 'cadastrados', criterio_media_anual = 'nota_exata', media_final = 'simples',
			nota_aprovacao = 3, base_aprovacao = 'exibida', permite_reprovacao = true, frequencia_minima = 75,
			falta_justificada_conta = true, expressao = 'conceito',
			conceitos = '[{"notaDe":1,"rotulo":"No alcanzó"},{"notaDe":3,"rotulo":"Alcanzado"}]',
			ajuste_final = 'livre', ajuste_final_limite = NULL`},
	}
	sqlPasso6 := passo6(t)
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			// Cada caso parte do esquema da 000016 (o SQL do passo 6 é o dela). O leitor do repositório é o do
			// esquema atual (a 000019 acrescenta colunas ao perfil), então a leitura do perfil vem depois de subir.
			if err := repositorio.MigrarPara(url, 16); err != nil {
				t.Fatalf("voltar à 000016: %v", err)
			}
			if k.sql != "" {
				if _, err := banco.Pool.Exec(ctx, k.sql+` WHERE ano_letivo_id = $1`, anoID); err != nil {
					t.Fatalf("regravar o perfil: %v", err)
				}
			}
			// Refaz o instantâneo com o SQL da migração, sobre o perfil atual.
			if _, err := banco.Pool.Exec(ctx, `UPDATE fechamento SET perfil_versao = NULL, perfil_efetivo = NULL`); err != nil {
				t.Fatal(err)
			}
			if _, err := banco.Pool.Exec(ctx, sqlPasso6); err != nil {
				t.Fatalf("passo 6 da 000016: %v", err)
			}
			versao, doSQL, err := banco.Repos().InstantaneoDoFechamento(ctx, uuid.MustParse(c.fechamentoID))
			if err != nil || versao == nil || doSQL == nil {
				t.Fatalf("instantâneo migrado ausente: %v %s %v", versao, doSQL, err)
			}
			if err := repositorio.Migrar(url, "up"); err != nil {
				t.Fatalf("subir até a última: %v", err)
			}

			p, err := banco.Repos().PerfilDoAno(ctx, anoID)
			if err != nil {
				t.Fatal(err)
			}
			if *versao != p.Versao {
				t.Errorf("perfil_versao = %d, a versão do perfil é %d", *versao, p.Versao)
			}
			efetivo := perfil.Efetivo(p, nil)
			doGo, err := perfil.CodificarInstantaneo(efetivo)
			if err != nil {
				t.Fatal(err)
			}

			// Chave a chave: a ordem das chaves do objeto não conta (o jsonb as reordena); a das listas, sim.
			var a, b map[string]any
			if err := json.Unmarshal(doSQL, &a); err != nil {
				t.Fatalf("JSON do SQL: %v", err)
			}
			if err := json.Unmarshal(doGo, &b); err != nil {
				t.Fatalf("JSON do Go: %v", err)
			}
			for k := range a {
				if !reflect.DeepEqual(a[k], b[k]) {
					t.Errorf("chave %q: SQL %v, Go %v", k, a[k], b[k])
				}
			}
			for k := range b {
				if _, ok := a[k]; !ok {
					t.Errorf("chave %q só existe no Go: %v", k, b[k])
				}
			}

			// O SQL gera um instantâneo que a leitura estrita do Go aceita e devolve o mesmo perfil efetivo.
			lido, err := perfil.DecodificarInstantaneo(doSQL)
			if err != nil {
				t.Fatalf("DecodificarInstantaneo sobre o JSON do SQL: %v", err)
			}
			de, _ := perfil.CodificarInstantaneo(lido)
			if string(de) != string(doGo) {
				t.Errorf("decodificado do SQL e recodificado:\n got  %s\n want %s", de, doGo)
			}
		})
	}
}
