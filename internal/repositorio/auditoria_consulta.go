package repositorio

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

const colunasLinha = `a.id, a.cadeia, a.ocorrido_em, a.usuario_id, u.nome, u.ativo, a.dispositivo, a.ip,
	a.navegador, a.tela, a.acao, a.entidade, a.entidade_id, COALESCE(cardinality(a.alunos_ids), 0),
	(a.valor_anterior IS NOT NULL OR a.valor_novo IS NOT NULL), a.sequencia, a.chave, a.selada_em`

// condicoesAuditoria monta o WHERE da listagem. Só fragmentos fixos entram no texto: todo
// valor externo vai por parâmetro ($n).
func condicoesAuditoria(f dominio.FiltroAuditoria) (string, []any) {
	var cond []string
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	if !f.De.IsZero() {
		cond = append(cond, "a.ocorrido_em >= "+arg(f.De.UTC()))
	}
	if !f.Ate.IsZero() {
		cond = append(cond, "a.ocorrido_em < "+arg(f.Ate.UTC()))
	}
	if f.UsuarioID != nil {
		cond = append(cond, "a.usuario_id = "+arg(*f.UsuarioID))
	}
	if f.Tela != "" {
		cond = append(cond, "a.tela = "+arg(f.Tela))
	}
	if f.Acao != "" {
		cond = append(cond, "a.acao = "+arg(string(f.Acao)))
	}
	if f.Entidade != "" {
		cond = append(cond, "a.entidade = "+arg(f.Entidade))
	}
	if f.EntidadeID != nil {
		cond = append(cond, "a.entidade_id = "+arg(*f.EntidadeID))
	}
	if f.AlunoID != nil {
		p := arg(*f.AlunoID)
		cond = append(cond, "(a.alunos_ids @> ARRAY["+p+"::uuid] OR (a.entidade = 'aluno' AND a.entidade_id = "+p+"::uuid))")
	}
	if f.Dispositivo != nil {
		cond = append(cond, "a.dispositivo = "+arg(*f.Dispositivo))
	}
	if len(cond) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(cond, " AND "), args
}

