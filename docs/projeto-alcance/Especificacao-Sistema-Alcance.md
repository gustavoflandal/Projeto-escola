# Sistema de Registro Pedagógico — Especificação Completa

Oct 26, 2026 · @Gustavo

## Visão geral

O sistema substitui a planilha `CHAMADA 4ºB - 2026.xlsx` por uma aplicação web multiusuário, preservando integralmente o método de trabalho da professora e eliminando a fragilidade das fórmulas encadeadas entre abas.

A planilha atual sustenta, para uma única turma de 12 alunos, 4 bimestres, 6 disciplinas, 202 dias letivos e cerca de 800 objetivos de aprendizagem avaliados individualmente. Toda a integração entre chamada, bimestres, médias e boletim é feita por referência de célula, o que produz três problemas recorrentes:

1. **Quebra de referência.** A própria aba de instruções adverte que excluir linhas ou colunas causa perda de referência e erro. O boletim já exibe `Verificar nome` em todas as disciplinas e carrega o nome de uma aluna de outra turma (`3ºA`), evidência de que as referências se romperam.
2. **Nota deprimida por objetivo não avaliado.** O percentual atingido divide o total de `A` pelo total de objetivos cadastrados, sem distinguir o que ainda não foi avaliado. No 4º bimestre de Geografia, um aluno com 2 acertos em 46 objetivos — dos quais 43 sequer foram trabalhados — aparece com nota 0,43.
3. **Uso individual.** O arquivo é de uma professora em uma máquina. Não há acesso simultâneo, histórico de alteração, cópia de segurança nem reaproveitamento do catálogo de objetivos entre turmas ou entre anos.

### Objetivos do sistema

| # | Objetivo | Indicador de sucesso |
| --- | --- | --- |
| 1 | Registrar chamada, conteúdo diário e avaliação por objetivo sem quebra de integridade | Zero ocorrências de referência inválida; exclusão de aluno não afeta notas dos demais |
| 2 | Dar a cada professor um espaço próprio e isolado | Professor acessa apenas as turmas que leciona, sem configuração manual |
| 3 | Anexar imagens e documentos à evidência de cada objetivo | Objetivo aceita anexos; galeria por objetivo, bimestre e turma |
| 4 | Permitir cadastro livre de novos objetivos | Professor cria, edita, reordena e desativa objetivos sem apoio técnico |
| 5 | Gerar médias e boletim automaticamente e de forma auditável | Boletim reproduz os valores da planilha para o 1º e 3º bimestres de 2026 |
| 6 | Reduzir o tempo de lançamento diário | Chamada de uma turma lançada em até 30 segundos |

### Para quem

Usuário primário é o professor regente de turma, que lança chamada diariamente e avalia objetivos ao longo do bimestre. Usuário secundário é a coordenação pedagógica, que consulta turmas, acompanha indicadores e emite boletins. O sistema nasce para uma escola de ensino fundamental, com turno único e regime de quatro bimestres.

## Origem dos requisitos

Cada aba da planilha foi mapeada para um módulo do sistema. Nenhuma funcionalidade existente é descartada; o que era referência de célula passa a ser relacionamento entre tabelas.

| Aba da planilha | Conteúdo hoje | Módulo correspondente | Observação de migração |
| --- | --- | --- | --- |
| Calendário 2026 | Imagem do calendário divulgado pela escola | Anexos da turma, categoria Calendário | Vira upload de imagem, não dado estruturado |
| Cronograma | Imagem do cronograma da escola | Anexos da turma, categoria Cronograma | Idem |
| INSTRUÇÕES | Orientações de preenchimento e advertências | Ajuda contextual na interface | As advertências deixam de existir: o sistema impede a quebra |
| Chamada | Grade aluno × data com `P` ou `F` | Módulo Chamada | 12 alunos × 202 dias letivos |
| Dias letivos | Três blocos de datas em formato serial | Módulo Calendário letivo | 202 datas convertidas e associadas ao bimestre |
| Conteúdo Diário | Quatro blocos (um por bimestre) de data e conteúdo | Módulo Conteúdo diário | Registro livre por data |
| 1ºBim a 4ºBim | Seis blocos por aba: disciplina, cabeçalho do professor, lista de objetivos, grade `A`/`NA` e linha de % atingido | Módulos Objetivos e Avaliação | 24 combinações disciplina × bimestre |
| Médias 2026 | Notas por disciplina e bimestre, média anual e faltas | Módulo Médias, calculado | Deixa de ser aba: passa a ser consulta derivada |
| Boletim | Boletim individual com seletor de aluno | Módulo Boletim | Inclui Língua Inglesa e Educação Física, ausentes nas abas de bimestre |
| Parâmetros | Legenda `A` = Atingido, `NA` = Não Atingido | Tabela de domínio do sistema | Vira enumeração fixa, com `NAV` acrescentado |

### Decisões derivadas da leitura

- **O boletim pede mais disciplinas que os bimestres entregam.** O boletim lista oito disciplinas, mas apenas seis têm objetivos cadastrados. Língua Inglesa e Educação Física são de outros professores. O sistema trata disciplina como catálogo da escola e vincula cada turma às disciplinas que efetivamente cursa, com professor responsável por vínculo.
- **Objetivos repetem-se entre bimestres e entre turmas.** Itens como `Qualidade de registros - margem em todas as laudas` aparecem em quase todos os blocos. O sistema separa o catálogo de objetivos da sua aplicação a uma turma, permitindo reaproveitamento.
- **A avaliação não é nota, é binário.** Não existe conceito numérico lançado pelo professor. A nota é sempre derivada da contagem de objetivos atingidos. Isso se mantém.
- **Faltas já são contadas por bimestre.** A planilha compara o total de faltas com os dias letivos do bimestre (49, 53, 48 e 52). O sistema calcula frequência percentual a partir dos mesmos números.

## Atores e permissões

O isolamento é por vínculo, não por configuração manual: o professor enxerga uma turma porque está vinculado a ela em alguma disciplina, e enxerga dentro dela apenas o que sua disciplina alcança.

### Perfis

| Perfil | Quem é | Alcance |
| --- | --- | --- |
| Professor | Regente ou especialista | Turmas em que tem vínculo. Dentro delas, objetivos e avaliações apenas das disciplinas que leciona |
| Professor regente | Professor com marca de regência na turma | Tudo do professor, mais chamada, conteúdo diário, alunos e calendário da turma |
| Coordenação | Coordenador pedagógico | Leitura de todas as turmas da escola, emissão de boletins, catálogo de objetivos |
| Administrador | Responsável técnico | Tudo, mais usuários, disciplinas, anos letivos e parâmetros |

A distinção entre professor e professor regente resolve um ponto que a planilha não trata: quem lança a chamada. A frequência é da turma, não da disciplina. Em uma turma de ensino fundamental com um regente e professores especialistas, apenas o regente lança presença; os especialistas avaliam objetivos das suas disciplinas.

### Matriz de permissões

Legenda: **C** criar · **L** ler · **E** editar · **X** excluir · **—** sem acesso

| Recurso | Professor | Prof. regente | Coordenação | Administrador |
| --- | --- | --- | --- | --- |
| Turma | L | L E | L | C L E X |
| Aluno | L | C L E X | L | C L E X |
| Calendário letivo | L | C L E X | L | C L E X |
| Chamada | L | C L E | L | C L E X |
| Conteúdo diário | L | C L E X | L | L |
| Catálogo de objetivos | C L | C L | C L E | C L E X |
| Objetivo da turma | C L E X (sua disciplina) | C L E X (sua disciplina) | L | C L E X |
| Avaliação de objetivo | C L E (sua disciplina) | C L E (sua disciplina) | L | C L E X |
| Anexo de objetivo | C L E X (seus) | C L E X (seus) | L | C L E X |
| Anexo da turma | L | C L E X | L | C L E X |
| Médias | L | L | L | L |
| Boletim | L (sua disciplina) | L (turma) | L | L |
| Usuários | — | — | L | C L E X |
| Parâmetros | — | — | L | C L E X |

### Regras de acesso

1. Nenhuma consulta retorna dado de turma à qual o usuário não está vinculado, inclusive por acesso direto a identificador na URL.
2. Médias e boletim são sempre derivados; nenhum perfil edita nota diretamente.
3. O catálogo de objetivos é compartilhado na escola para leitura e cópia, mas a aplicação de um objetivo a uma turma pertence ao professor da disciplina.
4. Exclusão de aluno, turma ou objetivo com avaliação registrada é desativação lógica, nunca remoção física.
5. Toda alteração em chamada, avaliação e objetivo é registrada em auditoria com usuário, data e valor anterior.

## Escopo

### Dentro do escopo

- Autenticação, sessão e recuperação de senha
- Cadastro de ano letivo, bimestres e datas letivas
- Cadastro de turmas, alunos e vínculo professor × turma × disciplina
- Lançamento de chamada com marcação de presença e falta
- Registro de conteúdo diário por data
- Catálogo de objetivos da escola e objetivos aplicados à turma
- Cadastro de novos objetivos pelo professor, com reordenação e desativação
- Avaliação de objetivo por aluno em três estados
- Anexo de imagens e documentos a objetivos e à turma
- Cálculo de nota por disciplina e bimestre, média anual, faltas e frequência
- Boletim individual em tela e em PDF
- Relatórios de acompanhamento por turma, aluno e objetivo
- Administração de usuários, disciplinas e parâmetros
- Carga inicial a partir da planilha de 2026

### Fora do escopo

| Item | Motivo |
| --- | --- |
| Portal para pais e alunos | Não há demanda na planilha; muda o perfil de segurança e exige consentimento formal |
| Lançamento de nota numérica direta | O método da escola é por objetivo atingido; nota numérica contradiz o modelo |
| Diário de classe com valor legal | Exige conformidade com a secretaria de educação, fora do levantamento atual |
| Integração com sistema acadêmico da escola | Nenhum sistema existente foi informado |
| Comunicação com responsáveis | Mensageria é projeto próprio |
| Aplicativo nativo | A interface web responsiva atende o uso em tablet |
| Horário de aulas e alocação de professores | Não consta na planilha |

### Premissas

1. O ano letivo tem quatro bimestres e os dias letivos são definidos pela escola, não calculados.
2. Um aluno pertence a uma única turma por ano letivo.
3. Uma turma tem exatamente um professor regente.
4. A avaliação é binária por objetivo; não há peso diferente entre objetivos.
5. O volume é pequeno: dezenas de turmas, centenas de alunos, dezenas de milhares de avaliações por ano. Não há requisito de escala.

### Restrições

1. A nota calculada deve reproduzir exatamente os valores já existentes na planilha de 2026 para os bimestres encerrados, sob pena de rejeição pela professora.
2. A interface precisa funcionar em tablet, porque o lançamento de chamada ocorre em sala.
3. O sistema opera em português do Brasil, sem previsão de outro idioma.
4. Dados de menores de idade exigem tratamento conforme a LGPD, detalhado na seção de segurança.

## Requisitos funcionais

Identificação `RF-<módulo>-<número>`. Prioridade: **Obrigatório** entra na primeira versão, **Importante** na segunda, **Desejável** fica no backlog.

### Autenticação e conta — AUT

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-AUT-01 | Autenticar por e-mail e senha, com bloqueio temporário após cinco tentativas erradas | Obrigatório |
| RF-AUT-02 | Encerrar sessão por inatividade de 8 horas e permitir logout explícito | Obrigatório |
| RF-AUT-03 | Recuperar senha por link com validade de 30 minutos enviado ao e-mail cadastrado | Obrigatório |
| RF-AUT-04 | Exigir troca de senha no primeiro acesso de conta criada pelo administrador | Obrigatório |
| RF-AUT-05 | Permitir ao usuário editar nome, e-mail de contato e foto de perfil | Importante |
| RF-AUT-06 | Registrar data e origem do último acesso | Importante |

### Ano letivo e calendário — CAL

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-CAL-01 | Cadastrar ano letivo com quatro bimestres, cada um com data de início e fim | Obrigatório |
| RF-CAL-02 | Cadastrar dias letivos por turma, individualmente ou em lote por intervalo de datas | Obrigatório |
| RF-CAL-03 | Derivar o bimestre de uma data letiva a partir do intervalo do bimestre, permitindo correção manual | Obrigatório |
| RF-CAL-04 | Exibir total de dias letivos por bimestre e confrontar com o previsto pela escola | Obrigatório |
| RF-CAL-05 | Marcar dia não letivo com motivo (feriado, recesso, suspensão) e excluí-lo do cálculo de frequência | Importante |
| RF-CAL-06 | Copiar o calendário de uma turma para outra do mesmo ano letivo | Importante |
| RF-CAL-07 | Importar calendário a partir de arquivo CSV | Desejável |

### Turmas e alunos — TUR

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-TUR-01 | Cadastrar turma com nome, ano letivo, turno e professor regente | Obrigatório |
| RF-TUR-02 | Vincular disciplinas à turma, cada uma com professor responsável | Obrigatório |
| RF-TUR-03 | Cadastrar aluno com número de chamada, nome completo e data de nascimento | Obrigatório |
| RF-TUR-04 | Reordenar a numeração de chamada automaticamente por ordem alfabética, com ajuste manual | Obrigatório |
| RF-TUR-05 | Desativar aluno com data de saída, preservando todo o histórico de chamada e avaliação | Obrigatório |
| RF-TUR-06 | Transferir aluno entre turmas do mesmo ano letivo, mantendo o histórico na turma de origem | Importante |
| RF-TUR-07 | Importar lista de alunos por CSV ou colagem de texto | Importante |
| RF-TUR-08 | Duplicar turma para o ano letivo seguinte, com ou sem alunos | Desejável |

### Chamada — CHA

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-CHA-01 | Lançar chamada do dia em grade única com todos os alunos da turma | Obrigatório |
| RF-CHA-02 | Marcar todos como presentes em um toque e ajustar apenas as exceções | Obrigatório |
| RF-CHA-03 | Registrar presença, falta e falta justificada, esta última com motivo em texto livre | Obrigatório |
| RF-CHA-04 | Salvar automaticamente a cada marcação, sem botão de confirmação | Obrigatório |
| RF-CHA-05 | Bloquear lançamento em data que não é dia letivo da turma | Obrigatório |
| RF-CHA-06 | Exibir grade mensal aluno × dia, com totais por linha e por coluna | Obrigatório |
| RF-CHA-07 | Sinalizar dias letivos passados sem chamada lançada | Importante |
| RF-CHA-08 | Alertar quando a frequência de um aluno cair abaixo do mínimo configurado | Importante |
| RF-CHA-09 | Exportar a grade de chamada do bimestre em PDF e planilha | Importante |

