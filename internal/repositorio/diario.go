package repositorio

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// DiasDoIntervalo lista os dias do calendário da turma entre duas datas (inclusive).
func (r *Repos) DiasDoIntervalo(ctx context.Context, turmaID uuid.UUID, de, ate dominio.Data) ([]dominio.DiaDoIntervalo, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT d.id, d.data, b.numero, d.letivo, d.motivo_nao_letivo, d.sem_registro_historico
		FROM dia_letivo d JOIN periodo b ON b.id = d.periodo_id
		WHERE d.turma_id = $1 AND d.data BETWEEN $2 AND $3 ORDER BY d.data`, turmaID, de.Time, ate.Time)
	if err != nil {
		return nil, fmt.Errorf("listar dias do período: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.DiaDoIntervalo, error) {
		var d dominio.DiaDoIntervalo
		err := row.Scan(&d.ID, &d.Data.Time, &d.PeriodoNumero, &d.Letivo, &d.MotivoNaoLetivo, &d.SemRegistroHistorico)
		return d, err
	})
}

// GradesHorarias devolve todas as versões da grade da turma, da mais antiga à mais recente.
func (r *Repos) GradesHorarias(ctx context.Context, turmaID uuid.UUID) ([]dominio.GradeHoraria, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT g.id, g.vigente_desde, i.dia_semana, i.ordem, td.id, d.id, d.nome, p.id, p.nome
		FROM grade_horaria g
		LEFT JOIN grade_horaria_item i ON i.grade_horaria_id = g.id
		LEFT JOIN turma_disciplina td ON td.id = i.turma_disciplina_id
		LEFT JOIN disciplina d ON d.id = td.disciplina_id
		LEFT JOIN usuario p ON p.id = td.professor_id
		WHERE g.turma_id = $1
		ORDER BY g.vigente_desde, i.dia_semana, i.ordem`, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar grades horárias: %w", err)
	}
	defer rows.Close()
	var grades []dominio.GradeHoraria
	for rows.Next() {
		var (
			gID                  uuid.UUID
			desde                time.Time
			dia, ordem           *int16
			tdID, discID, profID *uuid.UUID
			discNome, profNome   *string
		)
		if err := rows.Scan(&gID, &desde, &dia, &ordem, &tdID, &discID, &discNome, &profID, &profNome); err != nil {
			return nil, fmt.Errorf("ler grade horária: %w", err)
		}
		if len(grades) == 0 || grades[len(grades)-1].ID != gID {
			grades = append(grades, dominio.GradeHoraria{ID: gID, VigenteDesde: dominio.Data{Time: desde}, Itens: []dominio.ItemGrade{}})
		}
		if dia == nil {
			continue
		}
		it := dominio.ItemGrade{DiaSemana: int(*dia), Ordem: int(*ordem), TurmaDisciplinaID: *tdID,
			Disciplina: dominio.Referencia{ID: *discID, Nome: *discNome}}
		if profID != nil {
			it.Professor = &dominio.Referencia{ID: *profID, Nome: *profNome}
		}
		g := &grades[len(grades)-1]
		g.Itens = append(g.Itens, it)
	}
	return grades, rows.Err()
}

