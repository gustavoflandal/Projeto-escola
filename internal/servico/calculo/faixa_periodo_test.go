package calculo_test

import (
	"math/big"
	"testing"

	"alcance/internal/servico/calculo"
)

// CT-M9-34b: FaixaDoPeriodo é o único lugar da regra "a faixa é omitida só com a recuperação
// aplicada e limitada ao teto" (contrato do M9, 3.9, item 4 e 5.3). Os valores são os do CT-M9-34b.
func TestFaixaDoPeriodo(t *testing.T) {
	tab := perfilTabela1a5DeTeste()
	tab.Recuperacao = calculo.RecuperacaoMedia
	comTeto := m9bComTeto(tab, "2")
	rec := func(max, v string) calculo.Instrumento { return m9bRec("1", max, m9Nota(v)) }

	casos := []struct {
		nome   string
		p      calculo.PerfilEfetivo
		is     []calculo.Instrumento
		faixa  int
		existe bool
	}{
		{"CT-M9-34b (a) aplicada e limitada: a faixa não é informada", comTeto,
			[]calculo.Instrumento{m9Instr("1", "50", m9Nota("29")), rec("20", "20")}, 0, false},
		{"CT-M9-34b (b) não aplicada e não limitada: a faixa do original (0)", comTeto,
			[]calculo.Instrumento{m9Instr("1", "20", m9Nota("11")), rec("50", "31")}, 0, true},
		{"CT-M9-34b (c) aplicada sem teto: a faixa do combinado (1)", tab,
			[]calculo.Instrumento{m9Instr("1", "20", m9Nota("9")), rec("50", "40")}, 1, true},
		{"CT-M9-34b (d) limitada e não aplicada: a faixa do original aparece (2)", comTeto,
			[]calculo.Instrumento{m9Instr("1", "50", m9Nota("37")), rec("20", "20")}, 2, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			pp, _ := calculo.NotaDoPeriodoComposta(m9Notas, nil, c.is, c.p)
			idx, ok := calculo.FaixaDoPeriodo(pp, c.p)
			if ok != c.existe || idx != c.faixa {
				t.Fatalf("FaixaDoPeriodo = %d %v, esperada %d %v", idx, ok, c.faixa, c.existe)
			}
		})
	}
	t.Run("proporcional: sem tabela, sem faixa", func(t *testing.T) {
		pp := calculo.PercentualPeriodo{Valor: big.NewRat(3, 4), Recuperacao: &calculo.ResultadoRecuperacao{}}
		if _, ok := calculo.FaixaDoPeriodo(pp, perfilBrasilDeTeste()); ok {
			t.Fatal("a conversão proporcional não tem faixa")
		}
	})
}
