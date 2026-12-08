package perfil_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }
func pdec(s string) *decimal.Decimal {
	d := dec(s)
	return &d
}
func pbool(b bool) *bool                                               { return &b }
func pexpr(e dominio.ExpressaoNota) *dominio.ExpressaoNota             { return &e }
func pbase(b dominio.BaseAprovacao) *dominio.BaseAprovacao             { return &b }
func pmodo(m dominio.ModoAjusteNotaFinal) *dominio.ModoAjusteNotaFinal { return &m }

func conceitos(pares ...string) []dominio.ConceitoNota {
	var out []dominio.ConceitoNota
	for i := 0; i < len(pares); i += 2 {
		out = append(out, dominio.ConceitoNota{NotaDe: dec(pares[i]), Rotulo: pares[i+1]})
	}
	return out
}

// anoComConceitos é um perfil de ano com conceitos, base dos testes de ajuste.
func anoComConceitos() dominio.PerfilAvaliacao {
	p := perfil.ModeloBrasil()
	p.Expressao = dominio.ExpressaoNumeroEConceito
	p.Conceitos = conceitos("0", "Insuficiente", "6", "Suficiente", "9", "Pleno")
	return p
}

func ciclo1() dominio.AjusteSerie {
	return dominio.AjusteSerie{Nome: "1º ciclo", Nivel: dominio.NivelFundamental, AnoDe: 1, AnoAte: 3}
}

func TestEfetivoSemSerie(t *testing.T) {
	p := anoComConceitos()
	aj := ciclo1()
	aj.NotaAprovacao = pdec("5")
	p.AjustesSerie = []dominio.AjusteSerie{aj}
	e := perfil.Efetivo(p, nil)
	if !e.NotaAprovacao.Equal(dec("6")) {
		t.Errorf("CT-M8 sem série deve usar o ano: aprovação %s", e.NotaAprovacao)
	}
	if e.Expressao != calculo.ExpressaoNumeroEConceito || len(e.Conceitos) != 3 {
		t.Errorf("expressão/conceitos do ano: %v %v", e.Expressao, e.Conceitos)
	}
}

func TestEfetivoNaFaixaSobrepoe(t *testing.T) {
	p := anoComConceitos()
	aj := ciclo1()
	aj.NotaAprovacao = pdec("5")
	aj.BaseAprovacao = pbase(dominio.BaseAprovacaoExata)
	aj.PermiteReprovacao = pbool(false)
	aj.Expressao = pexpr(dominio.ExpressaoConceito)
	aj.Ajuste = pmodo(dominio.AjusteLimitado)
	aj.LimiteAjuste = pdec("1.5")
	p.AjustesSerie = []dominio.AjusteSerie{aj}
	e := perfil.Efetivo(p, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 2})
	if !e.NotaAprovacao.Equal(dec("5")) || e.BaseAprovacao != calculo.BaseAprovacaoExata ||
		e.PermiteReprovacao || e.Expressao != calculo.ExpressaoConceito ||
		e.Ajuste != calculo.AjusteLimitado || e.LimiteAjuste == nil || !e.LimiteAjuste.Equal(dec("1.5")) {
		t.Errorf("ajuste não sobrepôs: %+v", e)
	}
	// o que o ajuste não toca continua do ano
	if !e.EscalaMaxima.Equal(dec("10")) || e.MediaFinal != calculo.MediaFinalSimples {
		t.Errorf("itens do ano alterados: %+v", e)
	}
}

func TestEfetivoItemNuloHerda(t *testing.T) {
	p := anoComConceitos()
	p.Ajuste = dominio.AjusteLimitado
	p.LimiteAjuste = pdec("2")
	aj := ciclo1()
	aj.NotaAprovacao = pdec("5")
	p.AjustesSerie = []dominio.AjusteSerie{aj}
	e := perfil.Efetivo(p, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 1})
	if !e.NotaAprovacao.Equal(dec("5")) {
		t.Fatalf("aprovação: %s", e.NotaAprovacao)
	}
	if e.BaseAprovacao != calculo.BaseAprovacaoExibida || !e.PermiteReprovacao ||
		e.Expressao != calculo.ExpressaoNumeroEConceito || len(e.Conceitos) != 3 ||
		e.Ajuste != calculo.AjusteLimitado || e.LimiteAjuste == nil || !e.LimiteAjuste.Equal(dec("2")) {
		t.Errorf("itens nulos deviam herdar: %+v", e)
	}
}

