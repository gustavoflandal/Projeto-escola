# Decisões — Alcance Comunica

> Origem: perguntas levantadas pela equipe ao escrever a [especificação](../02-especificacao/especificacao-modulo-comunicacao.md), em 2026-11-22. Cada uma traz exemplo, opções e recomendação. Enquanto não houver resposta, vale o **provisório**, só para o desenho.

Legenda: 🟢 decidida · ⏳ aguardando o responsável · 🔧 técnica, resolvida pela equipe e apenas comunicada.

## Resumo

| ID | Pergunta | Situação | Provisório |
| --- | --- | --- | --- |
| C-01 | Qual é o nome? | 🟢 2026-11-22: **Alcance Comunica** | — |
| C-02 | Produto separado ou parte do Alcance? | 🟢 2026-11-22: **parte do Alcance**; o nome é só o título do aplicativo ([ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md)) | — |
| C-03 | Como o aplicativo chega ao celular da família? | 🟢 2026-11-22: **A**, um só aplicativo web, com APK para Android e tela inicial no iPhone. Falta só o detalhe da distribuição do APK (C-17) | — |
| C-04 | Alunos acessam? | ⏳ | Não na Fase 1 |
| C-05 | A ciência de um responsável vale pelo aluno, ou todos precisam dar? | 🔧 opção de configuração (`RNC-17`) | Padrão: basta um |
| C-06 | Comunicado de professor passa por aprovação da coordenação? | 🟢 2026-11-22: **sim, sempre**, junto com toda mensagem de professor (`RNC-16`) | — |
| C-07 | A coordenação pode ler as conversas de professores com famílias? | 🟢 2026-11-22: **sim, participa de todas**: libera o que o professor envia e recebe o que o pai envia (`RNC-10`, `RNC-16`) | — |
| C-08 | Por quanto tempo o pai fica conectado no celular? | 🔧 opção de configuração (`RNC-17`) | Padrão: 30 dias sem uso |
| C-09 | Como convidar quem não tem e-mail? | ⏳ | E-mail obrigatório na Fase 1 |
| C-10 | WhatsApp ou SMS como meio de aviso? | ⏳ | Fora da Fase 1 |
| C-11 | A família pode iniciar conversa com o professor? | 🟢 2026-11-22: **sim**; a mensagem chega ao professor e à coordenação, dentro da janela de uso | — |
| C-23 | Detalhes da janela de uso | 🟢 2026-11-22: **viram opções de configuração** (`RNC-17`), com as recomendações como padrão | — |
| C-24 | Detalhes da liberação | 🟢 2026-11-22: **viram opções de configuração** (`RNC-17`), com as recomendações como padrão | — |
| C-25 | Os valores padrão da `RNC-17` estão certos para a escola-piloto? | ⏳ não bloqueia; confere-se na implantação | Os da tabela |
| C-12 | Fotos de alunos em comunicados | ⏳ | Permitidas, com confirmação de quem publica |
| C-13 | Por quanto tempo guardar conversas e comunicados? | 🔧 opção de configuração (`RNC-17`); o prazo mínimo legal ainda pede orientação jurídica | Padrão: 2 anos após o ano letivo |
| C-14 | Quando a escola-piloto precisa usar? | ⏳ | Depois da Fase 1 do Alcance |
| C-15 | O Comunica entra na Fase 1 do Alcance ou depois dela? | 🟢 2026-11-22: **depois** da Fase 1; se a escola precisar do canal no início de 2027, o corte mínimo é MC0 a MC4 | — |
| C-16 | Escolhas técnicas (conta e rotas da família, SSE, fila, push) | 🔧 aprovadas pelo responsável em 2026-11-22 | Como na arquitetura (A2 a A12) |
| C-18 | A família terá um "espaço da turma", com o que os professores publicam para a turma e para os grupos (contraturno, apoio)? | 🟢 2026-11-22: **A**, mural só de leitura para a família, na Fase 2 | — |
| C-19 | O calendário da família deve se preencher com o que o Alcance já tem (provas, dias não letivos)? | 🟢 2026-11-22: **A**, sim, na Fase 2 | — |
| C-20 | O Comunica terá autorização de saída do aluno e histórico? | 🟢 2026-11-22: **A**, autorização de saída na Fase 2, sem equipamento; histórico automático fora. As regras da escola viram a C-21 | — |
| C-21 | Regras da autorização de saída: quem pode autorizar, como a portaria confere, divergência entre responsáveis | ⏳ não bloqueia; antes do marco da Fase 2 | — |
| C-17 | O APK vai para a Google Play ou é distribuído por arquivo? | 🟢 2026-11-22: **por link**, de uma pasta em servidor próprio, como já é feito com o APK do SyncroFin. Sem loja | — |
| C-22 | Com que ferramenta o APK é gerado, e um APK serve a todas as escolas? | 🔧 2026-11-22, por delegação do responsável: **casca do tipo atividade web confiável, um APK por escola, gerado por script**; a validar num protótipo no início do MC8 | — |

