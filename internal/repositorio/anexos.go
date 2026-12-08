package repositorio

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// InserirAnexo persiste um novo anexo na tabela.
func (r *Repos) InserirAnexo(ctx context.Context, a dominio.Anexo) error {
	_, err := r.ex.Exec(ctx, `
		INSERT INTO anexo
		  (id, tipo_vinculo, vinculo_id, vinculo_turma_id, categoria, nome_original, nome_armazenado,
		   mime_type, tamanho_bytes, largura_miniatura, altura_miniatura, criado_por)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		a.ID, string(a.TipoVinculo), a.VinculoID, a.VinculoTurmaID, string(a.Categoria),
		a.NomeOriginal, a.NomeArmazenado, a.MimeType, a.TamanhoBytes,
		a.LarguraMiniatura, a.AlturaMiniatura, a.CriadoPor)
	if err != nil {
		return fmt.Errorf("inserir anexo: %w", err)
	}
	return nil
}

// BuscarAnexo devolve um anexo pelo ID. Devolve nil se não existir ou se
// estiver logicamente excluído.
func (r *Repos) BuscarAnexo(ctx context.Context, id uuid.UUID) (*dominio.Anexo, error) {
	var a dominio.Anexo
	var tv, cat string
	err := r.ex.QueryRow(ctx, `
		SELECT id, tipo_vinculo, vinculo_id, vinculo_turma_id, categoria, nome_original, nome_armazenado,
		       mime_type, tamanho_bytes, largura_miniatura, altura_miniatura,
		       excluido_em, criado_por, criado_em
		FROM anexo
		WHERE id = $1 AND excluido_em IS NULL`, id).Scan(
		&a.ID, &tv, &a.VinculoID, &a.VinculoTurmaID, &cat, &a.NomeOriginal, &a.NomeArmazenado,
		&a.MimeType, &a.TamanhoBytes, &a.LarguraMiniatura, &a.AlturaMiniatura,
		&a.ExcluidoEm, &a.CriadoPor, &a.CriadoEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("buscar anexo: %w", err)
	}
	a.TipoVinculo = dominio.TipoVinculo(tv)
	a.Categoria = dominio.CategoriaAnexo(cat)
	return &a, nil
}

// ListarAnexos devolve os anexos ativos de um objetivo ou turma, em ordem
// cronológica inversa (mais recente primeiro).
func (r *Repos) ListarAnexos(ctx context.Context, tipoVinculo string, vinculoID uuid.UUID) ([]dominio.AnexoListado, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT a.id, a.nome_original, a.mime_type, a.tamanho_bytes, a.categoria,
		       (a.largura_miniatura IS NOT NULL) AS tem_miniatura,
		       u.id, u.nome, a.criado_em
		FROM anexo a
		JOIN usuario u ON u.id = a.criado_por
		WHERE a.tipo_vinculo = $1 AND a.vinculo_id = $2
		  AND a.excluido_em IS NULL
		ORDER BY a.criado_em DESC`,
		tipoVinculo, vinculoID)
	if err != nil {
		return nil, fmt.Errorf("listar anexos: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.AnexoListado, error) {
		var al dominio.AnexoListado
		var cat string
		err := row.Scan(
			&al.ID, &al.NomeOriginal, &al.MimeType, &al.TamanhoBytes, &cat,
			&al.TemMiniatura, &al.CriadoPor.ID, &al.CriadoPor.Nome, &al.CriadoEm)
		al.Categoria = dominio.CategoriaAnexo(cat)
		return al, err
	})
}

// MarcarExcluido preenche excluido_em = now() para o anexo.
func (r *Repos) MarcarExcluido(ctx context.Context, id uuid.UUID, _ uuid.UUID) error {
	tag, err := r.ex.Exec(ctx,
		`UPDATE anexo SET excluido_em = now() WHERE id = $1 AND excluido_em IS NULL`, id)
	if err != nil {
		return fmt.Errorf("marcar anexo como excluído: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil // já excluído; idempotente
	}
	return nil
}
