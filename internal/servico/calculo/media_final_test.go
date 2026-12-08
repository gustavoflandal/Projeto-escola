package calculo_test

import (
	"math/big"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// notaDe monta a nota de um período a partir da fração exata, arredondada nas casas
// do perfil, como NotaNaEscala faria.
func notaDe(exata *big.Rat, casas int32) *calculo.Nota {
	return &calculo.Nota{Exata: exata, Exibida: calculo.ArredondarRacional(exata, casas)}
}

// notaDecimal monta a nota de um período cuja exata é um decimal (sem dízima).
func notaDecimal(s string, casas int32) *calculo.Nota {
	return notaDe(dec(s).Rat(), casas)
}

// periodoNaMedia é um período da média com o critério e o peso dados.
func periodoNaMedia(n *calculo.Nota, peso string, criterio calculo.CriterioMedia) calculo.EntradaPeriodo {
	return calculo.EntradaPeriodo{Nota: n, Peso: dec(peso), CriterioMedia: criterio}
}

// conferirMedia compara a média exibida com a esperada (nil = sem média).
func conferirMedia(t *testing.T, m *calculo.MediaFinal, esperada *decimal.Decimal) {
	t.Helper()
	switch {
	case esperada == nil && m != nil:
		t.Fatalf("média esperada nula, obteve %s (exata %s)", m.Exibida, m.Exata.RatString())
	case esperada == nil:
	case m == nil:
		t.Fatalf("média esperada %s, obteve nula", esperada)
	case !m.Exibida.Equal(*esperada):
		t.Fatalf("média esperada %s, obteve %s (exata %s)", esperada, m.Exibida, m.Exata.RatString())
	}
}

// CT-M8-05 TestMediaPonderada: Σ(valor × peso) ÷ Σ(peso dos períodos com nota). O
// período nulo sai do numerador e do divisor (ADR-0017, item 4).
func TestMediaPonderada(t *testing.T) {
	p := perfilBrasilDeTeste()
	p.MediaFinal = calculo.MediaFinalPonderada
	ex := calculo.CriterioMediaExata

	t.Run("CT-M8-05 6,0; 7,0; 8,0 com pesos 1, 1 e 2 → 29 ÷ 4 = 7,25 → 7,3", func(t *testing.T) {
		m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
			periodoNaMedia(notaDecimal("6.0", 1), "1", ex),
			periodoNaMedia(notaDecimal("7.0", 1), "1", ex),
			periodoNaMedia(notaDecimal("8.0", 1), "2", ex),
		}, p)
		conferirMedia(t, m, ptr("7.3"))
		if m.Exata.Cmp(big.NewRat(29, 4)) != 0 {
			t.Fatalf("exata esperada 29/4, obteve %s", m.Exata.RatString())
		}
	})

	t.Run("CT-M8-05 6,0; nulo; 9,0 com pesos 1, 2 e 3 → 33 ÷ 4 = 8,25 → 8,3", func(t *testing.T) {
		m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
			periodoNaMedia(notaDecimal("6.0", 1), "1", ex),
			periodoNaMedia(nil, "2", ex),
			periodoNaMedia(notaDecimal("9.0", 1), "3", ex),
		}, p)
		conferirMedia(t, m, ptr("8.3"))
		if m.Exata.Cmp(big.NewRat(33, 4)) != 0 {
			t.Fatalf("exata esperada 33/4, obteve %s", m.Exata.RatString())
		}
	})

	t.Run("a mesma entrada com média simples ignora os pesos", func(t *testing.T) {
		p := perfilBrasilDeTeste()
		m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
			periodoNaMedia(notaDecimal("6.0", 1), "1", ex),
			periodoNaMedia(notaDecimal("7.0", 1), "1", ex),
			periodoNaMedia(notaDecimal("8.0", 1), "2", ex),
		}, p)
		conferirMedia(t, m, ptr("7.0"))
	})

	t.Run("pesos com casas decimais entram como fração exata", func(t *testing.T) {
		// (6 × 0,25 + 9 × 0,5) ÷ 0,75 = 6 ÷ 0,75 = 8
		m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
			periodoNaMedia(notaDecimal("6.0", 1), "0.25", ex),
			periodoNaMedia(notaDecimal("9.0", 1), "0.5", ex),
		}, p)
		conferirMedia(t, m, ptr("8"))
		if m.Exata.Cmp(big.NewRat(8, 1)) != 0 {
			t.Fatalf("exata esperada 8, obteve %s", m.Exata.RatString())
		}
	})

	t.Run("ponderada sem período com nota → nula", func(t *testing.T) {
		m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{periodoNaMedia(nil, "1", ex)}, p)
		conferirMedia(t, m, nil)
	})

	t.Run("ponderada com peso total zero → nula (perfil inválido, nunca divide por zero)", func(t *testing.T) {
		m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{periodoNaMedia(notaDecimal("6.0", 1), "0", ex)}, p)
		conferirMedia(t, m, nil)
	})
}

