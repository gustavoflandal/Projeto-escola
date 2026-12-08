package api

import (
	"net/http"

	"alcance/internal/dominio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/escolar"
)

// usuarioJSON é a representação pública da conta; nunca inclui hash nem contadores.
type usuarioJSON struct {
	ID          string         `json:"id"`
	Nome        string         `json:"nome"`
	Email       string         `json:"email"`
	Perfil      dominio.Perfil `json:"perfil"`
	TrocarSenha bool           `json:"trocarSenha"`
}

func paraUsuarioJSON(u dominio.Usuario) usuarioJSON {
	return usuarioJSON{ID: u.ID.String(), Nome: u.Nome, Email: u.Email, Perfil: u.Perfil, TrocarSenha: u.TrocarSenha}
}

func origemDe(r *http.Request) autenticacao.Origem {
	o := autenticacao.Origem{IP: ipDe(r), UserAgent: r.UserAgent()}
	if d := dispositivoDe(r.Context()); d != nil {
		id := d.id
		o.Dispositivo = &id
	}
	return o
}

func (s *Servidor) gravarCookie(w http.ResponseWriter, token string) {
	// Cookie de sessão do navegador (sem Expires): fecha junto com o navegador,
	// o que protege tablets compartilhados. A inatividade de 8 h é controlada no servidor.
	http.SetCookie(w, &http.Cookie{
		Name: NomeCookieSessao, Value: token, Path: "/",
		HttpOnly: true, Secure: s.cfg.CookieSeguro, SameSite: http.SameSiteStrictMode,
	})
}

func (s *Servidor) limparCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: NomeCookieSessao, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.cfg.CookieSeguro, SameSite: http.SameSiteStrictMode,
	})
}

// POST /api/v1/sessao (RF-AUT-01)
func (s *Servidor) entrar(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Email string `json:"email"`
		Senha string `json:"senha"`
	}
	if err := decodificar(w, r, &corpo); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	login, err := s.auth.Entrar(r.Context(), corpo.Email, corpo.Senha, origemDe(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	s.gravarCookie(w, login.Token)
	s.renovarDispositivo(w, r) // reemite o cookie de dispositivo, estendendo o prazo
	if o := origemAuditoriaDe(r.Context()); o != nil {
		o.usuarioEntrada = login.Usuario.ID // o middleware grava o acesso da tela "sessao"
	}
	escreverJSON(w, http.StatusOK, map[string]any{"usuario": paraUsuarioJSON(login.Usuario), "csrf": login.CSRF})
}

// DELETE /api/v1/sessao (RF-AUT-02)
func (s *Servidor) sair(w http.ResponseWriter, r *http.Request) {
	if err := s.auth.Sair(r.Context(), tokenDoCookie(r)); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	s.limparCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/v1/eu: usuário, CSRF e turmas no formato do seletor de contexto.
// Enquanto a troca de senha for obrigatória, as turmas vêm vazias.
func (s *Servidor) eu(w http.ResponseWriter, r *http.Request) {
	aut, _ := autenticadoDe(r.Context())
	turmas := []escolar.TurmaResumo{}
	if !aut.Usuario.TrocarSenha && s.escolar != nil {
		var err error
		if turmas, err = s.escolar.ResumoTurmas(r.Context(), ator(r)); err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"usuario": paraUsuarioJSON(aut.Usuario),
		"csrf":    aut.Sessao.CSRF,
		"turmas":  turmas,
	})
}

// POST /api/v1/senha/troca (RF-AUT-04)
func (s *Servidor) trocarSenha(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		SenhaAtual string `json:"senhaAtual"`
		NovaSenha  string `json:"novaSenha"`
	}
	if err := decodificar(w, r, &corpo); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	aut, _ := autenticadoDe(r.Context())
	if err := s.auth.TrocarSenha(r.Context(), aut.Usuario.ID, tokenDoCookie(r), corpo.SenhaAtual, corpo.NovaSenha, origemDe(r)); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/v1/senha/recuperacao (RF-AUT-03): sempre 202, exista ou não a conta.
func (s *Servidor) solicitarRecuperacao(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Email string `json:"email"`
	}
	if err := decodificar(w, r, &corpo); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	if err := s.auth.SolicitarRecuperacao(r.Context(), corpo.Email, origemDe(r)); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

// POST /api/v1/senha/redefinicao (RF-AUT-03)
func (s *Servidor) redefinirSenha(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Token     string `json:"token"`
		NovaSenha string `json:"novaSenha"`
	}
	if err := decodificar(w, r, &corpo); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	if err := s.auth.RedefinirSenha(r.Context(), corpo.Token, corpo.NovaSenha, origemDe(r)); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
