---
name: tokens-e-tema
description: Como usar e evoluir os tokens de design e os temas claro/escuro do Alcance sem quebrar o CSS gerado. Use ao tocar em cor, tipografia, espaçamento, raio ou tema no frontend.
---

# Tokens e tema

- **Fonte única:** `docs/design/tokens.json`. `npm run tokens` (em `web/`) gera `web/src/estilos/tokens.css`. **Nunca edite o CSS gerado.**
- Valor visual novo: adicione ao `tokens.json`, rode `npm run tokens` e `npm test` (o teste de contraste valida os pares) e documente em `docs/design/README.md`.
- Em componentes, só `var(--token)`. Se faltar token, crie o token; não use valor solto.
- Tema: aplicado antes da pintura por `web/public/tema-inicial.js` (sem script inline, por causa da CSP); lógica em `web/src/tema/`. Todo componente novo precisa funcionar em claro e escuro: confira nos dois.
- Tipografia: Figtree (texto) e IBM Plex Mono (números e códigos), fontes locais. Não importe fonte de CDN.
- Estilos compartilhados ficam em `web/src/estilos/componentes.css`; reuse classes (`.acoes`, `.formulario__grade`) antes de criar novas, nomeadas em português (ex.: `.grade__celula`).
