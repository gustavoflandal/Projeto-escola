package calculo_test

import (
	"math/big"
	"reflect"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// Testes do M9b, exame final (contrato do M9, 3.10, 5.4, 5.6 e 12.1: CT-M9-24 a 27 e 35 a
// 38). Os valores esperados são os do contrato, calculados à mão em fração exata. T17:
// escritos antes da implementação (etapa vermelha).

// linhaAnualM9b é a chamada da linha anual com os extras do M9b (contrato do M9, 5.6): o ajuste e
// os exames lançados.
func linhaAnualM9b(periodos []calculo.PeriodoDaLinha, extras calculo.ExtrasDaLinha, abertos int, p calculo.PerfilEfetivo) calculo.LinhaAnual {
	return calculo.CalcLinhaAnual(periodos, extras, abertos, p)
}

// m9bExame monta uma oportunidade do exame com o lançamento do aluno.
func m9bExame(oportunidade int, maximo string, l calculo.Lancamento) calculo.Exame {
	return calculo.Exame{Oportunidade: oportunidade, ValorMaximo: dec(maximo), Lancamento: l}
}

// m9bEx10 é a oportunidade com valor máximo 10 e a nota dada.
func m9bEx10(oportunidade int, v string) calculo.Exame {
	return m9bExame(oportunidade, "10", m9Nota(v))
}

// m9bPerfilExame é o perfil Brasil com o exame dado; propria "" = sem nota própria.
func m9bPerfilExame(base calculo.PerfilEfetivo, forma calculo.FormaNotaExame, oportunidades int, propria string) calculo.PerfilEfetivo {
	base.ExameOportunidades = oportunidades
	base.ExameNotaFinal = forma
	base.ExamePesoMedia, base.ExamePesoExame = 1, 1
	base.ExameNotaAprovacao = nil
	if propria != "" {
		d := dec(propria)
		base.ExameNotaAprovacao = &d
	}
	return base
}

// m9bNotaFinal é a nota final sem ajuste a partir da média final, pelo perfil.
func m9bNotaFinal(m *calculo.MediaFinal, p calculo.PerfilEfetivo) calculo.NotaFinal {
	return calculo.ComporNotaFinal(m, nil, p)
}

type exameEsperado struct {
	situacao   calculo.SituacaoResultado
	final      string // "" = Final nil
	aprovadoEm int
	motivo     calculo.MotivoExame
	aplicavel  bool
}

// m9bConferirExame aplica o exame, calcula o resultado e confere os dois. Devolve a nota
// final depois do exame.
func m9bConferirExame(t *testing.T, n calculo.NotaFinal, exames []calculo.Exame, abertos int, freq *decimal.Decimal,
	p calculo.PerfilEfetivo, e exameEsperado) calculo.NotaFinal {
	t.Helper()
	calculadaAntes, ajusteAntes := n.Calculada, n.Ajuste
	nf := calculo.AplicarExame(n, exames, abertos, p)
	if nf.Exame == nil {
		t.Fatalf("NotaFinal.Exame nil, esperado o resultado do exame")
	}
	if nf.Exame.Aplicavel != e.aplicavel || nf.Exame.Motivo != e.motivo {
		t.Fatalf("exame aplicável %v (%q), esperado %v (%q)", nf.Exame.Aplicavel, nf.Exame.Motivo, e.aplicavel, e.motivo)
	}
	if nf.Exame.AprovadoEm != e.aprovadoEm {
		t.Fatalf("AprovadoEm = %d, esperado %d", nf.Exame.AprovadoEm, e.aprovadoEm)
	}
	if nf.AprovadaNoExame() != (e.aprovadoEm > 0) {
		t.Fatalf("AprovadaNoExame = %v com AprovadoEm %d", nf.AprovadaNoExame(), e.aprovadoEm)
	}
	if len(nf.Exame.Oportunidades) != len(exames) {
		t.Fatalf("Oportunidades %d, esperadas as %d recebidas", len(nf.Exame.Oportunidades), len(exames))
	}
	// A média calculada e o ajuste nunca mudam (RN-13: a média original nunca é apagada).
	mesmaMedia := (nf.Calculada == nil) == (calculadaAntes == nil) &&
		(calculadaAntes == nil || (nf.Calculada.Exibida.Equal(calculadaAntes.Exibida) && nf.Calculada.Exata.Cmp(calculadaAntes.Exata) == 0))
	mesmoAjuste := (nf.Ajuste == nil) == (ajusteAntes == nil) && (ajusteAntes == nil || nf.Ajuste.Equal(*ajusteAntes))
	if !mesmaMedia || !mesmoAjuste {
		t.Fatalf("o exame mudou a calculada ou o ajuste: %+v", nf)
	}
	switch {
	case e.final == "" && nf.Final != nil:
		t.Fatalf("final %s, esperada nula", nf.Final)
	case e.final != "" && (nf.Final == nil || !nf.Final.Equal(dec(e.final))):
		t.Fatalf("final %v, esperada %s", nf.Final, e.final)
	}
	conferirSituacao(t, calculo.CalcResultado(nf, freq, abertos, p), e.situacao)
	return nf
}

// m9bConferirOportunidade confere a nota e as marcas de uma oportunidade recebida.
func m9bConferirOportunidade(t *testing.T, nf calculo.NotaFinal, i int, nota string, aprova, ignorada bool) {
	t.Helper()
	o := nf.Exame.Oportunidades[i]
	m9ConferirNota(t, o.Nota, nota)
	if o.Aprova != aprova || o.Ignorada != ignorada {
		t.Fatalf("oportunidade %d: Aprova %v, Ignorada %v; esperadas %v e %v", o.Oportunidade, o.Aprova, o.Ignorada, aprova, ignorada)
	}
}

func TestAprovadaNoExame(t *testing.T) {
	if (calculo.NotaFinal{}).AprovadaNoExame() {
		t.Error("sem exame não aprova no exame")
	}
	if (calculo.NotaFinal{Exame: &calculo.ResultadoExame{Aplicavel: true}}).AprovadaNoExame() {
		t.Error("AprovadoEm 0 não aprova")
	}
	if !(calculo.NotaFinal{Exame: &calculo.ResultadoExame{Aplicavel: true, AprovadoEm: 2}}).AprovadaNoExame() {
		t.Error("AprovadoEm 2 aprova no exame")
	}
}

// CalcResultado e ResultadoGeralBoletim respeitam a aprovação no exame (5.4): o aluno pode
// aprovar com a nota própria (5,9 com aprovação 6,0) ou ficar com a média (D-93 A).
func TestResultadoRespeitaAprovacaoNoExame(t *testing.T) {
	p := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameMediaComExame, 1, "5.0")
	f := dec("5.9")
	aprovada := calculo.NotaFinal{Calculada: mediaDecimal("5.2", 1), Final: &f, Comparada: f.Rat(),
		Exame: &calculo.ResultadoExame{Aplicavel: true, Forma: calculo.ExameMediaComExame, AprovadoEm: 1}}
	conferirSituacao(t, calculo.CalcResultado(aprovada, ptr("90"), 0, p), calculo.SituacaoAprovado)
	conferirSituacao(t, calculo.CalcResultado(aprovada, ptr("70"), 0, p), calculo.SituacaoReprovadoFrequencia)
	semExame := aprovada
	semExame.Exame = nil
	conferirSituacao(t, calculo.CalcResultado(semExame, ptr("90"), 0, p), calculo.SituacaoReprovadoNota)

	linha := calculo.LinhaAnual{NotaFinal: aprovada, Perfil: p, Resultado: calculo.CalcResultado(aprovada, ptr("90"), 0, p)}
	conferirSituacao(t, calculo.ResultadoGeralBoletim([]calculo.LinhaAnual{linha}, ptr("90"), 0), calculo.SituacaoAprovado)
}

