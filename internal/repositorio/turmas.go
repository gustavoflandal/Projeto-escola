package repositorio

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// ErrTurmaNaoEncontrada é a resposta para turma inexistente ou fora do alcance (404, ADR-0004).
var ErrTurmaNaoEncontrada = dominio.NovoErro(dominio.TipoNaoEncontrado, "TURMA_NAO_ENCONTRADA", "Turma não encontrada.")

// ErrTurmaDuplicada: já existe turma com o mesmo nome no ano letivo.
var ErrTurmaDuplicada = dominio.NovoErro(dominio.TipoConflito, "TURMA_DUPLICADA", "Já existe uma turma com este nome neste ano letivo.")

// Vinculo diz como o usuário se relaciona com a turma: regente e/ou professor de disciplinas.
// O segundo retorno informa se a turma existe.
func (r *Repos) Vinculo(ctx context.Context, usuarioID, turmaID uuid.UUID) (dominio.Vinculo, bool, error) {
	var v dominio.Vinculo
	var regenteID *uuid.UUID
	err := r.ex.QueryRow(ctx, `SELECT regente_id, ativa, organizacao FROM turma WHERE id = $1`, turmaID).
		Scan(&regenteID, &v.TurmaAtiva, &v.Organizacao)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, false, nil
	}
	if err != nil {
		return v, false, fmt.Errorf("ler vínculo: %w", err)
	}
	v.Regente = regenteID != nil && *regenteID == usuarioID
	rows, err := r.ex.Query(ctx, `
		SELECT disciplina_id FROM turma_disciplina WHERE turma_id = $1 AND professor_id = $2 AND ativo`, turmaID, usuarioID)
	if err != nil {
		return v, true, fmt.Errorf("ler vínculos: %w", err)
	}
	v.Disciplinas, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return v, true, fmt.Errorf("ler vínculos: %w", err)
	}
	v.Existe = v.Regente || len(v.Disciplinas) > 0
	return v, true, nil
}

// TurmaDoAluno resolve a turma de origem de um aluno.
func (r *Repos) TurmaDoAluno(ctx context.Context, alunoID uuid.UUID) (uuid.UUID, error) {
	return r.turmaDe(ctx, `SELECT turma_id FROM aluno WHERE id = $1`, alunoID)
}

// TurmaDoDiaLetivo resolve a turma de origem de um dia letivo.
func (r *Repos) TurmaDoDiaLetivo(ctx context.Context, diaID uuid.UUID) (uuid.UUID, error) {
	return r.turmaDe(ctx, `SELECT turma_id FROM dia_letivo WHERE id = $1`, diaID)
}

func (r *Repos) turmaDe(ctx context.Context, sql string, id uuid.UUID) (uuid.UUID, error) {
	var turmaID uuid.UUID
	err := r.ex.QueryRow(ctx, sql, id).Scan(&turmaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrTurmaNaoEncontrada // o recurso não existe: mesmo 404 da turma
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolver turma: %w", err)
	}
	return turmaID, nil
}

// colunasTurma lê a turma com o ano letivo e o regente (que pode não existir, ADR-0014).
const colunasTurma = `t.id, t.nome, t.turno, t.organizacao, t.ativa, a.id, a.ano, u.id, u.nome, coalesce(t.regente_id = $1, false), t.nivel_ensino, t.ano_serie`

func lerTurma(row pgx.CollectableRow) (dominio.Turma, error) {
	var t dominio.Turma
	var regID *uuid.UUID
	var regNome, nivel *string
	var anoSerie *int16
	err := row.Scan(&t.ID, &t.Nome, &t.Turno, &t.Organizacao, &t.Ativa, &t.AnoLetivo.ID, &t.AnoLetivo.Ano, &regID, &regNome, &t.SouRegente, &nivel, &anoSerie)
	if regID != nil {
		t.Regente = &dominio.Referencia{ID: *regID, Nome: *regNome}
	}
	t.Serie = serieOuNula(nivel, anoSerie)
	t.Disciplinas = []dominio.VinculoTurma{}
	return t, err
}

