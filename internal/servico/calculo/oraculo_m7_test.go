package calculo_test

// Oráculo congelado do cálculo do M7 (contrato do M8, seção 12.2; ADR-0017, item 7).
//
// NÃO EDITE AS FUNÇÕES E OS TIPOS COM PREFIXO "oraculo" DESTE ARQUIVO.
//
// Eles são cópias literais de CalcNota, Arredondar (calculo.go), CalcMedia e
// CalcResultado (media.go), e dos tipos e constantes de que dependem, como
// estavam no commit base 4ccbede (fim do M7b, antes de qualquer tarefa do M8).
// A única mudança é o prefixo "oraculo" nos identificadores, para que o
// oráculo não dependa de nenhum símbolo do pacote calculo que as tarefas T5 e
// T6 vão reescrever. A única dependência externa é github.com/shopspring/decimal,
// que é estável.
//
// Eles servem à garantia do modelo Brasil: o pacote reescrito, chamado com o
// perfil Brasil, precisa devolver exatamente o que o M7 devolvia em todo o
// espaço de casos gerado abaixo.
//
// Divisão do arquivo:
//  1. Oráculo (congelado): tipos e funções "oraculo*".
//  2. Adaptadores para o pacote atual: calcularNotaAtual, calcularMediaAtual e
//     calcularResultadoAtual. SÃO A ÚNICA PARTE QUE MUDA NAS T5/T6: quando a
//     assinatura do pacote mudar (perfil como valor, períodos variáveis), só o
//     corpo destas três funções é adaptado para chamar o pacote novo com o
//     perfil Brasil e converter o resultado para os tipos do oráculo.
//  3. Geradores de casos e testes de equivalência (intactos nas T5/T6).

import (
	"fmt"
	"math/rand"
	"testing"

	"alcance/internal/servico/calculo"

	"github.com/shopspring/decimal"
)

// ---------------------------------------------------------------------------
// 1. Oráculo congelado (cópia literal de calculo.go e media.go, commit 4ccbede)
// ---------------------------------------------------------------------------

// --- calculo.go ---

// oraculoCriterioDenominador define qual denominador usar no cálculo da nota (ADR-0009).
type oraculoCriterioDenominador string

const (
	// oraculoCriterioCadastrados usa todos os objetivos ativos como denominador.
	// nota = atingidos / cadastrados × 10
	// É o padrão e equivale à fórmula da planilha de 2026.
	oraculoCriterioCadastrados oraculoCriterioDenominador = "cadastrados"

	// oraculoCriterioAvaliados usa apenas os objetivos avaliados (A ou NA) como denominador.
	// nota = atingidos / (A ∪ NA) × 10
	oraculoCriterioAvaliados oraculoCriterioDenominador = "avaliados"
)

// oraculoEstadoObjetivo representa o estado de avaliação de um objetivo de aprendizagem
// para um aluno em um período.
type oraculoEstadoObjetivo struct {
	// Estado é "A" (atingido), "NA" (não atingido) ou "NAV" (não avaliado).
	Estado string
	// Ativo indica se o objetivo está ativo. Objetivos inativos são excluídos
	// do cálculo retroativamente, saindo do numerador e do denominador (CT-06).
	Ativo bool
}

// oraculoResultadoNota contém a nota calculada e as contagens intermediárias.
type oraculoResultadoNota struct {
	// Nota é nil quando avaliados == 0 (CT-04, D-15). Nunca é zero nesses casos.
	// Quando não nil, já está arredondada a 1 casa decimal com meia unidade para cima.
	Nota        *decimal.Decimal
	Atingidos   int
	Avaliados   int
	Cadastrados int
}

var oraculoDez = decimal.NewFromInt(10)

