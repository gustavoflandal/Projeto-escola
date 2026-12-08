# M7b — Motor de auditoria: plano de implementação

> Derivado de: [contrato do M7b](../../arquitetura/marcos/m7b-motor-de-auditoria.md) e [ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md). Escrito em 2026-11-13.
>
> O contrato traz o modelo de dados, as assinaturas (seção 10) e os testes nomeados (seção 11). Por isso, este plano só fatia a **ordem de execução (seção 12)** em tarefas, cada uma com um ciclo próprio de testes, revisão e commit. Execução orientada por subagentes, numa área isolada (`.worktrees/m7b`, branch `feat/m7b-auditoria`).

## Restrições globais

- As **regras inegociáveis 5, 7, 8, 9 e 12** do `CLAUDE.md` e a ADR-0018, inteira.
- **Mínimo obrigatório.** Nunca passa pela fila e nunca é desligado. Inclui os itens da D-56: parâmetros da escola e aula extra.
- **Segredo.** `ALCANCE_AUDITORIA_SEGREDO` nunca vai para log, banco, commit nem documento.
- **LGPD.** Nenhum dado de aluno vai além do identificador nos registros (regra 12).
- **Testes.** Todos rodam com PostgreSQL real e 0 SKIP. Funções puras com 100% de cobertura. Serviço com pelo menos 80%.
- **Decisões D-52 a D-58:** os valores provisórios do contrato, seção 17, foram aprovados.
- **Commits.** Conventional Commits, com `Refs: ADR-0018` e o rodapé de coautoria.

## Tarefas

| # | Tarefa | Seções do contrato | Agente (modelo) | Revisão |
| --- | --- | --- | --- | --- |
| 1 | Domínio e funções puras: `AcaoAuditoria`, `Cadeia`, `RegistroAuditoria`, `Ator`, `JSONCanonico`, `MACOrigem`, `Chave` e os vetores | 3, 7, 10, 11 | `dev-backend-go` (sonnet) | `seguranca-lgpd` (opus) |
| 2 | Migração `000015` (`up`/`down`) e `TestMigracao15Reversivel` | 3, 7 | `dba-postgres` (sonnet) | revisor (sonnet) |
| 3 | Repositório: inserção, `COPY`, selagem, percurso da cadeia, listagem, partições e corte | 3, 5, 7 | `dev-backend-go` (sonnet) | revisor (sonnet) |
| 4 | Motor: `Preparar`, mínimo, política em memória, fila, selador, retenção e verificação | 2, 5, 7 | `dev-backend-go` (sonnet) | `seguranca-lgpd` (opus) |
| 5 | Integração com os 9 serviços, decorador em `internal/aplicacao` e defeitos da seção 15 | 2, 15 | `dev-backend-go` (sonnet) | revisor (sonnet) |
| 6 | Transporte e configuração: cookie de dispositivo, catálogo e seus testes, middlewares, API, parada ordenada, `auditoria-verificar` e `ALCANCE_AUDITORIA_SEGREDO` | 4, 6, 8 | `dev-backend-go` (sonnet) | `seguranca-lgpd` (opus) |
| 7 | Frontend: cliente, `telas.json`, aviso de impressão, matriz, consulta, detalhe e integridade | 9 | `dev-frontend-react` (sonnet) | revisor (sonnet) |
| 8 | Demonstração, capturas (`--todos`), medição P6 e documentos da seção 16 | 1, 16 | `engenheiro-interfaces` (sonnet) | coordenador |

Ao fim: **revisão final do branch inteiro** (opus) e PR para `feat/painel-performance`.
