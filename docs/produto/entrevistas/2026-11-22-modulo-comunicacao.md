# Entrevista — módulo de comunicação escola ↔ família

**Data:** 2026-11-22 · **Com:** Gustavo Landal (responsável pelo projeto) · **Assunto:** documentação para o desenvolvimento de um aplicativo de comunicação entre pais, professores e coordenação.

> Origem: pedido direto do responsável, sem rodada de perguntas. As perguntas que o pedido deixou abertas estão em [projeto-comunicacao/04-projeto/decisoes-pendentes.md](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md).

## Pedido

"Crie a documentação para o desenvolvimento do app clip escola, onde o acesso é feito pelos pais, professores e coordenação. Esse módulo destina-se a gerenciar as comunicações entre as partes envolvidas. Crie uma nova pasta dentro do projeto para a documentação e prompts."

## O que foi registrado

| Ponto do pedido | Leitura da equipe | Registro |
| --- | --- | --- |
| "app clip escola" | Nome de trabalho. ClipEscola é marca de uma plataforma existente; serve de referência de mercado, e o nome do produto fica em aberto | [C-01](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-01--nome-do-produto) |
| "acesso pelos pais, professores e coordenação" | Três perfis de uso, mais o administrador; alunos fora da Fase 1 | Especificação, "Atores e permissões"; [C-04](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-04--alunos-acessam) |
| "gerenciar as comunicações entre as partes" | Comunicados com ciência, conversas por aluno e notificações | Especificação, requisitos `RFC-COM`, `RFC-CNV`, `RFC-NOT` |
| "esse módulo" | Proposto de início como produto acoplável, no padrão do Lastro; **revisto** na segunda parte da conversa | [C-02](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-02--produto-separado-ou-parte-do-alcance) |
| "nova pasta dentro do projeto para a documentação e prompts" | `docs/projeto-comunicacao/`, com a subpasta `prompts/`, dentro de `docs/` como manda a regra 1 da documentação | [D-165](../decisoes-pendentes.md#d-165--módulo-de-comunicação-escola--família-) |

## O que saiu disso

- Pasta [docs/projeto-comunicacao/](../../projeto-comunicacao/README.md): estudo de necessidades, especificação, arquitetura e fronteira, modelo de dados, API, segurança e LGPD, plano de projeto, decisões pendentes e oito prompts para o Claude Code.
- Nenhum código, nenhuma migração e nenhuma mudança de comportamento no Alcance.
- Dezesseis perguntas (`C-01` a `C-16`). C-01 e C-02 foram respondidas no mesmo dia (abaixo); seguem bloqueando o início a forma do aplicativo (C-03) e a ordem em relação à Fase 1 (C-15).

## Segunda parte da conversa: nome e natureza

| Pergunta | Resposta | Registro |
| --- | --- | --- |
| Que nome o módulo leva, já que "Clip Escola" é marca alheia? | Propôs "Clip Alcance" (a equipe apontou que o "Clip" é justamente a parte que lembra o concorrente) e "AlcanceCom" (lido, parece "Alcance.com"). A equipe sugeriu a palavra inteira. Resposta: "Alcance Comunica ficou ótimo" | [C-01](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-01--nome-do-produto) 🟢 |
| É um produto próprio, como o Lastro, ou parte do Alcance? | "Não é um produto novo, é apenas um título de referência para o apk" | [C-02](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-02--produto-separado-ou-parte-do-alcance) 🟢, [ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md) |

**Consequência:** a primeira versão da documentação supunha um produto acoplável, no padrão do Lastro. Ela foi revista no mesmo dia: README, especificação (0.2), arquitetura (o arquivo `arquitetura-e-fronteira.md` virou `arquitetura.md`), modelo de dados, API, segurança, plano e prompts. O Comunica passa a usar os alunos, as turmas, os responsáveis e os professores do Alcance, sem cadastro próprio.

**Ficou em aberto:** a palavra "apk" indica Android. A forma de instalar, inclusive no iPhone, é a [C-03](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-03--forma-do-aplicativo).

## Terceira parte: aplicativo, ordem e desenho

A equipe apresentou a consequência de o Comunica ser parte do Alcance (contas de família e exposição à internet), o desenho para contê-la e duas recomendações. Resposta do responsável: **"ok, concordo 100%"**.

| O que foi apresentado | Registro |
| --- | --- |
| Módulo desligado por padrão, área da família isolada, exposição mínima | [ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md) aprovada no desenho; C-16 |
| Um só aplicativo web, com APK para Android e tela inicial no iPhone | [C-03](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-03--forma-do-aplicativo) 🟢 |
| Começar depois da Fase 1 do Alcance; corte mínimo MC0 a MC4 se a escola precisar em 2027 | [C-15](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-15--ordem-no-portfólio) 🟢 |

**Sem resposta:** se o APK vai para a Google Play e quantas famílias usam iPhone. Virou a [C-17](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-17--distribuição-do-apk-e-iphone), que não bloqueia.

## Quarta parte: telas de referência

O responsável enviou quatro capturas do aplicativo de exemplo (início, sala de aula, calendário, entrada e saída), "apenas como referência de funcionalidades". As imagens não foram guardadas, por trazerem nomes reais e a identidade de outra empresa. A análise está em [referencia-de-funcionalidades.md](../../projeto-comunicacao/01-estudo/referencia-de-funcionalidades.md).

- **Aplicado:** início da família em blocos com contadores, barra inferior fixa, `RFC-NOT-07` obrigatório.
- **Perguntas novas:** espaço da turma ([C-18](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-18--espaço-da-turma)), calendário preenchido pelo Alcance ([C-19](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-19--calendário-da-família)) e autorização de saída ([C-20](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-20--autorização-de-saída)).
- **Respostas ("1-sim, 2-sim, 3-sim"):** as três aprovadas conforme a recomendação, para a Fase 2: mural da turma só de leitura, calendário preenchido pelo Alcance e autorização de saída sem equipamento. As regras de segurança da saída ficaram para levar à escola ([C-21](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-21--regras-da-autorização-de-saída)).

## Quinta parte: distribuição do APK

"O apk vai ser baixado de um repositório particular através de um link. Como já é feito com syncrofin apk que fica em uma pasta no svr."

- **Registro:** [C-17](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-17--distribuição-do-apk-e-iphone) 🟢: APK por link, em servidor próprio, sem loja. A equipe havia recomendado a Google Play; a decisão do responsável prevalece, com cuidados de assinatura, página de download e aviso de versão nova.
- **Questão técnica aberta:** como um APK se liga à instância de cada escola ([C-22](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-22--um-apk-para-todas-as-escolas-ou-um-por-escola-)), a resolver no contrato do MC8.

## Sexta parte: ferramenta do APK

Perguntado sobre a ferramenta usada no APK do SyncroFin: "todo o desenvolvimento é feito por IA (Claude opus), então creio que a ferramenta é uma conveniência do projeto. Ela pode ser definida de acordo com aquilo que for melhor para o projeto."

- **Registro:** escolha delegada à equipe. Decisão 🔧 na [C-22](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-22--um-apk-para-todas-as-escolas-ou-um-por-escola-): casca do tipo atividade web confiável, um APK por escola, gerado por script, com protótipo de validação no início do MC8.

## Sétima parte: liberação pela coordenação e horário

"Detalhe: todas as mensagens entre professores e pais passam por liberação da coordenação. Quando o professor manda, a coordenação libera o envio; quando o pai manda, a coordenação e o professor recebem. A coordenação pode liberar o horário em que as mensagens podem ser enviadas, visualizadas e respondidas."

| Ponto | Registro |
| --- | --- |
| O que o professor envia espera a liberação | `RNC-16`; C-06 🟢 |
| O que o pai envia chega ao professor e à coordenação | `RNC-16`, `RNC-10`; C-07 e C-11 🟢 |
| Horário para enviar, visualizar e responder | `RNC-05` reescrita como janela de uso |
| Pontos que a frase não define | [C-23](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-23--detalhes-da-janela-de-uso) e [C-24](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-24--detalhes-da-liberação) |

Especificação na versão 0.3; modelo de dados, API, arquitetura, segurança e plano atualizados.

## Oitava parte: regras configuráveis

"Essas regras devem ser configuradas e não hardcode."

- **Registro:** `RNC-17` na especificação (versão 0.4), com a tabela de opções e os padrões; tela "Regras de comunicação"; tabela `comunica_configuracao` e catálogo no código; decisão A13 da arquitetura.
- **Efeito nas perguntas:** C-23 e C-24 viraram opções, com as recomendações como padrão; C-05, C-08 e C-13 também. Sobra a conferência dos valores padrão com a escola ([C-25](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-25--valores-padrão)).
- **Limite registrado pela equipe:** garantias de segurança não são configuráveis.

## Nona parte: a coordenação não edita

"Coordenação não pode editar o que o professor escreve, só pode reter e pedir que o professor edite ou exclua."

- **Registro:** `RNC-16` e `RFC-CNV-13`: a coordenação libera ou retém; ao reter, escolhe o pedido (editar ou excluir) e dá o motivo; só o professor altera ou exclui. Garantia **não configurável** (`RNC-17`). Casos `CTC-36`, `CTC-37`, `CTC-51` e `CTC-52`.

## Observação encontrada no caminho

O `CLAUDE.md` e o `docs/design/README.md` estão com marcadores de conflito de mesclagem (`<<<<<<< Updated upstream` … `>>>>>>> Stashed changes`) no repositório. Não foram tocados nesta entrega.