// oraculoArredondar aplica arredondamento de meia unidade para cima a 1 casa decimal.
//
// Exemplos canônicos (RN-04):
//   - 7,3684 → 7,4  (CT-11)
//   - 5,4545 → 5,5  (CT-01: 18/33×10)
//   - 6,666… → 6,7  (CT-05: 2/3×10)
//   - 0,4347 → 0,4  (CT-05: 2/46×10)
//   - 0,0    → 0,0
//   - 10,0   → 10,0
//
// Nunca usa float64: o shopspring/decimal implementa aritmética decimal exata.
// Round(1) usa "meia unidade para longe do zero" (round half away from zero),
// que é equivalente a "meia unidade para cima" para notas no intervalo [0, 10].
func oraculoArredondar(x decimal.Decimal) decimal.Decimal {
	return x.Round(1)
}

// oraculoCalcNota aplica RN-02 com o critério de denominador configurado pela escola (ADR-0009).
//
// Regras:
//   - Somente objetivos com Ativo == true participam do cálculo.
//   - cadastrados = |objetivos ativos|
//   - avaliados   = |{o ∈ ativos : Estado ∈ {"A","NA"}}|
//   - atingidos   = |{o ∈ ativos : Estado == "A"}|
//   - Se avaliados == 0 → Nota = nil (exibir "—", nunca "0"; CT-04, D-15).
//   - Se criterio == oraculoCriterioCadastrados → nota = atingidos/cadastrados × 10
//   - Se criterio == oraculoCriterioAvaliados   → nota = atingidos/avaliados × 10
//   - A nota é arredondada por oraculoArredondar() antes de ser retornada.
func oraculoCalcNota(objetivos []oraculoEstadoObjetivo, criterio oraculoCriterioDenominador) oraculoResultadoNota {
	var atingidos, avaliados, cadastrados int

	for _, obj := range objetivos {
		if !obj.Ativo {
			continue
		}
		cadastrados++
		switch obj.Estado {
		case "A":
			atingidos++
			avaliados++
		case "NA":
			avaliados++
			// "NAV": conta apenas para cadastrados (já incrementado acima).
		}
	}

	if avaliados == 0 {
		return oraculoResultadoNota{
			Nota:        nil,
			Atingidos:   atingidos,
			Avaliados:   avaliados,
			Cadastrados: cadastrados,
		}
	}

	var denominador int
	switch criterio {
	case oraculoCriterioAvaliados:
		denominador = avaliados
	default: // oraculoCriterioCadastrados é o padrão (ADR-0009).
		denominador = cadastrados
	}

	// Aritmética racional exata: sem float64 no caminho crítico (regra §4).
	nota := decimal.NewFromInt(int64(atingidos)).
		Div(decimal.NewFromInt(int64(denominador))).
		Mul(oraculoDez)

	arredondada := oraculoArredondar(nota)

	return oraculoResultadoNota{
		Nota:        &arredondada,
		Atingidos:   atingidos,
		Avaliados:   avaliados,
		Cadastrados: cadastrados,
	}
}

// --- media.go ---

// oraculoCriterioMedia define como a média anual é calculada (ADR-0009, RN-06).
type oraculoCriterioMedia string

const (
	// oraculoCriterioMediaExata usa a nota exata de cada período (atingidos/denominador*10)
	// e arredonda apenas ao final. É o padrão da escola.
	oraculoCriterioMediaExata oraculoCriterioMedia = "nota_exata"

	// oraculoCriterioMediaArredondada usa a nota já arredondada a 1 casa de cada período.
	oraculoCriterioMediaArredondada oraculoCriterioMedia = "nota_arredondada"
)

// oraculoSituacaoResultado é a situação final do aluno no ano (RN-08).
type oraculoSituacaoResultado string

const (
	oraculoSituacaoAprovado            oraculoSituacaoResultado = "aprovado"
	oraculoSituacaoReprovadoNota       oraculoSituacaoResultado = "reprovado_nota"
	oraculoSituacaoReprovadoFrequencia oraculoSituacaoResultado = "reprovado_frequencia"
	oraculoSituacaoEmCurso             oraculoSituacaoResultado = "em_curso"
	oraculoSituacaoSemDados            oraculoSituacaoResultado = "sem_dados"
)

// oraculoResultadoFinal é o resultado anual do aluno em uma disciplina (RN-08).
type oraculoResultadoFinal struct {
	Situacao   oraculoSituacaoResultado
	Nota       *decimal.Decimal // nil quando não há dados suficientes
	Frequencia *decimal.Decimal // nil quando não há dias letivos com chamada
}

