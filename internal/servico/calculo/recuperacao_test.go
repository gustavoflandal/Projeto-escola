package calculo_test

import (
	"math/big"
	"testing"

	"alcance/internal/servico/calculo"
)

// Testes do M9b, recuperação do período (contrato do M9, 3.9, 5.3 e 12.1: CT-M9-20 a 23,
// 33, 34, 34b, 34c e 39). Os valores esperados são os do contrato, calculados à mão em
// fração exata. T17: escritos antes da implementação (etapa vermelha).

// m9bRec monta um instrumento de recuperação aplicado, com política de ausência "fora".
func m9bRec(peso, maximo string, l calculo.Lancamento) calculo.Instrumento {
	i := m9Instr(peso, maximo, l)
	i.Recuperacao = true
	return i
}

// m9bComuns48 são P1 4,0/10 e T1 5,6/10, peso 1 cada: P_orig = 12/25 = 0,48 (nota 4,8).
func m9bComuns48() []calculo.Instrumento {
	return []calculo.Instrumento{m9Instr("1", "10", m9Nota("4.0")), m9Instr("1", "10", m9Nota("5.6"))}
}

// m9bCom junta instrumentos comuns e de recuperação numa lista nova.
func m9bCom(comuns []calculo.Instrumento, mais ...calculo.Instrumento) []calculo.Instrumento {
	return append(append([]calculo.Instrumento{}, comuns...), mais...)
}

// m9bPerfil é o perfil Brasil com a forma de recuperação dada (pesos 1 e 1, sem teto, todos).
func m9bPerfil(forma calculo.FormaRecuperacao) calculo.PerfilEfetivo {
	p := perfilBrasilDeTeste()
	p.Recuperacao = forma
	p.PesoPeriodoRecuperacao, p.PesoRecuperacao = 1, 1
	p.ElegibilidadeRecuperacao = calculo.RecuperacaoTodos
	return p
}

// m9bComTeto devolve o perfil com o teto da recuperação.
func m9bComTeto(p calculo.PerfilEfetivo, teto string) calculo.PerfilEfetivo {
	t := dec(teto)
	p.TetoRecuperacao = &t
	return p
}

// m9bComPesos devolve o perfil com os pesos do período e da recuperação.
func m9bComPesos(p calculo.PerfilEfetivo, periodo, recuperacao int) calculo.PerfilEfetivo {
	p.PesoPeriodoRecuperacao, p.PesoRecuperacao = periodo, recuperacao
	return p
}

// perfilTabela1a5DeTeste é o "perfil com tabela 1–5" do contrato (12.1, convenções do M9b):
// a tabela do modelo PY (1 = [0, 60); 2 = [60, 70); 3 = [70, 80); 4 = [80, 90); 5 = [90, 100]),
// 0 casas, aprovação 2. Testa a regra numa tabela de faixas e NÃO é caso do Paraguai.
func perfilTabela1a5DeTeste() calculo.PerfilEfetivo {
	return perfilParaguaiDeTeste()
}

// recEsperada é o que um caso confere em PercentualPeriodo.Recuperacao.
type recEsperada struct {
	forma     calculo.FormaRecuperacao
	original  string // "" = Original nil
	aplicada  bool
	limitada  bool
	elegivel  *bool // nil = não confere
	melhor    [2]int64
	semMelhor bool // Melhor nil
}

func sim() *bool { b := true; return &b }
func nao() *bool { b := false; return &b }

// m9bConferirRec confere a etapa da recuperação de um período.
func m9bConferirRec(t *testing.T, r *calculo.ResultadoRecuperacao, e recEsperada) {
	t.Helper()
	if r == nil {
		t.Fatalf("PercentualPeriodo.Recuperacao nil, esperada a etapa da forma %q", e.forma)
	}
	if r.Forma != e.forma {
		t.Fatalf("forma %q, esperada %q", r.Forma, e.forma)
	}
	m9ConferirNota(t, r.Original, e.original)
	if r.Aplicada != e.aplicada {
		t.Fatalf("Aplicada = %v, esperada %v", r.Aplicada, e.aplicada)
	}
	if r.LimitadaAoTeto != e.limitada {
		t.Fatalf("LimitadaAoTeto = %v, esperada %v", r.LimitadaAoTeto, e.limitada)
	}
	if e.elegivel != nil && r.Elegivel != *e.elegivel {
		t.Fatalf("Elegivel = %v, esperada %v", r.Elegivel, *e.elegivel)
	}
	switch {
	case e.semMelhor:
		if r.Melhor != nil {
			t.Fatalf("Melhor = %s, esperada nil", r.Melhor.RatString())
		}
	case e.melhor[1] != 0:
		m9ConferirRat(t, r.Melhor, e.melhor[0], e.melhor[1])
	}
}

func TestPesoEfetivo(t *testing.T) {
	// O 0 vale 1 (perfil montado à mão no M8); qualquer outro valor volta igual.
	for _, c := range [][2]int{{0, 1}, {1, 1}, {2, 2}, {6, 6}, {10, 10}, {-1, -1}, {11, 11}} {
		if got := calculo.PesoEfetivo(c[0]); got != c[1] {
			t.Errorf("PesoEfetivo(%d) = %d, esperado %d", c[0], got, c[1])
		}
	}
}

func TestMelhorRecuperacao(t *testing.T) {
	t.Run("vale a maior razão entre as recuperações com nota; o resto fica fora", func(t *testing.T) {
		invalida := m9bRec("1", "0", m9Nota("9.0")) // máximo não positivo: dado incoerente
		is := []calculo.Instrumento{
			m9Instr("1", "10", m9Nota("9.5")), // comum: nunca é recuperação
			m9bRec("1", "10", m9Nota("6.0")),
			m9bRec("2", "20", m9Nota("14")), // 0,7
			m9bRec("1", "10", m9Ausente),
			m9bRec("1", "10", m9Dispensado),
			m9bRec("1", "10", m9Pendente),
			invalida,
		}
		m9ConferirRat(t, calculo.MelhorRecuperacao(is), 7, 10)
	})
	t.Run("sem nenhuma nota de recuperação → nil (D-82, sub-pergunta 2 A)", func(t *testing.T) {
		is := m9bCom(m9bComuns48(), m9bRec("1", "10", m9Ausente), m9bRec("1", "10", m9Pendente))
		if r := calculo.MelhorRecuperacao(is); r != nil {
			t.Fatalf("Melhor = %s, esperado nil", r.RatString())
		}
	})
	t.Run("outro máximo: 15/20 = 3/4", func(t *testing.T) {
		m9ConferirRat(t, calculo.MelhorRecuperacao([]calculo.Instrumento{m9bRec("1", "20", m9Nota("15"))}), 3, 4)
	})
}

