package repositorio

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// --- Atividades ---

// CriarAtividade insere uma nova atividade no contraturno.
func (r *Repos) CriarAtividade(ctx context.Context, a dominio.Atividade, criadoPor uuid.UUID) (dominio.Atividade, error) {
	a.ID = uuid.New()
	_, err := r.ex.Exec(ctx, `
		INSERT INTO contraturno_atividade
		  (id, nome, descricao, responsavel_id, dias_semana, hora_inicio, hora_fim, ativa, criado_por)
		VALUES ($1, $2, $3, $4, $5, $6::time, $7::time, true, $8)`,
		a.ID, a.Nome, a.Descricao, a.ResponsavelID, a.DiasSemanaN,
		a.HoraInicio, a.HoraFim, criadoPor)
	if err != nil {
		return dominio.Atividade{}, fmt.Errorf("criar atividade contraturno: %w", err)
	}
	a.Ativa = true
	a.CriadoEm = time.Now()
	return a, nil
}

// BuscarAtividade devolve uma atividade pelo ID.
func (r *Repos) BuscarAtividade(ctx context.Context, id uuid.UUID) (dominio.Atividade, error) {
	var a dominio.Atividade
	err := r.ex.QueryRow(ctx, `
		SELECT id, nome, COALESCE(descricao,''), responsavel_id, dias_semana,
		       hora_inicio::text, hora_fim::text, ativa, criado_em
		FROM contraturno_atividade
		WHERE id = $1 AND excluido_em IS NULL`, id).
		Scan(&a.ID, &a.Nome, &a.Descricao, &a.ResponsavelID, &a.DiasSemanaN,
			&a.HoraInicio, &a.HoraFim, &a.Ativa, &a.CriadoEm)
	if err == pgx.ErrNoRows {
		return dominio.Atividade{}, dominio.NovoErro(dominio.TipoNaoEncontrado, "ATIVIDADE_NAO_ENCONTRADA", "Atividade não encontrada.")
	}
	if err != nil {
		return dominio.Atividade{}, fmt.Errorf("buscar atividade: %w", err)
	}
	return a, nil
}

