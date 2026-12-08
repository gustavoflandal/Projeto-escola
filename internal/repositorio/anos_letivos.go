package repositorio

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
)

// ErrAnoLetivoDuplicado: o ano já foi cadastrado.
var ErrAnoLetivoDuplicado = dominio.NovoErro(dominio.TipoConflito, "ANO_LETIVO_DUPLICADO", "Este ano letivo já está cadastrado.")

// ErrPeriodoEmUso: o período tem objetivo, dia letivo ou fechamento e não pode ser removido.
var ErrPeriodoEmUso = dominio.NovoErro(dominio.TipoRegraViolada, "PERIODO_EM_USO", "O período tem objetivos, dias letivos ou fechamento e não pode ser removido.")

var errAnoLetivoNaoEncontrado = dominio.NovoErro(dominio.TipoNaoEncontrado, "ANO_LETIVO_NAO_ENCONTRADO", "Ano letivo não encontrado.")

// AnosLetivos lista os anos com seus períodos, do mais recente ao mais antigo.
func (r *Repos) AnosLetivos(ctx context.Context) ([]dominio.AnoLetivo, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT a.id, a.ano, b.id, b.numero, b.inicio, b.fim, b.dias_previstos, b.peso
		FROM ano_letivo a JOIN periodo b ON b.ano_letivo_id = a.id
		ORDER BY a.ano DESC, b.numero`)
	if err != nil {
		return nil, fmt.Errorf("listar anos letivos: %w", err)
	}
	defer rows.Close()
	var anos []dominio.AnoLetivo
	for rows.Next() {
		var a dominio.AnoLetivo
		var b dominio.Periodo
		var dias *int16
		if err := rows.Scan(&a.ID, &a.Ano, &b.ID, &b.Numero, &b.Inicio.Time, &b.Fim.Time, &dias, &b.Peso); err != nil {
			return nil, fmt.Errorf("ler ano letivo: %w", err)
		}
		if dias != nil {
			n := int(*dias)
			b.DiasPrevistos = &n
		}
		if len(anos) == 0 || anos[len(anos)-1].ID != a.ID {
			anos = append(anos, a)
		}
		anos[len(anos)-1].Periodos = append(anos[len(anos)-1].Periodos, b)
	}
	return anos, rows.Err()
}

// AnoLetivoPorID busca um ano letivo com seus períodos.
func (r *Repos) AnoLetivoPorID(ctx context.Context, id uuid.UUID) (dominio.AnoLetivo, error) {
	anos, err := r.AnosLetivos(ctx)
	if err != nil {
		return dominio.AnoLetivo{}, err
	}
	for _, a := range anos {
		if a.ID == id {
			return a, nil
		}
	}
	return dominio.AnoLetivo{}, errAnoLetivoNaoEncontrado
}

// CriarAnoLetivo insere o ano e os seus períodos (de 2 a 6; o serviço confere).
func (r *Repos) CriarAnoLetivo(ctx context.Context, a dominio.AnoLetivo) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx, `INSERT INTO ano_letivo (ano) VALUES ($1) RETURNING id`, a.Ano).Scan(&id)
	if ehUnicidade(err) {
		return uuid.Nil, ErrAnoLetivoDuplicado
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("criar ano letivo: %w", err)
	}
	for _, b := range a.Periodos {
		if err := r.InserirPeriodo(ctx, id, b); err != nil {
			return uuid.Nil, err
		}
	}
	return id, nil
}

// InserirPeriodo acrescenta um período ao ano. O peso zero (não informado) vale 1.
func (r *Repos) InserirPeriodo(ctx context.Context, anoLetivoID uuid.UUID, b dominio.Periodo) error {
	peso := b.Peso
	if peso.IsZero() {
		peso = decimal.NewFromInt(1)
	}
	if _, err := r.ex.Exec(ctx, `
		INSERT INTO periodo (ano_letivo_id, numero, inicio, fim, dias_previstos, peso) VALUES ($1, $2, $3, $4, $5, $6)`,
		anoLetivoID, b.Numero, b.Inicio.Time, b.Fim.Time, b.DiasPrevistos, peso); err != nil {
		return fmt.Errorf("criar período: %w", err)
	}
	return nil
}

// PeriodoEmUso diz se o período tem objetivo, dia letivo ou fechamento (contrato do M8, 10.3).
func (r *Repos) PeriodoEmUso(ctx context.Context, anoLetivoID uuid.UUID, numero int) (bool, error) {
	var emUso bool
	err := r.ex.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM objetivo_turma o WHERE o.periodo_id = p.id)
		    OR EXISTS (SELECT 1 FROM dia_letivo d WHERE d.periodo_id = p.id)
		    OR EXISTS (SELECT 1 FROM fechamento f WHERE f.periodo_id = p.id)
		FROM periodo p WHERE p.ano_letivo_id = $1 AND p.numero = $2`, anoLetivoID, numero).Scan(&emUso)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("conferir uso do período: %w", err)
	}
	return emUso, nil
}

