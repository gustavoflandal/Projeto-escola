# Contrato do Marco M6 — Migração e Aceite

> **Nota (2026-11-13, M7):** "bimestre" neste contrato corresponde a **período** no código, no banco e na API ([ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md)).

> Escrito antes do código, em 2026-10-27.
> Derivado de: [backlog H-601…H-604](../../produto/backlog-fase-1.md#m6--migração-e-aceite),
> [análise da planilha](../../migracao/analise-planilha-2026.md),
> [plano de migração](../../migracao/plano-migracao-planilha-2026.md).

## Objetivo

Carregar a planilha `CHAMADA 4ºB - 2026.xlsx` em homologação, conferir as 144 notas e operar
um bimestre inteiro sem recorrer à planilha. É o critério de saída da Fase 1.

## Ferramenta CLI — `ferramentas/extrator`

Binário Go standalone (não faz parte do servidor). Quatro subcomandos:

```
extrator ler      --planilha <xlsx> --saida carga.json --relatorio inconsistencias.md
extrator anonimizar --entrada carga.json --saida carga-anon.json
extrator carregar   --entrada carga.json --banco <dsn>
extrator conferir   --entrada carga.json --banco <dsn> --relatorio conferencia.md
```

### `ler` — leitura pura, sem tocar no banco

Entrada: o arquivo `.xlsx` com dados reais (nunca entra no Git).
Saída:

- `carga.json` — JSON intermediário com toda a informação mapeada (sem dados brutos da planilha).
- `inconsistencias.md` — relatório em Markdown: células ambíguas, alunos sem marcação, objetivos
  duplicados, datas fora de bimestre. A professora revisa antes de `carregar`.

Estrutura de `carga.json`:

```json
{
  "escola":    { "nome": "...", "anoLetivo": 2026 },
  "turma":     { "nome": "4ºB", "periodo": "manhã" },
  "alunos":    [{ "numero": 1, "nome": "..." }],
  "diasLetivos": [{ "data": "2026-02-10", "bimestre": 1, "semRegistro": false }],
  "chamadas":  [{ "data": "...", "alunoNumero": 1, "estado": "P" }],
  "disciplinas": [{ "nome": "Língua Portuguesa", "area": "Linguagens", "bimestre": 1,
                    "objetivos": [{ "ref": "LP1", "descricao": "..." }],
                    "avaliacoes": [{ "alunoNumero": 1, "objIndice": 0, "estado": "A" }] }],
  "conteudos": [{ "data": "...", "disciplina": "...", "descricao": "..." }]
}
```

### `anonimizar` — para testes e CI

Substitui nomes reais por A01…A12. Gera `carga-anon.json` que pode entrar no Git.

### `carregar` — carga transacional no banco

Usa o banco de homologação. Uma transação: ou tudo, ou nada (CT-35).
Reutiliza os mesmos serviços de domínio da aplicação (validações, auditoria).
Usuário de auditoria: `"migração"` (string literal no campo `usuario_id`).

Ordem de carga:
1. Escola + ano letivo (usa o que já existe, por nome).
2. Turma + vínculos de disciplina.
3. Alunos (número único dentro da turma).
4. Dias letivos (sem duplicatas — idempotente).
5. Chamadas (ignora dia sem registro histórico: `chamada.estado` não inserido; `dia_letivo.sem_registro_historico = true`).
6. Objetivos (catálogo + vínculo com a turma).
7. Avaliações (A/NA/NAV por célula de planilha).
8. Conteúdo diário.

### `conferir` — verificação pós-carga

Chama `CalcNota` do pacote `calculo` para cada aluno × disciplina × bimestre e compara com os
valores de "% Atingido" das abas da planilha (vindos de `carga.json`).
Gera `conferencia.md` com três seções:

1. **Iguais** (esperado: 119 das 144 notas).
2. **"—" conforme esperado** (25 notas: HIS/CIÊ 1º bim + A10/MAT 1º bim).
3. **Divergências não previstas** (esperado: zero; qualquer entrada aqui bloqueia a migração).

## Modelo de dados — sem novas migrações SQL

O M6 não adiciona colunas nem tabelas. Usa tudo que já existe (M0 a M5).
Comportamento novo:

- `dia_letivo` tem coluna `sem_registro_historico` (booleano, padrão `false`).
  **Migração necessária** apenas se a coluna não existir — verificar schema atual.

## Casos de teste cobertos (H-601)

| CT | Descrição |
|---|---|
| CT-40 | `ler` com planilha real: JSON gerado tem 12 alunos, 202 dias, 6 disciplinas × 4 bimestres |
| CT-41 | 119 notas iguais ao "% Atingido" (1ª casa decimal, critério `cadastrados`) |
| CT-42 | 25 notas como `nil` conforme análise |
| CT-43 | Faltas por aluno batem com tabela da análise: `5,5,3,16,3,9,0,2,7,5,5,1` |
| CT-44 | Contagem de objetivos por bloco (23 blocos) bate com análise |

## Dependências externas

- `github.com/tealeg/xlsx` ou `github.com/xuri/excelize/v2` para leitura de `.xlsx`.
  Preferência: `excelize/v2` (mais mantido, lida bem com fórmulas e valores em cache).
- Sem dependências novas na aplicação principal; só no binário do extrator.

## O que este marco **não** inclui

- Interface web para o extrator (é CLI).
- Migração de Língua Inglesa e Educação Física com objetivos (não há na planilha; entram como
  `turma_disciplina` sem objetivos, professor a definir).
- Dados de responsáveis (D-07: não existem na planilha).
- Qualquer alteração nas rotas HTTP do servidor.
