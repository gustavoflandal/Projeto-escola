package calculo_test

import (
	"math/big"
	"testing"
	"time"

	"alcance/internal/servico/calculo"
)

// Testes do M9a: composição de objetivos e notas, e a linha anual com modalidades
// diferentes (contrato do M9, seção 12.1).

func TestCTM9_07_Mista(t *testing.T) {
	// Objetivos 14 A e 6 NA em 20 cadastrados (0,7); notas do CT-M9-01 (0,62).
	casos := []struct {
		nome string
		c    calculo.Composicao
		pct  [2]int64 // numerador e denominador esperados
		nota string
	}{
		{"CT-M9-07 pesos 0,5/0,5 → 0,66 → 6,6", m9Mista("0.5", "0.5"), [2]int64{33, 50}, "6.6"},
		{"CT-M9-07 pesos 0,3/0,7 → 0,644 → 6,4", m9Mista("0.3", "0.7"), [2]int64{161, 250}, "6.4"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(c.c, objetivos(14, 6, 0), m9CT01(), perfilBrasilDeTeste())
			m9ConferirRat(t, pp.Valor, c.pct[0], c.pct[1])
			m9ConferirNota(t, nota, c.nota)
			if pp.Reduzida {
				t.Fatal("as duas parcelas existem: não é composição reduzida")
			}
			m9ConferirRat(t, pp.Objetivos.Valor, 7, 10)
			m9ConferirRat(t, pp.Notas.Valor, 31, 50)
		})
	}
}

func TestCTM9_07b_MistaNosDoisCriterios(t *testing.T) {
	// Objetivos 7 A, 3 NA e 2 NAV em 12 cadastrados; notas 31/50.
	casos := []struct {
		crit calculo.CriterioDenominador
		num  int64
		den  int64
		nota string
	}{
		{calculo.CriterioCadastrados, 361, 600, "6.0"},
		{calculo.CriterioAvaliados, 33, 50, "6.6"},
	}
	for _, c := range casos {
		t.Run("CT-M9-07b "+string(c.crit), func(t *testing.T) {
			p := perfilBrasilDeTeste()
			p.Denominador = c.crit
			pp, nota := calculo.NotaDoPeriodoComposta(m9Mista("0.5", "0.5"), objetivos(7, 3, 2), m9CT01(), p)
			m9ConferirRat(t, pp.Valor, c.num, c.den)
			m9ConferirNota(t, nota, c.nota)
		})
	}
}

func TestCTM9_07c_PesosForaDaSomaUm(t *testing.T) {
	// Dado incoerente que o banco recusa: a divisão pela soma nunca passa de 1.
	is := []calculo.Instrumento{m9Instr("1", "10", m9Nota("10"))}
	pp, nota := calculo.NotaDoPeriodoComposta(m9Mista("0.6", "0.6"), objetivos(10, 0, 0), is, perfilBrasilDeTeste())
	m9ConferirRat(t, pp.Valor, 1, 1)
	m9ConferirNota(t, nota, "10.0")
}

func TestCTM9_08_MistaSemArredondarParcelas(t *testing.T) {
	// Objetivos 7 A e 5 NA em 12 (7/12); P1 6,25/10 (5/8); (7/12 + 5/8) ÷ 2 = 29/48.
	is := []calculo.Instrumento{m9Instr("1", "10", m9Nota("6.25"))}
	pp, nota := calculo.NotaDoPeriodoComposta(m9Mista("0.5", "0.5"), objetivos(7, 5, 0), is, perfilBrasilDeTeste())
	m9ConferirRat(t, pp.Valor, 29, 48)
	m9ConferirRat(t, nota.Exata, 145, 24)
	m9ConferirNota(t, nota, "6.0") // e não 6,1, que vem de arredondar as parcelas antes (5,8 e 6,3)
}

func TestCTM9_09_ComposicaoReduzida(t *testing.T) {
	p := perfilBrasilDeTeste()
	semInstrumento := []calculo.Instrumento{m9Instr("1", "10", m9Pendente)}
	casos := []struct {
		nome     string
		obj      []calculo.EstadoObjetivo
		is       []calculo.Instrumento
		nota     string
		reduzida bool
	}{
		{"CT-M9-09 a objetivos todos NAV e notas 0,62 → 6,2 reduzida", objetivos(0, 0, 5), m9CT01(), "6.2", true},
		{"CT-M9-09 b objetivos 0,7 e nenhum instrumento avaliado → 7,0 reduzida", objetivos(7, 3, 0), semInstrumento, "7.0", true},
		{"CT-M9-09 c as duas vazias → nula, não reduzida", objetivos(0, 0, 5), semInstrumento, "", false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(m9Mista("0.5", "0.5"), c.obj, c.is, p)
			m9ConferirNota(t, nota, c.nota)
			if pp.Reduzida != c.reduzida {
				t.Fatalf("reduzida %v, esperado %v", pp.Reduzida, c.reduzida)
			}
		})
	}
}

