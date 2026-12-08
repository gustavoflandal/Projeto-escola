# Plataforma única — funcionalidades complementares

> Origem: pedidos do responsável em 2026-11-24 ([entrevista](../produto/entrevistas/2026-11-24-plataforma-unica-benchmark.md)): oferecer **todas as funcionalidades numa só contratação** (D-166) e "implementar a documentação para que possamos dar continuidade na complementação do projeto com as funcionalidades novas".
> Base: [benchmark com a ClipEscola](../produto/benchmark-clipescola.md) (lacunas `BC-01` a `BC-20`) e [estágio, esforço e roadmap](../produto/estagio-esforco-e-roadmap-plataforma.md).

Esta pasta especifica **o que falta construir para a plataforma cobrir o que o mercado oferece** e que ainda não tinha documento: ocorrências, secretaria acadêmica, cadastro pela família, captação e matrícula, saúde, educação infantil, rotina da família, atendimento agendado, chegada e saída, comunicação interna, lista de materiais, importação e API.

**Estágio:** documentação. Nenhum código. Os marcos começam depois da Onda 0 (fechar a versão 1.0) e seguem a ordem do [plano](04-projeto/plano-de-projeto.md).

## O que esta pasta não é

- **Não é um produto novo.** Cada funcionalidade tem um dono que já existe:

| Dono | O que recebe daqui | Onde o código fica |
| --- | --- | --- |
| **Alcance** (núcleo) | Ocorrências, estudante e secretaria, captação e pré-matrícula, saúde, nível infantil, comunicação interna, importação e API | Repositório do Alcance, marcos `M14` em diante |
| **Alcance Comunica** (módulo do Alcance) | Tudo o que a família vê ou responde: atualização cadastral, rotina infantil no app, recorrência, vídeo, cardápio, atendimento agendado, chegada, lista de materiais | Repositório do Alcance, módulo `comunica`, marcos `MC10` em diante |
| **Lastro** (produto acoplado) | Contrato e taxa da matrícula, rematrícula financeira, link de pagamento, loja | **Repositório do Lastro.** Aqui fica só a fronteira: [06-fronteira-lastro/](06-fronteira-lastro/requisitos-para-o-lastro.md) |

- **Não substitui** a especificação do Alcance nem a do Comunica. Ela as **estende**. Quando um marco daqui começar, o contrato vai para `docs/arquitetura/marcos/`, como qualquer outro.

## Índice

| Documento | Para quê |
| --- | --- |
| [01-visao/visao-e-escopo.md](01-visao/visao-e-escopo.md) | A oferta única, o pacote, os princípios, o mapa lacuna → dono → marco, o que fica condicionado a decisão |
| [02-especificacao/especificacao-funcionalidades-complementares.md](02-especificacao/especificacao-funcionalidades-complementares.md) | **Especificação**: atores, requisitos (`RFP-`), regras (`RNP-`), não funcionais (`RNFP-`), telas e casos de teste (`CTP-`) |
| [03-arquitetura/arquitetura-e-dados.md](03-arquitetura/arquitetura-e-dados.md) | Como cada bloco se encaixa: a entidade **estudante**, tabelas novas, rotas, eventos, LGPD por bloco |
| [04-projeto/plano-de-projeto.md](04-projeto/plano-de-projeto.md) | Marcos, histórias (`HP-`), dependências, esforço, definição de pronto |
| [04-projeto/decisoes-pendentes.md](04-projeto/decisoes-pendentes.md) | Perguntas ao responsável (`PU-01`…), com exemplo, opções e recomendação |
| [05-operacao/implantacao-comercial-e-suporte.md](05-operacao/implantacao-comercial-e-suporte.md) | BC-20: implantação em horas, suporte, central de ajuda |
| [06-fronteira-lastro/requisitos-para-o-lastro.md](06-fronteira-lastro/requisitos-para-o-lastro.md) | O que o Lastro precisa entregar para a oferta única, a registrar no repositório dele |
| [prompts/](prompts/README.md) | Prompts prontos para o Claude Code |

## Identificadores

Prefixos próprios, para não colidir com o Alcance (`RF-`, `RN-`, `D-`, `H-`, `M`), o Comunica (`RFC-`, `C-`, `HC-`, `MC`) e o Lastro (`Lastro:`):

| Prefixo | O que é | Exemplo |
| --- | --- | --- |
| `RFP-<SUB>-nn` | Requisito funcional | `RFP-OCO-02` |
| `RNP-nn` | Regra de negócio | `RNP-05` |
| `RNFP-nn` | Requisito não funcional | `RNFP-03` |
| `CTP-nn` | Caso de teste de aceite | `CTP-12` |
| `PU-nn` | Pergunta ou decisão de produto | `PU-07` |
| `HP-nnn` | História | `HP-141` |
| `BC-nn` | Lacuna do benchmark que originou o requisito | `BC-01` |
| `LP-nn` | Requisito pedido ao Lastro | `LP-03` |

Marcos: o Alcance continua a numeração a partir do **M14**; o Comunica, a partir do **MC10**. **Confira o `main` antes de abrir um contrato:** se algum desses números já tiver sido usado, renumere aqui primeiro.

## Regras desta pasta

1. Valem as [regras da documentação](../README.md#regras-da-documentação) e as **regras inegociáveis** do `CLAUDE.md`, sem exceção: autorização por vínculo com 404, auditoria, desativação lógica, dicionário pt-BR/es, LGPD de menores, separação pedagógico × financeiro.
2. **Autoridade:** ADRs aceitas e decisões 🟢 → especificação do Alcance → especificação do Comunica → esta pasta.
3. Valores marcados **(provisório)** são propostas à espera de resposta (`PU-`). Servem ao desenho, mas não viram código antes da decisão.
4. Dados de exemplo só fictícios: alunos A01…A30, responsáveis R01…R30.
5. Toda regra de escola é **configurável**, nunca fixa no código, no mesmo padrão da `RNC-17` do Comunica e do perfil de avaliação.
