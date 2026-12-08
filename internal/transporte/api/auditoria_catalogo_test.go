package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"alcance/internal/dominio"
	"alcance/internal/servico/auditoria"
)

func roteadorReal(t *testing.T) chi.Routes {
	t.Helper()
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	r, ok := NovoRoteador(Servicos{}, Config{}, log).(chi.Routes)
	if !ok {
		t.Fatal("o roteador não expõe as rotas do chi")
	}
	return r
}

// P2 do contrato M7b: toda rota de /api/v1 tem tela e ação no catálogo.
func TestTodaRotaTemTelaEAcao(t *testing.T) {
	if err := conferirCatalogo(roteadorReal(t), catalogoRotas, auditoria.CatalogoPadrao()); err != nil {
		t.Fatalf("catálogo de auditoria incompleto:\n%v", err)
	}
}

// O teste do teste: uma rota a mais, sem entrada no catálogo, faz a conferência falhar e nomear a rota.
func TestRotaSemMapeamentoFalha(t *testing.T) {
	telas := auditoria.CatalogoPadrao()
	casos := []struct {
		nome     string
		montar   func(r chi.Router)
		catalogo map[string]EntradaCatalogo
		contem   string
	}{
		{
			"CT-M7b rota sem mapeamento falha e nomeia a rota",
			func(r chi.Router) {
				r.Get("/api/v1/coisas", func(http.ResponseWriter, *http.Request) {})
				r.Post("/api/v1/coisas/{id}", func(http.ResponseWriter, *http.Request) {})
			},
			map[string]EntradaCatalogo{"GET /api/v1/coisas": leitura("alunos")},
			"rota sem tela de auditoria: POST /api/v1/coisas/{id} (inclua em catalogo_auditoria.go)",
		},
		{
			"CT-M7b tela inexistente falha",
			func(r chi.Router) { r.Get("/api/v1/coisas", func(http.ResponseWriter, *http.Request) {}) },
			map[string]EntradaCatalogo{"GET /api/v1/coisas": leitura("tela.que.nao.existe")},
			`tela inexistente "tela.que.nao.existe"`,
		},
		{
			"CT-M7b ação implícita indisponível na tela falha",
			func(r chi.Router) { r.Delete("/api/v1/coisas", func(http.ResponseWriter, *http.Request) {}) },
			// admin.email não tem exclusão, nem cadastro: só alteração; sessao não tem cadastro/exclusão;
			// painel não tem escrita nenhuma.
			map[string]EntradaCatalogo{"DELETE /api/v1/coisas": escrita("painel")},
			`a tela "painel" não tem a ação do tipo "escrita" disponível`,
		},
		{
			"CT-M7b entrada do catálogo sem rota (rota morta) falha",
			func(r chi.Router) { r.Get("/api/v1/coisas", func(http.ResponseWriter, *http.Request) {}) },
			map[string]EntradaCatalogo{
				"GET /api/v1/coisas": leitura("alunos"),
				"GET /api/v1/antiga": leitura("alunos"),
			},
			"entrada do catálogo sem rota correspondente: GET /api/v1/antiga",
		},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := chi.NewRouter()
			c.montar(r)
			err := conferirCatalogo(r, c.catalogo, telas)
			if err == nil || !strings.Contains(err.Error(), c.contem) {
				t.Fatalf("esperava erro contendo %q, veio %v", c.contem, err)
			}
		})
	}
	t.Run("CT-M7b rota fora de /api/v1 não exige entrada", func(t *testing.T) {
		r := chi.NewRouter()
		r.Get("/saude", func(http.ResponseWriter, *http.Request) {})
		if err := conferirCatalogo(r, map[string]EntradaCatalogo{}, telas); err != nil {
			t.Fatalf("/saude está fora do catálogo: %v", err)
		}
	})
}

