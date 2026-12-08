package repositorio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
)

// BuscarTurmaDisciplina devolve o ID do vínculo turma × disciplina ativo.
// Devolve ErrTurmaNaoEncontrada quando o vínculo não existe.
func (r *Repos) BuscarTurmaDisciplina(ctx context.Context, turmaID, disciplinaID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx,
		`SELECT id FROM turma_disciplina WHERE turma_id = $1 AND disciplina_id = $2 AND ativo`,
		turmaID, disciplinaID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrTurmaNaoEncontrada
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("buscar turma_disciplina: %w", err)
	}
	return id, nil
}

// BuscarDisciplinaDoVinculo resolve a disciplina e os dados de referência a partir
// do turma_disciplina_id.
func (r *Repos) BuscarDisciplinaDoVinculo(ctx context.Context, turmaDisciplinaID uuid.UUID) (dominio.Referencia, error) {
	var ref dominio.Referencia
	err := r.ex.QueryRow(ctx,
		`SELECT d.id, d.nome FROM turma_disciplina td JOIN disciplina d ON d.id = td.disciplina_id WHERE td.id = $1`,
		turmaDisciplinaID).Scan(&ref.ID, &ref.Nome)
	if errors.Is(err, pgx.ErrNoRows) {
		return ref, ErrTurmaNaoEncontrada
	}
	if err != nil {
		return ref, fmt.Errorf("buscar disciplina do vínculo: %w", err)
	}
	return ref, nil
}

// BuscarPeriodo devolve o período pelo ID.
func (r *Repos) BuscarPeriodo(ctx context.Context, periodoID uuid.UUID) (dominio.PeriodoResumo, error) {
	var b dominio.PeriodoResumo
	err := r.ex.QueryRow(ctx, `SELECT id, numero FROM periodo WHERE id = $1`, periodoID).Scan(&b.ID, &b.Numero)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, dominio.NovoErro(dominio.TipoNaoEncontrado, "PERIODO_NAO_ENCONTRADO", "Bimestre não encontrado.")
	}
	if err != nil {
		return b, fmt.Errorf("buscar bimestre: %w", err)
	}
	return b, nil
}

