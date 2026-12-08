# Módulo de RH do Alcance — documentação

> Origem: pedido do responsável pelo projeto em 2026-12-05: "análise no projeto Alcance e documentação necessária para a implementação do projeto-rh, que é o módulo de recursos humanos. Foque nas necessidades de uma gestão de pessoal específica de uma escola."
>
> Derivado de: [CLAUDE.md](../../CLAUDE.md), [Especificação do Alcance](../projeto-alcance/Especificacao-Sistema-Alcance.md), [modelo de dados](../arquitetura/modelo-de-dados.md), [ADR-0026](../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md) e [ADR-0027](../arquitetura/adr/0027-financeiro-modulo-do-alcance.md).

Esta pasta reúne tudo o que existe sobre o **módulo de RH** do Alcance — a gestão de pessoal da escola: quadro de funcionários, atribuição de aulas e carga horária, ponto e jornada, afastamentos, férias, substituição de professor, documentos e conformidade legal, formação continuada, desempenho, admissão e desligamento, apuração para a folha e indicadores.

**Estágio:** documentação. **Nenhuma linha de código existe**, e o desenvolvimento só começa depois da Fase 1 do Alcance ([P-02](04-projeto/decisoes-pendentes.md#p-02--ordem-no-portfólio)). Nada aqui autoriza escrever código: a [ADR proposta](03-arquitetura/adr-0028-rh-modulo-do-alcance.md) precisa ser aceita pelo responsável, e as decisões 🔴 de [04-projeto/decisoes-pendentes.md](04-projeto/decisoes-pendentes.md) precisam de resposta.

## Em uma página

| Item | Resumo |
| --- | --- |
| O que é | A gestão de pessoal da escola dentro do Alcance: quem trabalha na escola, o que cada um leciona, quem está ausente hoje, quem cobre a aula, que documento está vencendo e quanto de formação cada professor tem |
| O problema | A escola controla isso em planilhas e pastas de papel, do mesmo jeito que controlava a chamada antes do Alcance. A falta do professor só aparece quando a aula já não aconteceu, e a atribuição de aulas é refeita à mão a cada ano |
| Quem usa | **Secretaria e RH** (operação diária), **direção e coordenação** (atribuição, substituição, desempenho), **cada funcionário** (autoatendimento: meu ponto, minhas férias, meus documentos) |
| O diferencial | O Alcance já sabe quais aulas existem (`grade_horaria`, `aula`), quem leciona cada disciplina (`turma_disciplina`) e quais aulas foram dadas (`chamada`). Nenhum sistema de RH genérico sabe disso. A **aula não dada por ausência de professor** é um dado que só este módulo consegue produzir |
| O que **não** é | **Não é folha de pagamento.** Não calcula salário, encargo, imposto, 13º nem rescisão, e não gera eSocial. Apura as variáveis do mês e **exporta** para quem faz a folha ([fronteira](01-estudo/fronteira-rh-financeiro-folha.md)) |
| Relação com o Alcance | Módulo do Alcance: mesmo repositório, banco, binário e implantação, ligado por escola e **desligado por padrão** ([ADR-0028 proposta](03-arquitetura/adr-0028-rh-modulo-do-alcance.md)). No código, o pacote é `pessoal` |
| Stack | A do Alcance ([ADR-0001](../arquitetura/adr/0001-monolito-go-react-postgres.md)): Go, PostgreSQL 16, React + TypeScript, Docker |
| Idiomas e países | Interface em `pt-BR` e `es` desde o primeiro marco ([ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md)). As **regras trabalhistas** nascem só com o modelo Brasil; Paraguai e Argentina entram por configuração, nunca por código ([P-03](04-projeto/decisoes-pendentes.md#p-03--países-na-primeira-entrega)) |
| Maior risco | O módulo guarda dado sensível de adulto (atestado, antecedentes, avaliação de desempenho) no mesmo banco que guarda nota de menor. A [segurança e LGPD](03-arquitetura/seguranca-e-lgpd.md) trata isso como requisito, não como detalhe |

## Índice

| Documento | Para quê |
| --- | --- |
| [01-estudo/estudo-de-necessidades.md](01-estudo/estudo-de-necessidades.md) | O problema, as 13 necessidades de uma escola, personas, jornadas, o que fica fora e por quê |
| [01-estudo/fronteira-rh-financeiro-folha.md](01-estudo/fronteira-rh-financeiro-folha.md) | Onde termina o RH e começam o módulo financeiro, a folha de pagamento e a contabilidade |
| [02-especificacao/especificacao-modulo-rh.md](02-especificacao/especificacao-modulo-rh.md) | **Especificação do módulo**: atores e permissões, requisitos (`RFP-`), regras de negócio (`RNP-`), requisitos não funcionais (`RNFP-`), telas e casos de teste (`CTP-`) |
| [03-arquitetura/arquitetura.md](03-arquitetura/arquitetura.md) | Como o módulo se encaixa no Alcance: camadas, pacote `pessoal`, fronteiras de dependência, o que lê do núcleo |
| [03-arquitetura/modelo-de-dados.md](03-arquitetura/modelo-de-dados.md) | Tabelas do Alcance reaproveitadas e tabelas novas, com chaves e restrições |
| [03-arquitetura/api.md](03-arquitetura/api.md) | Catálogo de rotas `/api/v1/pessoal/…` e as do autoatendimento |
| [03-arquitetura/seguranca-e-lgpd.md](03-arquitetura/seguranca-e-lgpd.md) | Dado sensível de funcionário, minimização, retenção, autorização e o catálogo de auditoria |
| [03-arquitetura/adr-0028-rh-modulo-do-alcance.md](03-arquitetura/adr-0028-rh-modulo-do-alcance.md) | **ADR proposta:** o RH é módulo do Alcance, sem folha de pagamento, com `funcionario` separado de `usuario` |
| [04-projeto/plano-de-projeto.md](04-projeto/plano-de-projeto.md) | Fases, marcos (`MP0`…), histórias (`HP-`), esforço, riscos e definição de pronto |
| [04-projeto/decisoes-pendentes.md](04-projeto/decisoes-pendentes.md) | Decisões e perguntas ao responsável (`P-01`…), com exemplo, opções e recomendação |
| [04-projeto/questionario-escola-pessoal.md](04-projeto/questionario-escola-pessoal.md) | Questionário para a escola-piloto e para a contabilidade: o que precisa ser confirmado antes de codificar |
| [prompts/](prompts/README.md) | Prompts prontos para conduzir o desenvolvimento com o Claude Code |

## Identificadores

Para não colidir com os do registro pedagógico (`RF-`, `RN-`, `CT-`, `D-`, `H-`, `M`), do financeiro (`Fin:`) nem do Comunica (`RFC-`, `RNC-`, `C-`, `HC-`, `MC`), o RH usa prefixos próprios. O `P` é de **pessoal**, nome do pacote no código.

| Prefixo | O que é | Exemplo |
| --- | --- | --- |
| `RFP-<SUB>-nn` | Requisito funcional | `RFP-ATR-04` |
| `RNP-nn` | Regra de negócio | `RNP-07` |
| `RNFP-nn` | Requisito não funcional | `RNFP-03` |
| `CTP-nn` | Caso de teste | `CTP-12` |
| `P-nn` | Decisão ou pergunta de produto | `P-05` |
| `HP-nnn` | História | `HP-104` |
| `MPn` | Marco | `MP2` |

Ao citar um identificador do RH fora desta pasta, use o prefixo `RH:` (`RH:RFP-ATR-04`, `RH:RNP-07`), como o financeiro usa `Fin:`.

### Subdomínios dos requisitos

| Sigla | Subdomínio |
| --- | --- |
| `CAD` | Cadastro funcional, cargos, vínculos e lotação |
| `ATR` | Atribuição de aulas e carga horária docente |
| `PON` | Ponto, jornada e escala |
| `AFA` | Afastamentos, licenças e férias |
| `SUB` | Substituição e cobertura de aula |
| `DOC` | Documentos funcionais e conformidade legal |
| `FOR` | Formação continuada |
| `DES` | Desempenho e desenvolvimento |
| `REC` | Recrutamento, admissão e desligamento |
| `APU` | Apuração do mês e exportação para a folha |
| `IND` | Indicadores e painel de gestão |
| `AUT` | Autoatendimento do funcionário |
| `ADM` | Administração do módulo |

## Regras desta pasta

1. Valem as [regras da documentação do Alcance](../README.md#regras-da-documentação) e as regras inegociáveis do [CLAUDE.md](../../CLAUDE.md): tudo documentado, português do Brasil, identificadores citados, nenhum dado real de aluno.
2. **Nenhum dado real de funcionário** nos documentos, nas capturas de tela nem nos testes. Use `F01`…`F12` para funcionários, como `A01`…`A12` para alunos e `R01`…`R12` para responsáveis.
3. **Autoridade:** ADRs aceitas e decisões 🟢 → especificação → demais documentos.
4. Os valores marcados **(provisório)** são propostas da equipe à espera de resposta. Podem ser usados no desenho, mas **não viram código** antes da decisão.
5. Toda citação de lei ou de convenção coletiva está marcada **(confirmar)** até a escola ou a contabilidade confirmar por escrito, registrada no [questionário](04-projeto/questionario-escola-pessoal.md). A equipe não é fonte jurídica, e nenhuma regra legal fica fixa no código.

## Integração pendente com o resto da documentação

Esta pasta foi criada sem alterar nenhum arquivo fora dela, a pedido do responsável. Quando a [ADR-0028](03-arquitetura/adr-0028-rh-modulo-do-alcance.md) for aceita, falta:

| Arquivo | O que acrescentar |
| --- | --- |
| [docs/README.md](../README.md) | Linha do módulo de RH na tabela de fontes e o aviso de colisão de prefixos (`RH:`) |
| [docs/arquitetura/adr/](../arquitetura/adr/) | Mover a ADR-0028 para cá e incluí-la no [índice](../arquitetura/adr/README.md). **Conferir antes** se os números 0022 a 0025, ausentes da pasta e do índice, estão reservados em alguma árvore de trabalho; se o 0028 estiver tomado, use o próximo livre |
| [docs/produto/decisoes-pendentes.md](../produto/decisoes-pendentes.md) | Item `D-nn` registrando o pedido do módulo de RH, apontando para esta pasta (como a D-165 faz com o Comunica) |
| [docs/produto/roadmap.md](../produto/roadmap.md) | O RH como fase posterior à Fase 1 do Alcance |
| [CLAUDE.md](../../CLAUDE.md) | Parágrafo do módulo, a regra inegociável do RH e o agente `especialista-pessoal` |

O prompt [00-preparar-o-repositorio.md](prompts/00-preparar-o-repositorio.md) executa essa integração.