### Conteúdo diário — CON

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-CON-01 | Registrar o conteúdo trabalhado em cada dia letivo, em texto livre | Obrigatório |
| RF-CON-02 | Listar o conteúdo do bimestre em ordem cronológica, com busca por palavra | Obrigatório |
| RF-CON-03 | Associar o registro diário a uma ou mais disciplinas | Importante |
| RF-CON-04 | Vincular objetivos trabalhados ao registro do dia | Importante |
| RF-CON-05 | Anexar arquivos ao registro diário | Importante |
| RF-CON-06 | Exportar o conteúdo diário do bimestre em PDF | Importante |

### Objetivos — OBJ

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-OBJ-01 | Cadastrar objetivo com disciplina, bimestre, descrição e referência opcional | Obrigatório |
| RF-OBJ-02 | Listar objetivos de uma turma por disciplina e bimestre, na ordem definida pelo professor | Obrigatório |
| RF-OBJ-03 | Reordenar objetivos por arrastar ou por campo de ordem | Obrigatório |
| RF-OBJ-04 | Editar a descrição de objetivo já avaliado, preservando as avaliações | Obrigatório |
| RF-OBJ-05 | Desativar objetivo, removendo-o do cálculo sem apagar o histórico | Obrigatório |
| RF-OBJ-06 | Cadastrar vários objetivos de uma vez, um por linha, em área de texto | Obrigatório |
| RF-OBJ-07 | Copiar objetivos de outra turma, outro bimestre ou outro ano letivo | Importante |
| RF-OBJ-08 | Manter catálogo de objetivos da escola, pesquisável, para reaproveitamento | Importante |
| RF-OBJ-09 | Marcar objetivo como recorrente, para replicação automática nos quatro bimestres | Importante |
| RF-OBJ-10 | Vincular objetivo a habilidade da BNCC por código | Desejável |

### Avaliação — AVA

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-AVA-01 | Avaliar cada objetivo por aluno em três estados: Atingido, Não atingido e Não avaliado | Obrigatório |
| RF-AVA-02 | Exibir grade objetivo × aluno, com rolagem e cabeçalho fixo | Obrigatório |
| RF-AVA-03 | Salvar automaticamente a cada marcação | Obrigatório |
| RF-AVA-04 | Aplicar o mesmo valor a uma linha inteira ou a uma coluna inteira em um comando | Obrigatório |
| RF-AVA-05 | Exibir, em tempo real, o percentual atingido por aluno e por objetivo | Obrigatório |
| RF-AVA-06 | Destacar objetivos com baixo índice de êxito na turma | Importante |
| RF-AVA-07 | Registrar observação por aluno e objetivo | Importante |
| RF-AVA-08 | Exibir histórico de alteração de uma avaliação | Importante |

### Anexos — ANX

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-ANX-01 | Anexar imagens e documentos a um objetivo da turma | Obrigatório |
| RF-ANX-02 | Anexar imagens à turma, classificadas como Calendário, Cronograma ou Geral | Obrigatório |
| RF-ANX-03 | Exibir miniatura de imagem e ícone por tipo de documento | Obrigatório |
| RF-ANX-04 | Visualizar imagem ampliada e navegar entre anexos do mesmo objetivo | Obrigatório |
| RF-ANX-05 | Excluir anexo que o próprio usuário enviou | Obrigatório |
| RF-ANX-06 | Anexar evidência a um aluno específico dentro de um objetivo | Importante |
| RF-ANX-07 | Galeria consolidada do bimestre, filtrável por disciplina e objetivo | Importante |
| RF-ANX-08 | Capturar foto diretamente pela câmera do tablet | Desejável |

### Médias e boletim — BOL

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-BOL-01 | Calcular a nota de cada disciplina e bimestre a partir das avaliações | Obrigatório |
| RF-BOL-02 | Calcular média anual por disciplina e total de faltas por bimestre | Obrigatório |
| RF-BOL-03 | Exibir quadro de médias da turma, aluno × disciplina × bimestre | Obrigatório |
| RF-BOL-04 | Emitir boletim individual em tela e em PDF, com cabeçalho da escola | Obrigatório |
| RF-BOL-05 | Exibir a frequência percentual ao lado do total de faltas | Obrigatório |
| RF-BOL-06 | Indicar o resultado final conforme os parâmetros de aprovação | Obrigatório |
| RF-BOL-07 | Emitir boletins de toda a turma em um único PDF | Importante |
| RF-BOL-08 | Mostrar a memória de cálculo da nota: objetivos atingidos sobre avaliados | Importante |
| RF-BOL-09 | Incluir campo de observações da escola no boletim | Importante |

### Relatórios — REL

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-REL-01 | Painel inicial com pendências do professor: chamadas e conteúdos em atraso | Obrigatório |
| RF-REL-02 | Relatório de evolução do aluno ao longo dos quatro bimestres | Importante |
| RF-REL-03 | Relatório de objetivos não atingidos por turma, ordenado por incidência | Importante |
| RF-REL-04 | Relatório de frequência com alunos abaixo do mínimo | Importante |
| RF-REL-05 | Exportação de qualquer relatório em PDF e planilha | Importante |

### Administração — ADM

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-ADM-01 | Cadastrar usuários, atribuir perfil e ativar ou desativar conta | Obrigatório |
| RF-ADM-02 | Manter catálogo de disciplinas com área do conhecimento e ordem de exibição | Obrigatório |
| RF-ADM-03 | Configurar média mínima de aprovação e frequência mínima | Obrigatório |
| RF-ADM-04 | Cadastrar dados da escola para o cabeçalho do boletim | Obrigatório |
| RF-ADM-05 | Consultar o registro de auditoria por usuário, recurso e período | Importante |
| RF-ADM-06 | Disparar e baixar cópia de segurança do banco | Importante |

## Regras de negócio e fórmulas

A nota nunca é digitada: é sempre derivada da contagem de objetivos atingidos. As fórmulas abaixo reproduzem a planilha, com uma correção deliberada no denominador, justificada em RN-04.

### RN-01 · Estados da avaliação

| Estado | Sigla | Significado | Entra no numerador | Entra no denominador |
| --- | --- | --- | --- | --- |
| Atingido | `A` | O aluno demonstrou o objetivo | Sim | Sim |
| Não atingido | `NA` | Trabalhado e não demonstrado | Não | Sim |
| Não avaliado | `NAV` | Ainda não trabalhado ou aluno ausente | Não | Não |

`NAV` é o estado inicial de toda avaliação e não existe na planilha. É o que separa um objetivo reprovado de um objetivo que ainda não chegou.

### RN-02 · Nota por disciplina e bimestre

Para o aluno *a*, disciplina *d* e bimestre *b*:

```latex
N_{a,d,b} = \frac{|\{o \in O_{d,b} : av(a,o) = A\}|}{|\{o \in O_{d,b} : av(a,o) \neq NAV\}|} \times 10
```

onde `O_{d,b}` é o conjunto de objetivos **ativos** da turma naquela disciplina e bimestre.

- O resultado é arredondado a uma casa decimal, meia unidade para cima.
- Se o denominador for zero, a nota é nula e o boletim exibe traço. Nunca exibe zero.
- Objetivos desativados saem dos dois conjuntos, inclusive retroativamente.

### RN-03 · Equivalência com a planilha

A planilha calcula a quantidade de `A` dividida pela quantidade de objetivos informados, multiplicada por 10. Conferência em quatro blocos do 1º bimestre, aluno Arthur Bernardoni Patek:

| Disciplina | Objetivos | Atingidos | Cálculo | Planilha |
| --- | --- | --- | --- | --- |
| Língua Portuguesa | 33 | 18 | 18 ÷ 33 × 10 = 5,45 | 5,4545 |
| Matemática | 19 | 14 | 14 ÷ 19 × 10 = 7,37 | 7,3684 |
| Geografia | 25 | 19 | 19 ÷ 25 × 10 = 7,60 | 7,6000 |
| Arte | 10 | 8 | 8 ÷ 10 × 10 = 8,00 | 8,0000 |

Com todos os objetivos avaliados, RN-02 produz exatamente o mesmo número. A divergência só aparece em bimestre em andamento, e é intencional.

### RN-04 · Por que o denominador muda

No 4º bimestre de Geografia a planilha registra 46 objetivos, dos quais apenas três foram avaliados. O aluno Arthur tem dois `A` e um `NA`, e a planilha apresenta nota 0,43, porque divide por 46.

| Critério | Denominador | Nota | Leitura |
| --- | --- | --- | --- |
| Planilha | 46 objetivos cadastrados | 0,4 | O aluno parece estar reprovando |
| RN-02 | 3 objetivos avaliados | 6,7 | O aluno acertou 2 dos 3 objetivos trabalhados |

A nota da planilha só se torna verdadeira no último dia do bimestre. O sistema adota o denominador de avaliados e exibe, ao lado da nota, a cobertura do bimestre — `3 de 46 objetivos avaliados` — para que a professora saiba que o número ainda é parcial. No fechamento do bimestre os dois critérios convergem, desde que todo objetivo tenha sido avaliado.

### RN-05 · Fechamento de bimestre

1. O professor solicita o fechamento da disciplina no bimestre.
2. O sistema lista os objetivos com avaliação `NAV` pendente.
3. O professor escolhe desativar os objetivos não trabalhados ou marcá-los como `NA`.
4. Com zero pendências, a nota é congelada e passa a constar no boletim como definitiva.
5. Reabertura exige perfil de coordenação e fica registrada em auditoria.

### RN-06 · Média anual

```latex
M_{a,d} = \frac{\sum_{b=1}^{4} N_{a,d,b}}{|\{b : N_{a,d,b} \neq \text{nulo}\}|}
```

Média aritmética simples dos bimestres com nota apurada. Bimestre sem objetivos avaliados não entra no divisor. A média anual só é considerada final quando os quatro bimestres estiverem fechados.

### RN-07 · Faltas e frequência

Faltas do bimestre são a contagem de registros de chamada com estado `F`. Falta justificada conta como ausência para frequência e é destacada à parte no boletim.

```latex
F_{a,b} = \frac{P_{a,b}}{D_b} \times 100
```

`P` é o total de presenças e `D` o total de dias letivos do bimestre na turma. A planilha de 2026 informa 49, 53, 48 e 52 dias letivos, totalizando 202. Dia letivo sem chamada lançada não entra em `D` até que a chamada seja registrada, e o sistema sinaliza a pendência.

### RN-08 · Resultado final

| Condição | Resultado |
| --- | --- |
| Bimestres em aberto | Em curso |
| Média anual ≥ média mínima **e** frequência anual ≥ mínima | Aprovado |
| Média anual ≥ média mínima **e** frequência abaixo da mínima | Reprovado por frequência |
| Média anual < média mínima | Reprovado por aproveitamento |

Média mínima e frequência mínima são parâmetros da escola, com padrão de 6,0 e 75%.

### RN-09 · Integridade referencial

O problema central da planilha desaparece por construção:

1. Aluno excluído é desativado, nunca removido. As avaliações seguem ligadas por identificador, não por posição de linha.
2. Objetivo renomeado mantém suas avaliações, porque o vínculo é pelo identificador do objetivo.
3. Reordenar objetivos ou alunos não altera nenhum resultado.
4. Não existe `Verificar nome`: o boletim lê o aluno pelo identificador da turma.

### RN-10 · Unicidade

| Entidade | Chave única |
| --- | --- |
| Aluno | turma + número de chamada (entre ativos) |
| Dia letivo | turma + data |
| Chamada | aluno + dia letivo |
| Avaliação | aluno + objetivo da turma |
| Conteúdo diário | turma + data |
| Vínculo docente | turma + disciplina |
| Usuário | e-mail |

## Modalidades de avaliação

A avaliação por objetivos atende a escolas de método próprio, que são minoria. A grande maioria das escolas brasileiras lança nota por prova e calcula média ponderada. Suportar as duas modalidades, e a combinação delas, é o que leva o sistema de uma escola para um mercado.

A decisão estrutural: **a modalidade é propriedade do vínculo turma × disciplina**, não do sistema nem da escola. A mesma escola pode avaliar Matemática por provas e Arte por objetivos; a mesma turma pode mudar de modalidade entre bimestres. O boletim não muda de forma — apenas a origem do número.

### As três modalidades

| Modalidade | Como a nota nasce | Para quem |
| --- | --- | --- |
| Por objetivos | Contagem de objetivos atingidos (RN-02) | Escolas de método por competências |
| Por notas | Média ponderada de instrumentos avaliativos | Escolas de método tradicional |
| Mista | Composição das duas, com pesos | Escolas em transição, ou disciplinas de natureza distinta |

### Instrumentos avaliativos

Na modalidade por notas, o professor cadastra os instrumentos do bimestre antes de lançar qualquer nota. Cada instrumento tem tipo, peso, data e valor máximo.

| Campo | Regra |
| --- | --- |
| Tipo | Prova, trabalho, seminário, participação, projeto, recuperação, outro |
| Peso | Decimal de 0,1 a 10,0; define a participação do instrumento na média |
| Valor máximo | Padrão 10,0; aceita outras escalas (100, 5) convertidas na apuração |
| Data | Dentro do intervalo do bimestre; não precisa ser dia letivo |
| Descrição | Texto livre: conteúdo cobrado, critérios |

Um instrumento sem nota lançada para nenhum aluno não entra no cálculo, pela mesma razão que `NAV` não entra: avaliação não aplicada não é avaliação ruim.

### RN-11 · Média por notas

Para o aluno *a*, disciplina *d* e bimestre *b*, sobre o conjunto `I` de instrumentos com nota lançada para aquele aluno:

```latex
N^{notas}_{a,d,b} = \frac{\sum_{i \in I} \left( \frac{n_{a,i}}{max_i} \times 10 \right) \times p_i}{\sum_{i \in I} p_i}
```

onde `n` é a nota lançada, `max` o valor máximo do instrumento e `p` o seu peso. A normalização por `max` permite que uma prova valendo 100 e um trabalho valendo 10 convivam no mesmo bimestre.

- Resultado arredondado a uma casa decimal, meia unidade para cima.
- Instrumento sem nota para o aluno fica fora dos dois somatórios, e a tela mostra quantos instrumentos faltam.
- Nota ausente por falta no dia da prova é registrada como tal, distinta de zero: zero é desempenho, ausência é fato administrativo. O professor decide, por instrumento, se a ausência vira zero ou fica fora do cálculo.