// Toda entrada do catálogo aponta para uma rota que existe (a conferência cobre os dois sentidos).
func TestCatalogoSemRotaMorta(t *testing.T) {
	err := conferirCatalogo(roteadorReal(t), catalogoRotas, auditoria.CatalogoPadrao())
	if err != nil && strings.Contains(err.Error(), "sem rota correspondente") {
		t.Fatalf("rota morta no catálogo:\n%v", err)
	}
}

// O mapa do frontend (web/src/auditoria/telas.json, Tarefa 7) só pode citar telas do catálogo.
// Enquanto o arquivo não existe, não há o que conferir.
func TestTelasDoFrontendExistem(t *testing.T) {
	bruto, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "src", "auditoria", "telas.json"))
	if err != nil {
		return
	}
	var mapa map[string]string
	if err := json.Unmarshal(bruto, &mapa); err != nil {
		var lista []struct{ Tela string }
		if err2 := json.Unmarshal(bruto, &lista); err2 != nil {
			t.Fatalf("telas.json ilegível: %v", err)
		}
		for _, e := range lista {
			mapa = map[string]string{e.Tela: e.Tela}
		}
	}
	cat := auditoria.CatalogoPadrao()
	for rota, tela := range mapa {
		if _, ok := cat.Tela(tela); !ok {
			t.Errorf("telas.json: %q aponta para a tela inexistente %q", rota, tela)
			continue
		}
		// O aviso de impressão do frontend vale para toda tela mapeada do layout autenticado
		// (contrato 5.7). As telas de sessão (entrada e senha) ficam fora desse layout e
		// nunca enviam aviso, por isso não têm a célula de impressão.
		// notas.exame (M9b) não imprime nem exporta (contrato do M9, 8.2: matriz LOOO--): o exame sai no boletim, que já
		// registra a impressão. O frontend da T21 decide se a rota /notas/exame envia o aviso.
		if tela == "sessao" || tela == "notas.exame" {
			continue
		}
		if _, ok := cat.Celula(tela, dominio.AcaoImpressao); !ok {
			t.Errorf("telas.json: %q (%s) não tem a célula de impressão no catálogo", rota, tela)
		}
	}
}

// A tela do exame (M9b) é LOOO--: sem impressão nem exportação, e com as três escritas obrigatórias.
func TestTelaDoExameNoCatalogo(t *testing.T) {
	cat := auditoria.CatalogoPadrao()
	if _, ok := cat.Tela("notas.exame"); !ok {
		t.Fatal("tela notas.exame fora do catálogo")
	}
	for _, a := range []dominio.AcaoAuditoria{dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao} {
		if c, ok := cat.Celula("notas.exame", a); !ok || !c.Obrigatoria {
			t.Errorf("notas.exame %s: precisa existir e ser obrigatória (%+v)", a, c)
		}
	}
	for _, a := range []dominio.AcaoAuditoria{dominio.AcaoImpressao, dominio.AcaoExportacao} {
		if _, ok := cat.Celula("notas.exame", a); ok {
			t.Errorf("notas.exame não tem a célula de %s", a)
		}
	}
}

// As três telas do M9a (matriz do contrato do M9, 8.2, e a correção de notas.grade) estão no catálogo, com a célula de
// impressão que o telas.json do frontend exige de toda tela mapeada. Vale mesmo antes de o frontend do M9a chegar ao branch.
func TestTelasDoM9aNoCatalogo(t *testing.T) {
	cat := auditoria.CatalogoPadrao()
	for tela, matriz := range map[string]string{"turmas.modalidade": "DOO-L-", "instrumentos": "DOOOL-", "notas.grade": "LOOOO-"} {
		if _, ok := cat.Tela(tela); !ok {
			t.Errorf("tela %s fora do catálogo", tela)
			continue
		}
		if c, ok := cat.Celula(tela, dominio.AcaoImpressao); !ok {
			t.Errorf("a tela %s não tem a célula de impressão", tela)
		} else if c.Obrigatoria != (matriz[4] == 'O') {
			t.Errorf("tela %s: impressão obrigatória = %v, matriz %s", tela, c.Obrigatoria, matriz)
		}
	}
}
