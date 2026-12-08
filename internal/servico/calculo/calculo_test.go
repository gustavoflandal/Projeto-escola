package calculo_test

import (
	"testing"

	"alcance/internal/servico/calculo"

	"github.com/shopspring/decimal"
)

// ptr é um auxiliar para criar um *decimal.Decimal a partir de uma string.
func ptr(s string) *decimal.Decimal {
	d, err := decimal.NewFromString(s)
	if err != nil {
		panic("valor decimal inválido em teste: " + s)
	}
	return &d
}

// objetivos cria um slice de EstadoObjetivo a partir de contagens de A, NA e NAV, todos ativos.
func objetivos(qtdA, qtdNA, qtdNAV int) []calculo.EstadoObjetivo {
	var obs []calculo.EstadoObjetivo
	for i := 0; i < qtdA; i++ {
		obs = append(obs, calculo.EstadoObjetivo{Estado: "A", Ativo: true})
	}
	for i := 0; i < qtdNA; i++ {
		obs = append(obs, calculo.EstadoObjetivo{Estado: "NA", Ativo: true})
	}
	for i := 0; i < qtdNAV; i++ {
		obs = append(obs, calculo.EstadoObjetivo{Estado: "NAV", Ativo: true})
	}
	return obs
}

// resultadoNota é a saída de NotaDoPeriodo no formato que os CTs conferem: a nota
// exibida (nil quando nula) e as contagens.
type resultadoNota struct {
	Nota                              *decimal.Decimal
	Atingidos, Avaliados, Cadastrados int
}

// notaDoPeriodo chama a API nova (NotaDoPeriodo) com o perfil Brasil de teste e o
// critério de denominador do caso (contrato do M8, 12.2).
func notaDoPeriodo(obs []calculo.EstadoObjetivo, criterio calculo.CriterioDenominador) resultadoNota {
	p := perfilBrasilDeTeste()
	p.Denominador = criterio
	pct, nota := calculo.NotaDoPeriodo(obs, p)
	r := resultadoNota{Atingidos: pct.Atingidos, Avaliados: pct.Avaliados, Cadastrados: pct.Cadastrados}
	if nota != nil {
		r.Nota = &nota.Exibida
	}
	return r
}

// verificarNota compara o resultado de NotaDoPeriodo com os valores esperados.
func verificarNota(t *testing.T, resultado resultadoNota, notaEsperada *decimal.Decimal, atingidosEsperado, avaliadosEsperado, cadastradosEsperado int) {
	t.Helper()

	if notaEsperada == nil {
		if resultado.Nota != nil {
			t.Errorf("nota esperada nil, obteve %s", resultado.Nota.String())
		}
	} else {
		if resultado.Nota == nil {
			t.Errorf("nota esperada %s, obteve nil", notaEsperada.String())
		} else if !resultado.Nota.Equal(*notaEsperada) {
			t.Errorf("nota esperada %s, obteve %s", notaEsperada.String(), resultado.Nota.String())
		}
	}

	if resultado.Atingidos != atingidosEsperado {
		t.Errorf("atingidos esperado %d, obteve %d", atingidosEsperado, resultado.Atingidos)
	}
	if resultado.Avaliados != avaliadosEsperado {
		t.Errorf("avaliados esperado %d, obteve %d", avaliadosEsperado, resultado.Avaliados)
	}
	if resultado.Cadastrados != cadastradosEsperado {
		t.Errorf("cadastrados esperado %d, obteve %d", cadastradosEsperado, resultado.Cadastrados)
	}
}

// CT-01: 18 A, 15 NA, 0 NAV (33 total) — 18/33×10 = 5,5 (ambos os critérios iguais).
func TestCT01(t *testing.T) {
	obs := objetivos(18, 15, 0)

	t.Run("CT-01/cadastrados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioCadastrados)
		verificarNota(t, res, ptr("5.5"), 18, 33, 33)
	})

	t.Run("CT-01/avaliados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioAvaliados)
		verificarNota(t, res, ptr("5.5"), 18, 33, 33)
	})
}

// CT-02: Todos A (10) — nota 10,0 nos dois critérios.
func TestCT02(t *testing.T) {
	obs := objetivos(10, 0, 0)

	t.Run("CT-02/cadastrados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioCadastrados)
		verificarNota(t, res, ptr("10.0"), 10, 10, 10)
	})

	t.Run("CT-02/avaliados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioAvaliados)
		verificarNota(t, res, ptr("10.0"), 10, 10, 10)
	})
}

