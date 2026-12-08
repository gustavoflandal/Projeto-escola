# Prompt 00 — Preparar o repositório

Pré-requisito: Fase 1 do Alcance entregue (C-15, decidida em 2026-11-22). Não escreve código de funcionalidade.

```text
Prepare o repositório do Alcance para receber o módulo Alcance Comunica.

Leia docs/projeto-comunicacao/README.md, a especificação, a arquitetura e a
docs/arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md.

1. O CLAUDE.md e o docs/design/README.md estão com marcadores de conflito de mesclagem
   (<<<<<<< Updated upstream … >>>>>>> Stashed changes). Mostre-me as duas versões de
   cada trecho e resolva só depois da minha escolha.
2. Acrescente ao CLAUDE.md:
   - em "O que é o projeto", um parágrafo sobre o Alcance Comunica (módulo, não produto;
     desligado por padrão; ADR-0026);
   - em "Fontes da verdade", a especificação do Comunica, valendo para o módulo;
   - em "Regras inegociáveis", as regras 14 a 17: área da família isolada (RFC-ACE-11);
     nada publicado é reescrito (RNC-02); notificação sem dado pessoal (RNC-06);
     o Comunica não cobra nem pune (RNC-09); regra de escola é configuração, nunca valor
     fixo no código (RNC-17);
   - em "Estrutura planejada", as pastas da seção 4 da arquitetura;
   - em "Como trabalhar", os prefixos RFC-, RNC-, CTC-, C-, HC-, MC.
3. Em docs/produto/roadmap.md e backlog, registre o Comunica como fase própria,
   na posição decidida na C-15, com os marcos MC0 a MC9.
4. Atualize docs/README.md e docs/arquitetura/visao-geral.md (uma seção "Alcance Comunica"
   apontando para a arquitetura do módulo).

Não crie migração, pacote Go nem tela. Ao fim, use a skill documentar e liste o que mudou.
```
