# Especificação — Alcance Comunica

> Origem: pedido do responsável em 2026-11-22 e [estudo de necessidades](../01-estudo/estudo-de-necessidades.md). Versão 0.4 (2026-11-22): as regras de comunicação passam a ser **configuração**, nunca valor fixo no código (`RNC-17`). Versão 0.3: inclui a liberação pela coordenação e a janela de uso (`RNC-05`, `RNC-10`, `RNC-16`). Versão 0.2: revista depois das decisões C-01 (nome) e C-02 (o Comunica é módulo do Alcance, [ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md)). Os pontos marcados **(provisório)** dependem de [decisões pendentes](../04-projeto/decisoes-pendentes.md).

## Visão geral

O **Alcance Comunica** é o módulo do Alcance que serve de **canal oficial entre a escola e as famílias**. As famílias o usam por um aplicativo com esse nome; professores e coordenação, por telas novas dentro do Alcance. Ele entrega três coisas na Fase 1:

1. **Comunicados** da escola para as famílias, com leitura, ciência e autorização registradas.
2. **Conversas** entre a família de um aluno e o professor ou um canal da escola (coordenação, secretaria).
3. **Notificações** no celular e por e-mail, com janela de uso definida pela coordenação e preferências.

### Objetivos

| # | Objetivo | Como se mede |
| --- | --- | --- |
| O1 | A escola sabe quem recebeu, leu e respondeu cada comunicado | Painel de leitura por comunicado, por turma e por aluno |
| O2 | Cada conversa tem dono, contexto (um aluno) e registro | Nenhuma conversa sem aluno ou canal; histórico preservado |
| O3 | O professor não expõe telefone nem atende fora de hora | Horário de atendimento aplicado às notificações |
| O4 | Nenhuma família vê dado de aluno que não é seu | Testes de autorização por vínculo em toda rota |
| O5 | Não muda o registro pedagógico | Com o módulo desligado, o Alcance se comporta como hoje; nenhum caso `CT-` existente muda |

## Atores e permissões

### Perfis

| Perfil | Quem é | Alcance |
| --- | --- | --- |
| `responsavel` | Pai, mãe ou responsável legal com vínculo ativo a um ou mais alunos. Tem **conta de família**, separada dos usuários da escola | Só os alunos a que está vinculado, e só dentro do Comunica |
| `professor` | O perfil que o Alcance já tem: docente com vínculo a turmas (regência ou disciplina) | Só as turmas e os alunos das turmas em que leciona |
| `coordenacao` | O perfil que o Alcance já tem | A escola inteira |
| `administrador` | O perfil que o Alcance já tem | A escola inteira, mais a configuração |

"Secretaria" não é um perfil: é um **canal de atendimento** ao qual usuários da escola são associados (`RFC-CNV-04`).

### Matriz de permissões

L = lê · C = cria · E = edita ou retifica · X = remove (lógico) · — = sem acesso

| Recurso | Responsável | Professor | Coordenação | Administrador |
| --- | --- | --- | --- | --- |
| Comunicado para a escola ou para um nível | L (se destinatário) | L | L C E X | L C E X |
| Comunicado para turma ou aluno | L (se destinatário) | L C E X nas suas turmas; a publicação espera a liberação (`RNC-16`) | L C E X; **libera ou retém** os de professor | L C E X |
| Ciência e autorização | C (as próprias) | L das suas turmas | L | L |
| Painel de leitura | — | L dos próprios comunicados | L | L |
| Conversa com professor | L C (dos seus alunos), dentro da janela de uso | L C (dos seus alunos); o que envia espera a liberação (`RNC-16`) | L de todas, sempre; **libera ou retém** o que o professor envia; pode responder | — |
| Conversa com canal da escola | L C | — (salvo se membro do canal) | L C | L C se membro |
| Anexo | L C nas suas conversas | L C | L C X | L X |
| Pessoas, vínculos e convites | L (os próprios dados) | L (responsáveis dos seus alunos: nome e parentesco) | L C E | L C E X |
| Canais, categorias, horários, modelos | — | L | L C E | L C E X |
| Preferências de notificação | E (as próprias) | E (as próprias) | E (as próprias) | E (as próprias) |
| Auditoria | — | — | L | L, exporta |

### Regras de acesso

- O alcance vem da sessão e dos vínculos gravados no servidor, nunca da requisição (`RNC-01`).
- Recurso fora do alcance responde **404**; dentro do alcance e sem permissão para a ação, **403** (mesmo padrão da [ADR-0004](../../arquitetura/adr/0004-autorizacao-por-vinculo.md)).
- O professor **não** vê telefone nem e-mail do responsável: o módulo existe para que isso não seja necessário.
- O responsável **não** vê outros responsáveis, exceto os do mesmo aluno (nome e parentesco) dentro de uma conversa.

## Escopo

### Dentro (Fase 1)

Contas de família e convites, sobre os responsáveis que o Alcance já cadastra; comunicados com segmentação, agendamento, ciência, autorização simples, retificação e painel de leitura; conversas por aluno e por canal; anexos; notificações no aplicativo, por push e por e-mail; liberação pela coordenação; janela de uso; preferências; administração; auditoria; português e espanhol.

### Fora (Fase 1)