// ListarObjetivosTurma devolve os objetivos ordenados por ordem.
func (r *Repos) ListarObjetivosTurma(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.ObjetivoTurma, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT ot.id, ot.turma_disciplina_id, ot.periodo_id, ot.catalogo_id,
		       ot.descricao, COALESCE(ot.referencia, ''), ot.ordem, ot.ativo,
		       u.id, u.nome, ot.criado_em,
		       COALESCE(SUM(CASE WHEN a.estado = 'A'   AND al.ativo THEN 1 ELSE 0 END), 0) AS atingidos,
		       COALESCE(SUM(CASE WHEN a.estado = 'NA'  AND al.ativo THEN 1 ELSE 0 END), 0) AS nao_atingidos,
		       COALESCE(SUM(CASE WHEN (a.estado = 'NAV' OR a.id IS NULL) AND al.ativo THEN 1 ELSE 0 END), 0) AS nao_avaliados_count
		FROM objetivo_turma ot
		JOIN usuario u ON u.id = ot.criado_por
		LEFT JOIN avaliacao a ON a.objetivo_turma_id = ot.id
		LEFT JOIN aluno al ON al.id = a.aluno_id
		WHERE ot.turma_disciplina_id = $1 AND ot.periodo_id = $2
		GROUP BY ot.id, u.id
		ORDER BY ot.ordem, ot.criado_em`,
		turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("listar objetivos: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.ObjetivoTurma, error) {
		var ot dominio.ObjetivoTurma
		err := row.Scan(
			&ot.ID, &ot.TurmaDisciplinaID, &ot.PeriodoID, &ot.CatalogoID,
			&ot.Descricao, &ot.Referencia, &ot.Ordem, &ot.Ativo,
			&ot.CriadoPor.ID, &ot.CriadoPor.Nome, &ot.CriadoEm,
			&ot.TotalAvaliacoes.Atingidos, &ot.TotalAvaliacoes.NaoAtingidos, &ot.TotalAvaliacoes.NaoAvaliados,
		)
		if err == nil && ot.Ativo {
			avaliados := ot.TotalAvaliacoes.Atingidos + ot.TotalAvaliacoes.NaoAtingidos
			total := avaliados + ot.TotalAvaliacoes.NaoAvaliados
			if total > 0 && avaliados > 0 {
				taxa := float64(ot.TotalAvaliacoes.Atingidos) / float64(avaliados)
				ot.TaxaExito = &taxa
			}
		}
		return ot, err
	})
}

// BuscarObjetivo devolve um objetivo pelo ID.
func (r *Repos) BuscarObjetivo(ctx context.Context, id uuid.UUID) (*dominio.ObjetivoTurma, error) {
	var ot dominio.ObjetivoTurma
	err := r.ex.QueryRow(ctx, `
		SELECT ot.id, ot.turma_disciplina_id, ot.periodo_id, ot.catalogo_id,
		       ot.descricao, COALESCE(ot.referencia, ''), ot.ordem, ot.ativo,
		       u.id, u.nome, ot.criado_em
		FROM objetivo_turma ot JOIN usuario u ON u.id = ot.criado_por
		WHERE ot.id = $1`, id).Scan(
		&ot.ID, &ot.TurmaDisciplinaID, &ot.PeriodoID, &ot.CatalogoID,
		&ot.Descricao, &ot.Referencia, &ot.Ordem, &ot.Ativo,
		&ot.CriadoPor.ID, &ot.CriadoPor.Nome, &ot.CriadoEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("buscar objetivo: %w", err)
	}
	return &ot, nil
}

// ProximaOrdemObjetivo devolve max(ordem)+1 para o vínculo e período.
func (r *Repos) ProximaOrdemObjetivo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (int, error) {
	var max *int
	err := r.ex.QueryRow(ctx,
		`SELECT MAX(ordem) FROM objetivo_turma WHERE turma_disciplina_id = $1 AND periodo_id = $2`,
		turmaDisciplinaID, periodoID).Scan(&max)
	if err != nil {
		return 0, fmt.Errorf("próxima ordem: %w", err)
	}
	if max == nil {
		return 1, nil
	}
	return *max + 1, nil
}

// CriarObjetivos insere objetivos em lote na mesma transação.
func (r *Repos) CriarObjetivos(ctx context.Context, objetivos []dominio.ObjetivoTurma) error {
	for i, ot := range objetivos {
		var ref *string
		if ot.Referencia != "" {
			ref = &ot.Referencia
		}
		_, err := r.ex.Exec(ctx, `
			INSERT INTO objetivo_turma
			  (id, turma_disciplina_id, periodo_id, catalogo_id, descricao, referencia, ordem, criado_por)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			ot.ID, ot.TurmaDisciplinaID, ot.PeriodoID, ot.CatalogoID,
			ot.Descricao, ref, ot.Ordem, ot.CriadoPor.ID)
		if err != nil {
			return fmt.Errorf("criar objetivo %d: %w", i+1, err)
		}
	}
	return nil
}

