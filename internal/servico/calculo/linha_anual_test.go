package calculo_test

import (
	"math/big"
	"math/rand"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// congelada monta o período fechado como o fechamento o grava: a nota exibida pelo
// perfil do instantâneo e as contagens, com o critério de denominador do fechamento.
func congelada(at, aval, cad int, instantaneo calculo.PerfilEfetivo, quando time.Time) *calculo.NotaCongelada {
	_, nota := calculo.NotaDoPeriodo(objetivos(at, aval-at, cad-aval), instantaneo)
	c := &calculo.NotaCongelada{
		Atingidos: at, Avaliados: aval, Cadastrados: cad,
		Denominador: instantaneo.Denominador,
		Perfil:      instantaneo,
		FechadoEm:   quando,
	}
	if nota != nil {
		n := nota.Exibida
		c.Nota = &n
	}
	return c
}

var dia = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

// CT-M8-16 TestCriterioDoInstantaneo: o período 1 fechado com nota_exata e o período 2
// fechado com nota_arredondada entram cada um pelo seu critério (ADR-0009, item 5), e
// o período aberto entra pelo critério do perfil atual. P1 = 15/53 (exata 2,830…,
// exibida 2,8); P2 = 39/43 (exata 9,069…, exibida 9,1). Os dois pela exata dão 5,9; os
// dois pela exibida, 6,0. Cada caso tem o resultado oposto ao de usar um critério só,
// seja o do perfil atual, seja o do perfil do resultado anual (o fechamento mais
// recente, que é sempre o do período com o critério "errado").
func TestCriterioDoInstantaneo(t *testing.T) {
	exata, arred := perfilBrasilDeTeste(), perfilBrasilDeTeste()
	exata.MediaAnual, arred.MediaAnual = calculo.CriterioMediaExata, calculo.CriterioMediaArredondada
	ex, ar := calculo.CriterioMediaExata, calculo.CriterioMediaArredondada

	// fechado devolve o período fechado com o instantâneo e a data dados.
	fechado := func(numero, at, cad int, inst calculo.PerfilEfetivo, meses int) calculo.PeriodoDaLinha {
		return calculo.PeriodoDaLinha{Numero: numero, Peso: dec("1"), Fechado: congelada(at, cad, cad, inst, dia.AddDate(0, meses, 0))}
	}
	// aberto devolve o período aberto com os estados ao vivo.
	aberto := func(numero, at, cad int) calculo.PeriodoDaLinha {
		return calculo.PeriodoDaLinha{Numero: numero, Peso: dec("1"), AoVivo: objetivos(at, cad-at, 0)}
	}

	casos := []struct {
		nome      string
		periodos  []calculo.PeriodoDaLinha
		atual     calculo.PerfilEfetivo
		criterios [2]calculo.CriterioMedia
		esperada  string
	}{
		{"CT-M8-16 P1 fechado com nota_exata, P2 fechado com nota_arredondada, atual exata → 6,0",
			[]calculo.PeriodoDaLinha{fechado(1, 15, 53, exata, 6), fechado(2, 39, 43, arred, 3)}, exata, [2]calculo.CriterioMedia{ex, ar}, "6.0"},
		{"CT-M8-16 P1 fechado com nota_arredondada, P2 fechado com nota_exata, atual arredondada → 5,9",
			[]calculo.PeriodoDaLinha{fechado(1, 15, 53, arred, 6), fechado(2, 39, 43, exata, 3)}, arred, [2]calculo.CriterioMedia{ar, ex}, "5.9"},
		{"CT-M8-16 P1 aberto com o atual exata, P2 fechado com nota_arredondada → 6,0",
			[]calculo.PeriodoDaLinha{aberto(1, 15, 53), fechado(2, 39, 43, arred, 3)}, exata, [2]calculo.CriterioMedia{ex, ar}, "6.0"},
		{"CT-M8-16 P1 aberto com o atual arredondada, P2 fechado com nota_exata → 5,9",
			[]calculo.PeriodoDaLinha{aberto(1, 15, 53), fechado(2, 39, 43, exata, 3)}, arred, [2]calculo.CriterioMedia{ar, ex}, "5.9"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			l := calculo.CalcLinhaAnual(c.periodos, calculo.ExtrasDaLinha{}, 0, c.atual)
			conferirMedia(t, l.NotaFinal.Calculada, ptr(c.esperada))
			for k, crit := range c.criterios {
				if l.Periodos[k].CriterioMedia != crit {
					t.Fatalf("período %d entrou pelo critério %s, esperado %s", k+1, l.Periodos[k].CriterioMedia, crit)
				}
			}
		})
	}
}

