package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/auditoria"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/contraturno"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/usuarios"
	"alcance/internal/testebanco"
)

// gravadorQueFalha derruba a gravação síncrona da auditoria (caminho S) sob demanda.
type gravadorQueFalha struct {
	*repositorio.Repos
	falha *atomic.Bool
}

func (g gravadorQueFalha) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	if g.falha.Load() {
		return errors.New("auditoria fora do ar (teste)")
	}
	return g.Repos.RegistrarAuditoria(ctx, reg)
}

type ambienteAud struct {
	srv   *httptest.Server
	b     *repositorio.Banco
	motor *auditoria.Motor
	sel   *auditoria.Selador
	falha *atomic.Bool
	agora atomic.Int64 // deslocamento do relógio do serviço, em ns

	svc Servicos // serviços do roteador de teste (a medição de P6 monta um segundo roteador sem a captura)
	cfg Config

	turma1, turma2, turma3, aluno1, aluno2 uuid.UUID
	atividade, atividadeAlheia             uuid.UUID
	ids                                    map[string]uuid.UUID
}

func (a *ambienteAud) relogio() time.Time { return time.Now().Add(time.Duration(a.agora.Load())) }

const (
	emailAdmin   = "admin@escola.br"
	emailCoord   = "coord@escola.br"
	emailRegente = "regente@escola.br"
	emailSemVinc = "semvinculo@escola.br"
	emailInstr   = "instrutor@escola.br"
	emailEspec   = "especialista@escola.br"
	emailInstr2  = "instrutor2@escola.br"
)

func novoAmbienteAud(t *testing.T, cfg Config) *ambienteAud {
	t.Helper()
	b := testebanco.Novo(t)
	ctx := context.Background()
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	a := &ambienteAud{b: b, falha: &atomic.Bool{}, ids: map[string]uuid.UUID{}}
	segredo := []byte(auditoria.SegredoDesenvolvimento)
	repos := b.Repos()
	cat := auditoria.CatalogoPadrao()
	pol := auditoria.NovaPolitica(cat)
	var err error
	if a.sel, err = auditoria.NovoSelador(segredo, repos, log); err != nil {
		t.Fatal(err)
	}
	a.motor, err = auditoria.NovoMotor(segredo, cat, pol, gravadorQueFalha{repos, a.falha}, log,
		auditoria.ConfigFila{Intervalo: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		fim, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = a.motor.Encerrar(fim)
	})
	audSvc, err := auditoria.NovoServico(aplicacao.ArmazemAuditoria{Banco: b}, a.motor, pol, cat, segredo, a.relogio)
	if err != nil {
		t.Fatal(err)
	}
	var prep aplicacao.Preparador = a.motor
	c := &correioNulo{}
	svc := Servicos{
		Auth:        autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b, Auditoria: prep}, c, autenticacao.Config{URLPublica: "http://x"}, log),
		Escolar:     escolar.Novo(aplicacao.ArmazemEscolar{Banco: b, Auditoria: prep}, nil),
		Usuarios:    usuarios.Novo(aplicacao.ArmazemUsuarios{Banco: b, Auditoria: prep}),
		Contraturno: contraturno.Novo(aplicacao.ArmazemContraturno{Banco: b, Auditoria: prep}),
		Auditoria:   audSvc,
	}
	a.svc, a.cfg = svc, cfg
	a.srv = httptest.NewServer(NovoRoteador(svc, cfg, log))
	t.Cleanup(a.srv.Close)

	hash, _ := autenticacao.GerarHashSenha(senha)
	novoUsuario := func(nome, email string, p dominio.Perfil) uuid.UUID {
		id, err := repos.CriarUsuario(ctx, dominio.Usuario{Nome: nome, Email: email, Perfil: p, Ativo: true}, hash)
		if err != nil {
			t.Fatal(err)
		}
		a.ids[email] = id
		return id
	}
	adminID := novoUsuario("Admin", emailAdmin, dominio.PerfilAdministrador)
	novoUsuario("Coordenação", emailCoord, dominio.PerfilCoordenacao)
	regenteID := novoUsuario("Regente", emailRegente, dominio.PerfilProfessor)
	regente2ID := novoUsuario("Regente 2", "regente2@escola.br", dominio.PerfilProfessor)
	novoUsuario("Sem vínculo", emailSemVinc, dominio.PerfilProfessor)
	instrID := novoUsuario("Instrutor", emailInstr, dominio.PerfilInstrutor)
	instr2ID := novoUsuario("Instrutor 2", emailInstr2, dominio.PerfilInstrutor)
	especID := novoUsuario("Especialista", emailEspec, dominio.PerfilProfessor)

	admin := dominio.Ator{UsuarioID: adminID, Perfil: dominio.PerfilAdministrador}
	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	ano, err := svc.Escolar.CriarAnoLetivo(ctx, admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)}, {Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)}, {Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)}}})
	if err != nil {
		t.Fatal(err)
	}
	t1, err := svc.Escolar.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &regenteID})
	if err != nil {
		t.Fatal(err)
	}
	t2, err := svc.Escolar.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "5ºA", Turno: dominio.TurnoManha, RegenteID: &regente2ID})
	if err != nil {
		t.Fatal(err)
	}
	nasc := dominio.NovaData(2016, 1, 1)
	n1, n2 := "Ana Souza", "Bruno Lima"
	al1, err := svc.Escolar.CriarAluno(ctx, admin, t1.ID, escolar.DadosAluno{Nome: &n1, DataNascimento: &nasc})
	if err != nil {
		t.Fatal(err)
	}
	al2, err := svc.Escolar.CriarAluno(ctx, admin, t2.ID, escolar.DadosAluno{Nome: &n2, DataNascimento: &nasc})
	if err != nil {
		t.Fatal(err)
	}
	a.turma1, a.turma2, a.aluno1, a.aluno2 = t1.ID, t2.ID, al1.ID, al2.ID
	// Turma por disciplina: o professor especialista tem vínculo de disciplina, e não de regência.
	var discID uuid.UUID // o catálogo de disciplinas já vem semeado pela migração
	if err := b.Pool.QueryRow(ctx, `SELECT id FROM disciplina WHERE ativa ORDER BY ordem LIMIT 1`).Scan(&discID); err != nil {
		t.Fatal(err)
	}
	t3, err := svc.Escolar.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "6ºC", Turno: dominio.TurnoTarde, Organizacao: dominio.OrganizacaoPorDisciplina})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Escolar.DefinirVinculos(ctx, admin, t3.ID, []escolar.VinculoNovo{{DisciplinaID: discID, ProfessorID: &especID}}); err != nil {
		t.Fatal(err)
	}
	a.turma3 = t3.ID
	for i, resp := range []uuid.UUID{instrID, instr2ID} {
		at, err := svc.Contraturno.CriarAtividade(ctx, dominio.CriarAtividadeReq{Nome: "Xadrez " + string(rune('A'+i)), ResponsavelID: resp,
			DiasSemanaN: []int{2}, HoraInicio: "14:00", HoraFim: "15:00"}, admin)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			a.atividade = at.ID
		} else {
			a.atividadeAlheia = at.ID
		}
	}
	return a
}