func TestElegivelARecuperacao(t *testing.T) {
	n := func(s string) *calculo.Nota { return notaDecimal(s, 1) }
	todos := m9bPerfil(calculo.RecuperacaoSubstitutiva)
	vazia := m9bPerfil(calculo.RecuperacaoSubstitutiva)
	vazia.ElegibilidadeRecuperacao = "" // "" vale todos
	abaixo := m9bPerfil(calculo.RecuperacaoSubstitutiva)
	abaixo.ElegibilidadeRecuperacao = calculo.RecuperacaoAbaixoDaAprovacao
	abaixoExata := abaixo
	abaixoExata.BaseAprovacao = calculo.BaseAprovacaoExata
	quase := notaDe(big.NewRat(119, 20), 1) // exata 5,95, exibida 6,0

	casos := []struct {
		nome     string
		original *calculo.Nota
		p        calculo.PerfilEfetivo
		quer     bool
	}{
		{"todos, acima da aprovação", n("6.5"), todos, true},
		{"todos, abaixo", n("4.8"), todos, true},
		{"todos, sem média", nil, todos, true},
		{"\"\" vale todos", n("6.5"), vazia, true},
		{"abaixo_da_aprovacao, 6,5", n("6.5"), abaixo, false},
		{"abaixo_da_aprovacao, 4,8", n("4.8"), abaixo, true},
		{"abaixo_da_aprovacao, 6,0 é a borda e não está abaixo", n("6.0"), abaixo, false},
		{"abaixo_da_aprovacao, sem média", nil, abaixo, false},
		{"abaixo_da_aprovacao, 5,95 pela exibida (6,0)", quase, abaixo, false},
		{"abaixo_da_aprovacao, 5,95 pela exata", quase, abaixoExata, true},
	}
	for _, c := range casos {
		t.Run("CT-M9-20c "+c.nome, func(t *testing.T) {
			if got := calculo.ElegivelARecuperacao(c.original, c.p); got != c.quer {
				t.Fatalf("ElegivelARecuperacao = %v, esperado %v", got, c.quer)
			}
		})
	}
}

func TestCTM9_20_Substitutiva(t *testing.T) {
	p := m9bPerfil(calculo.RecuperacaoSubstitutiva)
	casos := []struct {
		nome  string
		recs  []calculo.Instrumento
		nota  string
		valor [2]int64 // PercentualPeriodo.Valor
		rec   recEsperada
	}{
		{"(a) 7,5/10 → 7,5, aplicada", []calculo.Instrumento{m9bRec("1", "10", m9Nota("7.5"))}, "7.5", [2]int64{3, 4},
			recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true, elegivel: sim(), melhor: [2]int64{3, 4}}},
		{"(b) 4,0/10, menor que a média → 4,8", []calculo.Instrumento{m9bRec("1", "10", m9Nota("4.0"))}, "4.8", [2]int64{12, 25},
			recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", melhor: [2]int64{2, 5}}},
		{"(c) 4,8/10, igual não supera → 4,8", []calculo.Instrumento{m9bRec("1", "10", m9Nota("4.8"))}, "4.8", [2]int64{12, 25},
			recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", melhor: [2]int64{12, 25}}},
		{"(d) 6,0 e 7,0: vale a melhor → 7,0", []calculo.Instrumento{m9bRec("1", "10", m9Nota("6.0")), m9bRec("1", "10", m9Nota("7.0"))},
			"7.0", [2]int64{7, 10}, recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true, melhor: [2]int64{7, 10}}},
		{"(e) ausente → 4,8, nunca zero", []calculo.Instrumento{m9bRec("1", "10", m9Ausente)}, "4.8", [2]int64{12, 25},
			recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", semMelhor: true}},
		{"(f) 15/20 → 7,5", []calculo.Instrumento{m9bRec("1", "20", m9Nota("15"))}, "7.5", [2]int64{3, 4},
			recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true, melhor: [2]int64{3, 4}}},
		{"(g) 6,25/10 → 6,25 → 6,3", []calculo.Instrumento{m9bRec("1", "10", m9Nota("6.25"))}, "6.3", [2]int64{5, 8},
			recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true, melhor: [2]int64{5, 8}}},
	}
	for _, c := range casos {
		t.Run("CT-M9-20 "+c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, m9bCom(m9bComuns48(), c.recs...), p)
			m9ConferirNota(t, nota, c.nota)
			m9ConferirRat(t, pp.Valor, c.valor[0], c.valor[1])
			m9bConferirRec(t, pp.Recuperacao, c.rec)
			// A recuperação não entra em P_notas nas formas com etapa própria.
			m9ConferirRat(t, pp.Notas.Valor, 12, 25)
			if pp.Notas.Avaliados != 2 || pp.Notas.Ausentes != 0 || pp.Notas.Pendentes != 0 {
				t.Fatalf("contagens das notas %+v: a recuperação não conta", pp.Notas)
			}
		})
	}

	t.Run("CT-M9-20 (a) direto: AplicarRecuperacao(12/25, 3/4)", func(t *testing.T) {
		r, nota := calculo.AplicarRecuperacao(big.NewRat(12, 25), big.NewRat(3, 4), p)
		m9ConferirNota(t, nota, "7.5")
		m9ConferirRat(t, nota.Exata, 15, 2)
		m9ConferirRat(t, r.Combinado, 3, 4)
		m9bConferirRec(t, &r, recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true, elegivel: sim(), melhor: [2]int64{3, 4}})
	})
	t.Run("CT-M9-20 (e) direto: melhor nil → a original, sem conta", func(t *testing.T) {
		r, nota := calculo.AplicarRecuperacao(big.NewRat(12, 25), nil, p)
		m9ConferirNota(t, nota, "4.8")
		if r.Combinado != nil {
			t.Fatalf("Combinado = %s, esperado nil sem recuperação", r.Combinado.RatString())
		}
		m9bConferirRec(t, &r, recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", semMelhor: true})
	})
}

