// Package autenticacao implementa RF-AUT-01 a RF-AUT-04: login com bloqueio
// progressivo, sessão com expiração por inatividade, troca obrigatória no
// primeiro acesso e recuperação de senha por link de uso único (ADR-0010).
package autenticacao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// Dados são as operações de banco de que o serviço precisa.
type Dados interface {
	UsuarioPorEmail(ctx context.Context, email string) (dominio.Usuario, string, error)
	UsuarioPorEmailTravado(ctx context.Context, email string) (dominio.Usuario, string, error)
	UsuarioPorID(ctx context.Context, id uuid.UUID) (dominio.Usuario, string, error)
	UsuarioPorIDTravado(ctx context.Context, id uuid.UUID) (dominio.Usuario, string, error)
	CriarUsuario(ctx context.Context, u dominio.Usuario, senhaHash string) (uuid.UUID, error)
	RegistrarFalhaLogin(ctx context.Context, id uuid.UUID, falhas int, bloqueadoAte *time.Time) error
	RegistrarLoginSucesso(ctx context.Context, id uuid.UUID, agora time.Time, ip string) error
	AtualizarSenha(ctx context.Context, id uuid.UUID, senhaHash string, trocarSenha bool) error
	CriarSessao(ctx context.Context, tokenHash []byte, s dominio.Sessao, ip, userAgent string) error
	SessaoPorToken(ctx context.Context, tokenHash []byte) (dominio.Sessao, error)
	TocarSessao(ctx context.Context, tokenHash []byte, agora time.Time) error
	RemoverSessao(ctx context.Context, tokenHash []byte) error
	RemoverSessoesDoUsuario(ctx context.Context, usuarioID uuid.UUID) error
	CriarRecuperacao(ctx context.Context, tokenHash []byte, usuarioID uuid.UUID, criadoEm, expiraEm time.Time) error
	ContarRecuperacoesDesde(ctx context.Context, usuarioID uuid.UUID, desde time.Time) (int, error)
	RecuperacaoPorToken(ctx context.Context, tokenHash []byte) (dominio.RecuperacaoSenha, error)
	EncerrarRecuperacoesDoUsuario(ctx context.Context, usuarioID uuid.UUID, agora time.Time) error
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
}

// Armazem dá acesso aos dados, fora ou dentro de uma transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Correio envia e-mails (SMTP genérico, D-17).
type Correio interface {
	Enviar(ctx context.Context, para, assunto, corpo string) error
}

// Config reúne os parâmetros do serviço. Zeros recebem os padrões.
type Config struct {
	URLPublica            string
	Relogio               func() time.Time
	InatividadeSessao     time.Duration // RF-AUT-02: 8 h
	ValidadeRecuperacao   time.Duration // RF-AUT-03: 30 min
	MaxFalhas             int           // RF-AUT-01: 5
	BloqueioInicial       time.Duration // 15 min; dobra a cada falha seguinte, até BloqueioMaximo
	BloqueioMaximo        time.Duration // 1 h (ADR-0010: limita o uso do bloqueio como negação de serviço)
	MaxRecuperacoesJanela int           // pedidos de recuperação por conta na janela de validade: 3
}

// Servico é o serviço de autenticação.
type Servico struct {
	armazem Armazem
	correio Correio
	cfg     Config
	log     *slog.Logger
}

// Novo cria o serviço aplicando os padrões.
func Novo(a Armazem, c Correio, cfg Config, log *slog.Logger) *Servico {
	if cfg.Relogio == nil {
		cfg.Relogio = time.Now
	}
	if cfg.InatividadeSessao == 0 {
		cfg.InatividadeSessao = 8 * time.Hour
	}
	if cfg.ValidadeRecuperacao == 0 {
		cfg.ValidadeRecuperacao = 30 * time.Minute
	}
	if cfg.MaxFalhas == 0 {
		cfg.MaxFalhas = 5
	}
	if cfg.BloqueioInicial == 0 {
		cfg.BloqueioInicial = 15 * time.Minute
	}
	if cfg.BloqueioMaximo == 0 {
		cfg.BloqueioMaximo = time.Hour
	}
	if cfg.MaxRecuperacoesJanela == 0 {
		cfg.MaxRecuperacoesJanela = 3
	}
	if log == nil {
		log = slog.Default()
	}
	return &Servico{armazem: a, correio: c, cfg: cfg, log: log}
}