func TestComporPercentualModalidades(t *testing.T) {
	obj := calculo.PercentualObjetivos(objetivos(7, 3, 0), calculo.CriterioCadastrados) // 7/10
	notas := calculo.PercentualInstrumentos(m9CT01(), perfilBrasilDeTeste())            // 31/50
	casos := []struct {
		nome     string
		c        calculo.Composicao
		num, den int64 // 0/0 = nulo
	}{
		{"modalidade vazia vale objetivos", calculo.Composicao{}, 7, 10},
		{"objetivos ignora as notas", calculo.Composicao{Modalidade: calculo.ModalidadeObjetivos}, 7, 10},
		{"modalidade desconhecida vale objetivos", calculo.Composicao{Modalidade: "outra"}, 7, 10},
		{"notas ignora os objetivos", m9Notas, 31, 50},
		{"mista com a soma dos pesos zero → nula", m9Mista("0", "0"), 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			pp := calculo.ComporPercentual(c.c, obj, notas)
			if c.den == 0 {
				if pp.Valor != nil {
					t.Fatalf("valor %v, esperado nulo", pp.Valor)
				}
				return
			}
			m9ConferirRat(t, pp.Valor, c.num, c.den)
			if pp.Composicao != c.c {
				t.Fatalf("composição %+v", pp.Composicao)
			}
		})
	}
}

func TestNotaDaParcela(t *testing.T) {
	if n := calculo.NotaDaParcela(nil, perfilBrasilDeTeste()); n != nil {
		t.Fatalf("parcela nula deve dar nota nula, obteve %v", n.Exibida)
	}
	m9ConferirNota(t, calculo.NotaDaParcela(big.NewRat(7, 10), perfilBrasilDeTeste()), "7.0")
	m9ConferirNota(t, calculo.NotaDaParcela(big.NewRat(31, 50), perfilBrasilDeTeste()), "6.2")
}

func TestCTM9_11_MistaComTabelaCombinaPercentuais(t *testing.T) {
	// a confirmar (ADR-0017, item 2); provisório da D-89, conforme a ADR-0017, item 3.
	casos := []struct {
		nome   string
		obj    []calculo.EstadoObjetivo
		prova  string
		numDen [2]int64
		nota   string
	}{
		{"CT-M9-11 a 0,61 → [60, 70) → 2", objetivos(4, 6, 0), "41", [2]int64{61, 100}, "2"},
		{"CT-M9-11 b 0,585 → 1, reprovado", objetivos(11, 9, 0), "31", [2]int64{117, 200}, "1"},
		{"CT-M9-11 c 0,45 → 1, reprovado", objetivos(0, 20, 0), "45", [2]int64{9, 20}, "1"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			is := []calculo.Instrumento{m9Instr("1", "50", m9Nota(c.prova))}
			pp, nota := calculo.NotaDoPeriodoComposta(m9Mista("0.5", "0.5"), c.obj, is, perfilParaguaiDeTeste())
			m9ConferirRat(t, pp.Valor, c.numDen[0], c.numDen[1])
			m9ConferirNota(t, nota, c.nota)
		})
	}
}

// CT-M9-11b é o teste alternativo da D-89: se a resposta for "combinar as notas" (RN-12
// literal), os valores esperados são 3, 2 e 3. Ele prova que a leitura alternativa dá outro
// resultado que o provisório e documenta o que a troca em ComporPercentual teria de entregar.
// A conta de referência vive só aqui, no teste, e nunca no pacote.
func TestCTM9_11b_MistaComTabelaCombinaNotas(t *testing.T) {
	// a confirmar (ADR-0017, item 2) e dependente da D-89.
	casos := []struct {
		nome       string
		obj        []calculo.EstadoObjetivo
		prova      string
		comPercent string
		comNotas   string
		notaObj    string
		notaProva  string
	}{
		{"CT-M9-11b a", objetivos(4, 6, 0), "41", "2", "3", "1", "4"},
		{"CT-M9-11b b", objetivos(11, 9, 0), "31", "1", "2", "1", "2"},
		{"CT-M9-11b c", objetivos(0, 20, 0), "45", "1", "3", "1", "5"},
	}
	p := perfilParaguaiDeTeste()
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			is := []calculo.Instrumento{m9Instr("1", "50", m9Nota(c.prova))}
			pp, nota := calculo.NotaDoPeriodoComposta(m9Mista("0.5", "0.5"), c.obj, is, p)
			m9ConferirNota(t, nota, c.comPercent)

			no := calculo.NotaDaParcela(pp.Objetivos.Valor, p)
			nn := calculo.NotaDaParcela(pp.Notas.Valor, p)
			m9ConferirNota(t, no, c.notaObj)
			m9ConferirNota(t, nn, c.notaProva)
			media := new(big.Rat).Add(no.Exata, nn.Exata)
			media.Quo(media, big.NewRat(2, 1))
			if got := calculo.ArredondarRacional(media, 0); !got.Equal(dec(c.comNotas)) {
				t.Fatalf("média das notas %s, esperada %s", got, c.comNotas)
			}
		})
	}
}