// Período fechado: a fração é refeita das contagens e do critério de denominador
// gravados, com a escala e a conversão do instantâneo. A nota gravada vale para a
// exibição (e para a média com nota_arredondada), e a nota_exata não existe na entrada.
func TestPeriodoFechadoRefazFracao(t *testing.T) {
	atual := perfilBrasilDeTeste()

	t.Run("D-63 15/53 e 39/43 fechados → 5,9", func(t *testing.T) {
		l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{
			{Numero: 1, Peso: dec("1"), Fechado: congelada(15, 53, 53, atual, dia)},
			{Numero: 2, Peso: dec("1"), Fechado: congelada(39, 43, 43, atual, dia)},
		}, calculo.ExtrasDaLinha{}, 0, atual)
		conferirMedia(t, l.NotaFinal.Calculada, ptr("5.9"))
		if l.Periodos[0].Nota.Exata.Cmp(big.NewRat(150, 53)) != 0 || !l.Periodos[0].Nota.Exibida.Equal(dec("2.8")) {
			t.Fatalf("P1: exata %s, exibida %s", l.Periodos[0].Nota.Exata.RatString(), l.Periodos[0].Nota.Exibida)
		}
	})

	t.Run("D-63 1/47 e 37/39 fechados → 4,8", func(t *testing.T) {
		l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{
			{Numero: 1, Peso: dec("1"), Fechado: congelada(1, 47, 47, atual, dia)},
			{Numero: 2, Peso: dec("1"), Fechado: congelada(37, 39, 39, atual, dia)},
		}, calculo.ExtrasDaLinha{}, 0, atual)
		conferirMedia(t, l.NotaFinal.Calculada, ptr("4.8"))
	})

	t.Run("o critério de denominador é o gravado no fechamento, e não o do perfil atual", func(t *testing.T) {
		inst := perfilBrasilDeTeste()
		inst.Denominador = calculo.CriterioAvaliados
		hoje := perfilBrasilDeTeste() // cadastrados
		// 2 A, 1 NA, 3 NAV: avaliados → 6,7; cadastrados → 3,3.
		l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{
			{Numero: 1, Peso: dec("1"), Fechado: congelada(2, 3, 6, inst, dia)},
		}, calculo.ExtrasDaLinha{}, 1, hoje)
		if !l.Periodos[0].Nota.Exibida.Equal(dec("6.7")) || l.Periodos[0].Nota.Exata.Cmp(big.NewRat(20, 3)) != 0 {
			t.Fatalf("esperada 6,7 (20/3), obteve %s (%s)", l.Periodos[0].Nota.Exibida, l.Periodos[0].Nota.Exata.RatString())
		}
		if l.Periodos[0].Percentual.Avaliados != 3 || l.Periodos[0].Percentual.Cadastrados != 6 || !l.Periodos[0].Fechado {
			t.Fatalf("contagens do período fechado: %+v", l.Periodos[0])
		}
	})

	t.Run("a escala e a conversão do instantâneo refazem a nota (tabela 1–5)", func(t *testing.T) {
		inst := perfilParaguaiDeTeste()       // A CONFIRMAR
		c := congelada(12, 20, 20, inst, dia) // 60% → 2
		l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{{Numero: 1, Peso: dec("1"), Fechado: c}}, calculo.ExtrasDaLinha{}, 0, inst)
		if !l.Periodos[0].Nota.Exibida.Equal(dec("2")) || l.Periodos[0].Nota.Exata.Cmp(big.NewRat(2, 1)) != 0 {
			t.Fatalf("esperada 2, obteve %s", l.Periodos[0].Nota.Exibida)
		}
	})

	t.Run("se a reconstrução não reproduz a gravada, a gravada vale para a exibição e a fração para a média", func(t *testing.T) {
		exata, arred := perfilBrasilDeTeste(), perfilBrasilDeTeste()
		arred.MediaAnual = calculo.CriterioMediaArredondada
		for _, c := range []struct {
			inst     calculo.PerfilEfetivo
			esperada string
		}{
			{exata, "5.5"}, // a fração 18/33 = 5,45… arredondada
			{arred, "5.6"}, // a gravada
		} {
			nf := congelada(18, 33, 33, c.inst, dia)
			gravada := dec("5.6") // diferente de 5,5
			nf.Nota = &gravada
			l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{{Numero: 1, Peso: dec("1"), Fechado: nf}}, calculo.ExtrasDaLinha{}, 0, c.inst)
			if !l.Periodos[0].Nota.Exibida.Equal(gravada) || l.Periodos[0].Nota.Exata.Cmp(big.NewRat(180, 33)) != 0 {
				t.Fatalf("exibida %s (esperada a gravada), exata %s", l.Periodos[0].Nota.Exibida, l.Periodos[0].Nota.Exata.RatString())
			}
			conferirMedia(t, l.NotaFinal.Calculada, ptr(c.esperada))
		}
	})

	t.Run("período fechado sem avaliado não tem nota e fica fora da média", func(t *testing.T) {
		l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{
			{Numero: 1, Peso: dec("1"), Fechado: congelada(0, 0, 4, atual, dia)},
			{Numero: 2, Peso: dec("1"), Fechado: congelada(7, 10, 10, atual, dia)},
		}, calculo.ExtrasDaLinha{}, 0, atual)
		if l.Periodos[0].Nota != nil || l.Periodos[0].Conceito != "" {
			t.Fatalf("período sem avaliado com nota: %+v", l.Periodos[0])
		}
		conferirMedia(t, l.NotaFinal.Calculada, ptr("7.0"))
	})
}