func TestCTM9_20b_SemMediaNaoCriaNota(t *testing.T) {
	comuns := map[string][]calculo.Instrumento{
		"P1 e T1 ausentes (fora)": {m9Instr("1", "10", m9Ausente), m9Instr("1", "10", m9Ausente)},
		"P1 e T1 pendentes":       {m9Instr("1", "10", m9Pendente), m9Instr("1", "10", m9Pendente)},
	}
	perfis := map[string]calculo.PerfilEfetivo{
		"substitutiva":       m9bPerfil(calculo.RecuperacaoSubstitutiva),
		"media":              m9bPerfil(calculo.RecuperacaoMedia),
		"media com teto 6,0": m9bComTeto(m9bPerfil(calculo.RecuperacaoMedia), "6.0"),
		"paralela":           m9bPerfil(calculo.RecuperacaoParalela),
	}
	for nc, cs := range comuns {
		for np, p := range perfis {
			t.Run("CT-M9-20b "+nc+", "+np, func(t *testing.T) {
				is := m9bCom(cs, m9bRec("2", "10", m9Nota("7.0")))
				pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, p)
				m9ConferirNota(t, nota, "")
				if pp.Valor != nil {
					t.Fatalf("Valor = %s, esperado nil (—)", pp.Valor.RatString())
				}
				if pp.Notas.Valor != nil || pp.Notas.Avaliados != 0 {
					t.Fatalf("a recuperação nunca forma P_notas sozinha: %+v", pp.Notas)
				}
				if p.Recuperacao == calculo.RecuperacaoParalela {
					if pp.Recuperacao != nil {
						t.Fatalf("paralela não tem etapa própria: %+v", pp.Recuperacao)
					}
					return
				}
				m9bConferirRec(t, pp.Recuperacao, recEsperada{forma: p.Recuperacao, original: ""})

				// O período sem nota fica fora da média final, como no CT-10.
				l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{
					{Numero: 1, Peso: dec("1"), Composicao: m9Notas, Instrumentos: is},
					{Numero: 2, Peso: dec("1"), Composicao: m9Notas, Instrumentos: []calculo.Instrumento{m9Instr("1", "10", m9Nota("6.0"))}},
				}, calculo.ExtrasDaLinha{}, 2, p)
				m9ConferirNota(t, l.Periodos[0].Nota, "")
				if l.NotaFinal.Calculada == nil || !l.NotaFinal.Calculada.Exibida.Equal(dec("6.0")) {
					t.Fatalf("média final %+v, esperada 6,0 (o período sem nota fica fora)", l.NotaFinal.Calculada)
				}
			})
		}
	}
	t.Run("CT-M9-20b direto: original nil → nota nil", func(t *testing.T) {
		r, nota := calculo.AplicarRecuperacao(nil, big.NewRat(7, 10), m9bPerfil(calculo.RecuperacaoMedia))
		m9ConferirNota(t, nota, "")
		if r.Original != nil || r.Aplicada || r.Forma != calculo.RecuperacaoMedia {
			t.Fatalf("%+v", r)
		}
	})
}

func TestCTM9_20c_Elegibilidade(t *testing.T) {
	sub := m9bPerfil(calculo.RecuperacaoSubstitutiva)
	subAbaixo := sub
	subAbaixo.ElegibilidadeRecuperacao = calculo.RecuperacaoAbaixoDaAprovacao
	subAbaixoExata := subAbaixo
	subAbaixoExata.BaseAprovacao = calculo.BaseAprovacaoExata
	par := m9bPerfil(calculo.RecuperacaoParalela)
	parAbaixo := par
	parAbaixo.ElegibilidadeRecuperacao = calculo.RecuperacaoAbaixoDaAprovacao

	p65 := []calculo.Instrumento{m9Instr("1", "10", m9Nota("6.5"))}
	p595 := []calculo.Instrumento{m9Instr("1", "10", m9Nota("5.95"))}
	rec := func(v string) calculo.Instrumento { return m9bRec("1", "10", m9Nota(v)) }

	casos := []struct {
		nome  string
		c     calculo.Composicao
		obj   []calculo.EstadoObjetivo
		is    []calculo.Instrumento
		p     calculo.PerfilEfetivo
		nota  string
		rec   *recEsperada // nil = sem etapa própria (paralela)
		exata [2]int64     // opcional
	}{
		{"(a) todos, 6,5 e recuperação 9,0 → 9,0", m9Notas, nil, m9bCom(p65, rec("9.0")), sub, "9.0",
			&recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "6.5", aplicada: true, elegivel: sim(), melhor: [2]int64{9, 10}}, [2]int64{}},
		{"(b) abaixo_da_aprovacao, 6,5 → não elegível, 6,5", m9Notas, nil, m9bCom(p65, rec("9.0")), subAbaixo, "6.5",
			&recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "6.5", elegivel: nao()}, [2]int64{}},
		{"(c) abaixo_da_aprovacao, 4,8 e recuperação 7,5 → 7,5", m9Notas, nil, m9bCom(m9bComuns48(), rec("7.5")), subAbaixo, "7.5",
			&recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true, elegivel: sim()}, [2]int64{}},
		{"(d) 5,95 pela exibida: 6,0 não está abaixo → 6,0 (exata 5,95)", m9Notas, nil, m9bCom(p595, rec("9.0")), subAbaixo, "6.0",
			&recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "6.0", elegivel: nao()}, [2]int64{119, 20}},
		{"(d) 5,95 pela exata: elegível → 9,0", m9Notas, nil, m9bCom(p595, rec("9.0")), subAbaixoExata, "9.0",
			&recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "6.0", aplicada: true, elegivel: sim()}, [2]int64{9, 1}},
		{"(e) abaixo_da_aprovacao, sem média → nil, não elegível", m9Notas, nil,
			[]calculo.Instrumento{m9Instr("1", "10", m9Pendente), rec("7.0")}, subAbaixo, "",
			&recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "", elegivel: nao()}, [2]int64{}},
		{"(f) paralela e abaixo_da_aprovacao, 6,5: a recuperação fica fora → 6,5", m9Notas, nil, m9bCom(p65, rec("9.0")), parAbaixo, "6.5",
			nil, [2]int64{13, 2}},
		{"(g) paralela e todos: (0,65 + 0,9) ÷ 2 = 0,775 → 7,8", m9Notas, nil, m9bCom(p65, rec("9.0")), par, "7.8",
			nil, [2]int64{31, 4}},
		{"(h) paralela e abaixo_da_aprovacao na mista: o período inteiro (6,5) decide, não elegível → 6,5",
			m9Mista("0.5", "0.5"), objetivos(9, 1, 0),
			[]calculo.Instrumento{m9Instr("1", "10", m9Nota("4.0")), rec("8.0")}, parAbaixo, "6.5", nil, [2]int64{13, 2}},
		{"(h) com todos → 7,5", m9Mista("0.5", "0.5"), objetivos(9, 1, 0),
			[]calculo.Instrumento{m9Instr("1", "10", m9Nota("4.0")), rec("8.0")}, par, "7.5", nil, [2]int64{15, 2}},
	}
	for _, c := range casos {
		t.Run("CT-M9-20c "+c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(c.c, c.obj, c.is, c.p)
			m9ConferirNota(t, nota, c.nota)
			if c.exata[1] != 0 {
				m9ConferirRat(t, nota.Exata, c.exata[0], c.exata[1])
			}
			if c.rec == nil {
				if pp.Recuperacao != nil {
					t.Fatalf("paralela não tem etapa própria: %+v", pp.Recuperacao)
				}
				return
			}
			m9bConferirRec(t, pp.Recuperacao, *c.rec)
		})
	}
}

