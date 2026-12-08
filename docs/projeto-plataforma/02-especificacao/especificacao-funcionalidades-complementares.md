# Especificação — funcionalidades complementares da plataforma

> Derivado de: [benchmark](../../produto/benchmark-clipescola.md) (lacunas BC-01 a BC-20), [visão e escopo](../01-visao/visao-e-escopo.md), especificação do Alcance, especificação do Comunica, estado do `main` no commit `10a4dfc`.
> Prioridade: **M** obrigatório no marco · **I** importante · **D** desejável. Valores **(provisório)** dependem de uma pergunta `PU-`.

## 1. Visão geral

A versão 1.0 do Alcance cobre o diário de classe. O Comunica cobre o canal com as famílias. Esta especificação acrescenta o que a escola ainda faz fora do sistema: **secretaria** (quem é o aluno, de onde veio, que documentos tem), **matrícula**, **ocorrências**, **saúde**, **educação infantil**, **rotina com a família** e **comunicação da equipe**.

## 2. Atores e permissões

### 2.1 Perfis

| Perfil | Existe hoje? | Alcance nesta especificação |
| --- | --- | --- |
| Administração | ✅ | Configuração de tudo; não lê ficha de saúde nem ocorrências por padrão (só a configuração) |
| Coordenação | ✅ | Ocorrências, saúde (conforme configuração), atendimento, aprovação de rotina e de comunicados, painéis |
| **Secretaria** | ❌ **novo** (provisório, PU-19) | Estudante, ficha cadastral, documentos, aprovação de atualização cadastral, captação, pré-matrícula, efetivação da matrícula, documentos oficiais, importação. **Não** lança chamada nem avaliação |
| Professor / regente | ✅ | Registra ocorrência dos seus alunos; vê alergias e restrições ativas dos seus alunos; rotina infantil da sua turma; agenda de atendimento própria |
| Instrutor (contraturno) | ✅ | Ocorrência e restrições de saúde dos inscritos nas suas atividades |
| **Portaria** | ❌ **novo** (provisório, PU-16) | Só a fila de chegada e a entrega do aluno (`CHG`) |
| Responsável (família) | 📄 Comunica | Propõe atualização cadastral, informa saúde, vê rotina, agenda atendimento, avisa chegada, marca lista de materiais |
| Interessado (sem conta) | ❌ novo | Preenche o formulário público de interesse (`CAP`) |

### 2.2 Matriz (resumo)

| Bloco | Adm | Coord | Secr | Prof | Instr | Port | Família |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `OCO` ocorrências | config | lê e registra todas | — | registra e lê as próprias e as do aluno com vínculo (PU-02) | idem no contraturno | — | só o que for comunicado |
| `EST` estudante e ficha | config | lê | **mantém** | lê nome, foto e número | lê nome | lê nome e foto | vê os próprios dados |
| `CAD` atualização cadastral | config | — | **aprova** | — | — | — | **propõe** |
| `CAP` captação | config | lê | **mantém** | — | — | — | — (interessado preenche formulário) |
| `MAT` matrícula (pedagógica) | config | lê | **efetiva** | — | — | — | confirma intenção de rematrícula |
| `SAU` saúde | config | conforme PU-11 | mantém | restrições ativas dos seus alunos | idem | — | **informa** |
| `INF` rotina infantil | config | lê e libera | — | **registra** (turma infantil) | — | — | lê |
| `ATD` atendimento | config | agenda própria | agenda própria | agenda própria | — | — | **agenda** |
| `CHG` chegada | config | lê | lê | — | — | **entrega** | **avisa** |
| `INT` comunicação interna | config | publica | publica | lê e conversa | lê e conversa | lê | — (nunca) |
| `HIS` documentos oficiais | config | lê | **emite** | — | — | — | recebe o que for enviado |
| `IMP` importação e API | **opera** | — | importa alunos e responsáveis | — | — | — | — |

Regras de acesso:

- Fora do alcance: **404**; dentro do alcance sem permissão para a ação: **403** (ADR-0004).
- O perfil vem da sessão; o vínculo, do banco. A família continua isolada nas rotas `/api/v1/familia` (ADR-0026).
- Ler ficha de saúde ou ocorrência é **ação auditada** (acesso), não só a alteração.

## 3. Requisitos funcionais

