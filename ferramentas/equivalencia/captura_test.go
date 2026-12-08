package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// servidorFalso imita só as rotas que a captura usa, com um carimbo de hora que muda a
// cada pedido no boletim.html.
func servidorFalso(t *testing.T) *httptest.Server {
	t.Helper()
	contador := 0
	mux := http.NewServeMux()
	json := func(w http.ResponseWriter, corpo string) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(corpo))
	}
	mux.HandleFunc("POST /api/v1/sessao", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "sessao", Value: "x", Path: "/"})
		json(w, `{"csrf":"t"}`)
	})
	exigir := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if _, err := r.Cookie("sessao"); err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /api/v1/turmas", exigir(func(w http.ResponseWriter, r *http.Request) {
		json(w, `{"itens":[{"id":"T1","nome":"4B"}],"total":1,"pagina":1,"tamanhoPagina":100}`)
	}))
	mux.HandleFunc("GET /api/v1/turmas/T1/medias", exigir(func(w http.ResponseWriter, r *http.Request) {
		json(w, `{"z":1,"a":"7.4"}`)
	}))
	mux.HandleFunc("GET /api/v1/turmas/T1/alertas", exigir(func(w http.ResponseWriter, r *http.Request) {
		json(w, `{"alertas":[]}`)
	}))
	mux.HandleFunc("GET /api/v1/turmas/T1/alunos", exigir(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("incluirInativos") != "true" {
			t.Error("a captura precisa pedir os alunos inativos")
		}
		json(w, `[{"id":"A1"},{"id":"A2"}]`)
	}))
	mux.HandleFunc("GET /api/v1/turmas/T1/alunos/A1/boletim", exigir(func(w http.ResponseWriter, r *http.Request) {
		json(w, `{"resultado":"aprovado"}`)
	}))
	mux.HandleFunc("GET /api/v1/turmas/T1/alunos/A2/boletim", exigir(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json(w, `{"erro":{"codigo":"NAO_ENCONTRADO"}}`)
	}))
	html := func(w http.ResponseWriter, r *http.Request) {
		contador++
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<p>Nota 7,4</p>\nExportação registrada em 1" + string(rune('0'+contador%10)) + "/11/2026 às 09:4" + string(rune('0'+contador%10)) + ".\n"))
	}
	mux.HandleFunc("GET /api/v1/turmas/T1/alunos/A1/boletim.html", exigir(html))
	mux.HandleFunc("GET /api/v1/turmas/T1/alunos/A2/boletim.html", exigir(html))
	mux.HandleFunc("GET /api/v1/painel/periodos", exigir(func(w http.ResponseWriter, r *http.Request) {
		json(w, `{"periodos":[{"id":"P1","numero":1},{"id":"P2","numero":2}]}`)
	}))
	mux.HandleFunc("GET /api/v1/painel/resumo", exigir(func(w http.ResponseWriter, r *http.Request) {
		json(w, `{"periodo":"`+r.URL.Query().Get("periodoId")+`"}`)
	}))
	return httptest.NewServer(mux)
}