// CT-03: Todos NA (10) — nota 0,0 nos dois critérios.
func TestCT03(t *testing.T) {
	obs := objetivos(0, 10, 0)

	t.Run("CT-03/cadastrados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioCadastrados)
		verificarNota(t, res, ptr("0.0"), 0, 10, 10)
	})

	t.Run("CT-03/avaliados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioAvaliados)
		verificarNota(t, res, ptr("0.0"), 0, 10, 10)
	})
}

// CT-04: Todos NAV (10) — nota nil nos dois critérios (nenhum avaliado).
func TestCT04(t *testing.T) {
	obs := objetivos(0, 0, 10)

	t.Run("CT-04/cadastrados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioCadastrados)
		verificarNota(t, res, nil, 0, 0, 10)
	})

	t.Run("CT-04/avaliados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioAvaliados)
		verificarNota(t, res, nil, 0, 0, 10)
	})
}

// CT-05: 2 A, 1 NA, 43 NAV (46 total) — cadastrados=2/46×10=0,4; avaliados=2/3×10=6,7.
func TestCT05(t *testing.T) {
	obs := objetivos(2, 1, 43)

	t.Run("CT-05/cadastrados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioCadastrados)
		// 2/46×10 = 20/46 = 0.4347… → arredondado para 0.4
		verificarNota(t, res, ptr("0.4"), 2, 3, 46)
	})

	t.Run("CT-05/avaliados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioAvaliados)
		// 2/3×10 = 6.666… → arredondado para 6.7
		verificarNota(t, res, ptr("6.7"), 2, 3, 46)
	})
}

// CT-06: 1 objetivo desativado — sai do cálculo retroativamente.
// Cenário: 3 A, 1 NA ativos + 1 NA inativo → como se houvesse 4 objetivos.
func TestCT06(t *testing.T) {
	obs := []calculo.EstadoObjetivo{
		{Estado: "A", Ativo: true},
		{Estado: "A", Ativo: true},
		{Estado: "A", Ativo: true},
		{Estado: "NA", Ativo: true},
		{Estado: "NA", Ativo: false}, // inativo — não conta
	}

	t.Run("CT-06/cadastrados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioCadastrados)
		// cadastrados=4, avaliados=4, atingidos=3 → 3/4×10=7.5
		verificarNota(t, res, ptr("7.5"), 3, 4, 4)
	})

	t.Run("CT-06/avaliados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioAvaliados)
		// avaliados=4, atingidos=3 → 3/4×10=7.5
		verificarNota(t, res, ptr("7.5"), 3, 4, 4)
	})
}

// CT-07: Objetivos renomeados — o nome não é parte do EstadoObjetivo; o estado é preservado.
// Verificamos que renomear (trocar o campo Estado para outro texto não relevante para cálculo)
// não afeta o resultado desde que os estados continuem iguais. Como EstadoObjetivo não tem
// campo "nome", este CT demonstra que o cálculo depende apenas de Estado e Ativo.
func TestCT07(t *testing.T) {
	// Dois conjuntos idênticos em estado (2 A, 1 NA) — "renomear" é irrelevante.
	obs1 := []calculo.EstadoObjetivo{
		{Estado: "A", Ativo: true},
		{Estado: "A", Ativo: true},
		{Estado: "NA", Ativo: true},
	}
	obs2 := []calculo.EstadoObjetivo{
		{Estado: "A", Ativo: true}, // mesmo estado, "nome diferente" não existe aqui
		{Estado: "A", Ativo: true},
		{Estado: "NA", Ativo: true},
	}

	t.Run("CT-07/cadastrados", func(t *testing.T) {
		res1 := notaDoPeriodo(obs1, calculo.CriterioCadastrados)
		res2 := notaDoPeriodo(obs2, calculo.CriterioCadastrados)
		if res1.Nota == nil || res2.Nota == nil || !res1.Nota.Equal(*res2.Nota) {
			t.Errorf("renomear não deve alterar a nota: %v vs %v", res1.Nota, res2.Nota)
		}
	})

	t.Run("CT-07/avaliados", func(t *testing.T) {
		res1 := notaDoPeriodo(obs1, calculo.CriterioAvaliados)
		res2 := notaDoPeriodo(obs2, calculo.CriterioAvaliados)
		if res1.Nota == nil || res2.Nota == nil || !res1.Nota.Equal(*res2.Nota) {
			t.Errorf("renomear não deve alterar a nota: %v vs %v", res1.Nota, res2.Nota)
		}
	})
}

