package repositorio

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

const colunasDia = `d.id, d.turma_id, d.data, d.periodo_id, b.numero, d.letivo, d.motivo_nao_letivo, d.periodo_corrigido`

func lerDia(row pgx.CollectableRow) (dominio.DiaLetivo, error) {
	var d dominio.DiaLetivo
	err := row.Scan(&d.ID, &d.TurmaID, &d.Data.Time, &d.PeriodoID, &d.PeriodoNumero, &d.Letivo, &d.MotivoNaoLetivo, &d.PeriodoCorrigido)
	return d, err
}

// DiasLetivos lista os dias da turma em ordem de data, com filtro opcional por período.
func (r *Repos) DiasLetivos(ctx context.Context, turmaID uuid.UUID, periodo int) ([]dominio.DiaLetivo, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasDia+`
		FROM dia_letivo d JOIN periodo b ON b.id = d.periodo_id
		WHERE d.turma_id = $1 AND ($2 = 0 OR b.numero = $2) ORDER BY d.data`, turmaID, periodo)
	if err != nil {
		return nil, fmt.Errorf("listar dias letivos: %w", err)
	}
	return pgx.CollectRows(rows, lerDia)
}

// TotaisDiasLetivos conta os dias letivos por período do ano da turma.
func (r *Repos) TotaisDiasLetivos(ctx context.Context, turmaID uuid.UUID) ([]dominio.TotalPeriodo, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT b.numero, count(d.id) FILTER (WHERE d.letivo), b.dias_previstos
		FROM turma t JOIN periodo b ON b.ano_letivo_id = t.ano_letivo_id
		LEFT JOIN dia_letivo d ON d.periodo_id = b.id AND d.turma_id = t.id
		WHERE t.id = $1 GROUP BY b.numero, b.dias_previstos ORDER BY b.numero`, turmaID)
	if err != nil {
		return nil, fmt.Errorf("totais de dias letivos: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.TotalPeriodo, error) {
		var t dominio.TotalPeriodo
		var prev *int16
		err := row.Scan(&t.PeriodoNumero, &t.Letivos, &prev)
		if prev != nil {
			n := int(*prev)
			t.Previstos = &n
		}
		return t, err
	})
}

// PeriodosDaTurma devolve os períodos do ano letivo da turma.
func (r *Repos) PeriodosDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.Periodo, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT b.id, b.numero, b.inicio, b.fim, b.dias_previstos
		FROM turma t JOIN periodo b ON b.ano_letivo_id = t.ano_letivo_id
		WHERE t.id = $1 ORDER BY b.numero`, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar bimestres: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.Periodo, error) {
		var b dominio.Periodo
		var prev *int16
		err := row.Scan(&b.ID, &b.Numero, &b.Inicio.Time, &b.Fim.Time, &prev)
		if prev != nil {
			n := int(*prev)
			b.DiasPrevistos = &n
		}
		return b, err
	})
}

// CriarDiaLetivo insere o dia se ainda não existir; devolve falso se já existia.
func (r *Repos) CriarDiaLetivo(ctx context.Context, turmaID uuid.UUID, data dominio.Data, periodoID uuid.UUID) (bool, error) {
	tag, err := r.ex.Exec(ctx, `
		INSERT INTO dia_letivo (turma_id, data, periodo_id) VALUES ($1, $2, $3)
		ON CONFLICT (turma_id, data) DO NOTHING`, turmaID, data.Time, periodoID)
	if err != nil {
		return false, fmt.Errorf("criar dia letivo: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// DiaLetivoPorID busca o dia, travando a linha.
func (r *Repos) DiaLetivoPorID(ctx context.Context, id uuid.UUID) (dominio.DiaLetivo, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasDia+`
		FROM dia_letivo d JOIN periodo b ON b.id = d.periodo_id WHERE d.id = $1 FOR UPDATE OF d`, id)
	if err != nil {
		return dominio.DiaLetivo{}, fmt.Errorf("ler dia letivo: %w", err)
	}
	d, err := pgx.CollectExactlyOneRow(rows, lerDia)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrTurmaNaoEncontrada
	}
	return d, err
}

// AtualizarDiaLetivo grava período, situação e motivo.
func (r *Repos) AtualizarDiaLetivo(ctx context.Context, d dominio.DiaLetivo) error {
	_, err := r.ex.Exec(ctx, `UPDATE dia_letivo SET periodo_id = $2, letivo = $3, motivo_nao_letivo = $4, periodo_corrigido = $5 WHERE id = $1`,
		d.ID, d.PeriodoID, d.Letivo, d.MotivoNaoLetivo, d.PeriodoCorrigido)
	if err != nil {
		return fmt.Errorf("atualizar dia letivo: %w", err)
	}
	return nil
}

// RemoverDiaLetivo apaga a data do calendário (sem histórico até o M2).
func (r *Repos) RemoverDiaLetivo(ctx context.Context, id uuid.UUID) error {
	if _, err := r.ex.Exec(ctx, `DELETE FROM dia_letivo WHERE id = $1`, id); err != nil {
		return fmt.Errorf("remover dia letivo: %w", err)
	}
	return nil
}