// oraculoConfigResultado contém os parâmetros de aprovação da escola (RN-08).
type oraculoConfigResultado struct {
	NotaMinima decimal.Decimal // padrão 6,0
	FreqMinima decimal.Decimal // padrão 75,0 (percentual)
}

// oraculoCalcMedia calcula a média anual do aluno em uma disciplina (RN-06, ADR-0009).
//
// Regras:
//   - notas é um array com a nota de cada período, na ordem 1–4.
//   - Entrada nil em uma posição significa que o período não tem nota apurada:
//     ele não entra no numerador nem no divisor.
//   - Se todas as quatro posições forem nil, retorna nil (sem dados).
//   - O chamador é responsável por passar nota_exata ou nota (arredondada)
//     de acordo com o criterio — o pacote não acessa o banco.
//   - Quando criterio == oraculoCriterioMediaExata, a soma das exatas é dividida e
//     arredondada por oraculoArredondar() apenas ao final (CT-17).
//   - Quando criterio == oraculoCriterioMediaArredondada, os valores já chegam
//     arredondados e o resultado é arredondado pelo mesmo oraculoArredondar() (CT-18).
//   - Em ambos os casos a aritmética usa decimal.Decimal, nunca float64.
func oraculoCalcMedia(notas [4]*decimal.Decimal, _ oraculoCriterioMedia) *decimal.Decimal {
	var soma decimal.Decimal
	count := 0
	for _, n := range notas {
		if n == nil {
			continue
		}
		soma = soma.Add(*n)
		count++
	}
	if count == 0 {
		return nil
	}
	media := soma.Div(decimal.NewFromInt(int64(count)))
	arredondada := oraculoArredondar(media)
	return &arredondada
}

// oraculoCalcResultado determina a situação final do aluno no ano (RN-08).
//
// Regras (aplicadas nesta ordem):
//  1. periodosAbertos > 0  → oraculoSituacaoEmCurso  (ano não concluído)
//  2. mediaAnual == nil     → oraculoSituacaoSemDados (nenhum período com dados)
//  3. mediaAnual < NotaMinima → oraculoSituacaoReprovadoNota (CT-15)
//  4. frequencia != nil && frequencia < FreqMinima → oraculoSituacaoReprovadoFrequencia (CT-14)
//  5. caso contrário        → oraculoSituacaoAprovado
//
// frequencia nil (sem chamadas) não gera reprovação por frequência — a situação
// fica Aprovado ou EmCurso dependendo dos outros fatores. O painel de alertas
// sinaliza a ausência de chamadas separadamente (RF-ANA-05).
func oraculoCalcResultado(
	mediaAnual *decimal.Decimal,
	frequencia *decimal.Decimal,
	periodosAbertos int,
	config oraculoConfigResultado,
) oraculoResultadoFinal {
	r := oraculoResultadoFinal{
		Nota:       mediaAnual,
		Frequencia: frequencia,
	}

	if periodosAbertos > 0 {
		r.Situacao = oraculoSituacaoEmCurso
		return r
	}
	if mediaAnual == nil {
		r.Situacao = oraculoSituacaoSemDados
		return r
	}
	if mediaAnual.LessThan(config.NotaMinima) {
		r.Situacao = oraculoSituacaoReprovadoNota
		return r
	}
	if frequencia != nil && frequencia.LessThan(config.FreqMinima) {
		r.Situacao = oraculoSituacaoReprovadoFrequencia
		return r
	}
	r.Situacao = oraculoSituacaoAprovado
	return r
}

// ---------------------------------------------------------------------------
// 2. Adaptadores para o pacote atual (ÚNICA PARTE A ADAPTAR NAS T5/T6)
// ---------------------------------------------------------------------------
//
// Recebem as entradas nos tipos do oráculo, chamam o pacote calculo e devolvem
// o resultado nos tipos do oráculo. Nas T5/T6, troque apenas o corpo destas
// funções: monte o perfil Brasil, chame as funções novas e converta a saída.
// Não altere o oráculo, os geradores nem os testes.