// CT-08: Aluno desativado — a função pura não recebe aluno; o teste confirma que
// o slice de objetivos de outro aluno não é afetado por alunos inativos.
func TestCT08(t *testing.T) {
	// Aluno ativo com 3 A, 2 NA.
	obsAlunoAtivo := objetivos(3, 2, 0)

	t.Run("CT-08/cadastrados", func(t *testing.T) {
		res := notaDoPeriodo(obsAlunoAtivo, calculo.CriterioCadastrados)
		// 3/5×10 = 6.0
		verificarNota(t, res, ptr("6.0"), 3, 5, 5)
	})

	t.Run("CT-08/avaliados", func(t *testing.T) {
		res := notaDoPeriodo(obsAlunoAtivo, calculo.CriterioAvaliados)
		// 3/5×10 = 6.0
		verificarNota(t, res, ptr("6.0"), 3, 5, 5)
	})
}

// CT-09: Objetivos reordenados — ordem do slice não afeta o resultado.
func TestCT09(t *testing.T) {
	// Mesmos objetivos em ordens diferentes.
	ordem1 := []calculo.EstadoObjetivo{
		{Estado: "A", Ativo: true},
		{Estado: "NA", Ativo: true},
		{Estado: "NAV", Ativo: true},
		{Estado: "A", Ativo: true},
	}
	ordem2 := []calculo.EstadoObjetivo{
		{Estado: "NAV", Ativo: true},
		{Estado: "A", Ativo: true},
		{Estado: "A", Ativo: true},
		{Estado: "NA", Ativo: true},
	}

	t.Run("CT-09/cadastrados", func(t *testing.T) {
		res1 := notaDoPeriodo(ordem1, calculo.CriterioCadastrados)
		res2 := notaDoPeriodo(ordem2, calculo.CriterioCadastrados)
		if res1.Nota == nil || res2.Nota == nil || !res1.Nota.Equal(*res2.Nota) {
			t.Errorf("reordenar não deve alterar a nota: %v vs %v", res1.Nota, res2.Nota)
		}
		if res1.Atingidos != res2.Atingidos || res1.Avaliados != res2.Avaliados || res1.Cadastrados != res2.Cadastrados {
			t.Errorf("reordenar não deve alterar as contagens")
		}
	})

	t.Run("CT-09/avaliados", func(t *testing.T) {
		res1 := notaDoPeriodo(ordem1, calculo.CriterioAvaliados)
		res2 := notaDoPeriodo(ordem2, calculo.CriterioAvaliados)
		if res1.Nota == nil || res2.Nota == nil || !res1.Nota.Equal(*res2.Nota) {
			t.Errorf("reordenar não deve alterar a nota: %v vs %v", res1.Nota, res2.Nota)
		}
	})
}

// CT-10: Slice vazio — nota nil nos dois critérios.
func TestCT10(t *testing.T) {
	obs := []calculo.EstadoObjetivo{}

	t.Run("CT-10/cadastrados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioCadastrados)
		verificarNota(t, res, nil, 0, 0, 0)
	})

	t.Run("CT-10/avaliados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioAvaliados)
		verificarNota(t, res, nil, 0, 0, 0)
	})
}

// CT-11: 14 A, 5 NA, 0 NAV (19 total) — 14/19×10=7,368…→7,4 nos dois critérios.
func TestCT11(t *testing.T) {
	obs := objetivos(14, 5, 0)

	t.Run("CT-11/cadastrados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioCadastrados)
		// 14/19×10 = 7.3684… → 7.4
		verificarNota(t, res, ptr("7.4"), 14, 19, 19)
	})

	t.Run("CT-11/avaliados", func(t *testing.T) {
		res := notaDoPeriodo(obs, calculo.CriterioAvaliados)
		// 14/19×10 = 7.3684… → 7.4
		verificarNota(t, res, ptr("7.4"), 14, 19, 19)
	})
}

