package calculo_test

import (
	"errors"
	"math/big"
	"math/rand"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// mediaDe monta a média final a partir da fração exata, arredondada nas casas dadas.
func mediaDe(exata *big.Rat, casas int32) *calculo.MediaFinal {
	return &calculo.MediaFinal{Exata: exata, Exibida: calculo.ArredondarRacional(exata, casas)}
}

// mediaDecimal monta a média final cuja exata é um decimal (sem dízima).
func mediaDecimal(s string, casas int32) *calculo.MediaFinal {
	return mediaDe(dec(s).Rat(), casas)
}

// perfilComAjuste é o perfil Brasil com o ajuste da nota final no modo e no limite dados.
func perfilComAjuste(modo calculo.ModoAjuste, limite string) calculo.PerfilEfetivo {
	p := perfilBrasilDeTeste()
	p.Ajuste = modo
	if limite != "" {
		l := dec(limite)
		p.LimiteAjuste = &l
	}
	return p
}

func conferirSituacao(t *testing.T, r calculo.ResultadoFinal, esperada calculo.SituacaoResultado) {
	t.Helper()
	if r.Situacao != esperada {
		t.Fatalf("situação esperada %s, obteve %s", esperada, r.Situacao)
	}
}

// CT-M8-07 TestAprovacaoD42: a base da aprovação decide qual valor é comparado.
func TestAprovacaoD42(t *testing.T) {
	freq := ptr("80")
	casos := []struct {
		nome      string
		periodos  []string // exatas dos períodos
		casas     int32
		aprovacao string
		base      calculo.BaseAprovacao
		esperada  calculo.SituacaoResultado
	}{
		{"CT-M8-07 média exata 6,95, uma casa, base exibida (7,0) → aprovado",
			[]string{"6.9", "7.0"}, 1, "7.0", calculo.BaseAprovacaoExibida, calculo.SituacaoAprovado},
		{"CT-M8-07 média exata 6,95, uma casa, base exata → reprovado por aproveitamento",
			[]string{"6.9", "7.0"}, 1, "7.0", calculo.BaseAprovacaoExata, calculo.SituacaoReprovadoNota},
		{"CT-M8-07 média exata 6,5, 0 casas, base exibida (7) → aprovado",
			[]string{"6", "7"}, 0, "7", calculo.BaseAprovacaoExibida, calculo.SituacaoAprovado},
		{"CT-M8-07 média exata 6,5, 0 casas, base exata → reprovado por aproveitamento",
			[]string{"6", "7"}, 0, "7", calculo.BaseAprovacaoExata, calculo.SituacaoReprovadoNota},
		{"base exata com média igual à aprovação → aprovado",
			[]string{"7", "7"}, 1, "7", calculo.BaseAprovacaoExata, calculo.SituacaoAprovado},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := perfilBrasilDeTeste()
			p.Casas, p.NotaAprovacao, p.BaseAprovacao = c.casas, dec(c.aprovacao), c.base
			var ps []calculo.EntradaPeriodo
			for _, s := range c.periodos {
				ps = append(ps, periodoNaMedia(notaDecimal(s, c.casas), "1", calculo.CriterioMediaExata))
			}
			n := calculo.ComporNotaFinal(calculo.CalcMediaFinal(ps, p), nil, p)
			conferirSituacao(t, calculo.CalcResultado(n, freq, 0, p), c.esperada)
		})
	}
}

// D-42 com base exata: a comparação é entre frações, sem truncamento. Uma média que
// fica 10⁻²⁰ abaixo de 7 é reprovada, embora 16 casas decimais a mostrassem como 7.
func TestAprovacaoD42ComparacaoExata(t *testing.T) {
	p := perfilBrasilDeTeste()
	p.NotaAprovacao, p.BaseAprovacao = dec("7"), calculo.BaseAprovacaoExata
	quase := new(big.Rat).Sub(big.NewRat(7, 1), new(big.Rat).SetFrac(big.NewInt(1), new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil)))
	n := calculo.ComporNotaFinal(mediaDe(quase, 1), nil, p)
	if n.Comparada == nil || n.Comparada.Cmp(quase) != 0 {
		t.Fatalf("comparada esperada %s, obteve %v", quase.RatString(), n.Comparada)
	}
	if !n.Final.Equal(dec("7")) {
		t.Fatalf("final (exibida) esperada 7,0, obteve %s", n.Final)
	}
	conferirSituacao(t, calculo.CalcResultado(n, ptr("100"), 0, p), calculo.SituacaoReprovadoNota)

	p.BaseAprovacao = calculo.BaseAprovacaoExibida
	n = calculo.ComporNotaFinal(mediaDe(quase, 1), nil, p)
	conferirSituacao(t, calculo.CalcResultado(n, ptr("100"), 0, p), calculo.SituacaoAprovado)
}