// calcularNotaAtual chama o cálculo da nota por objetivos do pacote atual: as etapas 1
// e 2 (NotaDoPeriodo, M8 T5) com o perfil Brasil de teste e o critério do caso. A
// nota comparada com o oráculo é a exibida.
func calcularNotaAtual(objetivos []oraculoEstadoObjetivo, criterio oraculoCriterioDenominador) oraculoResultadoNota {
	objs := make([]calculo.EstadoObjetivo, len(objetivos))
	for i, o := range objetivos {
		objs[i] = calculo.EstadoObjetivo{Estado: o.Estado, Ativo: o.Ativo}
	}
	p := perfilBrasilDeTeste()
	p.Denominador = calculo.CriterioDenominador(criterio)
	pct, nota := calculo.NotaDoPeriodo(objs, p)
	r := oraculoResultadoNota{
		Atingidos:   pct.Atingidos,
		Avaliados:   pct.Avaliados,
		Cadastrados: pct.Cadastrados,
	}
	if nota != nil {
		r.Nota = &nota.Exibida
	}
	return r
}

// calcularMediaAtual chama o cálculo da média final do pacote atual (CalcMediaFinal, M8
// T6) com o perfil Brasil de teste. Cada nota vira um período de peso 1 com o critério
// de média do caso (achado da T2: o CalcMedia do M7 ignorava o critério). Com
// nota_exata, a nota do caso é a exata, e a exibida é ela arredondada a uma casa (como
// o oráculo faz); com nota_arredondada, a nota do caso já é a exibida. A média
// comparada com o oráculo é a exibida.
func calcularMediaAtual(notas [4]*decimal.Decimal, criterio oraculoCriterioMedia) *decimal.Decimal {
	periodos := make([]calculo.EntradaPeriodo, len(notas))
	for i, n := range notas {
		periodos[i] = calculo.EntradaPeriodo{Peso: decimal.NewFromInt(1), CriterioMedia: calculo.CriterioMedia(criterio)}
		if n == nil {
			continue
		}
		exibida := *n
		if criterio == oraculoCriterioMediaExata {
			exibida = oraculoArredondar(*n)
		}
		periodos[i].Nota = &calculo.Nota{Exata: n.Rat(), Exibida: exibida}
	}
	m := calculo.CalcMediaFinal(periodos, perfilBrasilDeTeste())
	if m == nil {
		return nil
	}
	return &m.Exibida
}

// calcularResultadoAtual chama o cálculo da situação final do pacote atual
// (ComporNotaFinal e CalcResultado, M8 T6) com o perfil Brasil de teste e a aprovação
// do caso. A média recebida é a exibida, e a base da aprovação do modelo Brasil é a
// exibida (D-42).
func calcularResultadoAtual(
	mediaAnual *decimal.Decimal,
	frequencia *decimal.Decimal,
	periodosAbertos int,
	config oraculoConfigResultado,
) oraculoResultadoFinal {
	p := perfilBrasilDeTeste()
	p.NotaAprovacao, p.FrequenciaMinima = config.NotaMinima, config.FreqMinima
	var calculada *calculo.MediaFinal
	if mediaAnual != nil {
		calculada = &calculo.MediaFinal{Exata: mediaAnual.Rat(), Exibida: *mediaAnual}
	}
	r := calculo.CalcResultado(calculo.ComporNotaFinal(calculada, nil, p), frequencia, periodosAbertos, p)
	return oraculoResultadoFinal{
		Situacao:   oraculoSituacaoResultado(r.Situacao),
		Nota:       r.Nota,
		Frequencia: r.Frequencia,
	}
}

// ---------------------------------------------------------------------------
// 3. Geradores de casos e testes de equivalência (intactos nas T5/T6)
// ---------------------------------------------------------------------------

// oraculoMaxObjetivos é o limite do espaço exaustivo da nota (contrato 12.2).
const oraculoMaxObjetivos = 60

// oraculoSemente fixa o gerador da média: o conjunto de casos é sempre o mesmo.
const oraculoSemente int64 = 20261113

// oraculoCasosMedia é o número de combinações de períodos (contrato 12.2).
const oraculoCasosMedia = 20000

