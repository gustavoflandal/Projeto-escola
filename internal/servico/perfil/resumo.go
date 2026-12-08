package perfil

import (
	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
)

// Resumo monta o bloco "perfil" das respostas do quadro, do boletim, da grade e do painel (contrato
// do M8, 10.7) a partir do perfil efetivo, da versão do perfil do ano e da quantidade de períodos.
// Só copia: nenhuma conta é feita aqui, e a tela nunca recalcula nada a partir dele.
func Resumo(p calculo.PerfilEfetivo, versao, quantidadePeriodos int) dominio.PerfilResumo {
	r := dominio.PerfilResumo{
		Versao: versao,
		Escala: dominio.EscalaResumo{
			Minima: dominio.Numero{Decimal: p.EscalaMinima}, Maxima: dominio.Numero{Decimal: p.EscalaMaxima}, CasasDecimais: p.Casas,
		},
		NotaAprovacao:      dominio.Numero{Decimal: p.NotaAprovacao},
		BaseAprovacao:      string(p.BaseAprovacao),
		FrequenciaMinima:   dominio.Numero{Decimal: p.FrequenciaMinima},
		Expressao:          string(p.Expressao),
		Conceitos:          make([]dominio.ConceitoResumo, len(p.Conceitos)),
		MediaFinal:         string(p.MediaFinal),
		AjusteNotaFinal:    string(p.Ajuste),
		QuantidadePeriodos: quantidadePeriodos,
	}
	for i, c := range p.Conceitos {
		r.Conceitos[i] = dominio.ConceitoResumo{NotaDe: dominio.Numero{Decimal: c.NotaDe}, Rotulo: c.Rotulo}
	}
	return r
}