// A média simples soma e divide pela quantidade de períodos com nota (RN-06, CT-10),
// de 2 a 6 períodos, e arredonda nas casas do perfil só no fim.
func TestMediaSimples(t *testing.T) {
	ex := calculo.CriterioMediaExata
	t.Run("seis períodos", func(t *testing.T) {
		var ps []calculo.EntradaPeriodo
		for _, s := range []string{"5", "6", "7", "8", "9", "10"} {
			ps = append(ps, periodoNaMedia(notaDecimal(s, 1), "1", ex))
		}
		conferirMedia(t, calculo.CalcMediaFinal(ps, perfilBrasilDeTeste()), ptr("7.5"))
	})
	t.Run("lista vazia → nula", func(t *testing.T) {
		conferirMedia(t, calculo.CalcMediaFinal(nil, perfilBrasilDeTeste()), nil)
	})
	t.Run("casas do perfil: 0 casas, 7,5 → 8", func(t *testing.T) {
		p := perfilBrasilDeTeste()
		p.Casas = 0
		m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
			periodoNaMedia(notaDecimal("7", 0), "1", ex),
			periodoNaMedia(notaDecimal("8", 0), "1", ex),
		}, p)
		conferirMedia(t, m, ptr("8"))
	})
	t.Run("casas do perfil: 2 casas, 1/3 + 1/2 → 0,42", func(t *testing.T) {
		p := perfilBrasilDeTeste()
		p.Casas = 2
		m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
			periodoNaMedia(notaDe(big.NewRat(1, 3), 2), "1", ex),
			periodoNaMedia(notaDe(big.NewRat(1, 2), 2), "1", ex),
		}, p)
		conferirMedia(t, m, ptr("0.42"))
	})
}

// A média não altera as notas recebidas: a soma é feita numa fração nova.
func TestMediaFinalNaoAlteraAsNotas(t *testing.T) {
	n1, n2 := notaDe(big.NewRat(20, 3), 1), notaDe(big.NewRat(5, 1), 1)
	calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
		periodoNaMedia(n1, "2", calculo.CriterioMediaExata),
		periodoNaMedia(n2, "1", calculo.CriterioMediaExata),
	}, perfilPonderado())
	if n1.Exata.Cmp(big.NewRat(20, 3)) != 0 || n2.Exata.Cmp(big.NewRat(5, 1)) != 0 {
		t.Fatalf("as notas de entrada mudaram: %s, %s", n1.Exata.RatString(), n2.Exata.RatString())
	}
}

func perfilPonderado() calculo.PerfilEfetivo {
	p := perfilBrasilDeTeste()
	p.MediaFinal = calculo.MediaFinalPonderada
	return p
}