func TestEfetivoForaDasFaixas(t *testing.T) {
	p := anoComConceitos()
	aj := ciclo1()
	aj.NotaAprovacao = pdec("5")
	p.AjustesSerie = []dominio.AjusteSerie{aj}
	for nome, s := range map[string]dominio.Serie{
		"outro ano":   {Nivel: dominio.NivelFundamental, Ano: 4},
		"outro nível": {Nivel: dominio.NivelMedio, Ano: 1},
	} {
		e := perfil.Efetivo(p, &s)
		if !e.NotaAprovacao.Equal(dec("6")) {
			t.Errorf("CT-M8 %s: aprovação %s, esperava a do ano", nome, e.NotaAprovacao)
		}
	}
}

func TestConceitosDoAjusteSubstituem(t *testing.T) {
	p := anoComConceitos()
	aj := ciclo1()
	aj.Conceitos = conceitos("0", "Não", "5", "Sim")
	p.AjustesSerie = []dominio.AjusteSerie{aj}
	e := perfil.Efetivo(p, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 3})
	want := []calculo.Conceito{{NotaDe: dec("0"), Rotulo: "Não"}, {NotaDe: dec("5"), Rotulo: "Sim"}}
	if !reflect.DeepEqual(e.Conceitos, want) {
		t.Errorf("a lista do ajuste devia substituir a do ano: %+v", e.Conceitos)
	}
	// o perfil de origem não é alterado pela resolução
	if len(p.Conceitos) != 3 {
		t.Errorf("Efetivo alterou o perfil do ano")
	}
}

func TestEfetivoConverteFaixasEmFracao(t *testing.T) {
	p := perfil.ModeloBrasil()
	p.Conversao = dominio.ConversaoTabela
	p.Faixas = []dominio.FaixaConversao{{PercentualDe: dec("0"), Nota: dec("1")}, {PercentualDe: dec("33.33"), Nota: dec("2")}}
	e := perfil.Efetivo(p, nil)
	if e.Conversao != calculo.ConversaoTabela || len(e.Faixas) != 2 ||
		!e.Faixas[1].PercentualDe.Equal(dec("0.3333")) || !e.Faixas[1].Nota.Equal(dec("2")) {
		t.Errorf("faixas: %+v", e.Faixas)
	}
}

func TestMudancasEstruturaisEscala(t *testing.T) {
	antes := perfil.ModeloBrasil()
	depois := perfil.ModeloBrasil()
	depois.EscalaMinima = dec("1")
	depois.EscalaMaxima = dec("5")
	depois.Casas = 0
	depois.Conversao = dominio.ConversaoTabela
	depois.Faixas = []dominio.FaixaConversao{{PercentualDe: dec("0"), Nota: dec("1")}, {PercentualDe: dec("60"), Nota: dec("2")}}
	depois.MediaFinal = dominio.MediaFinalPonderada
	depois.FaltaJustificadaConta = false
	depois.Expressao = dominio.ExpressaoConceito
	depois.Conceitos = conceitos("1", "A", "3", "B")
	got := perfil.MudancasEstruturais(antes, depois)
	want := []string{"conversao.faixas", "conversao.forma", "escala.casasDecimais", "escala.maxima", "escala.minima",
		"expressao.conceitos", "expressao.forma", "frequencia.faltaJustificadaConta", "mediaFinal"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	if got := perfil.MudancasEstruturais(antes, perfil.ModeloBrasil()); len(got) != 0 {
		t.Errorf("perfis iguais: %v", got)
	}
}

func TestMudancasEstruturaisFaixasEConceitosItemAItem(t *testing.T) {
	base := func() dominio.PerfilAvaliacao {
		p := anoComConceitos()
		p.Conversao = dominio.ConversaoTabela
		p.Faixas = []dominio.FaixaConversao{{PercentualDe: dec("0"), Nota: dec("1")}, {PercentualDe: dec("60"), Nota: dec("2")}}
		return p
	}
	casos := []struct {
		nome string
		mexe func(*dominio.PerfilAvaliacao)
		want []string
	}{
		{"CT-M8 percentual da faixa", func(p *dominio.PerfilAvaliacao) { p.Faixas[1].PercentualDe = dec("65") }, []string{"conversao.faixas"}},
		{"CT-M8 nota da faixa", func(p *dominio.PerfilAvaliacao) { p.Faixas[1].Nota = dec("3") }, []string{"conversao.faixas"}},
		{"CT-M8 quantidade de faixas", func(p *dominio.PerfilAvaliacao) { p.Faixas = p.Faixas[:1] }, []string{"conversao.faixas"}},
		{"CT-M8 limite do conceito", func(p *dominio.PerfilAvaliacao) { p.Conceitos[1].NotaDe = dec("7") }, []string{"expressao.conceitos"}},
		{"CT-M8 quantidade de conceitos", func(p *dominio.PerfilAvaliacao) { p.Conceitos = p.Conceitos[:2] }, []string{"expressao.conceitos"}},
		{"CT-M8 mesma escala com zeros à direita", func(p *dominio.PerfilAvaliacao) { p.EscalaMaxima = dec("10.00") }, nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			antes, depois := base(), base()
			c.mexe(&depois)
			got := perfil.MudancasEstruturais(antes, depois)
			if len(got) != len(c.want) || (len(got) > 0 && !reflect.DeepEqual(got, c.want)) {
				t.Errorf("got %v want %v", got, c.want)
			}
		})
	}
}