func TestCTM9_24_ExameBrasil(t *testing.T) {
	p := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 1, "")
	freq := ptr("90")
	m52 := func(pp calculo.PerfilEfetivo) calculo.NotaFinal { return m9bNotaFinal(mediaDecimal("5.2", 1), pp) }

	t.Run("CT-M9-24 (a) 6,5 → aprovado com 6,5", func(t *testing.T) {
		nf := m9bConferirExame(t, m52(p), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, p,
			exameEsperado{calculo.SituacaoAprovado, "6.5", 1, "", true})
		if !nf.Calculada.Exibida.Equal(dec("5.2")) {
			t.Fatalf("calculada %s", nf.Calculada.Exibida)
		}
		m9bConferirOportunidade(t, nf, 0, "6.5", true, false)
		if !nf.Exame.Limiar.Equal(dec("6.0")) || nf.Exame.Forma != calculo.ExameNotaDoExame {
			t.Fatalf("limiar %s, forma %q", nf.Exame.Limiar, nf.Exame.Forma)
		}
	})
	t.Run("CT-M9-24 (b) 5,5 → reprovado_nota, final 5,2, exame ao lado", func(t *testing.T) {
		nf := m9bConferirExame(t, m52(p), []calculo.Exame{m9bEx10(1, "5.5")}, 0, freq, p,
			exameEsperado{calculo.SituacaoReprovadoNota, "5.2", 0, "", true})
		m9bConferirOportunidade(t, nf, 0, "5.5", false, false)
	})
	t.Run("CT-M9-24 (c) ausente → reprovado_nota, 5,2", func(t *testing.T) {
		nf := m9bConferirExame(t, m52(p), []calculo.Exame{m9bExame(1, "10", m9Ausente)}, 0, freq, p,
			exameEsperado{calculo.SituacaoReprovadoNota, "5.2", 0, "", true})
		m9bConferirOportunidade(t, nf, 0, "", false, false)
	})
	t.Run("CT-M9-24 (d) média 6,0 com exame 9,0 lançado → aprovado_na_media, 6,0", func(t *testing.T) {
		nf := m9bConferirExame(t, m9bNotaFinal(mediaDecimal("6.0", 1), p), []calculo.Exame{m9bEx10(1, "9.0")}, 0, freq, p,
			exameEsperado{calculo.SituacaoAprovado, "6.0", 0, calculo.ExameAprovadoNaMedia, false})
		if nf.Exame.Oportunidades[0].Oportunidade != 1 {
			t.Fatalf("%+v", nf.Exame.Oportunidades)
		}
		m9bConferirOportunidade(t, nf, 0, "9.0", false, false)
	})
	t.Run("CT-M9-24 (e) frequência 70% e exame 7,0 → final 7,0, reprovado_frequencia", func(t *testing.T) {
		m9bConferirExame(t, m52(p), []calculo.Exame{m9bEx10(1, "7.0")}, 0, ptr("70"), p,
			exameEsperado{calculo.SituacaoReprovadoFrequencia, "7.0", 1, "", true})
	})
	t.Run("CT-M9-24 (f) sem reprovação, média 3,0 → sem_reprovacao, promovido", func(t *testing.T) {
		pp := p
		pp.PermiteReprovacao = false
		m9bConferirExame(t, m9bNotaFinal(mediaDecimal("3.0", 1), pp), []calculo.Exame{m9bEx10(1, "7.0")}, 0, freq, pp,
			exameEsperado{calculo.SituacaoPromovido, "3.0", 0, calculo.ExameSemReprovacao, false})
	})
	t.Run("CT-M9-24 (g) 2 oportunidades", func(t *testing.T) {
		p2 := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 2, "")
		nf := m9bConferirExame(t, m52(p2), []calculo.Exame{m9bEx10(1, "5.5"), m9bEx10(2, "6.5")}, 0, freq, p2,
			exameEsperado{calculo.SituacaoAprovado, "6.5", 2, "", true})
		m9bConferirOportunidade(t, nf, 0, "5.5", false, false)
		m9bConferirOportunidade(t, nf, 1, "6.5", true, false)

		m9bConferirExame(t, m52(p2), []calculo.Exame{m9bExame(1, "10", m9Ausente), m9bEx10(2, "6.0")}, 0, freq, p2,
			exameEsperado{calculo.SituacaoAprovado, "6.0", 2, "", true}) // a borda inclui

		nf = m9bConferirExame(t, m52(p2), []calculo.Exame{m9bEx10(1, "6.5"), m9bEx10(2, "9.0")}, 0, freq, p2,
			exameEsperado{calculo.SituacaoAprovado, "6.5", 1, "", true})
		m9bConferirOportunidade(t, nf, 1, "9.0", false, true) // a 2ª é ignorada
	})
	t.Run("CT-M9-24 (h) 59,5/100: 5,95 exibida 6,0", func(t *testing.T) {
		m9bConferirExame(t, m52(p), []calculo.Exame{m9bExame(1, "100", m9Nota("59.5"))}, 0, freq, p,
			exameEsperado{calculo.SituacaoAprovado, "6.0", 1, "", true})
		exata := p
		exata.BaseAprovacao = calculo.BaseAprovacaoExata
		nf := m9bConferirExame(t, m52(exata), []calculo.Exame{m9bExame(1, "100", m9Nota("59.5"))}, 0, freq, exata,
			exameEsperado{calculo.SituacaoReprovadoNota, "5.2", 0, "", true})
		m9ConferirRat(t, nf.Exame.Oportunidades[0].Nota.Exata, 119, 20)
	})
	t.Run("CT-M9-24 (i) nenhum período com nota → sem_media, sem_dados", func(t *testing.T) {
		m9bConferirExame(t, m9bNotaFinal(nil, p), []calculo.Exame{m9bEx10(1, "7.0")}, 0, freq, p,
			exameEsperado{calculo.SituacaoSemDados, "", 0, calculo.ExameSemMedia, false})
	})
	t.Run("CT-M9-24 (j) exameOportunidades 0 com exame lançado → desligado, 5,2", func(t *testing.T) {
		p0 := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 0, "")
		m9bConferirExame(t, m52(p0), []calculo.Exame{m9bEx10(1, "9.0")}, 0, freq, p0,
			exameEsperado{calculo.SituacaoReprovadoNota, "5.2", 0, calculo.ExameDesligado, false})
	})
	t.Run("CT-M9-24 (k) média 7,0 e frequência 70% → aprovado_na_media, reprovado_frequencia", func(t *testing.T) {
		m9bConferirExame(t, m9bNotaFinal(mediaDecimal("7.0", 1), p), nil, 0, ptr("70"), p,
			exameEsperado{calculo.SituacaoReprovadoFrequencia, "7.0", 0, calculo.ExameAprovadoNaMedia, false})
	})
	t.Run("CT-M9-24 (l) um período da linha aberto → periodos_abertos, em_curso, 5,2", func(t *testing.T) {
		m9bConferirExame(t, m52(p), []calculo.Exame{m9bEx10(1, "7.0")}, 1, freq, p,
			exameEsperado{calculo.SituacaoEmCurso, "5.2", 0, calculo.ExamePeriodosAbertos, false})
	})
	t.Run("CT-M9-24 (m) nota própria 4,0, média 2,0, exame 5,0", func(t *testing.T) {
		pa := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 1, "4.0")
		m9bConferirExame(t, m9bNotaFinal(mediaDecimal("2.0", 1), pa), []calculo.Exame{m9bEx10(1, "5.0")}, 0, freq, pa,
			exameEsperado{calculo.SituacaoAprovado, "5.0", 1, "", true})
		pc := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameMediaComExame, 1, "4.0")
		nf := m9bConferirExame(t, m9bNotaFinal(mediaDecimal("2.0", 1), pc), []calculo.Exame{m9bEx10(1, "5.0")}, 0, freq, pc,
			exameEsperado{calculo.SituacaoReprovadoNota, "2.0", 0, "", true})
		m9ConferirNota(t, nf.Exame.Oportunidades[0].ComExame, "3.5")
	})
	t.Run("CT-M9-24 (n) sem exame no perfil e nenhum recebido: Exame nil e a NotaFinal do M8", func(t *testing.T) {
		p0 := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 0, "")
		n := m52(p0)
		nf := calculo.AplicarExame(n, nil, 0, p0)
		if nf.Exame != nil || !reflect.DeepEqual(nf, n) {
			t.Fatalf("a NotaFinal devia ser a do M8, campo a campo: %+v", nf)
		}
	})
	t.Run("CT-M9-24 (o) dispensado na 1ª vale ausência; 6,5 na 2ª → aprovado na 2ª", func(t *testing.T) {
		p2 := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 2, "")
		nf := m9bConferirExame(t, m52(p2), []calculo.Exame{m9bExame(1, "10", m9Dispensado), m9bEx10(2, "6.5")}, 0, freq, p2,
			exameEsperado{calculo.SituacaoAprovado, "6.5", 2, "", true})
		m9bConferirOportunidade(t, nf, 0, "", false, false)
	})
	t.Run("CT-M9-24 (p) oportunidade 1 repetida: vale a primeira (5,5), a outra é ignorada", func(t *testing.T) {
		nf := m9bConferirExame(t, m52(p), []calculo.Exame{m9bEx10(1, "5.5"), m9bEx10(1, "6.5")}, 0, freq, p,
			exameEsperado{calculo.SituacaoReprovadoNota, "5.2", 0, "", true})
		m9bConferirOportunidade(t, nf, 1, "6.5", false, true)
	})
	t.Run("CT-M9-24 (q) o conceito da linha é o da nota final depois do exame", func(t *testing.T) {
		pq := p
		pq.Expressao = calculo.ExpressaoNumeroEConceito
		pq.Conceitos = []calculo.Conceito{{NotaDe: dec("0"), Rotulo: "Insuficiente"}, {NotaDe: dec("6.0"), Rotulo: "Suficiente"}}
		periodos := m9bQuatroFechados(26, 50, pq) // 26/50 em cada: média 5,2
		l := linhaAnualM9b(periodos, calculo.ExtrasDaLinha{Exames: []calculo.Exame{m9bEx10(1, "6.5")}}, 0, pq)
		if l.NotaFinal.Final == nil || !l.NotaFinal.Final.Equal(dec("6.5")) {
			t.Fatalf("final %v, esperada 6,5", l.NotaFinal.Final)
		}
		if l.Conceito != "Suficiente" {
			t.Fatalf("conceito %q, esperado Suficiente (o da média 5,2 seria Insuficiente)", l.Conceito)
		}
		conferirSituacao(t, l.Resultado, calculo.SituacaoAprovado)
	})
	t.Run("CT-M9-24 (r) nota própria 4,0, média 5,5 e exame 4,5 → aprovado, final 5,5 (D-93 A)", func(t *testing.T) {
		pr := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 1, "4.0")
		nf := m9bConferirExame(t, m9bNotaFinal(mediaDe(big.NewRat(11, 2), 1), pr), []calculo.Exame{m9bEx10(1, "4.5")}, 0, freq, pr,
			exameEsperado{calculo.SituacaoAprovado, "5.5", 1, "", true})
		m9ConferirRat(t, nf.Comparada, 11, 2)
	})
}

