# Especificação — Módulo de Ponto do Alcance

> Derivado de: [estudo de necessidades](../01-estudo/estudo-de-necessidades.md), [conformidade](../01-estudo/conformidade-portaria-671.md), [referência de mercado](../01-estudo/referencia-de-mercado.md) e [ADR-0029 (proposta)](../03-arquitetura/adr-0029-ponto-modulo-do-alcance.md).
>
> O aplicativo de registro tem especificação própria: [especificacao-apk-coletor.md](especificacao-apk-coletor.md).
>
> Autoridade: abaixo das ADRs aceitas, das decisões 🟢 de [decisoes-pendentes.md](../04-projeto/decisoes-pendentes.md) e da [fronteira com o RH](../03-arquitetura/sincronismo-com-o-rh.md); acima dos demais documentos desta pasta.

## 1. Visão geral

O módulo registra a marcação de jornada de quem trabalha na escola, trata essa marcação em jornada apurada, mostra o espelho ao funcionário e entrega as variáveis ao módulo de RH.

**O que ele não é:** não é folha de pagamento, não calcula valor de hora extra em dinheiro, não conversa com o sistema de folha (quem faz isso é o RH) e, no nível 1, **não é registrador eletrônico de ponto** para efeito de fiscalização.

### 1.1 Objetivos

| Nº | Objetivo | Como se mede |
| --- | --- | --- |
| O1 | Acabar com a folha de ponto assinada em bloco | Toda jornada do mês tem marcação ou ajuste rastreável |
| O2 | Jornada docente sem escala digitada | O previsto do professor vem da grade de aulas, sem digitação |
| O3 | Nenhuma marcação alterada | Zero alteração de marcação; 100% dos acertos como ajuste rastreável |
| O4 | Espelho visto antes do fechamento | Proporção de funcionários que abriram o espelho do mês |
| O5 | Aproveitar o relógio que a escola já tem | AFD do equipamento importado e tratado sem digitação |
| O6 | Entregar o mês fechado ao RH no prazo | Fechamento até o dia de corte, sem pendência |

### 1.2 Premissas

| Nº | Premissa |
| --- | --- |
| PR1 | Módulo do Alcance: mesmo repositório, banco, binário e implantação; ligado por escola e desligado por padrão |
| PR2 | **Depende do módulo de RH**, que é dono do funcionário, do vínculo e das ausências. Sem RH ligado, o ponto não liga |
| PR3 | Nasce no **nível 1** de conformidade; o nível 2 é o marco `MT8`, condicionado a decisão explícita |
| PR4 | Nenhuma regra de jornada no código: tudo vem do perfil de jornada |
| PR5 | Marcação imutável, com NSR e hash, **desde o primeiro marco**, nos dois níveis |
| PR6 | Interface em `pt-BR` e `es`; conformidade formal só do Brasil |
| PR7 | Nenhum dado real de funcionário em documento, tela de exemplo ou teste: use `F01`…`F12` |

### 1.3 Restrições

| Nº | Restrição |
| --- | --- |
| RE1 | Nenhum valor em dinheiro é calculado pelo módulo |
| RE2 | Localização **só no instante da marcação**; nenhum rastreamento |
| RE3 | Biometria desligada por padrão, com método alternativo sempre disponível |
| RE4 | Nenhum dado de ponto em tela pedagógica; nada visível à família |
| RE5 | No nível 1, nenhuma tela, arquivo ou material comercial usa os nomes AFD, AEJ ou comprovante de registro de ponto |

## 2. Atores e permissões

O módulo **não cria papéis novos**: usa os do RH ([ADR-0028, item 5](../../projeto-rh/03-arquitetura/adr-0028-rh-modulo-do-alcance.md)), porque quem cuida de pessoal cuida de jornada. Acrescenta um papel só.

| Papel | Quem | No ponto |
| --- | --- | --- |
| `pessoal_gestor` | Direção | Tudo: configuração, aprovação de ajuste acima da alçada, fechamento, arquivos de fiscalização |
| `pessoal_operador` | Secretaria, RH | Escala, tratamento, ajustes, fechamento, importação, espelhos |
| `pessoal_coordenacao` | Coordenação | Painel do dia dos docentes, atividade externa, ajuste de docente da sua coordenação |
| `pessoal_chefia` | Chefe de setor | Escala, presença e ajuste **da própria lotação** |
| `ponto_totem` (**novo**) | Nenhuma pessoa: é o **aparelho** em modo totem | Só criar marcação. Não lê espelho, não lê cadastro, não lista funcionário |
| (sem papel) | Qualquer funcionário | A própria marcação, o próprio espelho, os próprios pedidos |

