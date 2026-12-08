package calculo_test

import (
	"errors"
	"math/big"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// Testes do M9a, avaliação por notas (contrato do M9, seção 12.1). Os valores esperados
// foram calculados à mão pelo guardiao-calculo, em fração exata.

// m9Nota é o lançamento de uma nota.
func m9Nota(v string) calculo.Lancamento {
	d := dec(v)
	return calculo.Lancamento{Valor: &d}
}

// m9Ausente e m9Dispensado são os outros dois lançamentos; o pendente é o valor zero.
var (
	m9Ausente    = calculo.Lancamento{Ausente: true}
	m9Dispensado = calculo.Lancamento{Dispensado: true}
	m9Pendente   = calculo.Lancamento{}
)

// m9Instr monta um instrumento aplicado com política de ausência "fora".
func m9Instr(peso, maximo string, l calculo.Lancamento) calculo.Instrumento {
	return calculo.Instrumento{
		Peso: dec(peso), ValorMaximo: dec(maximo), Ausencia: calculo.AusenciaFora,
		Aplicado: true, Lancamento: l,
	}
}

// m9Zero troca a política de ausência do instrumento para "zero".
func m9Zero(i calculo.Instrumento) calculo.Instrumento {
	i.Ausencia = calculo.AusenciaZero
	return i
}

// m9CT01 são os instrumentos do CT-M9-01: P1 7,0/10 peso 2; T1 8,0/10 peso 1; P2 45/100 peso 2.
func m9CT01() []calculo.Instrumento {
	return []calculo.Instrumento{
		m9Instr("2", "10", m9Nota("7.0")),
		m9Instr("1", "10", m9Nota("8.0")),
		m9Instr("2", "100", m9Nota("45")),
	}
}

// m9Notas é a Composicao só por notas.
var m9Notas = calculo.Composicao{Modalidade: calculo.ModalidadeNotas}

// m9Mista monta a composição mista com os pesos dados.
func m9Mista(pesoObjetivos, pesoNotas string) calculo.Composicao {
	return calculo.Composicao{Modalidade: calculo.ModalidadeMista, PesoObjetivos: dec(pesoObjetivos), PesoNotas: dec(pesoNotas)}
}

// m9ConferirRat falha se a fração não for a esperada (nil só se a esperada for nil).
func m9ConferirRat(t *testing.T, got *big.Rat, num, den int64) {
	t.Helper()
	if got == nil {
		t.Fatalf("fração nula, esperada %d/%d", num, den)
	}
	if got.Cmp(big.NewRat(num, den)) != 0 {
		t.Fatalf("fração %s, esperada %d/%d", got.RatString(), num, den)
	}
}

// m9ConferirNota falha se a nota exibida não for a esperada; esperada "" exige nota nula.
func m9ConferirNota(t *testing.T, n *calculo.Nota, esperada string) {
	t.Helper()
	if esperada == "" {
		if n != nil {
			t.Fatalf("nota %s, esperada nula (—)", n.Exibida)
		}
		return
	}
	if n == nil {
		t.Fatalf("nota nula, esperada %s", esperada)
	}
	if !n.Exibida.Equal(dec(esperada)) {
		t.Fatalf("nota %s, esperada %s", n.Exibida, esperada)
	}
}

func TestCTM9_01_MediaPonderada(t *testing.T) {
	for _, crit := range []calculo.CriterioDenominador{calculo.CriterioCadastrados, calculo.CriterioAvaliados} {
		t.Run("CT-M9-01 "+string(crit), func(t *testing.T) {
			p := perfilBrasilDeTeste()
			p.Denominador = crit
			pn := calculo.PercentualInstrumentos(m9CT01(), p)
			m9ConferirRat(t, pn.Valor, 31, 50)
			if pn.Avaliados != 3 || pn.Ausentes != 0 || pn.Dispensados != 0 || pn.Pendentes != 0 {
				t.Fatalf("contagens %+v", pn)
			}
			pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, m9CT01(), p)
			m9ConferirRat(t, pp.Valor, 31, 50)
			m9ConferirNota(t, nota, "6.2")
		})
	}
}

