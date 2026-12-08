package boletim

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
)

// A parcela de objetivos da mista é uma nota na escala do perfil: no boletim impresso, sai com as casas do perfil,
// como toda nota (invariante 3; regra 4 do CLAUDE.md). "7,0", e nunca "7" (decimal.String corta o zero final). Os
// pesos da mista não são nota e continuam sem zeros à direita ("0,5").
func TestMemoriaMistaParcelaComAsCasasDoPerfil(t *testing.T) {
	semCasas := calculo.PerfilEfetivo{Casas: 0}
	casos := []struct {
		nome    string
		perfil  calculo.PerfilEfetivo
		parcela string
		quer    string
	}{
		{"Brasil, uma casa: 7,0", perfilBrasil(), "7.0", "Mista: objetivos com nota 7,0 (peso 0,5) e notas (peso 0,5)."},
		{"Brasil, uma casa: 6,0 (CT-M9-08)", perfilBrasil(), "6", "Mista: objetivos com nota 6,0 (peso 0,5) e notas (peso 0,5)."},
		{"Brasil, uma casa: 5,8", perfilBrasil(), "5.8", "Mista: objetivos com nota 5,8 (peso 0,5) e notas (peso 0,5)."},
		// a confirmar (ADR-0017, item 2): escala sem casas, como os modelos PY e AR.
		{"zero casas: 3", semCasas, "3", "Mista: objetivos com nota 3 (peso 0,5) e notas (peso 0,5)."},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			parcela := dominio.NotaTexto{Decimal: decimal.RequireFromString(c.parcela)}
			d := DisciplinaBoletim{Nome: "Matemática", Perfil: c.perfil, MemoriaNotas: []*MemoriaNotasPeriodo{{
				PeriodoNumero: 1, Modalidade: string(calculo.ModalidadeMista), Instrumentos: []InstrumentoMemoria{},
				ParcelaObjetivos: &parcela,
				Pesos: &PesosMemoria{Objetivos: dominio.NotaTexto{Decimal: decimal.RequireFromString("0.50")},
					Notas: dominio.NotaTexto{Decimal: decimal.RequireFromString("0.50")}},
			}}}
			linhas := strings.Join(linhasMemoriaNotas([]DisciplinaBoletim{d}), "\n")
			if !strings.Contains(linhas, c.quer) {
				t.Errorf("a memória não tem %q:\n%s", c.quer, linhas)
			}
		})
	}
}
