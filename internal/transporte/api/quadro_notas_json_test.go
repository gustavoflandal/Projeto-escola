package api

import (
	"encoding/json"
	"testing"

	"alcance/internal/servico/calculo"
	"alcance/internal/servico/quadro"
)

// CT-M9-48 (JSON): o quadro traz, por período, a modalidade, a composição reduzida e a cobertura (contrato do M9, 9.6).
// No período por notas a cobertura de objetivos é null (nunca "0 de 0 objetivos"); por objetivos, a de instrumentos é null.
func TestQuadroJSONCoberturaPorModalidade(t *testing.T) {
	periodos := []quadro.DadosPeriodo{
		{Modalidade: calculo.ModalidadeObjetivos, Avaliados: 14, Cadastrados: 19},
		{Modalidade: calculo.ModalidadeNotas, InstrumentosAvaliados: 3, InstrumentosAplicados: 4},
		{Modalidade: calculo.ModalidadeMista, Avaliados: 10, Cadastrados: 12, InstrumentosAvaliados: 1, InstrumentosAplicados: 1, Reduzida: true},
		{Avaliados: 1, Cadastrados: 2}, // valor vazio: objetivos
	}
	mods, reduzida, cob := coberturaDosPeriodos(periodos)
	b, err := json.Marshal(map[string]any{"modalidades": mods, "composicaoReduzida": reduzida, "cobertura": cob})
	if err != nil {
		t.Fatal(err)
	}
	const quer = `{"cobertura":[` +
		`{"objetivos":{"avaliados":14,"cadastrados":19},"instrumentos":null},` +
		`{"objetivos":null,"instrumentos":{"avaliados":3,"aplicados":4}},` +
		`{"objetivos":{"avaliados":10,"cadastrados":12},"instrumentos":{"avaliados":1,"aplicados":1}},` +
		`{"objetivos":{"avaliados":1,"cadastrados":2},"instrumentos":null}],` +
		`"composicaoReduzida":[false,false,true,false],"modalidades":["objetivos","notas","mista",""]}`
	if string(b) != quer {
		t.Errorf("JSON da cobertura:\n tem  %s\n quer %s", b, quer)
	}
	if got := modalidadesParaJSON([]calculo.Modalidade{calculo.ModalidadeNotas, calculo.ModalidadeMista}); got[0] != "notas" || got[1] != "mista" {
		t.Errorf("modalidades do boletim: %v", got)
	}
}
