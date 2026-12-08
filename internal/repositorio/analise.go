package repositorio

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

// AlertaRegistroAtraso é o dado bruto para alertas de registro em atraso.
type AlertaRegistroAtraso struct {
	DiasAtraso int
}

// DiasLetivosSemChamadaDaTurma retorna o número de dias letivos sem chamada lançada.
func (r *Repos) DiasLetivosSemChamadaDaTurma(ctx context.Context, turmaID uuid.UUID) (int, error) {
	var count int
	err := r.ex.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM dia_letivo dl
		WHERE dl.turma_id = $1
		  AND dl.letivo
		  AND NOT EXISTS (
		      SELECT 1 FROM aula a
		      JOIN chamada c ON c.aula_id = a.id
		      WHERE a.dia_letivo_id = dl.id
		  )
		  AND dl.data < now()`,
		turmaID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("buscar dias sem chamada: %w", err)
	}
	return count, nil
}

// CelulaG3 é uma célula da matriz objetivo × aluno para G3.
type CelulaG3 struct {
	ObjetivoTurmaID    uuid.UUID
	ObjetivoDescricao  string
	ObjetivoReferencia string
	ObjetivoOrdem      int
	AlunoID            uuid.UUID
	AlunoNome          string
	AlunoNumero        int
	Estado             string           // "A", "NA", "NAV"
	TaxaExito          *decimal.Decimal // proporção de alunos A / alunos avaliados neste objetivo
}

// MatrizObjetivoAluno retorna a grade G3 para a turma/disciplina/período.
func (r *Repos) MatrizObjetivoAluno(ctx context.Context, turmaID, disciplinaID, periodoID uuid.UUID) ([]CelulaG3, error) {
	rows, err := r.ex.Query(ctx, `
		WITH taxas AS (
		    SELECT
		        ot.id AS objetivo_id,
		        CASE WHEN COUNT(*) FILTER (WHERE a2.estado IN ('A','NA') AND al2.ativo) = 0 THEN NULL
		             ELSE COUNT(*) FILTER (WHERE a2.estado = 'A' AND al2.ativo)::numeric /
		                  COUNT(*) FILTER (WHERE a2.estado IN ('A','NA') AND al2.ativo)
		        END AS taxa
		    FROM objetivo_turma ot
		    LEFT JOIN avaliacao a2 ON a2.objetivo_turma_id = ot.id
		    LEFT JOIN aluno al2 ON al2.id = a2.aluno_id
		    WHERE ot.turma_disciplina_id = (
		        SELECT id FROM turma_disciplina WHERE turma_id = $1 AND disciplina_id = $2 AND ativo
		    ) AND ot.periodo_id = $3 AND ot.ativo
		    GROUP BY ot.id
		)
		SELECT
		    ot.id,
		    ot.descricao,
		    COALESCE(ot.referencia, ''),
		    ot.ordem,
		    al.id,
		    al.nome,
		    al.numero,
		    COALESCE(a.estado, 'NAV'),
		    t.taxa
		FROM objetivo_turma ot
		JOIN turma_disciplina td ON td.id = ot.turma_disciplina_id
		JOIN aluno al ON al.turma_id = td.turma_id AND al.ativo
		LEFT JOIN avaliacao a ON a.objetivo_turma_id = ot.id AND a.aluno_id = al.id
		LEFT JOIN taxas t ON t.objetivo_id = ot.id
		WHERE td.turma_id = $1 AND td.disciplina_id = $2 AND ot.periodo_id = $3 AND ot.ativo AND td.ativo
		ORDER BY ot.ordem, al.numero, al.nome`,
		turmaID, disciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("buscar matriz objetivo×aluno: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (CelulaG3, error) {
		var c CelulaG3
		var taxa *decimal.Decimal
		err := row.Scan(&c.ObjetivoTurmaID, &c.ObjetivoDescricao, &c.ObjetivoReferencia, &c.ObjetivoOrdem,
			&c.AlunoID, &c.AlunoNome, &c.AlunoNumero, &c.Estado, &taxa)
		if taxa != nil {
			t := Arredondar3(*taxa)
			c.TaxaExito = &t
		}
		return c, err
	})
}

// Arredondar3 arredonda um decimal para 3 casas decimais.
func Arredondar3(x decimal.Decimal) decimal.Decimal {
	return x.Round(3)
}

// CoberturaDisciplina é a cobertura de objetivos avaliados por disciplina.
type CoberturaDisciplina struct {
	DisciplinaID   uuid.UUID
	DisciplinaNome string
	PeriodoNumero  int
	Avaliados      int
	Cadastrados    int
}

// CoberturasPorDisciplina retorna a cobertura de cada disciplina no período.
func (r *Repos) CoberturasPorDisciplina(ctx context.Context, turmaID, periodoID uuid.UUID) ([]CoberturaDisciplina, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT
		    d.id,
		    d.nome,
		    b.numero,
		    COUNT(DISTINCT CASE
		        WHEN a.estado IN ('A','NA') AND al.ativo
		        THEN ot.id::text || al.id::text
		    END) AS avaliados,
		    COUNT(DISTINCT CASE WHEN al.ativo THEN ot.id::text || al.id::text END) AS cadastrados
		FROM turma_disciplina td
		JOIN disciplina d ON d.id = td.disciplina_id
		JOIN objetivo_turma ot ON ot.turma_disciplina_id = td.id AND ot.periodo_id = $2 AND ot.ativo
		JOIN aluno al ON al.turma_id = td.turma_id
		JOIN periodo b ON b.id = $2
		LEFT JOIN avaliacao a ON a.objetivo_turma_id = ot.id AND a.aluno_id = al.id
		WHERE td.turma_id = $1 AND td.ativo
		GROUP BY d.id, d.nome, b.numero
		ORDER BY d.ordem, d.nome`,
		turmaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("buscar coberturas por disciplina: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (CoberturaDisciplina, error) {
		var c CoberturaDisciplina
		err := row.Scan(&c.DisciplinaID, &c.DisciplinaNome, &c.PeriodoNumero, &c.Avaliados, &c.Cadastrados)
		return c, err
	})
}