// oraculoMaxFalhas limita o número de divergências relatadas antes de parar.
const oraculoMaxFalhas = 20

// oraculoConfigBrasil é a aprovação do modelo Brasil: nota 6,0 e frequência 75%.
var oraculoConfigBrasil = oraculoConfigResultado{
	NotaMinima: decimal.RequireFromString("6.0"),
	FreqMinima: decimal.RequireFromString("75.0"),
}

// oraculoMesmoDecimal compara dois decimais opcionais por valor (nil só é igual a nil).
func oraculoMesmoDecimal(a, b *decimal.Decimal) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

func oraculoFmt(d *decimal.Decimal) string {
	if d == nil {
		return "nil"
	}
	return d.String()
}

// oraculoObjetivos monta a lista de estados com exatamente `atingidos` A,
// `avaliados - atingidos` NA e `cadastrados - avaliados` NAV, todos ativos.
// Os estados são intercalados (A, NA, NAV em rodízio) para não depender da ordem.
func oraculoObjetivos(atingidos, avaliados, cadastrados int) []oraculoEstadoObjetivo {
	qtd := map[string]int{"A": atingidos, "NA": avaliados - atingidos, "NAV": cadastrados - avaliados}
	objs := make([]oraculoEstadoObjetivo, 0, cadastrados)
	for len(objs) < cadastrados {
		for _, e := range []string{"A", "NA", "NAV"} {
			if qtd[e] > 0 {
				objs = append(objs, oraculoEstadoObjetivo{Estado: e, Ativo: true})
				qtd[e]--
			}
		}
	}
	return objs
}

// TestEquivalenciaOraculoNota percorre todas as combinações
// 0 ≤ atingidos ≤ avaliados ≤ cadastrados ≤ 60, nos dois critérios de
// denominador, e exige do pacote atual a mesma nota (inclusive nula) e as
// mesmas contagens do oráculo do M7.
func TestEquivalenciaOraculoNota(t *testing.T) {
	criterios := []oraculoCriterioDenominador{oraculoCriterioCadastrados, oraculoCriterioAvaliados}
	casos, nulas, falhas := 0, 0, 0

	for cadastrados := 0; cadastrados <= oraculoMaxObjetivos; cadastrados++ {
		for avaliados := 0; avaliados <= cadastrados; avaliados++ {
			for atingidos := 0; atingidos <= avaliados; atingidos++ {
				objs := oraculoObjetivos(atingidos, avaliados, cadastrados)
				for _, criterio := range criterios {
					casos++
					esperado := oraculoCalcNota(objs, criterio)
					obtido := calcularNotaAtual(objs, criterio)
					if esperado.Nota == nil {
						nulas++
					}
					if esperado.Atingidos != atingidos || esperado.Avaliados != avaliados || esperado.Cadastrados != cadastrados {
						t.Fatalf("gerador inconsistente: pedido %d/%d/%d, oráculo contou %d/%d/%d",
							atingidos, avaliados, cadastrados, esperado.Atingidos, esperado.Avaliados, esperado.Cadastrados)
					}
					if !oraculoMesmoDecimal(esperado.Nota, obtido.Nota) ||
						esperado.Atingidos != obtido.Atingidos ||
						esperado.Avaliados != obtido.Avaliados ||
						esperado.Cadastrados != obtido.Cadastrados {
						falhas++
						t.Errorf("critério %s, A=%d avaliados=%d cadastrados=%d: oráculo nota=%s (%d/%d/%d), atual nota=%s (%d/%d/%d)",
							criterio, atingidos, avaliados, cadastrados,
							oraculoFmt(esperado.Nota), esperado.Atingidos, esperado.Avaliados, esperado.Cadastrados,
							oraculoFmt(obtido.Nota), obtido.Atingidos, obtido.Avaliados, obtido.Cadastrados)
						if falhas >= oraculoMaxFalhas {
							t.Fatalf("parando após %d divergências", falhas)
						}
					}
				}
			}
		}
	}

	// C(63,3) = 39.711 triplas por critério; nulas: avaliados = 0, isto é, 61 por critério.
	const triplas = 39711
	if casos != 2*triplas {
		t.Fatalf("espaço incompleto: %d casos, esperado %d", casos, 2*triplas)
	}
	if nulas != 2*(oraculoMaxObjetivos+1) {
		t.Fatalf("notas nulas: %d, esperado %d", nulas, 2*(oraculoMaxObjetivos+1))
	}
	t.Logf("%d casos de nota comparados (%d nulos)", casos, nulas)
}