// AtualizarObjetivo aplica as alterações do PATCH ao objetivo.
func (r *Repos) AtualizarObjetivo(ctx context.Context, id uuid.UUID, req dominio.EditarObjetivoReq, atualizadoPor uuid.UUID) error {
	if req.Descricao != nil {
		if _, err := r.ex.Exec(ctx,
			`UPDATE objetivo_turma SET descricao = $1, atualizado_por = $2, atualizado_em = now() WHERE id = $3`,
			*req.Descricao, atualizadoPor, id); err != nil {
			return fmt.Errorf("atualizar descrição: %w", err)
		}
	}
	if req.Referencia != nil {
		ref := (*string)(nil)
		if *req.Referencia != "" {
			ref = req.Referencia
		}
		if _, err := r.ex.Exec(ctx,
			`UPDATE objetivo_turma SET referencia = $1, atualizado_por = $2, atualizado_em = now() WHERE id = $3`,
			ref, atualizadoPor, id); err != nil {
			return fmt.Errorf("atualizar referência: %w", err)
		}
	}
	if req.Ordem != nil {
		novaOrdem := *req.Ordem
		// Abre espaço: empurra os objetivos com ordem >= novaOrdem para cima.
		if _, err := r.ex.Exec(ctx, `
			UPDATE objetivo_turma
			SET ordem = ordem + 1,
			    atualizado_por = $3, atualizado_em = now()
			WHERE turma_disciplina_id = (SELECT turma_disciplina_id FROM objetivo_turma WHERE id = $1)
			  AND periodo_id = (SELECT periodo_id FROM objetivo_turma WHERE id = $1)
			  AND ordem >= $2
			  AND id != $1`,
			id, novaOrdem, atualizadoPor); err != nil {
			return fmt.Errorf("abrir espaço de ordem: %w", err)
		}
		if _, err := r.ex.Exec(ctx,
			`UPDATE objetivo_turma SET ordem = $1, atualizado_por = $2, atualizado_em = now() WHERE id = $3`,
			novaOrdem, atualizadoPor, id); err != nil {
			return fmt.Errorf("atualizar ordem: %w", err)
		}
	}
	return nil
}

// DesativarObjetivo marca o objetivo como inativo e devolve quantas avaliações
// saem do cálculo (avaliações existentes que não sejam NAV).
func (r *Repos) DesativarObjetivo(ctx context.Context, id uuid.UUID, atualizadoPor uuid.UUID) (int, error) {
	var afetadas int
	err := r.ex.QueryRow(ctx,
		`SELECT count(*) FROM avaliacao WHERE objetivo_turma_id = $1 AND estado != 'NAV'`, id).Scan(&afetadas)
	if err != nil {
		return 0, fmt.Errorf("contar avaliações afetadas: %w", err)
	}
	_, err = r.ex.Exec(ctx,
		`UPDATE objetivo_turma SET ativo = false, atualizado_por = $1, atualizado_em = now() WHERE id = $2`,
		atualizadoPor, id)
	if err != nil {
		return 0, fmt.Errorf("desativar objetivo: %w", err)
	}
	return afetadas, nil
}

