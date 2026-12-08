package api

import (
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

// A impressão obrigatória nunca é recusada por falta de objeto (revisão de segurança, Important 1).
func TestImpressaoObrigatoriaNuncaRecusadaPorFaltaDeObjeto(t *testing.T) {
	a := novoAmbienteAud(t, Config{})
	post := func(c *cliente, corpo map[string]any) *http.Response {
		resp, _ := c.bruto("POST", "/api/v1/auditoria/impressao", corpo, true, nil)
		return resp
	}
	t.Run("CT-M7b o instrutor imprime a presença da sua atividade e o registro existe", func(t *testing.T) {
		c := a.entrar(t, emailInstr)
		if resp := post(c, map[string]any{"tela": "contraturno.presenca", "atividadeId": a.atividade.String()}); resp.StatusCode != 204 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if n := a.contar(t, `tela = 'contraturno.presenca' AND acao = 'impressao' AND cadeia = 'permanente' AND usuario_id = $1
			AND entidade = 'contraturno_atividade' AND entidade_id = $2`, a.ids[emailInstr], a.atividade); n != 1 {
			t.Fatalf("registros = %d", n)
		}
	})
	t.Run("CT-M7b o instrutor não imprime a presença da atividade de outro (404, sem registro)", func(t *testing.T) {
		c := a.entrar(t, emailInstr)
		if resp := post(c, map[string]any{"tela": "contraturno.presenca", "atividadeId": a.atividadeAlheia.String()}); resp.StatusCode != 404 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if n := a.contar(t, `acao = 'impressao' AND entidade_id = $1`, a.atividadeAlheia); n != 0 {
			t.Errorf("registros = %d", n)
		}
	})
	t.Run("CT-M7b presença com turmaId do seletor: o objeto da tela é a atividade, e a turma é ignorada", func(t *testing.T) {
		c := a.entrar(t, emailInstr)
		if resp := post(c, map[string]any{"tela": "contraturno.presenca", "turmaId": a.turma1.String(), "atividadeId": a.atividade.String()}); resp.StatusCode != 204 {
			t.Fatalf("status %d", resp.StatusCode)
		}
	})
	t.Run("CT-M7b matrículas do contraturno sem objeto: o instrutor imprime e o registro existe", func(t *testing.T) {
		c := a.entrar(t, emailInstr)
		if resp := post(c, map[string]any{"tela": "contraturno.matriculas"}); resp.StatusCode != 204 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if n := a.contar(t, `tela = 'contraturno.matriculas' AND acao = 'impressao' AND entidade IS NULL AND cadeia = 'permanente'`); n != 1 {
			t.Fatalf("registros = %d", n)
		}
	})
	t.Run("CT-M7b a administração imprime auditoria.consulta e o registro existe", func(t *testing.T) {
		c := a.entrar(t, emailAdmin)
		if resp := post(c, map[string]any{"tela": "auditoria.consulta"}); resp.StatusCode != 204 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if n := a.contar(t, `tela = 'auditoria.consulta' AND acao = 'impressao' AND entidade IS NULL AND cadeia = 'permanente' AND usuario_id = $1`, a.ids[emailAdmin]); n != 1 {
			t.Fatalf("registros = %d", n)
		}
	})
	t.Run("CT-M7b painel sem turma grava com a entidade vazia, mesmo para professor", func(t *testing.T) {
		c := a.entrar(t, emailRegente)
		if resp := post(c, map[string]any{"tela": "painel"}); resp.StatusCode != 204 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if n := a.contar(t, `tela = 'painel' AND acao = 'impressao' AND entidade IS NULL AND cadeia = 'permanente' AND usuario_id = $1`, a.ids[emailRegente]); n != 1 {
			t.Fatalf("registros = %d", n)
		}
	})
	t.Run("CT-M7b tela de aluno sem turma também grava (entidade vazia)", func(t *testing.T) {
		c := a.entrar(t, emailRegente)
		if resp := post(c, map[string]any{"tela": "boletim"}); resp.StatusCode != 204 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if n := a.contar(t, `tela = 'boletim' AND acao = 'impressao' AND entidade IS NULL AND cadeia = 'permanente'`); n != 1 {
			t.Fatalf("registros = %d", n)
		}
	})
	t.Run("CT-M7b aluno sem turmaId: a turma vem do aluno e o vínculo é conferido", func(t *testing.T) {
		c := a.entrar(t, emailRegente)
		if resp := post(c, map[string]any{"tela": "boletim", "alunoId": a.aluno1.String()}); resp.StatusCode != 204 {
			t.Fatalf("aluno da própria turma: %d", resp.StatusCode)
		}
		if resp := post(c, map[string]any{"tela": "boletim", "alunoId": a.aluno2.String()}); resp.StatusCode != 404 {
			t.Fatalf("aluno de turma alheia: %d", resp.StatusCode)
		}
	})
	t.Run("CT-M7b o professor especialista imprime o boletim da turma em que tem vínculo de disciplina", func(t *testing.T) {
		c := a.entrar(t, emailEspec)
		if resp := post(c, map[string]any{"tela": "boletim", "turmaId": a.turma3.String()}); resp.StatusCode != 204 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if resp := post(c, map[string]any{"tela": "boletim", "turmaId": a.turma1.String()}); resp.StatusCode != 404 {
			t.Fatalf("turma sem vínculo: %d", resp.StatusCode)
		}
	})
	t.Run("CT-M7b professor não imprime telas admin.* nem auditoria.* (404), com ou sem objeto", func(t *testing.T) {
		c := a.entrar(t, emailRegente)
		for _, tela := range []string{"admin.escola", "admin.auditoria", "auditoria.verificacao"} {
			if resp := post(c, map[string]any{"tela": tela}); resp.StatusCode != 404 {
				t.Errorf("%s: status %d", tela, resp.StatusCode)
			}
		}
	})
}

// M2: limite de taxa por usuário nos avisos de impressão.
func TestImpressaoTemLimiteDeTaxaPorUsuario(t *testing.T) {
	a := novoAmbienteAud(t, Config{ImpressoesPorMin: 5})
	c := a.entrar(t, emailRegente)
	outro := a.entrar(t, emailAdmin)
	status := func(c *cliente) int {
		resp, _ := c.bruto("POST", "/api/v1/auditoria/impressao", map[string]any{"tela": "painel"}, true, nil)
		return resp.StatusCode
	}
	for i := 0; i < 5; i++ {
		if s := status(c); s != 204 {
			t.Fatalf("aviso %d: %d", i+1, s)
		}
	}
	if s := status(c); s != 429 {
		t.Errorf("o sexto aviso no minuto deveria dar 429, deu %d", s)
	}
	if s := status(outro); s != 204 {
		t.Errorf("o limite é por usuário: outro usuário deu %d", s)
	}
}

// O segredo público nunca é usado em silêncio fora do desenvolvimento.
func TestRoteadorSemSegredoDeDispositivoForaDoDesenvolvimento(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	for _, amb := range []string{"producao", "homologacao"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: NovoRoteador deveria falhar sem SegredoDispositivo", amb)
				}
			}()
			NovoRoteador(Servicos{}, Config{Ambiente: amb}, log)
		}()
	}
	NovoRoteador(Servicos{}, Config{Ambiente: "desenvolvimento"}, log)
	NovoRoteador(Servicos{}, Config{Ambiente: "producao", SegredoDispositivo: []byte("0123456789abcdef0123456789abcdef")}, log)
}

// M4: o filtro de entidade só aceita o formato dos nomes gravados.
func TestFiltroDeEntidadeFormato(t *testing.T) {
	a := novoAmbienteAud(t, Config{})
	admin := a.entrar(t, emailAdmin)
	for _, q := range []string{"entidade=Aluno", "entidade=aluno%27%20OR%201%3D1", "entidade=aluno-1", "entidade=" + strings.Repeat("a", 61), "entidade=aluno%20x"} {
		resp, b := admin.bruto("GET", "/api/v1/auditoria?"+q, nil, false, nil)
		if resp.StatusCode != 400 || !strings.Contains(string(b), "FILTRO_INVALIDO") {
			t.Errorf("%s: %d %s", q, resp.StatusCode, b)
		}
	}
	for _, q := range []string{"entidade=aluno", "entidade=objetivo_turma", "entidade="} {
		if resp, b := admin.bruto("GET", "/api/v1/auditoria?"+q, nil, false, nil); resp.StatusCode != 200 {
			t.Errorf("%s: %d %s", q, resp.StatusCode, b)
		}
	}
}
