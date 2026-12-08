package repositorio

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"alcance/internal/dominio"
)

// Manutenção de partições e corte por retenção (contrato M7b, seções 3.3, 7.5 e 7.6).
//
// Esta é a única montagem de SQL do motor: DDL (CREATE/ALTER/DROP) não aceita parâmetros.
// Os nomes saem de datas calculadas e de uma lista fechada de cadeias, nunca de entrada de
// usuário, e passam por pgx.Identifier.Sanitize; os limites são literais gerados de time.Time.

var cadeiasComParticao = []dominio.Cadeia{dominio.CadeiaPermanente, dominio.CadeiaAcesso}

var reParticaoMensal = regexp.MustCompile(`^auditoria_acesso_(\d{4})_(\d{2})$`)

// InicioDoMes devolve o primeiro instante do mês (UTC) de t.
func InicioDoMes(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// NomeParticao é o nome da partição mensal da cadeia: auditoria_<cadeia>_AAAA_MM.
func NomeParticao(c dominio.Cadeia, mes time.Time) string {
	return "auditoria_" + string(c) + "_" + InicioDoMes(mes).Format("2006_01")
}

func ident(nome string) string { return pgx.Identifier{nome}.Sanitize() }

func literalTempo(t time.Time) string {
	return "'" + t.UTC().Format("2006-01-02 15:04:05-07") + "'"
}

func (r *Repos) criarGatilhoTruncate(ctx context.Context, tabela string) error {
	_, err := r.ex.Exec(ctx, `CREATE TRIGGER tg_auditoria_sem_truncate BEFORE TRUNCATE ON `+ident(tabela)+
		` FOR EACH STATEMENT EXECUTE FUNCTION auditoria_protegida()`)
	if err != nil {
		return fmt.Errorf("criar gatilho de truncate em %s: %w", tabela, err)
	}
	return nil
}

func (r *Repos) existeTabela(ctx context.Context, nome string) (bool, error) {
	var ok bool
	if err := r.ex.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, ident(nome)).Scan(&ok); err != nil {
		return false, fmt.Errorf("conferir tabela %s: %w", nome, err)
	}
	return ok, nil
}

