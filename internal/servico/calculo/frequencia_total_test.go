package calculo_test

import (
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// faltasDe monta ResultadoFaltas a partir das contagens de F e de FJ.
func faltasDe(injustificadas, justificadas int) calculo.ResultadoFaltas {
	return calculo.ResultadoFaltas{
		Total: injustificadas + justificadas, Justificadas: justificadas, Injustificadas: injustificadas,
	}
}

// contagem monta a ContagemChamada de um escopo.
func contagem(aulas, injustificadas, justificadas int) calculo.ContagemChamada {
	return calculo.ContagemChamada{Aulas: aulas, Faltas: faltasDe(injustificadas, justificadas)}
}

// periodoComChamada é um período fechado de nota 7,0 (7 de 10 objetivos), com a chamada da linha (própria
// da disciplina mais as aulas da turma) e a total do aluno (D-75 A).
func periodoComChamada(numero int, p calculo.PerfilEfetivo, linha, total calculo.ContagemChamada) calculo.PeriodoDaLinha {
	return calculo.PeriodoDaLinha{
		Numero: numero, Peso: dec("1"), Fechado: congelada(7, 10, 10, p, dia),
		Faltas: linha.Faltas, Dias: linha.Aulas, Total: total,
	}
}

func conferirFrequencia(t *testing.T, nome string, obtida *decimal.Decimal, esperada string) {
	t.Helper()
	switch {
	case esperada == "" && obtida != nil:
		t.Errorf("%s: esperada nula, obteve %s", nome, obtida)
	case esperada == "":
	case obtida == nil:
		t.Errorf("%s: esperada %s, obteve nula", nome, esperada)
	case !obtida.Equal(dec(esperada)):
		t.Errorf("%s: esperada %s, obteve %s", nome, esperada, obtida)
	}
}

// CT-M8b-01 TestCTM8b01_ReprovacaoPelaTotal (D-75 A): Educação Física com 70,0% e as outras sete com
// 90,0% dão 87,5% no total, e o aluno não reprova por frequência em nenhuma disciplina.
func TestCTM8b01_ReprovacaoPelaTotal(t *testing.T) {
	p := perfilBrasilDeTeste()
	total := contagem(160, 20, 0) // 8 × 20 aulas; 6 + 7 × 2 faltas
	var linhas []calculo.LinhaAnual
	for i := 0; i < 8; i++ {
		linha := contagem(20, 2, 0)
		if i == 0 { // Educação Física
			linha = contagem(20, 6, 0)
		}
		linhas = append(linhas, calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{periodoComChamada(1, p, linha, total)}, calculo.ExtrasDaLinha{}, 0, p))
	}
	for i, l := range linhas {
		quer := "90"
		if i == 0 {
			quer = "70"
		}
		conferirFrequencia(t, "frequência da linha", l.Frequencia, quer)
		conferirFrequencia(t, "frequência da linha no período", l.Periodos[0].Frequencia, quer)
		conferirFrequencia(t, "frequência total", l.FrequenciaTotal, "87.5")
		conferirFrequencia(t, "frequência total no período", l.Periodos[0].FrequenciaTotal, "87.5")
		conferirSituacao(t, l.Resultado, calculo.SituacaoAprovado)
		conferirFrequencia(t, "frequência do resultado", l.Resultado.Frequencia, "87.5")
	}
	geral := calculo.ResultadoGeralBoletim(linhas, linhas[0].FrequenciaTotal, 0)
	conferirSituacao(t, geral, calculo.SituacaoAprovado)

	// Contraprova: julgar EF pelos seus 70,0% daria reprovado por frequência.
	contra := calculo.CalcResultado(linhas[0].NotaFinal, linhas[0].Frequencia, 0, p)
	conferirSituacao(t, contra, calculo.SituacaoReprovadoFrequencia)
}

