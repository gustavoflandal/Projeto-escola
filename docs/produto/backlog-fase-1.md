# Backlog da Fase 1 — Substituir a planilha

> Derivado de: Especificação do Alcance, requisitos de prioridade **Obrigatório** dos módulos AUT, CAL, TUR, CHA, CON, OBJ, AVA, ANX, BOL, REL e ADM, mais "Migração" e "Plano de testes".
> Critério de saída da fase: **a professora opera um bimestre inteiro sem recorrer à planilha, e as 144 notas conferem.**

## Como ler

- Cada história cita os requisitos que cobre e os casos de teste que provam o aceite.
- A ordem dos marcos é a ordem de construção: cada marco depende do anterior.
- A situação de cada requisito é acompanhada em [../rastreabilidade.md](../rastreabilidade.md).
- Antes de começar uma história, confira a [definição de preparado](../qualidade/definicao-de-pronto.md).

## Marcos

| Marco | Tema | Resultado demonstrável | Situação |
| --- | --- | --- | --- |
| M0 | Fundação | Repositório, CI, banco em contêiner, esqueleto em camadas, login funcionando | ✅ 2026-10-26 |
| M1 | Estrutura escolar | Admin cadastra escola, ano letivo, disciplinas, usuários, turma, vínculos, alunos e calendário | ✅ 2026-10-26 ([contrato](../arquitetura/marcos/m1-estrutura-escolar.md), [telas](../telas/m1/README.md)) |
| M2 | Chamada e conteúdo | Regente lança a chamada do dia em menos de 30 s e registra o conteúdo; na turma por disciplina, cada professor lança a sua aula pela grade horária | ✅ 2026-10-26 ([contrato](../arquitetura/marcos/m2-chamada-e-conteudo.md), [telas](../telas/m2/README.md)) |
| M3 | Objetivos e avaliação | Professor cadastra objetivos e preenche a grade; a nota parcial aparece em tempo real; fechamento congela a nota | ✅ ([contrato](../arquitetura/marcos/m3-objetivos-e-avaliacao.md), [telas](../telas/m3/README.md)) |
| M3b | Contraturno | A coordenação monta as atividades e inscreve os alunos; professor ou instrutor registra presença e atividade de cada encontro | ✅ ([ADR-0016](../arquitetura/adr/0016-contraturno.md), [telas](../telas/m3b/README.md)) |
| M4 | Anexos | Foto anexada a objetivo e visível na galeria | ✅ ([contrato](../arquitetura/marcos/m4-anexos.md), [telas](../telas/m4/README.md)) |
| M5 | Médias, boletim e análise mínima | Quadro de médias e boletim em tela e PDF; fechamento de bimestre; alertas, G3 e G6 | ✅ ([contrato](../arquitetura/marcos/m5-medias-boletim.md), [telas](../telas/m5/README.md)) |
| M6 | Migração e aceite | Planilha de 2026 carregada em homologação; CT-41 a CT-44 sem divergência | 🟨 H-601 pronto; H-602 a H-604 dependem da planilha real e da professora (critério de saída da Fase 1) |
| M7 | Bimestre → período | O ano letivo tem de 2 a 6 períodos; "bimestre" sai do código e do banco | ✅ ([contrato](../arquitetura/marcos/m7-bimestre-para-periodo.md)) |
| M7a | Painel de performance | Painel pedagógico sobre o cálculo oficial | ✅ ([contrato](../arquitetura/marcos/m7a-painel-performance.md), [telas](../telas/painel/README.md)) |
| M7b | Motor de auditoria | Captura configurável por tela × ação, mínimo obrigatório e cadeia de integridade | ✅ ([contrato](../arquitetura/marcos/m7b-motor-de-auditoria.md), [ADR-0018](../arquitetura/adr/0018-motor-de-auditoria.md), [telas](../telas/m7b/README.md)) |
| M8 | Perfil de avaliação | A administração escolhe escala, conversão, períodos, aprovação e ajuste da nota final por ano letivo; o quadro e o boletim seguem o perfil, e o 4ºB não muda | ✅ 2026-11-14 ([contrato](../arquitetura/marcos/m8-perfil-de-avaliacao.md), [telas](../telas/m8/README.md)); revisão final do cálculo (T17) entregue |
| M8b | Frequência por disciplina | Cada disciplina mostra as suas faltas; a reprovação por frequência usa a frequência total; a frequência de um período fechado congela com o fechamento; o 4ºB não muda | ✅ 2026-11-15 ([contrato](../arquitetura/marcos/m8b-frequencia-por-disciplina.md), [ADR-0019](../arquitetura/adr/0019-frequencia-por-disciplina.md), [telas](../telas/m8b/README.md)); revisão final do cálculo (T12) aprovada |
| M9a | Avaliação por prova | Modalidade por período, instrumentos, notas e mista; fechamento, quadro e boletim por notas | ✅ 2026-11-19 ([contrato](../arquitetura/marcos/m9-avaliacao-por-prova.md), [ADR-0020](../arquitetura/adr/0020-avaliacao-por-prova-na-fase-1.md), [telas](../telas/m9/README.md)); PR #23 |
| M9b | Recuperação e exame | Recuperação do período (substitutiva, paralela, média, média com teto) e exame final | ⬜ D-82 a D-84 respondidas; pode começar |
| M9c | Pendência e informe | Promovido com pendência e informe descritivo | ⬜ D-85 e D-86 respondidas; pode começar |
| M10 | Idioma | Interface, boletim e e-mails em `pt-BR` e `es` (ADR-0017) | ⬜ contrato a escrever |
| M11 | Modelos regionais | Modelos de perfil do Paraguai e da Argentina | ⬜ depende da confirmação das escolas (regras "a confirmar") |