// SalvarGradeHoraria cria a versão da grade com início em vigenteDesde,
// substituindo a versão de mesma data, se houver.
func (r *Repos) SalvarGradeHoraria(ctx context.Context, turmaID uuid.UUID, vigenteDesde dominio.Data, usuarioID uuid.UUID, itens []dominio.ItemGrade) (uuid.UUID, error) {
	// Serializa gravações simultâneas da grade da mesma turma.
	if _, err := r.ex.Exec(ctx, `SELECT 1 FROM turma WHERE id = $1 FOR UPDATE`, turmaID); err != nil {
		return uuid.Nil, fmt.Errorf("travar turma: %w", err)
	}
	if _, err := r.ex.Exec(ctx, `DELETE FROM grade_horaria WHERE turma_id = $1 AND vigente_desde = $2`, turmaID, vigenteDesde.Time); err != nil {
		return uuid.Nil, fmt.Errorf("substituir grade horária: %w", err)
	}
	var id uuid.UUID
	if err := r.ex.QueryRow(ctx, `INSERT INTO grade_horaria (turma_id, vigente_desde, criada_por) VALUES ($1, $2, $3) RETURNING id`,
		turmaID, vigenteDesde.Time, usuarioID).Scan(&id); err != nil {
		return uuid.Nil, fmt.Errorf("criar grade horária: %w", err)
	}
	for _, it := range itens {
		if _, err := r.ex.Exec(ctx, `INSERT INTO grade_horaria_item (grade_horaria_id, dia_semana, ordem, turma_disciplina_id) VALUES ($1, $2, $3, $4)`,
			id, it.DiaSemana, it.Ordem, it.TurmaDisciplinaID); err != nil {
			return uuid.Nil, fmt.Errorf("gravar item da grade: %w", err)
		}
	}
	return id, nil
}