### 3.1 Ocorrências — `OCO` (BC-01, M14)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-OCO-01 | Registrar ocorrência de um ou mais alunos: data e hora, categoria, gravidade, descrição, providência, quem registrou, aula ou atividade de origem (opcional) | M |
| RFP-OCO-02 | Categorias e gravidades **configuráveis** pela escola, com letra e ícone, nunca só cor; padrão (provisório, PU-01): Comportamento, Pedagógica, Saúde e bem-estar, Elogio; gravidade Leve, Média, Grave | M |
| RFP-OCO-03 | Ficha do aluno com todas as ocorrências em ordem cronológica, filtro por período, categoria e gravidade | M |
| RFP-OCO-04 | Ocorrência registrada não é editada: é **complementada** (acréscimo datado) ou **anulada** com motivo, que continua visível como anulada (`RNP-03`) | M |
| RFP-OCO-05 | Encaminhar à coordenação: a ocorrência grave gera pendência no painel da coordenação até ser tratada | M |
| RFP-OCO-06 | **Comunicar à família**: gera um comunicado ou uma conversa no Comunica, citando a ocorrência, que passa pela liberação da coordenação (`RNC-16`). A família nunca lê a ficha diretamente (`RNP-04`) | I |
| RFP-OCO-07 | Painel da coordenação: ocorrências por turma, por categoria e por semana; alunos com mais ocorrências no período | I |
| RFP-OCO-08 | Exportar a ficha do aluno em PDF, com marca de confidencialidade e registro de exportação na auditoria | I |
| RFP-OCO-09 | Ocorrência nunca entra em nota, média, frequência nem resultado | M |

### 3.2 Estudante e ficha cadastral — `EST` (BC-02 base, M15)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-EST-01 | **Estudante** como pessoa, ligado aos registros de `aluno` de cada ano e turma: o mesmo menino em 2026 (4ºB) e 2027 (5ºA) é um só estudante (`RNP-02`) | M |
| RFP-EST-02 | Ligação dos alunos já existentes: a virada de ano e a cópia de turma ligam automaticamente; casos ambíguos (mesmo nome e nascimento em turmas diferentes) vão para uma lista de conferência, **nunca** fundidos sem a secretaria confirmar | M |
| RFP-EST-03 | Ficha cadastral: nome civil, nome social (opcional), nascimento, naturalidade, nacionalidade, endereço, documento de identificação, foto, necessidades educacionais específicas (texto curto, sem diagnóstico) | M |
| RFP-EST-04 | **Documentos de identificação por país**, vindos de configuração (provisório, PU-03): Brasil, CPF e RG (ou certidão de nascimento); Paraguai, cédula de identidad; Argentina, DNI. Validação do dígito quando houver | M |
| RFP-EST-05 | Documentos anexados ao estudante (certidão, comprovante de residência, declaração de transferência), pelo armazenamento do M4, servidos só por rota autenticada | M |
| RFP-EST-06 | Responsáveis com papéis: **legal**, **financeiro** (lido pelo Lastro), **pedagógico** (recebe comunicados), **autorizado a buscar**. Um responsável pode ter vários papéis | M |
| RFP-EST-07 | Histórico de alteração da ficha visível à secretaria (quem, quando, valor anterior) | I |
| RFP-EST-08 | Pendências de cadastro por turma: alunos sem documento, sem endereço, sem responsável legal | I |

### 3.3 Atualização cadastral pela família — `CAD` (BC-09, MC10)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-CAD-01 | No aplicativo, o responsável vê os dados do aluno e os próprios, e **propõe** mudanças nos campos liberados (provisório, PU-06: endereço, telefones, e-mail, autorizados a buscar, contatos de emergência) | M |
| RFP-CAD-02 | A proposta vai para a fila da secretaria, que **aprova** ou **recusa** com motivo; só a aprovação muda o cadastro (`RNP-06`) | M |
| RFP-CAD-03 | Campanha de atualização: a secretaria pede a confirmação dos dados a uma turma ou à escola, com prazo; painel de quem confirmou | I |
| RFP-CAD-04 | Mudança de e-mail do próprio responsável segue a `RFC-PES-05` do Comunica (confirmação antes de valer como acesso) | M |
| RFP-CAD-05 | Campos de nome e nascimento do aluno só mudam com documento anexado | M |

