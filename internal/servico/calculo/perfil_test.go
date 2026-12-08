package calculo_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// dec converte o literal de um caso de teste em decimal (pânico em literal inválido).
func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// perfilBrasilDeTeste é a fixture do modelo Brasil (contrato do M8, 4.1 e 12.1): os
// mesmos valores do modelo em servico/perfil/modelos.go, que o pacote calculo não
// conhece. 0–10, uma casa, proporcional, cadastrados, nota_exata, média simples,
// aprovação 6,0 pela nota exibida, 75% com a falta justificada contando, número, sem
// ajuste. É o comportamento do M7: CT-01 a CT-18 e o oráculo rodam com ele.
func perfilBrasilDeTeste() calculo.PerfilEfetivo {
	return calculo.PerfilEfetivo{
		EscalaMinima:          dec("0"),
		EscalaMaxima:          dec("10"),
		Casas:                 1,
		Conversao:             calculo.ConversaoProporcional,
		Denominador:           calculo.CriterioCadastrados,
		MediaAnual:            calculo.CriterioMediaExata,
		MediaFinal:            calculo.MediaFinalSimples,
		NotaAprovacao:         dec("6.0"),
		BaseAprovacao:         calculo.BaseAprovacaoExibida,
		PermiteReprovacao:     true,
		FrequenciaMinima:      dec("75.0"),
		FaltaJustificadaConta: true,
		Expressao:             calculo.ExpressaoNumero,
		Ajuste:                calculo.AjusteDesligado,
	}
}

// perfilParaguaiDeTeste segue o modelo Paraguai de docs/produto/modelos-regionais.md
// (PY-01, PY-02): escala 1–5, 0 casas, tabela com exigência de 60%, aprovação 2.
// A CONFIRMAR com a escola (questionário do especialista-metodologia-regional).
func perfilParaguaiDeTeste() calculo.PerfilEfetivo {
	p := perfilBrasilDeTeste()
	p.EscalaMinima, p.EscalaMaxima, p.Casas = dec("1"), dec("5"), 0
	p.Conversao = calculo.ConversaoTabela
	p.Faixas = []calculo.FaixaConversao{
		{PercentualDe: dec("0"), Nota: dec("1")},
		{PercentualDe: dec("0.60"), Nota: dec("2")},
		{PercentualDe: dec("0.70"), Nota: dec("3")},
		{PercentualDe: dec("0.80"), Nota: dec("4")},
		{PercentualDe: dec("0.90"), Nota: dec("5")},
	}
	p.NotaAprovacao = dec("2")
	return p
}

// perfilArgentinaDeTeste segue o modelo Argentina de docs/produto/modelos-regionais.md
// (AR-01, AR-02): escala 1–10, 0 casas, tabela de 10 faixas ("% × 10, meia unidade
// para cima, com piso 1"), aprovação 7. A CONFIRMAR com a escola.
func perfilArgentinaDeTeste() calculo.PerfilEfetivo {
	p := perfilBrasilDeTeste()
	p.EscalaMinima, p.EscalaMaxima, p.Casas = dec("1"), dec("10"), 0
	p.Conversao = calculo.ConversaoTabela
	p.Faixas = []calculo.FaixaConversao{
		{PercentualDe: dec("0"), Nota: dec("1")},
		{PercentualDe: dec("0.15"), Nota: dec("2")},
		{PercentualDe: dec("0.25"), Nota: dec("3")},
		{PercentualDe: dec("0.35"), Nota: dec("4")},
		{PercentualDe: dec("0.45"), Nota: dec("5")},
		{PercentualDe: dec("0.55"), Nota: dec("6")},
		{PercentualDe: dec("0.65"), Nota: dec("7")},
		{PercentualDe: dec("0.75"), Nota: dec("8")},
		{PercentualDe: dec("0.85"), Nota: dec("9")},
		{PercentualDe: dec("0.95"), Nota: dec("10")},
	}
	p.NotaAprovacao = dec("7")
	return p
}

