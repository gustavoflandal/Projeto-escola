# Estudo de necessidades — Alcance Comunica

> Origem: pedido do responsável em 2026-11-22. Levantamento da equipe, a validar com a escola-piloto.

## 1. O problema

Hoje a comunicação de uma escola de ensino fundamental com as famílias se espalha por cinco meios, e nenhum deles dá à escola a certeza de que a mensagem chegou.

| Meio | O que falha |
| --- | --- |
| Agenda de papel e bilhete | Depende da criança; não há prova de leitura; a resposta demora dias |
| Grupo de WhatsApp da turma | Expõe o telefone pessoal do professor; mistura recado oficial com conversa; assuntos de um aluno aparecem para todos; sem horário; a escola não tem registro |
| WhatsApp individual | O professor vira atendimento 24 horas; a coordenação não sabe o que foi combinado; o histórico some quando o professor sai |
| E-mail | Baixa leitura; cai em spam; sem confirmação |
| Telefone | Não deixa registro; interrompe a aula |

Consequências: passeio sem autorização assinada, reunião com poucos pais, família que diz "ninguém me avisou" sem que a escola possa provar o contrário, e dados de crianças em aplicativos pessoais, fora do controle da escola (LGPD).

## 2. Referência de mercado

A categoria é conhecida como "agenda digital" ou "plataforma de comunicação escolar". A referência citada no pedido é a **ClipEscola**, uma plataforma brasileira. A descrição pública do aplicativo dela (lojas de aplicativos, consultada em 2026-11-22) lista agenda de recados, conversas em tempo real entre escola e pais, confirmação de visualização, calendário de eventos, registro de entrada e saída, transmissão de aulas, assinatura digital de documentos e acompanhamento de inadimplência.

A comparação função a função, feita sobre as telas enviadas pelo responsável, está em [referencia-de-funcionalidades.md](referencia-de-funcionalidades.md).

O que essa categoria ensina:

- **O núcleo que justifica a adoção** é pequeno: recado oficial com confirmação de leitura, conversa organizada por aluno e notificação no celular.
- **O restante** (aulas ao vivo, catraca, GPS, contratos, cobrança) são produtos em si. Parte deles já tem dono no portfólio: cobrança e contrato são do Lastro.
- **O diferencial** deste módulo é fazer parte do Alcance: a família recebe, pelo mesmo canal, o que o registro pedagógico já sabe (objetivos alcançados, frequência, boletim), sem a escola redigitar nada.