### 3.4 Captação e pré-matrícula — `CAP` (BC-15, M16)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-CAP-01 | Formulário público de interesse, por instância: nome do responsável, contato, nome e nascimento da criança, série pretendida, ano letivo, como conheceu a escola; consentimento explícito para contato (LGPD) | M |
| RFP-CAP-02 | Lista de interessados com etapa (novo, em contato, visita marcada, visitou, pré-matrícula, matriculado, desistiu) e motivo de desistência | M |
| RFP-CAP-03 | Agendar visita, com lembrete por e-mail (M13) | I |
| RFP-CAP-04 | Vagas por série e turno (configuração) e **lista de espera** quando acabam | I |
| RFP-CAP-05 | Converter interessado em **pré-matrícula**: abre a ficha do estudante (`EST`) e convida o responsável para o Comunica | M |
| RFP-CAP-06 | Retenção: interessado que não matriculou é eliminado no prazo configurado (padrão provisório: 12 meses) | M |
| RFP-CAP-07 | Painel de funil por etapa e por origem | D |

### 3.5 Matrícula e rematrícula, lado pedagógico — `MAT` (BC-14, M17)

O **contrato, a taxa e o aceite** são do Lastro ([LP-01 a LP-05](../06-fronteira-lastro/requisitos-para-o-lastro.md)). O Alcance cuida da **vaga, da turma e dos documentos**.

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-MAT-01 | Pré-matrícula com checklist de documentos configurável por série e país; a família envia pelo aplicativo | M |
| RFP-MAT-02 | **Campanha de rematrícula**: a secretaria abre a campanha para o ano seguinte; cada família confirma a **intenção** (continua, não continua, em dúvida) pelo aplicativo, com prazo e lembrete aos pendentes | M |
| RFP-MAT-03 | **Efetivação** da matrícula é ato da secretaria: escolhe a turma, gera o registro de `aluno` ligado ao estudante e emite o evento `matricula.efetivada` (ADR-0007) | M |
| RFP-MAT-04 | A efetivação **não consulta** pagamento automaticamente. A secretaria pode ver, numa tela do Lastro, a situação do contrato; a decisão é humana, com motivo (L-04, `RNP-08`) | M |
| RFP-MAT-05 | Painel da campanha: por turma, quantos confirmaram, quantos com documentos completos, quantos efetivados | I |
| RFP-MAT-06 | Recusa de rematrícula exige motivo registrado e decisão da coordenação; nunca motivo pedagógico punitivo nem dívida informada em tela pedagógica | M |

### 3.6 Saúde do aluno — `SAU` (BC-06, M18; depende da D-172)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-SAU-01 | Ficha de saúde: alergias (com gravidade), restrições alimentares, medicamentos de uso na escola (nome, dose e horário informados pela família, com receita anexada), contatos de emergência, plano de saúde (opcional), observações de cuidado | M |
| RFP-SAU-02 | A família informa e atualiza pelo aplicativo; a mudança vale depois da conferência da secretaria ou da coordenação | M |
| RFP-SAU-03 | **Atestados**: a família envia; o atestado pode justificar faltas (gera sugestão de `FJ` ao regente, que confirma: o Alcance não muda chamada sozinho) | I |
| RFP-SAU-04 | Restrições ativas aparecem como **ícone discreto** ao lado do nome do aluno para professor e instrutor com vínculo, com o texto só ao tocar (acesso auditado) | M |
| RFP-SAU-05 | Registro de administração de medicamento na escola (quem, quando, dose) | D |
| RFP-SAU-06 | Quem vê o quê é configuração da escola (provisório, PU-11) | M |
| RFP-SAU-07 | Nenhum dado de saúde em notificação, comunicado de turma, painel, exportação geral ou API (`RNP-05`) | M |

### 3.7 Educação infantil — `INF` (BC-07, M19 e MC11)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-INF-01 | Nível de ensino **infantil** (creche e pré-escola), com séries por idade configuráveis; turma infantil sem nota nem perfil de nota (provisório, PU-10) | M |
| RFP-INF-02 | **Rotina diária** configurável por turma: itens (alimentação, sono, troca, evacuação, humor, atividades), cada um com respostas em escala ou sim/não, todos configuráveis | M |
| RFP-INF-03 | Lançamento da rotina como a chamada: **aplicar a toda a turma** e ajustar só as exceções, com salvamento automático; alvo de toque de 44 × 44 px | M |
| RFP-INF-04 | Observação livre por criança no dia | I |
| RFP-INF-05 | A família vê a rotina do dia no aplicativo, no horário configurado; a observação livre passa pela liberação da coordenação, os itens estruturados não (provisório, PU-09) | M |
| RFP-INF-06 | **Adaptação**: período de adaptação com registro diário próprio e conversa com a família | I |
| RFP-INF-07 | Relatório descritivo por período, reaproveitando o **informe descritivo** do M9c | M |
| RFP-INF-08 | Frequência da educação infantil segue as regras do perfil regional (no Brasil, 60% na pré-escola) | M |