// Erros públicos do serviço. Conta inexistente, desativada, bloqueada ou senha
// errada produzem o mesmo erro, para não revelar quais e-mails existem (ADR-0010).
var (
	ErrCredenciaisInvalidas = dominio.NovoErro(dominio.TipoNaoAutenticado, "CREDENCIAIS_INVALIDAS",
		"E-mail ou senha incorretos. Depois de várias tentativas o acesso fica bloqueado por alguns minutos; "+
			"para liberar na hora, use \"Esqueci minha senha\".")
	ErrSessaoInvalida      = dominio.NovoErro(dominio.TipoNaoAutenticado, "NAO_AUTENTICADO", "Sua sessão terminou. Entre novamente.")
	ErrSenhaAtualIncorreta = dominio.NovoErro(dominio.TipoRegraViolada, "SENHA_ATUAL_INCORRETA", "A senha atual não confere.")
	ErrTokenInvalido       = dominio.NovoErro(dominio.TipoRegraViolada, "TOKEN_INVALIDO", "O link de redefinição é inválido ou expirou. Peça um novo.")
)

// Login é o resultado de uma autenticação bem-sucedida.
type Login struct {
	Usuario dominio.Usuario
	Token   string // vai para o cookie HttpOnly; nunca é guardado em claro
	CSRF    string
}

// Origem identifica de onde veio a requisição (auditoria e RF-AUT-06).
type Origem struct {
	IP          string
	UserAgent   string
	Dispositivo *uuid.UUID // cookie do dispositivo (ADR-0018); nulo se ausente
}

// telaSessao é a tela de auditoria de entrada, senha e recuperação (contrato M7b, seção 4).
const telaSessao = "sessao"

// registro monta o registro de auditoria de uma operação da conta com a origem da requisição.
func (o Origem) registro(usuarioID uuid.UUID, acao dominio.AcaoAuditoria, antes, depois any) dominio.RegistroAuditoria {
	return dominio.Ator{UsuarioID: usuarioID, IP: o.IP, Tela: telaSessao, Dispositivo: o.Dispositivo, Navegador: o.UserAgent}.
		NovoRegistro("usuario", usuarioID, acao, antes, depois)
}

// Entrar autentica por e-mail e senha (RF-AUT-01). A linha da conta fica
// travada durante a tentativa, de modo que tentativas paralelas não escapam
// do contador de falhas.
func (s *Servico) Entrar(ctx context.Context, email, senha string, o Origem) (Login, error) {
	agora := s.cfg.Relogio()
	var resultado Login
	var recusa error
	var bloqueou *dominio.Usuario

	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		u, hash, err := d.UsuarioPorEmailTravado(ctx, strings.TrimSpace(email))
		if errors.Is(err, dominio.ErrNaoEncontrado) || (err == nil && !u.Ativo) {
			_, _ = ConferirSenha(senha, hashFicticio) // equaliza o tempo
			recusa = ErrCredenciaisInvalidas
			return nil
		}
		if err != nil {
			return err
		}
		if u.BloqueadoAte != nil && agora.Before(*u.BloqueadoAte) {
			_, _ = ConferirSenha(senha, hashFicticio) // mesmo tempo e mesma resposta de uma senha errada
			recusa = ErrCredenciaisInvalidas
			return nil
		}
		ok, err := ConferirSenha(senha, hash)
		if err != nil {
			return fmt.Errorf("conferir senha: %w", err)
		}
		if !ok {
			novoBloqueio, err := s.registrarFalha(ctx, d, u, agora, o)
			if err != nil {
				return err
			}
			if novoBloqueio {
				bloqueou = &u
			}
			recusa = ErrCredenciaisInvalidas
			return nil
		}

		token, err := tokenAleatorio()
		if err != nil {
			return err
		}
		csrf, err := tokenAleatorio()
		if err != nil {
			return err
		}
		if err := d.RegistrarLoginSucesso(ctx, u.ID, agora, o.IP); err != nil {
			return err
		}
		sessao := dominio.Sessao{UsuarioID: u.ID, CSRF: csrf, CriadaEm: agora, UltimaAtividade: agora}
		if err := d.CriarSessao(ctx, HashToken(token), sessao, o.IP, o.UserAgent); err != nil {
			return err
		}
		u.FalhasLogin, u.BloqueadoAte, u.UltimoAcesso = 0, nil, &agora
		resultado = Login{Usuario: u, Token: token, CSRF: csrf}
		return nil
	})
	if err != nil {
		return Login{}, err
	}
	if bloqueou != nil {
		s.avisarBloqueio(ctx, *bloqueou)
	}
	if recusa != nil {
		return Login{}, recusa
	}
	return resultado, nil
}

