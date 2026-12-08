package testebanco_test

import (
	"context"
	"strings"
	"testing"

	"alcance/internal/repositorio"
	"alcance/internal/testebanco"
)

func contar(t *testing.T, banco *repositorio.Banco, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := banco.Pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("consulta %q: %v", sql, err)
	}
	return n
}

// conferirEsquemaNovo confere o esquema da migração 000015 (contrato M7b, seção 3).
func conferirEsquemaNovo(t *testing.T, banco *repositorio.Banco) {
	t.Helper()
	colunas := []string{"id", "cadeia", "ocorrido_em", "usuario_id", "dispositivo", "ip", "navegador", "tela",
		"acao", "entidade", "entidade_id", "alunos_ids", "valor_anterior", "valor_novo", "mac_origem",
		"sequencia", "chave", "selada_em"}
	for _, c := range colunas {
		if contar(t, banco, `SELECT count(*) FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = 'auditoria' AND column_name = $1`, c) != 1 {
			t.Errorf("coluna auditoria.%s ausente", c)
		}
	}
	for _, tb := range []string{"auditoria_configuracao", "auditoria_parametros", "auditoria_cadeia",
		"auditoria_permanente", "auditoria_acesso", "auditoria_permanente_padrao", "auditoria_acesso_padrao"} {
		if !existeTabela(t, banco, tb) {
			t.Errorf("tabela %s ausente", tb)
		}
	}
	// Mês corrente das duas cadeias, em UTC.
	for _, cad := range []string{"permanente", "acesso"} {
		var nome string
		if err := banco.Pool.QueryRow(context.Background(),
			`SELECT 'auditoria_'||$1||'_'||to_char(now() AT TIME ZONE 'UTC', 'YYYY_MM')`, cad).Scan(&nome); err != nil {
			t.Fatal(err)
		}
		if !existeTabela(t, banco, nome) {
			t.Errorf("partição %s ausente", nome)
		}
	}
	for _, ck := range []string{"ck_auditoria_acao", "ck_auditoria_cadeia", "ck_auditoria_cadeia_acesso", "ck_auditoria_selagem"} {
		if contar(t, banco, `SELECT count(*) FROM pg_constraint c JOIN pg_namespace n ON n.oid = c.connamespace
			WHERE n.nspname = current_schema() AND c.conname = $1 AND c.conrelid = 'auditoria'::regclass`, ck) != 1 {
			t.Errorf("restrição %s ausente", ck)
		}
	}
	if contar(t, banco, `SELECT count(*) FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
		WHERE n.nspname = current_schema() AND t.typname = 'acao_auditoria'`) != 0 {
		t.Error("enum acao_auditoria deveria ter sido removido")
	}
	if contar(t, banco, `SELECT count(*) FROM pg_trigger tg JOIN pg_class c ON c.oid = tg.tgrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema() AND c.relname = 'auditoria' AND NOT tg.tgisinternal
		  AND tg.tgname IN ('tg_auditoria_protegida', 'tg_auditoria_sem_truncate')`) != 2 {
		t.Error("gatilhos tg_auditoria_protegida e tg_auditoria_sem_truncate esperados na tabela-mãe")
	}
	// Cada folha mensal tem o gatilho de TRUNCATE.
	if contar(t, banco, `SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema() AND c.relkind = 'r' AND c.relispartition AND c.relname LIKE 'auditoria\_%'
		  AND NOT EXISTS (SELECT 1 FROM pg_trigger tg WHERE tg.tgrelid = c.oid AND tg.tgname = 'tg_auditoria_sem_truncate')`) != 0 {
		t.Error("há partição folha sem gatilho de TRUNCATE")
	}
	if contar(t, banco, `SELECT count(*) FROM auditoria_parametros WHERE retencao_acesso_meses = 12`) != 1 {
		t.Error("auditoria_parametros deveria ter uma linha com 12 meses")
	}
	// CHECK de ação recusa o vocabulário antigo.
	_, err := banco.Pool.Exec(context.Background(),
		`INSERT INTO auditoria (id, cadeia, ocorrido_em, tela, acao) VALUES (gen_random_uuid(), 'permanente', now(), 'x', 'criar')`)
	if err == nil {
		t.Error("ação 'criar' deveria ser recusada pelo CHECK")
	}
}

