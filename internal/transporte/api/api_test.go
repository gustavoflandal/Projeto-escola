package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/usuarios"
	"alcance/internal/testebanco"
)

type correioNulo struct{ ultimo string }

func (c *correioNulo) Enviar(_ context.Context, _, _, corpo string) error {
	c.ultimo = corpo
	return nil
}

type cliente struct {
	t      *testing.T
	srv    *httptest.Server
	cookie *http.Cookie
	csrf   string
}

const senha = "Giz-e-Lousa-2026"

func preparar(t *testing.T, cfg Config) (*cliente, *repositorio.Banco, *correioNulo) {
	t.Helper()
	b := testebanco.Novo(t)
	c := &correioNulo{}
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	auth := autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b}, c, autenticacao.Config{URLPublica: "http://x"}, log)
	svc := Servicos{
		Auth:      auth,
		Escolar:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, nil),
		Usuarios:  usuarios.Novo(aplicacao.ArmazemUsuarios{Banco: b}),
		Diario:    diario.Novo(aplicacao.ArmazemDiario{Banco: b}, nil),
		Avaliacao: avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b}),
	}
	srv := httptest.NewServer(NovoRoteador(svc, cfg, log))
	t.Cleanup(srv.Close)
	return &cliente{t: t, srv: srv}, b, c
}

func criarConta(t *testing.T, b *repositorio.Banco, email string, trocarSenha bool) {
	t.Helper()
	hash, _ := autenticacao.GerarHashSenha(senha)
	_, err := b.Repos().CriarUsuario(context.Background(),
		dominio.Usuario{Nome: "Professora A", Email: email, Perfil: dominio.PerfilProfessor, Ativo: true, TrocarSenha: trocarSenha}, hash)
	if err != nil {
		t.Fatal(err)
	}
}

