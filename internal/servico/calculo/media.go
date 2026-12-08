package calculo

import "github.com/shopspring/decimal"

// CriterioMedia define como a média anual é calculada (ADR-0009, RN-06).
type CriterioMedia string

const (
	// CriterioMediaExata usa a nota exata de cada período (atingidos/denominador*10)
	// e arredonda apenas ao final. É o padrão da escola.
	CriterioMediaExata CriterioMedia = "nota_exata"

	// CriterioMediaArredondada usa a nota exibida de cada período, já arredondada nas
	// casas do perfil (uma no modelo Brasil).
	CriterioMediaArredondada CriterioMedia = "nota_arredondada"
)

// ResultadoFaltas contém as contagens de falta de um aluno em um período.
type ResultadoFaltas struct {
	Total          int // F + FJ
	Justificadas   int // somente FJ
	Injustificadas int // somente F
}

// SituacaoResultado é a situação final do aluno no ano (RN-08).
type SituacaoResultado string

const (
	SituacaoAprovado            SituacaoResultado = "aprovado"
	SituacaoReprovadoNota       SituacaoResultado = "reprovado_nota"
	SituacaoReprovadoFrequencia SituacaoResultado = "reprovado_frequencia"
	SituacaoEmCurso             SituacaoResultado = "em_curso"
	SituacaoSemDados            SituacaoResultado = "sem_dados"
	// SituacaoPromovido é a da série sem reprovação (PermiteReprovacao == false, D-60):
	// o aluno avança mesmo abaixo da nota ou da frequência, com as marcas AbaixoNota e
	// AbaixoFrequencia para o acompanhamento.
	SituacaoPromovido SituacaoResultado = "promovido"
)

// ResultadoFinal é o resultado anual do aluno em uma disciplina (RN-08).
type ResultadoFinal struct {
	Situacao   SituacaoResultado
	Nota       *decimal.Decimal // nil quando não há dados suficientes
	Frequencia *decimal.Decimal // nil quando não há aulas dadas (D-71)
	// AbaixoNota e AbaixoFrequencia são as marcas da situação promovido (D-60): o
	// aluno ficou abaixo da nota de aprovação ou da frequência mínima. Fora dela, são
	// sempre false.
	AbaixoNota       bool
	AbaixoFrequencia bool
}

// CasasFrequencia é a precisão da frequência: uma casa, fora do perfil, porque a
// frequência é um percentual de presença e não uma nota da escala (contrato do M8, 4.6).
const CasasFrequencia int32 = 1

// CalcFaltas conta faltas por tipo em um conjunto de estados de chamada (RN-07, D-05).
//
// estados é um slice de strings "P", "F" ou "FJ" (um por aula com chamada lançada; na turma com regente, uma
// por dia letivo, D-71). Aulas sem chamada lançada não aparecem no slice — o chamador os omite (RN-07).
//
// Exemplos: []string{"P","F","FJ","F"} → {Total:3, Justificadas:1, Injustificadas:2}
func CalcFaltas(estados []string) ResultadoFaltas {
	var r ResultadoFaltas
	for _, e := range estados {
		switch e {
		case "F":
			r.Injustificadas++
			r.Total++
		case "FJ":
			r.Justificadas++
			r.Total++
		}
	}
	return r
}

// CalcFrequencia calcula a frequência percentual do aluno em um período (RN-07, D-69 A, D-71 A).
//
// É a única fórmula de frequência do sistema. Vale para a linha de uma disciplina (informativa, D-72 B) e
// para a total do aluno (que decide a reprovação, D-75 A, RN-08): muda só a contagem que se passa.
//
// Regras:
//   - frequencia = (aulasDadas - faltas) / aulasDadas * 100, 1 casa decimal.
//   - aulasDadas é a unidade da chamada: na turma com regente, o dia com chamada (uma aula por dia);
//     na turma por disciplina, a aula com chamada. A falta é contada na mesma unidade.
//   - faltas deve ser ResultadoFaltas.Total (F + FJ somam para frequência, D-05) ou o que
//     FaltasParaFrequencia devolve pelo perfil.
//   - Retorna nil quando aulasDadas <= 0 (sem chamada lançada).
//   - O resultado nunca é negativo nem passa de 100: faltas acima das aulas dadas resultam em 0,0, e
//     faltas negativas, em 100,0 (defesa contra contagem inconsistente do chamador).
//
// Exemplos: 46 presenças em 49 dias = (49-3)/49*100 = 93,9% (CT-12); 12 faltas em 20 aulas = 40,0%
// (D-71).
func CalcFrequencia(faltas, aulasDadas int) *decimal.Decimal {
	if aulasDadas <= 0 {
		return nil
	}
	faltas = min(max(faltas, 0), aulasDadas)
	presencas := decimal.NewFromInt(int64(aulasDadas - faltas))
	total := decimal.NewFromInt(int64(aulasDadas))
	cem := decimal.NewFromInt(100)
	freq := presencas.Div(total).Mul(cem)
	arredondada := Arredondar(freq, CasasFrequencia)
	return &arredondada
}

// ContagemChamada são as aulas dadas (com chamada lançada para o aluno, D-71 A) e as faltas de um escopo:
// a linha de uma disciplina ou a total do aluno, num período ou no ano (ADR-0019).
type ContagemChamada struct {
	Aulas  int
	Faltas ResultadoFaltas // Total = F + FJ; Justificadas; Injustificadas
}

// Mais soma duas contagens. A total e o ano são somas de partes.
func (c ContagemChamada) Mais(o ContagemChamada) ContagemChamada {
	return ContagemChamada{
		Aulas: c.Aulas + o.Aulas,
		Faltas: ResultadoFaltas{
			Total:          c.Faltas.Total + o.Faltas.Total,
			Justificadas:   c.Faltas.Justificadas + o.Faltas.Justificadas,
			Injustificadas: c.Faltas.Injustificadas + o.Faltas.Injustificadas,
		},
	}
}

// FrequenciaDaContagem é CalcFrequencia(FaltasParaFrequencia(c.Faltas, p), c.Aulas): a frequência da
// contagem pelo perfil, nula sem aula dada ("—", nunca 0%).
func FrequenciaDaContagem(c ContagemChamada, p PerfilEfetivo) *decimal.Decimal {
	return CalcFrequencia(FaltasParaFrequencia(c.Faltas, p), c.Aulas)
}
