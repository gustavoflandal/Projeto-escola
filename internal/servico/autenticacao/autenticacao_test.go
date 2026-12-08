package autenticacao_test

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/testebanco"
)

type relogio struct {
	mu sync.Mutex
	t  time.Time
}

func (r *relogio) agora() time.Time        { r.mu.Lock(); defer r.mu.Unlock(); return r.t }
func (r *relogio) avancar(d time.Duration) { r.mu.Lock(); r.t = r.t.Add(d); r.mu.Unlock() }

type correioFalso struct {
	mu        sync.Mutex
	mensagens []string
	para      []string
}

func (c *correioFalso) Enviar(_ context.Context, para, _, corpo string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.para = append(c.para, para)
	c.mensagens = append(c.mensagens, corpo)
	return nil
}

type ambiente struct {
	banco   *repositorio.Banco
	svc     *autenticacao.Servico
	relogio *relogio
	correio *correioFalso
}

const senhaInicial = "Giz-e-Lousa-2026"

var origem = autenticacao.Origem{IP: "10.0.0.7", UserAgent: "teste"}

func novoAmbiente(t *testing.T) *ambiente {
	t.Helper()
	b := testebanco.Novo(t)
	r := &relogio{t: time.Date(2026, 10, 26, 8, 0, 0, 0, time.UTC)}
	c := &correioFalso{}
	svc := autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b}, c,
		autenticacao.Config{URLPublica: "http://alcance.local", Relogio: r.agora}, nil)
	return &ambiente{banco: b, svc: svc, relogio: r, correio: c}
}

// criarUsuario insere uma conta com senha conhecida.
func (a *ambiente) criarUsuario(t *testing.T, email string, trocarSenha bool) dominio.Usuario {
	t.Helper()
	hash, err := autenticacao.GerarHashSenha(senhaInicial)
	if err != nil {
		t.Fatal(err)
	}
	u := dominio.Usuario{Nome: "Professora A", Email: email, Perfil: dominio.PerfilProfessor, Ativo: true, TrocarSenha: trocarSenha}
	id, err := a.banco.Repos().CriarUsuario(context.Background(), u, hash)
	if err != nil {
		t.Fatal(err)
	}
	u.ID = id
	return u
}