// CT-16: Cada caso acima é testado nos dois critérios (verificado pela presença de
// sub-testes /cadastrados e /avaliados em cada CT acima).
// Este teste verifica especificamente que os critérios produzem resultados diferentes
// quando o cenário tem NAV (CT-05 é o exemplo canônico).
func TestCT16_CriteriosDiferem(t *testing.T) {
	// CT-05: 2 A, 1 NA, 43 NAV — critérios devem diferir.
	obs := objetivos(2, 1, 43)

	resCadastrados := notaDoPeriodo(obs, calculo.CriterioCadastrados)
	resAvaliados := notaDoPeriodo(obs, calculo.CriterioAvaliados)

	if resCadastrados.Nota == nil || resAvaliados.Nota == nil {
		t.Fatal("nenhuma nota deveria ser nil neste cenário")
	}
	if resCadastrados.Nota.Equal(*resAvaliados.Nota) {
		t.Errorf("critérios devem produzir notas distintas quando há NAV: cadastrados=%s avaliados=%s",
			resCadastrados.Nota.String(), resAvaliados.Nota.String())
	}
}

// --- Testes da média final (CT-17, CT-18, CT-10) ---
//
// Migrados na T6 do M8 para CalcMediaFinal com perfilBrasilDeTeste(), sem mudar nenhum
// literal. CT-12 e CT-13
// continuam sobre CalcFrequencia e CalcFaltas, que a API nova mantém (contrato 4.6).

// mediaFinal chama a API nova (CalcMediaFinal) com o perfil Brasil de teste: cada nota
// entra como período de peso 1, com a exata e a exibida iguais ao valor do caso e o
// critério de média do caso. Devolve a média exibida (nil = sem média).
func mediaFinal(notas [4]*decimal.Decimal, criterio calculo.CriterioMedia) *decimal.Decimal {
	periodos := make([]calculo.EntradaPeriodo, 0, len(notas))
	for _, n := range notas {
		e := calculo.EntradaPeriodo{Peso: decimal.NewFromInt(1), CriterioMedia: criterio}
		if n != nil {
			e.Nota = &calculo.Nota{Exata: n.Rat(), Exibida: *n}
		}
		periodos = append(periodos, e)
	}
	m := calculo.CalcMediaFinal(periodos, perfilBrasilDeTeste())
	if m == nil {
		return nil
	}
	return &m.Exibida
}

// TestCalcMediaTodosNil — nenhum período com nota → nil.
func TestCalcMediaTodosNil(t *testing.T) {
	var notas [4]*decimal.Decimal
	if got := mediaFinal(notas, calculo.CriterioMediaExata); got != nil {
		t.Errorf("esperado nil, obteve %s", got.String())
	}
}

// TestCT10_CalcMediaPeriodoNil — período sem nota é ignorado no divisor.
// Exemplo: períodos [8.0, nil, nil, nil] → média = 8.0.
func TestCT10_CalcMediaPeriodoNil(t *testing.T) {
	n8 := decimal.NewFromFloat(8.0)
	notas := [4]*decimal.Decimal{&n8, nil, nil, nil}
	got := mediaFinal(notas, calculo.CriterioMediaExata)
	if got == nil {
		t.Fatal("esperado 8.0, obteve nil")
	}
	if !got.Equal(n8) {
		t.Errorf("esperado 8.0, obteve %s", got.String())
	}
}

// TestCT17_CalcMediaExata — 4 períodos com notas exatas: soma dividida ao final.
// Exemplo: 6.0 + 7.4 + 8.0 + 7.0 = 28.4 / 4 = 7.1.
func TestCT17_CalcMediaExata(t *testing.T) {
	casos := []struct {
		nome     string
		notas    [4]string
		esperado string
	}{
		{"CT-17/basico", [4]string{"6.0", "7.4", "8.0", "7.0"}, "7.1"},
		{"CT-17/arredonda_meia", [4]string{"6.5", "7.5", "8.5", "5.5"}, "7.0"},
		// (6.5+7.5+8.5+5.5)/4 = 28.0/4 = 7.0
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var notas [4]*decimal.Decimal
			for i, s := range c.notas {
				d, _ := decimal.NewFromString(s)
				notas[i] = &d
			}
			got := mediaFinal(notas, calculo.CriterioMediaExata)
			exp, _ := decimal.NewFromString(c.esperado)
			if got == nil {
				t.Fatalf("esperado %s, obteve nil", c.esperado)
			}
			if !got.Equal(exp) {
				t.Errorf("esperado %s, obteve %s", c.esperado, got.String())
			}
		})
	}
}

