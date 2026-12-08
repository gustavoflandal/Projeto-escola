# Referência de funcionalidades — comparação com o aplicativo usado como exemplo

> Origem: quatro capturas de tela enviadas pelo responsável em 2026-11-22, "apenas como referência de funcionalidades". São telas do aplicativo ClipEscola em uso por uma escola. **As imagens não foram guardadas no repositório**, porque trazem nomes reais de professores e a identidade visual de outra empresa (regra 8 da documentação). Este documento descreve só o que as telas fazem.

## 1. Limites desta análise

- A referência é de **funcionalidade**. Marca, cores, ícones, nomes dos módulos e disposição das telas do exemplo não são copiados; o visual do Alcance Comunica vem do [projeto visual do Alcance](../../projeto-alcance/projeto-visual/Alcance-Projeto-Visual.md).
- Quatro telas mostram os menus, não o conteúdo de cada função. Onde a tela não permite saber, está escrito "não dá para afirmar".

## 2. O que as telas mostram

| Tela | O que se vê |
| --- | --- |
| Início | Saudação com o nome do usuário; cinco blocos grandes: mensagens ("clips"), agenda de recados, calendário, sala de aula, entrada e saída. Dois blocos trazem contador de não lidos (1 e 65). Menu lateral |
| Sala de aula | "Selecione a turma": lista dos grupos do aluno (a turma regular, uma turma de inglês, o contraturno, a assistência pedagógica), cada um com os professores participantes e o próprio contador de não lidos (59, 8, 3) |
| Calendário | Mês inteiro, com botões anterior e próximo; eventos com horário e disciplina em alguns dias; um botão de ampliar ou buscar |
| Entrada e saída | Duas opções: autorizações de saída e histórico |
| Em todas | Barra inferior fixa com os cinco módulos e os contadores |

## 3. Comparação com o Alcance Comunica

| Função do exemplo | No Comunica hoje | Situação |
| --- | --- | --- |
| Agenda de recados | Comunicados com leitura, ciência e autorização (`RFC-COM`), Fase 1 | ✅ Coberto, e com painel de leitura para a escola |
| Mensagens ("clips") | Não dá para afirmar o que é pela tela. Se for mensagem direta com a escola, corresponde às conversas (`RFC-CNV`), Fase 1 | ✅ Provavelmente coberto |
| Contadores de não lidos por módulo | `RFC-NOT-07`, prioridade desejável | 🔼 **Ajustado:** passa a obrigatório (seção 4) |
| Início com poucos blocos grandes e barra inferior | A especificação previa a caixa de entrada como tela inicial | 🔼 **Ajustado:** o início da família passa a ter blocos por função (seção 4) |
| Sala de aula por turma | Só existe o "recado diário" da Fase 2 (`RFC-DIA`), sem a noção de espaço da turma | 🟢 Entra na Fase 2 como mural só de leitura ([C-18](../04-projeto/decisoes-pendentes.md#c-18--espaço-da-turma)) |
| Grupos além da turma regular (inglês, contraturno, apoio) | Destino de comunicado só por escola, nível, turma ou aluno | 🟢 Fase 2, com a C-18: os grupos vêm do Alcance, inclusive o contraturno (M3b) |
| Calendário mensal com provas e eventos | Agenda prevista para a Fase 2 (`RFC-AGD`), com eventos digitados | 🟢 Fase 2, preenchido pelo Alcance ([C-19](../04-projeto/decisoes-pendentes.md#c-19--calendário-da-família)) |
| Autorizações de saída e histórico | Fora do escopo, junto com catraca e GPS | 🟢 Autorização de saída na Fase 2, sem equipamento ([C-20](../04-projeto/decisoes-pendentes.md#c-20--autorização-de-saída)); histórico automático continua fora |

## 4. Ajustes já aplicados

São de interface, não mudam regra de negócio, e seguem a referência enviada.

1. **Início da família em blocos** (tela T03): Comunicados, Conversas e, quando existirem, Turma e Calendário, cada bloco com o seu contador. O que exige resposta continua em destaque no topo.
2. **Barra inferior fixa** no aplicativo da família, com os mesmos módulos e contadores.
3. **`RFC-NOT-07`** (contadores de não lidos) passa de desejável a obrigatório.

## 5. O que o Alcance pode fazer melhor que o exemplo

O exemplo é um aplicativo de comunicação ligado a sistemas de terceiros. O Comunica é parte do sistema onde o professor já trabalha, e isso permite três coisas sem digitação extra:

| Vantagem | De onde vem o dado |
| --- | --- |
| **Calendário que se preenche sozinho:** dias não letivos, períodos, provas e trabalhos | Calendário letivo (M1) e instrumentos com data (M9a) |
| **"O que foi dado hoje" para a família** | Conteúdo diário que o professor já registra (M2) |
| **Grupos do contraturno prontos** | Matrículas e atividades do contraturno (M3b) |

Em todos os casos a família só vê o que a escola decidir publicar, e nunca nota ou frequência antes da Fase 3.