func contarAuditoria(t *testing.T, b *repositorio.Banco, condicao string) int {
	t.Helper()
	var n int
	if err := b.Pool.QueryRow(context.Background(), "SELECT count(*) FROM auditoria WHERE "+condicao).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEntrar(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	a.criarUsuario(t, "prof@escola.br", true)

	t.Run("credenciais corretas criam sessão e informam troca obrigatória", func(t *testing.T) {
		login, err := a.svc.Entrar(ctx, " PROF@escola.br ", senhaInicial, origem)
		if err != nil {
			t.Fatal(err)
		}
		if login.Token == "" || login.CSRF == "" || login.Token == login.CSRF {
			t.Fatal("token e CSRF devem existir e ser distintos")
		}
		if !login.Usuario.TrocarSenha {
			t.Error("primeiro acesso deve exigir troca de senha (RF-AUT-04)")
		}
		aut, err := a.svc.Autenticar(ctx, login.Token)
		if err != nil {
			t.Fatal(err)
		}
		if aut.Sessao.CSRF != login.CSRF {
			t.Error("CSRF da sessão diferente do devolvido no login")
		}
	})

	t.Run("e-mail inexistente e senha errada dão o mesmo erro", func(t *testing.T) {
		_, err1 := a.svc.Entrar(ctx, "ninguem@escola.br", senhaInicial, origem)
		_, err2 := a.svc.Entrar(ctx, "prof@escola.br", "senha-errada-123", origem)
		if !errors.Is(err1, autenticacao.ErrCredenciaisInvalidas) || !errors.Is(err2, autenticacao.ErrCredenciaisInvalidas) {
			t.Fatalf("esperava CREDENCIAIS_INVALIDAS, recebeu %v / %v", err1, err2)
		}
	})

	t.Run("token desconhecido não autentica", func(t *testing.T) {
		if _, err := a.svc.Autenticar(ctx, "inexistente"); !errors.Is(err, autenticacao.ErrSessaoInvalida) {
			t.Fatalf("esperava NAO_AUTENTICADO, recebeu %v", err)
		}
	})
}

// bloqueadoAte lê o fim do bloqueio direto no banco: a API não diferencia
// conta bloqueada de senha errada (ADR-0010).
func bloqueadoAte(t *testing.T, b *repositorio.Banco, id any) *time.Time {
	t.Helper()
	var ate *time.Time
	if err := b.Pool.QueryRow(context.Background(), "SELECT bloqueado_ate FROM usuario WHERE id = $1", id).Scan(&ate); err != nil {
		t.Fatal(err)
	}
	return ate
}

func TestBloqueioProgressivo(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	u := a.criarUsuario(t, "prof@escola.br", false)
	errar := func() error { _, err := a.svc.Entrar(ctx, u.Email, "errada-errada", origem); return err }

	for i := 1; i <= 4; i++ {
		if err := errar(); !errors.Is(err, autenticacao.ErrCredenciaisInvalidas) {
			t.Fatalf("tentativa %d: esperava CREDENCIAIS_INVALIDAS, recebeu %v", i, err)
		}
	}
	if bloqueadoAte(t, a.banco, u.ID) != nil {
		t.Fatal("4 falhas ainda não bloqueiam")
	}
	if err := errar(); !errors.Is(err, autenticacao.ErrCredenciaisInvalidas) {
		t.Fatalf("5ª tentativa: a resposta continua genérica, recebeu %v", err)
	}
	if ate := bloqueadoAte(t, a.banco, u.ID); ate == nil || ate.Sub(a.relogio.agora()) != 15*time.Minute {
		t.Fatalf("5ª falha deveria bloquear por 15 min (RF-AUT-01), bloqueado até %v", ate)
	}
	if n := contarAuditoria(t, a.banco, "entidade = 'usuario' AND valor_novo->>'motivo' = 'tentativas_de_login'"); n != 1 {
		t.Errorf("bloqueio deveria gerar 1 registro de auditoria, gerou %d", n)
	}
	if len(a.correio.mensagens) != 1 || !strings.Contains(a.correio.mensagens[0], "bloqueado temporariamente") {
		t.Fatalf("o titular deveria ser avisado do bloqueio por e-mail: %v", a.correio.mensagens)
	}
	if _, err := a.svc.Entrar(ctx, u.Email, senhaInicial, origem); !errors.Is(err, autenticacao.ErrCredenciaisInvalidas) {
		t.Fatalf("senha correta durante o bloqueio deveria ser recusada, recebeu %v", err)
	}

	a.relogio.avancar(16 * time.Minute)
	_ = errar()
	if ate := bloqueadoAte(t, a.banco, u.ID); ate == nil || ate.Sub(a.relogio.agora()) != 30*time.Minute {
		t.Fatalf("6ª falha deveria bloquear por 30 min, bloqueado até %v", ate)
	}
	for i := 0; i < 3; i++ { // dobra até o teto de 1 h
		a.relogio.avancar(61 * time.Minute)
		_ = errar()
	}
	if ate := bloqueadoAte(t, a.banco, u.ID); ate.Sub(a.relogio.agora()) != time.Hour {
		t.Fatalf("o bloqueio não pode passar de 1 h, ficou %v", ate.Sub(a.relogio.agora()))
	}
	a.relogio.avancar(61 * time.Minute)
	if _, err := a.svc.Entrar(ctx, u.Email, senhaInicial, origem); err != nil {
		t.Fatalf("após o bloqueio a senha correta deve entrar: %v", err)
	}
	if err := errar(); !errors.Is(err, autenticacao.ErrCredenciaisInvalidas) || bloqueadoAte(t, a.banco, u.ID) != nil {
		t.Fatalf("o sucesso deveria zerar o contador")
	}
}

func TestTrocaDeSenhaContaFalhas(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	u := a.criarUsuario(t, "prof@escola.br", false)
	login, _ := a.svc.Entrar(ctx, u.Email, senhaInicial, origem)
	for i := 1; i <= 5; i++ {
		err := a.svc.TrocarSenha(ctx, u.ID, login.Token, "chute-errado-"+string(rune('a'+i)), "Caderno-Azul-77", origem)
		if !errors.Is(err, autenticacao.ErrSenhaAtualIncorreta) {
			t.Fatalf("tentativa %d: esperava SENHA_ATUAL_INCORRETA, recebeu %v", i, err)
		}
	}
	if bloqueadoAte(t, a.banco, u.ID) == nil {
		t.Fatal("5 senhas atuais erradas deveriam bloquear a conta")
	}
	if _, err := a.svc.Autenticar(ctx, login.Token); !errors.Is(err, autenticacao.ErrSessaoInvalida) {
		t.Fatal("o bloqueio pela troca de senha deve derrubar a sessão")
	}
}

// Tentativas paralelas não podem escapar do bloqueio (achado da revisão de segurança do M0).
func TestBloqueioSobConcorrencia(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	u := a.criarUsuario(t, "prof@escola.br", false)

	const paralelas = 12
	var wg sync.WaitGroup
	for i := 0; i < paralelas; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = a.svc.Entrar(ctx, u.Email, "errada-errada", origem)
		}()
	}
	wg.Wait()

	var falhas int
	var bloqueado *time.Time
	if err := a.banco.Pool.QueryRow(ctx, "SELECT falhas_login, bloqueado_ate FROM usuario WHERE id = $1", u.ID).
		Scan(&falhas, &bloqueado); err != nil {
		t.Fatal(err)
	}
	if bloqueado == nil {
		t.Fatalf("%d falhas paralelas deveriam bloquear a conta; contador ficou em %d", paralelas, falhas)
	}
	if falhas != 5 {
		t.Errorf("só as 5 primeiras tentativas deveriam testar a senha; o contador ficou em %d", falhas)
	}
}

