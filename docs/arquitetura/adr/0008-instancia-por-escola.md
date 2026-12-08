# 0008 · Uma instância por escola na Fase 1

- **Situação:** Aceita em 2026-10-26 (D-08, [entrevista](../../produto/entrevistas/2026-10-26-alinhamento-inicial.md))
- **Data:** 2026-10-26
- **Origem:** Especificação, `escola` como "registro único", "Implantação"; D-08

## Contexto

A especificação modela uma única escola por banco e prevê implantação em contêineres, possivelmente na máquina da escola. A ambição comercial sugere várias escolas no futuro.

## Decisão

- Fase 1: **um banco por escola** (uma implantação ou um esquema por escola). As tabelas **não** recebem `escola_id`.
- A tabela `escola` tem exatamente uma linha.
- Reavaliar na Fase 2. A migração para multi-inquilino, se vier, acrescenta `escola_id` e, possivelmente, Row Level Security.

## Alternativas

| Alternativa | Trade-off |
| --- | --- |
| Multi-inquilino desde já (`escola_id` em tudo) | Prepara o SaaS, mas toda consulta e todo teste de autorização ganham uma dimensão a mais antes de existir a segunda escola |
| Esquema por escola no mesmo banco | Meio-termo operacional; migrações rodam N vezes |

## Consequências

Simplicidade máxima na Fase 1. Custo de migração futuro conhecido e limitado.