// m9bQuatroFechados são quatro períodos fechados por objetivos, cada um com at A em cad
// cadastrados (todos avaliados), fechados em dias seguidos com o instantâneo p.
func m9bQuatroFechados(at, cad int, p calculo.PerfilEfetivo) []calculo.PeriodoDaLinha {
	return m9bFechados(p, [][2]int{{at, cad}, {at, cad}, {at, cad}, {at, cad}})
}

func m9bFechados(p calculo.PerfilEfetivo, contagens [][2]int) []calculo.PeriodoDaLinha {
	out := make([]calculo.PeriodoDaLinha, len(contagens))
	for i, c := range contagens {
		out[i] = calculo.PeriodoDaLinha{Numero: i + 1, Peso: dec("1"),
			Fechado: congelada(c[0], c[1], c[1], p, dia.Add(time.Duration(i)*24*time.Hour))}
	}
	return out
}

func TestCTM9_25_ExamePY(t *testing.T) {
	// a confirmar (ADR-0017, item 2): a quantidade de oportunidades (1 ou 2) também.
	py := m9bPerfilExame(perfilParaguaiDeTeste(), calculo.ExameNotaDoExame, 2, "")
	exames := []calculo.Exame{m9bExame(1, "50", m9Nota("29")), m9bExame(2, "50", m9Nota("36"))}
	t.Run("CT-M9-25 nota_do_exame: 58% → 1; 72% → 3, aprovado na 2ª", func(t *testing.T) {
		nf := m9bConferirExame(t, m9bNotaFinal(mediaDecimal("1", 0), py), exames, 0, ptr("90"), py,
			exameEsperado{calculo.SituacaoAprovado, "3", 2, "", true})
		m9bConferirOportunidade(t, nf, 0, "1", false, false)
		m9bConferirOportunidade(t, nf, 1, "3", true, false)
		if !nf.Calculada.Exibida.Equal(dec("1")) {
			t.Fatal("a média 1 fica guardada")
		}
	})
	t.Run("CT-M9-25 variante limitada_a_aprovacao (sem fonte, a confirmar) → aprovado com 2", func(t *testing.T) {
		lim := m9bPerfilExame(perfilParaguaiDeTeste(), calculo.ExameLimitadaAAprovacao, 2, "")
		m9bConferirExame(t, m9bNotaFinal(mediaDecimal("1", 0), lim), exames, 0, ptr("90"), lim,
			exameEsperado{calculo.SituacaoAprovado, "2", 2, "", true})
	})
}

