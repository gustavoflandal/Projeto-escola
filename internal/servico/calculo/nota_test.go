package calculo_test

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// casoNota é uma entrada de NotaDoPeriodo por contagens e a nota exibida esperada
// (nil = nota nula).
type casoNota struct {
	nome          string
	qA, qNA, qNAV int
	esperada      *decimal.Decimal
}

// conferirNotaDoPeriodo chama NotaDoPeriodo e compara a nota exibida e as contagens.
func conferirNotaDoPeriodo(t *testing.T, p calculo.PerfilEfetivo, c casoNota) {
	t.Helper()
	pct, nota := calculo.NotaDoPeriodo(objetivos(c.qA, c.qNA, c.qNAV), p)
	if pct.Atingidos != c.qA || pct.Avaliados != c.qA+c.qNA || pct.Cadastrados != c.qA+c.qNA+c.qNAV {
		t.Errorf("contagens %d/%d/%d, esperadas %d/%d/%d",
			pct.Atingidos, pct.Avaliados, pct.Cadastrados, c.qA, c.qA+c.qNA, c.qA+c.qNA+c.qNAV)
	}
	switch {
	case c.esperada == nil && nota != nil:
		t.Fatalf("nota esperada nula, obteve %s", nota.Exibida)
	case c.esperada == nil:
		if pct.Valor != nil {
			t.Fatalf("percentual esperado nulo, obteve %s", pct.Valor.RatString())
		}
	case nota == nil:
		t.Fatalf("nota esperada %s, obteve nula", c.esperada)
	case !nota.Exibida.Equal(*c.esperada):
		t.Fatalf("nota esperada %s, obteve %s (exata %s, percentual %s)",
			c.esperada, nota.Exibida, nota.Exata.RatString(), pct.Valor.RatString())
	}
}

// CT-M8-01 TestFaixasBordas (PY-02, a confirmar): tabela 1–5 com exigência de 60%.
// Borda inferior inclusiva, superior exclusiva, 100% na última faixa.
func TestFaixasBordas(t *testing.T) {
	p := perfilParaguaiDeTeste()
	casos := []casoNota{
		{"CT-M8-01 12/20 = 60% → 2 (borda inferior inclusiva)", 12, 8, 0, ptr("2")},
		{"CT-M8-01 23/40 = 57,5% → 1", 23, 17, 0, ptr("1")},
		{"CT-M8-01 9/10 = 90% → 5", 9, 1, 0, ptr("5")},
		{"CT-M8-01 26/29 = 89,66% → 4 (superior exclusiva)", 26, 3, 0, ptr("4")},
		{"CT-M8-01 20/20 = 100% → 5 (a última faixa inclui 100%)", 20, 0, 0, ptr("5")},
		{"CT-M8-01 0/10 = 0% → 1 (a primeira faixa começa em 0%)", 0, 10, 0, ptr("1")},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) { conferirNotaDoPeriodo(t, p, c) })
	}
}

// CT-M8-01, bordas exatas sobre o percentual: nas bordas, a fração exata decide, sem
// truncamento (D-63). 7/10 cai em 3; um milionésimo abaixo cai em 2.
func TestFaixasBordasExatas(t *testing.T) {
	p := perfilParaguaiDeTeste()
	casos := []struct {
		pct      *big.Rat
		esperada string
	}{
		{big.NewRat(0, 1), "1"},
		{big.NewRat(599999, 1000000), "1"},
		{big.NewRat(3, 5), "2"},
		{big.NewRat(699999999, 1000000000), "2"},
		{big.NewRat(7, 10), "3"},
		{big.NewRat(4, 5), "4"},
		{big.NewRat(899999, 1000000), "4"},
		{big.NewRat(9, 10), "5"},
		{big.NewRat(1, 1), "5"},
		// Uma dízima que decimal.Div truncaria em 16 casas e que passa da borda de 70%
		// por menos de 10⁻¹⁶: a fração exata ainda cai em 3.
		{new(big.Rat).Add(big.NewRat(7, 10), big.NewRat(1, 300_000_000_000_000_000)), "3"},
		{new(big.Rat).Sub(big.NewRat(7, 10), big.NewRat(1, 300_000_000_000_000_000)), "2"},
	}
	for _, c := range casos {
		t.Run(c.pct.RatString(), func(t *testing.T) {
			n := calculo.NotaNaEscala(c.pct, p)
			if !n.Exibida.Equal(dec(c.esperada)) || n.Exata.Cmp(dec(c.esperada).Rat()) != 0 {
				t.Fatalf("percentual %s: nota %s (exata %s), esperada %s", c.pct.RatString(), n.Exibida, n.Exata.RatString(), c.esperada)
			}
		})
	}
}

