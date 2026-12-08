# Decisões — pendentes e registradas

Perguntas que a especificação não responde, ou responde de forma ambígua, e que afetam a implementação. **Não implemente uma suposição sobre um item aberto sem registrá-la aqui.**

Ao decidir um item: preencha "Decisão" (com data e origem), mude a situação para 🟢 e, se a decisão for arquitetural, crie uma ADR.

| Situação | Significado |
| --- | --- |
| 🔴 Bloqueante | Impede uma história da Fase 1 de começar ou terminar |
| 🟡 Aberta | Precisa de resposta antes do marco indicado |
| 🟢 Decidida | Resolvida; mantida como histórico |
| ⚪ Revertida | Substituída por decisão posterior, indicada no item; mantida como histórico |
| 🔧 Técnica | Não depende do usuário; resolvida pela equipe (agente `arquiteto`) durante a implementação e registrada em ADR ou no modelo de dados |

## Resumo

| ID | Tema | Situação |
| --- | --- | --- |
| D-01 | Denominador da nota | 🟢 Configurável, padrão planilha (ADR-0009) |
| D-02 | Alunos com células vazias | 🟢 Resolvida pela análise da planilha |
| D-03 | Modalidade por notas e mista | ⚪ Revertida pela D-39 (entra na Fase 1) |
| D-04 | Análise na Fase 1 | 🟢 Alertas + G3 + G6 |
| D-05 | Faltas no boletim | 🟢 F + FJ juntas |
| D-06 | Média anual: exata ou arredondada | 🟢 Configurável (ADR-0009) |
| D-07 | Cadastro de responsáveis | 🟢 Já na Fase 1 |
| D-08 | Modelo de implantação | 🟢 Instância por escola (ADR-0008) |
| D-09 | Totais de faltas da migração | 🟢 São o total anual |
| D-10 | Lacunas do modelo de dados | 🔧 Técnica, sem decisão do usuário |
| D-11 | Planilha no Git | 🟢 Fora do Git |
| D-12 | Linguagem do backend | 🟢 Go (ADR-0001) |
| D-13 | Hospedagem de produção | 🟢 A critério do cliente; entrega em Docker |
| D-14 | Repositório remoto | 🟢 Gitea local configurado |
| D-15 | Bloco sem nenhuma marcação | 🟢 Nota nula "—" |
| D-16 | Especialistas na Fase 1 | 🟢 Avaliam no sistema |
| D-17 | Envio de e-mail | 🟢 SMTP genérico |
| D-18 | Chamadas de 2026 sem registro | 🟢 "Sem registro histórico" |
| D-19 | Turma desativada | 🟢 Somente leitura (exceto administração) |
| D-20 | Observações do aluno para o professor especialista | 🟢 Pode ver |
| D-21 | Retenção da trilha de auditoria (LGPD) | 🟡 Antes da produção (M6) |
| D-22 | Paginação de listas longas | 🟢 25 por página (ADR-0013) |
| D-23 | Turmas com um professor por disciplina | 🟢 Organização por turma (ADR-0014) |
| D-24 | Como o sistema sabe as aulas do dia (turmas por disciplina) | 🟢 Grade horária semanal (ADR-0015) |
| D-25 | Aula extra fora da grade horária (reposição) | 🟢 Configurável por escola, desligada por padrão |
| D-26 | Contraturno: alunos de turmas diferentes na mesma atividade? | 🟢 Sim, a atividade tem lista própria (ADR-0016) |
| D-27 | Contraturno: quem participa de cada atividade | 🟢 Matrícula no contraturno + atividades para todos ou só inscritos (ADR-0016) |
| D-28 | Contraturno: o que se registra em cada encontro | 🟢 Presença, atividade realizada e observação por aluno |
| D-29 | Contraturno: horário das atividades | 🟢 Fixo na semana (ADR-0016) |
| D-30 | Contraturno: instrutores de fora entram no sistema? | 🟢 Perfil próprio `instrutor` (ADR-0016) |
| D-31 | Contraturno: gestão, frequência, cobrança e prazo | 🟢 Só a coordenação; frequência separada; cobrança no Lastro; marco M3b |
| D-32 | Contraturno: dias de funcionamento, quem vê presença e observações | 🟢 Decidida em 2026-10-27 |
| D-33 | Corpo de texto em 16 px no tablet (hoje 15 px) | 🟡 Exige alterar o manual visual |
| D-34 | Matrículas do contraturno: seletor de aluno em vez de ID digitado | 🟡 Exige mudança na API |
| D-35 | Marcação visual de campo obrigatório lida por leitor de tela | 🟡 Altera o nome acessível dos campos e testes |
| D-36 | Gráfico de evolução (performance) acessível no tablet | 🟡 Pede redesenho (tabela alternativa, foco por teclado) |
| D-37 | Todo objetivo nasce de um conteúdo (tabela de conteúdos na tela de Objetivos) | ⚪ Substituída pela D-177 |
| D-38 | Landing page pública do Alcance | 🟢 syncrofin.com.br/alcance, repositório próprio |
| D-39 | Modalidade por notas (provas) antes do ano letivo de 2027 | 🟢 Sim, na Fase 1 (reverte a D-03) |
| D-40 | Brasil e Mercosul: espanhol e regras escolares configuráveis | 🟢 Na Fase 1, até o início de 2027 ([ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md)) |
| D-41 | Regras diferentes por série no mesmo ano (série estruturada na turma) | 🟢 Sim: ajustes do perfil por faixa de séries ([ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md) item 1b) |
| D-42 | Aprovação compara a nota exibida ou a exata | 🟢 Opção do perfil; padrão: nota exibida |
| D-43 | Nota final ajustada pelo professor (Mendoza) | 🟢 Opção do perfil, desligada por padrão ([ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md) item 5b) |
| D-44 | Aluno promovido devendo disciplina | 🟢 Opção do perfil: não permitir (padrão), só registrar ou acompanhar |
| D-45 | Informe descritivo por aluno no boletim | 🟢 Opção do perfil: desligado (padrão), por período ou no fim do ano |
| D-46 | Motor de auditoria configurável por tela e ação, com integridade | 🟢 Aprovado, com mínimo obrigatório ([ADR-0018](../arquitetura/adr/0018-motor-de-auditoria.md), marco M7b) |
| D-47 a D-51 | Números do painel de performance: situação do aluno, período aberto, média do aluno, frequência da turma, card de recuperação | 🟢 Recomendações aprovadas; correção antes do M7b ([diagnóstico](../qualidade/revisoes/2026-11-13-painel-performance-numeros.md)) |
| D-52 a D-58 | Perguntas do M7b: quem vê e exporta a auditoria, acessos ligados na instalação, retenção, itens do mínimo, tentativas negadas, anexos | 🟢 Provisórios aprovados |
| D-59 a D-62 | Perguntas do M8: último período sem nota, série sem reprovação, ajuste fora da regra, ajuste sem nota calculada | 🟢 D-59: sai a opção "último período"; D-60 a D-62: recomendações aprovadas ([contrato do M8](../arquitetura/marcos/m8-perfil-de-avaliacao.md#16-perguntas-ao-responsável)) |
| D-63 | Precisão da nota exata na média anual (períodos com muitos objetivos) | 🟢 Média pela fração exata, arredondada só no fim |
| D-64 | Alerta "frequência em risco" com exatamente 80% | 🟢 B (2026-11-15): alerta só abaixo de 80%; 80,0% não entra |
| D-65 | Quem vê a justificativa do ajuste da nota final | 🟢 B (2026-11-15): no quadro, só o professor da disciplina e a coordenação (e a administração); o boletim mostra à família |
| D-66 | Ajuste da nota final em ano letivo já encerrado | 🟢 A (2026-11-15): permitido enquanto o último período estiver aberto; sem mudança de código |
| D-67 | Média da disciplina na turma no painel: a partir da nota exibida ou da exata | 🟢 B (2026-11-15): média das notas exibidas, igual à conta feita no quadro |
| D-68 | Justificativa do ajuste da nota final no boletim, para o professor de outra disciplina | 🟢 B (2026-11-15): na tela do boletim, só quem vê o texto no quadro; o boletim impresso continua com o texto |
| D-69 | Frequência da turma por disciplina: falta por aula ou por dia | 🟢 A (2026-11-15): falta por aula; aplicada com a D-71 |
| D-70 | Limiar do alerta "frequência em risco" e a frequência mínima do perfil | ⏳ Adiada para o M11 (2026-11-15); provisório: 80% fixo |
| D-71 | Frequência com a falta contada por aula: sobre os dias letivos ou sobre as aulas dadas | 🟢 A (2026-11-15): sobre as aulas dadas; aplicada (quadro, boletim, resultado, painel e alerta) |
| D-72 | Faltas e frequência por disciplina ou do aluno no dia | 🟢 B (2026-11-15): por disciplina; implementação no [M8b](../arquitetura/marcos/m8b-frequencia-por-disciplina.md) |
| D-73 | A frequência de um período fechado deve congelar com a nota | 🟢 B (2026-11-15): congela no fechamento; implementação no M8b |
| D-74 | Limite de 5 alertas de frequência em risco no painel | 🟢 A (2026-11-15): do mais em risco para o menos, com o limite; implementação no M8b |
| D-75 | Reprovação por frequência: total do aluno ou por disciplina | 🟢 A (2026-11-15): frequência total (LDB, art. 24, VI); implementação no M8b |
| D-76 | Turma com regente: quando congela a frequência do período | 🟢 A (2026-11-15): quando a última disciplina do período fecha; já implementado no M8b |
| D-77 | Aviso ao corrigir chamada de período fechado | 🟢 B (2026-11-15): sem aviso; já é o comportamento do M8b |
| D-78 | Frequência por disciplina no boletim da família | 🟢 A (2026-11-15): mostra, com a frase sobre a frequência total; já implementado no M8b |
| D-79 | Alerta "frequência em risco": nome do aluno no texto e corte em 5 alertas | 🟢 C (2026-11-15): nome do aluno no alerta e aviso "e mais N alunos" quando o corte esconder alguém |
| D-80 | Formato de número e data no alerta e no boletim impresso (ponto decimal, data em ISO) | 🔧 Dívida técnica, do M10 (formato por local); anterior ao M8b |
| D-81 | Aluno que falta no dia da prova: a falta vale zero ou fica fora da média (padrão) | 🟢 Fica fora da média (2026-11-15): a prova faltada não entra na média; o professor marca "ausente"; cada prova pode configurar "a falta vale zero" |
| D-82 | Recuperação por média (aritmética e com teto), além da substitutiva e da paralela; recuperação sem média e falta na recuperação | 🟢 B (2026-11-15): as quatro formas (substitutiva, paralela, média aritmética e média com teto configurável); sem média, a recuperação não cria nota; faltar à recuperação nunca piora a nota |
| D-83 | Recuperação na disciplina mista (bimestre inteiro ou só as provas) e exame na disciplina por objetivos | 🟢 A (2026-11-15): na mista, a recuperação substitui o bimestre inteiro; o exame final vale nas três modalidades |
| D-84 | Nota final e aprovação depois do exame final; exame com falta acima do limite e depois de reabertura | 🟢 A (2026-11-15): a nota do exame substitui a final e aprova com a mesma nota do ano (C e D como opções do perfil); o exame não corrige falta; a reabertura não anula o exame |
| D-85 | Promovido com pendência: limite de disciplinas, falta, "acompanhar no ano seguinte" | 🟢 A (2026-11-15): limite configurável (padrão 2), só por nota; "acompanhar no ano seguinte" depois da rematrícula (Fase 2) |
| D-86 | Informe descritivo: por disciplina ou geral, e quem vê | 🟢 A (2026-11-15): um informe por aluno × disciplina, escrito por quem ensina; o professor de outra disciplina não vê na tela |
| D-87 | Quem escolhe a modalidade (objetivos, notas ou mista) de cada disciplina | 🟢 A (2026-11-15): administração e coordenação; o professor só vê |
| D-88 | Fechar o bimestre por notas exige nota ou "ausente" de todo aluno em cada prova aplicada; e o aluno que entrou na turma depois da prova | 🟢 A (2026-11-15): exige nota, "ausente" ou "dispensado" em toda prova aplicada; o aluno que chegou depois é dispensado à mão |
| D-89 | Disciplina mista numa escala de faixas (1 a 5): combinar os percentuais ou as notas | 🟢 A (2026-11-15): combinar os percentuais e aplicar a tabela uma vez só (ADR-0017) |
| D-90 | O alerta "dias letivos sem chamada" conta o dia de hoje e usa o fuso do banco | 🔧 Dívida técnica, do M10 (fuso e local da escola); anterior ao M9 |
| D-91 | Banco de trabalho e massa de dados para validar comportamento e telas | 🟢 (2026-11-19): um só banco de trabalho (`alcance_demo`), sem backup enquanto os dados forem fictícios; seed de **escola média** (1º ao 9º, 2 turmas por série, 28 alunos, ano inteiro), junto com a demonstração atual, e as capturas rodam sobre ele. **Implementado** em `ferramentas/demo/volume.go` (turmas 1ºD a 9ºE, 504 alunos) |
| D-92 | O Lastro continua neste repositório ou ganha um próprio? | ⚪ Revertida pela D-99 (2026-11-25): a documentação voltou para este repositório, em `docs/projeto-financeiro/` ([ADR-0027](../arquitetura/adr/0027-financeiro-modulo-do-alcance.md)) |
| D-93 | A recuperação por média ou o exame da opção C podem baixar a nota do aluno? | 🟢 A (2026-11-20): nunca baixam; no exame C sem aprovação, a nota final continua a média do ano |
| D-94 | Na disciplina avaliada só por objetivos, a recuperação pode ser uma prova? | 🟢 A (2026-11-20): não; ali a recuperação é reavaliar os objetivos, e a prova de recuperação vale só em notas e mista |
| D-95 | Quem pode fazer a recuperação do período? | 🟢 (2026-11-20): opção do perfil, `todos` (padrão) ou `abaixo_da_aprovacao`; fora dela, 422 `RECUPERACAO_NAO_APLICAVEL` |
| D-96 | Aprovação pelo conselho de classe | 🟢 (2026-11-20): situação própria, registrada depois do exame, com justificativa e auditoria, sem mudar a nota; entra no M9c |
| D-97 | Média do ano na opção C do exame (média com o exame) | 🟢 (2026-11-20): segue o critério da média anual do perfil (`nota_exata`, padrão, ou `nota_arredondada`) |
| D-98 | Opções extras da recuperação e do exame no M9b | 🟢 (2026-11-20): teto também na substitutiva; pesos inteiros na média e no exame C; nota própria também na opção A. Cinco regras ficam para o M11 |
| D-99 | O financeiro é produto separado ou módulo do Alcance? | 🟢 (2026-11-25): **módulo do Alcance**, compartilhando repositório, banco, binário e implantação; nome "Lastro" descontinuado ([ADR-0027](../arquitetura/adr/0027-financeiro-modulo-do-alcance.md)) |
| D-100 | Navegação por módulos e composição da interface | 🟢 (2026-12-05): três níveis de navegação, registro de módulos, autoatendimento na área da pessoa, nenhum menu por `hover`, composição "o diário, não o painel" ([ADR-0030](../arquitetura/adr/0030-navegacao-por-modulos.md), marco M23) |
| D-101 | Ciclo do toque na chamada: primeiro toque é presença ou falta? | 🟢 (2026-12-07): o primeiro toque confirma presença; só o segundo alterna para falta. Reverte a regra original do M2 |
| D-177 | Objetivo nasce dentro do conteúdo; vínculo obrigatório | 🟢 (2026-12-07): o editor de conteúdo é o ponto principal de criação de objetivos; substitui a D-37 |
| D-178 | Conteúdo aplicado: campo `aplicado`, bloqueio de edição, pendências e alertas | 🟢 (2026-12-07): conteúdo tem estado `aplicado`; conteúdo aplicado fica somente leitura; objetivo avaliado fica inacessível para edição e exclusão |
| D-179 | Permissões de gestão de turma: calendário, alunos e responsáveis só para administração e coordenação | 🟢 (2026-12-08): professor (mesmo regente) apenas visualiza; administrador e coordenação editam |
| D-180 | Eventos de turma (passeios, excursões) em tela separada | 🟡 Conceito registrado; tela própria, coordenação cadastra |

---

## Do produto pedagógico (Alcance)

### D-01 · Denominador da nota (RN-04) 🟢
A especificação propunha dividir só pelos objetivos avaliados, mas a professora prefere o critério da planilha (dividir pelo total cadastrado).
**Decisão (2026-10-26, entrevista):** parâmetro da escola `criterio_denominador` ∈ {`cadastrados`, `avaliados`}, com padrão **`cadastrados`**. O `NAV` continua visível na grade. Ver [ADR-0009](../arquitetura/adr/0009-criterios-de-calculo-configuraveis.md), que substitui a ADR-0003.

### D-02 · Alunos com células vazias 🟢
**Decisão (2026-10-26, análise):** com o critério `cadastrados`, a migração reproduz a planilha. A10 em Matemática no 1º bimestre (nenhuma marcação) vira "—" e vai para o relatório de inconsistências, para confirmação da professora. Detalhes em [analise-planilha-2026.md](../migracao/analise-planilha-2026.md#4-d-02-resolvida-alunos-com-células-vazias).

### D-03 · Modalidade por notas e mista ⚪
> **Revertida em 2026-11-13 pela [D-39](#d-39--modalidade-por-notas-antes-de-2027-):** a avaliação por prova entra na Fase 1.

**Decisão (2026-10-26, entrevista):** Fase 2. A Fase 1 cria `turma_disciplina.modalidade` aceitando só `objetivos` ([ADR-0006](../arquitetura/adr/0006-modalidade-por-turma-disciplina.md)).

### D-04 · Análise pedagógica na Fase 1 🟢
**Decisão (2026-10-26, entrevista):** Fase 1 com alertas no painel (RF-ANA-05), **G3** (mapa de calor objetivo × aluno) e **G6** (cobertura do bimestre). G1, G2, G4, G5, G7 e G8 ficam para a Fase 2.

### D-05 · Faltas no boletim 🟢
**Decisão (2026-10-26, entrevista):** a coluna **Faltas = F + FJ**, com a quantidade de justificadas destacada (ex.: "7 (2 just.)"). As duas reduzem a frequência (`P ÷ D`). A RN-07 fica assim interpretada.

### D-06 · Média anual sobre a nota exata ou arredondada 🟢
**Decisão (2026-10-26, entrevista):** as duas opções existem em configuração: parâmetro `criterio_media_anual` ∈ {`nota_exata`, `nota_arredondada`}, padrão **`nota_exata`**. Ver ADR-0009.

### D-07 · Cadastro de responsáveis (pais) no Alcance 🟢
A especificação cadastra só o aluno. O acoplamento com o Lastro e o boletim pedem também os pais ou responsáveis.
**Decisão (2026-10-26, entrevista, rodada 2):** o Alcance guarda os responsáveis **já na Fase 1**: nome, parentesco, telefone e e-mail; um deles é marcado como principal, e um responsável pode ter vários alunos (irmãos). O nome do responsável principal aparece no boletim.
Padrões adotados (ajustáveis):
- **Sem CPF nem endereço no Alcance**, por minimização (LGPD). Esses dados pertencem ao responsável **financeiro** e serão coletados pelo Lastro.
- **Acesso aos contatos:** regente e administrador cadastram e editam; coordenação lê; professor especialista não vê os contatos.
Ver [modelo-de-dados.md](../arquitetura/modelo-de-dados.md) e a história H-112.

### D-08 · Modelo de implantação 🟢
**Decisão (2026-10-26, entrevista):** instância por escola. [ADR-0008](../arquitetura/adr/0008-instancia-por-escola.md) aceita.

### D-09 · Totais de faltas do critério de aceite 🟢
**Decisão (2026-10-26, análise):** os 12 números são o **total anual** por aluno. A tabela por bimestre está em [analise-planilha-2026.md](../migracao/analise-planilha-2026.md#5-d-09-resolvida-totais-de-faltas).

### D-10 · Lacunas no modelo de dados 🔧
**Marco:** M1–M5. **Responsável:** `arquiteto` + `dba-postgres`.
A especificação descreve funções que precisam de tabelas que ela não detalha. Por exemplo, "fechar o bimestre" exige um lugar para guardar a nota congelada; "recuperar senha" exige guardar o link temporário. As tabelas propostas (fechamento, nota_fechada, sessão, recuperação de senha, tentativa de login, conteúdo × disciplina) estão em [modelo-de-dados.md](../arquitetura/modelo-de-dados.md).
**Reclassificada em 2026-10-26:** é uma questão **técnica**, sem decisão do usuário. A equipe valida cada tabela ao implementar o marco correspondente. Se alguma escolha afetar o que a professora vê ou faz, vira uma nova pergunta `D-nn`.

### D-11 · Planilha com dados reais no repositório 🟢
**Decisão (2026-10-26, entrevista):** fica **fora do Git** (`.gitignore`). Testes usam versão anonimizada gerada pelo extrator.

### D-12 · Linguagem do backend 🟢
**Decisão (2026-10-26, entrevista):** o usuário delegou a escolha; mantida Go + React ([ADR-0001](../arquitetura/adr/0001-monolito-go-react-postgres.md)). A justificativa está na [entrevista](entrevistas/2026-10-26-alinhamento-inicial.md#justificativa-registrada-para-a-escolha-da-stack-pergunta-12).

### D-13 · Hospedagem de produção 🟢
**Decisão (2026-10-26, entrevista, rodada 2):** a hospedagem fica **a critério de cada cliente** (escola). O produto é entregue em **Docker** (`docker compose` com aplicação, PostgreSQL e proxy reverso com TLS), capaz de rodar tanto numa VPS quanto num computador da escola. Consequências: nenhuma dependência de serviço de nuvem específico; armazenamento de anexos em disco local por padrão (S3 opcional); backup por `pg_dump` + cópia do volume de anexos, documentado no guia de implantação (a criar no M6).

### D-14 · Repositório remoto 🟢
**Decisão (2026-10-26, entrevista, rodada 2):** `http://localhost:3000/Gustavo/Projeto-escola.git` (servidor Git local). **Renomeado em 2026-11-19** para `http://localhost:3000/Gustavo/Projeto-Escola-Alcance.git`. Repositório inicializado em `main`, com o remoto `origin` configurado; a planilha foi confirmada como ignorada. O primeiro commit aguarda autorização.

### D-15 · Bloco sem nenhuma marcação 🟢
**Decisão (2026-10-26, entrevista):** se nenhum objetivo foi avaliado, a nota é **nula** ("—") e fica fora da média anual, **nos dois critérios**. Diverge da planilha (que mostra 0) só nesses blocos. Ver ADR-0009.

### D-16 · Professores especialistas na Fase 1 🟢
**Decisão (2026-10-26, entrevista):** Língua Inglesa e Educação Física avaliam no sistema já na Fase 1, com perfil `professor` e vínculo em `turma_disciplina`. Consequências: o vínculo, o isolamento por disciplina (CT-21) e o cadastro de objetivos pelo especialista são obrigatórios na Fase 1. Na carga de 2026, essas disciplinas entram sem objetivos (não existem na planilha).

### D-17 · Envio de e-mail 🟢
**Decisão (2026-10-26, entrevista):** SMTP genérico configurável por variáveis de ambiente (funciona com o e-mail da escola, SES etc.). Em desenvolvimento, um capturador local (Mailpit no `docker compose`).

### D-18 · Dias letivos de 2026 sem chamada lançada 🟢
A planilha tem chamada em cerca de 110 dos 202 dias letivos (o 2º bimestre inteiro está vazio). Pela RN-07, esses dias gerariam pendência.
**Decisão (2026-10-26, entrevista, rodada 2):** a carga marca esses dias com `dia_letivo.sem_registro_historico = true`. Eles não aparecem no painel de pendências, e a frequência de 2026 considera só os dias com chamada. A marca só pode ser aplicada pela migração; dias criados no sistema nunca a recebem.

### D-19 · Turma desativada 🟢
**Decisão (2026-10-26, equipe, revisão de segurança do M1):** uma turma desativada pelo administrador continua visível para consulta (histórico), mas só o administrador pode alterar alunos, calendário ou responsáveis dela (403 `TURMA_INATIVA`). Ela some do seletor de contexto.

### D-20 · O professor especialista precisa ver as observações dos alunos? 🟢
**Marco:** M2.
Hoje o professor de Inglês ou de Educação Física vê, dos alunos da turma, o nome, o número, a data de nascimento e as **observações** que a regente escreve. A especificação permite ("Aluno: L"), mas a LGPD pede mostrar só o necessário.
**Pergunta:** o especialista deve ver as observações e a data de nascimento, ou só nome e número?
**Decisão (2026-10-26, responsável pelo produto):** sim, o especialista vê nome, número, data de nascimento e observações dos alunos das turmas em que tem vínculo, como prevê a matriz da especificação ("Aluno: L"). Os **contatos dos responsáveis** continuam ocultos para ele (D-07). A orientação no campo de observações (só registro pedagógico, sem saúde nem comportamento) fica mantida.

### D-21 · Por quanto tempo guardar a trilha de auditoria? 🟡
**Marco:** antes da produção (M6). **Responsável:** equipe + escola.
A auditoria é imutável (ADR-0005) e guarda os valores alterados, com contatos mascarados e só os campos que mudaram. A especificação fala em reter os dados do ano por 5 anos. Falta definir quando a auditoria é anonimizada ou apagada e como atender a um pedido de eliminação (LGPD).
**Decisão:** —

### D-22 · Paginação de listas longas 🟢
**Orientação (2026-10-26, responsável pelo produto):** "páginas com listas muito longas devem ser paginadas".
**Decisão (equipe, padrões ajustáveis):** 25 itens por página. Listas que crescem sem limite são paginadas no servidor (usuários, turmas); listas limitadas são paginadas na tela (alunos, dias do bimestre). As grades de chamada e avaliação **não** são paginadas, porque precisam mostrar a turma inteira. Ver [ADR-0013](../arquitetura/adr/0013-paginacao.md).

### D-23 · Turmas com um professor por disciplina 🟢
**Orientação e entrevista (2026-10-26):** há turmas em que o regente aplica todas as matérias (1º ao 5º) e turmas em que cada matéria tem um professor (6º ao 9º), na **mesma escola**. Nas turmas por disciplina:
- a chamada é feita **por aula**, por cada professor;
- as faltas aparecem **por disciplina** no boletim;
- quem cadastra alunos, responsáveis e calendário é a **coordenação**.
**Decisão:** campo `organizacao` na turma (`unidocente` | `por_disciplina`). Ver [ADR-0014](../arquitetura/adr/0014-organizacao-da-turma.md). A parte de chamada e frequência entra no M2.

### D-24 · Como o sistema sabe quantas aulas cada disciplina tem por dia? 🟢
**Marco:** desenho do M2 (chamada). **Contexto:** nas turmas por disciplina a chamada é por aula (D-23). A especificação deixou "horário de aulas" fora do escopo.
**Opções a apresentar:**
- **(a)** grade horária semanal cadastrada pela coordenação. O sistema gera as aulas de cada dia letivo, e a frequência por disciplina tem o total previsto;
- **(b)** lançamento livre: o professor registra a aula ao fazer a chamada. É mais simples, mas o sistema não sabe quantas aulas faltam lançar.
**Decisão (2026-10-26, pergunta ao responsável):** **(a) grade horária semanal.** A escola cadastra a grade de cada turma por disciplina; o sistema monta as aulas de cada dia letivo, o professor abre a chamada já montada, e as aulas passadas sem chamada aparecem como pendência. Desenho na [ADR-0015](../arquitetura/adr/0015-aula-e-grade-horaria.md) e no [contrato do M2](../arquitetura/marcos/m2-chamada-e-conteudo.md).

### D-25 · Aula extra fora da grade horária (reposição) 🟢
**Marco:** depois do M2. **Contexto:** com a grade horária (D-24), as aulas de cada dia vêm da grade. Às vezes um professor dá uma aula a mais, numa reposição ou na troca com um colega.
**Pergunta (em linguagem de negócio):** "Se a professora de Matemática repõe uma aula na sexta, fora do horário dela, o sistema deve deixar ela lançar a chamada dessa aula extra? Ou a coordenação ajusta a grade?"
**Decisão (2026-10-26, responsável):** "isso deve ser algo configurável no sistema". Parâmetro da escola `permitir_aula_extra`, **desligado por padrão** (equipe):
- **desligado:** só existem as aulas da grade; para mudar, a coordenação cria uma versão da grade a partir de uma data;
- **ligado:** o professor da disciplina (ou a administração) cria uma aula extra num dia letivo até hoje, na turma por disciplina, e faz a chamada e o conteúdo dela. A aula extra recebe a próxima ordem do dia, aparece marcada como "extra" e pode ser excluída enquanto não tiver chamada nem conteúdo.

Contrato na seção 8 do [M2](../arquitetura/marcos/m2-chamada-e-conteudo.md#8-aula-extra-d-25).

### D-26 a D-31 · Contraturno 🟢
**Contexto (2026-10-26, responsável):** "o contraturno, onde o aluno permanece na escola após o período normal de aula realizando atividades extracurriculares e de reforço. Essas atividades não geram nota, mas precisam ser apontadas pelo professor de contraturno e atividades extras. Isso também gera cobrança adicional na mensalidade, e sempre são conduzidas por professores ou instrutores. Ex.: aula de skate, futebol, balé, música, como também reforço escolar ou horário livre."
**Decisões (entrevista de 2026-10-26):**
- **D-26 (grupos):** uma atividade reúne alunos de turmas diferentes e tem lista própria.
- **D-27 (participação):** "são alunos já matriculados no contraturno, com atividades fixas apenas para os que optam e estão inscritos naquela modalidade. Podem ser todos ou só alguns." Há uma **matrícula no contraturno** e, dentro dela, atividades para **todos** os matriculados ou só para os **inscritos**.
- **D-28 (registro):** presença (`P`/`F`), atividade realizada (texto) e observação opcional por aluno. Nenhuma nota.
- **D-29 (horário):** as atividades têm dias e horário fixos na semana; o sistema monta os encontros e aponta os sem presença.
- **D-30 (instrutores):** perfil próprio `instrutor`, que vê só as suas atividades e o nome dos participantes.
- **D-31:**
  - **gestão:** só a coordenação cria atividades e inscreve alunos;
  - **frequência:** separada, sem afetar a frequência escolar nem o boletim;
  - **cobrança:** no Lastro, que lê as inscrições com vigência; nenhum valor no Alcance;
  - **prazo:** marco próprio (**M3b**) depois do M3, dentro da Fase 1.

Desenho na [ADR-0016](../arquitetura/adr/0016-contraturno.md).

### D-32 · Contraturno: detalhes para o contrato do M3b 🟢
**Marco:** M3b. Respondida em 2026-10-27 pelo responsável pelo produto.
- **D-32a (calendário):** funciona nos **mesmos dias letivos**; sem calendário próprio.
- **D-32b (visibilidade):** a **coordenação** vê presença e observações de todos. O regente **não** acessa o contraturno diretamente.
- **D-32c (horário livre):** registra presença **igual** às demais atividades.
- **D-32d (falta justificada):** **não existe FJ** — apenas P e F.

Incorporado ao contrato do marco: [m3b-contraturno.md](../arquitetura/marcos/m3b-contraturno.md).

### D-33 a D-36 · Interface (revisão de 2026-10-29) 🟡
**Origem:** [revisão geral da interface](../qualidade/revisoes/2026-10-29-revisao-geral-interface.md). Marco: pós-M5.
- **D-33 (corpo 16 px):** o corpo está em 15 px; em tablet, 16 px é mais confortável. Campos já usam 16 px. *Proposta:* subir o corpo para 16 px e atualizar o manual visual.
- **D-34 (matrículas do contraturno):** a tela pede o ID do aluno digitado. *Proposta:* seletor com busca por nome, com endpoint de busca de alunos para a coordenação.
- **D-35 (campo obrigatório):** só há `aria-required`. *Proposta:* asterisco visual com `aria-hidden` e texto "(obrigatório)" fora do rótulo, ajustando os testes que localizam campos pelo rótulo.
- **D-36 (gráfico de evolução):** o valor de cada barra só aparece com mouse. *Proposta:* tabela alternativa e barras focáveis.

### D-37 · Todo objetivo nasce de um conteúdo ⚪
**Origem:** pedido do responsável em 2026-10-29, ao revisar a tela de objetivos. Marco: M3 (ajuste).
- **Decisão original:** a tela de Objetivos passa a mostrar uma tabela com os conteúdos filtrados por turma, bimestre e disciplina; um botão no fim de cada linha ("Incluir objetivo") abre o cadastro do objetivo, já vinculado àquele conteúdo.
- **Substituída pela [D-177](#d-177--objetivo-nasce-dentro-do-conteúdo-vínculo-obrigatório-):** o responsável decidiu que o ponto de criação de objetivos deve ser o editor de conteúdo, não a tela de objetivos. A D-177 preserva o princípio (todo objetivo nasce de um conteúdo) e resolve os pontos em aberto (a) e (b).

---

### D-38 · Landing page do Alcance 🟢
**Origem:** [entrevista de 2026-11-11](entrevistas/2026-11-11-landing-page.md), pedido de replicar o que foi feito para o SyncroFin Enterprise.
- **Decisão:** página pública em `syncrofin.com.br/alcance`, servida por contêiner nginx próprio atrás do Caddy que já atende a VPS (porta local 8092), no mesmo desenho do `/pdv-lev` e do `/enterprise`. Os arquivos chegam por um repositório público próprio, `gustavoflandal/Landing-page-alcance`, que a VPS clona e atualiza com `git pull`; uma cópia fica em `landing-page/`, neste repositório.
- **Catálogo de telas:** seleção curada, e não o conjunto inteiro de `docs/telas/`. Sem variantes de tema e de tablet, que repetem a mesma tela.
- **LGPD:** só entram capturas do banco de demonstração, de dados fictícios. O repositório é público e o sistema trata dados de menores ([D-11](#d-11)).
- **Consequência:** a página é estática e sem dependência externa — a fonte é servida junto, não há requisição a terceiros, cookie nem rastreador. A paleta vem de [`docs/design/tokens.json`](../design/tokens.json), então a landing acompanha a evolução visual do produto.
- **Descoberta no caminho:** a montagem do catálogo revelou que sete capturas de `docs/telas/` mostram a tela errada. Ver [engenharia/ferramenta-de-telas.md](../engenharia/ferramenta-de-telas.md).

---

### D-39 · Modalidade por notas antes de 2027? 🟢
**Decisão (2026-11-13, [entrevista](entrevistas/2026-11-13-mercosul-espanhol.md)):** sim. A avaliação por prova (modalidades `notas` e `mista`, RN-11, RN-12 e RN-13) entra na Fase 1, junto com o Mercosul ([D-40](#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-)). Isso **reverte a [D-03](#d-03--modalidade-por-notas-e-mista-)** e exige uma ADR que substitua o item 4 da [ADR-0006](../arquitetura/adr/0006-modalidade-por-turma-disciplina.md). A escala de notas dos instrumentos segue a configuração regional da D-40.

**Desdobramento (2026-11-15):** a ADR que substitui o item 4 da ADR-0006 é a [ADR-0020](../arquitetura/adr/0020-avaliacao-por-prova-na-fase-1.md). O detalhe está no [contrato do M9](../arquitetura/marcos/m9-avaliacao-por-prova.md), dividido em M9a, M9b e M9c, com as perguntas D-81 a D-88.

Texto original da pergunta:
**Origem:** [levantamento de lacunas da landing](lacunas-landing-page.md) (2026-11-13). A landing anuncia "Prova, objetivo ou os dois", mas a D-03 deixou a avaliação por notas para a Fase 2.
- **Pergunta ao responsável:** uma escola que dá nota de prova (por exemplo, "prova de Matemática valendo 10, peso 2") precisa usar o Alcance já no início de 2027? Ou a primeira escola avalia só por objetivos?
- **Se sim:** novo marco M7 (instrumentos, lançamento de notas, RN-11/12/13), uma ADR que substitui o item 4 da ADR-0006, e a D-03 revertida. O tamanho é parecido com o do M3 e disputa prazo com a homologação (M6).
- **Se não:** a landing passa a dizer "por prova: em seguida", e a D-03 continua valendo.

---

### D-40 · Brasil e Mercosul: idioma e regras configuráveis 🟢
**Origem:** [entrevista de 2026-11-13](entrevistas/2026-11-13-mercosul-espanhol.md).
- **Decisão:** o Alcance atende ao Brasil e ao Mercosul. O espanhol entra como idioma alternativo ao português, e as regras escolares de cada país viram **itens de configuração**: escala de notas, divisão do ano letivo, documento do aluno, nomes das séries e regras de proteção de dados. Nada disso fica fixo no código.
- **Impacto:** contraria a especificação ("sem previsão de outro idioma"), a RNF-14 e a regra inegociável 11. Exige ADR e revisão desses textos. Estende a [ADR-0009](../arquitetura/adr/0009-criterios-de-calculo-configuraveis.md).
- **Prazo (2026-11-13):** Fase 1, até o início do ano letivo de 2027, junto com a escola brasileira e com a avaliação por prova ([D-39](#d-39--modalidade-por-notas-antes-de-2027-)).
- **Países (2026-11-13):** as primeiras escolas fora do Brasil ficam no **Paraguai** e na **Argentina**. São os dois perfis regionais a configurar e testar, além do brasileiro.
- **Espanhol** 🔧: uma única tradução, neutra e formal ("usted"), que serve aos dois países. As diferenças de vocabulário escolar ("grado", "curso", "etapa") ficam na configuração regional, e não em duas traduções.
- **Idioma (2026-11-13):** **a escola escolhe**, e vale para todos os usuários, para as telas, os e-mails e os documentos (boletim). Não há preferência de idioma por usuário.
- **Validação (2026-11-13):** ainda não há contato nas escolas do Paraguai e da Argentina. Os modelos desses países saem marcados como "a confirmar", e a confirmação das regras é condição para a escola começar a usar o sistema. Um questionário em espanhol fica pronto para quando houver contato.
- **Módulo de configuração (2026-11-13):** o responsável reforçou que o sistema deve ter um **módulo de configuração que permita moldar a metodologia de avaliação de acordo com cada país e cada escola**. A flexibilidade fica na configuração, não em código por país.
- **Abordagem (2026-11-13):** o responsável aprovou o **perfil de avaliação com opções definidas e tabelas**: modelos prontos por país, ajustáveis pelo administrador, com o cálculo combinando opções conhecidas e testadas. Fórmulas livres e código por país foram descartados. Nas palavras dele: "concordo plenamente e é mais seguro".
- **Desenho, parte 1 (aprovada em 2026-11-13):** o cálculo passa por duas etapas. A primeira dá o percentual de êxito, igual para objetivos, prova e mista. A segunda converte o percentual na escala da escola (proporcional ou por tabela de faixas). O perfil é guardado por ano letivo. Os itens estruturais travam na primeira avaliação lançada, e os de política continuam editáveis para os períodos abertos. O modelo Brasil precisa reproduzir o comportamento atual sem alterar nenhum caso de teste.
- **Desenho, parte 2 (aprovada em 2026-11-13):** dicionário próprio, sem biblioteca, com pt-BR e es. O espanhol precisa ter todas as chaves, ou o sistema não compila. A API devolve códigos de erro, e o servidor tem um dicionário próprio para o boletim e os e-mails. Os códigos internos (`A`, `NA`, `NAV`, `P`, `F`, `FJ`) não mudam; só a letra exibida muda (es: L/NL/NE e P/A/AJ, a confirmar). Os nomes de período e de série vêm do perfil. Haverá um glossário a revisar por falante nativo. A regra 11 passa a ser "código e documentação em português; interface no idioma da escola".
- **Desenho, parte 3 (aprovada em 2026-11-13):** "bimestre" passa a "período" no banco, no código e na API, com 2 a 6 períodos, peso e nome vindos do perfil. A troca de nomes é um marco isolado, sem mudança de comportamento, feito antes dos demais. O exame final é uma etapa de recuperação, não um período.
- **Registro estrutural:** [ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md), com a ordem de entrega M7 a M11.
- **Pesquisa regional (2026-11-13):** [modelos-regionais.md](modelos-regionais.md) e questionários ([Paraguai](questionario-regras-paraguai.md), [Argentina](questionario-regras-argentina.md)). Quase nada do cálculo ficou confirmado em texto oficial, então os dois modelos estão "a confirmar". Foram encontradas 10 regras reais que as opções atuais do perfil não cobrem (L1 a L10). Elas dão origem às perguntas D-41 a D-45, a responder antes do contrato do M8.

---

### D-41 · Série estruturada na turma e regra por série 🟢
**Decisão (2026-11-13, [entrevista](entrevistas/2026-11-13-mercosul-espanhol.md)):** sim. Nas palavras do responsável: "a mesma escola pode ter regras diferentes por série no mesmo ano? Devemos estar preparados para essa possibilidade".
- A **turma passa a ter série estruturada** (nível de ensino e ano), além do nome livre ("4ºB").
- O **perfil do ano ganha ajustes por faixa de séries** (ex.: "1º e 2º grado: sem reprovação"; "1º ciclo: resultado só em conceito").
- **Ficam iguais para a escola inteira** os períodos e o calendário, que a escola tem um só por ano.
- Registrado no item 1b da [ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md). O detalhe fica no contrato do M8.

**Origem:** [modelos-regionais.md](modelos-regionais.md), lacunas L5 e L6.
- **Pergunta:** a mesma escola pode avaliar séries diferentes com regras diferentes no mesmo ano?
  - **Exemplo 1:** na Argentina, o 1º e o 2º grado não reprovam por norma nacional.
  - **Exemplo 2:** em Buenos Aires (cidade), o 1º ciclo recebe só conceito ("No alcanzó" … "Destacado"), e o 2º ciclo recebe conceito e número.
- **Consequência:** hoje o perfil é um por ano letivo, e a turma só tem um nome livre ("4ºB"). Se a resposta for sim, a turma precisa saber a sua série (4º ano / 4º grado), e o perfil passa a ter ajustes por série ou ciclo.

### D-42 · Aprovação compara a nota exibida ou a exata? 🟢
**Decisão (2026-11-13, [entrevista](entrevistas/2026-11-13-mercosul-espanhol.md)):** é uma **opção do perfil** (com ajuste por série possível, D-41), e o **padrão é a nota exibida**. Um aluno com 6,95 e nota mínima 7 aparece com 7,0 e está aprovado, sem contradição entre a nota e o resultado no boletim. Nas palavras do responsável: "Recomendo a C com padrão A. Siga assim."

**Origem:** [modelos-regionais.md](modelos-regionais.md), seção 4.
- **Pergunta:** com nota mínima 7 e uma casa decimal, um aluno com 6,95 aparece com 7,0 no boletim. Ele está aprovado?
- **Hoje no Brasil:** a comparação é com a média exata ou com a arredondada, conforme a ADR-0009 (`criterio_media_anual`). Falta decidir se isso vale também para os outros países.

### D-43 · Nota final por julgamento do professor 🟢
**Decisão (2026-11-13, [entrevista](entrevistas/2026-11-13-mercosul-espanhol.md)):** "uma regra que deve possibilitar configuração". O ajuste da nota final pelo professor é **uma opção do perfil de avaliação**, e cada escola liga ou desliga. A forma proposta pela equipe, registrada no item 5b da [ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md):
- O padrão é **desligado**. O modelo Brasil não muda.
- Quando ligado, o professor da disciplina pode ajustar **só a nota final do ano**, antes do fechamento do último período. A justificativa é obrigatória, e o ajuste entra na auditoria com valor anterior e valor novo.
- O perfil pode **limitar o ajuste** a uma diferença máxima em relação à nota calculada (por exemplo, ±1 ponto), ou deixá-lo livre. O limite também pode variar por série (D-41).
- A nota calculada **nunca é apagada**. O boletim mostra a nota final, e a memória de cálculo mostra a calculada, o ajuste e a justificativa.
- A regra inegociável 1 ganha esta exceção explícita, ao lado da nota congelada no fechamento.

Texto original da pergunta:
**Origem:** lacuna L9 (Mendoza, Argentina): a nota final do ano é definida pelo professor, considerando a trajetória do aluno, e não só pela média.
- **Pergunta:** o sistema deve permitir que o professor **ajuste** a nota final calculada, com justificativa obrigatória e registro na auditoria?
- **Conflito:** isso contraria a regra inegociável 1 ("a nota nunca é digitada"). Se a resposta for sim, a regra precisa de uma exceção explícita, como já existe para a nota congelada no fechamento.

### D-44 · Aluno promovido devendo disciplina 🟢
**Decisão (2026-11-13, [entrevista](entrevistas/2026-11-13-mercosul-espanhol.md)):** "Sim C, configurável". É uma **opção do perfil**, com três valores, que pode ter ajuste por série (D-41):
- **não permitir:** padrão, igual ao Brasil hoje;
- **só registrar:** o resultado do ano fica como "promovido com pendência em <disciplina>";
- **acompanhar no ano seguinte:** a pendência vira um item do aluno no novo ano, com exame próprio, nota mínima e teto configuráveis, e é encerrada quando ele é aprovado.

O detalhe fica no contrato do M9. **Detalhado em 2026-11-15:** [contrato do M9, 3.11](../arquitetura/marcos/m9-avaliacao-por-prova.md#311-promovido-com-pendência-m9c-d-44) (marco M9c), com as dúvidas que restam na [D-85](#d-85--promovido-com-pendência-limite-falta-e-acompanhar-no-ano-seguinte-).

**Origem:** lacuna L7. Na Argentina, o aluno pode passar de ano com uma disciplina "pendiente", que ele cursa ou presta exame no ano seguinte.
- **Pergunta:** o sistema deve acompanhar a disciplina pendente no ano seguinte, ou basta registrar o resultado "promovido com pendência"? Também falta decidir se o exame tem nota mínima própria e se há teto para a nota depois do exame.

### D-45 · Informe descritivo por aluno 🟢
**Decisão (2026-11-13, [entrevista](entrevistas/2026-11-13-mercosul-espanhol.md)):** "sim C". É uma **opção do perfil**, que pode ter ajuste por série (D-41):
- **momento:** desligado (padrão, igual ao Brasil hoje), por período ou só no fim do ano;
- **obrigatoriedade:** a escola define se o informe é obrigatório para fechar o período.

O texto é escrito pelo professor da disciplina (ou pelo regente), entra na auditoria e sai no boletim impresso. O detalhe fica no contrato do M9. **Detalhado em 2026-11-15:** [contrato do M9, 3.12](../arquitetura/marcos/m9-avaliacao-por-prova.md#312-informe-descritivo-m9c-d-45) (marco M9c), com as dúvidas que restam na [D-86](#d-86--informe-descritivo-por-disciplina-ou-geral-e-quem-vê-).

**Origem:** lacuna L10. No Paraguai, a nota final acompanha um informe descritivo, e as etapas intermediárias podem não ter nota numérica.
- **Pergunta:** o boletim deve ter um campo de texto por aluno, escrito pelo professor (por exemplo, "Avança bem na leitura; precisa reforçar frações")? Esse texto é por período ou só no fim do ano?

### D-46 · Motor de auditoria configurável e íntegro 🟢
**Decisão (2026-11-13):** desenho aprovado pelo responsável ("sim, concordo"), **com um mínimo obrigatório que a configuração não desliga**. Registrado na [ADR-0018](../arquitetura/adr/0018-motor-de-auditoria.md). O marco é o **M7b**, antes do M8.

**Origem:** pedido do responsável em 2026-11-13 ([entrevista](entrevistas/2026-11-13-mercosul-espanhol.md)): "O motor de captura de log torna-se peça principal quando o sistema permite a flexibilização de regras sensíveis. Por isso deve ser eficiente e também configurável quanto à sua extensão de captura. Essa configuração é geral para o sistema e permite configurar por tela (acesso, alteração, cadastro, alteração (dois estados), exclusão, impressão, exportação) com informações de data/hora, usuário, id da máquina, ação e chave de integridade do log."
- **Decidido:**
  - a configuração é **geral** (da instância) e vale **por tela × tipo de ação**: acesso, cadastro, alteração com os dois estados, exclusão, impressão, exportação;
  - todo registro leva data e hora, usuário, identificador da máquina, ação e chave de integridade;
  - o motor precisa ser eficiente.
- **Hoje:** a auditoria cobre cadastro, alteração, exclusão e exportação de chamada, avaliação, objetivo e fechamento, sempre ligada ([ADR-0005](../arquitetura/adr/0005-desativacao-logica-e-auditoria.md), regra inegociável 7). Faltam acesso, impressão, identificador da máquina, chave de integridade e configuração.
- **Em aberto:** desenho (ADR-0018) e se existe um mínimo que a configuração não pode desligar.

### D-47 a D-51 · Números do painel de performance 🟢
**Decisão (2026-11-13):** o responsável aprovou as cinco recomendações da tabela abaixo e a ordem "correção do painel → M7b → M8" ("sim").
**Origem:** [diagnóstico de 2026-11-13](../qualidade/revisoes/2026-11-13-painel-performance-numeros.md).
- **O defeito:** o painel tem fórmulas próprias, fora do pacote `calculo` (regra 2). O resultado é frequência de 956%, indicadores do topo que não batem com a tabela, e "Aprovado"/"Reprovado" com o ano em curso (RN-08).
- **A correção recomendada:** reescrever o painel sobre o quadro de médias, antes do M8.
- **O que falta:** a especificação não define cinco pontos, que o responsável precisa decidir:

| Item | Pergunta | Decisão (recomendação aprovada) |
| --- | --- | --- |
| **D-47** | Situação **do aluno** no painel: a RN-08 dá o resultado por disciplina. A Alice, aprovada em 6 disciplinas e reprovada em Geografia, aparece como quê? | "Reprovada", com o detalhe "em 1 de 7 disciplinas". A pior situação entre as disciplinas decide. Com período aberto, sempre "Em curso". A promoção com pendência fica para a opção do perfil (D-44) |
| **D-48** | Disciplina com período ainda aberto nos gráficos: média parcial ou fora? | Média parcial, com a marca "parcial", igual ao quadro de médias. Nunca "—", que significa "nada avaliado" |
| **D-49** | A tabela mantém uma "média do aluno entre disciplinas"? | Não: essa média não é regra da escola e confunde. A tabela mostra frequência, cobertura ("avaliados de cadastrados") e quantas disciplinas estão abaixo do mínimo |
| **D-50** | Frequência da turma: total de presenças sobre total de dias com chamada (86,1%) ou média das frequências dos alunos (86,0%)? | Total sobre total (86,1%): é a mesma conta da RN-07, aplicada à turma |
| **D-51** | Card "Em recuperação" | Sai do painel até o perfil de avaliação (M8) ter recuperação configurada |

### D-52 a D-58 · Perguntas do contrato do M7b (auditoria) 🟢
**Decisão (2026-11-13):** o responsável aprovou todos os valores provisórios ("provisórios ok"). Eles passam a ser a decisão.
**Origem:** [contrato do M7b](../arquitetura/marcos/m7b-motor-de-auditoria.md), seção 17. Cada pergunta tem um **valor provisório**, que o código usa até a resposta. Trocar depois é só configuração.

| Item | Pergunta | Decisão (provisório aprovado) |
| --- | --- | --- |
| D-52 | A coordenação vê o que todos fizeram, inclusive a administração? | Sim, vê todos os registros |
| D-53 | A coordenação pode baixar a planilha da auditoria? | Sim. A coordenação vê a configuração; só a administração altera |
| D-54 | O registro de quem abriu cada tela começa ligado na instalação? | Ligado nas telas com dados de aluno (alunos, chamada, avaliação, boletim, anexos, contraturno); desligado nas demais |
| D-55 | Por quanto tempo guardar os acessos? | 12 meses (a escola escolhe de 1 a 60). Alterações, impressões e exportações não são apagadas |
| D-56 | Os parâmetros de cálculo da escola e a aula extra entram no mínimo obrigatório? | Sim, para os dois |
| D-57 | Tentar abrir algo fora do alcance ("não encontrado") aparece na auditoria? | Não no M7b; fica no log técnico |
| D-58 | Abrir foto ou anexo de aluno é sempre registrado, sem poder desligar? | Não é obrigatório: ligado por padrão (D-54), e a escola pode desligar |

### D-59 a D-62 · Perguntas do contrato do M8 (perfil de avaliação) 🟢
**Decisão (2026-11-14):**
- **D-59:** "O aluno deve atingir a média final e não a nota final. É assim que funciona nas escolas que avaliam por nota; nas que usam objetivos, o princípio é o mesmo." A opção de média final "último período" **sai do perfil**: a média final é sempre a média (simples ou ponderada) dos períodos com nota, e a aprovação compara essa média. A ADR-0017, item 4, foi revisada.
- **D-60:** "Siga assim." Série sem reprovação → "Promovido", com as marcas "abaixo da nota" e "abaixo da frequência".
- **D-61:** "Sim, faça como recomendado." Ajuste fora da regra fica registrado sem valer, com "ajuste a revisar", e bloqueia o fechamento do último período.
- **D-62:** "Faça como recomendado." Sem nota calculada, não há ajuste.

**Origem:** [contrato do M8](../arquitetura/marcos/m8-perfil-de-avaliacao.md), seção 16 (2026-11-14). Cada pergunta tem um **valor provisório**, que o código usa até a resposta. Nenhuma afeta o modelo Brasil, que não usa essas opções. Trocar depois é uma mudança pequena no pacote `calculo`.

| Item | Pergunta | Exemplo | Recomendação original |
| --- | --- | --- | --- |
| D-59 | Na escola que usa a nota do **último período** como nota final, o que acontece se o último período ficar sem nota? | O aluno tem 6,0, 7,5 e 8,0 nos três primeiros trimestres, e o último ficou sem nenhum objetivo avaliado | Vale o **último período com nota** (8,0), porque período sem nota fica de fora (ADR-0017, item 4). A alternativa é "—" e "Sem dados" |
| D-60 | Numa série **sem reprovação** (ex.: 1º e 2º grado na Argentina), o que o boletim diz? A falta também deixa de reprovar? | Aluno do 1º grado com média 3 em Matemática e 60% de frequência | **"Promovido"**, sem reprovação por nota **nem** por frequência. O quadro marca "abaixo da nota" e "abaixo da frequência" para a escola acompanhar |
| D-61 | Um ajuste da nota final que **deixa de caber** na regra continua valendo? Isso acontece quando a nota calculada muda, quando a escola reduz o limite ou quando desliga a opção | Calculada 6,0 e limite 1: o professor ajusta para 7,0. Depois, uma correção baixa a calculada para 5,5 | O ajuste **fica registrado, mas não vale** enquanto estiver fora da regra. O quadro mostra "ajuste a revisar", e o último período só fecha depois que o professor refaz ou retira o ajuste |
| D-62 | O professor pode dar nota final a um aluno **sem nenhuma nota calculada** ("—")? | Aluno transferido em novembro, sem objetivo avaliado na disciplina | **Não**: o ajuste existe para ajustar uma nota calculada; sem ela, o boletim mostra "—". A alternativa é permitir só no modo "livre" |

### D-63 · Precisão da nota exata na média anual 🟢
**Decisão (2026-11-14):** "A média tem de ser exata." Com `nota_exata`, a média anual usa a fração exata de cada período (atingidos ÷ denominador × 10), sem arredondamento intermediário, e arredonda só no fim. A fração do período fechado é refeita a partir das contagens e do critério do denominador gravados em `nota_fechada`. A coluna `nota_exata` (4 casas) continua gravada, mas não entra mais na média. A correção entra antes da refatoração do M8 (T5/T6), como mudança de valor declarada 🔧 ([entrevista](entrevistas/2026-11-14-media-exata.md)).

**Pergunta:** quando um bimestre tem **muitos objetivos** (a partir de uns 40), a média anual deve sair da conta exata, como a planilha faz, mesmo que isso mude em 0,1 algumas médias já calculadas pelo sistema?

**Exemplo:** um aluno atinge 15 de 53 objetivos no 1º bimestre e 39 de 43 no 2º. Pela conta exata (a da planilha), a média dos dois é 5,9, abaixo de 6,0. O sistema guarda a nota de cada bimestre fechado com quatro casas (2,8302 e 9,0698), e a média dessas notas dá 6,0. Outro par: 1 de 47 e 37 de 39 dão 4,8 na conta exata e 4,9 no sistema.

**Impacto:** a ADR-0009, item 5, manda calcular a média anual "pela razão exata de cada período". O sistema usa a razão com quatro casas desde o M5 (coluna `nota_fechada.nota_exata`, `numeric(10,4)`). A diferença só aparece com mais de 38 objetivos num período; com as quantidades da planilha de 2026 e do banco de demonstração, nenhuma média muda. Na T3 do M8, o período aberto passou a usar as mesmas quatro casas do fechado, para que a média não mude no momento do fechamento (`calculo.CasasNotaExata`).

**Alternativas:**
- **A:** manter as quatro casas e registrar que "exata" quer dizer "exata com quatro casas". Nenhum valor muda.
- **B:** depois do M8, calcular a média anual como fração exata a partir das contagens já guardadas em cada nota fechada (atingidos, denominador e critério). Seria uma mudança de valor declarada, com a lista das médias afetadas, e os casos acima viram testes (5,9 e 4,8).

**Recomendação original da equipe:** B, depois do M8. A garantia do M8 era não mudar nenhum valor além da correção da T3, e B segue a ADR-0009 e a planilha. **Provisório até a resposta:** A.

**Origem:** parecer do `guardiao-calculo` na T3 do M8 (2026-11-14), registrado no [plano do M8](../engenharia/planos/2026-11-14-m8-perfil-de-avaliacao.md#t3-média-parcial-concluída-em-2026-11-14).

### D-64 · Alerta "frequência em risco" com exatamente 80% 🟢
**Pergunta:** o aluno com frequência de **exatamente 80%** deve aparecer no alerta "frequência em risco" do painel?

**Exemplo:** um aluno teve 5 dias letivos com chamada e faltou 1. A frequência dele é 80,0%. Hoje o sistema mostra o alerta para ele. Pela especificação ("frequência acumulada **abaixo de** 80%"), ele não deveria aparecer: só a partir de 79,9%.

**Impacto:** só os alunos com frequência exatamente igual a 80,0% mudam. A diferença vem do M5 e foi encontrada pelo `guardiao-calculo` na revisão da T10 do M8. O M8 manteve o comportamento atual para não mudar nenhum resultado (garantia do modelo Brasil). O limiar do alerta é um aviso para a coordenação: ele não reprova ninguém, porque a reprovação por frequência usa o mínimo do perfil (75%).

**Alternativas:**
- **A:** manter o alerta com 80% ou menos, como hoje, e corrigir a especificação.
- **B:** seguir a especificação, com alerta só abaixo de 80%. É uma mudança de uma linha no serviço de análise, com teste na borda.

**Recomendação da equipe:** B, depois do M8, porque é o que a especificação diz e o 80% "ainda está no limite aceitável". **Decisão (2026-11-15): B.** O alerta aparece só com frequência **abaixo** de 80%; com 80,0% o aluno não entra (79,9% entra). Feito: `limiarFrequenciaEmRisco` e a consulta do repositório passam a "abaixo"; `TestAlertaFrequenciaNaBorda` fixa 80,0% fora e 78,6% e 77,8% dentro. A especificação (RF-ANA-05) já dizia "abaixo de 80%": não há mais divergência. Entrevista: [2026-11-15-decisoes-m8](entrevistas/2026-11-15-decisoes-m8.md).

**Origem:** revisão da T10 do M8 (2026-11-14), [plano do M8](../engenharia/planos/2026-11-14-m8-perfil-de-avaliacao.md).

### D-65 · Quem vê a justificativa do ajuste da nota final 🟢
**Pergunta:** quando o professor ajusta a nota final de um aluno (D-43), a **justificativa** que ele escreve deve aparecer para todos os professores da turma no quadro de médias, ou só para quem pode ajustar aquela disciplina e para a coordenação?

**Exemplo:** na turma do 7º ano, o professor de Matemática ajusta a nota final de A03 de 5,5 para 6,0 e escreve "recuperou os objetivos de frações no projeto do 4º bimestre". Hoje a professora de Português da mesma turma também vê esse texto no quadro de médias. A justificativa também sai no boletim impresso, entregue à família.

**Impacto:** a justificativa é texto livre sobre um menor (LGPD) e fica guardada para sempre na auditoria. A tela do ajuste (T15) vai trazer a orientação "Descreva só o percurso pedagógico. Não registre diagnóstico, saúde, comportamento nem situação familiar." Esta pergunta trata só de **quem vê** o texto.

**Alternativas:**
- **A:** todos que veem o quadro da turma, como hoje (contrato do M8, seção 8).
- **B:** no quadro, só o professor da disciplina e a coordenação veem o texto. Os demais professores veem só a marca "nota ajustada". O boletim continua mostrando o texto à família.
- **C:** ninguém vê o texto no quadro; ele só aparece no boletim e na auditoria.

**Recomendação da equipe:** B, que mostra o texto só a quem precisa dele (minimização da LGPD) e mantém a transparência com a família. **Decisão (2026-11-15): B.** No quadro de médias, a `justificativa` só vai na resposta ao professor da disciplina (o mesmo vínculo do ajuste, mesmo depois do fechamento) e à coordenação e à administração (🔧 a administração já lê o texto na auditoria); para os demais ela sai `null`, e a marca "ajustada", a nota calculada, `valido`, `ajustadoPor` e `ajustadoEm` continuam. A decisão é do servidor (`autorizacao.Acesso.VeJustificativaDoAjuste`). O boletim não mudou: mostra o texto à família. Entrevista: [2026-11-15-decisoes-m8](entrevistas/2026-11-15-decisoes-m8.md).

**Origem:** revisão de segurança e LGPD da T13 do M8 (2026-11-14).

### D-66 · Ajuste da nota final em ano letivo já encerrado 🟢
**Pergunta:** o professor pode ajustar a nota final (D-43) de uma turma de um ano letivo que já passou, se o último período dela ainda não foi fechado?

**Exemplo:** em março de 2027, a turma 7ºA de 2026 continua ativa porque o professor de Ciências esqueceu de fechar o 4º bimestre. Hoje o sistema deixa esse professor ajustar a nota final de um aluno de 2026. Quando o 4º bimestre é fechado, o ajuste passa a não poder mais mudar (`PERIODO_FINAL_FECHADO`).

**Impacto:** o contrato do M8 não proíbe. A trava natural é o fechamento do último período, e a coordenação já vê os períodos abertos no painel. Proibir exigiria uma regra nova ("ano letivo corrente") e uma mensagem própria.

**Alternativas:**
- **A:** permitir enquanto o último período estiver aberto, como hoje.
- **B:** permitir só no ano letivo corrente; nos anteriores, só a coordenação, depois de reabrir o período.

**Recomendação da equipe:** A, porque o fechamento do último período já é o ponto de controle, e a B criaria uma segunda regra para o mesmo fim. **Decisão (2026-11-15): A.** Permitido enquanto o último período estiver aberto, como hoje. Nenhuma mudança de código; o fechamento do último período segue como ponto de controle. Entrevista: [2026-11-15-decisoes-m8](entrevistas/2026-11-15-decisoes-m8.md).

**Origem:** revisão de segurança da T13 e revisão final do M8 (2026-11-14).

### D-67 · Média da disciplina na turma no painel: a partir da nota exibida ou da exata 🟢
**Pergunta:** a média de uma disciplina na turma, no painel de performance, deve ser a média das notas que aparecem no quadro (as exibidas, com uma casa), ou a média das notas exatas?

**Exemplo:** num bimestre fechado, três alunos têm 0,5, 0,5 e 2,1 em Matemática no quadro (exatas: 0,5263, 0,5263 e 2,1053). Pela média das notas exibidas, o painel mostraria 1,0 para Matemática na turma. Pela média das exatas, mostra 1,1, que é o que acontece hoje. A diferença só aparece com período fechado de fração não exata e a média anual pela nota exata (o padrão do modelo Brasil).

**Impacto:** só o painel (D-48) muda. O quadro, o boletim e o resultado não mudam. A diferença é de 0,1, no máximo, e o professor pode estranhar que a média do painel não bate com a conta feita a partir do quadro.

**Alternativas:**
- **A:** média das exatas, como hoje e como no M7.
- **B:** média das notas exibidas, igual à conta que o professor faz olhando o quadro.

**Recomendação da equipe:** B, porque o painel é uma leitura rápida e deve bater com o quadro; a média oficial (do boletim) não é afetada. **Decisão (2026-11-15): B.** A média da disciplina na turma no painel (`Disciplinas[].Media` e a evolução) parte das notas exibidas, as mesmas do quadro (`Celula.Notas`). Feito: saiu `NotasParaMedia` (`apuracao`, `quadro`, `painel`), e `TestPainelEBoletimDoPeriodoFechadoComNotaExata` fixa o exemplo (0,5, 0,5 e 2,1 de três alunos → 1,0; antes 1,1). Quadro, boletim e resultado não mudam. Entrevista: [2026-11-15-decisoes-m8](entrevistas/2026-11-15-decisoes-m8.md).

**Origem:** segunda verificação da T17 do M8 (2026-11-14).

### D-68 · Justificativa do ajuste da nota final no boletim 🟢
**Pergunta:** o professor de uma disciplina deve ler, no boletim do aluno, a justificativa que o professor de **outra** disciplina escreveu ao ajustar a nota final?

**Exemplo:** no 7ºA, o professor de Matemática ajusta a nota final de A03 de 5,5 para 6,0 e escreve "recuperou os objetivos de frações no projeto". Pela D-65 B, o quadro de médias esconde esse texto da professora de Português. Só que ela abre o boletim de A03 a partir do quadro e lê a justificativa de Matemática no boletim (na resposta JSON, na memória de cálculo da tela e no HTML).

**Impacto:** a D-65 B minimiza o texto livre sobre um menor (LGPD) no quadro, mas ele continua acessível a todo professor da turma pelo boletim. O boletim impresso entregue à família precisa continuar com o texto.

**Alternativas:**
- **A:** como hoje: todo professor da turma vê o texto no boletim.
- **B:** na tela do boletim, só quem vê o texto no quadro (professor da disciplina, coordenação, administração); o boletim impresso entregue à família continua com o texto.
- **C:** como a B, e só a coordenação e o regente imprimem o boletim com o texto.

**Recomendação da equipe:** B, que fecha a lacuna da D-65 sem tirar o texto da família. **Decisão (2026-11-15): B.** Na tela do boletim (JSON e memória de cálculo), a justificativa de cada disciplina só vai a quem a vê no quadro (`autorizacao.Acesso.VeJustificativaDoAjuste`: professor da disciplina pelo vínculo atual, regente, coordenação, administração); os demais recebem `justificativa: null`, com o resto do ajuste igual. O filtro é do servidor; os ramos `...SemJustificativa` de `MemoriaDeCalculo.tsx` passam a valer. **Consequência registrada:** o boletim impresso (`boletim.html`) continua com o texto para quem pode imprimir (a alternativa C, que restringiria a impressão, não foi escolhida); por isso qualquer professor da turma com acesso ao boletim ainda pode imprimir e ler o texto no HTML. A impressão já está no mínimo obrigatório da auditoria (`boletim`, `exportacao`, com o aluno em `alunos_ids`) e continua registrada, com teste. Entrevista: [2026-11-15-decisoes-m8](entrevistas/2026-11-15-decisoes-m8.md).

**Origem:** revisão de segurança e LGPD das D-64 a D-67 (2026-11-15).

### D-69 · Frequência da turma por disciplina: falta por aula ou por dia 🟢
**Pergunta:** na turma por disciplina, a falta de um aluno conta **por aula** (cada aula faltada é uma falta) ou **por dia** (um dia com qualquer falta conta como uma falta)?

**Exemplo:** num período, 10 dias letivos com 2 aulas de Matemática cada. O aluno falta às duas aulas de um dia e a uma aula do outro. O quadro de médias mostra 70,0% (3 aulas faltadas sobre 10 dias, `FaltasDaTurma` em `internal/repositorio/quadro.go`), e o alerta "frequência em risco" conta 2 dias com falta e mostra 80,0%, e deixa o aluno de fora. O demo não tem esse caso.

**Impacto:** o mesmo aluno aparece com duas frequências diferentes na mesma turma. Só ocorre com mais de uma aula por dia na mesma disciplina; na turma com regente (uma marcação por dia) os dois critérios coincidem.

**Alternativas:**
- **A:** frequência por aula: cada falta em cada aula conta.
- **B:** frequência por dia: um dia com qualquer falta conta como uma.
- **C:** por aula sobre o total de aulas (o denominador também passa a ser de aulas, e não de dias).

**Recomendação da equipe:** C, conforme a [ADR-0015](../arquitetura/adr/0015-aula-e-grade-horaria.md) (a chamada é por aula e a frequência por disciplina sai da grade horária e dos dias letivos) e a D-23 (turma por disciplina): numerador e denominador na mesma unidade, e o quadro e o alerta passam a mostrar o mesmo número. **Provisório:** o comportamento atual (alerta por dias, quadro por aulas). **Decisão (2026-11-15): A** ("frequência por aula: cada falta em cada aula conta"), com o denominador em aulas dadas (D-71 A). Aplicada no código no mesmo dia (registro na D-71). Entrevista: [2026-11-15-decisoes-m8](entrevistas/2026-11-15-decisoes-m8.md).

**Origem:** revisão do guardião do cálculo das D-64 a D-67 (2026-11-15).

### D-70 · Limiar do alerta "frequência em risco" e a frequência mínima do perfil ⏳
**Pergunta:** o limiar do alerta "frequência em risco" deve continuar em 80% para todas as escolas, ou acompanhar a frequência mínima do perfil de avaliação?

**Exemplo:** o modelo do Brasil exige 75% de frequência, e o alerta avisa a coordenação com 80%, cinco pontos antes. Num perfil com mínimo de 80% ou mais (como se espera para o Paraguai e a Argentina, M11), o aluno com 79% já reprova por frequência, mas o alerta só olha abaixo de 80%, e um aluno com 80% a 84% reprovaria sem nunca aparecer "em risco".

**Impacto:** o aviso perde a função de antecipar a reprovação nas escolas com mínimo alto.

**Alternativas:**
- **A:** manter 80% fixo (RF-ANA-05), como hoje.
- **B:** o limiar passa a ser a frequência mínima do perfil mais uma margem (por exemplo, 5 pontos).
- **C:** o limiar vira um item do perfil de avaliação, com padrão 80%.

**Recomendação da equipe:** decidir no M11 com o `especialista-metodologia-regional`, quando os mínimos de Paraguai e Argentina estiverem conferidos nas fontes; a tendência é a C. **Provisório:** 80% fixo. **Resposta (2026-11-15): adiada para o M11.** Segue como item a decidir com o `especialista-metodologia-regional` (backlog e contrato do M11); o 80% fixo continua até lá. Entrevista: [2026-11-15-decisoes-m8](entrevistas/2026-11-15-decisoes-m8.md).

**Origem:** revisão do guardião do cálculo das D-64 a D-67 (2026-11-15).

### D-71 · Frequência com a falta contada por aula: sobre os dias letivos ou sobre as aulas dadas 🟢
**Pergunta:** com a falta contada por aula (D-69 A), a frequência da turma por disciplina é calculada sobre os dias letivos ou sobre as aulas dadas?

**Exemplo:** 10 dias com 2 aulas de Matemática cada; o aluno falta às duas aulas em 6 dias, ou seja, 12 faltas. Sobre os dias: (10 − 12) / 10 = −20%. Sobre as aulas: (20 − 12) / 20 = 40%.

**Impacto:** com o denominador em dias, um aluno que falta a todas as aulas de vários dias fica com frequência negativa, o que o alerta e o quadro não podem mostrar. Só ocorre com mais de uma aula por dia na mesma disciplina.

**Alternativas:**
- **A:** sobre as aulas dadas (a C da D-69).
- **B:** sobre os dias, limitada a 0%.

**Recomendação da equipe:** A, conforme a [ADR-0015](../arquitetura/adr/0015-aula-e-grade-horaria.md): numerador e denominador na mesma unidade. **Decisão (2026-11-15): A.** Entrevista: [2026-11-15-decisoes-m8](entrevistas/2026-11-15-decisoes-m8.md).

**Registro do que foi feito:** "aula dada" é a aula (linha de `aula`) com chamada lançada para o aluno, em dia letivo; a chamada parcial não é pendência (ADR-0015, item 5), então cada marcação conta uma aula, como hoje cada dia com marcação contava um dia. A mesma contagem (`COUNT(*)` de `chamada`, numerador e denominador) alimenta `FaltasDaTurma` (quadro, boletim, resultado final e painel, via `apuracao`; o fechamento grava só a nota, não a frequência) e `AlunosFrequenciaRiscoDaTurma` (alerta), que antes contava dias com `COUNT(DISTINCT dl.id)`. A fórmula continua só em `calculo.CalcFrequencia`, que agora limita o resultado a 0,0 a 100,0. O alerta passou a mostrar a mesma frequência do quadro. Na turma com regente há uma aula por dia, e nenhum valor mudou. Exemplos: 10 dias × 2 aulas e 12 faltas = 40,0% (e o aluno entra no alerta); 3 faltas em 20 aulas = 85,0% no quadro e no alerta (não entra). Testes (CT-M8-17): `TestCTM8_17_CalcFrequenciaPorAula`, `TestCTM8_17_QuadroPorAula`, `TestCTM8_17_PainelPorAula`, `TestFrequenciaPorAula`, `TestFrequenciaPorAulaFaltaJustificada`, `TestFrequenciaPorAulaFaltaJustificadaNoAlerta` e `TestFrequenciaPorAulaTurmaPorDisciplina`. **Consequência declarada na revisão:** a frequência de períodos **já fechados** também muda (no 7ºA, o 2º período de 93,5% para 94,7% e o 3º de 93,3% para 94,6% no painel), porque nenhuma tabela guarda a frequência no fechamento; ver a D-73.

**Origem:** resposta do responsável à D-69 (2026-11-15).


### D-72 · Faltas e frequência por disciplina ou do aluno no dia 🟢
**Resposta do responsável (2026-11-15):** **B**, faltas e frequência por disciplina, sobre as aulas daquela disciplina. A reprovação usa a frequência total (D-75). Implementação no [contrato do M8b](../arquitetura/marcos/m8b-frequencia-por-disciplina.md). Registro: [entrevista de 2026-11-15](entrevistas/2026-11-15-decisoes-m8.md).

**Pergunta:** a frequência do aluno deve ser calculada por disciplina, ou ser uma só, do aluno, sobre todas as aulas que a turma deu?

**Exemplo:** no 7ºA, com chamada nas 8 disciplinas e 5 aulas por dia, o aluno A07 falta um dia inteiro. Hoje ele aparece com 5 faltas na linha de **cada** disciplina do boletim, e com a mesma frequência em todas, porque `FaltasDaTurma` (`internal/repositorio/quadro.go`) agrupa por aluno e período, sem a disciplina. Uma falta em Matemática no mesmo dia aparece também em Português.

**Impacto:** o número mostrado por disciplina não é o da disciplina. O demo esconde o caso, porque só Matemática tem chamada no 7ºA.

**Alternativas:**
- **A:** uma frequência global do aluno, sobre o total de aulas dadas (LDB, art. 24, VI), exibida uma vez no boletim e no quadro.
- **B:** faltas e frequência por disciplina, sobre as aulas daquela disciplina ([ADR-0015](../arquitetura/adr/0015-aula-e-grade-horaria.md): "a frequência e as faltas passam a ser por disciplina"; D-23).

**Recomendação da equipe:** B, que é o que a ADR-0015 e a D-23 já dizem, com a reprovação pela frequência global da LDB a confirmar com o `especialista-metodologia-regional`. Na Argentina, a falta é contada por dia (lacuna L8 em [modelos-regionais](modelos-regionais.md)), o que pode pedir a A como opção do perfil. **Provisório:** o comportamento atual (agrupamento por aluno e período, sem a disciplina).

**Origem:** revisão do guardião do cálculo da D-71 (2026-11-15).

### D-73 · A frequência de um período fechado deve congelar? 🟢
**Resposta do responsável (2026-11-15):** **B**, a frequência congela junto com a nota no fechamento. Implementação no [contrato do M8b](../arquitetura/marcos/m8b-frequencia-por-disciplina.md); o momento do congelamento na turma com regente é a D-76.

**Pergunta:** quando o período é fechado, a frequência do período deve ficar guardada como a nota, ou continuar sendo recalculada da chamada?

**Exemplo:** o 2º bimestre do 7ºA foi fechado com 93,5% de frequência na turma; depois da D-71, o painel mostra 94,7% para o mesmo bimestre. O mesmo vale para uma chamada corrigida depois do fechamento.

**Impacto:** o boletim de um período fechado pode mudar de frequência sem que nenhuma nota mude, e o boletim já entregue à família deixa de bater com o do sistema.

**Alternativas:**
- **A:** não congela (como hoje; a RN-05 congela só a nota).
- **B:** congela junto com a nota no fechamento.

**Recomendação da equipe:** B, se o boletim do período fechado for documento entregue à família: o que foi entregue não pode mudar sozinho. Exige gravar as faltas e as aulas dadas no fechamento (migração) e auditar a correção de chamada depois do fechamento. **Provisório:** A.

**Origem:** revisão do guardião do cálculo da D-71 (2026-11-15).

### D-74 · O limite de 5 alertas de frequência em risco 🟢
**Resposta do responsável (2026-11-15):** **A**, do mais em risco para o menos, mantendo o limite de 5. Implementação no [contrato do M8b](../arquitetura/marcos/m8b-frequencia-por-disciplina.md).

**Pergunta:** o painel deve mostrar só 5 alunos em risco de frequência, ou todos, ou os mais em risco primeiro?

**Exemplo:** no 4ºB, 4 alunos estão abaixo de 80% e um deles fica de fora do painel, que mostra no máximo 5 alertas (`internal/servico/analise/analise.go`). A ordem agora é pelo nome, então, com mais de 5 em risco, os de maior risco podem sumir.

**Alternativas:**
- **A:** ordenar do mais em risco para o menos, mantendo o limite.
- **B:** mostrar todos.
- **C:** como hoje (limite de 5, ordem por nome).

**Recomendação da equipe:** A. **Provisório:** C.

**Origem:** revisão do guardião do cálculo da D-71 (2026-11-15).

### D-75 · Reprovação por frequência: total do aluno ou por disciplina 🟢
**Pergunta:** com a frequência por disciplina (D-72 B), a reprovação por falta usa a frequência total do aluno ou a de cada disciplina?

**Exemplo:** no 7ºA, o aluno tem 70% em Educação Física e 90% nas outras sete disciplinas; a total, somando todas as aulas, é de cerca de 87%. Pela total, ele não reprova; por disciplina, reprova em Educação Física.

**Alternativas:**
- **A:** frequência total, de todas as disciplinas juntas (LDB, art. 24, VI: 75% "do total de horas letivas"); a frequência por disciplina é informativa.
- **B:** a de cada disciplina.

**Resposta do responsável (2026-11-15):** **A**. Na turma com regente as duas coincidem. A unidade da falta por perfil (Argentina, lacuna L8) fica para o M11. Implementação no [contrato do M8b](../arquitetura/marcos/m8b-frequencia-por-disciplina.md).

**Origem:** pergunta da equipe ao registrar a D-72 B (2026-11-15).

### D-76 · Turma com regente: quando congela a frequência do período 🟢
**Pergunta:** na turma com regente, a chamada é uma por dia e vale para todas as disciplinas, mas cada disciplina é fechada separadamente. A frequência do bimestre congela no primeiro fechamento, no último, ou cada disciplina congela a sua?

**Exemplo:** a professora fecha Português no dia 10, corrige uma falta no dia 12 e fecha as demais no dia 15.

**Alternativas:**
- **A:** congela quando a última disciplina do período fecha (dia 15); a correção do dia 12 entra.
- **B:** congela no primeiro fechamento (dia 10); a correção não entra.
- **C:** cada disciplina congela a sua cópia; Português fica sem a correção e as demais com ela.

**Recomendação da equipe:** A.

**Resposta (2026-11-15): A.** A frequência do período congela quando a última disciplina fecha. É o comportamento já implementado no M8b (`apuracao.Turma.fechamentoQueCongelaATurma`); nada muda no código.

**Origem:** contrato do M8b (2026-11-15).

### D-77 · Aviso ao corrigir a chamada de um período fechado 🟢
**Pergunta:** ao corrigir a chamada de um bimestre já fechado, a tela deve avisar que a frequência desse bimestre no boletim não muda mais (D-73 B)?

**Alternativas:**
- **A:** aviso em texto, sem bloquear a correção.
- **B:** sem aviso.

**Recomendação da equipe:** A.

**Resposta (2026-11-15): B.** Sem aviso na tela de chamada. É o comportamento já entregue no M8b; nada muda no código.

**Origem:** contrato do M8b (2026-11-15).

### D-78 · Frequência por disciplina no boletim da família 🟢
**Pergunta:** na turma por disciplina, o boletim da família deve mostrar a frequência de cada disciplina, com a frase "a reprovação por falta considera a frequência total em todas as disciplinas"?

**Alternativas:**
- **A:** mostra a frequência de cada disciplina e a frase.
- **B:** mostra só a frequência total.

**Recomendação da equipe:** A.

**Resposta (2026-11-15): A.** O boletim da turma por disciplina mostra a frequência de cada disciplina e a frase sobre a frequência total, na tela e no impresso. Já implementado no M8b (`boletim.mostraFrequenciaPorDisciplina`); nada muda no código.

**Origem:** contrato do M8b (2026-11-15).

### D-79 · Alerta "frequência em risco": nome do aluno e corte em 5 alertas 🟢
**Pergunta (1), o texto do alerta:** o alerta "frequência em risco" mostra só a frequência ("frequência em risco: 59,5%"), sem dizer de quem é. A coordenação precisa que o alerta diga o nome do aluno, para agir sem abrir outra tela?

**Pergunta (2), o corte em 5:** o painel mostra no máximo 5 alertas (D-74 A), dos mais graves para os menos. Isso pode deixar um aluno em risco sem alerta. Aceita assim, ou o painel deve mostrar todos os alunos abaixo do limite, ou o corte deve avisar quantos ficaram de fora?

**Exemplo concreto:** no cenário do CT-M8b-04, cinco alunos ocupam os alertas (59,5%, 59,5%, 60,7%, 78,6% e 79,8%) e um sexto aluno, também com 79,8%, fica sem alerta, só porque o desempate é pelo número de chamada. Os dois estão igualmente abaixo de 80%, mas só um aparece. Isso também aconteceu, num empate, no 4ºB do demo.

**Alternativas:**
- **A:** manter como está (provisório): texto sem nome e corte em 5.
- **B:** acrescentar o nome do aluno ao texto e manter o corte em 5.
- **C:** B, mais um aviso "e mais N alunos com frequência em risco" quando o corte esconder alguém.
- **D:** C, com um link para a lista completa da turma.

**Recomendação da equipe:** C. O nome permite agir direto, e o aviso evita a falsa impressão de que só 5 alunos estão em risco. Não muda nenhum cálculo.

**Resposta (2026-11-15): C.** O alerta de frequência passa a dizer o nome do aluno, e o painel avisa "e mais N alunos com frequência em risco" quando o corte em 5 esconder alguém. O limite de 5, a ordem por risco (D-74 A) e o limiar de 80% (D-70) não mudam. Implementada no branch `feat/d79-alerta` (serviço `analise`, API e painel); o `seguranca-lgpd` revisa o nome no painel. Confirmação da autorização: quem tem vínculo na turma já vê o nome dos alunos na chamada (`autorizacao.Turma`), e o alerta aplica a mesma checagem (404 fora do alcance).

**Impacto:** `analise.ListarAlertas` (corte e texto), o texto do dicionário (RNF de idioma) e o painel inicial. Quanto ao nome: mostrar nome de aluno no painel exige conferir a autorização por vínculo, que o alerta já aplica (404 fora do alcance); o `seguranca-lgpd` revisa se a resposta for B, C ou D. O limiar de 80% continua com a D-70 (M11).

**Marco:** feito em 2026-11-15, logo depois do M8b, antes do M10 (o texto passa pelo dicionário `pt-BR`/`es`).

**Origem:** revisões do M8b (`guardiao-calculo` e `revisor-design-a11y`, 2026-11-15).

### D-80 · Formato de número e data no alerta e no boletim impresso 🔧
**Situação:** dívida técnica anterior ao M8b, ligada ao **M10** (formato por local, regra inegociável 11). Não é decisão do responsável.

**O que existe:** o alerta mostra a frequência com ponto decimal ("59.5%"), e o boletim impresso mostra a data de nascimento em formato ISO (AAAA-MM-DD). Pelo perfil, número e data deveriam seguir o local da escola (`pt-BR`: "59,5%" e "dd/mm/aaaa"; `es`: conforme o perfil).

**Proposta:** resolver no M10, junto com o dicionário de idiomas e os formatos por local; nenhum cálculo muda. O M8b não alterou esses formatos de propósito, para a equivalência não misturar mudanças.

**Acréscimos da revisão da D-79 C (`seguranca-lgpd`, 2026-11-15), sem impedir o merge:**
- **Nome no texto do servidor:** o `descricao` do alerta de frequência leva o nome do aluno, que a tela não usa, porque monta o texto pelos campos `aluno` e `frequencia`. Ao resolver esta dívida no M10, tirar o nome desse texto, para o nome ir uma vez só na resposta.
- **`aluno.id` sem uso na tela:** o identificador vai na resposta, como na chamada. Pode sair se nenhum uso aparecer.
- **Teste HTTP do alerta:** cobre o regente e o professor sem vínculo. Faltam o professor de disciplina (200) e o professor de outra turma (404).
- **`Cache-Control: no-store`** nas respostas JSON com dado de aluno: já está entre as pendências pós-merge do M8 e vale para todas as rotas.

**Origem:** revisões do M8b (2026-11-15).

---

### D-81 a D-89 · Perguntas do contrato do M9 (avaliação por prova) 🟢
Todas respondidas em 2026-11-15; a resposta de cada uma está na própria seção.

**Origem:** [contrato do M9](../arquitetura/marcos/m9-avaliacao-por-prova.md#15-perguntas-ao-responsável) e [ADR-0020](../arquitetura/adr/0020-avaliacao-por-prova-na-fase-1.md), escritos em 2026-11-15. São os pontos que a especificação (RN-11 a RN-14), as ADRs e as decisões D-39, D-44 e D-45 não respondem. Cada um tem um **provisório**, que o código usa até a resposta, concentrado num ponto só para a troca ser pequena. Nenhum afeta o modelo Brasil por objetivos. A D-89 e as sub-perguntas da D-82, da D-84 e da D-88 vieram do parecer do `guardiao-calculo` sobre o contrato, no mesmo dia.

### D-81 · Aluno que falta no dia da prova: zero ou fora da média? 🟢
**Resposta (2026-11-15): A.** A prova faltada **fica fora da média** por padrão (provisório confirmado). O professor marca "ausente"; a falta da chamada não marca a prova sozinha.
- **Pergunta:** quando o aluno falta no dia da prova, o que o sistema sugere ao professor: a falta vale zero ou fica fora da média? O professor pode trocar em cada prova (RN-11). E a falta lançada na chamada daquele dia deve marcar o aluno como "ausente" na prova sozinha?
- **Exemplo:** prova de Matemática valendo 10, peso 2. O aluno A07 faltou. Com "fica fora", a média dele é a dos outros trabalhos; com "vale zero", a prova entra com 0.
- **Alternativas:** **A:** padrão "fica fora"; a ausência é marcada à mão. **B:** padrão "vale zero"; à mão. **C:** A, e a falta da chamada marca a ausência sozinha.
- **Recomendação e provisório:** **A**. "Zero é desempenho, ausência é fato administrativo" (especificação), e muitas escolas aplicam segunda chamada. A C erra quando a prova é aplicada em outro dia, o que a especificação permite ("não precisa ser dia letivo").
- **Precisa antes do:** M9a.

### D-82 · Recuperação por média, além da substitutiva e da paralela? 🟢
**Resposta (2026-11-15): B.** As quatro formas entram como opções do perfil: substitutiva, paralela, média aritmética e média com teto (teto configurável). **Sub-pergunta 1: A**, sem média no bimestre a recuperação não cria nota ("—"). **Sub-pergunta 2: A**, a falta na recuperação nunca vale zero, em nenhuma forma. O teto em nota contra a combinação em percentual segue a D-89 A.
**Detalhamento (T15, 2026-11-19 e 2026-11-20):** [contrato do M9, 3.9](../arquitetura/marcos/m9-avaliacao-por-prova.md#39-recuperação-do-período-m9b). A média é feita nos percentuais e convertida uma vez, e o teto limita a nota convertida, o que dá o mesmo que limitar o percentual. Com a D-98 a, a "média aritmética" e a "média com teto" viraram a forma `media`, com teto opcional (pesos 1 e 1, sem e com teto). Perguntas derivadas: [D-93](#d-93--a-recuperação-ou-o-exame-podem-baixar-a-nota-) (a recuperação por média pode baixar a nota?) e [D-95](#d-95--quem-pode-fazer-a-recuperação-do-período-) (quem pode fazer a recuperação).
- **Pergunta:** a especificação (RN-13) lista quatro formas de recuperação; a ADR-0017 ficou só com a substitutiva e a paralela. A escola precisa também da "média aritmética" e da "média com teto"?
- **Exemplo:** média do bimestre 4,0 e recuperação 8,0. Substitutiva: 8,0. Média aritmética: 6,0. Média com teto 6,0: 6,0 (nunca passa de 6,0, mesmo com 10 na recuperação).
- **Alternativas:** **A:** só substitutiva e paralela. **B:** A mais "média aritmética" e "média com teto", com o teto configurável.
- **Recomendação:** **B**, porque as duas são comuns no Brasil e cabem como opções fechadas e testadas. **Provisório: A** (as duas ficam fora até a resposta).
- **Se a resposta for B:** a "média com teto" tem o teto dado em nota (6,0), mas o sistema combina percentuais antes de converter na escala. No Brasil (0 a 10) o resultado é o mesmo; numa escala de faixas, a questão é a mesma da D-89 e se resolve junto.
- **Sub-pergunta 1, recuperação sem média:** o aluno que não tem média no bimestre ("—", nenhuma prova nem objetivo avaliado) e faz a recuperação ganha nota com ela?
  - Exemplo: A15 faltou às duas provas do 1º bimestre (ausência que fica fora), não tem média e fez a recuperação, tirando 7,0.
  - Alternativas: **A:** não; a recuperação só substitui uma média que existe, e A15 continua "—". **B:** sim; a recuperação vira a nota do bimestre (7,0).
  - Recomendação e provisório: **A**. A RN-13 fala em substituir a média "quando for maior", o que supõe uma média.
- **Sub-pergunta 2, falta na recuperação:** quem falta na recuperação fica como estava, inclusive na recuperação "paralela", em que ela conta como mais uma prova?
  - Exemplo: na paralela, P1 4,0 e T1 5,6 (peso 1 cada) dão 4,8, e a recuperação tem peso 2. Se A20 falta à recuperação e a falta vale zero, a média cai para (4,0 + 5,6 + 0) ÷ 4 = 2,4. Se a falta fica fora, continua 4,8.
  - Alternativas: **A:** a falta na recuperação nunca vale zero, em nenhuma forma. **B:** na paralela, segue a regra da prova (o professor escolhe zero ou fora).
  - Recomendação e provisório: **A**. Quem não fez a recuperação não deve ficar pior do que estava.
- **Precisa antes do:** M9b.

### D-83 · Recuperação na disciplina mista e exame na disciplina por objetivos 🟢
**Resposta (2026-11-15): A.** Na mista, a recuperação substitui a nota do bimestre inteira; o exame final vale nas três modalidades.
**Detalhamento (T15, 2026-11-19):** contrato do M9, 3.9 e 3.10. Nas formas por média, a recuperação também se combina com o bimestre inteiro. A recuperação na disciplina só por objetivos não estava na pergunta: [D-94](#d-94--recuperação-na-disciplina-avaliada-só-por-objetivos-).
- **Pergunta:** na disciplina mista, a recuperação substitui a nota do bimestre inteira ou só a parte das provas? E a disciplina avaliada por objetivos pode ter exame final?
- **Exemplo:** mista 50/50: objetivos 5,0 e provas 4,0 dão 4,5. Recuperação 7,0. Bimestre inteiro: 7,0. Só a parte das provas: (5,0 + 7,0) ÷ 2 = 6,0.
- **Alternativas:** **A:** substitui o bimestre inteiro; o exame vale nas três modalidades. **B:** substitui só a parte das provas; exame nas três. **C:** A, mas sem exame na disciplina por objetivos.
- **Recomendação e provisório:** **A**. É a leitura literal da RN-13 ("substitui a média do bimestre"), e o exame é do ano, e não do método.
- **Precisa antes do:** M9b.

### D-84 · Nota final e aprovação depois do exame final 🟢
**Resposta (2026-11-15): A.** A nota do exame substitui a final e aprova com a mesma nota do ano; C e D ficam como opções do perfil. **Sub-pergunta 1: A**, o aluno abaixo da frequência mínima faz o exame, mas continua "reprovado por frequência". **Sub-pergunta 2: A**, a reabertura de um bimestre não anula o exame; ele deixa de contar se a média nova já aprovar.
**Detalhamento (T15, 2026-11-19):** contrato do M9, 3.10: `exame_nota_final` com `nota_do_exame` (A, padrão), `media_com_exame` (C, com a nota própria `exame_nota_aprovacao`) e `limitada_a_aprovacao` (D). Perguntas e decisões derivadas: [D-93](#d-93--a-recuperação-ou-o-exame-podem-baixar-a-nota-) (o exame nunca baixa a nota), [D-96](#d-96--aprovação-pelo-conselho-de-classe-) (conselho de classe depois do exame), [D-97](#d-97--média-do-ano-no-exame-da-opção-c-) (média do ano na C) e [D-98](#d-98--opções-extras-da-recuperação-e-do-exame-no-m9b-) (pesos na C e nota própria também na A).
- **Pergunta:** depois do exame final, qual nota fica no boletim e com quanto o aluno passa?
- **Exemplo:** aprovação 6,0. Média do ano 5,2; exame 6,5.
- **Alternativas:** **A:** a nota do exame substitui a final, e aprova com a mesma nota do ano (6,5, aprovado). **B:** o maior entre a média e o exame. **C:** a média entre a média do ano e o exame, com nota própria para aprovar (ex.: (5,2 + 6,5) ÷ 2 = 5,85 ≥ 5,0, aprovado com 5,9). **D:** A, mas a nota final fica limitada à nota de aprovação (aprovado com 6,0).
- **Recomendação e provisório:** **A** como padrão, com **C** e **D** como opções do perfil se a primeira escola brasileira as usar. A é o que os modelos do Paraguai e da Argentina sugerem ([modelos-regionais.md](modelos-regionais.md), PY-05 e AR-05; lacuna L7).
- **Sub-pergunta 1, exame com falta acima do limite:** o aluno que já está abaixo da frequência mínima pode fazer o exame?
  - Exemplo: média 5,2 e frequência total 70% (mínima 75%). O exame dá 7,0.
  - Alternativas: **A:** faz o exame, a nota aparece, mas o resultado continua "reprovado por frequência" (o exame não corrige falta). **B:** não faz o exame; o sistema não o lista.
  - Recomendação e provisório: **A**. A nota fica registrada para o caso de a frequência ser revista (por exemplo, uma falta justificada lançada depois).
- **Sub-pergunta 2, exame depois de reabrir um bimestre:** se a escola reabre um bimestre depois do exame e a média do ano muda, o exame continua valendo?
  - Exemplo: média 5,2, exame 6,5, aprovado com 6,5. A escola reabre o 3º bimestre, corrige uma nota, e a média vai para 5,6.
  - Alternativas: **A:** o exame continua valendo enquanto o aluno continuar abaixo da aprovação (aprovado com 6,5); se a média nova já aprovar, o exame deixa de contar e aparece só no histórico. **B:** a reabertura anula o exame, que precisa ser lançado de novo.
  - Recomendação e provisório: **A**. O exame é um fato (o aluno fez a prova), e a reabertura só corrige o bimestre.
- **Precisa antes do:** M9b.

### D-85 · Promovido com pendência: limite, falta e "acompanhar no ano seguinte" 🟢
**Resposta (2026-11-15): A.** Limite configurável (padrão 2), só para reprovação por nota; o "acompanhar no ano seguinte" fica para depois da rematrícula (Fase 2).
- **Pergunta:** na opção "promovido com pendência" (D-44), até quantas disciplinas o aluno pode dever? A pendência vale para quem reprovou por falta? E o responsável aceita deixar o "acompanhar no ano seguinte" para quando o sistema reconhecer o aluno de um ano para o outro (rematrícula, Fase 2 do roadmap)?
- **Exemplo:** aluno reprovado em Matemática e Ciências, com 90% de frequência: "promovido com pendência em Matemática e Ciências". Com três disciplinas, ou com 70% de frequência: reprovado.
- **Alternativas:** **A:** limite configurável (padrão 2), só por nota, "acompanhar" depois. **B:** sem limite. **C:** A, mas o "acompanhar" já na Fase 1, o que exige criar antes a rematrícula.
- **Recomendação e provisório:** **A**. O "acompanhar" precisa saber que o aluno do 7º ano de 2027 é o mesmo do 6º de 2026, e hoje cada ano tem o seu cadastro.
- **Precisa antes do:** M9c.

### D-86 · Informe descritivo: por disciplina ou geral, e quem vê 🟢
**Resposta (2026-11-15): A.** Um informe por aluno × disciplina, escrito por quem ensina; na tela, o professor de outra disciplina não vê o texto (como D-65 e D-68); a família vê todos no boletim.
- **Pergunta:** o informe descritivo (D-45) é um texto por disciplina ou um texto geral por aluno? Quem vê o texto, além da família?
- **Exemplo:** "Logra leer textos breves con fluidez…". Por disciplina, cada professor escreve o seu; geral, o regente escreve um só.
- **Alternativas:** **A:** um por aluno × disciplina, escrito por quem ensina; na tela, o professor de outra disciplina não vê (como a justificativa do ajuste, D-65 e D-68). **B:** um geral por aluno, escrito pelo regente ou pela coordenação. **C:** os dois.
- **Recomendação e provisório:** **A**, porque a D-45 diz "escrito pelo professor da disciplina (ou pelo regente)".
- **Precisa antes do:** M9c.

### D-87 · Quem escolhe a modalidade de cada disciplina 🟢
**Resposta (2026-11-15): A.** Administração e coordenação escolhem a modalidade; o professor só vê.
- **Pergunta:** quem decide se uma disciplina é avaliada por objetivos, por notas ou de forma mista?
- **Exemplo:** a escola decide que Matemática do 8ºA passa a ser por provas no 2º bimestre.
- **Alternativas:** **A:** administração e coordenação; o professor só vê. **B:** também o professor da disciplina. **C:** só a administração.
- **Recomendação e provisório:** **A**. A especificação trata a troca como "decisão pedagógica, não um clique de conveniência".
- **Precisa antes do:** M9a.

### D-88 · Fechar o bimestre por notas exige nota ou "ausente" de todo aluno? 🟢
**Resposta (2026-11-15): A.** O fechamento exige nota, "ausente" ou "dispensado" em toda prova aplicada; prova sem nenhuma nota não bloqueia. **Sub-pergunta: (a)**, o aluno que chegou depois da prova é dispensado à mão, com auditoria e memória de cálculo.
- **Pergunta:** para fechar o bimestre na disciplina por notas, todo aluno precisa ter nota ou "ausente" em cada prova aplicada?
- **Exemplo:** a prova P2 tem nota para 27 dos 28 alunos; A12 ficou sem nada. O fechamento é recusado até a professora lançar a nota ou marcar "ausente".
- **Alternativas:** **A:** exige, como hoje o fechamento exige zero objetivo sem avaliação (RN-05). **B:** fecha, e o aluno sem nota fica sem aquela prova na média, com aviso.
- **Recomendação e provisório:** **A**, pela RN-05. Uma prova sem nenhuma nota lançada não bloqueia o fechamento: ela não foi aplicada. Isso vale também quando a turma inteira faltou: sem nenhuma nota, a prova fica fora da média de todos, mesmo que a falta nela "valha zero" (é o texto da especificação).
- **Sub-pergunta: e o aluno que entrou na turma depois da prova?**
  - **Exemplo:** a P1 de Matemática foi aplicada em 10/03, valendo 10, com a regra "a falta vale zero". O aluno A29 chegou transferido em 02/04. No fechamento do 1º bimestre, A29 não tem nada na P1: pelo provisório A, ele bloqueia o fechamento, e o atalho "Marcar ausente" daria a ele **zero** numa prova que ele não podia ter feito.
  - **Alternativas:**
    - **(a)** a professora marca A29 como "dispensado: não estava na turma" na P1, e a prova fica fora da média dele, sem zero e sem pendência;
    - **(b)** o sistema dispensa sozinho as provas anteriores à entrada do aluno na turma (exige guardar a data de entrada, que o cadastro do aluno não tem hoje: só a data de saída);
    - **(c)** a professora troca a P1 para "a falta fica fora da média" (vale para todos os ausentes da P1, não só para A29).
  - **Recomendação e provisório:** **(a)**. A29 fica fora da P1, sem zero e sem bloquear o fechamento. A dispensa é marcada à mão por quem lança, fica na auditoria e aparece na memória de cálculo. Até a resposta, o atalho "Marcar ausente" do fechamento avisa "nesta prova a ausência vale zero" antes de gravar. Se a resposta for (b), a dispensa automática substitui a manual sem mudar o cálculo.
- **Precisa antes do:** M9a.

### D-89 · Disciplina mista numa escala de faixas: combinar os percentuais ou as notas? 🟢
**Resposta (2026-11-15): A.** Combinar os percentuais e aplicar a tabela de faixas uma vez só, como a ADR-0017. O CT-M9-11 deixa de ser "a confirmar" quanto à regra (os valores do Paraguai continuam "a confirmar" com as escolas).
- **Pergunta:** na disciplina **mista** (parte por objetivos, parte por provas) de uma escola com escala de faixas, como a do Paraguai (1 a 5), a nota do período sai da combinação dos **percentuais** de acerto das duas partes, convertida uma vez na escala, ou da **média das duas notas** já convertidas?
- **Exemplo (Paraguai, 50% / 50%, aprovação com 2):**
  - objetivos 11 de 20 (55%, nota 1) e prova 31/50 (62%, nota 2). Combinando os percentuais: 58,5%, **nota 1, reprovado**. Combinando as notas: (1 + 2) ÷ 2 = 1,5, **nota 2, aprovado**;
  - objetivos 0 de 20 (0%, nota 1) e prova 45/50 (90%, nota 5). Combinando os percentuais: 45%, **nota 1, reprovado**. Combinando as notas: (1 + 5) ÷ 2 = **3, aprovado**.
- **Alternativas:**
  - **A:** combinar os percentuais, como manda a [ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md) (item 3): a tabela de faixas é aplicada uma vez só;
  - **B:** combinar as notas, como diz o texto da RN-12 na especificação;
  - **C:** opção do perfil, escolhida por cada escola.
- **Recomendação e provisório:** **A**. A nota de cada parte já perdeu informação ao passar pela tabela (55% e 59% viram o mesmo 1), e a prática paraguaia de somar os pontos de todo o período e converter uma vez só (lacuna L1 de [modelos-regionais.md](modelos-regionais.md)) vai no mesmo sentido. O responsável aprovou o cálculo em duas etapas (D-40), mas não viu este efeito; por isso a pergunta.
- **Não afeta o Brasil:** com a escala de 0 a 10 proporcional, as duas contas dão exatamente o mesmo número. A outra leitura possível, juntar as notas **já arredondadas**, não é pergunta: a média é sempre exata e arredondada só no fim (regra 4 e D-63).
- **Onde muda, se a resposta for B ou C:** só no cálculo da mista (`ComporPercentual`) e no caso de teste CT-M9-11, com o teste alternativo `TestCTM9_11b_MistaComTabelaCombinaNotas` (2 e 3, aprovados, nos exemplos acima).
- **Precisa antes do:** M11 (modelos regionais), ou antes de qualquer escola com tabela de faixas usar a mista. **Não bloqueia o M9a.**
- **Origem:** parecer do `guardiao-calculo` sobre o contrato do M9 (2026-11-15).
- **Observação (2026-11-20, parecer do `especialista-metodologia-regional` sobre a T15):** a mesma regra vale para a recuperação por média (D-82 B: "segue a D-89 A"), e ali o resultado também vira. Exemplo no perfil da Argentina (aprovação 7): bimestre 0,45 (nota 5) e recuperação 0,80 (nota 8). Combinando os percentuais, (0,45 + 0,80) ÷ 2 = 0,625, **nota 6, reprovado**; combinando as notas, (5 + 8) ÷ 2 = 6,5, **nota 7, aprovado** (CT-M9-34c). A resposta A vale como padrão do sistema, mas **fica a confirmar com cada escola que usa tabela de faixas**, na mista e na recuperação por média, no questionário do M11.

---

### D-90 · Alerta "dias letivos sem chamada" depende do relógio e do fuso do banco 🔧
**Situação:** dívida técnica anterior ao M9, encontrada no passo 2 da equivalência do M9a (2026-11-15). Não é decisão do responsável.

**O que existe:** `DiasLetivosSemChamadaDaTurma` (`internal/repositorio/analise.go`) compara `dl.data < now()`. Com isso:
- o dia de hoje entra na conta assim que começa, antes de o professor ter tido tempo de fazer a chamada;
- a virada do dia segue o fuso da sessão do banco (UTC no contêiner), e não o da escola: às 21h de Brasília, o dia seguinte já conta como "sem chamada".

**Efeito visto:** a mesma base, comparada às 22h53 de 15/11 (01h53 UTC de 16/11), mostrou "54 dias letivos sem chamada lançada" contra 53 na linha de base `linha-de-base-d79`. Nenhuma outra diferença apareceu; não é regressão do M9a.

**Proposta:** contar só os dias anteriores a hoje (`dl.data < current_date`) no fuso da escola, configurado junto com o local do perfil no M10. A ferramenta de equivalência deve tratar esse alerta como dependente do relógio (ver [ferramenta-equivalencia.md](../engenharia/ferramenta-equivalencia.md)).

**Origem:** passo 2 da equivalência do M9a (T9), 2026-11-15.

### D-91 · Um só banco de trabalho e seed de volume 🟢
**Situação:** decidido pelo responsável em 2026-11-19.

**Pergunta:** como trabalhar com os bancos de desenvolvimento e que massa de dados usar para validar comportamento e telas?

**Resposta:**
- **Um só banco de trabalho**, o `alcance_demo`, para desenvolvimento, demonstração e capturas. Enquanto os dados forem fictícios, ele pode ser apagado e recriado sem backup ("nesse momento não precisamos de backup do banco pois os dados são fictícios"). O backup volta a ser obrigatório quando entrar dado real (a planilha de 2026 no M6, ou uma escola homologando).
- **Seed de escola média:** 1º ao 9º ano, 2 turmas por série (18 turmas), 28 alunos por turma (cerca de 500), com o ano letivo inteiro: chamada diária, conteúdo, objetivos e avaliação, e notas nas disciplinas por prova.
- **Junto com a demonstração atual, no mesmo banco**, e as capturas rodam sobre ele: as telas ficam com listas e grades cheias, e os seletores de turma, mais longos.

**O que continua separado** 🔧: `alcance_teste`, em que cada teste cria e descarta o próprio esquema, para um teste nunca sujar o banco de trabalho; e `alcance_equiv_demo`, a base da equivalência, que não pode ser recriada porque a linha de base depende dos UUIDs dele ([ferramenta-equivalencia.md](../engenharia/ferramenta-equivalencia.md)).

**Implementação (2026-11-19):**
- `ferramentas/demo/volume.go` cria 18 turmas, de 1ºD a 9ºE (as letras D e E não colidem com as turmas da demonstração).
- Cada turma tem 28 alunos, 504 no total, e há 26 professores.
- Os dados cobrem de 9/2 a 24/10/2026: chamada e conteúdo, objetivos e avaliação, e notas em Matemática e Língua Portuguesa dos anos finais.
- Os bimestres 1º a 3º estão fechados.
- O seed leva cerca de 2 min. O banco fica com 273 MB, e o quadro de médias de uma turma cheia responde em cerca de 80 ms.
- Detalhes e tempos em [ambiente-de-desenvolvimento.md](../engenharia/ambiente-de-desenvolvimento.md).

**Fica a medir:** o caso do RNF-01 (60 objetivos × 30 alunos), porque o seed tem 4 objetivos por período.

**Origem:** conversa com o responsável, 2026-11-19, durante o fechamento do M9a.

### D-92 · Lastro em repositório próprio ⚪
**Situação:** decidida em 2026-11-19 e **revertida em 2026-11-25** pela [D-99](#d-99--o-financeiro-passa-a-ser-módulo-do-alcance-) e pela [ADR-0027](../arquitetura/adr/0027-financeiro-modulo-do-alcance.md): o financeiro passou a ser módulo do Alcance, e a documentação voltou para `docs/projeto-financeiro/`, neste repositório. Mantida como histórico.

**Pergunta:** a documentação do Lastro continua em `docs/projeto-lastro/`, neste repositório, ou ganha um repositório próprio? A ADR-0007 deixava a escolha para quando o produto começasse.

**Resposta:** repositório próprio ("embora seja acoplado ao projeto Alcance, é um outro projeto"). O responsável pediu que o Claude fizesse a mudança e escolheu a pasta `D:\Projeto-Escolar-Lastro`, com repositório no Gitea. O repositório foi criado como `Projeto-Escola-Lastro`, no padrão do nome novo do Alcance (`Projeto-Escola-Alcance`, renomeado pelo responsável no mesmo dia).

**Consequências:** [ADR-0021](../arquitetura/adr/0021-lastro-em-repositorio-proprio.md). O histórico dos documentos foi levado com `git subtree split`, e `docs/projeto-lastro/` saiu deste repositório. As decisões L-01 em diante, abaixo, ficam aqui até serem levadas para lá.

**Origem:** conversa com o responsável, 2026-11-19.

### D-93 · A recuperação ou o exame podem baixar a nota? 🟢
**Resposta (2026-11-20): A nos dois itens.** A recuperação e o exame nunca baixam a nota; na opção C sem aprovação, a nota final continua a média do ano. **A alternativa B foi descartada** nos dois itens.
- **Consequência:** [contrato do M9](../arquitetura/marcos/m9-avaliacao-por-prova.md#39-recuperação-do-período-m9b), 3.9, 3.10 e 5.3 a 5.4: `AplicarRecuperacao` e `AplicarExame` ficam com a maior entre a nota anterior e a conta. Casos: CT-M9-20d (c), 33 (b, j), 34 (d, e), 35 (c, d) e **35 (e)**: na 2ª oportunidade, (5,2 + 5,0) ÷ 2 = 5,1 aprova (nota própria 5,0), mas 5,1 é menor que a média 5,2, e a nota final fica **5,2** (com a B, que foi descartada, seria 5,1).
- **Vale também na opção A com nota própria** (rodada 3 da T15, 2026-11-20): a D-98 c aceita uma nota própria menor que a aprovação do ano, e então um exame entre a nota própria e a média aprova. A nota final continua a média. Casos: **CT-M9-24 (r)**, nota própria 4,0, média 5,5, exame 4,5: aprovado com **5,5** (com a B, 4,5); **CT-M9-26 (d)**, Argentina, nota própria 4, média 5, exame 4/10: aprovado com **5** (com a B, 4), a confirmar.
- **Pergunta:** quando o aluno faz a recuperação por média (aritmética ou com teto), ou o exame final na opção C (média entre a média do ano e o exame), a conta pode dar **menos** do que a nota que ele já tinha. O sistema fica com a conta ou com a nota maior? E, na opção C, quem não alcança a nota própria fica com qual nota final?
- **Exemplos:**
  1. Média aritmética: bimestre 5,0, recuperação 3,0. A conta dá (5,0 + 3,0) ÷ 2 = **4,0**, abaixo dos 5,0 que o aluno tinha.
  2. Média com teto 6,0: o aluno com 6,5 no bimestre fez a recuperação para melhorar e tirou 9,0. A conta dá (6,5 + 9,0) ÷ 2 = 7,75, limitada a **6,0**, abaixo dos 6,5.
  3. Exame na opção C (nota própria 5,0, aprovação do ano 6,0): média do ano 5,8, exame 4,4. A conta dá (5,8 + 4,4) ÷ 2 = **5,1**: o aluno aprova, mas com nota menor que a média que já tinha.
  4. Exame na opção C sem aprovação: média 3,0, exame 6,0. A conta dá 4,5, abaixo da nota própria 5,0: o aluno continua reprovado. A nota final no boletim é 3,0 ou 4,5?
- **Alternativas:**
  - **item 1** (exemplos 1 a 3): **A:** a recuperação e o exame nunca baixam a nota: fica a maior entre a nota anterior e a conta (5,0; 6,5; aprovado com 5,8). **B:** vale a conta ao pé da letra (4,0; 6,0; aprovado com 5,1);
  - **item 2** (exemplo 4): **A:** a nota final continua a média do ano (3,0), e o exame aparece ao lado, como já vale na opção A do exame (D-84). **B:** a nota final passa a ser a conta (4,5).
- **Recomendação:** **A nos dois itens**, a resposta escolhida. A RN-13 diz que a recuperação substitui a média "quando for maior", e a resposta da D-82 diz que quem falta à recuperação não fica pior do que estava: seria estranho quem a fez ficar pior. No exemplo 4, é a regra que o responsável já aprovou na D-84 A ("sem aprovação, a nota final continua a média").
- **Não afeta o modelo Brasil atual:** ele não tem recuperação nem exame ligados.
- **Origem:** T15 do M9b, `arquiteto`, 2026-11-19: as respostas da D-82 e da D-84 criaram as formas por média, que a especificação descreve só pela conta. A pergunta de quem pode fazer a recuperação, que a B levantaria, virou a D-95.

### D-94 · Recuperação na disciplina avaliada só por objetivos 🟢
**Resposta (2026-11-20): A.** Na disciplina avaliada só por objetivos, a recuperação é reavaliar os objetivos; a prova de recuperação vale só nas modalidades por notas e mista.
- **Consequência:** contrato do M9, 3.9: criar instrumento de recuperação em período por objetivos continua 422 `MODALIDADE_INCOMPATIVEL`; `nota_fechada` tem `CHECK (recuperacao_numerador IS NULL OR modalidade <> 'objetivos')`; `NotaDoPeriodoComposta` por objetivos ignora todos os instrumentos, inclusive os de recuperação. A forma de recuperação do perfil não tem efeito nesse período. A alternativa B foi descartada: ela exigiria aceitar instrumentos num período por objetivos, e a forma `paralela` nem teria sentido ali, porque não há `P_notas` para a recuperação entrar.
- **Pergunta:** a escola que faz recuperação por prova pode lançar uma prova de recuperação numa disciplina avaliada **só por objetivos**? Ou ali a recuperação é sempre reavaliar os objetivos, como na planilha?
- **Exemplo:** Ciências do 4ºB é avaliada por objetivos, e o perfil do ano tem a recuperação substitutiva. A aluna A05 tem **4,0** no 1º bimestre (8 de 20 objetivos atingidos). Hoje, depois da retomada, a professora reavalia os objetivos que a aluna não tinha atingido (de `NA` para `A`), e a nota sobe sozinha. Com uma prova de recuperação, a professora lançaria, por exemplo, 7,0, e a nota do bimestre passaria a 7,0.
- **Alternativas:**
  - **A:** na disciplina por objetivos, a recuperação é só reavaliar os objetivos, como hoje e como a planilha. A forma de recuperação do perfil vale só nas disciplinas por notas e mistas;
  - **B:** também uma prova de recuperação, que age sobre a nota do bimestre inteiro pela forma do perfil, como a resposta da D-83 já fez na disciplina mista.
- **Recomendação:** **A**, a resposta escolhida. É o que a planilha faz, e a recuperação por objetivos já existe sem nada novo. A escola que quiser prova numa disciplina por objetivos pode escolher a modalidade mista para o bimestre, antes do primeiro lançamento. A resposta da D-83 tratou da mista e do exame final; esta situação não estava na pergunta.
- **Não afeta o modelo Brasil atual:** ele não tem recuperação ligada.
- **Origem:** T15 do M9b, `arquiteto`, 2026-11-19. O contrato atribuía esta regra à D-83, mas a pergunta da D-83 não a cobria.

### D-95 · Quem pode fazer a recuperação do período? 🟢
**Resposta (2026-11-20):** vira opção do perfil, `recuperacao_elegibilidade`, com os valores `todos` (padrão) e `abaixo_da_aprovacao`, com ajuste por série.
- **Exemplo:** aprovação 6,0; o aluno tem 6,5 no bimestre e tira 9,0 na recuperação substitutiva. Com `todos`, fica com **9,0**. Com `abaixo_da_aprovacao`, a nota de recuperação dele é recusada no lançamento, e o bimestre fica 6,5.
- **Consequências** ([contrato do M9](../arquitetura/marcos/m9-avaliacao-por-prova.md#39-recuperação-do-período-m9b), 3.9, 5.3, 9.7):
  - código de erro **422 `RECUPERACAO_NAO_APLICAVEL`** 🔧, no mesmo padrão de `EXAME_NAO_APLICAVEL`, com `campos: alteracoes.N.alunoId` e nada do lote gravado;
  - **a nota comparada é a do período sem a recuperação**, pela base da aprovação da D-42 (`AbaixoDaAprovacao`) 🔧. No modelo Brasil, que usa a base `exibida`, é a nota exibida nas casas do perfil contra a aprovação: 5,95 aparece 6,0 e não está abaixo de 6,0. A base da D-42 é a regra única de "abaixo da aprovação" do sistema, e por isso vale aqui também; com a base `exata`, 5,95 estaria abaixo;
  - o aluno sem média não pode fazer a recuperação (ela também não criaria nota, D-82);
  - se a recuperação já existia e o aluno deixou de poder (outra nota do período mudou), o cálculo a ignora, e ela pode ser limpa;
  - `abaixo_da_aprovacao` com a forma `nenhuma` é recusado no perfil;
  - casos CT-M9-20c (os dois valores, a borda 5,95 nas duas bases e a paralela) e CT-M9-63 (o 422 no lançamento).
- **Origem:** revisão da T15 (alternativa B da D-93) e conversa com o responsável, 2026-11-20.

### D-96 · Aprovação pelo conselho de classe 🟢
**Resposta (2026-11-20):** entra no **M9c**, com a situação própria **"aprovado pelo conselho de classe"**. Ela é registrada depois do exame, com justificativa e auditoria, e a nota calculada fica como está.
- **Exemplo do boletim:** "5,2 · exame 5,5 · aprovado pelo conselho de classe".
- **Consequências:** [contrato do M9, 3.12b](../arquitetura/marcos/m9-avaliacao-por-prova.md#312b-aprovação-pelo-conselho-de-classe-m9c-d-96), 4.3 (`decisao_conselho`), 5.5, 5.6 (passo 4c da linha anual), 8.1 e 13.3. No M9b, só o espaço: `AplicarExame` não fecha a linha nem impede essa situação depois.
- **A detalhar na T24, com pergunta própria se preciso:** quem registra; se vale também para o reprovado por frequência; se cabe sem exame no perfil; se é opção do perfil; a relação com o promovido com pendência (D-44, D-85).
- **Origem:** conversa com o responsável, 2026-11-20.

### D-97 · Média do ano no exame da opção C 🟢
**Resposta (2026-11-20):** na opção C (`media_com_exame`), a média do ano segue o critério que o perfil já tem para a média anual: `nota_exata` (padrão) ou `nota_arredondada` (ADR-0009).
- **Exemplo:** média exibida 5,2 (exata 5,15), exame 6,5, nota própria 5,0. Com `nota_exata`: (5,15 + 6,5) ÷ 2 = 5,825 → **5,8**. Com `nota_arredondada`: (5,2 + 6,5) ÷ 2 = 5,85 → **5,9**.
- **Consequências:** contrato do M9, 3.10 e 5.4; CT-M9-35 (b) com os dois critérios e (g) com o exame pela nota exibida. A nota do exame entra pelo mesmo critério 🔧, para as duas parcelas serem tratadas igual. Com ajuste da nota final (D-43), a base é o ajuste nos dois critérios.
- **Origem:** parecer do `guardiao-calculo` sobre a T15 e conversa com o responsável, 2026-11-20.

### D-98 · Opções extras da recuperação e do exame no M9b 🟢
**Resposta (2026-11-20):** três opções entram já no M9b.
- **(a) Teto também na substitutiva.** `recuperacao_teto` passa a ser opcional na `substitutiva`, além da média. Exemplo: recuperação 9,0 com teto 6,0 dá **6,0**. Consequência 🔧: as formas "média aritmética" e "média com teto" da D-82 viraram uma só forma, `media`, com teto opcional. A simplificação é limpa: nenhum número muda, e não ficam duas maneiras de dizer a mesma coisa.
- **(b) Pesos inteiros.** `exame_peso_media` e `exame_peso_exame` no exame da opção C, padrão 1 e 1; o mesmo par na recuperação por média (período × recuperação). Exemplo: média 3,5, exame 6,5, nota própria 5,0: com 1 e 1, (3,5 + 6,5) ÷ 2 = **5,0**, aprovado; com 6 e 4, (3,5 × 6 + 6,5 × 4) ÷ 10 = **4,7**, reprovado. Os pesos vão de 1 a 10 🔧 e só diferem de 1 e 1 na forma que os usa.
- **(c) Nota própria também na opção A** (`nota_do_exame`). `exame_nota_aprovacao` passa a valer na A; nula é a aprovação do ano. Exemplo (uma casa): média 2,0, exame 5,0, nota própria 4,0: a C dá (2,0 + 5,0) ÷ 2 = 3,5, reprovado; a A com nota própria dá **5,0**, aprovado. Isso cobre a regra da Província de Buenos Aires até 2024 (Res. 587/11, revogada pela 1650/24; vigência a confirmar) e tira esse ponto da lacuna L7. Na C, a nota própria passou a ser opcional também 🔧 (nula = a aprovação do ano); na D, ela não existe. Com 0 casas, (2 + 5) ÷ 2 = 3,5 vira 4 e aprova pela base exibida (CT-M9-26 c).
- **Ficam fora** e vão para o M11 como lacunas em [modelos-regionais.md](modelos-regionais.md#l12--regras-de-recuperação-e-exame-fora-do-m9b):
  - limite de disciplinas para o exame (dialoga com o `pendencia_maximo` do M9c);
  - recuperação que substitui o instrumento de menor nota;
  - recuperação semestral;
  - nota mínima para ter direito ao exame;
  - exame como caminho de quem reprovou por falta, na Argentina (a confirmar).
- **Consequências:** contrato do M9, 3.9, 3.10, 3.13, 4.2, 5.3, 5.4 e 9.2; casos CT-M9-20d, 23, 24 (m), 26 (b, c), 33 (h a j) e 35 (h, i).
- **Origem:** parecer do `especialista-metodologia-regional` e conversa com o responsável, 2026-11-20.

---
### D-99 · O financeiro passa a ser módulo do Alcance 🟢
**Situação:** decidido pelo responsável em 2026-11-25.

**Pergunta:** o financeiro continua sendo um produto separado, com banco, binário, implantação e repositório próprios, acoplado por API de leitura e eventos (ADR-0007 e ADR-0021)? A pergunta surgiu porque foi pedida a criação da especificação do financeiro dentro do repositório do Alcance, o que a ADR-0021 proibia.

**Resposta:** *"Trazer Lastro para o Alcance. Agora não é mais Lastro e sim um módulo financeiro do Alcance, compartilhando tudo do projeto principal. Pode criar uma pasta só com o nome `projeto-financeiro`, depois disso exclua a pasta do projeto Lastro."*

O responsável pediu também que as funcionalidades fossem alinhadas às da ClipEscola e que a documentação fosse refeita no que precisasse, para ficar coerente.

**Consequências:** [ADR-0027](../arquitetura/adr/0027-financeiro-modulo-do-alcance.md), que substitui a ADR-0007 e a ADR-0021. A documentação voltou para `docs/projeto-financeiro/`, recuperada do histórico git deste repositório e conferida por md5. A especificação foi realinhada (topologia, nome, integração, modelo de dados, arquitetura, testes e roadmap); as seções de negócio foram preservadas. Criado o [estudo de paridade com a ClipEscola](../projeto-financeiro/02-estudos/estudo-paridade-clipescola.md). O agente `especialista-lastro` virou `especialista-financeiro`. **A exclusão de `D:\Projeto-Escolar-Lastro` ficou pendente com o responsável**, por falta de acesso da sessão à pasta.

**Origem:** conversa com o responsável, 2026-11-25 ([entrevista](entrevistas/2026-11-25-financeiro-modulo-do-alcance.md)).

---
### D-100 · Navegação por módulos e composição da interface 🟢
**Situação:** decidido pelo responsável em 2026-12-05, "antes de começar novos módulos" (Comunica, financeiro, RH, Ponto).

**Decisão:** três níveis de navegação (módulo → destinos do módulo → abas do objeto em contexto), registro declarativo de módulos (`web/src/navegacao/modulos.ts`) no lugar de links escritos à mão, autoatendimento movido para o menu da pessoa (para a professora não ganhar módulo nenhum quando RH e Ponto entrarem), nenhum menu por `hover` (tablet primeiro), e a composição visual "o diário, não o painel": listas em régua no lugar de cartões por item, a célula de estado como elemento assinatura, tabelas com régua e barra de contexto no lugar dos três `select` nativos do cabeçalho.

**Consequências:** [ADR-0030](../arquitetura/adr/0030-navegacao-por-modulos.md), marco [M23](../arquitetura/marcos/m23-navegacao-e-composicao.md). Implementado em 2026-12-07 nas partes A (navegação, T1–T6) e B (composição, T7–T13), acelerado para uma demonstração a um provável cliente; T14–T18 (dicionário `pt-BR`/`es` dos novos textos, auditoria formal de acessibilidade, cobertura completa de CT-55 a CT-73, atualização de `docs/design/README.md` e `rastreabilidade.md`, skill `padroes-de-tela`) ficam como dívida técnica registrada.

**Origem:** conversa com o responsável, 2026-12-05 ([entrevista](entrevistas/2026-12-05-navegacao-e-composicao.md)).

### D-101 · Ciclo do toque na chamada: primeiro toque é presença ou falta? 🟢
**Situação:** decidido pelo responsável em 2026-12-07, testando o sistema antes de uma demonstração a um provável cliente.

**Pergunta:** o M2 definia "sem marcação ou `P` → `F`; `F` ou `FJ` → `P`" — um cartão ainda sem marcação virava falta no primeiro toque, pensado para o professor tocar só os poucos ausentes depois de "Todos presentes". O responsável, usando a tela, achou o oposto do esperado.

**Resposta:** *"O primeiro toque no botão deve confirmar presença e o segundo toque a falta. É o contrário do que está agora."*

**Consequências:** `proximoEstadoChamada` (`web/src/paginas/chamada/filaChamada.ts`) passa a ser sem marcação → `P`; `P` → `F`; `F` ou `FJ` → `P`. Só o ramo "sem marcação" mudou; o toque sobre `P`, `F` e `FJ` já marcados continua igual, então "Todos presentes" seguido de correção manual não muda de comportamento. Contrato do M2 (seção 5) e espec. atualizados; testes de `filaChamada.test.ts` e `PaginaChamada.test.tsx` ajustados.

**Desfazer depois de salvo, item relacionado:** o responsável também notou que "Desfazer", depois de "Todos presentes", nem sempre volta o aluno para "sem lançamento" — porque "Todos presentes" envia na hora (`imediato: true`), e a regra atual é que uma marcação já enviada ou salva não pode voltar a ficar em branco ("não há desmarcar", para nunca apagar silenciosamente um registro de frequência já gravado). Apresentada a escolha, o responsável optou por **criar a capacidade de apagar uma marcação salva** (não manter a regra atual). *"Criar uma forma de apagar marcação já salva."*

- **Não implementado nesta entrega** (sem tempo antes da demonstração de 2026-12-07); fica como próxima tarefa do M2.
- **Precisa de desenho antes de codificar** (skill `implementar-requisito`), porque toca três coisas sensíveis do projeto: o modelo de dados (hoje "sem lançamento" é a ausência de linha em `marcacoes`, e apagar uma marcação salva é a primeira exclusão física de um dado de chamada — avaliar se é DELETE de verdade ou um estado "apagado" que preserva a linha), a auditoria (regra 7: toda alteração de chamada é obrigatória na trilha; um apagamento precisa de registro próprio, com o valor anterior, para não virar uma alteração "muda") e a API (`EstadoPresenca` não tem hoje um valor que signifique "sem marcação"; alguma rota ou valor novo precisa expressar isso).
- **Consequência no frontend:** com a capacidade criada, `FilaChamada.desfazer()` deixaria de cair no aviso "já foi salva e não pode voltar a ficar em branco" quando `anterior === null` — passaria a emitir o apagamento em vez do aviso.

**Origem:** conversa com o responsável, 2026-12-07.

---
## Do módulo financeiro (registradas pela especificação financeira)

Não bloqueiam o Alcance. Precisam de resposta antes da Fase 1 do módulo financeiro, que começa depois da Fase 1 do Alcance.

Com a [D-99](#d-99--o-financeiro-passa-a-ser-módulo-do-alcance-) e a [ADR-0027](../arquitetura/adr/0027-financeiro-modulo-do-alcance.md), quatro destas **perderam objeto**: não há mais dois produtos, duas marcas, identidade federada nem venda isolada.

| ID | Pergunta | Situação |
| --- | --- | --- |
| L-01 | O nome "Lastro" está aprovado? | ⚪ Sem objeto: o nome foi descontinuado; o módulo é a área "Financeiro" do Alcance |
| L-02 | Cada produto terá matiz de marca próprio? | ⚪ Sem objeto: uma marca só |
| L-03 | Qual produto é o provedor de identidade (OIDC) quando acoplados? | ⚪ Sem objeto: a sessão é a do Alcance |
| L-04 | Qual a política de recusa de rematrícula? | 🟢 2026-11-29, por delegação: sempre decisão humana, com motivo registrado — a revisar pelo responsável |
| L-05 | Qual o primeiro banco a integrar? | 🟡 Aberta. O responsável ainda não tem provedor definido (não há escola-piloto real, mesmo caso da D-169): o adaptador de cobrança nasce trocável (porta/adaptador), sem travar num provedor específico agora |
| L-06 | O financeiro isolado é prioridade de mercado? | ⚪ Sem objeto: a plataforma é vendida numa só contratação (2026-11-24) |
| L-07 | Ligar o módulo exige expor o sistema à internet, ou ele serve só à secretaria na rede da escola? | 🟢 2026-11-29: expõe o portal do responsável à internet (RF-POR exige isso); a secretaria pode continuar só na rede local se a escola preferir |
| L-08 | O portal do responsável financeiro usa a conta da família do Comunica ([ADR-0026](../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md), item 3) ou conta própria? | 🟢 2026-11-29: usa a conta do Comunica — coerente com a D-166 (uma plataforma só) e com a D-176 (Comunica entra antes do financeiro, então o MC1 já existe quando o financeiro precisar dele) |
| L-09 | Por quanto tempo o CPF e os dados de cobrança ficam guardados depois do fim do contrato, e o que entra nas exportações? | 🟡 Aberta (nova, 2026-11-25). Matéria de LGPD; revisão do `seguranca-lgpd` — mesmo caminho do parecer prévio do M18 |
| L-10 | Qual a escola piloto brasileira do financeiro? | 🟡 Aberta. Recomendação: 150 a 400 alunos, um mês em paralelo com o sistema atual. Destrava a L-05 e o credenciamento bancário |
| L-11 | Em que idioma o portal do responsável aparece? | 🟡 Recomendação: o da escola, como no Alcance e no Comunica (D-40), já que o portal vive na conta da família (L-08). Reavaliar se uma escola de fronteira pedir |
| L-12 | Qual país de língua espanhola entra primeiro no financeiro? | 🟡 Recomendação: Paraguai antes da Argentina (moeda estável, preço livre, lei de inadimplência igual à brasileira) |
| L-13 | Qual o emissor de nota fiscal de serviço no Brasil? | 🟢 2026-11-29, intenção: o **Fiscal Hub** (`D:\Projeto-Fiscal-Hub`), ferramenta própria do responsável, como adaptador do emissor fiscal, em vez da API nacional da NFS-e ou de intermediador. Código ainda não lido; desenho na Fase 3 do financeiro |
| L-14 | Por qual canal a régua de cobrança fala com o responsável? | 🟡 Recomendação: sem mensageria própria — e-mail pelo correio do Alcance e aviso pela categoria "Financeiro" do Comunica, só ao responsável financeiro; WhatsApp e SMS dependem da D-173 |
| L-15 | As regras de cálculo `RF-01`…`RF-10` do financeiro são renomeadas? | 🟢 Não: dentro de `docs/projeto-financeiro/` seguem `RF-nn`; fora, cita-se `Fin:RF-nn` (ADR-0027). O prefixo `Lastro:` está descontinuado |

L-10 a L-15 vieram do [plano de projeto do financeiro](../projeto-financeiro/03-planejamento/plano-de-projeto.md#52-pendentes) e foram registradas aqui em 2026-11-29. Nesse plano, na versão 2, L-07 a L-09 tinham outro assunto (quando começar, onde fica o código, banco de desenvolvimento), resolvido pela ADR-0027 e pela D-176.

**Origem das respostas de 2026-11-29:** conversa direta com o responsável (L-07, L-08) e delegação com a recomendação já registrada (L-04); detalhe na [entrevista de 2026-11-29](entrevistas/2026-11-29-financeiro-comunica-prioridade.md).

---

### D-177 · Objetivo nasce dentro do conteúdo; vínculo obrigatório 🟢

**Origem:** decisão do responsável em 2026-12-07. Substitui a [D-37](#d-37--todo-objetivo-nasce-de-um-conteúdo-).

**Problema:** a mecânica atual separa a criação de objetivos (tela de Objetivos) da criação de conteúdo (tela de Conteúdo). O professor precisa navegar entre duas telas para fazer algo que é um único gesto mental: "vou dar esta aula e estes são os objetivos". A D-37 pôs uma tabela de conteúdos na tela de Objetivos, mas o fluxo continua não intuitivo.

**Decisão:**

1. **O editor de conteúdo (`/conteudo`) é o ponto principal de criação de objetivos.** Ao registrar ou editar o conteúdo de uma aula, o professor cria os objetivos de aprendizagem ali mesmo, inline, sem sair da tela.
2. **Vínculo obrigatório.** Todo objetivo deve estar vinculado a pelo menos um conteúdo. A API continua aceitando a criação avulsa (`POST /objetivos` com `conteudo`), mas a tela de Objetivos deixa de ser o ponto de criação.
3. **Tela de Objetivos.** Continua existindo para visualizar, editar, desativar e reativar objetivos do bimestre, e para ver a grade de avaliação. A tabela de conteúdos com "Incluir objetivo" (D-37) sai; a criação primária é pelo editor de conteúdo.
4. **Backend atômico.** O `PUT /conteudos/{data}` passa a aceitar um campo `novosObjetivos[]` (descrição + referência opcional). Os objetivos são criados e vinculados ao conteúdo na mesma transação.
5. **"Colar vários" (RF-OBJ-06).** Resolve o ponto (a) da D-37: dentro do editor de conteúdo, o professor pode adicionar vários objetivos de uma vez.
6. **Objetivos antigos sem conteúdo.** Continuam visíveis na tela de Objetivos, sem mudança.

**Consequências:**
- O `FormConteudo` ganha seção inline de criação de objetivos (campos de descrição e referência, repetíveis).
- O componente `ConteudosObjetivos` (tabela com "Incluir objetivo") sai da tela de Objetivos.
- O `NovoConteudo` no backend ganha `NovosObjetivos []NovoObjetivoItem`.
- A tela de Objetivos continua útil como consulta e gestão do catálogo do bimestre.

### D-178 · Conteúdo aplicado: campo `aplicado`, bloqueio de edição, pendências e alertas 🟢

**Origem:** decisão do responsável em 2026-12-07.

**Problema:** o professor registra conteúdos que ainda serão ministrados. Uma vez ministrado ("aplicado"), o conteúdo não deve mais ser editado ou excluído, e os objetivos já avaliados também devem ficar protegidos. No painel, os alertas de "objetivo crítico" são pouco úteis; melhor alertar sobre conteúdos programados que ainda não foram aplicados.

**Decisão:**

1. **Campo `aplicado` em `conteudo_aula`.** Booleano, padrão `false`. A migração 000022 cria a coluna e marca como `true` os conteúdos existentes (já considerados aplicados).
2. **Conteúdo aplicado não pode ser editado nem excluído.** A API (`PUT /conteudos/{data}`) recusa alteração quando `aplicado = true`, com erro `CONTEUDO_APLICADO`. Na tela, o formulário exibe o conteúdo em modo somente leitura com aviso.
3. **Rota `PATCH /turmas/{id}/conteudos/{data}/{ordem}/aplicar`.** Marca o conteúdo como aplicado (idempotente, 204); exige autorização (`ExigirLancar`); registra auditoria.
4. **Objetivos avaliados ficam inacessíveis para edição e exclusão.** Um objetivo com `totalAvaliados > 0` (atingidos + não atingidos) esconde os botões Editar, Excluir e Desativar na tela de Objetivos. Objetivos podem ser incluídos enquanto o bimestre estiver aberto.
5. **Alertas: `conteudo_nao_aplicado` substitui `objetivo_critico`.** O painel de alertas mostra conteúdos registrados mas ainda não aplicados, com severidade alta e descrição curta (título truncado a 60 caracteres).
6. **Pendências consideram `aplicado`.** Uma aula com conteúdo não aplicado continua como pendência ("Conteúdo pendente"). O botão "Registrar o conteúdo" leva a uma página dedicada (`/aplicar`) que lista os conteúdos programados com checkbox para confirmar a aplicação; se não houver conteúdo programado, o botão fica desativado.
7. **Link "Ver →" removido dos alertas.** O link não tinha função útil e foi removido de todos os tipos de alerta.

**Consequências:**
- Migração 000022 (`conteudo_aplicado`).
- `Conteudo` no domínio recebe `Aplicado bool`.
- `AulaGravada` recebe `TemConteudoAplicado bool` (separado de `TemConteudo`, que continua significando "algum conteúdo existe").
- Pendências usam `TemConteudoAplicado` em vez de `TemConteudo`; `Pendencia` ganha `TemConteudoProgramado bool` para o frontend diferenciar "sem conteúdo" de "conteúdo não aplicado".
- Frontend: `ConteudoDaAula` e `RegistroConteudo` recebem `aplicado: boolean`; nova função `aplicarConteudo` em `chamada.ts`.
- `PaginaPainel`: botão "Registrar o conteúdo" é um `<Link>` para `/aplicar` (com conteúdo programado) ou `<button disabled>` (sem conteúdo programado). `PaginaAplicarConteudo` em `/aplicar` lista os conteúdos com checkbox.
- `PainelAlertas`: removido o `Link` "Ver →" de todos os alertas.
- `ListaObjetivos`: objetivo avaliado (totalAvaliados > 0) não exibe Editar/Excluir/Desativar.
- Código morto removido: `ObjetivosCriticosDaTurma` (repositório), struct `AlertaObjetivoCritico`, e referências a `objetivo_critico` em testes e fixtures.

### D-179 · Permissões de gestão de turma: só administração e coordenação 🟢

**Origem:** decisão do responsável em 2026-12-08, entrevista sobre permissões.

**Problema:** o professor regente tinha permissão para editar alunos, responsáveis e calendário da turma. O responsável pelo projeto decidiu que essas são atribuições exclusivas da administração e coordenação.

**Decisão:**

1. **Calendário, alunos e responsáveis são geridos por administração e coordenação.** O professor (mesmo regente) apenas visualiza. A função `PodeGerirTurma` em `dominio/escolar.go` agora retorna `true` apenas para `EhAdmin()` ou `PerfilCoordenacao`.
2. **Calendário é de toda a escola, não por turma.** (Conceito registrado; implementação futura alterará a tela de calendário para escopo escola em vez de turma.)
3. **Eventos de turma (passeios, excursões) são uma tela separada** (ver D-180).

**Consequências:**
- `PodeGerirTurma` simplificado: ignora `ehRegente` e `org`.
- `turmaResumo` no `servidorFalso.tsx` tem default `gerir: false`; testes que verificam CRUD passam `{ gerir: true }`.
- Botões de edição/criação em calendário, alunos e responsáveis ficam ocultos para o professor.

### D-180 · Eventos de turma (passeios, excursões) em tela separada 🟡

**Origem:** decisão do responsável em 2026-12-08, entrevista sobre permissões e calendário.

**Problema:** o calendário é da escola inteira, mas a turma tem eventos próprios (passeios, excursões, aulas-passeio). Esses eventos são diferentes dos dias letivos e feriados.

**Conceito registrado:**
- Tela separada para eventos de turma.
- Coordenação cadastra os eventos.
- Professor visualiza.
- Escopo, modelo e API ainda não definidos.
