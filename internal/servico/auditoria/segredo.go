package auditoria

import (
	"errors"
	"fmt"

	"alcance/internal/dominio"
)

// TamanhoMinimoSegredo é o menor segredo aceito (contrato 7.3). O segredo fixo de
// desenvolvimento ("alcance-desenvolvimento-inseguro") tem exatamente 32 bytes e, por isso,
// também passa: a recusa vale sempre, sem exceção por ambiente.
const TamanhoMinimoSegredo = 32

// SegredoDesenvolvimento é o segredo fixo e PÚBLICO do desenvolvimento (contrato 7.3). Não tem
// valor de prova: serve a testes, ferramentas e instalações de desenvolvimento.
const SegredoDesenvolvimento = "alcance-desenvolvimento-inseguro"

// ErrSegredoCurto é devolvido quando o segredo tem menos de TamanhoMinimoSegredo bytes.
var ErrSegredoCurto = errors.New("segredo da auditoria com menos de 32 bytes")

// ErrCadeiaSemAnterior indica elo sem chave anterior fora da sequência 1 (M-3).
var ErrCadeiaSemAnterior = errors.New("chave anterior ausente fora da sequência 1")

func validarSegredo(segredo []byte) error {
	if len(segredo) < TamanhoMinimoSegredo {
		return ErrSegredoCurto
	}
	return nil
}

// IDSegredo identifica o segredo sem revelá-lo: os 8 primeiros bytes de
// HMAC(segredo, "alcance/auditoria/id-segredo") (contrato 3.6).
func IDSegredo(segredo []byte) []byte {
	return hmacSHA256(segredo, []byte("alcance/auditoria/id-segredo"))[:8]
}

// ChaveEncadeada calcula a chave do elo seq. Só a sequência 1 parte de 32 zeros explícitos; um
// anterior vazio em qualquer outra sequência é erro, e não zeros silenciosos (M-3).
func ChaveEncadeada(segredo []byte, c dominio.Cadeia, seq int64, mac, anterior []byte) ([]byte, error) {
	if seq == 1 {
		anterior = make([]byte, tamanhoChave)
	} else if len(anterior) == 0 {
		return nil, fmt.Errorf("sequência %d da cadeia %s: %w", seq, c, ErrCadeiaSemAnterior)
	}
	return chaveBruta(segredo, c, seq, mac, anterior), nil
}
