package calculo

import (
	"math/big"

	"github.com/shopspring/decimal"
)

// Memória de cálculo do período com a recuperação (M9b; contrato do M9, 3.9 e 9.4; parecer do guardiao-calculo).
// MemoriaDoInstrumento (M9a) continua valendo para os instrumentos comuns; MemoriaDoPeriodo a estende com o papel de
// cada instrumento, o motivo de a recuperação valer ou não e o resumo da etapa, para o quadro, a grade e o boletim
// nunca refazerem a conta fora do pacote.

// SituacaoNotaNaoFez é a situação de um aluno que não fez a recuperação (sem linha de lançamento): nunca "pendente",
// porque só alguns alunos a fazem e ela não gera pendência de fechamento.
const SituacaoNotaNaoFez SituacaoNota = "nao_fez"

// PapelInstrumento diz como um instrumento entra no período: comum (nas notas), ou recuperação (etapa própria).
type PapelInstrumento string

const (
	PapelComum       PapelInstrumento = "comum"
	PapelRecuperacao PapelInstrumento = "recuperacao"
)

// MotivoRecuperacao diz por que a nota de recuperação de um aluno não mudou o período ("" = valeu).
type MotivoRecuperacao string

const (
	// MotivoRecDesligada: a forma do perfil é nenhuma, e a recuperação fica fora do cálculo.
	MotivoRecDesligada MotivoRecuperacao = "desligada"
	// MotivoRecSemMedia: sem média do período, a recuperação não cria nota (D-82, sub-pergunta 1 A). Vem primeiro.
	MotivoRecSemMedia MotivoRecuperacao = "sem_media"
	// MotivoRecAcimaDaAprovacao: o aluno não é elegível (D-95), e a recuperação não vale.
	MotivoRecAcimaDaAprovacao MotivoRecuperacao = "acima_da_aprovacao"
	// MotivoRecNaoSuperou: a recuperação não superou a média (a nota nunca baixa, D-93 A).
	MotivoRecNaoSuperou MotivoRecuperacao = "nao_superou"
	// MotivoRecTetoNaoSuperou: a conta passou do teto e, limitada a ele, não superou a média.
	MotivoRecTetoNaoSuperou MotivoRecuperacao = "teto_nao_superou"
)

// ItemMemoriaPeriodo é um instrumento na memória de cálculo do período de um aluno.
type ItemMemoriaPeriodo struct {
	ItemMemoria
	Papel PapelInstrumento
	// Entra diz se o instrumento entrou no cálculo do aluno: o comum, como MemoriaDoInstrumento; a recuperação, nunca
	// nas formas com etapa própria, e na paralela só com nota, elegível e com alguma parcela comum.
	Entra bool
	// Melhor marca a melhor recuperação do aluno (P_rec), quando há nota.
	Melhor bool
	// Motivo só vem na recuperação com nota.
	Motivo MotivoRecuperacao
}

// ResumoRecuperacao é a etapa da recuperação de um aluno no período (as formas substitutiva e media), com os percentuais
// e a nota da conta. Nil nas outras formas.
type ResumoRecuperacao struct {
	Forma                              FormaRecuperacao
	Original                           *Nota    // a nota sem a recuperação; nil = "—"
	POriginal                          *big.Rat // P_orig, o percentual do período sem a recuperação
	PRec                               *big.Rat // P_rec, a melhor recuperação
	Combinado                          *big.Rat // o que a conta deu (max, ou a média com os pesos); nil sem efeito
	NotaDaConta                        *Nota    // N(Combinado), na escala do perfil, antes do teto; nil sem conta
	Teto                               *decimal.Decimal
	PesoPeriodo, PesoRecuperacao       int
	Elegivel, Aplicada, LimitadaAoTeto bool
	SemMedia                           bool
}

// MemoriaPeriodo é a memória de um período por notas ou mista de um aluno.
type MemoriaPeriodo struct {
	Itens []ItemMemoriaPeriodo // na ordem dos instrumentos recebidos
	// Recuperacao é a etapa da recuperação (substitutiva e media); nil na paralela, na forma nenhuma e sem etapa.
	Recuperacao *ResumoRecuperacao
}