func TestCTM9_02_MaximosDiferentesEMeiaUnidade(t *testing.T) {
	is := []calculo.Instrumento{m9Instr("1", "100", m9Nota("85")), m9Instr("1", "10", m9Nota("6.0"))}
	pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, perfilBrasilDeTeste())
	m9ConferirRat(t, pp.Valor, 29, 40) // 0,725
	m9ConferirNota(t, nota, "7.3")
}

func TestCTM9_03_ArredondaSoNoFim(t *testing.T) {
	p := perfilBrasilDeTeste()
	t.Run("CT-M9-03 a 6,625 → 6,6 (e não 6,7 arredondando a prova antes)", func(t *testing.T) {
		is := []calculo.Instrumento{m9Instr("1", "10", m9Nota("6.25")), m9Instr("1", "10", m9Nota("7.0"))}
		_, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, p)
		m9ConferirNota(t, nota, "6.6")
	})
	t.Run("CT-M9-03 b exata 23/3 → 7,7", func(t *testing.T) {
		is := []calculo.Instrumento{m9Instr("1", "10", m9Nota("7")), m9Instr("1", "10", m9Nota("8")), m9Instr("1", "10", m9Nota("8"))}
		_, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, p)
		m9ConferirRat(t, nota.Exata, 23, 3)
		m9ConferirNota(t, nota, "7.7")
	})
}

func TestCTM9_04_Ausencia(t *testing.T) {
	// P1 8,0/10 peso 2; P2 peso 2 (a situação do caso); T1 6,0/10 peso 1.
	montar := func(p2 calculo.Instrumento) []calculo.Instrumento {
		return []calculo.Instrumento{m9Instr("2", "10", m9Nota("8.0")), p2, m9Instr("1", "10", m9Nota("6.0"))}
	}
	casos := []struct {
		nome                                        string
		p2                                          calculo.Instrumento
		nota                                        string
		avaliados, ausentes, dispensados, pendentes int
	}{
		{"CT-M9-04 ausente política fora → 7,3", m9Instr("2", "10", m9Ausente), "7.3", 2, 1, 0, 0},
		{"CT-M9-04 ausente política zero → 4,4", m9Zero(m9Instr("2", "10", m9Ausente)), "4.4", 3, 0, 0, 0},
		{"CT-M9-04 nota 0,0 lançada, política fora → 4,4", m9Instr("2", "10", m9Nota("0.0")), "4.4", 3, 0, 0, 0},
		{"CT-M9-04 nota 0,0 lançada, política zero → 4,4", m9Zero(m9Instr("2", "10", m9Nota("0.0"))), "4.4", 3, 0, 0, 0},
		{"CT-M9-04 pendente → 7,3", m9Instr("2", "10", m9Pendente), "7.3", 2, 0, 0, 1},
		{"CT-M9-04 dispensado, política fora → 7,3", m9Instr("2", "10", m9Dispensado), "7.3", 2, 0, 1, 0},
		{"CT-M9-04 dispensado, política zero → 7,3", m9Zero(m9Instr("2", "10", m9Dispensado)), "7.3", 2, 0, 1, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			is := montar(c.p2)
			pn := calculo.PercentualInstrumentos(is, perfilBrasilDeTeste())
			if pn.Avaliados != c.avaliados || pn.Ausentes != c.ausentes || pn.Dispensados != c.dispensados || pn.Pendentes != c.pendentes {
				t.Fatalf("contagens %+v", pn)
			}
			_, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, perfilBrasilDeTeste())
			m9ConferirNota(t, nota, c.nota)
		})
	}
}