// AulasDoIntervalo lista as aulas gravadas da turma entre duas datas.
func (r *Repos) AulasDoIntervalo(ctx context.Context, turmaID uuid.UUID, de, ate dominio.Data) ([]dominio.AulaGravada, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT a.id, a.dia_letivo_id, dl.data, a.ordem, td.id, d.id, d.nome, p.id, p.nome,
		       (SELECT count(*) FROM chamada c WHERE c.aula_id = a.id),
		       EXISTS (SELECT 1 FROM conteudo_aula c WHERE c.aula_id = a.id),
		       EXISTS (SELECT 1 FROM conteudo_aula c WHERE c.aula_id = a.id AND c.aplicado = true),
		       a.extra
		FROM aula a JOIN dia_letivo dl ON dl.id = a.dia_letivo_id
		LEFT JOIN turma_disciplina td ON td.id = a.turma_disciplina_id
		LEFT JOIN disciplina d ON d.id = td.disciplina_id
		LEFT JOIN usuario p ON p.id = td.professor_id
		WHERE dl.turma_id = $1 AND dl.data BETWEEN $2 AND $3
		ORDER BY dl.data, a.ordem`, turmaID, de.Time, ate.Time)
	if err != nil {
		return nil, fmt.Errorf("listar aulas: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.AulaGravada, error) {
		var a dominio.AulaGravada
		var discID, profID *uuid.UUID
		var discNome, profNome *string
		err := row.Scan(&a.ID, &a.DiaLetivoID, &a.Data.Time, &a.Ordem, &a.TurmaDisciplinaID, &discID, &discNome, &profID, &profNome, &a.Marcadas, &a.TemConteudo, &a.TemConteudoAplicado, &a.Extra)
		if discID != nil {
			a.Disciplina = &dominio.Referencia{ID: *discID, Nome: *discNome}
		}
		if profID != nil {
			a.Professor = &dominio.Referencia{ID: *profID, Nome: *profNome}
		}
		return a, err
	})
}

// GarantirAula devolve a aula do dia nessa ordem, criando-a na primeira gravação (ADR-0015).
func (r *Repos) GarantirAula(ctx context.Context, diaLetivoID uuid.UUID, ordem int, turmaDisciplinaID *uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx, `
		INSERT INTO aula (dia_letivo_id, ordem, turma_disciplina_id) VALUES ($1, $2, $3)
		ON CONFLICT (dia_letivo_id, ordem) DO UPDATE SET ordem = excluded.ordem
		RETURNING id`, diaLetivoID, ordem, turmaDisciplinaID).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("garantir aula: %w", err)
	}
	// Serializa as gravações concorrentes na mesma aula.
	if _, err := r.ex.Exec(ctx, `SELECT 1 FROM aula WHERE id = $1 FOR UPDATE`, id); err != nil {
		return uuid.Nil, fmt.Errorf("travar aula: %w", err)
	}
	return id, nil
}

// TravarDiaLetivo serializa operações que escolhem a ordem das aulas do dia.
func (r *Repos) TravarDiaLetivo(ctx context.Context, diaLetivoID uuid.UUID) error {
	if _, err := r.ex.Exec(ctx, `SELECT 1 FROM dia_letivo WHERE id = $1 FOR UPDATE`, diaLetivoID); err != nil {
		return fmt.Errorf("travar dia letivo: %w", err)
	}
	return nil
}

// CriarAulaExtra grava uma aula fora da grade horária (D-25).
func (r *Repos) CriarAulaExtra(ctx context.Context, diaLetivoID uuid.UUID, ordem int, turmaDisciplinaID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx, `INSERT INTO aula (dia_letivo_id, ordem, turma_disciplina_id, extra) VALUES ($1, $2, $3, true) RETURNING id`,
		diaLetivoID, ordem, turmaDisciplinaID).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("criar aula extra: %w", err)
	}
	return id, nil
}

// RemoverAula exclui uma aula sem chamada nem conteúdo (a aula extra vazia, D-25).
func (r *Repos) RemoverAula(ctx context.Context, aulaID uuid.UUID) error {
	_, err := r.ex.Exec(ctx, `DELETE FROM aula WHERE id = $1
		AND NOT EXISTS (SELECT 1 FROM chamada WHERE aula_id = $1)
		AND NOT EXISTS (SELECT 1 FROM conteudo_aula WHERE aula_id = $1)`, aulaID)
	if err != nil {
		return fmt.Errorf("remover aula: %w", err)
	}
	return nil
}

// Marcacoes devolve as marcações das aulas indicadas.
func (r *Repos) Marcacoes(ctx context.Context, aulaIDs []uuid.UUID) ([]dominio.Marcacao, error) {
	if len(aulaIDs) == 0 {
		return nil, nil
	}
	rows, err := r.ex.Query(ctx, `SELECT aula_id, aluno_id, estado, justificativa FROM chamada WHERE aula_id = ANY($1)`, aulaIDs)
	if err != nil {
		return nil, fmt.Errorf("listar marcações: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.Marcacao, error) {
		var m dominio.Marcacao
		err := row.Scan(&m.AulaID, &m.AlunoID, &m.Estado, &m.Justificativa)
		return m, err
	})
}

// GravarMarcacao cria ou altera a marcação do aluno na aula e devolve o id da linha.
func (r *Repos) GravarMarcacao(ctx context.Context, m dominio.Marcacao, usuarioID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx, `
		INSERT INTO chamada (aula_id, aluno_id, estado, justificativa, lancado_por) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (aula_id, aluno_id) DO UPDATE
		SET estado = excluded.estado, justificativa = excluded.justificativa,
		    lancado_por = excluded.lancado_por, lancado_em = now()
		RETURNING id`, m.AulaID, m.AlunoID, m.Estado, m.Justificativa, usuarioID).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("gravar marcação: %w", err)
	}
	return id, nil
}

const colunasConteudo = `c.id, c.aula_id, c.titulo, c.conteudo, u.id, u.nome, c.atualizado_em,
	coalesce((SELECT json_agg(json_build_object('id', d.id, 'nome', d.nome) ORDER BY d.ordem)
	          FROM conteudo_disciplina cd JOIN disciplina d ON d.id = cd.disciplina_id
	          WHERE cd.conteudo_aula_id = c.id), '[]'), c.aplicado`

func lerConteudo(row pgx.CollectableRow) (dominio.Conteudo, error) {
	var c dominio.Conteudo
	err := row.Scan(&c.ID, &c.AulaID, &c.Titulo, &c.Texto, &c.RegistradoPor.ID, &c.RegistradoPor.Nome, &c.AtualizadoEm, &c.Disciplinas, &c.Aplicado)
	return c, err
}

// Conteudos devolve os conteúdos das aulas indicadas.
func (r *Repos) Conteudos(ctx context.Context, aulaIDs []uuid.UUID) ([]dominio.Conteudo, error) {
	if len(aulaIDs) == 0 {
		return nil, nil
	}
	rows, err := r.ex.Query(ctx, `SELECT `+colunasConteudo+`
		FROM conteudo_aula c JOIN usuario u ON u.id = c.registrado_por WHERE c.aula_id = ANY($1)`, aulaIDs)
	if err != nil {
		return nil, fmt.Errorf("listar conteúdos: %w", err)
	}
	return pgx.CollectRows(rows, lerConteudo)
}

// ListarConteudos lista os conteúdos da turma no período, em ordem
// cronológica, com busca por palavra (sem maiúsculas nem acentos) e filtro
// opcional por disciplina.
func (r *Repos) ListarConteudos(ctx context.Context, turmaID uuid.UUID, periodo int, busca string, disciplinaID *uuid.UUID) ([]dominio.ConteudoListado, error) {
	busca = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(busca))
	rows, err := r.ex.Query(ctx, `SELECT dl.data, a.ordem, d.id, d.nome, `+colunasConteudo+`
		FROM conteudo_aula c JOIN aula a ON a.id = c.aula_id
		JOIN dia_letivo dl ON dl.id = a.dia_letivo_id JOIN periodo b ON b.id = dl.periodo_id
		JOIN usuario u ON u.id = c.registrado_por
		LEFT JOIN turma_disciplina td ON td.id = a.turma_disciplina_id
		LEFT JOIN disciplina d ON d.id = td.disciplina_id
		WHERE dl.turma_id = $1 AND ($2 = 0 OR b.numero = $2)
		  AND ($3 = '' OR `+fmt.Sprintf(semAcento, "c.conteudo")+` LIKE '%' || `+fmt.Sprintf(semAcento, "$3")+` || '%')
		  AND ($4::uuid IS NULL OR td.disciplina_id = $4 OR EXISTS (
		        SELECT 1 FROM conteudo_disciplina cd WHERE cd.conteudo_aula_id = c.id AND cd.disciplina_id = $4))
		ORDER BY dl.data, a.ordem`, turmaID, periodo, busca, disciplinaID)
	if err != nil {
		return nil, fmt.Errorf("listar conteúdos do bimestre: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.ConteudoListado, error) {
		var l dominio.ConteudoListado
		var discID *uuid.UUID
		var discNome *string
		err := row.Scan(&l.Data.Time, &l.Ordem, &discID, &discNome, &l.ID, &l.AulaID, &l.Titulo, &l.Texto,
			&l.RegistradoPor.ID, &l.RegistradoPor.Nome, &l.AtualizadoEm, &l.Disciplinas, &l.Aplicado)
		if discID != nil {
			l.Disciplina = &dominio.Referencia{ID: *discID, Nome: *discNome}
		}
		return l, err
	})
}

// GravarConteudo cria ou altera o conteúdo da aula e redefine as disciplinas.
// Devolve o conteúdo anterior (nil se não havia).
func (r *Repos) GravarConteudo(ctx context.Context, aulaID uuid.UUID, titulo, texto string, disciplinas []uuid.UUID, usuarioID uuid.UUID) (*dominio.Conteudo, uuid.UUID, error) {
	var anterior *dominio.Conteudo
	rows, err := r.ex.Query(ctx, `SELECT `+colunasConteudo+`
		FROM conteudo_aula c JOIN usuario u ON u.id = c.registrado_por WHERE c.aula_id = $1 FOR UPDATE OF c`, aulaID)
	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("ler conteúdo: %w", err)
	}
	c, err := pgx.CollectOneRow(rows, lerConteudo)
	switch {
	case err == nil:
		anterior = &c
	case !errors.Is(err, pgx.ErrNoRows):
		return nil, uuid.Nil, fmt.Errorf("ler conteúdo: %w", err)
	}
	if anterior != nil && anterior.Aplicado {
		return nil, uuid.Nil, fmt.Errorf("conteúdo já aplicado: não pode ser editado")
	}
	var id uuid.UUID
	err = r.ex.QueryRow(ctx, `
		INSERT INTO conteudo_aula (aula_id, titulo, conteudo, registrado_por, atualizado_por, aplicado) VALUES ($1, $2, $3, $4, $4, false)
		ON CONFLICT (aula_id) DO UPDATE SET titulo = excluded.titulo, conteudo = excluded.conteudo, atualizado_por = excluded.atualizado_por, atualizado_em = now()
		RETURNING id`, aulaID, titulo, texto, usuarioID).Scan(&id)
	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("gravar conteúdo: %w", err)
	}
	if _, err := r.ex.Exec(ctx, `DELETE FROM conteudo_disciplina WHERE conteudo_aula_id = $1`, id); err != nil {
		return nil, uuid.Nil, fmt.Errorf("redefinir disciplinas do conteúdo: %w", err)
	}
	for _, d := range disciplinas {
		if _, err := r.ex.Exec(ctx, `INSERT INTO conteudo_disciplina (conteudo_aula_id, disciplina_id) VALUES ($1, $2)`, id, d); err != nil {
			return nil, uuid.Nil, fmt.Errorf("gravar disciplina do conteúdo: %w", err)
		}
	}
	return anterior, id, nil
}

// MarcarConteudoAplicado confirma a aplicação do conteúdo da aula; depois disso ele fica bloqueado.
func (r *Repos) MarcarConteudoAplicado(ctx context.Context, aulaID uuid.UUID) error {
	if _, err := r.ex.Exec(ctx, `UPDATE conteudo_aula SET aplicado = true WHERE aula_id = $1`, aulaID); err != nil {
		return fmt.Errorf("marcar conteúdo aplicado: %w", err)
	}
	return nil
}

// ConteudoNaoAplicado é um conteúdo registrado e ainda não confirmado (alerta do painel).
type ConteudoNaoAplicado struct {
	TurmaID   uuid.UUID
	TurmaNome string
	Data      dominio.Data
	Ordem     int
	Titulo    string
}

// ConteudosNaoAplicados lista os conteúdos da turma ainda não aplicados.
func (r *Repos) ConteudosNaoAplicados(ctx context.Context, turmaID uuid.UUID) ([]ConteudoNaoAplicado, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT dl.turma_id, t.nome, dl.data, a.ordem, c.titulo
		FROM conteudo_aula c
		JOIN aula a ON a.id = c.aula_id
		JOIN dia_letivo dl ON dl.id = a.dia_letivo_id
		JOIN turma t ON t.id = dl.turma_id
		WHERE dl.turma_id = $1 AND c.aplicado = false
		ORDER BY dl.data, a.ordem`, turmaID)
	if err != nil {
		return nil, fmt.Errorf("conteúdos não aplicados: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ConteudoNaoAplicado, error) {
		var c ConteudoNaoAplicado
		err := row.Scan(&c.TurmaID, &c.TurmaNome, &c.Data.Time, &c.Ordem, &c.Titulo)
		return c, err
	})
}