### RN-12 · Média mista

```latex
N^{misto}_{a,d,b} = N^{obj}_{a,d,b} \times w_{obj} + N^{notas}_{a,d,b} \times w_{notas}
```

Com `w_obj + w_notas = 1`, configurados no vínculo turma × disciplina. O padrão de uma disciplina mista é 50/50. Se uma das duas parcelas não tiver dado apurável no bimestre, a outra responde sozinha pela nota, e o boletim sinaliza a composição reduzida.

### RN-13 · Recuperação

A recuperação é um instrumento de tipo próprio, com política escolhida por escola:

| Política | Efeito |
| --- | --- |
| Substitutiva | A nota da recuperação substitui a média do bimestre quando for maior |
| Média aritmética | Nota final do bimestre é a média entre a média original e a recuperação |
| Média com piso | Média entre as duas, limitada a um teto configurável (comumente 6,0) |
| Paralela | A recuperação entra como instrumento comum, com peso próprio |

A média original nunca é apagada. O boletim e a auditoria guardam os dois valores, e a memória de cálculo mostra qual política foi aplicada.

### RN-14 · Resultado final nas três modalidades

RN-08 continua valendo sem alteração. A média anual (RN-06) é a média aritmética dos bimestres com nota apurada, qualquer que seja a modalidade que os produziu. Isso é proposital: uma turma que mudou de método no meio do ano ainda fecha o ano.

Escolas que usam média anual ponderada por bimestre — comum no 4º bimestre com peso maior — configuram os pesos por ano letivo. O padrão é peso 1 para os quatro.

### Entidades acrescentadas

| Entidade | Campos principais |
| --- | --- |
| `instrumento` | `id`, `turma_disciplina_id`, `bimestre_id`, `tipo`, `descricao`, `peso`, `valor_maximo`, `data`, `politica_ausencia`, `ativo` |
| `nota_lancada` | `id`, `instrumento_id`, `aluno_id`, `valor`, `ausente`, `observacao`, `lancado_por`, `lancado_em` — única por instrumento e aluno |
| `politica_recuperacao` | `id`, `escola_id`, `tipo`, `teto`, `ativa` |

O vínculo `turma_disciplina` ganha três campos: `modalidade` (enum `objetivos`, `notas`, `mista`), `peso_objetivos` e `peso_notas`.

### Requisitos — NOT

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-NOT-01 | Definir a modalidade de avaliação por turma e disciplina | Obrigatório |
| RF-NOT-02 | Cadastrar instrumentos do bimestre com tipo, peso, valor máximo e data | Obrigatório |
| RF-NOT-03 | Lançar notas em grade aluno × instrumento, com salvamento automático | Obrigatório |
| RF-NOT-04 | Registrar ausência no instrumento, distinta de nota zero | Obrigatório |
| RF-NOT-05 | Exibir a média parcial do bimestre a cada nota lançada | Obrigatório |
| RF-NOT-06 | Validar que a nota lançada não excede o valor máximo do instrumento | Obrigatório |
| RF-NOT-07 | Aplicar a política de recuperação configurada pela escola | Obrigatório |
| RF-NOT-08 | Exibir a memória de cálculo da média, instrumento a instrumento | Obrigatório |
| RF-NOT-09 | Copiar a estrutura de instrumentos de outra turma ou bimestre | Importante |
| RF-NOT-10 | Configurar peso por bimestre na média anual | Importante |
| RF-NOT-11 | Compor nota mista com pesos entre objetivos e instrumentos | Importante |
| RF-NOT-12 | Importar notas de uma planilha, conferindo contra a lista de alunos | Importante |
| RF-NOT-13 | Lançar nota por aluno individualmente, fora da grade | Desejável |

### Interface

A tela de lançamento espelha a de avaliação por objetivos: grade com instrumentos nas linhas e alunos nas colunas, cabeçalhos fixos, salvamento a cada campo. A diferença é que a célula recebe número, não estado.

- A coluna final traz a média parcial do aluno, recalculada a cada tecla.
- A linha final traz a média da turma no instrumento — o indicador que revela prova mal calibrada.
- Nota acima do valor máximo é recusada no próprio campo, com a mensagem do limite.
- Teclado numérico em tablet, avanço por `Enter` para o próximo aluno.

O seletor de modalidade fica na configuração da disciplina, não na tela de lançamento: trocar de método no meio de um bimestre é decisão pedagógica, não um clique de conveniência.

### Efeito sobre o restante da especificação

| Seção | Efeito |
| --- | --- |
| Regras de negócio | RN-02 passa a valer apenas na modalidade por objetivos; RN-06, RN-07 e RN-08 valem nas três |
| Modelo de dados | Acrescenta três entidades e três campos em `turma_disciplina` |
| Boletim | Inalterado na forma; a memória de cálculo passa a indicar a modalidade |
| Módulo de análise | G1, G2, G5, G9, G10 e G11 funcionam nas três modalidades; G3, G4 e G8 só na modalidade por objetivos ou mista |
| Permissões | Instrumentos e notas seguem as mesmas regras de vínculo dos objetivos |
| Migração | Não afeta a carga de 2026, que é integralmente por objetivos |

### Posicionamento

Vale registrar o que esta seção significa comercialmente. A avaliação por objetivos é o diferencial do produto e nasceu de uma necessidade real; a avaliação por notas é a condição de entrada no mercado. Um sistema que só faz objetivos não é avaliado pela maioria das escolas, e um que só faz notas é indistinguível de uma dezena de concorrentes.

O argumento de venda é a modalidade mista: a escola adota o sistema pelo que já conhece e experimenta objetivos em uma disciplina, sem trocar de ferramenta.

## Modelo de dados

Dezesseis entidades. A separação entre `objetivo_catalogo` e `objetivo_turma` é a decisão estrutural central: permite reaproveitar objetivos entre turmas e anos sem acoplar as avaliações ao texto do objetivo.

![Figura 1 — Modelo de dados: 16 entidades, 13 relacionamentos](data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCA3NjAgNTMyIiB3aWR0aD0iNzYwIiBoZWlnaHQ9IjUzMiI+PGRlZnM+PG1hcmtlciBpZD0ic2V0YSIgdmlld0JveD0iMCAwIDEwIDEwIiByZWZYPSI5IiByZWZZPSI1IiBtYXJrZXJXaWR0aD0iNiIgbWFya2VySGVpZ2h0PSI2IiBvcmllbnQ9ImF1dG8tc3RhcnQtcmV2ZXJzZSI+PHBhdGggZD0iTTAgMEwxMCA1TDAgMTB6IiBmaWxsPSIjOGE4Mzc4Ii8+PC9tYXJrZXI+PC9kZWZzPjxyZWN0IHdpZHRoPSI3NjAiIGhlaWdodD0iNTMyIiBmaWxsPSIjZmZmZmZmIi8+PHRleHQgeD0iMjQiIHk9IjMyIiBmb250LXNpemU9IjE1IiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI2MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5DaGFtYWRhIGUgYXZhbGlhw6fDo28gc8OjbyBjcnV6YW1lbnRvczogYWx1bm8gw5cgZGlhIGxldGl2bywgYWx1bm8gw5cgb2JqZXRpdm88L3RleHQ+PHRleHQgeD0iMjQiIHk9IjUyIiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJzdGFydCIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPjE2IGVudGlkYWRlczsgYXMgZHVhcyBkZXN0YWNhZGFzIGNvbmNlbnRyYW0gdG9kbyBvIHZvbHVtZSBkZSByZWdpc3Ryb3M8L3RleHQ+PHBhdGggZD0iTTE4MCAxMjBIMjA5IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIgbWFya2VyLWVuZD0idXJsKCNzZXRhKSIvPjxwYXRoIGQ9Ik0zNjUgMTIwSDM5NCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiIG1hcmtlci1lbmQ9InVybCgjc2V0YSkiLz48cGF0aCBkPSJNNTc5IDEyMEg1NTAiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1IiBtYXJrZXItZW5kPSJ1cmwoI3NldGEpIi8+PHBhdGggZD0iTTEwMiAxNDFWMTc5IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIgbWFya2VyLWVuZD0idXJsKCNzZXRhKSIvPjxwYXRoIGQ9Ik0xMDIgMjIxVjI1OSIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiIG1hcmtlci1lbmQ9InVybCgjc2V0YSkiLz48cGF0aCBkPSJNMjg3IDE0MVYxNzkiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1IiBtYXJrZXItZW5kPSJ1cmwoI3NldGEpIi8+PHBhdGggZD0iTTE4MCAyODBIMjA5IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIgbWFya2VyLWVuZD0idXJsKCNzZXRhKSIvPjxwYXRoIGQ9Ik0yODcgMjIxVjI1OSIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiIG1hcmtlci1lbmQ9InVybCgjc2V0YSkiLz48cGF0aCBkPSJNNDcyIDE0MVYxNzkiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1IiBtYXJrZXItZW5kPSJ1cmwoI3NldGEpIi8+PHBhdGggZD0iTTU3OSAyMDBINTUwIiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIgbWFya2VyLWVuZD0idXJsKCNzZXRhKSIvPjxwYXRoIGQ9Ik00NzIgMjIxVjI1OSIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiIG1hcmtlci1lbmQ9InVybCgjc2V0YSkiLz48cGF0aCBkPSJNMzY1IDIwMEgzODBWMjgwSDM5NCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiIG1hcmtlci1lbmQ9InVybCgjc2V0YSkiLz48cGF0aCBkPSJNMjA5IDEzMkgxOTRWMzYwSDE4MCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiIG1hcmtlci1lbmQ9InVybCgjc2V0YSkiLz48cmVjdCB4PSIyNCIgeT0iOTkiIHdpZHRoPSIxNTYiIGhlaWdodD0iNDIiIHJ4PSI4IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIvPjx0ZXh0IHg9IjEwMiIgeT0iMTI1IiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNjAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+YW5vX2xldGl2bzwvdGV4dD48cmVjdCB4PSIyNCIgeT0iMTc5IiB3aWR0aD0iMTU2IiBoZWlnaHQ9IjQyIiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSIxMDIiIHk9IjIwNSIgZm9udC1zaXplPSIxMyIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjYwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPmJpbWVzdHJlPC90ZXh0PjxyZWN0IHg9IjI0IiB5PSIyNTkiIHdpZHRoPSIxNTYiIGhlaWdodD0iNDIiIHJ4PSI4IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIvPjx0ZXh0IHg9IjEwMiIgeT0iMjg1IiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNjAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+ZGlhX2xldGl2bzwvdGV4dD48cmVjdCB4PSIyNCIgeT0iMzM5IiB3aWR0aD0iMTU2IiBoZWlnaHQ9IjQyIiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSIxMDIiIHk9IjM2NSIgZm9udC1zaXplPSIxMyIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjYwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPmNvbnRldWRvX2RpYXJpbzwvdGV4dD48cmVjdCB4PSIyMDkiIHk9Ijk5IiB3aWR0aD0iMTU2IiBoZWlnaHQ9IjQyIiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSIyODciIHk9IjEyNSIgZm9udC1zaXplPSIxMyIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjYwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPnR1cm1hPC90ZXh0PjxyZWN0IHg9IjIwOSIgeT0iMTc5IiB3aWR0aD0iMTU2IiBoZWlnaHQ9IjQyIiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSIyODciIHk9IjIwNSIgZm9udC1zaXplPSIxMyIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjYwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPmFsdW5vPC90ZXh0PjxyZWN0IHg9IjIwOSIgeT0iMjU5IiB3aWR0aD0iMTU2IiBoZWlnaHQ9IjQyIiByeD0iOCIgZmlsbD0iIzI1NjNlYiIgZmlsbC1vcGFjaXR5PSIwLjEyIiBzdHJva2U9IiMyNTYzZWIiIHN0cm9rZS13aWR0aD0iMiIvPjx0ZXh0IHg9IjI4NyIgeT0iMjg1IiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNjAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+Y2hhbWFkYTwvdGV4dD48cmVjdCB4PSIzOTQiIHk9Ijk5IiB3aWR0aD0iMTU2IiBoZWlnaHQ9IjQyIiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSI0NzIiIHk9IjEyNSIgZm9udC1zaXplPSIxMyIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjYwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPnR1cm1hX2Rpc2NpcGxpbmE8L3RleHQ+PHJlY3QgeD0iMzk0IiB5PSIxNzkiIHdpZHRoPSIxNTYiIGhlaWdodD0iNDIiIHJ4PSI4IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIvPjx0ZXh0IHg9IjQ3MiIgeT0iMjA1IiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNjAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+b2JqZXRpdm9fdHVybWE8L3RleHQ+PHJlY3QgeD0iMzk0IiB5PSIyNTkiIHdpZHRoPSIxNTYiIGhlaWdodD0iNDIiIHJ4PSI4IiBmaWxsPSIjMjU2M2ViIiBmaWxsLW9wYWNpdHk9IjAuMTIiIHN0cm9rZT0iIzI1NjNlYiIgc3Ryb2tlLXdpZHRoPSIyIi8+PHRleHQgeD0iNDcyIiB5PSIyODUiIGZvbnQtc2l6ZT0iMTMiIGZpbGw9IiMxYzFhMTciIHRleHQtYW5jaG9yPSJtaWRkbGUiIGZvbnQtd2VpZ2h0PSI2MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5hdmFsaWFjYW88L3RleHQ+PHJlY3QgeD0iNTc5IiB5PSI5OSIgd2lkdGg9IjE1NiIgaGVpZ2h0PSI0MiIgcng9IjgiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1Ii8+PHRleHQgeD0iNjU3IiB5PSIxMjUiIGZvbnQtc2l6ZT0iMTMiIGZpbGw9IiMxYzFhMTciIHRleHQtYW5jaG9yPSJtaWRkbGUiIGZvbnQtd2VpZ2h0PSI2MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5kaXNjaXBsaW5hPC90ZXh0PjxyZWN0IHg9IjU3OSIgeT0iMTc5IiB3aWR0aD0iMTU2IiBoZWlnaHQ9IjQyIiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSI2NTciIHk9IjIwNSIgZm9udC1zaXplPSIxMyIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjYwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPm9iamV0aXZvX2NhdGFsb2dvPC90ZXh0Pjx0ZXh0IHg9IjExMiIgeT0iMTY2IiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJzdGFydCIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPjE6NDwvdGV4dD48dGV4dCB4PSIyOTciIHk9IjE2NiIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj4xOk48L3RleHQ+PHRleHQgeD0iMjk3IiB5PSIyNDYiIGZvbnQtc2l6ZT0iMTEuNSIgZmlsbD0iIzVjNTY0ZCIgdGV4dC1hbmNob3I9InN0YXJ0IiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+MTpOPC90ZXh0Pjx0ZXh0IHg9IjQ4MiIgeT0iMjQ2IiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJzdGFydCIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPjE6TjwvdGV4dD48cmVjdCB4PSIyNCIgeT0iNDA2IiB3aWR0aD0iNzEyIiBoZWlnaHQ9IjEwMiIgcng9IjgiIGZpbGw9IiNlZmVjZTYiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1Ii8+PHRleHQgeD0iNDAiIHk9IjQzMCIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5BcG9pbzogY29udGFzLCBwYXLDom1ldHJvcywgYXJxdWl2b3MgZSB0cmlsaGEgZGUgYWx0ZXJhw6fDtWVzPC90ZXh0PjxyZWN0IHg9IjI0IiB5PSI0NDUiIHdpZHRoPSIxNTYiIGhlaWdodD0iNDIiIHJ4PSI4IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIvPjx0ZXh0IHg9IjEwMiIgeT0iNDcxIiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNjAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+dXN1YXJpbzwvdGV4dD48cmVjdCB4PSIyMDkiIHk9IjQ0NSIgd2lkdGg9IjE1NiIgaGVpZ2h0PSI0MiIgcng9IjgiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1Ii8+PHRleHQgeD0iMjg3IiB5PSI0NzEiIGZvbnQtc2l6ZT0iMTMiIGZpbGw9IiMxYzFhMTciIHRleHQtYW5jaG9yPSJtaWRkbGUiIGZvbnQtd2VpZ2h0PSI2MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5lc2NvbGE8L3RleHQ+PHJlY3QgeD0iMzk0IiB5PSI0NDUiIHdpZHRoPSIxNTYiIGhlaWdodD0iNDIiIHJ4PSI4IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIvPjx0ZXh0IHg9IjQ3MiIgeT0iNDcxIiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNjAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+YW5leG88L3RleHQ+PHJlY3QgeD0iNTc5IiB5PSI0NDUiIHdpZHRoPSIxNTYiIGhlaWdodD0iNDIiIHJ4PSI4IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIvPjx0ZXh0IHg9IjY1NyIgeT0iNDcxIiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNjAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+YXVkaXRvcmlhPC90ZXh0PjxwYXRoIGQ9Ik00NzIgNDQ1VjMwMSIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiIHN0cm9rZS1kYXNoYXJyYXk9IjQgNCIvPjx0ZXh0IHg9IjQ4MiIgeT0iMzkwIiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJzdGFydCIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPmVzY29wbyBwb2xpbcOzcmZpY288L3RleHQ+PC9zdmc+)