// fazer envia a requisição com cookie e CSRF guardados (se houver).
func (c *cliente) fazer(metodo, caminho string, corpo any, csrf bool) (*http.Response, map[string]any) {
	c.t.Helper()
	var leitor io.Reader
	if corpo != nil {
		b, _ := json.Marshal(corpo)
		leitor = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(metodo, c.srv.URL+caminho, leitor)
	if corpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	if csrf {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	// Listas JSON chegam como {"_lista": [...]} para manter um único tipo de retorno.
	var bruto any
	_ = json.NewDecoder(resp.Body).Decode(&bruto)
	if l, ok := bruto.([]any); ok {
		return resp, map[string]any{"_lista": l}
	}
	dados, _ := bruto.(map[string]any)
	return resp, dados
}

func codigoErro(dados map[string]any) string {
	e, _ := dados["erro"].(map[string]any)
	s, _ := e["codigo"].(string)
	return s
}

func (c *cliente) entrar(email string) map[string]any {
	c.t.Helper()
	resp, dados := c.fazer("POST", "/api/v1/sessao", map[string]string{"email": email, "senha": senha}, false)
	if resp.StatusCode != 200 {
		c.t.Fatalf("login: status %d, %v", resp.StatusCode, dados)
	}
	for _, ck := range resp.Cookies() {
		if ck.Name == NomeCookieSessao {
			c.cookie = ck
		}
	}
	c.csrf, _ = dados["csrf"].(string)
	return dados
}

func TestLoginEEnvelope(t *testing.T) {
	c, b, _ := preparar(t, Config{CookieSeguro: true})
	criarConta(t, b, "prof@escola.br", false)

	t.Run("login define cookie seguro e devolve usuário sem hash", func(t *testing.T) {
		dados := c.entrar("prof@escola.br")
		if c.cookie == nil || !c.cookie.HttpOnly || !c.cookie.Secure || c.cookie.SameSite != http.SameSiteStrictMode {
			t.Fatalf("cookie sem HttpOnly/Secure/SameSite=Strict: %+v", c.cookie)
		}
		u := dados["usuario"].(map[string]any)
		if u["perfil"] != "professor" || u["trocarSenha"] != false {
			t.Errorf("usuário inesperado: %v", u)
		}
		corpo, _ := json.Marshal(dados)
		if strings.Contains(string(corpo), "argon2") || strings.Contains(string(corpo), "falhas") {
			t.Error("resposta expõe dados internos")
		}
	})

	casos := []struct {
		nome   string
		corpo  string
		tipo   string
		status int
		codigo string
	}{
		{"senha errada", `{"email":"prof@escola.br","senha":"errada-errada"}`, "application/json", 401, "CREDENCIAIS_INVALIDAS"},
		{"campo desconhecido", `{"email":"prof@escola.br","senha":"x","perfil":"administrador"}`, "application/json", 400, "CORPO_INVALIDO"},
		{"JSON malformado", `{"email":`, "application/json", 400, "CORPO_INVALIDO"},
		{"sem Content-Type JSON", `{"email":"a","senha":"b"}`, "text/plain", 400, "CORPO_INVALIDO"},
		{"dois objetos JSON", `{"email":"a","senha":"b"}{}`, "application/json", 400, "CORPO_INVALIDO"},
	}
	for _, cs := range casos {
		t.Run(cs.nome, func(t *testing.T) {
			resp, err := http.Post(c.srv.URL+"/api/v1/sessao", cs.tipo, strings.NewReader(cs.corpo))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			var dados map[string]any
			_ = json.NewDecoder(resp.Body).Decode(&dados)
			if resp.StatusCode != cs.status || codigoErro(dados) != cs.codigo {
				t.Fatalf("esperava %d %s, recebeu %d %v", cs.status, cs.codigo, resp.StatusCode, dados)
			}
			if m := dados["erro"].(map[string]any)["mensagem"]; m == "" || m == nil {
				t.Error("envelope sem mensagem")
			}
		})
	}
}

func TestSessaoECSRF(t *testing.T) {
	c, b, _ := preparar(t, Config{})
	criarConta(t, b, "prof@escola.br", false)

	resp, dados := c.fazer("GET", "/api/v1/eu", nil, false)
	if resp.StatusCode != 401 || codigoErro(dados) != "NAO_AUTENTICADO" {
		t.Fatalf("sem sessão: esperava 401 NAO_AUTENTICADO, recebeu %d %v", resp.StatusCode, dados)
	}

	c.entrar("prof@escola.br")
	resp, dados = c.fazer("GET", "/api/v1/eu", nil, false)
	if resp.StatusCode != 200 || dados["csrf"] != c.csrf {
		t.Fatalf("GET /eu: %d %v", resp.StatusCode, dados)
	}
	if turmas, ok := dados["turmas"].([]any); !ok || len(turmas) != 0 {
		t.Errorf("turmas deveria ser lista vazia no M0: %v", dados["turmas"])
	}

	resp, dados = c.fazer("DELETE", "/api/v1/sessao", nil, false)
	if resp.StatusCode != 403 || codigoErro(dados) != "CSRF_INVALIDO" {
		t.Fatalf("escrita sem CSRF: esperava 403 CSRF_INVALIDO, recebeu %d %v", resp.StatusCode, dados)
	}
	salvo := c.csrf
	c.csrf = "token-falso"
	if resp, _ = c.fazer("DELETE", "/api/v1/sessao", nil, true); resp.StatusCode != 403 {
		t.Fatalf("CSRF errado deveria dar 403, deu %d", resp.StatusCode)
	}
	c.csrf = salvo
	if resp, _ = c.fazer("DELETE", "/api/v1/sessao", nil, true); resp.StatusCode != 204 {
		t.Fatalf("logout: esperava 204, recebeu %d", resp.StatusCode)
	}
	if resp, _ = c.fazer("GET", "/api/v1/eu", nil, false); resp.StatusCode != 401 {
		t.Fatalf("após logout: esperava 401, recebeu %d", resp.StatusCode)
	}
}

func TestTrocaObrigatoria(t *testing.T) {
	c, b, _ := preparar(t, Config{})
	criarConta(t, b, "prof@escola.br", true)
	dados := c.entrar("prof@escola.br")
	if dados["usuario"].(map[string]any)["trocarSenha"] != true {
		t.Fatal("deveria informar troca obrigatória")
	}

	resp, d := c.fazer("POST", "/api/v1/senha/troca", map[string]string{"senhaAtual": senha, "novaSenha": "curta"}, true)
	if resp.StatusCode != 422 || codigoErro(d) != "SENHA_FRACA" {
		t.Fatalf("esperava 422 SENHA_FRACA, recebeu %d %v", resp.StatusCode, d)
	}
	if campos, _ := d["erro"].(map[string]any)["campos"].(map[string]any); campos["novaSenha"] == nil {
		t.Error("SENHA_FRACA deveria trazer campos.novaSenha")
	}
	resp, _ = c.fazer("POST", "/api/v1/senha/troca", map[string]string{"senhaAtual": senha, "novaSenha": "Caderno-Azul-77"}, true)
	if resp.StatusCode != 204 {
		t.Fatalf("troca válida: esperava 204, recebeu %d", resp.StatusCode)
	}
	_, d = c.fazer("GET", "/api/v1/eu", nil, false)
	if d["usuario"].(map[string]any)["trocarSenha"] != false {
		t.Error("trocarSenha deveria estar falso após a troca")
	}
}

// O bloqueio de rotas durante a troca obrigatória é testado diretamente no
// middleware, porque no M0 ainda não há rota de negócio atrás dele.
func TestExigirSenhaTrocada(t *testing.T) {
	s := &Servidor{log: slog.New(slog.NewJSONHandler(io.Discard, nil))}
	alvo := s.exigirSenhaTrocada(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	for _, c := range []struct {
		trocar bool
		status int
	}{{true, 403}, {false, 200}} {
		req := httptest.NewRequest("GET", "/api/v1/qualquer", nil)
		req = req.WithContext(context.WithValue(req.Context(), chaveAutenticado,
			autenticacao.Autenticado{Usuario: dominio.Usuario{TrocarSenha: c.trocar}}))
		rec := httptest.NewRecorder()
		alvo.ServeHTTP(rec, req)
		if rec.Code != c.status {
			t.Errorf("trocarSenha=%v: esperava %d, recebeu %d", c.trocar, c.status, rec.Code)
		}
		if c.trocar && !strings.Contains(rec.Body.String(), "TROCA_SENHA_OBRIGATORIA") {
			t.Error("corpo sem TROCA_SENHA_OBRIGATORIA")
		}
	}
}

func TestRecuperacaoPorHTTP(t *testing.T) {
	c, b, correio := preparar(t, Config{})
	criarConta(t, b, "prof@escola.br", false)

	for _, email := range []string{"prof@escola.br", "ninguem@escola.br"} {
		resp, _ := c.fazer("POST", "/api/v1/senha/recuperacao", map[string]string{"email": email}, false)
		if resp.StatusCode != 202 {
			t.Fatalf("%s: esperava 202 (não revela existência), recebeu %d", email, resp.StatusCode)
		}
	}
	i := strings.Index(correio.ultimo, "token=")
	if i < 0 {
		t.Fatal("e-mail sem token")
	}
	token := strings.Fields(correio.ultimo[i+len("token="):])[0]
	resp, d := c.fazer("POST", "/api/v1/senha/redefinicao", map[string]string{"token": "invalido", "novaSenha": "Mochila-Verde-21"}, false)
	if resp.StatusCode != 422 || codigoErro(d) != "TOKEN_INVALIDO" {
		t.Fatalf("esperava 422 TOKEN_INVALIDO, recebeu %d %v", resp.StatusCode, d)
	}
	if resp, _ = c.fazer("POST", "/api/v1/senha/redefinicao", map[string]string{"token": token, "novaSenha": "Mochila-Verde-21"}, false); resp.StatusCode != 204 {
		t.Fatalf("redefinição: esperava 204, recebeu %d", resp.StatusCode)
	}
}

func TestLimitePorIP(t *testing.T) {
	c, _, _ := preparar(t, Config{LoginsPorMin: 3})
	var ultimo int
	var dados map[string]any
	for i := 0; i < 4; i++ {
		var resp *http.Response
		resp, dados = c.fazer("POST", "/api/v1/sessao", map[string]string{"email": "x@y.z", "senha": "abcdefghijk"}, false)
		ultimo = resp.StatusCode
	}
	if ultimo != 429 || codigoErro(dados) != "MUITAS_REQUISICOES" {
		t.Fatalf("4ª requisição em 1 min deveria dar 429, deu %d %v", ultimo, dados)
	}
}

// X-Forwarded-For só vale quando a conexão vem de um proxy declarado (achado da revisão do M0).
func TestIPNaoForjavel(t *testing.T) {
	tentar := func(c *cliente, xff string) int {
		req, _ := http.NewRequest("POST", c.srv.URL+"/api/v1/sessao", strings.NewReader(`{"email":"x@y.z","senha":"abcdefghijk"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", xff)
		req.Header.Set("X-Real-IP", xff)
		req.Header.Set("True-Client-IP", xff)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	t.Run("sem proxy declarado, cabeçalhos são ignorados", func(t *testing.T) {
		c, _, _ := preparar(t, Config{LoginsPorMin: 2})
		ultimo := 0
		for i := 0; i < 3; i++ {
			ultimo = tentar(c, fmt.Sprintf("203.0.113.%d", i)) // IP "novo" a cada tentativa
		}
		if ultimo != 429 {
			t.Fatalf("trocar o X-Forwarded-For não pode escapar do limite; 3ª tentativa deu %d", ultimo)
		}
	})

	t.Run("com proxy declarado, o IP vem do X-Forwarded-For", func(t *testing.T) {
		c, _, _ := preparar(t, Config{LoginsPorMin: 2, ProxiesConfiaveis: []string{"127.0.0.0/8", "::1/128"}})
		for i := 0; i < 3; i++ {
			if s := tentar(c, fmt.Sprintf("203.0.113.%d", i)); s == 429 {
				t.Fatalf("clientes distintos atrás do proxy não devem dividir o limite (tentativa %d)", i)
			}
		}
	})
}

func TestLimitadorTetoDeChaves(t *testing.T) {
	agora := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := novoLimitador(5, func() time.Time { return agora })
	for i := 0; i < maxChaves; i++ {
		l.permitir(fmt.Sprintf("ip-%d", i))
	}
	if l.permitir("ip-novo") {
		t.Fatal("com o mapa cheio e chaves recentes, chave nova deve ser recusada")
	}
	if !l.permitir("ip-1") {
		t.Fatal("chave já conhecida continua sendo atendida")
	}
	agora = agora.Add(3 * time.Minute)
	if !l.permitir("ip-novo") {
		t.Fatal("depois da limpeza das chaves inativas, chave nova deve ser aceita")
	}
}

func TestLimitadorRecarrega(t *testing.T) {
	agora := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := novoLimitador(2, func() time.Time { return agora })
	if !l.permitir("a") || !l.permitir("a") || l.permitir("a") {
		t.Fatal("capacidade de 2 por minuto não respeitada")
	}
	if !l.permitir("b") {
		t.Fatal("chaves diferentes não compartilham balde")
	}
	agora = agora.Add(30 * time.Second)
	if !l.permitir("a") {
		t.Fatal("deveria recarregar 1 ficha em 30 s")
	}
}

func TestCabecalhosESaude(t *testing.T) {
	c, _, _ := preparar(t, Config{CookieSeguro: true, VerificarSaude: func(context.Context) error { return nil }})
	resp, dados := c.fazer("GET", "/saude", nil, false)
	if resp.StatusCode != 200 || dados["situacao"] != "ok" {
		t.Fatalf("saúde: %d %v", resp.StatusCode, dados)
	}
	for _, h := range []string{"Content-Security-Policy", "X-Content-Type-Options", "X-Frame-Options", "Strict-Transport-Security", "Referrer-Policy"} {
		if resp.Header.Get(h) == "" {
			t.Errorf("cabeçalho %s ausente", h)
		}
	}
	resp, dados = c.fazer("GET", "/api/v1/nao-existe", nil, false)
	if resp.StatusCode != 404 || codigoErro(dados) != "ROTA_INEXISTENTE" {
		t.Fatalf("rota inexistente: %d %v", resp.StatusCode, dados)
	}
}

func TestServirSPA(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>alcance</html>"), 0o644)
	_ = os.MkdirAll(filepath.Join(dir, "assets"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("console.log(1)"), 0o644)
	c, _, _ := preparar(t, Config{WebDir: dir})

	// Tentativas de sair do diretório: o servidor recusa ou devolve o index, nunca o arquivo.
	for _, caminho := range []string{"/../../go.mod", "/..%2f..%2fgo.mod", "/assets/../../go.mod"} {
		resp, err := http.Get(c.srv.URL + caminho)
		if err != nil {
			t.Fatal(err)
		}
		corpo, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if strings.Contains(string(corpo), "module ") {
			t.Errorf("%s: vazou arquivo fora do diretório", caminho)
		}
	}

	for caminho, esperado := range map[string]string{
		"/":              "alcance",
		"/chamada":       "alcance", // rota do SPA cai no index.html
		"/assets/app.js": "console.log(1)",
	} {
		resp, err := http.Get(c.srv.URL + caminho)
		if err != nil {
			t.Fatal(err)
		}
		corpo, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(corpo), esperado) {
			t.Errorf("%s: esperava %q, recebeu %q", caminho, esperado, corpo)
		}
	}
	if resp, _ := c.fazer("GET", "/api/v1/nao-existe", nil, false); resp.StatusCode != 404 {
		t.Error("rota de API inexistente não pode cair no SPA")
	}
}
