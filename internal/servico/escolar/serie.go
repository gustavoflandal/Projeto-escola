package escolar

import (
	"bytes"
	"encoding/json"

	"alcance/internal/dominio"
)

// CampoSerie é o campo "serie" de PATCH /turmas/{id} (contrato do M8, 10.5). Distingue três
// situações: ausente (Definido falso: não muda), nulo (Definido verdadeiro e Valor nulo: limpa a
// série) e preenchido (define a série).
type CampoSerie struct {
	Definido bool
	Valor    *dominio.Serie
}

// SerieDefinida monta o campo para chamadas de dentro do código: nil limpa a série.
func SerieDefinida(s *dominio.Serie) CampoSerie { return CampoSerie{Definido: true, Valor: s} }

// UnmarshalJSON marca o campo como definido, mesmo quando o valor é null.
func (c *CampoSerie) UnmarshalJSON(b []byte) error {
	c.Definido = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		c.Valor = nil
		return nil
	}
	var s dominio.Serie
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	c.Valor = &s
	return nil
}