---

## M0 — Fundação

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-001 | Como equipe, quero o esqueleto em camadas (`cmd`, `internal/{dominio,servico,repositorio,transporte,armazenamento}`, `web`) com build e testes rodando na CI | ADR-0001 | `make test` e `make lint` verdes na CI |
| H-002 | Como equipe, quero `docker compose` com PostgreSQL 16 e migrações aplicáveis | ADR-0001 | `make migrate-up` cria o esquema do zero |
| H-003 | Como equipe, quero a tabela `auditoria` e um mecanismo único de registro usado por todo serviço que altera dados | RNF-15, Regra de acesso 5 | Teste: alterar um registro auditável gera linha com valor anterior e novo |
| H-004 | Como equipe, quero o envelope de erro padrão e o mapeamento 400/401/403/404/409/422 | API, Convenções | Testes de transporte para cada código |
| H-005 | Como usuário, quero entrar com e-mail e senha, com bloqueio após 5 tentativas | RF-AUT-01 | Sessão em cookie `HttpOnly`/`Secure`/`SameSite=Strict`; senha em `argon2id` |
| H-006 | Como usuário, quero que a sessão expire após 8 h de inatividade e poder sair | RF-AUT-02 | CT-25 |
| H-007 | Como usuário, quero recuperar a senha por link válido por 30 min | RF-AUT-03 | Link expira; uso único |
| H-008 | Como usuário criado pelo admin, preciso trocar a senha no primeiro acesso | RF-AUT-04 | Nenhuma rota além da troca responde antes dela |
| H-009 | Como equipe, quero os tokens de design (`docs/design/tokens.json`) aplicados como variáveis CSS, com tema claro e escuro | Projeto visual | Página de amostra com os estados `A`/`NA`/`NAV`/`P`/`F`/`FJ` nos dois temas |
| H-010 | Como usuário, quero o seletor de contexto (turma, bimestre, disciplina) persistente entre telas | Interface, Princípio 1 | Trocar de tela não reinicia a escolha |

