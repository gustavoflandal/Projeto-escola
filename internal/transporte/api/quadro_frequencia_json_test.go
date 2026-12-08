package api

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/servico/boletim"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
	"alcance/internal/servico/quadro"
)

func decJSON(s string) *decimal.Decimal {
	d := decimal.RequireFromString(s)
	return &d
}

// descodificar converte o JSON de uma resposta em mapa, para conferir o formato (nomes e tipos) dos campos.
func descodificar(t *testing.T, v any) map[string]any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// TestQuadroJSONFrequenciaPorDisciplina (M8b, 9.1): o quadro leva, por disciplina, a frequência e as faltas dela
// (texto decimal ou null, nunca 0) e, por aluno, a frequência total e as faltas totais.
func TestQuadroJSONFrequenciaPorDisciplina(t *testing.T) {
	aluno := uuid.New()
	q := quadro.QuadroTurma{
		Perfil: perfil.Efetivo(perfil.ModeloBrasil(), nil), PerfilVersao: 1,
		Celulas: []quadro.CelulaQuadro{
			{AlunoID: aluno, AlunoNome: "Davi", AlunoNumero: 1, DisciplinaID: uuid.New(), DisciplinaNome: "Educação Física",
				FaltasAnuais: 6, FaltasJustificadasAnuais: 1, FrequenciaAnual: decJSON("70"), Resultado: calculo.ResultadoFinal{Situacao: calculo.SituacaoAprovado}},
			{AlunoID: aluno, AlunoNome: "Davi", AlunoNumero: 1, DisciplinaID: uuid.New(), DisciplinaNome: "Arte",
				Resultado: calculo.ResultadoFinal{Situacao: calculo.SituacaoAprovado}},
		},
		Alunos: []quadro.AlunoQuadro{{ID: aluno, FrequenciaTotal: decJSON("87.5"), FaltasTotais: 20, FaltasJustificadasTotais: 3}},
	}
	m := descodificar(t, quadroParaJSON(q))
	a := m["alunos"].([]any)[0].(map[string]any)
	if a["frequenciaTotal"] != "87.5" || a["faltasTotais"] != float64(20) || a["faltasJustificadasTotais"] != float64(3) {
		t.Errorf("total do aluno: %v, %v, %v", a["frequenciaTotal"], a["faltasTotais"], a["faltasJustificadasTotais"])
	}
	ds := a["disciplinas"].([]any)
	ef, arte := ds[0].(map[string]any), ds[1].(map[string]any)
	if ef["frequenciaAnual"] != "70" || ef["faltasAnuais"] != float64(6) || ef["faltasJustificadasAnuais"] != float64(1) {
		t.Errorf("EF: %v, %v, %v", ef["frequenciaAnual"], ef["faltasAnuais"], ef["faltasJustificadasAnuais"])
	}
	if v, ok := arte["frequenciaAnual"]; !ok || v != nil {
		t.Errorf("disciplina sem aula: frequenciaAnual = %v (presente %v), esperava null", v, ok)
	}
	if arte["faltasAnuais"] != float64(0) || arte["faltasJustificadasAnuais"] != float64(0) {
		t.Errorf("disciplina sem aula: %v e %v faltas, esperava 0", arte["faltasAnuais"], arte["faltasJustificadasAnuais"])
	}

	// Aluno sem aula dada: a frequência total sai null, e nunca 0.
	q.Alunos[0].FrequenciaTotal = nil
	a = descodificar(t, quadroParaJSON(q))["alunos"].([]any)[0].(map[string]any)
	if v, ok := a["frequenciaTotal"]; !ok || v != nil {
		t.Errorf("sem aula dada: frequenciaTotal = %v (presente %v), esperava null", v, ok)
	}
}

// TestBoletimJSONFrequenciaPorDisciplina (M8b, 9.2): o boletim leva, por disciplina, frequenciaAnual, faltasAnuais e
// faltasJustificadasAnuais; no topo, os totais do aluno e frequenciaPorDisciplina.
func TestBoletimJSONFrequenciaPorDisciplina(t *testing.T) {
	d := boletim.DadosBoletim{
		FaltasAnuais: 20, FaltasJustificadasAnuais: 3, FrequenciaAnual: decJSON("87.5"), FrequenciaPorDisciplina: true,
		Resultado: calculo.ResultadoFinal{Situacao: calculo.SituacaoAprovado},
		Disciplinas: []boletim.DisciplinaBoletim{
			{Nome: "Educação Física", Faltas: []boletim.FaltasPorPeriodo{{Total: 6, Justificadas: 1}}, FrequenciaAnual: decJSON("70"), FaltasAnuais: 6, FaltasJustificadasAnuais: 1},
			{Nome: "Arte", Faltas: []boletim.FaltasPorPeriodo{{}}},
		},
	}
	m := descodificar(t, boletimParaJSON(d))
	if m["frequenciaAnual"] != "87.5" || m["faltasAnuais"] != float64(20) || m["faltasJustificadasAnuais"] != float64(3) || m["frequenciaPorDisciplina"] != true {
		t.Errorf("topo: %v, %v, %v, %v", m["frequenciaAnual"], m["faltasAnuais"], m["faltasJustificadasAnuais"], m["frequenciaPorDisciplina"])
	}
	ds := m["disciplinas"].([]any)
	ef, arte := ds[0].(map[string]any), ds[1].(map[string]any)
	if ef["frequenciaAnual"] != "70" || ef["faltasAnuais"] != float64(6) || ef["faltasJustificadasAnuais"] != float64(1) {
		t.Errorf("EF: %v, %v, %v", ef["frequenciaAnual"], ef["faltasAnuais"], ef["faltasJustificadasAnuais"])
	}
	if f := ef["faltas"].([]any)[0].(map[string]any); f["total"] != float64(6) || f["justificadas"] != float64(1) {
		t.Errorf("faltas por período de EF: %v", f)
	}
	if v, ok := arte["frequenciaAnual"]; !ok || v != nil {
		t.Errorf("disciplina sem aula: frequenciaAnual = %v (presente %v), esperava null", v, ok)
	}

	d.FrequenciaPorDisciplina = false
	if m := descodificar(t, boletimParaJSON(d)); m["frequenciaPorDisciplina"] != false {
		t.Errorf("turma com regente: frequenciaPorDisciplina = %v, esperava false", m["frequenciaPorDisciplina"])
	}
}
