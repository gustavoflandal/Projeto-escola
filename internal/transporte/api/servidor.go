package api

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"alcance/internal/servico/ajustenota"
	"alcance/internal/servico/analise"
	"alcance/internal/servico/anexos"
	"alcance/internal/servico/auditoria"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/contraturno"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/exame"
	"alcance/internal/servico/notas"
	"alcance/internal/servico/painel"
	"alcance/internal/servico/perfilavaliacao"
	"alcance/internal/servico/quadro"
	"alcance/internal/servico/usuarios"
)

// NomeCookieSessao é o cookie HttpOnly que carrega o token da sessão.
const NomeCookieSessao = "alcance_sessao"

// Config da camada HTTP.
type Config struct {
	CookieSeguro bool // Secure no cookie e HSTS; obrigatório em produção
	// ProxiesConfiaveis lista as faixas (CIDR) do proxy reverso. Só conexões vindas
	// delas têm o X-Forwarded-For considerado; as demais usam o IP da conexão.
	// Vazio = nunca confiar em cabeçalho (ADR-0010).
	ProxiesConfiaveis []string
	WebDir            string // frontend compilado; vazio = não serve estáticos
	LoginsPorMin      int    // limite por IP nas rotas sem sessão
	Relogio           func() time.Time
	VerificarSaude    func(context.Context) error
	// SegredoDispositivo assina o cookie alcance_dispositivo (ADR-0018). Vazio usa o segredo
	// público de desenvolvimento: só para testes; o servidor passa o segredo real.
	SegredoDispositivo []byte
	// Ambiente (desenvolvimento, homologacao, producao). Vazio vale como desenvolvimento (testes).
	// Fora do desenvolvimento, SegredoDispositivo é obrigatório e NovoRoteador entra em pânico sem ele.
	Ambiente string
	// ImpressoesPorMin limita os avisos de impressão por usuário (padrão 30).
	ImpressoesPorMin int
}

// Servicos são os serviços de aplicação usados pelos handlers.
type Servicos struct {
	Auth        *autenticacao.Servico
	Escolar     *escolar.Servico
	Usuarios    *usuarios.Servico
	Diario      *diario.Servico
	Avaliacao   *avaliacao.Servico
	Anexos      *anexos.Servico
	Quadro      *quadro.Servico
	Boletim     *boletim.Servico
	Analise     *analise.Servico
	Contraturno *contraturno.Servico
	Painel      *painel.Servico
	// Perfil é o serviço do perfil de avaliação do ano e AjusteNota, o do ajuste da nota final pelo professor (M8).
	// As rotas existem sempre; sem o serviço (só em testes de outros módulos), respondem 500.
	Perfil     *perfilavaliacao.Servico
	AjusteNota *ajustenota.Servico
	// Auditoria é o serviço de consulta e configuração da auditoria (M7b). Nulo desliga a captura
	// de acesso e as rotas /auditoria respondem 500 (só em testes de outros módulos).
	Auditoria *auditoria.Servico
	// Notas é o serviço da avaliação por notas (M9a): modalidade por período, instrumentos e notas. As rotas existem
	// sempre; sem o serviço (só em testes de outros módulos), respondem 500.
	Notas *notas.Servico
	// Exames é o serviço do exame final (M9b). As rotas existem sempre; sem o serviço (só em testes de outros módulos),
	// respondem 500.
	Exames *exame.Servico
}

// Servidor reúne dependências dos handlers.
type Servidor struct {
	auth        *autenticacao.Servico
	escolar     *escolar.Servico
	usuarios    *usuarios.Servico
	diario      *diario.Servico
	avaliacao   *avaliacao.Servico
	anexos      *anexos.Servico
	quadro      *quadro.Servico
	boletim     *boletim.Servico
	analise     *analise.Servico
	contraturno *contraturno.Servico
	painel      *painel.Servico
	perfil      *perfilavaliacao.Servico
	ajusteNota  *ajustenota.Servico
	auditoria   *auditoria.Servico
	notas       *notas.Servico
	exames      *exame.Servico
	cfg         Config
	log         *slog.Logger
	limites     *limitador

	segredoDispositivo []byte
	limiteImpressao    *limitador
}

