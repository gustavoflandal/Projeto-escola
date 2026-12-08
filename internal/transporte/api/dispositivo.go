package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// NomeCookieDispositivo é o cookie que identifica a máquina (contrato M7b, seção 6). É persistente
// de propósito: identifica o dispositivo, e não a pessoa.
const NomeCookieDispositivo = "alcance_dispositivo"

// validadeDispositivo são 400 dias, o máximo que os navegadores aceitam.
const validadeDispositivo = 400 * 24 * 60 * 60

// assinaturaDispositivo é base64url(HMAC-SHA256(segredo, "alcance/dispositivo/v1" ‖ uuid))[:16].
func assinaturaDispositivo(segredo []byte, id uuid.UUID) string {
	m := hmac.New(sha256.New, segredo)
	m.Write([]byte("alcance/dispositivo/v1"))
	m.Write([]byte(id.String()))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))[:16]
}

// lerDispositivo valida o cookie. Formato errado ou assinatura que não confere = ausente.
func lerDispositivo(segredo []byte, valor string) (uuid.UUID, bool) {
	corte := strings.LastIndexByte(valor, '.')
	if corte < 0 {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(valor[:corte])
	if err != nil || id.String() != valor[:corte] {
		return uuid.Nil, false
	}
	if !hmac.Equal([]byte(valor[corte+1:]), []byte(assinaturaDispositivo(segredo, id))) {
		return uuid.Nil, false
	}
	return id, true
}

// dispositivoReq é o estado do cookie de dispositivo numa requisição.
type dispositivoReq struct {
	id      uuid.UUID
	emitido bool // já houve Set-Cookie nesta resposta
}

type chaveDispositivo struct{}

func dispositivoDe(ctx context.Context) *dispositivoReq {
	d, _ := ctx.Value(chaveDispositivo{}).(*dispositivoReq)
	return d
}

func (s *Servidor) emitirDispositivo(w http.ResponseWriter, d *dispositivoReq) {
	http.SetCookie(w, &http.Cookie{
		Name: NomeCookieDispositivo, Value: d.id.String() + "." + assinaturaDispositivo(s.segredoDispositivo, d.id),
		Path: "/api", MaxAge: validadeDispositivo,
		HttpOnly: true, Secure: s.cfg.CookieSeguro, SameSite: http.SameSiteStrictMode,
	})
	d.emitido = true
}

// dispositivo lê o cookie de dispositivo, ou emite um novo, e o põe no contexto. Cookie inválido
// é tratado como ausente, sem erro para o usuário.
func (s *Servidor) dispositivo(prox http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d := &dispositivoReq{}
		if c, err := r.Cookie(NomeCookieDispositivo); err == nil {
			d.id, _ = lerDispositivo(s.segredoDispositivo, c.Value)
		}
		if d.id == uuid.Nil {
			d.id = uuid.New()
			s.emitirDispositivo(w, d)
		}
		prox.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), chaveDispositivo{}, d)))
	})
}

// renovarDispositivo reemite o cookie com o mesmo valor (estende o prazo) depois de uma entrada
// bem-sucedida, a menos que ele já tenha sido emitido nesta resposta.
func (s *Servidor) renovarDispositivo(w http.ResponseWriter, r *http.Request) {
	if d := dispositivoDe(r.Context()); d != nil && !d.emitido {
		s.emitirDispositivo(w, d)
	}
}