func TestCTM9_20d_SubstitutivaComTeto(t *testing.T) {
	p := m9bComTeto(m9bPerfil(calculo.RecuperacaoSubstitutiva), "6.0")
	p65 := []calculo.Instrumento{m9Instr("1", "10", m9Nota("6.5"))}
	casos := []struct {
		nome  string
		is    []calculo.Instrumento
		nota  string
		exata [2]int64
		valor [2]int64
		rec   recEsperada
	}{
		{"(a) 9,0 → limitada a 6,0, aplicada", m9bCom(m9bComuns48(), m9bRec("1", "10", m9Nota("9.0"))), "6.0", [2]int64{6, 1}, [2]int64{9, 10},
			recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true, limitada: true}},
		{"(b) 5,5 → 5,5, aplicada, não limitada", m9bCom(m9bComuns48(), m9bRec("1", "10", m9Nota("5.5"))), "5.5", [2]int64{11, 2}, [2]int64{11, 20},
			recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true}},
		{"(c) 6,5 e recuperação 9,0: o teto não baixa a nota → 6,5, Valor original", m9bCom(p65, m9bRec("1", "10", m9Nota("9.0"))), "6.5", [2]int64{13, 2}, [2]int64{13, 20},
			recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "6.5", limitada: true}},
		{"(d) 6,0 = o teto, não limitada", m9bCom(m9bComuns48(), m9bRec("1", "10", m9Nota("6.0"))), "6.0", [2]int64{6, 1}, [2]int64{3, 5},
			recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true}},
	}
	for _, c := range casos {
		t.Run("CT-M9-20d "+c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, c.is, p)
			m9ConferirNota(t, nota, c.nota)
			m9ConferirRat(t, nota.Exata, c.exata[0], c.exata[1])
			m9ConferirRat(t, pp.Valor, c.valor[0], c.valor[1])
			m9bConferirRec(t, pp.Recuperacao, c.rec)
		})
	}
}

func TestCTM9_21_RecuperacaoNaMista(t *testing.T) {
	mista := m9Mista("0.5", "0.5")
	p1 := m9Instr("1", "10", m9Nota("4.0"))
	rec7 := m9bRec("1", "10", m9Nota("7.0"))
	casos := []struct {
		nome     string
		obj      []calculo.EstadoObjetivo
		is       []calculo.Instrumento
		p        calculo.PerfilEfetivo
		nota     string
		reduzida bool
		rec      *recEsperada
	}{
		{"(a) substitutiva: o bimestre inteiro → 7,0 (e não 6,0 só pela parte das provas)", objetivos(5, 5, 0),
			[]calculo.Instrumento{p1, rec7}, m9bPerfil(calculo.RecuperacaoSubstitutiva), "7.0", false,
			&recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.5", aplicada: true}},
		{"(b) media: (0,45 + 0,70) ÷ 2 = 0,575 → 5,8", objetivos(5, 5, 0),
			[]calculo.Instrumento{p1, rec7}, m9bPerfil(calculo.RecuperacaoMedia), "5.8", false,
			&recEsperada{forma: calculo.RecuperacaoMedia, original: "4.5", aplicada: true}},
		{"(c) media com teto 6,0 e 10,0: 7,25 → 6,0", objetivos(5, 5, 0),
			[]calculo.Instrumento{p1, m9bRec("1", "10", m9Nota("10.0"))}, m9bComTeto(m9bPerfil(calculo.RecuperacaoMedia), "6.0"), "6.0", false,
			&recEsperada{forma: calculo.RecuperacaoMedia, original: "4.5", aplicada: true, limitada: true}},
		{"(d) paralela: P_notas 0,55, mista 0,525 → 5,3", objetivos(5, 5, 0),
			[]calculo.Instrumento{p1, rec7}, m9bPerfil(calculo.RecuperacaoParalela), "5.3", false, nil},
		{"(e) substitutiva com objetivos todos NAV: só notas (0,4) → 7,0, ainda reduzida", objetivos(0, 0, 10),
			[]calculo.Instrumento{p1, rec7}, m9bPerfil(calculo.RecuperacaoSubstitutiva), "7.0", true,
			&recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.0", aplicada: true}},
	}
	for _, c := range casos {
		t.Run("CT-M9-21 "+c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(mista, c.obj, c.is, c.p)
			m9ConferirNota(t, nota, c.nota)
			if pp.Reduzida != c.reduzida {
				t.Fatalf("Reduzida = %v, esperada %v", pp.Reduzida, c.reduzida)
			}
			if c.rec == nil {
				m9ConferirRat(t, pp.Notas.Valor, 11, 20)
				if pp.Recuperacao != nil {
					t.Fatalf("paralela não tem etapa própria: %+v", pp.Recuperacao)
				}
				return
			}
			m9bConferirRec(t, pp.Recuperacao, *c.rec)
		})
	}
}

func TestCTM9_21b_SubstitutivaComTabela(t *testing.T) {
	p := perfilTabela1a5DeTeste()
	p.Recuperacao = calculo.RecuperacaoSubstitutiva
	p1 := m9Instr("1", "50", m9Nota("29")) // 0,58 → 1
	t.Run("CT-M9-21b (a) 13/20 (0,65) → faixa [60, 70) → 2, Original 1", func(t *testing.T) {
		pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, []calculo.Instrumento{p1, m9bRec("1", "20", m9Nota("13"))}, p)
		m9ConferirNota(t, nota, "2")
		m9ConferirRat(t, pp.Valor, 13, 20)
		m9bConferirRec(t, pp.Recuperacao, recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "1", aplicada: true, melhor: [2]int64{13, 20}})
		if calculo.AbaixoDaAprovacao(*nota, p) {
			t.Fatal("2 é a aprovação: aprovado")
		}
	})
	t.Run("CT-M9-21b (b) 59/100: o percentual subiu e a nota não → 1, não aplicada", func(t *testing.T) {
		pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, []calculo.Instrumento{p1, m9bRec("1", "100", m9Nota("59"))}, p)
		m9ConferirNota(t, nota, "1")
		m9ConferirRat(t, pp.Valor, 29, 50) // não aplicada: Valor é o original
		m9bConferirRec(t, pp.Recuperacao, recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "1", melhor: [2]int64{59, 100}})
	})
}

