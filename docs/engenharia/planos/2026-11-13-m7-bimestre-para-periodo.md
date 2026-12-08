# M7 — Bimestre passa a período: plano de implementação

> **Para agentes:** SUB-SKILL OBRIGATÓRIA: use `superpowers:subagent-driven-development` (recomendada) ou `superpowers:executing-plans` para executar tarefa por tarefa. Os passos usam caixas (`- [ ]`) para acompanhamento.
>
> Derivado de: [contrato do M7](../../arquitetura/marcos/m7-bimestre-para-periodo.md) e [ADR-0017](../../arquitetura/adr/0017-perfil-regional-de-avaliacao.md). Escrito em 2026-11-13.

**Objetivo:** trocar o conceito "bimestre" por "período" no banco, no código, na API e nas ferramentas, sem nenhuma mudança de comportamento.

**Arquitetura:**
- uma migração só de `RENAME` (000014);
- depois, a troca de identificadores camada por camada: SQL, Go, API, frontend, ferramentas;
- os testes atuais são a rede de proteção: precisam passar **sem mudar nenhum valor esperado**;
- o único teste novo confere o esquema do banco.

**Stack:** Go 1.25 (`chi`, `pgx`, `golang-migrate` embutido), PostgreSQL 16, React + TypeScript + Vite + Vitest.

## Restrições globais

- **Texto exibido ao usuário não muda.** "1º bimestre", "Fechar o bimestre", mensagens de erro, rótulos e `aria-label` continuam iguais. Ele virá do perfil no M8 e do dicionário no M10.
- **Nenhum comportamento muda.** `CHECK (numero BETWEEN 1 AND 4)` e a média com até 4 notas ficam (M8).
- **Migrações aplicadas (000001 a 000013) não se editam.**
- **Registros antigos da `auditoria` não se tocam.**
- **Nomes de aba lidos da planilha pelo extrator não mudam.**
- **CT no nome de teste continua igual.** Só a parte "Bimestre" muda para "Periodo".
- Sempre `GOTOOLCHAIN=local`. Pacotes Go como `./cmd/... ./internal/... ./migracoes/... ./ferramentas/...`, nunca `./...`.
- Os testes de integração exigem `ALCANCE_BANCO_TESTE_URL` (está no `.env`). Sem ela, são **ignorados**, e não aprovados. Confira a saída.
- Commits em Conventional Commits, em português, com `Refs: ADR-0017` e o rodapé `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

### Comandos usados em todas as tarefas

```bash
# carregar a URL do banco de teste (Git Bash, na raiz do repositório)
export $(grep -E "^ALCANCE_BANCO_TESTE_URL" .env | xargs)

# Go: vet e testes
GOTOOLCHAIN=local go vet ./cmd/... ./internal/... ./migracoes/... ./ferramentas/...
GOTOOLCHAIN=local go test -count=1 ./cmd/... ./internal/... ./migracoes/... ./ferramentas/...

# Frontend
cd web && npx tsc --noEmit && npx eslint . && npx vitest run; cd ..

