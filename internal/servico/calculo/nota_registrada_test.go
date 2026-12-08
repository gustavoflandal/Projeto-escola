package calculo_test

import (
	"math/big"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// TestNotaExataRegistrada: o valor de nota_fechada.nota_exata é a fração exata da nota em 4
// casas, meia unidade para cima, tirada do cálculo do pacote (e não de conta feita no serviço).
func TestNotaExataRegistrada(t *testing.T) {
	p := perfilBrasilDeTeste()
	casos := []struct {
		nome          string
		qA, qNA, qNAV int
		esperada      string
	}{
		{"CT-11 14 de 19 → 7,3684", 14, 5, 0, "7.3684"},
		{"CT-01 18 de 33 → 5,4545", 18, 15, 0, "5.4545"},
		{"tudo atingido → 10", 5, 0, 0, "10"},
		{"nenhum atingido → 0", 0, 4, 0, "0"},
		{"2 de 3 → 6,6667 (meia unidade para cima)", 2, 1, 0, "6.6667"},
		{"2 de 4 → 5", 2, 2, 0, "5"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, nota := calculo.NotaDoPeriodo(objetivos(c.qA, c.qNA, c.qNAV), p)
			if nota == nil {
				t.Fatal("nota nula")
			}
			if got := calculo.NotaExataRegistrada(*nota); got.String() != c.esperada {
				t.Errorf("nota exata registrada = %s, esperada %s", got, c.esperada)
			}
		})
	}
}

// TestNotaExataRegistradaSemExata: uma Nota montada à mão, sem Exata, registra a exibida.
func TestNotaExataRegistradaSemExata(t *testing.T) {
	n := calculo.Nota{Exibida: dec("7.4")}
	if got := calculo.NotaExataRegistrada(n); !got.Equal(dec("7.4")) {
		t.Errorf("sem Exata, esperava a exibida 7,4, veio %s", got)
	}
}

// TestNotaExataRegistradaEscalaGrande: com escala 0 a 100, a nota exata também tem 4 casas.
func TestNotaExataRegistradaEscalaGrande(t *testing.T) {
	p := perfilBrasilDeTeste()
	p.EscalaMaxima = dec("100")
	n := calculo.NotaNaEscala(big.NewRat(14, 19), p)
	if got := calculo.NotaExataRegistrada(n); got.String() != "73.6842" {
		t.Errorf("nota exata registrada = %s, esperada 73.6842", got)
	}
}

// TestFaixaUsada: a faixa devolvida é a mesma que NotaNaEscala usa (limite inferior inclusivo).
func TestFaixaUsada(t *testing.T) {
	d := decimal.RequireFromString
	p := calculo.PerfilEfetivo{Conversao: calculo.ConversaoTabela, EscalaMaxima: d("10"), Casas: 1, Faixas: []calculo.FaixaConversao{
		{PercentualDe: d("0"), Nota: d("2")}, {PercentualDe: d("0.5"), Nota: d("6")}, {PercentualDe: d("0.8"), Nota: d("9")}}}
	casos := []struct {
		nome string
		pct  *big.Rat
		idx  int
		ok   bool
	}{
		{"CT-M8 zero cai na primeira", big.NewRat(0, 1), 0, true},
		{"CT-M8 abaixo do limite", big.NewRat(49, 100), 0, true},
		{"CT-M8 limite inclusivo", big.NewRat(1, 2), 1, true},
		{"CT-M8 última inclui 100%", big.NewRat(1, 1), 2, true},
		{"CT-M8 sem percentual", nil, 0, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			idx, ok := calculo.FaixaUsada(c.pct, p)
			if idx != c.idx || ok != c.ok {
				t.Errorf("faixa %d %v, esperava %d %v", idx, ok, c.idx, c.ok)
			}
			if ok && calculo.NotaNaEscala(c.pct, p).Exata.Cmp(p.Faixas[idx].Nota.Rat()) != 0 {
				t.Error("a faixa usada precisa ser a da nota")
			}
		})
	}
	if _, ok := calculo.FaixaUsada(big.NewRat(1, 2), calculo.PerfilEfetivo{Conversao: calculo.ConversaoProporcional}); ok {
		t.Error("proporcional não tem faixa")
	}
}