// CT-M8-13, parte "não entra na média": o período com nota nula, nas três escalas,
// sai do numerador e do divisor, na média simples e na ponderada.
func TestNulaNaoEntraNaMedia(t *testing.T) {
	perfis := []struct {
		nome string
		p    calculo.PerfilEfetivo
	}{
		{"proporcional 0–10", perfilBrasilDeTeste()},
		{"tabela 1–5 (PY, a confirmar)", perfilParaguaiDeTeste()},
		{"tabela 1–10 (AR, a confirmar)", perfilArgentinaDeTeste()},
	}
	for _, c := range perfis {
		for _, forma := range []calculo.FormaMediaFinal{calculo.MediaFinalSimples, calculo.MediaFinalPonderada} {
			t.Run("CT-M8-13 "+c.nome+" "+string(forma), func(t *testing.T) {
				p := c.p
				p.MediaFinal = forma
				_, nula := calculo.NotaDoPeriodo(objetivos(0, 0, 5), p)
				if nula != nil {
					t.Fatalf("nota esperada nula, obteve %s", nula.Exibida)
				}
				_, nota := calculo.NotaDoPeriodo(objetivos(9, 1, 0), p) // 90%
				m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
					periodoNaMedia(nula, "3", calculo.CriterioMediaExata),
					periodoNaMedia(nota, "1", calculo.CriterioMediaExata),
				}, p)
				conferirMedia(t, m, &nota.Exibida)
				if m.Exata.Cmp(nota.Exata) != 0 {
					t.Fatalf("exata esperada %s, obteve %s", nota.Exata.RatString(), m.Exata.RatString())
				}
			})
		}
	}
}

// CT-M8-16 TestCriterioDoInstantaneo, no nível da média: cada período entra pelo seu
// critério (ADR-0009, item 5). P1 = 15/53 (exata 2,830…, exibida 2,8); P2 = 39/43
// (exata 9,069…, exibida 9,1). Os dois pela exata: 5,9; os dois pela exibida: 6,0.
func TestCriterioPorPeriodoNaMedia(t *testing.T) {
	p1 := notaDe(big.NewRat(150, 53), 1)
	p2 := notaDe(big.NewRat(390, 43), 1)
	ex, arr := calculo.CriterioMediaExata, calculo.CriterioMediaArredondada
	casos := []struct {
		nome     string
		c1, c2   calculo.CriterioMedia
		esperada string
	}{
		{"CT-M8-16 exata + exata → 5,9", ex, ex, "5.9"},
		{"CT-M8-16 arredondada + arredondada → (2,8 + 9,1) ÷ 2 = 5,95 → 6,0", arr, arr, "6.0"},
		{"CT-M8-16 P1 exata, P2 arredondada → (2,830… + 9,1) ÷ 2 = 5,965… → 6,0", ex, arr, "6.0"},
		{"CT-M8-16 P1 arredondada, P2 exata → (2,8 + 9,069…) ÷ 2 = 5,934… → 5,9", arr, ex, "5.9"},
		{"critério desconhecido usa a exata (padrão, como no M7)", "", "", "5.9"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
				periodoNaMedia(p1, "1", c.c1),
				periodoNaMedia(p2, "1", c.c2),
			}, perfilBrasilDeTeste())
			conferirMedia(t, m, ptr(c.esperada))
		})
	}
	// A exata da média mista é a fração exata: (150/53 + 91/10) ÷ 2.
	m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
		periodoNaMedia(p1, "1", ex), periodoNaMedia(p2, "1", arr),
	}, perfilBrasilDeTeste())
	esperada := new(big.Rat).Add(big.NewRat(150, 53), big.NewRat(91, 10))
	esperada.Quo(esperada, big.NewRat(2, 1))
	if m.Exata.Cmp(esperada) != 0 {
		t.Fatalf("exata esperada %s, obteve %s", esperada.RatString(), m.Exata.RatString())
	}
}