// CT-M8-02 TestEscala1a5 (PY-01, a confirmar): 17 de 25 cadastrados = 68% → 2 na tabela
// de 60%. Contraprova: proporcional 1–5 com 0 casas dá 1 + 0,68 × 4 = 3,72 → 4.
func TestEscala1a5(t *testing.T) {
	c := casoNota{"CT-M8-02 17/25 = 68%", 17, 8, 0, ptr("2")}
	t.Run("tabela de 60% → 2", func(t *testing.T) { conferirNotaDoPeriodo(t, perfilParaguaiDeTeste(), c) })

	t.Run("contraprova proporcional 1–5 → 3,72 → 4", func(t *testing.T) {
		p := perfilParaguaiDeTeste()
		p.Conversao, p.Faixas = calculo.ConversaoProporcional, nil
		_, nota := calculo.NotaDoPeriodo(objetivos(17, 8, 0), p)
		if nota == nil || nota.Exata.Cmp(big.NewRat(372, 100)) != 0 || !nota.Exibida.Equal(dec("4")) {
			t.Fatalf("esperada exata 3,72 e exibida 4, obteve %+v", nota)
		}
	})
}

// CT-M8-03 TestEscala1a10Tabela (AR-02, a confirmar): tabela de 10 faixas na escala 1–10.
func TestEscala1a10Tabela(t *testing.T) {
	p := perfilArgentinaDeTeste()
	casos := []casoNota{
		{"CT-M8-03 13/20 = 65% → 7", 13, 7, 0, ptr("7")},
		{"CT-M8-03 32/50 = 64% → 6", 32, 18, 0, ptr("6")},
		{"CT-M8-03 19/20 = 95% → 10", 19, 1, 0, ptr("10")},
		{"CT-M8-03 0 de 12, todos NA → 1 (nunca 0)", 0, 12, 0, ptr("1")},
		{"AR-01 15/20 = 75% → 8", 15, 5, 0, ptr("8")},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) { conferirNotaDoPeriodo(t, p, c) })
	}
}

// CT-M8-04 TestProporcionalComMinima: 4/10 em 1–10, 0 casas, proporcional →
// 1 + 0,4 × 9 = 4,6 → 5 (lacuna L3: a tabela é o contorno).
func TestProporcionalComMinima(t *testing.T) {
	p := perfilArgentinaDeTeste()
	p.Conversao, p.Faixas = calculo.ConversaoProporcional, nil
	pct, nota := calculo.NotaDoPeriodo(objetivos(4, 6, 0), p)
	if pct.Valor.Cmp(big.NewRat(2, 5)) != 0 {
		t.Fatalf("percentual esperado 2/5, obteve %s", pct.Valor.RatString())
	}
	if nota == nil || nota.Exata.Cmp(big.NewRat(46, 10)) != 0 || !nota.Exibida.Equal(dec("5")) {
		t.Fatalf("esperada exata 4,6 e exibida 5, obteve %+v", nota)
	}
	// A mesma entrada na tabela argentina dá 4 (AR-03).
	if _, n := calculo.NotaDoPeriodo(objetivos(4, 6, 0), perfilArgentinaDeTeste()); n == nil || !n.Exibida.Equal(dec("4")) {
		t.Fatalf("tabela argentina: esperada 4, obteve %+v", n)
	}
}

