package testebanco_test

import (
	"context"
	"testing"

	"alcance/internal/repositorio"
	"alcance/internal/testebanco"
)

// contarBimestre conta colunas, restrições e índices do esquema atual cujo nome
// ainda contém "bimestre" (contrato M7).
func contarBimestre(t *testing.T, banco *repositorio.Banco) int {
	t.Helper()
	var n int
	err := banco.Pool.QueryRow(context.Background(), `
		SELECT
		  (SELECT count(*) FROM information_schema.columns
		     WHERE table_schema = current_schema() AND column_name ILIKE '%bimestre%')
		+ (SELECT count(*) FROM information_schema.tables
		     WHERE table_schema = current_schema() AND table_name ILIKE '%bimestre%')
		+ (SELECT count(*) FROM pg_constraint c JOIN pg_namespace n ON n.oid = c.connamespace
		     WHERE n.nspname = current_schema() AND c.conname ILIKE '%bimestre%')
		+ (SELECT count(*) FROM pg_indexes
		     WHERE schemaname = current_schema() AND indexname ILIKE '%bimestre%')`).Scan(&n)
	if err != nil {
		t.Fatalf("consultar esquema: %v", err)
	}
	return n
}

func existeTabela(t *testing.T, banco *repositorio.Banco, nome string) bool {
	t.Helper()
	var ok bool
	err := banco.Pool.QueryRow(context.Background(), `
		SELECT EXISTS (SELECT 1 FROM information_schema.tables
		               WHERE table_schema = current_schema() AND table_name = $1)`, nome).Scan(&ok)
	if err != nil {
		t.Fatalf("consultar tabela %s: %v", nome, err)
	}
	return ok
}

// TestEsquemaSemBimestre: depois da migração 000014, nenhum objeto do banco
// se chama "bimestre", e a tabela de períodos existe (M7, ADR-0017).
func TestEsquemaSemBimestre(t *testing.T) {
	banco := testebanco.Novo(t)
	if n := contarBimestre(t, banco); n != 0 {
		t.Fatalf("objetos com \"bimestre\" no nome: %d, esperado 0", n)
	}
	if !existeTabela(t, banco, "periodo") {
		t.Fatal("tabela periodo não existe")
	}
}

// TestMigracao14Reversivel: o down devolve os nomes antigos e o up volta aos novos.
func TestMigracao14Reversivel(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	// Desfaz as migrações posteriores: a 000017, a 000016 (perfil), a 000015 (auditoria) e a 000014.
	if err := repositorio.MigrarPara(url, 13); err != nil {
		t.Fatalf("descer à 000013: %v", err)
	}
	if !existeTabela(t, banco, "bimestre") || existeTabela(t, banco, "periodo") {
		t.Fatal("depois do down, esperado bimestre e não periodo")
	}
	if n := contarBimestre(t, banco); n != 17 {
		t.Fatalf("depois do down, objetos com \"bimestre\": %d, esperado 17 (1 tabela, 4 colunas, 9 restrições, 3 índices)", n)
	}
	if err := repositorio.Migrar(url, "up"); err != nil {
		t.Fatalf("up: %v", err)
	}
	if n := contarBimestre(t, banco); n != 0 {
		t.Fatalf("depois do up, objetos com \"bimestre\": %d, esperado 0", n)
	}
}