### 3.8 Rotina com a família — `REC`, `MID`, `CAR` (BC-03, 04, 05; MC12)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-REC-01 | Comunicado **recorrente**: a cada semana, a cada 15 dias ou por mês, até uma data; cada repetição é um comunicado próprio, com leitura própria | M |
| RFP-REC-02 | Mudar ou encerrar a recorrência não altera os já publicados (`RNC-02`) | M |
| RFP-MID-01 | **Vídeo** em comunicado, no espaço da turma e na rotina infantil; formatos MP4 (H.264/AAC) e limite configurável (provisório, PU-12: 100 MB) | M |
| RFP-MID-02 | Vídeo servido por rota autenticada com leitura por faixas (`Range`), nunca por endereço público; metadados removidos | M |
| RFP-MID-03 | Confirmação de autorização de uso de imagem antes de publicar vídeo com alunos (C-12) | M |
| RFP-CAR-01 | **Cardápio** semanal por escola e turno (provisório, PU-14), com refeições, itens e aviso de alergênicos em texto | M |
| RFP-CAR-02 | Cardápio publicado aparece num bloco próprio do início da família; muda sem notificação, a não ser que a escola marque "avisar" | I |
| RFP-CAR-03 | Copiar o cardápio de outra semana | I |

### 3.9 Atendimento e chegada — `ATD`, `CHG` (BC-08, 12; MC13)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-ATD-01 | Professor, coordenação e secretaria publicam **horários de atendimento** (dia, hora, duração, presencial ou remoto) | M |
| RFP-ATD-02 | O responsável escolhe um horário livre para um aluno seu e o assunto; o horário fica reservado | M |
| RFP-ATD-03 | Atendimento remoto leva um **link** digitado por quem atende (ferramenta da escola); o sistema não faz videochamada | M |
| RFP-ATD-04 | Cancelar e remarcar, por qualquer lado, com aviso ao outro e prazo mínimo configurável | M |
| RFP-ATD-05 | A escola também convoca: propõe horários a uma família, que escolhe um | I |
| RFP-ATD-06 | Registro do atendimento (resumo e combinados), visível só à equipe; "compartilhar com a família" gera mensagem no Comunica | I |
| RFP-CHG-01 | **"Estou chegando"**: o responsável avisa a chegada para buscar um aluno; o aviso entra na fila da portaria e da sala | M |
| RFP-CHG-02 | Tela da portaria: fila por ordem de chegada, com foto do aluno e de quem busca (cadastrado como autorizado) | M |
| RFP-CHG-03 | **Entrega**: a portaria confere a pessoa contra os autorizados a buscar e a autorização de saída do dia (C-20, C-21) e registra a entrega; o aviso sozinho **nunca** libera a criança (`RNP-12`) | M |
| RFP-CHG-04 | **Saída antecipada** pedida pela família com horário e motivo; **saída sozinho** autorizada pelo responsável legal, por período, se a escola permitir | I |
| RFP-CHG-05 | Histórico de entregas por aluno, visível à coordenação e ao responsável legal | I |

### 3.10 Comunicação interna — `INT` (BC-10, M20)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-INT-01 | **Avisos à equipe** por perfil, turma ou grupo, com ciência opcional e painel de quem leu | M |
| RFP-INT-02 | **Conversas** entre membros da equipe, individuais ou em grupo (provisório, PU-15) | I |
| RFP-INT-03 | A área interna nunca alcança família nem interessado; nenhuma rota da família lê dados dela (`RNP-13`) | M |
| RFP-INT-04 | Citar um aluno numa conversa interna usa a referência do aluno e respeita o vínculo de quem lê (quem não tem vínculo vê "aluno de outra turma") | I |
| RFP-INT-05 | Retenção configurável, com o mesmo motor do Comunica (C-13) | M |

