package boletim

import (
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

func dec(s string) *decimal.Decimal {
	d := decimal.RequireFromString(s)
	return &d
}

func TestFaltasTexto(t *testing.T) {
	casos := []struct {
		nome    string
		faltas  []calculo.ResultadoFaltas
		esperad string
	}{
		{"sem faltas", []calculo.ResultadoFaltas{{}, {}, {}}, "0"},
		{"sem justificadas", []calculo.ResultadoFaltas{{Total: 3, Injustificadas: 3}, {Total: 4, Injustificadas: 4}}, "7"},
		{"com justificadas", []calculo.ResultadoFaltas{{Total: 5, Justificadas: 2, Injustificadas: 3}, {Total: 2}}, "7 (2 just.)"},
		{"nenhum período", nil, "0"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := faltasTexto(c.faltas); got != c.esperad {
				t.Errorf("faltasTexto = %q, esperava %q", got, c.esperad)
			}
		})
	}
}

func TestSituacaoTexto(t *testing.T) {
	casos := map[calculo.SituacaoResultado]string{
		calculo.SituacaoAprovado:            "Aprovado(a)",
		calculo.SituacaoReprovadoNota:       "Reprovado(a) — nota",
		calculo.SituacaoReprovadoFrequencia: "Reprovado(a) — frequência",
		calculo.SituacaoEmCurso:             "Em curso",
		calculo.SituacaoSemDados:            "Sem dados",
		calculo.SituacaoPromovido:           "Promovido(a)",
		calculo.SituacaoResultado("outra"):  "outra",
	}
	for s, quer := range casos {
		if got := situacaoTexto(s); got != quer {
			t.Errorf("situacaoTexto(%s) = %q, esperava %q", s, got, quer)
		}
	}
}

func TestNomeArquivoBoletim(t *testing.T) {
	if got := NomeArquivoBoletim("Ana Luíza d'Ávila", 2026); got != "boletim-Ana-Luza-dvila-2026.html" {
		t.Errorf("nome do arquivo = %q", got)
	}
}

// TestGerarHTMLSegueOsPeriodosEAsCasas (fim do [4]; contrato do M8, 15.2): o HTML tem uma coluna por
// período do ano e formata as notas com as casas do perfil, e não com uma casa fixa.
func TestGerarHTMLSegueOsPeriodosEAsCasas(t *testing.T) {
	casos := []struct {
		nome      string
		periodos  []int
		casas     int32
		nota      string
		formatada string
	}{
		{"3 períodos, 1 casa", []int{1, 2, 3}, 1, "7.4", "7.4"},
		{"4 períodos, 2 casas", []int{1, 2, 3, 4}, 2, "7.4", "7.40"},
		{"6 períodos, sem casas", []int{1, 2, 3, 4, 5, 6}, 0, "7", "7"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			notas := make([]*decimal.Decimal, len(c.periodos))
			notas[0] = dec(c.nota)
			dados := DadosBoletim{
				Escola: DadosEscola{Nome: "Escola"}, AnoLetivo: 2026, Turma: "4ºB",
				Aluno:           DadosAluno{Nome: "Ana", Numero: 1, DataNascimento: "2016-01-01"},
				NumerosPeriodos: c.periodos, Casas: c.casas, GeradoEm: time.Date(2026, 3, 9, 10, 0, 0, 0, time.UTC),
				Disciplinas: []DisciplinaBoletim{{
					Nome: "Matemática", Notas: notas, MediaAnual: dec(c.nota),
					Faltas:    make([]FaltasPorPeriodo, len(c.periodos)),
					Resultado: calculo.ResultadoFinal{Situacao: calculo.SituacaoEmCurso},
				}},
				Resultado: calculo.ResultadoFinal{Situacao: calculo.SituacaoEmCurso},
			}
			var b strings.Builder
			if err := GerarHTML(dados, &b); err != nil {
				t.Fatal(err)
			}
			html := b.String()
			if n := strings.Count(html, "º Bim</th>"); n != len(c.periodos) {
				t.Errorf("colunas de período = %d, esperava %d", n, len(c.periodos))
			}
			if !strings.Contains(html, "<td>"+c.formatada+"</td>") {
				t.Errorf("a nota %s deveria sair como %s com %d casas:\n%s", c.nota, c.formatada, c.casas, html)
			}
			if strings.Count(html, "<td>—</td>") != len(c.periodos)-1 {
				t.Errorf("períodos sem nota deveriam sair como traço")
			}
		})
	}
}
