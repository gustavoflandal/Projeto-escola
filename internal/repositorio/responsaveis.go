package repositorio

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

var errResponsavelNaoEncontrado = dominio.NovoErro(dominio.TipoNaoEncontrado, "RESPONSAVEL_NAO_ENCONTRADO", "Responsável não encontrado.")

// Responsaveis lista os responsáveis do aluno (o principal primeiro).
func (r *Repos) Responsaveis(ctx context.Context, alunoID uuid.UUID) ([]dominio.Responsavel, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT p.id, p.nome, p.parentesco, p.telefone, p.email, ar.principal
		FROM aluno_responsavel ar JOIN responsavel p ON p.id = ar.responsavel_id
		WHERE ar.aluno_id = $1 ORDER BY ar.principal DESC, p.nome`, alunoID)
	if err != nil {
		return nil, fmt.Errorf("listar responsáveis: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.Responsavel, error) {
		var p dominio.Responsavel
		err := row.Scan(&p.ID, &p.Nome, &p.Parentesco, &p.Telefone, &p.Email, &p.Principal)
		return p, err
	})
}

// ResponsavelDoAluno busca um responsável vinculado ao aluno, travando o cadastro.
func (r *Repos) ResponsavelDoAluno(ctx context.Context, alunoID, responsavelID uuid.UUID) (dominio.Responsavel, error) {
	var p dominio.Responsavel
	err := r.ex.QueryRow(ctx, `
		SELECT p.id, p.nome, p.parentesco, p.telefone, p.email, ar.principal
		FROM aluno_responsavel ar JOIN responsavel p ON p.id = ar.responsavel_id
		WHERE ar.aluno_id = $1 AND ar.responsavel_id = $2 FOR UPDATE OF p`, alunoID, responsavelID).
		Scan(&p.ID, &p.Nome, &p.Parentesco, &p.Telefone, &p.Email, &p.Principal)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, errResponsavelNaoEncontrado
	}
	if err != nil {
		return p, fmt.Errorf("ler responsável: %w", err)
	}
	return p, nil
}

// ResponsavelPorEmail busca um responsável ativo pelo e-mail (reaproveitamento entre irmãos).
func (r *Repos) ResponsavelPorEmail(ctx context.Context, email string) (dominio.Responsavel, bool, error) {
	var p dominio.Responsavel
	err := r.ex.QueryRow(ctx, `
		SELECT id, nome, parentesco, telefone, email FROM responsavel WHERE ativo AND lower(email) = lower($1)`, email).
		Scan(&p.ID, &p.Nome, &p.Parentesco, &p.Telefone, &p.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, false, nil
	}
	if err != nil {
		return p, false, fmt.Errorf("buscar responsável: %w", err)
	}
	return p, true, nil
}

// TurmasDoResponsavel lista as turmas dos alunos ligados ao responsável.
func (r *Repos) TurmasDoResponsavel(ctx context.Context, responsavelID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT DISTINCT a.turma_id FROM aluno_responsavel ar JOIN aluno a ON a.id = ar.aluno_id
		WHERE ar.responsavel_id = $1`, responsavelID)
	if err != nil {
		return nil, fmt.Errorf("turmas do responsável: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

// SalvarResponsavel insere (ID nulo) ou atualiza o cadastro e devolve o ID.
func (r *Repos) SalvarResponsavel(ctx context.Context, p dominio.Responsavel) (uuid.UUID, error) {
	var err error
	if p.ID == uuid.Nil {
		err = r.ex.QueryRow(ctx, `
			INSERT INTO responsavel (nome, parentesco, telefone, email) VALUES ($1, $2, $3, $4) RETURNING id`,
			p.Nome, p.Parentesco, p.Telefone, p.Email).Scan(&p.ID)
	} else {
		_, err = r.ex.Exec(ctx, `UPDATE responsavel SET nome = $2, parentesco = $3, telefone = $4, email = $5 WHERE id = $1`,
			p.ID, p.Nome, p.Parentesco, p.Telefone, p.Email)
	}
	if ehUnicidade(err) {
		return uuid.Nil, dominio.NovoErro(dominio.TipoConflito, "EMAIL_RESPONSAVEL_EM_USO",
			"Este e-mail já pertence a outro responsável.").ComCampo("email", "E-mail já cadastrado.")
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("salvar responsável: %w", err)
	}
	return p.ID, nil
}

// VincularResponsavel cria o vínculo (ou atualiza a marca de principal).
func (r *Repos) VincularResponsavel(ctx context.Context, alunoID, responsavelID uuid.UUID, principal bool) error {
	if principal {
		if _, err := r.ex.Exec(ctx, `UPDATE aluno_responsavel SET principal = false WHERE aluno_id = $1 AND responsavel_id <> $2`,
			alunoID, responsavelID); err != nil {
			return fmt.Errorf("desmarcar principal: %w", err)
		}
	}
	_, err := r.ex.Exec(ctx, `
		INSERT INTO aluno_responsavel (aluno_id, responsavel_id, principal) VALUES ($1, $2, $3)
		ON CONFLICT (aluno_id, responsavel_id) DO UPDATE SET principal = EXCLUDED.principal`,
		alunoID, responsavelID, principal)
	if ehUnicidade(err) {
		return dominio.NovoErro(dominio.TipoConflito, "PRINCIPAL_EM_ALTERACAO",
			"Outro responsável foi marcado como principal ao mesmo tempo. Recarregue e tente de novo.")
	}
	if err != nil {
		return fmt.Errorf("vincular responsável: %w", err)
	}
	return nil
}

// DesvincularResponsavel remove o vínculo e desativa o responsável que fica sem alunos.
func (r *Repos) DesvincularResponsavel(ctx context.Context, alunoID, responsavelID uuid.UUID) error {
	if _, err := r.ex.Exec(ctx, `DELETE FROM aluno_responsavel WHERE aluno_id = $1 AND responsavel_id = $2`,
		alunoID, responsavelID); err != nil {
		return fmt.Errorf("desvincular responsável: %w", err)
	}
	_, err := r.ex.Exec(ctx, `
		UPDATE responsavel SET ativo = false
		WHERE id = $1 AND NOT EXISTS (SELECT 1 FROM aluno_responsavel WHERE responsavel_id = $1)`, responsavelID)
	if err != nil {
		return fmt.Errorf("desativar responsável: %w", err)
	}
	return nil
}