// conceitosDeTeste são os conceitos do exemplo do contrato (3.1), na escala 1–10.
func conceitosDeTeste() []calculo.Conceito {
	return []calculo.Conceito{
		{NotaDe: dec("1"), Rotulo: "No alcanzó"},
		{NotaDe: dec("4"), Rotulo: "En proceso"},
		{NotaDe: dec("6"), Rotulo: "Alcanzado"},
		{NotaDe: dec("8"), Rotulo: "Avanzado"},
		{NotaDe: dec("10"), Rotulo: "Destacado"},
	}
}

// camposDosErros devolve os nomes de campo dos erros, ordenados, e falha se algum
// campo aparecer duas vezes (Validar devolve um erro por campo).
func camposDosErros(t *testing.T, erros []calculo.ErroCampo) []string {
	t.Helper()
	vistos := map[string]bool{}
	campos := make([]string, 0, len(erros))
	for _, e := range erros {
		if vistos[e.Campo] {
			t.Errorf("campo %q com mais de um erro", e.Campo)
		}
		if e.Motivo == "" {
			t.Errorf("campo %q sem motivo", e.Campo)
		}
		vistos[e.Campo] = true
		campos = append(campos, e.Campo)
	}
	sort.Strings(campos)
	return campos
}

// Perfis válidos não têm erro: os três modelos, e variações com conceitos e ajuste.
func TestValidarPerfilValido(t *testing.T) {
	comConceitos := perfilArgentinaDeTeste()
	comConceitos.Expressao = calculo.ExpressaoNumeroEConceito
	comConceitos.Conceitos = conceitosDeTeste()

	limitado := perfilBrasilDeTeste()
	limitado.Ajuste = calculo.AjusteLimitado
	limite := dec("1.5")
	limitado.LimiteAjuste = &limite

	livreAvaliados := perfilBrasilDeTeste()
	livreAvaliados.Ajuste = calculo.AjusteLivre
	livreAvaliados.Denominador = calculo.CriterioAvaliados
	livreAvaliados.MediaAnual = calculo.CriterioMediaArredondada
	livreAvaliados.MediaFinal = calculo.MediaFinalPonderada
	livreAvaliados.BaseAprovacao = calculo.BaseAprovacaoExata
	livreAvaliados.Casas = 2
	livreAvaliados.NotaAprovacao = dec("5.75")

	casos := map[string]calculo.PerfilEfetivo{
		"Brasil":                      perfilBrasilDeTeste(),
		"Paraguai":                    perfilParaguaiDeTeste(),
		"Argentina":                   perfilArgentinaDeTeste(),
		"conceitos":                   comConceitos,
		"ajuste limitado":             limitado,
		"livre, avaliados, ponderada": livreAvaliados,
		"conceito só, frequência 0": func() calculo.PerfilEfetivo {
			p := comConceitos
			p.Expressao = calculo.ExpressaoConceito
			p.FrequenciaMinima = dec("0")
			return p
		}(),
		"escala 0–100, frequência 100,0": func() calculo.PerfilEfetivo {
			p := perfilBrasilDeTeste()
			p.EscalaMaxima = dec("100")
			p.FrequenciaMinima = dec("100.0")
			return p
		}(),
	}
	for nome, p := range casos {
		t.Run(nome, func(t *testing.T) {
			if erros := p.Validar(); len(erros) != 0 {
				t.Fatalf("perfil válido recusado: %+v", erros)
			}
		})
	}
}