// GarantirParticoes cria, para as duas cadeias, as partições mensais (UTC) dos meses
// informados que ainda não existem, com o gatilho de TRUNCATE. Antes do CREATE ... PARTITION OF,
// move para a partição nova as linhas que caíram na partição padrão daquele mês (senão o
// CREATE falha). Roda numa transação, sob uma trava consultiva de manutenção.
func (r *Repos) GarantirParticoes(ctx context.Context, meses []time.Time) error {
	unicos := map[time.Time]bool{}
	var lista []time.Time
	for _, m := range meses {
		ini := InicioDoMes(m)
		if !unicos[ini] {
			unicos[ini] = true
			lista = append(lista, ini)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Before(lista[j]) })
	return r.emTx(ctx, func(t *Repos) error {
		if _, err := t.ex.Exec(ctx, `SELECT pg_advisory_xact_lock($1, hashtext(current_schema()))`,
			travaManutencaoClasse); err != nil {
			return fmt.Errorf("trava de manutenção: %w", err)
		}
		for _, c := range cadeiasComParticao {
			for _, mes := range lista {
				if err := t.garantirParticao(ctx, c, mes); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *Repos) garantirParticao(ctx context.Context, c dominio.Cadeia, mes time.Time) error {
	nome := NomeParticao(c, mes)
	existe, err := r.existeTabela(ctx, nome)
	if err != nil || existe {
		return err
	}
	mae := "auditoria_" + string(c)
	padrao := mae + "_padrao"
	de, ate := mes, mes.AddDate(0, 1, 0)

	var naPadrao int
	if err := r.ex.QueryRow(ctx, `SELECT count(*) FROM `+ident(padrao)+` WHERE ocorrido_em >= $1 AND ocorrido_em < $2`,
		de, ate).Scan(&naPadrao); err != nil {
		return fmt.Errorf("contar linhas da partição padrão: %w", err)
	}
	if naPadrao == 0 {
		return r.criarFolha(ctx, mae, nome, de, ate)
	}

	// Há linhas do mês na partição padrão: o CREATE falharia. A partição padrão é
	// desanexada, uma nova e vazia toma o lugar, a folha é criada e as linhas voltam pela tabela
	// mãe (que as distribui). A tabela velha é então descartada (DROP não dispara o gatilho de
	// linha, e nenhuma linha se perde: todas foram reinseridas).
	velha := padrao + "_movendo"
	passos := []string{
		`ALTER TABLE ` + ident(mae) + ` DETACH PARTITION ` + ident(padrao),
		`ALTER TABLE ` + ident(padrao) + ` RENAME TO ` + ident(velha),
		`CREATE TABLE ` + ident(padrao) + ` PARTITION OF ` + ident(mae) + ` DEFAULT`,
	}
	for _, sql := range passos {
		if _, err := r.ex.Exec(ctx, sql); err != nil {
			return fmt.Errorf("mover linhas da partição padrão: %w", err)
		}
	}
	if err := r.criarGatilhoTruncate(ctx, padrao); err != nil {
		return err
	}
	if err := r.criarFolha(ctx, mae, nome, de, ate); err != nil {
		return err
	}
	cols := strings.Join(colunasLeituraSemApelido, ", ")
	if _, err := r.ex.Exec(ctx, `INSERT INTO auditoria (`+cols+`) SELECT `+cols+` FROM `+ident(velha)); err != nil {
		return fmt.Errorf("reinserir linhas da partição padrão: %w", err)
	}
	if _, err := r.ex.Exec(ctx, `DROP TABLE `+ident(velha)); err != nil {
		return fmt.Errorf("descartar partição padrão antiga: %w", err)
	}
	return nil
}

var colunasLeituraSemApelido = []string{"id", "cadeia", "ocorrido_em", "usuario_id", "dispositivo", "ip", "navegador",
	"tela", "acao", "entidade", "entidade_id", "alunos_ids", "valor_anterior", "valor_novo", "mac_origem",
	"sequencia", "chave", "selada_em"}

func (r *Repos) criarFolha(ctx context.Context, mae, nome string, de, ate time.Time) error {
	if _, err := r.ex.Exec(ctx, `CREATE TABLE `+ident(nome)+` PARTITION OF `+ident(mae)+
		` FOR VALUES FROM (`+literalTempo(de)+`) TO (`+literalTempo(ate)+`)`); err != nil {
		return fmt.Errorf("criar partição %s: %w", nome, err)
	}
	return r.criarGatilhoTruncate(ctx, nome)
}

// CortarParticoesAcesso remove as partições mensais inteiras da cadeia de acesso anteriores a
// limite (contrato 7.5). Sob a trava do selador e numa transação:
//  1. lista as partições vencidas e adia tudo se alguma tiver registro sem selo;
//  2. agrupa as sequências delas em faixas contíguas e chama montar com essa descrição;
//  3. grava o registro devolvido (que deve ser acao "corte" na cadeia permanente);
//  4. desanexa e descarta as partições.
//
// O registro de corte nasce na mesma transação: ou o corte e a remoção acontecem juntos, ou
// nenhum dos dois.
func (r *Repos) CortarParticoesAcesso(ctx context.Context, limite time.Time,
	montar func(dominio.InfoCorte) (dominio.RegistroAuditoria, error),
) (dominio.ResultadoCorte, error) {
	var res dominio.ResultadoCorte
	err := r.emTx(ctx, func(t *Repos) error {
		if _, err := t.ex.Exec(ctx, `SELECT set_config('lock_timeout', $1, true)`, fmt.Sprintf("%dms", PrazoLockCorte.Milliseconds())); err != nil {
			return fmt.Errorf("definir lock_timeout: %w", err)
		}
		ok, err := t.travaSelador(ctx)
		if err != nil {
			return err
		}
		if !ok {
			res.OcupadoOuAdiado = true
			return nil
		}
		nomes, err := t.particoesVencidas(ctx, limite)
		if err != nil || len(nomes) == 0 {
			return err
		}
		pend, err := t.pendentesEm(ctx, nomes)
		if err != nil || pend > 0 {
			res.OcupadoOuAdiado = pend > 0
			return err
		}
		// Obtém os locks de DETACH/DROP já agora (sob lock_timeout) e confere de novo: um registro
		// de acesso atrasado pode ter entrado entre a primeira conferência e o lock.
		for _, nome := range nomes {
			if _, err := t.ex.Exec(ctx, `LOCK TABLE `+ident(nome)+` IN ACCESS EXCLUSIVE MODE`); err != nil {
				return fmt.Errorf("travar partição %s: %w", nome, err)
			}
		}
		if pend, err = t.pendentesEm(ctx, nomes); err != nil || pend > 0 {
			res.OcupadoOuAdiado = pend > 0
			return err
		}
		faixas, total, err := t.faixasDe(ctx, nomes)
		if err != nil {
			return err
		}
		info := dominio.InfoCorte{Particoes: nomes, Faixas: faixas, Quantidade: total, Limite: limite.UTC()}
		reg, err := montar(info)
		if err != nil {
			return fmt.Errorf("montar registro de corte: %w", err)
		}
		if reg.Cadeia != dominio.CadeiaPermanente || reg.Acao != dominio.AcaoCorte {
			return errors.New("o registro de corte deve ser da cadeia permanente com ação corte")
		}
		if err := t.RegistrarAuditoria(ctx, reg); err != nil {
			return err
		}
		for _, nome := range nomes {
			if _, err := t.ex.Exec(ctx, `ALTER TABLE auditoria_acesso DETACH PARTITION `+ident(nome)); err != nil {
				return fmt.Errorf("desanexar partição %s: %w", nome, err)
			}
			if _, err := t.ex.Exec(ctx, `DROP TABLE `+ident(nome)); err != nil {
				return fmt.Errorf("descartar partição %s: %w", nome, err)
			}
		}
		res.Info = &info
		return nil
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "55P03" { // lock_not_available: adia, sem erro fatal
			return dominio.ResultadoCorte{OcupadoOuAdiado: true}, nil
		}
		return dominio.ResultadoCorte{}, err
	}
	return res, nil
}

// particoesVencidas lista as partições mensais da cadeia de acesso cujo mês termina até limite.
func (r *Repos) particoesVencidas(ctx context.Context, limite time.Time) ([]string, error) {
	rows, err := r.ex.Query(ctx,
		`SELECT c.relname FROM pg_inherits i JOIN pg_class c ON c.oid = i.inhrelid
		  WHERE i.inhparent = to_regclass('auditoria_acesso') ORDER BY c.relname`)
	if err != nil {
		return nil, fmt.Errorf("listar partições de acesso: %w", err)
	}
	defer rows.Close()
	var nomes []string
	for rows.Next() {
		var nome string
		if err := rows.Scan(&nome); err != nil {
			return nil, err
		}
		m := reParticaoMensal.FindStringSubmatch(nome)
		if m == nil {
			continue // a partição padrão não é mensal e nunca é cortada
		}
		mes, err := time.Parse("2006_01", m[1]+"_"+m[2])
		if err != nil {
			continue
		}
		if !mes.AddDate(0, 1, 0).After(limite.UTC()) {
			nomes = append(nomes, nome)
		}
	}
	return nomes, rows.Err()
}

// faixasDe agrupa as sequências das partições em faixas contíguas, com a chave do último
// registro de cada faixa, e devolve também o total de registros.
func (r *Repos) faixasDe(ctx context.Context, nomes []string) ([]dominio.FaixaSequencia, int64, error) {
	uniao := make([]string, len(nomes))
	for i, n := range nomes {
		uniao[i] = `SELECT sequencia, chave FROM ` + ident(n) + ` WHERE sequencia IS NOT NULL`
	}
	rows, err := r.ex.Query(ctx,
		`WITH s AS (
		   SELECT sequencia, chave, sequencia - row_number() OVER (ORDER BY sequencia) AS g
		     FROM (`+strings.Join(uniao, " UNION ALL ")+`) u)
		 SELECT min(sequencia), max(sequencia), count(*), (array_agg(chave ORDER BY sequencia DESC))[1]
		   FROM s GROUP BY g ORDER BY min(sequencia)`)
	if err != nil {
		return nil, 0, fmt.Errorf("agrupar faixas do corte: %w", err)
	}
	defer rows.Close()
	var faixas []dominio.FaixaSequencia
	var total int64
	for rows.Next() {
		var f dominio.FaixaSequencia
		if err := rows.Scan(&f.De, &f.Ate, &f.Quantidade, &f.ChaveFinal); err != nil {
			return nil, 0, fmt.Errorf("agrupar faixas do corte: %w", err)
		}
		total += f.Quantidade
		faixas = append(faixas, f)
	}
	return faixas, total, rows.Err()
}

// PrazoLockCorte é o lock_timeout da transação de corte: se o DETACH ou o DROP não obtiverem
// o lock nesse prazo, o corte é desfeito por inteiro e adiado para a próxima execução.
var PrazoLockCorte = 5 * time.Second

// pendentesEm conta os registros sem selo nas partições informadas.
func (r *Repos) pendentesEm(ctx context.Context, nomes []string) (int, error) {
	total := 0
	for _, nome := range nomes {
		var n int
		if err := r.ex.QueryRow(ctx, `SELECT count(*) FROM `+ident(nome)+` WHERE selada_em IS NULL`).Scan(&n); err != nil {
			return 0, fmt.Errorf("contar pendentes da partição %s: %w", nome, err)
		}
		total += n
	}
	return total, nil
}