---

### C-01 · Nome do produto
**Decisão (2026-11-22, conversa com o responsável): Alcance Comunica.**
- **Caminho:** o pedido chamava o módulo de "clip escola". A equipe apontou que ClipEscola é marca de uma plataforma do mesmo ramo. O responsável propôs "Clip Alcance" (mantinha o "Clip", a parte distintiva da marca alheia) e depois "AlcanceCom" (lido, parece "Alcance.com"; falado, soa como frase incompleta). A equipe sugeriu escrever a palavra inteira, e o responsável aprovou: "Alcance Comunica ficou ótimo".
- **Uso:** "Alcance Comunica" na marca, no aplicativo e no menu; `comunica` no código (pacotes, rotas, variáveis `ALCANCE_COMUNICA_*`). "Comunica" é igual em português e em espanhol.
- **A fazer antes de material público:** consulta de marca no INPI para "Alcance Comunica" (a marca "Alcance" já é do projeto).

### C-02 · Produto separado ou parte do Alcance
**Decisão (2026-11-22, conversa com o responsável): parte do Alcance.** Nas palavras dele: "não é um produto novo, é apenas um título de referência para o apk".
- **O que significa:** mesmo repositório, mesmo programa e mesmo banco do Alcance. Não há venda isolada, cadastro próprio nem integração por eventos. O nome "Alcance Comunica" identifica o aplicativo das famílias e o módulo.
- **Consequência que a equipe registra:** o Alcance passa a ter contas de família e a precisar de endereço na internet quando o módulo está ligado. A resposta é isolar a área da família e deixar o módulo desligado por padrão ([ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md), [segurança](../03-arquitetura/seguranca-e-lgpd.md)).
- **Documentos revistos:** README, especificação (0.2), arquitetura, modelo de dados, API, segurança, plano e prompts. A proposta anterior (produto acoplável, no padrão do Lastro) foi descartada.

### C-03 · Forma do aplicativo
**Decisão (2026-11-22, conversa com o responsável): opção A.** Diante da recomendação, a resposta foi "ok, concordo 100%". As duas perguntas de detalhe ficaram sem resposta e viraram a C-17.

**Contexto (2026-11-22):** o responsável referiu-se ao aplicativo como "apk", que é o arquivo de instalação do Android. iPhone não instala APK.
**Pergunta:** como as famílias vão instalar o Alcance Comunica?
**Exemplo:** a mãe de A01 tem um Android e o pai tem um iPhone. A escola manda um link. O que cada um faz?
- **A (recomendada):** um só aplicativo web. No Android, ele também é empacotado como **APK** e pode ir para a Google Play ou ser enviado pela escola. No iPhone, a família abre o link e toca em "adicionar à tela inicial". Um só código, sem escrever aplicativo à parte. Limite: no iPhone, as notificações só funcionam depois desse passo; quem não o faz recebe por e-mail.
- **B:** A, mais publicação na App Store da Apple com uma casca própria. Instalação familiar no iPhone. Custo: conta de desenvolvedor da Apple, revisão a cada versão e risco de recusa por ser casca de site.
- **C:** só o APK do Android na Fase 1; iPhone usa pelo navegador, sem instalar.