func TestCTM9_05_NenhumAvaliadoEhNulo(t *testing.T) {
	casos := []struct {
		nome   string
		perfil calculo.PerfilEfetivo
		is     []calculo.Instrumento
		nota   string
		pend   int
	}{
		{"CT-M9-05 a dois pendentes → nula", perfilBrasilDeTeste(),
			[]calculo.Instrumento{m9Instr("1", "10", m9Pendente), m9Instr("1", "10", m9Pendente)}, "", 2},
		{"CT-M9-05 b ausente fora e pendente → nula", perfilBrasilDeTeste(),
			[]calculo.Instrumento{m9Instr("1", "10", m9Ausente), m9Instr("1", "10", m9Pendente)}, "", 1},
		{"CT-M9-05 c ausente zero só → 0,0, nunca —", perfilBrasilDeTeste(),
			[]calculo.Instrumento{m9Zero(m9Instr("1", "10", m9Ausente))}, "0.0", 0},
		{"CT-M9-05 d AR (a confirmar, ADR-0017 item 2) ausente zero → piso 1", perfilArgentinaDeTeste(),
			[]calculo.Instrumento{m9Zero(m9Instr("1", "10", m9Ausente))}, "1", 0},
		{"CT-M9-05 e dispensado só → nula", perfilBrasilDeTeste(),
			[]calculo.Instrumento{m9Instr("1", "10", m9Dispensado)}, "", 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, c.is, c.perfil)
			m9ConferirNota(t, nota, c.nota)
			if (c.nota == "") != (pp.Valor == nil) {
				t.Fatalf("percentual do período %v", pp.Valor)
			}
			if pp.Notas.Pendentes != c.pend {
				t.Fatalf("pendentes %d, esperado %d", pp.Notas.Pendentes, c.pend)
			}
		})
	}
}

func TestCTM9_06_ValidarLancamento(t *testing.T) {
	casos := []struct {
		nome          string
		valor, maximo string
		esperado      error
	}{
		{"CT-M9-06 10,5 com máximo 10 → acima do máximo", "10.5", "10", calculo.ErrNotaAcimaDoMaximo},
		{"CT-M9-06 10,0 com máximo 10 → aceito", "10.0", "10", nil},
		{"CT-M9-06 −1 → negativa", "-1", "10", calculo.ErrNotaNegativa},
		{"CT-M9-06 7,255 → casas demais", "7.255", "10", calculo.ErrNotaCasas},
		{"CT-M9-06 0 → aceito", "0", "10", nil},
		{"CT-M9-06 100 com máximo 100 → aceito", "100", "100", nil},
		{"CT-M9-06 −1,555 → negativa vem antes das casas", "-1.555", "10", calculo.ErrNotaNegativa},
		{"CT-M9-06 10,555 → casas vem antes do máximo", "10.555", "10", calculo.ErrNotaCasas},
		{"CT-M9-06 duas casas aceitas", "7.25", "10", nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := calculo.ValidarLancamento(dec(c.valor), dec(c.maximo))
			if !errors.Is(err, c.esperado) {
				t.Fatalf("erro %v, esperado %v", err, c.esperado)
			}
		})
	}
}

func TestCTM9_14_MediaDoInstrumento(t *testing.T) {
	// Ativos: 6,0; 7,0; 8,0; um ausente; um pendente (o inativo com 2,0 não é passado).
	ls := []calculo.Lancamento{m9Nota("6.0"), m9Nota("7.0"), m9Nota("8.0"), m9Ausente, m9Pendente}
	media, lancados, ausentes, dispensados, pendentes := calculo.MediaDoInstrumento(ls)
	if media == nil || !media.Equal(dec("7.0")) {
		t.Fatalf("média %v, esperada 7,0", media)
	}
	if lancados != 3 || ausentes != 1 || dispensados != 0 || pendentes != 1 {
		t.Fatalf("contagens %d %d %d %d", lancados, ausentes, dispensados, pendentes)
	}

	t.Run("CT-M9-14 meia unidade para cima, sem passar por decimal truncado", func(t *testing.T) {
		// (6,5 + 6,6) ÷ 2 = 6,55 → 6,6
		m, _, _, _, _ := calculo.MediaDoInstrumento([]calculo.Lancamento{m9Nota("6.5"), m9Nota("6.6")})
		if m == nil || !m.Equal(dec("6.6")) {
			t.Fatalf("média %v, esperada 6,6", m)
		}
		// (1 + 1 + 2) ÷ 3 = 1,333… → 1,3
		m, _, _, _, _ = calculo.MediaDoInstrumento([]calculo.Lancamento{m9Nota("1"), m9Nota("1"), m9Nota("2")})
		if m == nil || !m.Equal(dec("1.3")) {
			t.Fatalf("média %v, esperada 1,3", m)
		}
	})
	t.Run("CT-M9-14 sem nota nenhuma → nil, com dispensados contados", func(t *testing.T) {
		m, lanc, aus, disp, pend := calculo.MediaDoInstrumento([]calculo.Lancamento{m9Ausente, m9Dispensado, m9Pendente})
		if m != nil || lanc != 0 || aus != 1 || disp != 1 || pend != 1 {
			t.Fatalf("%v %d %d %d %d", m, lanc, aus, disp, pend)
		}
		if m, _, _, _, _ := calculo.MediaDoInstrumento(nil); m != nil {
			t.Fatalf("média de lista vazia %v", m)
		}
	})
}

