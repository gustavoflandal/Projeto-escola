package main

import (
	"strings"
	"testing"
)

func decodificarTeste(t *testing.T, s string) any {
	t.Helper()
	v, err := decodificar([]byte(s))
	if err != nil {
		t.Fatalf("decodificar %q: %v", s, err)
	}
	return v
}

func TestCompararJSON(t *testing.T) {
	casos := []struct {
		nome, base, nova string
		esperado         []string // trechos esperados em "caminho|antigo|novo"
	}{
		{"campo igual", `{"a":1,"b":"x"}`, `{"a":1,"b":"x"}`, nil},
		{"valor diferente", `{"a":1}`, `{"a":2}`, []string{"$.a|1|2"}},
		{"campo ausente na nova", `{"a":1,"b":2}`, `{"a":1}`, []string{"$.b|2|(ausente)"}},
		{"campo novo e ignorado", `{"a":1}`, `{"a":1,"b":2}`, nil},
		{"nulo para valor", `{"a":null}`, `{"a":"7.4"}`, []string{`$.a|null|"7.4"`}},
		{"decimal textual diferente", `{"a":"7.4"}`, `{"a":"7.40"}`, []string{`$.a|"7.4"|"7.40"`}},
		{"lista igual", `{"l":[1,2,3]}`, `{"l":[1,2,3]}`, nil},
		{"lista com elemento diferente", `{"l":[1,2,3]}`, `{"l":[1,9,3]}`, []string{"$.l[1]|2|9"}},
		{"lista mais curta", `{"l":[1,2]}`, `{"l":[1]}`, []string{"$.l|tamanho 2|tamanho 1"}},
		{"lista mais longa", `{"l":[1]}`, `{"l":[1,2]}`, []string{"$.l|tamanho 1|tamanho 2"}},
		{"aninhamento", `{"alunos":[{"d":[{"n":[null,"5.5"]}]}]}`, `{"alunos":[{"d":[{"n":[null,"5.6"]}]}]}`,
			[]string{`$.alunos[0].d[0].n[1]|"5.5"|"5.6"`}},
		{"campo novo aninhado ignorado", `{"a":{"b":1}}`, `{"a":{"b":1,"c":{"d":2}}}`, nil},
		{"tipo diferente", `{"a":{"b":1}}`, `{"a":[1]}`, []string{"$.a|objeto|lista"}},
		{"objeto virou valor", `{"a":{"b":1}}`, `{"a":3}`, []string{"$.a|objeto|3"}},
		{"booleano", `{"a":true}`, `{"a":false}`, []string{"$.a|true|false"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			difs := compararValores("f.json", "$", decodificarTeste(t, c.base), decodificarTeste(t, c.nova))
			var obtido []string
			for _, d := range difs {
				if d.Arquivo != "f.json" {
					t.Errorf("arquivo = %q", d.Arquivo)
				}
				obtido = append(obtido, d.Caminho+"|"+d.Antigo+"|"+d.Novo)
			}
			if strings.Join(obtido, ";") != strings.Join(c.esperado, ";") {
				t.Fatalf("diferenças = %v, esperado %v", obtido, c.esperado)
			}
		})
	}
}

func TestCompararConjuntos(t *testing.T) {
	base := map[string][]byte{
		"a.json": []byte(`{"x":1}`),
		"b.json": []byte(`{"x":1}`),
		"c.html": []byte("linha1\nlinha2\n"),
		"d.html": []byte("igual\n"),
	}
	nova := map[string][]byte{
		"a.json": []byte(`{"x":1,"novo":true}`),
		"c.html": []byte("linha1\nlinhaX\n"),
		"d.html": []byte("igual\n"),
		"e.json": []byte(`{}`), // só na nova: ignorado
	}
	difs := compararConjuntos(base, nova)
	if len(difs) != 2 {
		t.Fatalf("esperava 2 diferenças, veio %d: %+v", len(difs), difs)
	}
	if difs[0].Arquivo != "b.json" || difs[0].Novo != "(arquivo ausente)" {
		t.Errorf("primeira = %+v", difs[0])
	}
	if difs[1].Arquivo != "c.html" || difs[1].Caminho != "linha 2" || difs[1].Antigo != "linha2" || difs[1].Novo != "linhaX" {
		t.Errorf("segunda = %+v", difs[1])
	}
}

func TestCompararHTMLTamanhoDiferente(t *testing.T) {
	difs := compararTexto("a.html", "l1\nl2", "l1")
	if len(difs) != 1 || difs[0].Caminho != "linha 2" || difs[0].Novo != "(ausente)" {
		t.Fatalf("diferenças = %+v", difs)
	}
}
