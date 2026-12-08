package calculo

import (
	"errors"
	"math/big"

	"github.com/shopspring/decimal"
)

// Avaliação por notas (M9a; contrato do M9, seções 3 e 5; ADR-0020). A nota continua saindo
// de NotaNaEscala: este arquivo só produz o percentual de êxito por instrumentos (RN-11).

// Casas fixas de exibição e de lançamento. Não são nota na escala do perfil (essa usa as
// casas do perfil); ficam nomeadas para a busca de "nunca fixo" da skill perfil-regional.
const (
	CasasNotaLancada       = 2 // valor digitado num instrumento (RF-NOT-06)
	CasasMediaInstrumento  = 1 // média da turma num instrumento, na escala do instrumento
	CasasPercentualExibido = 1 // percentual em pontos (62,0%) na memória de cálculo
)

// PoliticaAusencia diz como a ausência num instrumento entra no cálculo (RN-11).
type PoliticaAusencia string

const (
	// AusenciaZero: a ausência vale percentual 0, com o peso do instrumento.
	AusenciaZero PoliticaAusencia = "zero"
	// AusenciaFora: a ausência sai dos dois somatórios.
	AusenciaFora PoliticaAusencia = "fora"
)

// Lancamento é a situação de um aluno num instrumento.
type Lancamento struct {
	Valor   *decimal.Decimal // nil sem nota
	Ausente bool
	// Dispensado: o aluno não estava na turma na data do instrumento (provisório da
	// sub-pergunta da D-88). Fica fora dos dois somatórios, qualquer que seja a política.
	Dispensado bool
	// Valor == nil && !Ausente && !Dispensado: pendente.
}

// Instrumento é um instrumento ativo do período com o lançamento de UM aluno.
type Instrumento struct {
	Peso        decimal.Decimal
	ValorMaximo decimal.Decimal
	Ausencia    PoliticaAusencia
	// Aplicado: algum aluno tem nota (valor) neste instrumento. Falso: o instrumento fica
	// fora do cálculo de todos, qualquer que seja a política (contrato do M9, 3.3).
	Aplicado bool
	// Recuperacao: tipo recuperação (M9b); falso no M9a.
	Recuperacao bool
	Lancamento  Lancamento
}

// PercentualNotas é a etapa 1 por notas (RN-11).
type PercentualNotas struct {
	// Valor é a fração exata de 0 a 1; nil quando nenhum instrumento entra para o aluno.
	Valor *big.Rat
	// Avaliados: instrumentos que entraram (nota, ou ausência com política zero).
	// Ausentes: ausências com política fora. Dispensados e Pendentes. Todos contam só
	// instrumentos aplicados.
	Avaliados, Ausentes, Dispensados, Pendentes int
}

// Erros de ValidarLancamento. O serviço os traduz em DADOS_INVALIDOS (negativa e casas) e
// NOTA_ACIMA_DO_MAXIMO (422).
var (
	ErrNotaNegativa      = errors.New("nota negativa")
	ErrNotaCasas         = errors.New("nota com casas decimais demais")
	ErrNotaAcimaDoMaximo = errors.New("nota acima do valor máximo do instrumento")
)

// ValidarLancamento confere um valor contra o instrumento, nesta ordem: ErrNotaNegativa,
// ErrNotaCasas (mais de CasasNotaLancada casas) e ErrNotaAcimaDoMaximo (RF-NOT-06).
func ValidarLancamento(valor, maximo decimal.Decimal) error {
	if valor.IsNegative() {
		return ErrNotaNegativa
	}
	if temMaisCasas(valor, CasasNotaLancada) {
		return ErrNotaCasas
	}
	if valor.GreaterThan(maximo) {
		return ErrNotaAcimaDoMaximo
	}
	return nil
}

// PercentualInstrumentos é a RN-11 sobre um aluno: Σ(v ÷ máx × p) ÷ Σp, em fração exata,
// sobre os instrumentos aplicados com nota do aluno e os aplicados em que ele está ausente
// com política zero (v = 0). Pendentes, dispensados, ausentes com política fora e todo
// instrumento não aplicado ficam fora dos dois somatórios. Nenhum instrumento entrando →
// Valor nil ("—", nunca zero). Um instrumento com máximo ou peso não positivo é dado
// incoerente (o banco o recusa) e fica fora, com todas as contagens, para o pacote nunca dividir por zero.
//
// É a conta SEM os instrumentos de recuperação, em todas as formas (M9b; contrato do M9, 5.3):
// a assinatura do M9a fica, e p não é lido. A recuperação paralela entra por
// percentualInstrumentos(is, true), dentro de NotaDoPeriodoComposta.
func PercentualInstrumentos(is []Instrumento, _ PerfilEfetivo) PercentualNotas {
	return percentualInstrumentos(is, false)
}

