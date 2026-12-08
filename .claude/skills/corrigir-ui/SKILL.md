---
name: corrigir-ui
description: Fluxo para desenvolver, corrigir e aprimorar interface no Alcance (bug visual, alinhamento, responsividade, estado de carregamento/vazio/erro, interação). Use ao receber qualquer pedido de ajuste de tela ou componente do frontend.
---

# Corrigir e aprimorar UI

## 1. Diagnosticar
- Localize a tela em `web/src/paginas/<módulo>/` e os componentes em `web/src/componentes/`.
- Veja as classes em `web/src/estilos/componentes.css` e `base.css`. **Grep os usos** de uma classe antes de alterá-la: CSS compartilhado afeta outras telas.
- Suba o sistema (`docker compose up -d --wait`, `go run ./cmd/servidor`, `cd web && npm run dev`, em http://localhost:5180) e reproduza. Para ver sem navegar, use as capturas: `cd web && npm run build && cd ../ferramentas/telas && npm run capturar -- <marco>`.
- Classifique a causa: dado (API), estado (React), estilo (CSS), semântica/a11y ou desempenho.

## 2. Corrigir
- Menor mudança que resolve a causa. Prefira reaproveitar classe ou componente existente.
- Valores só por tokens (`var(--...)`). Nada de hexadecimal nem `px` fora da escala.
- Layout: flex/grid com `gap`; grupos de botões em `.acoes` (horizontal, `flex-wrap`); formulários curtos em linha (`.formulario__grade`).
- Todo componente de dados trata: carregando, vazio, erro, sucesso.
- Controles nativos (`button`, `label`, `select`) antes de `div` com `role`.

## 3. Verificar (evidência, não opinião)
```
cd web && npm run typecheck && npm run lint && npm test
```
- Conferir em 1280 px, 1024 px (tablet paisagem) e 768 px (tablet retrato), nos temas claro e escuro.
- Rodar a skill `auditoria-a11y-ui` nas telas tocadas.
- Capturas em `docs/telas/<marco>/` e entrada em `ferramentas/telas/telas.mjs`.

## 4. Entregar
Resumo com causa, arquivos tocados, saída real dos comandos, capturas geradas e documentação atualizada. Se algo não pôde ser verificado, diga.