// CT-M8-15 TestValidarPerfil: cada invariante quebrada dá um erro, no campo certo,
// no formato da API (conversao.faixas.2.nota), e só um erro por campo.
func TestValidarPerfil(t *testing.T) {
	type caso struct {
		nome   string
		perfil func() calculo.PerfilEfetivo
		campos []string
	}
	py := perfilParaguaiDeTeste
	br := perfilBrasilDeTeste
	ar := func() calculo.PerfilEfetivo {
		p := perfilArgentinaDeTeste()
		p.Expressao = calculo.ExpressaoConceito
		p.Conceitos = conceitosDeTeste()
		return p
	}
	casos := []caso{
		// Os seis casos da tabela 13.1.
		{"CT-M8-15 faixas sem 0% na primeira", func() calculo.PerfilEfetivo {
			p := py()
			p.Faixas[0].PercentualDe = dec("0.10")
			return p
		}, []string{"conversao.faixas.0.percentualDe"}},
		{"CT-M8-15 faixas fora de ordem", func() calculo.PerfilEfetivo {
			p := py()
			p.Faixas[2].PercentualDe = dec("0.55")
			return p
		}, []string{"conversao.faixas.2.percentualDe"}},
		{"CT-M8-15 nota de faixa fora da escala", func() calculo.PerfilEfetivo {
			p := py()
			p.Faixas[4].Nota = dec("6")
			return p
		}, []string{"conversao.faixas.4.nota"}},
		{"CT-M8-15 conceitos sem a mínima", func() calculo.PerfilEfetivo {
			p := ar()
			p.Conceitos[0].NotaDe = dec("2")
			return p
		}, []string{"expressao.conceitos.0.notaDe"}},
		{"CT-M8-15 limite com o modo livre", func() calculo.PerfilEfetivo {
			p := br()
			p.Ajuste = calculo.AjusteLivre
			l := dec("1")
			p.LimiteAjuste = &l
			return p
		}, []string{"ajusteNotaFinal.limite"}},
		{"CT-M8-15 mínima igual à máxima", func() calculo.PerfilEfetivo {
			p := br()
			p.EscalaMinima = dec("10")
			return p
		}, []string{"escala.maxima"}},
		{"CT-M8-15 mínima maior que a máxima", func() calculo.PerfilEfetivo {
			p := br()
			p.EscalaMinima, p.EscalaMaxima = dec("5"), dec("1")
			return p
		}, []string{"escala.maxima"}},

		// Escala e casas.
		{"mínima negativa", func() calculo.PerfilEfetivo { p := br(); p.EscalaMinima = dec("-1"); return p }, []string{"escala.minima"}},
		{"máxima acima de 100", func() calculo.PerfilEfetivo { p := br(); p.EscalaMaxima = dec("101"); return p }, []string{"escala.maxima"}},
		{"casas acima de 2", func() calculo.PerfilEfetivo { p := br(); p.Casas = 3; return p }, []string{"escala.casasDecimais"}},
		{"casas negativas", func() calculo.PerfilEfetivo { p := br(); p.Casas = -1; return p }, []string{"escala.casasDecimais"}},
		{"mínima e máxima com mais casas que o perfil", func() calculo.PerfilEfetivo {
			p := py()
			p.EscalaMinima, p.EscalaMaxima = dec("0.5"), dec("5.5")
			return p
		}, []string{"escala.maxima", "escala.minima"}},

		// Conversão.
		{"forma de conversão desconhecida", func() calculo.PerfilEfetivo { p := br(); p.Conversao = "linear"; return p }, []string{"conversao.forma"}},
		{"proporcional com faixas", func() calculo.PerfilEfetivo { p := br(); p.Faixas = py().Faixas; return p }, []string{"conversao.faixas"}},
		{"tabela com uma faixa só", func() calculo.PerfilEfetivo { p := py(); p.Faixas = p.Faixas[:1]; return p }, []string{"conversao.faixas"}},
		{"tabela sem faixa", func() calculo.PerfilEfetivo { p := py(); p.Faixas = nil; return p }, []string{"conversao.faixas"}},
		{"tabela com 21 faixas", func() calculo.PerfilEfetivo {
			p := br()
			p.Conversao = calculo.ConversaoTabela
			p.EscalaMaxima = dec("100")
			for i := 0; i < 21; i++ {
				p.Faixas = append(p.Faixas, calculo.FaixaConversao{
					PercentualDe: decimal.New(int64(i*4), -2), Nota: decimal.NewFromInt(int64(i)),
				})
			}
			return p
		}, []string{"conversao.faixas"}},
		{"percentual igual ao anterior", func() calculo.PerfilEfetivo {
			p := py()
			p.Faixas[3].PercentualDe = dec("0.70")
			return p
		}, []string{"conversao.faixas.3.percentualDe"}},
		{"percentual acima de 100%", func() calculo.PerfilEfetivo {
			p := py()
			p.Faixas[4].PercentualDe = dec("1.01")
			return p
		}, []string{"conversao.faixas.4.percentualDe"}},
		{"percentual com mais de 2 casas em pontos percentuais", func() calculo.PerfilEfetivo {
			p := py()
			p.Faixas[1].PercentualDe = dec("0.60005")
			return p
		}, []string{"conversao.faixas.1.percentualDe"}},
		{"nota de faixa abaixo da mínima", func() calculo.PerfilEfetivo {
			p := py()
			p.Faixas[0].Nota = dec("0")
			return p
		}, []string{"conversao.faixas.0.nota"}},
		{"notas de faixa não crescentes", func() calculo.PerfilEfetivo {
			p := py()
			p.Faixas[2].Nota = dec("2")
			return p
		}, []string{"conversao.faixas.2.nota"}},
		{"nota de faixa com mais casas que o perfil", func() calculo.PerfilEfetivo {
			p := py()
			p.Faixas[2].Nota = dec("2.5")
			return p
		}, []string{"conversao.faixas.2.nota"}},
		{"faixa com dois erros: um só por campo, e o percentual à parte", func() calculo.PerfilEfetivo {
			p := py()
			p.Faixas[4].PercentualDe = dec("0.75") // abaixo da faixa anterior
			p.Faixas[4].Nota = dec("5.5")          // fora da escala e com casas demais
			return p
		}, []string{"conversao.faixas.4.nota", "conversao.faixas.4.percentualDe"}},

		// Critérios e formas.
		{"denominador desconhecido", func() calculo.PerfilEfetivo { p := br(); p.Denominador = "todos"; return p }, []string{"criterioDenominador"}},
		{"média anual desconhecida", func() calculo.PerfilEfetivo { p := br(); p.MediaAnual = ""; return p }, []string{"criterioMediaAnual"}},
		{"média final ultimo_periodo (D-59)", func() calculo.PerfilEfetivo { p := br(); p.MediaFinal = "ultimo_periodo"; return p }, []string{"mediaFinal"}},
		{"base de aprovação desconhecida", func() calculo.PerfilEfetivo { p := br(); p.BaseAprovacao = "media"; return p }, []string{"aprovacao.base"}},

		// Aprovação e frequência.
		{"aprovação acima da escala", func() calculo.PerfilEfetivo { p := br(); p.NotaAprovacao = dec("10.5"); return p }, []string{"aprovacao.nota"}},
		{"aprovação abaixo da escala", func() calculo.PerfilEfetivo { p := py(); p.NotaAprovacao = dec("0"); return p }, []string{"aprovacao.nota"}},
		{"aprovação com mais casas que o perfil", func() calculo.PerfilEfetivo { p := br(); p.NotaAprovacao = dec("6.25"); return p }, []string{"aprovacao.nota"}},
		{"frequência negativa", func() calculo.PerfilEfetivo { p := br(); p.FrequenciaMinima = dec("-0.1"); return p }, []string{"frequencia.minima"}},
		{"frequência acima de 100", func() calculo.PerfilEfetivo { p := br(); p.FrequenciaMinima = dec("100.1"); return p }, []string{"frequencia.minima"}},
		{"frequência com duas casas", func() calculo.PerfilEfetivo { p := br(); p.FrequenciaMinima = dec("75.25"); return p }, []string{"frequencia.minima"}},

		// Expressão e conceitos.
		{"expressão desconhecida", func() calculo.PerfilEfetivo { p := br(); p.Expressao = "letra"; return p }, []string{"expressao.forma"}},
		{"conceito com um conceito só", func() calculo.PerfilEfetivo { p := ar(); p.Conceitos = p.Conceitos[:1]; return p }, []string{"expressao.conceitos"}},
		{"conceito sem conceitos", func() calculo.PerfilEfetivo { p := ar(); p.Conceitos = nil; return p }, []string{"expressao.conceitos"}},
		{"conceito com 11 conceitos", func() calculo.PerfilEfetivo {
			p := br()
			p.Expressao = calculo.ExpressaoConceito
			for i := 0; i < 11; i++ {
				p.Conceitos = append(p.Conceitos, calculo.Conceito{
					NotaDe: decimal.New(int64(i*9), -1), Rotulo: "R" + strings.Repeat("x", i),
				})
			}
			return p
		}, []string{"expressao.conceitos"}},
		{"conceitos fora de ordem", func() calculo.PerfilEfetivo { p := ar(); p.Conceitos[3].NotaDe = dec("6"); return p }, []string{"expressao.conceitos.3.notaDe"}},
		{"conceito acima da escala", func() calculo.PerfilEfetivo { p := ar(); p.Conceitos[4].NotaDe = dec("11"); return p }, []string{"expressao.conceitos.4.notaDe"}},
		{"conceito com mais casas que o perfil", func() calculo.PerfilEfetivo { p := ar(); p.Conceitos[2].NotaDe = dec("6.5"); return p }, []string{"expressao.conceitos.2.notaDe"}},
		{"rótulo vazio", func() calculo.PerfilEfetivo { p := ar(); p.Conceitos[1].Rotulo = "  "; return p }, []string{"expressao.conceitos.1.rotulo"}},
		{"rótulo com 41 caracteres", func() calculo.PerfilEfetivo { p := ar(); p.Conceitos[1].Rotulo = strings.Repeat("é", 41); return p }, []string{"expressao.conceitos.1.rotulo"}},
		{"rótulo repetido", func() calculo.PerfilEfetivo { p := ar(); p.Conceitos[3].Rotulo = "Alcanzado"; return p }, []string{"expressao.conceitos.3.rotulo"}},

		// Ajuste da nota final.
		{"modo de ajuste desconhecido", func() calculo.PerfilEfetivo { p := br(); p.Ajuste = "total"; return p }, []string{"ajusteNotaFinal.modo"}},
		{"limitado sem limite", func() calculo.PerfilEfetivo { p := br(); p.Ajuste = calculo.AjusteLimitado; return p }, []string{"ajusteNotaFinal.limite"}},
		{"limitado com limite zero", func() calculo.PerfilEfetivo {
			p := br()
			p.Ajuste = calculo.AjusteLimitado
			l := dec("0")
			p.LimiteAjuste = &l
			return p
		}, []string{"ajusteNotaFinal.limite"}},
		{"limitado acima da amplitude da escala", func() calculo.PerfilEfetivo {
			p := py()
			p.Ajuste = calculo.AjusteLimitado
			l := dec("5")
			p.LimiteAjuste = &l
			return p
		}, []string{"ajusteNotaFinal.limite"}},
		{"limitado com mais casas que o perfil", func() calculo.PerfilEfetivo {
			p := br()
			p.Ajuste = calculo.AjusteLimitado
			l := dec("0.25")
			p.LimiteAjuste = &l
			return p
		}, []string{"ajusteNotaFinal.limite"}},
		{"limite com o modo desligado", func() calculo.PerfilEfetivo {
			p := br()
			l := dec("1")
			p.LimiteAjuste = &l
			return p
		}, []string{"ajusteNotaFinal.limite"}},

		// Escala inválida: as conferências relativas à escala e às casas não se somam
		// ao erro da própria escala.
		{"escala e casas inválidas não geram erros derivados", func() calculo.PerfilEfetivo {
			p := ar()
			p.EscalaMinima, p.EscalaMaxima, p.Casas = dec("10"), dec("1"), 5
			p.Ajuste = calculo.AjusteLimitado
			l := dec("0.123")
			p.LimiteAjuste = &l
			return p
		}, []string{"escala.casasDecimais", "escala.maxima"}},
		{"vários campos de uma vez", func() calculo.PerfilEfetivo {
			p := br()
			p.Denominador = ""
			p.FrequenciaMinima = dec("150")
			p.NotaAprovacao = dec("11")
			return p
		}, []string{"aprovacao.nota", "criterioDenominador", "frequencia.minima"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			obtidos := camposDosErros(t, c.perfil().Validar())
			esperados := append([]string(nil), c.campos...)
			sort.Strings(esperados)
			if strings.Join(obtidos, ",") != strings.Join(esperados, ",") {
				t.Fatalf("campos com erro %v, esperados %v", obtidos, esperados)
			}
		})
	}
}

// ErroCampo se descreve com o campo e o motivo (útil em log e em mensagem de teste).
func TestErroCampoError(t *testing.T) {
	e := calculo.ErroCampo{Campo: "conversao.faixas.2.nota", Motivo: calculo.MotivoForaDaEscala}
	if got := e.Error(); got != "conversao.faixas.2.nota: fora_da_escala" {
		t.Fatalf("Error() = %q", got)
	}
}
