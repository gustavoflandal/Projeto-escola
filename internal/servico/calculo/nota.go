package calculo

import (
	"math/big"

	"github.com/shopspring/decimal"
)

// Percentual é a etapa 1 do cálculo: o percentual de êxito do aluno no período, com as
// contagens da RN-02 (contrato do M8, 4.2).
type Percentual struct {
	// Valor é a fração exata atingidos ÷ denominador, de 0 a 1, sem truncamento
	// (D-63). nil quando avaliados == 0, nos dois critérios (CT-04, D-15).
	Valor                             *big.Rat
	Atingidos, Avaliados, Cadastrados int
}

// Nota é a etapa 2 do cálculo: a nota na escala do perfil (contrato do M8, 4.3).
// NotaNaEscala sempre preenche Exata. Uma Nota montada à mão sem Exata entra na média
// pela Exibida (CalcMediaFinal), em vez de derrubar o cálculo.
type Nota struct {
	Exata   *big.Rat        // fração exata, antes do arredondamento (D-63)
	Exibida decimal.Decimal // ArredondarRacional(Exata, p.Casas)
}

// PercentualObjetivos calcula o percentual de êxito por objetivos (RN-02 revisada pela
// ADR-0009):
//   - só objetivos ativos contam (desativar retira do numerador e do denominador, CT-06);
//   - atingidos = A; avaliados = A + NA; cadastrados = ativos (NAV pesa só aqui);
//   - denominador pelo critério: avaliados com CriterioAvaliados, cadastrados com
//     CriterioCadastrados (o padrão, igual à planilha);
//   - avaliados == 0 → Valor nil.
func PercentualObjetivos(objetivos []EstadoObjetivo, c CriterioDenominador) Percentual {
	var r Percentual
	for _, o := range objetivos {
		if !o.Ativo {
			continue
		}
		r.Cadastrados++
		switch o.Estado {
		case "A":
			r.Atingidos++
			r.Avaliados++
		case "NA":
			r.Avaliados++
		}
	}
	return percentualDasContagens(r.Atingidos, r.Avaliados, r.Cadastrados, c)
}

// percentualDasContagens refaz o percentual de êxito a partir das contagens e do
// critério de denominador: ao vivo (PercentualObjetivos) e no período fechado, com as
// contagens e o critério gravados em nota_fechada (CalcLinhaAnual, D-63).
func percentualDasContagens(atingidos, avaliados, cadastrados int, c CriterioDenominador) Percentual {
	r := Percentual{Atingidos: atingidos, Avaliados: avaliados, Cadastrados: cadastrados}
	if avaliados == 0 {
		return r
	}
	denominador := cadastrados
	if c == CriterioAvaliados {
		denominador = avaliados
	}
	// avaliados > 0 e avaliados ≤ cadastrados garantem denominador > 0.
	r.Valor = big.NewRat(int64(atingidos), int64(denominador))
	return r
}

// NotaNaEscala converte um percentual de êxito (fração exata de 0 a 1, não nula) em
// nota na escala do perfil:
//   - proporcional: Exata = mínima + percentual × (máxima − mínima), em fração exata.
//     No modelo Brasil (0–10) é atingidos × 10 ÷ denominador, a mesma fração do M7;
//   - tabela: Exata é a nota da faixa cujo PercentualDe é o maior que não passa do
//     percentual. O limite inferior é inclusivo e o superior, exclusivo; a última faixa
//     inclui 100%; a primeira começa em 0% (Validar garante), então todo percentual cai
//     numa faixa. A comparação é exata, entre frações.
//
// Exibida é Exata arredondada nas casas do perfil, meia unidade para cima.
func NotaNaEscala(percentual *big.Rat, p PerfilEfetivo) Nota {
	var exata *big.Rat
	if p.Conversao == ConversaoTabela {
		exata = notaDaFaixa(percentual, p.Faixas).Rat()
	} else {
		minima := p.EscalaMinima.Rat()
		exata = new(big.Rat).Sub(p.EscalaMaxima.Rat(), minima)
		exata.Mul(exata, percentual)
		exata.Add(exata, minima)
	}
	return Nota{Exata: exata, Exibida: ArredondarRacional(exata, p.Casas)}
}