func TestCapturarEstavelEComStatusDiferenteDe200(t *testing.T) {
	srv := servidorFalso(t)
	defer srv.Close()

	capturar := func() map[string][]byte {
		c, err := novoCliente(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		ctx := t.Context()
		if err := c.entrar(ctx, "a@b", "s"); err != nil {
			t.Fatal(err)
		}
		arq, err := c.capturar(ctx, func(string, ...any) {})
		if err != nil {
			t.Fatal(err)
		}
		return arq
	}
	a, b := capturar(), capturar()

	esperados := []string{
		"medias/T1.json", "alertas/T1.json", "boletim/T1/A1.json", "boletim/T1/A1.html",
		"boletim/T1/A2.json", "boletim/T1/A2.html", "painel-resumo/T1/periodo-1.json", "painel-resumo/T1/periodo-2.json",
	}
	if len(a) != len(esperados) {
		t.Fatalf("esperava %d arquivos, veio %d", len(esperados), len(a))
	}
	for _, n := range esperados {
		if _, ok := a[n]; !ok {
			t.Errorf("arquivo ausente: %s", n)
		}
	}
	// Carimbos de hora diferentes entre as duas capturas não podem virar diferença.
	if difs := compararConjuntos(a, b); len(difs) != 0 {
		t.Fatalf("capturas do mesmo estado deveriam ser iguais: %+v", difs)
	}
	if !bytes.HasPrefix(a["medias/T1.json"], []byte("{\n  \"a\": \"7.4\",\n  \"z\": 1\n}")) {
		t.Errorf("JSON não canônico: %s", a["medias/T1.json"])
	}
	if !strings.Contains(string(a["boletim/T1/A2.json"]), `"_status": 404`) {
		t.Errorf("status 404 deveria ficar registrado: %s", a["boletim/T1/A2.json"])
	}
	if !strings.Contains(string(a["boletim/T1/A1.html"]), carimboHTML) {
		t.Errorf("HTML sem normalização: %s", a["boletim/T1/A1.html"])
	}
}

func TestCapturarFalhaSemLogin(t *testing.T) {
	srv := servidorFalso(t)
	defer srv.Close()
	c, _ := novoCliente(srv.URL)
	if _, err := c.capturar(t.Context(), func(string, ...any) {}); err == nil {
		t.Fatal("esperava erro: sem sessão a lista de turmas devolve 401")
	}
}

func TestGravarELerLinhaDeBase(t *testing.T) {
	dir := t.TempDir()
	arq := map[string][]byte{"medias/T1.json": []byte("{}\n"), "boletim/T1/A1.html": []byte("x\n")}
	if err := gravarLinhaDeBase(dir, arq); err != nil {
		t.Fatal(err)
	}
	lido, err := lerLinhaDeBase(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(lido) != 2 || string(lido["boletim/T1/A1.html"]) != "x\n" {
		t.Fatalf("leitura = %v", lido)
	}
	// Regravar remove o que não está mais na captura.
	if err := gravarLinhaDeBase(dir, map[string][]byte{"medias/T2.json": []byte("{}\n")}); err != nil {
		t.Fatal(err)
	}
	lido, _ = lerLinhaDeBase(dir)
	if len(lido) != 1 {
		t.Fatalf("esperava só 1 arquivo, veio %v", lido)
	}
	if _, err := lerLinhaDeBase(t.TempDir()); err == nil {
		t.Fatal("diretório vazio deveria dar erro")
	}
}

func TestExecutarCompararCodigoDeSaida(t *testing.T) {
	base, nova := t.TempDir(), t.TempDir()
	_ = gravarLinhaDeBase(base, map[string][]byte{"medias/T1.json": []byte(`{"a":1}`)})
	_ = gravarLinhaDeBase(nova, map[string][]byte{"medias/T1.json": []byte(`{"a":1,"b":2}`)})
	var saida, erro bytes.Buffer
	if c := executar([]string{"comparar", "-base", base, "-nova", nova}, &saida, &erro); c != 0 {
		t.Fatalf("campo novo deveria ser ignorado, código %d: %s %s", c, saida.String(), erro.String())
	}
	_ = gravarLinhaDeBase(nova, map[string][]byte{"medias/T1.json": []byte(`{"a":2}`)})
	saida.Reset()
	if c := executar([]string{"comparar", "-base", base, "-nova", nova}, &saida, &erro); c != 1 {
		t.Fatalf("valor diferente deveria dar código 1, deu %d", c)
	}
	if !strings.Contains(saida.String(), "medias/T1.json  $.a") {
		t.Fatalf("saída sem o caminho: %s", saida.String())
	}
	if c := executar([]string{"comparar", "-base", base}, &saida, &erro); c != 2 {
		t.Fatalf("uso inválido deveria dar código 2, deu %d", c)
	}
}