// Perfil do resultado anual (4.7): com todos os períodos da disciplina fechados, vale o
// instantâneo do fechamento mais recente; com algum aberto, o perfil atual.
func TestPerfilDoResultadoAnual(t *testing.T) {
	antigo, novo, atual := perfilBrasilDeTeste(), perfilBrasilDeTeste(), perfilBrasilDeTeste()
	antigo.NotaAprovacao, novo.NotaAprovacao, atual.NotaAprovacao = dec("5"), dec("7"), dec("9")
	media8 := func(inst calculo.PerfilEfetivo, quando time.Time) *calculo.NotaCongelada {
		return congelada(8, 10, 10, inst, quando)
	}

	casos := []struct {
		nome     string
		periodos []calculo.PeriodoDaLinha
		esperada string // nota de aprovação do perfil usado
		situacao calculo.SituacaoResultado
	}{
		{"todos fechados: o instantâneo do fechamento mais recente (P1 reaberto e fechado depois)",
			[]calculo.PeriodoDaLinha{
				{Numero: 1, Peso: dec("1"), Fechado: media8(novo, dia.AddDate(0, 9, 0))},
				{Numero: 2, Peso: dec("1"), Fechado: media8(antigo, dia.AddDate(0, 3, 0))},
			}, "7", calculo.SituacaoAprovado},
		{"todos fechados no mesmo instante: o de maior número",
			[]calculo.PeriodoDaLinha{
				{Numero: 2, Peso: dec("1"), Fechado: media8(novo, dia)},
				{Numero: 1, Peso: dec("1"), Fechado: media8(antigo, dia)},
			}, "7", calculo.SituacaoAprovado},
		{"todos fechados, o mais recente com aprovação 9 → reprovado",
			[]calculo.PeriodoDaLinha{
				{Numero: 1, Peso: dec("1"), Fechado: media8(antigo, dia)},
				{Numero: 2, Peso: dec("1"), Fechado: media8(atual, dia.AddDate(0, 1, 0))},
			}, "9", calculo.SituacaoReprovadoNota},
		{"algum aberto: o perfil atual",
			[]calculo.PeriodoDaLinha{
				{Numero: 1, Peso: dec("1"), Fechado: media8(novo, dia)},
				{Numero: 2, Peso: dec("1"), AoVivo: objetivos(8, 2, 0)},
			}, "9", calculo.SituacaoEmCurso}, // a linha tem período aberto: em curso (correção 6 da revisão)
		{"sem períodos: o perfil atual", nil, "9", calculo.SituacaoSemDados},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			usado := calculo.PerfilDoResultadoAnual(c.periodos, atual)
			if !usado.NotaAprovacao.Equal(dec(c.esperada)) {
				t.Fatalf("perfil usado com aprovação %s, esperada %s", usado.NotaAprovacao, c.esperada)
			}
			// periodosAbertos = 0: nenhuma outra disciplina da turma tem período aberto.
			l := calculo.CalcLinhaAnual(c.periodos, calculo.ExtrasDaLinha{}, 0, atual)
			conferirSituacao(t, l.Resultado, c.situacao)
			if !l.Perfil.NotaAprovacao.Equal(dec(c.esperada)) {
				t.Fatalf("LinhaAnual.Perfil com aprovação %s, esperada %s", l.Perfil.NotaAprovacao, c.esperada)
			}
		})
	}
}