// ListarAtividades devolve atividades ativas. Se responsavelID != nil, filtra pelo responsável.
func (r *Repos) ListarAtividades(ctx context.Context, responsavelID *uuid.UUID) ([]dominio.Atividade, error) {
	query := `
		SELECT id, nome, COALESCE(descricao,''), responsavel_id, dias_semana,
		       hora_inicio::text, hora_fim::text, ativa, criado_em
		FROM contraturno_atividade
		WHERE excluido_em IS NULL`
	args := []any{}
	if responsavelID != nil {
		query += " AND responsavel_id = $1"
		args = append(args, *responsavelID)
	}
	query += " ORDER BY nome"

	rows, err := r.ex.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listar atividades: %w", err)
	}
	defer rows.Close()

	var result []dominio.Atividade
	for rows.Next() {
		var a dominio.Atividade
		if err := rows.Scan(&a.ID, &a.Nome, &a.Descricao, &a.ResponsavelID, &a.DiasSemanaN,
			&a.HoraInicio, &a.HoraFim, &a.Ativa, &a.CriadoEm); err != nil {
			return nil, fmt.Errorf("scan atividade: %w", err)
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

// AtualizarAtividadeAtiva ativa ou desativa uma atividade.
func (r *Repos) AtualizarAtividadeAtiva(ctx context.Context, id uuid.UUID, ativa bool, _ uuid.UUID) error {
	_, err := r.ex.Exec(ctx,
		`UPDATE contraturno_atividade SET ativa = $1 WHERE id = $2 AND excluido_em IS NULL`,
		ativa, id)
	if err != nil {
		return fmt.Errorf("atualizar atividade: %w", err)
	}
	return nil
}

// ExcluirAtividade remove permanentemente uma atividade (hard delete).
func (r *Repos) ExcluirAtividade(ctx context.Context, id uuid.UUID, _ uuid.UUID) error {
	_, err := r.ex.Exec(ctx,
		`DELETE FROM contraturno_atividade WHERE id = $1`,
		id)
	if err != nil {
		return fmt.Errorf("excluir atividade: %w", err)
	}
	return nil
}

// --- Matrículas ---

// CriarMatricula insere uma matrícula no contraturno.
func (r *Repos) CriarMatricula(ctx context.Context, m dominio.MatriculaContraturno, criadoPor uuid.UUID) (dominio.MatriculaContraturno, error) {
	m.ID = uuid.New()
	now := time.Now()
	m.Inicio = now
	m.CriadoEm = now
	_, err := r.ex.Exec(ctx, `
		INSERT INTO contraturno_matricula (id, aluno_id, inicio, criado_por)
		VALUES ($1, $2, $3, $4)`,
		m.ID, m.AlunoID, now.Format("2006-01-02"), criadoPor)
	if err != nil {
		return dominio.MatriculaContraturno{}, fmt.Errorf("criar matrícula contraturno: %w", err)
	}
	return m, nil
}

// BuscarMatricula devolve uma matrícula pelo ID.
func (r *Repos) BuscarMatricula(ctx context.Context, id uuid.UUID) (dominio.MatriculaContraturno, error) {
	var m dominio.MatriculaContraturno
	err := r.ex.QueryRow(ctx, `
		SELECT id, aluno_id, inicio, fim, criado_em
		FROM contraturno_matricula WHERE id = $1 AND excluido_em IS NULL`, id).
		Scan(&m.ID, &m.AlunoID, &m.Inicio, &m.Fim, &m.CriadoEm)
	if err == pgx.ErrNoRows {
		return dominio.MatriculaContraturno{}, dominio.NovoErro(dominio.TipoNaoEncontrado, "MATRICULA_NAO_ENCONTRADA", "Matrícula não encontrada.")
	}
	return m, err
}

// ListarMatriculas devolve todas as matrículas ativas.
func (r *Repos) ListarMatriculas(ctx context.Context) ([]dominio.MatriculaContraturno, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT id, aluno_id, inicio, fim, criado_em
		FROM contraturno_matricula WHERE excluido_em IS NULL ORDER BY criado_em`)
	if err != nil {
		return nil, fmt.Errorf("listar matrículas: %w", err)
	}
	defer rows.Close()
	var result []dominio.MatriculaContraturno
	for rows.Next() {
		var m dominio.MatriculaContraturno
		if err := rows.Scan(&m.ID, &m.AlunoID, &m.Inicio, &m.Fim, &m.CriadoEm); err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, rows.Err()
}

// EncerrarMatricula define excluido_em para a matrícula.
func (r *Repos) EncerrarMatricula(ctx context.Context, id uuid.UUID, _ uuid.UUID) error {
	_, err := r.ex.Exec(ctx,
		`UPDATE contraturno_matricula SET excluido_em = now() WHERE id = $1 AND excluido_em IS NULL`, id)
	return err
}

// --- Inscrições ---

// CriarInscricao insere uma inscrição.
func (r *Repos) CriarInscricao(ctx context.Context, i dominio.InscricaoContraturno, criadoPor uuid.UUID) (dominio.InscricaoContraturno, error) {
	i.ID = uuid.New()
	now := time.Now()
	i.Inicio = now
	i.CriadoEm = now
	_, err := r.ex.Exec(ctx, `
		INSERT INTO contraturno_inscricao (id, matricula_id, atividade_id, inicio, criado_por)
		VALUES ($1, $2, $3, $4, $5)`,
		i.ID, i.MatriculaID, i.AtividadeID, now.Format("2006-01-02"), criadoPor)
	if err != nil {
		return dominio.InscricaoContraturno{}, fmt.Errorf("criar inscrição contraturno: %w", err)
	}
	return i, nil
}

// BuscarInscricao devolve uma inscrição pelo ID.
func (r *Repos) BuscarInscricao(ctx context.Context, id uuid.UUID) (dominio.InscricaoContraturno, error) {
	var i dominio.InscricaoContraturno
	err := r.ex.QueryRow(ctx, `
		SELECT id, matricula_id, atividade_id, inicio, fim, criado_em
		FROM contraturno_inscricao WHERE id = $1 AND excluido_em IS NULL`, id).
		Scan(&i.ID, &i.MatriculaID, &i.AtividadeID, &i.Inicio, &i.Fim, &i.CriadoEm)
	if err == pgx.ErrNoRows {
		return dominio.InscricaoContraturno{}, dominio.NovoErro(dominio.TipoNaoEncontrado, "INSCRICAO_NAO_ENCONTRADA", "Inscrição não encontrada.")
	}
	return i, err
}

// EncerrarInscricao encerra logicamente a inscrição.
func (r *Repos) EncerrarInscricao(ctx context.Context, id uuid.UUID, _ uuid.UUID) error {
	_, err := r.ex.Exec(ctx,
		`UPDATE contraturno_inscricao SET excluido_em = now() WHERE id = $1 AND excluido_em IS NULL`, id)
	return err
}

// ParticipantesAtividade devolve os alunos com inscrição ativa na atividade.
// Retorna apenas id, numero e nome (sem contatos, conforme D-30 / ADR-0016).
func (r *Repos) ParticipantesAtividade(ctx context.Context, atividadeID uuid.UUID) ([]dominio.Aluno, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT DISTINCT a.id, a.numero, a.nome
		FROM contraturno_inscricao ci
		JOIN contraturno_matricula cm ON cm.id = ci.matricula_id AND cm.excluido_em IS NULL
		JOIN aluno a ON a.id = cm.aluno_id
		WHERE ci.atividade_id = $1 AND ci.excluido_em IS NULL
		ORDER BY a.numero`, atividadeID)
	if err != nil {
		return nil, fmt.Errorf("participantes atividade: %w", err)
	}
	defer rows.Close()
	var result []dominio.Aluno
	for rows.Next() {
		var a dominio.Aluno
		if err := rows.Scan(&a.ID, &a.Numero, &a.Nome); err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

// --- Encontros ---

// BuscarOuCriarEncontro retorna o encontro de uma atividade numa data, criando-o se não existir.
func (r *Repos) BuscarOuCriarEncontro(ctx context.Context, atividadeID uuid.UUID, data string) (dominio.Encontro, error) {
	var e dominio.Encontro
	err := r.ex.QueryRow(ctx, `
		SELECT id, atividade_id, data FROM contraturno_encontro
		WHERE atividade_id = $1 AND data = $2 AND excluido_em IS NULL`,
		atividadeID, data).Scan(&e.ID, &e.AtividadeID, &e.Data)
	if err == nil {
		return e, nil
	}
	if err != pgx.ErrNoRows {
		return dominio.Encontro{}, fmt.Errorf("buscar encontro: %w", err)
	}
	// Criar
	e.ID = uuid.New()
	e.AtividadeID = atividadeID
	e.Data, _ = time.Parse("2006-01-02", data)
	_, err = r.ex.Exec(ctx, `
		INSERT INTO contraturno_encontro (id, atividade_id, data) VALUES ($1, $2, $3)
		ON CONFLICT (atividade_id, data) DO UPDATE SET excluido_em = NULL
		RETURNING id`, e.ID, atividadeID, data)
	if err != nil {
		return dominio.Encontro{}, fmt.Errorf("criar encontro: %w", err)
	}
	return e, nil
}

// ListarEncontros devolve todos os encontros de uma atividade.
func (r *Repos) ListarEncontros(ctx context.Context, atividadeID uuid.UUID) ([]dominio.Encontro, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT id, atividade_id, data FROM contraturno_encontro
		WHERE atividade_id = $1 AND excluido_em IS NULL ORDER BY data DESC`, atividadeID)
	if err != nil {
		return nil, fmt.Errorf("listar encontros: %w", err)
	}
	defer rows.Close()
	var result []dominio.Encontro
	for rows.Next() {
		var e dominio.Encontro
		if err := rows.Scan(&e.ID, &e.AtividadeID, &e.Data); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

// --- Presença ---

// ListarPresencas devolve as presenças de um encontro.
func (r *Repos) ListarPresencas(ctx context.Context, encontroID uuid.UUID) ([]dominio.PresencaContraturno, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT cp.id, cp.encontro_id, cp.aluno_id, a.nome, a.numero,
		       cp.estado, COALESCE(cp.observacao,''), cp.lancado_por, cp.lancado_em
		FROM contraturno_presenca cp
		JOIN aluno a ON a.id = cp.aluno_id
		WHERE cp.encontro_id = $1
		ORDER BY a.numero`, encontroID)
	if err != nil {
		return nil, fmt.Errorf("listar presenças contraturno: %w", err)
	}
	defer rows.Close()
	var result []dominio.PresencaContraturno
	for rows.Next() {
		var p dominio.PresencaContraturno
		var estado string
		if err := rows.Scan(&p.ID, &p.EncontroID, &p.AlunoID, &p.AlunoNome, &p.AlunoNumero,
			&estado, &p.Observacao, &p.LancadoPor, &p.LancadoEm); err != nil {
			return nil, err
		}
		p.Estado = dominio.EstadoPresencaContraturno(estado)
		result = append(result, p)
	}
	return result, rows.Err()
}

// UpsertPresenca grava ou atualiza a presença de um aluno num encontro.
func (r *Repos) UpsertPresenca(ctx context.Context, p dominio.PresencaContraturno) error {
	_, err := r.ex.Exec(ctx, `
		INSERT INTO contraturno_presenca (id, encontro_id, aluno_id, estado, observacao, lancado_por)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (encontro_id, aluno_id) DO UPDATE
		  SET estado = EXCLUDED.estado,
		      observacao = EXCLUDED.observacao,
		      lancado_por = EXCLUDED.lancado_por,
		      lancado_em = now()`,
		uuid.New(), p.EncontroID, p.AlunoID, string(p.Estado), p.Observacao, p.LancadoPor)
	if err != nil {
		return fmt.Errorf("upsert presença contraturno: %w", err)
	}
	return nil
}
