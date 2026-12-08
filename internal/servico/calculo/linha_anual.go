package calculo

import (
	"math/big"
	"time"

	"github.com/shopspring/decimal"
)

// NotaCongelada é o que um período fechado traz do fechamento (RN-05) para a linha
// anual: o necessário para refazer a fração exata do período (D-63) e o instantâneo do
// perfil efetivo usado no fechamento (ADR-0017, item 6; contrato do M8, 3.5).
//
// A coluna nota_fechada.nota_exata (4 casas) não faz parte do tipo, de propósito: ela
// é só registro e nunca entra na média (D-63). A fração do período é refeita das
// contagens e do critério de denominador gravados, com a escala e a conversão do
// instantâneo. Se a nota refeita não for igual à gravada (o que só acontece com dado
// incoerente, porque o fechamento grava a exibida do mesmo cálculo), a gravada vale
// para a exibição, e a fração refeita para a média com nota_exata; com
// nota_arredondada, a média usa a exibida, isto é, a gravada.
type NotaCongelada struct {
	// Nota é nota_fechada.nota, a nota exibida congelada; nil quando avaliados == 0.
	Nota *decimal.Decimal
	// Contagens gravadas em nota_fechada.
	Atingidos, Avaliados, Cadastrados int
	// Denominador é nota_fechada.criterio_denominador, o critério em vigor no
	// fechamento (ADR-0009, item 5). Vale ele, e não Perfil.Denominador: os
	// fechamentos anteriores ao M8 têm o instantâneo montado depois, pela migração.
	Denominador CriterioDenominador
	// Perfil é o instantâneo do perfil efetivo do fechamento (fechamento.perfil_efetivo).
	// Dele vêm a escala e a conversão da nota, o critério da média (CriterioMedia do
	// período), os conceitos e, com todos os períodos fechados, as regras do resultado
	// anual.
	Perfil PerfilEfetivo
	// FechadoEm é fechamento.fechado_em. Só ordena os fechamentos para escolher o
	// perfil do resultado anual (PerfilDoResultadoAnual); o pacote não lê o relógio.
	FechadoEm time.Time
	// Composicao, PercentualNotas e InstrumentosAvaliados vêm de nota_fechada (M9a). A
	// composição do período fechado vem só daqui, nunca da modalidade nem dos pesos atuais
	// (contrato do M9, 3.8). O valor vazio de Composicao é "objetivos", como em todo
	// fechamento anterior ao M9.
	Composicao Composicao
	// PercentualNotas é notas_numerador ÷ notas_denominador; nil sem instrumento avaliado.
	PercentualNotas       *big.Rat
	InstrumentosAvaliados int
	// PercentualRecuperacao (M9b) é recuperacao_numerador ÷ recuperacao_denominador: P_rec, a
	// melhor recuperação do aluno, congelada nas formas substitutiva e media do instantâneo;
	// nil sem nota de recuperação ou com o aluno fora da elegibilidade (contrato do M9, 4.2).
	PercentualRecuperacao *big.Rat
}

// ExtrasDaLinha são os dados da linha anual que não são de um período (contrato do M9, 5.6).
// No M9b, o parâmetro solto do ajuste passa para cá.
type ExtrasDaLinha struct {
	Ajuste *decimal.Decimal // D-43, como hoje; nil sem ajuste
	Exames []Exame          // M9b; vazio sem exame lançado
}

// PeriodoDaLinha é um período da linha anual de um aluno numa disciplina (contrato do
// M8, 4.7).
type PeriodoDaLinha struct {
	Numero  int
	Peso    decimal.Decimal  // peso do período na média ponderada
	Fechado *NotaCongelada   // não nil se o período está fechado
	AoVivo  []EstadoObjetivo // os estados ao vivo, se o período está aberto
	// Faltas e Dias são a chamada do escopo da LINHA (D-72 B): as aulas da disciplina mais as aulas da turma,
	// isto é, as sem disciplina (ADR-0019, item 2). Informativas: não decidem o resultado.
	Faltas ResultadoFaltas // faltas do aluno no escopo da linha
	Dias   int             // aulas dadas do mesmo escopo (com chamada lançada, D-71); o nome fica por compatibilidade
	// Total é a chamada de todas as aulas da turma no período, cada uma uma vez (D-75 A). Zero = sem
	// frequência total, e o resultado não a considera. É a que decide a reprovação por frequência.
	Total ContagemChamada
	// Composicao e Instrumentos valem só no período aberto (M9a): a modalidade efetiva e os
	// instrumentos ao vivo do aluno. O valor vazio de Composicao é "objetivos", e os testes
	// anteriores ao M9 não mudam. No período fechado são ignorados (NotaCongelada.Composicao).
	Composicao   Composicao
	Instrumentos []Instrumento
}

