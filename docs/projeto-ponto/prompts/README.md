# Prompts — Módulo de Ponto

> Prompts curtos, para colar no Claude Code **neste repositório** (o Ponto é módulo do Alcance). Cada um aponta para os documentos em vez de repetir o conteúdo deles.

## Ordem de uso

| # | Prompt | Quando |
| --- | --- | --- |
| 00 | [Sincronizar com o RH](00-sincronizar-com-o-rh.md) | **Primeiro de todos.** Migra os requisitos `RFP-PON-*` do RH para cá e desfaz a sobreposição |
| 02 | [Responder às decisões](02-responder-decisoes.md) | As 🔴 (`T-01`, `T-02`, `T-03`, `T-05`, `T-07`, `T-08`, `T-10`) bloqueiam o início |
| 03 | [Revisar a ADR-0029](03-revisar-a-adr-0029.md) | Depois das decisões, antes de qualquer código |
| 01 | [Preparar o repositório](01-preparar-o-repositorio.md) | Quando o RH `MP1` estiver entregue e a ADR aceita |
| 07 | [Agentes e skills](07-agentes-e-skills.md) | Antes do `MT0` |
| 04 | [Contrato de marco](04-contrato-de-marco.md) | Antes de cada marco |
| 05 | [Implementar marco](05-implementar-marco.md) | Com o contrato aprovado |
| 08 | [Protótipo do coletor](08-prototipo-do-coletor.md) | Antes de fechar a tecnologia do APK (`MT3`) |
| 06 | [Revisão de segurança](06-revisao-de-seguranca.md) | Obrigatória no `MT0`, `MT3` e `MT4` |
| 09 | [Conformidade nível 2](09-conformidade-nivel-2.md) | **Só** se o responsável decidir o nível 2 em `T-01` |

## Como usar

- Troque o que está entre `<…>` antes de colar.
- Um prompt por sessão. Ao terminar, peça a skill `documentar`.
- Se o Claude propuser regra de jornada que não está na especificação, a resposta certa é registrar uma pergunta `T-nn`, **não** implementar.
- Se o Claude propuser **alterar ou apagar uma marcação**, pare: viola a `RNT-03` e a ADR-0029, item 3.
- Se o Claude escrever "conforme a Portaria 671" em qualquer tela, relatório ou texto antes do `MT8`, pare: viola a `RNT-19`.
- Se o Claude propuser qualquer cálculo em dinheiro, pare: viola a `RNT-13`.