// A linha anual compõe tudo com o perfil: média ponderada pelos pesos dos períodos,
// conceito do período e da final, frequência sem a justificada, ajuste e resultado.
func TestLinhaAnualComposicao(t *testing.T) {
	p := perfilArgentinaDeTeste() // A CONFIRMAR: 1–10, 0 casas, tabela, aprovação 7
	p.MediaFinal = calculo.MediaFinalPonderada
	p.Expressao, p.Conceitos = calculo.ExpressaoNumeroEConceito, conceitosDeTeste()
	p.FaltaJustificadaConta = false
	p.Ajuste = calculo.AjusteLivre
	p.MediaAnual = calculo.CriterioMediaArredondada

	periodos := []calculo.PeriodoDaLinha{
		// 13/20 = 65% → 7
		{Numero: 1, Peso: dec("1"), Fechado: congelada(13, 20, 20, p, dia),
			Faltas: calculo.ResultadoFaltas{Total: 3, Justificadas: 2, Injustificadas: 1}, Dias: 50,
			Total: calculo.ContagemChamada{Aulas: 50, Faltas: calculo.ResultadoFaltas{Total: 3, Justificadas: 2, Injustificadas: 1}}},
		// 19/20 = 95% → 10
		{Numero: 2, Peso: dec("2"), AoVivo: objetivos(19, 1, 0),
			Faltas: calculo.ResultadoFaltas{Total: 4, Justificadas: 4}, Dias: 50,
			Total: calculo.ContagemChamada{Aulas: 50, Faltas: calculo.ResultadoFaltas{Total: 4, Justificadas: 4}}},
		// nada avaliado
		{Numero: 3, Peso: dec("3"), AoVivo: objetivos(0, 0, 5)},
	}
	l := calculo.CalcLinhaAnual(periodos, calculo.ExtrasDaLinha{}, 1, p)

	// (7 × 1 + 10 × 2) ÷ 3 = 9 → 9
	conferirMedia(t, l.NotaFinal.Calculada, ptr("9"))
	if l.Conceito != "Avanzado" || l.Periodos[0].Conceito != "Alcanzado" || l.Periodos[1].Conceito != "Destacado" {
		t.Fatalf("conceitos: final %q, P1 %q, P2 %q", l.Conceito, l.Periodos[0].Conceito, l.Periodos[1].Conceito)
	}
	if l.Periodos[2].Nota != nil || l.Periodos[2].Frequencia != nil {
		t.Fatalf("P3 sem avaliado e sem chamada: %+v", l.Periodos[2])
	}
	// Só a falta injustificada conta: (100 − 1) ÷ 100 = 99,0%; P1: 49 ÷ 50 = 98,0%.
	if !l.Frequencia.Equal(dec("99")) || !l.Periodos[0].Frequencia.Equal(dec("98")) || !l.Periodos[1].Frequencia.Equal(dec("100")) {
		t.Fatalf("frequências: anual %s, P1 %s, P2 %s", oraculoFmt(l.Frequencia), oraculoFmt(l.Periodos[0].Frequencia), oraculoFmt(l.Periodos[1].Frequencia))
	}
	if l.Periodos[0].Numero != 1 || !l.Periodos[0].Fechado || l.Periodos[1].Fechado ||
		l.Periodos[1].CriterioMedia != calculo.CriterioMediaArredondada {
		t.Fatalf("metadados dos períodos: %+v", l.Periodos)
	}
	conferirSituacao(t, l.Resultado, calculo.SituacaoEmCurso)

	// Com o ano fechado e um ajuste válido, a final é o ajuste, com o seu conceito.
	periodos[1].AoVivo, periodos[1].Fechado = nil, congelada(19, 20, 20, p, dia)
	periodos[2].AoVivo, periodos[2].Fechado = nil, congelada(0, 0, 5, p, dia)
	ajuste := dec("6")
	l = calculo.CalcLinhaAnual(periodos, calculo.ExtrasDaLinha{Ajuste: &ajuste}, 0, p)
	if !l.NotaFinal.Final.Equal(ajuste) || l.Conceito != "Alcanzado" || !l.NotaFinal.Calculada.Exibida.Equal(dec("9")) {
		t.Fatalf("ajuste: final %s, conceito %q", l.NotaFinal.Final, l.Conceito)
	}
	conferirSituacao(t, l.Resultado, calculo.SituacaoReprovadoNota)
	if !l.Resultado.Nota.Equal(ajuste) || !l.Resultado.Frequencia.Equal(dec("99")) {
		t.Fatalf("resultado: nota %s, frequência %s", oraculoFmt(l.Resultado.Nota), oraculoFmt(l.Resultado.Frequencia))
	}
}