func TestCTM9_22_Paralela(t *testing.T) {
	p := m9bPerfil(calculo.RecuperacaoParalela)
	recZero := m9Zero(m9bRec("2", "10", m9Ausente)) // política zero: dado incoerente, a ausência é sempre fora
	casos := []struct {
		nome                           string
		c                              calculo.Composicao
		obj                            []calculo.EstadoObjetivo
		is                             []calculo.Instrumento
		nota                           string
		semNotas                       bool
		avaliados, ausentes, pendentes int
		reduzida                       bool
	}{
		{"(a) 7,5 peso 2: 2,46 ÷ 4 = 0,615 → 6,2", m9Notas, nil, m9bCom(m9bComuns48(), m9bRec("2", "10", m9Nota("7.5"))), "6.2", false, 3, 0, 0, false},
		{"(b) recuperação pendente → 4,8, não conta em Pendentes", m9Notas, nil, m9bCom(m9bComuns48(), m9bRec("2", "10", m9Pendente)), "4.8", false, 2, 0, 0, false},
		{"(c) ausente (fora) → 4,8, não conta em Ausentes", m9Notas, nil, m9bCom(m9bComuns48(), m9bRec("2", "10", m9Ausente)), "4.8", false, 2, 0, 0, false},
		{"(c) ausente com o campo Ausencia zero → 4,8, nunca 2,4", m9Notas, nil, m9bCom(m9bComuns48(), recZero), "4.8", false, 2, 0, 0, false},
		{"(d) mista: só P1 ausente e recuperação 7,0: a parcela das notas fica nula → 5,0, reduzida",
			m9Mista("0.5", "0.5"), objetivos(5, 5, 0),
			[]calculo.Instrumento{m9Instr("1", "10", m9Ausente), m9bRec("2", "10", m9Nota("7.0"))}, "5.0", true, 0, 1, 0, true},
	}
	for _, c := range casos {
		t.Run("CT-M9-22 "+c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(c.c, c.obj, c.is, p)
			m9ConferirNota(t, nota, c.nota)
			if c.semNotas != (pp.Notas.Valor == nil) {
				t.Fatalf("P_notas = %v, esperado nil = %v", pp.Notas.Valor, c.semNotas)
			}
			if pp.Notas.Avaliados != c.avaliados || pp.Notas.Ausentes != c.ausentes || pp.Notas.Pendentes != c.pendentes || pp.Notas.Dispensados != 0 {
				t.Fatalf("contagens %+v, esperadas avaliados %d, ausentes %d, pendentes %d", pp.Notas, c.avaliados, c.ausentes, c.pendentes)
			}
			if pp.Reduzida != c.reduzida {
				t.Fatalf("Reduzida = %v, esperada %v", pp.Reduzida, c.reduzida)
			}
			if pp.Recuperacao != nil {
				t.Fatalf("paralela não tem etapa própria: %+v", pp.Recuperacao)
			}
		})
	}
	t.Run("CT-M9-22 (a) as contagens dos instrumentos comuns não mudam com a recuperação", func(t *testing.T) {
		pn := calculo.PercentualInstrumentos(m9bCom(m9bComuns48(), m9bRec("2", "10", m9Pendente)), p)
		// PercentualInstrumentos (M9a) é a conta SEM recuperação, em todas as formas.
		if pn.Avaliados != 2 || pn.Pendentes != 0 {
			t.Fatalf("%+v", pn)
		}
		m9ConferirRat(t, pn.Valor, 12, 25)
	})
}

func TestCTM9_23_MesmosLancamentosEmTodasAsFormas(t *testing.T) {
	is := m9bCom(m9bComuns48(), m9bRec("2", "10", m9Nota("7.5")))
	sub := m9bPerfil(calculo.RecuperacaoSubstitutiva)
	media := m9bPerfil(calculo.RecuperacaoMedia)
	semForma := perfilBrasilDeTeste() // "" vale nenhuma
	casos := []struct {
		nome     string
		p        calculo.PerfilEfetivo
		nota     string
		limitada bool
	}{
		{"nenhuma → 4,8 (a recuperação é ignorada)", m9bPerfil(calculo.RecuperacaoNenhuma), "4.8", false},
		{"\"\" vale nenhuma → 4,8", semForma, "4.8", false},
		{"substitutiva → 7,5", sub, "7.5", false},
		{"substitutiva com teto 6,0 → 6,0, limitada", m9bComTeto(sub, "6.0"), "6.0", true},
		{"paralela → 6,2", m9bPerfil(calculo.RecuperacaoParalela), "6.2", false},
		{"media → 0,615 → 6,2", media, "6.2", false},
		{"media com teto 6,0 → 6,15 → 6,0, limitada", m9bComTeto(media, "6.0"), "6.0", true},
		{"media 2 e 1 → 0,57 → 5,7", m9bComPesos(media, 2, 1), "5.7", false},
	}
	for _, c := range casos {
		t.Run("CT-M9-23 "+c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, c.p)
			m9ConferirNota(t, nota, c.nota)
			switch c.p.Recuperacao {
			case calculo.RecuperacaoSubstitutiva, calculo.RecuperacaoMedia:
				m9bConferirRec(t, pp.Recuperacao, recEsperada{forma: c.p.Recuperacao, original: "4.8", aplicada: true, limitada: c.limitada})
			default:
				if pp.Recuperacao != nil {
					t.Fatalf("sem etapa própria nesta forma: %+v", pp.Recuperacao)
				}
			}
			if c.p.Recuperacao != calculo.RecuperacaoParalela {
				m9ConferirRat(t, pp.Notas.Valor, 12, 25)
			}
		})
	}
	t.Run("CT-M9-23 objetivos ignora os instrumentos, inclusive a recuperação (D-94 A)", func(t *testing.T) {
		pp, nota := calculo.NotaDoPeriodoComposta(calculo.Composicao{}, objetivos(5, 5, 0), is, sub)
		m9ConferirNota(t, nota, "5.0")
		if pp.Recuperacao != nil {
			t.Fatalf("objetivos não tem etapa da recuperação: %+v", pp.Recuperacao)
		}
	})
}