## M1 — Estrutura escolar

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-101 | Como admin, quero cadastrar os dados da escola e os parâmetros de aprovação e de cálculo | RF-ADM-03, RF-ADM-04, ADR-0009 | Padrões: média 6,0; frequência 75%; 1 casa; denominador `cadastrados`; média anual `nota_exata`. A troca de critério avisa o impacto e gera auditoria (CT-19) |
| H-102 | Como admin, quero manter o catálogo de disciplinas com área e ordem | RF-ADM-02 | As 8 disciplinas do boletim são cadastráveis |
| H-103 | Como admin, quero cadastrar usuários, atribuir perfil e ativar ou desativar | RF-ADM-01 | Usuário desativado não autentica |
| H-104 | Como admin, quero cadastrar o ano letivo com 4 bimestres | RF-CAL-01 | Bimestres sem sobreposição |
| H-105 | Como admin, quero cadastrar a turma com regente e vincular disciplinas a professores, incluindo os especialistas (Inglês, Ed. Física) | RF-TUR-02, RF-TUR-01, D-16 | Único `turma_id + disciplina_id`; exatamente 1 regente; o especialista vê só a sua disciplina |
| H-106 | Como regente, quero cadastrar alunos com número, nome e nascimento | RF-TUR-03 | CT-30 |
| H-107 | Como regente, quero renumerar alunos por ordem alfabética, com ajuste manual | RF-TUR-04 | CT-09 (nenhum resultado muda) |
| H-108 | Como regente, quero desativar aluno com data de saída, preservando o histórico | RF-TUR-05 | CT-08 |
| H-109 | Como regente, quero cadastrar dias letivos, um a um ou em lote por intervalo | RF-CAL-02, RF-CAL-03 | Bimestre derivado da data; correção manual possível |
| H-110 | Como regente, quero ver o total de dias letivos por bimestre contra o previsto | RF-CAL-04 | 49 / 53 / 48 / 52 para a 4ºB de 2026 |
| H-111 | Como professor, quero ver só as turmas em que tenho vínculo | Regras de acesso 1 | CT-20 (404) |
| H-112 | Como regente, quero cadastrar os responsáveis de cada aluno (nome, parentesco, telefone, e-mail) e marcar o principal | D-07 | Irmãos compartilham o responsável; um principal por aluno; especialista não vê os contatos (403/omitidos); alterações auditadas |

## M2 — Chamada e conteúdo diário

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-201 | Como regente, quero a tela "Chamada do dia" com cartões grandes e o botão "Todos presentes" | RF-CHA-01, RF-CHA-02 | Chamada de 12 alunos em menos de 30 s (RNF-07) |
| H-202 | Como regente, quero alternar presente e falta com um toque, e abrir falta justificada com toque longo | RF-CHA-03 | `FJ` exige justificativa |
| H-203 | Como regente, quero que cada marcação salve sozinha | RF-CHA-04 | `PUT /turmas/{id}/chamada/{data}` idempotente; CT-31; RNF-02 ≤ 300 ms |
| H-204 | Como regente, não quero conseguir lançar chamada em dia não letivo | RF-CHA-05 | CT-33 (422); a tela oferece o cadastro no calendário |
| H-205 | Como regente, quero a grade mensal aluno × dia com totais | RF-CHA-06 | Totais por linha e por coluna corretos |
| H-206 | Como professor não regente, não posso lançar chamada | Matriz de permissões | CT-22 (403) |
| H-207 | Como regente, quero registrar o conteúdo trabalhado em cada dia letivo | RF-CON-01 | Único `turma + data` |
| H-208 | Como regente, quero listar o conteúdo do bimestre com busca | RF-CON-02 | Busca por palavra |
| H-209 | Como professor, quero um painel inicial com chamadas e conteúdos em atraso | RF-REL-01 | Dias letivos passados sem chamada aparecem |
| H-210 | Como coordenação, quero cadastrar a grade horária semanal da turma por disciplina, para cada professor achar a sua aula montada | D-24, ADR-0015 | Versão por data; mudar a grade não altera aulas já lançadas |
| H-211 | Como professor de turma por disciplina, quero lançar a chamada e o conteúdo da minha aula | D-23, ADR-0014, ADR-0015 | Só a aula da minha disciplina (403 nas outras) |