*Figura 1 — Modelo de dados: 16 entidades, 13 relacionamentos*

As duas entidades destacadas são cruzamentos definidos por chave composta: `chamada` por aluno e dia letivo, `avaliacao` por aluno e objetivo da turma. É nelas que toda a quebra de referência da planilha deixa de ser possível.

### Entidades

| Entidade | Função | Cardinalidade relevante |
| --- | --- | --- |
| `usuario` | Conta de acesso | 1 usuário — N vínculos docentes |
| `escola` | Dados institucionais e parâmetros | Registro único |
| `ano_letivo` | Ano com seus quatro bimestres | 1 ano — N turmas |
| `bimestre` | Período com data de início e fim | 4 por ano letivo |
| `disciplina` | Catálogo da escola | 1 disciplina — N vínculos |
| `turma` | Turma de um ano letivo | 1 turma — N alunos |
| `turma_disciplina` | Vínculo turma × disciplina × professor | Resolve N:N entre turma e disciplina |
| `aluno` | Aluno matriculado | 1 aluno — N chamadas e avaliações |
| `dia_letivo` | Data letiva da turma | 1 dia — N chamadas |
| `chamada` | Presença de um aluno em um dia | aluno × dia\_letivo, única |
| `conteudo_diario` | Conteúdo trabalhado no dia | turma × data, única |
| `objetivo_catalogo` | Texto reaproveitável do objetivo | 1 catálogo — N aplicações |
| `objetivo_turma` | Objetivo aplicado a turma, disciplina e bimestre | 1 objetivo — N avaliações |
| `avaliacao` | Estado do aluno em um objetivo | aluno × objetivo\_turma, única |
| `anexo` | Arquivo ligado a objetivo, turma ou conteúdo | Polimórfico por escopo |
| `auditoria` | Trilha de alterações | Somente inserção |

### Dicionário — núcleo pedagógico

**`objetivo_turma`**

| Campo | Tipo | Regra |
| --- | --- | --- |
| `id` | UUID | Chave primária |
| `turma_disciplina_id` | FK | Define turma, disciplina e professor responsável |
| `bimestre_id` | FK | 1 a 4 do ano letivo da turma |
| `catalogo_id` | FK nula | Origem no catálogo, se houver |
| `descricao` | Texto 500 | Obrigatório; editável sem perder avaliações |
| `referencia` | Texto 20 | Campo `Ref.` da planilha, opcional |
| `ordem` | Inteiro | Posição na lista; reordenável |
| `ativo` | Booleano | Falso remove do cálculo sem apagar histórico |
| `criado_por` | FK usuário | Auditoria |
| `criado_em` | Timestamp | Auditoria |

**`avaliacao`**

| Campo | Tipo | Regra |
| --- | --- | --- |
| `id` | UUID | Chave primária |
| `objetivo_turma_id` | FK | Única em conjunto com `aluno_id` |
| `aluno_id` | FK | Aluno deve pertencer à turma do objetivo |
| `estado` | Enum | `A`, `NA` ou `NAV`; padrão `NAV` |
| `observacao` | Texto 500 | Opcional |
| `avaliado_por` | FK usuário | Último autor |
| `avaliado_em` | Timestamp | Atualizado a cada alteração |

**`chamada`**

| Campo | Tipo | Regra |
| --- | --- | --- |
| `id` | UUID | Chave primária |
| `dia_letivo_id` | FK | Única em conjunto com `aluno_id` |
| `aluno_id` | FK | Aluno ativo na data |
| `estado` | Enum | `P`, `F` ou `FJ` |
| `justificativa` | Texto 300 | Obrigatória quando `FJ` |
| `lancado_por` | FK usuário | Auditoria |
| `lancado_em` | Timestamp | Auditoria |

### Dicionário — estrutura escolar

**`turma`** — `id`, `ano_letivo_id`, `nome` (texto 40, exemplo `4ºB`), `turno` (enum manhã, tarde, integral), `regente_id` (FK usuário), `ativa` (booleano). Único: `ano_letivo_id` + `nome`.

**`turma_disciplina`** — `id`, `turma_id`, `disciplina_id`, `professor_id`, `carga_horaria` (inteiro, opcional). Único: `turma_id` + `disciplina_id`. É por aqui que o isolamento por professor opera.

**`aluno`** — `id`, `turma_id`, `numero` (inteiro), `nome` (texto 120), `data_nascimento` (data), `ativo` (booleano), `data_saida` (data, nula), `observacoes` (texto). Único: `turma_id` + `numero` entre ativos.

**`dia_letivo`** — `id`, `turma_id`, `data`, `bimestre_id`, `letivo` (booleano), `motivo_nao_letivo` (texto 100). Único: `turma_id` + `data`.

**`disciplina`** — `id`, `nome` (texto 60), `area_conhecimento` (texto 80), `ordem` (inteiro), `ativa`. As oito do boletim: Língua Portuguesa, Língua Inglesa, Educação Física, Arte, Matemática, História, Geografia e Ciências.

**`conteudo_diario`** — `id`, `turma_id`, `data`, `bimestre_id`, `conteudo` (texto longo), `disciplinas` (lista de FK), `registrado_por`, `registrado_em`. Único: `turma_id` + `data`.

### Dicionário — apoio

**`anexo`** — `id`, `escopo` (enum `objetivo`, `turma`, `conteudo`, `avaliacao`), `referencia_id` (UUID do alvo), `categoria` (enum `calendario`, `cronograma`, `evidencia`, `geral`), `nome_original`, `caminho_armazenamento`, `tipo_mime`, `tamanho_bytes`, `largura`, `altura`, `descricao` (texto 300), `enviado_por`, `enviado_em`.

**`usuario`** — `id`, `nome`, `email` (único), `senha_hash`, `perfil` (enum `professor`, `coordenacao`, `administrador`), `ativo`, `trocar_senha` (booleano), `ultimo_acesso`.

**`auditoria`** — `id`, `usuario_id`, `entidade`, `entidade_id`, `acao` (enum `criar`, `alterar`, `excluir`), `valor_anterior` (JSON), `valor_novo` (JSON), `ocorrido_em`, `ip`.

**`escola`** — `id`, `nome`, `cnpj`, `endereco`, `logo_anexo_id`, `media_minima` (decimal, padrão 6,0), `frequencia_minima` (decimal, padrão 75,0), `casas_decimais_nota` (inteiro, padrão 1).

### Índices

| Índice | Colunas | Finalidade |
| --- | --- | --- |
| `ix_avaliacao_objetivo` | `objetivo_turma_id`, `aluno_id` | Único; monta a grade de avaliação |
| `ix_avaliacao_aluno` | `aluno_id`, `estado` | Calcula nota por aluno |
| `ix_chamada_dia` | `dia_letivo_id`, `aluno_id` | Único; grade de chamada |
| `ix_chamada_aluno_estado` | `aluno_id`, `estado` | Conta faltas |
| `ix_objetivo_turma` | `turma_disciplina_id`, `bimestre_id`, `ordem` | Lista ordenada |
| `ix_dia_letivo_turma` | `turma_id`, `data` | Único; calendário |
| `ix_anexo_alvo` | `escopo`, `referencia_id` | Galeria |
| `ix_auditoria_entidade` | `entidade`, `entidade_id`, `ocorrido_em` | Consulta de histórico |

## Arquitetura

Aplicação web monolítica, com API REST e cliente de página única. O volume dispensa microsserviços: a escola inteira cabe em um banco de poucas centenas de megabytes, e a simplicidade operacional vale mais que a escalabilidade horizontal.

### Stack recomendada

| Camada | Escolha | Justificativa |
| --- | --- | --- |
| Banco | PostgreSQL 16 | Restrições de unicidade, chaves estrangeiras e JSON para a auditoria |
| Backend | Go 1.22 com `chi` e `pgx` | Binário único, baixo consumo, implantação trivial |
| Migrações | `golang-migrate`, versionadas em repositório | Esquema reproduzível |
| Autenticação | Sessão em cookie `HttpOnly` + `SameSite=Strict` | Dispensa gestão de token no cliente |
| Frontend | React com TypeScript e Vite | Grades densas com estado local e salvamento otimista |
| Estilo | CSS com variáveis de tema, sem framework pesado | Controle do visual e carga leve em tablet |
| Arquivos | Sistema de arquivos local ou S3 compatível | Começa local; a interface de armazenamento isola a troca |
| PDF | Geração no servidor por template HTML | Boletim idêntico à tela |
| Observabilidade | Log estruturado JSON + métricas Prometheus | Diagnóstico sem ferramenta externa |

A escolha de Go para o backend favorece a operação: um único binário, sem runtime a instalar na máquina da escola. Node com TypeScript é alternativa aceitável se a equipe preferir uma linguagem só; a especificação não depende disso.

### Camadas

1. **Transporte** — roteamento HTTP, validação do corpo da requisição, serialização. Não contém regra.
2. **Serviço** — regras RN-01 a RN-10, transações, autorização por vínculo. É onde o cálculo de nota vive, em um único lugar, consumido por tela, boletim e relatório.
3. **Repositório** — acesso a dados, consultas parametrizadas. Nenhuma consulta montada por concatenação.
4. **Domínio** — entidades e enumerações, sem dependência de infraestrutura.