// entrar devolve um cliente autenticado como o e-mail.
func (a *ambienteAud) entrar(t *testing.T, email string) *cliente {
	t.Helper()
	c := &cliente{t: t, srv: a.srv}
	c.entrar(email)
	return c
}

// bruto envia a requisição e devolve a resposta com o corpo lido.
func (c *cliente) bruto(metodo, caminho string, corpo any, csrf bool, cab map[string]string) (*http.Response, []byte) {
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
	for k, v := range cab {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, b
}

func (a *ambienteAud) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := a.b.Pool.QueryRow(context.Background(), `SELECT count(*) FROM auditoria WHERE `+sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// esperar aguarda a fila gravar (ela grava a cada 50 ms nos testes) até a contagem chegar a quer.
func (a *ambienteAud) esperar(t *testing.T, quer int, sql string, args ...any) {
	t.Helper()
	limite := time.Now().Add(5 * time.Second)
	for {
		n := a.contar(t, sql, args...)
		if n == quer {
			return
		}
		if time.Now().After(limite) {
			t.Fatalf("esperava %d registros (%s), há %d", quer, sql, n)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// estavel confere que a contagem continua a mesma depois de a fila ter tido tempo de gravar.
func (a *ambienteAud) estavel(t *testing.T, quer int, sql string, args ...any) {
	t.Helper()
	time.Sleep(300 * time.Millisecond)
	if n := a.contar(t, sql, args...); n != quer {
		t.Fatalf("esperava %d registros (%s), há %d", quer, sql, n)
	}
}

func (a *ambienteAud) umRegistroDeAuditoria(t *testing.T) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := a.b.Pool.QueryRow(context.Background(), `SELECT id FROM auditoria ORDER BY ocorrido_em DESC LIMIT 1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func corpoConfig(versao int, celulas ...map[string]any) map[string]any {
	if celulas == nil {
		celulas = []map[string]any{}
	}
	return map[string]any{"versao": versao, "retencaoAcessoMeses": 12, "celulas": celulas}
}

// ---- Matriz de autorização -------------------------------------------------------------------

func TestMatrizAutorizacaoAuditoria(t *testing.T) {
	a := novoAmbienteAud(t, Config{})
	id := a.umRegistroDeAuditoria(t)
	impressao := map[string]any{"tela": "boletim", "turmaId": a.turma1.String()}

	type rota struct {
		nome, metodo, caminho string
		corpo                 any
		csrf                  bool
		quer                  map[string]int
	}
	papeis := []string{emailAdmin, emailCoord, emailRegente, emailEspec, emailSemVinc, emailInstr, ""}
	leituraAdmin := map[string]int{emailAdmin: 200, emailCoord: 200, emailRegente: 404, emailEspec: 404, emailSemVinc: 404, emailInstr: 404, "": 401}
	rotas := []rota{
		{"GET /auditoria", "GET", "/api/v1/auditoria", nil, false, leituraAdmin},
		{"GET /auditoria/{id}", "GET", "/api/v1/auditoria/" + id.String(), nil, false, leituraAdmin},
		{"GET /auditoria/exportacao", "GET", "/api/v1/auditoria/exportacao", nil, false, leituraAdmin},
		{"GET /auditoria/verificacao", "GET", "/api/v1/auditoria/verificacao", nil, false, leituraAdmin},
		{"GET /auditoria/configuracao", "GET", "/api/v1/auditoria/configuracao", nil, false, leituraAdmin},
		{"PUT /auditoria/configuracao", "PUT", "/api/v1/auditoria/configuracao", corpoConfig(1), true,
			map[string]int{emailAdmin: 200, emailCoord: 403, emailRegente: 404, emailEspec: 404, emailSemVinc: 404, emailInstr: 404, "": 401}},
		{"POST /auditoria/impressao", "POST", "/api/v1/auditoria/impressao", impressao, true,
			map[string]int{emailAdmin: 204, emailCoord: 204, emailRegente: 204, emailEspec: 404, emailSemVinc: 404, emailInstr: 404, "": 401}},
	}
	clientes := map[string]*cliente{}
	for _, p := range papeis {
		if p == "" {
			clientes[p] = &cliente{t: t, srv: a.srv}
			continue
		}
		clientes[p] = a.entrar(t, p)
	}
	for _, r := range rotas {
		for _, p := range papeis {
			nome := p
			if nome == "" {
				nome = "anônimo"
			}
			t.Run("CT-M7b "+r.nome+" como "+nome, func(t *testing.T) {
				c := clientes[p]
				c.t = t
				// A deduplicação de 10 s da impressão não pode mascarar o resultado de outro papel.
				resp, corpo := c.bruto(r.metodo, r.caminho, r.corpo, r.csrf && p != "", nil)
				if resp.StatusCode != r.quer[p] {
					t.Fatalf("status %d, esperava %d (corpo %s)", resp.StatusCode, r.quer[p], corpo)
				}
				if r.quer[p] == 404 && !strings.Contains(string(corpo), "NAO_ENCONTRADO") && !strings.Contains(string(corpo), "TURMA_NAO_ENCONTRADA") {
					t.Errorf("404 sem o código de não encontrado: %s", corpo)
				}
				if r.quer[p] == 403 && !strings.Contains(string(corpo), "SEM_PERMISSAO") {
					t.Errorf("403 sem SEM_PERMISSAO: %s", corpo)
				}
			})
		}
	}

	t.Run("CT-M7b PUT sem X-CSRF-Token responde 403 CSRF_INVALIDO", func(t *testing.T) {
		c := clientes[emailAdmin]
		c.t = t
		resp, corpo := c.bruto("PUT", "/api/v1/auditoria/configuracao", corpoConfig(1), false, nil)
		if resp.StatusCode != 403 || !strings.Contains(string(corpo), "CSRF_INVALIDO") {
			t.Fatalf("status %d: %s", resp.StatusCode, corpo)
		}
	})
	t.Run("CT-M7b professor em GET /auditoria/{id} existente responde igual ao inexistente", func(t *testing.T) {
		c := clientes[emailRegente]
		c.t = t
		r1, b1 := c.bruto("GET", "/api/v1/auditoria/"+id.String(), nil, false, nil)
		r2, b2 := c.bruto("GET", "/api/v1/auditoria/"+uuid.NewString(), nil, false, nil)
		if r1.StatusCode != 404 || r2.StatusCode != 404 || string(b1) != string(b2) {
			t.Fatalf("existente: %d %s; inexistente: %d %s", r1.StatusCode, b1, r2.StatusCode, b2)
		}
	})
	t.Run("CT-M7b impressão com turma fora do vínculo responde 404 e não grava", func(t *testing.T) {
		antes := a.contar(t, `acao = 'impressao'`)
		c := clientes[emailRegente]
		c.t = t
		resp, _ := c.bruto("POST", "/api/v1/auditoria/impressao", map[string]any{"tela": "boletim", "turmaId": a.turma2.String()}, true, nil)
		if resp.StatusCode != 404 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		a.estavel(t, antes, `acao = 'impressao'`)
	})
	t.Run("CT-M7b impressão com aluno de outra turma responde 404", func(t *testing.T) {
		antes := a.contar(t, `acao = 'impressao'`)
		c := clientes[emailAdmin]
		c.t = t
		resp, _ := c.bruto("POST", "/api/v1/auditoria/impressao",
			map[string]any{"tela": "boletim", "turmaId": a.turma1.String(), "alunoId": a.aluno2.String()}, true, nil)
		if resp.StatusCode != 404 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		a.estavel(t, antes, `acao = 'impressao'`)
	})
}

// ---- Impressão -------------------------------------------------------------------------------

func TestImpressao(t *testing.T) {
	a := novoAmbienteAud(t, Config{})
	c := a.entrar(t, emailRegente)
	corpo := map[string]any{"tela": "boletim", "turmaId": a.turma1.String(), "alunoId": a.aluno1.String()}
	sql := `acao = 'impressao' AND tela = 'boletim'`

	t.Run("CT-M7b impressão obrigatória grava antes da resposta, com o aluno só por id", func(t *testing.T) {
		resp, b := c.bruto("POST", "/api/v1/auditoria/impressao", corpo, true, nil)
		if resp.StatusCode != 204 {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		if n := a.contar(t, sql); n != 1 { // sem espera: o caminho é síncrono
			t.Fatalf("registros de impressão = %d", n)
		}
		if n := a.contar(t, sql+` AND $1::uuid = ANY(alunos_ids) AND cadeia = 'permanente'`, a.aluno1); n != 1 {
			t.Errorf("registro sem o aluno ou fora da cadeia permanente: %d", n)
		}
	})
	t.Run("CT-M7b aviso repetido em 10 s vira um só; depois da janela grava de novo", func(t *testing.T) {
		resp, _ := c.bruto("POST", "/api/v1/auditoria/impressao", corpo, true, nil)
		if resp.StatusCode != 204 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if n := a.contar(t, sql); n != 1 {
			t.Fatalf("o segundo aviso em 10 s gravou de novo: %d", n)
		}
		a.agora.Store(int64(11 * time.Second))
		resp, _ = c.bruto("POST", "/api/v1/auditoria/impressao", corpo, true, nil)
		if resp.StatusCode != 204 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if n := a.contar(t, sql); n != 2 {
			t.Fatalf("depois de 11 s deveria gravar: %d", n)
		}
	})
	t.Run("CT-M7b impressão obrigatória com a gravação falhando responde 500 e não grava", func(t *testing.T) {
		a.falha.Store(true)
		defer a.falha.Store(false)
		a.agora.Store(int64(30 * time.Second))
		antes := a.contar(t, sql)
		resp, b := c.bruto("POST", "/api/v1/auditoria/impressao", corpo, true, nil)
		if resp.StatusCode != 500 || !strings.Contains(string(b), "ERRO_INTERNO") {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		if n := a.contar(t, sql); n != antes {
			t.Errorf("registros mudaram de %d para %d", antes, n)
		}
		// A falha não pode ficar na memória de deduplicação: o aviso seguinte, já sem falha, grava.
		a.falha.Store(false)
		resp, _ = c.bruto("POST", "/api/v1/auditoria/impressao", corpo, true, nil)
		if resp.StatusCode != 204 || a.contar(t, sql) != antes+1 {
			t.Errorf("depois da falha: status %d, registros %d (esperava %d)", resp.StatusCode, a.contar(t, sql), antes+1)
		}
	})
	t.Run("CT-M7b tela inválida responde 400", func(t *testing.T) {
		resp, b := c.bruto("POST", "/api/v1/auditoria/impressao", map[string]any{"tela": "nao.existe"}, true, nil)
		if resp.StatusCode != 400 || !strings.Contains(string(b), "TELA_INVALIDA") {
			t.Errorf("tela inválida: %d %s", resp.StatusCode, b)
		}
	})
	t.Run("CT-M7b professor não imprime telas da auditoria (404)", func(t *testing.T) {
		resp, _ := c.bruto("POST", "/api/v1/auditoria/impressao", map[string]any{"tela": "auditoria.consulta", "turmaId": a.turma1.String()}, true, nil)
		if resp.StatusCode != 404 {
			t.Fatalf("status %d", resp.StatusCode)
		}
	})
}

// ---- Cookie de dispositivo -------------------------------------------------------------------

func cookieDeDispositivo(resp *http.Response) *http.Cookie {
	for _, c := range resp.Cookies() {
		if c.Name == NomeCookieDispositivo {
			return c
		}
	}
	return nil
}

func TestCookieDispositivo(t *testing.T) {
	a := novoAmbienteAud(t, Config{CookieSeguro: true})
	login := func(cookies ...*http.Cookie) *http.Response {
		corpo, _ := json.Marshal(map[string]string{"email": emailRegente, "senha": senha})
		req, _ := http.NewRequest("POST", a.srv.URL+"/api/v1/sessao", bytes.NewReader(corpo))
		req.Header.Set("Content-Type", "application/json")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	segredo := []byte(auditoria.SegredoDesenvolvimento)

	resp := login()
	emitido := cookieDeDispositivo(resp)
	t.Run("CT-M7b emitido na primeira requisição, com os atributos do contrato", func(t *testing.T) {
		if emitido == nil {
			t.Fatal("o login sem cookie deveria emitir o cookie de dispositivo")
		}
		if !emitido.HttpOnly || !emitido.Secure || emitido.SameSite != http.SameSiteStrictMode ||
			emitido.Path != "/api" || emitido.MaxAge != 400*24*60*60 {
			t.Errorf("atributos incorretos: %+v", emitido)
		}
		if _, ok := lerDispositivo(segredo, emitido.Value); !ok {
			t.Errorf("o valor emitido não tem assinatura válida: %q", emitido.Value)
		}
		if n := len(resp.Header.Values("Set-Cookie")); n != 2 {
			t.Errorf("esperava Set-Cookie de sessão e de dispositivo, vieram %d", n)
		}
	})
	t.Run("CT-M7b sem Secure fora de produção quando ALCANCE_COOKIE_SEGURO é falso", func(t *testing.T) {
		b := novoAmbienteAud(t, Config{})
		corpo, _ := json.Marshal(map[string]string{"email": emailRegente, "senha": senha})
		r, err := http.Post(b.srv.URL+"/api/v1/sessao", "application/json", bytes.NewReader(corpo))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if c := cookieDeDispositivo(r); c == nil || c.Secure || !c.HttpOnly {
			t.Errorf("cookie inesperado: %+v", c)
		}
	})
	t.Run("CT-M7b cookie válido é reutilizado e o login o reemite com o mesmo valor", func(t *testing.T) {
		outro := login(emitido)
		c := cookieDeDispositivo(outro)
		if c == nil || c.Value != emitido.Value {
			t.Fatalf("o login deveria reemitir o mesmo valor: %+v", c)
		}
		if n := len(outro.Header.Values("Set-Cookie")); n != 2 {
			t.Errorf("o cookie de dispositivo não pode ser emitido duas vezes na mesma resposta: %d Set-Cookie", n)
		}
	})
	t.Run("CT-M7b em requisição comum com cookie válido não há novo Set-Cookie", func(t *testing.T) {
		req, _ := http.NewRequest("GET", a.srv.URL+"/api/v1/eu", nil)
		req.AddCookie(emitido)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if cookieDeDispositivo(r) != nil {
			t.Error("cookie válido não deve ser reemitido")
		}
	})
	t.Run("CT-M7b assinatura adulterada ou formato errado é ignorado e um novo é emitido", func(t *testing.T) {
		id, _ := lerDispositivo(segredo, emitido.Value)
		adulterado := &http.Cookie{Name: NomeCookieDispositivo, Value: id.String() + ".AAAAAAAAAAAAAAAA"}
		outroSegredo := &http.Cookie{Name: NomeCookieDispositivo, Value: id.String() + "." + assinaturaDispositivo([]byte("outro-segredo-de-32-bytes-0123456789"), id)}
		for nome, ck := range map[string]*http.Cookie{
			"assinatura": adulterado, "outro segredo": outroSegredo,
			"sem assinatura": {Name: NomeCookieDispositivo, Value: id.String()},
			"uuid forjado":   {Name: NomeCookieDispositivo, Value: uuid.NewString() + ".AAAAAAAAAAAAAAAA"},
			"lixo":           {Name: NomeCookieDispositivo, Value: "isto-nao-e-um-cookie"},
		} {
			req, _ := http.NewRequest("GET", a.srv.URL+"/api/v1/eu", nil)
			req.AddCookie(ck)
			r, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			r.Body.Close()
			novo := cookieDeDispositivo(r)
			if novo == nil || novo.Value == ck.Value {
				t.Errorf("%s: deveria emitir um cookie novo, veio %+v", nome, novo)
				continue
			}
			if novoID, ok := lerDispositivo(segredo, novo.Value); !ok || novoID == id {
				t.Errorf("%s: o cookie novo é inválido ou repete o identificador", nome)
			}
		}
	})
}

// O dispositivo do cookie é o gravado no registro de acesso da entrada.
func TestEntradaCapturada(t *testing.T) {
	a := novoAmbienteAud(t, Config{})
	corpo := func(senha string) io.Reader {
		b, _ := json.Marshal(map[string]string{"email": emailRegente, "senha": senha})
		return bytes.NewReader(b)
	}
	req, _ := http.NewRequest("POST", a.srv.URL+"/api/v1/sessao", corpo("senha-errada-demais"))
	req.Header.Set("Content-Type", "application/json")
	if r, err := http.DefaultClient.Do(req); err != nil {
		t.Fatal(err)
	} else {
		r.Body.Close()
		if r.StatusCode != 401 {
			t.Fatalf("login errado: %d", r.StatusCode)
		}
	}
	req, _ = http.NewRequest("POST", a.srv.URL+"/api/v1/sessao", corpo(senha))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/131.0 Mobile Safari/537.36")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	ck := cookieDeDispositivo(resp)
	dispositivo, _ := lerDispositivo([]byte(auditoria.SegredoDesenvolvimento), ck.Value)

	sql := `tela = 'sessao' AND acao = 'acesso' AND usuario_id = $1 AND dispositivo = $2 AND cadeia = 'acesso' AND navegador LIKE '%Android%'`
	a.esperar(t, 1, sql, a.ids[emailRegente], dispositivo)
	// O login que falhou não gera acesso.
	a.estavel(t, 1, `tela = 'sessao' AND acao = 'acesso'`)
}

// ---- Captura de acesso e configuração --------------------------------------------------------

func TestAcessoCapturado(t *testing.T) {
	a := novoAmbienteAud(t, Config{})
	c := a.entrar(t, emailRegente)
	ua := map[string]string{"User-Agent": "teste-ua/1.0"}

	resp, _ := c.bruto("GET", "/api/v1/turmas/"+a.turma1.String()+"/alunos", nil, false, ua)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	resp, _ = c.bruto("GET", "/api/v1/turmas/"+a.turma2.String()+"/alunos", nil, false, ua) // fora do vínculo: 404
	if resp.StatusCode != 404 {
		t.Fatalf("turma alheia: status %d", resp.StatusCode)
	}
	sql := `tela = 'alunos' AND acao = 'acesso' AND entidade = 'turma' AND entidade_id = $1 AND usuario_id = $2
	        AND dispositivo IS NOT NULL AND ip = '127.0.0.1' AND navegador = 'teste-ua/1.0' AND valor_novo IS NULL`
	t.Run("CT-M7b resposta 200 gera o acesso com tela, turma, dispositivo, IP e navegador", func(t *testing.T) {
		a.esperar(t, 1, sql, a.turma1, a.ids[emailRegente])
	})
	t.Run("CT-M7b resposta 404 não gera acesso", func(t *testing.T) {
		a.estavel(t, 0, `tela = 'alunos' AND acao = 'acesso' AND entidade_id = $1`, a.turma2)
	})
	t.Run("CT-M7b rota ignorada (GET /eu) não gera acesso", func(t *testing.T) {
		c.bruto("GET", "/api/v1/eu", nil, false, ua)
		a.estavel(t, 0, `tela = 'sessao' AND acao = 'acesso' AND usuario_id = $1 AND navegador = 'teste-ua/1.0'`, a.ids[emailRegente])
	})
}

func (a *ambienteAud) config(t *testing.T, c *cliente) map[string]any {
	t.Helper()
	resp, b := c.bruto("GET", "/api/v1/auditoria/configuracao", nil, false, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("GET configuração: %d %s", resp.StatusCode, b)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func celulaDaConfig(t *testing.T, cfg map[string]any, tela, acao string) map[string]any {
	t.Helper()
	for _, g := range cfg["grupos"].([]any) {
		for _, tl := range g.(map[string]any)["telas"].([]any) {
			tm := tl.(map[string]any)
			if tm["codigo"] != tela {
				continue
			}
			for _, c := range tm["celulas"].([]any) {
				if cm := c.(map[string]any); cm["acao"] == acao {
					return cm
				}
			}
		}
	}
	t.Fatalf("célula %s × %s não encontrada", tela, acao)
	return nil
}

func TestConfiguracaoDaAuditoria(t *testing.T) {
	a := novoAmbienteAud(t, Config{})
	admin := a.entrar(t, emailAdmin)
	coord := a.entrar(t, emailCoord)
	regente := a.entrar(t, emailRegente)
	alunosDaTurma := "/api/v1/turmas/" + a.turma1.String() + "/alunos"

	t.Run("CT-M7b a coordenação vê a configuração e o mínimo aparece travado, com o motivo", func(t *testing.T) {
		cfg := a.config(t, coord)
		if cfg["versao"].(float64) != 1 || cfg["retencaoAcessoMeses"].(float64) != 12 {
			t.Errorf("versão/retenção inesperadas: %v %v", cfg["versao"], cfg["retencaoAcessoMeses"])
		}
		cel := celulaDaConfig(t, cfg, "chamada.dia", "alteracao")
		if cel["obrigatorio"] != true || cel["ligado"] != true || cel["motivo"] == nil || cel["motivo"] == "" {
			t.Errorf("a alteração da chamada deveria ser obrigatória, com motivo: %v", cel)
		}
		if cel := celulaDaConfig(t, cfg, "painel", "exportacao"); cel["disponivel"] != false {
			t.Errorf("exportação do painel não se aplica: %v", cel)
		}
		if cel := celulaDaConfig(t, cfg, "alunos", "acesso"); cel["obrigatorio"] != false || cel["ligado"] != true || cel["padrao"] != true {
			t.Errorf("acesso a alunos é configurável e nasce ligado: %v", cel)
		}
	})
	t.Run("CT-M7b o PUT não desliga o mínimo: 422 MINIMO_OBRIGATORIO com o campo", func(t *testing.T) {
		resp, b := admin.bruto("PUT", "/api/v1/auditoria/configuracao", corpoConfig(1,
			map[string]any{"tela": "alunos", "acao": "acesso", "ligado": false},
			map[string]any{"tela": "chamada.dia", "acao": "alteracao", "ligado": false}), true, nil)
		if resp.StatusCode != 422 || !strings.Contains(string(b), "MINIMO_OBRIGATORIO") || !strings.Contains(string(b), "celulas.1") {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		if v := a.config(t, admin)["versao"].(float64); v != 1 {
			t.Errorf("a configuração mudou apesar do erro: versão %v", v)
		}
	})
	t.Run("CT-M7b células inválidas e retenção fora do intervalo respondem 400", func(t *testing.T) {
		casos := []struct {
			nome   string
			corpo  map[string]any
			codigo string
		}{
			{"tela inexistente", corpoConfig(1, map[string]any{"tela": "nao.existe", "acao": "acesso", "ligado": true}), "CELULA_INVALIDA"},
			{"ação indisponível", corpoConfig(1, map[string]any{"tela": "painel", "acao": "exportacao", "ligado": true}), "CELULA_INVALIDA"},
			{"célula repetida", corpoConfig(1, map[string]any{"tela": "alunos", "acao": "acesso", "ligado": true}, map[string]any{"tela": "alunos", "acao": "acesso", "ligado": false}), "CELULA_INVALIDA"},
			{"retenção zero", map[string]any{"versao": 1, "retencaoAcessoMeses": 0, "celulas": []any{}}, "RETENCAO_INVALIDA"},
			{"retenção 61", map[string]any{"versao": 1, "retencaoAcessoMeses": 61, "celulas": []any{}}, "RETENCAO_INVALIDA"},
			{"campo desconhecido", map[string]any{"versao": 1, "retencaoAcessoMeses": 12, "celulas": []any{}, "x": 1}, "CORPO_INVALIDO"},
		}
		for _, c := range casos {
			resp, b := admin.bruto("PUT", "/api/v1/auditoria/configuracao", c.corpo, true, nil)
			if resp.StatusCode != 400 || !strings.Contains(string(b), c.codigo) {
				t.Errorf("%s: status %d: %s", c.nome, resp.StatusCode, b)
			}
		}
	})
	t.Run("CT-M7b desligar uma célula configurável para de registrar, e o PUT fica auditado", func(t *testing.T) {
		desliga := corpoConfig(1, map[string]any{"tela": "alunos", "acao": "acesso", "ligado": false})
		desliga["retencaoAcessoMeses"] = 6
		resp, b := admin.bruto("PUT", "/api/v1/auditoria/configuracao", desliga, true, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		var cfg map[string]any
		_ = json.Unmarshal(b, &cfg)
		if cfg["versao"].(float64) != 2 || cfg["retencaoAcessoMeses"].(float64) != 6 {
			t.Errorf("a resposta deveria já vir atualizada: %v", cfg)
		}
		if cel := celulaDaConfig(t, cfg, "alunos", "acesso"); cel["ligado"] != false || cel["padrao"] != true {
			t.Errorf("célula depois do PUT: %v", cel)
		}
		// A política em memória já vale: nenhum acesso é gravado.
		antes := a.contar(t, `tela = 'alunos' AND acao = 'acesso'`)
		regente.bruto("GET", alunosDaTurma, nil, false, nil)
		a.estavel(t, antes, `tela = 'alunos' AND acao = 'acesso'`)

		a.esperar(t, 1, `entidade = 'auditoria_configuracao' AND acao = 'alteracao' AND tela = 'admin.auditoria' AND cadeia = 'permanente'
			AND usuario_id = $1 AND valor_anterior @> '{"retencaoAcessoMeses": 12}' AND valor_novo @> '{"retencaoAcessoMeses": 6}'
			AND valor_novo -> 'celulas' @> '[{"tela": "alunos", "acao": "acesso", "ligado": false}]'
			AND valor_anterior -> 'celulas' @> '[{"tela": "alunos", "acao": "acesso", "ligado": true}]'`, a.ids[emailAdmin])
	})
	t.Run("CT-M7b PUT com versão antiga responde 409 CONFIGURACAO_DESATUALIZADA", func(t *testing.T) {
		resp, b := admin.bruto("PUT", "/api/v1/auditoria/configuracao", corpoConfig(1), true, nil)
		if resp.StatusCode != 409 || !strings.Contains(string(b), "CONFIGURACAO_DESATUALIZADA") {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
	})
	t.Run("CT-M7b religar volta a registrar o acesso", func(t *testing.T) {
		liga := corpoConfig(2) // célula ausente volta ao padrão (ligada)
		liga["retencaoAcessoMeses"] = 6
		resp, b := admin.bruto("PUT", "/api/v1/auditoria/configuracao", liga, true, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		regente.bruto("GET", alunosDaTurma, nil, false, nil)
		a.esperar(t, 1, `tela = 'alunos' AND acao = 'acesso' AND entidade_id = $1`, a.turma1)
	})
	t.Run("CT-M7b PUT sem mudança não gera registro nem versão nova", func(t *testing.T) {
		antes := a.contar(t, `entidade = 'auditoria_configuracao' AND acao = 'alteracao'`)
		cfg := a.config(t, admin)
		corpo := corpoConfig(int(cfg["versao"].(float64)))
		corpo["retencaoAcessoMeses"] = cfg["retencaoAcessoMeses"]
		resp, b := admin.bruto("PUT", "/api/v1/auditoria/configuracao", corpo, true, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		if a.contar(t, `entidade = 'auditoria_configuracao' AND acao = 'alteracao'`) != antes {
			t.Error("um PUT sem mudança não deve gravar alteração")
		}
		if v := a.config(t, admin)["versao"]; v != cfg["versao"] {
			t.Errorf("versão mudou sem mudança: %v -> %v", cfg["versao"], v)
		}
	})
	t.Run("CT-M7b o acesso à configuração fica no registro, na cadeia permanente", func(t *testing.T) {
		if a.contar(t, `tela = 'admin.auditoria' AND acao = 'acesso' AND cadeia = 'permanente' AND usuario_id = $1`, a.ids[emailCoord]) == 0 {
			t.Error("o acesso da coordenação à configuração não foi registrado")
		}
	})
}

// ---- Consulta, detalhe, verificação e exportação --------------------------------------------

func TestConsultaDaAuditoria(t *testing.T) {
	a := novoAmbienteAud(t, Config{})
	admin := a.entrar(t, emailAdmin)
	c := a.entrar(t, emailRegente)
	c.bruto("POST", "/api/v1/auditoria/impressao",
		map[string]any{"tela": "boletim", "turmaId": a.turma1.String(), "alunoId": a.aluno1.String()}, true, nil)

	t.Run("CT-M7b lista paginada, com o objeto e o resumo do navegador", func(t *testing.T) {
		resp, b := admin.bruto("GET", "/api/v1/auditoria?acao=impressao&tamanhoPagina=10", nil, false,
			map[string]string{"User-Agent": "Mozilla/5.0 (Windows NT 10.0) Chrome/131.0.0.0 Safari/537.36"})
		if resp.StatusCode != 200 {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		var p struct {
			Itens []map[string]any `json:"itens"`
			Total int              `json:"total"`
		}
		_ = json.Unmarshal(b, &p)
		if p.Total != 1 || len(p.Itens) != 1 {
			t.Fatalf("total %d, itens %d: %s", p.Total, len(p.Itens), b)
		}
		it := p.Itens[0]
		if it["acao"] != "impressao" || it["entidade"] != "aluno" || it["quantidadeAlunos"].(float64) != 1 ||
			it["tela"].(map[string]any)["rotulo"] != "Boletim" || it["usuario"].(map[string]any)["nome"] != "Regente" {
			t.Errorf("item inesperado: %v", it)
		}
		if it["selagem"].(map[string]any)["selado"] != false {
			t.Errorf("ainda não selado: %v", it["selagem"])
		}
	})
	t.Run("CT-M7b a consulta grava o acesso obrigatório com os filtros (só ids)", func(t *testing.T) {
		admin.bruto("GET", "/api/v1/auditoria?alunoId="+a.aluno1.String(), nil, false, nil)
		sql := `tela = 'auditoria.consulta' AND acao = 'acesso' AND cadeia = 'permanente' AND usuario_id = $1
		        AND valor_novo -> 'filtros' ->> 'alunoId' = $2`
		if a.contar(t, sql, a.ids[emailAdmin], a.aluno1.String()) != 1 { // síncrono: sem espera
			t.Error("o acesso à consulta não foi gravado antes da resposta")
		}
	})
	t.Run("CT-M7b detalhe com os nomes resolvidos na leitura e a chave", func(t *testing.T) {
		var id uuid.UUID
		if err := a.b.Pool.QueryRow(context.Background(), `SELECT id FROM auditoria WHERE acao = 'impressao' LIMIT 1`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if err := a.sel.Passada(context.Background()); err != nil {
			t.Fatal(err)
		}
		resp, b := admin.bruto("GET", "/api/v1/auditoria/"+id.String(), nil, false, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		var d map[string]any
		_ = json.Unmarshal(b, &d)
		alunos := d["alunos"].([]any)
		if len(alunos) != 1 || alunos[0].(map[string]any)["nome"] != "Ana Souza" {
			t.Errorf("alunos: %v", alunos)
		}
		sel := d["selagem"].(map[string]any)
		if sel["selado"] != true || sel["chave"] == nil || sel["seladaEm"] == nil {
			t.Errorf("selagem: %v", sel)
		}
		if _, ok := d["valorAnterior"]; !ok {
			t.Error("faltou valorAnterior (nulo)")
		}
	})
	t.Run("CT-M7b id malformado ou inexistente responde 404", func(t *testing.T) {
		for _, id := range []string{"abc", uuid.NewString()} {
			resp, _ := admin.bruto("GET", "/api/v1/auditoria/"+id, nil, false, nil)
			if resp.StatusCode != 404 {
				t.Errorf("%s: status %d", id, resp.StatusCode)
			}
		}
	})
	t.Run("CT-M7b filtros inválidos respondem 400", func(t *testing.T) {
		casos := map[string]string{
			"tamanhoPagina=101":            "FILTRO_INVALIDO",
			"tamanhoPagina=0":              "FILTRO_INVALIDO",
			"tela=nao.existe":              "FILTRO_INVALIDO",
			"acao=voar":                    "FILTRO_INVALIDO",
			"usuarioId=xyz":                "FILTRO_INVALIDO",
			"de=ontem":                     "FILTRO_INVALIDO",
			"de=2026-05-10&ate=2026-05-01": "INTERVALO_INVALIDO",
			"de=2024-01-01&ate=2026-01-01": "INTERVALO_INVALIDO",
		}
		for q, codigo := range casos {
			resp, b := admin.bruto("GET", "/api/v1/auditoria?"+q, nil, false, nil)
			if resp.StatusCode != 400 || !strings.Contains(string(b), codigo) {
				t.Errorf("%s: status %d: %s", q, resp.StatusCode, b)
			}
		}
	})
	t.Run("CT-M7b verificação devolve as duas cadeias, com aviso do segredo de desenvolvimento", func(t *testing.T) {
		if err := a.sel.Passada(context.Background()); err != nil {
			t.Fatal(err)
		}
		resp, b := admin.bruto("GET", "/api/v1/auditoria/verificacao", nil, false, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		var v struct {
			SegredoDev bool `json:"segredoDeDesenvolvimento"`
			Cadeias    []struct {
				Cadeia      string           `json:"cadeia"`
				Situacao    string           `json:"situacao"`
				Verificados int              `json:"verificados"`
				Quebra      *json.RawMessage `json:"quebra"`
				Ocorrencias []any            `json:"ocorrencias"`
			} `json:"cadeias"`
			Fila map[string]any `json:"fila"`
		}
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		if !v.SegredoDev || len(v.Cadeias) != 2 || v.Cadeias[0].Cadeia != "permanente" || v.Cadeias[1].Cadeia != "acesso" {
			t.Fatalf("resposta inesperada: %s", b)
		}
		for _, c := range v.Cadeias {
			if c.Situacao == "quebrada" || c.Quebra != nil && string(*c.Quebra) != "null" || c.Ocorrencias == nil {
				t.Errorf("cadeia %s: %+v", c.Cadeia, c)
			}
		}
		if v.Cadeias[0].Situacao != "atencao" {
			t.Errorf("com o segredo de desenvolvimento a íntegra vira atenção: %s", v.Cadeias[0].Situacao)
		}
		if _, ok := v.Fila["pendentes"]; !ok {
			t.Error("faltou fila.pendentes")
		}
		resp, _ = admin.bruto("GET", "/api/v1/auditoria/verificacao?cadeia=outra", nil, false, nil)
		if resp.StatusCode != 400 {
			t.Errorf("cadeia desconhecida: %d", resp.StatusCode)
		}
	})
}

func TestExportacaoDaAuditoria(t *testing.T) {
	a := novoAmbienteAud(t, Config{})
	admin := a.entrar(t, emailAdmin)
	sql := `tela = 'auditoria.consulta' AND acao = 'exportacao' AND cadeia = 'permanente'`

	t.Run("CT-M7b CSV com BOM, marca de confidencialidade e registro antes do arquivo", func(t *testing.T) {
		resp, b := admin.bruto("GET", "/api/v1/auditoria/exportacao", nil, false, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("status %d: %s", resp.StatusCode, b)
		}
		if ct := resp.Header.Get("Content-Type"); ct != "text/csv; charset=utf-8" {
			t.Errorf("Content-Type = %q", ct)
		}
		if cd := resp.Header.Get("Content-Disposition"); !strings.HasPrefix(cd, `attachment; filename="auditoria-`) || !strings.HasSuffix(cd, `.csv"`) {
			t.Errorf("Content-Disposition = %q", cd)
		}
		corpo := string(b)
		if !strings.HasPrefix(corpo, "\xEF\xBB\xBF") {
			t.Error("faltou o BOM UTF-8")
		}
		linhas := strings.Split(strings.TrimPrefix(corpo, "\xEF\xBB\xBF"), "\n")
		if !strings.HasPrefix(linhas[0], "CONFIDENCIAL — contém referências a alunos menores (LGPD). Gerado por Admin em ") ||
			!strings.Contains(linhas[0], "Uso restrito à escola.") {
			t.Errorf("marca de confidencialidade ausente: %q", linhas[0])
		}
		if !strings.HasPrefix(linhas[1], "ocorrido_em;usuario;tela;acao;entidade;entidade_id;alunos_ids;dispositivo;ip;navegador;cadeia;sequencia;chave;valor_anterior;valor_novo") {
			t.Errorf("cabeçalho: %q", linhas[1])
		}
		if len(linhas) < 3 {
			t.Error("o CSV deveria ter ao menos o registro de acesso da própria exportação... ou a gênese")
		}
		if a.contar(t, sql+` AND usuario_id = $1 AND (valor_novo ->> 'linhas')::int >= 0`, a.ids[emailAdmin]) != 1 {
			t.Error("a exportação não ficou registrada")
		}
	})
	t.Run("CT-M7b com a gravação falhando: 500 e nenhum byte do arquivo", func(t *testing.T) {
		a.falha.Store(true)
		defer a.falha.Store(false)
		antes := a.contar(t, sql)
		resp, b := admin.bruto("GET", "/api/v1/auditoria/exportacao", nil, false, nil)
		if resp.StatusCode != 500 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if resp.Header.Get("Content-Disposition") != "" || strings.Contains(string(b), "CONFIDENCIAL") || strings.HasPrefix(string(b), "\xEF\xBB\xBF") {
			t.Errorf("o arquivo não pode ser entregue: %v %q", resp.Header, b)
		}
		if a.contar(t, sql) != antes {
			t.Error("a exportação não pode ficar registrada se falhou")
		}
	})
}
func ptr[T any](v T) *T { return &v }