// CT-M8b-01b TestCTM8b01b_ReprovacaoPelaTotalInverso: Língua Portuguesa com 100,0% numa total de 69,4%
// mostra reprovado por frequência na linha dela, porque a reprovação é do aluno.
func TestCTM8b01b_ReprovacaoPelaTotalInverso(t *testing.T) {
	p := perfilBrasilDeTeste()
	total := contagem(160, 49, 0) // 111 presenças em 160 aulas
	var linhas []calculo.LinhaAnual
	for i := 0; i < 8; i++ {
		linha := contagem(20, 7, 0)
		if i == 0 { // Língua Portuguesa
			linha = contagem(20, 0, 0)
		}
		linhas = append(linhas, calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{periodoComChamada(1, p, linha, total)}, calculo.ExtrasDaLinha{}, 0, p))
	}
	for i, l := range linhas {
		quer := "65"
		if i == 0 {
			quer = "100"
		}
		conferirFrequencia(t, "frequência da linha", l.Frequencia, quer)
		conferirFrequencia(t, "frequência total", l.FrequenciaTotal, "69.4")
		conferirSituacao(t, l.Resultado, calculo.SituacaoReprovadoFrequencia)
	}
	conferirSituacao(t, calculo.ResultadoGeralBoletim(linhas, linhas[0].FrequenciaTotal, 0), calculo.SituacaoReprovadoFrequencia)
}

// CT-M8b-02 TestCTM8b02_FaltaDoDiaPorDisciplina (D-72): a falta de um dia com cinco aulas conta em cada
// disciplina só nas aulas dela.
func TestCTM8b02_FaltaDoDiaPorDisciplina(t *testing.T) {
	p := perfilBrasilDeTeste()
	total := contagem(70, 5, 0)
	casos := []struct {
		nome    string
		linha   calculo.ContagemChamada
		freq    string
		faltas  int
		aulas   int
		totalFq string
	}{
		{"LP 20 aulas, 2 faltas", contagem(20, 2, 0), "90", 2, 20, "92.9"},
		{"MAT 20 aulas, 2 faltas", contagem(20, 2, 0), "90", 2, 20, "92.9"},
		{"EF 10 aulas, 1 falta", contagem(10, 1, 0), "90", 1, 10, "92.9"},
		{"CIE 20 aulas, 0 falta", contagem(20, 0, 0), "100", 0, 20, "92.9"},
	}
	for _, k := range casos {
		t.Run("CT-M8b-02 "+k.nome, func(t *testing.T) {
			l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{periodoComChamada(1, p, k.linha, total)}, calculo.ExtrasDaLinha{}, 0, p)
			conferirFrequencia(t, "linha", l.Frequencia, k.freq)
			conferirFrequencia(t, "total", l.FrequenciaTotal, k.totalFq)
			if l.Periodos[0].Frequencia == nil || !l.Periodos[0].Frequencia.Equal(dec(k.freq)) {
				t.Errorf("frequência do período: %v", l.Periodos[0].Frequencia)
			}
			// Asserção sobre a SAÍDA (revisão do bloco 1, M-3): a frequência sai das contagens da entrada, por conta
			// feita à mão: (aulas − faltas) × 100 / aulas.
			quer := decimal.NewFromInt(int64(k.aulas - k.faltas)).Mul(decimal.NewFromInt(100)).Div(decimal.NewFromInt(int64(k.aulas)))
			if l.Frequencia == nil || !l.Frequencia.Equal(quer) || l.Periodos[0].Frequencia == nil || !l.Periodos[0].Frequencia.Equal(quer) {
				t.Errorf("frequência da linha %v e do período %v; esperava %s (%d faltas em %d aulas)",
					l.Frequencia, l.Periodos[0].Frequencia, quer, k.faltas, k.aulas)
			}
		})
	}
}

