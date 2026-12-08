package perfil

import (
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

func TestResumoDoPerfilEfetivo(t *testing.T) {
	d := decimal.RequireFromString
	p := calculo.PerfilEfetivo{
		EscalaMinima: d("1"), EscalaMaxima: d("5"), Casas: 0,
		MediaFinal: calculo.MediaFinalPonderada, NotaAprovacao: d("3"), BaseAprovacao: calculo.BaseAprovacaoExata,
		FrequenciaMinima: d("75.5"), Expressao: calculo.ExpressaoNumeroEConceito,
		Conceitos: []calculo.Conceito{{NotaDe: d("1"), Rotulo: "No alcanzó"}, {NotaDe: d("3"), Rotulo: "Alcanzado"}},
		Ajuste:    calculo.AjusteLimitado,
	}
	casos := []struct {
		nome string
		p    calculo.PerfilEfetivo
		json string
	}{
		{"M8 resumo com conceitos e limite", p,
			`{"versao":3,"escala":{"minima":1,"maxima":5,"casasDecimais":0},"notaAprovacao":3,"baseAprovacao":"exata","frequenciaMinima":75.5,` +
				`"expressao":"numero_e_conceito","conceitos":[{"notaDe":1,"rotulo":"No alcanzó"},{"notaDe":3,"rotulo":"Alcanzado"}],` +
				`"mediaFinal":"ponderada","ajusteNotaFinal":"limitado","quantidadePeriodos":3}`},
		{"M8 resumo sem conceitos sai lista vazia", calculo.PerfilEfetivo{EscalaMaxima: d("10"), NotaAprovacao: d("6"), Casas: 1},
			`{"versao":3,"escala":{"minima":0,"maxima":10,"casasDecimais":1},"notaAprovacao":6,"baseAprovacao":"","frequenciaMinima":0,` +
				`"expressao":"","conceitos":[],"mediaFinal":"","ajusteNotaFinal":"","quantidadePeriodos":3}`},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			b, err := json.Marshal(Resumo(c.p, 3, 3))
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != c.json {
				t.Errorf("json:\n got %s\nwant %s", b, c.json)
			}
		})
	}
}

// TestModelosListadosSaoReconhecidos: todo modelo da lista existe em ModeloPorCodigo (a rota só oferece o
// que o POST /anos-letivos aceita).
func TestModelosListadosSaoReconhecidos(t *testing.T) {
	lista := Modelos()
	if len(lista) == 0 || lista[0].Codigo != "brasil" || lista[0].Nome != "Brasil" || lista[0].AConfirmar {
		t.Fatalf("lista de modelos: %+v", lista)
	}
	for _, m := range lista {
		if _, ok := ModeloPorCodigo(m.Codigo); !ok {
			t.Errorf("modelo %q listado mas desconhecido", m.Codigo)
		}
	}
}