// NovoRoteador monta todas as rotas da aplicação.
func NovoRoteador(svc Servicos, cfg Config, log *slog.Logger) http.Handler {
	if cfg.Relogio == nil {
		cfg.Relogio = time.Now
	}
	if cfg.LoginsPorMin == 0 {
		cfg.LoginsPorMin = 20
	}
	if len(cfg.SegredoDispositivo) == 0 {
		if cfg.Ambiente != "" && cfg.Ambiente != "desenvolvimento" {
			panic("api.NovoRoteador: SegredoDispositivo é obrigatório fora do desenvolvimento")
		}
		cfg.SegredoDispositivo = []byte(auditoria.SegredoDesenvolvimento)
	}
	if cfg.ImpressoesPorMin == 0 {
		cfg.ImpressoesPorMin = 30
	}
	s := &Servidor{auth: svc.Auth, escolar: svc.Escolar, usuarios: svc.Usuarios, diario: svc.Diario, avaliacao: svc.Avaliacao, anexos: svc.Anexos, quadro: svc.Quadro, boletim: svc.Boletim, analise: svc.Analise, contraturno: svc.Contraturno, painel: svc.Painel, perfil: svc.Perfil, ajusteNota: svc.AjusteNota, auditoria: svc.Auditoria, notas: svc.Notas, exames: svc.Exames, cfg: cfg, log: log, limites: novoLimitador(cfg.LoginsPorMin, cfg.Relogio), segredoDispositivo: cfg.SegredoDispositivo, limiteImpressao: novoLimitador(cfg.ImpressoesPorMin, cfg.Relogio)}

	// A impressão de presença confere a atividade pelo vínculo do serviço do contraturno.
	if svc.Auditoria != nil && svc.Contraturno != nil {
		svc.Auditoria.DefinirConferidorAtividade(svc.Contraturno)
	}

	r := chi.NewRouter()
	if len(cfg.ProxiesConfiaveis) > 0 {
		r.Use(middleware.ClientIPFromXFF(cfg.ProxiesConfiaveis...))
	} else {
		r.Use(middleware.ClientIPFromRemoteAddr)
	}
	r.Use(middleware.Recoverer)
	r.Use(s.registrarAcesso)
	r.Use(s.cabecalhosSeguranca)

	r.Get("/saude", s.saude)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.NoCache)
		r.Use(s.dispositivo)

		// Sem sessão, com limite por IP.
		r.Group(func(r chi.Router) {
			r.Use(s.limitarPorIP)
			r.Use(s.origemAuditoria)
			r.Post("/sessao", s.entrar)
			r.Post("/senha/recuperacao", s.solicitarRecuperacao)
			r.Post("/senha/redefinicao", s.redefinirSenha)
		})

		// Com sessão.
		r.Group(func(r chi.Router) {
			r.Use(s.exigirSessao)
			r.Use(s.exigirCSRF)
			r.Use(s.origemAuditoria)
			r.Get("/eu", s.eu)
			r.Delete("/sessao", s.sair)
			r.Post("/senha/troca", s.trocarSenha)

			// Daqui em diante, bloqueado enquanto a troca de senha for obrigatória (RF-AUT-04).
			r.Group(func(r chi.Router) {
				r.Use(s.exigirSenhaTrocada)
				s.rotasEscolares(r)
				s.rotasDiario(r)
				s.rotasAvaliacao(r)
				s.rotasNotas(r)
				s.rotasAnexos(r)
				s.rotasM5(r)
				s.rotasContraturno(r)
				s.rotasPainel(r)
				s.rotasPerfil(r)
				s.rotasAuditoria(r)
			})
		})

		r.NotFound(func(w http.ResponseWriter, r *http.Request) {
			escreverJSON(w, http.StatusNotFound, envelopeErro{corpoErro{Codigo: "ROTA_INEXISTENTE", Mensagem: "Rota inexistente."}})
		})
	})

	if cfg.WebDir != "" {
		r.NotFound(servirSPA(cfg.WebDir))
	}
	return r
}

func (s *Servidor) saude(w http.ResponseWriter, r *http.Request) {
	if s.cfg.VerificarSaude != nil {
		if err := s.cfg.VerificarSaude(r.Context()); err != nil {
			s.log.ErrorContext(r.Context(), "verificação de saúde falhou", "erro", err)
			escreverJSON(w, http.StatusServiceUnavailable, map[string]string{"situacao": "indisponivel"})
			return
		}
	}
	escreverJSON(w, http.StatusOK, map[string]string{"situacao": "ok"})
}