func TestMudancasEstruturaisAjusteComConceito(t *testing.T) {
	antes := anoComConceitos()
	aj := ciclo1()
	aj.Conceitos = conceitos("0", "Não", "5", "Sim")
	antes.AjustesSerie = []dominio.AjusteSerie{aj}

	t.Run("CT-M8 limite do conceito do ajuste", func(t *testing.T) {
		depois := anoComConceitos()
		aj2 := aj
		aj2.Conceitos = conceitos("0", "Não", "6", "Sim")
		depois.AjustesSerie = []dominio.AjusteSerie{aj2}
		got := perfil.MudancasEstruturais(antes, depois)
		if !reflect.DeepEqual(got, []string{"ajustesSerie"}) {
			t.Errorf("got %v", got)
		}
	})
	t.Run("CT-M8 remover o ajuste que tinha conceitos", func(t *testing.T) {
		got := perfil.MudancasEstruturais(antes, anoComConceitos())
		if !reflect.DeepEqual(got, []string{"ajustesSerie"}) {
			t.Errorf("got %v", got)
		}
	})
	t.Run("CT-M8 criar ajuste com expressão de outra forma", func(t *testing.T) {
		antes := anoComConceitos()
		depois := anoComConceitos()
		aj2 := ciclo1()
		aj2.Expressao = pexpr(dominio.ExpressaoNumero)
		depois.AjustesSerie = []dominio.AjusteSerie{aj2}
		got := perfil.MudancasEstruturais(antes, depois)
		if !reflect.DeepEqual(got, []string{"ajustesSerie"}) {
			t.Errorf("got %v", got)
		}
	})
	t.Run("CT-M8 mudar a faixa de séries que muda o efetivo", func(t *testing.T) {
		depois := anoComConceitos()
		aj2 := aj
		aj2.AnoAte = 4
		depois.AjustesSerie = []dominio.AjusteSerie{aj2}
		got := perfil.MudancasEstruturais(antes, depois)
		if !reflect.DeepEqual(got, []string{"ajustesSerie"}) {
			t.Errorf("got %v", got)
		}
	})
	t.Run("CT-M8 mudança do ano já listada não repete o ajuste", func(t *testing.T) {
		antes := anoComConceitos()
		aj3 := ciclo1()
		aj3.Expressao = pexpr(dominio.ExpressaoConceito)
		antes.AjustesSerie = []dominio.AjusteSerie{aj3}
		depois := anoComConceitos()
		depois.Expressao = dominio.ExpressaoNumero
		// o ano mudou a forma e o ajuste (que forçava "conceito") saiu: só "expressao.forma"
		got := perfil.MudancasEstruturais(antes, depois)
		if !reflect.DeepEqual(got, []string{"expressao.forma"}) {
			t.Errorf("got %v", got)
		}
	})
	t.Run("CT-M8 conceitos do ano mudaram e o ajuste herda", func(t *testing.T) {
		antes := anoComConceitos()
		aj3 := ciclo1()
		aj3.NotaAprovacao = pdec("5")
		antes.AjustesSerie = []dominio.AjusteSerie{aj3}
		depois := anoComConceitos()
		depois.Conceitos = conceitos("0", "Insuficiente", "7", "Suficiente", "9", "Pleno")
		depois.AjustesSerie = []dominio.AjusteSerie{aj3}
		got := perfil.MudancasEstruturais(antes, depois)
		if !reflect.DeepEqual(got, []string{"expressao.conceitos"}) {
			t.Errorf("got %v", got)
		}
	})
}

func TestAjusteSoDePoliticaNaoEEstrutural(t *testing.T) {
	antes := anoComConceitos()
	aj := ciclo1()
	aj.NotaAprovacao = pdec("5")
	antes.AjustesSerie = []dominio.AjusteSerie{aj}

	depois := anoComConceitos()
	aj2 := ciclo1()
	aj2.NotaAprovacao = pdec("4")
	aj2.BaseAprovacao = pbase(dominio.BaseAprovacaoExata)
	aj2.PermiteReprovacao = pbool(false)
	aj2.Ajuste = pmodo(dominio.AjusteLivre)
	depois.AjustesSerie = []dominio.AjusteSerie{aj2}
	depois.NotaAprovacao = dec("7")
	depois.BaseAprovacao = dominio.BaseAprovacaoExata
	depois.PermiteReprovacao = false
	depois.FrequenciaMinima = dec("80")
	depois.Denominador = dominio.DenominadorAvaliados
	depois.MediaAnual = dominio.MediaNotaArredondada
	depois.Ajuste = dominio.AjusteLimitado
	depois.LimiteAjuste = pdec("1")
	depois.Versao = 9

	if got := perfil.MudancasEstruturais(antes, depois); len(got) != 0 {
		t.Errorf("só política mudou, mas voltou %v", got)
	}
}

