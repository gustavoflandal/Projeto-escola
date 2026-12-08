# 0004 · Autorização por vínculo, com 404 para recurso fora do alcance

- **Situação:** Aceita
- **Data:** 2026-10-26
- **Origem:** Especificação, "Atores e permissões", "Segurança › Autorização"; CT-20 a CT-25

## Contexto

O professor deve ver só as turmas em que leciona, sem configuração manual. O identificador na URL não pode servir de atalho para dados de outra turma.

## Decisão

1. O alcance de um usuário deriva de `turma_disciplina.professor_id` (vínculo docente) e de `turma.regente_id` (regência). Coordenação e administrador têm alcance de escola.
2. A verificação acontece na **camada de serviço**, pelo pacote `internal/servico/autorizacao`, chamada no início de cada operação. O middleware HTTP só garante a sessão.
3. Recurso identificado por aluno, objetivo, anexo ou chamada: o serviço resolve **primeiro** a turma de origem, depois confere o vínculo.
4. Sem vínculo: erro de domínio `ErrNaoEncontrado` → **404**. Com vínculo e sem permissão para a ação: `ErrProibido` → **403**.
5. As consultas de listagem filtram pelo alcance **no SQL** (junção com o vínculo), e não depois, em memória.
6. Perfil e vínculos vêm da sessão, nunca da requisição.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| RBAC por perfil apenas | Não isola o professor por turma e disciplina |
| Verificar só no middleware | O middleware não conhece a turma de um `alunoId` sem consultar; a regra se espalharia |
| Row Level Security do PostgreSQL | Possível no futuro como defesa em profundidade; complica pool de conexões e testes na Fase 1 |
| Sempre 403 | Revela a existência do recurso (enumeração) |

## Consequências

- Todo serviço novo precisa de um teste de autorização (skill `checklist-autorizacao`).
- O agente `seguranca-lgpd` revisa toda rota nova.