// MemoriaDoPeriodo monta a memória do período de um aluno: is são os instrumentos ativos do período com o lançamento
// dele, pp é o período já calculado (NotaDoPeriodoComposta, ou o fechado refeito das partes congeladas) e p é o perfil
// que decidiu o período (o instantâneo, se fechado). A passada 1 (o período sem a recuperação) é refeita com
// pp.Objetivos e pp.Composicao, de modo que a memória vale também no período fechado.
func MemoriaDoPeriodo(is []Instrumento, pp PercentualPeriodo, p PerfilEfetivo) MemoriaPeriodo {
	forma := formaDaRecuperacao(p)
	m := MemoriaPeriodo{Itens: make([]ItemMemoriaPeriodo, len(is))}

	// P_orig e a nota original: a passada 1. Nas formas com etapa própria, pp.Notas já é a parcela sem a recuperação
	// (no fechado, a congelada); na paralela ela inclui a recuperação, e a passada 1 se refaz dos instrumentos.
	notas := pp.Notas
	if forma == RecuperacaoParalela {
		notas = percentualInstrumentos(is, false)
	}
	pOrig := ComporPercentual(pp.Composicao, pp.Objetivos, notas).Valor
	original := NotaDaParcela(pOrig, p)
	elegivel := ElegivelARecuperacao(original, p)

	melhor := MelhorRecuperacao(is)
	if temEtapaPropria(p) {
		if r := pp.Recuperacao; r != nil {
			m.Recuperacao = resumoDaRecuperacao(*r, pOrig, p)
		}
	}
	for k, i := range is {
		item := ItemMemoriaPeriodo{ItemMemoria: MemoriaDoInstrumento(i), Papel: PapelComum}
		item.Entra = item.Percentual != nil
		if i.Recuperacao {
			item = itemDaRecuperacao(i, forma, melhor, original, elegivel, pp, p, m.Recuperacao)
		}
		m.Itens[k] = item
	}
	return m
}

// resumoDaRecuperacao junta a etapa já decidida por AplicarRecuperacao com o percentual original e a nota da conta.
func resumoDaRecuperacao(r ResultadoRecuperacao, pOrig *big.Rat, p PerfilEfetivo) *ResumoRecuperacao {
	s := &ResumoRecuperacao{Forma: r.Forma, Original: r.Original, POriginal: pOrig, PRec: r.Melhor, Combinado: r.Combinado,
		Teto: p.TetoRecuperacao, Elegivel: r.Elegivel, Aplicada: r.Aplicada, LimitadaAoTeto: r.LimitadaAoTeto, SemMedia: r.Original == nil}
	if forma := r.Forma; forma == RecuperacaoMedia {
		s.PesoPeriodo, s.PesoRecuperacao = PesoEfetivo(p.PesoPeriodoRecuperacao), PesoEfetivo(p.PesoRecuperacao)
	}
	if r.Combinado != nil {
		s.NotaDaConta = NotaDaParcela(r.Combinado, p)
	}
	return s
}

// itemDaRecuperacao classifica um instrumento de recuperação para o aluno.
func itemDaRecuperacao(i Instrumento, forma FormaRecuperacao, melhor *big.Rat, original *Nota, elegivel bool,
	pp PercentualPeriodo, p PerfilEfetivo, resumo *ResumoRecuperacao) ItemMemoriaPeriodo {
	item := ItemMemoriaPeriodo{Papel: PapelRecuperacao}
	l := i.Lancamento
	switch {
	case forma == RecuperacaoNenhuma:
		item.Situacao = SituacaoNotaNaoAplicado
		item.Motivo = MotivoRecDesligada
		return item
	case l.Valor != nil:
		item.Situacao = SituacaoNotaLancada
	case l.Dispensado:
		item.Situacao = SituacaoNotaDispensado
	case l.Ausente:
		item.Situacao = SituacaoNotaAusente // ausência na recuperação não muda a nota
	default:
		item.Situacao = SituacaoNotaNaoFez
	}
	if forma == RecuperacaoParalela {
		item.Papel = PapelComum
	}
	if l.Valor == nil || !i.ValorMaximo.IsPositive() {
		return item
	}
	item.Percentual = new(big.Rat).Quo(l.Valor.Rat(), i.ValorMaximo.Rat())
	item.Melhor = melhor != nil && item.Percentual.Cmp(melhor) == 0
	switch {
	case original == nil:
		item.Motivo = MotivoRecSemMedia
	case !elegivel:
		item.Motivo = MotivoRecAcimaDaAprovacao
	case resumo != nil && !resumo.Aplicada && resumo.LimitadaAoTeto:
		item.Motivo = MotivoRecTetoNaoSuperou
	case resumo != nil && !resumo.Aplicada:
		item.Motivo = MotivoRecNaoSuperou
	}
	if forma == RecuperacaoParalela {
		// Na paralela ela é um instrumento comum: entra com nota, elegível e com alguma parcela comum (pp.Notas.Valor).
		item.Entra = item.Motivo == "" && pp.Notas.Valor != nil
	}
	return item
}