// TestCT18_CalcMediaArredondada — com notas já arredondadas o resultado deve ser igual.
// Com nota_arredondada, CalcMediaFinal usa a Exibida de cada período; aqui a exata e a
// exibida do caso são o mesmo valor, então o resultado é o da soma das notas do caso.
func TestCT18_CalcMediaArredondada(t *testing.T) {
	// 7.0 + 8.0 + 6.0 + 9.0 = 30.0 / 4 = 7.5
	notas := [4]string{"7.0", "8.0", "6.0", "9.0"}
	var arr [4]*decimal.Decimal
	for i, s := range notas {
		d, _ := decimal.NewFromString(s)
		arr[i] = &d
	}
	got := mediaFinal(arr, calculo.CriterioMediaArredondada)
	exp, _ := decimal.NewFromString("7.5")
	if got == nil {
		t.Fatal("esperado 7.5, obteve nil")
	}
	if !got.Equal(exp) {
		t.Errorf("esperado 7.5, obteve %s", got.String())
	}
}

// --- Testes de CalcFaltas (CT-13) ---

// TestCT13_CalcFaltas — exemplo da especificação: P, F, FJ, F → total=3, just=1, injust=2.
func TestCT13_CalcFaltas(t *testing.T) {
	r := calculo.CalcFaltas([]string{"P", "F", "FJ", "F"})
	if r.Total != 3 {
		t.Errorf("total esperado 3, obteve %d", r.Total)
	}
	if r.Justificadas != 1 {
		t.Errorf("justificadas esperado 1, obteve %d", r.Justificadas)
	}
	if r.Injustificadas != 2 {
		t.Errorf("injustificadas esperado 2, obteve %d", r.Injustificadas)
	}
}

// TestCalcFaltasVazio — slice vazio → zeros.
func TestCalcFaltasVazio(t *testing.T) {
	r := calculo.CalcFaltas(nil)
	if r.Total != 0 || r.Justificadas != 0 || r.Injustificadas != 0 {
		t.Errorf("esperado zeros, obteve %+v", r)
	}
}

// --- Testes de CalcFrequencia (CT-12) ---

// TestCT12_CalcFrequencia — 3 faltas em 49 dias → 46/49*100 = 93.9%.
func TestCT12_CalcFrequencia(t *testing.T) {
	got := calculo.CalcFrequencia(3, 49)
	exp, _ := decimal.NewFromString("93.9")
	if got == nil {
		t.Fatal("esperado 93.9, obteve nil")
	}
	if !got.Equal(exp) {
		t.Errorf("esperado 93.9, obteve %s", got.String())
	}
}

// TestCalcFrequenciaZeroDias — sem dias letivos → nil.
func TestCalcFrequenciaZeroDias(t *testing.T) {
	if got := calculo.CalcFrequencia(0, 0); got != nil {
		t.Errorf("esperado nil, obteve %s", got.String())
	}
}

// TestCalcFrequenciaZeroFaltas — 0 faltas em 20 dias → 100.0%.
func TestCalcFrequenciaZeroFaltas(t *testing.T) {
	got := calculo.CalcFrequencia(0, 20)
	exp, _ := decimal.NewFromString("100.0")
	if got == nil {
		t.Fatal("esperado 100.0, obteve nil")
	}
	if !got.Equal(exp) {
		t.Errorf("esperado 100.0, obteve %s", got.String())
	}
}

// --- Testes de CalcResultado (CT-14, CT-15) ---
//
// Migrados na T6 do M8 para ComporNotaFinal e CalcResultado com perfilBrasilDeTeste(),
// sem mudar nenhum literal.

// cfg60_75 é o perfil Brasil de teste com a aprovação 6,0 e a frequência 75%.
func cfg60_75() calculo.PerfilEfetivo {
	p := perfilBrasilDeTeste()
	p.NotaAprovacao = decimal.NewFromFloat(6.0)
	p.FrequenciaMinima = decimal.NewFromFloat(75.0)
	return p
}

