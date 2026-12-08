package aplicacao

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"

	"alcance/internal/dominio"
	"alcance/internal/servico/auditoria"
)

// ErrSegredoDiferente é devolvido quando o segredo configurado não é o que selou a trilha
// (contrato M7b, 7.3).
var ErrSegredoDiferente = errors.New("o segredo da auditoria não é o mesmo que selou a trilha; restaure o segredo correto")

// LeitorDeCabeca é o que a conferência do segredo precisa do repositório.
type LeitorDeCabeca interface {
	LerCabeca(ctx context.Context, c dominio.Cadeia) (*dominio.CabecaCadeia, error)
}

// ConferirSegredo compara o id do segredo configurado com o gravado em auditoria_cadeia. Fora do
// desenvolvimento, a diferença é recusada; em desenvolvimento, só avisa (e o selador segue
// recusando selar com o segredo errado, dentro do repositório). Servidor, criar-admin e extrator
// usam esta mesma conferência.
func ConferirSegredo(ctx context.Context, ambiente string, segredo []byte, l LeitorDeCabeca, log *slog.Logger) error {
	id := auditoria.IDSegredo(segredo)
	for _, c := range []dominio.Cadeia{dominio.CadeiaPermanente, dominio.CadeiaAcesso} {
		cab, err := l.LerCabeca(ctx, c)
		if err != nil {
			return fmt.Errorf("conferir segredo da auditoria: %w", err)
		}
		if cab == nil || bytes.Equal(cab.IDSegredo, id) {
			continue
		}
		if ambiente != "desenvolvimento" {
			return ErrSegredoDiferente
		}
		if log != nil {
			log.Warn("auditoria: o segredo configurado não é o que selou a trilha; a selagem será recusada", "cadeia", string(c))
		}
	}
	return nil
}
