package dominio

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
)

func TestNumeroJSON(t *testing.T) {
	casos := []struct{ nome, entrada, saida string }{
		{"CT-M8 número", `7.5`, `7.5`},
		{"CT-M8 texto entre aspas é aceito", `"6.0"`, `6`},
		{"CT-M8 inteiro", `10`, `10`},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var n Numero
			if err := json.Unmarshal([]byte(c.entrada), &n); err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(n)
			if string(b) != c.saida {
				t.Errorf("saiu %s, esperava %s", b, c.saida)
			}
		})
	}
	var p struct {
		N *Numero `json:"n"`
	}
	if err := json.Unmarshal([]byte(`{"n":null}`), &p); err != nil || p.N != nil {
		t.Errorf("null deixa o ponteiro nulo: %v %v", p.N, err)
	}
	var n Numero
	if err := json.Unmarshal([]byte(`"abc"`), &n); err == nil {
		t.Error("texto que não é número deveria falhar")
	}
	if err := n.UnmarshalJSON([]byte(`null`)); err != nil {
		t.Errorf("null direto: %v", err)
	}
}

// TestPeriodoJSONTemPesoSoNaSaida: o peso sai como número no JSON do período (10.3) e não entra pelo corpo.
func TestPeriodoJSONTemPesoSoNaSaida(t *testing.T) {
	b, err := json.Marshal(Periodo{Numero: 2, Peso: decimal.RequireFromString("1.5")})
	if err != nil || !strings.Contains(string(b), `"peso":1.5`) || !strings.Contains(string(b), `"numero":2`) {
		t.Errorf("json do período: %s %v", b, err)
	}
	b, _ = json.Marshal(Periodo{Numero: 1}) // peso zero na saída vale 1
	if !strings.Contains(string(b), `"peso":1`) {
		t.Errorf("peso padrão: %s", b)
	}
	dec := json.NewDecoder(strings.NewReader(`{"numero":1,"peso":3}`))
	dec.DisallowUnknownFields()
	var p Periodo
	if err := dec.Decode(&p); err == nil {
		t.Error("o peso não entra pelo corpo de /anos-letivos")
	}
}

// TestNumeroRecusaTextoVazio: "" e "null" entre aspas não viram zero (revisão de segurança da T11).
func TestNumeroRecusaTextoVazio(t *testing.T) {
	for _, entrada := range []string{`""`, `"null"`, `"  "`} {
		var n Numero
		if err := json.Unmarshal([]byte(entrada), &n); err == nil {
			t.Errorf("CT-M8 %s deveria ser recusado", entrada)
		}
	}
}

// TestNotaTextoJSON: a nota de aluno sai como texto decimal, entra como texto ou número, e o que não é
// número fica marcado como inválido (o serviço devolve 400 no campo), nunca vira zero.
func TestNotaTextoJSON(t *testing.T) {
	b, _ := json.Marshal(NotaTexto{Decimal: decimal.RequireFromString("6.50")})
	if string(b) != `"6.5"` {
		t.Errorf("saída %s", b)
	}
	validos := map[string]string{`"6.5"`: "6.5", `6.5`: "6.5", `7`: "7", `"0"`: "0"}
	for entrada, esperado := range validos {
		var n NotaTexto
		if err := json.Unmarshal([]byte(entrada), &n); err != nil || n.Invalida || n.String() != esperado {
			t.Errorf("%s: %v %v %s", entrada, err, n.Invalida, n.String())
		}
	}
	for _, entrada := range []string{`""`, `"null"`, `"abc"`, `true`, `[]`} {
		var n NotaTexto
		if err := json.Unmarshal([]byte(entrada), &n); err != nil || !n.Invalida {
			t.Errorf("%s: deveria ficar inválida sem erro de JSON (%v, %v)", entrada, err, n.Invalida)
		}
	}
	var p struct {
		N *NotaTexto `json:"n"`
	}
	if err := json.Unmarshal([]byte(`{"n":null}`), &p); err != nil || p.N != nil {
		t.Errorf("null deixa o ponteiro nulo: %v %v", p.N, err)
	}
}