// casoLinha é uma linha anual sorteada para a comparação com o legado.
type casoLinha struct {
	criterioMedia calculo.CriterioMedia
	criterioDen   calculo.CriterioDenominador
	periodos      []periodoSorteado
	abertos       int
}

type periodoSorteado struct {
	fechado           bool
	denFechamento     calculo.CriterioDenominador
	at, aval, cad     int
	faltasF, faltasFJ int
	dias              int
	semFaltasLancadas bool
}

// sortearLinha sorteia quatro períodos (abertos ou fechados, com nota ou nulos, com
// muitos objetivos para exercitar a D-63), faltas e dias nas bordas de 75%.
func sortearLinha(r *rand.Rand) casoLinha {
	criterios := []calculo.CriterioDenominador{calculo.CriterioCadastrados, calculo.CriterioAvaliados}
	c := casoLinha{
		criterioMedia: []calculo.CriterioMedia{calculo.CriterioMediaExata, calculo.CriterioMediaArredondada}[r.Intn(2)],
		criterioDen:   criterios[r.Intn(2)],
	}
	for i := 0; i < 4; i++ {
		ps := periodoSorteado{fechado: r.Intn(8) > 0, denFechamento: criterios[r.Intn(2)]}
		ps.cad = r.Intn(61)
		ps.aval = r.Intn(ps.cad + 1)
		ps.at = r.Intn(ps.aval + 1)
		switch r.Intn(6) {
		case 0:
			ps.aval, ps.at = 0, 0
		case 1, 2, 3:
			// Turma que vai bem: quase tudo avaliado e atingido, perto de 6,0.
			ps.aval = ps.cad - r.Intn(ps.cad/5+1)
			ps.at = ps.aval - r.Intn(ps.aval/2+1)
		}
		ps.dias = r.Intn(60)
		if ps.dias > 0 {
			ps.faltasF = r.Intn(ps.dias/4 + 1)
			ps.faltasFJ = r.Intn(ps.dias/6 + 1)
		}
		ps.semFaltasLancadas = r.Intn(8) == 0
		c.periodos = append(c.periodos, ps)
	}
	for _, ps := range c.periodos {
		if !ps.fechado {
			c.abertos++
		}
	}
	if c.abertos == 0 && r.Intn(6) == 0 {
		c.abertos = 1 // outra disciplina da turma com o período aberto
	}
	return c
}

// legadoDaLinha refaz a montagem do quadro do M7 (quadro.go, passo 7, depois da D-63) com a referência
// do M7 (referencia_m7_test.go): a nota e a fração exata por período, a média anual, a frequência e o
// resultado.
func legadoDaLinha(c casoLinha) (notas [4]*decimal.Decimal, media, freq *decimal.Decimal, res calculo.ResultadoFinal) {
	var razoes [4]*big.Rat
	var totalDias, totalFaltas int
	for i, ps := range c.periodos {
		obj := objetivos(ps.at, ps.aval-ps.at, ps.cad-ps.aval)
		crit := c.criterioDen
		if ps.fechado {
			// O fechamento grava a nota com o critério em vigor no fechamento.
			crit = ps.denFechamento
		}
		nota, at, av, cad := referenciaNota(obj, crit)
		notas[i] = nota
		razoes[i] = referenciaRazao(at, av, cad, crit)
		if !ps.semFaltasLancadas {
			totalDias += ps.dias
			totalFaltas += ps.faltasF + ps.faltasFJ
		}
	}
	media = referenciaMediaAnual(notas, razoes, c.criterioMedia)
	freq = calculo.CalcFrequencia(totalFaltas, totalDias)
	res = referenciaResultado(media, freq, c.abertos)
	return notas, media, freq, res
}