// InserirConteudoObjetivos substitui todos os objetivos ligados ao vinculoID
// (idempotente: apaga os existentes e insere os novos na mesma operação).
// Deve ser chamado dentro de uma transação.
func (r *Repos) InserirConteudoObjetivos(ctx context.Context, vinculoID uuid.UUID, objetivoIDs []uuid.UUID) error {
	if _, err := r.ex.Exec(ctx, `DELETE FROM conteudo_objetivo WHERE conteudo_vinculo_id = $1`, vinculoID); err != nil {
		return fmt.Errorf("limpar objetivos do conteúdo: %w", err)
	}
	for _, id := range objetivoIDs {
		if _, err := r.ex.Exec(ctx, `INSERT INTO conteudo_objetivo (conteudo_vinculo_id, objetivo_turma_id) VALUES ($1, $2)`, vinculoID, id); err != nil {
			return fmt.Errorf("gravar objetivo do conteúdo: %w", err)
		}
	}
	return nil
}

// ListarObjetivosParaConteudos retorna um mapa de vinculoID → []objetivoTurmaID
// para todos os vínculos informados (evita N+1 na listagem de conteúdos).
func (r *Repos) ListarObjetivosParaConteudos(ctx context.Context, vinculoIDs []uuid.UUID) (map[uuid.UUID][]uuid.UUID, error) {
	if len(vinculoIDs) == 0 {
		return nil, nil
	}
	rows, err := r.ex.Query(ctx,
		`SELECT conteudo_vinculo_id, objetivo_turma_id FROM conteudo_objetivo WHERE conteudo_vinculo_id = ANY($1)`,
		vinculoIDs)
	if err != nil {
		return nil, fmt.Errorf("listar objetivos dos conteúdos: %w", err)
	}
	defer rows.Close()
	m := make(map[uuid.UUID][]uuid.UUID)
	for rows.Next() {
		var vid, oid uuid.UUID
		if err := rows.Scan(&vid, &oid); err != nil {
			return nil, fmt.Errorf("ler objetivo do conteúdo: %w", err)
		}
		m[vid] = append(m[vid], oid)
	}
	return m, rows.Err()
}