func TestCTM9_26_ExameAR(t *testing.T) {
	// a confirmar (ADR-0017, item 2); a nota própria 4 é a regra da Res. 587/11 da Província
	// de Buenos Aires, revogada pela 1650/24, com vigência a confirmar.
	ar := perfilArgentinaDeTeste()
	freq := ptr("90")
	m := func(v string, p calculo.PerfilEfetivo) calculo.NotaFinal { return m9bNotaFinal(mediaDecimal(v, 0), p) }
	t.Run("CT-M9-26 (a) sem nota própria: 6 reprova, 8 aprova na 2ª", func(t *testing.T) {
		p := m9bPerfilExame(ar, calculo.ExameNotaDoExame, 2, "")
		nf := m9bConferirExame(t, m("5", p), []calculo.Exame{m9bEx10(1, "6"), m9bEx10(2, "8")}, 0, freq, p,
			exameEsperado{calculo.SituacaoAprovado, "8", 2, "", true})
		m9bConferirOportunidade(t, nf, 0, "6", false, false)
	})
	t.Run("CT-M9-26 (b) nota própria 4: aprovado na 1ª com 6, a 2ª ignorada", func(t *testing.T) {
		p := m9bPerfilExame(ar, calculo.ExameNotaDoExame, 2, "4")
		nf := m9bConferirExame(t, m("5", p), []calculo.Exame{m9bEx10(1, "6"), m9bEx10(2, "8")}, 0, freq, p,
			exameEsperado{calculo.SituacaoAprovado, "6", 1, "", true})
		m9bConferirOportunidade(t, nf, 1, "8", false, true)
	})
	t.Run("CT-M9-26 (c) média 2 e 5/10 com nota própria 4", func(t *testing.T) {
		p := m9bPerfilExame(ar, calculo.ExameNotaDoExame, 2, "4")
		m9bConferirExame(t, m("2", p), []calculo.Exame{m9bEx10(1, "5")}, 0, freq, p,
			exameEsperado{calculo.SituacaoAprovado, "5", 1, "", true})

		c := m9bPerfilExame(ar, calculo.ExameMediaComExame, 2, "4")
		nf := m9bConferirExame(t, m("2", c), []calculo.Exame{m9bEx10(1, "5")}, 0, freq, c,
			exameEsperado{calculo.SituacaoAprovado, "4", 1, "", true}) // 3,5 → exibida 4, base exibida
		m9ConferirRat(t, nf.Exame.Oportunidades[0].ComExame.Exata, 7, 2)

		ce := c
		ce.BaseAprovacao = calculo.BaseAprovacaoExata
		m9bConferirExame(t, m("2", ce), []calculo.Exame{m9bEx10(1, "5")}, 0, freq, ce,
			exameEsperado{calculo.SituacaoReprovadoNota, "2", 0, "", true}) // 3,5 < 4 na exata
	})
	t.Run("CT-M9-26 (d) nota própria 4, média 5 e 4/10 → aprovado, final 5 (D-93 A)", func(t *testing.T) {
		p := m9bPerfilExame(ar, calculo.ExameNotaDoExame, 2, "4")
		m9bConferirExame(t, m("5", p), []calculo.Exame{m9bEx10(1, "4")}, 0, freq, p,
			exameEsperado{calculo.SituacaoAprovado, "5", 1, "", true})
	})
}

