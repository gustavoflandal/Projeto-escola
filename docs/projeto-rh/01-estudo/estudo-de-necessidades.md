# Estudo de necessidades — gestão de pessoal de uma escola

> Derivado de: pedido do responsável em 2026-12-05; [Especificação do Alcance](../../projeto-alcance/Especificacao-Sistema-Alcance.md); [modelo de dados](../../arquitetura/modelo-de-dados.md); [ADR-0014](../../arquitetura/adr/0014-organizacao-da-turma.md), [ADR-0015](../../arquitetura/adr/0015-aula-e-grade-horaria.md) e [ADR-0016](../../arquitetura/adr/0016-contraturno.md); [estudo de necessidades financeiras](../../projeto-financeiro/02-estudos/estudo-necessidades-financeiras-administrativas.md).

## 1. O problema

A escola que motivou o Alcance controlava a vida pedagógica de uma turma numa planilha. A vida do **pessoal** está no mesmo estágio, e em geral pior: espalhada entre uma pasta de papel por funcionário na secretaria, uma planilha de atribuição de aulas refeita a cada ano, um caderno de ponto, mensagens de WhatsApp avisando que o professor não vem hoje e a memória da coordenadora.

As consequências são conhecidas em qualquer escola pequena ou média:

| Sintoma | Custo |
| --- | --- |
| A falta do professor é descoberta no horário da primeira aula | A turma fica sem aula ou com um "coringa" sem conteúdo; a aula não dada não é registrada em lugar nenhum |
| A atribuição de aulas é feita em planilha, no olho | Professor com dois compromissos no mesmo horário, carga horária acima do contrato, hora-atividade abaixo do mínimo legal |
| Documento funcional vence sem ninguém perceber | Risco em fiscalização e em sinistro: atestado de saúde ocupacional, certidão de antecedentes, treinamento de primeiros socorros |
| A formação continuada não é somada | A escola não sabe quantas horas cada professor fez no ano, e perde o argumento na avaliação externa e na negociação de mensalidade |
| As variáveis do mês vão para a contabilidade à mão | Falta, atraso, aula substituída e hora extra viram e-mail e retrabalho, com erro de folha e passivo trabalhista |
| O desligamento não tem roteiro | Professor sai com período aberto, diário sem fechar, usuário ativo no sistema e material não devolvido |

O Alcance tem uma vantagem que **nenhum sistema de RH genérico tem**: ele já sabe quais aulas existiam, quem deveria dá-las e quais foram dadas. Isso vem de três decisões já tomadas:

- a **aula** é a unidade de registro, e existe uma grade horária semanal versionada ([ADR-0015](../../arquitetura/adr/0015-aula-e-grade-horaria.md));
- quem leciona cada disciplina de cada turma está em `turma_disciplina.professor_id`, e o regente, em `turma.regente_id` ([ADR-0014](../../arquitetura/adr/0014-organizacao-da-turma.md));
- a chamada e o conteúdo diário dizem se a aula aconteceu e o que foi dado.

Cruzar isso com a ausência do professor produz dois números que a escola hoje não tem: **aula não dada por ausência de professor** e **cobertura da substituição**. É a razão de o RH ser um módulo do Alcance, e não um produto comprado à parte.

## 2. Por que "gestão de pessoal de escola" não é RH genérico

Um sistema de RH de mercado cuida de admissão, ponto, férias e folha. Uma escola tem sete particularidades que nenhum deles trata bem:

1. **A unidade de trabalho do professor é a aula, não a hora.** A carga é contada em **hora-aula** (de 45, 50 ou 60 minutos) e convertida em hora-relógio para o contrato. Quem atribui aulas trabalha com a grade, não com o relógio de ponto.
2. **Parte da jornada é, por lei, fora de sala.** No Brasil, a Lei 11.738/2008 (piso do magistério) reserva **no máximo dois terços da jornada para a interação com os alunos** — ou seja, pelo menos um terço para planejamento, reunião e correção (hora-atividade, HTPC, hora de permanência) **(confirmar** com a escola e a convenção coletiva, [Q-04](../04-projeto/questionario-escola-pessoal.md)**)**. Atribuir aulas sem respeitar esse terço é irregular, e nenhuma planilha avisa.
3. **O professor precisa ser habilitado na disciplina que leciona.** A LDB (Lei 9.394/96, art. 62) exige formação específica **(confirmar)**. Logo, a atribuição não é só "quem está livre", e sim "quem é habilitado e está livre". O sistema precisa conhecer a habilitação de cada professor por disciplina.
4. **A ausência de um professor tem efeito imediato sobre um menor de idade.** Não existe "o trabalho fica para amanhã": a turma está no pátio. A substituição é um processo de minutos, com regras próprias (quem pode cobrir, se o conteúdo avança ou não, se a aula conta como dada).
5. **As férias são presas ao calendário escolar.** O docente tira férias em janeiro e no recesso de julho, em bloco e coletivamente; o pessoal administrativo e os serviços gerais se revezam justamente nesses períodos, porque a escola precisa ficar aberta para matrícula e limpeza. É o inverso da lógica de uma empresa.
6. **O quadro é heterogêneo em vínculo.** Na mesma escola convivem professor CLT, coordenador CLT, instrutor de contraturno autônomo ou PJ ([ADR-0016](../../arquitetura/adr/0016-contraturno.md)), estagiário, monitor, serviços gerais terceirizados e, na rede pública, estatutário e contrato temporário. Cada um tem jornada, documento e regra diferentes.
7. **Trabalhar com criança impõe conformidade própria.** Certidão de antecedentes criminais exigida por boa parte das redes e mantenedoras, e treinamento de primeiros socorros obrigatório para professores e funcionários pela Lei 13.722/2018, a "Lei Lucas" **(confirmar)**. São documentos com validade, e a escola precisa de alerta antes do vencimento, não depois.

