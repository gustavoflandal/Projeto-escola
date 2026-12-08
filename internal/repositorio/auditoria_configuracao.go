package repositorio

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// LerCelulasAuditoria devolve as células da matriz que a administração alterou.
func (r *Repos) LerCelulasAuditoria(ctx context.Context) ([]dominio.CelulaAuditoria, error) {
	rows, err := r.ex.Query(ctx,
		`SELECT tela, acao, ligado, alterado_por, alterado_em FROM auditoria_configuracao ORDER BY tela, acao`)
	if err != nil {
		return nil, fmt.Errorf("ler configuração da auditoria: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.CelulaAuditoria, error) {
		var c dominio.CelulaAuditoria
		var acao string
		err := row.Scan(&c.Tela, &acao, &c.Ligado, &c.AlteradoPor, &c.AlteradoEm)
		c.Acao = dominio.AcaoAuditoria(acao)
		c.AlteradoEm = c.AlteradoEm.UTC()
		return c, err
	})
}

// SubstituirCelulasAuditoria troca, por inteiro, as células alteradas. Chamada dentro da
// transação do PUT, que também grava a auditoria da mudança.
func (r *Repos) SubstituirCelulasAuditoria(ctx context.Context, celulas []dominio.CelulaAuditoria) error {
	if _, err := r.ex.Exec(ctx, `DELETE FROM auditoria_configuracao`); err != nil {
		return fmt.Errorf("limpar configuração da auditoria: %w", err)
	}
	for _, c := range celulas {
		if _, err := r.ex.Exec(ctx,
			`INSERT INTO auditoria_configuracao (tela, acao, ligado, alterado_por, alterado_em) VALUES ($1, $2, $3, $4, $5)`,
			c.Tela, string(c.Acao), c.Ligado, c.AlteradoPor, c.AlteradoEm); err != nil {
			return fmt.Errorf("gravar célula da auditoria: %w", err)
		}
	}
	return nil
}

// LerParametrosAuditoria devolve a linha única de parâmetros, com o nome de quem a alterou.
func (r *Repos) LerParametrosAuditoria(ctx context.Context) (dominio.ParametrosAuditoria, error) {
	var p dominio.ParametrosAuditoria
	var nome *string
	var meses int16
	var em *time.Time
	err := r.ex.QueryRow(ctx,
		`SELECT p.retencao_acesso_meses, p.versao, p.alterado_por, u.nome, p.alterado_em
		   FROM auditoria_parametros p LEFT JOIN usuario u ON u.id = p.alterado_por`).
		Scan(&meses, &p.Versao, &p.AlteradoPor, &nome, &em)
	if err != nil {
		return p, fmt.Errorf("ler parâmetros da auditoria: %w", err)
	}
	p.RetencaoAcessoMeses = int(meses)
	if nome != nil {
		p.AlteradoPorNome = *nome
	}
	if em != nil {
		u := em.UTC()
		p.AlteradoEm = &u
	}
	return p, nil
}

// AtualizarParametrosAuditoria grava a retenção e incrementa a versão, só se a versão atual for
// versaoEsperada (concorrência otimista); senão devolve ErrConfiguracaoDesatualizada. Devolve a
// nova versão.
func (r *Repos) AtualizarParametrosAuditoria(ctx context.Context, meses, versaoEsperada int, usuario uuid.UUID, agora time.Time) (int, error) {
	var nova int
	err := r.ex.QueryRow(ctx,
		`UPDATE auditoria_parametros SET retencao_acesso_meses = $1, versao = versao + 1, alterado_por = $2, alterado_em = $3
		  WHERE unica AND versao = $4 RETURNING versao`, meses, usuario, agora.UTC(), versaoEsperada).Scan(&nova)
	if err == pgx.ErrNoRows {
		return 0, dominio.ErrConfiguracaoDesatualizada
	}
	if err != nil {
		return 0, fmt.Errorf("atualizar parâmetros da auditoria: %w", err)
	}
	return nova, nil
}

// NomesDeAlunos resolve nomes por id, na leitura (a trilha guarda só ids, LGPD). Ids que não
// existem mais ficam fora do mapa.
func (r *Repos) NomesDeAlunos(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.ex.Query(ctx, `SELECT id, nome FROM aluno WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, fmt.Errorf("ler nomes de alunos: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var nome string
		if err := rows.Scan(&id, &nome); err != nil {
			return nil, fmt.Errorf("ler nomes de alunos: %w", err)
		}
		out[id] = nome
	}
	return out, rows.Err()
}
