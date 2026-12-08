// Package repositorio executa SQL parametrizado no PostgreSQL. Não contém regra
// de negócio nem decide permissão (docs/arquitetura/visao-geral.md).
package repositorio

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"alcance/migracoes"
)

// Executor é satisfeito tanto pelo pool quanto por uma transação.
type Executor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Banco agrupa o pool de conexões.
type Banco struct {
	Pool *pgxpool.Pool
}

// Conectar abre o pool e confere a conexão.
func Conectar(ctx context.Context, url string) (*Banco, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("abrir pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectar ao banco: %w", err)
	}
	return &Banco{Pool: pool}, nil
}

// Fechar encerra o pool.
func (b *Banco) Fechar() { b.Pool.Close() }

// Repos devolve os repositórios fora de transação (leituras simples).
func (b *Banco) Repos() *Repos { return &Repos{ex: b.Pool} }

// EmTransacao executa fn numa transação: confirma se fn devolver nil,
// desfaz caso contrário (tudo ou nada, CT-35).
func (b *Banco) EmTransacao(ctx context.Context, fn func(r *Repos) error) error {
	tx, err := b.Pool.Begin(ctx)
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

// Repos reúne as operações de acesso a dados sobre um Executor.
type Repos struct {
	ex Executor
}

// Migrar aplica (direcao "up") ou desfaz (direcao "down", uma versão) as migrações embutidas.
func Migrar(url, direcao string) error {
	fonte, err := iofs.New(migracoes.Arquivos, ".")
	if err != nil {
		return fmt.Errorf("ler migrações: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", fonte, urlParaMigrate(url))
	if err != nil {
		return fmt.Errorf("preparar migrações: %w", err)
	}
	defer m.Close()
	switch direcao {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	default:
		return fmt.Errorf("direção desconhecida %q (use up ou down)", direcao)
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrar %s: %w", direcao, err)
	}
	return nil
}

// MigrarPara leva o esquema exatamente à versão indicada, para cima ou para baixo. Serve aos testes das
// migrações, que precisam parar numa versão intermediária; a aplicação usa Migrar.
func MigrarPara(url string, versao uint) error {
	fonte, err := iofs.New(migracoes.Arquivos, ".")
	if err != nil {
		return fmt.Errorf("ler migrações: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", fonte, urlParaMigrate(url))
	if err != nil {
		return fmt.Errorf("preparar migrações: %w", err)
	}
	defer m.Close()
	if err := m.Migrate(versao); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrar para a versão %d: %w", versao, err)
	}
	return nil
}

// O driver pgx/v5 do golang-migrate usa o esquema "pgx5://".
func urlParaMigrate(url string) string {
	for _, prefixo := range []string{"postgres://", "postgresql://"} {
		if strings.HasPrefix(url, prefixo) {
			return "pgx5://" + strings.TrimPrefix(url, prefixo)
		}
	}
	return url
}

// ipOuNulo converte o IP textual para inet, ou nulo se vazio ou inválido.
func ipOuNulo(ip string) *netip.Addr {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return nil
	}
	a = a.WithZone("") // o inet não guarda zona IPv6
	return &a
}

// ehUnicidade informa se o erro é violação de restrição única.
func ehUnicidade(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// NovoRepos cria os repositórios sobre um executor já aberto (por exemplo, a transação de uma
// ferramenta de carga). Fora de ferramentas, use Banco.Repos e Banco.EmTransacao.
func NovoRepos(ex Executor) *Repos { return &Repos{ex: ex} }