## 3. As treze necessidades

Cada necessidade virou um subdomínio de requisitos na [especificação](../02-especificacao/especificacao-modulo-rh.md).

### N1 · Saber quem trabalha na escola — `CAD`
Um cadastro funcional único: pessoa, cargo, vínculo, jornada contratada, lotação (unidade, turno, setor), data de admissão, situação (ativo, afastado, desligado) e histórico. Hoje o Alcance só conhece **quem tem login** (`usuario`, com perfil professor, coordenação ou administrador). A cozinheira, o porteiro e o motorista da van não existem no sistema — e são pessoal da escola.

### N2 · Atribuir aulas sem conflito e sem irregularidade — `ATR`
Montar, para o ano letivo, quem leciona o que, em qual turma e em qual horário, respeitando habilitação, carga contratada, o terço de hora-atividade, o limite de turnos seguidos e a preferência do professor. O sistema deve **recusar** o impossível (mesmo professor em duas salas no mesmo horário) e **avisar** o indesejável (carga acima do contrato, hora-atividade abaixo do mínimo). A atribuição alimenta `turma_disciplina` e a `grade_horaria` que o Alcance já usa.

### N3 · Registrar jornada e presença do funcionário — `PON`
Escala semanal por funcionário, registro de entrada e saída (ou apontamento simplificado por aula, para o docente), atraso, saída antecipada, hora extra e banco de horas. Para o professor, a referência natural é a aula: se a aula foi dada, a hora foi cumprida. Para o administrativo, é o relógio.

### N4 · Tratar afastamento, licença e falta — `AFA`
Atestado médico, licença-maternidade e paternidade, licença para estudo, luto, casamento, doação de sangue, falta abonada e falta injustificada. Cada um com período, documento comprobatório, efeito na folha e efeito na atribuição. **Nenhum diagnóstico é guardado** ([segurança e LGPD](../03-arquitetura/seguranca-e-lgpd.md)).

### N5 · Programar férias e recesso — `AFA`
Período aquisitivo e concessivo, programação coletiva do docente no calendário escolar, escala do administrativo no recesso, saldo de dias e aviso de período vencendo. O sistema deve mostrar o calendário escolar e a escala na mesma tela: é o que a direção precisa para decidir.

### N6 · Resolver a aula sem professor — `SUB`
Dada uma ausência, o sistema lista quem pode cobrir (habilitado, livre naquele horário, dentro do limite de carga), registra a substituição, informa a coordenação e marca como a aula ficou: **dada por substituto com conteúdo**, **dada como atividade dirigida** ou **não dada**. É a função que liga o RH ao registro pedagógico, e a que gera o indicador mais valioso da escola.

### N7 · Guardar documento funcional com validade — `DOC`
Diploma e habilitação por disciplina, registro profissional quando aplicável, atestado de saúde ocupacional, certidão de antecedentes, comprovante de treinamento de primeiros socorros, carteira de vacinação quando a rede exige, contrato e aditivos. Cada item com validade e **alerta antes de vencer**.

### N8 · Somar a formação continuada — `FOR`
Reuniões pedagógicas, HTPC, cursos internos e externos, certificados, carga horária por ano e meta anual por cargo. A escola precisa do total por professor e do total da escola, para a avaliação externa e para a conversa com as famílias.