// indiceDaFaixa devolve a posição da faixa que contém o percentual (faixas ordenadas, a
// primeira em 0%).
func indiceDaFaixa(percentual *big.Rat, faixas []FaixaConversao) int {
	idx := 0
	for k, f := range faixas[1:] {
		if f.PercentualDe.Rat().Cmp(percentual) > 0 {
			break
		}
		idx = k + 1
	}
	return idx
}

// notaDaFaixa devolve a nota da faixa que contém o percentual.
func notaDaFaixa(percentual *big.Rat, faixas []FaixaConversao) decimal.Decimal {
	return faixas[indiceDaFaixa(percentual, faixas)].Nota
}

// FaixaUsada devolve a posição, na tabela do perfil, da faixa que converteu o percentual em
// nota (memória de cálculo do boletim). ok é falso na conversão proporcional, sem tabela, ou
// sem percentual. É a mesma escolha de NotaNaEscala.
func FaixaUsada(percentual *big.Rat, p PerfilEfetivo) (int, bool) {
	if percentual == nil || p.Conversao != ConversaoTabela || len(p.Faixas) == 0 {
		return 0, false
	}
	return indiceDaFaixa(percentual, p.Faixas), true
}

// NotaDoPeriodo junta as duas etapas para a modalidade por objetivos: o percentual de
// êxito pelo critério de denominador do perfil e a nota na escala do perfil. A nota é
// nil quando nenhum objetivo foi avaliado, em qualquer escala e conversão (D-15): o
// boletim exibe "—", nunca zero.
func NotaDoPeriodo(objetivos []EstadoObjetivo, p PerfilEfetivo) (Percentual, *Nota) {
	pct := PercentualObjetivos(objetivos, p.Denominador)
	if pct.Valor == nil {
		return pct, nil
	}
	nota := NotaNaEscala(pct.Valor, p)
	return pct, &nota
}

// CasasNotaRegistrada é a precisão da nota exata que o fechamento grava em
// nota_fechada.nota_exata (numeric(10,4)): só registro, nunca entra na média (D-63). É o que
// o quadro e o boletim exibem num período fechado com a média pela nota exata, para que a tela
// não mude com a migração para o perfil.
const CasasNotaRegistrada int32 = 4

// NotaExataRegistrada devolve a fração exata da nota arredondada em CasasNotaRegistrada casas,
// meia unidade para cima. Sem Exata (Nota montada à mão), devolve a exibida.
func NotaExataRegistrada(n Nota) decimal.Decimal {
	if n.Exata == nil {
		return n.Exibida
	}
	return ArredondarRacional(n.Exata, CasasNotaRegistrada)
}

// Arredondar arredonda x a casas decimais, com meia unidade para cima (RN-04, regra 4).
// Decimal exato, nunca float64. Round arredonda a meia unidade para longe do zero, o
// mesmo que para cima numa nota, que nunca é negativa. Casos: 7,3684 → 7,4 (1 casa);
// 3,5 → 4 (0 casas); 7,345 → 7,35 (2 casas).
func Arredondar(x decimal.Decimal, casas int32) decimal.Decimal {
	return x.Round(casas)
}

// ArredondarRacional arredonda uma fração não negativa a casas decimais, com meia
// unidade para cima, sem passar por decimal truncado (D-63):
// piso(x × 10^casas + ½) ÷ 10^casas.
func ArredondarRacional(x *big.Rat, casas int32) decimal.Decimal {
	potencia := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(casas)), nil)
	v := new(big.Rat).Mul(x, new(big.Rat).SetInt(potencia))
	v.Add(v, big.NewRat(1, 2))
	piso := new(big.Int).Quo(v.Num(), v.Denom()) // v ≥ 0: Quo trunca = piso
	return decimal.NewFromBigInt(piso, -casas)
}