func TestRotuloNaoEEstrutural(t *testing.T) {
	antes := anoComConceitos()
	aj := ciclo1()
	aj.Conceitos = conceitos("0", "Não", "5", "Sim")
	antes.AjustesSerie = []dominio.AjusteSerie{aj}

	depois := anoComConceitos()
	depois.Conceitos[1].Rotulo = "Suficiênte corrigido"
	aj2 := aj
	aj2.Conceitos = conceitos("0", "Nao", "5", "Sim!")
	depois.AjustesSerie = []dominio.AjusteSerie{aj2}
	if got := perfil.MudancasEstruturais(antes, depois); len(got) != 0 {
		t.Errorf("rótulo é política, mas voltou %v", got)
	}
}

func TestInstantaneoIdaEVolta(t *testing.T) {
	casos := map[string]calculo.PerfilEfetivo{
		"CT-M8 Brasil": perfil.Efetivo(perfil.ModeloBrasil(), nil),
		"CT-M8 tabela, conceitos e ajuste limitado": {
			EscalaMinima: dec("1"), EscalaMaxima: dec("10"), Casas: 0,
			Conversao: calculo.ConversaoTabela,
			Faixas: []calculo.FaixaConversao{
				{PercentualDe: dec("0"), Nota: dec("1")},
				{PercentualDe: dec("0.3333"), Nota: dec("2")},
				{PercentualDe: dec("0.6"), Nota: dec("5")},
			},
			Denominador: calculo.CriterioAvaliados, MediaAnual: calculo.CriterioMediaArredondada,
			MediaFinal: calculo.MediaFinalPonderada, NotaAprovacao: dec("7"),
			BaseAprovacao: calculo.BaseAprovacaoExata, PermiteReprovacao: false,
			FrequenciaMinima: dec("72.5"), FaltaJustificadaConta: false,
			Expressao: calculo.ExpressaoNumeroEConceito,
			Conceitos: []calculo.Conceito{{NotaDe: dec("1"), Rotulo: "No alcanzó \"x\""}, {NotaDe: dec("6"), Rotulo: "Alcanzado"}},
			Ajuste:    calculo.AjusteLimitado, LimiteAjuste: pdec("1"),
		},
	}
	for nome, e := range casos {
		t.Run(nome, func(t *testing.T) {
			raw, err := perfil.CodificarInstantaneo(e)
			if err != nil {
				t.Fatal(err)
			}
			got, err := perfil.DecodificarInstantaneo(raw)
			if err != nil {
				t.Fatal(err)
			}
			raw2, _ := perfil.CodificarInstantaneo(got)
			if string(raw) != string(raw2) {
				t.Errorf("a saída não é determinística/sem perda:\n%s\n%s", raw, raw2)
			}
			assertIguais(t, e, got)
		})
	}
}

// assertIguais compara dois perfis efetivos valor a valor (decimais por Equal).
func assertIguais(t *testing.T, a, b calculo.PerfilEfetivo) {
	t.Helper()
	eq := func(x, y decimal.Decimal) bool { return x.Equal(y) }
	ok := eq(a.EscalaMinima, b.EscalaMinima) && eq(a.EscalaMaxima, b.EscalaMaxima) && a.Casas == b.Casas &&
		a.Conversao == b.Conversao && len(a.Faixas) == len(b.Faixas) && a.Denominador == b.Denominador &&
		a.MediaAnual == b.MediaAnual && a.MediaFinal == b.MediaFinal && eq(a.NotaAprovacao, b.NotaAprovacao) &&
		a.BaseAprovacao == b.BaseAprovacao && a.PermiteReprovacao == b.PermiteReprovacao &&
		eq(a.FrequenciaMinima, b.FrequenciaMinima) && a.FaltaJustificadaConta == b.FaltaJustificadaConta &&
		a.Expressao == b.Expressao && len(a.Conceitos) == len(b.Conceitos) && a.Ajuste == b.Ajuste &&
		(a.LimiteAjuste == nil) == (b.LimiteAjuste == nil)
	if !ok {
		t.Errorf("perfis diferentes:\n%+v\n%+v", a, b)
		return
	}
	for i := range a.Faixas {
		ok = ok && eq(a.Faixas[i].PercentualDe, b.Faixas[i].PercentualDe) && eq(a.Faixas[i].Nota, b.Faixas[i].Nota)
	}
	for i := range a.Conceitos {
		ok = ok && eq(a.Conceitos[i].NotaDe, b.Conceitos[i].NotaDe) && a.Conceitos[i].Rotulo == b.Conceitos[i].Rotulo
	}
	if a.LimiteAjuste != nil {
		ok = ok && eq(*a.LimiteAjuste, *b.LimiteAjuste)
	}
	if !ok {
		t.Errorf("listas ou limite diferentes:\n%+v\n%+v", a, b)
	}
}