// Turmas lista as turmas visíveis ao usuário: todas (todas = true) ou as em que
// é regente ou professor com vínculo ativo. Filtro opcional por ano letivo.
// Com pag.TamanhoPagina > 0, devolve só a página pedida e o total (ADR-0013).
// O alcance é aplicado no SQL, nunca em memória (ADR-0004).
func (r *Repos) Turmas(ctx context.Context, usuarioID uuid.UUID, todas bool, anoLetivoID *uuid.UUID, pag dominio.Paginacao) ([]dominio.Turma, int, error) {
	limite, deslocamento := any(nil), 0
	if pag.TamanhoPagina > 0 {
		limite, deslocamento = pag.TamanhoPagina, pag.Deslocamento()
	}
	rows, err := r.ex.Query(ctx, `
		SELECT `+colunasTurma+`, count(*) OVER ()
		FROM turma t JOIN ano_letivo a ON a.id = t.ano_letivo_id LEFT JOIN usuario u ON u.id = t.regente_id
		WHERE ($3::uuid IS NULL OR t.ano_letivo_id = $3)
		  AND ($2 OR t.regente_id = $1 OR EXISTS (
		        SELECT 1 FROM turma_disciplina td WHERE td.turma_id = t.id AND td.professor_id = $1 AND td.ativo))
		ORDER BY a.ano DESC, lower(t.nome), t.id
		LIMIT $4 OFFSET $5`, usuarioID, todas, anoLetivoID, limite, deslocamento)
	if err != nil {
		return nil, 0, fmt.Errorf("listar turmas: %w", err)
	}
	total := 0
	turmas, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.Turma, error) {
		var t dominio.Turma
		var regID *uuid.UUID
		var regNome, nivel *string
		var anoSerie *int16
		err := row.Scan(&t.ID, &t.Nome, &t.Turno, &t.Organizacao, &t.Ativa, &t.AnoLetivo.ID, &t.AnoLetivo.Ano, &regID, &regNome, &t.SouRegente, &nivel, &anoSerie, &total)
		if regID != nil {
			t.Regente = &dominio.Referencia{ID: *regID, Nome: *regNome}
		}
		t.Serie = serieOuNula(nivel, anoSerie)
		t.Disciplinas = []dominio.VinculoTurma{}
		return t, err
	})
	if err != nil || len(turmas) == 0 {
		return turmas, total, err
	}
	return turmas, total, r.preencherVinculos(ctx, usuarioID, turmas)
}