**Perguntas dentro da pergunta:** o APK precisa estar na Google Play, ou basta a escola distribuir o arquivo? As famílias da escola-piloto usam iPhone em número relevante?
**Impacto:** define o MC0 (casca do aplicativo) e o MC8 (empacotamento).

### C-04 · Alunos acessam
**Pergunta:** os alunos terão conta? O pedido cita pais, professores e coordenação.
**Recomendação:** não na Fase 1. Conta de criança pede consentimento específico e outro desenho de tela. Reavaliar para os anos finais.

### C-05 · Ciência de um ou de todos os responsáveis
**Exemplo:** A03 tem mãe e pai cadastrados. A mãe toca em "Ciente" na reunião de pais. O painel mostra A03 como resolvido, ou continua esperando o pai?
- **A (recomendada):** basta um. O painel mostra, no detalhe, quem respondeu.
- **B:** todos precisam responder.
- **C:** opção por comunicado ("exigir de todos"), para casos como autorização de viagem.

**Recomendação:** A como padrão, com a C disponível depois.

### C-06 · Aprovação de comunicado de professor
**Exemplo:** a professora escreve um aviso de mudança de data de prova para a turma. Ele vai direto às famílias, ou a coordenação lê e libera antes?
**Recomendação:** opção da escola, desligada por padrão. Aprovação obrigatória atrasa o recado do dia a dia.

### C-07 · Supervisão das conversas
**Exemplo:** um pai reclama do que a professora teria escrito. A coordenação pode abrir a conversa?
- **A (recomendada):** sim, pode ler; cada leitura fica registrada; famílias e professores são informados, no aviso de privacidade, de que o canal é da escola.
- **B:** só mediante denúncia de uma das partes.
- **C:** não pode.

**Impacto:** aviso de privacidade, auditoria e confiança dos professores. O administrador (técnico) **não** lê conversas no provisório.

### C-08 · Sessão no celular da família
**Exemplo:** a mãe entra hoje. Daqui a duas semanas chega um comunicado: ela abre direto, ou precisa digitar a senha de novo?
**Recomendação:** fica conectada por 30 dias sem uso, com a lista de aparelhos para encerrar. Pedir senha a cada vez derruba a leitura; o risco do celular perdido é coberto pelo encerramento remoto e pelo bloqueio do próprio aparelho.

### C-09 · Convite sem e-mail
**Pergunta:** há famílias sem e-mail na escola-piloto? Se houver, o convite precisa de outro caminho (código impresso entregue na secretaria, ou SMS).
**Recomendação:** e-mail obrigatório na Fase 1, com convite impresso (código de uso único entregue em mãos) como alternativa sem custo. SMS depende da C-10.

### C-10 · WhatsApp e SMS
**Pergunta:** a escola quer que o aviso "há um comunicado novo" também chegue por WhatsApp ou SMS?
**Recomendação:** fora da Fase 1. Tem custo por mensagem, exige contrato com provedor e leva o telefone das famílias a um terceiro. O conteúdo nunca iria por esses meios, só o aviso.

### C-11 · Família inicia conversa com professor
**Exemplo:** o pai quer perguntar à professora de Matemática sobre a tarefa. Ele pode abrir a conversa, ou só responde quando a professora chama?
**Recomendação:** pode, com a opção ligada por padrão e o horário de atendimento protegendo o professor. A escola que preferir concentra tudo na coordenação desligando a opção.

### C-12 · Fotos de alunos
**Exemplo:** a professora quer mandar à turma as fotos da feira de ciências, em que aparecem vários alunos.
**Pergunta:** a escola já colhe autorização de uso de imagem na matrícula? O sistema deve guardar, por aluno, se há autorização?
**Recomendação:** na Fase 1, permitir com a confirmação de quem publica (`RFC-ANX-05`) e só para as famílias da própria turma. Guardar a autorização por aluno e avisar quando faltar fica para a Fase 2.

### C-13 · Retenção
**Pergunta:** por quanto tempo a escola precisa guardar as conversas e os comunicados depois que o ano letivo termina?
**Recomendação:** 2 anos, com a auditoria por 5. A confirmar com a orientação jurídica da escola.

