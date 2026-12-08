# Especificação — Módulo de RH do Alcance (gestão de pessoal escolar)

> Derivado de: [estudo de necessidades](../01-estudo/estudo-de-necessidades.md), [fronteira com a folha](../01-estudo/fronteira-rh-financeiro-folha.md) e [ADR-0028 (proposta)](../03-arquitetura/adr-0028-rh-modulo-do-alcance.md).
>
> Autoridade: abaixo das ADRs aceitas e das decisões 🟢 de [decisoes-pendentes.md](../04-projeto/decisoes-pendentes.md), acima dos demais documentos desta pasta.
>
> Identificadores desta pasta: `RFP-<SUB>-nn`, `RNP-nn`, `RNFP-nn`, `CTP-nn`. Fora da pasta, prefixe com `RH:`.

## 1. Visão geral

O módulo de RH é a **gestão de pessoal da escola** dentro do Alcance: quem trabalha, o que leciona, quem está ausente, quem cobre a aula, que documento vence, quanto de formação cada um fez e o que vai para a folha.

**Não é folha de pagamento** ([fronteira](../01-estudo/fronteira-rh-financeiro-folha.md)). O módulo apura e exporta; não calcula salário, encargo nem imposto.

### 1.1 Objetivos

| Nº | Objetivo | Como se mede |
| --- | --- | --- |
| O1 | Acabar com a planilha de atribuição de aulas | A grade do ano letivo seguinte é montada no sistema, sem conflito de horário |
| O2 | Nenhuma aula sem destino conhecido | Toda aula afetada por ausência tem desfecho registrado: substituída, atividade dirigida ou não dada |
| O3 | Nenhum documento funcional vencido sem aviso | Alerta com antecedência configurável; painel de conformidade sempre disponível |
| O4 | Fechamento do mês sem planilha e sem e-mail | Apuração conferida e exportada no prazo, com autoria e imutabilidade |
| O5 | Reduzir o trabalho manual da secretaria | Férias, atestado e consulta de carga passam a ser autoatendimento |
| O6 | Dar à direção números que ela não tem hoje | Absenteísmo, aula não dada, cobertura, rotatividade, habilitação, formação |

### 1.2 Premissas