// preencherVinculos carrega, numa consulta só, os vínculos ativos das turmas.
func (r *Repos) preencherVinculos(ctx context.Context, usuarioID uuid.UUID, turmas []dominio.Turma) error {
	ids := make([]uuid.UUID, len(turmas))
	pos := map[uuid.UUID]int{}
	for i, t := range turmas {
		ids[i] = t.ID
		pos[t.ID] = i
	}
	rows, err := r.ex.Query(ctx, `
		SELECT td.turma_id, td.id, d.id, d.nome, d.ordem, p.id, p.nome
		FROM turma_disciplina td JOIN disciplina d ON d.id = td.disciplina_id
		LEFT JOIN usuario p ON p.id = td.professor_id
		WHERE td.turma_id = ANY($1) AND td.ativo
		ORDER BY d.ordem, d.nome`, ids)
	if err != nil {
		return fmt.Errorf("listar vínculos: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var turmaID uuid.UUID
		var v dominio.VinculoTurma
		var profID *uuid.UUID
		var profNome *string
		if err := rows.Scan(&turmaID, &v.VinculoID, &v.DisciplinaID, &v.Nome, &v.Ordem, &profID, &profNome); err != nil {
			return fmt.Errorf("ler vínculo: %w", err)
		}
		if profID != nil {
			v.Professor = &dominio.Referencia{ID: *profID, Nome: *profNome}
			v.Minha = *profID == usuarioID
		}
		i := pos[turmaID]
		turmas[i].Disciplinas = append(turmas[i].Disciplinas, v)
	}
	return rows.Err()
}

// TurmaPorID busca uma turma com seus vínculos, do ponto de vista do usuário.
func (r *Repos) TurmaPorID(ctx context.Context, usuarioID, turmaID uuid.UUID) (dominio.Turma, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT `+colunasTurma+`
		FROM turma t JOIN ano_letivo a ON a.id = t.ano_letivo_id LEFT JOIN usuario u ON u.id = t.regente_id
		WHERE t.id = $2`, usuarioID, turmaID)
	if err != nil {
		return dominio.Turma{}, fmt.Errorf("ler turma: %w", err)
	}
	turmas, err := pgx.CollectRows(rows, lerTurma)
	if err != nil {
		return dominio.Turma{}, fmt.Errorf("ler turma: %w", err)
	}
	if len(turmas) == 0 {
		return dominio.Turma{}, ErrTurmaNaoEncontrada
	}
	if err := r.preencherVinculos(ctx, usuarioID, turmas); err != nil {
		return dominio.Turma{}, err
	}
	return turmas[0], nil
}

// CriarTurma insere uma turma (regente nulo nas turmas por disciplina).
func (r *Repos) CriarTurma(ctx context.Context, anoLetivoID uuid.UUID, nome string, turno dominio.Turno, org dominio.Organizacao, regenteID *uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx, `
		INSERT INTO turma (ano_letivo_id, nome, turno, organizacao, regente_id) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		anoLetivoID, nome, turno, org, regenteID).Scan(&id)
	if ehUnicidade(err) {
		return uuid.Nil, ErrTurmaDuplicada
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("criar turma: %w", err)
	}
	return id, nil
}

// AtualizarTurma grava nome, turno, organização, regente e situação.
func (r *Repos) AtualizarTurma(ctx context.Context, t dominio.Turma) error {
	var regente *uuid.UUID
	if t.Regente != nil {
		regente = &t.Regente.ID
	}
	_, err := r.ex.Exec(ctx, `UPDATE turma SET nome = $2, turno = $3, organizacao = $4, regente_id = $5, ativa = $6 WHERE id = $1`,
		t.ID, t.Nome, t.Turno, t.Organizacao, regente, t.Ativa)
	if ehUnicidade(err) {
		return ErrTurmaDuplicada
	}
	if err != nil {
		return fmt.Errorf("atualizar turma: %w", err)
	}
	return nil
}

// SalvarVinculo cria ou reativa o vínculo da disciplina na turma.
func (r *Repos) SalvarVinculo(ctx context.Context, turmaID, disciplinaID uuid.UUID, professorID *uuid.UUID, cargaHoraria *int) error {
	_, err := r.ex.Exec(ctx, `
		INSERT INTO turma_disciplina (turma_id, disciplina_id, professor_id, carga_horaria) VALUES ($1, $2, $3, $4)
		ON CONFLICT (turma_id, disciplina_id)
		DO UPDATE SET professor_id = EXCLUDED.professor_id, carga_horaria = EXCLUDED.carga_horaria, ativo = true`,
		turmaID, disciplinaID, professorID, cargaHoraria)
	if err != nil {
		return fmt.Errorf("salvar vínculo: %w", err)
	}
	return nil
}

// DesativarVinculosExceto desativa os vínculos da turma cujas disciplinas não estão na lista.
func (r *Repos) DesativarVinculosExceto(ctx context.Context, turmaID uuid.UUID, manter []uuid.UUID) error {
	_, err := r.ex.Exec(ctx, `
		UPDATE turma_disciplina SET ativo = false
		WHERE turma_id = $1 AND ativo AND NOT (disciplina_id = ANY($2))`, turmaID, manter)
	if err != nil {
		return fmt.Errorf("desativar vínculos: %w", err)
	}
	return nil
}