// registrarAcesso grava rota, status e latência. Nunca registra corpo nem dados pessoais.
func (s *Servidor) registrarAcesso(prox http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		// exigirSessao preenche o identificador; o log o lê depois que a requisição termina.
		usuarioID := new(string)
		prox.ServeHTTP(ww, r.WithContext(context.WithValue(r.Context(), chaveUsuarioLog, usuarioID)))
		s.log.InfoContext(r.Context(), "requisicao",
			"metodo", r.Method, "rota", r.URL.Path, "status", ww.Status(),
			"duracao_ms", time.Since(inicio).Milliseconds(), "usuario_id", *usuarioID)
	})
}

func (s *Servidor) cabecalhosSeguranca(prox http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "geolocation=(), microphone=()")
		h.Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data: blob:; style-src 'self'; script-src 'self'; "+
				"font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		if s.cfg.CookieSeguro {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		prox.ServeHTTP(w, r)
	})
}

func (s *Servidor) limitarPorIP(prox http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.limites.permitir(chaveLimite(r)) {
			escreverErro(w, r, s.log, errLimiteTaxa)
			return
		}
		prox.ServeHTTP(w, r)
	})
}

type chaveContexto int

const (
	chaveAutenticado chaveContexto = iota + 1
	chaveUsuarioLog
)

func autenticadoDe(ctx context.Context) (autenticacao.Autenticado, bool) {
	a, ok := ctx.Value(chaveAutenticado).(autenticacao.Autenticado)
	return a, ok
}

func tokenDoCookie(r *http.Request) string {
	c, err := r.Cookie(NomeCookieSessao)
	if err != nil {
		return ""
	}
	return c.Value
}

// exigirSessao valida o cookie e coloca o usuário no contexto (RF-AUT-02).
func (s *Servidor) exigirSessao(prox http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		aut, err := s.auth.Autenticar(r.Context(), tokenDoCookie(r))
		if err != nil {
			s.limparCookie(w)
			escreverErro(w, r, s.log, err)
			return
		}
		if id, ok := r.Context().Value(chaveUsuarioLog).(*string); ok {
			*id = aut.Usuario.ID.String()
		}
		prox.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), chaveAutenticado, aut)))
	})
}

var errCSRF = &corpoErro{Codigo: "CSRF_INVALIDO", Mensagem: "A requisição não pôde ser confirmada. Recarregue a página e tente novamente."}

// exigirCSRF confere o cabeçalho X-CSRF-Token em toda escrita.
func (s *Servidor) exigirCSRF(prox http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			prox.ServeHTTP(w, r)
			return
		}
		aut, _ := autenticadoDe(r.Context())
		enviado := r.Header.Get("X-CSRF-Token")
		if enviado == "" || subtle.ConstantTimeCompare([]byte(enviado), []byte(aut.Sessao.CSRF)) != 1 {
			escreverJSON(w, http.StatusForbidden, envelopeErro{*errCSRF})
			return
		}
		prox.ServeHTTP(w, r)
	})
}

func (s *Servidor) exigirSenhaTrocada(prox http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if aut, _ := autenticadoDe(r.Context()); aut.Usuario.TrocarSenha {
			escreverJSON(w, http.StatusForbidden, envelopeErro{corpoErro{
				Codigo: "TROCA_SENHA_OBRIGATORIA", Mensagem: "Troque a sua senha para continuar."}})
			return
		}
		prox.ServeHTTP(w, r)
	})
}

// ipDe devolve o IP do cliente resolvido pelo middleware ClientIPFrom*.
func ipDe(r *http.Request) string {
	if ip := middleware.GetClientIP(r.Context()); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// chaveLimite agrupa IPv6 por /64: um cliente costuma controlar o prefixo inteiro.
func chaveLimite(r *http.Request) string {
	ip := middleware.GetClientIPAddr(r.Context())
	if ip.Is6() && !ip.Is4In6() {
		if p, err := ip.Prefix(64); err == nil {
			return p.String()
		}
	}
	return ipDe(r)
}

// servirSPA entrega o frontend compilado; rotas desconhecidas caem no index.html.
func servirSPA(dir string) http.HandlerFunc {
	arquivos := http.FileServer(http.Dir(dir))
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			escreverJSON(w, http.StatusNotFound, envelopeErro{corpoErro{Codigo: "ROTA_INEXISTENTE", Mensagem: "Rota inexistente."}})
			return
		}
		caminho := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if info, err := os.Stat(caminho); err != nil || info.IsDir() {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		arquivos.ServeHTTP(w, r)
	}
}