// CT-M8-08 TestAjusteLimite: calculada 6,0 e limite 1.
func TestAjusteLimite(t *testing.T) {
	seis := mediaDecimal("6.0", 1)
	limitado := perfilComAjuste(calculo.AjusteLimitado, "1")
	casos := []struct {
		nome      string
		calculada *calculo.MediaFinal
		proposta  string
		p         calculo.PerfilEfetivo
		erro      error
	}{
		{"CT-M8-08 7,0 aceito", seis, "7.0", limitado, nil},
		{"CT-M8-08 5,0 aceito", seis, "5.0", limitado, nil},
		{"CT-M8-08 6,0 aceito (igual à calculada)", seis, "6.0", limitado, nil},
		{"CT-M8-08 7,1 fora do limite", seis, "7.1", limitado, calculo.ErrAjusteForaDoLimite},
		{"CT-M8-08 4,9 fora do limite", seis, "4.9", limitado, calculo.ErrAjusteForaDoLimite},
		{"CT-M8-08 7,05 com mais casas que o perfil", seis, "7.05", limitado, calculo.ErrAjusteCasas},
		{"CT-M8-08 6,50 tem uma casa significativa", seis, "6.50", limitado, nil},
		{"CT-M8-08 11 fora da escala no modo livre", seis, "11", perfilComAjuste(calculo.AjusteLivre, ""), calculo.ErrAjusteForaDaEscala},
		{"CT-M8-08 −1 fora da escala no modo livre", seis, "-1", perfilComAjuste(calculo.AjusteLivre, ""), calculo.ErrAjusteForaDaEscala},
		{"CT-M8-08 11 fora da escala no modo limitado (a escala vem antes do limite)", seis, "11", limitado, calculo.ErrAjusteForaDaEscala},
		{"CT-M8-08 10 aceito no modo livre", seis, "10", perfilComAjuste(calculo.AjusteLivre, ""), nil},
		{"CT-M8-08 0 aceito no modo livre", seis, "0", perfilComAjuste(calculo.AjusteLivre, ""), nil},
		{"CT-M8-08 modo desligado", seis, "7.0", perfilComAjuste(calculo.AjusteDesligado, ""), calculo.ErrAjusteDesligado},
		{"CT-M8-08 modo desconhecido vale como desligado", seis, "7.0", perfilComAjuste("outro", ""), calculo.ErrAjusteDesligado},
		{"CT-M8-08 limitado sem limite (perfil inválido) vale como desligado", seis, "7.0", perfilComAjuste(calculo.AjusteLimitado, ""), calculo.ErrAjusteDesligado},
		{"CT-M8-08 calculada nula (D-62)", nil, "7.0", limitado, calculo.ErrSemNotaCalculada},
		{"CT-M8-08 desligado vem antes da calculada nula", nil, "7.0", perfilComAjuste(calculo.AjusteDesligado, ""), calculo.ErrAjusteDesligado},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := calculo.ValidarAjuste(c.calculada, dec(c.proposta), c.p)
			if !errors.Is(err, c.erro) {
				t.Fatalf("erro esperado %v, obteve %v", c.erro, err)
			}
		})
	}
}

// Os erros do ajuste são distintos entre si e têm texto (para o log; a mensagem ao
// usuário vem do dicionário).
func TestErrosDoAjusteDistintos(t *testing.T) {
	erros := []error{calculo.ErrAjusteDesligado, calculo.ErrSemNotaCalculada, calculo.ErrAjusteForaDaEscala,
		calculo.ErrAjusteForaDoLimite, calculo.ErrAjusteCasas}
	for i, a := range erros {
		if a.Error() == "" {
			t.Fatalf("erro %d sem texto", i)
		}
		for j, b := range erros {
			if i != j && errors.Is(a, b) {
				t.Fatalf("erros %d e %d iguais", i, j)
			}
		}
	}
}

