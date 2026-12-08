package repositorio

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

// CelulaAberta é uma linha da agregação de células abertas (período sem fechamento).
type CelulaAberta struct {
	AlunoID           uuid.UUID
	TurmaDisciplinaID uuid.UUID
	PeriodoID         uuid.UUID
	Cadastrados       int
	Avaliados         int
	Atingidos         int
}

// NotaFechadaQuadro é a nota congelada de um período fechado.
type NotaFechadaQuadro struct {
	AlunoID           uuid.UUID
	TurmaDisciplinaID uuid.UUID
	PeriodoID         uuid.UUID
	Nota              *decimal.Decimal // nota arredondada
	Atingidos         int              // contagens congeladas no fechamento
	Avaliados         int
	Cadastrados       int
	// CriterioDenominador é o critério gravado no fechamento (ADR-0009, item 5): com
	// as contagens, refaz a fração exata do período para a média anual (D-63).
	CriterioDenominador string
	// Composição congelada (M9a): a modalidade do período no fechamento, os pesos da mista (nil fora
	// dela), a fração exata de P_notas (numerador e denominador inteiros, em texto; nil sem instrumento
	// avaliado) e a quantidade de instrumentos avaliados. Vêm só de nota_fechada (contrato do M9, 3.8).
	Modalidade            string
	PesoObjetivos         *decimal.Decimal
	PesoNotas             *decimal.Decimal
	NotasNumerador        *string
	NotasDenominador      *string
	InstrumentosAvaliados int
	// RecuperacaoNumerador e RecuperacaoDenominador são a fração de P_rec congelada (M9b); nil sem ela.
	RecuperacaoNumerador   *string
	RecuperacaoDenominador *string
}

// CelulasAbertas retorna todas as células de períodos sem fechamento ativo para a turma.
// Uma única query agregada (sem N+1).
func (r *Repos) CelulasAbertas(ctx context.Context, turmaID uuid.UUID) ([]CelulaAberta, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT
		    a.aluno_id,
		    ot.turma_disciplina_id,
		    ot.periodo_id,
		    COUNT(*) FILTER (WHERE ot.ativo)                              AS cadastrados,
		    COUNT(*) FILTER (WHERE ot.ativo AND a.estado IN ('A','NA'))   AS avaliados,
		    COUNT(*) FILTER (WHERE ot.ativo AND a.estado = 'A')           AS atingidos
		FROM avaliacao a
		JOIN objetivo_turma ot ON a.objetivo_turma_id = ot.id
		JOIN turma_disciplina td ON ot.turma_disciplina_id = td.id
		WHERE td.turma_id = $1
		  AND NOT EXISTS (
		      SELECT 1 FROM fechamento f
		      WHERE f.turma_disciplina_id = ot.turma_disciplina_id
		        AND f.periodo_id = ot.periodo_id
		        AND f.situacao = 'fechado'
		  )
		GROUP BY a.aluno_id, ot.turma_disciplina_id, ot.periodo_id`,
		turmaID)
	if err != nil {
		return nil, fmt.Errorf("buscar células abertas: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (CelulaAberta, error) {
		var c CelulaAberta
		err := row.Scan(&c.AlunoID, &c.TurmaDisciplinaID, &c.PeriodoID, &c.Cadastrados, &c.Avaliados, &c.Atingidos)
		return c, err
	})
}

// NotasFechadasDaTurma retorna todas as notas congeladas (períodos fechados) de uma turma.
func (r *Repos) NotasFechadasDaTurma(ctx context.Context, turmaID uuid.UUID) ([]NotaFechadaQuadro, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT nf.aluno_id, f.turma_disciplina_id, f.periodo_id, nf.nota,
		       nf.atingidos, nf.avaliados, nf.cadastrados, nf.criterio_denominador,
		       nf.modalidade::text, nf.peso_objetivos, nf.peso_notas, nf.notas_numerador::text,
		       nf.notas_denominador::text, nf.instrumentos_avaliados,
		       nf.recuperacao_numerador::text, nf.recuperacao_denominador::text
		FROM nota_fechada nf
		JOIN fechamento f ON f.id = nf.fechamento_id
		JOIN turma_disciplina td ON td.id = f.turma_disciplina_id
		WHERE td.turma_id = $1
		  AND f.situacao = 'fechado'`,
		turmaID)
	if err != nil {
		return nil, fmt.Errorf("buscar notas fechadas: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (NotaFechadaQuadro, error) {
		var n NotaFechadaQuadro
		err := row.Scan(&n.AlunoID, &n.TurmaDisciplinaID, &n.PeriodoID, &n.Nota, &n.Atingidos, &n.Avaliados, &n.Cadastrados,
			&n.CriterioDenominador, &n.Modalidade, &n.PesoObjetivos, &n.PesoNotas, &n.NotasNumerador, &n.NotasDenominador,
			&n.InstrumentosAvaliados, &n.RecuperacaoNumerador, &n.RecuperacaoDenominador)
		return n, err
	})
}