![Figura 2 — Arquitetura em quatro camadas](data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCA3NjAgNjA2IiB3aWR0aD0iNzYwIiBoZWlnaHQ9IjYwNiI+PGRlZnM+PG1hcmtlciBpZD0ic2V0YSIgdmlld0JveD0iMCAwIDEwIDEwIiByZWZYPSI5IiByZWZZPSI1IiBtYXJrZXJXaWR0aD0iNiIgbWFya2VySGVpZ2h0PSI2IiBvcmllbnQ9ImF1dG8tc3RhcnQtcmV2ZXJzZSI+PHBhdGggZD0iTTAgMEwxMCA1TDAgMTB6IiBmaWxsPSIjOGE4Mzc4Ii8+PC9tYXJrZXI+PC9kZWZzPjxyZWN0IHdpZHRoPSI3NjAiIGhlaWdodD0iNjA2IiBmaWxsPSIjZmZmZmZmIi8+PHRleHQgeD0iMjQiIHk9IjMyIiBmb250LXNpemU9IjE1IiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI2MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5BIHJlZ3JhIGRlIGPDoWxjdWxvIGRhIG5vdGEgdml2ZSBlbSB1bSDDum5pY28gbHVnYXI6IGEgY2FtYWRhIGRlIHNlcnZpw6dvPC90ZXh0Pjx0ZXh0IHg9IjI0IiB5PSI1MiIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5UZWxhLCBib2xldGltIGUgcmVsYXTDs3JpbyBjb25zb21lbSBvIG1lc21vIGPDoWxjdWxvOyBuZW5odW0gZGVsZXMgbyByZWltcGxlbWVudGE8L3RleHQ+PHJlY3QgeD0iMjQiIHk9Ijc0IiB3aWR0aD0iNzEyIiBoZWlnaHQ9IjEwMCIgcng9IjgiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1Ii8+PHRleHQgeD0iNDAiIHk9Ijk4IiBmb250LXNpemU9IjE0IiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI2MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5DbGllbnRlIMK3IFJlYWN0IGUgVHlwZVNjcmlwdDwvdGV4dD48cmVjdCB4PSI0MCIgeT0iMTEwIiB3aWR0aD0iMTYwIiBoZWlnaHQ9IjQ4IiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSIxMjAuMCIgeT0iMTM5IiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+R3JhZGUgZGUgY2hhbWFkYTwvdGV4dD48cmVjdCB4PSIyMTYiIHk9IjExMCIgd2lkdGg9IjE2MCIgaGVpZ2h0PSI0OCIgcng9IjgiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1Ii8+PHRleHQgeD0iMjk2LjAiIHk9IjEzOSIgZm9udC1zaXplPSIxMyIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPkdyYWRlIGRlIGF2YWxpYcOnw6NvPC90ZXh0PjxyZWN0IHg9IjM5MiIgeT0iMTEwIiB3aWR0aD0iMTYwIiBoZWlnaHQ9IjQ4IiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSI0NzIuMCIgeT0iMTM5IiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+T2JqZXRpdm9zIGUgYW5leG9zPC90ZXh0PjxyZWN0IHg9IjU2OCIgeT0iMTEwIiB3aWR0aD0iMTUyIiBoZWlnaHQ9IjQ4IiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSI2NDQuMCIgeT0iMTM5IiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+Qm9sZXRpbTwvdGV4dD48cmVjdCB4PSIyNCIgeT0iMjA2IiB3aWR0aD0iNzEyIiBoZWlnaHQ9IjcyIiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSI0MCIgeT0iMjMwIiBmb250LXNpemU9IjE0IiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI2MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5UcmFuc3BvcnRlIMK3IEhUVFA8L3RleHQ+PHRleHQgeD0iNDAiIHk9IjI1NCIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5Sb3RhcyBSRVNULCB2YWxpZGHDp8OjbyBkZSBlbnRyYWRhLCBzZXNzw6NvIGUgQ1NSRiDCtyBuZW5odW1hIHJlZ3JhIGRlIG5lZ8OzY2lvIGFxdWk8L3RleHQ+PHJlY3QgeD0iMjQiIHk9IjMxMCIgd2lkdGg9IjcxMiIgaGVpZ2h0PSIxMjgiIHJ4PSI4IiBmaWxsPSIjMjU2M2ViIiBmaWxsLW9wYWNpdHk9IjAuMTIiIHN0cm9rZT0iIzI1NjNlYiIgc3Ryb2tlLXdpZHRoPSIyIi8+PHRleHQgeD0iNDAiIHk9IjMzNCIgZm9udC1zaXplPSIxNCIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9InN0YXJ0IiBmb250LXdlaWdodD0iNjAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+U2VydmnDp28gwrcgcmVncmFzIFJOLTAxIGEgUk4tMTA8L3RleHQ+PHJlY3QgeD0iNDAiIHk9IjM0NiIgd2lkdGg9IjIxMiIgaGVpZ2h0PSI0NCIgcng9IjgiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1Ii8+PHRleHQgeD0iMTQ2LjAiIHk9IjM3MyIgZm9udC1zaXplPSIxMyIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPkPDoWxjdWxvIGRlIG5vdGEgZSBtw6lkaWE8L3RleHQ+PHJlY3QgeD0iMjY4IiB5PSIzNDYiIHdpZHRoPSIyMTIiIGhlaWdodD0iNDQiIHJ4PSI4IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIvPjx0ZXh0IHg9IjM3NC4wIiB5PSIzNzMiIGZvbnQtc2l6ZT0iMTMiIGZpbGw9IiMxYzFhMTciIHRleHQtYW5jaG9yPSJtaWRkbGUiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5BdXRvcml6YcOnw6NvIHBvciB2w61uY3VsbzwvdGV4dD48cmVjdCB4PSI0OTYiIHk9IjM0NiIgd2lkdGg9IjIyNCIgaGVpZ2h0PSI0NCIgcng9IjgiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1Ii8+PHRleHQgeD0iNjA4LjAiIHk9IjM3MyIgZm9udC1zaXplPSIxMyIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPkZlY2hhbWVudG8gZSBhdWRpdG9yaWE8L3RleHQ+PHRleHQgeD0iNDAiIHk9IjQxMCIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5UcmFuc2HDp8O1ZXMsIGdyYXZhw6fDo28gZW0gbG90ZSwgZXN0YWRvcyBBLCBOQSBlIE5BVjwvdGV4dD48cmVjdCB4PSIyNCIgeT0iNDcwIiB3aWR0aD0iNzEyIiBoZWlnaHQ9IjcyIiByeD0iOCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiLz48dGV4dCB4PSI0MCIgeT0iNDk0IiBmb250LXNpemU9IjE0IiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI2MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5SZXBvc2l0w7NyaW88L3RleHQ+PHRleHQgeD0iNDAiIHk9IjUxOCIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5Db25zdWx0YXMgcGFyYW1ldHJpemFkYXMgZSBhZ3JlZ2HDp8O1ZXMgwrcgdW1hIHBhc3NhZ2VtIHBvciB0dXJtYSwgbnVuY2EgbGHDp28gcG9yIGFsdW5vPC90ZXh0PjxyZWN0IHg9IjQwIiB5PSI1NTQiIHdpZHRoPSIzMzYiIGhlaWdodD0iNDAiIHJ4PSI4IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIvPjx0ZXh0IHg9IjIwOCIgeT0iNTc5IiBmb250LXNpemU9IjEzIiBmaWxsPSIjMWMxYTE3IiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+UG9zdGdyZVNRTCAxNjwvdGV4dD48cmVjdCB4PSIzOTIiIHk9IjU1NCIgd2lkdGg9IjMyOCIgaGVpZ2h0PSI0MCIgcng9IjgiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1Ii8+PHRleHQgeD0iNTU2IiB5PSI1NzkiIGZvbnQtc2l6ZT0iMTMiIGZpbGw9IiMxYzFhMTciIHRleHQtYW5jaG9yPSJtaWRkbGUiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5Bcm1hemVuYW1lbnRvIGRlIGFuZXhvczwvdGV4dD48cGF0aCBkPSJNMzgwIDE3NFYyMDYiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1IiBtYXJrZXItZW5kPSJ1cmwoI3NldGEpIi8+PHBhdGggZD0iTTM4MCAyNzhWMzEwIiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIgbWFya2VyLWVuZD0idXJsKCNzZXRhKSIvPjxwYXRoIGQ9Ik0zODAgNDM4VjQ3MCIgZmlsbD0ibm9uZSIgc3Ryb2tlPSIjOGE4Mzc4IiBzdHJva2Utd2lkdGg9IjEuMjUiIG1hcmtlci1lbmQ9InVybCgjc2V0YSkiLz48cGF0aCBkPSJNMjA4IDU0MlY1NTQiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1IiBtYXJrZXItZW5kPSJ1cmwoI3NldGEpIi8+PHBhdGggZD0iTTU1NiA1NDJWNTU0IiBmaWxsPSJub25lIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIgbWFya2VyLWVuZD0idXJsKCNzZXRhKSIvPjx0ZXh0IHg9IjM5MiIgeT0iMTk2IiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJzdGFydCIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPkpTT04gc29icmUgL2FwaS92MTwvdGV4dD48L3N2Zz4=)

*Figura 2 — Arquitetura em quatro camadas*

A camada de serviço é o único lugar onde a nota é calculada. Boletim, quadro de médias e relatório pedem o mesmo cálculo, o que elimina a possibilidade de duas telas discordarem sobre a nota de um aluno.

### Cálculo de notas

A nota é derivada, nunca persistida, com duas exceções: ao fechar o bimestre (RN-05) o valor é congelado em `nota_fechada`, e o PDF do boletim guarda o número que imprimiu. Isso evita que uma edição posterior de objetivo altere um boletim já entregue à família.

A consulta de médias de uma turma é uma única agregação por aluno, disciplina e bimestre, não um laço por aluno. Com 30 alunos, 8 disciplinas e 4 bimestres são 960 células, calculadas em uma passagem.

### Estrutura do projeto

```
/cmd/servidor          binário principal
/internal/dominio      entidades e enumerações
/internal/servico      regras de negócio e cálculo
/internal/repositorio  acesso a PostgreSQL
/internal/transporte   handlers HTTP e middleware
/internal/armazenamento interface de arquivos
/migracoes             SQL versionado
/web                   cliente React
/web/src/paginas       uma pasta por módulo
/web/src/componentes   grade, seletor de turma, galeria
```

### Implantação

Três contêineres: aplicação, PostgreSQL e proxy reverso com TLS. Volume persistente para o banco e outro para os anexos. Cópia de segurança diária por `pg_dump` mais sincronização do diretório de anexos, com retenção de 30 dias.

Ambientes: desenvolvimento local, homologação com cópia anonimizada e produção. A carga inicial da planilha roda em homologação antes de produção.

## Interface

O critério de projeto é o uso real: a professora abre o sistema em sala, com o tablet na mão, e precisa lançar a chamada antes da aula começar. Nada entre o login e essa grade.

### Princípios

1. **Contexto persistente.** Turma, bimestre e disciplina ficam em um seletor no topo e valem para todas as telas. Trocar de tela não reinicia a escolha.
2. **Salvamento sem botão.** Toda marcação em grade grava sozinha, com indicação discreta de estado salvo e desfazer por um toque.
3. **Alvo de toque generoso.** Células de grade com no mínimo 44 pixels de lado, pensadas para o dedo, não para o cursor.
4. **Cor nunca sozinha.** Verde para atingido e âmbar para não atingido vêm sempre com letra `A` ou `NA`.
5. **Densidade onde importa.** A grade mostra o máximo de alunos sem rolagem horizontal; o resto da interface respira.

### Mapa de telas

| Tela | Caminho | Função |
| --- | --- | --- |
| Entrar | `/entrar` | Autenticação e recuperação de senha |
| Painel | `/` | Pendências do dia, atalhos, resumo da turma |
| Chamada do dia | `/chamada` | Lançamento rápido da data corrente |
| Grade de chamada | `/chamada/grade` | Visão mensal aluno × dia |
| Conteúdo diário | `/conteudo` | Lista e edição por data |
| Objetivos | `/objetivos` | Cadastro e ordenação por disciplina e bimestre |
| Avaliação | `/avaliacao` | Grade objetivo × aluno |
| Galeria | `/anexos` | Imagens e documentos do bimestre |
| Médias | `/medias` | Quadro da turma |
| Boletim | `/boletim/:alunoId` | Boletim individual e impressão |
| Alunos | `/alunos` | Cadastro e numeração |
| Calendário | `/calendario` | Dias letivos da turma |
| Administração | `/admin` | Usuários, disciplinas, parâmetros |

### Chamada do dia

Tela de abertura do professor regente. Mostra a data, o bimestre e a lista de alunos em cartões grandes com o número de chamada e o nome.

- Ação primária **Todos presentes** no topo; o professor toca apenas quem faltou.
- Um toque no cartão sem marcação confirma presença; um segundo toque alterna para falta (D-101); um toque longo abre falta justificada com campo de motivo.
- Rodapé fixo com o contador: presentes, faltas e total.
- Se a data não for dia letivo, a tela explica e oferece o cadastro no calendário.

### Grade de avaliação

A tela mais densa do sistema. Objetivos nas linhas, alunos nas colunas, espelhando a planilha para que a transição seja imediata.

- Primeira coluna fixa com a descrição do objetivo; primeira linha fixa com os nomes, em vertical quando o espaço aperta.
- Célula alterna entre `NAV`, `A` e `NA` a cada toque, nesta ordem.
- Cabeçalho de linha e de coluna aceitam marcação em massa: todo o objetivo como atingido, ou todo o aluno.
- Coluna final com o percentual do objetivo na turma; linha final com a nota parcial de cada aluno, atualizada a cada marcação.
- Ícone de clipe na linha do objetivo abre os anexos daquele objetivo e indica a quantidade.

### Objetivos

Lista ordenável por arrastar. Cada item mostra a referência, a descrição, a quantidade de anexos e o percentual da turma.

- Botão **Novo objetivo** abre campo único de descrição; a disciplina e o bimestre vêm do contexto.
- Botão **Vários de uma vez** abre área de texto onde cada linha vira um objetivo, respeitando a ordem digitada.
- Botão **Copiar de** busca no catálogo da escola ou em outra turma, com pré-visualização antes de aplicar.
- Desativar pede confirmação e informa quantas avaliações serão excluídas do cálculo.

### Boletim

Layout idêntico ao da planilha, organizado por área do conhecimento, com disciplinas, quatro bimestres, faltas por bimestre, média anual e resultado final. Acrescenta a frequência percentual, ausente hoje, e um rodapé de observações. O botão de impressão gera PDF em retrato, uma página por aluno.

### Acessibilidade

- Contraste mínimo de 4,5:1 em texto e 3:1 em elementos de interface.
- Navegação completa por teclado nas grades, com setas entre células e barra de espaço para alternar o estado.
- Rótulos associados a todo campo; leitor de tela anuncia o estado da célula por extenso.
- Tipografia de base 16 pixels, ajustável até 200% sem perda de função.

### Comportamento em tablet

Abaixo de 1024 pixels a grade de avaliação rola horizontalmente com a coluna de objetivos fixa. A chamada passa a lista de cartões em coluna única. O menu recolhe em gaveta, e o seletor de contexto permanece visível.

## Módulo de análise pedagógica

A planilha mostra o estado, nunca a tendência. Ela informa que um aluno tirou 8,3 em Geografia, mas não diz se ele subiu ou caiu, quais objetivos a turma inteira falhou, nem se a ausência explica a queda. O módulo de análise existe para responder a essas perguntas.

A diferença entre registrar e medir é esta: o registro responde *quanto*; a análise responde *onde intervir*. Todo gráfico aqui foi escolhido por apontar uma ação possível — reforçar um objetivo, conversar com uma família, rever uma sequência didática.

### Indicadores

| Indicador | Fórmula | O que revela |
| --- | --- | --- |
| Nota do bimestre | RN-02 | Desempenho do aluno na disciplina |
| Cobertura do bimestre | objetivos avaliados ÷ cadastrados | Quanto do planejado já foi trabalhado |
| Taxa de êxito do objetivo | alunos `A` ÷ alunos avaliados naquele objetivo | Se a dificuldade é do aluno ou do objetivo |
| Evolução bimestral | nota do bimestre − nota do anterior | Direção do movimento, não só a posição |
| Dispersão da turma | desvio padrão das notas do bimestre | Se a turma caminha junta ou se abre |
| Frequência | RN-07 | Presença como possível causa do desempenho |
| Consolidação | êxito do mesmo objetivo recorrente ao longo dos bimestres | Se um hábito foi de fato incorporado |
| Objetivos críticos | objetivos com êxito abaixo de 50% | Lista de intervenção imediata |

A **taxa de êxito do objetivo** é o indicador mais próprio deste sistema e não tem equivalente na planilha. Quando 11 dos 12 alunos falham o mesmo objetivo, o dado não é sobre os alunos: é sobre como aquele conteúdo foi ensinado ou sobre como o objetivo foi redigido. No 1º bimestre de 2026, o objetivo sobre a procedência de Jadis teve um único acerto em doze; o de classificação proparoxítona, três. São exatamente os casos que o módulo precisa trazer à superfície sem que ninguém vá procurar.

