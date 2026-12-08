package repositorio

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// ErrDisciplinaDuplicada: já existe disciplina com o mesmo nome (sem distinguir maiúsculas).
var ErrDisciplinaDuplicada = dominio.NovoErro(dominio.TipoConflito, "DISCIPLINA_DUPLICADA", "Já existe uma disciplina com este nome.")

var errDisciplinaNaoEncontrada = dominio.NovoErro(dominio.TipoNaoEncontrado, "DISCIPLINA_NAO_ENCONTRADA", "Disciplina não encontrada.")

// Escola lê o registro único da escola (dados institucionais; os critérios de avaliação são do perfil).
func (r *Repos) Escola(ctx context.Context) (dominio.Escola, error) {
	var e dominio.Escola
	var cnpj, endereco *string
	err := r.ex.QueryRow(ctx, `
		SELECT id, nome, cnpj, endereco, permitir_aula_extra
		FROM escola`).Scan(&e.ID, &e.Nome, &cnpj, &endereco, &e.PermitirAulaExtra)
	if err != nil {
		return e, fmt.Errorf("ler escola: %w", err)
	}
	if cnpj != nil {
		e.CNPJ = *cnpj
	}
	if endereco != nil {
		e.Endereco = *endereco
	}
	return e, nil
}

// AtualizarEscola grava os dados institucionais da escola. Os parâmetros de avaliação são do perfil
// de cada ano letivo (M8).
func (r *Repos) AtualizarEscola(ctx context.Context, e dominio.Escola) error {
	_, err := r.ex.Exec(ctx, `
		UPDATE escola SET nome = $1, cnpj = NULLIF($2, ''), endereco = NULLIF($3, ''), permitir_aula_extra = $4`,
		e.Nome, e.CNPJ, e.Endereco, e.PermitirAulaExtra)
	if err != nil {
		return fmt.Errorf("atualizar escola: %w", err)
	}
	return nil
}

// Disciplinas lista o catálogo em ordem.
func (r *Repos) Disciplinas(ctx context.Context, incluirInativas bool) ([]dominio.Disciplina, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT id, nome, area_conhecimento, ordem, ativa FROM disciplina
		WHERE ativa OR $1 ORDER BY ordem, nome`, incluirInativas)
	if err != nil {
		return nil, fmt.Errorf("listar disciplinas: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.Disciplina, error) {
		var d dominio.Disciplina
		err := row.Scan(&d.ID, &d.Nome, &d.AreaConhecimento, &d.Ordem, &d.Ativa)
		return d, err
	})
}

// DisciplinaPorID busca uma disciplina.
func (r *Repos) DisciplinaPorID(ctx context.Context, id uuid.UUID) (dominio.Disciplina, error) {
	var d dominio.Disciplina
	err := r.ex.QueryRow(ctx, `SELECT id, nome, area_conhecimento, ordem, ativa FROM disciplina WHERE id = $1`, id).
		Scan(&d.ID, &d.Nome, &d.AreaConhecimento, &d.Ordem, &d.Ativa)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, errDisciplinaNaoEncontrada
	}
	if err != nil {
		return d, fmt.Errorf("ler disciplina: %w", err)
	}
	return d, nil
}

// SalvarDisciplina insere (ID nulo) ou atualiza uma disciplina e devolve o ID.
func (r *Repos) SalvarDisciplina(ctx context.Context, d dominio.Disciplina) (uuid.UUID, error) {
	var err error
	if d.ID == uuid.Nil {
		err = r.ex.QueryRow(ctx, `
			INSERT INTO disciplina (nome, area_conhecimento, ordem, ativa) VALUES ($1, $2, $3, $4) RETURNING id`,
			d.Nome, d.AreaConhecimento, d.Ordem, d.Ativa).Scan(&d.ID)
	} else {
		_, err = r.ex.Exec(ctx, `
			UPDATE disciplina SET nome = $2, area_conhecimento = $3, ordem = $4, ativa = $5 WHERE id = $1`,
			d.ID, d.Nome, d.AreaConhecimento, d.Ordem, d.Ativa)
	}
	if ehUnicidade(err) {
		return uuid.Nil, ErrDisciplinaDuplicada
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("salvar disciplina: %w", err)
	}
	return d.ID, nil
}

// ConfiguracaoSMTP lê o registro singleton da configuração de e-mail.
func (r *Repos) ConfiguracaoSMTP(ctx context.Context) (dominio.ConfiguracaoSMTP, error) {
	var c dominio.ConfiguracaoSMTP
	err := r.ex.QueryRow(ctx, `
		SELECT habilitado, host, porta, usuario, senha, nome_remetente, email_remetente
		FROM configuracao_smtp`).
		Scan(&c.Habilitado, &c.Host, &c.Porta, &c.Usuario, &c.Senha, &c.NomeRemetente, &c.EmailRemetente)
	if err != nil {
		return c, fmt.Errorf("ler configuracao_smtp: %w", err)
	}
	return c, nil
}

// AtualizarConfiguracaoSMTP grava todos os campos do registro singleton.
func (r *Repos) AtualizarConfiguracaoSMTP(ctx context.Context, c dominio.ConfiguracaoSMTP) error {
	_, err := r.ex.Exec(ctx, `
		UPDATE configuracao_smtp
		SET habilitado      = $1,
		    host            = $2,
		    porta           = $3,
		    usuario         = $4,
		    senha           = $5,
		    nome_remetente  = $6,
		    email_remetente = $7`,
		c.Habilitado, c.Host, c.Porta, c.Usuario, c.Senha, c.NomeRemetente, c.EmailRemetente)
	if err != nil {
		return fmt.Errorf("atualizar configuracao_smtp: %w", err)
	}
	return nil
}