// m9Periodos monta os quatro períodos abertos do CT-M9-12.
func m9Periodos(pesos [4]string) []calculo.PeriodoDaLinha {
	return []calculo.PeriodoDaLinha{
		// 1º objetivos: 14 A em 19 cadastrados (140/19).
		{Numero: 1, Peso: dec(pesos[0]), AoVivo: objetivos(14, 0, 5)},
		// 2º notas: 0,62.
		{Numero: 2, Peso: dec(pesos[1]), Composicao: m9Notas, Instrumentos: m9CT01()},
		// 3º mista do CT-M9-08 (145/24).
		{Numero: 3, Peso: dec(pesos[2]), Composicao: m9Mista("0.5", "0.5"), AoVivo: objetivos(7, 5, 0),
			Instrumentos: []calculo.Instrumento{m9Instr("1", "10", m9Nota("6.25"))}},
		// 4º notas: 8,0/10.
		{Numero: 4, Peso: dec(pesos[3]), Composicao: m9Notas, Instrumentos: []calculo.Instrumento{m9Instr("1", "10", m9Nota("8.0"))}},
	}
}

func TestCTM9_12_MediaFinalComModalidadesDiferentes(t *testing.T) {
	casos := []struct {
		nome     string
		criterio calculo.CriterioMedia
		num, den int64 // fração exata esperada da média (0 = não conferir)
		exibida  string
	}{
		{"CT-M9-12 nota_exata → 62951/9120 → 6,9", calculo.CriterioMediaExata, 62951, 9120, "6.9"},
		{"CT-M9-12 nota_arredondada → 6,9", calculo.CriterioMediaArredondada, 0, 0, "6.9"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := perfilBrasilDeTeste()
			p.MediaAnual = c.criterio
			l := calculo.CalcLinhaAnual(m9Periodos([4]string{"1", "1", "1", "1"}), calculo.ExtrasDaLinha{}, 4, p)
			if c.num != 0 {
				m9ConferirRat(t, l.NotaFinal.Calculada.Exata, c.num, c.den)
			}
			conferirMedia(t, l.NotaFinal.Calculada, ptr(c.exibida))
		})
	}
}

func TestCTM9_12b_MediaPonderadaComModalidadesDiferentes(t *testing.T) {
	casos := []struct {
		nome     string
		criterio calculo.CriterioMedia
		num, den int64
	}{
		{"CT-M9-12b nota_exata → 81191/11400 → 7,1", calculo.CriterioMediaExata, 81191, 11400},
		{"CT-M9-12b nota_arredondada → 7,12 → 7,1", calculo.CriterioMediaArredondada, 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := perfilBrasilDeTeste()
			p.MediaFinal = calculo.MediaFinalPonderada
			p.MediaAnual = c.criterio
			l := calculo.CalcLinhaAnual(m9Periodos([4]string{"1", "1", "1", "2"}), calculo.ExtrasDaLinha{}, 4, p)
			if c.num != 0 {
				m9ConferirRat(t, l.NotaFinal.Calculada.Exata, c.num, c.den)
			}
			conferirMedia(t, l.NotaFinal.Calculada, ptr("7.1"))
		})
	}
}