func TestCTM9_33_MediaSemTeto(t *testing.T) {
	media := m9bPerfil(calculo.RecuperacaoMedia)
	rec := func(v string) calculo.Instrumento { return m9bRec("1", "10", m9Nota(v)) }
	so40 := []calculo.Instrumento{m9Instr("1", "10", m9Nota("4.0"))}
	tres := []calculo.Instrumento{m9Instr("1", "10", m9Nota("4")), m9Instr("1", "10", m9Nota("5")), m9Instr("1", "10", m9Nota("5"))}
	casos := []struct {
		nome     string
		is       []calculo.Instrumento
		p        calculo.PerfilEfetivo
		nota     string
		exata    [2]int64
		original string
		aplicada bool
	}{
		{"(a) 8,0: 0,64 → 6,4", m9bCom(m9bComuns48(), rec("8.0")), media, "6.4", [2]int64{32, 5}, "4.8", true},
		{"(b) 3,0: 3,9 < 4,8 → fica 4,8 (D-93 A)", m9bCom(m9bComuns48(), rec("3.0")), media, "4.8", [2]int64{24, 5}, "4.8", false},
		{"(c) ausente → 4,8", m9bCom(m9bComuns48(), m9bRec("1", "10", m9Ausente)), media, "4.8", [2]int64{24, 5}, "4.8", false},
		{"(d) 4,8, igual → 4,8, não aplicada", m9bCom(m9bComuns48(), rec("4.8")), media, "4.8", [2]int64{24, 5}, "4.8", false},
		{"(e) só P1 4,0 e 8,0: 0,6 → 6,0 (o exemplo da D-82)", m9bCom(so40, rec("8.0")), media, "6.0", [2]int64{6, 1}, "4.0", true},
		{"(f) 7/15 e 6,0: 8/15 → 5,3 (e não 5,4 arredondando antes)", m9bCom(tres, rec("6.0")), media, "5.3", [2]int64{16, 3}, "4.7", true},
		{"(g) 6,5: 0,565 → 5,65 → 5,7", m9bCom(m9bComuns48(), rec("6.5")), media, "5.7", [2]int64{113, 20}, "4.8", true},
		{"(h) pesos 2 e 1, 8,0: 44/75 → 5,9", m9bCom(m9bComuns48(), rec("8.0")), m9bComPesos(media, 2, 1), "5.9", [2]int64{88, 15}, "4.8", true},
		{"(i) pesos 1 e 2, 8,0: 52/75 → 6,9", m9bCom(m9bComuns48(), rec("8.0")), m9bComPesos(media, 1, 2), "6.9", [2]int64{104, 15}, "4.8", true},
		{"(j) pesos 2 e 1, 3,0: 4,2 < 4,8 → fica 4,8", m9bCom(m9bComuns48(), rec("3.0")), m9bComPesos(media, 2, 1), "4.8", [2]int64{24, 5}, "4.8", false},
		{"(k) pesos 0 e 0 valem 1 e 1 → 6,4, sem divisão por zero", m9bCom(m9bComuns48(), rec("8.0")), m9bComPesos(media, 0, 0), "6.4", [2]int64{32, 5}, "4.8", true},
	}
	for _, c := range casos {
		t.Run("CT-M9-33 "+c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, c.is, c.p)
			m9ConferirNota(t, nota, c.nota)
			m9ConferirRat(t, nota.Exata, c.exata[0], c.exata[1])
			m9bConferirRec(t, pp.Recuperacao, recEsperada{forma: calculo.RecuperacaoMedia, original: c.original, aplicada: c.aplicada})
		})
	}
	t.Run("CT-M9-33 (h) direto: Combinado = 44/75", func(t *testing.T) {
		r, nota := calculo.AplicarRecuperacao(big.NewRat(12, 25), big.NewRat(4, 5), m9bComPesos(media, 2, 1))
		m9ConferirRat(t, r.Combinado, 44, 75)
		m9ConferirNota(t, nota, "5.9")
	})
}