func TestCTM9_27_OrdemAjusteExame(t *testing.T) {
	freq := ptr("90")
	ajustado := func(p calculo.PerfilEfetivo, ajuste string) calculo.NotaFinal {
		return calculo.ComporNotaFinal(mediaDecimal("5.2", 1), ptr(ajuste), p)
	}
	t.Run("CT-M9-27 (a) ajuste 5,7 e exame 6,5: o exame parte do ajuste e aprova com 6,5", func(t *testing.T) {
		p := m9bPerfilExame(perfilComAjuste(calculo.AjusteLimitado, "1"), calculo.ExameNotaDoExame, 1, "")
		nf := m9bConferirExame(t, ajustado(p, "5.7"), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, p,
			exameEsperado{calculo.SituacaoAprovado, "6.5", 1, "", true})
		if !nf.Calculada.Exibida.Equal(dec("5.2")) || nf.Ajuste == nil || !nf.Ajuste.Equal(dec("5.7")) {
			t.Fatalf("calculada e ajuste na memória: %+v", nf)
		}
	})
	t.Run("CT-M9-27 (b) ajuste 6,0 → aprovado pelo ajuste, aprovado_na_media", func(t *testing.T) {
		p := m9bPerfilExame(perfilComAjuste(calculo.AjusteLimitado, "1"), calculo.ExameNotaDoExame, 1, "")
		m9bConferirExame(t, ajustado(p, "6.0"), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, p,
			exameEsperado{calculo.SituacaoAprovado, "6.0", 0, calculo.ExameAprovadoNaMedia, false})
	})
	t.Run("CT-M9-27 (c) media_com_exame, nota própria 5,0: (5,7 + 6,5) ÷ 2 = 6,1, a base é o ajuste", func(t *testing.T) {
		p := m9bPerfilExame(perfilComAjuste(calculo.AjusteLimitado, "1"), calculo.ExameMediaComExame, 1, "5.0")
		m9bConferirExame(t, ajustado(p, "5.7"), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, p,
			exameEsperado{calculo.SituacaoAprovado, "6.1", 1, "", true})
	})
}

