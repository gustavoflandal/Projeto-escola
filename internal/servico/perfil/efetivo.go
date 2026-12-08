// Package perfil reúne as regras puras do perfil de avaliação (ADR-0017; contrato do
// M8, seções 5 e 6): o perfil efetivo de uma série, o instantâneo do fechamento, as
// mudanças estruturais e o modelo Brasil. Não acessa banco.
package perfil

import (
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
)

// Efetivo resolve o perfil que vale para uma turma (contrato do M8, 5.1). Sem série,
// vale o perfil do ano. Com série, o ajuste que cobre o nível e o ano (no máximo um,
// porque as faixas não se sobrepõem) sobrepõe o perfil do ano: item não nulo substitui,
// item nulo herda, e a lista de conceitos do ajuste substitui a do ano inteira. Nenhum
// ajuste cobrindo a série: vale o perfil do ano.
//
// O modo do ajuste da nota final e o seu limite andam juntos: o ajuste que traz o modo
// traz também o limite (nulo fora de "limitado"), para que um "livre" não herde o
// limite do ano.
//
// O resultado não compartilha listas com o perfil de origem.
func Efetivo(p dominio.PerfilAvaliacao, serie *dominio.Serie) calculo.PerfilEfetivo {
	e := calculo.PerfilEfetivo{
		EscalaMinima:          p.EscalaMinima,
		EscalaMaxima:          p.EscalaMaxima,
		Casas:                 p.Casas,
		Conversao:             calculo.FormaConversao(p.Conversao),
		Faixas:                faixasParaCalculo(p.Faixas),
		Denominador:           calculo.CriterioDenominador(p.Denominador),
		MediaAnual:            calculo.CriterioMedia(p.MediaAnual),
		MediaFinal:            calculo.FormaMediaFinal(p.MediaFinal),
		NotaAprovacao:         p.NotaAprovacao,
		BaseAprovacao:         calculo.BaseAprovacao(p.BaseAprovacao),
		PermiteReprovacao:     p.PermiteReprovacao,
		FrequenciaMinima:      p.FrequenciaMinima,
		FaltaJustificadaConta: p.FaltaJustificadaConta,
		Expressao:             calculo.Expressao(p.Expressao),
		Conceitos:             conceitosParaCalculo(p.Conceitos),
		Ajuste:                calculo.ModoAjuste(p.Ajuste),
		LimiteAjuste:          copiarLimite(p.LimiteAjuste),
	}
	aplicarRecuperacao(&e, p.Recuperacao)
	aplicarExame(&e, p.Exame)
	if serie == nil {
		return e
	}
	for _, aj := range p.AjustesSerie {
		if !aj.Cobre(*serie) {
			continue
		}
		if aj.NotaAprovacao != nil {
			e.NotaAprovacao = *aj.NotaAprovacao
		}
		if aj.BaseAprovacao != nil {
			e.BaseAprovacao = calculo.BaseAprovacao(*aj.BaseAprovacao)
		}
		if aj.PermiteReprovacao != nil {
			e.PermiteReprovacao = *aj.PermiteReprovacao
		}
		if aj.Expressao != nil {
			e.Expressao = calculo.Expressao(*aj.Expressao)
		}
		if aj.Conceitos != nil {
			e.Conceitos = conceitosParaCalculo(aj.Conceitos)
		}
		if aj.Ajuste != nil {
			e.Ajuste = calculo.ModoAjuste(*aj.Ajuste)
			e.LimiteAjuste = copiarLimite(aj.LimiteAjuste)
		}
		// M9b: os blocos da recuperação e do exame sobrepõem INTEIROS (contrato do M9, 4.2):
		// um teto nulo num bloco presente é "sem teto", e não "herda o teto do ano".
		if aj.Recuperacao != nil {
			aplicarRecuperacao(&e, *aj.Recuperacao)
		}
		if aj.Exame != nil {
			aplicarExame(&e, *aj.Exame)
		}
		break // as faixas não se sobrepõem: só um ajuste vale
	}
	return e
}

// faixasParaCalculo converte os pontos percentuais do perfil (0 a 100) na fração do
// cálculo (0 a 1). O deslocamento da vírgula é exato.
func faixasParaCalculo(faixas []dominio.FaixaConversao) []calculo.FaixaConversao {
	if len(faixas) == 0 {
		return nil
	}
	out := make([]calculo.FaixaConversao, len(faixas))
	for i, f := range faixas {
		out[i] = calculo.FaixaConversao{PercentualDe: f.PercentualDe.Shift(-2), Nota: f.Nota}
	}
	return out
}

func conceitosParaCalculo(conceitos []dominio.ConceitoNota) []calculo.Conceito {
	if len(conceitos) == 0 {
		return nil
	}
	out := make([]calculo.Conceito, len(conceitos))
	for i, c := range conceitos {
		out[i] = calculo.Conceito{NotaDe: c.NotaDe, Rotulo: c.Rotulo}
	}
	return out
}

func copiarLimite(l *decimal.Decimal) *decimal.Decimal {
	if l == nil {
		return nil
	}
	c := *l
	return &c
}

// aplicarRecuperacao escreve no perfil efetivo o bloco da recuperação, inteiro. O teto é cópia:
// o efetivo não compartilha ponteiro com o perfil de origem.
func aplicarRecuperacao(e *calculo.PerfilEfetivo, r dominio.RecuperacaoPeriodo) {
	e.Recuperacao = calculo.FormaRecuperacao(r.Forma)
	e.TetoRecuperacao = copiarLimite(r.Teto)
	e.PesoPeriodoRecuperacao = r.PesoPeriodo
	e.PesoRecuperacao = r.PesoRecuperacao
	e.ElegibilidadeRecuperacao = calculo.ElegibilidadeRecuperacao(r.Elegibilidade)
}

// aplicarExame escreve no perfil efetivo o bloco do exame final, inteiro. A nota própria é cópia.
func aplicarExame(e *calculo.PerfilEfetivo, x dominio.ExameFinal) {
	e.ExameOportunidades = x.Oportunidades
	e.ExameNotaFinal = calculo.FormaNotaExame(x.NotaFinal)
	e.ExameNotaAprovacao = copiarLimite(x.NotaAprovacao)
	e.ExamePesoMedia = x.PesoMedia
	e.ExamePesoExame = x.PesoExame
}