func TestExpiracaoDeSessao(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	u := a.criarUsuario(t, "prof@escola.br", false)
	login, err := a.svc.Entrar(ctx, u.Email, senhaInicial, origem)
	if err != nil {
		t.Fatal(err)
	}

	a.relogio.avancar(7 * time.Hour)
	if _, err := a.svc.Autenticar(ctx, login.Token); err != nil {
		t.Fatalf("7 h de inatividade ainda é válido: %v", err)
	}
	a.relogio.avancar(7 * time.Hour) // a atividade anterior renovou a sessão
	if _, err := a.svc.Autenticar(ctx, login.Token); err != nil {
		t.Fatalf("renovação por atividade falhou: %v", err)
	}
	a.relogio.avancar(8*time.Hour + time.Minute)
	if _, err := a.svc.Autenticar(ctx, login.Token); !errors.Is(err, autenticacao.ErrSessaoInvalida) {
		t.Fatalf("mais de 8 h de inatividade deve expirar (RF-AUT-02), recebeu %v", err)
	}
}

func TestSair(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	u := a.criarUsuario(t, "prof@escola.br", false)
	login, _ := a.svc.Entrar(ctx, u.Email, senhaInicial, origem)
	if err := a.svc.Sair(ctx, login.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := a.svc.Autenticar(ctx, login.Token); !errors.Is(err, autenticacao.ErrSessaoInvalida) {
		t.Fatal("sessão deveria estar encerrada")
	}
}

func TestTrocarSenha(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	u := a.criarUsuario(t, "danielle@escola.br", true)
	atual, _ := a.svc.Entrar(ctx, u.Email, senhaInicial, origem)
	outra, _ := a.svc.Entrar(ctx, u.Email, senhaInicial, origem)

	casos := []struct {
		nome       string
		senhaAtual string
		nova       string
		codigoErro string
	}{
		{"senha atual errada", "nao-e-esta-senha", "Caderno-Azul-77", "SENHA_ATUAL_INCORRETA"},
		{"nova senha curta", senhaInicial, "curta", "SENHA_FRACA"},
		{"nova senha comum", senhaInicial, "minhasenha123", "SENHA_FRACA"},
		{"nova senha com o e-mail", senhaInicial, "danielle-1234", "SENHA_FRACA"},
		{"nova igual à atual", senhaInicial, senhaInicial, "SENHA_FRACA"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := a.svc.TrocarSenha(ctx, u.ID, atual.Token, c.senhaAtual, c.nova, origem)
			var e *dominio.Erro
			if !errors.As(err, &e) || e.Codigo != c.codigoErro {
				t.Fatalf("esperava %s, recebeu %v", c.codigoErro, err)
			}
		})
	}

	t.Run("troca válida", func(t *testing.T) {
		if err := a.svc.TrocarSenha(ctx, u.ID, atual.Token, senhaInicial, "Caderno-Azul-77", origem); err != nil {
			t.Fatal(err)
		}
		aut, err := a.svc.Autenticar(ctx, atual.Token)
		if err != nil {
			t.Fatalf("a sessão atual deve continuar: %v", err)
		}
		if aut.Usuario.TrocarSenha {
			t.Error("trocar_senha deveria ficar falso")
		}
		if aut.Sessao.CSRF != atual.CSRF {
			t.Error("a sessão atual deve manter o mesmo CSRF")
		}
		if _, err := a.svc.Autenticar(ctx, outra.Token); !errors.Is(err, autenticacao.ErrSessaoInvalida) {
			t.Error("as outras sessões devem ser encerradas")
		}
		if _, err := a.svc.Entrar(ctx, u.Email, "Caderno-Azul-77", origem); err != nil {
			t.Errorf("deveria entrar com a nova senha: %v", err)
		}
		if n := contarAuditoria(t, a.banco, "valor_novo->>'motivo' = 'troca'"); n != 1 {
			t.Errorf("troca deveria ser auditada uma vez, foi %d", n)
		}
		if n := contarAuditoria(t, a.banco, "valor_novo::text ILIKE '%argon2%' OR valor_anterior::text ILIKE '%argon2%'"); n != 0 {
			t.Error("a auditoria nunca pode conter hash de senha")
		}
	})
}

