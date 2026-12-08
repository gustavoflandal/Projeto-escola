---
name: documentar
description: Registra em docs/ toda decisão, resposta do usuário, descoberta, análise ou mudança de comportamento, na subpasta certa e com o formato do projeto. Use ao final de toda tarefa, sempre que o usuário responder a uma pergunta, ao investigar dados e ao alterar uma regra. A documentação é o pilar mestre do Alcance.
---

# Documentar

Determinação do responsável pelo projeto: **tudo é documentado, de forma clara, dentro de `docs/`, em subpastas.** Uma tarefa não termina com a documentação desatualizada.

## 1. Classifique o que aconteceu

| Aconteceu… | Registre em | Como |
| --- | --- | --- |
| O usuário respondeu a perguntas ou tomou decisões | `docs/produto/entrevistas/AAAA-MM-DD-assunto.md` **e** `docs/produto/decisoes-pendentes.md` | Tabela pergunta → resposta → registro; item `D-nn` com 🟢, data e origem |
| Surgiu uma dúvida sem resposta | `docs/produto/decisoes-pendentes.md` | Novo `D-nn` com pergunta, impacto, proposta e marco; atualize a tabela-resumo |
| Decisão estrutural ou divergência da especificação | `docs/arquitetura/adr/` | Skill `nova-adr`; atualize o índice |
| Investigação de dados, desempenho ou incidente | Subpasta do tema (`migracao/`, `qualidade/`, `engenharia/`…) | Documento próprio com data, método, achados e consequências |
| Mudou entidade ou campo | `docs/arquitetura/modelo-de-dados.md` | — |
| Mudou ou criou rota | `docs/arquitetura/api.md` | — |
| Mudou uma regra de cálculo | ADR + `.claude/skills/regras-de-calculo` + `docs/qualidade/estrategia-de-testes.md` | Casos de teste novos ou ajustados |
| Concluiu uma história | `docs/rastreabilidade.md` e `docs/produto/backlog-fase-1.md` | Situação ✅ |
| Novo comando ou variável de ambiente | `docs/engenharia/ambiente-de-desenvolvimento.md` e seção "Comandos" do `CLAUDE.md` | — |
| Documento novo | `docs/README.md` (índice) | Uma linha na tabela da seção correta |

## 2. Escreva com clareza
- Comece documentos derivados com `> Derivado de: …` ou `> Origem: …`.
- Português do Brasil; frases diretas; tabelas para comparações; Mermaid para fluxos.
- Cite identificadores (`RF-`, `RN-`, `CT-`, `ADR-`, `D-`, `H-`) e use links relativos.
- **Nunca** coloque nome real de aluno; use A01…A12.

## 3. Mantenha a coerência
- Procure referências afetadas: `Grep` pelo identificador alterado (ex.: `ADR-0003`, `D-05`, `RN-04`) em `docs/`, `.claude/` e `CLAUDE.md`, e atualize cada uma.
- Não apague histórico: decisão revista fica marcada como substituída, com o link para a nova.
- Valide os links relativos depois de criar ou mover arquivos.

## 4. Feche
Na resposta ao usuário, liste os documentos criados ou alterados.