// CT-M8b-05 TestCTM8b05_RegenciaSemMudanca: na turma com regente a linha e a total são a mesma contagem,
// e os valores são os de hoje (CT-12, CT-13 e CT-14).
func TestCTM8b05_RegenciaSemMudanca(t *testing.T) {
	casos := []struct {
		nome      string
		perfil    func() calculo.PerfilEfetivo
		contagem  calculo.ContagemChamada
		freq      string
		situacao  calculo.SituacaoResultado
		freqLinha string
	}{
		{"CT-12 46 presenças em 49 dias", perfilBrasilDeTeste, contagem(49, 3, 0), "93.9", calculo.SituacaoAprovado, "93.9"},
		{"CT-13 falta justificada conta", perfilBrasilDeTeste, contagem(49, 2, 1), "93.9", calculo.SituacaoAprovado, "93.9"},
		{"CT-13 falta justificada não conta", func() calculo.PerfilEfetivo {
			p := perfilBrasilDeTeste()
			p.FaltaJustificadaConta = false
			return p
		}, contagem(49, 2, 1), "95.9", calculo.SituacaoAprovado, "95.9"},
		{"CT-14 reprovado por frequência", perfilBrasilDeTeste, contagem(100, 30, 0), "70", calculo.SituacaoReprovadoFrequencia, "70"},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			p := k.perfil()
			per := periodoComChamada(1, p, k.contagem, k.contagem)
			// CT-14: média 6,2 (31 de 50 objetivos); a nota aprova, e só a frequência decide o resultado.
			per.Fechado = congelada(31, 50, 50, p, dia)
			l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{per}, calculo.ExtrasDaLinha{}, 0, p)
			conferirFrequencia(t, "média", l.NotaFinal.Final, "6.2")
			conferirFrequencia(t, "linha", l.Frequencia, k.freqLinha)
			conferirFrequencia(t, "total", l.FrequenciaTotal, k.freq)
			if !l.Frequencia.Equal(*l.FrequenciaTotal) || !l.Periodos[0].Frequencia.Equal(*l.Periodos[0].FrequenciaTotal) {
				t.Errorf("na regência a linha e a total são iguais: %s e %s", l.Frequencia, l.FrequenciaTotal)
			}
			conferirSituacao(t, l.Resultado, k.situacao)
		})
	}
}

// CT-M8b-06 TestCTM8b06_DisciplinaSemAulaDada: a disciplina sem aula dada tem frequência nula ("—", nunca
// 0%) e 0 falta; o resultado dela sai da total.
func TestCTM8b06_DisciplinaSemAulaDada(t *testing.T) {
	p := perfilBrasilDeTeste()
	total := contagem(30, 3, 0)
	mat := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{periodoComChamada(1, p, contagem(30, 3, 0), total)}, calculo.ExtrasDaLinha{}, 0, p)
	lp := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{periodoComChamada(1, p, calculo.ContagemChamada{}, total)}, calculo.ExtrasDaLinha{}, 0, p)
	conferirFrequencia(t, "MAT", mat.Frequencia, "90")
	conferirFrequencia(t, "LP", lp.Frequencia, "")
	conferirFrequencia(t, "LP no período", lp.Periodos[0].Frequencia, "")
	conferirFrequencia(t, "total de LP", lp.FrequenciaTotal, "90")
	conferirFrequencia(t, "total de MAT", mat.FrequenciaTotal, "90")
	conferirSituacao(t, lp.Resultado, calculo.SituacaoAprovado)
	conferirFrequencia(t, "frequência do resultado de LP", lp.Resultado.Frequencia, "90")

	// Total baixa: LP, sem aula nenhuma, reprova pela total do aluno.
	baixa := contagem(30, 12, 0)
	lp = calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{periodoComChamada(1, p, calculo.ContagemChamada{}, baixa)}, calculo.ExtrasDaLinha{}, 0, p)
	conferirFrequencia(t, "LP com total baixa", lp.Frequencia, "")
	conferirSituacao(t, lp.Resultado, calculo.SituacaoReprovadoFrequencia)
}

