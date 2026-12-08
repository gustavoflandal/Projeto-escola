package api

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/servico/boletim"
	"alcance/internal/servico/calculo"
)

// CT-M9-48 (JSON do boletim): boletimParaJSON leva, por disciplina, a modalidade de cada período e a memória por
// instrumento dos períodos por notas ou mista (contrato do M9, 9.6, com a resolução do coordenador: vetores alinhados a
// notas[], sem periodos[]). Numa disciplina só por objetivos, memoriaNotas não aparece.
func TestBoletimParaJSONLevaModalidadesEMemoriaNotas(t *testing.T) {
	memoria := &boletim.MemoriaNotasPeriodo{
		PeriodoNumero: 2, Modalidade: "notas", InstrumentosAvaliados: 3, InstrumentosAplicados: 4,
		Instrumentos: []boletim.InstrumentoMemoria{{Referencia: "P1", Situacao: "nota", Entra: true, PoliticaAusencia: "fora"}},
	}
	d := boletim.DadosBoletim{Disciplinas: []boletim.DisciplinaBoletim{
		{ID: uuid.New(), Nome: "Matemática",
			Modalidades:  []calculo.Modalidade{calculo.ModalidadeObjetivos, calculo.ModalidadeNotas},
			MemoriaNotas: []*boletim.MemoriaNotasPeriodo{nil, memoria}},
		{ID: uuid.New(), Nome: "Arte", Modalidades: []calculo.Modalidade{calculo.ModalidadeObjetivos, calculo.ModalidadeObjetivos}},
	}}
	b, err := json.Marshal(boletimParaJSON(d))
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Disciplinas []map[string]json.RawMessage `json:"disciplinas"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Disciplinas) != 2 {
		t.Fatalf("disciplinas = %d", len(out.Disciplinas))
	}
	if got := string(out.Disciplinas[0]["modalidades"]); got != `["objetivos","notas"]` {
		t.Errorf("modalidades da Matemática = %s", got)
	}
	var mem []*map[string]any
	if err := json.Unmarshal(out.Disciplinas[0]["memoriaNotas"], &mem); err != nil {
		t.Fatalf("memoriaNotas ausente ou inválido: %v (%s)", err, out.Disciplinas[0]["memoriaNotas"])
	}
	if len(mem) != 2 || mem[0] != nil || mem[1] == nil {
		t.Fatalf("memoriaNotas deve alinhar com notas[] (null, memória): %v", mem)
	}
	if (*mem[1])["periodoNumero"] != float64(2) || (*mem[1])["instrumentosAplicados"] != float64(4) {
		t.Errorf("memória do período 2 = %v", *mem[1])
	}
	if got := string(out.Disciplinas[1]["modalidades"]); got != `["objetivos","objetivos"]` {
		t.Errorf("modalidades da Arte = %s", got)
	}
	if _, tem := out.Disciplinas[1]["memoriaNotas"]; tem {
		t.Error("disciplina só por objetivos não pode trazer memoriaNotas")
	}
}