// linhaNova monta a mesma linha para CalcLinhaAnual com o perfil Brasil: o
// instantâneo de cada fechamento é o perfil Brasil com o critério de média atual (como
// no M7, em que o critério não mudava) e o denominador do fechamento.
func linhaNova(c casoLinha) calculo.LinhaAnual {
	atual := perfilBrasilDeTeste()
	atual.Denominador, atual.MediaAnual = c.criterioDen, c.criterioMedia
	var periodos []calculo.PeriodoDaLinha
	for i, ps := range c.periodos {
		per := calculo.PeriodoDaLinha{Numero: i + 1, Peso: dec("1")}
		if !ps.semFaltasLancadas {
			per.Faltas = calculo.ResultadoFaltas{Total: ps.faltasF + ps.faltasFJ, Justificadas: ps.faltasFJ, Injustificadas: ps.faltasF}
			per.Dias = ps.dias
			per.Total = calculo.ContagemChamada{Aulas: per.Dias, Faltas: per.Faltas} // regência: a linha é a total
		}
		if ps.fechado {
			inst := atual
			inst.Denominador = ps.denFechamento
			per.Fechado = congelada(ps.at, ps.aval, ps.cad, inst, dia.AddDate(0, i, 0))
		} else {
			per.AoVivo = objetivos(ps.at, ps.aval-ps.at, ps.cad-ps.aval)
		}
		periodos = append(periodos, per)
	}
	return calculo.CalcLinhaAnual(periodos, calculo.ExtrasDaLinha{}, c.abertos, atual)
}

// CalcLinhaAnual com o perfil Brasil reproduz o M7 (a referência sobre o oráculo) em 20.000 linhas sorteadas, com períodos abertos e fechados: a nota exibida de
// cada período, a média, a frequência e o resultado.
func TestLinhaAnualBrasilIgualAoLegado(t *testing.T) {
	r := rand.New(rand.NewSource(20261114))
	situacoes := map[calculo.SituacaoResultado]int{}
	mistos := 0
	for i := 0; i < 20000; i++ {
		c := sortearLinha(r)
		notas, media, freq, res := legadoDaLinha(c)
		l := linhaNova(c)

		for k := range c.periodos {
			var exibida *decimal.Decimal
			if l.Periodos[k].Nota != nil {
				exibida = &l.Periodos[k].Nota.Exibida
			}
			if !oraculoMesmoDecimal(notas[k], exibida) {
				t.Fatalf("caso %d, período %d: legado %s, novo %s (%+v)", i, k+1, oraculoFmt(notas[k]), oraculoFmt(exibida), c)
			}
		}
		var mediaNova *decimal.Decimal
		if l.NotaFinal.Calculada != nil {
			mediaNova = &l.NotaFinal.Calculada.Exibida
		}
		if !oraculoMesmoDecimal(media, mediaNova) || !oraculoMesmoDecimal(media, l.NotaFinal.Final) ||
			!oraculoMesmoDecimal(freq, l.Frequencia) || res.Situacao != l.Resultado.Situacao ||
			!oraculoMesmoDecimal(res.Nota, l.Resultado.Nota) || !oraculoMesmoDecimal(res.Frequencia, l.Resultado.Frequencia) {
			t.Fatalf("caso %d (%+v): legado média %s freq %s %s; novo média %s freq %s %s", i, c,
				oraculoFmt(media), oraculoFmt(freq), res.Situacao, oraculoFmt(mediaNova), oraculoFmt(l.Frequencia), l.Resultado.Situacao)
		}
		if l.Conceito != "" || l.NotaFinal.AjusteForaDaRegra {
			t.Fatalf("caso %d: o modelo Brasil não tem conceito nem ajuste", i)
		}
		situacoes[res.Situacao]++
		if c.abertos > 0 && c.abertos < 4 {
			mistos++
		}
	}
	for _, s := range []calculo.SituacaoResultado{calculo.SituacaoAprovado, calculo.SituacaoReprovadoNota,
		calculo.SituacaoReprovadoFrequencia, calculo.SituacaoEmCurso, calculo.SituacaoSemDados} {
		if situacoes[s] == 0 {
			t.Errorf("o gerador não produziu a situação %s", s)
		}
	}
	if mistos == 0 {
		t.Errorf("o gerador não produziu linhas com períodos abertos e fechados")
	}
	t.Logf("20000 linhas iguais ao legado; situações %v; %d com abertos e fechados", situacoes, mistos)
}