// CT-M8b-06b TestCTM8b06b_TotalZeroNaoReprova (revisão do bloco 1, M-5): o inverso. Frequência baixa na linha
// e Total zero (quem chama não a preencheu, como no boletim do M7): o resultado ignora a frequência e é
// aprovado. A frequência da linha continua informativa.
func TestCTM8b06b_TotalZeroNaoReprova(t *testing.T) {
	p := perfilBrasilDeTeste()
	l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{periodoComChamada(1, p, contagem(20, 10, 0), calculo.ContagemChamada{})}, calculo.ExtrasDaLinha{}, 0, p)
	conferirFrequencia(t, "linha", l.Frequencia, "50")
	conferirFrequencia(t, "total", l.FrequenciaTotal, "")
	conferirFrequencia(t, "frequência do resultado", l.Resultado.Frequencia, "")
	conferirSituacao(t, l.Resultado, calculo.SituacaoAprovado)
}

// CT-M8b-07 TestCTM8b07_SemChamada: nenhuma aula dada deixa a linha e a total nulas, e não reprova por
// frequência.
func TestCTM8b07_SemChamada(t *testing.T) {
	p := perfilBrasilDeTeste()
	l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{periodoComChamada(1, p, calculo.ContagemChamada{}, calculo.ContagemChamada{})}, calculo.ExtrasDaLinha{}, 0, p)
	conferirFrequencia(t, "linha", l.Frequencia, "")
	conferirFrequencia(t, "total", l.FrequenciaTotal, "")
	conferirFrequencia(t, "total no período", l.Periodos[0].FrequenciaTotal, "")
	conferirFrequencia(t, "frequência do resultado", l.Resultado.Frequencia, "")
	conferirSituacao(t, l.Resultado, calculo.SituacaoAprovado)
}

// CT-M8b-08 TestCTM8b08_FaltaJustificadaNaTotal: "falta justificada conta" vale na linha e na total.
func TestCTM8b08_FaltaJustificadaNaTotal(t *testing.T) {
	casos := []struct {
		nome        string
		conta       bool
		linha, tot  string
		resultadoEF calculo.SituacaoResultado
	}{
		{"CT-M8b-08 conta", true, "60", "80", calculo.SituacaoAprovado},
		{"CT-M8b-08 não conta", false, "80", "90", calculo.SituacaoAprovado},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			p := perfilBrasilDeTeste()
			p.FaltaJustificadaConta = k.conta
			total := calculo.ContagemChamada{Aulas: 40, Faltas: faltasDe(4, 4)}
			l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{periodoComChamada(1, p, contagem(20, 4, 4), total)}, calculo.ExtrasDaLinha{}, 0, p)
			conferirFrequencia(t, "EF", l.Frequencia, k.linha)
			conferirFrequencia(t, "total", l.FrequenciaTotal, k.tot)
			conferirSituacao(t, l.Resultado, k.resultadoEF)
		})
	}
}

// CT-M8b-12 TestCTM8b12_AulaSemDisciplinaContaEmTodas: a aula da turma (sem disciplina) conta na linha de
// todas as disciplinas, e uma só vez na total.
func TestCTM8b12_AulaSemDisciplinaContaEmTodas(t *testing.T) {
	p := perfilBrasilDeTeste()
	turma1 := contagem(49, 3, 0) // 1º período: regente, 49 aulas sem disciplina
	total2 := contagem(40, 2, 0) // 2º período: LP 20 aulas e 2 faltas; MAT 20 aulas e 0 falta
	lp := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{
		periodoComChamada(1, p, turma1, turma1),
		periodoComChamada(2, p, contagem(20, 2, 0), total2),
	}, calculo.ExtrasDaLinha{}, 0, p)
	mat := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{
		periodoComChamada(1, p, turma1, turma1),
		periodoComChamada(2, p, contagem(20, 0, 0), total2),
	}, calculo.ExtrasDaLinha{}, 0, p)
	conferirFrequencia(t, "LP", lp.Frequencia, "92.8")
	conferirFrequencia(t, "MAT", mat.Frequencia, "95.7")
	conferirFrequencia(t, "total de LP", lp.FrequenciaTotal, "94.4")
	conferirFrequencia(t, "total de MAT", mat.FrequenciaTotal, "94.4")
	conferirFrequencia(t, "total do 1º período", lp.Periodos[0].FrequenciaTotal, "93.9")
	conferirFrequencia(t, "total do 2º período", lp.Periodos[1].FrequenciaTotal, "95")
}

