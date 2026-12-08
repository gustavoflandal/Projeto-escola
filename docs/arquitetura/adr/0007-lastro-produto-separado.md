# 0007 · O Lastro é um produto separado, acoplável por contrato e eventos

- **Situação:** Substituída por [0027](0027-financeiro-modulo-do-alcance.md) — o financeiro passou a ser módulo do Alcance em 2026-11-25. As **proibições** do item 6 continuam valendo integralmente
- **Data:** 2026-10-26
- **Origem:** Especificação do Lastro, "Independência e acoplamento" e "Arquitetura do acoplamento"

## Contexto

O financeiro tem outro comprador, outro risco (obrigação fiscal, integração bancária) e outro ritmo de mudança. A escola pode querer só um dos dois produtos.

## Decisão

1. O Lastro tem **banco, binário e implantação próprios**. Ele não compartilha tabelas com o Alcance; mantém cópia local de aluno, responsável e turma, com `origem` e `id_externo`.
2. O Alcance publica: (a) uma API de **leitura** versionada (aluno, turma e ano letivo, responsável, situação de matrícula); (b) quatro **eventos** (`matricula.efetivada`, `matricula.encerrada`, `turma.alterada`, `ano_letivo.aberto`), com entrega ao menos uma vez. Sem assinante, os eventos são descartados.
3. O Alcance **nunca** consulta o Lastro, e nenhuma tela pedagógica depende dele.
4. Identidade compartilhada por OIDC quando acoplados (provedor: Alcance, ver L-03). Os papéis **não** são compartilhados.
5. O sistema de design é um só, com os mesmos tokens. Cada produto tem a própria marca.
6. Proibições verificadas por teste (CF-41, CF-50 a CF-56): o Lastro não escreve no núcleo, não bloqueia operação pedagógica, não expõe dívida ao professor, não marca o aluno e não retém documento escolar.

## Consequências

- Na Fase 1 do Alcance, **nada** do Lastro é construído. O único preparo é manter o domínio de aluno e matrícula limpo o bastante para emitir eventos depois.
- A entidade `responsavel` já existe no Alcance desde a Fase 1 (D-07), sem CPF nem endereço. O responsável **financeiro**, com CPF, é cadastrado no Lastro.
- O repositório do Lastro pode ser outro, ou outra raiz neste repositório (`/lastro`). Decidir ao iniciar o produto. **Decidido em 2026-11-19:** repositório próprio ([ADR-0021](0021-lastro-em-repositorio-proprio.md)).