### C-14 · Escola-piloto e prazo
**Pergunta:** existe data em que a escola precisa do canal funcionando (início do ano letivo de 2027, primeira reunião de pais)?
**Impacto:** define o que entra no primeiro corte.

### C-15 · Ordem no portfólio
**Contexto:** a Fase 1 do Alcance (substituir a planilha) precisa ficar pronta até o início do ano letivo de 2027 e ainda tem M9b, M9c, M10, M11 e a homologação do M6 pela frente. O Comunica agora é parte do Alcance e disputa o mesmo tempo.
**Pergunta:** o Comunica entra na Fase 1, ao lado desses marcos, ou começa depois dela?
**Decisão (2026-11-22, conversa com o responsável): depois da Fase 1**, conforme a recomendação ("ok, concordo 100%"). Até lá, só documentação e decisões. Se a escola precisar do canal no início de 2027, o corte mínimo é MC0 a MC4 (comunicados com ciência), sem conversas.

### C-16 · Escolhas técnicas 🔧
Conta da família fora de `usuario`, sessão e rotas próprias, cliente da família compilado à parte, SSE para tempo real, fila de notificações em tabela do PostgreSQL, Web Push com chaves da instância e reuso de anexos e auditoria do Alcance. Justificativas em [arquitetura, seção 3](../03-arquitetura/arquitetura.md#3-decisões-de-desenho). As que forem estruturais entram na ADR-0026 ou em ADR própria no contrato do MC0.
**Aprovação (2026-11-22):** o responsável concordou com o desenho de contenção do risco (módulo desligado por padrão, área da família isolada, exposição mínima). A revisão do `arquiteto` e do `seguranca-lgpd` continua obrigatória antes do MC0.

### C-17 · Distribuição do APK e iPhone
**Origem:** perguntas de detalhe da C-03, que ficaram sem resposta em 2026-11-22.
**Pergunta:** o APK do Android precisa estar na Google Play, ou basta a escola enviar o arquivo às famílias? E quantas famílias da escola usam iPhone?
**Exemplo:** pela Google Play, a mãe de A01 procura "Alcance Comunica" e instala; pelo arquivo, ela recebe um link, baixa e precisa autorizar a instalação de fonte desconhecida, o que o Android apresenta com um alerta de segurança.
**Recomendação da equipe (não adotada):** Google Play, porque a instalação por arquivo mostra um alerta do Android.
**Decisão (2026-11-22, conversa com o responsável): distribuição por link.** "O apk vai ser baixado de um repositório particular através de um link. Como já é feito com syncrofin apk que fica em uma pasta no svr."
- **Como fica:** o APK do Alcance Comunica fica numa pasta do servidor, servido por HTTPS; a escola envia o link às famílias (no convite e no primeiro acesso). Sem conta de desenvolvedor, sem revisão de loja, publicação imediata.
- **Cuidados que a equipe acrescenta 🔧:**
  - o link é sempre HTTPS, em domínio do projeto, e a página de download mostra a versão e o código de verificação do arquivo;
  - o APK é assinado sempre com a mesma chave, guardada fora do repositório: perder a chave impede atualizar quem já instalou;
  - a página traz o passo a passo ilustrado do alerta "instalar aplicativos desconhecidos" do Android, que toda família vai ver;
  - sem loja não há atualização automática: o aplicativo confere a versão ao abrir e avisa quando houver uma nova. Como o APK é uma casca sobre o cliente web, a maior parte das mudanças chega sem reinstalar;
  - a pergunta sobre iPhone continua valendo: quem usa iPhone instala pela tela inicial, sem APK.
- **Impacto:** MC8. Abre a questão técnica C-22.

### C-18 · Espaço da turma
**Origem:** [referência de funcionalidades](../01-estudo/referencia-de-funcionalidades.md) (2026-11-22). No aplicativo de exemplo, a família escolhe uma turma (a regular, a de inglês, o contraturno, a assistência pedagógica) e vê o que os professores dela publicaram, com contador de novidades.
**Decisão (2026-11-22, conversa com o responsável): opção A**, conforme a recomendação ("1-sim, 2-sim, 3-sim").

**Pergunta:** o Alcance Comunica deve ter esse espaço por turma?
**Exemplo:** a mãe de A01 abre "7º ano" e vê, em ordem, a tarefa de Matemática, o aviso do trabalho de Ciências e o que foi dado hoje em Português. Abre "Contraturno" e vê o recado do instrutor.
- **A (recomendada):** sim, na Fase 2, como **mural só de leitura** para a família. Os professores publicam; os pais não escrevem ali nem se veem (dúvida vira conversa particular). Os grupos vêm prontos do Alcance: turmas, disciplinas e atividades do contraturno. O "conteúdo do dia" pode ser publicado a partir do que o professor já registra.
- **B:** sim, como grupo de conversa, com os pais escrevendo. Reproduz o grupo de WhatsApp, com os mesmos problemas de exposição e moderação.
- **C:** não; os comunicados para a turma bastam.

**Impacto:** novo bloco no início da família, novo marco na Fase 2; a opção B contraria o que está em [fora do escopo](../01-estudo/estudo-de-necessidades.md#6-fora-do-escopo).

### C-19 · Calendário da família
**Origem:** [referência de funcionalidades](../01-estudo/referencia-de-funcionalidades.md). O exemplo mostra um mês com provas e eventos.
**Decisão (2026-11-22, conversa com o responsável): opção A**, conforme a recomendação ("1-sim, 2-sim, 3-sim").

**Pergunta:** o calendário da família deve mostrar sozinho o que o Alcance já sabe, além dos eventos que a escola cadastrar?
**Exemplo:** o professor cadastra a prova de Português para 13/11 na tela de instrumentos. Sem mais nada, a prova aparece no calendário das famílias daquela turma, junto com o feriado do dia 20.
- **A (recomendada):** sim, na Fase 2: dias não letivos, início e fim dos períodos e instrumentos com data, mais os eventos da escola. Cada tipo pode ser ligado ou desligado pela coordenação.
- **B:** só eventos digitados pela escola.

**Atenção:** mostrar a data de uma prova não é mostrar nota. Notas e frequência continuam fora até a Fase 3.

### C-20 · Autorização de saída
**Origem:** [referência de funcionalidades](../01-estudo/referencia-de-funcionalidades.md). O exemplo tem "autorizações de saída" e "histórico" de entrada e saída.
**Decisão (2026-11-22, conversa com o responsável): opção A**, conforme a recomendação ("1-sim, 2-sim, 3-sim").

**Pergunta:** a escola quer que o responsável autorize, pelo aplicativo, quem pode buscar o aluno ou uma saída antecipada? E quer o histórico de entradas e saídas?
**Exemplo:** o pai de A02 avisa, às 10h, que a avó vai buscá-lo às 15h. A portaria vê o aviso com o nome da avó e registra a saída.
- **A (recomendada):** autorização de saída na Fase 2, sem equipamento: o responsável informa quem busca e quando, a escola confirma e registra. O histórico automático de entrada e saída (catraca, cartão) continua fora.
- **B:** as duas coisas, com integração a catraca.
- **C:** nenhuma.

**Impacto:** é função de **segurança da criança**: quem pode autorizar (só responsável com guarda?), como a portaria confere a identidade e o que acontece se dois responsáveis divergirem precisam de regra da escola antes de qualquer desenho. A portaria vira um novo tipo de usuário.

### C-21 · Regras da autorização de saída
**Origem:** a C-20 foi aprovada em 2026-11-22; por ser função de segurança da criança, as regras precisam vir da escola antes do desenho.
**Perguntas, a levar à escola-piloto:**
1. Qualquer responsável cadastrado pode autorizar a saída, ou só o principal? Exemplo: o pai de A02 autoriza a avó; a mãe, que é a principal, não foi consultada.
2. Se dois responsáveis divergirem (um autoriza, o outro desautoriza), o que vale? Recomendação: a saída fica bloqueada e a coordenação decide.
3. Como a portaria confere quem veio buscar? Recomendação: nome e documento informados pelo responsável na autorização, conferidos à vista; sem foto na Fase 2.
4. Existe lista fixa de pessoas autorizadas por aluno (avós, transporte escolar), além das autorizações de um dia?
5. O aluno pode sair sozinho com autorização? A partir de que série?
6. Quem na escola confirma e registra a saída? A portaria passa a ser um tipo de usuário, com acesso só a essa tela.

**Impacto:** modelo de dados, perfis e auditoria da Fase 2. Há restrição que a escola deve informar à parte e fora do sistema, se existir: decisão judicial sobre quem pode retirar a criança.

### C-22 · Um APK para todas as escolas ou um por escola 🔧
**Origem:** a C-17 (APK por link, sem loja) combinada com a [ADR-0008](../../arquitetura/adr/0008-instancia-por-escola.md): cada escola tem a própria instância, em endereço próprio. O APK precisa saber a qual escola se ligar.
**Delegação (2026-11-22):** perguntado sobre a ferramenta usada no APK do SyncroFin, o responsável respondeu: "todo o desenvolvimento é feito por IA (Claude opus), então creio que a ferramenta é uma conveniência do projeto. Ela pode ser definida de acordo com aquilo que for melhor para o projeto."

**Decisão da equipe: casca do tipo "atividade web confiável" (TWA), um APK por escola, gerado por script.**

| Critério | TWA, um APK por escola (escolhida) | Casca com navegador embutido (Capacitor), um APK só |
| --- | --- | --- |
| Código | Nenhum código Android: o APK só abre o cliente web da escola em tela cheia | Projeto Android a manter, com extensões nativas |
| Notificações | O push da web funciona como no navegador; vale o desenho já feito (A9), com chaves de cada instância | O navegador embutido do Android **não** entrega push da web. Exigiria o serviço de mensagens do Google, com uma credencial central em todas as escolas ou um servidor intermediário |
| Sessão e segurança | Mesma origem da instância: cookie `SameSite=Strict` e CSP sem mudança | Cliente em origem diferente da API: mexe em cookie, CORS e CSP |
| Atualização | O conteúdo é sempre o do servidor; o APK quase nunca muda | Igual, se carregar do servidor |
| Escolas | Um APK por escola, preso ao endereço dela | Um APK só para todas |
| Custo próprio | Gerar e assinar um APK a cada escola nova (automatizado) | Nenhum por escola |

**Como fica:**
- um script (`ferramentas/apk`) recebe o endereço, o nome e o ícone da escola e gera o APK assinado, com identificador próprio (`…comunica.<escola>`), o que permite a um responsável com filhos em duas escolas ter os dois aplicativos;
- o APK fica na pasta de download da **própria instância** da escola, servido por HTTPS, com a página de instruções (C-17);
- a instância publica o arquivo de vínculo (`/.well-known/assetlinks.json`) com a impressão digital da chave de assinatura; sem ele, o aplicativo abre com a barra de endereço do navegador;
- a chave de assinatura é uma só para todas as escolas, guardada fora do repositório;
- exige o Chrome (ou outro navegador compatível) no aparelho, o que é o padrão no Android.

**Validação obrigatória antes de fechar:** protótipo no início do MC8, num celular real, cobrindo instalação por link, abertura em tela cheia, push com o aplicativo fechado e atualização do conteúdo. Se o push ou a tela cheia falharem fora da loja, a alternativa é a casca com navegador embutido, com o custo descrito na tabela.
**Quem acompanha:** `especialista-notificacoes` e `seguranca-lgpd`.

### Decisão de 2026-11-22 sobre liberação e horário (C-06, C-07, C-11)
Nas palavras do responsável: "todas as mensagens entre professores e pais passam por liberação da coordenação. Quando o professor manda, a coordenação libera o envio; quando o pai manda, a coordenação e o professor recebem. A coordenação pode liberar o horário em que as mensagens podem ser enviadas, visualizadas e respondidas."
- **Complemento (2026-11-22):** "coordenação não pode editar o que o professor escreve, só pode reter e pedir que o professor edite ou exclua." Registrado na `RNC-16` como garantia não configurável.
- **C-06:** deixa de ser opção da escola. Todo comunicado e toda mensagem de professor às famílias esperam a liberação (`RNC-16`). A equipe leu "mensagens" como incluindo os comunicados de professor; se a intenção for só as conversas, basta dizer.
- **C-07:** a coordenação não só pode ler: ela está em toda conversa (`RNC-10`). As recomendações anteriores (leitura sob registro, ou só com denúncia) ficam superadas.
- **C-11:** o pai pode escrever ao professor; a coordenação recebe junto.
- **Horário:** o "horário de atendimento", que só segurava notificações, virou **janela de uso** com três permissões (`RNC-05`).

### C-23 · Detalhes da janela de uso
**Origem:** a decisão acima fala em horário para enviar, visualizar e responder, sem dizer o alcance.
1. **Vale para comunicados?** Exemplo: a escola publica às 19h o aviso de que não haverá aula amanhã. Com a janela fechando às 18h, a família só o veria às 7h30. *Recomendação:* a janela vale só para as conversas; comunicado da escola pode ser lido a qualquer hora.
2. **Uma janela para a escola ou por turma?** Exemplo: o período da tarde vai até as 19h. *Recomendação:* janela da escola, com ajuste por turma.
3. **O que a família vê fora do horário de visualização?** *Recomendação:* só "há mensagens à espera; disponíveis a partir das 7h30", sem o texto.
4. **A janela vale também para o professor?** Exemplo: a professora quer ler em casa, às 21h, o que um pai escreveu. *Recomendação:* sim, a mesma regra, para proteger o professor de trabalho fora de hora; a coordenação decide se abre exceção.
5. **Canais de atendimento (secretaria, coordenação) seguem a mesma janela?** *Recomendação:* cada canal tem a sua.

### C-24 · Detalhes da liberação
**Origem:** `RNC-16`.
1. **Coordenador que também dá aula** libera as próprias mensagens? *Recomendação:* não; outro coordenador libera. Em escola com um coordenador só, a regra não se aplica (ele escreve como coordenação).
2. **Coordenação ausente.** Exemplo: a professora escreve às 8h sobre um aluno com febre; a coordenadora está em reunião até as 11h. A mensagem fica parada. *Opções:* (A) nada sai sem liberação, com aviso de item parado (provisório, fiel à decisão); (B) a direção e a secretaria também podem liberar; (C) mensagens marcadas como urgentes saem na hora e a coordenação é avisada. *Recomendação:* A com B, e orientar que urgência se resolve por telefone.
3. **Limite de espera** para o aviso de item parado. *Recomendação:* 2 horas dentro da janela.
4. **A família sabe que houve liberação?** *Recomendação:* vê só o aviso geral de que a coordenação acompanha a conversa, sem marca por mensagem.

### Determinação de 2026-11-22: regras configuráveis (C-23, C-24)
"Essas regras devem ser configuradas e não hardcode."
- As perguntas da C-23 e da C-24 deixam de pedir uma resposta única: cada uma virou uma **opção** da tela "Regras de comunicação" (`RNC-17`), com a recomendação da equipe como valor padrão. A escola muda quando quiser.
- O mesmo vale para os valores que estavam marcados como provisórios na especificação (prazo de remoção, limites, validade do convite, sessão, retenção, regra de ciência): saem do texto das regras e vão para o catálogo de configuração. Com isso, C-05, C-08 e C-13 também passam a ser padrões ajustáveis, e não decisões fixas.
- Ficam **fora** da configuração as garantias de segurança (lista na `RNC-17`).

### C-25 · Valores padrão
**Pergunta:** os padrões da tabela da `RNC-17` servem para a escola-piloto? Os que mais mudam o dia a dia: liberação ligada para conversas e comunicados; janela das 7h30 às 18h; comunicados da escola lidos a qualquer hora; mensagem parada continua parada.
**Impacto:** nenhum no código; é só o valor inicial. Conferir na implantação.

