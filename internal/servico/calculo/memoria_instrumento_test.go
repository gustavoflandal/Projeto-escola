package calculo_test

import (
	"math/big"
	"testing"

	"alcance/internal/servico/calculo"
)

// MemoriaDoInstrumento classifica cada instrumento como PercentualInstrumentos o conta (M9a, T7; RF-NOT-08).
func TestMemoriaDoInstrumento(t *testing.T) {
	naoAplicado := m9Instr("1", "10", m9Nota("7"))
	naoAplicado.Aplicado = false
	semMaximo := m9Instr("1", "0", m9Nota("7"))
	casos := []struct {
		nome       string
		i          calculo.Instrumento
		situacao   calculo.SituacaoNota
		percentual *big.Rat
	}{
		{"nota 7 de 10", m9Instr("2", "10", m9Nota("7")), calculo.SituacaoNotaLancada, big.NewRat(7, 10)},
		{"nota fracionada 31 de 50", m9Instr("2", "50", m9Nota("31")), calculo.SituacaoNotaLancada, big.NewRat(31, 50)},
		{"ausente com política zero entra com zero", m9Zero(m9Instr("1", "10", m9Ausente)), calculo.SituacaoNotaAusente, new(big.Rat)},
		{"ausente com política fora fica fora", m9Instr("1", "10", m9Ausente), calculo.SituacaoNotaAusente, nil},
		{"dispensado fica fora, qualquer política", m9Zero(m9Instr("1", "10", m9Dispensado)), calculo.SituacaoNotaDispensado, nil},
		{"pendente", m9Instr("1", "10", m9Pendente), calculo.SituacaoNotaPendente, nil},
		{"instrumento não aplicado", naoAplicado, calculo.SituacaoNotaNaoAplicado, nil},
		{"máximo não positivo é dado incoerente", semMaximo, calculo.SituacaoNotaNaoAplicado, nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := calculo.MemoriaDoInstrumento(c.i)
			if m.Situacao != c.situacao {
				t.Errorf("situação %q, esperava %q", m.Situacao, c.situacao)
			}
			if (m.Percentual == nil) != (c.percentual == nil) || (c.percentual != nil && m.Percentual.Cmp(c.percentual) != 0) {
				t.Errorf("percentual %v, esperava %v", m.Percentual, c.percentual)
			}
		})
	}
}

// A memória e o percentual do período concordam: os itens que entram, com o peso, dão o mesmo valor.
func TestMemoriaDoInstrumentoConcordaComOPercentual(t *testing.T) {
	is := []calculo.Instrumento{
		m9Instr("2", "10", m9Nota("7")), m9Instr("1", "10", m9Nota("8")), m9Instr("2", "100", m9Nota("45")),
		m9Zero(m9Instr("1", "10", m9Ausente)), m9Instr("1", "10", m9Ausente), m9Instr("1", "10", m9Dispensado),
	}
	soma, pesos := new(big.Rat), new(big.Rat)
	for _, i := range is {
		if m := calculo.MemoriaDoInstrumento(i); m.Percentual != nil {
			peso := i.Peso.Rat()
			soma.Add(soma, new(big.Rat).Mul(m.Percentual, peso))
			pesos.Add(pesos, peso)
		}
	}
	got := calculo.PercentualInstrumentos(is, calculo.PerfilEfetivo{})
	if got.Valor == nil || new(big.Rat).Quo(soma, pesos).Cmp(got.Valor) != 0 {
		t.Errorf("memória %v ÷ %v difere de %v", soma, pesos, got.Valor)
	}
}