// percentualInstrumentos é a RN-11 com a escolha de a recuperação entrar ou não (M9b):
//   - sem recuperação, os instrumentos com Recuperacao ficam fora;
//   - com recuperação (só a forma paralela), cada recuperação com nota entra como instrumento
//     comum, com o seu peso, e conta em Avaliados; a ausência, a dispensa e a falta de
//     lançamento ficam fora, qualquer que seja o campo Ausencia (D-82, sub-pergunta 2 A);
//   - a recuperação nunca forma a parcela sozinha (D-82, sub-pergunta 1 A): sem nenhum
//     instrumento comum entrando, Valor é nil e as contagens são as dos comuns;
//   - a recuperação nunca conta em Ausentes, Dispensados nem Pendentes.
func percentualInstrumentos(is []Instrumento, comRecuperacao bool) PercentualNotas {
	var r PercentualNotas
	soma, pesos := new(big.Rat), new(big.Rat)
	for _, i := range is {
		if i.Recuperacao || !i.Aplicado || !i.ValorMaximo.IsPositive() || !i.Peso.IsPositive() {
			continue
		}
		var v *big.Rat // percentual do instrumento; nil = fora
		switch l := i.Lancamento; {
		case l.Valor != nil:
			v = new(big.Rat).Quo(l.Valor.Rat(), i.ValorMaximo.Rat())
		case l.Dispensado:
			r.Dispensados++
		case l.Ausente && i.Ausencia == AusenciaZero:
			v = new(big.Rat)
		case l.Ausente:
			r.Ausentes++
		default:
			r.Pendentes++
		}
		if v == nil {
			continue
		}
		r.Avaliados++
		peso := i.Peso.Rat()
		soma.Add(soma, v.Mul(v, peso))
		pesos.Add(pesos, peso)
	}
	if comRecuperacao && r.Avaliados > 0 {
		for _, i := range is {
			if !i.Recuperacao || i.Lancamento.Valor == nil || !i.ValorMaximo.IsPositive() || !i.Peso.IsPositive() {
				continue
			}
			v := new(big.Rat).Quo(i.Lancamento.Valor.Rat(), i.ValorMaximo.Rat())
			peso := i.Peso.Rat()
			soma.Add(soma, v.Mul(v, peso))
			pesos.Add(pesos, peso)
			r.Avaliados++
		}
	}
	if pesos.Sign() > 0 {
		r.Valor = soma.Quo(soma, pesos)
	}
	return r
}

// PercentualExibido arredonda um percentual (fração de 0 a 1, não nula) a CasasPercentualExibido
// casa em pontos percentuais, meia unidade para cima (62,0), para a memória de cálculo. Só
// exibição: nenhuma conta parte dele.
func PercentualExibido(r *big.Rat) decimal.Decimal {
	return ArredondarRacional(new(big.Rat).Mul(r, big.NewRat(100, 1)), CasasPercentualExibido)
}

// MediaDoInstrumento é a média da turma num instrumento, na escala do próprio instrumento,
// com CasasMediaInstrumento casa, sobre os alunos com nota (ausentes, dispensados e pendentes
// ficam fora). O chamador passa só os alunos ativos. nil sem nota.
func MediaDoInstrumento(ls []Lancamento) (media *decimal.Decimal, lancados, ausentes, dispensados, pendentes int) {
	soma := new(big.Rat)
	for _, l := range ls {
		switch {
		case l.Valor != nil:
			lancados++
			soma.Add(soma, l.Valor.Rat())
		case l.Dispensado:
			dispensados++
		case l.Ausente:
			ausentes++
		default:
			pendentes++
		}
	}
	if lancados > 0 {
		m := ArredondarRacional(soma.Quo(soma, big.NewRat(int64(lancados), 1)), CasasMediaInstrumento)
		media = &m
	}
	return media, lancados, ausentes, dispensados, pendentes
}

// FracaoCongelada converte a fração exata em (numerador, denominador) inteiros e reduzidos,
// para nota_fechada; a volta é big.Rat.SetFrac, na apuração. Devolve cópias. nil → (nil, nil).
func FracaoCongelada(r *big.Rat) (num, den *big.Int) {
	if r == nil {
		return nil, nil
	}
	return new(big.Int).Set(r.Num()), new(big.Int).Set(r.Denom())
}

// SituacaoNota é a situação de um aluno num instrumento, como a memória de cálculo a conta.
type SituacaoNota string

const (
	SituacaoNotaLancada    SituacaoNota = "nota"
	SituacaoNotaAusente    SituacaoNota = "ausente"
	SituacaoNotaDispensado SituacaoNota = "dispensado"
	SituacaoNotaPendente   SituacaoNota = "pendente"
	// SituacaoNotaNaoAplicado: nenhum aluno tem nota no instrumento, que fica fora do cálculo de todos.
	SituacaoNotaNaoAplicado SituacaoNota = "nao_aplicado"
)

// ItemMemoria é a linha de um instrumento na memória de cálculo de um aluno (RF-NOT-08).
type ItemMemoria struct {
	Situacao SituacaoNota
	// Percentual é v ÷ máx do instrumento (fração de 0 a 1): o da nota, ou zero na ausência com política zero.
	// nil quando o instrumento não entra no cálculo do aluno.
	Percentual *big.Rat
}

// MemoriaDoInstrumento classifica o instrumento para um aluno com a mesma regra de PercentualInstrumentos
// (RN-11), para a memória de cálculo mostrar o que entrou e o que ficou fora, sem refazer a conta fora do pacote.
func MemoriaDoInstrumento(i Instrumento) ItemMemoria {
	if !i.Aplicado || !i.ValorMaximo.IsPositive() || !i.Peso.IsPositive() {
		return ItemMemoria{Situacao: SituacaoNotaNaoAplicado}
	}
	switch l := i.Lancamento; {
	case l.Valor != nil:
		return ItemMemoria{Situacao: SituacaoNotaLancada, Percentual: new(big.Rat).Quo(l.Valor.Rat(), i.ValorMaximo.Rat())}
	case l.Dispensado:
		return ItemMemoria{Situacao: SituacaoNotaDispensado}
	case l.Ausente && i.Ausencia == AusenciaZero:
		return ItemMemoria{Situacao: SituacaoNotaAusente, Percentual: new(big.Rat)}
	case l.Ausente:
		return ItemMemoria{Situacao: SituacaoNotaAusente}
	}
	return ItemMemoria{Situacao: SituacaoNotaPendente}
}