// ResultadoPeriodo é um período já calculado da linha anual.
type ResultadoPeriodo struct {
	Numero  int
	Fechado bool
	// Percentual traz a fração de êxito e as contagens (ao vivo ou gravadas).
	Percentual Percentual
	// Composto é o percentual composto do período (modalidade, parcelas e composição
	// reduzida); Composto.Objetivos é o mesmo Percentual acima.
	Composto PercentualPeriodo
	// Nota é a nota do período, em qualquer modalidade (objetivos, notas ou mista): Exata
	// para a média e Exibida para o boletim. nil sem nada avaliado (exibida "—"). No período
	// fechado, a exata é refeita das partes congeladas e do instantâneo.
	Nota *Nota
	// CriterioMedia é o critério com que o período entrou na média: o do instantâneo,
	// se fechado; o do perfil atual, se aberto (ADR-0009, item 5).
	CriterioMedia CriterioMedia
	// Conceito é o rótulo da nota exibida pelo perfil do período ("" sem conceito).
	Conceito string
	// Frequencia é a frequência do período no escopo da linha (informativa, D-72 B), pelo perfil do
	// período; nil sem chamada.
	Frequencia *decimal.Decimal
	// FrequenciaTotal é a frequência do período em todas as aulas da turma (D-75 A), pelo perfil do
	// período; nil sem chamada.
	FrequenciaTotal *decimal.Decimal
}

// LinhaAnual é o resultado anual de um aluno numa disciplina: o que o quadro de médias
// e o boletim exibem.
type LinhaAnual struct {
	Periodos   []ResultadoPeriodo
	NotaFinal  NotaFinal
	Conceito   string           // conceito da nota final ("" sem conceito)
	Frequencia *decimal.Decimal // frequência anual da linha (informativa, D-72 B); nil sem chamada lançada
	// FrequenciaTotal é a frequência anual em todas as aulas da turma, a que decide a reprovação
	// por frequência (D-75 A, RN-08); nil sem chamada lançada.
	FrequenciaTotal *decimal.Decimal
	Resultado       ResultadoFinal
	// Perfil é o perfil que decidiu a linha (PerfilDoResultadoAnual): o das regras
	// anuais, inclusive a base da aprovação embutida em NotaFinal.Comparada. O
	// resultado geral do boletim julga cada disciplina por ele (ResultadoGeralBoletim),
	// e a memória de cálculo o mostra.
	Perfil PerfilEfetivo
}

// PerfilDoResultadoAnual escolhe o perfil das regras anuais (média final, nota final,
// ajuste, conceito final, frequência anual e resultado), conforme o contrato do M8,
// 4.7: com todos os períodos da disciplina fechados, o instantâneo do fechamento mais
// recente (o maior FechadoEm; no empate, o de maior número); com algum período aberto,
// ou sem períodos, o perfil atual. É o item 6 da ADR-0017: os itens de política valem
// para os períodos abertos, e mudar o perfil depois do ano encerrado não muda
// resultado nenhum.
func PerfilDoResultadoAnual(periodos []PeriodoDaLinha, atual PerfilEfetivo) PerfilEfetivo {
	if r := periodoDoResultadoAnual(periodos); r != nil {
		return r.Fechado.Perfil
	}
	return atual
}

// PeriodoDoResultadoAnual devolve o número do período cujo fechamento decide as regras anuais, pela mesma
// escolha de PerfilDoResultadoAnual; ok é falso quando vale o perfil atual (algum período aberto, ou sem
// períodos). A apuração o usa para ler a versão do perfil desse fechamento, sem repetir a regra.
func PeriodoDoResultadoAnual(periodos []PeriodoDaLinha) (numero int, ok bool) {
	if r := periodoDoResultadoAnual(periodos); r != nil {
		return r.Numero, true
	}
	return 0, false
}

// periodoDoResultadoAnual é a escolha: nil com algum período aberto ou sem períodos.
func periodoDoResultadoAnual(periodos []PeriodoDaLinha) *PeriodoDaLinha {
	var recente *PeriodoDaLinha
	for i := range periodos {
		per := &periodos[i]
		if per.Fechado == nil {
			return nil
		}
		if recente == nil || maisRecente(per, recente) {
			recente = per
		}
	}
	return recente
}

// maisRecente diz se o fechamento de a é posterior ao de b (no empate, o de maior número).
func maisRecente(a, b *PeriodoDaLinha) bool {
	if a.Fechado.FechadoEm.Equal(b.Fechado.FechadoEm) {
		return a.Numero > b.Numero
	}
	return a.Fechado.FechadoEm.After(b.Fechado.FechadoEm)
}

