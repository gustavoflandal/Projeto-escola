// Package testebanco prepara um PostgreSQL real para testes de integração:
// cada chamada cria um esquema isolado, aplica as migrações do zero e o remove
// ao final (docs/qualidade/estrategia-de-testes.md).
package testebanco

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"alcance/internal/repositorio"
)

// Novo devolve um Banco num esquema novo e migrado.
//
// Usa ALCANCE_BANCO_TESTE_URL. Sem ela, o teste é ignorado, salvo se
// ALCANCE_EXIGIR_BANCO_TESTE=1 (como na CI), quando falha.
func Novo(t testing.TB) *repositorio.Banco {
	t.Helper()
	banco, _ := NovoComURL(t)
	return banco
}

// NovoComURL é como Novo, mas devolve também a URL do esquema (com search_path),
// para testes que precisam migrar para baixo e para cima.
func NovoComURL(t testing.TB) (*repositorio.Banco, string) {
	t.Helper()
	base := os.Getenv("ALCANCE_BANCO_TESTE_URL")
	if base == "" {
		if os.Getenv("ALCANCE_EXIGIR_BANCO_TESTE") == "1" {
			t.Fatal("ALCANCE_BANCO_TESTE_URL não definida")
		}
		t.Skip("ALCANCE_BANCO_TESTE_URL não definida: teste de integração ignorado")
	}
	ctx := context.Background()

	sufixo := make([]byte, 6)
	_, _ = rand.Read(sufixo)
	esquema := "t_" + hex.EncodeToString(sufixo)

	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatalf("conectar ao banco de teste: %v", err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+esquema); err != nil {
		t.Fatalf("criar esquema: %v", err)
	}
	_ = admin.Close(ctx)

	sep := "?"
	if strings.Contains(base, "?") {
		sep = "&"
	}
	url := base + sep + "search_path=" + esquema
	if err := repositorio.Migrar(url, "up"); err != nil {
		t.Fatalf("migrar esquema de teste: %v", err)
	}
	banco, err := repositorio.Conectar(ctx, url)
	if err != nil {
		t.Fatalf("conectar ao esquema de teste: %v", err)
	}
	t.Cleanup(func() {
		banco.Fechar()
		if c, err := pgx.Connect(context.Background(), base); err == nil {
			_, _ = c.Exec(context.Background(), "DROP SCHEMA "+esquema+" CASCADE")
			_ = c.Close(context.Background())
		}
	})
	return banco, url
}
