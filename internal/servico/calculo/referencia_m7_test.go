package calculo_test

import (
	"math/big"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// Referência do M7 (depois da D-63) para os testes de equivalência do modelo Brasil. Depois da T10 o
// pacote calculo não traz mais as funções do M7 (CalcNota, CalcMedia, CalcMediaAnual, CalcResultadoM7,
// RazaoExata): a referência fica aqui, nos testes, e se apoia no oráculo congelado (oraculo_m7_test.go,
// cópia literal do M7) para a nota, a média de notas arredondadas e o resultado. Só a média pela fração
// exata (D-63) é refeita aqui, em poucas linhas de aritmética racional, porque o oráculo é anterior a ela.

func rat(a, b int64) *big.Rat { return big.NewRat(a, b) }

// referenciaNota é o CalcNota do M7: a nota exibida (nil sem avaliado) e as contagens.
func referenciaNota(obj []calculo.EstadoObjetivo, crit calculo.CriterioDenominador) (nota *decimal.Decimal, atingidos, avaliados, cadastrados int) {
	os := make([]oraculoEstadoObjetivo, len(obj))
	for i, o := range obj {
		os[i] = oraculoEstadoObjetivo{Estado: o.Estado, Ativo: o.Ativo}
	}
	r := oraculoCalcNota(os, oraculoCriterioDenominador(crit))
	return r.Nota, r.Atingidos, r.Avaliados, r.Cadastrados
}

// referenciaRazao é a fração exata de um período, atingidos ÷ denominador × 10, sem arredondar (D-63).
// nil quando avaliados == 0.
func referenciaRazao(atingidos, avaliados, cadastrados int, crit calculo.CriterioDenominador) *big.Rat {
	if avaliados == 0 {
		return nil
	}
	denominador := cadastrados
	if crit == calculo.CriterioAvaliados {
		denominador = avaliados
	}
	return big.NewRat(int64(atingidos)*10, int64(denominador))
}

// referenciaMediaAnual é a média anual do M7 depois da D-63: com nota_arredondada, a média das notas
// exibidas (oráculo); com nota_exata, a média das frações exatas, arredondada uma vez no fim.
func referenciaMediaAnual(notas [4]*decimal.Decimal, razoes [4]*big.Rat, crit calculo.CriterioMedia) *decimal.Decimal {
	if crit == calculo.CriterioMediaArredondada {
		return oraculoCalcMedia(notas, "")
	}
	soma := new(big.Rat)
	n := 0
	for _, r := range razoes {
		if r != nil {
			soma.Add(soma, r)
			n++
		}
	}
	if n == 0 {
		return nil
	}
	media := calculo.ArredondarRacional(soma.Quo(soma, big.NewRat(int64(n), 1)), 1)
	return &media
}

// referenciaResultado é o CalcResultado do M7 com a aprovação de 6,0 e a frequência mínima de 75,0.
func referenciaResultado(media, freq *decimal.Decimal, abertos int) calculo.ResultadoFinal {
	r := oraculoCalcResultado(media, freq, abertos, oraculoConfigResultado{NotaMinima: dec("6.0"), FreqMinima: dec("75.0")})
	return calculo.ResultadoFinal{Situacao: calculo.SituacaoResultado(r.Situacao), Nota: r.Nota, Frequencia: r.Frequencia}
}

// D-63: arredondamento de uma fração exata, meia unidade para cima, 1 casa.
func TestD63_ArredondarRacional(t *testing.T) {
	casos := []struct {
		r        *big.Rat
		esperado string
	}{
		{rat(25, 4), "6.3"},          // 6,25 exato → para cima
		{rat(624999, 100000), "6.2"}, // 6,24999
		{rat(140, 19), "7.4"},        // CT-11: 7,3684…
		{rat(180, 33), "5.5"},        // CT-01: 5,4545…
		{rat(0, 1), "0"},
		{rat(10, 1), "10"},
		{rat(119, 20), "6"}, // 5,95 → 6,0
	}
	for _, c := range casos {
		got := calculo.ArredondarRacional(c.r, 1)
		if !got.Equal(decimal.RequireFromString(c.esperado)) {
			t.Errorf("%s: esperado %s, obteve %s", c.r.RatString(), c.esperado, got)
		}
	}
}

// TestReferenciaM7ConfereComOsExemplosDaDecisao: a referência refaz os exemplos da D-63 (15/53 e 39/43:
// 5,9 e não 6,0; o 6,0 vinha da exata de 4 casas) e os CT-11 e CT-01, para que os testes de equivalência
// que a usam não comparem o pacote com uma referência errada.
func TestReferenciaM7ConfereComOsExemplosDaDecisao(t *testing.T) {
	razoes := [4]*big.Rat{referenciaRazao(15, 53, 53, calculo.CriterioCadastrados), referenciaRazao(39, 43, 43, calculo.CriterioCadastrados)}
	if m := referenciaMediaAnual([4]*decimal.Decimal{}, razoes, calculo.CriterioMediaExata); m == nil || m.String() != "5.9" {
		t.Errorf("média de 15/53 e 39/43 pela fração exata = %v, esperava 5,9", m)
	}
	if n, at, av, cad := referenciaNota(objetivos(14, 5, 0), calculo.CriterioCadastrados); n == nil || n.String() != "7.4" || at != 14 || av != 19 || cad != 19 {
		t.Errorf("CT-11: %v %d/%d/%d", n, at, av, cad)
	}
	if r := referenciaRazao(0, 0, 5, calculo.CriterioCadastrados); r != nil {
		t.Errorf("sem avaliado não há razão: %v", r)
	}
	if r := referenciaRazao(2, 4, 10, calculo.CriterioAvaliados); r.Cmp(big.NewRat(5, 1)) != 0 {
		t.Errorf("2 de 4 avaliados = %v", r)
	}
	if res := referenciaResultado(ptr("5.9"), ptr("90"), 0); res.Situacao != calculo.SituacaoReprovadoNota {
		t.Errorf("5,9 reprova: %s", res.Situacao)
	}
	notas := [4]*decimal.Decimal{ptr("6.0"), ptr("7.0")}
	if m := referenciaMediaAnual(notas, [4]*big.Rat{}, calculo.CriterioMediaArredondada); m == nil || m.String() != "6.5" {
		t.Errorf("média das notas arredondadas = %v, esperava 6,5", m)
	}
}
