package api

import (
	"net/http"
	"testing"
)

// TestRotasAvaliacao verifica que os endpoints retornam 401 sem sessão.
func TestRotasAvaliacao(t *testing.T) {
	c, _, _ := preparar(t, Config{})

	rotas := []struct {
		metodo   string
		caminho  string
		temCorpo bool
	}{
		{"GET", "/api/v1/turmas/00000000-0000-0000-0000-000000000001/objetivos?disciplinaId=00000000-0000-0000-0000-000000000001&periodoId=00000000-0000-0000-0000-000000000001", false},
		{"POST", "/api/v1/turmas/00000000-0000-0000-0000-000000000001/objetivos", true},
		{"PATCH", "/api/v1/objetivos/00000000-0000-0000-0000-000000000001", true},
		{"DELETE", "/api/v1/objetivos/00000000-0000-0000-0000-000000000001", false},
		{"GET", "/api/v1/catalogo-objetivos", false},
		{"GET", "/api/v1/turmas/00000000-0000-0000-0000-000000000001/avaliacoes?disciplinaId=00000000-0000-0000-0000-000000000001&periodoId=00000000-0000-0000-0000-000000000001", false},
		{"PUT", "/api/v1/avaliacoes", true},
		{"GET", "/api/v1/turmas/00000000-0000-0000-0000-000000000001/fechamento?disciplinaId=00000000-0000-0000-0000-000000000001&periodoId=00000000-0000-0000-0000-000000000001", false},
		{"POST", "/api/v1/turmas/00000000-0000-0000-0000-000000000001/fechamento", true},
		{"DELETE", "/api/v1/turmas/00000000-0000-0000-0000-000000000001/fechamento/00000000-0000-0000-0000-000000000001", false},
	}

	for _, rota := range rotas {
		caminho := rota.caminho
		if len(caminho) > 40 {
			caminho = caminho[:40]
		}
		t.Run(rota.metodo+" "+caminho, func(t *testing.T) {
			var corpo any
			if rota.temCorpo {
				corpo = map[string]any{}
			}
			resp, dados := c.fazer(rota.metodo, rota.caminho, corpo, false)
			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("%s %s: esperava 401, recebeu %d (%v)", rota.metodo, rota.caminho, resp.StatusCode, dados)
			}
		})
	}
}

// TestAvaliacaoComSessao verifica formato de erro básico quando autenticado.
func TestAvaliacaoComSessao(t *testing.T) {
	c, b, _ := preparar(t, Config{})
	criarConta(t, b, "prof@escola.br", false)
	c.entrar("prof@escola.br")

	// Sem parâmetros obrigatórios → 400.
	t.Run("listar objetivos sem parâmetros → 400", func(t *testing.T) {
		resp, dados := c.fazer("GET", "/api/v1/turmas/00000000-0000-0000-0000-000000000001/objetivos", nil, false)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("esperava 400, recebeu %d (%v)", resp.StatusCode, dados)
		}
		if codigoErro(dados) != "CORPO_INVALIDO" {
			t.Errorf("esperava CORPO_INVALIDO, obteve %s", codigoErro(dados))
		}
	})

	// ID inválido na rota → 404.
	t.Run("ID inválido na rota → 404", func(t *testing.T) {
		// DELETE exige CSRF.
		resp, dados := c.fazer("DELETE", "/api/v1/objetivos/nao-e-uuid", nil, true)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("esperava 404, recebeu %d (%v)", resp.StatusCode, dados)
		}
	})

	// Lote vazio de avaliações → 400.
	t.Run("lote vazio de avaliações → 400", func(t *testing.T) {
		resp, dados := c.fazer("PUT", "/api/v1/avaliacoes", map[string]any{
			"turmaId":      "00000000-0000-0000-0000-000000000001",
			"disciplinaId": "00000000-0000-0000-0000-000000000001",
			"periodoId":    "00000000-0000-0000-0000-000000000001",
			"alteracoes":   []any{},
		}, true)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("esperava 400, recebeu %d (%v)", resp.StatusCode, dados)
		}
	})

	// CSRF obrigatório em escritas.
	t.Run("PATCH sem CSRF → 403", func(t *testing.T) {
		resp, dados := c.fazer("PATCH", "/api/v1/objetivos/00000000-0000-0000-0000-000000000001",
			map[string]any{"descricao": "x"}, false)
		if resp.StatusCode != http.StatusForbidden || codigoErro(dados) != "CSRF_INVALIDO" {
			t.Errorf("esperava 403 CSRF_INVALIDO, recebeu %d %s", resp.StatusCode, codigoErro(dados))
		}
	})
}