### Catálogo de gráficos

| # | Gráfico | Pergunta que responde | Tipo | Público |
| --- | --- | --- | --- | --- |
| G1 | Evolução do aluno | Este aluno está subindo ou caindo, e em quê? | Linha, 4 bimestres, uma série por disciplina | Professor, coordenação |
| G2 | Dispersão da turma | Quem está fora da curva neste bimestre? | Barras por aluno, com média e mínima marcadas | Professor |
| G3 | Mapa de calor objetivo × aluno | Onde estão os vazios de aprendizagem? | Matriz colorida por estado | Professor |
| G4 | Objetivos críticos | Qual conteúdo a turma não absorveu? | Barras horizontais, ordenadas por êxito | Professor, coordenação |
| G5 | Comparativo entre disciplinas | Em qual disciplina a turma vai pior? | Barras agrupadas por bimestre | Professor, coordenação |
| G6 | Cobertura do bimestre | Dá para fechar o bimestre? | Barra de progresso por disciplina | Professor |
| G7 | Frequência × desempenho | A ausência explica a nota? | Dispersão, um ponto por aluno | Professor, coordenação |
| G8 | Consolidação de hábitos | Os objetivos recorrentes melhoraram no ano? | Linha, êxito por bimestre | Professor |
| G9 | Distribuição de notas | Como a turma se distribui por faixa? | Histograma em faixas de 1 ponto | Coordenação |
| G10 | Comparativo entre turmas | Alguma turma destoa das demais? | Barras por turma e disciplina | Coordenação |
| G11 | Evolução da turma no ano | A turma melhorou ao longo de 2026? | Linha, média da turma por bimestre | Coordenação |
| G12 | Ritmo de lançamento | Os registros estão em dia? | Linha acumulada, previsto contra realizado | Coordenação |

G3 é o gráfico que substitui a leitura visual que a professora faz hoje rolando a planilha: a matriz inteira em uma tela, verde para atingido, âmbar para não atingido, cinza para não avaliado. Linhas quase todas âmbar apontam um objetivo mal trabalhado; colunas quase todas âmbar apontam um aluno que precisa de atenção.

G7 merece cautela na leitura. Correlação entre falta e nota não estabelece causa, e o gráfico deve trazer essa ressalva em legenda fixa. Serve para levantar hipótese, nunca para concluir.

### Exemplo com dados reais

O gráfico abaixo é G2 aplicado ao 3º bimestre de 2026 da turma 4ºB. Os nomes foram substituídos por códigos, conforme a seção de privacidade.

![Figura 3 — Dispersão da turma no 3º bimestre de 2026](data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCA3NjAgMzYwIiB3aWR0aD0iNzYwIiBoZWlnaHQ9IjM2MCI+PHJlY3Qgd2lkdGg9Ijc2MCIgaGVpZ2h0PSIzNjAiIGZpbGw9IiNmZmZmZmYiLz48dGV4dCB4PSIyNCIgeT0iMzIiIGZvbnQtc2l6ZT0iMTUiIGZpbGw9IiMxYzFhMTciIHRleHQtYW5jaG9yPSJzdGFydCIgZm9udC13ZWlnaHQ9IjYwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPlRvZG9zIGFjaW1hIGRhIG3DrW5pbWEsIG1hcyB1bSBhbHVubyBlc3TDoSAyLDMgcG9udG9zIGFiYWl4byBkYSB0dXJtYTwvdGV4dD48dGV4dCB4PSIyNCIgeT0iNTIiIGZvbnQtc2l6ZT0iMTEuNSIgZmlsbD0iIzVjNTY0ZCIgdGV4dC1hbmNob3I9InN0YXJ0IiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+TcOpZGlhIGRhcyBzZWlzIGRpc2NpcGxpbmFzIG5vIDPCuiBiaW1lc3RyZSBkZSAyMDI2IMK3IG5vbWVzIHN1YnN0aXR1w61kb3MgcG9yIGPDs2RpZ29zPC90ZXh0PjxsaW5lIHgxPSI1NiIgeDI9IjU3NiIgeTE9IjMwMC4wIiB5Mj0iMzAwLjAiIHN0cm9rZT0iI2RiZDRjOCIvPjx0ZXh0IHg9IjQ2IiB5PSIzMDQuMCIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0iZW5kIiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+MDwvdGV4dD48bGluZSB4MT0iNTYiIHgyPSI1NzYiIHkxPSIxOTYuMCIgeTI9IjE5Ni4wIiBzdHJva2U9IiNkYmQ0YzgiLz48dGV4dCB4PSI0NiIgeT0iMjAwLjAiIGZvbnQtc2l6ZT0iMTEuNSIgZmlsbD0iIzVjNTY0ZCIgdGV4dC1hbmNob3I9ImVuZCIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPjU8L3RleHQ+PGxpbmUgeDE9IjU2IiB4Mj0iNTc2IiB5MT0iOTIuMCIgeTI9IjkyLjAiIHN0cm9rZT0iI2RiZDRjOCIvPjx0ZXh0IHg9IjQ2IiB5PSI5Ni4wIiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJlbmQiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj4xMDwvdGV4dD48cmVjdCB4PSI2My43IiB5PSI5Mi4wIiB3aWR0aD0iMjgiIGhlaWdodD0iMjA4LjAiIHJ4PSIzIiBmaWxsPSIjYmZiY2IzIi8+PHRleHQgeD0iNzcuNjY2NjY2NjY2NjY2NjciIHk9IjMyMCIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+QTA4PC90ZXh0PjxyZWN0IHg9IjEwNy4wIiB5PSI5OC4yIiB3aWR0aD0iMjgiIGhlaWdodD0iMjAxLjgiIHJ4PSIzIiBmaWxsPSIjYmZiY2IzIi8+PHRleHQgeD0iMTIxLjAwMDAwMDAwMDAwMDAxIiB5PSIzMjAiIGZvbnQtc2l6ZT0iMTEuNSIgZmlsbD0iIzVjNTY0ZCIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPkEwNzwvdGV4dD48cmVjdCB4PSIxNTAuMyIgeT0iMTA2LjYiIHdpZHRoPSIyOCIgaGVpZ2h0PSIxOTMuNCIgcng9IjMiIGZpbGw9IiNiZmJjYjMiLz48dGV4dCB4PSIxNjQuMzMzMzMzMzMzMzMzMzQiIHk9IjMyMCIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+QTEyPC90ZXh0PjxyZWN0IHg9IjE5My43IiB5PSIxMTAuNyIgd2lkdGg9IjI4IiBoZWlnaHQ9IjE4OS4zIiByeD0iMyIgZmlsbD0iI2JmYmNiMyIvPjx0ZXh0IHg9IjIwNy42NjY2NjY2NjY2NjY2NiIgeT0iMzIwIiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJtaWRkbGUiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5BMDI8L3RleHQ+PHJlY3QgeD0iMjM3LjAiIHk9IjExMC43IiB3aWR0aD0iMjgiIGhlaWdodD0iMTg5LjMiIHJ4PSIzIiBmaWxsPSIjYmZiY2IzIi8+PHRleHQgeD0iMjUxLjAiIHk9IjMyMCIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+QTA5PC90ZXh0PjxyZWN0IHg9IjI4MC4zIiB5PSIxMTIuOCIgd2lkdGg9IjI4IiBoZWlnaHQ9IjE4Ny4yIiByeD0iMyIgZmlsbD0iI2JmYmNiMyIvPjx0ZXh0IHg9IjI5NC4zMzMzMzMzMzMzMzMzNyIgeT0iMzIwIiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJtaWRkbGUiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5BMDQ8L3RleHQ+PHJlY3QgeD0iMzIzLjciIHk9IjExNC45IiB3aWR0aD0iMjgiIGhlaWdodD0iMTg1LjEiIHJ4PSIzIiBmaWxsPSIjYmZiY2IzIi8+PHRleHQgeD0iMzM3LjY2NjY2NjY2NjY2NjciIHk9IjMyMCIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+QTExPC90ZXh0PjxyZWN0IHg9IjM2Ny4wIiB5PSIxMTkuMCIgd2lkdGg9IjI4IiBoZWlnaHQ9IjE4MS4wIiByeD0iMyIgZmlsbD0iI2JmYmNiMyIvPjx0ZXh0IHg9IjM4MS4wMDAwMDAwMDAwMDAwNiIgeT0iMzIwIiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJtaWRkbGUiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5BMDU8L3RleHQ+PHJlY3QgeD0iNDEwLjMiIHk9IjEyNS4zIiB3aWR0aD0iMjgiIGhlaWdodD0iMTc0LjciIHJ4PSIzIiBmaWxsPSIjYmZiY2IzIi8+PHRleHQgeD0iNDI0LjMzMzMzMzMzMzMzMzM3IiB5PSIzMjAiIGZvbnQtc2l6ZT0iMTEuNSIgZmlsbD0iIzVjNTY0ZCIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPkEwMTwvdGV4dD48cmVjdCB4PSI0NTMuNyIgeT0iMTI5LjQiIHdpZHRoPSIyOCIgaGVpZ2h0PSIxNzAuNiIgcng9IjMiIGZpbGw9IiNiZmJjYjMiLz48dGV4dCB4PSI0NjcuNjY2NjY2NjY2NjY2NyIgeT0iMzIwIiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJtaWRkbGUiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5BMDM8L3RleHQ+PHJlY3QgeD0iNDk3LjAiIHk9IjEzMy42IiB3aWR0aD0iMjgiIGhlaWdodD0iMTY2LjQiIHJ4PSIzIiBmaWxsPSIjYmZiY2IzIi8+PHRleHQgeD0iNTExLjAwMDAwMDAwMDAwMDA2IiB5PSIzMjAiIGZvbnQtc2l6ZT0iMTEuNSIgZmlsbD0iIzVjNTY0ZCIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjQwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPkEwNjwvdGV4dD48cmVjdCB4PSI1NDAuMyIgeT0iMTY2LjkiIHdpZHRoPSIyOCIgaGVpZ2h0PSIxMzMuMSIgcng9IjMiIGZpbGw9IiMyNTYzZWIiLz48dGV4dCB4PSI1NTQuMzMzMzMzMzMzMzMzNCIgeT0iMzIwIiBmb250LXNpemU9IjExLjUiIGZpbGw9IiM1YzU2NGQiIHRleHQtYW5jaG9yPSJtaWRkbGUiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5BMTA8L3RleHQ+PHRleHQgeD0iNTU0LjMzMzMzMzMzMzMzMzQiIHk9IjE1Ni44OCIgZm9udC1zaXplPSIxMiIgZmlsbD0iIzFjMWExNyIgdGV4dC1hbmNob3I9Im1pZGRsZSIgZm9udC13ZWlnaHQ9IjYwMCIgZm9udC1mYW1pbHk9IkZpZ3RyZWUsIFNlZ29lIFVJLCBzeXN0ZW0tdWksIHNhbnMtc2VyaWYiPjYsNDwvdGV4dD48bGluZSB4MT0iNTYiIHgyPSI1NzYiIHkxPSIxMTguMyIgeTI9IjExOC4zIiBzdHJva2U9IiM1YzU2NGQiIHN0cm9rZS13aWR0aD0iMS4yNSIgc3Ryb2tlLWRhc2hhcnJheT0iNCA0Ii8+PHRleHQgeD0iNTg2IiB5PSIxMjIuMzQ2NjY2NjY2NjY2NjkiIGZvbnQtc2l6ZT0iMTEuNSIgZmlsbD0iIzVjNTY0ZCIgdGV4dC1hbmNob3I9InN0YXJ0IiBmb250LXdlaWdodD0iNDAwIiBmb250LWZhbWlseT0iRmlndHJlZSwgU2Vnb2UgVUksIHN5c3RlbS11aSwgc2Fucy1zZXJpZiI+bcOpZGlhIGRhIHR1cm1hIDgsNzwvdGV4dD48bGluZSB4MT0iNTYiIHgyPSI1NzYiIHkxPSIxNzUuMiIgeTI9IjE3NS4yIiBzdHJva2U9IiM4YTgzNzgiIHN0cm9rZS13aWR0aD0iMS4yNSIgc3Ryb2tlLWRhc2hhcnJheT0iMiA0Ii8+PHRleHQgeD0iNTg2IiB5PSIxNzkuMiIgZm9udC1zaXplPSIxMS41IiBmaWxsPSIjNWM1NjRkIiB0ZXh0LWFuY2hvcj0ic3RhcnQiIGZvbnQtd2VpZ2h0PSI0MDAiIGZvbnQtZmFtaWx5PSJGaWd0cmVlLCBTZWdvZSBVSSwgc3lzdGVtLXVpLCBzYW5zLXNlcmlmIj5tw61uaW1hIDYsMDwvdGV4dD48bGluZSB4MT0iNTYiIHgyPSI1NzYiIHkxPSIzMDAiIHkyPSIzMDAiIHN0cm9rZT0iIzhhODM3OCIgc3Ryb2tlLXdpZHRoPSIxLjI1Ii8+PC9zdmc+)

*Figura 3 — Dispersão da turma no 3º bimestre de 2026*

A leitura que o gráfico permite e a planilha não: onze alunos formam um bloco entre 8,0 e 10,0, e um está isolado 1,6 ponto abaixo do mais próximo. Nenhuma nota individual revelaria isso — só a comparação revela.

### Filtros e recortes

Todo gráfico aceita os mesmos filtros, aplicados pelo seletor de contexto: ano letivo, turma, bimestre, disciplina, aluno e intervalo de datas. O estado do filtro entra na URL, para que um professor envie à coordenação exatamente a visão que está olhando.

Dois recortes adicionais importam: **apenas objetivos avaliados**, que é o padrão, e **todos os objetivos cadastrados**, que reproduz o critério da planilha. A alternância entre os dois na própria tela é a melhor forma de demonstrar o efeito de RN-04.

### Alertas

O módulo não espera ser consultado. O painel inicial traz os alertas abaixo, cada um com link direto para a tela de ação:

| Alerta | Gatilho | Ação sugerida |
| --- | --- | --- |
| Objetivo crítico | Êxito abaixo de 50% com ao menos 8 alunos avaliados | Rever a abordagem do conteúdo |
| Queda acentuada | Aluno cai mais de 2 pontos entre bimestres na mesma disciplina | Conversa individual |
| Frequência em risco | Frequência acumulada abaixo de 80% | Contato com a família |
| Cobertura baixa | Menos de 60% dos objetivos avaliados com o bimestre a 15 dias do fim | Priorizar avaliações |
| Registro em atraso | Três ou mais dias letivos sem chamada | Lançar a chamada pendente |
| Turma estagnada | Média da turma sem variação por dois bimestres | Revisar o planejamento |

### Requisitos — ANA

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-ANA-01 | Painel do professor com os gráficos G1 a G8 da turma selecionada | Obrigatório |
| RF-ANA-02 | Painel da coordenação com G9 a G12 e comparação entre turmas | Importante |
| RF-ANA-03 | Alternar o critério de denominador entre avaliados e cadastrados | Obrigatório |
| RF-ANA-04 | Filtrar todos os gráficos por turma, bimestre, disciplina e aluno | Obrigatório |
| RF-ANA-05 | Exibir os alertas do painel com link para a tela de ação | Obrigatório |
| RF-ANA-06 | Abrir, a partir de qualquer ponto do gráfico, a lista de registros que o compõem | Importante |
| RF-ANA-07 | Exportar qualquer gráfico em PNG e seus dados em planilha | Importante |
| RF-ANA-08 | Compartilhar uma visão filtrada por link, respeitando a permissão de quem abre | Importante |
| RF-ANA-09 | Comparar dois bimestres lado a lado na mesma tela | Importante |
| RF-ANA-10 | Relatório do aluno em PDF, com G1 e G3 para reunião com a família | Importante |
| RF-ANA-11 | Comparar o mesmo ano e turma entre anos letivos distintos | Desejável |

### Acesso e privacidade

O módulo herda as regras da seção de permissões, com duas restrições próprias:

1. O professor vê gráficos apenas das turmas e disciplinas em que tem vínculo. G10, que compara turmas, é exclusivo da coordenação.
2. Comparações entre turmas e entre professores nunca identificam o docente. O objetivo é pedagógico, não avaliação de desempenho profissional, e tratar o dado assim é o que mantém o lançamento honesto.

Exportações de gráficos com nome de aluno saem com marca de confidencialidade e ficam registradas em auditoria.

### Endpoints

| Método e caminho | Função |
| --- | --- |
| `GET /analise/evolucao` | Série por bimestre para aluno ou turma (G1, G11) |
| `GET /analise/dispersao` | Notas por aluno no bimestre (G2, G9) |
| `GET /analise/matriz` | Matriz objetivo × aluno (G3) |
| `GET /analise/objetivos-criticos` | Taxa de êxito por objetivo (G4) |
| `GET /analise/disciplinas` | Comparativo por disciplina (G5) |
| `GET /analise/cobertura` | Cobertura por disciplina e bimestre (G6) |
| `GET /analise/frequencia-desempenho` | Pares de frequência e nota (G7) |
| `GET /analise/consolidacao` | Êxito de objetivos recorrentes (G8) |
| `GET /analise/turmas` | Comparativo entre turmas (G10) |
| `GET /analise/alertas` | Alertas ativos do usuário |

Cada resposta traz os dados e os metadados de leitura: período, filtros aplicados, critério de denominador e quantidade de registros que sustentam o número. Um gráfico apoiado em três avaliações precisa dizer isso.

### Desempenho

As agregações rodam no banco, não na aplicação. G3, a matriz, é a consulta mais pesada: 60 objetivos × 30 alunos são 1.800 células, retornadas em uma única passagem.

Resultados de bimestre já fechado são imutáveis e ficam em cache até que o fechamento seja reaberto. Bimestre em andamento é calculado a cada consulta, com teto de 2 segundos para qualquer gráfico. Acima disso, a consulta é paginada e a tela avisa que o recorte é amplo demais.

## Anexos

O anexo é a evidência do objetivo: a foto do capacete de samurai em dobradura, o desenho abstrato da Sinfonia 5, o brasão de família, a pesquisa entregue. Hoje isso não existe na planilha e se perde.

### Escopos

| Escopo | Alvo | Uso típico |
| --- | --- | --- |
| `objetivo` | Objetivo da turma | Enunciado, modelo, foto da atividade coletiva |
| `avaliacao` | Aluno dentro de um objetivo | Evidência individual do que o aluno produziu |
| `turma` | Turma | Calendário e cronograma da escola, fotos gerais |
| `conteudo` | Registro diário | Material usado na aula do dia |

### Tipos e limites

| Categoria | Formatos aceitos | Limite por arquivo |
| --- | --- | --- |
| Imagem | JPEG, PNG, WebP, HEIC | 10 MB |
| Documento | PDF, DOCX, ODT, TXT | 20 MB |
| Planilha | XLSX, ODS, CSV | 20 MB |
| Áudio | MP3, M4A | 20 MB |

- Até 20 anexos por objetivo e 200 MB por turma por bimestre, ambos configuráveis.
- O tipo é validado pelo conteúdo do arquivo, não pela extensão.
- HEIC enviado pelo tablet é convertido para JPEG na recepção.
- Imagens acima de 2000 pixels no maior lado são redimensionadas; o original é mantido.
- Miniatura de 320 pixels gerada no envio e servida na galeria.

### Armazenamento

Arquivos ficam fora do banco. O caminho é derivado do identificador, nunca do nome original:

```
/anexos/<ano>/<turma_id>/<escopo>/<anexo_id>.<ext>
/anexos/<ano>/<turma_id>/<escopo>/<anexo_id>_thumb.jpg
```

O nome original fica no banco e é usado apenas no download. Nenhum arquivo é servido por caminho direto: a entrega passa por endpoint autenticado que confere o vínculo do usuário com a turma antes de responder.

### Galeria

Tela de anexos do bimestre, em grade de miniaturas, com filtro por disciplina, objetivo e tipo. Clicar abre visualizador em tela cheia com navegação entre itens, legenda, autor e data. Documentos abrem em nova aba; PDF tem pré-visualização embutida.

### Regras

1. O autor do anexo pode excluí-lo; coordenação e administração podem excluir qualquer um.
2. Excluir é remoção lógica por 30 dias, depois remoção física do arquivo.
3. Excluir um objetivo não apaga seus anexos; eles migram para a categoria `geral` da turma.
4. O sistema verifica tamanho e tipo antes de aceitar o envio e informa o limite em caso de recusa.
5. Envio de vários arquivos de uma vez, com barra de progresso individual e repetição do que falhar.

## API

REST sob `/api/v1`, JSON em ambos os sentidos, datas em ISO 8601, identificadores em UUID. Toda resposta de erro segue o mesmo envelope.

### Convenções

| Código | Uso |
| --- | --- |
| 200 | Sucesso com corpo |
| 201 | Recurso criado, com `Location` |
| 204 | Sucesso sem corpo |
| 400 | Corpo inválido, com lista de campos |
| 401 | Sessão ausente ou expirada |
| 403 | Usuário sem vínculo com o recurso |
| 404 | Recurso inexistente ou fora do alcance do usuário |
| 409 | Violação de unicidade |
| 422 | Regra de negócio violada |

Envelope de erro:

```json
{
  "erro": {
    "codigo": "ALUNO_NUMERO_DUPLICADO",
    "mensagem": "Já existe aluno com o número 7 nesta turma.",
    "campos": { "numero": "Número já utilizado" }
  }
}
```

O 404 no lugar de 403 em recurso de outra turma é deliberado: não revela a existência do recurso.

### Endpoints

| Método e caminho | Função |
| --- | --- |
| `POST /sessao` | Autentica e cria sessão |
| `DELETE /sessao` | Encerra sessão |
| `GET /eu` | Perfil, permissões e turmas do usuário |
| `GET /turmas` | Turmas visíveis ao usuário |
| `GET /turmas/{id}` | Turma com disciplinas e professores |
| `GET /turmas/{id}/alunos` | Alunos ativos, com filtro `?incluirInativos` |
| `POST /turmas/{id}/alunos` | Cadastra aluno |
| `PATCH /alunos/{id}` | Altera aluno |
| `DELETE /alunos/{id}` | Desativa aluno |
| `GET /turmas/{id}/dias-letivos` | Calendário, filtro `?bimestre` |
| `POST /turmas/{id}/dias-letivos` | Cadastra datas, individual ou em lote |
| `GET /turmas/{id}/chamada` | Chamada de uma data ou período |
| `PUT /turmas/{id}/chamada/{data}` | Grava a chamada do dia inteiro |
| `PATCH /chamadas/{id}` | Altera um registro |
| `GET /turmas/{id}/conteudos` | Conteúdo diário do bimestre |
| `PUT /turmas/{id}/conteudos/{data}` | Grava o conteúdo do dia |
| `GET /turmas/{id}/objetivos` | Objetivos por `?disciplina` e `?bimestre` |
| `POST /turmas/{id}/objetivos` | Cria um ou vários objetivos |
| `PATCH /objetivos/{id}` | Altera descrição, referência ou ordem |
| `DELETE /objetivos/{id}` | Desativa objetivo |
| `POST /turmas/{id}/objetivos/copiar` | Copia de catálogo, turma ou bimestre |
| `GET /catalogo-objetivos` | Busca no catálogo da escola |
| `GET /turmas/{id}/avaliacoes` | Grade de avaliação do bimestre e disciplina |
| `PUT /avaliacoes` | Grava avaliações em lote |
| `POST /turmas/{id}/fechamento` | Fecha disciplina no bimestre |
| `GET /turmas/{id}/medias` | Quadro de médias da turma |
| `GET /alunos/{id}/boletim` | Boletim individual em JSON |
| `GET /alunos/{id}/boletim.pdf` | Boletim em PDF |
| `GET /turmas/{id}/boletins.pdf` | Boletins da turma em um PDF |
| `POST /anexos` | Envia arquivo, `multipart/form-data` |
| `GET /anexos` | Lista por `?escopo` e `?referenciaId` |
| `GET /anexos/{id}/conteudo` | Baixa o arquivo |
| `GET /anexos/{id}/miniatura` | Miniatura da imagem |
| `DELETE /anexos/{id}` | Exclui anexo |
| `GET /relatorios/frequencia` | Frequência por turma e período |
| `GET /relatorios/objetivos-criticos` | Objetivos com menor êxito |
| `GET /usuarios` | Administração de contas |
| `GET /auditoria` | Trilha por entidade e período |

### Gravação em lote

A grade de avaliação envia só o que mudou, em uma requisição:

```json
{
  "alteracoes": [
    { "objetivoTurmaId": "...", "alunoId": "...", "estado": "A" },
    { "objetivoTurmaId": "...", "alunoId": "...", "estado": "NA" }
  ]
}
```

A resposta devolve os percentuais recalculados por aluno e por objetivo, para que a tela atualize os totais sem nova consulta. Toda a operação ocorre em uma transação: ou grava tudo, ou nada.

A chamada do dia usa `PUT` com a lista completa de alunos, tornando a operação idempotente. Repetir a requisição produz o mesmo resultado, o que protege contra toque duplo e reenvio em rede instável.

## Segurança e privacidade

O sistema trata dados pessoais de crianças, o que a LGPD coloca sob o regime mais estrito: o tratamento deve ocorrer no melhor interesse do menor e com consentimento específico do responsável.

### Autenticação

- Senha com mínimo de 10 caracteres, verificada contra lista de senhas vazadas, armazenada com `argon2id`.
- Sessão em cookie `HttpOnly`, `Secure`, `SameSite=Strict`, validade de 8 horas e renovação por atividade.
- Bloqueio progressivo após cinco tentativas erradas, com desbloqueio por e-mail.
- Segundo fator por aplicativo autenticador, opcional para professor e obrigatório para administrador.

### Autorização

A verificação é por vínculo, aplicada na camada de serviço, nunca apenas na interface:

1. Toda consulta que recebe identificador de turma confere o vínculo do usuário antes de qualquer leitura.
2. Consultas por identificador de aluno, objetivo ou anexo resolvem primeiro a turma de origem e aplicam a mesma conferência.
3. Recurso fora do alcance responde 404, não 403.
4. O perfil não é lido do cliente; vem da sessão no servidor.

### Proteções da aplicação

| Risco | Proteção |
| --- | --- |
| Injeção de SQL | Consultas parametrizadas, sem concatenação |
| XSS | Escape na renderização, política de segurança de conteúdo restritiva |
| CSRF | Token por sessão em toda requisição de escrita |
| Upload malicioso | Validação por conteúdo, nome gerado pelo sistema, servido com `Content-Disposition: attachment` |
| Enumeração de recursos | UUID em vez de sequencial, 404 uniforme |
| Excesso de requisições | Limite por conta e por endereço de origem |
| Dados em trânsito | TLS 1.3 obrigatório, HSTS |
| Dados em repouso | Criptografia do volume do banco e do diretório de anexos |

### LGPD

| Aspecto | Tratamento |
| --- | --- |
| Base legal | Execução de contrato educacional e cumprimento de obrigação legal de registro escolar |
| Dados de menores | Tratamento restrito ao necessário para o acompanhamento pedagógico, no melhor interesse do aluno |
| Minimização | Nenhum dado sensível é coletado: sem saúde, religião, origem racial ou biometria |
| Finalidade | Registro pedagógico; nenhuma outra utilização, nenhum compartilhamento com terceiros |
| Retenção | Dados do ano letivo mantidos por cinco anos; anexos por dois anos após o encerramento do ano |
| Direitos do titular | Responsável solicita acesso, correção ou eliminação à secretaria, que opera pelo perfil administrador |
| Encarregado | A escola designa o encarregado; o sistema registra o contato no rodapé |
| Incidentes | Procedimento documentado de notificação à ANPD e aos responsáveis |

### Pontos de atenção

1. **Anexos são o maior risco.** Fotos de atividades podem conter imagem de criança. A escola deve ter autorização de uso de imagem, e a galeria nunca deve ser exposta por link público.
2. **Observações sobre o aluno.** O campo livre de observação pode receber anotação sensível. A interface deve orientar que ali cabe registro pedagógico, não avaliação de comportamento ou saúde.
3. **Exportações.** Todo PDF e planilha gerado sai com marca de confidencialidade e registro em auditoria de quem gerou.

### Cópia de segurança

- `pg_dump` diário às 2h, retenção de 30 dias, cópia semanal retida por um ano.
- Sincronização diária do diretório de anexos.
- Teste de restauração trimestral, com registro do resultado.
- Objetivo de recuperação: até 24 horas de perda e até 4 horas para restabelecer o serviço.