// Bordas de nota e de frequência do modelo Brasil (aprovação 6,0 e 75%).
var (
	oraculoBordasNota = []string{
		"5.85", "5.9", "5.94", "5.9449", "5.945", "5.9499", "5.95", "5.9501",
		"5.99", "5.9999", "6", "6.0", "6.0001", "6.04", "6.05", "6.1", "6.15",
		"0", "10",
	}
	oraculoBordasFrequencia = []string{
		"74.9", "74.94", "74.95", "74.99", "75", "75.0", "75.01", "75.05", "75.1",
		"0", "100",
	}
)

// oraculoCasoMedia é uma combinação de quatro períodos e da frequência anual.
type oraculoCasoMedia struct {
	exatas          [4]*decimal.Decimal // nota exata de cada período (nil = sem nota)
	arredondadas    [4]*decimal.Decimal // a mesma nota arredondada a 1 casa
	frequencia      *decimal.Decimal
	periodosAbertos int
}

func oraculoDecimalDe(s string) *decimal.Decimal {
	d := decimal.RequireFromString(s)
	return &d
}

// oraculoNotaExataAleatoria sorteia uma nota exata: borda de 6,0, fração
// atingidos/cadastrados × 10 (como a nota exata da RN-02) ou valor com 4 casas
// (como a coluna nota_exata numeric(10,4) do fechamento).
func oraculoNotaExataAleatoria(r *rand.Rand) *decimal.Decimal {
	switch p := r.Intn(10); {
	case p < 4:
		return oraculoDecimalDe(oraculoBordasNota[r.Intn(len(oraculoBordasNota))])
	case p < 7:
		c := 1 + r.Intn(oraculoMaxObjetivos)
		a := r.Intn(c + 1)
		d := decimal.NewFromInt(int64(a)).Div(decimal.NewFromInt(int64(c))).Mul(oraculoDez)
		return &d
	default:
		d := decimal.New(int64(r.Intn(100001)), -4)
		return &d
	}
}

// oraculoFrequenciaAleatoria sorteia a frequência: nula, borda de 75% ou valor com 1 casa.
func oraculoFrequenciaAleatoria(r *rand.Rand) *decimal.Decimal {
	switch p := r.Intn(20); {
	case p < 3:
		return nil
	case p < 13:
		return oraculoDecimalDe(oraculoBordasFrequencia[r.Intn(len(oraculoBordasFrequencia))])
	default:
		d := decimal.New(int64(r.Intn(1001)), -1)
		return &d
	}
}

// oraculoGerarCasosMedia gera os casos da média com semente fixa.
func oraculoGerarCasosMedia() []oraculoCasoMedia {
	r := rand.New(rand.NewSource(oraculoSemente))
	casos := make([]oraculoCasoMedia, oraculoCasosMedia)
	for i := range casos {
		var c oraculoCasoMedia
		for p := 0; p < 4; p++ {
			if r.Intn(5) == 0 { // 20% dos períodos sem nota
				continue
			}
			exata := oraculoNotaExataAleatoria(r)
			arred := oraculoArredondar(*exata)
			c.exatas[p] = exata
			c.arredondadas[p] = &arred
		}
		c.frequencia = oraculoFrequenciaAleatoria(r)
		if r.Intn(5) == 0 { // 20% com o ano em curso
			c.periodosAbertos = 1 + r.Intn(4)
		}
		casos[i] = c
	}
	return casos
}