// O intervalo do ajuste (D-43, D-62): livre = escala inteira; limitado = exibida ± limite,
// cortado na escala; desligado ou calculada nula = sem intervalo.
func TestIntervaloDoAjuste(t *testing.T) {
	casos := []struct {
		nome          string
		calculada     *calculo.MediaFinal
		p             calculo.PerfilEfetivo
		min, max      string
		ok            bool
		escalaMinima  string
		escalaMaxima  string
		casasDoPerfil int32
	}{
		{"limitado 6,0 ± 1", mediaDecimal("6.0", 1), perfilComAjuste(calculo.AjusteLimitado, "1"), "5", "7", true, "", "", 1},
		{"limitado mede sobre a exibida: exata 5,96 (6,0) ± 1", mediaDecimal("5.96", 1), perfilComAjuste(calculo.AjusteLimitado, "1"), "5", "7", true, "", "", 1},
		{"limitado cortado na máxima: 9,5 ± 1", mediaDecimal("9.5", 1), perfilComAjuste(calculo.AjusteLimitado, "1"), "8.5", "10", true, "", "", 1},
		{"limitado cortado na mínima: 0,5 ± 1", mediaDecimal("0.5", 1), perfilComAjuste(calculo.AjusteLimitado, "1"), "0", "1.5", true, "", "", 1},
		{"limitado na escala 1–5", mediaDecimal("2", 0), perfilComAjuste(calculo.AjusteLimitado, "1"), "1", "3", true, "1", "5", 0},
		{"livre: a escala inteira", mediaDecimal("6.0", 1), perfilComAjuste(calculo.AjusteLivre, ""), "0", "10", true, "", "", 1},
		{"desligado: sem intervalo", mediaDecimal("6.0", 1), perfilComAjuste(calculo.AjusteDesligado, ""), "0", "0", false, "", "", 1},
		{"calculada nula: sem intervalo (D-62)", nil, perfilComAjuste(calculo.AjusteLivre, ""), "0", "0", false, "", "", 1},
		{"limitado sem limite (perfil inválido): sem intervalo", mediaDecimal("6.0", 1), perfilComAjuste(calculo.AjusteLimitado, ""), "0", "0", false, "", "", 1},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := c.p
			if c.escalaMinima != "" {
				p.EscalaMinima, p.EscalaMaxima = dec(c.escalaMinima), dec(c.escalaMaxima)
			}
			p.Casas = c.casasDoPerfil
			min, max, ok := calculo.IntervaloDoAjuste(c.calculada, p)
			if ok != c.ok {
				t.Fatalf("ok esperado %v, obteve %v", c.ok, ok)
			}
			if ok && (!min.Equal(dec(c.min)) || !max.Equal(dec(c.max))) {
				t.Fatalf("intervalo esperado [%s, %s], obteve [%s, %s]", c.min, c.max, min, max)
			}
		})
	}
}

// ComporNotaFinal: sem ajuste, a final é a calculada exibida, e a comparada segue a base.
func TestComporNotaFinalSemAjuste(t *testing.T) {
	p := perfilBrasilDeTeste()
	m := mediaDe(big.NewRat(139, 20), 1) // 6,95 → 7,0
	n := calculo.ComporNotaFinal(m, nil, p)
	if n.Calculada != m || n.Ajuste != nil || n.AjusteForaDaRegra {
		t.Fatalf("nota final inesperada: %+v", n)
	}
	if !n.Final.Equal(dec("7.0")) || n.Comparada.Cmp(big.NewRat(7, 1)) != 0 {
		t.Fatalf("base exibida: final %s, comparada %s; esperadas 7,0 e 7", n.Final, n.Comparada.RatString())
	}
	p.BaseAprovacao = calculo.BaseAprovacaoExata
	n = calculo.ComporNotaFinal(m, nil, p)
	if !n.Final.Equal(dec("7.0")) || n.Comparada.Cmp(big.NewRat(139, 20)) != 0 {
		t.Fatalf("base exata: final %s, comparada %s; esperadas 7,0 e 139/20", n.Final, n.Comparada.RatString())
	}
	// A comparada é uma cópia: mudar a fração devolvida não muda a média.
	n.Comparada.SetInt64(0)
	if m.Exata.Cmp(big.NewRat(139, 20)) != 0 {
		t.Fatalf("a comparada compartilha a fração da média: %s", m.Exata.RatString())
	}

	vazia := calculo.ComporNotaFinal(nil, nil, p)
	if vazia.Calculada != nil || vazia.Final != nil || vazia.Comparada != nil || vazia.AjusteForaDaRegra {
		t.Fatalf("sem média, a nota final deve ser vazia: %+v", vazia)
	}
}

// ComporNotaFinal: o ajuste válido vale como final e como comparada, nas duas bases.
func TestComporNotaFinalComAjuste(t *testing.T) {
	for _, base := range []calculo.BaseAprovacao{calculo.BaseAprovacaoExibida, calculo.BaseAprovacaoExata} {
		t.Run(string(base), func(t *testing.T) {
			p := perfilComAjuste(calculo.AjusteLivre, "")
			p.BaseAprovacao = base
			ajuste := dec("8.5")
			n := calculo.ComporNotaFinal(mediaDecimal("5.96", 1), &ajuste, p)
			if n.AjusteForaDaRegra || n.Ajuste == nil || !n.Ajuste.Equal(ajuste) || !n.Final.Equal(ajuste) {
				t.Fatalf("ajuste deve valer: %+v", n)
			}
			if n.Comparada.Cmp(big.NewRat(17, 2)) != 0 {
				t.Fatalf("comparada esperada 8,5, obteve %s", n.Comparada.RatString())
			}
			if !n.Calculada.Exibida.Equal(dec("6.0")) {
				t.Fatalf("a calculada deve ser preservada (D-43): %s", n.Calculada.Exibida)
			}
			ajuste = dec("1") // o ajuste devolvido é uma cópia
			if !n.Ajuste.Equal(dec("8.5")) {
				t.Fatalf("o ajuste devolvido compartilha o valor de entrada")
			}
		})
	}
}