// CalcLinhaAnual compõe a linha anual de um aluno numa disciplina (contrato do M8,
// 4.7). É a única montagem: o quadro de médias e o boletim chamam só esta função.
//
// Cada período é calculado pelo seu perfil: o período aberto pelo perfil atual (p),
// com os estados ao vivo; o fechado pelo instantâneo do fechamento, com a fração
// refeita das contagens gravadas (NotaCongelada). Cada um entra na média pelo critério
// do seu perfil (ADR-0009, item 5). As regras anuais vêm de PerfilDoResultadoAnual.
//
// extras traz o ajuste da nota final gravado (Ajuste nil = sem ajuste) e os exames lançados
// (M9b, contrato do M9, 5.6). periodosAbertos é a quantidade de períodos ainda abertos que o
// chamador conta, como no M7 (aberto em qualquer disciplina da turma); o pacote usa o maior
// entre ele e os períodos abertos da própria linha, de modo que uma linha com período aberto
// nunca tem resultado final.
//
// A ordem na linha: por período, a etapa 1, a recuperação e a etapa 2; a média final; o ajuste
// (D-43); o exame (AplicarExame, com os períodos abertos da PRÓPRIA linha e o perfil
// PerfilDoResultadoAnual); o conceito da nota final depois do exame; o resultado.
func CalcLinhaAnual(periodos []PeriodoDaLinha, extras ExtrasDaLinha, periodosAbertos int, p PerfilEfetivo) LinhaAnual {
	doAno := PerfilDoResultadoAnual(periodos, p)
	l := LinhaAnual{Periodos: make([]ResultadoPeriodo, len(periodos)), Perfil: doAno}
	abertos := 0
	entradas := make([]EntradaPeriodo, len(periodos))
	var faltas, dias int
	var total ContagemChamada
	for i, per := range periodos {
		perfil := p
		if per.Fechado != nil {
			perfil = per.Fechado.Perfil
		} else {
			abertos++
		}
		rp := ResultadoPeriodo{
			Numero:          per.Numero,
			Fechado:         per.Fechado != nil,
			CriterioMedia:   perfil.MediaAnual,
			Frequencia:      CalcFrequencia(FaltasParaFrequencia(per.Faltas, perfil), per.Dias),
			FrequenciaTotal: FrequenciaDaContagem(per.Total, perfil),
		}
		rp.Composto, rp.Nota = notaDaLinha(per, perfil)
		rp.Percentual = rp.Composto.Objetivos
		if rp.Nota != nil {
			rp.Conceito = ConceitoDe(&rp.Nota.Exibida, perfil)
		}
		l.Periodos[i] = rp
		entradas[i] = EntradaPeriodo{Nota: rp.Nota, Peso: per.Peso, CriterioMedia: rp.CriterioMedia}
		faltas += FaltasParaFrequencia(per.Faltas, doAno)
		dias += per.Dias
		total = total.Mais(per.Total)
	}
	l.NotaFinal = AplicarExame(ComporNotaFinal(CalcMediaFinal(entradas, doAno), extras.Ajuste, doAno), extras.Exames, abertos, doAno)
	l.Conceito = ConceitoDe(l.NotaFinal.Final, doAno)
	l.Frequencia = CalcFrequencia(faltas, dias)
	l.FrequenciaTotal = FrequenciaDaContagem(total, doAno)
	// D-75 A: a reprovação por frequência é do aluno, pela frequência total, e nunca pela da disciplina.
	l.Resultado = CalcResultado(l.NotaFinal, l.FrequenciaTotal, max(periodosAbertos, abertos), doAno)
	return l
}

// notaDaLinha calcula a nota de um período da linha pelo perfil do período: ao vivo, pelas
// duas etapas na modalidade efetiva; fechado, pela composição congelada (nota_fechada), com
// as contagens de objetivos e a fração de notas gravadas, e com a nota gravada como exibida.
//
// Fechado sem percentual (nada avaliado na composição congelada): sem nota, mesmo que haja
// nota gravada. Fechado com percentual e sem nota gravada (c.Nota == nil, dado incoerente: o
// fechamento grava a nota sempre que há percentual): a exibida é a da fração refeita pelo
// instantâneo, e o período entra na média normalmente. A modalidade congelada, e não a
// contagem de objetivos, decide se há percentual: o período por notas tem as contagens zeradas.
func notaDaLinha(per PeriodoDaLinha, perfil PerfilEfetivo) (PercentualPeriodo, *Nota) {
	if per.Fechado == nil {
		return NotaDoPeriodoComposta(per.Composicao, per.AoVivo, per.Instrumentos, perfil)
	}
	c := per.Fechado
	obj := percentualDasContagens(c.Atingidos, c.Avaliados, c.Cadastrados, c.Denominador)
	notas := PercentualNotas{Valor: c.PercentualNotas, Avaliados: c.InstrumentosAvaliados}
	pp := ComporPercentual(c.Composicao, obj, notas)
	var nota *Nota
	if (c.Composicao.Modalidade == ModalidadeNotas || c.Composicao.Modalidade == ModalidadeMista) && temEtapaPropria(perfil) {
		// M9b: P_orig refeito das partes e a recuperação pelo bloco do instantâneo, com a P_rec
		// congelada (nunca a política atual).
		pp, nota = comRecuperacao(pp, c.PercentualRecuperacao, perfil)
	} else if pp.Valor != nil {
		nota = NotaDaParcela(pp.Valor, perfil)
	}
	if nota == nil {
		return pp, nil
	}
	if c.Nota != nil {
		nota.Exibida = *c.Nota
	}
	return pp, nota
}