// ListarAvaliacoes devolve os estados gravados (apenas os não-NAV implícitos são omitidos).
func (r *Repos) ListarAvaliacoes(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.AvaliacaoGravada, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT a.objetivo_turma_id, a.aluno_id, a.estado
		FROM avaliacao a
		JOIN objetivo_turma ot ON ot.id = a.objetivo_turma_id
		WHERE ot.turma_disciplina_id = $1 AND ot.periodo_id = $2`,
		turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("listar avaliações: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.AvaliacaoGravada, error) {
		var a dominio.AvaliacaoGravada
		err := row.Scan(&a.ObjetivoTurmaID, &a.AlunoID, &a.Estado)
		return a, err
	})
}

// ListarEstadosPorAluno devolve, para cada aluno ativo da turma, uma lista de
// EstadoObjetivo a partir dos objetivos ativos do período/disciplina.
// Avaliações ausentes no banco equivalem a NAV.
func (r *Repos) ListarEstadosPorAluno(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (map[uuid.UUID][]calculo.EstadoObjetivo, error) {
	// Buscar objetivos ativos e inativos.
	rows, err := r.ex.Query(ctx,
		`SELECT id, ativo FROM objetivo_turma WHERE turma_disciplina_id = $1 AND periodo_id = $2 ORDER BY ordem`,
		turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("listar objetivos para cálculo: %w", err)
	}
	type objInfo struct {
		id    uuid.UUID
		ativo bool
	}
	var objetivos []objInfo
	for rows.Next() {
		var o objInfo
		if err := rows.Scan(&o.id, &o.ativo); err != nil {
			return nil, fmt.Errorf("ler objetivo: %w", err)
		}
		objetivos = append(objetivos, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar objetivos: %w", err)
	}
	if len(objetivos) == 0 {
		return map[uuid.UUID][]calculo.EstadoObjetivo{}, nil
	}

	// Buscar avaliações gravadas.
	objIDs := make([]uuid.UUID, len(objetivos))
	for i, o := range objetivos {
		objIDs[i] = o.id
	}
	rows, err = r.ex.Query(ctx,
		`SELECT objetivo_turma_id, aluno_id, estado FROM avaliacao WHERE objetivo_turma_id = ANY($1)`,
		objIDs)
	if err != nil {
		return nil, fmt.Errorf("buscar avaliações para cálculo: %w", err)
	}
	tipo := map[uuid.UUID]map[uuid.UUID]string{} // objID -> alunoID -> estado
	for rows.Next() {
		var objID, alunoID uuid.UUID
		var estado string
		if err := rows.Scan(&objID, &alunoID, &estado); err != nil {
			return nil, fmt.Errorf("ler avaliação para cálculo: %w", err)
		}
		if tipo[objID] == nil {
			tipo[objID] = map[uuid.UUID]string{}
		}
		tipo[objID][alunoID] = estado
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar avaliações: %w", err)
	}

	// Buscar alunos ativos da turma (pela turma_disciplina).
	rows, err = r.ex.Query(ctx,
		`SELECT al.id FROM aluno al
		 JOIN turma_disciplina td ON td.turma_id = al.turma_id
		 WHERE td.id = $1 AND al.ativo`,
		turmaDisciplinaID)
	if err != nil {
		return nil, fmt.Errorf("listar alunos para cálculo: %w", err)
	}
	var alunos []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("ler aluno para cálculo: %w", err)
		}
		alunos = append(alunos, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar alunos: %w", err)
	}

	// Montar mapa aluno -> []EstadoObjetivo.
	resultado := make(map[uuid.UUID][]calculo.EstadoObjetivo, len(alunos))
	for _, alunoID := range alunos {
		estados := make([]calculo.EstadoObjetivo, 0, len(objetivos))
		for _, obj := range objetivos {
			estado := "NAV"
			if m, ok := tipo[obj.id]; ok {
				if s, ok := m[alunoID]; ok {
					estado = s
				}
			}
			estados = append(estados, calculo.EstadoObjetivo{Estado: estado, Ativo: obj.ativo})
		}
		resultado[alunoID] = estados
	}
	return resultado, nil
}

// ListarTaxasPorObjetivo calcula a taxa de êxito por objetivo a partir dos
// alunos ativos da turma.
func (r *Repos) ListarTaxasPorObjetivo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.TaxaObjetivo, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT ot.id,
		       COALESCE(SUM(CASE WHEN a.estado = 'A'                    AND al.ativo THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN a.estado IN ('A','NA')            AND al.ativo THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN (a.estado IS NOT NULL OR ot.ativo) AND al.ativo THEN 1 ELSE 0 END), 0)
		FROM objetivo_turma ot
		JOIN aluno al ON al.turma_id = (SELECT turma_id FROM turma_disciplina WHERE id = ot.turma_disciplina_id)
		LEFT JOIN avaliacao a ON a.objetivo_turma_id = ot.id AND a.aluno_id = al.id
		WHERE ot.turma_disciplina_id = $1 AND ot.periodo_id = $2 AND ot.ativo AND al.ativo
		GROUP BY ot.id
		ORDER BY ot.ordem`,
		turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("listar taxas por objetivo: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.TaxaObjetivo, error) {
		var t dominio.TaxaObjetivo
		err := row.Scan(&t.ObjetivoTurmaID, &t.Atingidos, &t.Avaliados, &t.Cadastrados)
		return t, err
	})
}

