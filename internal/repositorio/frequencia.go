package repositorio

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// ChamadaDoAluno são as contagens da chamada de um aluno num período, para um dono das aulas
// (contrato do M8b, 5.1). TurmaDisciplinaID nulo são as aulas da turma (sem disciplina, turma com
// regente): valem para todas as disciplinas (ADR-0019, item 2). Conta somente aulas dadas, isto é, aulas
// em dia letivo com chamada lançada para o aluno (RN-07, D-69 A, D-71 A). Inclui alunos inativos.
type ChamadaDoAluno struct {
	AlunoID           uuid.UUID
	PeriodoID         uuid.UUID
	TurmaDisciplinaID *uuid.UUID
	Aulas             int
	Injustificadas    int // estado F
	Justificadas      int // estado FJ
}

// ChamadaDaTurma devolve as contagens ao vivo da chamada, agrupadas por aluno, período e dono da aula
// (aula.turma_disciplina_id). Uma consulta só, sem N+1.
func (r *Repos) ChamadaDaTurma(ctx context.Context, turmaID uuid.UUID) ([]ChamadaDoAluno, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT c.aluno_id, dl.periodo_id, a.turma_disciplina_id,
		       COUNT(*),
		       COUNT(*) FILTER (WHERE c.estado = 'F'),
		       COUNT(*) FILTER (WHERE c.estado = 'FJ')
		FROM chamada c
		JOIN aula a ON a.id = c.aula_id
		JOIN dia_letivo dl ON dl.id = a.dia_letivo_id
		WHERE dl.turma_id = $1 AND dl.letivo
		GROUP BY c.aluno_id, dl.periodo_id, a.turma_disciplina_id`,
		turmaID)
	if err != nil {
		return nil, fmt.Errorf("buscar a chamada da turma: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ChamadaDoAluno, error) {
		var c ChamadaDoAluno
		err := row.Scan(&c.AlunoID, &c.PeriodoID, &c.TurmaDisciplinaID, &c.Aulas, &c.Injustificadas, &c.Justificadas)
		return c, err
	})
}

// FrequenciaFechadaDaTurma é uma linha congelada de frequencia_fechada com o fechamento a que pertence.
type FrequenciaFechadaDaTurma struct {
	FechamentoID      uuid.UUID
	TurmaDisciplinaID uuid.UUID
	PeriodoID         uuid.UUID
	FechadoEm         time.Time
	dominio.FrequenciaFechada
}

// FrequenciasFechadasDaTurma devolve as linhas de frequencia_fechada dos fechamentos em vigor
// (situacao 'fechado') das disciplinas da turma. Os reabertos ficam de fora: o período volta a ser lido
// ao vivo (contrato do M8b, 6.2).
func (r *Repos) FrequenciasFechadasDaTurma(ctx context.Context, turmaID uuid.UUID) ([]FrequenciaFechadaDaTurma, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT f.id, f.turma_disciplina_id, f.periodo_id, f.fechado_em,
		       ff.aluno_id, ff.escopo, ff.aulas_dadas, ff.faltas_injustificadas, ff.faltas_justificadas
		FROM fechamento f
		JOIN turma_disciplina td ON td.id = f.turma_disciplina_id
		JOIN frequencia_fechada ff ON ff.fechamento_id = f.id
		WHERE td.turma_id = $1 AND f.situacao = 'fechado'`,
		turmaID)
	if err != nil {
		return nil, fmt.Errorf("buscar as frequências fechadas da turma: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (FrequenciaFechadaDaTurma, error) {
		var l FrequenciaFechadaDaTurma
		var escopo string
		err := row.Scan(&l.FechamentoID, &l.TurmaDisciplinaID, &l.PeriodoID, &l.FechadoEm,
			&l.AlunoID, &escopo, &l.Aulas, &l.FaltasInjustificadas, &l.FaltasJustificadas)
		l.Escopo = dominio.EscopoFrequencia(escopo)
		return l, err
	})
}

// ContagensParaFechamento são as contagens que o fechamento de um vínculo e um período congela: por
// aluno, as aulas da disciplina (escopo disciplina) e as da turma (escopo turma), só de dias letivos com
// chamada lançada. Escopo sem aula dada não gera linha. É a mesma agregação que a migração 000018 usa
// para preencher os fechamentos existentes. Inclui alunos inativos (contrato do M8b, 3.1).
func (r *Repos) ContagensParaFechamento(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.FrequenciaFechada, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT c.aluno_id,
		       CASE WHEN a.turma_disciplina_id IS NULL THEN 'turma' ELSE 'disciplina' END,
		       COUNT(*),
		       COUNT(*) FILTER (WHERE c.estado = 'F'),
		       COUNT(*) FILTER (WHERE c.estado = 'FJ')
		FROM turma_disciplina td
		JOIN dia_letivo dl ON dl.turma_id = td.turma_id AND dl.periodo_id = $2 AND dl.letivo
		JOIN aula a ON a.dia_letivo_id = dl.id
		           AND (a.turma_disciplina_id = td.id OR a.turma_disciplina_id IS NULL)
		JOIN chamada c ON c.aula_id = a.id
		WHERE td.id = $1
		GROUP BY c.aluno_id, (a.turma_disciplina_id IS NULL)
		ORDER BY c.aluno_id, (a.turma_disciplina_id IS NULL)`,
		turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("contar a chamada para o fechamento: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.FrequenciaFechada, error) {
		var f dominio.FrequenciaFechada
		var escopo string
		err := row.Scan(&f.AlunoID, &escopo, &f.Aulas, &f.FaltasInjustificadas, &f.FaltasJustificadas)
		f.Escopo = dominio.EscopoFrequencia(escopo)
		return f, err
	})
}

// gravarFrequenciasFechadas grava as contagens do fechamento num único INSERT (somente inserção).
func (r *Repos) gravarFrequenciasFechadas(ctx context.Context, fechamentoID uuid.UUID, frequencias []dominio.FrequenciaFechada) error {
	if len(frequencias) == 0 {
		return nil
	}
	alunos := make([]uuid.UUID, len(frequencias))
	escopos := make([]string, len(frequencias))
	aulas := make([]int32, len(frequencias))
	injustificadas := make([]int32, len(frequencias))
	justificadas := make([]int32, len(frequencias))
	for i, f := range frequencias {
		alunos[i], escopos[i] = f.AlunoID, string(f.Escopo)
		aulas[i], injustificadas[i], justificadas[i] = int32(f.Aulas), int32(f.FaltasInjustificadas), int32(f.FaltasJustificadas)
	}
	_, err := r.ex.Exec(ctx, `
		INSERT INTO frequencia_fechada (fechamento_id, aluno_id, escopo, aulas_dadas, faltas_injustificadas, faltas_justificadas)
		SELECT $1, t.aluno_id, t.escopo, t.aulas, t.injustificadas, t.justificadas
		FROM unnest($2::uuid[], $3::text[], $4::int[], $5::int[], $6::int[])
		     AS t(aluno_id, escopo, aulas, injustificadas, justificadas)`,
		fechamentoID, alunos, escopos, aulas, injustificadas, justificadas)
	if err != nil {
		return fmt.Errorf("gravar a frequência fechada: %w", err)
	}
	return nil
}
