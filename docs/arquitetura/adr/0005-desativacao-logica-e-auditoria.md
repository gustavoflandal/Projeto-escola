# 0005 · Desativação lógica e auditoria somente de inserção

- **Situação:** Aceita
- **Data:** 2026-10-26
- **Origem:** RN-09; Regras de acesso 4 e 5; RNF-15; RF-ANX regra 2

## Contexto

O defeito central da planilha é a referência quebrada ao excluir linhas. A especificação exige histórico preservado e trilha de toda alteração em chamada, avaliação e objetivo.

## Decisão

1. Aluno, turma, objetivo e disciplina com histórico **nunca** sofrem `DELETE`. Eles recebem `ativo = false` (com `data_saida` no caso do aluno). As rotas `DELETE` da API executam desativação.
2. Objetivo desativado sai do numerador e do denominador, inclusive retroativamente (CT-06). As avaliações dele permanecem no banco.
3. Anexo excluído: remoção lógica (`excluido_em`) por 30 dias, depois remoção física por rotina agendada.
4. A tabela `auditoria` registra usuário, entidade, id, ação, `valor_anterior` e `valor_novo` (`jsonb`), momento e IP. O papel de banco da aplicação **não** tem `UPDATE` nem `DELETE` nela.
5. A auditoria é gravada **na mesma transação** da alteração, pelo serviço (não por gatilho), para registrar o usuário da sessão.
6. Objetos auditados: chamada, avaliação, objetivo (no mínimo), fechamento e reabertura, exportações com nome de aluno.

> **Estendida pela ADR-0018 (M7b), itens 4 a 6:** a tabela passa a ser particionada, com mínimo obrigatório gravado na transação, captura configurável além dele, selagem única e cadeia de integridade. A regra de nunca apagar permanece.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Gatilhos de auditoria no banco | Não conhecem o usuário da aplicação sem variável de sessão; menos explícitos para testar |
| Exclusão física com `ON DELETE CASCADE` | Apaga histórico, exatamente o defeito da planilha |

## Consequências

- As consultas filtram `where ativo` por padrão. Listagens com inativos são explícitas (`?incluirInativos=true`).
- As unicidades valem "entre ativos" via índice parcial.
- A auditoria cresce sem parar; é preciso definir retenção alinhada à LGPD (5 anos).