func TestCTM9_35_ExameMediaComExame(t *testing.T) {
	freq := ptr("90")
	c := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameMediaComExame, 1, "5.0")
	m := func(v string, p calculo.PerfilEfetivo) calculo.NotaFinal { return m9bNotaFinal(mediaDecimal(v, 1), p) }
	com := func(nf calculo.NotaFinal, i int, esperada string) {
		t.Helper()
		m9ConferirNota(t, nf.Exame.Oportunidades[i].ComExame, esperada)
	}

	t.Run("CT-M9-35 (a) média 5,2 e exame 6,5: 5,85 → 5,9, aprovado", func(t *testing.T) {
		nf := m9bConferirExame(t, m("5.2", c), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, c,
			exameEsperado{calculo.SituacaoAprovado, "5.9", 1, "", true})
		m9ConferirRat(t, nf.Exame.Oportunidades[0].ComExame.Exata, 117, 20)
		if !nf.Exame.Limiar.Equal(dec("5.0")) {
			t.Fatalf("limiar %s, esperado 5,0 (a nota própria)", nf.Exame.Limiar)
		}
	})
	t.Run("CT-M9-35 (b) média exata 103/20: nota_exata 5,8; nota_arredondada 5,9 (D-97)", func(t *testing.T) {
		media := mediaDe(big.NewRat(103, 20), 1)
		nf := m9bConferirExame(t, m9bNotaFinal(media, c), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, c,
			exameEsperado{calculo.SituacaoAprovado, "5.8", 1, "", true})
		m9ConferirRat(t, nf.Exame.Oportunidades[0].ComExame.Exata, 233, 40)
		arr := c
		arr.MediaAnual = calculo.CriterioMediaArredondada
		m9bConferirExame(t, m9bNotaFinal(media, arr), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, arr,
			exameEsperado{calculo.SituacaoAprovado, "5.9", 1, "", true})
	})
	t.Run("CT-M9-35 (c) média 3,0 e exame 6,0: 4,5 < 5,0 → reprovado, final 3,0", func(t *testing.T) {
		nf := m9bConferirExame(t, m("3.0", c), []calculo.Exame{m9bEx10(1, "6.0")}, 0, freq, c,
			exameEsperado{calculo.SituacaoReprovadoNota, "3.0", 0, "", true})
		com(nf, 0, "4.5")
	})
	t.Run("CT-M9-35 (d) média 5,8 e exame 4,4: 5,1 aprova, final 5,8 (D-93 A)", func(t *testing.T) {
		nf := m9bConferirExame(t, m("5.8", c), []calculo.Exame{m9bEx10(1, "4.4")}, 0, freq, c,
			exameEsperado{calculo.SituacaoAprovado, "5.8", 1, "", true})
		com(nf, 0, "5.1")
	})
	t.Run("CT-M9-35 (e) 2 oportunidades, 3,0 e 5,0: aprovado na 2ª, final 5,2", func(t *testing.T) {
		c2 := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameMediaComExame, 2, "5.0")
		nf := m9bConferirExame(t, m("5.2", c2), []calculo.Exame{m9bEx10(1, "3.0"), m9bEx10(2, "5.0")}, 0, freq, c2,
			exameEsperado{calculo.SituacaoAprovado, "5.2", 2, "", true})
		com(nf, 0, "4.1") // cada oportunidade faz a conta com a média, e não com o exame anterior
		com(nf, 1, "5.1")
	})
	t.Run("CT-M9-35 (f) média 4,0 e exame 6,0: 5,0, a borda inclui", func(t *testing.T) {
		m9bConferirExame(t, m("4.0", c), []calculo.Exame{m9bEx10(1, "6.0")}, 0, freq, c,
			exameEsperado{calculo.SituacaoAprovado, "5.0", 1, "", true})
	})
	t.Run("CT-M9-35 (g) média 4,0 e exame 5,95", func(t *testing.T) {
		ex := []calculo.Exame{m9bEx10(1, "5.95")}
		nf := m9bConferirExame(t, m("4.0", c), ex, 0, freq, c, exameEsperado{calculo.SituacaoAprovado, "5.0", 1, "", true})
		m9ConferirRat(t, nf.Exame.Oportunidades[0].ComExame.Exata, 199, 40) // 4,975
		exata := c
		exata.BaseAprovacao = calculo.BaseAprovacaoExata
		m9bConferirExame(t, m("4.0", exata), ex, 0, freq, exata, exameEsperado{calculo.SituacaoReprovadoNota, "4.0", 0, "", true})
		for _, base := range []calculo.BaseAprovacao{calculo.BaseAprovacaoExibida, calculo.BaseAprovacaoExata} {
			arr := c
			arr.MediaAnual = calculo.CriterioMediaArredondada
			arr.BaseAprovacao = base
			nf := m9bConferirExame(t, m("4.0", arr), ex, 0, freq, arr, exameEsperado{calculo.SituacaoAprovado, "5.0", 1, "", true})
			m9ConferirRat(t, nf.Exame.Oportunidades[0].ComExame.Exata, 5, 1) // o exame entra por 6,0
		}
	})
	t.Run("CT-M9-35 (h) média 3,5 e exame 6,5: pesos 6 e 4 → 4,7, reprovado; 1 e 1 → 5,0, aprovado", func(t *testing.T) {
		c64 := c
		c64.ExamePesoMedia, c64.ExamePesoExame = 6, 4
		nf := m9bConferirExame(t, m("3.5", c64), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, c64,
			exameEsperado{calculo.SituacaoReprovadoNota, "3.5", 0, "", true})
		com(nf, 0, "4.7")
		m9bConferirExame(t, m("3.5", c), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, c,
			exameEsperado{calculo.SituacaoAprovado, "5.0", 1, "", true})
	})
	t.Run("CT-M9-35 (i) sem nota própria (= 6,0): 5,9 < 6,0 → reprovado, final 5,2", func(t *testing.T) {
		ci := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameMediaComExame, 1, "")
		nf := m9bConferirExame(t, m("5.2", ci), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, ci,
			exameEsperado{calculo.SituacaoReprovadoNota, "5.2", 0, "", true})
		com(nf, 0, "5.9")
	})
	t.Run("CT-M9-35 (j) pesos do exame 0 e 0 valem 1 e 1 → 5,9, sem divisão por zero", func(t *testing.T) {
		c0 := c
		c0.ExamePesoMedia, c0.ExamePesoExame = 0, 0
		m9bConferirExame(t, m("5.2", c0), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, c0,
			exameEsperado{calculo.SituacaoAprovado, "5.9", 1, "", true})
	})
}

