---
name: auditoria-a11y-ui
description: Checklist de acessibilidade (WCAG 2.1 AA, RNF-12) e usabilidade em tablet para telas do Alcance. Use ao concluir ou revisar qualquer tela ou componente novo/alterado do frontend.
---

# Auditoria de acessibilidade e usabilidade

Marque cada item com evidência (código, teste ou captura).

**Significado e cor**
- [ ] Toda célula de estado traz a letra; `aria-label` por extenso ("Presente", "Falta justificada").
- [ ] `NA` âmbar, nunca vermelho. Contraste de texto ≥ 4,5:1 e de componentes ≥ 3:1 nos dois temas (`web/src/estilos/contraste.test.ts` cobre os tokens).

**Teclado e foco**
- [ ] Tudo operável sem mouse; ordem de tabulação lógica; foco visível (`:focus-visible`) nos dois temas.
- [ ] Grades: setas entre células, espaço alterna, sem armadilha de foco. Diálogos prendem o foco e fecham com Esc, devolvendo o foco ao gatilho.

**Semântica**
- [ ] Um `h1` por tela, hierarquia sem saltos; landmarks (`header`, `nav`, `main`).
- [ ] Todo campo com `label` associado; erro ligado por `aria-describedby`; obrigatório indicado em texto.
- [ ] Mensagens de salvamento/erro em `role="status"` ou `role="alert"`. Tabelas com `th scope`.
- [ ] Imagens com `alt`; ícones decorativos com `aria-hidden`.

**Toque e responsividade**
- [ ] Alvos ≥ 44 × 44 px com espaço entre eles; nenhuma ação só por hover.
- [ ] Sem rolagem horizontal da página em 768 px (a grade rola dentro do próprio contêiner).
- [ ] Zoom de 200% sem perda de conteúdo; respeita `prefers-reduced-motion`.

**Estados**
- [ ] Carregando, vazio, erro e sucesso presentes e legíveis; nota nula "—".

Falha vira correção imediata ou item no relatório; nunca "ok" sem evidência.