var reToken = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)

func TestRecuperacaoDeSenha(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	u := a.criarUsuario(t, "prof@escola.br", false)

	t.Run("e-mail desconhecido não envia nada nem dá erro", func(t *testing.T) {
		if err := a.svc.SolicitarRecuperacao(ctx, "ninguem@escola.br", origem); err != nil {
			t.Fatal(err)
		}
		if len(a.correio.mensagens) != 0 {
			t.Fatal("não deveria enviar e-mail")
		}
	})

	// Bloqueia a conta para verificar o desbloqueio por e-mail.
	for i := 0; i < 5; i++ {
		_, _ = a.svc.Entrar(ctx, u.Email, "errada-errada", origem)
	}

	antes := len(a.correio.mensagens) // inclui o aviso de bloqueio
	if err := a.svc.SolicitarRecuperacao(ctx, u.Email, origem); err != nil {
		t.Fatal(err)
	}
	if len(a.correio.mensagens) != antes+1 || a.correio.para[antes] != u.Email {
		t.Fatalf("esperava 1 e-mail de recuperação para %s", u.Email)
	}
	m := reToken.FindStringSubmatch(a.correio.mensagens[antes])
	if m == nil || !strings.Contains(a.correio.mensagens[antes], "http://alcance.local/redefinir-senha?token=") {
		t.Fatalf("e-mail sem link de redefinição:\n%s", a.correio.mensagens[antes])
	}
	token := m[1]

	t.Run("senha fraca é recusada sem consumir o token", func(t *testing.T) {
		err := a.svc.RedefinirSenha(ctx, token, "curta", origem)
		if !errors.Is(err, dominio.ErrSenhaFraca) {
			t.Fatalf("esperava SENHA_FRACA, recebeu %v", err)
		}
	})

	t.Run("redefinição válida desbloqueia a conta", func(t *testing.T) {
		if err := a.svc.RedefinirSenha(ctx, token, "Mochila-Verde-21", origem); err != nil {
			t.Fatal(err)
		}
		if _, err := a.svc.Entrar(ctx, u.Email, "Mochila-Verde-21", origem); err != nil {
			t.Fatalf("deveria entrar com a nova senha mesmo após o bloqueio: %v", err)
		}
	})

	t.Run("token não pode ser reutilizado", func(t *testing.T) {
		if err := a.svc.RedefinirSenha(ctx, token, "Outra-Senha-Boa-9", origem); !errors.Is(err, autenticacao.ErrTokenInvalido) {
			t.Fatalf("esperava TOKEN_INVALIDO, recebeu %v", err)
		}
	})

	t.Run("token expira em 30 minutos", func(t *testing.T) {
		if err := a.svc.SolicitarRecuperacao(ctx, u.Email, origem); err != nil {
			t.Fatal(err)
		}
		novo := reToken.FindStringSubmatch(a.correio.mensagens[len(a.correio.mensagens)-1])[1]
		a.relogio.avancar(30 * time.Minute)
		if err := a.svc.RedefinirSenha(ctx, novo, "Outra-Senha-Boa-9", origem); !errors.Is(err, autenticacao.ErrTokenInvalido) {
			t.Fatalf("esperava TOKEN_INVALIDO após 30 min, recebeu %v", err)
		}
	})

	t.Run("redefinição encerra as sessões abertas", func(t *testing.T) {
		login, err := a.svc.Entrar(ctx, u.Email, "Mochila-Verde-21", origem)
		if err != nil {
			t.Fatal(err)
		}
		_ = a.svc.SolicitarRecuperacao(ctx, u.Email, origem)
		tok := reToken.FindStringSubmatch(a.correio.mensagens[len(a.correio.mensagens)-1])[1]
		if err := a.svc.RedefinirSenha(ctx, tok, "Estojo-Amarelo-33", origem); err != nil {
			t.Fatal(err)
		}
		if _, err := a.svc.Autenticar(ctx, login.Token); !errors.Is(err, autenticacao.ErrSessaoInvalida) {
			t.Fatal("sessões anteriores deveriam ser encerradas")
		}
	})
}