// DisciplinasDaTurma retorna as disciplinas da turma.
func (r *Repos) DisciplinasDaTurma(ctx context.Context, turmaID uuid.UUID) ([]DisciplinaInfo, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT d.id, d.nome, d.area_conhecimento, d.ordem
		FROM turma_disciplina td
		JOIN disciplina d ON d.id = td.disciplina_id
		WHERE td.turma_id = $1 AND td.ativo
		ORDER BY d.ordem, d.nome`,
		turmaID)
	if err != nil {
		return nil, fmt.Errorf("buscar disciplinas da turma: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (DisciplinaInfo, error) {
		var d DisciplinaInfo
		err := row.Scan(&d.ID, &d.Nome, &d.Area, &d.Ordem)
		return d, err
	})
}

// DisciplinaInfo é o resumo de uma disciplina.
type DisciplinaInfo struct {
	ID    uuid.UUID
	Nome  string
	Area  string
	Ordem int
}

// PeriodoNumero retorna o número de um período pelo ID.
func (r *Repos) PeriodoNumero(ctx context.Context, periodoID uuid.UUID) (int, error) {
	var num int
	err := r.ex.QueryRow(ctx, `SELECT numero FROM periodo WHERE id = $1`, periodoID).Scan(&num)
	if err != nil {
		return 0, fmt.Errorf("buscar número do bimestre: %w", err)
	}
	return num, nil
}

// ObjetivosG3Unicos retorna os objetivos únicos de uma disciplina+período (para o cabeçalho do G3).
type ObjetivoG3Info struct {
	ID         uuid.UUID
	Descricao  string
	Referencia string
	Ordem      int
}

// AlunosG3Unicos retorna os alunos ativos de uma turma (para o cabeçalho do G3).
type AlunoG3Info struct {
	ID     uuid.UUID
	Numero int
	Nome   string
}
