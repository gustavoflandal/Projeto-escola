package perfil

import (
	"slices"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
)

// ModalidadeEfetiva resolve a modalidade de um período de uma disciplina da turma e os pesos da
// mista (contrato do M9, 3.1). Num lugar só: nenhum outro código decide a modalidade.
//
// Com linha em modalidade_periodo, vale a linha (e os pesos dela, na mista). Sem linha, vale a
// modalidade padrão do perfil do ano e, se ela é a mista, os pesos padrão do perfil. Um perfil sem
// padrão (valor vazio, de antes do M9) vale "objetivos".
//
// Só vale para o período aberto: no período fechado, a composição vem de nota_fechada, e esta função
// nunca é chamada (contrato do M9, 3.8).
func ModalidadeEfetiva(linha *dominio.ModalidadePeriodo, p dominio.PerfilAvaliacao) calculo.Composicao {
	if linha != nil {
		c := calculo.Composicao{Modalidade: calculo.Modalidade(linha.Modalidade)}
		if linha.Modalidade == dominio.ModalidadeMista && linha.Pesos != nil {
			c.PesoObjetivos, c.PesoNotas = linha.Pesos.Objetivos, linha.Pesos.Notas
		}
		return c
	}
	padrao := p.ModalidadePadrao
	if padrao == "" {
		padrao = dominio.ModalidadeObjetivos
	}
	c := calculo.Composicao{Modalidade: calculo.Modalidade(padrao)}
	if padrao == dominio.ModalidadeMista {
		c.PesoObjetivos, c.PesoNotas = p.MistaPesoObjetivos, p.MistaPesoNotas
	}
	return c
}

// ModalidadesRetiradas devolve as modalidades permitidas no perfil de antes que não estão mais no
// de depois, na ordem de antes (contrato do M9, 3.1: retirar uma em uso é recusado).
func ModalidadesRetiradas(antes, depois dominio.PerfilAvaliacao) []dominio.ModalidadeAvaliacao {
	var out []dominio.ModalidadeAvaliacao
	for _, m := range antes.Modalidades {
		if !slices.Contains(depois.Modalidades, m) {
			out = append(out, m)
		}
	}
	return out
}