# Guarda contra troca de texto exibido: nenhuma linha removida ou adicionada
# pode ter "bimestre" dentro de aspas, salvo nome de campo ou de parâmetro.
# Revise cada linha que aparecer.
git diff -U0 -- '*.go' '*.ts' '*.tsx' '*.mjs' | grep -E "^[-+][^-+].*(\"|'|\`)[^\"'\`]*[Bb]imestre"
```

**Linha de base** (2026-11-13, antes do M7): 272 testes Go e 284 testes Vitest passando, `tsc` e `go vet` limpos.

---

### Tarefa 0: branch do M7

**Arquivos:** nenhum.

- [ ] **Passo 1:** com a árvore limpa (só `docs/modelos/` e `docs/projeto-lastro/` sem registro, que são do responsável e **não entram**), criar o branch:

```bash
git switch -c feat/m7-periodo
```

---

### Tarefa 1: liberar a palavra "período" (passo 0 do contrato)

Hoje "período" já significa *intervalo de datas* no diário e *turno* no extrator. Esses usos mudam de nome antes da troca principal.

**Arquivos:**
- Modificar: `internal/dominio/diario.go` (`DiaDoPeriodo`)
- Modificar: `internal/repositorio/diario.go` (`DiasDoPeriodo`, `AulasDoPeriodo`)
- Modificar: `internal/servico/diario/diario.go`, `aulas.go`, `chamada.go`, `consultas.go`, `extra.go` e qualquer outro chamador
- Modificar: `ferramentas/extrator/modelo.go`, `ler.go`, `carregar.go` e testes (`turma.periodo` = turno)

**Interfaces:**
- Produz: `dominio.DiaDoIntervalo`, `Repos.DiasDoIntervalo(ctx, turmaID, de, ate)`, `Repos.AulasDoIntervalo(ctx, turmaID, de, ate)`, tipo interno `intervalo` e `carregarIntervalo(ctx, d, turmaID, de, ate) (intervalo, error)` em `internal/servico/diario`. No extrator, o campo JSON `turma.turno`.

- [ ] **Passo 1: trocar os identificadores de intervalo**

```bash
F=$(grep -rlE "DiaDoPeriodo|DiasDoPeriodo|AulasDoPeriodo|carregarPeriodo|\bperiodo\{|\bperiodo\b" internal --include=*.go)
sed -i -E 's/\bDiaDoPeriodo\b/DiaDoIntervalo/g; s/\bDiasDoPeriodo\b/DiasDoIntervalo/g; s/\bAulasDoPeriodo\b/AulasDoIntervalo/g; s/\bcarregarPeriodo\b/carregarIntervalo/g' $F
```

Em `internal/servico/diario/aulas.go` e `extra.go`, trocar à mão o **tipo** `periodo` por `intervalo`:
- a declaração `type periodo struct` passa a `type intervalo struct`;
- as variáveis `var p periodo` passam a `var p intervalo`;
- os retornos `periodo{}` e as assinaturas `(… periodo, error)` e `aulas(p periodo)` mudam do mesmo jeito.

O comentário "periodo carrega os dias…" passa a "intervalo carrega os dias…". Confirme que não restou nada:

```bash
grep -rnE "\bperiodo\b|Periodo" internal --include=*.go
```
Esperado: nenhuma linha.

- [ ] **Passo 2: trocar `periodo` (turno) no extrator**

Em `ferramentas/extrator/modelo.go`, o campo da turma com a tag `json:"periodo"` passa a ter o nome Go `Turno` e a tag `json:"turno"`. Depois, ajuste os usos apontados pelo compilador:

```bash
GOTOOLCHAIN=local go build ./ferramentas/extrator/ 2>&1 | head
grep -rn "periodo\|Periodo" ferramentas/extrator
```
Esperado no fim: nenhuma linha com `periodo` no extrator.

- [ ] **Passo 3: rodar vet e todos os testes Go.** Esperado: os mesmos 272 testes passando (o número pode ser maior, nunca menor), sem SKIP nos pacotes de integração.

- [ ] **Passo 4: commit**

```bash
git add internal ferramentas/extrator
git commit -m "refactor(diario): intervalo de datas e turno deixam de se chamar período" -m "Libera a palavra para o conceito de período letivo (M7)." -m "Refs: ADR-0017"
```

---

### Tarefa 2: migração 000014 e SQL do repositório e das ferramentas

Depois da migração, todo SQL que cita `bimestre` quebra. Por isso a migração e o SQL andam na mesma tarefa: os testes de integração mostram cada consulta a corrigir.

**Arquivos:**
- Criar: `migracoes/000014_bimestre_para_periodo.up.sql`
- Criar: `migracoes/000014_bimestre_para_periodo.down.sql`
- Modificar: `internal/testebanco/testebanco.go` (expor a URL do esquema)
- Criar: `internal/testebanco/esquema_periodo_test.go`
- Modificar: o **SQL** (só dentro das strings de consulta) em `internal/repositorio/*.go`, `ferramentas/demo/*.go` e `ferramentas/extrator/carregar.go` e `conferir.go`

**Interfaces:**
- Produz: tabela `periodo`; colunas `dia_letivo.periodo_id`, `dia_letivo.periodo_corrigido`, `objetivo_turma.periodo_id`, `fechamento.periodo_id`; `testebanco.NovoComURL(t) (*repositorio.Banco, string)`.

- [ ] **Passo 1: expor a URL do esquema de teste**

Em `internal/testebanco/testebanco.go`, transformar o corpo atual de `Novo` em `NovoComURL`, que devolve também a `url` já montada, e fazer `Novo` chamá-la:

```go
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
	// … corpo atual de Novo, sem mudança, terminando em:
	return banco, url
}
```

- [ ] **Passo 2: escrever o teste que falha**

`internal/testebanco/esquema_periodo_test.go`:

```go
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
	if err := repositorio.Migrar(url, "down"); err != nil {
		t.Fatalf("down: %v", err)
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
```

> A contagem 17 vem do banco real de 2026-11-13: 1 tabela, 4 colunas, 9 restrições e 3 índices (`bimestre_pkey`, `uq_bimestre`, `ix_dia_letivo_bimestre`; a pkey e a uq contam como restrição e como índice). Se o primeiro `go test` mostrar outro número **antes** de criar a migração, ajuste o esperado do `down` para esse número: ele é a foto do estado antigo.

Confira o caminho do módulo em `go.mod` (`module alcance`). Se for outro, ajuste os imports.

- [ ] **Passo 3: rodar e ver falhar**

```bash
GOTOOLCHAIN=local go test -count=1 -run 'TestEsquemaSemBimestre|TestMigracao14' ./internal/testebanco/ -v
```
Esperado: `TestEsquemaSemBimestre` FALHA com `objetos com "bimestre" no nome: 17, esperado 0`. (O `TestMigracao14Reversivel` também falha, porque o `down` desfaz a 000013.)

- [ ] **Passo 4: escrever a migração**

`migracoes/000014_bimestre_para_periodo.up.sql`:

```sql
-- M7 (ADR-0017): "bimestre" passa a "período". Só troca de nomes, sem mover dado.
ALTER TABLE bimestre RENAME TO periodo;
ALTER TABLE periodo RENAME CONSTRAINT bimestre_pkey TO periodo_pkey;
ALTER TABLE periodo RENAME CONSTRAINT bimestre_ano_letivo_id_fkey TO periodo_ano_letivo_id_fkey;
ALTER TABLE periodo RENAME CONSTRAINT bimestre_numero_check TO periodo_numero_check;
ALTER TABLE periodo RENAME CONSTRAINT bimestre_dias_previstos_check TO periodo_dias_previstos_check;
ALTER TABLE periodo RENAME CONSTRAINT ck_bimestre_datas TO ck_periodo_datas;
ALTER TABLE periodo RENAME CONSTRAINT uq_bimestre TO uq_periodo;

ALTER TABLE dia_letivo RENAME COLUMN bimestre_id TO periodo_id;
ALTER TABLE dia_letivo RENAME COLUMN bimestre_corrigido TO periodo_corrigido;
ALTER TABLE dia_letivo RENAME CONSTRAINT dia_letivo_bimestre_id_fkey TO dia_letivo_periodo_id_fkey;
ALTER INDEX ix_dia_letivo_bimestre RENAME TO ix_dia_letivo_periodo;

ALTER TABLE objetivo_turma RENAME COLUMN bimestre_id TO periodo_id;
ALTER TABLE objetivo_turma RENAME CONSTRAINT objetivo_turma_bimestre_id_fkey TO objetivo_turma_periodo_id_fkey;

ALTER TABLE fechamento RENAME COLUMN bimestre_id TO periodo_id;
ALTER TABLE fechamento RENAME CONSTRAINT fechamento_bimestre_id_fkey TO fechamento_periodo_id_fkey;
```

`migracoes/000014_bimestre_para_periodo.down.sql`:

```sql
ALTER TABLE fechamento RENAME CONSTRAINT fechamento_periodo_id_fkey TO fechamento_bimestre_id_fkey;
ALTER TABLE fechamento RENAME COLUMN periodo_id TO bimestre_id;

ALTER TABLE objetivo_turma RENAME CONSTRAINT objetivo_turma_periodo_id_fkey TO objetivo_turma_bimestre_id_fkey;
ALTER TABLE objetivo_turma RENAME COLUMN periodo_id TO bimestre_id;

ALTER INDEX ix_dia_letivo_periodo RENAME TO ix_dia_letivo_bimestre;
ALTER TABLE dia_letivo RENAME CONSTRAINT dia_letivo_periodo_id_fkey TO dia_letivo_bimestre_id_fkey;
ALTER TABLE dia_letivo RENAME COLUMN periodo_corrigido TO bimestre_corrigido;
ALTER TABLE dia_letivo RENAME COLUMN periodo_id TO bimestre_id;

ALTER TABLE periodo RENAME CONSTRAINT uq_periodo TO uq_bimestre;
ALTER TABLE periodo RENAME CONSTRAINT ck_periodo_datas TO ck_bimestre_datas;
ALTER TABLE periodo RENAME CONSTRAINT periodo_dias_previstos_check TO bimestre_dias_previstos_check;
ALTER TABLE periodo RENAME CONSTRAINT periodo_numero_check TO bimestre_numero_check;
ALTER TABLE periodo RENAME CONSTRAINT periodo_ano_letivo_id_fkey TO bimestre_ano_letivo_id_fkey;
ALTER TABLE periodo RENAME CONSTRAINT periodo_pkey TO bimestre_pkey;
ALTER TABLE periodo RENAME TO bimestre;
```

- [ ] **Passo 5: rodar os dois testes do esquema.** Esperado: PASS nos dois.

- [ ] **Passo 6: rodar a suíte Go inteira e corrigir o SQL**

A suíte agora falha em toda consulta que cita o nome antigo. Troque **só dentro das strings SQL** (entre crases) de `internal/repositorio/*.go`, `ferramentas/demo/*.go` e `ferramentas/extrator/*.go`:

| SQL antigo | SQL novo |
| --- | --- |
| `bimestre` como tabela (`FROM bimestre`, `JOIN bimestre`, `INSERT INTO bimestre`, `UPDATE bimestre`) | `periodo` |
| `bimestre_id` | `periodo_id` |
| `bimestre_corrigido` | `periodo_corrigido` |
| aliases de coluna com `bimestre` (`AS bimestre_numero`) | o mesmo com `periodo` |

Para localizar:
```bash
grep -rnE "bimestre(_id|_corrigido)?\b" internal/repositorio ferramentas/demo ferramentas/extrator --include=*.go | grep -v "_test.go"
```

Nesta tarefa, **não** mude identificadores Go (`BimestreID`, `bimestreID`): isso é a Tarefa 3. Repita até a suíte passar inteira.

- [ ] **Passo 7: commit**

```bash
git add migracoes internal ferramentas
git commit -m "feat(banco): migração 000014 renomeia bimestre para período" -m "Tabela periodo; colunas periodo_id e periodo_corrigido; restrições e índices renomeados. Só RENAME, com down reversível e teste de esquema." -m "Refs: ADR-0017"
```

---

### Tarefa 3: identificadores Go, API e códigos de erro

**Arquivos:**
- Modificar: os arquivos `.go` em `internal/dominio`, `internal/repositorio`, `internal/servico`, `internal/transporte/api` e `internal/aplicacao` que contêm `bimestre` ou `Bimestre`, inclusive os testes (lista do contrato, 47 arquivos)

**Interfaces (produz, para a Tarefa 4):**
- JSON: `periodoId`, `periodoNumero`, `periodo` (objeto resumo), `periodos` (lista no ano letivo)
- Parâmetros de consulta: `periodoId` (UUID) e `periodo` (número, onde antes era `bimestre`)
- Rota: `GET /painel/periodos`
- Códigos de erro: `PERIODO_FECHADO`, `PERIODO_JA_FECHADO`
- Chaves de campo nos erros de validação: `periodos.<i>.<campo>`
- Go: `dominio.Periodo`, `dominio.PeriodoResumo`, `dominio.FecharPeriodoReq`, campos `PeriodoID`, `PeriodoNumero`, `Periodos`

- [ ] **Passo 1: trocar identificadores, fora de texto exibido**

```bash
F=$(grep -rliE "bimestre" internal --include=*.go)
sed -i -E '
  s/\bBimestres\b/Periodos/g;
  s/Bimestre([A-Z][A-Za-z]*)/Periodo\1/g;
  s/([a-z])Bimestre/\1Periodo/g;
  s/\bBimestre\b/Periodo/g;
  s/\bbimestres([A-Z][A-Za-z]*)/periodos\1/g;
  s/\bbimestre([A-Z][A-Za-z]*)/periodo\1/g;
  s/json:"bimestreId"/json:"periodoId"/g;
  s/json:"bimestreNumero"/json:"periodoNumero"/g;
  s/json:"bimestres"/json:"periodos"/g;
  s/json:"bimestre"/json:"periodo"/g;
  s/"bimestreId"/"periodoId"/g;
  s/"BIMESTRE_FECHADO"/"PERIODO_FECHADO"/g;
  s/"BIMESTRE_JA_FECHADO"/"PERIODO_JA_FECHADO"/g;
  s#"/painel/bimestres"#"/painel/periodos"#g
' $F
```

O que este passo **não** pega, e você trata à mão:
- variáveis minúsculas soltas (`bimestre := …`, `bimestres []…`, parâmetros `bimestre int`);
- o parâmetro de consulta numérico `"bimestre"` lido na query (`r.URL.Query().Get("bimestre")` e equivalentes);
- as chaves de campo `"bimestres."` montadas nos erros de validação;
- o comentário técnico (não exibido).

Liste e troque:
```bash
grep -rnE "\bbimestres?\b" internal --include=*.go
```

**Mantenha** o que é texto exibido (mensagens de erro, rótulos do boletim HTML, textos de e-mail): por exemplo, `"O bimestre está fechado. Reabertura exige perfil de coordenação."` continua igual.

- [ ] **Passo 2: renomear arquivos Go com "bimestre" no nome, se houver**

```bash
find internal -name "*bimestre*"
```
Use `git mv` com `periodo` no lugar de `bimestre`.

- [ ] **Passo 3: compilar, vet e testes**

```bash
GOTOOLCHAIN=local go build ./cmd/... ./internal/... ./ferramentas/...
```
Esperado: compila. A seguir, rode vet e testes Go. Esperado: todos passando, inclusive os testes de transporte que montam JSON com `periodoId`, e o teste de fechamento esperando `PERIODO_JA_FECHADO`.

- [ ] **Passo 4: guarda de texto exibido**

Rode o comando "Guarda contra troca de texto exibido". Toda linha que aparecer precisa ser nome de campo, de parâmetro ou de código de erro. Se algum texto exibido mudou, desfaça essa linha.

- [ ] **Passo 5: conferência final do backend**

```bash
grep -rniE "bimestre" internal --include=*.go | grep -v "\"[^\"]*bimestre[^\"]*\"" 
```
Esperado: nenhuma linha fora de strings. As linhas restantes dentro de strings são só texto exibido.

- [ ] **Passo 6: commit**

```bash
git add internal
git commit -m "refactor(api): bimestre passa a período em Go, JSON, parâmetros e códigos de erro" -m "periodoId, periodoNumero, periodos, GET /painel/periodos, PERIODO_FECHADO e PERIODO_JA_FECHADO. Texto exibido inalterado." -m "Refs: ADR-0017"
```

---

### Tarefa 4: frontend

**Arquivos:**
- Modificar: os 42 arquivos de `web/src/` com `bimestre`/`Bimestre`, entre eles `web/src/api/*.ts`, `web/src/componentes/contexto/selecao.ts`, `SeletorContexto.tsx`, as páginas, os testes e `web/src/testes/dados*.ts`
- Renomear: `web/src/componentes/contexto/useBimestreId.ts` para `usePeriodoId.ts` (e o gancho `useBimestreId` para `usePeriodoId`)

**Interfaces:**
- Consome: o JSON, os parâmetros, a rota e os códigos de erro da Tarefa 3.
- Produz: o parâmetro de URL do seletor `?periodo=`, a chave `periodo` em `Selecao` e no armazenamento local, e o tipo `Periodo` em `web/src/api/tipos.ts`.

- [ ] **Passo 1: renomear o gancho**

```bash
git mv web/src/componentes/contexto/useBimestreId.ts web/src/componentes/contexto/usePeriodoId.ts
```

- [ ] **Passo 2: trocar identificadores, fora de texto exibido**

```bash
F=$(grep -rlE "[Bb]imestre|BIMESTRE" web/src --include=*.ts --include=*.tsx)
sed -i -E '
  s/useBimestreId/usePeriodoId/g;
  s/\bBimestres\b/Periodos/g;
  s/Bimestre([A-Z][A-Za-z]*)/Periodo\1/g;
  s/([a-z])Bimestre/\1Periodo/g;
  s/\bBimestre\b/Periodo/g;
  s/\bbimestreId\b/periodoId/g;
  s/\bbimestreNumero\b/periodoNumero/g;
  s/\bbimestres([A-Z][A-Za-z]*)/periodos\1/g;
  s/\bbimestre([A-Z][A-Za-z]*)/periodo\1/g;
  s/BIMESTRE_FECHADO/PERIODO_FECHADO/g;
  s/BIMESTRE_JA_FECHADO/PERIODO_JA_FECHADO/g;
  s#/painel/bimestres#/painel/periodos#g;
  s/([?&])bimestre=/\1periodo=/g
' $F
```

À mão:
- propriedades e variáveis minúsculas soltas `bimestre` e `bimestres` em código, como `selecao.bimestre`, `{ bimestre: … }`, `CHAVES_URL = ['turma', 'bimestre', 'disciplina']`, `params.get('bimestre')` e `dados.bimestre`;
- a chave `'bimestres.3.diasPrevistos'` no comentário e no mapeamento de erros de `web/src/api/erros.ts`.

**Não troque** texto entre `>` e `<` em JSX, nem strings exibidas (`'1º bimestre'`, `` `${n}º bimestre` ``, `aria-label`, mensagens de `erros.ts`). Liste o que sobrou:

```bash
grep -rnE "\bbimestres?\b" web/src --include=*.ts --include=*.tsx
```

- [ ] **Passo 3: tipos, lint e testes**

Rode os comandos do frontend. Esperado: `tsc` sem erros e ESLint limpo. No Vitest, os 284 testes passam. Os testes que procuram texto exibido ("1º bimestre") passam sem mudar. Os que montam respostas falsas da API passam com os campos novos.

- [ ] **Passo 4: guarda de texto exibido**

Rode a guarda. Toda linha restante precisa ser campo, parâmetro ou código de erro.

- [ ] **Passo 5: conferência no navegador**

Com o servidor e o Vite rodando:
- abra `http://localhost:5180/avaliacao?turma=…&periodo=1&disciplina=…` (a partir do seletor);
- troque o período no seletor e confirme que a URL mostra `periodo=`;
- confirme que a tela de Performance carrega os períodos (`GET /painel/periodos` com 200 no log da API).

- [ ] **Passo 6: commit**

```bash
git add web/src
git commit -m "refactor(web): bimestre passa a período nos tipos, na API e no seletor de contexto" -m "Parâmetro de URL ?periodo=; texto exibido inalterado." -m "Refs: ADR-0017"
```

---

### Tarefa 5: ferramentas (demo, telas, extrator)

**Arquivos:**
- Modificar: `ferramentas/demo/*.go` (identificadores Go; o SQL já foi na Tarefa 2)
- Modificar: `ferramentas/telas/telas.mjs` e `capturar.mjs` (`&bimestre=` passa a `&periodo=` nas rotas; descrições exibidas não mudam)
- Modificar: `ferramentas/extrator/*.go` e testes (chave `bimestre` do `carga.json` passa a `periodo`; **nomes de aba lidos da planilha não mudam**)

**Interfaces:**
- Consome: o mapa da Tarefa 3. No `carga.json`, `diasLetivos[].periodo` e os demais campos `bimestre` passam a `periodo`.

- [ ] **Passo 1: trocar identificadores Go nas ferramentas**, com o mesmo `sed` do Passo 1 da Tarefa 3, aplicado a `ferramentas/demo` e `ferramentas/extrator`. Trate à mão os minúsculos soltos e as tags `json:"bimestre"`.

Mantenha as strings que casam com o **nome das abas** da planilha. Para encontrá-las:
```bash
grep -rn "Bimestre\"\|bimestre\"" ferramentas/extrator/ler.go
```

- [ ] **Passo 2: URLs da ferramenta de telas**

```bash
sed -i -E 's/([?&])bimestre=/\1periodo=/g' ferramentas/telas/telas.mjs ferramentas/telas/capturar.mjs
grep -n "bimestre=" ferramentas/telas/*.mjs
```
Esperado: nenhuma linha.

- [ ] **Passo 3: vet e testes Go** (inclui `./ferramentas/...`). Esperado: todos passando, inclusive `ferramentas/extrator` (`carga_test.go`, `data_test.go`).

- [ ] **Passo 4: commit**

```bash
git add ferramentas
git commit -m "refactor(ferramentas): demo, telas e extrator usam período" -m "Refs: ADR-0017"
```

---

### Tarefa 6: documentação, capturas e conferência final

**Arquivos:**
- Modificar: `docs/arquitetura/api.md` (campos, parâmetros, rota e códigos de erro)
- Modificar: `docs/arquitetura/modelo-de-dados.md` (tabela `periodo`, colunas `periodo_id` e `periodo_corrigido`)
- Modificar: `docs/arquitetura/marcos/m1-*.md` … `m6-*.md`, acrescentando no topo, logo abaixo do cabeçalho: `> **Nota (2026-11-13, M7):** "bimestre" neste contrato corresponde a **período** no código, no banco e na API ([ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md)).`
- Modificar: `docs/rastreabilidade.md` (linha do M7)
- Modificar: `CLAUDE.md` (estado atual: M7 implementado)
- Modificar: `docs/README.md` (índice: contrato M7 e este plano)
- Gerar: capturas `docs/telas/m2`, `m3` e `m5`

- [ ] **Passo 1: atualizar `api.md` e `modelo-de-dados.md`**, trocando cada nome do mapa do contrato. Busque com `grep -n -i "bimestre" docs/arquitetura/api.md docs/arquitetura/modelo-de-dados.md`. Quando "bimestre" for o conceito, escreva "período (bimestre no modelo Brasil)".

- [ ] **Passo 2: notas nos contratos M1 a M6, rastreabilidade, CLAUDE.md e índice.** Na rastreabilidade, acrescentar a linha `| M7 (ADR-0017) | — | — | migração 000014 e API com periodoId | TestEsquemaSemBimestre, TestMigracao14Reversivel | ✅ |`. No CLAUDE.md, no "Estado atual", incluir "**M7 (bimestre → período)** implementado".

- [ ] **Passo 3: capturas.**
  - **Antes de capturar**, pare a API e o Vite de desenvolvimento, porque `npm run capturar` recria o banco `alcance_demo`, o mesmo do `.env`.
  - Depois rode:

    ```bash
    cd web && npm run build && cd ../ferramentas/telas && npm run capturar -- m2 && npm run capturar -- m3 && npm run capturar -- m5; cd ../..
    git diff --stat docs/telas/
    ```

  - Esperado: as telas iguais às anteriores. Abra as que mudaram e confirme que a diferença não vem do M7, por exemplo uma data relativa.

- [ ] **Passo 4: conferência final do contrato**

```bash
grep -rniE "bimestre" internal web/src ferramentas migracoes/000014* --include=*.go --include=*.ts --include=*.tsx --include=*.mjs --include=*.sql | grep -viE "\"[^\"]*bimestre|'[^']*bimestre|\`[^\`]*bimestre|>[^<]*bimestre" 
```
Esperado: nada além da própria migração 000014 e do teste de esquema, que citam o nome antigo de propósito. Rode também a suíte completa (Go e frontend) e registre a contagem final de testes.

- [ ] **Passo 5: commit**

```bash
# Só os arquivos desta tarefa: o responsável reorganiza docs/projeto-lastro/ em paralelo,
# e essas mudanças não entram neste commit.
git add docs/arquitetura/api.md docs/arquitetura/modelo-de-dados.md docs/arquitetura/marcos/ docs/rastreabilidade.md docs/telas/m2 docs/telas/m3 docs/telas/m5
# CLAUDE.md e docs/README.md têm mudanças do responsável em andamento: quem coordena o M7
# os atualiza e registra à parte, sem misturar as linhas dele.
git commit -m "docs(m7): api, modelo de dados, contratos e capturas com período" -m "Refs: ADR-0017"
```

---

## Autoavaliação do plano (feita em 2026-11-13)

- **Cobertura do contrato:**

  | Item do contrato | Tarefa |
  | --- | --- |
  | Passo 0 | 1 |
  | Banco | 2 |
  | Go, API e códigos de erro | 3 |
  | Frontend | 4 |
  | Ferramentas | 5 |
  | Documentos, capturas e conferência | 6 |
  | Fora do escopo | Restrições globais e guardas de texto |

- **Consistência de nomes:** `periodoId`, `periodoNumero`, `periodos`, `PERIODO_FECHADO`, `PERIODO_JA_FECHADO`, `/painel/periodos`, `usePeriodoId` e `?periodo=` são os mesmos nas Tarefas 3, 4 e 5.
- **Risco principal:** um `sed` trocar texto exibido. Cada tarefa tem a guarda e a busca final.