// ListarAuditoria devolve uma página dos registros, do mais recente ao mais antigo
// (ocorrido_em DESC, id DESC), e o total que satisfaz os filtros (ADR-0013). pagina começa em 1.
// Os valores anterior e novo não vêm na listagem (só TemEstados).
func (r *Repos) ListarAuditoria(ctx context.Context, f dominio.FiltroAuditoria, pagina, tamanho int) ([]dominio.LinhaAuditoria, int, error) {
	if pagina < 1 {
		pagina = 1
	}
	if tamanho < 1 {
		tamanho = 25
	}
	tamanho = min(tamanho, 100) // teto da ADR-0013
	onde, args := condicoesAuditoria(f)
	var total int
	if err := r.ex.QueryRow(ctx, `SELECT count(*) FROM auditoria a`+onde, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("contar auditoria: %w", err)
	}
	n := len(args)
	args = append(args, tamanho, (pagina-1)*tamanho)
	rows, err := r.ex.Query(ctx,
		`SELECT `+colunasLinha+` FROM auditoria a LEFT JOIN usuario u ON u.id = a.usuario_id`+onde+
			` ORDER BY a.ocorrido_em DESC, a.id DESC LIMIT $`+strconv.Itoa(n+1)+` OFFSET $`+strconv.Itoa(n+2), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("listar auditoria: %w", err)
	}
	defer rows.Close()
	var out []dominio.LinhaAuditoria
	for rows.Next() {
		l, err := lerLinha(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("listar auditoria: %w", err)
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("listar auditoria: %w", err)
	}
	return out, total, nil
}

// ExportarAuditoria entrega, em streaming e na mesma ordem da listagem, todos os registros
// que satisfazem os filtros, com os valores e os ids de aluno (exportação, contrato 8.5).
func (r *Repos) ExportarAuditoria(ctx context.Context, f dominio.FiltroAuditoria, fn func(dominio.LinhaAuditoria) error) error {
	onde, args := condicoesAuditoria(f)
	rows, err := r.ex.Query(ctx,
		`SELECT `+colunasLinha+`, a.alunos_ids, a.valor_anterior, a.valor_novo
		   FROM auditoria a LEFT JOIN usuario u ON u.id = a.usuario_id`+onde+
			` ORDER BY a.ocorrido_em DESC, a.id DESC`, args...)
	if err != nil {
		return fmt.Errorf("exportar auditoria: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		l, err := lerLinhaDetalhe(rows)
		if err != nil {
			return fmt.Errorf("exportar auditoria: %w", err)
		}
		if err := fn(l); err != nil {
			return err
		}
	}
	return rows.Err()
}

// ObterAuditoria devolve o detalhe de um registro (com valores e ids de aluno), ou
// dominio.ErrNaoEncontrado. A chave primária começa por cadeia e hora, então a busca só
// por id percorre as partições; é aceitável no volume de uma escola.
func (r *Repos) ObterAuditoria(ctx context.Context, id uuid.UUID) (dominio.LinhaAuditoria, error) {
	row := r.ex.QueryRow(ctx,
		`SELECT `+colunasLinha+`, a.alunos_ids, a.valor_anterior, a.valor_novo
		   FROM auditoria a LEFT JOIN usuario u ON u.id = a.usuario_id WHERE a.id = $1`, id)
	l, err := lerLinhaDetalhe(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return l, fmt.Errorf("registro de auditoria: %w", dominio.ErrNaoEncontrado)
	}
	if err != nil {
		return l, fmt.Errorf("obter auditoria: %w", err)
	}
	return l, nil
}

type destinoLinha struct {
	l                   *dominio.LinhaAuditoria
	cadeia, acao        string
	nome                *string
	ativo               *bool
	ip                  *netip.Prefix
	navegador, entidade *string
	selada              *time.Time
	n                   int
}

func (d *destinoLinha) alvos() []any {
	return []any{&d.l.ID, &d.cadeia, &d.l.OcorridoEm, &d.l.UsuarioID, &d.nome, &d.ativo, &d.l.Dispositivo, &d.ip,
		&d.navegador, &d.l.Tela, &d.acao, &d.entidade, &d.l.EntidadeID, &d.n, &d.l.TemEstados, &d.l.Sequencia,
		&d.l.Chave, &d.selada}
}

func (d *destinoLinha) concluir() {
	l := d.l
	l.Cadeia = dominio.Cadeia(d.cadeia)
	l.OcorridoEm = l.OcorridoEm.UTC()
	l.Acao = dominio.AcaoAuditoria(d.acao)
	if d.nome != nil {
		l.UsuarioNome = *d.nome
	}
	if d.ativo != nil {
		l.UsuarioAtivo = *d.ativo
	}
	l.IP = ipDeInet(d.ip)
	if d.navegador != nil {
		l.Navegador = *d.navegador
	}
	if d.entidade != nil {
		l.Entidade = *d.entidade
	}
	l.QuantidadeAlunos = d.n
	if d.selada != nil {
		u := d.selada.UTC()
		l.SeladaEm = &u
	}
}

func lerLinha(row pgx.Row) (dominio.LinhaAuditoria, error) {
	var l dominio.LinhaAuditoria
	d := destinoLinha{l: &l}
	if err := row.Scan(d.alvos()...); err != nil {
		return l, err
	}
	d.concluir()
	return l, nil
}

func lerLinhaDetalhe(row pgx.Row) (dominio.LinhaAuditoria, error) {
	var l dominio.LinhaAuditoria
	d := destinoLinha{l: &l}
	var alunos []uuid.UUID
	var ant, nov []byte
	if err := row.Scan(append(d.alvos(), &alunos, &ant, &nov)...); err != nil {
		return l, err
	}
	d.concluir()
	if len(alunos) > 0 {
		l.AlunosIDs = alunos
	}
	l.ValorAnterior, l.ValorNovo = ant, nov
	return l, nil
}