### 3.11 Documentos oficiais e secretaria — `HIS` (BC-02, M21)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-HIS-01 | **Histórico escolar** do estudante: anos cursados na escola (vindos das notas congeladas e do resultado final) e **estudos anteriores** digitados pela secretaria com a fonte (provisório, PU-04) | M |
| RFP-HIS-02 | **Diário de classe oficial** do período e do ano em PDF: chamada, conteúdo e notas, no modelo exigido pelo país e pela rede, vindo de configuração | M |
| RFP-HIS-03 | **Declarações**: matrícula, frequência, conclusão, transferência, com modelo de texto configurável e campos do estudante | M |
| RFP-HIS-04 | Documento emitido é **imutável**: número sequencial por tipo e ano, data, emissor, código de verificação; reemissão cria nova versão e mantém a anterior (`RNP-03`) | M |
| RFP-HIS-05 | Verificação pública por código: mostra só tipo, data de emissão, situação (válido, substituído) e iniciais do estudante (provisório, PU-05) | I |
| RFP-HIS-06 | **Transferência entre turmas** do mesmo ano (RF-TUR-06), mantendo o histórico na turma de origem, e **transferência para outra escola** (data de saída, declaração, histórico parcial) | M |
| RFP-HIS-07 | Enviar documento à família pelo Comunica, com registro de entrega | I |
| RFP-HIS-08 | Modelos do Brasil primeiro; Paraguai e Argentina "a confirmar", como no M11 | M |

### 3.12 Importação, exportação e API — `IMP` (BC-18, M22)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-IMP-01 | Importar estudantes, alunos por turma e responsáveis de **CSV ou planilha** (RF-TUR-07), com modelo para baixar | M |
| RFP-IMP-02 | Toda importação passa por **prévia**: linhas válidas, linhas com erro (motivo por célula), duplicados prováveis; só grava com confirmação, numa transação (`RNP-15`) | M |
| RFP-IMP-03 | Importação idempotente pela chave escolhida (documento ou nome + nascimento) | M |
| RFP-IMP-04 | Exportações por país para sistemas de governo, como **arquivo** (provisório, PU-17) | I |
| RFP-IMP-05 | **API de leitura** com chave por sistema, escopos (estudantes, turmas, frequência, resultado), limite de uso, auditoria; sem dados de saúde, ocorrências ou conversas (`RNP-16`) | I |
| RFP-IMP-06 | Chaves de API criadas e revogadas pela administração, com código do segundo fator | M |

### 3.13 Lista de materiais — `LMT` (BC-17, MC14)

| ID | Requisito | Prio |
| --- | --- | --- |
| RFP-LMT-01 | A secretaria monta a lista por série e ano, com item, quantidade, especificação e "marca equivalente aceita" | M |
| RFP-LMT-02 | Publicada, a família recebe um **checklist** por aluno e marca o que já tem e o que comprou | M |
| RFP-LMT-03 | Copiar a lista do ano anterior | I |
| RFP-LMT-04 | Sem compra nem link de loja no aplicativo (provisório, PU-18); a lista não condiciona matrícula (`RNP-14`) | M |

## 4. Regras de negócio

### RNP-01 · As regras inegociáveis valem para tudo
Autorização por vínculo com 404, auditoria (o mínimo obrigatório ganha: ocorrência, ficha de saúde, documento oficial, efetivação de matrícula, importação, chave de API), desativação lógica, consultas parametrizadas, lote transacional, dicionário pt-BR/es, cor nunca sozinha, LGPD de menores, separação pedagógico × financeiro.

### RNP-02 · Um estudante, vários alunos
O registro `aluno` continua sendo o aluno **na turma do ano** (nada muda no cálculo). O **estudante** é a pessoa e liga os registros de anos diferentes. A ligação é sempre confirmável: o sistema propõe, a secretaria confirma os casos ambíguos. Desfazer uma ligação é auditado e não apaga nada.

### RNP-03 · O que é oficial não se reescreve
Ocorrência, documento emitido e aceite são fatos datados. Correção é acréscimo, anulação com motivo ou nova versão; a versão anterior continua consultável pela equipe autorizada.

### RNP-04 · Ocorrência não é canal com a família
A família não lê a ficha de ocorrências. O que a escola quiser contar vai por comunicado ou conversa, com a liberação da coordenação. Ocorrência nunca muda nota nem frequência.

