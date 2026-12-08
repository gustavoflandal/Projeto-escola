---
name: nova-adr
description: Registra uma decisão arquitetural (ADR) no padrão do projeto. Use quando uma decisão estrutural for tomada, quando o código precisar divergir da especificação ou quando um item de docs/produto/decisoes-pendentes.md for resolvido com impacto técnico.
---

# Nova ADR

## Quando criar
- Escolha de tecnologia, padrão ou estrutura que outros terão de seguir.
- Divergência deliberada da especificação (a ADR passa a prevalecer).
- Resolução de uma decisão pendente (`D-nn`) com impacto em código ou esquema.
- **Não** crie ADR para detalhe local e reversível de implementação.

## Passos
1. Descubra o próximo número: `ls docs/arquitetura/adr/` e pegue o maior + 1, com 4 dígitos.
2. Copie `docs/arquitetura/adr/0000-modelo.md` para `NNNN-titulo-em-kebab-case.md`.
3. Preencha:
   - **Título** no indicativo ("A nota é derivada…", "Usaremos…").
   - **Situação:** `Proposta` se ainda depende do usuário; `Aceita` só com a concordância dele.
   - **Origem:** os requisitos, regras e `D-nn` que motivaram.
   - **Contexto**, citando a especificação.
   - **Decisão**, em frases afirmativas e verificáveis.
   - **Alternativas**, com o porquê de cada uma não ter sido escolhida.
   - **Consequências**: positivas, custos, e o que muda no código e nos documentos.
4. Acrescente a linha no índice `docs/arquitetura/adr/README.md`.
5. Se resolveu um `D-nn`, atualize `docs/produto/decisoes-pendentes.md` (situação 🟢, decisão, link para a ADR).
6. Se a ADR substitui outra, marque a antiga como `Substituída por NNNN`. Nunca apague ADR.
7. Atualize os documentos derivados afetados (modelo de dados, API, CLAUDE.md, se mudar uma regra inegociável).

## Regra
Decisão que muda o comportamento visível ao usuário ou uma regra de cálculo **não** é decisão técnica: pergunte ao usuário antes de marcar como Aceita.