// GravarAvaliacoes faz upsert das avaliações em lote e devolve as linhas afetadas.
// Só emite auditoria quando o estado mudou (CT-32).
func (r *Repos) GravarAvaliacoes(ctx context.Context, alteracoes []dominio.AlteracaoAvaliacao, avaliador uuid.UUID) ([]dominio.AvaliacaoGravada, error) {
	var gravadas []dominio.AvaliacaoGravada
	for _, alt := range alteracoes {
		// Buscar estado anterior para comparação.
		var estadoAnterior *string
		_ = r.ex.QueryRow(ctx,
			`SELECT estado FROM avaliacao WHERE objetivo_turma_id = $1 AND aluno_id = $2`,
			alt.ObjetivoTurmaID, alt.AlunoID).Scan(&estadoAnterior)

		// Upsert: idempotente (CT-32).
		_, err := r.ex.Exec(ctx, `
			INSERT INTO avaliacao (objetivo_turma_id, aluno_id, estado, avaliado_por, avaliado_em)
			VALUES ($1, $2, $3, $4, now())
			ON CONFLICT (objetivo_turma_id, aluno_id) DO UPDATE
			SET estado = excluded.estado,
			    avaliado_por = excluded.avaliado_por,
			    avaliado_em = excluded.avaliado_em
			WHERE avaliacao.estado != excluded.estado`,
			alt.ObjetivoTurmaID, alt.AlunoID, alt.Estado, avaliador)
		if err != nil {
			return nil, fmt.Errorf("gravar avaliação: %w", err)
		}
		gravadas = append(gravadas, dominio.AvaliacaoGravada{
			ObjetivoTurmaID: alt.ObjetivoTurmaID,
			AlunoID:         alt.AlunoID,
			Estado:          alt.Estado,
		})
		// A auditoria é chamada pelo serviço, que tem acesso ao Ator.
		// Aqui apenas gravamos; quem verifica mudança de estado é o serviço.
		_ = estadoAnterior
	}
	return gravadas, nil
}

// TravarObjetivosParaAvaliar segura as linhas dos objetivos do lote com FOR NO KEY UPDATE, em ordem de id. Dois
// lotes sobre o mesmo objetivo se serializam: o estado anterior lido em GravarAvaliacaoComAuditoria é o último
// confirmado, e a auditoria não guarda um anterior velho. Ordem de travas: vínculo (FOR SHARE) -> objetivos (em
// ordem de id) -> linha de avaliação. A edição e a desativação de objetivo só travam a própria linha do objetivo,
// sem pedir o vínculo depois, então não fecham ciclo. FOR NO KEY UPDATE não conflita com a chave estrangeira de
// avaliacao (FOR KEY SHARE).
func (r *Repos) TravarObjetivosParaAvaliar(ctx context.Context, objetivoIDs []uuid.UUID) error {
	rows, err := r.ex.Query(ctx, `SELECT id FROM objetivo_turma WHERE id = ANY($1) ORDER BY id FOR NO KEY UPDATE`, objetivoIDs)
	if err != nil {
		return fmt.Errorf("travar objetivos do lote: %w", err)
	}
	if _, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
		return fmt.Errorf("travar objetivos do lote: %w", err)
	}
	return nil
}

// GravarAvaliacaoComAuditoria faz upsert de uma única avaliação e informa se houve mudança.
func (r *Repos) GravarAvaliacaoComAuditoria(ctx context.Context, alt dominio.AlteracaoAvaliacao, avaliador uuid.UUID) (changed bool, anterior string, err error) {
	var estadoAnterior *string
	_ = r.ex.QueryRow(ctx,
		`SELECT estado FROM avaliacao WHERE objetivo_turma_id = $1 AND aluno_id = $2`,
		alt.ObjetivoTurmaID, alt.AlunoID).Scan(&estadoAnterior)

	_, err = r.ex.Exec(ctx, `
		INSERT INTO avaliacao (objetivo_turma_id, aluno_id, estado, avaliado_por, avaliado_em)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (objetivo_turma_id, aluno_id) DO UPDATE
		SET estado = excluded.estado,
		    avaliado_por = excluded.avaliado_por,
		    avaliado_em = excluded.avaliado_em
		WHERE avaliacao.estado != excluded.estado`,
		alt.ObjetivoTurmaID, alt.AlunoID, alt.Estado, avaliador)
	if err != nil {
		return false, "", fmt.Errorf("gravar avaliação: %w", err)
	}

	if estadoAnterior == nil {
		// Nova inserção: não há estado anterior (NAV implícito).
		if alt.Estado == dominio.EstadoNAV {
			return false, "NAV", nil
		}
		return true, "NAV", nil
	}
	if *estadoAnterior == string(alt.Estado) {
		return false, *estadoAnterior, nil
	}
	return true, *estadoAnterior, nil
}