func TestCTM9_34_MediaComTeto(t *testing.T) {
	p := m9bComTeto(m9bPerfil(calculo.RecuperacaoMedia), "6.0")
	rec := func(v string) calculo.Instrumento { return m9bRec("1", "10", m9Nota(v)) }
	p1 := func(v string) []calculo.Instrumento { return []calculo.Instrumento{m9Instr("1", "10", m9Nota(v))} }
	casos := []struct {
		nome     string
		is       []calculo.Instrumento
		nota     string
		exata    [2]int64
		valor    [2]int64
		original string
		aplicada bool
		limitada bool
	}{
		{"(a) 8,0: 0,6 → 6,0, igual ao teto, não limitada", m9bCom(p1("4.0"), rec("8.0")), "6.0", [2]int64{6, 1}, [2]int64{3, 5}, "4.0", true, false},
		{"(b) 10,0: 7,0 → 6,0, limitada (o exemplo da D-82)", m9bCom(p1("4.0"), rec("10.0")), "6.0", [2]int64{6, 1}, [2]int64{7, 10}, "4.0", true, true},
		{"(c) 6,0: 0,5 → 5,0", m9bCom(p1("4.0"), rec("6.0")), "5.0", [2]int64{5, 1}, [2]int64{1, 2}, "4.0", true, false},
		{"(d) 2,0: 3,0 < 4,0 → fica 4,0", m9bCom(p1("4.0"), rec("2.0")), "4.0", [2]int64{4, 1}, [2]int64{2, 5}, "4.0", false, false},
		{"(e) 6,5 e 9,0: o teto não baixa a nota → 6,5, Valor original", m9bCom(p1("6.5"), rec("9.0")), "6.5", [2]int64{13, 2}, [2]int64{13, 20}, "6.5", false, true},
		{"(f) ausente → 4,0", m9bCom(p1("4.0"), m9bRec("1", "10", m9Ausente)), "4.0", [2]int64{4, 1}, [2]int64{2, 5}, "4.0", false, false},
		{"(g) 4,5 e 6,0: 5,25 → 5,3", m9bCom(p1("4.5"), rec("6.0")), "5.3", [2]int64{21, 4}, [2]int64{21, 40}, "4.5", true, false},
		{"(h) 4,5 e 7,6: 6,05 > 6,0 → Exata 6, limitada (o teto compara a exata)", m9bCom(p1("4.5"), rec("7.6")), "6.0", [2]int64{6, 1}, [2]int64{121, 200}, "4.5", true, true},
		{"(i) 4,5 e 7,58: 151/250 → 6,04 → Exata 6, limitada", m9bCom(p1("4.5"), rec("7.58")), "6.0", [2]int64{6, 1}, [2]int64{151, 250}, "4.5", true, true},
	}
	for _, c := range casos {
		t.Run("CT-M9-34 "+c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, c.is, p)
			m9ConferirNota(t, nota, c.nota)
			m9ConferirRat(t, nota.Exata, c.exata[0], c.exata[1])
			m9ConferirRat(t, pp.Valor, c.valor[0], c.valor[1])
			m9bConferirRec(t, pp.Recuperacao, recEsperada{forma: calculo.RecuperacaoMedia, original: c.original, aplicada: c.aplicada, limitada: c.limitada})
		})
	}
	t.Run("CT-M9-34 (j) a média anual leva a Exata limitada (6), e não a da conta (6,04) → 6,0", func(t *testing.T) {
		semNota := calculo.PeriodoDaLinha{Composicao: m9Notas, Peso: dec("1")}
		p3, p4 := semNota, semNota
		p3.Numero, p4.Numero = 3, 4
		l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{
			{Numero: 1, Peso: dec("1"), Composicao: m9Notas, Instrumentos: m9bCom(p1("4.5"), rec("7.58"))},
			{Numero: 2, Peso: dec("1"), Composicao: m9Notas, Instrumentos: p1("6.08")},
			p3, p4,
		}, calculo.ExtrasDaLinha{}, 4, p)
		m9ConferirRat(t, l.Periodos[0].Nota.Exata, 6, 1)
		m9ConferirNota(t, l.Periodos[1].Nota, "6.1")
		if l.NotaFinal.Calculada == nil {
			t.Fatal("média final nula")
		}
		m9ConferirRat(t, l.NotaFinal.Calculada.Exata, 151, 25)
		if !l.NotaFinal.Calculada.Exibida.Equal(dec("6.0")) {
			t.Fatalf("média %s, esperada 6,0 (a errada daria 6,1)", l.NotaFinal.Calculada.Exibida)
		}
		if l.Periodos[0].Composto.Recuperacao == nil || !l.Periodos[0].Composto.Recuperacao.LimitadaAoTeto {
			t.Fatalf("o período 1 devia trazer a recuperação limitada: %+v", l.Periodos[0].Composto.Recuperacao)
		}
	})
}

func TestCTM9_34b_RecuperacaoPorMediaComTabela(t *testing.T) {
	tab := perfilTabela1a5DeTeste()
	tab.Recuperacao = calculo.RecuperacaoMedia
	comTeto := m9bComTeto(tab, "2")
	casos := []struct {
		nome     string
		p        calculo.PerfilEfetivo
		is       []calculo.Instrumento
		nota     string
		valor    [2]int64
		original string
		aplicada bool
		limitada bool
		faixa    int  // FaixaUsada(Valor), quando informada
		semFaixa bool // Aplicada && LimitadaAoTeto: a faixa não é informada
	}{
		{"(a) teto 2: 29/50 e 20/20 → 0,79 → 3 → 2, limitada e aplicada; a faixa não é informada", comTeto,
			[]calculo.Instrumento{m9Instr("1", "50", m9Nota("29")), m9bRec("1", "20", m9Nota("20"))}, "2", [2]int64{79, 100}, "1", true, true, 0, true},
		{"(b) teto 2: 11/20 e 31/50 → 0,585 → 1, não aplicada (pelas notas daria 2)", comTeto,
			[]calculo.Instrumento{m9Instr("1", "20", m9Nota("11")), m9bRec("1", "50", m9Nota("31"))}, "1", [2]int64{11, 20}, "1", false, false, 0, false},
		{"(c) sem teto: 9/20 e 40/50 → 0,625 → 2 (pelas notas daria 3)", tab,
			[]calculo.Instrumento{m9Instr("1", "20", m9Nota("9")), m9bRec("1", "50", m9Nota("40"))}, "2", [2]int64{5, 8}, "1", true, false, 1, false},
		{"(d) teto 2: 37/50 (3) e 20/20 → 0,87 → 4 → teto 2 < 3: fica 3, Valor e faixa do original", comTeto,
			[]calculo.Instrumento{m9Instr("1", "50", m9Nota("37")), m9bRec("1", "20", m9Nota("20"))}, "3", [2]int64{37, 50}, "3", false, true, 2, false},
	}
	for _, c := range casos {
		t.Run("CT-M9-34b "+c.nome, func(t *testing.T) {
			pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, c.is, c.p)
			m9ConferirNota(t, nota, c.nota)
			m9ConferirRat(t, pp.Valor, c.valor[0], c.valor[1])
			m9bConferirRec(t, pp.Recuperacao, recEsperada{forma: calculo.RecuperacaoMedia, original: c.original, aplicada: c.aplicada, limitada: c.limitada})
			r := pp.Recuperacao
			if omitida := r.Aplicada && r.LimitadaAoTeto; omitida != c.semFaixa {
				t.Fatalf("faixa omitida = %v, esperada %v", omitida, c.semFaixa)
			}
			if !c.semFaixa {
				if idx, ok := calculo.FaixaUsada(pp.Valor, c.p); !ok || idx != c.faixa {
					t.Fatalf("FaixaUsada = %d %v, esperada %d", idx, ok, c.faixa)
				}
			}
		})
	}
}

