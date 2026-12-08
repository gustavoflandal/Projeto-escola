package boletim

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// TestBoletimHTMLFrequenciaSoPorDisciplina (D-78 A, decisão do responsável de 2026-11-15): o boletim impresso da turma por disciplina traz a
// coluna "Frequência" e a frase do rodapé; o da turma com regente fica como era, sem a coluna e sem a frase.
func TestBoletimHTMLFrequenciaSoPorDisciplina(t *testing.T) {
	dados := func(porDisciplina bool) DadosBoletim {
		return DadosBoletim{
			AnoLetivo: 2026, Turma: "7ºA", NumerosPeriodos: []int{1}, Casas: 1,
			GeradoEm: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			Disciplinas: []DisciplinaBoletim{
				{Nome: "Educação Física", Notas: []*decimal.Decimal{dec("7")}, MediaAnual: dec("7"), FrequenciaAnual: dec("70"),
					Faltas: []calculo.ResultadoFaltas{{Total: 6, Injustificadas: 6}}},
				{Nome: "Arte", Notas: []*decimal.Decimal{nil}, FrequenciaAnual: nil, Faltas: []calculo.ResultadoFaltas{{}}},
			},
			FrequenciaAnual: dec("87.5"), FaltasAnuais: 6, FrequenciaPorDisciplina: porDisciplina,
		}
	}
	casos := []struct {
		nome          string
		porDisciplina bool
	}{
		{"CT-M8b 7ºA com a coluna e a frase", true},
		{"CT-M8b 4ºB sem a coluna e sem a frase", false},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			var buf bytes.Buffer
			if err := GerarHTML(dados(k.porDisciplina), &buf); err != nil {
				t.Fatal(err)
			}
			html := buf.String()
			tem := func(trecho string) bool { return strings.Contains(html, trecho) }
			if tem("<th>Frequência</th>") != k.porDisciplina || tem("considera a frequência anual em todas as disciplinas") != k.porDisciplina {
				t.Errorf("coluna ou frase com porDisciplina=%v: coluna %v, frase %v", k.porDisciplina,
					tem("<th>Frequência</th>"), tem("considera a frequência anual em todas as disciplinas"))
			}
			if tem("—: sem aula registrada na disciplina") != k.porDisciplina {
				t.Errorf("a legenda do \"—\" deve aparecer só na turma por disciplina (porDisciplina=%v)", k.porDisciplina)
			}
			if k.porDisciplina {
				// A disciplina sem aula dada mostra "—", nunca 0%; a outra, o valor pronto do servidor.
				if !tem("<td>70.0%</td>") || !tem("<td>—</td>") || strings.Contains(html, "<td>0.0%</td>") {
					t.Errorf("frequência por disciplina fora do esperado:\n%s", html)
				}
			}
			if !tem("Frequência anual:") || !tem("87.5%") {
				t.Error("o rodapé deve continuar com a frequência anual total")
			}
		})
	}
}

// TestDicionarioDaFrequencia: as chaves novas do boletim existem (a chave que falta devolveria a própria chave).
func TestDicionarioDaFrequencia(t *testing.T) {
	for _, chave := range []string{"boletim.frequencia.coluna", "boletim.frequencia.frase", "boletim.frequencia.legenda"} {
		if got := texto(chave); got == chave || got == "" {
			t.Errorf("chave %s sem texto", chave)
		}
	}
}
