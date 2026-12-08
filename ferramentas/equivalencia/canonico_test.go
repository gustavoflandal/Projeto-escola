package main

import (
	"strings"
	"testing"
)

func TestCanonicalizarOrdenaChavesEPreservaNumeros(t *testing.T) {
	saida, err := canonicalizar([]byte(`{"z":1,"a":{"y":[3,{"b":2,"a":1}],"x":"7.40"},"n":0.10,"s":"a<b>&"}`))
	if err != nil {
		t.Fatal(err)
	}
	esperado := `{
  "a": {
    "x": "7.40",
    "y": [
      3,
      {
        "a": 1,
        "b": 2
      }
    ]
  },
  "n": 0.10,
  "s": "a<b>&",
  "z": 1
}
`
	if string(saida) != esperado {
		t.Fatalf("saída:\n%s\nesperado:\n%s", saida, esperado)
	}
}

func TestCanonicalizarEIdempotente(t *testing.T) {
	a, _ := canonicalizar([]byte(`{"b":[1,2],"a":null}`))
	b, err := canonicalizar(a)
	if err != nil || string(a) != string(b) {
		t.Fatalf("não idempotente: %v\n%s\n%s", err, a, b)
	}
}

func TestCanonicalizarRejeitaInvalido(t *testing.T) {
	if _, err := canonicalizar([]byte(`{"a":`)); err == nil {
		t.Fatal("esperava erro para JSON inválido")
	}
	if _, err := canonicalizar([]byte(`{"a":1} {"b":2}`)); err == nil {
		t.Fatal("esperava erro para dois valores")
	}
}

func TestNormalizarHTMLRemoveCarimbo(t *testing.T) {
	entrada := "<p>Aluno X: 7,4</p>\r\n<p>Exportação registrada em 14/11/2026 às 09:41.</p>\n"
	saida := normalizarHTML(entrada)
	if strings.Contains(saida, "14/11/2026") || strings.Contains(saida, "09:41") {
		t.Fatalf("carimbo permaneceu: %q", saida)
	}
	if !strings.Contains(saida, "Exportação registrada em "+carimboHTML+".") {
		t.Fatalf("marcador ausente: %q", saida)
	}
	if strings.Contains(saida, "\r") {
		t.Fatalf("CRLF deveria virar LF: %q", saida)
	}
	if !strings.Contains(saida, "Aluno X: 7,4") {
		t.Fatalf("dado pedagógico foi alterado: %q", saida)
	}
}

func TestNormalizarHTMLDuasCapturasIguais(t *testing.T) {
	a := normalizarHTML("<p>Exportação registrada em 14/11/2026 às 09:41.</p>")
	b := normalizarHTML("<p>Exportação registrada em 15/11/2026 às 18:02.</p>")
	if a != b {
		t.Fatalf("%q != %q", a, b)
	}
}

func TestNormalizarHTMLNaoApagaOutrasDatas(t *testing.T) {
	// A data de nascimento do aluno é dado pedagógico e deve permanecer.
	saida := normalizarHTML("<span>Nascimento 14/02/2016</span>")
	if !strings.Contains(saida, "14/02/2016") {
		t.Fatalf("data de nascimento apagada: %q", saida)
	}
}