// CT-M8b-12b TestCTM8b12b_PercentualPeloPerfilDoPeriodo: o período fechado refaz a frequência total pelo
// instantâneo, e a anual, pelo perfil das regras anuais (o do fechamento mais recente).
func TestCTM8b12b_PercentualPeloPerfilDoPeriodo(t *testing.T) {
	atual := perfilBrasilDeTeste() // a falta justificada conta
	antigo := perfilBrasilDeTeste()
	antigo.FaltaJustificadaConta = false
	total := calculo.ContagemChamada{Aulas: 20, Faltas: faltasDe(0, 4)}
	p1 := periodoComChamada(1, antigo, calculo.ContagemChamada{}, total)
	p2 := periodoComChamada(2, atual, calculo.ContagemChamada{}, total)
	p2.Fechado.FechadoEm = p1.Fechado.FechadoEm.AddDate(0, 1, 0)
	l := calculo.CalcLinhaAnual([]calculo.PeriodoDaLinha{p1, p2}, calculo.ExtrasDaLinha{}, 0, atual)
	conferirFrequencia(t, "período pelo instantâneo antigo", l.Periodos[0].FrequenciaTotal, "100")
	conferirFrequencia(t, "período pelo instantâneo atual", l.Periodos[1].FrequenciaTotal, "80")
	// Regras anuais: o fechamento mais recente (atual), 8 faltas em 40 aulas.
	conferirFrequencia(t, "anual", l.FrequenciaTotal, "80")
}

// CT-M8b-13 TestContagemChamadaMais: soma de contagens e frequência da contagem.
func TestContagemChamadaMais(t *testing.T) {
	p := perfilBrasilDeTeste()
	casos := []struct {
		nome   string
		a, b   calculo.ContagemChamada
		soma   calculo.ContagemChamada
		perfil func() calculo.PerfilEfetivo
		freq   string
	}{
		{"CT-M8b-13 duas contagens", contagem(20, 1, 1), contagem(10, 2, 0), contagem(30, 3, 1), func() calculo.PerfilEfetivo { return p }, "86.7"},
		{"CT-M8b-13 contagem zero é neutra", contagem(20, 1, 1), calculo.ContagemChamada{}, contagem(20, 1, 1), func() calculo.PerfilEfetivo { return p }, "90"},
		{"CT-M8b-13 duas contagens zero", calculo.ContagemChamada{}, calculo.ContagemChamada{}, calculo.ContagemChamada{}, func() calculo.PerfilEfetivo { return p }, ""},
		{"CT-M8b-13 sem a falta justificada", contagem(20, 1, 1), contagem(10, 2, 0), contagem(30, 3, 1), func() calculo.PerfilEfetivo {
			q := perfilBrasilDeTeste()
			q.FaltaJustificadaConta = false
			return q
		}, "90"},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			soma := k.a.Mais(k.b)
			if soma != k.soma {
				t.Errorf("soma = %+v, esperada %+v", soma, k.soma)
			}
			if k.b.Mais(k.a) != soma {
				t.Errorf("a soma deveria ser comutativa")
			}
			conferirFrequencia(t, "FrequenciaDaContagem", calculo.FrequenciaDaContagem(soma, k.perfil()), k.freq)
		})
	}
}
