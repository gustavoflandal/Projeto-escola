package calculo

import (
	"math/big"

	"github.com/shopspring/decimal"
)

// EntradaPeriodo é um período na média final (contrato do M8, 4.4).
type EntradaPeriodo struct {
	// Nota é a nota do período; nil quando o período não tem nota (nenhum objetivo
	// avaliado, D-15): ele sai do numerador e do divisor.
	Nota *Nota
	// Peso é o peso do período na média ponderada (ignorado na simples).
	Peso decimal.Decimal
	// CriterioMedia diz qual valor do período entra na conta (ADR-0009, item 5): o do
	// instantâneo do fechamento, se o período está fechado, e o do perfil atual, se
	// está aberto. Quem escolhe é o chamador (CalcLinhaAnual ou o serviço).
	CriterioMedia CriterioMedia
}

// MediaFinal é a média final dos períodos (contrato do M8, 4.4; D-63).
// CalcMediaFinal sempre preenche Exata; uma MediaFinal montada à mão sem Exata vale,
// na base exata da aprovação, pela Exibida (ComporNotaFinal).
type MediaFinal struct {
	Exata   *big.Rat        // fração exata da média, sem arredondamento intermediário
	Exibida decimal.Decimal // ArredondarRacional(Exata, p.Casas)
}

// CalcMediaFinal calcula a média final dos períodos com nota (RN-06, ADR-0017 item 4):
//   - o valor de cada período é Nota.Exata com o critério nota_exata (e qualquer valor
//     fora dos dois, pelo padrão, como no M7) e Nota.Exibida com
//     nota_arredondada, conforme o critério do próprio período;
//   - simples: soma ÷ quantidade de períodos com nota (CT-10);
//   - ponderada: Σ(valor × peso) ÷ Σ(peso dos períodos com nota). O período sem nota
//     sai do numerador e do divisor;
//   - a soma, os pesos e a divisão são frações exatas (D-63); a exibida é arredondada
//     nas casas do perfil, meia unidade para cima, só no fim;
//   - uma Nota sem Exata (montada fora de NotaNaEscala) entra pela Exibida, também com
//     nota_exata: é o único valor que ela tem, e o pacote não entra em pânico.
//
// Devolve nil quando nenhum período tem nota, e também na ponderada com a soma dos
// pesos zero (o perfil válido não tem peso zero, e o pacote nunca divide por zero).
// A quantidade de períodos é a do slice: não há vetor fixo.
func CalcMediaFinal(periodos []EntradaPeriodo, p PerfilEfetivo) *MediaFinal {
	ponderada := p.MediaFinal == MediaFinalPonderada
	soma, divisor := new(big.Rat), new(big.Rat)
	for _, e := range periodos {
		if e.Nota == nil {
			continue
		}
		valor := e.Nota.Exata
		if e.CriterioMedia == CriterioMediaArredondada || valor == nil {
			valor = e.Nota.Exibida.Rat()
		}
		peso := big.NewRat(1, 1)
		if ponderada {
			peso = e.Peso.Rat()
		}
		soma.Add(soma, new(big.Rat).Mul(valor, peso))
		divisor.Add(divisor, peso)
	}
	if divisor.Sign() == 0 {
		return nil
	}
	exata := soma.Quo(soma, divisor)
	return &MediaFinal{Exata: exata, Exibida: ArredondarRacional(exata, p.Casas)}
}
