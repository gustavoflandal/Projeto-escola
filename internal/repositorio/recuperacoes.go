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

var errRecuperacaoInexistente = dominio.NovoErro(dominio.TipoNaoEncontrado, "RECUPERACAO_NAO_ENCONTRADA", "Pedido de recuperação não encontrado.")

// CriarRecuperacao grava o hash do token de recuperação.
func (r *Repos) CriarRecuperacao(ctx context.Context, tokenHash []byte, usuarioID uuid.UUID, criadoEm, expiraEm time.Time) error {
	_, err := r.ex.Exec(ctx,
		`INSERT INTO recuperacao_senha (token_hash, usuario_id, criado_em, expira_em) VALUES ($1, $2, $3, $4)`,
		tokenHash, usuarioID, criadoEm, expiraEm)
	if err != nil {
		return fmt.Errorf("criar recuperação: %w", err)
	}
	return nil
}

// RecuperacaoPorToken busca o pedido, travando a linha para uso único.
func (r *Repos) RecuperacaoPorToken(ctx context.Context, tokenHash []byte) (dominio.RecuperacaoSenha, error) {
	var rec dominio.RecuperacaoSenha
	err := r.ex.QueryRow(ctx,
		`SELECT usuario_id, expira_em, usado_em FROM recuperacao_senha WHERE token_hash = $1 FOR UPDATE`, tokenHash).
		Scan(&rec.UsuarioID, &rec.ExpiraEm, &rec.UsadoEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.RecuperacaoSenha{}, errRecuperacaoInexistente
	}
	if err != nil {
		return dominio.RecuperacaoSenha{}, fmt.Errorf("ler recuperação: %w", err)
	}
	return rec, nil
}

// ContarRecuperacoesDesde conta os pedidos da conta criados a partir de um instante.
func (r *Repos) ContarRecuperacoesDesde(ctx context.Context, usuarioID uuid.UUID, desde time.Time) (int, error) {
	var n int
	err := r.ex.QueryRow(ctx,
		`SELECT count(*) FROM recuperacao_senha WHERE usuario_id = $1 AND criado_em >= $2`, usuarioID, desde).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("contar recuperações: %w", err)
	}
	return n, nil
}

// RemoverRecuperacoesVencidas apaga pedidos expirados antes do limite.
func (r *Repos) RemoverRecuperacoesVencidas(ctx context.Context, limite time.Time) (int64, error) {
	tag, err := r.ex.Exec(ctx, `DELETE FROM recuperacao_senha WHERE expira_em < $1`, limite)
	if err != nil {
		return 0, fmt.Errorf("remover recuperações vencidas: %w", err)
	}
	return tag.RowsAffected(), nil
}

// EncerrarRecuperacoesDoUsuario marca como usados todos os pedidos pendentes da conta.
func (r *Repos) EncerrarRecuperacoesDoUsuario(ctx context.Context, usuarioID uuid.UUID, agora time.Time) error {
	_, err := r.ex.Exec(ctx,
		`UPDATE recuperacao_senha SET usado_em = $2 WHERE usuario_id = $1 AND usado_em IS NULL`, usuarioID, agora)
	if err != nil {
		return fmt.Errorf("encerrar recuperações: %w", err)
	}
	return nil
}
