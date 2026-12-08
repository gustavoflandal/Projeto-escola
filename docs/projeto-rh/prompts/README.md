# Prompts — Módulo de RH

> Prompts curtos, para colar no Claude Code **neste repositório** (o RH é módulo do Alcance, [P-01](../04-projeto/decisoes-pendentes.md#p-01--natureza-do-módulo)). Cada um aponta para os documentos em vez de repetir o conteúdo deles.

## Ordem de uso

| # | Prompt | Quando |
| --- | --- | --- |
| 01 | [Responder às decisões](01-responder-decisoes.md) | Agora. As 🔴 (`P-01`, `P-02`, `P-03`, `P-05`, `P-06`, `P-09`) bloqueiam o início |
| 02 | [Revisar a ADR-0028](02-revisar-a-adr-0028.md) | Depois das decisões, antes de qualquer código |
| 00 | [Preparar o repositório](00-preparar-o-repositorio.md) | Quando a Fase 1 do Alcance estiver entregue e a ADR aceita |
| 06 | [Agentes e skills](06-agentes-e-skills.md) | Antes do MP0 |
| 03 | [Contrato de marco](03-contrato-de-marco.md) | Antes de cada marco |
| 04 | [Implementar marco](04-implementar-marco.md) | Com o contrato aprovado |
| 05 | [Revisão de segurança](05-revisao-de-seguranca.md) | Obrigatória ao fim do MP0, do MP3 e do MP4 |
| 07 | [Telas e capturas](07-telas-e-capturas.md) | A cada tela nova |

## Como usar

- Troque o que está entre `<…>` antes de colar.
- Um prompt por sessão. Ao terminar, peça a skill `documentar`.
- Se o Claude propuser regra de pessoal que não está na especificação, a resposta certa é registrar uma pergunta `P-nn`, **não** implementar.
- Se o Claude propuser qualquer cálculo de salário, encargo ou imposto, pare: viola a [ADR-0028, item 3](../03-arquitetura/adr-0028-rh-modulo-do-alcance.md).
- Valem todas as regras do `CLAUDE.md`. Os prompts só acrescentam o que é próprio do RH.