// registrarFalha grava a falha na transação da tentativa e decide o bloqueio
// progressivo: a partir da MaxFalhas-ésima falha seguida, bloqueia por
// BloqueioInicial, dobrando a cada nova falha até BloqueioMaximo. Devolve
// verdadeiro quando esta falha aplicou um bloqueio (que é auditado).
func (s *Servico) registrarFalha(ctx context.Context, d Dados, u dominio.Usuario, agora time.Time, o Origem) (bool, error) {
	falhas := u.FalhasLogin + 1
	var ate *time.Time
	if falhas >= s.cfg.MaxFalhas {
		dur := s.cfg.BloqueioMaximo
		if passo := falhas - s.cfg.MaxFalhas; passo < 20 {
			if p := s.cfg.BloqueioInicial << passo; p < dur {
				dur = p
			}
		}
		t := agora.Add(dur)
		ate = &t
	}
	if err := d.RegistrarFalhaLogin(ctx, u.ID, falhas, ate); err != nil {
		return false, err
	}
	if ate == nil {
		return false, nil
	}
	return true, d.RegistrarAuditoria(ctx, o.registro(u.ID, dominio.AcaoAlteracao,
		map[string]any{"falhasLogin": u.FalhasLogin},
		map[string]any{"falhasLogin": falhas, "bloqueadoAte": ate, "motivo": "tentativas_de_login"}))
}

// avisarBloqueio informa o titular, já que a resposta da API não diferencia
// bloqueio de senha errada.
func (s *Servico) avisarBloqueio(ctx context.Context, u dominio.Usuario) {
	link := strings.TrimRight(s.cfg.URLPublica, "/") + "/recuperar-senha"
	corpo := fmt.Sprintf("Olá, %s.\n\nHouve várias tentativas de acesso com senha incorreta na sua conta do Alcance, "+
		"e o acesso foi bloqueado temporariamente por segurança.\n\n"+
		"Se foi você, aguarde alguns minutos ou redefina a senha agora em:\n%s\n\n"+
		"Se não foi você, redefina a senha e avise a coordenação.\n", u.Nome, link)
	if err := s.correio.Enviar(ctx, u.Email, "Alcance — acesso bloqueado temporariamente", corpo); err != nil {
		s.log.ErrorContext(ctx, "falha ao avisar bloqueio", "usuario_id", u.ID)
	}
}

// Autenticado é o usuário dono de uma sessão válida.
type Autenticado struct {
	Usuario dominio.Usuario
	Sessao  dominio.Sessao
}

// Autenticar valida o token do cookie e renova a sessão (RF-AUT-02).
func (s *Servico) Autenticar(ctx context.Context, token string) (Autenticado, error) {
	if token == "" {
		return Autenticado{}, ErrSessaoInvalida
	}
	agora := s.cfg.Relogio()
	d := s.armazem.Dados()
	h := HashToken(token)
	sessao, err := d.SessaoPorToken(ctx, h)
	if errors.Is(err, dominio.ErrNaoAutenticado) {
		return Autenticado{}, ErrSessaoInvalida
	}
	if err != nil {
		return Autenticado{}, err
	}
	if agora.Sub(sessao.UltimaAtividade) > s.cfg.InatividadeSessao {
		_ = d.RemoverSessao(ctx, h)
		return Autenticado{}, ErrSessaoInvalida
	}
	u, _, err := d.UsuarioPorID(ctx, sessao.UsuarioID)
	if err != nil || !u.Ativo {
		_ = d.RemoverSessao(ctx, h)
		return Autenticado{}, ErrSessaoInvalida
	}
	// Renova no máximo uma vez por minuto, para não escrever a cada requisição.
	if agora.Sub(sessao.UltimaAtividade) > time.Minute {
		if err := d.TocarSessao(ctx, h, agora); err != nil {
			return Autenticado{}, err
		}
		sessao.UltimaAtividade = agora
	}
	return Autenticado{Usuario: u, Sessao: sessao}, nil
}

