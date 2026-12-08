package repositorio

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

var errSessaoInexistente = dominio.NovoErro(dominio.TipoNaoAutenticado, "NAO_AUTENTICADO", "Sessão inexistente.")

// CriarSessao grava a sessão. O token em claro nunca chega ao banco.
func (r *Repos) CriarSessao(ctx context.Context, tokenHash []byte, s dominio.Sessao, ip, userAgent string) error {
	if len(userAgent) > 300 {
		userAgent = userAgent[:300]
	}
	_, err := r.ex.Exec(ctx,
		`INSERT INTO sessao (token_hash, usuario_id, csrf_token, criada_em, ultima_atividade, ip, user_agent)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		tokenHash, s.UsuarioID, s.CSRF, s.CriadaEm, s.UltimaAtividade, ipOuNulo(ip), userAgent)
	if err != nil {
		return fmt.Errorf("criar sessão: %w", err)
	}
	return nil
}

// SessaoPorToken busca a sessão pelo hash do token.
func (r *Repos) SessaoPorToken(ctx context.Context, tokenHash []byte) (dominio.Sessao, error) {
	var s dominio.Sessao
	err := r.ex.QueryRow(ctx,
		`SELECT usuario_id, csrf_token, criada_em, ultima_atividade FROM sessao WHERE token_hash = $1`, tokenHash).
		Scan(&s.UsuarioID, &s.CSRF, &s.CriadaEm, &s.UltimaAtividade)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Sessao{}, errSessaoInexistente
	}
	if err != nil {
		return dominio.Sessao{}, fmt.Errorf("ler sessão: %w", err)
	}
	return s, nil
}

// TocarSessao renova a última atividade (expiração por inatividade, RF-AUT-02).
func (r *Repos) TocarSessao(ctx context.Context, tokenHash []byte, agora time.Time) error {
	if _, err := r.ex.Exec(ctx, `UPDATE sessao SET ultima_atividade = $2 WHERE token_hash = $1`, tokenHash, agora); err != nil {
		return fmt.Errorf("renovar sessão: %w", err)
	}
	return nil
}

// RemoverSessao encerra uma sessão.
func (r *Repos) RemoverSessao(ctx context.Context, tokenHash []byte) error {
	if _, err := r.ex.Exec(ctx, `DELETE FROM sessao WHERE token_hash = $1`, tokenHash); err != nil {
		return fmt.Errorf("remover sessão: %w", err)
	}
	return nil
}

// RemoverSessoesDoUsuario encerra todas as sessões de uma conta (troca ou redefinição de senha).
func (r *Repos) RemoverSessoesDoUsuario(ctx context.Context, usuarioID uuid.UUID) error {
	if _, err := r.ex.Exec(ctx, `DELETE FROM sessao WHERE usuario_id = $1`, usuarioID); err != nil {
		return fmt.Errorf("remover sessões do usuário: %w", err)
	}
	return nil
}

// RemoverSessoesExpiradas apaga sessões inativas desde antes do limite.
func (r *Repos) RemoverSessoesExpiradas(ctx context.Context, limite time.Time) (int64, error) {
	tag, err := r.ex.Exec(ctx, `DELETE FROM sessao WHERE ultima_atividade < $1`, limite)
	if err != nil {
		return 0, fmt.Errorf("remover sessões expiradas: %w", err)
	}
	return tag.RowsAffected(), nil
}