// CT-M8-13 TestNulaEmQualquerEscala: nenhum objetivo avaliado → nota nula (D-15), em
// qualquer escala e conversão, nos dois critérios de denominador.
func TestNulaEmQualquerEscala(t *testing.T) {
	perfis := map[string]calculo.PerfilEfetivo{
		"proporcional 0–10": perfilBrasilDeTeste(),
		"tabela 1–5":        perfilParaguaiDeTeste(),
		"tabela 1–10":       perfilArgentinaDeTeste(),
	}
	for nome, p := range perfis {
		for _, crit := range []calculo.CriterioDenominador{calculo.CriterioCadastrados, calculo.CriterioAvaliados} {
			p.Denominador = crit
			for _, obs := range [][]calculo.EstadoObjetivo{
				objetivos(0, 0, 7), // todos NAV
				nil,                // nenhum objetivo
				{{Estado: "A", Ativo: false}, {Estado: "NA", Ativo: false}}, // todos desativados
			} {
				t.Run(fmt.Sprintf("CT-M8-13 %s/%s/%d objetivos", nome, crit, len(obs)), func(t *testing.T) {
					pct, nota := calculo.NotaDoPeriodo(obs, p)
					if nota != nil || pct.Valor != nil {
						t.Fatalf("esperada nota nula, obteve %+v (percentual %v)", nota, pct.Valor)
					}
				})
			}
		}
	}
}

// CT-M8-14 TestArredondarCasas: meia unidade para cima nas casas do perfil, na versão
// decimal (Arredondar) e na racional (ArredondarRacional), com os mesmos casos.
func TestArredondarCasas(t *testing.T) {
	casos := []struct {
		nome     string
		decimal  decimal.Decimal
		racional *big.Rat
		casas    int32
		esperado string
	}{
		{"CT-M8-14 7,3684 com 1 casa → 7,4", dec("7.3684"), dec("7.3684").Rat(), 1, "7.4"},
		{"CT-M8-14 3,5 com 0 casas → 4", dec("3.5"), big.NewRat(7, 2), 0, "4"},
		{"CT-M8-14 7,345 com 2 casas → 7,35", dec("7.345"), dec("7.345").Rat(), 2, "7.35"},
		{"CT-M8-14 18/33 × 10 com 1 casa → 5,5", decimal.NewFromInt(18).Div(decimal.NewFromInt(33)).Mul(decimal.NewFromInt(10)), big.NewRat(180, 33), 1, "5.5"},
		{"meia unidade exata com 1 casa: 6,25 → 6,3", dec("6.25"), big.NewRat(25, 4), 1, "6.3"},
		{"abaixo da meia unidade com 0 casas: 4,4999 → 4", dec("4.4999"), dec("4.4999").Rat(), 0, "4"},
		{"5,45 com 1 casa → 5,5", dec("5.45"), big.NewRat(109, 20), 1, "5.5"},
		{"6,65 com 1 casa → 6,7", dec("6.65"), big.NewRat(133, 20), 1, "6.7"},
		{"5,44 com 1 casa → 5,4", dec("5.44"), big.NewRat(136, 25), 1, "5.4"},
		{"6,64 com 1 casa → 6,6", dec("6.64"), big.NewRat(166, 25), 1, "6.6"},
		{"zero", dec("0"), big.NewRat(0, 1), 2, "0"},
		{"máxima", dec("10"), big.NewRat(10, 1), 1, "10"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			esperado := dec(c.esperado)
			if got := calculo.Arredondar(c.decimal, c.casas); !got.Equal(esperado) {
				t.Errorf("Arredondar(%s, %d) = %s; esperado %s", c.decimal, c.casas, got, esperado)
			}
			if got := calculo.ArredondarRacional(c.racional, c.casas); !got.Equal(esperado) {
				t.Errorf("ArredondarRacional(%s, %d) = %s; esperado %s", c.racional.RatString(), c.casas, got, esperado)
			}
		})
	}
}