### N9 · Acompanhar desempenho e desenvolvimento — `DES`
Observação de aula com roteiro, devolutiva da coordenação, plano de desenvolvimento individual, metas e registro de reconhecimento. **Com um limite explícito:** nenhuma avaliação de professor é calculada automaticamente a partir da nota dos alunos ([RNP-14](../02-especificacao/especificacao-modulo-rh.md#rnp-14--o-desempenho-do-professor-não-é-calculado-pela-nota-do-aluno) e [P-08](../04-projeto/decisoes-pendentes.md#p-08--dado-pedagógico-na-avaliação-do-professor)).

### N10 · Contratar e desligar com roteiro — `REC`
Vaga, candidatos, etapas (análise, entrevista, aula-teste), admissão com lista de verificação (documentos, criação de usuário com o perfil certo, atribuição de aulas, entrega de material) e desligamento com lista de verificação inversa: reatribuir aulas, fechar período pendente, desativar o usuário, recolher material, guardar o que a lei manda guardar.

### N11 · Entregar as variáveis do mês para a folha — `APU`
Fechar o mês com faltas, atrasos, horas extras, aulas substituídas, afastamentos e adicionais, conferir com a direção e **exportar**. O módulo **não calcula salário**: entrega números conferidos a quem faz a folha ([fronteira](fronteira-rh-financeiro-folha.md)).

### N12 · Ver os indicadores de pessoal — `IND`
Absenteísmo docente, aula não dada por ausência, cobertura da substituição, rotatividade, proporção de professores habilitados, horas de formação por professor, documentos a vencer e distribuição da carga horária. A escola decide com isso; hoje decide sem.

### N13 · Dar autonomia ao funcionário — `AUT`
Cada um consulta a própria carga horária, o próprio ponto, o saldo de férias, os próprios documentos e certificados, e solicita férias ou abono sem passar pela secretaria. Reduz o trabalho do RH, que é a pessoa mais sobrecarregada de uma escola pequena.

## 4. Personas

| Persona | Quem é | O que precisa | Dor de hoje |
| --- | --- | --- | --- |
| **Secretária escolar / RH** | Acumula matrícula, documentos e pessoal; em escola pequena é uma pessoa só | Cadastro, documento, atestado, férias, fechamento do mês | Faz tudo duas vezes: na pasta de papel e na planilha que manda para a contabilidade |
| **Direção / mantenedora** | Responde pelo custo e pelo risco | Quadro completo, carga horária, indicadores, conformidade | Descobre o problema quando já é multa, processo ou turma sem aula |
| **Coordenação pedagógica** | Monta a grade e resolve o dia | Atribuição, substituição, formação, observação de aula | Resolve a ausência por WhatsApp, sem registro do que ficou sem ser dado |
| **Professor** | O maior grupo do quadro | Ver a própria carga e o próprio ponto, justificar falta, pedir férias, registrar certificado | Pede tudo por mensagem e não sabe o próprio saldo |
| **Instrutor de contraturno** | Autônomo ou PJ, vem duas vezes por semana ([ADR-0016](../../arquitetura/adr/0016-contraturno.md)) | Contrato, encontros realizados, documento em dia | Hoje está fora de qualquer controle de pessoal |
| **Contabilidade / escritório de folha** | Externo à escola na maioria dos casos | As variáveis do mês num arquivo confiável e no prazo | Recebe planilha com formato diferente a cada mês |

## 5. Jornadas que o módulo precisa resolver

### J1 · "O professor de matemática não vem hoje" (7h10)
A secretaria recebe o aviso → registra a ausência com o motivo e o período → o sistema mostra as **aulas afetadas do dia**, com turma e horário → para cada aula, lista quem pode cobrir (habilitado na disciplina, livre no horário, com carga disponível) → a coordenação escolhe, ou marca como atividade dirigida, ou marca como não dada → o substituto é avisado → o registro fica ligado à `aula`, e a chamada do dia sai no nome de quem efetivamente deu a aula → o indicador do mês já conta essa aula.

### J2 · "Vamos montar a grade de 2027" (novembro)
A coordenação abre a atribuição do ano letivo → o sistema traz o quadro atual, a carga contratada e a habilitação de cada professor → a coordenação atribui disciplinas e turmas → o sistema recusa conflito de horário e avisa carga acima do contrato e hora-atividade abaixo do terço → fechada a atribuição, ela gera `turma_disciplina` e a grade horária do Alcance → cada professor recebe a própria carga para conferir.

### J3 · "Chegou atestado de cinco dias" (qualquer dia)
O professor anexa o atestado no autoatendimento → a secretaria confere e classifica (afastamento com atestado, cinco dias, sem registro de diagnóstico) → o sistema marca as aulas afetadas e abre a substituição de cada uma → o afastamento entra na apuração do mês com o efeito definido na configuração → o documento fica guardado com acesso restrito e registro em auditoria.

### J4 · "A escola vai ser fiscalizada" (sem aviso)
A direção abre o painel de conformidade → vê, por funcionário, quais documentos estão em dia, a vencer e vencidos → exporta o relatório com marca de confidencialidade → o que falta tem responsável e prazo.

### J5 · "Fechamento do mês" (dia 25)
O RH abre a apuração → o sistema propõe as variáveis a partir do ponto, dos afastamentos e das substituições → o RH ajusta o que precisa, com justificativa → a direção aprova → o arquivo é exportado para a contabilidade, e o mês fica **fechado e imutável**, como o fechamento do período pedagógico (RN-05 do Alcance).

### J6 · "A professora pediu demissão" (fim do bimestre)
O RH abre o desligamento → o sistema lista as pendências: três períodos sem fechar, duas turmas a reatribuir, um notebook a devolver, usuário a desativar → a coordenação reatribui as aulas → o fechamento pendente é concluído ou transferido → o usuário é desativado, **sem apagar** nada do que ela registrou ([ADR-0005](../../arquitetura/adr/0005-desativacao-logica-e-auditoria.md)) → o histórico funcional fica guardado pelo prazo legal.

## 6. O que fica fora do escopo, e por quê

| Fora | Por quê |
| --- | --- |
| **Cálculo de folha de pagamento** (salário, encargo, INSS, FGTS, IRRF, 13º, férias em dinheiro, rescisão) | Outro domínio, outra legislação, outra responsabilidade. Erro aqui é passivo trabalhista. A escola já paga um escritório que faz isso. Ver [fronteira](fronteira-rh-financeiro-folha.md) |
| **eSocial, CAGED, RAIS, DIRF e guias** | Obrigação acessória com versionamento próprio e penalidade. Quem faz a folha transmite |
| **Ponto eletrônico homologado (REP)** | Equipamento e portaria própria (Portaria 671/2021) **(confirmar)**. O módulo registra apontamento gerencial; se a escola precisa de REP, importa o arquivo do relógio |
| **Contabilidade e provisão de passivo** | Domínio do contador |
| **Gestão de terceirizados como empregados** | Limpeza e segurança terceirizadas entram como **contrato de prestador**, só para controle de acesso e documento, nunca como vínculo empregatício |
| **Processo disciplinar e sindicância** | Decisão do responsável ([P-10](../04-projeto/decisoes-pendentes.md#p-10--registro-disciplinar-do-funcionário)). Guardar advertência num sistema exige regra de retenção e acesso que merece ADR própria |
| **Pesquisa de clima e engajamento** | Baixo valor na primeira entrega para escola pequena; reavaliar depois |
| **Treinamento a distância (LMS)** | O módulo registra a formação feita; não a ministra |

## 7. Relação com os outros módulos

| Módulo | Relação |
| --- | --- |
| **Alcance (núcleo pedagógico)** | O RH **lê** `usuario`, `turma`, `turma_disciplina`, `disciplina`, `ano_letivo`, `periodo`, `grade_horaria`, `aula` e `dia_letivo`; e **escreve** a atribuição que gera `turma_disciplina` e a grade. Nenhum pacote pedagógico importa o pacote `pessoal` |
| **Módulo financeiro** ([ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md)) | O financeiro cuida do dinheiro que **entra** (mensalidade); o RH cuida do pessoal que gera o custo que **sai**, sem calculá-lo. O ponto de encontro é o desconto de funcionário, que o financeiro já prevê, e que passa a ter fonte confiável: o vínculo ativo no RH |
| **Alcance Comunica** ([ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md)) | Reaproveita o canal para avisar o substituto e confirmar escala. A família **nunca** vê dado de RH |
| **Contraturno** ([ADR-0016](../../arquitetura/adr/0016-contraturno.md)) | O perfil `instrutor` ganha cadastro funcional, contrato e controle de documento |

## 8. Referência de mercado

O [benchmark da ClipEscola](../../produto/benchmark-clipescola.md) e o [estudo de paridade](../../projeto-financeiro/02-estudos/estudo-paridade-clipescola.md) mostram que as plataformas escolares brasileiras cobrem pedagógico, comunicação e financeiro, e **tratam o RH de forma rasa ou não tratam**, empurrando a escola para um sistema de RH genérico ou para a planilha. Quem cobre RH de verdade são sistemas de gestão empresarial, que não conhecem aula, hora-atividade, habilitação nem substituição.

A lacuna é justamente o que esta documentação descreve. A plataforma única, decidida em 2026-11-24, ganha um argumento difícil de copiar: **a escola deixa de ter uma planilha de atribuição**.

> Levantamento de concorrentes função a função ainda não foi feito para o RH. Fica como tarefa antes do MP1, no mesmo formato do [benchmark da ClipEscola](../../produto/benchmark-clipescola.md).
