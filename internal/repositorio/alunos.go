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

// ErrAlunoNumeroDuplicado: já existe aluno ativo com o número na turma (CT-30).
var ErrAlunoNumeroDuplicado = dominio.NovoErro(dominio.TipoConflito, "ALUNO_NUMERO_DUPLICADO",
	"Já existe aluno ativo com este número nesta turma.").ComCampo("numero", "Número já utilizado.")

const colunasAluno = `id, turma_id, numero, nome, data_nascimento, ativo, data_saida, observacoes`

func lerAluno(row pgx.CollectableRow) (dominio.Aluno, error) {
	var a dominio.Aluno
	var saida *time.Time
	err := row.Scan(&a.ID, &a.TurmaID, &a.Numero, &a.Nome, &a.DataNascimento.Time, &a.Ativo, &saida, &a.Observacoes)
	if saida != nil {
		a.DataSaida = &dominio.Data{Time: *saida}
	}
	return a, err
}

// Alunos lista os alunos da turma por número, com os inativos ao final.
func (r *Repos) Alunos(ctx context.Context, turmaID uuid.UUID, incluirInativos bool) ([]dominio.Aluno, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasAluno+` FROM aluno
		WHERE turma_id = $1 AND (ativo OR $2) ORDER BY ativo DESC, numero, nome`, turmaID, incluirInativos)
	if err != nil {
		return nil, fmt.Errorf("listar alunos: %w", err)
	}
	return pgx.CollectRows(rows, lerAluno)
}

// AlunoPorID busca o aluno, travando a linha para alteração.
func (r *Repos) AlunoPorID(ctx context.Context, id uuid.UUID) (dominio.Aluno, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasAluno+` FROM aluno WHERE id = $1 FOR UPDATE`, id)
	if err != nil {
		return dominio.Aluno{}, fmt.Errorf("ler aluno: %w", err)
	}
	a, err := pgx.CollectExactlyOneRow(rows, lerAluno)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ErrTurmaNaoEncontrada
	}
	return a, err
}

// TravarAlunosDaTurma trava a numeração da turma (inclusão e renumeração concorrentes).
func (r *Repos) TravarAlunosDaTurma(ctx context.Context, turmaID uuid.UUID) error {
	var x uuid.UUID
	err := r.ex.QueryRow(ctx, `SELECT id FROM turma WHERE id = $1 FOR UPDATE`, turmaID).Scan(&x)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTurmaNaoEncontrada
	}
	return err
}

// ProximoNumero devolve o maior número entre os ativos + 1.
func (r *Repos) ProximoNumero(ctx context.Context, turmaID uuid.UUID) (int, error) {
	var n int
	err := r.ex.QueryRow(ctx, `SELECT coalesce(max(numero), 0) + 1 FROM aluno WHERE turma_id = $1 AND ativo`, turmaID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("próximo número: %w", err)
	}
	return n, nil
}

// SalvarAluno insere (ID nulo) ou atualiza um aluno e devolve o ID.
func (r *Repos) SalvarAluno(ctx context.Context, a dominio.Aluno) (uuid.UUID, error) {
	var saida *time.Time
	if a.DataSaida != nil {
		saida = &a.DataSaida.Time
	}
	var err error
	if a.ID == uuid.Nil {
		err = r.ex.QueryRow(ctx, `
			INSERT INTO aluno (turma_id, numero, nome, data_nascimento, observacoes) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			a.TurmaID, a.Numero, a.Nome, a.DataNascimento.Time, a.Observacoes).Scan(&a.ID)
	} else {
		_, err = r.ex.Exec(ctx, `
			UPDATE aluno SET numero = $2, nome = $3, data_nascimento = $4, observacoes = $5, ativo = $6, data_saida = $7
			WHERE id = $1`, a.ID, a.Numero, a.Nome, a.DataNascimento.Time, a.Observacoes, a.Ativo, saida)
	}
	if ehUnicidade(err) {
		return uuid.Nil, ErrAlunoNumeroDuplicado
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("salvar aluno: %w", err)
	}
	return a.ID, nil
}

// AfastarNumeros soma um deslocamento aos números dos ativos, liberando a faixa
// 1..N durante a renumeração (o índice único não é adiável).
func (r *Repos) AfastarNumeros(ctx context.Context, turmaID uuid.UUID, deslocamento int) error {
	_, err := r.ex.Exec(ctx, `UPDATE aluno SET numero = numero + $2 WHERE turma_id = $1 AND ativo`, turmaID, deslocamento)
	if err != nil {
		return fmt.Errorf("afastar números: %w", err)
	}
	return nil
}

// DefinirNumero grava o número de um aluno.
func (r *Repos) DefinirNumero(ctx context.Context, alunoID uuid.UUID, numero int) error {
	_, err := r.ex.Exec(ctx, `UPDATE aluno SET numero = $2 WHERE id = $1`, alunoID, numero)
	if ehUnicidade(err) {
		return ErrAlunoNumeroDuplicado
	}
	if err != nil {
		return fmt.Errorf("definir número: %w", err)
	}
	return nil
}