// CT-M8-09 TestAjusteMudaResultado: calculada 5,5 (reprovado) com ajuste 6,0 e limite 1
// → aprovado. Depois a calculada muda para 4,5: o ajuste sai da regra (D-61).
func TestAjusteMudaResultado(t *testing.T) {
	p := perfilComAjuste(calculo.AjusteLimitado, "1")
	ajuste := dec("6.0")
	freq := ptr("90")

	sem := calculo.ComporNotaFinal(mediaDecimal("5.5", 1), nil, p)
	conferirSituacao(t, calculo.CalcResultado(sem, freq, 0, p), calculo.SituacaoReprovadoNota)

	n := calculo.ComporNotaFinal(mediaDecimal("5.5", 1), &ajuste, p)
	if n.AjusteForaDaRegra || !n.Final.Equal(dec("6.0")) || !n.Calculada.Exibida.Equal(dec("5.5")) {
		t.Fatalf("CT-M8-09: final 6,0 com a calculada 5,5 preservada; obteve %+v", n)
	}
	r := calculo.CalcResultado(n, freq, 0, p)
	conferirSituacao(t, r, calculo.SituacaoAprovado)
	if !r.Nota.Equal(dec("6.0")) {
		t.Fatalf("a nota do resultado é a final: %s", r.Nota)
	}

	n = calculo.ComporNotaFinal(mediaDecimal("4.5", 1), &ajuste, p)
	if !n.AjusteForaDaRegra || n.Ajuste != nil || !n.Final.Equal(dec("4.5")) {
		t.Fatalf("CT-M8-09: ajuste fora da regra, final 4,5; obteve %+v", n)
	}
	conferirSituacao(t, calculo.CalcResultado(n, freq, 0, p), calculo.SituacaoReprovadoNota)

	// D-61: o mesmo vale quando o perfil desliga o ajuste ou a calculada fica nula.
	n = calculo.ComporNotaFinal(mediaDecimal("5.5", 1), &ajuste, perfilComAjuste(calculo.AjusteDesligado, ""))
	if !n.AjusteForaDaRegra || !n.Final.Equal(dec("5.5")) {
		t.Fatalf("ajuste com o modo desligado não vale: %+v", n)
	}
	n = calculo.ComporNotaFinal(nil, &ajuste, p)
	if !n.AjusteForaDaRegra || n.Final != nil || n.Comparada != nil {
		t.Fatalf("ajuste sem calculada não vale (D-62): %+v", n)
	}
	conferirSituacao(t, calculo.CalcResultado(n, freq, 0, p), calculo.SituacaoSemDados)
}

// CT-M8-10 TestConceito: conceitos 1/4/6/8/10; o rótulo da maior faixa cujo limite não
// passa da nota exibida.
func TestConceito(t *testing.T) {
	p := perfilArgentinaDeTeste() // A CONFIRMAR com a escola
	p.Casas = 1
	p.Expressao = calculo.ExpressaoConceito
	p.Conceitos = conceitosDeTeste()
	casos := []struct {
		nota     *decimal.Decimal
		esperado string
	}{
		{ptr("8"), "Avanzado"},
		{ptr("7.9"), "Alcanzado"},
		{ptr("10"), "Destacado"},
		{ptr("1"), "No alcanzó"},
		{ptr("4"), "En proceso"},
		{ptr("3.9"), "No alcanzó"},
		{nil, ""},
	}
	for _, c := range casos {
		if got := calculo.ConceitoDe(c.nota, p); got != c.esperado {
			t.Errorf("CT-M8-10 nota %s: conceito esperado %q, obteve %q", oraculoFmt(c.nota), c.esperado, got)
		}
	}
	p.Expressao = calculo.ExpressaoNumeroEConceito
	if got := calculo.ConceitoDe(ptr("8"), p); got != "Avanzado" {
		t.Errorf("CT-M8-10 numero_e_conceito: esperado Avanzado, obteve %q", got)
	}
	p.Expressao = calculo.ExpressaoNumero
	if got := calculo.ConceitoDe(ptr("8"), p); got != "" {
		t.Errorf("CT-M8-10 expressão numero: esperado \"\", obteve %q", got)
	}
	p.Expressao, p.Conceitos = calculo.ExpressaoConceito, nil
	if got := calculo.ConceitoDe(ptr("8"), p); got != "" {
		t.Errorf("sem conceitos: esperado \"\", obteve %q", got)
	}
	p.Conceitos = conceitosDeTeste()
	if got := calculo.ConceitoDe(ptr("0.5"), p); got != "" {
		t.Errorf("abaixo do primeiro conceito (perfil inválido): esperado \"\", obteve %q", got)
	}
}

