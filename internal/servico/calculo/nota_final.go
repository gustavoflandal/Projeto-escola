package calculo

import (
	"errors"
	"math/big"

	"github.com/shopspring/decimal"
)

// NotaFinal é a nota final do ano numa disciplina: a média calculada e, quando o perfil
// permite, o ajuste do professor (D-43; contrato do M8, 4.5). A calculada nunca é
// apagada: o ajuste só muda Final e Comparada.
type NotaFinal struct {
	// Calculada é a média final dos períodos; nil quando nenhum período tem nota.
	Calculada *MediaFinal
	// Ajuste é a nota do professor quando ela vale (passa em ValidarAjuste com a
	// calculada atual); nil sem ajuste ou com o ajuste fora da regra.
	Ajuste *decimal.Decimal
	// Final é a nota exibida no boletim: o ajuste, se vale; senão Calculada.Exibida.
	// nil quando não há calculada.
	Final *decimal.Decimal
	// Comparada é o valor comparado com a nota de aprovação (D-42), como fração exata
	// 🔧: com a base exibida, Final; com a base exata, Calculada.Exata; com ajuste
	// válido, o próprio ajuste, nas duas bases. É uma fração, e não um decimal, para
	// que a comparação com a base exata seja exata: um decimal truncaria a dízima da
	// média (6,999…9 com mais de 16 noves viraria 7). Para exibir, use Final. nil
	// quando Final é nil.
	Comparada *big.Rat
	// AjusteForaDaRegra diz que há ajuste gravado que não cabe na regra atual (D-61):
	// a nota calculada mudou, o limite diminuiu, o perfil desligou o ajuste ou a
	// calculada ficou nula. O ajuste não vale, e o último período não fecha.
	AjusteForaDaRegra bool
	// Exame (M9b) é o resultado do exame final (AplicarExame): nil se e só se o perfil não
	// tem exame e nenhum exame foi lançado, o que mantém a NotaFinal do M8 (contrato do M9,
	// 5.4, regra (a)).
	Exame *ResultadoExame
}

// AprovadaNoExame diz se alguma oportunidade do exame aprovou: Exame != nil &&
// Exame.AprovadoEm > 0 (contrato do M9, 5.4).
func (n NotaFinal) AprovadaNoExame() bool {
	return n.Exame != nil && n.Exame.AprovadoEm > 0
}

// Erros de ValidarAjuste (contrato do M8, 4.5). O texto é para o log; a mensagem ao
// usuário vem do dicionário, pelo código do erro da API.
var (
	// ErrAjusteDesligado: o perfil efetivo não permite ajuste (AJUSTE_DESLIGADO).
	ErrAjusteDesligado = errors.New("calculo: ajuste da nota final desligado no perfil")
	// ErrSemNotaCalculada: a nota calculada é nula, "—" (SEM_NOTA_CALCULADA, D-62).
	ErrSemNotaCalculada = errors.New("calculo: ajuste sem nota calculada")
	// ErrAjusteForaDaEscala: a nota proposta está fora de [mínima, máxima].
	ErrAjusteForaDaEscala = errors.New("calculo: ajuste fora da escala")
	// ErrAjusteForaDoLimite: a nota proposta está fora do intervalo do ajuste
	// (AJUSTE_FORA_DO_LIMITE).
	ErrAjusteForaDoLimite = errors.New("calculo: ajuste fora do limite")
	// ErrAjusteCasas: a nota proposta tem mais casas que o perfil (DADOS_INVALIDOS).
	ErrAjusteCasas = errors.New("calculo: ajuste com mais casas que o perfil")
)

// ajustePermitido diz se o perfil permite o ajuste: modo livre, ou limitado com o
// limite definido. Qualquer outro modo vale como desligado, inclusive o limitado sem
// limite, que o Validar recusa.
func ajustePermitido(p PerfilEfetivo) bool {
	return p.Ajuste == AjusteLivre || (p.Ajuste == AjusteLimitado && p.LimiteAjuste != nil)
}

// IntervaloDoAjuste devolve o intervalo fechado em que o professor pode ajustar a nota
// final (D-43):
//   - livre: a escala inteira;
//   - limitado: [calculada exibida − limite, calculada exibida + limite], cortado na
//     escala. O limite se mede sobre a nota exibida, que é a que o professor vê 🔧;
//   - desligado, ou calculada nula: ok = false (D-62).
func IntervaloDoAjuste(calculada *MediaFinal, p PerfilEfetivo) (min, max decimal.Decimal, ok bool) {
	if calculada == nil || !ajustePermitido(p) {
		return decimal.Zero, decimal.Zero, false
	}
	min, max = p.EscalaMinima, p.EscalaMaxima
	if p.Ajuste == AjusteLimitado {
		min = decimal.Max(min, calculada.Exibida.Sub(*p.LimiteAjuste))
		max = decimal.Min(max, calculada.Exibida.Add(*p.LimiteAjuste))
	}
	return min, max, true
}

// ValidarAjuste confere uma nota final proposta pelo professor, nesta ordem:
// ErrAjusteDesligado, ErrSemNotaCalculada, ErrAjusteCasas, ErrAjusteForaDaEscala e
// ErrAjusteForaDoLimite. As casas vêm antes do limite: 7,05 com uma casa é um erro de
// formato, e não de intervalo. nil quando o ajuste vale.
func ValidarAjuste(calculada *MediaFinal, proposta decimal.Decimal, p PerfilEfetivo) error {
	if !ajustePermitido(p) {
		return ErrAjusteDesligado
	}
	if calculada == nil {
		return ErrSemNotaCalculada
	}
	if temMaisCasas(proposta, p.Casas) {
		return ErrAjusteCasas
	}
	if proposta.LessThan(p.EscalaMinima) || proposta.GreaterThan(p.EscalaMaxima) {
		return ErrAjusteForaDaEscala
	}
	min, max, _ := IntervaloDoAjuste(calculada, p)
	if proposta.LessThan(min) || proposta.GreaterThan(max) {
		return ErrAjusteForaDoLimite
	}
	return nil
}

// ComporNotaFinal junta a média calculada e o ajuste gravado (nil = sem ajuste). O
// ajuste só vale se passa em ValidarAjuste com a calculada atual e o perfil dado; senão
// a final é a calculada e AjusteForaDaRegra = true (D-61). Ajuste, Final e Comparada
// são cópias: alterá-los não altera a média nem o ajuste recebidos. Calculada é o
// mesmo ponteiro recebido. Com a base exata e a calculada sem Exata (montada à mão), a
// comparada é a exibida.
func ComporNotaFinal(calculada *MediaFinal, ajuste *decimal.Decimal, p PerfilEfetivo) NotaFinal {
	n := NotaFinal{Calculada: calculada}
	if ajuste != nil {
		if ValidarAjuste(calculada, *ajuste, p) == nil {
			a := *ajuste
			n.Ajuste, n.Final, n.Comparada = &a, &a, a.Rat()
			return n
		}
		n.AjusteForaDaRegra = true
	}
	if calculada == nil {
		return n
	}
	final := calculada.Exibida
	n.Final = &final
	if p.BaseAprovacao == BaseAprovacaoExata && calculada.Exata != nil {
		n.Comparada = new(big.Rat).Set(calculada.Exata)
	} else {
		n.Comparada = final.Rat()
	}
	return n
}