// Sair encerra a sessão (RF-AUT-02).
func (s *Servico) Sair(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.armazem.Dados().RemoverSessao(ctx, HashToken(token))
}

// TrocarSenha troca a senha do próprio usuário (RF-AUT-04). Senha atual errada
// conta no mesmo contador do login; ao atingir o bloqueio, todas as sessões
// caem. Em sucesso, encerra as demais sessões e os links de recuperação pendentes.
func (s *Servico) TrocarSenha(ctx context.Context, usuarioID uuid.UUID, tokenAtual, senhaAtual, novaSenha string, o Origem) error {
	agora := s.cfg.Relogio()
	var recusa error
	var bloqueou *dominio.Usuario

	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		u, hash, err := d.UsuarioPorIDTravado(ctx, usuarioID)
		if err != nil {
			return err
		}
		ok, err := ConferirSenha(senhaAtual, hash)
		if err != nil {
			return fmt.Errorf("conferir senha: %w", err)
		}
		if !ok {
			novoBloqueio, err := s.registrarFalha(ctx, d, u, agora, o)
			if err != nil {
				return err
			}
			if novoBloqueio {
				bloqueou = &u
				if err := d.RemoverSessoesDoUsuario(ctx, u.ID); err != nil {
					return err
				}
			}
			recusa = ErrSenhaAtualIncorreta
			return nil
		}
		if errPolitica := dominio.ValidarPoliticaSenha(novaSenha, u.Email); errPolitica != nil {
			recusa = errPolitica
			return nil
		}
		if senhaAtual == novaSenha {
			recusa = dominio.ErrSenhaFraca.ComCampo("novaSenha", "A nova senha precisa ser diferente da atual.")
			return nil
		}
		if err := s.gravarSenha(ctx, d, u, novaSenha, "troca", o); err != nil {
			return err
		}
		if err := d.EncerrarRecuperacoesDoUsuario(ctx, u.ID, agora); err != nil {
			return err
		}
		sessao, err := d.SessaoPorToken(ctx, HashToken(tokenAtual))
		if err != nil {
			return err
		}
		if err := d.RemoverSessoesDoUsuario(ctx, u.ID); err != nil {
			return err
		}
		return d.CriarSessao(ctx, HashToken(tokenAtual), sessao, o.IP, o.UserAgent)
	})
	if err != nil {
		return err
	}
	if bloqueou != nil {
		s.avisarBloqueio(ctx, *bloqueou)
	}
	return recusa
}

// SolicitarRecuperacao envia o link de redefinição (RF-AUT-03). Responde da mesma
// forma exista ou não a conta, e limita os pedidos por conta, para não servir
// de instrumento de inundação de e-mails.
func (s *Servico) SolicitarRecuperacao(ctx context.Context, email string, o Origem) error {
	agora := s.cfg.Relogio()
	d := s.armazem.Dados()
	u, _, err := d.UsuarioPorEmail(ctx, strings.TrimSpace(email))
	if errors.Is(err, dominio.ErrNaoEncontrado) {
		return nil
	}
	if err != nil {
		return err
	}
	if !u.Ativo {
		return nil
	}
	recentes, err := d.ContarRecuperacoesDesde(ctx, u.ID, agora.Add(-s.cfg.ValidadeRecuperacao))
	if err != nil {
		return err
	}
	if recentes >= s.cfg.MaxRecuperacoesJanela {
		s.log.WarnContext(ctx, "limite de pedidos de recuperação atingido", "usuario_id", u.ID)
		return nil
	}
	token, err := tokenAleatorio()
	if err != nil {
		return err
	}
	if err := d.CriarRecuperacao(ctx, HashToken(token), u.ID, agora, agora.Add(s.cfg.ValidadeRecuperacao)); err != nil {
		return err
	}
	link := strings.TrimRight(s.cfg.URLPublica, "/") + "/redefinir-senha?token=" + token
	corpo := fmt.Sprintf("Olá, %s.\n\nRecebemos um pedido para redefinir a sua senha do Alcance.\n"+
		"Use o link abaixo em até %d minutos. Ele só funciona uma vez:\n\n%s\n\n"+
		"Se você não fez este pedido, ignore esta mensagem; sua senha continua a mesma.\n",
		u.Nome, int(s.cfg.ValidadeRecuperacao.Minutes()), link)
	if err := s.correio.Enviar(ctx, u.Email, "Alcance — redefinição de senha", corpo); err != nil {
		// Não revela a falha a quem pediu; registra para a operação, sem o endereço.
		s.log.ErrorContext(ctx, "falha ao enviar e-mail de recuperação", "usuario_id", u.ID)
	}
	return nil
}