func TestCTM9_13_PeriodoPorNotasSemNota(t *testing.T) {
	// Períodos 6,0; "—" (notas, nenhum avaliado); 8,0; 7,0 → 21 ÷ 3 = 7,0.
	periodos := []calculo.PeriodoDaLinha{
		{Numero: 1, Peso: dec("1"), AoVivo: objetivos(6, 4, 0)},
		{Numero: 2, Peso: dec("1"), Composicao: m9Notas, Instrumentos: []calculo.Instrumento{m9Instr("1", "10", m9Pendente)}},
		{Numero: 3, Peso: dec("1"), AoVivo: objetivos(8, 2, 0)},
		{Numero: 4, Peso: dec("1"), AoVivo: objetivos(7, 3, 0)},
	}
	l := calculo.CalcLinhaAnual(periodos, calculo.ExtrasDaLinha{}, 4, perfilBrasilDeTeste())
	conferirMedia(t, l.NotaFinal.Calculada, ptr("7.0"))
	if l.Periodos[1].Nota != nil || l.Periodos[1].Composto.Valor != nil {
		t.Fatalf("o período por notas sem avaliado deve ficar sem nota: %+v", l.Periodos[1])
	}
	if l.Periodos[1].Composto.Notas.Pendentes != 1 {
		t.Fatalf("pendentes %d", l.Periodos[1].Composto.Notas.Pendentes)
	}
}

func TestCTM9_16_FechadoRefeitoDasPartes(t *testing.T) {
	brasil := perfilBrasilDeTeste()
	quando := time.Date(2027, 4, 1, 12, 0, 0, 0, time.UTC)
	fechada := func(c calculo.NotaCongelada) []calculo.PeriodoDaLinha {
		c.FechadoEm = quando
		return []calculo.PeriodoDaLinha{{Numero: 1, Peso: dec("1"), Fechado: &c}}
	}

	t.Run("CT-M9-16 a notas, contagens de objetivos zeradas → 6,2, nunca nil", func(t *testing.T) {
		l := calculo.CalcLinhaAnual(fechada(calculo.NotaCongelada{
			Nota: ptr("6.2"), Denominador: calculo.CriterioCadastrados, Perfil: brasil,
			Composicao: m9Notas, PercentualNotas: big.NewRat(31, 50), InstrumentosAvaliados: 3,
		}), calculo.ExtrasDaLinha{}, 0, brasil)
		m9ConferirNota(t, l.Periodos[0].Nota, "6.2")
		m9ConferirRat(t, l.Periodos[0].Nota.Exata, 31, 5)
		if !l.Periodos[0].Fechado || l.Periodos[0].Composto.Composicao.Modalidade != calculo.ModalidadeNotas {
			t.Fatalf("%+v", l.Periodos[0])
		}
	})

	t.Run("CT-M9-16 b mista 7/12 e 5/8 → 6,0, igual ao vivo", func(t *testing.T) {
		l := calculo.CalcLinhaAnual(fechada(calculo.NotaCongelada{
			Nota: ptr("6.0"), Atingidos: 7, Avaliados: 12, Cadastrados: 12, Denominador: calculo.CriterioCadastrados, Perfil: brasil,
			Composicao: m9Mista("0.5", "0.5"), PercentualNotas: big.NewRat(5, 8), InstrumentosAvaliados: 1,
		}), calculo.ExtrasDaLinha{}, 0, brasil)
		m9ConferirNota(t, l.Periodos[0].Nota, "6.0")
		m9ConferirRat(t, l.Periodos[0].Nota.Exata, 145, 24)

		aoVivo := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{{
			Numero: 1, Peso: dec("1"), Composicao: m9Mista("0.5", "0.5"), AoVivo: objetivos(7, 5, 0),
			Instrumentos: []calculo.Instrumento{m9Instr("1", "10", m9Nota("6.25"))},
		}}, calculo.ExtrasDaLinha{}, 1, brasil)
		if aoVivo.Periodos[0].Nota.Exata.Cmp(l.Periodos[0].Nota.Exata) != 0 {
			t.Fatal("o fechado deve dar a mesma fração do cálculo ao vivo")
		}
	})

	t.Run("CT-M9-16 c instantâneo PY, perfil atual Brasil (a confirmar) → 3 pela tabela", func(t *testing.T) {
		py := perfilParaguaiDeTeste()
		l := calculo.CalcLinhaAnual(fechada(calculo.NotaCongelada{
			Nota: ptr("3"), Denominador: calculo.CriterioCadastrados, Perfil: py,
			Composicao: m9Notas, PercentualNotas: big.NewRat(23, 30), InstrumentosAvaliados: 2,
		}), calculo.ExtrasDaLinha{}, 0, brasil)
		m9ConferirNota(t, l.Periodos[0].Nota, "3") // e não 7,7 pelo perfil atual
		// A nota não é a que o teste injetou: sai da fração congelada pelo instantâneo (PY).
		m9ConferirRat(t, l.Periodos[0].Nota.Exata, 3, 1)
	})

	t.Run("CT-M9-16 d a composição vem só de nota_fechada", func(t *testing.T) {
		per := fechada(calculo.NotaCongelada{
			Nota: ptr("6.2"), Denominador: calculo.CriterioCadastrados, Perfil: brasil,
			Composicao: m9Notas, PercentualNotas: big.NewRat(31, 50), InstrumentosAvaliados: 3,
		})
		per[0].Composicao = calculo.Composicao{Modalidade: calculo.ModalidadeObjetivos}
		per[0].AoVivo = objetivos(7, 3, 0)
		per[0].Instrumentos = []calculo.Instrumento{m9Instr("1", "10", m9Nota("1"))}
		l := calculo.CalcLinhaAnual(per, calculo.ExtrasDaLinha{}, 0, brasil)
		m9ConferirNota(t, l.Periodos[0].Nota, "6.2")
	})

	t.Run("CT-M9-16 fechado por notas sem instrumento avaliado → sem nota", func(t *testing.T) {
		l := calculo.CalcLinhaAnual(fechada(calculo.NotaCongelada{
			Denominador: calculo.CriterioCadastrados, Perfil: brasil, Composicao: m9Notas,
		}), calculo.ExtrasDaLinha{}, 0, brasil)
		if l.Periodos[0].Nota != nil {
			t.Fatalf("nota %v", l.Periodos[0].Nota.Exibida)
		}
	})

	t.Run("CT-M9-16 fechado por notas sem a nota gravada → a exibida da fração", func(t *testing.T) {
		l := calculo.CalcLinhaAnual(fechada(calculo.NotaCongelada{
			Denominador: calculo.CriterioCadastrados, Perfil: brasil,
			Composicao: m9Notas, PercentualNotas: big.NewRat(31, 50), InstrumentosAvaliados: 3,
		}), calculo.ExtrasDaLinha{}, 0, brasil)
		m9ConferirNota(t, l.Periodos[0].Nota, "6.2")
	})

	t.Run("CT-M9-16 FracaoCongelada(29/48) = (29, 48) e volta", func(t *testing.T) {
		num, den := calculo.FracaoCongelada(big.NewRat(29, 48))
		if num.Int64() != 29 || den.Int64() != 48 {
			t.Fatalf("(%s, %s)", num, den)
		}
		if new(big.Rat).SetFrac(num, den).Cmp(big.NewRat(29, 48)) != 0 {
			t.Fatal("a volta por SetFrac não deu a mesma fração")
		}
	})
	t.Run("CT-M9-16 FracaoCongelada reduz e não alias a fração", func(t *testing.T) {
		r := big.NewRat(6, 4)
		num, den := calculo.FracaoCongelada(r)
		num.SetInt64(99)
		if num.Int64() != 99 || r.Num().Int64() != 3 || den.Int64() != 2 {
			t.Fatalf("a cópia vazou: %s %s", r.Num(), den)
		}
		if n, d := calculo.FracaoCongelada(nil); n != nil || d != nil {
			t.Fatal("fração nula deve dar (nil, nil)")
		}
	})
}