func TestCTM9_15_InstrumentoDesativado(t *testing.T) {
	// CT-M9-01 sem P2 (desativado, não passado): 2,2 ÷ 3.
	is := m9CT01()[:2]
	_, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, perfilBrasilDeTeste())
	m9ConferirNota(t, nota, "7.3")
}

func TestCTM9_18_InstrumentoSemNenhumaNota(t *testing.T) {
	naoAplicado := func(i calculo.Instrumento) calculo.Instrumento { i.Aplicado = false; return i }
	for _, nome := range []string{"turma toda ausente", "só dispensas"} {
		t.Run("CT-M9-18 "+nome, func(t *testing.T) {
			l := m9Ausente
			if nome == "só dispensas" {
				l = m9Dispensado
			}
			is := []calculo.Instrumento{
				m9Instr("2", "10", m9Nota("8.0")),
				naoAplicado(m9Zero(m9Instr("2", "10", l))),
				m9Instr("1", "10", m9Nota("6.0")),
			}
			pn := calculo.PercentualInstrumentos(is, perfilBrasilDeTeste())
			m9ConferirRat(t, pn.Valor, 11, 15)
			if pn.Avaliados != 2 || pn.Ausentes != 0 || pn.Dispensados != 0 || pn.Pendentes != 0 {
				t.Fatalf("contagens %+v", pn)
			}
			_, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, perfilBrasilDeTeste())
			m9ConferirNota(t, nota, "7.3")
		})
	}
	t.Run("CT-M9-18 instrumento não aplicado pendente não é pendência", func(t *testing.T) {
		pn := calculo.PercentualInstrumentos([]calculo.Instrumento{naoAplicado(m9Instr("1", "10", m9Pendente))}, perfilBrasilDeTeste())
		if pn.Valor != nil || pn.Pendentes != 0 || pn.Avaliados != 0 {
			t.Fatalf("%+v", pn)
		}
	})
}

// Dado incoerente: o pacote nunca divide por zero.
func TestPercentualInstrumentosDadoIncoerente(t *testing.T) {
	t.Run("máximo zero ou negativo fica fora", func(t *testing.T) {
		is := []calculo.Instrumento{m9Instr("1", "0", m9Nota("5")), m9Instr("1", "-3", m9Nota("5")), m9Instr("1", "10", m9Nota("8"))}
		pn := calculo.PercentualInstrumentos(is, perfilBrasilDeTeste())
		m9ConferirRat(t, pn.Valor, 4, 5)
		if pn.Avaliados != 1 {
			t.Fatalf("avaliados %d", pn.Avaliados)
		}
	})
	t.Run("soma dos pesos zero → nulo", func(t *testing.T) {
		pn := calculo.PercentualInstrumentos([]calculo.Instrumento{m9Instr("0", "10", m9Nota("8"))}, perfilBrasilDeTeste())
		if pn.Valor != nil || pn.Avaliados != 0 {
			t.Fatalf("valor %v, avaliados %d", pn.Valor, pn.Avaliados)
		}
	})
	t.Run("peso zero fica fora e não zera o resto", func(t *testing.T) {
		is := []calculo.Instrumento{m9Instr("0", "10", m9Nota("8")), m9Instr("1", "10", m9Nota("6"))}
		pn := calculo.PercentualInstrumentos(is, perfilBrasilDeTeste())
		m9ConferirRat(t, pn.Valor, 3, 5)
		if pn.Avaliados != 1 {
			t.Fatalf("avaliados %d", pn.Avaliados)
		}
	})
	t.Run("sem instrumentos → nulo", func(t *testing.T) {
		if pn := calculo.PercentualInstrumentos(nil, perfilBrasilDeTeste()); pn.Valor != nil || pn.Avaliados != 0 {
			t.Fatalf("%+v", pn)
		}
	})
}