## M3 — Objetivos e avaliação

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-301 | Como professor, quero cadastrar objetivo com descrição e referência no contexto atual | RF-OBJ-01 | Disciplina e bimestre vêm do seletor |
| H-302 | Como professor, quero colar vários objetivos, um por linha | RF-OBJ-06 | 10 objetivos de uma vez, na ordem digitada |
| H-303 | Como professor, quero listar e reordenar objetivos por arrastar | RF-OBJ-02, RF-OBJ-03 | CT-09 |
| H-304 | Como professor, quero editar a descrição de objetivo já avaliado | RF-OBJ-04 | CT-07 |
| H-305 | Como professor, quero desativar objetivo, sabendo quantas avaliações saem do cálculo | RF-OBJ-05 | CT-06 |
| H-306 | Como equipe, quero o serviço de cálculo de nota por objetivos, com os dois critérios de denominador, e 100% de cobertura | RN-01, RN-02, ADR-0009 | CT-01 a CT-11 e CT-16, nos dois critérios |
| H-307 | Como professor, quero a grade objetivo × aluno com cabeçalhos fixos e ciclo `NAV → A → NA → NAV` | RF-AVA-01, RF-AVA-02 | 57 × 12 sem travamento; RNF-01 (60 × 30 em ≤ 1,5 s) |
| H-308 | Como professor, quero que cada marcação salve sozinha, em lote, com totais devolvidos | RF-AVA-03 | `PUT /avaliacoes` transacional; CT-32, CT-34, CT-35 |
| H-309 | Como professor, quero marcar uma linha ou coluna inteira de uma vez | RF-AVA-04 | Um único comando, uma única transação |
| H-310 | Como professor, quero ver o percentual por aluno e por objetivo em tempo real, com a cobertura | RF-AVA-05, ADR-0009 | "3 de 46 objetivos avaliados" ao lado da nota |
| H-311 | Como professor de Arte, não posso avaliar objetivo de Matemática | Matriz de permissões | CT-21 (403); CT-24 |
| H-503 | Como professor, quero fechar a disciplina no bimestre tratando as pendências `NAV` | RN-05 | A nota é congelada; reabertura exige coordenação e gera auditoria. **Movida de M5 para M3** — o fechamento depende diretamente do cálculo do M3 e não faz sentido entregar a nota sem a possibilidade de congelá-la |

## M3b — Contraturno