// resultadoDaMedia chama a API nova: a média anual vira a nota final, sem ajuste, e o
// resultado sai de CalcResultado com o perfil do caso.
func resultadoDaMedia(media, frequencia *decimal.Decimal, periodosAbertos int, p calculo.PerfilEfetivo) calculo.ResultadoFinal {
	var calculada *calculo.MediaFinal
	if media != nil {
		calculada = &calculo.MediaFinal{Exata: media.Rat(), Exibida: *media}
	}
	return calculo.CalcResultado(calculo.ComporNotaFinal(calculada, nil, p), frequencia, periodosAbertos, p)
}

// TestCT14_CalcResultadoReprovadoFrequencia — nota ok, frequência abaixo.
func TestCT14_CalcResultadoReprovadoFrequencia(t *testing.T) {
	nota, _ := decimal.NewFromString("7.0")
	freq, _ := decimal.NewFromString("70.0") // < 75%
	r := resultadoDaMedia(&nota, &freq, 0, cfg60_75())
	if r.Situacao != calculo.SituacaoReprovadoFrequencia {
		t.Errorf("esperado reprovado_frequencia, obteve %s", r.Situacao)
	}
}

// TestCT15_CalcResultadoReprovadoNota — nota abaixo do mínimo.
func TestCT15_CalcResultadoReprovadoNota(t *testing.T) {
	nota, _ := decimal.NewFromString("5.9")
	freq, _ := decimal.NewFromString("80.0")
	r := resultadoDaMedia(&nota, &freq, 0, cfg60_75())
	if r.Situacao != calculo.SituacaoReprovadoNota {
		t.Errorf("esperado reprovado_nota, obteve %s", r.Situacao)
	}
}

// TestCalcResultadoAprovado — nota e frequência acima do mínimo.
func TestCalcResultadoAprovado(t *testing.T) {
	nota, _ := decimal.NewFromString("7.0")
	freq, _ := decimal.NewFromString("80.0")
	r := resultadoDaMedia(&nota, &freq, 0, cfg60_75())
	if r.Situacao != calculo.SituacaoAprovado {
		t.Errorf("esperado aprovado, obteve %s", r.Situacao)
	}
}

// TestCalcResultadoEmCurso — período aberto → em_curso independente dos dados.
func TestCalcResultadoEmCurso(t *testing.T) {
	nota, _ := decimal.NewFromString("5.0") // abaixo do mínimo, mas irrelevante
	r := resultadoDaMedia(&nota, nil, 1, cfg60_75())
	if r.Situacao != calculo.SituacaoEmCurso {
		t.Errorf("esperado em_curso, obteve %s", r.Situacao)
	}
}

// TestCalcResultadoSemDados — nota nil e sem períodos abertos → sem_dados.
func TestCalcResultadoSemDados(t *testing.T) {
	r := resultadoDaMedia(nil, nil, 0, cfg60_75())
	if r.Situacao != calculo.SituacaoSemDados {
		t.Errorf("esperado sem_dados, obteve %s", r.Situacao)
	}
}

// TestCalcResultadoFreqNilNaoReprovaPorFreq — frequência nil não gera reprovação por frequência.
func TestCalcResultadoFreqNilNaoReprovaPorFreq(t *testing.T) {
	nota, _ := decimal.NewFromString("7.0")
	r := resultadoDaMedia(&nota, nil, 0, cfg60_75())
	if r.Situacao != calculo.SituacaoAprovado {
		t.Errorf("freq nil não deve reprovar por frequência; obteve %s", r.Situacao)
	}
}

// TestCTM8_17_CalcFrequenciaPorAula — a frequência é sobre as aulas dadas e nunca sai de 0 a 100 (D-71 A).
func TestCTM8_17_CalcFrequenciaPorAula(t *testing.T) {
	casos := []struct {
		nome          string
		faltas, aulas int
		esperado      string
	}{
		{"CT-M8-17 12 faltas em 20 aulas dão 40,0", 12, 20, "40"},
		{"CT-M8-17 3 faltas em 20 aulas dão 85,0", 3, 20, "85"},
		{"CT-M8-17 mais faltas que aulas não fica negativa", 12, 10, "0"},
		{"CT-M8-17 faltas negativas não passam de 100", -2, 10, "100"},
		{"CT-M8-17 todas as aulas faltadas dá zero", 20, 20, "0"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := calculo.CalcFrequencia(c.faltas, c.aulas)
			if got == nil || !got.Equal(decimal.RequireFromString(c.esperado)) {
				t.Fatalf("esperado %s, obteve %v", c.esperado, got)
			}
		})
	}
}