### RNP-05 · Saúde é dado sensível
Base legal registrada na configuração (proteção da vida e da saúde do aluno; consentimento do responsável legal para o resto); acesso mínimo por papel; **toda leitura auditada**; nunca em notificação, comunicado de turma, painel, exportação geral ou API; retenção configurável, com eliminação ao fim do vínculo mais o prazo.

### RNP-06 · A família propõe, a secretaria decide
Nenhuma mudança vinda da família altera o cadastro antes da aprovação. A proposta e a decisão ficam no histórico.

### RNP-07 · Aceite registrado
Quando o fluxo pede aceite (intenção de rematrícula, ciência de regulamento), o registro guarda: conta autenticada, data e hora, aparelho, versão do texto e resumo criptográfico (hash) do documento. O aceite de **contrato** é do Lastro (LP-03). A validade jurídica depende de parecer (PU-07).

### RNP-08 · Matrícula não é cobrança
A efetivação da matrícula é ato da secretaria. O Alcance não bloqueia efetivação, rematrícula, documento ou acesso por situação financeira, e nenhuma tela pedagógica mostra essa situação. A consulta ao contrato acontece numa tela do Lastro.

### RNP-09 · Rotina infantil sem ruído
Itens estruturados da rotina são publicados à família sem fila de liberação (configurável, PU-09); texto livre segue a liberação da `RNC-16`.

### RNP-10 · Configurável por escola
Categorias de ocorrência, campos de cadastro e de saúde, itens da rotina, modelos de documento, prazos, quem vê o quê: tudo entra no catálogo de configuração, com padrão e "restaurar padrão", como a `RNC-17`.

### RNP-11 · Vídeo com limites
Sem transcodificação no servidor na primeira versão; só formatos tocáveis em qualquer celular; limite por arquivo e cota por escola; leitura por faixas autenticada.

### RNP-12 · Chegada não é entrega
"Estou chegando" só avisa. A entrega exige a conferência da portaria contra os autorizados e a autorização do dia, e fica registrada.

### RNP-13 · A área interna é da equipe
Nenhuma rota, notificação ou exportação da área interna alcança família ou interessado.

### RNP-14 · Lista de materiais não obriga
Marcas equivalentes valem; a lista não condiciona matrícula nem atividade.

### RNP-15 · Importação com prévia
Nada é gravado sem prévia confirmada; a gravação é transacional e idempotente; a importação vira um registro de auditoria com o arquivo de origem.

### RNP-16 · API mínima
Só leitura na primeira versão; escopos explícitos; sem dado sensível; chave revogável; limite de uso.

### RNP-17 · Modelos por país
Documento oficial, campos de identificação e frequência mínima da infantil vêm do perfil regional e da configuração, nunca de texto fixo (mesma lógica da skill `perfil-regional`).

## 5. Requisitos não funcionais

| ID | Requisito |
| --- | --- |
| RNFP-01 | Lançar a rotina infantil de 20 crianças em menos de 60 s (mesmo espírito da RNF-07 da chamada) |
| RNFP-02 | Fila da portaria atualizada em até 3 s depois do aviso |
| RNFP-03 | Emissão de histórico escolar de um estudante em até 3 s (RNF-03) |
| RNFP-04 | Importação de 1.000 linhas com prévia em até 10 s |
| RNFP-05 | Todo texto novo nos dicionários pt-BR e es; chave faltando impede a compilação |
| RNFP-06 | Telas novas com WCAG 2.1 AA e uso em tablet; capturas em `docs/telas/<marco>/` quando o projeto de layout (D-153) for retomado |
| RNFP-07 | Cobertura de 80% no serviço e 100% nas regras de visibilidade de saúde e de ocorrência |

## 6. Telas