| Nº | Premissa |
| --- | --- |
| PR1 | O módulo é parte do Alcance: mesmo repositório, banco, binário e implantação, ligado por escola e desligado por padrão |
| PR2 | O desenvolvimento começa depois da Fase 1 do Alcance |
| PR3 | Uma instância por escola ([ADR-0008](../../arquitetura/adr/0008-instancia-por-escola.md)); escola com mais de uma unidade é tratada por **lotação**, não por instância |
| PR4 | Toda regra trabalhista, de jornada, de documento e de férias vem de **configuração**, nunca do código |
| PR5 | A primeira entrega atende o Brasil; Paraguai e Argentina entram por configuração ([P-03](../04-projeto/decisoes-pendentes.md#p-03--países-na-primeira-entrega)) |
| PR6 | Interface em `pt-BR` e `es` desde o primeiro marco, pelo dicionário ([ADR-0017](../../arquitetura/adr/0017-perfil-regional-de-avaliacao.md)) |
| PR7 | Nenhum dado real de funcionário em documento, captura de tela ou teste: use `F01`…`F12` |

### 1.3 Restrições

| Nº | Restrição |
| --- | --- |
| RE1 | Desenvolvedor solo, com a Fase 1 do Alcance como prioridade absoluta |
| RE2 | Nenhum cálculo de folha, guia ou obrigação acessória |
| RE3 | Nenhum dado de pessoal em tela pedagógica, e nenhum dado de RH visível à família |
| RE4 | Dado de saúde de funcionário reduzido ao mínimo: período e dias, **sem diagnóstico nem CID** |
| RE5 | Dinheiro, quando existir, em centavos inteiros (`bigint`) |

## 2. Atores e permissões

### 2.1 Perfis

O módulo **não cria valor novo** em `usuario.perfil` para funções já existentes. Ele acrescenta papéis próprios, concedidos a um usuário já existente, porque numa escola pequena a mesma pessoa acumula funções.

| Papel do módulo | Quem recebe | O que faz |
| --- | --- | --- |
| `pessoal_gestor` | Direção, mantenedora | Tudo, inclusive remuneração (se habilitada), desempenho e aprovação do fechamento |
| `pessoal_operador` | Secretaria, RH | Cadastro, documento, ponto, afastamento, férias, apuração; **não** vê remuneração nem desempenho |
| `pessoal_coordenacao` | Coordenação pedagógica | Atribuição, substituição, formação, observação de aula; vê a ficha funcional **reduzida** da equipe docente |
| `pessoal_chefia` | Chefe de setor (serviços gerais, cozinha) | Escala, ponto e ausência **da própria lotação** |
| (sem papel) | Qualquer funcionário | Autoatendimento: só os próprios dados |

### 2.2 Matriz de permissões

| Função | `pessoal_gestor` | `pessoal_operador` | `pessoal_coordenacao` | `pessoal_chefia` | Funcionário |
| --- | --- | --- | --- | --- | --- |
| Cadastro funcional completo | CRUD | CRUD | leitura reduzida (docentes) | leitura reduzida (lotação) | o próprio, leitura |
| Remuneração de referência | leitura e escrita | — | — | — | o próprio, leitura (se habilitado) |
| Atribuição de aulas e carga | leitura e escrita | leitura | leitura e escrita | — | a própria, leitura |
| Ponto e jornada | leitura e escrita | leitura e escrita | leitura (docentes) | escrita (lotação) | o próprio, leitura e solicitação |
| Afastamento e licença | leitura e escrita | leitura e escrita | leitura (sem documento) | leitura (lotação, sem documento) | o próprio, leitura e solicitação |
| Férias | aprova | registra e programa | opina na escala docente | opina na escala da lotação | solicita e consulta saldo |
| Substituição de aula | leitura e escrita | leitura e escrita | leitura e escrita | — | vê a que lhe couber |
| Documento funcional | leitura e escrita | leitura e escrita | só a situação (em dia / a vencer / vencido) | só a situação (lotação) | os próprios, leitura e envio |
| Formação continuada | leitura e escrita | leitura e escrita | leitura e escrita | — | a própria, leitura e envio de certificado |
| Desempenho e observação de aula | leitura e escrita | — | escrita (docentes da sua coordenação) | — | o próprio, leitura do que for devolvido |
| Recrutamento e admissão | leitura e escrita | leitura e escrita | participa da etapa de aula-teste | — | — |
| Desligamento | aprova e executa | executa a lista de verificação | reatribui aulas | — | — |
| Apuração do mês | aprova | monta e ajusta | — | confere a lotação | vê o próprio espelho |
| Exportação para a folha | executa | executa | — | — | — |
| Indicadores | tudo | operacionais | pedagógicos (docentes) | da lotação | — |
| Configuração do módulo | escrita | leitura | — | — | — |

### 2.3 O que nenhum papel pode

| Proibição | Por quê |
| --- | --- |
| Ver o diagnóstico de um atestado | O módulo não guarda ([RNP-11](#rnp-11--atestado-sem-diagnóstico)) |
| Ver o teor de uma certidão de antecedentes | Guarda-se apenas apresentação e validade ([RNP-12](#rnp-12--documento-sensível-guarda-situação-não-teor)) |
| Editar apuração de mês fechado | Imutável ([RNP-16](#rnp-16--mês-fechado-é-imutável)) |
| Apagar registro funcional com histórico | Desativação lógica ([ADR-0005](../../arquitetura/adr/0005-desativacao-logica-e-auditoria.md)) |
| Ver dado de RH pela área da família | A família não tem rota de pessoal ([ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md)) |
| Ver o próprio registro de desempenho antes da devolutiva | A observação de aula é publicada pela coordenação ([RNP-15](#rnp-15--observação-de-aula-tem-rascunho-e-devolutiva)) |
| Avaliar professor por nota de aluno | Proibido ([RNP-14](#rnp-14--o-desempenho-do-professor-não-é-calculado-pela-nota-do-aluno)) |

## 3. Escopo

### 3.1 Dentro do escopo

Cadastro funcional e lotação · cargos e vínculos · habilitação por disciplina · atribuição de aulas e carga horária com verificação · hora-atividade · ponto e jornada · banco de horas · afastamentos e licenças · férias e recesso · substituição e cobertura de aula · documentos funcionais com validade e alerta · formação continuada · observação de aula e plano de desenvolvimento · recrutamento, admissão e desligamento com lista de verificação · apuração mensal e exportação · indicadores · autoatendimento · configuração de tudo o que é regra.

### 3.2 Fora do escopo

Folha de pagamento · obrigações acessórias (eSocial, CAGED, RAIS, DIRF) · guias e holerite · contabilidade e provisões · ponto eletrônico homologado (REP) — só importação de arquivo · gestão de terceirizados como empregados · processo disciplinar ([P-10](../04-projeto/decisoes-pendentes.md#p-10--registro-disciplinar-do-funcionário)) · pesquisa de clima · LMS. Justificativas em [estudo, seção 6](../01-estudo/estudo-de-necessidades.md#6-o-que-fica-fora-do-escopo-e-por-quê).

## 4. Requisitos funcionais

Prioridade: **1** = primeira entrega (MP0 a MP3), **2** = segunda, **3** = depois.

### 4.1 Cadastro funcional, cargos e lotação — `CAD`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-CAD-01` | Cadastrar funcionário com nome, data de nascimento, documento de identificação conforme o país, contato, cargo, vínculo, lotação, jornada contratada, data de admissão e situação | 1 |
| `RFP-CAD-02` | Manter catálogo de **cargos** (docente e não docente), com jornada padrão, exigências documentais e meta anual de formação | 1 |
| `RFP-CAD-03` | Manter catálogo de **tipos de vínculo** (CLT, estatutário, temporário, autônomo, PJ, estágio, voluntário, prestador), cada um com as regras que se aplicam | 1 |
| `RFP-CAD-04` | Manter **lotações**: unidade, turno e setor; funcionário pode ter mais de uma lotação, com percentual de carga em cada | 1 |
| `RFP-CAD-05` | Vincular, opcionalmente, o funcionário a um `usuario` do Alcance, um para um, para que a mesma pessoa não exista duas vezes | 1 |
| `RFP-CAD-06` | Registrar **habilitação por disciplina** do docente, com origem (diploma, complementação, notório saber), validade quando houver e situação | 1 |
| `RFP-CAD-07` | Registrar **histórico funcional**: mudança de cargo, de jornada, de lotação e de vínculo, com data de início, data de fim e autoria; nada é sobrescrito | 1 |
| `RFP-CAD-08` | Desativar funcionário (desligamento) sem apagar nada do que ele registrou no sistema | 1 |
| `RFP-CAD-09` | Listar e buscar o quadro por nome, cargo, vínculo, lotação, turno e situação, com paginação de 25 ([ADR-0013](../../arquitetura/adr/0013-paginacao.md)) | 1 |
| `RFP-CAD-10` | Emitir a **ficha funcional** em PDF, com marca de confidencialidade e registro em auditoria | 2 |
| `RFP-CAD-11` | Registrar dependentes do funcionário apenas quando a escola usar o desconto de filho de funcionário, para servir de fonte ao módulo financeiro | 3 |
| `RFP-CAD-12` | Importar o quadro inicial de uma planilha, com conferência linha a linha antes de gravar | 2 |

### 4.2 Atribuição de aulas e carga horária — `ATR`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-ATR-01` | Abrir a **atribuição de um ano letivo**, partindo do quadro ativo e, opcionalmente, da atribuição do ano anterior | 1 |
| `RFP-ATR-02` | Atribuir ao docente turma × disciplina, com a carga semanal em hora-aula | 1 |
| `RFP-ATR-03` | **Recusar** atribuição que coloque o mesmo docente em duas aulas no mesmo horário | 1 |
| `RFP-ATR-04` | **Avisar** quando a carga atribuída passar da contratada, ou ficar abaixo dela, mostrando a diferença | 1 |
| `RFP-ATR-05` | Calcular e mostrar a **hora-atividade** do docente, e avisar quando ficar abaixo do mínimo configurado | 1 |
| `RFP-ATR-06` | **Avisar** atribuição de disciplina em que o docente não tem habilitação registrada; permitir seguir com justificativa | 1 |
| `RFP-ATR-07` | Mostrar, por docente, a **grade pessoal** da semana, e por turma, a grade da turma, com os conflitos em destaque | 1 |
| `RFP-ATR-08` | Registrar **preferências e restrições** do docente (dias indisponíveis, turnos, limite de turmas) e considerá-las como aviso | 2 |
| `RFP-ATR-09` | **Publicar** a atribuição: gerar ou atualizar `turma_disciplina` e os itens da grade horária do Alcance, em transação única | 1 |
| `RFP-ATR-10` | Versionar a atribuição: publicação posterior gera nova versão da grade por data de vigência, sem apagar a anterior | 1 |
| `RFP-ATR-11` | Comparar duas versões da atribuição e listar o que mudou, por docente e por turma | 2 |
| `RFP-ATR-12` | Atribuir também encargos não docentes (coordenação, plantão, conselho, contraturno) que consomem carga | 2 |
| `RFP-ATR-13` | Sugerir automaticamente a atribuição a partir de habilitação, carga e preferências, como **proposta** que a coordenação aceita ou recusa | 3 |

### 4.3 Ponto, jornada e escala — `PON`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-PON-01` | Definir a **escala semanal** do funcionário não docente: dias, horários, intervalo | 1 |
| `RFP-PON-02` | Derivar a jornada prevista do docente da sua grade de aulas e da hora-atividade | 1 |
| `RFP-PON-03` | Registrar apontamento do dia: previsto, realizado, atraso, saída antecipada, falta | 1 |
| `RFP-PON-04` | Permitir apontamento pelo próprio funcionário, com confirmação da chefia ou do RH | 2 |
| `RFP-PON-05` | Importar arquivo de relógio de ponto, em leiaute configurável, e conciliar com o previsto | 3 |
| `RFP-PON-06` | Registrar **hora extra** com motivo e autorização prévia, e separar o que vai a pagamento do que vai a banco de horas | 2 |
| `RFP-PON-07` | Manter **banco de horas** com saldo, validade do período de compensação e extrato por funcionário | 2 |
| `RFP-PON-08` | Marcar, para o docente, a **aula não dada** e ligá-la à ausência correspondente | 1 |
| `RFP-PON-09` | Fechar o ponto do mês, com espelho por funcionário e conferência da chefia | 1 |
| `RFP-PON-10` | Tratar dia não letivo, recesso, feriado e ponto facultativo a partir do calendário escolar do Alcance | 1 |

### 4.4 Afastamentos, licenças e férias — `AFA`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-AFA-01` | Manter catálogo de **tipos de ausência**, cada um com: exige documento, abonada, conta para apuração, limite de dias, efeito na atribuição, quem pode registrar | 1 |
| `RFP-AFA-02` | Registrar ausência com tipo, período (dia inteiro, parte do dia ou aulas específicas), motivo em texto livre opcional e documento anexo | 1 |
| `RFP-AFA-03` | Ao registrar ausência, listar automaticamente as **aulas afetadas** do período e abrir a substituição de cada uma | 1 |
| `RFP-AFA-04` | Registrar afastamento longo (licença médica prolongada, maternidade, paternidade, estudo) com previsão de retorno e registro do retorno efetivo | 1 |
| `RFP-AFA-05` | Solicitar ausência ou abono pelo autoatendimento, com fluxo de aprovação configurável | 2 |
| `RFP-AFA-06` | Controlar **férias**: período aquisitivo, período concessivo, dias de saldo, dias programados e dias gozados | 1 |
| `RFP-AFA-07` | Programar férias do docente sobre o **calendário escolar**, em bloco, com alerta de choque com dia letivo | 1 |
| `RFP-AFA-08` | Montar a **escala de férias** do pessoal administrativo e dos serviços gerais no recesso, mostrando a cobertura mínima por setor | 1 |
| `RFP-AFA-09` | Alertar período concessivo a vencer, com antecedência configurável | 2 |
| `RFP-AFA-10` | Mostrar o **mapa de ausências** do mês: quem está fora, por quanto tempo, com que efeito nas aulas | 1 |
| `RFP-AFA-11` | Registrar acidente de trabalho e sua comunicação, apenas como ocorrência e documento, sem conteúdo clínico | 3 |

### 4.5 Substituição e cobertura de aula — `SUB`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-SUB-01` | Listar, para uma aula sem professor, os **candidatos a cobrir**, ordenados por: habilitado na disciplina, livre no horário, com carga disponível, na mesma lotação | 1 |
| `RFP-SUB-02` | Registrar a substituição: quem cobre, de qual aula, com qual desfecho (**substituída com conteúdo**, **atividade dirigida**, **não dada**) | 1 |
| `RFP-SUB-03` | Garantir que o substituto possa lançar a chamada e o conteúdo **daquela aula**, sem ganhar acesso ao resto da turma nem ao período | 1 |
| `RFP-SUB-04` | Impedir substituição que gere conflito de horário ou passe do limite de carga do substituto, salvo com justificativa de quem tem papel `pessoal_gestor` | 1 |
| `RFP-SUB-05` | Avisar o substituto pelo canal disponível (sistema e, se o módulo estiver ligado, Alcance Comunica) | 2 |
| `RFP-SUB-06` | Manter um **banco de substitutos** com disponibilidade declarada, inclusive quem não tem vínculo permanente | 2 |
| `RFP-SUB-07` | Contar as substituições por funcionário no mês, para a apuração | 1 |
| `RFP-SUB-08` | Mostrar, por turma e por disciplina, o total de **aulas não dadas** do período, com o motivo | 1 |
| `RFP-SUB-09` | Registrar reposição de aula não dada, ligada à aula extra que o Alcance já prevê, quando a escola permitir | 2 |

### 4.6 Documentos funcionais e conformidade — `DOC`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-DOC-01` | Manter catálogo de **tipos de documento** por cargo e vínculo, com: obrigatório, tem validade, prazo de alerta, guarda teor ou só situação | 1 |
| `RFP-DOC-02` | Anexar documento ao funcionário, reaproveitando o armazenamento e o endpoint autenticado de anexos do Alcance | 1 |
| `RFP-DOC-03` | Registrar, para documento sensível, apenas **apresentado em** e **válido até**, sem guardar o teor ([RNP-12](#rnp-12--documento-sensível-guarda-situação-não-teor)) | 1 |
| `RFP-DOC-04` | Painel de conformidade: por funcionário e por tipo, o que está em dia, a vencer, vencido e ausente | 1 |
| `RFP-DOC-05` | Alertar vencimento com a antecedência configurada, para o RH e para o próprio funcionário | 1 |
| `RFP-DOC-06` | Enviar documento pelo autoatendimento, para conferência do RH | 2 |
| `RFP-DOC-07` | Exportar o relatório de conformidade, com marca de confidencialidade e registro em auditoria | 2 |
| `RFP-DOC-08` | Controlar entrega de equipamento e material (notebook, chave, crachá, uniforme), com devolução no desligamento | 2 |
| `RFP-DOC-09` | Registrar treinamentos obrigatórios da escola (primeiros socorros, brigada, CIPA) como documento com validade | 1 |

### 4.7 Formação continuada — `FOR`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-FOR-01` | Cadastrar **ação de formação**: tema, tipo (reunião pedagógica, HTPC, curso interno, curso externo, pós-graduação), carga horária, data, instituição | 2 |
| `RFP-FOR-02` | Registrar participação por funcionário, com presença e certificado anexo | 2 |
| `RFP-FOR-03` | Somar horas de formação por funcionário, por ano, e comparar com a meta do cargo | 2 |
| `RFP-FOR-04` | Gerar lista de presença da ação e registrar a presença em lote | 2 |
| `RFP-FOR-05` | Painel da escola: horas de formação por área, por cargo e no total | 2 |
| `RFP-FOR-06` | Emitir certificado interno de participação, com a identidade visual do Alcance | 3 |
| `RFP-FOR-07` | Ligar a formação a uma necessidade apontada na observação de aula | 3 |

### 4.8 Desempenho e desenvolvimento — `DES`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-DES-01` | Manter **roteiros de observação de aula** configuráveis, com itens e escala definidos pela escola | 3 |
| `RFP-DES-02` | Registrar observação de aula como **rascunho**, visível só a quem escreveu, e publicá-la como devolutiva ao docente | 3 |
| `RFP-DES-03` | Registrar a resposta do docente à devolutiva | 3 |
| `RFP-DES-04` | Manter **plano de desenvolvimento individual**: metas, ações, prazos e acompanhamento | 3 |
| `RFP-DES-05` | Registrar reconhecimento e destaque, com visibilidade definida pela direção | 3 |
| `RFP-DES-06` | Mostrar, ao lado da observação, indicadores **agregados** da turma do docente, somente quando a direção habilitar, com aviso explícito de que não compõem nota de avaliação ([P-08](../04-projeto/decisoes-pendentes.md#p-08--dado-pedagógico-na-avaliação-do-professor)) | 3 |

### 4.9 Recrutamento, admissão e desligamento — `REC`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-REC-01` | Abrir **vaga** com cargo, lotação, carga, requisitos e situação | 3 |
| `RFP-REC-02` | Registrar candidatos e o andamento por etapa (triagem, entrevista, aula-teste, decisão) | 3 |
| `RFP-REC-03` | Lista de verificação de **admissão**, derivada do cargo e do vínculo: documentos, exame admissional, criação do `usuario` com o perfil certo, atribuição de aulas, entrega de material | 2 |
| `RFP-REC-04` | Lista de verificação de **desligamento**: período pedagógico pendente, aulas a reatribuir, material a devolver, desativação do `usuario`, documentos de rescisão a cargo da contabilidade | 2 |
| `RFP-REC-05` | Bloquear a conclusão do desligamento enquanto houver **fechamento de período pendente** do docente, listando quais | 2 |
| `RFP-REC-06` | Guardar o histórico de quem já trabalhou na escola, pelo prazo legal, com acesso restrito | 2 |

### 4.10 Apuração e exportação — `APU`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-APU-01` | Abrir a apuração de um mês de competência, com data de corte configurável | 2 |
| `RFP-APU-02` | Propor as variáveis a partir do ponto, das ausências, das substituições e dos adicionais: dias trabalhados, faltas por tipo, atrasos, horas extras, aulas substituídas, afastamentos | 2 |
| `RFP-APU-03` | Permitir ajuste manual de qualquer variável, **com justificativa obrigatória**, guardando o valor proposto e o ajustado | 2 |
| `RFP-APU-04` | Gerar **espelho por funcionário**, visível no autoatendimento antes do fechamento | 2 |
| `RFP-APU-05` | Aprovar a apuração (papel `pessoal_gestor`) e **fechar o mês**, tornando-o imutável | 2 |
| `RFP-APU-06` | Exportar em CSV e `.xlsx`, com leiaute de colunas e códigos de rubrica configuráveis | 2 |
| `RFP-APU-07` | Registrar em auditoria quem exportou, quando, de que competência e de quais funcionários | 2 |
| `RFP-APU-08` | Lançar **ajuste de competência anterior** no mês corrente, com referência ao mês de origem | 2 |
| `RFP-APU-09` | Guardar o recibo ou retorno da contabilidade como documento do funcionário, se a escola quiser | 3 |

### 4.11 Indicadores — `IND`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-IND-01` | **Absenteísmo** por período, cargo, lotação e turno | 2 |
| `RFP-IND-02` | **Aulas não dadas** por ausência de professor, por turma, disciplina e período | 1 |
| `RFP-IND-03` | **Cobertura da substituição**: proporção das aulas afetadas que foram efetivamente substituídas com conteúdo | 1 |
| `RFP-IND-04` | **Rotatividade**: admissões e desligamentos no período, com tempo médio de casa | 2 |
| `RFP-IND-05` | **Habilitação**: proporção de atribuições feitas a docente habilitado | 1 |
| `RFP-IND-06` | **Formação**: horas por funcionário e por cargo, contra a meta | 2 |
| `RFP-IND-07` | **Conformidade documental**: documentos vencidos e a vencer | 1 |
| `RFP-IND-08` | **Carga horária**: distribuição entre docentes, com destaque para quem está acima ou abaixo do contrato | 1 |
| `RFP-IND-09` | Exportar qualquer indicador em CSV, com registro em auditoria | 2 |

### 4.12 Autoatendimento — `AUT`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-AUT-01` | Ver a própria grade de aulas e a própria carga horária | 1 |
| `RFP-AUT-02` | Ver o próprio espelho de ponto do mês | 2 |
| `RFP-AUT-03` | Consultar saldo de férias e solicitar período | 2 |
| `RFP-AUT-04` | Enviar atestado e justificar ausência | 2 |
| `RFP-AUT-05` | Ver os próprios documentos, a validade de cada um e enviar substituto | 2 |
| `RFP-AUT-06` | Ver as próprias horas de formação e enviar certificado | 2 |
| `RFP-AUT-07` | Ver as devolutivas publicadas de observação de aula e responder | 3 |
| `RFP-AUT-08` | Ver as substituições que lhe couberam e confirmar ciência | 2 |
| `RFP-AUT-09` | Usar a mesma sessão e o mesmo login do Alcance, sem conta nova | 1 |

### 4.13 Administração do módulo — `ADM`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFP-ADM-01` | Ligar e desligar o módulo por escola; desligado, as rotas respondem **404** e o menu não aparece | 1 |
| `RFP-ADM-02` | Conceder e revogar os papéis do módulo a usuários existentes, com auditoria | 1 |
| `RFP-ADM-03` | Configurar o **perfil de pessoal**: hora-aula em minutos, mínimo de hora-atividade, jornada máxima, limites, regras de férias, antecedências de alerta, tipos de ausência e de documento | 1 |
| `RFP-ADM-04` | Configurar o leiaute da exportação para a folha | 2 |
| `RFP-ADM-05` | Configurar a captura de auditoria do módulo por tela e ação, respeitando o mínimo obrigatório ([ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md)) | 1 |
| `RFP-ADM-06` | Configurar prazos de retenção dos dados do módulo | 2 |

## 5. Regras de negócio

Toda regra abaixo é **verificada na camada de serviço**, nunca só na tela, e toda regra com número ou prazo lê o valor do **perfil de pessoal** (`RFP-ADM-03`), nunca do código.

### RNP-01 · Funcionário e usuário são coisas diferentes
`funcionario` é a pessoa que trabalha na escola; `usuario` é a conta de acesso. A ligação é opcional e **um para um**. Funcionário sem conta é normal (cozinha, limpeza, portaria). Conta sem funcionário é normal enquanto o módulo estiver desligado, e passa a ser uma pendência de cadastro quando ligado. `usuario.perfil` **não recebe valor novo** por causa deste módulo.

### RNP-02 · A carga é contada em hora-aula e convertida por configuração
A duração da hora-aula em minutos vem do perfil de pessoal. A carga contratada é guardada em **hora-relógio semanal**; a atribuída é somada em **hora-aula** e convertida para comparação. A conversão vive em um único lugar na camada de serviço, como o cálculo de nota do Alcance.

### RNP-03 · Conflito de horário é erro; carga fora do contrato é aviso
Dois compromissos do mesmo funcionário no mesmo horário são **recusados** (`RFP-ATR-03`). Carga acima ou abaixo da contratada, hora-atividade abaixo do mínimo e disciplina sem habilitação são **avisos**, que a coordenação pode superar com justificativa registrada. A diferença é deliberada: o impossível se recusa, o indesejável se mostra.

### RNP-04 · Hora-atividade tem mínimo configurável
A proporção mínima da jornada reservada a atividades fora de sala vem do perfil. O padrão do modelo Brasil é **um terço** (Lei 11.738/2008) **(confirmar**, [Q-04](../04-projeto/questionario-escola-pessoal.md)**)**. Nunca fixo no código, porque muda por rede, por convenção coletiva e por país.

### RNP-05 · Habilitação não bloqueia, mas fica registrada
Atribuir disciplina a docente sem habilitação registrada gera aviso e exige justificativa (`RFP-ATR-06`). A atribuição sem habilitação entra no indicador `RFP-IND-05`. A escola decide o risco; o sistema garante que ela decida sabendo.

### RNP-06 · A atribuição publicada é a fonte da grade
Enquanto não publicada, a atribuição é rascunho e não afeta nada. A publicação (`RFP-ATR-09`) grava `turma_disciplina` e os itens da grade horária **em transação única**: ou tudo, ou nada. Publicação posterior cria nova versão por data de vigência, e a anterior permanece, porque as aulas já dadas se apoiam nela.

### RNP-07 · Ausência de professor gera aulas afetadas, não aulas apagadas
Registrar ausência **não remove** nenhuma aula. Ela marca cada aula do período como afetada e abre a decisão de desfecho (`RFP-SUB-02`). Uma aula afetada sem desfecho é uma pendência visível, nunca um silêncio.

### RNP-08 · A aula só conta como dada se alguém a deu
Os três desfechos são exclusivos e mutuamente excludentes:

| Desfecho | Conta como aula dada | Conteúdo avança | Entra em "aula não dada" |
| --- | --- | --- | --- |
| Substituída com conteúdo | Sim | Sim | Não |
| Atividade dirigida | Conforme a configuração da escola **(provisório: sim)** | Não | Não |
| Não dada | Não | Não | Sim |

A contagem de aulas dadas que alimenta a frequência do aluno ([ADR-0019](../../arquitetura/adr/0019-frequencia-por-disciplina.md)) continua vindo da chamada do Alcance. O RH **não altera** esse número: ele explica o número, registrando por que a aula faltou.

### RNP-09 · O substituto recebe acesso mínimo e temporário
A substituição concede ao substituto permissão para lançar chamada e conteúdo **de uma aula específica**, delimitada por turma, disciplina e data. Não concede acesso a avaliação, fechamento, boletim nem às outras aulas da turma. A concessão e o uso entram em auditoria. Fora disso, vale a autorização por vínculo do Alcance, com **404** para o que está fora do alcance ([ADR-0004](../../arquitetura/adr/0004-autorizacao-por-vinculo.md)).

### RNP-10 · Férias de docente seguem o calendário escolar
A programação de férias do docente é verificada contra o calendário do ano letivo: choque com dia letivo gera **aviso**, e choque com período de fechamento gera **aviso forte**. Para o pessoal administrativo, a verificação é a cobertura mínima por setor (`RFP-AFA-08`), configurável.

### RNP-11 · Atestado sem diagnóstico
O registro de ausência por motivo de saúde guarda: tipo, data de início, data de fim, dias, se houve documento e quem conferiu. **Não guarda** diagnóstico, CID, nome de médico, exame nem qualquer descrição clínica, e a tela não oferece campo para isso. O arquivo do atestado, quando a escola precisar guardá-lo, é anexo de **acesso restrito** ao RH e à direção, com cada leitura registrada em auditoria. Em texto livre, qualquer conteúdo é de responsabilidade de quem escreve; a tela avisa para não descrever doença.

### RNP-12 · Documento sensível guarda situação, não teor
Para certidão de antecedentes criminais e equivalentes, o sistema guarda **apresentado em**, **válido até** e **conferido por** — nunca o teor, nunca o arquivo, por padrão. Se a escola exigir a guarda do arquivo, isso é configuração explícita por tipo de documento, com acesso restrito, prazo de retenção e justificativa registrada na configuração ([P-09](../04-projeto/decisoes-pendentes.md#p-09--guarda-de-certidão-de-antecedentes)).

### RNP-13 · Nenhum dado de pessoal em tela pedagógica
Nenhuma tela de chamada, avaliação, boletim, quadro de médias ou análise mostra dado de RH: salário, ausência, atestado, desempenho, documento. O que pode aparecer na tela pedagógica, porque é informação da aula e não do funcionário, é **quem deu a aula** e, no registro da aula, a indicação de que houve substituição. Nenhum pacote pedagógico importa o pacote `pessoal`, e nenhum serviço pedagógico consulta o RH antes de responder. Vale desde a primeira linha de código, como a regra equivalente do módulo financeiro.

### RNP-14 · O desempenho do professor não é calculado pela nota do aluno
Nenhuma rotina do módulo calcula índice, pontuação, ranking ou classificação de professor a partir de nota, frequência ou resultado de aluno. Indicador agregado da turma só aparece ao lado de uma observação de aula se a direção habilitar (`RFP-DES-06`), sempre como **contexto para a conversa**, com aviso em tela, sem entrar em nenhum cálculo. A razão é dupla: é tecnicamente inválido, porque nota depende de turma, disciplina e perfil de avaliação; e deturpa o registro pedagógico, porque professor avaliado pela nota do aluno passa a lançar nota com um segundo objetivo. A integridade do dado pedagógico é o ativo do Alcance.

### RNP-15 · Observação de aula tem rascunho e devolutiva
Observação de aula nasce rascunho, visível apenas a quem a escreveu. O docente observado só a vê quando publicada como devolutiva. Publicada, ela é imutável; correção entra como complemento. O docente pode responder, e a resposta fica anexada em definitivo.

### RNP-16 · Mês fechado é imutável
Apuração fechada não é alterada nem excluída. Diferença encontrada depois entra como **ajuste de competência anterior** no mês aberto (`RFP-APU-08`), com referência ao mês de origem, justificativa e autoria. É a mesma regra do fechamento de período pedagógico (RN-05 do Alcance).

### RNP-17 · Ajuste manual exige justificativa e preserva o proposto
Toda variável ajustada à mão guarda o valor proposto pelo sistema, o valor final, a justificativa, o autor e o momento. O valor proposto nunca é sobrescrito, como a nota calculada nunca é apagada pelo ajuste do professor (D-43 do Alcance).

### RNP-18 · Desativação lógica, sempre
Funcionário, cargo, vínculo, lotação, tipo de ausência, tipo de documento e ação de formação com histórico **nunca** são removidos fisicamente. Desligamento é mudança de situação com data, não exclusão. Registros se ligam por UUID.

### RNP-19 · Auditoria obrigatória do módulo
Entram no **mínimo obrigatório** da auditoria, que nenhuma configuração desliga ([ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md)): criação e alteração de funcionário; concessão e revogação de papel do módulo; publicação de atribuição; registro, alteração e exclusão de ausência; registro de substituição e concessão de acesso ao substituto; leitura de documento sensível; alteração, fechamento e exportação de apuração; qualquer acesso a remuneração; publicação de observação de aula; conclusão de desligamento. Registro de ausência, substituição e apuração vão para a cadeia `permanente`; leitura de documento e de remuneração, para a cadeia `acesso`.

### RNP-20 · Dinheiro em centavos
Se a escola habilitar remuneração de referência ou adicional em valor, o campo é `bigint` em centavos. Nunca ponto flutuante. Mesma regra do módulo financeiro.

### RNP-21 · O módulo desligado não existe
Com o módulo desligado, as rotas respondem 404, o menu não aparece, nenhum aviso de RH é emitido e o Alcance se comporta exatamente como antes da ADR-0028. Ligar o módulo não altera nenhum dado pedagógico.

### RNP-22 · Uma instância, várias unidades
Escola com mais de um prédio ou turno é tratada por **lotação** dentro da mesma instância ([ADR-0008](../../arquitetura/adr/0008-instancia-por-escola.md)). Papéis de chefia e de coordenação são limitados por lotação, e todo relatório pode ser filtrado por ela.

### RNP-23 · Idioma e país não ficam no código
Todo texto visível passa pelo dicionário (`pt-BR` e `es`); chave ausente em `es` impede a compilação. Nome de cargo, nome de documento, tipo de vínculo e tipo de ausência são **cadastro**, não enumeração de código, justamente porque variam por país. O que é enumeração de código é o pequeno conjunto de comportamentos (por exemplo, os três desfechos de aula da RNP-08).

## 6. Requisitos não funcionais

| ID | Requisito |
| --- | --- |
| `RNFP-01` | Nenhuma tela do módulo abre em mais de 2 s com um quadro de 200 funcionários e 3 anos de histórico |
| `RNFP-02` | A verificação de conflito de uma atribuição completa de 40 docentes responde em menos de 1 s |
| `RNFP-03` | Acessibilidade WCAG 2.1 AA, alvo de toque de 44 × 44 px, cor nunca sozinha como significado — as mesmas regras do Alcance |
| `RNFP-04` | Uso em tablet pela secretaria e pela coordenação; a tela de substituição funciona em celular, porque é usada no corredor |
| `RNFP-05` | Toda escrita é transacional; gravação em lote é tudo ou nada |
| `RNFP-06` | Consultas sempre parametrizadas; nenhum SQL concatenado |
| `RNFP-07` | 100% de cobertura de teste nas rotinas de carga horária, conflito, hora-atividade, saldo de férias e apuração; 80% na camada de serviço do módulo |
| `RNFP-08` | Migrações apenas aditivas em relação às tabelas pedagógicas; nenhuma muda de significado |
| `RNFP-09` | Dado de funcionário desligado é retido pelo prazo configurado e depois **anonimizado**, preservando o indicador histórico sem a pessoa identificável |
| `RNFP-10` | Nenhum anexo servido por caminho direto; sempre por endpoint autenticado que confere papel e vínculo |
| `RNFP-11` | O módulo não aumenta o tempo de resposta de nenhuma rota pedagógica existente, medido antes e depois |
| `RNFP-12` | Toda tela nova gera captura em `docs/telas/<marco>/`, como manda o `CLAUDE.md` |

## 7. Telas

| Tela | Quem usa | Conteúdo |
| --- | --- | --- |
| **Quadro de pessoal** | Gestor, operador | Lista com busca e filtros, situação, carga, pendências |
| **Ficha do funcionário** | Gestor, operador | Abas: dados, vínculo e histórico, lotação, habilitação, carga atual, documentos, ausências, formação, desempenho (conforme papel) |
| **Atribuição do ano letivo** | Coordenação, gestor | Grade por docente e por turma, conflitos em destaque, painel de carga e hora-atividade, botão de publicar |
| **Grade pessoal** | Qualquer funcionário | A própria semana, com a carga somada |
| **Mapa de ausências** | Gestor, operador, coordenação | Mês com quem está fora e o efeito nas aulas |
| **Registro de ausência** | Operador | Tipo, período, documento, e a lista de aulas afetadas já resolvida na mesma tela |
| **Aulas sem professor (hoje)** | Coordenação | Fila do dia, candidatos a cobrir, desfecho em um toque — a tela mais usada do módulo |
| **Férias e recesso** | Gestor, operador | Calendário escolar, programação docente, escala administrativa, saldos |
| **Ponto do mês** | Operador, chefia | Espelho por funcionário, pendências, fechamento |
| **Conformidade documental** | Gestor, operador | Matriz funcionário × tipo de documento, com em dia, a vencer, vencido, ausente |
| **Formação continuada** | Coordenação, operador | Ações, participações, horas contra a meta |
| **Observação de aula** | Coordenação | Roteiro, rascunho, devolutiva, resposta do docente |
| **Admissão e desligamento** | Operador, gestor | Lista de verificação com pendências bloqueantes |
| **Apuração do mês** | Operador, gestor | Variáveis propostas, ajustes com justificativa, aprovação, exportação |
| **Painel de pessoal** | Gestor | Indicadores `RFP-IND-01` a `RFP-IND-08` |
| **Meu espaço** | Qualquer funcionário | Grade, ponto, férias, documentos, formação, substituições, devolutivas |
| **Configuração do módulo** | Gestor | Perfil de pessoal, catálogos, papéis, leiaute de exportação, auditoria |

## 8. Casos de teste obrigatórios

Os `CTP-01` a `CTP-10` são a base, e nenhum marco fecha sem eles verdes.

| ID | Caso | Resultado esperado |
| --- | --- | --- |
| `CTP-01` | Atribuir ao docente F01 duas disciplinas no mesmo horário | Recusado, com mensagem que nomeia a aula em conflito |
| `CTP-02` | Atribuir 30 hora-aula de 50 min a quem tem 20 h-relógio contratadas | Aviso com a diferença convertida; permitido com justificativa, que fica registrada |
| `CTP-03` | Atribuir a F01 carga que deixa a hora-atividade em 25% com mínimo de um terço | Aviso de hora-atividade abaixo do mínimo, com o valor configurado citado |
| `CTP-04` | Atribuir disciplina sem habilitação registrada | Aviso; ao seguir, a atribuição entra no indicador de habilitação |
| `CTP-05` | Publicar atribuição em que uma das linhas falha | Nada é gravado: nem `turma_disciplina`, nem item de grade |
| `CTP-06` | Registrar ausência de 3 dias de F01, que tem 7 aulas no período | 7 aulas afetadas listadas; nenhuma aula removida; 7 pendências de desfecho |
| `CTP-07` | Substituir uma aula por F02, que tem aula no mesmo horário | Recusado; se superado com papel `pessoal_gestor`, a justificativa fica em auditoria |
| `CTP-08` | Substituto F02 tenta abrir a avaliação da turma depois de cobrir a aula | **404**; ele só lança chamada e conteúdo daquela aula e daquela data |
| `CTP-09` | Ajustar a apuração de um mês já fechado | Recusado; o ajuste só é aceito como lançamento no mês aberto, com referência |
| `CTP-10` | Com o módulo desligado, chamar qualquer rota `/api/v1/pessoal/…` | **404**, sem vazar a existência do módulo |
| `CTP-11` | Professor sem papel do módulo abre a ficha de outro funcionário | **404** |
| `CTP-12` | `pessoal_operador` abre a remuneração de referência | **404**; o campo não vem na resposta da API, não é só escondido na tela |
| `CTP-13` | `pessoal_coordenacao` da lotação A consulta funcionário da lotação B | **404** |
| `CTP-14` | Concluir desligamento de docente com fechamento de período pendente | Bloqueado, com a lista dos períodos pendentes |
| `CTP-15` | Desligar funcionário que lançou avaliações | Situação muda; nenhuma avaliação, chamada ou registro de auditoria é alterado |
| `CTP-16` | Programar férias docente sobre dia letivo | Aviso; sobre período de fechamento, aviso forte |
| `CTP-17` | Documento com validade vencendo dentro da antecedência configurada | Aparece como "a vencer" no painel e gera alerta ao RH e ao funcionário |
| `CTP-18` | Ler documento sensível de F01 | Registro na cadeia `acesso` da auditoria, com usuário, dispositivo e momento |
| `CTP-19` | Tentar gravar diagnóstico no registro de ausência | Não existe campo; a API recusa campo não previsto |
| `CTP-20` | Exportar apuração sem aprovação do gestor | Recusado |
| `CTP-21` | Fechar a apuração e conferir o espelho do funcionário | Espelho igual ao exportado, com o valor proposto e o ajustado visíveis |
| `CTP-22` | Interface em `es` com chave de dicionário faltando | A compilação falha |
| `CTP-23` | Rota pedagógica qualquer, com o módulo ligado e desligado | Mesmo tempo de resposta, dentro da margem medida (`RNFP-11`) |
| `CTP-24` | `grep` por importação do pacote `pessoal` em pacote pedagógico | Nenhum resultado; o teste de arquitetura falha se houver |
| `CTP-25` | Aula marcada como "não dada" por ausência | Entra em `RFP-IND-02`; a frequência do aluno não muda |

## 9. Rastreabilidade

Ao implementar, cada requisito deste documento entra em `docs/rastreabilidade.md` com tela, endpoint, teste e situação, no formato já usado pelo Alcance. Nenhum requisito é considerado pronto sem a linha correspondente.

## 10. O que esta especificação **não** decide

Os itens abaixo estão em [decisoes-pendentes.md](../04-projeto/decisoes-pendentes.md) e **não devem ser implementados por suposição**: ordem no portfólio (`P-02`), países (`P-03`), apontamento de ponto do docente (`P-05`), remuneração no cadastro (`P-06`), integração com a folha (`P-07`), dado pedagógico no desempenho (`P-08`), guarda de certidão (`P-09`), registro disciplinar (`P-10`), banco de horas (`P-11`), e os valores padrão do perfil de pessoal (`P-12`).