// D-63 pela API nova: a média com nota_exata usa a fração exata de cada período e
// arredonda só no fim. Com a exata de 4 casas gravada no fechamento, dariam 6,0 e 4,9.
func TestD63_MediaFinalExata(t *testing.T) {
	p := perfilBrasilDeTeste()
	nota := func(at, cad int) *calculo.Nota {
		_, n := calculo.NotaDoPeriodo(objetivos(at, cad-at, 0), p)
		return n
	}
	casos := []struct {
		nome     string
		n1, n2   *calculo.Nota
		esperada string
	}{
		{"D-63 15/53 e 39/43 → 5,9 (4 casas davam 6,0)", nota(15, 53), nota(39, 43), "5.9"},
		{"D-63 1/47 e 37/39 → 4,8 (4 casas davam 4,9)", nota(1, 47), nota(37, 39), "4.8"},
		{"D-63 1/3 e 11/12 → 6,25 → 6,3", nota(1, 3), nota(11, 12), "6.3"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
				periodoNaMedia(c.n1, "1", calculo.CriterioMediaExata),
				periodoNaMedia(c.n2, "1", calculo.CriterioMediaExata),
			}, p)
			conferirMedia(t, m, ptr(c.esperada))
		})
	}
}

// D-63 pela API nova contra a referência do M7: com até 20 objetivos por período, a média de
// CalcMediaFinal (perfil Brasil) é igual à média anual do M7, nos dois critérios.
func TestMediaFinalIgualAMediaAnualDoM7(t *testing.T) {
	p := perfilBrasilDeTeste()
	n := 0
	for c1 := 1; c1 <= 20; c1++ {
		for a1 := 0; a1 <= c1; a1++ {
			for c2 := 1; c2 <= 20; c2++ {
				for a2 := 0; a2 <= c2; a2++ {
					o1, o2 := objetivos(a1, c1-a1, 0), objetivos(a2, c2-a2, 0)
					_, n1 := calculo.NotaDoPeriodo(o1, p)
					_, n2 := calculo.NotaDoPeriodo(o2, p)
					nota1, at1, av1, cad1 := referenciaNota(o1, calculo.CriterioCadastrados)
					nota2, at2, av2, cad2 := referenciaNota(o2, calculo.CriterioCadastrados)
					razoes := [4]*big.Rat{
						referenciaRazao(at1, av1, cad1, calculo.CriterioCadastrados),
						referenciaRazao(at2, av2, cad2, calculo.CriterioCadastrados),
					}
					for _, crit := range []calculo.CriterioMedia{calculo.CriterioMediaExata, calculo.CriterioMediaArredondada} {
						antiga := referenciaMediaAnual([4]*decimal.Decimal{nota1, nota2}, razoes, crit)
						nova := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
							periodoNaMedia(n1, "1", crit), periodoNaMedia(n2, "1", crit),
						}, p)
						if nova == nil || !nova.Exibida.Equal(*antiga) {
							t.Fatalf("%d/%d e %d/%d (%s): nova %v, M7 %s", a1, c1, a2, c2, crit, nova, antiga)
						}
						n++
					}
				}
			}
		}
	}
	t.Logf("%d médias iguais às do M7", n)
}

// Correção 4 da revisão: uma Nota sem Exata (montada à mão, fora de NotaNaEscala) não
// derruba a média: com nota_exata, ela entra pela Exibida, que é o valor que se tem.
// O mesmo vale para a MediaFinal sem Exata com a base exata da aprovação.
func TestNotaSemExataEntraPelaExibida(t *testing.T) {
	p := perfilBrasilDeTeste()
	m := calculo.CalcMediaFinal([]calculo.EntradaPeriodo{
		periodoNaMedia(&calculo.Nota{Exibida: dec("6.0")}, "1", calculo.CriterioMediaExata),
		periodoNaMedia(notaDecimal("7.0", 1), "1", calculo.CriterioMediaExata),
	}, p)
	conferirMedia(t, m, ptr("6.5"))

	p.BaseAprovacao = calculo.BaseAprovacaoExata
	n := calculo.ComporNotaFinal(&calculo.MediaFinal{Exibida: dec("5.9")}, nil, p)
	if n.Comparada == nil || n.Comparada.Cmp(dec("5.9").Rat()) != 0 {
		t.Fatalf("comparada esperada 5,9 (a exibida), obteve %v", n.Comparada)
	}
}