// TestMigracao15Reversivel: o down devolve o esquema da 000014 (enum e trilha simples) e o up volta ao motor.
func TestMigracao15Reversivel(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	conferirEsquemaNovo(t, banco)

	// A 000016 (perfil) e a 000017 vêm depois: desfazem-se primeiro.
	if err := repositorio.MigrarPara(url, 15); err != nil {
		t.Fatalf("descer à 000015: %v", err)
	}
	if err := repositorio.Migrar(url, "down"); err != nil {
		t.Fatalf("down: %v", err)
	}
	if contar(t, banco, `SELECT count(*) FROM pg_enum e JOIN pg_type t ON t.oid = e.enumtypid
		JOIN pg_namespace n ON n.oid = t.typnamespace
		WHERE n.nspname = current_schema() AND t.typname = 'acao_auditoria'`) != 4 {
		t.Fatal("depois do down, o enum acao_auditoria deveria ter 4 valores")
	}
	for _, tb := range []string{"auditoria_configuracao", "auditoria_parametros", "auditoria_cadeia", "auditoria_permanente"} {
		if existeTabela(t, banco, tb) {
			t.Fatalf("depois do down, %s não deveria existir", tb)
		}
	}
	if contar(t, banco, `SELECT count(*) FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'auditoria'`) != 9 {
		t.Fatal("depois do down, auditoria deveria ter as 9 colunas da 000001")
	}
	if contar(t, banco, `SELECT count(*) FROM pg_indexes WHERE schemaname = current_schema()
		AND tablename = 'auditoria' AND indexname IN ('auditoria_pkey', 'ix_auditoria_entidade', 'ix_auditoria_usuario')`) != 3 {
		t.Fatal("depois do down, índices originais esperados")
	}
	if contar(t, banco, `SELECT count(*) FROM pg_trigger tg JOIN pg_class c ON c.oid = tg.tgrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema() AND c.relname = 'auditoria' AND NOT tg.tgisinternal
		  AND tg.tgname IN ('tg_auditoria_imutavel', 'tg_auditoria_sem_truncate')`) != 2 {
		t.Fatal("depois do down, gatilhos originais esperados")
	}

	if err := repositorio.Migrar(url, "up"); err != nil {
		t.Fatalf("up: %v", err)
	}
	conferirEsquemaNovo(t, banco)
}

// TestMigracao15PreservaLegadoEGenese: o down/up em esquema com registros antigos converte
// o vocabulário, cria a gênese com o resumo SHA-256 e deixa tudo sem chave (contrato 3.4).
func TestMigracao15PreservaLegadoEGenese(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	ctx := context.Background()
	if err := repositorio.MigrarPara(url, 14); err != nil { // desfaz a 000017, a 000016 e a 000015
		t.Fatalf("descer à 000014: %v", err)
	}
	// Estado da 000014: 3 registros, ações antigas, em meses distintos.
	_, err := banco.Pool.Exec(ctx, `INSERT INTO auditoria (entidade, acao, ocorrido_em) VALUES
		('aluno', 'criar',    now() - interval '70 days'),
		('aluno', 'alterar',  now() - interval '40 days'),
		('aluno', 'exportar', now())`)
	if err != nil {
		t.Fatalf("semear legado: %v", err)
	}
	if err := repositorio.Migrar(url, "up"); err != nil {
		t.Fatalf("up: %v", err)
	}

	if n := contar(t, banco, `SELECT count(*) FROM auditoria WHERE tela = 'legado' AND cadeia = 'permanente'
		AND acao IN ('cadastro', 'alteracao', 'exportacao')`); n != 3 {
		t.Fatalf("legados convertidos: %d, esperado 3", n)
	}
	if n := contar(t, banco, `SELECT count(*) FROM auditoria WHERE acao = 'genese'`); n != 2 {
		t.Fatalf("gêneses: %d, esperado 2", n)
	}
	var qtd int
	var resumo, esperado string
	err = banco.Pool.QueryRow(ctx, `
		SELECT (valor_novo->'legado'->>'quantidade')::int, valor_novo->'legado'->>'resumo',
		       encode(sha256(convert_to((SELECT string_agg(id::text, ',' ORDER BY ocorrido_em, id)
		                                 FROM auditoria WHERE tela = 'legado'), 'UTF8')), 'hex')
		FROM auditoria WHERE acao = 'genese' AND cadeia = 'permanente'`).Scan(&qtd, &resumo, &esperado)
	if err != nil {
		t.Fatalf("ler gênese: %v", err)
	}
	if qtd != 3 || resumo != esperado || len(resumo) != 64 {
		t.Fatalf("gênese: quantidade=%d resumo=%s esperado=%s", qtd, resumo, esperado)
	}
	if n := contar(t, banco, `SELECT count(*) FROM auditoria WHERE sequencia IS NOT NULL OR chave IS NOT NULL
		OR selada_em IS NOT NULL OR mac_origem IS NOT NULL`); n != 0 {
		t.Fatalf("a migração não deve selar nada: %d registros com selo", n)
	}
	// A partição do mês mais antigo (70 dias atrás) existe.
	if n := contar(t, banco, `SELECT count(*) FROM auditoria_permanente_padrao`); n != 0 {
		t.Fatalf("partição padrão deveria estar vazia, tem %d", n)
	}
}