// BuscarFechamento devolve o fechamento ativo do período, ou nil se não existe.
func (r *Repos) BuscarFechamento(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (*dominio.FechamentoInfo, error) {
	var f dominio.FechamentoInfo
	err := r.ex.QueryRow(ctx, `
		SELECT f.id, f.situacao, u.id, u.nome, f.fechado_em
		FROM fechamento f JOIN usuario u ON u.id = f.fechado_por
		WHERE f.turma_disciplina_id = $1 AND f.periodo_id = $2 AND f.situacao = 'fechado'`,
		turmaDisciplinaID, periodoID).Scan(
		&f.ID, &f.Situacao, &f.FechadoPor.ID, &f.FechadoPor.Nome, &f.FechadoEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("buscar fechamento: %w", err)
	}
	return &f, nil
}

// BuscarFechamentoPorID devolve o fechamento pelo ID, ou nil se não existe.
func (r *Repos) BuscarFechamentoPorID(ctx context.Context, fechamentoID uuid.UUID) (*dominio.FechamentoInfo, error) {
	var f dominio.FechamentoInfo
	err := r.ex.QueryRow(ctx, `
		SELECT f.id, f.situacao, u.id, u.nome, f.fechado_em
		FROM fechamento f JOIN usuario u ON u.id = f.fechado_por
		WHERE f.id = $1`,
		fechamentoID).Scan(
		&f.ID, &f.Situacao, &f.FechadoPor.ID, &f.FechadoPor.Nome, &f.FechadoEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("buscar fechamento por id: %w", err)
	}
	return &f, nil
}

// AlunosDoFechamento devolve os alunos com nota congelada no fechamento.
func (r *Repos) AlunosDoFechamento(ctx context.Context, fechamentoID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.ex.Query(ctx, `SELECT aluno_id FROM nota_fechada WHERE fechamento_id = $1`, fechamentoID)
	if err != nil {
		return nil, fmt.Errorf("alunos do fechamento: %w", err)
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("alunos do fechamento: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// ListarPendenciasNAV devolve os objetivos com pelo menos um aluno ativo sem avaliação.
func (r *Repos) ListarPendenciasNAV(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.PendenciaObjetivo, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT ot.id, ot.descricao, al.id, al.numero, al.nome
		FROM objetivo_turma ot
		JOIN turma_disciplina td ON td.id = ot.turma_disciplina_id
		JOIN aluno al ON al.turma_id = td.turma_id AND al.ativo
		LEFT JOIN avaliacao a ON a.objetivo_turma_id = ot.id AND a.aluno_id = al.id
		WHERE ot.turma_disciplina_id = $1 AND ot.periodo_id = $2 AND ot.ativo
		  AND (a.id IS NULL OR a.estado = 'NAV')
		ORDER BY ot.ordem, al.numero, al.nome`,
		turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("listar pendências NAV: %w", err)
	}
	defer rows.Close()

	pendMap := map[uuid.UUID]*dominio.PendenciaObjetivo{}
	var order []uuid.UUID
	for rows.Next() {
		var objID uuid.UUID
		var objDesc string
		var al dominio.AlunoGrade
		if err := rows.Scan(&objID, &objDesc, &al.ID, &al.Numero, &al.Nome); err != nil {
			return nil, fmt.Errorf("ler pendência: %w", err)
		}
		al.Ativo = true
		if _, ok := pendMap[objID]; !ok {
			pendMap[objID] = &dominio.PendenciaObjetivo{ObjetivoID: objID, Descricao: objDesc}
			order = append(order, objID)
		}
		pendMap[objID].AlunosNAV = append(pendMap[objID].AlunosNAV, al)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar pendências: %w", err)
	}
	result := make([]dominio.PendenciaObjetivo, 0, len(order))
	for _, id := range order {
		result = append(result, *pendMap[id])
	}
	return result, nil
}

// CriarFechamento persiste o registro de fechamento, com o instantâneo do perfil efetivo (versão do
// perfil e JSON do formato 1, obrigatórios desde a migração 000017), as notas congeladas e as contagens da
// chamada congeladas (frequencias, de ContagensParaFechamento). Dentro de uma transação, a falha de
// qualquer gravação desfaz o fechamento inteiro (regra 9).
func (r *Repos) CriarFechamento(ctx context.Context, turmaDisciplinaID, periodoID, autorID uuid.UUID, perfilVersao int, perfilEfetivo json.RawMessage, notas []dominio.NotaFechada, frequencias []dominio.FrequenciaFechada) (*dominio.Fechamento, error) {
	agora := time.Now()
	var fechID uuid.UUID
	err := r.ex.QueryRow(ctx, `
		INSERT INTO fechamento (turma_disciplina_id, periodo_id, fechado_por, fechado_em, perfil_versao, perfil_efetivo)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		turmaDisciplinaID, periodoID, autorID, agora, perfilVersao, []byte(perfilEfetivo)).Scan(&fechID)
	if err != nil {
		if ehUnicidade(err) {
			return nil, dominio.NovoErro(dominio.TipoRegraViolada, "PERIODO_JA_FECHADO", "Este bimestre já está fechado.")
		}
		return nil, fmt.Errorf("criar fechamento: %w", err)
	}

	for _, n := range notas {
		var notaVal, notaExata *decimal.Decimal
		if n.Nota != nil {
			notaVal = n.Nota
		}
		if n.NotaExata != nil {
			notaExata = n.NotaExata
		}
		// Composição congelada (M9a): a modalidade vazia vale "objetivos"; a fração das notas vai como texto, que o
		// PostgreSQL converte no numeric inteiro sem precisão (contrato do M9, 4.1).
		modalidade := n.Modalidade
		if modalidade == "" {
			modalidade = string(dominio.ModalidadeObjetivos)
		}
		var numerador, denominador *string
		if n.NotasNumerador != nil && n.NotasDenominador != nil {
			a, b := n.NotasNumerador.String(), n.NotasDenominador.String()
			numerador, denominador = &a, &b
		}
		// A fração da melhor recuperação (M9b), também em texto; só nas formas substitutiva e media.
		var recNum, recDen *string
		if n.RecuperacaoNumerador != nil && n.RecuperacaoDenominador != nil {
			a, b := n.RecuperacaoNumerador.String(), n.RecuperacaoDenominador.String()
			recNum, recDen = &a, &b
		}
		_, err := r.ex.Exec(ctx, `
			INSERT INTO nota_fechada (fechamento_id, aluno_id, nota, nota_exata, atingidos, avaliados, cadastrados, criterio_denominador,
				modalidade, peso_objetivos, peso_notas, notas_numerador, notas_denominador, instrumentos_avaliados,
				recuperacao_numerador, recuperacao_denominador)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`,
			fechID, n.AlunoID, notaVal, notaExata, n.Atingidos, n.Avaliados, n.Cadastrados, n.CriterioDenominador,
			modalidade, n.PesoObjetivos, n.PesoNotas, numerador, denominador, n.InstrumentosAvaliados, recNum, recDen)
		if err != nil {
			return nil, fmt.Errorf("gravar nota fechada: %w", err)
		}
	}

	if err := r.gravarFrequenciasFechadas(ctx, fechID, frequencias); err != nil {
		return nil, err
	}

	// Buscar o usuário para a resposta.
	var f dominio.Fechamento
	f.ID = fechID
	f.Situacao = "fechado"
	f.FechadoEm = agora
	err = r.ex.QueryRow(ctx, `SELECT id, nome FROM usuario WHERE id = $1`, autorID).
		Scan(&f.FechadoPor.ID, &f.FechadoPor.Nome)
	if err != nil {
		return nil, fmt.Errorf("buscar autor do fechamento: %w", err)
	}
	f.NotasFechadas = notas
	return &f, nil
}

// ReabrirFechamento marca o fechamento como reaberto.
func (r *Repos) ReabrirFechamento(ctx context.Context, fechamentoID, autorID uuid.UUID) error {
	_, err := r.ex.Exec(ctx, `
		UPDATE fechamento
		SET situacao = 'reaberto', reaberto_por = $1, reaberto_em = now()
		WHERE id = $2 AND situacao = 'fechado'`,
		autorID, fechamentoID)
	if err != nil {
		return fmt.Errorf("reabrir fechamento: %w", err)
	}
	return nil
}

// TurmaDisciplinaDoObjetivo devolve o turma_disciplina_id de um objetivo.
func (r *Repos) TurmaDisciplinaDoObjetivo(ctx context.Context, objetivoID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx,
		`SELECT turma_disciplina_id FROM objetivo_turma WHERE id = $1`, objetivoID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolver turma_disciplina do objetivo: %w", err)
	}
	return id, nil
}

// TurmaDoTurmaDisciplina devolve o turma_id de um turma_disciplina.
func (r *Repos) TurmaDoTurmaDisciplina(ctx context.Context, turmaDisciplinaID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx,
		`SELECT turma_id FROM turma_disciplina WHERE id = $1`, turmaDisciplinaID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolver turma do vínculo: %w", err)
	}
	return id, nil
}

// ContarObjetivosETotais conta cadastrados/avaliados para as pendências.
func (r *Repos) ContarObjetivosETotais(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (cadastrados, avaliados int, err error) {
	err = r.ex.QueryRow(ctx, `
		SELECT
		  COUNT(DISTINCT ot.id) AS cadastrados,
		  COUNT(DISTINCT CASE WHEN a.estado IN ('A','NA') THEN (ot.id::text || al.id::text) END) AS avaliados
		FROM objetivo_turma ot
		JOIN turma_disciplina td ON td.id = ot.turma_disciplina_id
		JOIN aluno al ON al.turma_id = td.turma_id AND al.ativo
		LEFT JOIN avaliacao a ON a.objetivo_turma_id = ot.id AND a.aluno_id = al.id
		WHERE ot.turma_disciplina_id = $1 AND ot.periodo_id = $2 AND ot.ativo`,
		turmaDisciplinaID, periodoID).Scan(&cadastrados, &avaliados)
	if err != nil {
		return 0, 0, fmt.Errorf("contar objetivos e totais: %w", err)
	}
	return cadastrados, avaliados, nil
}

// BuscarCatalogoObjetivos busca no catálogo com filtros opcionais.
func (r *Repos) BuscarCatalogoObjetivos(ctx context.Context, busca string, disciplinaID *uuid.UUID, pag dominio.Paginacao) ([]dominio.ObjetivoCatalogo, int, error) {
	p := pag.Normalizar()
	filtro := fmt.Sprintf(semAcento, "oc.descricao") + ` LIKE '%' || ` + fmt.Sprintf(semAcento, "$1") + ` || '%'`
	rows, err := r.ex.Query(ctx, `
		SELECT oc.id, oc.descricao, COALESCE(oc.referencia,''), d.id, d.nome,
		       count(*) OVER () AS total
		FROM objetivo_catalogo oc
		LEFT JOIN disciplina d ON d.id = oc.disciplina_id
		WHERE oc.ativo AND ($1 = '' OR `+filtro+`)
		  AND ($2::uuid IS NULL OR oc.disciplina_id = $2)
		ORDER BY oc.descricao
		LIMIT $3 OFFSET $4`,
		busca, disciplinaID, p.TamanhoPagina, p.Deslocamento())
	if err != nil {
		return nil, 0, fmt.Errorf("buscar catálogo: %w", err)
	}
	defer rows.Close()
	var itens []dominio.ObjetivoCatalogo
	total := 0
	for rows.Next() {
		var it dominio.ObjetivoCatalogo
		var discID *uuid.UUID
		var discNome *string
		if err := rows.Scan(&it.ID, &it.Descricao, &it.Referencia, &discID, &discNome, &total); err != nil {
			return nil, 0, fmt.Errorf("ler catálogo: %w", err)
		}
		if discID != nil {
			it.Disciplina = &dominio.Referencia{ID: *discID, Nome: *discNome}
		}
		itens = append(itens, it)
	}
	return itens, total, rows.Err()
}