func TestLimiteDeRecuperacoes(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	u := a.criarUsuario(t, "prof@escola.br", false)
	for i := 0; i < 5; i++ {
		if err := a.svc.SolicitarRecuperacao(ctx, u.Email, origem); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(a.correio.mensagens); n != 3 {
		t.Fatalf("no máximo 3 pedidos por conta a cada 30 min; enviados %d", n)
	}
	a.relogio.avancar(31 * time.Minute)
	_ = a.svc.SolicitarRecuperacao(ctx, u.Email, origem)
	if n := len(a.correio.mensagens); n != 4 {
		t.Fatalf("passada a janela, novo pedido deve ser aceito; enviados %d", n)
	}
}

func TestTrocaInvalidaLinksPendentes(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	u := a.criarUsuario(t, "prof@escola.br", false)
	_ = a.svc.SolicitarRecuperacao(ctx, u.Email, origem)
	pendente := reToken.FindStringSubmatch(a.correio.mensagens[0])[1]
	login, _ := a.svc.Entrar(ctx, u.Email, senhaInicial, origem)
	if err := a.svc.TrocarSenha(ctx, u.ID, login.Token, senhaInicial, "Caderno-Azul-77", origem); err != nil {
		t.Fatal(err)
	}
	if err := a.svc.RedefinirSenha(ctx, pendente, "Outra-Senha-Boa-9", origem); !errors.Is(err, autenticacao.ErrTokenInvalido) {
		t.Fatalf("link pedido antes da troca deveria ser invalidado, recebeu %v", err)
	}
}

func TestCriarAdministrador(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	temp, err := a.svc.CriarAdministrador(ctx, "Secretaria", "secretaria@escola.br")
	if err != nil {
		t.Fatal(err)
	}
	login, err := a.svc.Entrar(ctx, "secretaria@escola.br", temp, origem)
	if err != nil {
		t.Fatalf("deveria entrar com a senha temporária: %v", err)
	}
	if login.Usuario.Perfil != dominio.PerfilAdministrador || !login.Usuario.TrocarSenha {
		t.Errorf("esperava administrador com troca obrigatória, recebeu %+v", login.Usuario)
	}
	if _, err := a.svc.CriarAdministrador(ctx, "Outro", "SECRETARIA@escola.br"); !errors.Is(err, dominio.ErrConflito) {
		t.Fatalf("e-mail repetido (sem distinguir maiúsculas) deveria dar conflito, recebeu %v", err)
	}
}

func TestCasosDeBorda(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	u := a.criarUsuario(t, "prof@escola.br", false)
	login, _ := a.svc.Entrar(ctx, u.Email, senhaInicial, origem)

	t.Run("conta desativada não entra e perde a sessão", func(t *testing.T) {
		if _, err := a.banco.Pool.Exec(ctx, "UPDATE usuario SET ativo = false WHERE id = $1", u.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := a.svc.Entrar(ctx, u.Email, senhaInicial, origem); !errors.Is(err, autenticacao.ErrCredenciaisInvalidas) {
			t.Fatalf("conta desativada: esperava CREDENCIAIS_INVALIDAS, recebeu %v", err)
		}
		if _, err := a.svc.Autenticar(ctx, login.Token); !errors.Is(err, autenticacao.ErrSessaoInvalida) {
			t.Fatalf("sessão de conta desativada deveria cair, recebeu %v", err)
		}
		if err := a.svc.SolicitarRecuperacao(ctx, u.Email, origem); err != nil || len(a.correio.mensagens) != 0 {
			t.Fatal("conta desativada não deveria receber link de recuperação")
		}
	})

	t.Run("sair sem token e autenticar sem token", func(t *testing.T) {
		if err := a.svc.Sair(ctx, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := a.svc.Autenticar(ctx, ""); !errors.Is(err, autenticacao.ErrSessaoInvalida) {
			t.Fatal("token vazio deveria ser recusado")
		}
	})

	t.Run("administrador exige nome e e-mail válidos", func(t *testing.T) {
		for _, c := range [][2]string{{"", "a@b.c"}, {"Nome", "sem-arroba"}} {
			if _, err := a.svc.CriarAdministrador(ctx, c[0], c[1]); !errors.Is(err, dominio.ErrValidacao) {
				t.Errorf("%v: esperava erro de validação, recebeu %v", c, err)
			}
		}
	})

	t.Run("token de recuperação desconhecido", func(t *testing.T) {
		if err := a.svc.RedefinirSenha(ctx, "nao-existe", "Mochila-Verde-21", origem); !errors.Is(err, autenticacao.ErrTokenInvalido) {
			t.Fatalf("esperava TOKEN_INVALIDO, recebeu %v", err)
		}
	})
}

func TestAuditoriaImutavel(t *testing.T) {
	ctx := context.Background()
	a := novoAmbiente(t)
	if _, err := a.svc.CriarAdministrador(ctx, "Secretaria", "secretaria@escola.br"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.banco.Pool.Exec(ctx, "UPDATE auditoria SET entidade = 'x'"); err == nil {
		t.Error("UPDATE na auditoria deveria falhar (ADR-0005)")
	}
	if _, err := a.banco.Pool.Exec(ctx, "DELETE FROM auditoria"); err == nil {
		t.Error("DELETE na auditoria deveria falhar (ADR-0005)")
	}
	if _, err := a.banco.Pool.Exec(ctx, "TRUNCATE auditoria"); err == nil {
		t.Error("TRUNCATE na auditoria deveria falhar (ADR-0005)")
	}
}
