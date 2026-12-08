package quadro

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/servico/apuracao"
)

// TestAjusteDaCelulaD65 (D-65 B): o texto da justificativa só vai a quem o vê; o resto do ajuste não muda.
func TestAjusteDaCelulaD65(t *testing.T) {
	em := time.Date(2026, 3, 9, 10, 0, 0, 0, time.UTC)
	por := uuid.New()
	a := &apuracao.AjusteExibido{Nota: decimal.NewFromInt(6), NotaCalculadaNoAjuste: decimal.NewFromInt(5),
		Justificativa: "Recuperou os objetivos.", AjustadoPorID: por, AjustadoPorNome: "Prof", AjustadoEm: em, Valido: true}

	casos := []struct {
		nome    string
		veTexto bool
	}{
		{"CT-M8 D-65 quem vê recebe o texto", true},
		{"CT-M8 D-65 quem não vê recebe nil", false},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			c := ajusteDaCelula(a, k.veTexto)
			if c == nil || !c.Valido || !c.Nota.Equal(a.Nota) || !c.NotaCalculadaNoAjuste.Equal(a.NotaCalculadaNoAjuste) ||
				c.AjustadoPorID != por || c.AjustadoPorNome != "Prof" || !c.AjustadoEm.Equal(em) {
				t.Fatalf("o resto do ajuste continua igual: %+v", c)
			}
			if k.veTexto && (c.Justificativa == nil || *c.Justificativa != a.Justificativa) {
				t.Errorf("devia trazer o texto: %v", c.Justificativa)
			}
			if !k.veTexto && c.Justificativa != nil {
				t.Errorf("devia vir nil: %q", *c.Justificativa)
			}
		})
	}
	t.Run("CT-M8 D-65 sem ajuste, nil", func(t *testing.T) {
		if ajusteDaCelula(nil, true) != nil {
			t.Error("sem ajuste, a célula não tem ajuste")
		}
	})
}