Desenho na [ADR-0016](../arquitetura/adr/0016-contraturno.md); o contrato (`docs/arquitetura/marcos/m3b-contraturno.md`) será escrito antes do código, resolvendo a D-32.

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-3B1 | Como administração, quero criar contas de instrutor | D-30, RF-ADM-01 | Perfil `instrutor` só vê as suas atividades |
| H-3B2 | Como coordenação, quero matricular alunos no contraturno, com início e fim | D-27 | Matrícula com vigência; histórico preservado |
| H-3B3 | Como coordenação, quero cadastrar atividades com horário fixo, responsável e participação "todos" ou "inscritos" | D-26, D-27, D-29 | Atividade mistura alunos de turmas diferentes |
| H-3B4 | Como coordenação, quero inscrever e desinscrever alunos numa atividade, com início e fim | D-27, D-31 | Só alunos matriculados no contraturno; vigência guardada para o Lastro |
| H-3B5 | Como professor ou instrutor, quero registrar presença, atividade realizada e observações de cada encontro | D-28 | Sem nota; auditado; 404 em atividade alheia |
| H-3B6 | Como professor ou instrutor, quero ver os encontros sem presença lançada | D-29 | Pendências no painel |
| H-3B7 | Como coordenação, quero ver a participação de um aluno no contraturno | D-31 | Frequência do contraturno separada da escolar |
| H-3B8 | Como coordenação, quero que "Excluir atividade" nunca apague o histórico: sem encontros nem presenças ela pode ser removida; com histórico, é desativada | Regra inegociável 6; defeito encontrado no M7b ([seção 15 do contrato](../arquitetura/marcos/m7b-motor-de-auditoria.md#15-defeitos-anteriores-corrigidos-neste-marco)) | Hoje `ExcluirAtividade` (`internal/repositorio/contraturno.go`) faz `DELETE FROM contraturno_atividade`; com histórico, a atividade fica `ativo = false` e encontros e presenças permanecem |

## M4 — Anexos

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-401 | Como equipe, quero a interface de armazenamento com implementação em disco local | Anexos, Armazenamento | Caminho derivado do UUID, nunca do nome original |
| H-402 | Como professor, quero anexar imagens e documentos a um objetivo | RF-ANX-01 | Tipo validado pelo conteúdo; limites por categoria; miniatura de 320 px |
| H-403 | Como regente, quero anexar calendário e cronograma à turma | RF-ANX-02 | Categorias Calendário, Cronograma e Geral |
| H-404 | Como professor, quero miniaturas, visualizador ampliado e navegação entre anexos | RF-ANX-03, RF-ANX-04 | Ícone por tipo de documento |
| H-405 | Como autor, quero excluir o anexo que enviei | RF-ANX-05 | Remoção lógica por 30 dias |
| H-406 | Como professor de outra turma, não posso baixar o anexo | Autorização | CT-23 (404) |

## M5 — Médias, boletim e fechamento

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-501 | Como equipe, quero média anual (nos dois critérios), faltas (F + FJ), frequência e resultado final no serviço de cálculo | RN-06, RN-07, RN-08, D-05, ADR-0009 | CT-10, CT-12 a CT-15, CT-17, CT-18 |
| H-502 | Como professor, quero o quadro de médias aluno × disciplina × bimestre | RF-BOL-01, RF-BOL-02, RF-BOL-03 | Uma única agregação por turma, sem laço por aluno |
| H-504 | Como regente, quero o boletim individual em tela e em PDF | RF-BOL-04, RF-BOL-05, RF-BOL-06 | Layout da planilha + frequência; nome do responsável principal; faltas "7 (2 just.)"; nota nula "—"; RNF-03 ≤ 3 s; marca de confidencialidade |
| H-505 | Como professor, quero alertas no painel com link para a tela de ação | RF-ANA-05, D-04, D-178 | Conteúdo não aplicado (D-178, substitui objetivo crítico), frequência em risco, cobertura baixa, registro em atraso |
| H-506 | Como professor, quero o mapa de calor objetivo × aluno (G3) | RF-ANA-01 (parcial), RF-ANA-04, D-04 | Mesmas cores e letras da grade; 60 × 30 numa passagem |
| H-507 | Como professor, quero a cobertura do bimestre por disciplina (G6) | RF-ANA-01 (parcial), D-04 | Barra de progresso por disciplina |

> **Nota:** H-503 (fechamento de bimestre) foi movida para o M3, pois o congelamento da nota é inseparável do serviço de cálculo entregue naquele marco.

## M6 — Migração e aceite

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-601 | Como equipe, quero o extrator da planilha gerando JSON intermediário e relatório de inconsistências | Migração, Procedimento 1 | CT-40, CT-44; trata blocos ausentes e cabeçalhos repetidos ([análise](../migracao/analise-planilha-2026.md)) |
| H-602 | Como professora, quero revisar o relatório de inconsistências antes da carga | Procedimento 2 | A10/MAT 1º bim confirmado; dias sem chamada marcados como "sem registro histórico" (D-18) |
| H-603 | Como equipe, quero carregar em homologação e conferir notas e faltas | Procedimento 3–4 | CT-41, CT-42, CT-43 |
| H-604 | Como professora, quero operar um bimestre em paralelo com a planilha | Procedimento 6 | Critério de saída da fase |

---

## M8 — Perfil de avaliação

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-801 | Como administração, quero um perfil de avaliação por ano letivo (escala, conversão, períodos, média final, aprovação, frequência, expressão) | RF-ADM-04, ADR-0017 | ✅ Livre até a primeira avaliação; depois só os itens de política; alcance e auditoria na gravação |
| H-802 | Como administração, quero novo ano letivo com modelo e de 2 a 6 períodos, e a série da turma | RF-CAL-01, RF-TUR-01, D-41 | ✅ `MODELO_INVALIDO`, `PERIODO_EM_USO`, `SERIE_OBRIGATORIA` |
| H-803 | Como professora, quero que nota, média e resultado sigam o perfil do ano, sem mudar o modelo Brasil | RN-02, RN-04, RN-06 a RN-08 | ✅ CT-01 a CT-18 sem mudar valor; oráculo; equivalência "Sem diferenças: 98 arquivos" |
| H-804 | Como coordenação, quero que o fechamento congele o perfil usado | RN-05 | ✅ Instantâneo do perfil por fechamento |
| H-805 | Como professora, quero ajustar a nota final de um aluno, com justificativa e dentro do limite | D-43, RN-08 | ✅ Auditoria, quadro, boletim e fechamento; D-61 e D-62 |
| H-806 | Como responsável pelo projeto, quero ver as telas do M8 sem executar o sistema | CLAUDE.md | ✅ `docs/telas/m8/` e `--todos` |

## M8b — Frequência por disciplina

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-8b1 | Como professora de uma turma por disciplina, quero ver as faltas e a frequência de cada aluno na minha disciplina | RN-07, D-72 B | ✅ CT-M8b-02, 02i, 06 |
| H-8b2 | Como coordenação, quero que a reprovação por frequência use a frequência total do aluno, e não a de uma disciplina | RN-08, D-75 A | ✅ CT-M8b-01, 01b; turma com regente sem mudança (CT-M8b-05) |
| H-8b3 | Como coordenação, quero que a frequência de um período fechado congele junto com a nota, e volte ao vivo na reabertura | RN-05, D-73 B, D-76 | ✅ CT-M8b-03, 03b, 09, 10, 11; `TestFechamentoGravaFrequenciaNaTransacao` |
| H-8b4 | Como coordenação, quero os alertas de frequência em risco do mais para o menos grave, com limite de 5 | RF-ANA-05, D-74 A | ✅ CT-M8b-04, 04b, 14 |
| H-8b5 | Como família, quero o boletim com a frequência de cada disciplina e a frase sobre a frequência total (turma por disciplina) | RF-BOL-04, D-78 (provisório) | ✅ `TestBoletimHTMLFrequenciaSoPorDisciplina`; Vitest |
| H-8b6 | Como responsável pelo projeto, quero ver as telas do M8b sem executar o sistema | CLAUDE.md | ✅ `docs/telas/m8b/` e `--todos` |

## M9a — Avaliação por prova ([contrato](../arquitetura/marcos/m9-avaliacao-por-prova.md), [ADR-0020](../arquitetura/adr/0020-avaliacao-por-prova-na-fase-1.md))

| ID | História | Requisitos | Aceite |
| --- | --- | --- | --- |
| H-901 | Como coordenação, quero escolher a modalidade (objetivos, notas ou mista) de cada disciplina da turma em cada período, e a administração, as permitidas, a padrão e os pesos da mista no perfil | RF-NOT-01, RN-14, D-87 | ✅ CT-M9-41, `MODALIDADE_COM_LANCAMENTO`, `MODALIDADE_NAO_PERMITIDA`; professor só vê (403) |
| H-902 | Como professora, quero cadastrar os instrumentos do período (tipo, peso, valor máximo, data, política de ausência) e copiá-los de outra turma ou período | RF-NOT-02, RF-NOT-09 | ✅ CT-M9-45, CT-M9-49 |
| H-903 | Como professora, quero lançar notas numa grade aluno × instrumento, com salvamento automático, ausência distinta de zero, dispensa e a média parcial a cada nota | RF-NOT-03 a 06, RN-11, D-81, D-88 | ✅ CT-M9-01 a 06, 14, 18, 43, 44 |
| H-904 | Como professora e como família, quero a memória de cálculo instrumento a instrumento no boletim | RF-NOT-08 | ✅ CT-M9-48; `TestBoletimMemoriaPorInstrumento` |
| H-905 | Como professora, quero a nota mista (objetivos + notas) e a média anual com períodos de modalidades diferentes, sem mudar o que já é calculado por objetivos | RF-NOT-11, RN-12, RN-14, D-89 | ✅ CT-M9-07 a 12b, 17 |
| H-906 | Como coordenação, quero fechar e reabrir o período por notas e mista, exigindo nota, ausência ou dispensa de cada aluno | RN-05, D-88 | ✅ CT-M9-16, 46, 47, 51 |
| H-907 | Como responsável pelo projeto, quero ver as telas do M9a sem executar o sistema | CLAUDE.md | ✅ `docs/telas/m9/` e `--todos` |

> M9b (recuperação e exame, RF-NOT-07, RN-13) e M9c (promovido com pendência e informe descritivo, D-44 e D-45) seguem no contrato do M9; o M9b é o próximo.

> Com o M8, o **H-603** (carga em homologação) fica liberado: o cálculo da carga é o mesmo do modelo Brasil.

## Fora da Fase 1 (para não esquecer)

Todos os requisitos **Importante** e **Desejável** ficam fora: catálogo compartilhado (RF-OBJ-08), cópia de objetivos (RF-OBJ-07), boletins em lote (RF-BOL-07), importação CSV de alunos (RF-TUR-07), offline (RNF-11), importação de notas por planilha (RF-NOT-12) e lançamento de nota fora da grade (RF-NOT-13) (a modalidade por notas e mista, RF-NOT-01 a 06, 08, 09 e 11, entrou na Fase 1 com o M9a, D-39) e os gráficos G1, G2, G4, G5, G7 e G8 (decidido em D-04).
