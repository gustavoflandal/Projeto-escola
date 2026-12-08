# Prompt 06 — Telas e capturas

```text
Use o agente engenheiro-interfaces e, na conferência, o revisor-design-a11y.

Construa a tela <Tnn — nome> do Alcance Comunica conforme o contrato do marco e a seção
"Telas" da especificação. Telas da família ficam em web/src/familia; telas da equipe,
em web/src/paginas/comunica.

- Celular primeiro: 360 px de largura; depois tablet e computador.
- Tokens de docs/design/tokens.json; nenhum valor de cor ou espaçamento solto.
- Uma ação principal por tela; alvo de toque de 44 × 44 px; a cor nunca sozinha.
- Estados: vazio (explica o que vai aparecer), carregando, erro, sem rede.
- Linguagem para famílias: frases curtas, sem termo técnico, em pt-BR e es.
- Sem script nem estilo inline (CSP).

Gere as capturas com dados fictícios (A01…, R01…) em docs/telas/<mcn>/, nos dois
temas e nas três larguras, e acrescente a tela ao catálogo da ferramenta de capturas.
Rode a skill auditoria-a11y-ui e liste o que ficou pendente.
```