func TestCTM9_36_ExameLimitadoAAprovacao(t *testing.T) {
	freq := ptr("90")
	d := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameLimitadaAAprovacao, 1, "")
	m52 := func(p calculo.PerfilEfetivo) calculo.NotaFinal { return m9bNotaFinal(mediaDecimal("5.2", 1), p) }
	t.Run("CT-M9-36 (a) 6,5 → aprovado com 6,0, Comparada 6,0, exame ao lado", func(t *testing.T) {
		nf := m9bConferirExame(t, m52(d), []calculo.Exame{m9bEx10(1, "6.5")}, 0, freq, d,
			exameEsperado{calculo.SituacaoAprovado, "6.0", 1, "", true})
		m9ConferirRat(t, nf.Comparada, 6, 1)
		m9bConferirOportunidade(t, nf, 0, "6.5", true, false)
	})
	t.Run("CT-M9-36 (b) 5,5 → reprovado_nota, 5,2", func(t *testing.T) {
		m9bConferirExame(t, m52(d), []calculo.Exame{m9bEx10(1, "5.5")}, 0, freq, d,
			exameEsperado{calculo.SituacaoReprovadoNota, "5.2", 0, "", true})
	})
	t.Run("CT-M9-36 (c) 6,0 → aprovado com 6,0", func(t *testing.T) {
		m9bConferirExame(t, m52(d), []calculo.Exame{m9bEx10(1, "6.0")}, 0, freq, d,
			exameEsperado{calculo.SituacaoAprovado, "6.0", 1, "", true})
	})
	t.Run("CT-M9-36 (d) 59,5/100: base exibida aprova com 6,0; base exata reprova com 5,2", func(t *testing.T) {
		ex := []calculo.Exame{m9bExame(1, "100", m9Nota("59.5"))}
		m9bConferirExame(t, m52(d), ex, 0, freq, d, exameEsperado{calculo.SituacaoAprovado, "6.0", 1, "", true})
		exata := d
		exata.BaseAprovacao = calculo.BaseAprovacaoExata
		m9bConferirExame(t, m52(exata), ex, 0, freq, exata, exameEsperado{calculo.SituacaoReprovadoNota, "5.2", 0, "", true})
	})
}