// ValidarObjetivosDaTurma verifica que todos os IDs informados pertencem a uma
// turma_disciplina da turma indicada. Retorna erro de domínio se algum não pertencer.
func (r *Repos) ValidarObjetivosDaTurma(ctx context.Context, turmaID uuid.UUID, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	var count int
	err := r.ex.QueryRow(ctx, `
		SELECT count(*) FROM objetivo_turma ot
		JOIN turma_disciplina td ON td.id = ot.turma_disciplina_id
		WHERE ot.id = ANY($1) AND td.turma_id = $2`, ids, turmaID).Scan(&count)
	if err != nil {
		return fmt.Errorf("validar objetivos da turma: %w", err)
	}
	if count != len(ids) {
		return dominio.NovoErro(dominio.TipoRegraViolada, "OBJETIVO_FORA_DA_TURMA",
			"Um ou mais objetivos não pertencem a esta turma.")
	}
	return nil
}

// ConteudoDoPeriodo informa se existe conteúdo registrado na turma, na data e
// na aula indicadas, dentro do período.
func (r *Repos) ConteudoDoPeriodo(ctx context.Context, turmaID, periodoID uuid.UUID, data dominio.Data, ordem int) (bool, error) {
	var existe bool
	err := r.ex.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM conteudo_aula c JOIN aula a ON a.id = c.aula_id
		JOIN dia_letivo dl ON dl.id = a.dia_letivo_id
		WHERE dl.turma_id = $1 AND dl.periodo_id = $2 AND dl.data = $3 AND a.ordem = $4)`,
		turmaID, periodoID, data.Time, ordem).Scan(&existe)
	if err != nil {
		return false, fmt.Errorf("conferir conteúdo do bimestre: %w", err)
	}
	return existe, nil
}

// VincularObjetivosAoConteudo acrescenta objetivos ao conteúdo, sem tocar nos
// vínculos que já existem. Deve ser chamado dentro de uma transação.
func (r *Repos) VincularObjetivosAoConteudo(ctx context.Context, vinculoID uuid.UUID, objetivoIDs []uuid.UUID) error {
	for _, id := range objetivoIDs {
		if _, err := r.ex.Exec(ctx, `INSERT INTO conteudo_objetivo (conteudo_vinculo_id, objetivo_turma_id)
			VALUES ($1, $2) ON CONFLICT DO NOTHING`, vinculoID, id); err != nil {
			return fmt.Errorf("vincular objetivo ao conteúdo: %w", err)
		}
	}
	return nil
}
