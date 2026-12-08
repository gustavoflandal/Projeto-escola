package calculo

import (
	"math/big"

	"github.com/shopspring/decimal"
)

// Modalidade é a forma de avaliar um período (ADR-0020). O valor vazio vale "objetivos",
// o que mantém compatível tudo o que existia até o M8.
type Modalidade string

const (
	ModalidadeObjetivos Modalidade = "objetivos"
	ModalidadeNotas     Modalidade = "notas"
	ModalidadeMista     Modalidade = "mista"
)

// Composicao é a modalidade efetiva de um período e os pesos da mista.
type Composicao struct {
	Modalidade Modalidade
	// PesoObjetivos e PesoNotas só valem na mista; o banco garante que somam 1.
	PesoObjetivos, PesoNotas decimal.Decimal
}

// PercentualPeriodo é o percentual composto do período (etapa 1, qualquer modalidade).
type PercentualPeriodo struct {
	Composicao Composicao
	Objetivos  Percentual      // o de hoje, com as contagens
	Notas      PercentualNotas // o das notas, com as contagens
	// Valor é o percentual do período; nil = "—".
	Valor *big.Rat
	// Reduzida: mista com uma parcela nula; a outra responde sozinha (RN-12).
	Reduzida bool
	// Recuperacao (M9b): nil com a forma nenhuma ou paralela, e na modalidade objetivos;
	// senão, a etapa da recuperação (contrato do M9, 5.3). Valor passa a ser o percentual
	// que produziu a nota: o combinado, se a recuperação foi aplicada; senão, o original
	// (inclusive quando a conta passou do teto e não foi aplicada). A faixa usada é omitida
	// só com Aplicada && LimitadaAoTeto (3.9, item 4).
	Recuperacao *ResultadoRecuperacao
}

// ComporPercentual junta as parcelas pela composição:
//   - objetivos (e o valor vazio): o percentual dos objetivos;
//   - notas: o percentual das notas;
//   - mista: (obj × w_obj + notas × w_notas) ÷ (w_obj + w_notas), ou a parcela não nula sozinha
//     (Reduzida), ou nil com as duas nulas.
//
// A divisão pela soma dos pesos faz um dado incoerente nunca passar de 1; com pesos que somam
// 1, não muda o número. Provisório da D-89: combina percentuais, e a etapa 2 (a tabela, se
// houver) vem depois, uma vez só. Se a resposta for combinar as notas, a troca fica aqui e em
// NotaDoPeriodoComposta.
func ComporPercentual(c Composicao, obj Percentual, notas PercentualNotas) PercentualPeriodo {
	r := PercentualPeriodo{Composicao: c, Objetivos: obj, Notas: notas}
	switch c.Modalidade {
	case ModalidadeNotas:
		r.Valor = notas.Valor
	case ModalidadeMista:
		r.Valor, r.Reduzida = comporMista(c, obj.Valor, notas.Valor)
	default: // objetivos e o valor vazio
		r.Valor = obj.Valor
	}
	return r
}

// comporMista é a RN-12 sobre os percentuais; reduzida diz que só uma parcela existia.
func comporMista(c Composicao, obj, notas *big.Rat) (valor *big.Rat, reduzida bool) {
	switch {
	case obj == nil && notas == nil:
		return nil, false
	case obj == nil:
		return notas, true
	case notas == nil:
		return obj, true
	}
	pesos := new(big.Rat).Add(c.PesoObjetivos.Rat(), c.PesoNotas.Rat())
	if pesos.Sign() == 0 {
		return nil, false
	}
	soma := new(big.Rat).Mul(obj, c.PesoObjetivos.Rat())
	soma.Add(soma, new(big.Rat).Mul(notas, c.PesoNotas.Rat()))
	return soma.Quo(soma, pesos), false
}

// NotaDoPeriodoComposta é a etapa 1 mais a etapa 2 para qualquer modalidade. A nota é nil
// quando nada foi avaliado, em qualquer escala e conversão: o boletim exibe "—", nunca zero.
// Com Composicao objetivos, é exatamente NotaDoPeriodo (CT-M9-17) e ignora os instrumentos,
// inclusive os de recuperação (D-94 A).
//
// A recuperação (M9b; contrato do M9, 5.3) se decide em duas passadas, nas modalidades notas e
// mista: 1) compõe o período SEM a recuperação, o que dá P_orig e N_orig do período inteiro (na
// mista também, D-83 A); 2) na paralela, com o aluno elegível (D-95), refaz a parcela das notas
// com os instrumentos de recuperação e compõe de novo; na substitutiva e na media, aplica
// AplicarRecuperacao sobre o P_orig composto.
func NotaDoPeriodoComposta(c Composicao, objetivos []EstadoObjetivo, is []Instrumento, p PerfilEfetivo) (PercentualPeriodo, *Nota) {
	obj := PercentualObjetivos(objetivos, p.Denominador)
	pp := ComporPercentual(c, obj, percentualInstrumentos(is, false))
	if c.Modalidade != ModalidadeNotas && c.Modalidade != ModalidadeMista {
		return pp, NotaDaParcela(pp.Valor, p)
	}
	switch {
	case formaDaRecuperacao(p) == RecuperacaoParalela:
		if ElegivelARecuperacao(NotaDaParcela(pp.Valor, p), p) {
			pp = ComporPercentual(c, obj, percentualInstrumentos(is, true))
		}
	case temEtapaPropria(p):
		return comRecuperacao(pp, MelhorRecuperacao(is), p)
	}
	return pp, NotaDaParcela(pp.Valor, p)
}

// comRecuperacao aplica a etapa da recuperação (substitutiva e media) ao período composto sem
// ela e devolve o período e a nota. Valor passa a ser o percentual que produziu a nota: o
// combinado, se a recuperação foi aplicada; senão, o original (contrato do M9, 3.9, item 4).
// O período fechado usa a mesma função, com a fração de P_rec congelada.
func comRecuperacao(pp PercentualPeriodo, melhor *big.Rat, p PerfilEfetivo) (PercentualPeriodo, *Nota) {
	r, nota := AplicarRecuperacao(pp.Valor, melhor, p)
	pp.Recuperacao = &r
	if r.Aplicada {
		pp.Valor = r.Combinado
	}
	return pp, nota
}

// FaixaDoPeriodo devolve a posição, na tabela do perfil, da faixa que converteu o percentual do
// período em nota (memória de cálculo). É FaixaUsada de Valor, com uma exceção: com a recuperação
// aplicada e limitada ao teto, Valor é o percentual combinado e a faixa dele não é a da nota,
// então a faixa não é informada (ok falso; contrato do M9, 3.9, item 4). É o único lugar dessa
// regra: o boletim e a grade usam esta função.
func FaixaDoPeriodo(pp PercentualPeriodo, p PerfilEfetivo) (int, bool) {
	if r := pp.Recuperacao; r != nil && r.Aplicada && r.LimitadaAoTeto {
		return 0, false
	}
	return FaixaUsada(pp.Valor, p)
}

// NotaDaParcela converte um percentual (de uma parcela ou do período) na escala do perfil,
// pela etapa 2 (NotaNaEscala). nil com o percentual nulo. A tela da mista a usa para mostrar
// "objetivos 7,0 · notas 6,2".
func NotaDaParcela(percentual *big.Rat, p PerfilEfetivo) *Nota {
	if percentual == nil {
		return nil
	}
	n := NotaNaEscala(percentual, p)
	return &n
}