Calendário, espaço da turma, autorização de saída e enquetes (Fase 2); janela pedagógica e avisos financeiros (Fase 3); aplicativos nas lojas (Fase 3, [C-03](../04-projeto/decisoes-pendentes.md#c-03--forma-do-aplicativo)); o que está em [fora do escopo](../01-estudo/estudo-de-necessidades.md#6-fora-do-escopo).

### Premissas

- Uma instância por escola ([ADR-0008](../../arquitetura/adr/0008-instancia-por-escola.md)); o módulo é ligado por escola e vem desligado.
- Alunos, turmas, responsáveis, professores e vínculos são os do Alcance (H-112, D-07): o Comunica não tem cadastro próprio.
- Com o módulo ligado, a escola publica a área da família em um endereço HTTPS acessível da internet: sem isso, o celular da família não a alcança.
- Todo responsável tem e-mail ou telefone celular cadastrado ([C-09](../04-projeto/decisoes-pendentes.md#c-09--convite-sem-e-mail)).

## Requisitos funcionais

Prioridade: **M** = obrigatório na Fase 1 · **D** = desejável na Fase 1 · **F2/F3** = fase posterior.

### Acesso e contas — ACE

| ID | Requisito | Pri. |
| --- | --- | --- |
| RFC-ACE-01 | Não há cadastro público. Toda conta de família nasce de um **convite** emitido pela escola, com link de uso único e validade de 7 dias (provisório) | M |
| RFC-ACE-02 | No primeiro acesso, o responsável define a senha, lê e aceita o aviso de privacidade; o aceite fica registrado com data e versão do texto | M |
| RFC-ACE-03 | Login da família com e-mail e senha, em tela própria; política de senha, bloqueio progressivo e ausência de enumeração como na [ADR-0010](../../arquitetura/adr/0010-autenticacao-e-sessao.md) | M |
| RFC-ACE-04 | A sessão do responsável persiste no aparelho por 30 dias de inatividade (provisório, [C-08](../04-projeto/decisoes-pendentes.md#c-08--sessão-no-celular-da-família)); a de professor e de coordenação não muda (8 h) | M |
| RFC-ACE-05 | O responsável vê os aparelhos com sessão ativa e pode encerrar cada um | M |
| RFC-ACE-06 | O responsável com mais de um aluno alterna entre eles por um seletor; a caixa de entrada mostra todos, com o aluno indicado em cada item | M |
| RFC-ACE-07 | Recuperação de senha por e-mail, link de 30 minutos | M |
| RFC-ACE-08 | Professor e coordenação usam a conta e o login que já têm no Alcance; não existe segundo login. O Comunica aparece como item de menu | M |
| RFC-ACE-11 | Uma conta de família nunca acessa tela ou rota do registro pedagógico (chamada, avaliação, notas, administração) | M |
| RFC-ACE-12 | O módulo é ligado e desligado por escola; desligado, não aparece nem responde | M |
| RFC-ACE-09 | A administração reenvia, cancela e acompanha convites (enviado, aberto, aceito, vencido) | M |
| RFC-ACE-10 | Segundo fator (TOTP) para administrador e coordenação, pendência que o Alcance já tem e que passa a ser pré-requisito para ligar o módulo | M |

### Famílias e vínculos — PES

O cadastro de alunos, turmas, responsáveis e professores é o do Alcance. Estes requisitos tratam só do que o Comunica acrescenta.

| ID | Requisito | Pri. |
| --- | --- | --- |
| RFC-PES-01 | Convidar responsáveis um a um ou por turma, a partir do cadastro existente; quem não tem e-mail aparece numa lista de pendências ([C-09](../04-projeto/decisoes-pendentes.md#c-09--convite-sem-e-mail)) | M |
| RFC-PES-02 | Painel de adesão: por turma, quantos alunos têm ao menos um responsável com conta ativa; quem foi convidado e não ativou; quem ativou e nunca abriu | M |
| RFC-PES-03 | Encerrar o vínculo de um responsável com um aluno tira o acesso dele ao aluno **imediatamente**, sem apagar o histórico (`RNC-12`) | M |
| RFC-PES-04 | A coordenação encerra as sessões de um responsável e desativa a conta | M |
| RFC-PES-05 | Mudança de e-mail do responsável no cadastro exige nova confirmação antes de valer como acesso | M |
| RFC-PES-06 | Virada de ano letivo: conversas e comunicados do ano anterior ficam arquivados e consultáveis; os vínculos seguem o cadastro do Alcance | M |

### Comunicados — COM

| ID | Requisito | Pri. |
| --- | --- | --- |
| RFC-COM-01 | Criar comunicado com título, texto formatado simples (negrito, lista, link), categoria e anexos | M |
| RFC-COM-02 | Escolher o destino: escola inteira, nível de ensino, uma ou mais turmas, um ou mais alunos. A tela mostra **quantos alunos e quantos responsáveis** serão alcançados antes do envio | M |
| RFC-COM-03 | Tipo de resposta: **nenhuma**, **ciência** ("Ciente") ou **autorização** ("Autorizo" / "Não autorizo"), com data-limite opcional | M |
| RFC-COM-04 | Salvar rascunho, publicar agora ou **agendar** data e hora | M |
| RFC-COM-05 | Publicado, o comunicado não é editado: pode ser **retificado** (nova versão, com o texto anterior consultável e aviso aos destinatários) ou **cancelado** (continua visível, marcado como cancelado) (`RNC-02`) | M |
| RFC-COM-06 | Registrar a **leitura** (primeira abertura) e a **resposta** de cada responsável, com data, hora e aparelho | M |
| RFC-COM-07 | Trocar a resposta de uma autorização até a data-limite; cada troca fica no histórico | M |
| RFC-COM-08 | Fixar um comunicado no topo e definir validade ("vale até 30/06") | D |
| RFC-COM-09 | **Lembrar os pendentes:** reenvia a notificação só a quem não leu ou não respondeu, no máximo uma vez por dia por comunicado (provisório) | M |
| RFC-COM-10 | Modelos de comunicado reutilizáveis (reunião, passeio, lembrete) | D |
| RFC-COM-11 | O professor escreve só para as próprias turmas e alunos, e **todo comunicado de professor passa pela liberação da coordenação** antes de chegar às famílias (`RNC-16`) | M |
| RFC-COM-12 | Caixa de entrada do responsável: não lidos primeiro, pendentes de resposta destacados, filtro por aluno e por categoria, busca por texto | M |
| RFC-COM-13 | Comentários desligados: comunicado não abre discussão. Um botão "Falar com a escola sobre isso" inicia uma conversa com o canal ou o autor, com o comunicado citado | D |

### Painel de leitura — PAI

| ID | Requisito | Pri. |
| --- | --- | --- |
| RFC-PAI-01 | Por comunicado: alunos alcançados, com leitura, com resposta e pendentes; por turma e por aluno | M |
| RFC-PAI-02 | Regra de contagem: o aluno conta como "ciente" quando **ao menos um** responsável respondeu (provisório, [C-05](../04-projeto/decisoes-pendentes.md#c-05--ciência-de-um-ou-de-todos-os-responsáveis)) | M |
| RFC-PAI-03 | Lista de autorizações (autorizou, não autorizou, sem resposta), com exportação em PDF e CSV, marca de confidencialidade e registro em auditoria | M |
| RFC-PAI-04 | Visão da coordenação: comunicados dos últimos 30 dias, taxa de leitura, famílias que nunca abriram o aplicativo | D |

### Conversas — CNV

| ID | Requisito | Pri. |
| --- | --- | --- |
| RFC-CNV-01 | Toda conversa pertence a **um aluno** e a um interlocutor da escola: um professor do aluno ou um canal (`RNC-04`) | M |
| RFC-CNV-02 | Participam todos os responsáveis ativos do aluno e o interlocutor da escola. Não há conversa entre responsáveis de alunos diferentes | M |
| RFC-CNV-03 | Quem pode iniciar: a escola, sempre; o responsável, com os canais e com os professores do aluno. A mensagem do responsável chega **ao professor e à coordenação ao mesmo tempo**, sem liberação (`RNC-16`) | M |
| RFC-CNV-04 | **Canais de atendimento** configuráveis (Coordenação, Secretaria…), com membros, horário e mensagem automática fora do horário | M |
| RFC-CNV-05 | Mensagem de texto com anexos; indicação de enviada, entregue e lida; atualização em tempo real | M |
| RFC-CNV-06 | Mensagem enviada não é editada. O autor pode **removê-la** em até 15 minutos (provisório); fica o marcador "mensagem removida", e o conteúdo original permanece na auditoria (`RNC-02`) | M |
| RFC-CNV-07 | Encerrar e reabrir conversa; conversa encerrada continua legível | D |
| RFC-CNV-08 | Em canal, a conversa é atendida por qualquer membro; a família vê o nome de quem respondeu | M |
| RFC-CNV-09 | Envio com a rede instável: a mensagem fica na fila do aparelho e é enviada uma única vez quando a conexão volta (`RNC-11`) | M |
| RFC-CNV-10 | Denunciar mensagem à coordenação | D |
| RFC-CNV-11 | Busca nas próprias conversas | D |
| RFC-CNV-12 | **Fila de liberação** da coordenação: mensagens e comunicados de professores à espera, do mais antigo para o mais novo, com o aluno, a turma e o tempo de espera; liberar um a um ou vários de uma vez | M |
| RFC-CNV-13 | A coordenação **libera** ou **retém**. Ao reter, pede ao professor que **edite** ou que **exclua**, com um motivo. Ela nunca edita nem exclui o texto do professor. O professor edita e reenvia (volta à fila) ou exclui; a versão retida fica no histórico interno | M |
| RFC-CNV-14 | O professor vê a situação de cada envio: aguardando liberação, liberado (com hora) ou retido (com o pedido de edição ou de exclusão e o motivo). A família só vê o que foi liberado | M |
| RFC-CNV-15 | Toda conversa de professor mostra à família e ao professor o aviso "A coordenação acompanha esta conversa" | M |
| RFC-CNV-16 | A coordenação é avisada de item novo na fila e de item parado há mais tempo que o limite configurado | M |

### Anexos — ANX

| ID | Requisito | Pri. |
| --- | --- | --- |
| RFC-ANX-01 | Tipos aceitos: imagem (JPEG, PNG, WebP), PDF e documentos de escritório; tipo conferido pelo conteúdo, não pela extensão | M |
| RFC-ANX-02 | Limites (provisórios): 10 MB por arquivo, 5 arquivos por mensagem, 10 por comunicado | M |
| RFC-ANX-03 | Imagens recebem miniatura e têm os metadados (EXIF, localização) removidos | M |
| RFC-ANX-04 | Todo arquivo é servido por rota autenticada que confere o vínculo; nunca por endereço público (`RNC-07`) | M |
| RFC-ANX-05 | Foto de aluno em comunicado de turma exige confirmação de quem publica: "os alunos que aparecem têm autorização de uso de imagem" ([C-12](../04-projeto/decisoes-pendentes.md#c-12--fotos-de-alunos)) | M |

### Notificações — NOT

| ID | Requisito | Pri. |
| --- | --- | --- |
| RFC-NOT-01 | Três meios: central de notificações no aplicativo, push no aparelho e e-mail | M |
| RFC-NOT-02 | O texto do push e o assunto do e-mail **não** levam nome de aluno nem conteúdo: "Novo comunicado de <escola>" (`RNC-06`) | M |
| RFC-NOT-03 | Preferências por usuário: push ligado ou desligado por tipo (comunicado, conversa, lembrete); e-mail imediato, resumo diário ou desligado | M |
| RFC-NOT-04 | Comunicado marcado como **urgente** pela coordenação ignora as preferências de silêncio do responsável, mas não as desliga | D |
| RFC-NOT-05 | **Janela de uso** definida pela coordenação: os horários em que as mensagens podem ser **enviadas**, **visualizadas** e **respondidas** (`RNC-05`) | M |
| RFC-NOT-06 | Se o push não é entregue ou o comunicado com ciência não é aberto em 24 h (provisório), o sistema envia e-mail | M |
| RFC-NOT-07 | Contador de não lidos em cada módulo do início, na barra inferior e no ícone do aplicativo ([referência](../01-estudo/referencia-de-funcionalidades.md)) | M |
| RFC-NOT-08 | Falha de entrega é registrada e visível à administração (e-mail devolvido, push expirado) | M |

### Administração — ADM

| ID | Requisito | Pri. |
| --- | --- | --- |
| RFC-ADM-01 | Nome e logotipo da escola exibidos às famílias no aplicativo; idioma e fuso vêm do que o Alcance já configura | M |
| RFC-ADM-02 | Categorias de comunicado (Pedagógico, Eventos, Administrativo, Saúde…), com ícone e letra, nunca só cor | M |
| RFC-ADM-03 | Tela **Regras de comunicação**: todas as opções da `RNC-17`, agrupadas, com o padrão indicado, texto de ajuda em linguagem simples e "restaurar padrão" | M |
| RFC-ADM-04 | Texto do aviso de privacidade, versionado; mudança de versão pede novo aceite | M |
| RFC-ADM-05 | As ações do Comunica aparecem nas telas de auditoria do Alcance (motor da ADR-0018) | M |
| RFC-ADM-06 | Atendimento a pedido de titular (LGPD): exportar os dados de um responsável; desativar a conta | M |
| RFC-ADM-07 | Retenção: prazo de guarda de conversas e de comunicados após o fim do ano letivo ([C-13](../04-projeto/decisoes-pendentes.md#c-13--retenção)) | M |

### Fases seguintes (resumo)

| Bloco | Requisitos previstos | Fase |
| --- | --- | --- |
| Calendário — AGD | Calendário mensal da família, preenchido com o que o Alcance já tem (dias não letivos, períodos, instrumentos com data) e com os eventos da escola; cada tipo ligado ou desligado pela coordenação; confirmação de presença; lembrete ([C-19](../04-projeto/decisoes-pendentes.md#c-19--calendário-da-família)). Mostra a data da prova, nunca a nota | 2 |
| Espaço da turma — TUR | Mural por turma e por grupo (disciplinas, contraturno, apoio), só de leitura para a família; os professores publicam, inclusive o conteúdo do dia já registrado no Alcance; contador de novidades ([C-18](../04-projeto/decisoes-pendentes.md#c-18--espaço-da-turma)) | 2 |
| Saída — SAI | Autorização de saída pelo responsável (quem busca e quando), confirmação e registro pela escola, histórico das autorizações; sem catraca ([C-20](../04-projeto/decisoes-pendentes.md#c-20--autorização-de-saída), regras na [C-21](../04-projeto/decisoes-pendentes.md#c-21--regras-da-autorização-de-saída)) | 2 |
| Enquetes — ENQ | Pergunta de múltipla escolha e formulário curto; resultado agregado | 2 |
| Recado diário — DIA | Absorvido pelo espaço da turma (TUR) | 2 |
| Janela pedagógica — JAN | Boletim, frequência e objetivos do filho, lidos do Alcance, publicados quando a coordenação libera | 3 |
| Avisos do Lastro | Categoria "Financeiro", visível só ao responsável financeiro, enviada pelo Lastro | 3 |

## Regras de negócio

### RNC-01 · Alcance por vínculo
O que a família vê deriva de `aluno_responsavel` (responsável × aluno, vínculo ativo). O que o professor vê deriva do vínculo docente que o Alcance já usa (`turma_disciplina.professor_id` e `turma.regente_id`, [ADR-0004](../../arquitetura/adr/0004-autorizacao-por-vinculo.md)). Coordenação e administrador têm alcance de escola. A verificação é feita no pacote `servico/autorizacao`, no início de cada operação, e as listagens filtram pelo vínculo **no SQL**. Fora do alcance: 404.

### RNC-02 · Nada publicado é reescrito
Comunicado publicado e mensagem enviada são imutáveis. Correção é **retificação** (nova versão, a anterior consultável); retirada é **cancelamento** ou **remoção lógica**, com marcador visível. O conteúdo original permanece na auditoria pelo prazo de retenção. Motivo: o canal é o registro oficial do que a escola disse.

### RNC-03 · Destinatários congelados na publicação
Ao publicar, o sistema grava a lista de destinatários (aluno × responsável) daquele instante. Exceção: o aluno que entra numa turma recebe os comunicados **ainda vigentes** (fixados ou com validade futura) daquela turma, marcados como "publicado antes da sua entrada". O responsável desvinculado deixa de ver (`RNC-12`).

### RNC-04 · Toda conversa tem contexto
Não existe conversa sem aluno. Uma conversa é identificada por `aluno + interlocutor` (professor ou canal) `+ ano letivo`: abrir de novo leva à mesma conversa. Isso impede grupos e mantém o histórico de cada aluno em um lugar.

### RNC-05 · Horário de atendimento
**Decisão do responsável (2026-11-22):** "A coordenação pode liberar o horário em que as mensagens podem ser enviadas, visualizadas e respondidas."

A coordenação define a **janela de uso** das conversas entre professores e famílias. São três permissões, cada uma com os seus dias e horários:

| Permissão | Fora da janela |
| --- | --- |
| **Enviar** (iniciar assunto) | O campo de escrita fica fechado, com o aviso do próximo horário |
| **Visualizar** | As mensagens ficam guardadas e aparecem quando a janela abrir; o aplicativo mostra só que há mensagens à espera |
| **Responder** | Lê, se a visualização estiver aberta, mas não responde |

- A janela vale para a escola inteira e pode ser ajustada por turma. Horários, público e alcance são opções de configuração (`RNC-17`).
- A coordenação não está sujeita à janela: lê, libera e escreve a qualquer hora.
- Nenhuma notificação de conversa toca fora da janela de visualização de quem a receberia.
- Padrão de instalação: dias letivos, das 7h30 às 18h, para as três permissões.
- No padrão, a janela trata só das **conversas**; estendê-la aos comunicados da escola é uma opção.

### RNC-06 · Notificação sem conteúdo sensível
Push e assunto de e-mail levam só o tipo do evento e o nome da escola. Nome de aluno, texto de mensagem e título de comunicado **não** saem do servidor por esses meios: a tela bloqueada de um celular e a caixa de e-mail não são lugares controlados. O corpo do e-mail pode trazer o título do comunicado (provisório), nunca o texto de uma conversa.

### RNC-07 · Anexo só por rota autenticada
O nome armazenado deriva do identificador, nunca do nome original. Cada download confere o vínculo de quem pede com o comunicado ou a conversa do anexo e é registrado.

### RNC-08 · Leitura e resposta são fatos, não estados editáveis
A leitura é a **primeira** abertura do comunicado por aquele responsável e não se desfaz. A resposta guarda o histórico completo. Ninguém da escola marca ciência em nome da família; se a ciência veio por papel, a coordenação registra uma **anotação** ("ciência recebida em papel em 10/03"), que conta no painel com marca própria.

### RNC-09 · Canal pedagógico não cobra nem pune
Nenhuma mensagem automática de cobrança e nenhum bloqueio de acesso por inadimplência existem neste módulo. Aviso financeiro só entra pela fronteira com o Lastro, em categoria própria e visível só ao responsável financeiro (regra 13 do Alcance; [ADR-0007](../../arquitetura/adr/0007-lastro-produto-separado.md), item 6).

### RNC-10 · Supervisão da coordenação
No padrão (`RNC-17`), a coordenação **participa de toda conversa** entre professor e família: recebe o que o responsável envia, ao mesmo tempo que o professor, e lê tudo o que o professor escreve antes de a família receber (`RNC-16`). Isso é dito às duas partes na própria conversa (`RFC-CNV-15`) e no aviso de privacidade. O administrador (técnico) não lê conversas.

### RNC-11 · Envio idempotente
Cada mensagem e cada resposta leva uma chave gerada no aparelho. Reenviar a mesma chave não cria duplicata. A gravação em lote (publicar para N destinatários) é transacional: ou cria todos os destinatários, ou nenhum.

### RNC-12 · Fim de vínculo corta o acesso na hora
Desativado o vínculo responsável × aluno, as sessões continuam, mas tudo o que é do aluno some das listagens e responde 404. O histórico fica para a escola e para os demais responsáveis. Vale também para o professor que deixa a turma: ele perde as conversas dos alunos daquela turma, que passam a quem assumir.

### RNC-13 · Limites de uso
Mensagem: até 4.000 caracteres. Comunicado: até 20.000. Responsável: no máximo 30 mensagens por hora (provisório). Excesso responde 429. Os limites protegem a escola de abuso e de erro de aparelho.

### RNC-14 · Idioma
Interface, e-mails e notificações no idioma do usuário (`pt-BR` ou `es`), com o padrão da escola. Nenhum texto fora do dicionário. O conteúdo escrito pelas pessoas não é traduzido.

### RNC-15 · Auditoria obrigatória
Entram no **mínimo obrigatório** do motor de auditoria do Alcance (ADR-0018), sem opção de desligar: publicação, retificação e cancelamento de comunicado; resposta e troca de resposta; remoção de mensagem; leitura de supervisão; download e exportação; convite, vínculo e desvínculo; mudança de configuração; aceite do aviso de privacidade. A tabela só aceita inserção.

### RNC-16 · Liberação pela coordenação
**Decisão do responsável (2026-11-22):** "Todas as mensagens entre professores e pais passam por liberação da coordenação. Quando o professor manda, a coordenação libera o envio; quando o pai manda, a coordenação e o professor recebem."

| Quem envia | O que acontece |
| --- | --- |
| **Professor → família** (mensagem de conversa ou comunicado) | Fica **aguardando liberação**. A família não vê nem é notificada. A coordenação libera, ou retém e pede edição ou exclusão |
| **Responsável → professor** | Entregue na hora **ao professor e à coordenação**. Não há liberação |
| **Coordenação → família** (comunicado, canal de atendimento, resposta em conversa) | Entregue na hora. A coordenação não libera a si mesma |

- **Liberar** entrega o texto exatamente como o professor escreveu, com o nome dele. A hora exibida à família é a da liberação.
- **Reter** (decisão do responsável, 2026-11-22: "coordenação não pode editar o que o professor escreve, só pode reter e pedir que o professor edite ou exclua"): a coordenação escolhe o pedido, **editar** ou **excluir**, e escreve o motivo, visto só pelo professor. Quem altera ou exclui é sempre o professor. Se ele edita, o novo texto volta à fila como nova versão; se exclui, o envio é encerrado. A coordenação **nunca** edita nem exclui o texto alheio, e isso não é opção de configuração (`RNC-17`).
- Enquanto aguarda, o professor pode **retirar** o envio. Depois de liberado, valem as regras de remoção (`RFC-CNV-06`).
- Quem libera, se quem leciona libera o próprio texto e o que acontece sem decisão são **opções de configuração** (`RNC-17`). No padrão: a coordenação libera, ninguém libera o que escreveu como professor e, sem ação, a mensagem não sai.
- A própria exigência de liberação é uma opção, separada para conversas e para comunicados; o padrão é ligada nas duas.
- Liberação, retenção (com o pedido), reenvio e exclusão pelo professor entram no mínimo obrigatório da auditoria (`RNC-15`).
- O anexo segue a mensagem: só fica acessível à família depois da liberação.

### RNC-17 · Regras configuráveis, nunca fixas no código
**Determinação do responsável (2026-11-22):** "Essas regras devem ser configuradas e não hardcode."

Toda regra de comunicação que uma escola possa querer diferente é uma **opção de configuração**, com valor padrão, alterada em tela pela coordenação ou pelo administrador. O código lê a configuração; nunca traz o valor embutido. É o mesmo princípio do perfil de avaliação do Alcance (regra inegociável 3).

**Opções (o padrão vale na instalação e pode ser mudado):**

| Grupo | Opção | Valores | Padrão |
| --- | --- | --- | --- |
| Liberação | Mensagens de conversa do professor exigem liberação | sim, não | sim |
| Liberação | Comunicados de professor exigem liberação | sim, não | sim |
| Liberação | Quem pode liberar | perfis e pessoas indicadas (coordenação, direção, secretaria…) | coordenação |
| Liberação | Quem leciona pode liberar o que ele mesmo escreveu | sim, não | não |
| Liberação | Sem decisão depois de N horas | continua parada, libera sozinha | continua parada |
| Liberação | Limite para o aviso de item parado | horas dentro da janela | 2 h |
| Liberação | Mensagem marcada como urgente sai sem liberação, com aviso à coordenação | sim, não | não |
| Acompanhamento | A coordenação recebe o que o responsável envia ao professor | sim, não | sim |
| Acompanhamento | A coordenação lê as conversas de professores | sim, não | sim |
| Acompanhamento | Aviso "a coordenação acompanha esta conversa" | exibido sempre que alguma das duas acima estiver ligada | — |
| Janela de uso | Dias e horários de **enviar**, **visualizar** e **responder** | por permissão | dias letivos, 7h30–18h |
| Janela de uso | A quem se aplica | famílias, professores, ambos | ambos |
| Janela de uso | Vale para comunicados da escola | sim, não | não |
| Janela de uso | Ajuste por turma e por canal | sim, não | sim |
| Janela de uso | Fora da janela de visualização, a pessoa vê | nada, só a contagem | só a contagem |
| Conversas | A família pode iniciar conversa com professor | sim, não | sim |
| Conversas | Prazo para o autor remover a própria mensagem | minutos (0 = não pode) | 15 |
| Conversas | Limite de mensagens por responsável por hora | número | 30 |
| Comunicados | Aluno conta como ciente quando | um responsável responde, todos respondem, o principal responde | um |
| Comunicados | Lembretes aos pendentes por dia | número | 1 |
| Comunicados | Reforço por e-mail depois de N horas sem leitura | horas (0 = desligado) | 24 |
| Anexos | Tamanho máximo, quantidade por mensagem e por comunicado | MB e números | 10 MB, 5, 10 |
| Contas | Validade do convite | dias | 7 |
| Contas | Sessão da família sem uso | dias | 30 |
| Retenção | Guarda de conversas e comunicados após o ano letivo | anos | 2 |

**Como a configuração se comporta:**
- cada opção tem tipo, faixa permitida e padrão definidos em um só catálogo no código; valor fora da faixa é recusado;
- toda alteração é auditada (quem, quando, valor anterior e novo) e entra no mínimo obrigatório da auditoria;
- a mudança vale **dali em diante**: mensagem que já aguardava liberação continua aguardando, mesmo que a liberação seja desligada depois (a coordenação pode liberar a fila de uma vez);
- as opções podem ter ajuste por turma onde a tabela indica; sem ajuste, vale a da escola;
- desligar a liberação ou o acompanhamento muda o texto do aviso de privacidade exibido às famílias.

**O que não é configurável**, por ser garantia de segurança e não regra de escola: a coordenação não edita nem exclui o texto do professor, só libera ou retém (`RNC-16`); autorização por vínculo e 404 (`RNC-01`); isolamento da área da família (`RFC-ACE-11`); imutabilidade do que foi publicado (`RNC-02`); notificação sem dado pessoal (`RNC-06`); anexo só por rota autenticada (`RNC-07`); auditoria obrigatória (`RNC-15`); proibição de cobrança e sanção (`RNC-09`).

## Requisitos não funcionais

| ID | Requisito |
| --- | --- |
| RNFC-01 | Caixa de entrada abre em até 1,5 s em rede 4G, com 200 comunicados no ano |
| RNFC-02 | Mensagem do responsável aparece para o professor e a coordenação em até 2 s com todos conectados (p95); mensagem liberada aparece para a família em até 2 s depois da liberação |
| RNFC-03 | Publicar para 1.000 responsáveis conclui em até 5 s; as notificações saem em segundo plano, em até 2 min |
| RNFC-04 | Instalável como aplicativo em Android e iOS; abre sem rede mostrando o que já foi carregado |
| RNFC-05 | Acessibilidade WCAG 2.1 AA; alvo de toque de 44 × 44 px; a cor nunca carrega sozinha o significado |
| RNFC-06 | Uso confortável em telas a partir de 360 px de largura; primeiro o celular |
| RNFC-07 | Mesmos tokens de design do Alcance |
| RNFC-08 | Português do Brasil e espanhol completos; chave ausente em `es` impede a compilação |
| RNFC-09 | Disponibilidade percebida: falha de push ou de e-mail não impede a gravação; reenvio com recuo, até 24 h |
| RNFC-10 | Cobertura de testes: 100% nas regras de alcance, de destinatários, de liberação e de janela de uso; 80% na camada de serviço |
| RNFC-11 | Entrega em Docker; backup diário do banco e dos anexos |
| RNFC-12 | Log sem nome de aluno, sem texto de mensagem e sem e-mail |
| RNFC-13 | A fila de liberação abre em até 1,5 s com 200 itens e permite liberar 50 de uma vez |

## Telas

| # | Tela | Quem | Observações |
| --- | --- | --- | --- |
| T01 | Convite e primeiro acesso | Todos | Senha, aviso de privacidade, instalar, ativar notificações |
| T02 | Entrar e recuperar senha | Todos | |
| T03 | Início | Responsável | Blocos grandes por função (Comunicados, Conversas e os que vierem), cada um com contador; pendentes de resposta em destaque no topo; seletor de aluno; barra inferior fixa com os mesmos módulos |
| T03b | Caixa de entrada de comunicados | Responsável | Não lidos primeiro; filtros por aluno e categoria |
| T04 | Comunicado | Responsável | Texto, anexos, botão de resposta fixo no rodapé |
| T05 | Conversas e conversa | Responsável, professor, membros de canal | Lista por aluno; aviso de horário |
| T06 | Novo comunicado | Professor, coordenação | Três passos: destino, conteúdo, envio; contagem de alcançados |
| T07 | Meus comunicados e painel de leitura | Professor, coordenação | Barra de progresso com números; "Lembrar pendentes" |
| T08 | Lista de autorizações | Coordenação, professor | Exportação |
| T09 | Notificações e preferências | Todos | |
| T10 | Meus aparelhos e conta | Todos | |
| T11 | Famílias e convites | Coordenação, administrador | Quem foi convidado, quem ativou, quem nunca abriu; o cadastro em si continua nas telas do Alcance |
| T12 | Canais, categorias, horários, opções | Administrador | |
| T13 | Auditoria | Coordenação, administrador | Telas atuais do Alcance, com as ações novas |
| T14 | Fila de liberação | Coordenação | Itens à espera, com aluno, turma, autor e tempo; liberar, liberar vários, reter com pedido de edição ou exclusão e motivo; contador no menu |
| T15 | Regras de comunicação | Coordenação, administrador | Liberação, acompanhamento, janela de uso (com ajuste por turma), conversas, comunicados, anexos, contas e retenção (`RNC-17`); mostra o efeito de cada opção num exemplo |

Princípios de interface: uma ação principal por tela; a família nunca precisa de manual; estados vazios explicam o que vai aparecer ali; toda tela nova gera capturas com dados fictícios, como no Alcance.

## Casos de teste de aceite

| ID | Caso | Requisito ou regra |
| --- | --- | --- |
| CTC-01 | R01, responsável de A01, pede o comunicado enviado só a A02: 404 | RNC-01 |
| CTC-02 | Professor de outra turma pede a conversa de A01: 404 | RNC-01 |
| CTC-03 | Listagem da caixa de entrada de R01 nunca traz item de aluno sem vínculo, mesmo com filtro forjado | RNC-01 |
| CTC-04 | Comunicado para o 4º B com 24 alunos e 41 responsáveis ativos cria 41 destinatários em uma transação | RFC-COM-02, RNC-11 |
| CTC-05 | Falha ao gravar o 30º destinatário: nenhum é gravado e o comunicado continua rascunho | RNC-11 |
| CTC-06 | Dois responsáveis de A03; um dá ciência: A03 conta como ciente; o registro do outro continua "não respondeu" | RFC-PAI-02 |
| CTC-07 | Troca de "Autorizo" para "Não autorizo" antes do prazo: vale a última, histórico com as duas | RFC-COM-07 |
| CTC-08 | Troca de resposta depois do prazo: 422 | RFC-COM-07 |
| CTC-09 | Retificação: destinatários recebem aviso; a versão 1 continua consultável; as ciências da versão 1 são mantidas e marcadas "antes da retificação" | RNC-02 |
| CTC-10 | Tentativa de editar comunicado publicado: 409 | RNC-02 |
| CTC-11 | A05 entra no 4º B depois da publicação: vê o comunicado fixado vigente, não vê o já vencido | RNC-03 |
| CTC-12 | Vínculo de R02 com A04 desativado: a próxima requisição de R02 ao comunicado de A04 responde 404 | RNC-12 |
| CTC-13 | Fora da janela de envio, o responsável tenta enviar: recusado, com o próximo horário; nada é gravado | RNC-05 |
| CTC-14 | Fora da janela de visualização, a API não devolve o texto das mensagens ao responsável nem ao professor, só a contagem; a coordenação lê normalmente | RNC-05 |
| CTC-15 | O corpo do push não contém nome de aluno, título nem texto | RNC-06 |
| CTC-16 | Mesma chave de idempotência enviada duas vezes: uma mensagem | RNC-11 |
| CTC-17 | Abrir conversa de A01 com a professora P1 pela segunda vez devolve a conversa existente | RNC-04 |
| CTC-18 | Tentativa de criar conversa sem aluno: 422 | RNC-04 |
| CTC-19 | Download de anexo por usuário sem vínculo: 404; com vínculo: 200 e registro em auditoria | RNC-07 |
| CTC-20 | Arquivo `.jpg` com conteúdo executável: recusado | RFC-ANX-01 |
| CTC-21 | Foto enviada com localização no EXIF: o arquivo servido não a contém | RFC-ANX-03 |
| CTC-22 | Remoção de mensagem após 15 min: 422; dentro do prazo: marcador visível e original na auditoria | RFC-CNV-06 |
| CTC-23 | Mensagem do responsável: aparece para o professor e para a coordenação na mesma transação, sem passar pela fila | RNC-16, RNC-10 |
| CTC-24 | Convite usado duas vezes: a segunda é recusada; convite vencido: recusado, com caminho para pedir outro | RFC-ACE-01 |
| CTC-25 | "Lembrar pendentes" duas vezes no mesmo dia: a segunda não envia | RFC-COM-09 |
| CTC-26 | Push falha e comunicado com ciência não é aberto em 24 h: sai um e-mail, uma única vez | RFC-NOT-06 |
| CTC-27 | 31ª mensagem do responsável em uma hora: 429 | RNC-13 |
| CTC-28 | Interface em espanhol: nenhuma chave em português visível nas telas T01 a T10 | RNC-14 |
| CTC-29 | Sessão de família apresentada a qualquer rota fora de `/api/v1/familia`: recusada. O teste percorre todas as rotas registradas | RFC-ACE-11 |
| CTC-30 | Sessão da equipe apresentada a rota da família: recusada | RFC-ACE-11 |
| CTC-31 | Módulo desligado: rotas do Comunica respondem 404, o menu não aparece e a suíte de testes do Alcance passa sem alteração | RFC-ACE-12, O5 |
| CTC-32 | Aluno transferido de turma no Alcance: o professor antigo perde as conversas dele e o novo ganha, sem ação no Comunica | RNC-12 |
| CTC-33 | Responsável cadastrado depois da publicação de um comunicado vigente da turma do filho: passa a vê-lo, marcado como tardio | RNC-03 |
| CTC-34 | Mensagem do professor: fica "aguardando liberação"; a família não a vê na conversa, na contagem nem em notificação | RNC-16 |
| CTC-35 | A coordenação libera: a família recebe o texto idêntico, com o nome do professor e a hora da liberação | RNC-16 |
| CTC-36 | A coordenação retém sem motivo ou sem escolher o pedido (editar ou excluir): 422. Com os dois: o professor vê o pedido e o motivo; a família nunca vê a mensagem | RNC-16, RFC-CNV-13 |
| CTC-37 | Tentativa de a coordenação alterar ou excluir o texto do professor, ao liberar ou ao reter: recusada; não existe rota para isso | RNC-02, RNC-16 |
| CTC-38 | Comunicado de professor para a turma: não cria destinatários nem notifica antes da liberação | RNC-16, RFC-COM-11 |
| CTC-39 | Anexo de mensagem não liberada pedido por um responsável do aluno: 404 | RNC-16, RNC-07 |
| CTC-40 | Coordenador que também leciona tenta liberar a própria mensagem: recusado | RNC-16 |
| CTC-41 | Liberação em lote de 50 itens com falha em um: nenhum é liberado | RNC-11, RNFC-13 |
| CTC-42 | Item parado na fila além do limite: a coordenação é avisada uma vez; a mensagem continua sem sair | RFC-CNV-16 |
| CTC-43 | Dentro da janela de visualização e fora da de resposta: o responsável lê e não consegue responder | RNC-05 |
| CTC-44 | Liberação de conversas desligada: a mensagem do professor chega à família na hora; a de comunicados, ainda ligada, continua exigindo liberação | RNC-17 |
| CTC-45 | Liberação desligada com 3 mensagens na fila: as 3 continuam aguardando até a coordenação decidir | RNC-17 |
| CTC-46 | "Libera sozinha depois de 4 horas": mensagem parada é liberada pelo sistema, registrada na auditoria como liberação automática | RNC-17 |
| CTC-47 | Cada opção da RNC-17 testada nos seus valores extremos e fora da faixa (recusado com 422) | RNC-17 |
| CTC-48 | Alteração de qualquer opção gera registro de auditoria com valor anterior e novo | RNC-17, RNC-15 |
| CTC-49 | Busca no código: nenhum dos valores padrão da RNC-17 aparece fora do catálogo de configuração | RNC-17 |
| CTC-50 | Ajuste de janela na turma do 4º B não muda a janela das demais turmas | RNC-17, RNC-05 |
| CTC-51 | Retida com pedido de edição: o professor edita, a nova versão volta à fila e a anterior fica no histórico; retida com pedido de exclusão: o professor exclui e o envio é encerrado | RNC-16 |
| CTC-52 | Mensagem retida e sem ação do professor: continua retida, não é liberada nem excluída pelo sistema | RNC-16 |
