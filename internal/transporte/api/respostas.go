// Package api é a camada de transporte HTTP: rotas, decodificação, sessão,
// CSRF e mapeamento de erros de domínio para códigos HTTP. Não contém regra
// de negócio (docs/arquitetura/visao-geral.md).
package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"alcance/internal/dominio"
)

// envelopeErro segue docs/arquitetura/api.md.
type envelopeErro struct {
	Erro corpoErro `json:"erro"`
}

type corpoErro struct {
	Codigo   string            `json:"codigo"`
	Mensagem string            `json:"mensagem"`
	Campos   map[string]string `json:"campos,omitempty"`
}

var statusPorTipo = map[dominio.TipoErro]int{
	dominio.TipoValidacao:      http.StatusBadRequest,
	dominio.TipoNaoAutenticado: http.StatusUnauthorized,
	dominio.TipoProibido:       http.StatusForbidden,
	dominio.TipoNaoEncontrado:  http.StatusNotFound,
	dominio.TipoConflito:       http.StatusConflict,
	dominio.TipoRegraViolada:   http.StatusUnprocessableEntity,
}

// statusPorCodigo sobrescreve o status para erros específicos do M4 e futuros.
// Usa-se quando o código HTTP difere do padrão do tipo de erro.
var statusPorCodigo = map[string]int{
	"TIPO_NAO_PERMITIDO": http.StatusUnsupportedMediaType,  // 415
	"TAMANHO_EXCEDIDO":   http.StatusRequestEntityTooLarge, // 413
}

var (
	errCorpoInvalido = dominio.NovoErro(dominio.TipoValidacao, "CORPO_INVALIDO", "O corpo da requisição é inválido.")
	errLimiteTaxa    = &dominio.Erro{Codigo: "MUITAS_REQUISICOES", Mensagem: "Muitas tentativas em pouco tempo. Aguarde um minuto."}
	errInterno       = corpoErro{Codigo: "ERRO_INTERNO", Mensagem: "Ocorreu um erro inesperado. Tente novamente."}
)

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// escreverErro traduz o erro. Erro que não é de domínio vira 500 genérico,
// registrado no log sem dados pessoais.
func escreverErro(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var e *dominio.Erro
	if errors.As(err, &e) {
		if e == errLimiteTaxa {
			escreverJSON(w, http.StatusTooManyRequests, envelopeErro{corpoErro{Codigo: e.Codigo, Mensagem: e.Mensagem}})
			return
		}
		// Códigos específicos sobrescrevem o mapeamento padrão por tipo.
		if status, ok := statusPorCodigo[e.Codigo]; ok {
			escreverJSON(w, status, envelopeErro{corpoErro{Codigo: e.Codigo, Mensagem: e.Mensagem}})
			return
		}
		if status, ok := statusPorTipo[e.Tipo]; ok {
			escreverJSON(w, status, envelopeErro{corpoErro{Codigo: e.Codigo, Mensagem: e.Mensagem, Campos: e.Campos}})
			return
		}
	}
	log.ErrorContext(r.Context(), "erro interno", "metodo", r.Method, "rota", r.URL.Path, "erro", err)
	escreverJSON(w, http.StatusInternalServerError, envelopeErro{errInterno})
}

const limiteCorpo = 1 << 20 // 1 MiB

// decodificar lê JSON estrito: exige Content-Type JSON, recusa campos
// desconhecidos e corpo maior que 1 MiB.
func decodificar(w http.ResponseWriter, r *http.Request, destino any) error {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return errCorpoInvalido.ComCampo("_", "Envie o corpo em JSON (Content-Type: application/json).")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limiteCorpo))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return errCorpoInvalido
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errCorpoInvalido
	}
	return nil
}
