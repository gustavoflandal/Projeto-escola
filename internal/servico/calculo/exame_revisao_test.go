package calculo_test

import (
	"math/big"
	"testing"

	"alcance/internal/servico/calculo"
)

// Revisão da T17 (C1): a primeira oportunidade que aprova decide, qualquer que seja a ordem em que
// os exames chegam (o repositório não os ordena por oportunidade). Média 5,2, duas oportunidades,
// op1 6,5 e op2 9,0 recebidas ao contrário: aprova na 1ª com 6,5, e a 2ª fica ignorada.
func TestExameOrdemDeEntradaNaoDecide(t *testing.T) {
	p := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameNotaDoExame, 2, "")
	n := calculo.AplicarExame(m9bNotaFinal(mediaDecimal("5.2", 1), p),
		[]calculo.Exame{m9bEx10(2, "9.0"), m9bEx10(1, "6.5")}, 0, p)
	if n.Exame == nil {
		t.Fatal("o exame deveria estar na nota final")
	}
	if n.Exame.AprovadoEm != 1 {
		t.Errorf("AprovadoEm = %d, esperado 1", n.Exame.AprovadoEm)
	}
	if n.Final == nil || n.Final.String() != "6.5" {
		t.Errorf("Final = %v, esperada 6,5", n.Final)
	}
	if len(n.Exame.Oportunidades) != 2 || n.Exame.Oportunidades[0].Oportunidade != 1 || !n.Exame.Oportunidades[1].Ignorada {
		t.Errorf("as oportunidades saem em ordem, com a 2ª ignorada: %+v", n.Exame.Oportunidades)
	}
}

// Revisão da T17 (C2): na media_com_exame com o critério nota_arredondada e a base exata (D-42),
// o "nunca abaixo da média" compara a fração exata da conta. Média exata 259/50 (5,18, exibida
// 5,2), nota própria 5,0, exame 5,1: a conta (5,2 + 5,1) ÷ 2 = 103/20 (5,15, exibida 5,2) aprova,
// mas fica abaixo da média exata; a Final é 5,2 e a Comparada continua a da média (259/50).
func TestExameMediaComExameComparaAFracaoExata(t *testing.T) {
	p := m9bPerfilExame(perfilBrasilDeTeste(), calculo.ExameMediaComExame, 1, "5.0")
	p.MediaAnual = calculo.CriterioMediaArredondada
	p.BaseAprovacao = calculo.BaseAprovacaoExata
	n := calculo.AplicarExame(m9bNotaFinal(mediaDe(big.NewRat(259, 50), 1), p),
		[]calculo.Exame{m9bEx10(1, "5.1")}, 0, p)
	if n.Exame == nil || n.Exame.AprovadoEm != 1 {
		t.Fatalf("aprova na 1ª oportunidade: %+v", n.Exame)
	}
	if n.Final == nil || n.Final.String() != "5.2" {
		t.Errorf("Final = %v, esperada 5,2", n.Final)
	}
	if c := n.Exame.Oportunidades[0].ComExame; c == nil || c.Exata.Cmp(big.NewRat(103, 20)) != 0 {
		t.Errorf("ComExame.Exata = %v, esperada 103/20", c)
	}
	if n.Comparada == nil || n.Comparada.Cmp(big.NewRat(259, 50)) != 0 {
		t.Errorf("Comparada = %v, esperada 259/50 (a da média)", n.Comparada)
	}
}
