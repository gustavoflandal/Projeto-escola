package repositorio

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// Ajuste da nota final pelo professor (tabela nota_final_ajuste; D-43; contrato do M8, seção 7).
// Tudo parametrizado. A auditoria é do serviço, na mesma transação.

const colunasAjuste = `n.id, n.turma_disciplina_id, n.aluno_id, n.nota, n.nota_calculada, n.justificativa,
	n.ajustado_por, u.nome, n.ajustado_em`

func lerAjuste(row pgx.CollectableRow) (dominio.AjusteNotaFinal, error) {
	var a dominio.AjusteNotaFinal
	err := row.Scan(&a.ID, &a.TurmaDisciplinaID, &a.AlunoID, &a.Nota, &a.NotaCalculada, &a.Justificativa,
		&a.AjustadoPor, &a.AjustadoPorNome, &a.AjustadoEm)
	return a, err
}

// AjustesDaTurma devolve os ajustes gravados nas disciplinas ativas da turma, com o nome de quem ajustou.
func (r *Repos) AjustesDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.AjusteNotaFinal, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasAjuste+`
		FROM nota_final_ajuste n
		JOIN turma_disciplina td ON td.id = n.turma_disciplina_id
		JOIN usuario u ON u.id = n.ajustado_por
		WHERE td.turma_id = $1 AND td.ativo`, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar ajustes da nota final: %w", err)
	}
	out, err := pgx.CollectRows(rows, lerAjuste)
	if err != nil {
		return nil, fmt.Errorf("ler ajustes da nota final: %w", err)
	}
	return out, nil
}

// AjusteDoAluno devolve o ajuste do aluno na disciplina, travando a linha para alteração, ou nil.
func (r *Repos) AjusteDoAluno(ctx context.Context, turmaDisciplinaID, alunoID uuid.UUID) (*dominio.AjusteNotaFinal, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasAjuste+`
		FROM nota_final_ajuste n JOIN usuario u ON u.id = n.ajustado_por
		WHERE n.turma_disciplina_id = $1 AND n.aluno_id = $2 FOR UPDATE OF n`, turmaDisciplinaID, alunoID)
	if err != nil {
		return nil, fmt.Errorf("ler ajuste da nota final: %w", err)
	}
	a, err := pgx.CollectExactlyOneRow(rows, lerAjuste)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler ajuste da nota final: %w", err)
	}
	return &a, nil
}

// TravarTurmaDisciplina serializa o ajuste da nota final e o fechamento do último período da
// disciplina: os dois travam a mesma linha de turma_disciplina até o fim da transação.
func (r *Repos) TravarTurmaDisciplina(ctx context.Context, turmaDisciplinaID uuid.UUID) error {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx, `SELECT id FROM turma_disciplina WHERE id = $1 FOR UPDATE`, turmaDisciplinaID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTurmaNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("travar turma_disciplina: %w", err)
	}
	return nil
}

// GravarAjuste cria ou substitui o ajuste do aluno na disciplina (idempotente: ON CONFLICT) e devolve o
// id da linha.
func (r *Repos) GravarAjuste(ctx context.Context, a dominio.AjusteNotaFinal) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx, `
		INSERT INTO nota_final_ajuste (turma_disciplina_id, aluno_id, nota, nota_calculada, justificativa, ajustado_por, ajustado_em)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (turma_disciplina_id, aluno_id) DO UPDATE
		SET nota = EXCLUDED.nota, nota_calculada = EXCLUDED.nota_calculada, justificativa = EXCLUDED.justificativa,
		    ajustado_por = EXCLUDED.ajustado_por, ajustado_em = EXCLUDED.ajustado_em
		RETURNING id`,
		a.TurmaDisciplinaID, a.AlunoID, a.Nota, a.NotaCalculada, a.Justificativa, a.AjustadoPor, a.AjustadoEm).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("gravar ajuste da nota final: %w", err)
	}
	return id, nil
}

// RemoverAjuste retira o ajuste: a nota final volta a ser a calculada. A história fica na auditoria.
func (r *Repos) RemoverAjuste(ctx context.Context, turmaDisciplinaID, alunoID uuid.UUID) error {
	if _, err := r.ex.Exec(ctx, `DELETE FROM nota_final_ajuste WHERE turma_disciplina_id = $1 AND aluno_id = $2`,
		turmaDisciplinaID, alunoID); err != nil {
		return fmt.Errorf("retirar ajuste da nota final: %w", err)
	}
	return nil
}
