package escolar_test

import (
	"encoding/json"
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/servico/escolar"
)

// TestCampoSerieJSON: no PATCH da turma, "serie" ausente não muda, null limpa e objeto define (10.5).
func TestCampoSerieJSON(t *testing.T) {
	casos := []struct {
		nome         string
		corpo        string
		definido     bool
		valor        *dominio.Serie
		erroEsperado bool
	}{
		{"ausente", `{"nome":"4ºB"}`, false, nil, false},
		{"nulo", `{"serie":null}`, true, nil, false},
		{"preenchido", `{"serie":{"nivel":"fundamental","ano":4}}`, true, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4}, false},
		{"inválido", `{"serie":"quarto"}`, true, nil, true},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			var alt escolar.AlteracaoTurma
			err := json.Unmarshal([]byte(k.corpo), &alt)
			if (err != nil) != k.erroEsperado {
				t.Fatalf("erro = %v, esperado erro %v", err, k.erroEsperado)
			}
			if k.erroEsperado {
				return
			}
			if alt.Serie.Definido != k.definido {
				t.Errorf("Definido = %v, esperado %v", alt.Serie.Definido, k.definido)
			}
			if (alt.Serie.Valor == nil) != (k.valor == nil) || (k.valor != nil && *alt.Serie.Valor != *k.valor) {
				t.Errorf("Valor = %v, esperado %v", alt.Serie.Valor, k.valor)
			}
		})
	}
}