// Etapa 1: o percentual é a fração exata atingidos ÷ denominador, pelo critério; só os
// objetivos ativos contam; NAV pesa no denominador cadastrados (RN-02, ADR-0009).
func TestPercentualObjetivos(t *testing.T) {
	obs := append(objetivos(2, 1, 43), calculo.EstadoObjetivo{Estado: "A", Ativo: false})
	casos := []struct {
		criterio calculo.CriterioDenominador
		esperado *big.Rat
	}{
		{calculo.CriterioCadastrados, big.NewRat(2, 46)},
		{calculo.CriterioAvaliados, big.NewRat(2, 3)},
	}
	for _, c := range casos {
		t.Run(string(c.criterio), func(t *testing.T) {
			pct := calculo.PercentualObjetivos(obs, c.criterio)
			if pct.Valor == nil || pct.Valor.Cmp(c.esperado) != 0 {
				t.Fatalf("percentual esperado %s, obteve %v", c.esperado.RatString(), pct.Valor)
			}
			if pct.Atingidos != 2 || pct.Avaliados != 3 || pct.Cadastrados != 46 {
				t.Fatalf("contagens %d/%d/%d, esperadas 2/3/46", pct.Atingidos, pct.Avaliados, pct.Cadastrados)
			}
		})
	}
}

// Modelo Brasil por construção (contrato 4.3): a nota exata da etapa 2 proporcional é a
// fração atingidos × 10 ÷ denominador (D-63), e a exibida é a do M7, em todas as triplas
// até 60 objetivos e nos dois critérios. O oráculo congelado confere de novo.
func TestNotaDoPeriodoBrasilIgualRazaoExata(t *testing.T) {
	for cad := 1; cad <= 60; cad++ {
		for aval := 1; aval <= cad; aval++ {
			for at := 0; at <= aval; at++ {
				for _, crit := range []calculo.CriterioDenominador{calculo.CriterioCadastrados, calculo.CriterioAvaliados} {
					p := perfilBrasilDeTeste()
					p.Denominador = crit
					_, nota := calculo.NotaDoPeriodo(objetivos(at, aval-at, cad-aval), p)
					razao := referenciaRazao(at, aval, cad, crit)
					legado, _, _, _ := referenciaNota(objetivos(at, aval-at, cad-aval), crit)
					if nota == nil || nota.Exata.Cmp(razao) != 0 || !nota.Exibida.Equal(*legado) {
						t.Fatalf("%d/%d/%d (%s): nota %+v, razão %s, M7 %s", at, aval, cad, crit, nota, razao.RatString(), legado)
					}
				}
			}
		}
	}
}

// Casas do perfil na proporcional: 2/3 dá 6,7 com 1 casa, 7 com 0 e 6,67 com 2.
func TestNotaNaEscalaCasasDoPerfil(t *testing.T) {
	for casas, esperada := range map[int32]string{0: "7", 1: "6.7", 2: "6.67"} {
		p := perfilBrasilDeTeste()
		p.Casas = casas
		n := calculo.NotaNaEscala(big.NewRat(2, 3), p)
		if !n.Exibida.Equal(dec(esperada)) || n.Exata.Cmp(big.NewRat(20, 3)) != 0 {
			t.Errorf("%d casas: exibida %s (exata %s), esperada %s", casas, n.Exibida, n.Exata.RatString(), esperada)
		}
	}
}

// Escala 1–12 proporcional (skill perfil-regional: escalas 1–5, 1–10 e 1–12).
func TestNotaNaEscala1a12(t *testing.T) {
	p := perfilBrasilDeTeste()
	p.EscalaMinima, p.EscalaMaxima, p.Casas = dec("1"), dec("12"), 0
	casos := map[string]struct {
		pct      *big.Rat
		esperada string
	}{
		"0% → 1":        {big.NewRat(0, 1), "1"},
		"50% → 6,5 → 7": {big.NewRat(1, 2), "7"},
		"100% → 12":     {big.NewRat(1, 1), "12"},
	}
	for nome, c := range casos {
		if n := calculo.NotaNaEscala(c.pct, p); !n.Exibida.Equal(dec(c.esperada)) {
			t.Errorf("%s: obteve %s", nome, n.Exibida)
		}
	}
}