// Correção 6 da revisão: o pacote toma o maior entre o parâmetro periodosAbertos e os
// períodos abertos da própria linha. Uma linha com período aberto nunca dá resultado
// final, mesmo com o parâmetro zerado; o parâmetro maior (outra disciplina da turma
// aberta) continua valendo.
func TestLinhaAnualAbertosDaPropriaLinha(t *testing.T) {
	p := perfilBrasilDeTeste()
	aberta := []calculo.PeriodoDaLinha{
		{Numero: 1, Peso: dec("1"), Fechado: congelada(8, 10, 10, p, dia)},
		{Numero: 2, Peso: dec("1"), AoVivo: objetivos(8, 2, 0)},
	}
	conferirSituacao(t, calculo.CalcLinhaAnual(aberta, calculo.ExtrasDaLinha{}, 0, p).Resultado, calculo.SituacaoEmCurso)
	fechada := []calculo.PeriodoDaLinha{
		{Numero: 1, Peso: dec("1"), Fechado: congelada(8, 10, 10, p, dia)},
		{Numero: 2, Peso: dec("1"), Fechado: congelada(8, 10, 10, p, dia)},
	}
	conferirSituacao(t, calculo.CalcLinhaAnual(fechada, calculo.ExtrasDaLinha{}, 0, p).Resultado, calculo.SituacaoAprovado)
	conferirSituacao(t, calculo.CalcLinhaAnual(fechada, calculo.ExtrasDaLinha{}, 2, p).Resultado, calculo.SituacaoEmCurso)
}

// Correção 3 da revisão: período fechado com avaliados mas sem a nota gravada (dado
// incoerente; o fechamento grava a nota sempre que há avaliado). A exibida sai da
// fração refeita pelo instantâneo, e o período entra na média.
func TestPeriodoFechadoSemNotaGravada(t *testing.T) {
	p := perfilBrasilDeTeste()
	c := congelada(18, 33, 33, p, dia)
	c.Nota = nil
	l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{{Numero: 1, Peso: dec("1"), Fechado: c}}, calculo.ExtrasDaLinha{}, 0, p)
	if l.Periodos[0].Nota == nil || !l.Periodos[0].Nota.Exibida.Equal(dec("5.5")) {
		t.Fatalf("exibida refeita esperada 5,5, obteve %+v", l.Periodos[0].Nota)
	}
	conferirMedia(t, l.NotaFinal.Calculada, ptr("5.5"))
}

// PeriodoDoResultadoAnual aponta o mesmo fechamento que PerfilDoResultadoAnual escolhe.
func TestPeriodoDoResultadoAnual(t *testing.T) {
	a, b := perfilBrasilDeTeste(), perfilBrasilDeTeste()
	a.NotaAprovacao, b.NotaAprovacao = dec("5"), dec("7")
	f := func(p calculo.PerfilEfetivo, q time.Time) *calculo.NotaCongelada { return congelada(8, 10, 10, p, q) }
	casos := []struct {
		nome     string
		periodos []calculo.PeriodoDaLinha
		numero   int
		ok       bool
	}{
		{"CT-M8 o mais recente", []calculo.PeriodoDaLinha{{Numero: 1, Fechado: f(b, dia.AddDate(0, 9, 0))}, {Numero: 2, Fechado: f(a, dia)}}, 1, true},
		{"CT-M8 empate: o de maior número", []calculo.PeriodoDaLinha{{Numero: 1, Fechado: f(a, dia)}, {Numero: 2, Fechado: f(b, dia)}}, 2, true},
		{"CT-M8 algum aberto", []calculo.PeriodoDaLinha{{Numero: 1, Fechado: f(a, dia)}, {Numero: 2}}, 0, false},
		{"CT-M8 sem períodos", nil, 0, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			n, ok := calculo.PeriodoDoResultadoAnual(c.periodos)
			if n != c.numero || ok != c.ok {
				t.Errorf("%d %v, esperava %d %v", n, ok, c.numero, c.ok)
			}
			if ok && !calculo.PerfilDoResultadoAnual(c.periodos, perfilBrasilDeTeste()).NotaAprovacao.Equal(c.periodos[n-1].Fechado.Perfil.NotaAprovacao) {
				t.Error("o perfil escolhido é o do período apontado")
			}
		})
	}
}