func TestCTM9_17_CompostaComObjetivosIgualAoM8(t *testing.T) {
	for _, crit := range []calculo.CriterioDenominador{calculo.CriterioCadastrados, calculo.CriterioAvaliados} {
		p := perfilBrasilDeTeste()
		p.Denominador = crit
		for a := 0; a <= 60; a++ {
			for na := 0; a+na <= 60; na++ {
				for nav := 0; a+na+nav <= 60; nav++ {
					obs := objetivos(a, na, nav)
					pctM8, notaM8 := calculo.NotaDoPeriodo(obs, p)
					pp, nota := calculo.NotaDoPeriodoComposta(calculo.Composicao{}, obs, nil, p)
					if pp.Objetivos.Atingidos != pctM8.Atingidos || pp.Objetivos.Avaliados != pctM8.Avaliados || pp.Objetivos.Cadastrados != pctM8.Cadastrados {
						t.Fatalf("CT-M9-17 %s %d/%d/%d: contagens diferentes", crit, a, na, nav)
					}
					if (nota == nil) != (notaM8 == nil) || (nota != nil && (!nota.Exibida.Equal(notaM8.Exibida) || nota.Exata.Cmp(notaM8.Exata) != 0)) {
						t.Fatalf("CT-M9-17 %s %d/%d/%d: nota diferente", crit, a, na, nav)
					}
				}
			}
		}
	}
}