// RedefinirSenha conclui a recuperação: valida o token, troca a senha, desbloqueia
// a conta e encerra todas as sessões (RF-AUT-03, desbloqueio por e-mail).
func (s *Servico) RedefinirSenha(ctx context.Context, token, novaSenha string, o Origem) error {
	agora := s.cfg.Relogio()
	return s.armazem.EmTransacao(ctx, func(d Dados) error {
		rec, err := d.RecuperacaoPorToken(ctx, HashToken(token))
		if errors.Is(err, dominio.ErrNaoEncontrado) {
			return ErrTokenInvalido
		}
		if err != nil {
			return err
		}
		if rec.UsadoEm != nil || !agora.Before(rec.ExpiraEm) {
			return ErrTokenInvalido
		}
		u, _, err := d.UsuarioPorIDTravado(ctx, rec.UsuarioID)
		if err != nil {
			return err
		}
		if !u.Ativo {
			return ErrTokenInvalido
		}
		if errPolitica := dominio.ValidarPoliticaSenha(novaSenha, u.Email); errPolitica != nil {
			return errPolitica
		}
		if err := s.gravarSenha(ctx, d, u, novaSenha, "redefinicao", o); err != nil {
			return err
		}
		if err := d.EncerrarRecuperacoesDoUsuario(ctx, u.ID, agora); err != nil {
			return err
		}
		return d.RemoverSessoesDoUsuario(ctx, u.ID)
	})
}

func (s *Servico) gravarSenha(ctx context.Context, d Dados, u dominio.Usuario, novaSenha, motivo string, o Origem) error {
	hash, err := GerarHashSenha(novaSenha)
	if err != nil {
		return err
	}
	if err := d.AtualizarSenha(ctx, u.ID, hash, false); err != nil {
		return err
	}
	return d.RegistrarAuditoria(ctx, o.registro(u.ID, dominio.AcaoAlteracao,
		map[string]any{"trocarSenha": u.TrocarSenha, "falhasLogin": u.FalhasLogin},
		map[string]any{"senha": "alterada", "motivo": motivo, "trocarSenha": false, "falhasLogin": 0}))
}

// CriarAdministrador cria a primeira conta de administrador com senha temporária
// e troca obrigatória no primeiro acesso (RF-AUT-04). Usado pela linha de comando.
func (s *Servico) CriarAdministrador(ctx context.Context, nome, email string) (string, error) {
	nome, email = strings.TrimSpace(nome), strings.TrimSpace(email)
	if nome == "" || !strings.Contains(email, "@") {
		return "", dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", "Informe nome e e-mail válidos.")
	}
	temporaria, hash, err := SenhaTemporaria()
	if err != nil {
		return "", err
	}
	err = s.armazem.EmTransacao(ctx, func(d Dados) error {
		u := dominio.Usuario{Nome: nome, Email: email, Perfil: dominio.PerfilAdministrador, Ativo: true, TrocarSenha: true}
		id, err := d.CriarUsuario(ctx, u, hash)
		if err != nil {
			return err
		}
		return d.RegistrarAuditoria(ctx, dominio.RegistroAuditoria{
			Entidade: "usuario", EntidadeID: &id, Acao: dominio.AcaoCadastro,
			ValorNovo: map[string]any{"nome": nome, "email": email, "perfil": u.Perfil, "origem": "linha_de_comando"},
		})
	})
	if err != nil {
		return "", err
	}
	return temporaria, nil
}