// TestAuditoriaProtegida: imutabilidade com a única exceção da selagem (contrato 3.7).
func TestAuditoriaProtegida(t *testing.T) {
	banco := testebanco.Novo(t)
	ctx := context.Background()
	exec := func(sql string) error {
		_, err := banco.Pool.Exec(ctx, sql)
		return err
	}
	if err := exec(`INSERT INTO auditoria (id, cadeia, ocorrido_em, tela, acao, entidade, valor_novo)
		VALUES (gen_random_uuid(), 'permanente', now(), 'alunos', 'cadastro', 'aluno', '{"a":1}')`); err != nil {
		t.Fatalf("inserir: %v", err)
	}
	mac := `decode(repeat('ab', 32), 'hex')`
	chave := `decode(repeat('cd', 32), 'hex')`

	// Conteúdo não muda, nem junto com a selagem.
	if err := exec(`UPDATE auditoria SET valor_novo = '{"a":2}' WHERE acao = 'cadastro'`); err == nil {
		t.Error("UPDATE de conteúdo deveria ser recusado")
	}
	if err := exec(`UPDATE auditoria SET valor_novo = '{"a":2}', sequencia = 2, chave = ` + chave + `, selada_em = now()
		WHERE acao = 'cadastro'`); err == nil {
		t.Error("selagem que muda o conteúdo deveria ser recusada")
	}
	// Selar sem selada_em é recusado (um UPDATE inócuo de mac também).
	if err := exec(`UPDATE auditoria SET mac_origem = ` + mac + ` WHERE acao = 'cadastro'`); err == nil {
		t.Error("UPDATE sem selada_em deveria ser recusado")
	}
	// A selagem única passa.
	if err := exec(`UPDATE auditoria SET sequencia = 2, chave = ` + chave + `, selada_em = now()
		WHERE acao = 'cadastro'`); err != nil {
		t.Fatalf("selagem única deveria passar: %v", err)
	}
	// Segundo UPDATE, qualquer que seja, é recusado.
	if err := exec(`UPDATE auditoria SET sequencia = 3 WHERE acao = 'cadastro'`); err == nil {
		t.Error("segundo UPDATE deveria ser recusado")
	}
	if err := exec(`UPDATE auditoria SET selada_em = now() WHERE acao = 'cadastro'`); err == nil {
		t.Error("nova selagem deveria ser recusada")
	}
	// DELETE e TRUNCATE (na mãe e numa folha).
	if err := exec(`DELETE FROM auditoria`); err == nil {
		t.Error("DELETE deveria ser recusado")
	}
	if err := exec(`TRUNCATE auditoria`); err == nil {
		t.Error("TRUNCATE na mãe deveria ser recusado")
	}
	var folha string
	if err := banco.Pool.QueryRow(ctx, `SELECT 'auditoria_permanente_'||to_char(now() AT TIME ZONE 'UTC', 'YYYY_MM')`).Scan(&folha); err != nil {
		t.Fatal(err)
	}
	if err := exec(`TRUNCATE ` + folha); err == nil || !strings.Contains(err.Error(), "aceita apenas") {
		t.Errorf("TRUNCATE na folha deveria ser recusado pelo gatilho, veio %v", err)
	}
}

// TestAuditoriaMacSoPreenchidoUmaVez: mac_origem só é gravado se estava nulo (selagem da gênese).
func TestAuditoriaMacSoPreenchidoUmaVez(t *testing.T) {
	banco := testebanco.Novo(t)
	ctx := context.Background()
	// A gênese da migração não tem mac: a selagem pode preenchê-lo.
	_, err := banco.Pool.Exec(ctx, `UPDATE auditoria SET mac_origem = decode(repeat('ab', 32), 'hex'),
		sequencia = 1, chave = decode(repeat('cd', 32), 'hex'), selada_em = now()
		WHERE acao = 'genese' AND cadeia = 'permanente'`)
	if err != nil {
		t.Fatalf("selar a gênese com mac: %v", err)
	}
	// Um registro com mac gravado não pode ter o mac trocado na selagem.
	_, err = banco.Pool.Exec(ctx, `INSERT INTO auditoria (id, cadeia, ocorrido_em, tela, acao, mac_origem)
		VALUES (gen_random_uuid(), 'permanente', now(), 'sistema', 'corte', decode(repeat('11', 32), 'hex'))`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = banco.Pool.Exec(ctx, `UPDATE auditoria SET mac_origem = decode(repeat('22', 32), 'hex'),
		sequencia = 2, chave = decode(repeat('cd', 32), 'hex'), selada_em = now() WHERE acao = 'corte'`)
	if err == nil {
		t.Error("troca de mac_origem na selagem deveria ser recusada")
	}
}