### 2.1 Matriz de permissões

| Função | gestor | operador | coordenação | chefia | totem | funcionário |
| --- | --- | --- | --- | --- | --- | --- |
| Criar marcação própria | — | — | — | — | — | sim (coletor) |
| Criar marcação de terceiro | — | — | — | — | **sim, só no totem** | — |
| Ver marcações da escola | sim | sim | docentes | lotação | **não** | as próprias |
| Escala e jornada prevista | escrita | escrita | docentes | lotação | — | leitura própria |
| Tratamento da jornada | escrita | escrita | leitura | lotação | — | leitura própria |
| Solicitar ajuste ou abono | — | — | — | — | — | sim |
| Aprovar ajuste | sim | sim | docentes | lotação | — | — |
| Banco de horas | escrita | escrita | leitura | lotação | — | extrato próprio |
| Espelho de ponto | todos | todos | docentes | lotação | — | o próprio |
| Fechar o mês | **aprova** | monta | — | confere | — | — |
| Importar arquivo de relógio | sim | sim | — | — | — | — |
| Arquivos de fiscalização | sim | sim | — | — | — | o próprio comprovante |
| Configuração do módulo | sim | leitura | — | — | — | — |

### 2.2 O que nenhum papel pode

| Proibição | Regra |
| --- | --- |
| Alterar ou apagar uma marcação | `RNT-03` |
| Fechar o mês com ajuste sem aprovação | `RNT-16` |
| Alterar mês fechado | `RNT-17` |
| Registrar marcação por outra pessoa fora do totem | `RNT-02` |
| Ver a localização de um funcionário fora do instante da marcação | `RNT-10` |
| Obrigar biometria sem alternativa | `RNT-12` |
| Usar dado de ponto em tela pedagógica ou na área da família | `RNT-18` |
| Chamar de AFD, AEJ ou comprovante legal o que o nível 1 produz | `RNT-19` |

## 3. Requisitos funcionais

Prioridade: **1** = primeira entrega (`MT0` a `MT3`), **2** = segunda, **3** = depois.

### 3.1 Coletores e marcação — `COL`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-COL-01` | Registrar marcação com tipo (entrada, saída, início e fim de intervalo), hora, origem, aparelho e, quando houver, localização | 1 |
| `RFT-COL-02` | Atribuir a toda marcação um **NSR sequencial por escola**, sem lacuna, e um **hash SHA-256** encadeado ao registro anterior | 1 |
| `RFT-COL-03` | Registrar pelo **coletor web** (navegador, dentro do Alcance), para quem já usa o sistema | 1 |
| `RFT-COL-04` | Registrar pelo **modo totem**: aparelho compartilhado, identificação por código ou QR do funcionário, sem expor nome de outras pessoas na tela | 1 |
| `RFT-COL-05` | Registrar pelo **aplicativo no celular** do funcionário ([especificação do APK](especificacao-apk-coletor.md)) | 1 |
| `RFT-COL-06` | Usar sempre a **hora do servidor**; marcação enviada da fila offline guarda a hora do aparelho **e** a de recebimento, marcada como offline | 1 |
| `RFT-COL-07` | Aceitar a marcação mesmo fora da cerca virtual, registrando a distância e sinalizando (`RNT-09`) | 1 |
| `RFT-COL-08` | Recusar marcação duplicada dentro do intervalo mínimo configurado, informando qual já existe | 1 |
| `RFT-COL-09` | Devolver ao funcionário o **recibo da marcação**: hora, tipo, NSR e código de verificação | 1 |
| `RFT-COL-10` | Vincular a marcação ao funcionário do RH, nunca a um nome digitado | 1 |
| `RFT-COL-11` | Reconhecimento facial no totem, **opcional**, desligado por padrão, com consentimento e alternativa (`RNT-12`) | 2 |
| `RFT-COL-12` | Registrar marcação de prestador terceirizado apenas para controle de presença, sem tratamento de jornada | 3 |

