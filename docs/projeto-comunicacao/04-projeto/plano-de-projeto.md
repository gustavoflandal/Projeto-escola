# Plano de projeto — Alcance Comunica

> Derivado de: [especificação](../02-especificacao/especificacao-modulo-comunicacao.md) e [arquitetura](../03-arquitetura/arquitetura.md). Revisto em 2026-11-22, depois da C-02: o Comunica é um conjunto de marcos do Alcance, não um projeto à parte. Prazos dependem da [C-14](decisoes-pendentes.md#c-14--escola-piloto-e-prazo) e da [C-15](decisoes-pendentes.md#c-15--ordem-no-portfólio).

## 1. Condições para começar

| # | Condição | Situação |
| --- | --- | --- |
| 1 | Nome ([C-01](decisoes-pendentes.md#c-01--nome-do-produto)) e natureza ([C-02](decisoes-pendentes.md#c-02--produto-separado-ou-parte-do-alcance)) | 🟢 2026-11-22 |
| 2 | Forma do aplicativo ([C-03](decisoes-pendentes.md#c-03--forma-do-aplicativo)): web, com APK para Android | 🟢 2026-11-22 |
| 3 | Lugar na fila do Alcance ([C-15](decisoes-pendentes.md#c-15--ordem-no-portfólio)): depois da Fase 1 | 🟢 2026-11-22 |
| 3b | **Fase 1 do Alcance entregue** (ou pedido explícito de antecipar o corte MC0 a MC4) | ⏳ |
| 4 | [ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md) revista pelo `arquiteto` e pelo `seguranca-lgpd` ([prompt 02](../prompts/02-revisar-a-adr-0026.md)) | — |
| 5 | Conflito de mesclagem do `CLAUDE.md` resolvido e seção do Comunica acrescentada ([prompt 00](../prompts/00-preparar-o-repositorio.md)) | — |

## 2. Fases

| Fase | Entrega | Critério de saída |
| --- | --- | --- |
| **1 · Canal oficial** | Contas de família, comunicados com ciência, conversas, notificações, administração | Uma turma-piloto passa um mês sem agenda de papel nem grupo de WhatsApp; metas do [estudo, seção 7](../01-estudo/estudo-de-necessidades.md#7-como-saber-se-deu-certo) |
| **2 · Rotina** | Espaço da turma (C-18), calendário preenchido pelo Alcance (C-19), autorização de saída (C-20, depende da C-21), enquetes, autorização de imagem por aluno | Escola inteira em uso |
| **3 · Janela pedagógica** | Boletim, frequência e objetivos para a família, publicados pela coordenação; avisos do Lastro | — |

## 3. Marcos da Fase 1

Os marcos do Comunica levam o prefixo `MC` para não se confundirem com os `M` do registro pedagógico, mas seguem as mesmas regras do `CLAUDE.md`: contrato em `docs/arquitetura/marcos/` **antes** do código, capturas em `docs/telas/` ao fim, rastreabilidade atualizada.

| Marco | Nome | Entrega | Depende de |
| --- | --- | --- | --- |
| **MC0** | Área da família | Chave do módulo; conta, convite e sessão da família; rotas `/api/v1/familia` com o teste do roteador; cliente da família (casca, entrar, primeiro acesso); dicionários; **catálogo de configuração** (`RNC-17`) | Condições da seção 1 |
| **MC1** | Famílias e vínculos | Convite por turma, painel de adesão, fim de vínculo, alcance da família em `servico/autorizacao` com 100% de cobertura, seletor de aluno | MC0 |
| **MC2** | Comunicados | Criar, destinar, publicar, agendar, retificar, cancelar; caixa de entrada; leitura, ciência e autorização; **liberação dos comunicados de professor** (`RNC-16`) e a fila de liberação | MC1 |
| **MC3** | Notificações | Central, push, e-mail, preferências, fila e reenvio | MC2 |
| **MC4** | Painel de leitura | Painel por comunicado, lembrete aos pendentes, exportação de autorizações | MC2, MC3 |
| **MC5** | Conversas | Conversa por aluno com professor e com canal; **liberação das mensagens de professor**; coordenação em toda conversa; **janela de uso** (enviar, visualizar, responder); tempo real; fila de envio sem rede; remoção | MC1, MC2, MC3 |
| **MC6** | Anexos | Envio pela família, miniatura, remoção de metadados, download autenticado, sobre o `anexo` do M4 | MC2, MC5 |
| **MC7** | Administração e LGPD | Tela "Regras de comunicação" completa (cada marco anterior já entrega as suas opções), canais, categorias, aviso de privacidade versionado, pedido de titular, retenção | MC2, MC5 |
| **MC8** | Aplicativo | Protótipo de validação primeiro (C-22). Depois: `ferramentas/apk` (um APK por escola, assinado), página de download na instância (C-17), vínculo com o endereço, aviso de versão nova; orientação para iPhone; ícone e nome "Alcance Comunica" | MC0 |
| **MC9** | Piloto | Revisão de segurança externa, pendências de produção do Alcance fechadas, uma turma real por um mês | Todos |

```mermaid
flowchart LR
    MC0 --> MC1 --> MC2 --> MC3 --> MC4
    MC1 --> MC5
    MC3 --> MC5
    MC2 --> MC6
    MC5 --> MC6
    MC2 --> MC7
    MC5 --> MC7
    MC0 --> MC8
    MC4 --> MC9
    MC6 --> MC9
    MC7 --> MC9
    MC8 --> MC9
```

O **primeiro corte utilizável** é MC0 a MC4: a escola já publica comunicados e sabe quem leu. As conversas (MC5) vêm em seguida.

## 4. Histórias da Fase 1

| ID | História | Requisito | Marco |
| --- | --- | --- | --- |
| HC-001 | Como administrador, quero ligar o Comunica na minha escola, e que desligado ele não mude nada | RFC-ACE-12 | MC0 |
| HC-002 | Como responsável, quero aceitar o convite, definir a senha e aceitar o aviso de privacidade | RFC-ACE-01, 02 | MC0 |
| HC-003 | Como responsável, quero entrar, sair, recuperar a senha e ver meus aparelhos | RFC-ACE-03 a 07 | MC0 |
| HC-004 | Como responsável pela segurança, quero a garantia de que uma conta de família não alcança o registro pedagógico | RFC-ACE-11 | MC0 |
| HC-005 | Como professora, quero ver o Comunica no menu do Alcance, sem outro login | RFC-ACE-08 | MC0 |
| HC-101 | Como coordenação, quero convidar as famílias de uma turma de uma vez | RFC-PES-01 | MC1 |
| HC-102 | Como coordenação, quero ver quem ativou a conta e quem falta | RFC-PES-02 | MC1 |
| HC-103 | Como coordenação, quero encerrar o acesso de um responsável a um aluno na hora | RFC-PES-03, 04 | MC1 |
| HC-104 | Como responsável com dois filhos, quero ver os dois na mesma conta | RFC-ACE-06 | MC1 |
| HC-201 | Como coordenação, quero publicar um comunicado para a escola, um nível, turmas ou alunos, vendo quantos serão alcançados | RFC-COM-01, 02 | MC2 |
| HC-202 | Como professora, quero publicar para as minhas turmas | RFC-COM-11 | MC2 |
| HC-203 | Como responsável, quero ver primeiro o que ainda preciso responder | RFC-COM-12 | MC2 |
| HC-204 | Como responsável, quero dar ciência ou autorizar com um toque | RFC-COM-03, 06, 07 | MC2 |
| HC-205 | Como coordenação, quero agendar, retificar e cancelar | RFC-COM-04, 05 | MC2 |
| HC-301 | Como responsável, quero ser avisado no celular sem que o aviso exponha meu filho | RFC-NOT-01, 02 | MC3 |
| HC-302 | Como coordenação, quero definir os horários em que as mensagens podem ser enviadas, vistas e respondidas | RFC-NOT-05, RNC-05 | MC5 |
| HC-303 | Como usuário, quero escolher como sou avisado | RFC-NOT-03 | MC3 |
| HC-304 | Como administração, quero ver o que não foi entregue | RFC-NOT-08 | MC3 |
| HC-401 | Como coordenação, quero ver quem leu e quem respondeu, por turma e por aluno | RFC-PAI-01, 02 | MC4 |
| HC-402 | Como coordenação, quero lembrar só os pendentes | RFC-COM-09 | MC4 |
| HC-403 | Como coordenação, quero exportar a lista de autorizações | RFC-PAI-03 | MC4 |
| HC-501 | Como professora, quero falar com a família de um aluno sem dar meu telefone | RFC-CNV-01, 02, 05 | MC5 |
| HC-502 | Como responsável, quero falar com a coordenação ou a secretaria | RFC-CNV-04, 08 | MC5 |
| HC-503 | Como responsável, quero que a mensagem saia mesmo se a rede cair | RFC-CNV-09 | MC5 |
| HC-504 | Como coordenação, quero liberar ou reter o que os professores enviam às famílias, pedindo edição ou exclusão, numa fila única | RNC-16, RFC-CNV-12, 13 | MC2, MC5 |
| HC-505 | Como coordenação, quero receber, junto com o professor, o que os pais escrevem | RNC-10 | MC5 |
| HC-506 | Como professora, quero saber se a minha mensagem foi liberada ou retida, e o que me pedem para fazer | RFC-CNV-14 | MC5 |
| HC-601 | Como usuário, quero anexar foto e PDF com segurança | RFC-ANX-01 a 05 | MC6 |
| HC-701 | Como coordenação, quero ajustar as regras de comunicação da minha escola (liberação, horários, prazos) sem depender de programador | RNC-17, RFC-ADM-03 | MC0 a MC7 |
| HC-702 | Como administrador, quero atender a um pedido de titular | RFC-ADM-06 | MC7 |
| HC-801 | Como responsável, quero instalar o Alcance Comunica no meu celular com poucos toques | RNFC-04, C-03 | MC8 |

## 5. Equipe de agentes e skills

A equipe é a do Alcance (`.claude/agents/`). O Comunica acrescenta dois agentes e duas skills e amplia uma skill existente ([prompt 07](../prompts/07-agentes-e-skills.md)).

| Agente | Modelo | Papel no Comunica |
| --- | --- | --- |
| `arquiteto` (existente) | opus | Contratos de marco, ADR |
| `seguranca-lgpd` (existente) | opus | Área da família, convite, sessão, anexos, aviso de privacidade |
| **`guardiao-familia`** (novo) | opus | Todo código que decide o que a família vê: alcance responsável × aluno, destinatários, isolamento das rotas, supervisão. O erro aqui é vazamento de dado de menor e passa despercebido |
| **`especialista-notificacoes`** (novo) | sonnet | Push, service worker, fila, janela de uso, empacotamento do aplicativo |
| `analista-requisitos`, `dev-backend-go`, `dev-frontend-react`, `dba-postgres`, `qa-testes`, `especialista-idioma`, `engenheiro-interfaces`, `revisor-layout-ux` (existentes) | sonnet | Como hoje |
| `revisor-design-a11y` (existente) | haiku | Como hoje |

Skills: as do Alcance, com `checklist-autorizacao` **ampliada** para o vínculo da família, mais `regras-de-destinatarios` e `notificacao-segura`.

## 6. Riscos

| Risco | Efeito | Mitigação |
| --- | --- | --- |
| Conta de família alcança dado pedagógico por erro de rota | Vazamento grave, LGPD | Área da família isolada, teste do roteador (`CTC-29`), `guardiao-familia`, revisão externa (MC9) |
| O Comunica disputa o tempo da Fase 1 do Alcance (prazo de 2027) | Atraso do que substitui a planilha | Decidido na [C-15](decisoes-pendentes.md#c-15--ordem-no-portfólio): só começa depois da Fase 1 |
| Mudança do Comunica quebra algo do registro pedagógico | Regressão em nota ou chamada | Migrações só aditivas; módulo desligado por padrão; `CTC-31` roda a suíte inteira com o módulo desligado e ligado |
| Escola que roda só na rede local precisa abrir o sistema à internet | Resistência ou exposição indevida | Publicar só a área da família; documentar no guia de implantação |
| Famílias desistem diante do alerta do Android ao instalar APK fora da loja | Adesão baixa | Passo a passo ilustrado na página de download; apoio da secretaria; o aplicativo também funciona pelo navegador |
| O push ou a tela cheia não funcionam com o APK instalado fora da loja | Troca da técnica de empacotamento | Protótipo em celular real no início do MC8; alternativa descrita na C-22 |
| Perda da chave de assinatura do APK | Quem já instalou não consegue atualizar | Chave guardada fora do repositório, com cópia de segurança documentada |
| Famílias não instalam ou não ativam a notificação (iPhone) | Leitura baixa | Orientação no primeiro acesso, reforço por e-mail, apoio da secretaria na primeira semana |
| Vazamento de dado de aluno para a família errada | Dano grave, LGPD | `servico/autorizacao` com 100% de cobertura na parte da família; teste de usuário sem vínculo em toda rota |
| A liberação vira gargalo: mensagens de professores paradas à espera da coordenação | Atraso de recados, professores voltam ao WhatsApp | Fila única com liberação em lote, aviso de item parado, mais de uma pessoa podendo liberar (C-24); medir o tempo de espera no piloto |
| Professores rejeitam por medo de cobrança fora de hora | Não adoção | Janela de uso definida pela coordenação (`RNC-05`) |
| Volume de anexos de famílias aumenta o backup | Custo e tempo de backup | Limites de tamanho, retenção (C-13), monitorar no piloto |

## 7. Definição de pronto

A [definição de pronto do Alcance](../../qualidade/definicao-de-pronto.md), mais: rota classificada no teste do roteador; teste de usuário sem vínculo em toda rota da família; nenhum dado pessoal em push, assunto de e-mail ou log; textos em `pt-BR` e `es`; captura da tela em 360 px; a suíte do Alcance passando com o módulo desligado e ligado.
