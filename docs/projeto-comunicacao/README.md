# Alcance Comunica — documentação e prompts

> Origem: pedido do responsável pelo projeto em 2026-11-22 ([entrevista](../produto/entrevistas/2026-11-22-modulo-comunicacao.md), [D-165](../produto/decisoes-pendentes.md#d-165--módulo-de-comunicação-escola--família-)): "documentação para o desenvolvimento do app clip escola, onde o acesso é feito pelos pais, professores e coordenação. Esse módulo destina-se a gerenciar as comunicações entre as partes envolvidas."

Esta pasta reúne tudo o que existe sobre o **Alcance Comunica**, o módulo de comunicação escola ↔ família do Alcance: o estudo de necessidades, a especificação, a arquitetura, o plano de projeto, as decisões em aberto e os prompts para conduzir o desenvolvimento com o Claude Code.

**Estágio:** documentação. Nenhum código foi escrito, e o desenvolvimento só começa **depois da Fase 1 do Alcance** ([C-15](04-projeto/decisoes-pendentes.md#c-15--ordem-no-portfólio)).

> **Atualização de 2026-11-24.** Esta pasta foi escrita sobre uma árvore de trabalho antiga. No `main`, a ADR-0022 e a D-99 já tinham outros assuntos, e os identificadores do Comunica passaram a **ADR-0026** e **D-165**. O `main` também já entregou o segundo fator (M12), o idioma (M10) e o e-mail da coordenação (M13), que o Comunica deve aproveitar (D-174). Ver [estágio, seção 6](../produto/estagio-esforco-e-roadmap-plataforma.md#6-conciliação-da-documentação-do-comunica-com-o-main) e o [benchmark com a ClipEscola](../produto/benchmark-clipescola.md), que amplia a [referência de funcionalidades](01-estudo/referencia-de-funcionalidades.md).

## Nome e natureza (decididos em 2026-11-22)

- **Nome:** **Alcance Comunica** ([C-01](04-projeto/decisoes-pendentes.md#c-01--nome-do-produto)). É o título do aplicativo que as famílias instalam e do módulo dentro do Alcance. No código, o nome curto é `comunica`.
- **Não é um produto novo** ([C-02](04-projeto/decisoes-pendentes.md#c-02--produto-separado-ou-parte-do-alcance), [ADR-0026](../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md)). Nas palavras do responsável: "não é um produto novo, é apenas um título de referência para o apk". O Comunica é **parte do Alcance**: mesmo repositório, mesmo programa, mesmo banco de dados. Ele difere do Lastro, que é produto separado.
- "Clip Escola" foi só o nome de trabalho do pedido. ClipEscola é marca de uma plataforma existente e fica apenas como referência de mercado ([estudo, seção 2](01-estudo/estudo-de-necessidades.md#2-referência-de-mercado)).

## Em uma página

| Item | Resumo |
| --- | --- |
| O que é | Canal oficial da escola com as famílias: comunicados com ciência, conversas por aluno, notificações e painel de leitura |
| Quem acessa | **Responsáveis** (pais), pelo aplicativo Alcance Comunica; **professores** e **coordenação**, por telas novas dentro do Alcance |
| O que substitui | Agenda de papel, bilhetes, grupos de WhatsApp e e-mails soltos |
| Forma | Aplicativo no celular das famílias, feito com a mesma tecnologia web do Alcance; no Android, empacotado como APK; no iPhone, instalado pela tela inicial ([C-03](04-projeto/decisoes-pendentes.md#c-03--forma-do-aplicativo)) |
| Relação com o Alcance | Módulo do Alcance, ligado ou desligado por escola. Usa os alunos, as turmas, os responsáveis e os professores que o Alcance já tem; nada é cadastrado duas vezes |
| Stack | A do Alcance ([ADR-0001](../arquitetura/adr/0001-monolito-go-react-postgres.md)): Go, PostgreSQL 16, React + TypeScript, Docker |
| Idiomas | Português do Brasil e espanhol, desde o primeiro marco |
| Maior risco | O Alcance passa a ter contas de família e a ficar acessível pela internet. A área da família é isolada do registro pedagógico ([segurança e LGPD](03-arquitetura/seguranca-e-lgpd.md)) |

## Índice

| Documento | Para quê |
| --- | --- |
| [01-estudo/estudo-de-necessidades.md](01-estudo/estudo-de-necessidades.md) | Problema, referência de mercado, personas, jornadas, necessidades atendidas e o que fica fora |
| [01-estudo/referencia-de-funcionalidades.md](01-estudo/referencia-de-funcionalidades.md) | Comparação, função a função, com o aplicativo enviado como exemplo; lacunas e vantagens do Alcance |
| [02-especificacao/especificacao-modulo-comunicacao.md](02-especificacao/especificacao-modulo-comunicacao.md) | **Especificação do módulo**: atores e permissões, requisitos (`RFC-`), regras de negócio (`RNC-`), requisitos não funcionais (`RNFC-`), telas e casos de teste (`CTC-`) |
| [03-arquitetura/arquitetura.md](03-arquitetura/arquitetura.md) | Como o módulo se encaixa no Alcance: área da família, aplicativo, tempo real, notificações, implantação |
| [03-arquitetura/modelo-de-dados.md](03-arquitetura/modelo-de-dados.md) | Tabelas do Alcance reaproveitadas e tabelas novas |
| [03-arquitetura/api.md](03-arquitetura/api.md) | Rotas da família e rotas da equipe |
| [03-arquitetura/seguranca-e-lgpd.md](03-arquitetura/seguranca-e-lgpd.md) | Ameaças próprias de um canal com famílias, checklist e LGPD |
| [04-projeto/plano-de-projeto.md](04-projeto/plano-de-projeto.md) | Fases, marcos (`MC0`…), histórias (`HC-`), riscos e definição de pronto |
| [04-projeto/decisoes-pendentes.md](04-projeto/decisoes-pendentes.md) | Decisões e perguntas ao responsável (`C-01`…), com exemplo, opções e recomendação |
| [prompts/](prompts/README.md) | Prompts prontos para o Claude Code |
| [ADR-0026](../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md) | A decisão estrutural: o Comunica é módulo do Alcance, com área da família isolada |

## Identificadores

Para não colidir com os do registro pedagógico (`RF-`, `RN-`, `CT-`, `D-`, `H-`, `M`), o Comunica usa prefixos próprios:

| Prefixo | O que é | Exemplo |
| --- | --- | --- |
| `RFC-<SUB>-nn` | Requisito funcional | `RFC-COM-03` |
| `RNC-nn` | Regra de negócio | `RNC-06` |
| `RNFC-nn` | Requisito não funcional | `RNFC-02` |
| `CTC-nn` | Caso de teste | `CTC-14` |
| `C-nn` | Decisão ou pergunta de produto | `C-05` |
| `HC-nnn` | História | `HC-203` |
| `MCn` | Marco | `MC2` |

## Regras desta pasta

1. Valem as [regras da documentação do Alcance](../README.md#regras-da-documentação) e as regras inegociáveis do `CLAUDE.md`: tudo documentado, português do Brasil, identificadores citados, nenhum dado real de aluno (use A01…A12 e R01…R12 para responsáveis).
2. **Autoridade:** ADRs aceitas e decisões 🟢 → especificação → demais documentos.
3. Os valores marcados **(provisório)** são propostas da equipe à espera de resposta. Podem ser usados no desenho, mas não viram código antes da decisão.
4. Esta pasta **fica neste repositório**. Quando o desenvolvimento começar, os contratos de marco vão para `docs/arquitetura/marcos/` (`mc0-…`), as capturas para `docs/telas/` e as decisões estruturais para `docs/arquitetura/adr/`, como em qualquer módulo do Alcance.