// TurmaDisciplinasDaTurma retorna os vínculos turma_disciplina ativos com nome da disciplina.
func (r *Repos) TurmaDisciplinasDaTurma(ctx context.Context, turmaID uuid.UUID) ([]TurmaDisciplinaInfo, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT td.id, d.id, d.nome
		FROM turma_disciplina td
		JOIN disciplina d ON d.id = td.disciplina_id
		WHERE td.turma_id = $1 AND td.ativo
		ORDER BY d.ordem, d.nome`,
		turmaID)
	if err != nil {
		return nil, fmt.Errorf("buscar turma_disciplinas: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (TurmaDisciplinaInfo, error) {
		var t TurmaDisciplinaInfo
		err := row.Scan(&t.ID, &t.DisciplinaID, &t.DisciplinaNome)
		return t, err
	})
}

// TurmaDisciplinaInfo reúne o ID do vínculo e a disciplina associada.
type TurmaDisciplinaInfo struct {
	ID             uuid.UUID
	DisciplinaID   uuid.UUID
	DisciplinaNome string
}

// PeriodosResumo retorna os períodos do ano letivo da turma, em ordem, com ID, número e o peso
// do período na média final (M8).
func (r *Repos) PeriodosResumo(ctx context.Context, turmaID uuid.UUID) ([]PeriodoInfo, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT b.id, b.numero, b.peso
		FROM periodo b
		JOIN ano_letivo a ON a.id = b.ano_letivo_id
		JOIN turma t ON t.ano_letivo_id = a.id
		WHERE t.id = $1
		ORDER BY b.numero`,
		turmaID)
	if err != nil {
		return nil, fmt.Errorf("buscar períodos da turma: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (PeriodoInfo, error) {
		var b PeriodoInfo
		err := row.Scan(&b.ID, &b.Numero, &b.Peso)
		return b, err
	})
}

// PeriodoInfo é o resumo de período usado pelo quadro.
type PeriodoInfo struct {
	ID     uuid.UUID
	Numero int
	Peso   decimal.Decimal
}

// TurmaAnoLetivo retorna o ano letivo da turma.
func (r *Repos) TurmaAnoLetivo(ctx context.Context, turmaID uuid.UUID) (int, error) {
	var ano int
	err := r.ex.QueryRow(ctx,
		`SELECT a.ano FROM ano_letivo a JOIN turma t ON t.ano_letivo_id = a.id WHERE t.id = $1`,
		turmaID).Scan(&ano)
	if err != nil {
		return 0, fmt.Errorf("buscar ano letivo da turma: %w", err)
	}
	return ano, nil
}

// TurmaNome retorna o nome da turma.
func (r *Repos) TurmaNome(ctx context.Context, turmaID uuid.UUID) (string, error) {
	var nome string
	err := r.ex.QueryRow(ctx, `SELECT nome FROM turma WHERE id = $1`, turmaID).Scan(&nome)
	if err != nil {
		return "", fmt.Errorf("buscar nome da turma: %w", err)
	}
	return nome, nil
}

// FechamentoInfo2 é um fechamento ativo (situacao = 'fechado') de uma turma, com o instantâneo do
// perfil efetivo do momento do fechamento (M8, 3.5).
type FechamentoInfo2 struct {
	TurmaDisciplinaID uuid.UUID
	PeriodoID         uuid.UUID
	FechadoEm         time.Time
	PerfilVersao      *int            // nil só antes da migração 000017
	PerfilEfetivo     json.RawMessage // formato 1; nil só antes da migração 000017
}

// FechamentosDaTurma retorna todos os fechamentos ativos (situacao='fechado') de uma turma.
func (r *Repos) FechamentosDaTurma(ctx context.Context, turmaID uuid.UUID) ([]FechamentoInfo2, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT f.turma_disciplina_id, f.periodo_id, f.fechado_em, f.perfil_versao, f.perfil_efetivo
		FROM fechamento f
		JOIN turma_disciplina td ON td.id = f.turma_disciplina_id
		WHERE td.turma_id = $1 AND f.situacao = 'fechado'`,
		turmaID)
	if err != nil {
		return nil, fmt.Errorf("buscar fechamentos da turma: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (FechamentoInfo2, error) {
		var f FechamentoInfo2
		var bruto []byte
		err := row.Scan(&f.TurmaDisciplinaID, &f.PeriodoID, &f.FechadoEm, &f.PerfilVersao, &bruto)
		f.PerfilEfetivo = json.RawMessage(bruto)
		return f, err
	})
}