## Migração

A planilha de 2026 entra no sistema como carga inicial, não como ponto de partida em branco. A professora deve encontrar sua turma inteira já lá no primeiro acesso.

### O que será migrado

| Origem | Volume | Destino |
| --- | --- | --- |
| Aba Chamada, coluna de nomes | 12 alunos com número de chamada | `aluno` |
| Aba Dias letivos | 202 datas em três blocos | `dia_letivo` |
| Aba Chamada, grade | Marcações `P` e `F` por aluno e data | `chamada` |
| Abas 1ºBim a 4ºBim | Cerca de 800 objetivos em 24 blocos | `objetivo_catalogo` e `objetivo_turma` |
| Abas de bimestre, grades | Marcações `A` e `NA` | `avaliacao` |
| Aba Conteúdo Diário | Registros preenchidos | `conteudo_diario` |
| Abas Calendário e Cronograma | Duas imagens | `anexo` da turma |
| Aba Parâmetros | Legenda `A` e `NA` | Enumeração fixa, sem migração |
| Abas Médias e Boletim | Valores calculados | Não migra: será recalculado |

### Conversão de datas

As datas estão como número de série do Excel, com a época de 1900. A conversão soma o número de dias a 30 de dezembro de 1899, convenção que absorve o ano bissexto inexistente de 1900:

```latex
\text{data} = \text{1899-12-30} + n \text{ dias}
```

Conferência em três pontos da aba de dias letivos, onde a própria planilha traz data e serial lado a lado:

| Serial | Planilha | Convertido |
| --- | --- | --- |
| 46063 | 10/02 | 10/02/2026 |
| 46161 | 19/05 | 19/05/2026 |
| 46366 | 10/12 | 10/12/2026 |

### Conversão de marcações

| Origem | Destino | Observação |
| --- | --- | --- |
| `P` | `chamada.estado = P` | Presença |
| `F` | `chamada.estado = F` | Falta; sem justificativa na origem |
| Célula vazia em dia letivo | Nenhum registro | Fica como chamada pendente |
| `A` | `avaliacao.estado = A` | Atingido |
| `NA` | `avaliacao.estado = NA` | Não atingido |
| Célula vazia em bloco com objetivos preenchidos | `avaliacao.estado = NAV` | Ver nota abaixo |

A célula vazia é o ponto delicado. Na planilha ela conta como não atingida, porque entra no denominador. Na migração vira `NAV`, o que muda a nota de bimestres parciais. A decisão é deliberada e está justificada em RN-04, mas precisa de aceite da professora antes da carga em produção.

Exceção: nos blocos do 1º e do 3º bimestre, já encerrados e conferidos, algumas células vazias são de aluno que não cursou a disciplina — Pedro Antonio Valone Farias não tem marcação em Matemática no 1º bimestre, e Leonardo Vieira não tem em Geografia. Esses casos vão como `NAV` e precisam de revisão caso a caso.

### Procedimento

1. Executar o extrator sobre o arquivo original, gerando um JSON intermediário e um relatório de inconsistências.
2. Revisar o relatório com a professora: células ambíguas, alunos sem marcação, objetivos duplicados.
3. Carregar em homologação.
4. Conferir as notas do 1º e do 3º bimestre contra a planilha, aluno por aluno e disciplina por disciplina. Divergência bloqueia a migração.
5. Carregar em produção, com a planilha preservada como arquivo morto.
6. Operar em paralelo por um bimestre, com a planilha como conferência.

### Critério de aceite da migração

As 144 notas do 1º e do 3º bimestre — 12 alunos × 6 disciplinas × 2 bimestres — devem bater com a planilha até a primeira casa decimal. Os totais de faltas por bimestre devem bater exatamente: 5, 5, 3, 16, 3, 9, 0, 2, 7, 5, 5 e 1, na ordem da chamada.

## Requisitos não funcionais

| ID | Categoria | Requisito | Verificação |
| --- | --- | --- | --- |
| RNF-01 | Desempenho | Carregar a grade de avaliação com 60 objetivos × 30 alunos em até 1,5 s | Medição em rede de 10 Mbps |
| RNF-02 | Desempenho | Gravar marcação em grade e confirmar em até 300 ms | Percentil 95 |
| RNF-03 | Desempenho | Gerar boletim em PDF em até 3 s | Turma de 30 alunos |
| RNF-04 | Disponibilidade | 99% no horário escolar, 7h às 19h em dias úteis | Monitoramento externo |
| RNF-05 | Capacidade | 50 turmas, 1.500 alunos e 500 mil avaliações por ano, sem degradação | Teste de carga com dados sintéticos |
| RNF-06 | Concorrência | 30 professores simultâneos | Teste de carga |
| RNF-07 | Usabilidade | Lançar chamada de uma turma em até 30 s | Teste com usuário real |
| RNF-08 | Usabilidade | Professor completa o primeiro cadastro de objetivo sem treinamento | Teste com cinco professores |
| RNF-09 | Compatibilidade | Chrome, Edge, Firefox e Safari nas duas versões mais recentes | Matriz de testes |
| RNF-10 | Compatibilidade | Operar em tablet de 10 polegadas, retrato e paisagem | Teste em dispositivo real |
| RNF-11 | Resiliência | Marcações feitas offline são enfileiradas e sincronizadas ao reconectar | Teste com rede interrompida |
| RNF-12 | Acessibilidade | WCAG 2.1 nível AA | Auditoria automatizada e manual |
| RNF-13 | Manutenção | Cobertura de testes de 80% na camada de serviço, 100% nas fórmulas | Relatório de cobertura |
| RNF-14 | Idioma | Português do Brasil em toda a interface, mensagens e documentos | Revisão |
| RNF-15 | Auditoria | Toda alteração em chamada, avaliação e objetivo registrada com autor e valor anterior | Inspeção do registro |

RNF-11 merece destaque: a rede da escola costuma falhar justamente em sala. A tela de chamada e a grade de avaliação devem funcionar com a conexão caída, guardando as marcações no dispositivo e enviando quando a rede voltar, com indicação clara do que ainda não foi sincronizado.

## Plano de testes

As fórmulas de RN-02 a RN-08 exigem cobertura total: um erro ali chega ao boletim que a família recebe.

### Casos críticos de cálculo

| ID | Cenário | Resultado esperado |
| --- | --- | --- |
| CT-01 | 18 `A` em 33 objetivos avaliados | Nota 5,5 |
| CT-02 | Todos os objetivos `A` | Nota 10,0 |
| CT-03 | Todos os objetivos `NA` | Nota 0,0 |
| CT-04 | Todos `NAV` | Nota nula; boletim exibe traço, nunca zero |
| CT-05 | 2 `A`, 1 `NA`, 43 `NAV` | Nota 6,7 e cobertura `3 de 46` |
| CT-06 | Objetivo desativado após avaliado | Sai do numerador e do denominador; nota recalculada |
| CT-07 | Objetivo renomeado | Avaliações preservadas; nota inalterada |
| CT-08 | Aluno desativado no meio do bimestre | Nota dos demais inalterada |
| CT-09 | Objetivos reordenados | Nenhum valor muda |
| CT-10 | Bimestre sem nota na média anual | Não entra no divisor |
| CT-11 | Arredondamento de 7,3684 | Exibe 7,4 |
| CT-12 | Frequência com 46 presenças em 49 dias | 93,9% |
| CT-13 | Falta justificada | Conta como ausência na frequência, destacada à parte |
| CT-14 | Média 6,2 e frequência 70% | Reprovado por frequência |
| CT-15 | Média 5,9 e frequência 95% | Reprovado por aproveitamento |

### Testes de autorização

| ID | Cenário | Resultado esperado |
| --- | --- | --- |
| CT-20 | Professor acessa turma sem vínculo por identificador na URL | 404 |
| CT-21 | Professor de Arte tenta avaliar objetivo de Matemática | 403 |
| CT-22 | Professor não regente tenta lançar chamada | 403 |
| CT-23 | Professor acessa anexo de outra turma | 404 |
| CT-24 | Coordenação tenta editar avaliação | 403 |
| CT-25 | Sessão expirada em requisição de escrita | 401, sem perda da marcação local |

### Testes de integridade

| ID | Cenário | Resultado esperado |
| --- | --- | --- |
| CT-30 | Dois alunos com o mesmo número na turma | 409 |
| CT-31 | Chamada duplicada para aluno e data | Atualiza, não duplica |
| CT-32 | Avaliação duplicada para aluno e objetivo | Atualiza, não duplica |
| CT-33 | Chamada em data não letiva | 422 |
| CT-34 | Avaliação de aluno de outra turma | 422 |
| CT-35 | Gravação em lote com um item inválido | Nada é gravado |

### Testes de migração

| ID | Cenário | Resultado esperado |
| --- | --- | --- |
| CT-40 | Converter serial 46063 | 10/02/2026 |
| CT-41 | Notas do 1º bimestre após carga | Iguais à planilha, 72 valores |
| CT-42 | Notas do 3º bimestre após carga | Iguais à planilha, 72 valores |
| CT-43 | Faltas por aluno após carga | Iguais ao quadro de médias |
| CT-44 | Objetivos migrados por bloco | Contagem igual à da planilha |

### Critérios de aceite por módulo

| Módulo | Aceite |
| --- | --- |
| Chamada | Professora lança a chamada de uma turma em menos de 30 s, sem ajuda |
| Objetivos | Professora cadastra 10 objetivos de uma vez e os reordena |
| Avaliação | Grade de 57 objetivos × 12 alunos preenchida sem travamento, com totais corretos |
| Anexos | Foto do tablet anexada a um objetivo e visível na galeria |
| Boletim | PDF reproduz o layout da planilha, com frequência acrescentada |
| Migração | CT-41 a CT-44 sem divergência |

### Estratégia

1. Testes de unidade cobrem integralmente a camada de cálculo, com os casos CT-01 a CT-15 como base.
2. Testes de integração sobre banco real em contêiner, cobrindo autorização e unicidade.
3. Teste de ponta a ponta nos quatro fluxos principais: lançar chamada, cadastrar objetivo, avaliar, emitir boletim.
4. Teste de aceitação com a professora usando a própria turma, em paralelo à planilha, por um bimestre.

## Roadmap

Quatro fases. A fase 1 precisa estar pronta antes do início do ano letivo de 2027, porque é quando a troca da planilha pode ocorrer sem atropelo.

### Fase 1 — Substituir a planilha

Entrega o ciclo completo de um bimestre: autenticação, turma, alunos, calendário, chamada, objetivos, avaliação, anexos de objetivo, médias e boletim. É o mínimo que permite abandonar o arquivo.

Inclui a carga da turma 4ºB de 2026 e a conferência das 144 notas já apuradas. Critério de saída: a professora opera um bimestre inteiro sem recorrer à planilha.

### Fase 2 — Escala para a escola

Múltiplas turmas e professores, perfil de coordenação, catálogo compartilhado de objetivos, cópia entre turmas e bimestres, relatórios de frequência e de objetivos críticos, boletins em lote.

Critério de saída: todas as turmas do ano letivo operando no sistema.

### Fase 3 — Operação em sala

Funcionamento offline com sincronização, captura por câmera, evidência por aluno dentro do objetivo, observações por avaliação, histórico de alteração visível ao professor.

Critério de saída: chamada e avaliação lançadas em sala, com rede instável, sem perda de dado.

### Fase 4 — Evolução pedagógica

Vínculo com habilidades da BNCC, relatório de evolução do aluno ao longo do ano, comparação entre turmas, painel para a coordenação, exportação para o sistema acadêmico da escola.

### Dependências e riscos

| Risco | Impacto | Mitigação |
| --- | --- | --- |
| Divergência de nota na migração | Rejeição do sistema pela professora | Conferência das 144 notas antes de produção; paralelo de um bimestre |
| Mudança do denominador (RN-04) | Notas diferentes da planilha em bimestre aberto | Aceite formal antes da carga; exibir a cobertura ao lado da nota |
| Rede instável na escola | Chamada não lançada | Fase 3 traz o modo offline; até lá, lançamento também pelo computador |
| Volume de objetivos por bimestre | Grade lenta ou confusa | Rolagem virtual e cabeçalho fixo desde a fase 1 |
| Adoção por outros professores | Sistema vira ferramenta de uma pessoa só | Fase 2 com treinamento e catálogo compartilhado |

## Glossário

| Termo | Significado |
| --- | --- |
| Atingido (`A`) | O aluno demonstrou domínio do objetivo |
| Não atingido (`NA`) | O objetivo foi trabalhado e o aluno não demonstrou domínio |
| Não avaliado (`NAV`) | Estado inicial; o objetivo ainda não foi trabalhado ou avaliado para aquele aluno |
| Objetivo de aprendizagem | Unidade mínima de avaliação, descrita em uma frase, avaliada por aluno |
| Catálogo de objetivos | Acervo de objetivos da escola, reaproveitável entre turmas e anos |
| Objetivo da turma | Objetivo aplicado a uma turma, disciplina e bimestre; é o que recebe avaliações |
| Cobertura do bimestre | Proporção de objetivos já avaliados sobre o total cadastrado |
| Percentual atingido | Objetivos atingidos sobre avaliados, expresso de 0 a 10 |
| Nota fechada | Valor congelado ao encerrar a disciplina no bimestre |
| Bimestre | Um dos quatro períodos do ano letivo, com data de início e fim |
| Dia letivo | Data em que há aula para a turma; base do cálculo de frequência |
| Chamada | Registro de presença dos alunos em um dia letivo |
| Falta justificada (`FJ`) | Ausência com motivo registrado; conta na frequência, destacada no boletim |
| Conteúdo diário | Registro do que foi trabalhado em cada dia |
| Professor regente | Responsável pela turma; único que lança chamada e conteúdo diário |
| Vínculo docente | Ligação entre professor, turma e disciplina; base de toda autorização |
| Fichário | Caderno de registros do aluno, avaliado como objetivo em várias disciplinas |
| RA / BI | Siglas de atividades da escola usadas como objetivos; mantidas como texto livre |
| Anexo | Imagem ou documento ligado a objetivo, avaliação, turma ou conteúdo |
| Evidência | Anexo que comprova o desempenho de um aluno em um objetivo |
| BNCC | Base Nacional Comum Curricular; vínculo previsto para a fase 4 |
| LGPD | Lei Geral de Proteção de Dados, Lei 13.709/2018 |

---

*Documento gerado a partir da especificação viva do projeto. As figuras estão embutidas no próprio arquivo como SVG, sem dependência externa.*
