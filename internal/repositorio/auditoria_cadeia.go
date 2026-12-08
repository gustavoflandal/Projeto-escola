package repositorio

import (
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// Chaves da trava consultiva do selador. A segunda chave é o hash do esquema corrente: em
// produção há um só esquema; nos testes, cada teste tem o seu e as travas não se atrapalham
// (a trava consultiva vale para o banco inteiro, não para o esquema).
const (
	travaSeladorClasse    int32 = 0x414C4331 // "ALC1"
	travaManutencaoClasse int32 = 0x414C4332 // "ALC2"
	colunasLeitura              = `id, cadeia, ocorrido_em, usuario_id, dispositivo, ip, navegador, tela, acao,
		entidade, entidade_id, alunos_ids, valor_anterior, valor_novo, mac_origem, sequencia, chave, selada_em`
)

// iniciador é satisfeito pelo pool (nova transação) e pela transação (ponto de salvamento).
type iniciador interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// emTx executa fn numa transação, ou num ponto de salvamento se já estiver em uma.
func (r *Repos) emTx(ctx context.Context, fn func(t *Repos) error) error {
	ini, ok := r.ex.(iniciador)
	if !ok {
		return errors.New("executor sem suporte a transação")
	}
	tx, err := ini.Begin(ctx)
	if err != nil {
		return fmt.Errorf("iniciar transação: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(&Repos{ex: tx}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("confirmar transação: %w", err)
	}
	return nil
}

// travaSelador tenta obter a trava do selador até o fim da transação.
func (r *Repos) travaSelador(ctx context.Context) (bool, error) {
	var ok bool
	err := r.ex.QueryRow(ctx,
		`SELECT pg_try_advisory_xact_lock($1, hashtext(current_schema()))`, travaSeladorClasse).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("trava do selador: %w", err)
	}
	return ok, nil
}

// lerRegistroSelado lê uma linha com colunasLeitura. Os valores jsonb voltam como
// json.RawMessage (nil quando SQL NULL) e o IP como o texto assinado (Addr, sem máscara).
func lerRegistroSelado(row pgx.Row) (dominio.RegistroSelado, error) {
	var (
		reg                dominio.RegistroSelado
		cadeia, acao, tela string
		ip                 *netip.Prefix
		navegador, entid   *string
		alunos             []uuid.UUID
		ant, nov, mac      []byte
		seq                *int64
		chave              []byte
		selada             *time.Time
	)
	if err := row.Scan(&reg.ID, &cadeia, &reg.OcorridoEm, &reg.UsuarioID, &reg.Dispositivo, &ip, &navegador,
		&tela, &acao, &entid, &reg.EntidadeID, &alunos, &ant, &nov, &mac, &seq, &chave, &selada); err != nil {
		return reg, err
	}
	reg.Cadeia = dominio.Cadeia(cadeia)
	reg.OcorridoEm = reg.OcorridoEm.UTC()
	reg.IP = ipDeInet(ip)
	if navegador != nil {
		reg.Navegador = *navegador
	}
	reg.Tela = tela
	reg.Acao = dominio.AcaoAuditoria(acao)
	if entid != nil {
		reg.Entidade = *entid
	}
	if len(alunos) > 0 {
		reg.AlunosIDs = alunos
	}
	if ant != nil {
		reg.ValorAnterior = json.RawMessage(ant)
	}
	if nov != nil {
		reg.ValorNovo = json.RawMessage(nov)
	}
	reg.MACOrigem = mac
	if seq != nil {
		reg.Sequencia = *seq
	}
	reg.Chave = chave
	if selada != nil {
		reg.SeladaEm = selada.UTC()
	}
	return reg, nil
}

// LerCabeca devolve o estado da cadeia, ou nil se o selador ainda não a criou.
func (r *Repos) LerCabeca(ctx context.Context, c dominio.Cadeia) (*dominio.CabecaCadeia, error) {
	return r.lerCabeca(ctx, c, "")
}

func (r *Repos) lerCabeca(ctx context.Context, c dominio.Cadeia, bloqueio string) (*dominio.CabecaCadeia, error) {
	var cab dominio.CabecaCadeia
	var cadeia string
	err := r.ex.QueryRow(ctx,
		`SELECT cadeia, ultima_sequencia, ultima_chave, id_segredo, atualizada_em
		   FROM auditoria_cadeia WHERE cadeia = $1 `+bloqueio, string(c)).
		Scan(&cadeia, &cab.UltimaSequencia, &cab.UltimaChave, &cab.IDSegredo, &cab.AtualizadaEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler cabeça da cadeia: %w", err)
	}
	cab.Cadeia = dominio.Cadeia(cadeia)
	cab.AtualizadaEm = cab.AtualizadaEm.UTC()
	return &cab, nil
}

// SelarPendentes sela até limite registros ainda sem selo da cadeia c, numa transação, sob a
// trava consultiva do selador (contrato 7.2). Devolve a quantidade selada e se a trava foi
// obtida (false: outro selador está ativo e nada foi feito).
//
// Ordem: a gênese primeiro (quando pendente), depois (ocorrido_em, id). Para cada registro,
// selar recebe a cabeça corrente (UltimaSequencia 0 e UltimaChave nula se a cadeia não existe)
// e o registro, e devolve o Selo; a sequência é UltimaSequencia + 1. Se selar falhar, a
// transação inteira é desfeita. idSegredo só é gravado quando a cabeça é criada.
func (r *Repos) SelarPendentes(ctx context.Context, c dominio.Cadeia, limite int, idSegredo []byte,
	agora time.Time, selar func(cabeca dominio.CabecaCadeia, reg dominio.RegistroAuditoria) (dominio.Selo, error),
) (int, bool, error) {
	var selados int
	var obteve bool
	err := r.emTx(ctx, func(t *Repos) error {
		ok, err := t.travaSelador(ctx)
		if err != nil || !ok {
			return err
		}
		obteve = true
		cab, err := t.lerCabeca(ctx, c, "FOR UPDATE")
		if err != nil {
			return err
		}
		// Falha fechada sob a trava (e não antes dela): a cabeça e o segredo não mudam entre a
		// conferência e a selagem.
		if cab == nil {
			existe, err := t.ExisteSelado(ctx, c)
			if err != nil {
				return err
			}
			if existe {
				return dominio.ErrCabecaAusente
			}
			cab = &dominio.CabecaCadeia{Cadeia: c, IDSegredo: idSegredo}
		} else if !hmac.Equal(cab.IDSegredo, idSegredo) {
			return dominio.ErrSegredoDiferente
		}
		pendentes, err := t.lerPendentes(ctx, c, limite)
		if err != nil {
			return err
		}
		sel := agora.UTC().Truncate(time.Microsecond)
		for _, reg := range pendentes {
			selo, err := selar(*cab, reg.RegistroAuditoria)
			if err != nil {
				return fmt.Errorf("calcular selo: %w", err)
			}
			if len(selo.Chave) != 32 {
				return errors.New("selo com chave de tamanho inválido")
			}
			seq := cab.UltimaSequencia + 1
			var mac []byte
			if len(selo.MACOrigem) > 0 {
				mac = selo.MACOrigem
			}
			tag, err := t.ex.Exec(ctx,
				`UPDATE auditoria SET sequencia = $4, chave = $5, selada_em = $6, mac_origem = COALESCE(mac_origem, $7)
				  WHERE cadeia = $1 AND ocorrido_em = $2 AND id = $3 AND selada_em IS NULL`,
				string(c), reg.OcorridoEm, reg.ID, seq, selo.Chave, sel, mac)
			if err != nil {
				return fmt.Errorf("selar registro: %w", err)
			}
			if tag.RowsAffected() != 1 {
				return errors.New("selar registro: linha não encontrada ou já selada")
			}
			cab.UltimaSequencia, cab.UltimaChave = seq, selo.Chave
			selados++
		}
		if selados == 0 {
			return nil
		}
		_, err = t.ex.Exec(ctx,
			`INSERT INTO auditoria_cadeia (cadeia, ultima_sequencia, ultima_chave, id_segredo, atualizada_em)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (cadeia) DO UPDATE
			   SET ultima_sequencia = EXCLUDED.ultima_sequencia, ultima_chave = EXCLUDED.ultima_chave,
			       atualizada_em = EXCLUDED.atualizada_em`,
			string(c), cab.UltimaSequencia, cab.UltimaChave, cab.IDSegredo, sel)
		if err != nil {
			return fmt.Errorf("atualizar cabeça da cadeia: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, obteve, err
	}
	return selados, obteve, nil
}

func (r *Repos) lerPendentes(ctx context.Context, c dominio.Cadeia, limite int) ([]dominio.RegistroSelado, error) {
	rows, err := r.ex.Query(ctx,
		`SELECT `+colunasLeitura+`
		   FROM auditoria WHERE cadeia = $1 AND selada_em IS NULL
		  ORDER BY (acao = 'genese') DESC, ocorrido_em, id
		  LIMIT $2`, string(c), limite)
	if err != nil {
		return nil, fmt.Errorf("ler pendentes de selagem: %w", err)
	}
	defer rows.Close()
	var out []dominio.RegistroSelado
	for rows.Next() {
		reg, err := lerRegistroSelado(rows)
		if err != nil {
			return nil, fmt.Errorf("ler pendente de selagem: %w", err)
		}
		out = append(out, reg)
	}
	return out, rows.Err()
}

// PercorrerCadeia entrega, em ordem de sequência, os registros selados da cadeia, em
// streaming (uma única consulta; nada é acumulado em memória). A ordem de desempate
// (ocorrido_em, id) mantém estável a leitura de sequências duplicadas, que a verificação
// precisa enxergar. fn não deve usar o mesmo executor enquanto o percurso estiver aberto
// (use o pool, não uma transação).
func (r *Repos) PercorrerCadeia(ctx context.Context, c dominio.Cadeia, fn func(dominio.RegistroSelado) error) error {
	rows, err := r.ex.Query(ctx,
		`SELECT `+colunasLeitura+`
		   FROM auditoria WHERE cadeia = $1 AND sequencia IS NOT NULL
		  ORDER BY sequencia, ocorrido_em, id`, string(c))
	if err != nil {
		return fmt.Errorf("percorrer cadeia: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		reg, err := lerRegistroSelado(rows)
		if err != nil {
			return fmt.Errorf("percorrer cadeia: %w", err)
		}
		if err := fn(reg); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("percorrer cadeia: %w", err)
	}
	return nil
}

// ListarCortes devolve os registros de "corte" selados da cadeia permanente, em ordem de
// sequência: a verificação da cadeia de acesso só aceita buracos descritos por eles.
func (r *Repos) ListarCortes(ctx context.Context) ([]dominio.RegistroSelado, error) {
	rows, err := r.ex.Query(ctx,
		`SELECT `+colunasLeitura+`
		   FROM auditoria WHERE cadeia = 'permanente' AND acao = 'corte' AND sequencia IS NOT NULL
		  ORDER BY sequencia`)
	if err != nil {
		return nil, fmt.Errorf("listar cortes: %w", err)
	}
	defer rows.Close()
	var out []dominio.RegistroSelado
	for rows.Next() {
		reg, err := lerRegistroSelado(rows)
		if err != nil {
			return nil, fmt.Errorf("listar cortes: %w", err)
		}
		out = append(out, reg)
	}
	return out, rows.Err()
}

// ContarPendentes informa quantos registros da cadeia esperam selagem e o mais antigo deles.
func (r *Repos) ContarPendentes(ctx context.Context, c dominio.Cadeia) (int64, *time.Time, error) {
	var n int64
	var antigo *time.Time
	err := r.ex.QueryRow(ctx,
		`SELECT count(*), min(ocorrido_em) FROM auditoria WHERE cadeia = $1 AND selada_em IS NULL`,
		string(c)).Scan(&n, &antigo)
	if err != nil {
		return 0, nil, fmt.Errorf("contar pendentes: %w", err)
	}
	if antigo != nil {
		u := antigo.UTC()
		antigo = &u
	}
	return n, antigo, nil
}

// ContarNaParticaoPadrao informa quantos registros da cadeia caíram na partição padrão.
func (r *Repos) ContarNaParticaoPadrao(ctx context.Context, c dominio.Cadeia) (int64, error) {
	var sql string
	switch c {
	case dominio.CadeiaPermanente:
		sql = `SELECT count(*) FROM auditoria_permanente_padrao`
	case dominio.CadeiaAcesso:
		sql = `SELECT count(*) FROM auditoria_acesso_padrao`
	default:
		return 0, fmt.Errorf("cadeia desconhecida %q", c)
	}
	var n int64
	if err := r.ex.QueryRow(ctx, sql).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar partição padrão: %w", err)
	}
	return n, nil
}

// ResumoLegado recalcula, com a mesma fórmula da migração 000015, a quantidade e o SHA-256
// (hex) da lista de ids dos registros legados (tela 'legado'), para conferir com a gênese.
func (r *Repos) ResumoLegado(ctx context.Context) (int64, string, error) {
	var n int64
	var resumo string
	err := r.ex.QueryRow(ctx,
		`SELECT count(*),
		        encode(sha256(convert_to(COALESCE(string_agg(id::text, ',' ORDER BY ocorrido_em, id), ''), 'UTF8')), 'hex')
		   FROM auditoria WHERE cadeia = 'permanente' AND tela = 'legado'`).Scan(&n, &resumo)
	if err != nil {
		return 0, "", fmt.Errorf("resumo do legado: %w", err)
	}
	return n, resumo, nil
}

// LerGenese devolve o registro de gênese da cadeia (selado ou não), ou nil se não existir.
// O selador a usa para conferir o resumo do legado antes da primeira selagem (contrato 3.4).
func (r *Repos) LerGenese(ctx context.Context, c dominio.Cadeia) (*dominio.RegistroSelado, error) {
	reg, err := lerRegistroSelado(r.ex.QueryRow(ctx,
		`SELECT `+colunasLeitura+`
		   FROM auditoria WHERE cadeia = $1 AND acao = 'genese'
		  ORDER BY ocorrido_em, id LIMIT 1`, string(c)))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler gênese da cadeia: %w", err)
	}
	return &reg, nil
}

type iniciadorComOpcoes interface {
	BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error)
}

// EmInstantaneo executa fn sobre um instantâneo único do banco (REPEATABLE READ, somente leitura):
// cabeça, cortes, contagens e o percurso em streaming enxergam o mesmo estado, mesmo com o selador
// gravando em paralelo. Dentro de uma transação já aberta, usa a própria transação.
func (r *Repos) EmInstantaneo(ctx context.Context, fn func(dominio.LeitorCadeia) error) error {
	ini, ok := r.ex.(iniciadorComOpcoes)
	if !ok {
		return fn(r)
	}
	tx, err := ini.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return fmt.Errorf("iniciar instantâneo da auditoria: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	return fn(&Repos{ex: tx})
}

// ExisteSelado informa se a cadeia já tem algum registro selado (o selador falha fechado se a
// linha de auditoria_cadeia sumiu e ainda há registros selados).
func (r *Repos) ExisteSelado(ctx context.Context, c dominio.Cadeia) (bool, error) {
	var ok bool
	err := r.ex.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM auditoria WHERE cadeia = $1 AND sequencia IS NOT NULL)`, string(c)).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("conferir registros selados: %w", err)
	}
	return ok, nil
}