func TestCTM9_37_ExameNaDisciplinaPorObjetivos(t *testing.T) {
	for _, crit := range []calculo.CriterioMedia{calculo.CriterioMediaExata, calculo.CriterioMediaArredondada} {
		t.Run("CT-M9-37 "+string(crit), func(t *testing.T) {
			p := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 1, "")
			p.MediaAnual = crit
			periodos := m9bFechados(p, [][2]int{{5, 10}, {5, 10}, {6, 10}, {5, 10}})
			l := linhaAnualM9b(periodos, calculo.ExtrasDaLinha{Exames: []calculo.Exame{m9bEx10(1, "7.0")}}, 0, p)
			if l.NotaFinal.Calculada == nil || !l.NotaFinal.Calculada.Exibida.Equal(dec("5.3")) {
				t.Fatalf("média %+v, esperada 21/4 → 5,3", l.NotaFinal.Calculada)
			}
			if l.NotaFinal.Final == nil || !l.NotaFinal.Final.Equal(dec("7.0")) {
				t.Fatalf("final %v, esperada 7,0 (aprovado no exame)", l.NotaFinal.Final)
			}
			if !l.NotaFinal.AprovadaNoExame() {
				t.Fatal("aprovado no exame")
			}
			conferirSituacao(t, l.Resultado, calculo.SituacaoAprovado)
		})
	}
}

func TestCTM9_38_ReaberturaDepoisDoExame(t *testing.T) {
	freq := ptr("90")
	a := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 1, "")
	m := func(v string, p calculo.PerfilEfetivo) calculo.NotaFinal { return m9bNotaFinal(mediaDecimal(v, 1), p) }
	ex := []calculo.Exame{m9bEx10(1, "6.5")}

	t.Run("CT-M9-38 antes: média 5,2 → aprovado com 6,5", func(t *testing.T) {
		m9bConferirExame(t, m("5.2", a), ex, 0, freq, a, exameEsperado{calculo.SituacaoAprovado, "6.5", 1, "", true})
	})
	t.Run("CT-M9-38 (a) refechado com 5,6: o exame continua valendo, 6,5", func(t *testing.T) {
		m9bConferirExame(t, m("5.6", a), ex, 0, freq, a, exameEsperado{calculo.SituacaoAprovado, "6.5", 1, "", true})
	})
	t.Run("CT-M9-38 (b) refechado com 6,1: o exame não conta, aprovado_na_media", func(t *testing.T) {
		nf := m9bConferirExame(t, m("6.1", a), ex, 0, freq, a,
			exameEsperado{calculo.SituacaoAprovado, "6.1", 0, calculo.ExameAprovadoNaMedia, false})
		m9bConferirOportunidade(t, nf, 0, "6.5", false, false) // só na memória
	})
	t.Run("CT-M9-38 (c) ainda aberto, 5,6 ao vivo → em_curso, periodos_abertos", func(t *testing.T) {
		m9bConferirExame(t, m("5.6", a), ex, 1, freq, a,
			exameEsperado{calculo.SituacaoEmCurso, "5.6", 0, calculo.ExamePeriodosAbertos, false})
	})
	t.Run("CT-M9-38 (d) refechado com 5,6, exames 5,5 e 6,5 → aprovado na 2ª", func(t *testing.T) {
		a2 := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 2, "")
		m9bConferirExame(t, m("5.6", a2), []calculo.Exame{m9bEx10(1, "5.5"), m9bEx10(2, "6.5")}, 0, freq, a2,
			exameEsperado{calculo.SituacaoAprovado, "6.5", 2, "", true})
	})
	t.Run("CT-M9-38 (e) media_com_exame (5,0), refechado com 5,6: 6,05 → 6,1", func(t *testing.T) {
		c := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameMediaComExame, 1, "5.0")
		m9bConferirExame(t, m("5.6", c), ex, 0, freq, c, exameEsperado{calculo.SituacaoAprovado, "6.1", 1, "", true})
	})
}

func TestOportunidadesElegiveis(t *testing.T) {
	p2 := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 2, "")
	p3 := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 3, "")
	casos := []struct {
		nome string
		r    calculo.ResultadoExame
		p    calculo.PerfilEfetivo
		quer []int
	}{
		{"não aplicável → nenhuma", calculo.ResultadoExame{Motivo: calculo.ExameAprovadoNaMedia}, p2, nil},
		{"aplicável, sem aprovação → 1 a ExameOportunidades", calculo.ResultadoExame{Aplicavel: true}, p2, []int{1, 2}},
		{"aprovado na 1ª → só a 1ª (para correção)", calculo.ResultadoExame{Aplicavel: true, AprovadoEm: 1}, p2, []int{1}},
		{"aprovado na 2ª de 3 → 1 e 2", calculo.ResultadoExame{Aplicavel: true, AprovadoEm: 2}, p3, []int{1, 2}},
		{"aplicável com 3 → 1, 2 e 3", calculo.ResultadoExame{Aplicavel: true}, p3, []int{1, 2, 3}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := calculo.OportunidadesElegiveis(c.r, c.p)
			if len(got) != len(c.quer) || (len(got) > 0 && !reflect.DeepEqual(got, c.quer)) {
				t.Fatalf("OportunidadesElegiveis = %v, esperado %v", got, c.quer)
			}
		})
	}
}