// CT-M8-11 TestSemReprovacao: média 3, frequência 60%, sem reprovação, ano fechado →
// promovido, com as duas marcas (D-60).
func TestSemReprovacao(t *testing.T) {
	p := perfilBrasilDeTeste()
	p.PermiteReprovacao = false
	casos := []struct {
		nome                string
		media, freq         *decimal.Decimal
		abertos             int
		situacao            calculo.SituacaoResultado
		abaixoNota, abaixoF bool
	}{
		{"CT-M8-11 média 3 e 60% → promovido, abaixo da nota e da frequência", ptr("3"), ptr("60"), 0, calculo.SituacaoPromovido, true, true},
		{"média 7 e 60% → promovido, só abaixo da frequência", ptr("7"), ptr("60"), 0, calculo.SituacaoPromovido, false, true},
		{"média 3 e 80% → promovido, só abaixo da nota", ptr("3"), ptr("80"), 0, calculo.SituacaoPromovido, true, false},
		{"média 6,0 e 75,0% → promovido, sem marcas (as bordas não ficam abaixo)", ptr("6.0"), ptr("75.0"), 0, calculo.SituacaoPromovido, false, false},
		{"frequência nula não marca", ptr("7"), nil, 0, calculo.SituacaoPromovido, false, false},
		{"período aberto → em curso, sem marcas", ptr("3"), ptr("60"), 1, calculo.SituacaoEmCurso, false, false},
		{"sem média → sem dados", nil, ptr("60"), 0, calculo.SituacaoSemDados, false, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var m *calculo.MediaFinal
			if c.media != nil {
				m = mediaDecimal(c.media.String(), 1)
			}
			r := calculo.CalcResultado(calculo.ComporNotaFinal(m, nil, p), c.freq, c.abertos, p)
			conferirSituacao(t, r, c.situacao)
			if r.AbaixoNota != c.abaixoNota || r.AbaixoFrequencia != c.abaixoF {
				t.Fatalf("marcas esperadas nota=%v frequência=%v, obteve %v %v", c.abaixoNota, c.abaixoF, r.AbaixoNota, r.AbaixoFrequencia)
			}
		})
	}
	// Com reprovação permitida, as marcas não são usadas.
	r := calculo.CalcResultado(calculo.ComporNotaFinal(mediaDecimal("3", 1), nil, perfilBrasilDeTeste()), ptr("60"), 0, perfilBrasilDeTeste())
	conferirSituacao(t, r, calculo.SituacaoReprovadoNota)
	if r.AbaixoNota || r.AbaixoFrequencia {
		t.Fatalf("as marcas só existem na série sem reprovação: %+v", r)
	}
}

// CT-M8-12 TestFaltaJustificadaNaoConta: F = 2, FJ = 3, 49 dias.
func TestFaltaJustificadaNaoConta(t *testing.T) {
	faltas := calculo.CalcFaltas([]string{"F", "F", "FJ", "FJ", "FJ", "P"})
	p := perfilBrasilDeTeste()

	p.FaltaJustificadaConta = false
	if got := calculo.FaltasParaFrequencia(faltas, p); got != 2 {
		t.Fatalf("CT-M8-12 sem a justificada: faltas esperadas 2, obteve %d", got)
	}
	if got := calculo.CalcFrequencia(calculo.FaltasParaFrequencia(faltas, p), 49); !got.Equal(dec("95.9")) {
		t.Fatalf("CT-M8-12 (49 − 2) ÷ 49 = 95,9%%; obteve %s", got)
	}

	p.FaltaJustificadaConta = true
	if got := calculo.FaltasParaFrequencia(faltas, p); got != 5 {
		t.Fatalf("CT-M8-12 com a justificada: faltas esperadas 5, obteve %d", got)
	}
	if got := calculo.CalcFrequencia(calculo.FaltasParaFrequencia(faltas, p), 49); !got.Equal(dec("89.8")) {
		t.Fatalf("CT-M8-12 (49 − 5) ÷ 49 = 89,8%%; obteve %s", got)
	}
}

// Ordem do resultado (4.6): em curso, sem dados, promovido, nota, frequência, aprovado.
func TestCalcResultadoOrdem(t *testing.T) {
	p := perfilBrasilDeTeste()
	casos := []struct {
		nome     string
		media    string
		freq     *decimal.Decimal
		abertos  int
		esperada calculo.SituacaoResultado
	}{
		{"nota e frequência abaixo → reprovado por aproveitamento (a nota vem antes)", "5.9", ptr("70"), 0, calculo.SituacaoReprovadoNota},
		{"nota na borda, frequência 74,9 → reprovado por frequência", "6.0", ptr("74.9"), 0, calculo.SituacaoReprovadoFrequencia},
		{"nota e frequência nas bordas → aprovado", "6.0", ptr("75.0"), 0, calculo.SituacaoAprovado},
		{"frequência nula não reprova", "6.0", nil, 0, calculo.SituacaoAprovado},
		{"período aberto vem antes de tudo", "1", ptr("10"), 2, calculo.SituacaoEmCurso},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			n := calculo.ComporNotaFinal(mediaDecimal(c.media, 1), nil, p)
			r := calculo.CalcResultado(n, c.freq, c.abertos, p)
			conferirSituacao(t, r, c.esperada)
			if !r.Nota.Equal(dec(c.media)) || !oraculoMesmoDecimal(r.Frequencia, c.freq) {
				t.Fatalf("nota e frequência do resultado: %s, %s", r.Nota, oraculoFmt(r.Frequencia))
			}
		})
	}
}

