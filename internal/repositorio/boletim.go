package repositorio

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// AlunoBoletim é o aluno com dados completos para o boletim.
type AlunoBoletim struct {
	ID             uuid.UUID
	Nome           string
	Numero         int
	DataNascimento dominio.Data
	TurmaID        uuid.UUID
	TurmaAnome     string
	AnoLetivo      int
}

// BuscarAlunoBoletim retorna os dados do aluno para o boletim, incluindo turma e ano letivo.
func (r *Repos) BuscarAlunoBoletim(ctx context.Context, alunoID uuid.UUID) (AlunoBoletim, error) {
	var a AlunoBoletim
	err := r.ex.QueryRow(ctx, `
		SELECT al.id, al.nome, al.numero, al.data_nascimento, al.turma_id, t.nome, ano.ano
		FROM aluno al
		JOIN turma t ON t.id = al.turma_id
		JOIN ano_letivo ano ON ano.id = t.ano_letivo_id
		WHERE al.id = $1`,
		alunoID).Scan(&a.ID, &a.Nome, &a.Numero, &a.DataNascimento.Time, &a.TurmaID, &a.TurmaAnome, &a.AnoLetivo)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, dominio.NovoErro(dominio.TipoNaoEncontrado, "BOLETIM_ALUNO_NAO_ENCONTRADO", "Aluno não encontrado.")
	}
	if err != nil {
		return a, fmt.Errorf("buscar aluno para boletim: %w", err)
	}
	return a, nil
}

// ResponsavelPrincipal retorna o nome do responsável principal do aluno.
// Retorna string vazia se não houver.
func (r *Repos) ResponsavelPrincipal(ctx context.Context, alunoID uuid.UUID) (string, error) {
	var nome string
	err := r.ex.QueryRow(ctx, `
		SELECT p.nome
		FROM aluno_responsavel ar
		JOIN responsavel p ON p.id = ar.responsavel_id
		WHERE ar.aluno_id = $1 AND ar.principal
		LIMIT 1`,
		alunoID).Scan(&nome)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("buscar responsável principal: %w", err)
	}
	return nome, nil
}