func TestCTM9_10_NotasComTabela(t *testing.T) {
	// a confirmar (ADR-0017, item 2)
	t.Run("CT-M9-10 PY 4,6 ÷ 6 = 0,7666 → faixa [70, 80) → 3", func(t *testing.T) {
		is := []calculo.Instrumento{m9Instr("4", "40", m9Nota("28")), m9Instr("2", "20", m9Nota("18"))}
		pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, perfilParaguaiDeTeste())
		m9ConferirRat(t, pp.Valor, 23, 30)
		m9ConferirNota(t, nota, "3")
	})
	t.Run("CT-M9-10 PY pesos 1/1 → 0,80 → 4 (borda inclusiva)", func(t *testing.T) {
		is := []calculo.Instrumento{m9Instr("1", "40", m9Nota("28")), m9Instr("1", "20", m9Nota("18"))}
		_, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, perfilParaguaiDeTeste())
		m9ConferirNota(t, nota, "4")
	})
	is := []calculo.Instrumento{m9Instr("1", "10", m9Nota("4"))}
	t.Run("CT-M9-10 AR 0,40 → faixa [35, 45) → 4", func(t *testing.T) {
		_, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, perfilArgentinaDeTeste())
		m9ConferirNota(t, nota, "4")
	})
	t.Run("CT-M9-10 AR proporcional 1–10: 1 + 0,4 × 9 = 4,6 → 5", func(t *testing.T) {
		p := perfilArgentinaDeTeste()
		p.Conversao, p.Faixas = calculo.ConversaoProporcional, nil
		_, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, p)
		m9ConferirNota(t, nota, "5")
	})
}

func TestCTM9_10b_BordasDaTabelaComNotas(t *testing.T) {
	// a confirmar (ADR-0017, item 2)
	casos := []struct {
		nome          string
		perfil        calculo.PerfilEfetivo
		valor, maximo string
		nota          string
		aprovado      bool
	}{
		{"CT-M9-10b PY 30/50 = 60% → 2, aprovado", perfilParaguaiDeTeste(), "30", "50", "2", true},
		{"CT-M9-10b PY 29,99/50 = 59,98% → 1, reprovado", perfilParaguaiDeTeste(), "29.99", "50", "1", false},
		{"CT-M9-10b AR 13/20 = 65% → 7, aprovado", perfilArgentinaDeTeste(), "13", "20", "7", true},
		{"CT-M9-10b AR 12,99/20 = 64,95% → 6, reprovado", perfilArgentinaDeTeste(), "12.99", "20", "6", false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			is := []calculo.Instrumento{m9Instr("1", c.maximo, m9Nota(c.valor))}
			_, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, c.perfil)
			m9ConferirNota(t, nota, c.nota)
			if got := !nota.Exibida.LessThan(c.perfil.NotaAprovacao); got != c.aprovado {
				t.Fatalf("aprovado %v, esperado %v", got, c.aprovado)
			}
		})
	}
}

func TestPercentualExibido(t *testing.T) {
	casos := []struct {
		nome string
		r    *big.Rat
		want string
	}{
		{"0,62 → 62,0", big.NewRat(31, 50), "62.0"},
		{"meia unidade para cima: 0,6225 → 62,3", big.NewRat(1245, 2000), "62.3"},
		{"2/3 → 66,7", big.NewRat(2, 3), "66.7"},
		{"zero → 0,0", new(big.Rat), "0.0"},
		{"um → 100,0", big.NewRat(1, 1), "100.0"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := calculo.PercentualExibido(c.r)
			if !got.Equal(decimal.RequireFromString(c.want)) {
				t.Fatalf("obteve %s, esperado %s", got, c.want)
			}
		})
	}
}

func TestCasasComNome(t *testing.T) {
	if calculo.CasasNotaLancada != 2 || calculo.CasasMediaInstrumento != 1 || calculo.CasasPercentualExibido != 1 {
		t.Fatal("casas fixas de exibição e lançamento mudaram")
	}
}