// RemoverPeriodo apaga um período sem uso (o serviço confere PeriodoEmUso antes).
func (r *Repos) RemoverPeriodo(ctx context.Context, anoLetivoID uuid.UUID, numero int) error {
	if _, err := r.ex.Exec(ctx, `DELETE FROM periodo WHERE ano_letivo_id = $1 AND numero = $2`, anoLetivoID, numero); err != nil {
		// Outra transação pode ter usado o período depois da conferência: a FK o impede.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrPeriodoEmUso
		}
		return fmt.Errorf("remover período: %w", err)
	}
	return nil
}

// AtualizarPesosDosPeriodos grava o peso de cada período pelo número.
func (r *Repos) AtualizarPesosDosPeriodos(ctx context.Context, anoLetivoID uuid.UUID, pesos map[int]decimal.Decimal) error {
	for numero, peso := range pesos {
		if _, err := r.ex.Exec(ctx, `UPDATE periodo SET peso = $3 WHERE ano_letivo_id = $1 AND numero = $2`,
			anoLetivoID, numero, peso); err != nil {
			return fmt.Errorf("atualizar peso do período: %w", err)
		}
	}
	return nil
}

// AtualizarPeriodos grava as datas e os dias previstos dos períodos do ano.
func (r *Repos) AtualizarPeriodos(ctx context.Context, anoLetivoID uuid.UUID, bs []dominio.Periodo) error {
	for _, b := range bs {
		if _, err := r.ex.Exec(ctx, `
			UPDATE periodo SET inicio = $3, fim = $4, dias_previstos = $5
			WHERE ano_letivo_id = $1 AND numero = $2`,
			anoLetivoID, b.Numero, b.Inicio.Time, b.Fim.Time, b.DiasPrevistos); err != nil {
			return fmt.Errorf("atualizar bimestre: %w", err)
		}
	}
	return nil
}

// RederivarPeriodos recalcula o período dos dias letivos do ano a partir das
// datas (RF-CAL-03), exceto os corrigidos à mão.
func (r *Repos) RederivarPeriodos(ctx context.Context, anoLetivoID uuid.UUID) error {
	_, err := r.ex.Exec(ctx, `
		UPDATE dia_letivo d SET periodo_id = b.id
		FROM periodo b
		WHERE b.ano_letivo_id = $1 AND d.data BETWEEN b.inicio AND b.fim
		  AND NOT d.periodo_corrigido AND d.periodo_id <> b.id
		  AND d.periodo_id IN (SELECT id FROM periodo WHERE ano_letivo_id = $1)`, anoLetivoID)
	if err != nil {
		return fmt.Errorf("rederivar bimestres: %w", err)
	}
	return nil
}

// DiasForaDosPeriodos conta dias letivos do ano, não corrigidos à mão, cuja data
// não cai em nenhum período.
func (r *Repos) DiasForaDosPeriodos(ctx context.Context, anoLetivoID uuid.UUID) (int, error) {
	var n int
	err := r.ex.QueryRow(ctx, `
		SELECT count(*) FROM dia_letivo d JOIN periodo b ON b.id = d.periodo_id
		WHERE b.ano_letivo_id = $1 AND NOT d.periodo_corrigido
		  AND NOT EXISTS (SELECT 1 FROM periodo x WHERE x.ano_letivo_id = $1 AND d.data BETWEEN x.inicio AND x.fim)`,
		anoLetivoID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("conferir dias letivos: %w", err)
	}
	return n, nil
}

// TravarAnoDaTurma trava o ano letivo da turma em modo compartilhado: impede que
// as datas dos períodos mudem enquanto dias letivos são incluídos ou corrigidos.
func (r *Repos) TravarAnoDaTurma(ctx context.Context, turmaID uuid.UUID) error {
	var x uuid.UUID
	err := r.ex.QueryRow(ctx, `
		SELECT a.id FROM ano_letivo a JOIN turma t ON t.ano_letivo_id = a.id WHERE t.id = $1 FOR SHARE OF a`, turmaID).Scan(&x)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTurmaNaoEncontrada
	}
	return err
}

// TravarAnoLetivo trava a linha do ano letivo durante a transação.
func (r *Repos) TravarAnoLetivo(ctx context.Context, id uuid.UUID) error {
	var x uuid.UUID
	err := r.ex.QueryRow(ctx, `SELECT id FROM ano_letivo WHERE id = $1 FOR UPDATE`, id).Scan(&x)
	if errors.Is(err, pgx.ErrNoRows) {
		return errAnoLetivoNaoEncontrado
	}
	return err
}