| Tela | Bloco | Quem usa |
| --- | --- | --- |
| P01 Ficha de ocorrências do aluno | OCO | Professor, coordenação |
| P02 Registrar ocorrência (um ou vários alunos) | OCO | Professor, coordenação, instrutor |
| P03 Ficha do estudante (dados, documentos, responsáveis, anos cursados) | EST | Secretaria |
| P04 Fila de atualizações cadastrais | CAD | Secretaria |
| P05 Interessados e funil | CAP | Secretaria |
| P06 Formulário público de interesse | CAP | Interessado |
| P07 Campanha de rematrícula | MAT | Secretaria |
| P08 Ficha de saúde | SAU | Secretaria, coordenação, família |
| P09 Rotina do dia da turma | INF | Professor da infantil |
| P10 Cardápio da semana | CAR | Secretaria; família (bloco) |
| P11 Agenda de atendimento | ATD | Equipe; família |
| P12 Portaria | CHG | Portaria |
| P13 Avisos e conversas da equipe | INT | Equipe |
| P14 Emitir documento oficial | HIS | Secretaria |
| P15 Importar planilha (prévia) | IMP | Secretaria, administração |
| P16 Lista de materiais | LMT | Secretaria; família (checklist) |

## 7. Casos de teste de aceite

| ID | Caso | Cobre |
| --- | --- | --- |
| CTP-01 | Professor de Inglês do 4ºB registra ocorrência de A03; professor do 5ºA tenta ler a ficha de A03: **404** | RFP-OCO-01, RNP-01 |
| CTP-02 | Ocorrência anulada continua na ficha como anulada, com motivo; a auditoria tem o registro | RFP-OCO-04 |
| CTP-03 | Nenhuma rota `/api/v1/familia` devolve ocorrência; o teste do roteador falha se alguma tentar | RNP-04 |
| CTP-04 | A01 do 4ºB de 2026 e A01 do 5ºA de 2027 ficam ligados ao mesmo estudante na virada; dois alunos homônimos com o mesmo nascimento vão para a conferência | RFP-EST-01, 02 |
| CTP-05 | CPF com dígito errado é recusado no perfil Brasil; DNI argentino aceito no perfil Argentina | RFP-EST-04, RNP-17 |
| CTP-06 | R04 propõe novo endereço; o cadastro só muda depois da aprovação; a recusa fica no histórico com motivo | RFP-CAD-02, RNP-06 |
| CTP-07 | Interessado sem matrícula há mais de 12 meses é eliminado pela rotina de retenção | RFP-CAP-06 |
| CTP-08 | Efetivar matrícula de A05 com contrato em aberto no Lastro: a efetivação funciona; nenhuma tela pedagógica mostra a situação | RFP-MAT-04, RNP-08 |
| CTP-09 | Professor do 4ºB toca no ícone de alergia de A07: vê o texto e a leitura entra na auditoria; professor do 5ºA não vê o ícone | RFP-SAU-04, RNP-05 |
| CTP-10 | Push de "ficha de saúde atualizada" não contém nome nem conteúdo | RFP-SAU-07, RNC-06 |
| CTP-11 | Rotina "almoço: comeu bem" aplicada à turma de 18 crianças, com 2 exceções, numa só transação | RFP-INF-03 |
| CTP-12 | Turma infantil não aparece no quadro de médias e não tem perfil de nota; o relatório descritivo sai pelo informe do M9c | RFP-INF-01, 07 |
| CTP-13 | Mudar a recorrência de um comunicado não altera os três já publicados | RFP-REC-02 |
| CTP-14 | Vídeo de 120 MB recusado com o limite de 100 MB; vídeo aceito é lido por faixas só com sessão válida | RFP-MID-01, 02 |
| CTP-15 | Dois responsáveis tentam o mesmo horário de atendimento: um reserva, o outro recebe "horário indisponível" | RFP-ATD-02 |
| CTP-16 | R09 avisa "estou chegando"; a portaria tenta entregar A09 a uma pessoa não autorizada: o sistema impede e registra a tentativa | RFP-CHG-03, RNP-12 |
| CTP-17 | Conversa interna que cita A11 aparece como "aluno de outra turma" para quem não tem vínculo | RFP-INT-04 |
| CTP-18 | Reemitir a declaração de matrícula gera a versão 2 com novo código; a verificação da versão 1 mostra "substituído" | RFP-HIS-04, 05 |
| CTP-19 | Importação de 300 linhas com 4 erros: a prévia mostra os 4; confirmar grava 296 numa transação; reimportar o mesmo arquivo não duplica | RFP-IMP-02, 03 |
| CTP-20 | Chave de API com escopo "turmas" recebe 403 ao pedir estudantes; nenhuma resposta tem campo de saúde | RFP-IMP-05, RNP-16 |
| CTP-21 | Checklist de materiais marcado pela família não aparece em nenhuma regra de matrícula | RFP-LMT-04, RNP-14 |