func TestCTM9_34c_MediaComTabelaAR(t *testing.T) {
	// a confirmar (ADR-0017, item 2); a regra da D-89 fica a confirmar com cada escola de tabela.
	p := perfilArgentinaDeTeste()
	p.Recuperacao = calculo.RecuperacaoMedia
	is := []calculo.Instrumento{m9Instr("1", "20", m9Nota("9")), m9bRec("1", "10", m9Nota("8"))}
	pp, nota := calculo.NotaDoPeriodoComposta(m9Notas, nil, is, p)
	m9ConferirNota(t, nota, "6") // pela média das notas (D-89 B, descartada) daria 7, aprovado
	m9ConferirRat(t, pp.Valor, 5, 8)
	m9bConferirRec(t, pp.Recuperacao, recEsperada{forma: calculo.RecuperacaoMedia, original: "5", aplicada: true})
	if !calculo.AbaixoDaAprovacao(*nota, p) {
		t.Fatal("6 < 7: reprovado")
	}
}

func TestCTM9_39_FechadoComRecuperacaoRefeitoDasPartes(t *testing.T) {
	brasil := perfilBrasilDeTeste() // perfil atual: nenhuma
	sub := m9bPerfil(calculo.RecuperacaoSubstitutiva)
	media := m9bPerfil(calculo.RecuperacaoMedia)
	mediaTeto := m9bComTeto(media, "6.0")
	subAbaixo := sub
	subAbaixo.ElegibilidadeRecuperacao = calculo.RecuperacaoAbaixoDaAprovacao

	fechado := func(c calculo.NotaCongelada) []calculo.PeriodoDaLinha {
		c.FechadoEm = dia
		c.Denominador = calculo.CriterioCadastrados
		if c.Composicao.Modalidade == "" {
			c.Composicao = m9Notas
		}
		return []calculo.PeriodoDaLinha{{Numero: 1, Peso: dec("1"), Fechado: &c,
			// Ao vivo, que o período fechado ignora.
			Composicao: m9Notas, Instrumentos: m9bCom(m9bComuns48(), m9bRec("1", "10", m9Nota("1.0")))}}
	}
	casos := []struct {
		nome  string
		c     calculo.NotaCongelada
		atual calculo.PerfilEfetivo
		nota  string
		exata [2]int64
		rec   *recEsperada
	}{
		{"(a) 12/25 e 3/4, instantâneo substitutiva, perfil atual nenhuma → 7,5, Original 4,8",
			calculo.NotaCongelada{Nota: ptr("7.5"), Perfil: sub, PercentualNotas: big.NewRat(12, 25), InstrumentosAvaliados: 2, PercentualRecuperacao: big.NewRat(3, 4)},
			brasil, "7.5", [2]int64{15, 2}, &recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true, melhor: [2]int64{3, 4}}},
		{"(b) 2/5 e 1/1, instantâneo media com teto 6,0 → 6,0, limitada",
			calculo.NotaCongelada{Nota: ptr("6.0"), Perfil: mediaTeto, PercentualNotas: big.NewRat(2, 5), InstrumentosAvaliados: 1, PercentualRecuperacao: big.NewRat(1, 1)},
			brasil, "6.0", [2]int64{6, 1}, &recEsperada{forma: calculo.RecuperacaoMedia, original: "4.0", aplicada: true, limitada: true}},
		{"(c) 7/15 e 3/5, instantâneo media sem teto → 8/15 → 5,3",
			calculo.NotaCongelada{Nota: ptr("5.3"), Perfil: media, PercentualNotas: big.NewRat(7, 15), InstrumentosAvaliados: 3, PercentualRecuperacao: big.NewRat(3, 5)},
			brasil, "5.3", [2]int64{16, 3}, &recEsperada{forma: calculo.RecuperacaoMedia, original: "4.7", aplicada: true}},
		{"(d) 12/25, sem recuperação, instantâneo no formato 1 (nenhuma) → 4,8",
			calculo.NotaCongelada{Nota: ptr("4.8"), Perfil: brasil, PercentualNotas: big.NewRat(12, 25), InstrumentosAvaliados: 2},
			sub, "4.8", [2]int64{24, 5}, nil},
		{"(e) mista 0,5/0,5, objetivos 5 de 10, notas 2/5 e recuperação 7/10, substitutiva → 7,0",
			calculo.NotaCongelada{Nota: ptr("7.0"), Perfil: sub, Atingidos: 5, Avaliados: 10, Cadastrados: 10,
				Composicao: m9Mista("0.5", "0.5"), PercentualNotas: big.NewRat(2, 5), InstrumentosAvaliados: 1, PercentualRecuperacao: big.NewRat(7, 10)},
			brasil, "7.0", [2]int64{7, 1}, &recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.5", aplicada: true}},
		{"(f) os dados de (a) com o perfil atual media e teto 6,0 → 7,5, e não 6,0",
			calculo.NotaCongelada{Nota: ptr("7.5"), Perfil: sub, PercentualNotas: big.NewRat(12, 25), InstrumentosAvaliados: 2, PercentualRecuperacao: big.NewRat(3, 4)},
			mediaTeto, "7.5", [2]int64{15, 2}, &recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "4.8", aplicada: true}},
		{"(g) 13/20 sem fração de recuperação (não elegível), substitutiva com abaixo_da_aprovacao → 6,5",
			calculo.NotaCongelada{Nota: ptr("6.5"), Perfil: subAbaixo, PercentualNotas: big.NewRat(13, 20), InstrumentosAvaliados: 1},
			brasil, "6.5", [2]int64{13, 2}, &recEsperada{forma: calculo.RecuperacaoSubstitutiva, original: "6.5", elegivel: nao(), semMelhor: true}},
	}
	for _, c := range casos {
		t.Run("CT-M9-39 "+c.nome, func(t *testing.T) {
			l := calculo.CalcLinhaAnual(fechado(c.c), calculo.ExtrasDaLinha{}, 0, c.atual)
			rp := l.Periodos[0]
			m9ConferirNota(t, rp.Nota, c.nota)
			m9ConferirRat(t, rp.Nota.Exata, c.exata[0], c.exata[1])
			if c.rec == nil {
				if rp.Composto.Recuperacao != nil {
					t.Fatalf("sem recuperação no instantâneo: %+v", rp.Composto.Recuperacao)
				}
				return
			}
			m9bConferirRec(t, rp.Composto.Recuperacao, *c.rec)
		})
	}
}