// linhaDe monta a linha anual de uma disciplina já decidida: a nota final composta com o
// perfil da linha e o resultado da disciplina por esse perfil.
func linhaDe(calculada *calculo.MediaFinal, abertos int, p calculo.PerfilEfetivo) calculo.LinhaAnual {
	nf := calculo.ComporNotaFinal(calculada, nil, p)
	return calculo.LinhaAnual{NotaFinal: nf, Perfil: p, Resultado: calculo.CalcResultado(nf, nil, abertos, p)}
}

// ResultadoGeralBoletim: a mesma regra do resultado geral do boletim do M7 (boletim.go):
// a menor média entre as disciplinas (as nulas ficam de fora), com a frequência anual.
// Com um perfil só (o Brasil), é igual ao legado em 5.000 boletins sorteados.
func TestResultadoGeralBoletimIgualAoLegado(t *testing.T) {
	r := rand.New(rand.NewSource(20261114))
	p := perfilBrasilDeTeste()
	bordas := []string{"5.9", "6.0", "6.1", "0", "10", "7.4"}
	for i := 0; i < 5000; i++ {
		quantas := r.Intn(6)
		var medias []*decimal.Decimal
		var linhas []calculo.LinhaAnual
		freq := oraculoFrequenciaAleatoria(r)
		abertos := 0
		if r.Intn(5) == 0 {
			abertos = 1
		}
		for d := 0; d < quantas; d++ {
			var m *decimal.Decimal
			if r.Intn(4) > 0 {
				m = ptr(bordas[r.Intn(len(bordas))])
			}
			medias = append(medias, m)
			var calculada *calculo.MediaFinal
			if m != nil {
				calculada = &calculo.MediaFinal{Exata: m.Rat(), Exibida: *m}
			}
			linhas = append(linhas, linhaDe(calculada, abertos, p))
		}

		// O resultado geral do boletim do M7 (boletim.go, passo 7).
		var mediaGeral *decimal.Decimal
		for _, m := range medias {
			if m != nil && (mediaGeral == nil || m.LessThan(*mediaGeral)) {
				mediaGeral = m
			}
		}
		esperado := referenciaResultado(mediaGeral, freq, abertos)
		obtido := calculo.ResultadoGeralBoletim(linhas, freq, abertos)
		if esperado.Situacao != obtido.Situacao || !oraculoMesmoDecimal(esperado.Nota, obtido.Nota) ||
			!oraculoMesmoDecimal(esperado.Frequencia, obtido.Frequencia) {
			t.Fatalf("caso %d (%v, freq %s, abertos %d): M7 %s %s, novo %s %s", i, medias, oraculoFmt(freq), abertos,
				esperado.Situacao, oraculoFmt(esperado.Nota), obtido.Situacao, oraculoFmt(obtido.Nota))
		}
	}
}

// ResultadoGeralBoletim compara pela mesma base do resultado: com base exata, a 6,95
// reprova, mesmo com as duas exibidas em 7,0.
func TestResultadoGeralBoletimBaseExata(t *testing.T) {
	p := perfilBrasilDeTeste()
	p.NotaAprovacao, p.BaseAprovacao = dec("7"), calculo.BaseAprovacaoExata
	linhas := func(p calculo.PerfilEfetivo) []calculo.LinhaAnual {
		return []calculo.LinhaAnual{
			linhaDe(mediaDecimal("7.04", 1), 0, p),
			linhaDe(mediaDecimal("6.95", 1), 0, p),
			linhaDe(nil, 0, p),
		}
	}
	r := calculo.ResultadoGeralBoletim(linhas(p), ptr("90"), 0)
	conferirSituacao(t, r, calculo.SituacaoReprovadoNota)
	if !r.Nota.Equal(dec("7.0")) {
		t.Fatalf("a nota do resultado geral é a final da disciplina de menor comparada: %s", r.Nota)
	}
	p.BaseAprovacao = calculo.BaseAprovacaoExibida
	conferirSituacao(t, calculo.ResultadoGeralBoletim(linhas(p), ptr("90"), 0), calculo.SituacaoAprovado)
	conferirSituacao(t, calculo.ResultadoGeralBoletim(nil, ptr("90"), 0), calculo.SituacaoSemDados)
	conferirSituacao(t, calculo.ResultadoGeralBoletim([]calculo.LinhaAnual{linhaDe(nil, 0, p)}, ptr("90"), 0), calculo.SituacaoSemDados)
	conferirSituacao(t, calculo.ResultadoGeralBoletim(nil, ptr("90"), 1), calculo.SituacaoEmCurso)
}