### 3.2 Escala e jornada prevista — `ESC`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-ESC-01` | Manter escala semanal por funcionário: dias, entrada, saída, intervalo, com vigência | 1 |
| `RFT-ESC-02` | Manter **turnos múltiplos no mesmo dia**, com intervalo entre turnos que não é intervalo intrajornada | 1 |
| `RFT-ESC-03` | Gerar a **jornada prevista do docente a partir da grade de aulas** e da hora-atividade, sem digitação (`RFT-DOC-01`) | 1 |
| `RFT-ESC-04` | Aplicar o calendário escolar: dia não letivo, recesso, feriado, evento, semana pedagógica | 1 |
| `RFT-ESC-05` | Registrar escala de revezamento e folga, para serviços gerais e portaria | 2 |
| `RFT-ESC-06` | Mostrar a agenda prevista do mês por funcionário e por lotação | 1 |
| `RFT-ESC-07` | Registrar evento escolar que gera jornada fora do previsto (reunião de pais no sábado, conselho, formação), com os funcionários convocados | 2 |

### 3.3 Tratamento da jornada — `TRA`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-TRA-01` | Emparelhar marcações do dia em turnos, identificando par incompleto como **pendência** | 1 |
| `RFT-TRA-02` | Apurar, por dia: horas trabalhadas, atraso, saída antecipada, intervalo cumprido, horas a mais, falta | 1 |
| `RFT-TRA-03` | Aplicar **tolerância** por marcação e por dia, vinda do perfil (`RNT-06`) | 1 |
| `RFT-TRA-04` | Apurar **adicional noturno** e hora noturna reduzida, quando o perfil indicar | 2 |
| `RFT-TRA-05` | Tratar intervalo intrajornada: duração mínima, não concedido, concedido parcialmente | 1 |
| `RFT-TRA-06` | Classificar a hora a mais em: compensável (banco), paga, ou descartada por tolerância | 2 |
| `RFT-TRA-07` | Consumir as **ausências do RH**: afastamento, licença, férias e abono não geram falta nem pendência (`RNT-14`) | 1 |
| `RFT-TRA-08` | Consumir a **substituição do RH** como jornada esperada do substituto (`RFT-DOC-04`) | 2 |
| `RFT-TRA-09` | Reprocessar o tratamento de um período aberto quando a escala, o perfil ou uma ausência mudar, mantendo as marcações intactas | 1 |
| `RFT-TRA-10` | Fechar o mês de ponto, com pendências listadas e bloqueio do fechamento enquanto houver ajuste sem aprovação | 1 |
| `RFT-TRA-11` | Entregar as variáveis tratadas ao módulo de RH, para a apuração (`Ponto → RH`, [fronteira](../03-arquitetura/sincronismo-com-o-rh.md)) | 2 |
| `RFT-TRA-12` | Tratar o funcionário sem obrigação de marcação (cargo de confiança, se a escola indicar), sem gerar falta | 2 |

### 3.4 Ajustes, abonos e aprovação — `AJU`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-AJU-01` | Solicitar ajuste de marcação faltante ou errada, com hora pretendida, motivo e anexo opcional | 1 |
| `RFT-AJU-02` | Registrar o ajuste como **registro novo**, apontando para a marcação original, sem alterá-la (`RNT-03`) | 1 |
| `RFT-AJU-03` | Aprovar ou recusar ajuste, com justificativa na recusa, por quem tem papel e alcance | 1 |
| `RFT-AJU-04` | Abonar dia ou período com um motivo do catálogo de abonos, configurável | 1 |
| `RFT-AJU-05` | Registrar ajuste de ofício pelo RH, com motivo, visível ao funcionário no espelho | 1 |
| `RFT-AJU-06` | Definir alçada: ajuste acima de um limite de minutos ou de dias exige `pessoal_gestor` | 2 |
| `RFT-AJU-07` | Mostrar, em qualquer dia tratado, a linha do tempo completa: marcações, ajustes, aprovações e autores | 1 |
| `RFT-AJU-08` | Permitir **contestação do espelho** pelo funcionário, registrada e respondida (`RFT-ESP-04`) | 2 |

### 3.5 Banco de horas — `BAN`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-BAN-01` | Manter saldo por funcionário, com crédito, débito, prazo de compensação e extrato | 2 |
| `RFT-BAN-02` | Compensar saldo com folga programada, registrada como previsto | 2 |
| `RFT-BAN-03` | Alertar saldo a vencer no prazo de compensação | 2 |
| `RFT-BAN-04` | Entregar ao RH, no fechamento, o saldo não compensado **em horas**, nunca em dinheiro (`RNT-13`) | 2 |
| `RFT-BAN-05` | Exigir, na configuração, o registro de qual acordo autoriza o banco de horas, com o documento anexo | 2 |

