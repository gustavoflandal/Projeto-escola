# Prompts — Alcance Comunica

> Origem: pedido do responsável em 2026-11-22. Prompts curtos, para colar no Claude Code **neste repositório** (o Comunica é módulo do Alcance, C-02). Cada um aponta para os documentos em vez de repetir o conteúdo deles.

## Ordem de uso

| # | Prompt | Quando |
| --- | --- | --- |
| 01 | [Responder às decisões](01-responder-decisoes.md) | Quando quiser fechar as que faltam (C-04 a C-14, C-21). Nenhuma bloqueia o início |
| 00 | [Preparar o repositório](00-preparar-o-repositorio.md) | Quando a Fase 1 do Alcance estiver entregue (C-15) |
| 02 | [Revisar a ADR-0026](02-revisar-a-adr-0026.md) | Antes do contrato do MC0 |
| 07 | [Agentes e skills](07-agentes-e-skills.md) | Antes do MC0 |
| 03 | [Contrato de marco](03-contrato-de-marco.md) | Antes de cada marco |
| 04 | [Implementar marco](04-implementar-marco.md) | Com o contrato aprovado |
| 06 | [Telas e capturas](06-telas-e-capturas.md) | A cada tela nova |
| 05 | [Revisão de segurança](05-revisao-de-seguranca.md) | Ao fim de cada marco |

## Como usar

- Troque o que está entre `<…>` antes de colar.
- Um prompt por sessão. Ao terminar, peça a skill `documentar`.
- Se o Claude propuser regra de negócio que não está na especificação, a resposta certa é registrar uma pergunta `C-nn`, não implementar.
- Valem todas as regras do `CLAUDE.md`. Os prompts só acrescentam o que é próprio do Comunica.