// Correção da revisão da T6 (decisão do coordenador, 2026-11-14): o resultado geral usa,
// para a política, o perfil que decidiu cada linha, e não o perfil atual. Ano fechado
// com aprovação 6,0 no instantâneo, perfil atual com 7,0, disciplinas com média 6,5:
// as disciplinas e o geral continuam "aprovado" (4.7: mudar a aprovação depois do ano
// encerrado não muda resultado nenhum).
func TestResultadoGeralComOPerfilDeCadaLinha(t *testing.T) {
	inst, atual := perfilBrasilDeTeste(), perfilBrasilDeTeste()
	atual.NotaAprovacao = dec("7.0")
	var linhas []calculo.LinhaAnual
	for d := 0; d < 2; d++ {
		l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{
			{Numero: 1, Peso: dec("1"), Fechado: congelada(6, 10, 10, inst, dia)},
			{Numero: 2, Peso: dec("1"), Fechado: congelada(7, 10, 10, inst, dia)},
		}, calculo.ExtrasDaLinha{}, 0, atual)
		conferirMedia(t, l.NotaFinal.Calculada, ptr("6.5"))
		conferirSituacao(t, l.Resultado, calculo.SituacaoAprovado)
		if !l.Perfil.NotaAprovacao.Equal(dec("6.0")) {
			t.Fatalf("a linha deve expor o perfil que a decidiu (o instantâneo): aprovação %s", l.Perfil.NotaAprovacao)
		}
		linhas = append(linhas, l)
	}
	r := calculo.ResultadoGeralBoletim(linhas, ptr("90"), 0)
	conferirSituacao(t, r, calculo.SituacaoAprovado)
	if !r.Nota.Equal(dec("6.5")) || !r.Frequencia.Equal(dec("90")) {
		t.Fatalf("nota %s e frequência %s do resultado geral", oraculoFmt(r.Nota), oraculoFmt(r.Frequencia))
	}
}

// Opção A (decisão do coordenador, 2026-11-14): com perfis diferentes entre as linhas,
// cada disciplina é julgada pela regra do seu perfil, e o geral não contradiz nenhuma.
// "Promovido" só quando nenhuma reprovou pela sua regra e ao menos uma foi promovida.
func TestResultadoGeralPerfisDiferentes(t *testing.T) {
	seis, sete := perfilBrasilDeTeste(), perfilBrasilDeTeste()
	sete.NotaAprovacao = dec("7.0")
	semReprovacao := perfilBrasilDeTeste()
	semReprovacao.PermiteReprovacao = false
	freq90 := perfilBrasilDeTeste()
	freq90.FrequenciaMinima = dec("90.0")

	casos := []struct {
		nome                string
		linhas              []calculo.LinhaAnual
		freq                *decimal.Decimal
		situacao            calculo.SituacaoResultado
		nota                string
		abaixoNota, abaixoF bool
	}{
		{"Português 6,5 com aprovação 6,0 + Matemática 6,8 com 7,0 → reprovado por aproveitamento",
			[]calculo.LinhaAnual{linhaDe(mediaDecimal("6.5", 1), 0, seis), linhaDe(mediaDecimal("6.8", 1), 0, sete)},
			ptr("90"), calculo.SituacaoReprovadoNota, "6.5", false, false},
		{"a disciplina de menor média aprovada não salva a outra: 6,8/6,0 + 6,9/7,0",
			[]calculo.LinhaAnual{linhaDe(mediaDecimal("6.8", 1), 0, seis), linhaDe(mediaDecimal("6.9", 1), 0, sete)},
			ptr("90"), calculo.SituacaoReprovadoNota, "6.8", false, false},
		{"todas acima da sua aprovação → aprovado",
			[]calculo.LinhaAnual{linhaDe(mediaDecimal("6.5", 1), 0, seis), linhaDe(mediaDecimal("7.2", 1), 0, sete)},
			ptr("90"), calculo.SituacaoAprovado, "6.5", false, false},
		{"a frequência anual é comparada com a mínima de cada perfil: 85% < 90% → reprovado por frequência",
			[]calculo.LinhaAnual{linhaDe(mediaDecimal("8", 1), 0, seis), linhaDe(mediaDecimal("9", 1), 0, freq90)},
			ptr("85"), calculo.SituacaoReprovadoFrequencia, "8", false, false},
		{"a nota vem antes da frequência entre linhas diferentes",
			[]calculo.LinhaAnual{linhaDe(mediaDecimal("9", 1), 0, freq90), linhaDe(mediaDecimal("6.5", 1), 0, sete)},
			ptr("85"), calculo.SituacaoReprovadoNota, "6.5", false, false},
		{"promovido não vale se outra disciplina reprovou por frequência pela sua regra",
			[]calculo.LinhaAnual{linhaDe(mediaDecimal("7", 1), 0, seis), linhaDe(mediaDecimal("3", 1), 0, semReprovacao)},
			ptr("60"), calculo.SituacaoReprovadoFrequencia, "3", false, false},
		{"promovido: nenhuma reprovou e uma foi promovida; marcas só das promovidas",
			[]calculo.LinhaAnual{linhaDe(mediaDecimal("7", 1), 0, seis), linhaDe(mediaDecimal("3", 1), 0, semReprovacao)},
			ptr("80"), calculo.SituacaoPromovido, "3", true, false},
		{"promovido com as duas marcas, todas promovidas",
			[]calculo.LinhaAnual{linhaDe(mediaDecimal("3", 1), 0, semReprovacao), linhaDe(mediaDecimal("8", 1), 0, semReprovacao)},
			ptr("60"), calculo.SituacaoPromovido, "3", true, true},
		{"uma reprovada por nota pela sua regra vence a promovida",
			[]calculo.LinhaAnual{linhaDe(mediaDecimal("5", 1), 0, seis), linhaDe(mediaDecimal("3", 1), 0, semReprovacao)},
			ptr("80"), calculo.SituacaoReprovadoNota, "3", false, false},
		{"linha em curso deixa o geral em curso, mesmo com o parâmetro zerado",
			[]calculo.LinhaAnual{linhaDe(mediaDecimal("5", 1), 0, seis), linhaDe(mediaDecimal("8", 1), 1, sete)},
			ptr("80"), calculo.SituacaoEmCurso, "5", false, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := calculo.ResultadoGeralBoletim(c.linhas, c.freq, 0)
			conferirSituacao(t, r, c.situacao)
			if !r.Nota.Equal(dec(c.nota)) {
				t.Fatalf("nota do geral %s, esperada %s (a menor comparada)", oraculoFmt(r.Nota), c.nota)
			}
			if r.AbaixoNota != c.abaixoNota || r.AbaixoFrequencia != c.abaixoF {
				t.Fatalf("marcas nota=%v frequência=%v, esperadas %v %v", r.AbaixoNota, r.AbaixoFrequencia, c.abaixoNota, c.abaixoF)
			}
		})
	}
}