### 3.6 Espelho e autoatendimento — `ESP`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-ESP-01` | Espelho mensal por funcionário: previsto, realizado, tratamentos, totais e saldo | 1 |
| `RFT-ESP-02` | Espelho em PDF, com identificação da escola e do funcionário, para impressão e guarda | 1 |
| `RFT-ESP-03` | Registrar que o funcionário **visualizou** o espelho, com data | 1 |
| `RFT-ESP-04` | Permitir concordar ou contestar o espelho, com registro da resposta da escola | 2 |
| `RFT-ESP-05` | Mostrar ao funcionário, no aplicativo, o dia de hoje: previsto, marcações feitas, pendências | 1 |
| `RFT-ESP-06` | Mostrar o histórico das próprias marcações, com NSR e código de verificação | 1 |
| `RFT-ESP-07` | Notificar o funcionário quando o espelho do mês estiver disponível e quando um ajuste for decidido | 2 |

### 3.7 Jornada docente — `DOC`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-DOC-01` | Derivar o previsto do docente da grade: turnos, primeira e última aula, intervalo entre turnos | 1 |
| `RFT-DOC-02` | Tratar **hora-atividade** conforme a decisão da escola: na escola com marcação, na escola sem marcação, ou fora da escola sem marcação ([T-07](../04-projeto/decisoes-pendentes.md#t-07--hora-atividade-fora-da-escola)) | 1 |
| `RFT-DOC-03` | Usar a **aula dada** (chamada registrada) como evidência de jornada cumprida, exibida ao lado da marcação (`RNT-08`) | 2 |
| `RFT-DOC-04` | Criar jornada esperada para o **substituto**, a partir da substituição registrada no RH, com o motivo visível no tratamento | 2 |
| `RFT-DOC-05` | Registrar **atividade externa autorizada** (passeio, formação, visita), com os funcionários envolvidos, suspendendo a cerca virtual naquele dia (`RNT-09`) | 1 |
| `RFT-DOC-06` | Tratar o professor horista e o mensalista com a mesma marcação e tratamentos diferentes, conforme o vínculo do RH | 2 |
| `RFT-DOC-07` | Tratar o encontro de contraturno do instrutor como jornada prevista, a partir da atividade do contraturno | 3 |
| `RFT-DOC-08` | Mostrar, no painel do dia, as aulas da primeira hora cujo professor ainda não registrou entrada | 1 |

### 3.8 Importação — `IMP`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-IMP-01` | Importar arquivo de marcações de relógio de ponto ou catraca, com leiaute configurável, inclusive o leiaute de AFD | 2 |
| `RFT-IMP-02` | Conciliar o importado com o cadastro do RH por um identificador configurável, e listar o que não casou **antes** de gravar | 2 |
| `RFT-IMP-03` | Recusar importação que duplique marcação já existente, e relatar | 2 |
| `RFT-IMP-04` | Guardar o arquivo original importado, com data, autor e código de verificação | 2 |
| `RFT-IMP-05` | Marcar toda marcação importada com a origem e o equipamento, e preservar o NSR do equipamento ao lado do NSR interno | 2 |
| `RFT-IMP-06` | Importar marcações de planilha, para a carga inicial de um mês em andamento | 3 |

### 3.9 Fiscalização e conformidade — `FIS`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-FIS-01` | **Nível 1:** exportar as marcações brutas do período, em arquivo que declara no cabeçalho que **não é AFD** (`RNT-19`) | 1 |
| `RFT-FIS-02` | **Nível 1:** exportar a jornada tratada e o histórico de ajustes, para apresentação em auditoria ou processo | 2 |
| `RFT-FIS-03` | Verificar a cadeia de integridade de um período e apontar qualquer quebra | 1 |
| `RFT-FIS-04` | **Nível 2:** gerar **AFD** no leiaute oficial, assinado digitalmente, sob demanda | 3 |
| `RFT-FIS-05` | **Nível 2:** gerar **AEJ** no leiaute oficial, assinado, com os tratamentos do período | 3 |
| `RFT-FIS-06` | **Nível 2:** emitir **comprovante de registro de ponto** por marcação, em PDF assinado, com os dados exigidos, inclusive o hash | 3 |
| `RFT-FIS-07` | **Nível 2:** disponibilizar o espelho mensal ao trabalhador no formato exigido | 3 |
| `RFT-FIS-08` | **Nível 2:** guardar e exibir o registro do programa e os documentos do fornecedor exigidos | 3 |

### 3.10 Indicadores — `IND`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-IND-01` | **Quem está na escola agora**, por lotação e turno | 1 |
| `RFT-IND-02` | Ausências e atrasos do dia, com as aulas afetadas | 1 |
| `RFT-IND-03` | Aderência à escala no período, por funcionário, cargo e lotação | 2 |
| `RFT-IND-04` | Horas a mais acumuladas e saldo de banco de horas | 2 |
| `RFT-IND-05` | Marcações pendentes de tratamento e ajustes pendentes de aprovação | 1 |
| `RFT-IND-06` | Marcações fora da cerca virtual, por funcionário e motivo | 2 |
| `RFT-IND-07` | Exportar qualquer indicador em CSV, com registro em auditoria | 2 |

### 3.11 Administração — `ADM`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-ADM-01` | Ligar e desligar o módulo por escola; desligado, as rotas respondem **404** | 1 |
| `RFT-ADM-02` | Definir o **nível de conformidade** (1 ou 2), com o nível visível nas telas e nos relatórios | 1 |
| `RFT-ADM-03` | Configurar o **perfil de jornada**: tolerâncias, intervalo mínimo, arredondamento, adicional noturno, regras de banco de horas, cerca virtual, intervalo mínimo entre marcações | 1 |
| `RFT-ADM-04` | Cadastrar e revogar **aparelhos** autorizados a registrar, com nome, lotação e modo (pessoal ou totem) | 1 |
| `RFT-ADM-05` | Configurar catálogos de motivo de ajuste e de abono | 1 |
| `RFT-ADM-06` | Configurar a cerca virtual: ponto, raio e o que fazer fora dela (sinalizar, sempre; nunca bloquear) | 1 |
| `RFT-ADM-07` | Ligar e desligar a biometria facial, com o texto de consentimento e o método alternativo | 2 |
| `RFT-ADM-08` | Configurar a auditoria do módulo por tela e ação, respeitando o mínimo obrigatório | 1 |
| `RFT-ADM-09` | Configurar leiautes de importação | 2 |

## 4. Regras de negócio

### RNT-01 · O funcionário é do RH
Toda marcação se liga a um `funcionario` do módulo de RH. O ponto **não cadastra pessoa**, não cria vínculo e não altera jornada contratada. Sem o RH ligado, o módulo de ponto não liga ([fronteira](../03-arquitetura/sincronismo-com-o-rh.md)).

### RNT-02 · Ninguém marca por ninguém
Uma marcação só é criada pelo próprio funcionário, pelo coletor, ou pelo **aparelho em modo totem** com identificação do funcionário no ato. Não existe tela em que uma pessoa registre a marcação de outra. Acerto posterior é **ajuste**, com rastro, nunca marcação.

### RNT-03 · A marcação é imutável
Marcação gravada nunca é alterada nem excluída, em nenhum nível de conformidade, por nenhum papel. A tabela aceita apenas inserção, garantida por gatilho. Correção existe como **ajuste**: registro novo que aponta para o original. O espelho mostra os dois.

### RNT-04 · NSR e cadeia de integridade desde o início
Cada marcação recebe um número sequencial por escola, sem lacuna, e um hash SHA-256 que inclui o conteúdo da marcação e o hash da anterior. Lacuna ou quebra de cadeia é detectável e aparece na verificação (`RFT-FIS-03`). Isso vale no nível 1, mesmo sem valor legal, para que subir ao nível 2 não exija recriar o passado.

### RNT-05 · A hora é do servidor
A hora oficial da marcação é a do servidor. Marcação vinda da fila offline guarda as duas horas — a do aparelho e a do recebimento — é marcada como **offline** e aparece assim no espelho e no tratamento. A diferença entre as duas horas é registrada; acima do limite configurado, gera pendência de aprovação.

### RNT-06 · Tolerância vem do perfil
Tolerância por marcação e total diária vêm do perfil de jornada. Os valores do modelo Brasil são **5 minutos por marcação e 10 minutos por dia** (CLT art. 58, § 1º, **confirmar**). Nunca fixos no código. Dentro da tolerância, não há atraso nem hora a mais.

### RNT-07 · Turno não é dia
O tratamento emparelha marcações em **turnos**, não em "primeira entrada até última saída". Dois turnos separados por intervalo maior que o configurado são dois turnos, e o tempo entre eles não é jornada nem intervalo intrajornada. É a regra que faz o módulo funcionar numa escola.

### RNT-08 · A aula dada é evidência, não marcação
A chamada registrada prova que a aula aconteceu e aparece ao lado da jornada do docente. Ela **não cria** marcação nem substitui o registro de ponto, e o módulo nunca a altera. Quando a escola dispensa o docente de marcar (decisão `T-07`), a aula dada passa a ser o registro de cumprimento, e isso fica explícito no espelho.

### RNT-09 · Fora da cerca virtual se registra, nunca se bloqueia
A marcação fora da área configurada é **aceita**, com a distância registrada e um sinal no tratamento. Em dia de atividade externa autorizada (`RFT-DOC-05`), nem o sinal aparece. Bloquear a marcação puniria quem foi ao passeio, à formação ou à visita — trabalho legítimo fora da escola.

### RNT-10 · Localização só no instante da marcação
O módulo lê a localização no momento do registro e apenas nele. Não existe rastreamento, histórico de deslocamento nem consulta de "onde está o funcionário". O aplicativo não pede localização em segundo plano. A escola pode desligar a localização por completo, e o módulo continua funcionando.

### RNT-11 · Aparelho autorizado e identificado
Toda marcação leva o identificador do aparelho. Em modo totem, o aparelho é cadastrado, tem credencial própria (papel `ponto_totem`), e a credencial é revogável. O totem não lê espelho, não lista funcionário e não vê cadastro: se o tablet for levado, nada vaza.

### RNT-12 · Biometria é opcional, com alternativa e consentimento
O reconhecimento facial é desligado por padrão. Ligado, exige consentimento registrado por funcionário e um **método alternativo sempre disponível** (código ou QR), porque consentimento na relação de emprego é frágil e ninguém pode ficar sem registrar por recusar biometria. O que se guarda é o **modelo matemático** (vetor) necessário à comparação, nunca a fotografia; a imagem capturada no registro é descartada após a comparação, salvo configuração explícita em contrário ([segurança e LGPD](../03-arquitetura/seguranca-e-lgpd.md)).

### RNT-13 · Nada em dinheiro
O módulo apura **tempo**: horas, minutos, dias. Nunca valor. Hora extra, adicional e saldo de banco de horas saem em horas para o RH, que leva à apuração, que exporta à folha, que calcula o valor. Três fronteiras, nenhuma delas furada.

### RNT-14 · Ausência do RH manda no previsto
Afastamento, licença, férias e abono registrados no RH removem a expectativa de marcação daquele dia: não geram falta, não geram pendência, e aparecem no espelho com o motivo. Se a ausência for registrada depois do tratamento, o período aberto é reprocessado (`RFT-TRA-09`).

### RNT-15 · Reprocessar nunca toca a marcação
Mudança de escala, de perfil ou de ausência reprocessa o **tratamento** de período aberto. A marcação permanece intacta, e o histórico de tratamentos anteriores fica registrado. Período fechado não é reprocessado.

### RNT-16 · Ajuste sem aprovação impede o fechamento
O mês não fecha com ajuste pendente, com dia sem par de marcações não tratado, nem com espelho não disponibilizado. A lista de pendências é a tela de fechamento.

### RNT-17 · Mês fechado é imutável
Igual ao fechamento do período pedagógico (RN-05 do Alcance) e à apuração do RH (`RH:RNP-16`): nada muda. Diferença encontrada depois entra no mês aberto, com referência ao mês de origem.

### RNT-18 · Nenhum dado de ponto em tela pedagógica
Chamada, avaliação, boletim, quadro e análise não mostram marcação, atraso, falta de funcionário nem jornada. O que pode aparecer no registro da aula, porque é informação da aula, é **quem a deu** e se houve substituição — como já previsto no RH. Nenhum pacote pedagógico importa o pacote `ponto`, e a família nunca vê nada do módulo.

### RNT-19 · Honestidade de conformidade
No nível 1, nenhuma tela, arquivo, relatório, material comercial ou landing page usa os termos AFD, AEJ ou comprovante de registro de ponto, e toda exportação de marcações declara, no próprio arquivo e no rodapé da tela, que é controle interno de jornada e não substitui registrador eletrônico de ponto onde ele for exigido. Subir para o nível 2 é uma decisão registrada, com os documentos do fornecedor guardados no sistema.

### RNT-20 · Jornada não é ranking
O módulo não produz nota, pontuação, classificação nem comparação pública de funcionários por pontualidade. Indicadores existem por lotação e por período, para gestão; a conversa individual é da chefia, com o espelho na mão. Vale o mesmo espírito da `RH:RNP-14`.

### RNT-21 · Tudo configurável, nada no código
Tolerância, arredondamento, intervalo, limites, turnos, cerca, prazos, catálogos de motivo e as regras de cada país vêm do **perfil de jornada**, versionado, com instantâneo guardado no fechamento. Nenhum número de regra trabalhista no código.

## 5. Requisitos não funcionais

| ID | Requisito |
| --- | --- |
| `RNFT-01` | Registrar uma marcação, do toque ao recibo, em menos de 2 s em rede 4G; em modo totem, menos de 1 s depois da identificação |
| `RNFT-02` | O coletor funciona **sem rede**, com fila local, e sincroniza sozinho quando a rede volta |
| `RNFT-03` | O tratamento de um mês com 60 funcionários roda em menos de 30 s |
| `RNFT-04` | Marcação nunca é perdida: a fila do aparelho só descarta o item depois da confirmação do servidor, e o envio é **idempotente** por identificador gerado no aparelho |
| `RNFT-05` | A tabela de marcações aceita apenas inserção, garantida por gatilho no banco |
| `RNFT-06` | A verificação de integridade de 12 meses roda em menos de 1 min |
| `RNFT-07` | Acessibilidade WCAG 2.1 AA; o totem tem alvo de toque grande e funciona para quem tem baixa visão |
| `RNFT-08` | O coletor é usável com uma mão, em pé, no portão, com luz do sol |
| `RNFT-09` | 100% de cobertura de teste no emparelhamento de turnos, na tolerância, no cálculo de horas, no intervalo e na cadeia de integridade; 80% na camada de serviço do módulo |
| `RNFT-10` | Migrações aditivas; nenhuma tabela pedagógica muda de significado |
| `RNFT-11` | O módulo não aumenta o tempo de resposta de nenhuma rota pedagógica, medido antes e depois |
| `RNFT-12` | Nenhum anexo (atestado de ajuste, foto) servido por caminho direto |
| `RNFT-13` | Log sem nome de funcionário, sem localização e sem biometria |
| `RNFT-14` | Toda tela nova gera captura em `docs/telas/<marco>/` |

## 6. Telas

| Tela | Quem usa | Conteúdo |
| --- | --- | --- |
| **Registrar ponto (coletor web)** | Funcionário | Previsto de hoje, botão grande, recibo com NSR |
| **Totem** | Aparelho compartilhado | Tela neutra, identificação, confirmação por segundos, sem nome persistente |
| **Painel do dia** | Coordenação, operador, gestor | Quem está na escola, quem falta, aulas da primeira hora sem professor, pendências |
| **Escala e previsto** | Operador, chefia | Agenda por funcionário e por lotação, com o previsto docente vindo da grade |
| **Tratamento do mês** | Operador | Grade funcionário × dia, com pendências em destaque e o detalhe do dia |
| **Detalhe do dia** | Operador, chefia | Linha do tempo: marcações, ajustes, aprovações, autores, origem e sinais |
| **Ajustes e abonos** | Operador, chefia, gestor | Fila de solicitações, aprovação em lote, alçada |
| **Espelho de ponto** | Todos | Previsto, realizado, tratamentos, totais, saldo, visualização e contestação |
| **Banco de horas** | Operador, gestor | Saldo, extrato, prazos, folgas programadas |
| **Importação** | Operador, gestor | Envio do arquivo, conciliação antes de gravar, relatório do que não casou |
| **Fechamento do mês** | Operador, gestor | Pendências, aprovação, fechamento, entrega ao RH |
| **Fiscalização** | Gestor, operador | Exportações, verificação de integridade e, no nível 2, AFD, AEJ e comprovantes |
| **Aparelhos** | Gestor | Cadastro, modo, lotação, última marcação, revogação |
| **Configuração** | Gestor | Nível de conformidade, perfil de jornada, cerca, catálogos, biometria, auditoria |
| **Meu ponto** (aplicativo e web) | Funcionário | Hoje, histórico, espelho, pedidos, extrato |

## 7. Casos de teste obrigatórios

| ID | Caso | Resultado esperado |
| --- | --- | --- |
| `CTT-01` | Tentar alterar ou excluir uma marcação por qualquer papel ou rota | Recusado; o gatilho do banco recusa `UPDATE` e `DELETE` |
| `CTT-02` | Registrar 500 marcações e conferir a cadeia | NSR sem lacuna; hash encadeado; verificação sem apontamento |
| `CTT-03` | Apagar uma marcação direto no banco e verificar a integridade | A verificação aponta a quebra e o ponto exato |
| `CTT-04` | Marcação enviada da fila offline, 3 h depois | Guarda as duas horas, fica marcada como offline e gera pendência se exceder o limite |
| `CTT-05` | Enviar a mesma marcação duas vezes da fila | Uma só é gravada, pelo identificador do aparelho (idempotência) |
| `CTT-06` | Entrada 7h03 com tolerância de 5 min | Sem atraso; com 7h09, atraso de 9 min menos a tolerância, conforme o perfil |
| `CTT-07` | Professor com turnos 7h–11h30 e 13h–17h | Dois turnos; o intervalo entre eles não é jornada nem intervalo intrajornada |
| `CTT-08` | Dia com entrada e sem saída | Pendência; o mês não fecha enquanto não for tratada |
| `CTT-09` | Ajuste aprovado de marcação faltante | Marcação original intacta; ajuste aponta para ela; espelho mostra os dois, com autor e hora |
| `CTT-10` | Fechar o mês com ajuste pendente | Recusado, com a lista de pendências |
| `CTT-11` | Alterar o mês fechado | Recusado; só lançamento no mês aberto com referência |
| `CTT-12` | Ausência registrada no RH depois do tratamento | Período aberto reprocessado; nenhuma falta; marcações intactas |
| `CTT-13` | Marcação a 3 km da escola, sem atividade externa | Aceita, com distância registrada e sinal no tratamento |
| `CTT-14` | A mesma marcação em dia de atividade externa autorizada | Aceita, sem sinal |
| `CTT-15` | Totem tenta ler o espelho de um funcionário | **404**; o papel `ponto_totem` só cria marcação |
| `CTT-16` | Funcionário tenta ver a marcação de um colega | **404** |
| `CTT-17` | Chefia da lotação A consulta funcionário da lotação B | **404** |
| `CTT-18` | Biometria ligada e funcionário que não consentiu | Registra pelo método alternativo, sem bloqueio e sem aviso constrangedor na tela |
| `CTT-19` | Jornada prevista de docente sem escala digitada | Vem da grade; mudar a grade muda o previsto do período aberto |
| `CTT-20` | Substituição registrada no RH | Jornada esperada criada para o substituto, com o motivo visível |
| `CTT-21` | Importar AFD com 2 funcionários não identificados | Nada é gravado antes da conciliação; os 2 aparecem no relatório |
| `CTT-22` | Importar o mesmo arquivo duas vezes | Nenhuma duplicata; relatório informa |
| `CTT-23` | Exportação de marcações no nível 1 | O arquivo declara no cabeçalho que não é AFD |
| `CTT-24` | Procurar os termos AFD, AEJ ou "comprovante de registro de ponto" nas telas do nível 1 | Nenhuma ocorrência |
| `CTT-25` | Módulo de ponto ligado com o RH desligado | Recusado, com mensagem clara |
| `CTT-26` | Módulo desligado e qualquer rota `/api/v1/ponto/…` | **404** |
| `CTT-27` | `grep` por importação do pacote `ponto` em pacote pedagógico | Nenhum resultado; o teste de arquitetura falha se houver |
| `CTT-28` | Rota pedagógica com o módulo ligado e desligado | Mesmo tempo de resposta, dentro da margem (`RNFT-11`) |
| `CTT-29` | Desligar a localização na configuração | O módulo funciona; nenhuma marcação nova guarda coordenada |
| `CTT-30` | Interface em `es` com chave faltando | A compilação falha |

## 8. Rastreabilidade

Cada requisito entra em `docs/rastreabilidade.md` com tela, endpoint, teste e situação, no formato do Alcance.

## 9. O que esta especificação não decide

Em [decisoes-pendentes.md](../04-projeto/decisoes-pendentes.md), e **não devem ser implementados por suposição**: nível de conformidade (`T-01`), ordem no portfólio (`T-02`), obrigatoriedade na escola-piloto (`T-03`), certificado digital (`T-04`), tecnologia do APK (`T-05`), canais de registro (`T-06`), hora-atividade fora da escola (`T-07`), biometria (`T-08`), banco de horas (`T-09`), uso de celular pessoal (`T-10`), importação do equipamento atual (`T-11`), países (`T-12`), e os valores padrão do perfil de jornada (`T-13`).