// TestEquivalenciaOraculoMedia compara 20.000 combinações de quatro períodos
// (com nota ou nulos), nos dois critérios de média, com notas e frequências
// concentradas nas bordas de 6,0 e 75%. Exige do pacote atual a mesma média e
// o mesmo resultado (situação, nota e frequência) do oráculo do M7.
func TestEquivalenciaOraculoMedia(t *testing.T) {
	casos := oraculoGerarCasosMedia()
	criterios := []oraculoCriterioMedia{oraculoCriterioMediaExata, oraculoCriterioMediaArredondada}
	situacoes := map[oraculoSituacaoResultado]int{}
	media59, media60, freq749, freq750 := 0, 0, 0, 0
	seis, cincoNove := decimal.RequireFromString("6.0"), decimal.RequireFromString("5.9")
	f749, f750 := decimal.RequireFromString("74.9"), decimal.RequireFromString("75.0")
	comparacoes, falhas := 0, 0

	for i, c := range casos {
		for _, criterio := range criterios {
			notas := c.exatas
			if criterio == oraculoCriterioMediaArredondada {
				notas = c.arredondadas
			}
			comparacoes++

			mediaEsperada := oraculoCalcMedia(notas, criterio)
			mediaObtida := calcularMediaAtual(notas, criterio)
			resEsperado := oraculoCalcResultado(mediaEsperada, c.frequencia, c.periodosAbertos, oraculoConfigBrasil)
			resObtido := calcularResultadoAtual(mediaObtida, c.frequencia, c.periodosAbertos, oraculoConfigBrasil)

			situacoes[resEsperado.Situacao]++
			if c.periodosAbertos == 0 && mediaEsperada != nil {
				switch {
				case mediaEsperada.Equal(seis):
					media60++
				case mediaEsperada.Equal(cincoNove):
					media59++
				}
				if c.frequencia != nil && c.frequencia.Equal(f749) {
					freq749++
				}
				if c.frequencia != nil && c.frequencia.Equal(f750) {
					freq750++
				}
			}

			if !oraculoMesmoDecimal(mediaEsperada, mediaObtida) ||
				resEsperado.Situacao != resObtido.Situacao ||
				!oraculoMesmoDecimal(resEsperado.Nota, resObtido.Nota) ||
				!oraculoMesmoDecimal(resEsperado.Frequencia, resObtido.Frequencia) {
				falhas++
				t.Errorf("caso %d, critério %s, notas=%s, freq=%s, abertos=%d: oráculo média=%s %s, atual média=%s %s",
					i, criterio, oraculoFmtNotas(notas), oraculoFmt(c.frequencia), c.periodosAbertos,
					oraculoFmt(mediaEsperada), resEsperado.Situacao, oraculoFmt(mediaObtida), resObtido.Situacao)
				if falhas >= oraculoMaxFalhas {
					t.Fatalf("parando após %d divergências", falhas)
				}
			}
		}
	}

	if comparacoes != 2*oraculoCasosMedia {
		t.Fatalf("comparações: %d, esperado %d", comparacoes, 2*oraculoCasosMedia)
	}
	// O gerador precisa exercitar todas as situações e as bordas de 6,0 e 75%.
	for _, s := range []oraculoSituacaoResultado{
		oraculoSituacaoAprovado, oraculoSituacaoReprovadoNota, oraculoSituacaoReprovadoFrequencia,
		oraculoSituacaoEmCurso, oraculoSituacaoSemDados,
	} {
		if situacoes[s] == 0 {
			t.Errorf("o gerador não produziu nenhum caso com situação %s", s)
		}
	}
	if media59 == 0 || media60 == 0 || freq749 == 0 || freq750 == 0 {
		t.Errorf("bordas pouco exercitadas: média 5,9=%d, 6,0=%d; frequência 74,9=%d, 75,0=%d",
			media59, media60, freq749, freq750)
	}
	t.Logf("%d comparações de média; situações %v; média 5,9=%d, 6,0=%d; frequência 74,9=%d, 75,0=%d",
		comparacoes, situacoes, media59, media60, freq749, freq750)
}

func oraculoFmtNotas(notas [4]*decimal.Decimal) string {
	return fmt.Sprintf("[%s %s %s %s]", oraculoFmt(notas[0]), oraculoFmt(notas[1]), oraculoFmt(notas[2]), oraculoFmt(notas[3]))
}