// D-47 com a D-60: SituacaoDoAluno conta promovido junto com aprovado.
func TestSituacaoDoAlunoPromovido(t *testing.T) {
	ap, pr, rn := calculo.SituacaoAprovado, calculo.SituacaoPromovido, calculo.SituacaoReprovadoNota
	verificarResumo(t, calculo.SituacaoDoAluno([]calculo.SituacaoResultado{pr, pr}),
		calculo.ResumoSituacaoAluno{Situacao: ap, TotalDisciplinas: 2})
	verificarResumo(t, calculo.SituacaoDoAluno([]calculo.SituacaoResultado{pr, calculo.SituacaoSemDados}),
		calculo.ResumoSituacaoAluno{Situacao: ap, TotalDisciplinas: 2})
	verificarResumo(t, calculo.SituacaoDoAluno([]calculo.SituacaoResultado{pr, rn}),
		calculo.ResumoSituacaoAluno{Situacao: rn, TotalDisciplinas: 2, Reprovadas: 1, Motivo: rn})
}

// TestAbaixoDaAprovacao: o painel compara pela base da aprovação do perfil (D-42): a nota exibida
// (padrão) ou a fração exata.
func TestAbaixoDaAprovacao(t *testing.T) {
	p := perfilBrasilDeTeste() // aprovação 6,0, base exibida
	// 5,95 de fração exata: exibida 6,0 (meia unidade para cima).
	_, quase := calculo.NotaDoPeriodo(objetivos(119, 81, 0), calculo.PerfilEfetivo{
		EscalaMinima: dec("0"), EscalaMaxima: dec("10"), Casas: 1, Conversao: calculo.ConversaoProporcional,
		Denominador: calculo.CriterioCadastrados, NotaAprovacao: dec("6"), BaseAprovacao: calculo.BaseAprovacaoExibida})
	if quase == nil || quase.Exibida.String() != "6" || quase.Exata.Cmp(big.NewRat(119, 20)) != 0 {
		t.Fatalf("nota de partida inesperada: %+v", quase)
	}
	casos := []struct {
		nome   string
		nota   calculo.Nota
		base   calculo.BaseAprovacao
		abaixo bool
	}{
		{"exibida 6,0 com fração 5,95 não está abaixo (base exibida)", *quase, calculo.BaseAprovacaoExibida, false},
		{"a mesma nota está abaixo pela base exata", *quase, calculo.BaseAprovacaoExata, true},
		{"exibida 5,9 está abaixo", calculo.Nota{Exata: big.NewRat(59, 10), Exibida: dec("5.9")}, calculo.BaseAprovacaoExibida, true},
		{"exata 6,0 não está abaixo", calculo.Nota{Exata: big.NewRat(6, 1), Exibida: dec("6")}, calculo.BaseAprovacaoExata, false},
		{"sem Exata, a base exata compara a exibida", calculo.Nota{Exibida: dec("5.9")}, calculo.BaseAprovacaoExata, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p.BaseAprovacao = c.base
			if got := calculo.AbaixoDaAprovacao(c.nota, p); got != c.abaixo {
				t.Errorf("AbaixoDaAprovacao = %v, esperado %v", got, c.abaixo)
			}
		})
	}
}