// TestInstantaneoFormato1 trava o JSON exato (chaves, ordem, decimais como string
// canônica, limiteAjuste sempre presente) que o SQL da 000016 também monta.
func TestInstantaneoFormato1(t *testing.T) {
	raw, err := perfil.CodificarInstantaneo(perfil.Efetivo(perfil.ModeloBrasil(), nil))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"formato":1,"escalaMinima":"0","escalaMaxima":"10","casas":1,"conversao":"proporcional","faixas":[],` +
		`"denominador":"cadastrados","mediaAnual":"nota_exata","mediaFinal":"simples","notaAprovacao":"6",` +
		`"baseAprovacao":"exibida","permiteReprovacao":true,"frequenciaMinima":"75","faltaJustificadaConta":true,` +
		`"expressao":"numero","conceitos":[],"ajuste":"desligado","limiteAjuste":null}`
	if string(raw) != want {
		t.Errorf("got  %s\nwant %s", raw, want)
	}

	e := perfil.Efetivo(perfil.ModeloBrasil(), nil)
	e.NotaAprovacao = dec("6.50")
	e.EscalaMaxima = dec("1e1")
	e.Conversao = calculo.ConversaoTabela
	e.Faixas = []calculo.FaixaConversao{{PercentualDe: dec("0.6000"), Nota: dec("2.0")}}
	e.Ajuste = calculo.AjusteLimitado
	e.LimiteAjuste = pdec("1.50")
	raw, _ = perfil.CodificarInstantaneo(e)
	s := string(raw)
	for _, frag := range []string{`"escalaMaxima":"10"`, `"notaAprovacao":"6.5"`,
		`"faixas":[{"percentualDe":"60","nota":"2"}]`, `"limiteAjuste":"1.5"`} {
		if !strings.Contains(s, frag) {
			t.Errorf("faltou %s em %s", frag, s)
		}
	}
}

// semChave devolve o JSON sem a chave de primeiro nível.
func semChave(t *testing.T, raw []byte, chave string) []byte {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m[chave]; !ok {
		t.Fatalf("chave %q não existe", chave)
	}
	delete(m, chave)
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestEfetivoLivreNaoHerdaLimite: decisão 3 da T7. O ajuste que traz o modo traz o
// limite (nil fora de "limitado"), e o "livre" não herda o limite 2 do ano.
func TestEfetivoLivreNaoHerdaLimite(t *testing.T) {
	p := perfil.ModeloBrasil()
	p.Ajuste = dominio.AjusteLimitado
	p.LimiteAjuste = pdec("2")
	aj := ciclo1()
	aj.Ajuste = pmodo(dominio.AjusteLivre)
	p.AjustesSerie = []dominio.AjusteSerie{aj}
	e := perfil.Efetivo(p, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 1})
	if e.Ajuste != calculo.AjusteLivre || e.LimiteAjuste != nil {
		t.Errorf("CT-M8 livre não deve herdar o limite: %v %v", e.Ajuste, e.LimiteAjuste)
	}
	if e.Validar() != nil {
		t.Errorf("o efetivo devia ser válido: %v", e.Validar())
	}
}

// TestEfetivoEnumeracoesDoDominioEDoCalculo amarra cada código do domínio ao do cálculo
// (a conversão é por texto: se um lado mudar o código, o teste quebra).
func TestEfetivoEnumeracoesDoDominioEDoCalculo(t *testing.T) {
	casos := []struct {
		nome string
		mexe func(*dominio.PerfilAvaliacao)
		ok   func(calculo.PerfilEfetivo) bool
	}{
		{"CT-M8 conversão tabela", func(p *dominio.PerfilAvaliacao) { p.Conversao = dominio.ConversaoTabela },
			func(e calculo.PerfilEfetivo) bool { return e.Conversao == calculo.ConversaoTabela }},
		{"CT-M8 conversão proporcional", func(p *dominio.PerfilAvaliacao) { p.Conversao = dominio.ConversaoProporcional },
			func(e calculo.PerfilEfetivo) bool { return e.Conversao == calculo.ConversaoProporcional }},
		{"CT-M8 média final ponderada", func(p *dominio.PerfilAvaliacao) { p.MediaFinal = dominio.MediaFinalPonderada },
			func(e calculo.PerfilEfetivo) bool { return e.MediaFinal == calculo.MediaFinalPonderada }},
		{"CT-M8 média final simples", func(p *dominio.PerfilAvaliacao) { p.MediaFinal = dominio.MediaFinalSimples },
			func(e calculo.PerfilEfetivo) bool { return e.MediaFinal == calculo.MediaFinalSimples }},
		{"CT-M8 denominador avaliados", func(p *dominio.PerfilAvaliacao) { p.Denominador = dominio.DenominadorAvaliados },
			func(e calculo.PerfilEfetivo) bool { return e.Denominador == calculo.CriterioAvaliados }},
		{"CT-M8 denominador cadastrados", func(p *dominio.PerfilAvaliacao) { p.Denominador = dominio.DenominadorCadastrados },
			func(e calculo.PerfilEfetivo) bool { return e.Denominador == calculo.CriterioCadastrados }},
		{"CT-M8 média anual arredondada", func(p *dominio.PerfilAvaliacao) { p.MediaAnual = dominio.MediaNotaArredondada },
			func(e calculo.PerfilEfetivo) bool { return e.MediaAnual == calculo.CriterioMediaArredondada }},
		{"CT-M8 média anual exata", func(p *dominio.PerfilAvaliacao) { p.MediaAnual = dominio.MediaNotaExata },
			func(e calculo.PerfilEfetivo) bool { return e.MediaAnual == calculo.CriterioMediaExata }},
		{"CT-M8 base exata", func(p *dominio.PerfilAvaliacao) { p.BaseAprovacao = dominio.BaseAprovacaoExata },
			func(e calculo.PerfilEfetivo) bool { return e.BaseAprovacao == calculo.BaseAprovacaoExata }},
		{"CT-M8 base exibida", func(p *dominio.PerfilAvaliacao) { p.BaseAprovacao = dominio.BaseAprovacaoExibida },
			func(e calculo.PerfilEfetivo) bool { return e.BaseAprovacao == calculo.BaseAprovacaoExibida }},
		{"CT-M8 expressão número", func(p *dominio.PerfilAvaliacao) { p.Expressao = dominio.ExpressaoNumero },
			func(e calculo.PerfilEfetivo) bool { return e.Expressao == calculo.ExpressaoNumero }},
		{"CT-M8 expressão conceito", func(p *dominio.PerfilAvaliacao) { p.Expressao = dominio.ExpressaoConceito },
			func(e calculo.PerfilEfetivo) bool { return e.Expressao == calculo.ExpressaoConceito }},
		{"CT-M8 expressão número e conceito", func(p *dominio.PerfilAvaliacao) { p.Expressao = dominio.ExpressaoNumeroEConceito },
			func(e calculo.PerfilEfetivo) bool { return e.Expressao == calculo.ExpressaoNumeroEConceito }},
		{"CT-M8 ajuste desligado", func(p *dominio.PerfilAvaliacao) { p.Ajuste = dominio.AjusteDesligado },
			func(e calculo.PerfilEfetivo) bool { return e.Ajuste == calculo.AjusteDesligado }},
		{"CT-M8 ajuste limitado", func(p *dominio.PerfilAvaliacao) { p.Ajuste = dominio.AjusteLimitado },
			func(e calculo.PerfilEfetivo) bool { return e.Ajuste == calculo.AjusteLimitado }},
		{"CT-M8 ajuste livre", func(p *dominio.PerfilAvaliacao) { p.Ajuste = dominio.AjusteLivre },
			func(e calculo.PerfilEfetivo) bool { return e.Ajuste == calculo.AjusteLivre }},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := perfil.ModeloBrasil()
			c.mexe(&p)
			if !c.ok(perfil.Efetivo(p, nil)) {
				t.Errorf("o código do domínio não corresponde ao do cálculo")
			}
		})
	}
}

func TestDecodificarInstantaneoInvalido(t *testing.T) {
	valido, _ := perfil.CodificarInstantaneo(perfil.Efetivo(perfil.ModeloBrasil(), nil))
	troca := func(de, para string) []byte {
		s := strings.Replace(string(valido), de, para, 1)
		if s == string(valido) {
			t.Fatalf("troca %q não achou nada", de)
		}
		return []byte(s)
	}
	comFaixa := func(de, para string) []byte {
		s := strings.Replace(string(valido), `"faixas":[]`, `"faixas":[{"percentualDe":"0","nota":"1"}]`, 1)
		return []byte(strings.Replace(s, de, para, 1))
	}
	comConceito := func(de, para string) []byte {
		s := strings.Replace(string(valido), `"conceitos":[]`, `"conceitos":[{"notaDe":"0","rotulo":"x"}]`, 1)
		return []byte(strings.Replace(s, de, para, 1))
	}
	casos := map[string][]byte{
		"CT-M8 não é JSON":             []byte(`{`),
		"CT-M8 formato desconhecido":   troca(`"formato":1`, `"formato":99`),
		"CT-M8 chave desconhecida":     troca(`"formato":1`, `"formato":1,"x":1`),
		"CT-M8 escalaMinima inválida":  troca(`"escalaMinima":"0"`, `"escalaMinima":"abc"`),
		"CT-M8 escalaMaxima inválida":  troca(`"escalaMaxima":"10"`, `"escalaMaxima":"abc"`),
		"CT-M8 notaAprovacao inválida": troca(`"notaAprovacao":"6"`, `"notaAprovacao":"abc"`),
		"CT-M8 frequencia inválida":    troca(`"frequenciaMinima":"75"`, `"frequenciaMinima":"abc"`),
		"CT-M8 limite inválido":        troca(`"limiteAjuste":null`, `"limiteAjuste":"abc"`),
		"CT-M8 percentualDe inválido":  comFaixa(`"percentualDe":"0"`, `"percentualDe":"abc"`),
		"CT-M8 nota da faixa inválida": comFaixa(`"nota":"1"`, `"nota":"abc"`),
		"CT-M8 notaDe inválido":        comConceito(`"notaDe":"0"`, `"notaDe":"abc"`),
		"CT-M8 lixo depois do objeto":  append(append([]byte{}, valido...), []byte(` {}`)...),

		"CT-M8 chave faltando permiteReprovacao":           semChave(t, valido, "permiteReprovacao"),
		"CT-M8 chave faltando faltaJustificadaConta":       semChave(t, valido, "faltaJustificadaConta"),
		"CT-M8 chave faltando casas":                       semChave(t, valido, "casas"),
		"CT-M8 chave faltando limiteAjuste":                semChave(t, valido, "limiteAjuste"),
		"CT-M8 chave faltando formato":                     semChave(t, valido, "formato"),
		"CT-M8 chave faltando faixas":                      semChave(t, valido, "faixas"),
		"CT-M8 chave faltando conceitos":                   semChave(t, valido, "conceitos"),
		"CT-M8 chave faltando na faixa":                    comFaixa(`"nota":"1"`, `"notaX":"1"`),
		"CT-M8 chave faltando no conceito":                 comConceito(`"rotulo":"x"`, `"rotuloX":"x"`),
		"CT-M8 faixas nulas":                               troca(`"faixas":[]`, `"faixas":null`),
		"CT-M8 conceitos não é lista":                      troca(`"conceitos":[]`, `"conceitos":{}`),
		"CT-M8 faixa nula":                                 troca(`"faixas":[]`, `"faixas":[null]`),
		"CT-M8 conceito nulo":                              troca(`"conceitos":[]`, `"conceitos":[null]`),
		"CT-M8 conversão desconhecida":                     troca(`"conversao":"proporcional"`, `"conversao":"xyz"`),
		"CT-M8 denominador desconhecido":                   troca(`"denominador":"cadastrados"`, `"denominador":"xyz"`),
		"CT-M8 mediaAnual desconhecida":                    troca(`"mediaAnual":"nota_exata"`, `"mediaAnual":"xyz"`),
		"CT-M8 mediaFinal desconhecida":                    troca(`"mediaFinal":"simples"`, `"mediaFinal":"xyz"`),
		"CT-M8 base desconhecida":                          troca(`"baseAprovacao":"exibida"`, `"baseAprovacao":"xyz"`),
		"CT-M8 expressão desconhecida":                     troca(`"expressao":"numero"`, `"expressao":"xyz"`),
		"CT-M8 ajuste desconhecido":                        troca(`"ajuste":"desligado"`, `"ajuste":"xyz"`),
		"CT-M8 não passa no Validar (escala)":              troca(`"escalaMaxima":"10"`, `"escalaMaxima":"0"`),
		"CT-M8 não passa no Validar (casas)":               troca(`"casas":1`, `"casas":5`),
		"CT-M8 não passa no Validar (limitado sem limite)": troca(`"ajuste":"desligado"`, `"ajuste":"limitado"`),
	}
	for nome, raw := range casos {
		t.Run(nome, func(t *testing.T) {
			if _, err := perfil.DecodificarInstantaneo(raw); err == nil {
				t.Errorf("devia recusar: %s", raw)
			}
		})
	}
}

// TestModeloBrasil: o modelo é dado e bate campo a campo com a fixture do cálculo e com
// os padrões da 000016 (contrato do M8, 12.1). O "want" abaixo é uma cópia manual de
// perfilBrasilDeTeste() em internal/servico/calculo/perfil_test.go: essa é a fonte, e as
// duas devem ser mantidas em sincronia.
func TestModeloBrasil(t *testing.T) {
	m := perfil.ModeloBrasil()
	e := perfil.Efetivo(m, nil)
	if erros := e.Validar(); len(erros) != 0 {
		t.Fatalf("CT-M8 o modelo Brasil devia ser válido: %v", erros)
	}
	want := calculo.PerfilEfetivo{
		EscalaMinima: dec("0"), EscalaMaxima: dec("10"), Casas: 1,
		Conversao:   calculo.ConversaoProporcional,
		Denominador: calculo.CriterioCadastrados, MediaAnual: calculo.CriterioMediaExata,
		MediaFinal: calculo.MediaFinalSimples, NotaAprovacao: dec("6.0"),
		BaseAprovacao: calculo.BaseAprovacaoExibida, PermiteReprovacao: true,
		FrequenciaMinima: dec("75.0"), FaltaJustificadaConta: true,
		Expressao: calculo.ExpressaoNumero, Ajuste: calculo.AjusteDesligado,
	}
	assertIguais(t, want, e)
	if e.LimiteAjuste != nil || len(e.Faixas) != 0 || len(e.Conceitos) != 0 {
		t.Errorf("listas e limite deviam estar vazios: %+v", e)
	}
	if m.ModeloOrigem != "brasil" || m.Versao != 1 || m.TravadoEm != nil || len(m.AjustesSerie) != 0 {
		t.Errorf("controle do modelo: %+v", m)
	}
	// cada chamada devolve um valor novo (sem fatias compartilhadas)
	m.Faixas = append(m.Faixas, dominio.FaixaConversao{})
	if len(perfil.ModeloBrasil().Faixas) != 0 {
		t.Error("o modelo é compartilhado entre chamadas")
	}
	var generico map[string]any
	raw, _ := perfil.CodificarInstantaneo(e)
	if err := json.Unmarshal(raw, &generico); err != nil || generico["formato"] != float64(1) {
		t.Errorf("instantâneo do modelo: %v %v", err, generico)
	}
}

func TestModeloPorCodigo(t *testing.T) {
	for _, codigo := range []string{"", "brasil"} {
		m, ok := perfil.ModeloPorCodigo(codigo)
		if !ok || m.ModeloOrigem != "brasil" {
			t.Errorf("código %q: ok=%v modelo=%q", codigo, ok, m.ModeloOrigem)
		}
	}
	for _, codigo := range []string{"paraguai", "argentina", "chile"} {
		if _, ok := perfil.ModeloPorCodigo(codigo); ok {
			t.Errorf("código %q não deveria existir antes do M11", codigo)
		}
	}
}

// TestDecodificarLiteralDoContrato decodifica o literal do formato 1 copiado do contrato do M8
// (3.5), com espaços e chaves em outra ordem, como o jsonb o devolve do banco.
func TestDecodificarLiteralDoContrato(t *testing.T) {
	literal := `{"formato": 1, "escalaMinima": "0", "escalaMaxima": "10", "casas": 1,
 "conversao": "proporcional", "faixas": [],
 "denominador": "cadastrados", "mediaAnual": "nota_exata", "mediaFinal": "simples",
 "notaAprovacao": "6", "baseAprovacao": "exibida", "permiteReprovacao": true,
 "frequenciaMinima": "75", "faltaJustificadaConta": true,
 "expressao": "numero", "conceitos": [],
 "ajuste": "desligado", "limiteAjuste": null}`
	// Como o jsonb devolve: chaves ordenadas por tamanho e depois por ordem alfabética.
	jsonb := `{"casas": 1, "ajuste": "desligado", "faixas": [], "formato": 1, "conceitos": [], "conversao": "proporcional",
 "expressao": "numero", "mediaFinal": "simples", "mediaAnual": "nota_exata", "denominador": "cadastrados",
 "escalaMaxima": "10", "escalaMinima": "0", "limiteAjuste": null, "notaAprovacao": "6", "baseAprovacao": "exibida",
 "frequenciaMinima": "75", "permiteReprovacao": true, "faltaJustificadaConta": true}`
	esperado := perfil.Efetivo(perfil.ModeloBrasil(), nil)
	for nome, bruto := range map[string]string{"literal do contrato": literal, "ordem do jsonb": jsonb} {
		got, err := perfil.DecodificarInstantaneo([]byte(bruto))
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		a, _ := perfil.CodificarInstantaneo(got)
		b, _ := perfil.CodificarInstantaneo(esperado)
		if string(a) != string(b) {
			t.Errorf("%s: got %s, want %s", nome, a, b)
		}
	}
}