Este módulo **não copia** marca, telas nem textos de nenhum concorrente. O nome é **Alcance Comunica** ([C-01](../04-projeto/decisoes-pendentes.md#c-01--nome-do-produto)).

## 3. Personas

| Persona | Contexto | O que quer | O que teme |
| --- | --- | --- | --- |
| **Responsável** (mãe, pai, avó; R01…) | Celular próprio, pouco tempo, às vezes dois ou três filhos na escola, familiaridade com WhatsApp | Saber o que precisa fazer e até quando; falar com a pessoa certa; não perder aviso importante | Aplicativo complicado, excesso de notificação, expor assunto do filho a outros pais |
| **Professor(a)** | Tablet ou computador da escola e celular próprio; leciona para uma ou várias turmas | Avisar a turma em um minuto; tratar um assunto de um aluno com a família certa; ter horário para responder | Virar atendimento a qualquer hora; ter o número pessoal exposto; ser cobrado por mensagem que não viu |
| **Coordenação** | Computador; responde pela escola diante das famílias | Publicar comunicados oficiais; saber quem leu e quem não leu; acompanhar as conversas sensíveis; ter registro | Recado que não chega; conflito sem histórico; professor combinando algo fora da regra da escola |
| **Administração** | Configura o sistema | Convidar famílias, definir canais, horários e categorias, cumprir a LGPD | Conta de responsável errado vendo dado de criança |

Alunos **não** acessam o módulo na Fase 1 ([C-04](../04-projeto/decisoes-pendentes.md#c-04--alunos-acessam)).

## 4. Jornadas principais

### 4.1 Comunicado com ciência (a mais importante)

```mermaid
sequenceDiagram
    participant C as Coordenação
    participant S as Alcance Comunica
    participant R as Responsável (celular)

    C->>S: escreve "Reunião de pais, 12/03, 19h", destino: 4º B, exige ciência
    S->>S: resolve os destinatários (responsáveis ativos dos alunos do 4º B)
    S-->>R: notificação "Novo comunicado da escola" (sem conteúdo)
    R->>S: abre, lê, toca em "Ciente"
    S->>S: registra leitura e ciência (quem, quando, dispositivo)
    C->>S: abre o painel: 21 de 24 alunos com ciência
    C->>S: "Lembrar quem falta"
    S-->>R: lembrete só para os pendentes
```

### 4.2 Conversa sobre um aluno

1. A professora abre a ficha de A07 e inicia uma conversa com os responsáveis: "A07 esqueceu o material de Artes hoje."
2. Os responsáveis de A07 recebem a notificação. Nenhum outro pai vê a conversa.
2a. Antes disso, a mensagem da professora passou pela **liberação da coordenação** ([RNC-16](../02-especificacao/especificacao-modulo-comunicacao.md#rnc-16--liberação-pela-coordenação)); só então a família a recebeu.
3. A mãe quer responder às 21h. A janela de uso está fechada ([RNC-05](../02-especificacao/especificacao-modulo-comunicacao.md#rnc-05--horário-de-atendimento)): o aplicativo informa que ela poderá responder a partir das 7h30. No dia seguinte, a resposta chega à professora e à coordenação ao mesmo tempo.
4. A coordenação acompanha a conversa inteira, e as duas partes sabem disso ([RNC-10](../02-especificacao/especificacao-modulo-comunicacao.md#rnc-10--supervisão-da-coordenação)).

### 4.3 Primeiro acesso da família

1. O responsável já está cadastrado no Alcance, com nome, parentesco, e-mail e telefone.
2. A administração dispara o convite. O responsável recebe um link de uso único, válido por 7 dias.
3. Ele define a senha, aceita o aviso de privacidade, instala o aplicativo na tela inicial e autoriza as notificações.
4. Se tem dois filhos na escola, vê os dois na mesma conta, com um seletor de aluno.

### 4.4 Autorização de passeio

Comunicado do tipo **autorização**: o responsável escolhe "Autorizo" ou "Não autorizo" até a data-limite. A coordenação exporta a lista. A resposta pode ser trocada até o prazo, e cada troca fica no histórico.

## 5. Necessidades atendidas

| # | Necessidade | Quem | Atendida por | Fase |
| --- | --- | --- | --- | --- |
| N1 | Enviar recado oficial a toda a escola, a um nível, a uma turma ou a um aluno | Coordenação, professor | `RFC-COM` | 1 |
| N2 | Saber quem leu e quem deu ciência | Coordenação, professor | `RFC-COM`, `RFC-PAI` | 1 |
| N3 | Colher autorização (sim ou não) com prazo | Coordenação | `RFC-COM` | 1 |
| N4 | Conversar com a família de um aluno sem expor o telefone | Professor, responsável | `RFC-CNV` | 1 |
| N5 | Falar com a coordenação ou a secretaria por um canal único | Responsável | `RFC-CNV` | 1 |
| N6 | Ser avisado no celular, sem excesso | Responsável | `RFC-NOT` | 1 |
| N7 | Ter horário definido para enviar, ver e responder mensagens | Professor, coordenação | `RFC-NOT`, `RNC-05` | 1 |
| N8 | Anexar foto, PDF e documento | Todos | `RFC-ANX` | 1 |
| N9 | Convidar as famílias com segurança | Administração | `RFC-ACE` | 1 |
| N10 | Ter registro do que foi comunicado e quando | Coordenação | Auditoria, `RNC-02` | 1 |
| N11 | Usar em português ou em espanhol | Todos | `RNFC-08` | 1 |
| N12 | Calendário com provas, dias não letivos e eventos, sem a escola digitar duas vezes | Todos | `RFC-AGD` | 2 |
| N13 | Enquete e formulário simples | Coordenação | `RFC-ENQ` | 2 |
| N14 | Espaço da turma: tarefa de casa, "o que fizemos hoje", recados dos grupos | Professor, responsável | `RFC-TUR` | 2 |
| N17 | Autorizar quem busca o aluno ou uma saída antecipada | Responsável, portaria | `RFC-SAI` | 2 |
| N15 | Ver boletim, frequência e objetivos do filho | Responsável | `RFC-JAN` | 3 |
| N16 | Receber avisos financeiros sem misturar com o pedagógico | Responsável | Fronteira com o Lastro | 3 |

## 6. Fora do escopo

| Item | Por quê |
| --- | --- |
| Grupo de conversa entre pais | Risco de exposição de dados de menores e de conflito sem moderação; não é canal da escola |
| Aulas ao vivo e ambiente virtual de aprendizagem | Outro produto |
| Registro automático de entrada e saída, catraca, GPS | Exige equipamento e outro modelo de risco. A **autorização** de saída, sem equipamento, entra na Fase 2 (C-20) |
| Contrato, matrícula e cobrança | Pertencem ao Lastro |
| Integração com WhatsApp ou SMS | Custo por mensagem e dado de menor em plataforma de terceiro; reavaliar depois ([C-10](../04-projeto/decisoes-pendentes.md#c-10--whatsapp-e-sms)) |
| Tradução automática das mensagens | A interface é bilíngue; o conteúdo escrito pelas pessoas não é traduzido |
| Acesso de alunos | [C-04](../04-projeto/decisoes-pendentes.md#c-04--alunos-acessam) |

## 7. Como saber se deu certo

| Indicador | Meta para o piloto (provisória) |
| --- | --- |
| Famílias com conta ativada em 30 dias | ≥ 85% dos alunos com ao menos um responsável ativo |
| Leitura de comunicado em 48 h | ≥ 80% dos alunos alcançados |
| Ciência em comunicado que a exige, até o prazo | ≥ 90% |
| Tempo para a coordenação publicar um comunicado | ≤ 2 minutos |
| Professores que deixaram de usar grupo de WhatsApp da turma | 100% na turma-piloto |
