// Package calculo implementa as regras RN-02 e RN-04 do Projeto Alcance, com os
// critérios do perfil de avaliação do ano letivo (ADR-0009, ADR-0017).
//
// Este pacote é puramente funcional: sem I/O, sem banco, sem dependência de
// infraestrutura. É o único lugar onde a nota, o arredondamento e as contagens
// de objetivos são calculados (regra inegociável CLAUDE.md §2). O cálculo tem duas
// etapas (contrato do M8, seção 4): o percentual de êxito (PercentualObjetivos) e a
// nota na escala do perfil (NotaNaEscala), reunidas em NotaDoPeriodo.
//
// Depois da nota vêm a média final (CalcMediaFinal), a nota final com o ajuste do
// professor (ComporNotaFinal), o conceito (ConceitoDe), a frequência
// (FaltasParaFrequencia, CalcFrequencia) e o resultado (CalcResultado), reunidos numa
// linha anual por CalcLinhaAnual.
//
// A avaliação por notas (M9a, ADR-0020) é outra fonte do percentual de êxito: PercentualInstrumentos
// (RN-11) e ComporPercentual (RN-12) alimentam a mesma NotaNaEscala, reunidos em
// NotaDoPeriodoComposta.
//
// As funções do M7 (CalcNota, CalcMedia, CalcResultado com a média anual e a
// RazaoExata) saíram do pacote na T10 do M8, quando os consumidores migraram para a API
// acima. O comportamento delas continua provado pelo oráculo congelado
// (oraculo_m7_test.go), uma cópia literal que não depende deste pacote.
package calculo

// CriterioDenominador define qual denominador usar no cálculo da nota (ADR-0009).
type CriterioDenominador string

const (
	// CriterioCadastrados usa todos os objetivos ativos como denominador.
	// nota = atingidos / cadastrados × 10
	// É o padrão e equivale à fórmula da planilha de 2026.
	CriterioCadastrados CriterioDenominador = "cadastrados"

	// CriterioAvaliados usa apenas os objetivos avaliados (A ou NA) como denominador.
	// nota = atingidos / (A ∪ NA) × 10
	CriterioAvaliados CriterioDenominador = "avaliados"
)

// EstadoObjetivo representa o estado de avaliação de um objetivo de aprendizagem
// para um aluno em um período.
type EstadoObjetivo struct {
	// Estado é "A" (atingido), "NA" (não atingido) ou "NAV" (não avaliado).
	Estado string
	// Ativo indica se o objetivo está ativo. Objetivos inativos são excluídos
	// do cálculo retroativamente, saindo do numerador e do denominador (CT-06).
	Ativo bool
}
