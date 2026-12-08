# Inclusão — relatório de percurso individual e justificativa de retenção

> **Situação:** necessidade levantada pelo responsável em 2026-12-05. **Não existe no sistema nem na documentação.** Este documento é a especificação para implementá-la.
>
> Derivado de: descrição do responsável; [M9 — 3.11, 3.12 e 3.12b](../arquitetura/marcos/m9-avaliacao-por-prova.md); [D-44, D-45 e D-96](decisoes-pendentes.md); [ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md); [BC-06 Saúde do aluno](../projeto-plataforma/02-especificacao/especificacao-funcionalidades-complementares.md).
>
> Identificadores locais deste documento: `RF-INC-nn`, `RN-INC-nn`, `CT-INC-nn`, `I-nn`. Ao citar fora daqui, prefixe com `Inc:`.

## 1. O que já existe, e o que falta

| Caso | Situação |
| --- | --- |
| **Conselho de classe** | **Documentado, não implementado.** [D-96](decisoes-pendentes.md#d-96--aprovação-pelo-conselho-de-classe-), decidida em 2026-11-20, com escopo no **M9c**: situação própria `aprovado_conselho` por aluno × disciplina, registrada **depois do exame**, com justificativa de 1 a 500 caracteres e auditoria, **sem mudar nenhuma nota**. Tabela `decisao_conselho` desenhada; tarefas T24 a T26 do M9 |
| **Relatório do aluno com necessidade específica** | **Não existe.** Nenhuma ocorrência de transtorno, laudo, acompanhamento, conteúdo adaptado, AEE ou inclusão em toda a documentação |
| **Informe descritivo** ([M9, 3.12](../arquitetura/marcos/m9-avaliacao-por-prova.md#312-informe-descritivo-m9c-d-45)) | Existe no desenho, e **não serve para isto**: a orientação sob o campo é "Descreva só o percurso pedagógico. Não registre diagnóstico, saúde, comportamento nem situação familiar" |
| **Ficha de saúde** (BC-06, M18) | Alergias, medicamentos e contatos de emergência, informados pela família. Domínio vizinho, finalidade diferente: cuidado no dia a dia, não percurso pedagógico |

### 1.1 As três lacunas do conselho de classe

O desenho atual registra **a decisão**. O que você descreveu registra **a deliberação**. Faltam três coisas, e elas cabem na tarefa **T24** do M9, que já está aberta para confirmar as regras da D-96:

1. **Os fatores avaliados.** Hoje há um campo de justificativa em texto livre. Você descreveu uma avaliação de disciplina, participação, frequência e esforço. Sem campos, cada conselho escreve de um jeito e nada é comparável no ano seguinte.
2. **A sessão.** Não há data, participantes nem ata: a decisão aparece sem o colegiado que a tomou. Para um documento que pode ser questionado por uma família, isso é frágil.
3. **O alcance.** A decisão é por aluno × **disciplina**. Numa escola de ensino fundamental com regente, o conselho decide sobre o **ano do aluno**, não disciplina a disciplina. Falta dizer como uma decisão de conselho sobre o aluno se desdobra nas disciplinas reprovadas.

**Atualização de 2026-12-05, no mesmo dia:** o responsável determinou que o conselho de classe tenha **módulo próprio**, com julgamento individual de cada componente, paridade ímpar e consulta à vida escolar do aluno. As três lacunas estão resolvidas lá: ver [conselho-de-classe.md](conselho-de-classe.md). A lacuna 3 foi decidida em 2026-12-05 — **o alcance é por disciplina**, exatamente a forma que a `decisao_conselho` já tem —, de modo que **a T24 do M9 não precisa mudar nada** na tabela nem no cálculo.

O documento abaixo trata do segundo caso, que é novo de verdade.

## 2. O relatório de percurso individual

### 2.1 Para que serve

Quando um aluno com necessidade específica não alcança o resultado de aprovação, a escola não decide sozinha nem decide por número: ela produz um **relatório descritivo** que justifica reter o aluno na mesma turma ou promovê-lo, e o encaminha à coordenação, à direção e, por fim, à secretaria de educação.

O Alcance é o único sistema da escola que tem a matéria-prima desse relatório: **todos os objetivos do ano com `A`/`NA`/`NAV`**, a frequência, as notas, o conteúdo dado e os anexos de evidência. Hoje a professora remonta isso à mão, a partir do boletim e do caderno.

### 2.2 O princípio de desenho

**O sistema monta o que ele sabe; a pessoa escreve só o que é juízo humano.** Dos sete blocos do relatório, três são gerados e quatro são escritos. Isso reduz o trabalho da professora de horas para minutos e, mais importante, torna o documento **conferível**: a relação de objetivos não depende da memória de ninguém.

### 2.3 Os blocos

| # | Bloco | Origem | Observação |
| --- | --- | --- | --- |
| 1 | Identificação: aluno, turma, ano letivo, professores, data | **Gerado** | — |
| 2 | Necessidade específica: descrição e, se houver, documento comprobatório anexado | Escrito + anexo | Acesso restrito ([seção 5](#5-privacidade--a-parte-mais-séria-deste-documento)) |
| 3 | Acompanhamentos: tipo (psicologia, psicopedagogia, fonoaudiologia, terapia ocupacional, AEE, outro), desde quando, frequência, quem informou | Escrito, de catálogo | **Sem nenhum dado clínico**: registra-se que há acompanhamento, não o que se passa nele |
| 4 | Adaptações aplicadas: conteúdo adaptado, avaliação adaptada, tempo estendido, apoio em sala, material próprio, sala de recursos — com o período em que valeram | Escrito, de catálogo | É o que explica a diferença entre o percurso dele e o da turma |
| 5 | Parecer do professor: comportamento em sala, participação, evolução, autonomia, relação com os colegas | Escrito | Texto livre, com limite |
| 6 | **Percurso de objetivos**: todos os objetivos do ano, por disciplina e período, com `A`/`NA`/`NAV`, mais totais, percentual, frequência e notas | **Gerado** | O coração do documento |
| 7 | Recomendação e tramitação: reter, promover, promover com apoio; e o caminho professor → coordenação → direção → secretaria | Escrito + gerado | Com datas, autores e situação |

## 3. Requisitos funcionais

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RF-INC-01` | Registrar que um aluno tem necessidade específica, com descrição, data de início e situação (ativa, encerrada) | 1 |
| `RF-INC-02` | Anexar documento comprobatório ao registro, pelo armazenamento e pelo endpoint autenticado já existentes | 1 |
| `RF-INC-03` | Manter catálogo de **tipos de acompanhamento** e registrar os do aluno, com início, frequência e origem da informação | 1 |
| `RF-INC-04` | Manter catálogo de **adaptações** e registrar as aplicadas ao aluno, por período e por disciplina quando couber | 1 |
| `RF-INC-05` | Abrir um relatório de percurso individual para um aluno × ano letivo | 1 |
| `RF-INC-06` | **Montar sozinho** o bloco 6: todos os objetivos do ano, por disciplina e período, com o estado de cada um, totais, percentual, frequência e notas finais | 1 |
| `RF-INC-07` | Escrever o parecer do professor, com limite de caracteres e orientação sob o campo | 1 |
| `RF-INC-08` | Registrar a recomendação: **reter**, **promover**, **promover com apoio** — e, se a rede usar, **terminalidade específica** (`I-05`) | 1 |
| `RF-INC-09` | Tramitar: professor envia → coordenação dá parecer → direção decide → registra-se o envio à secretaria de educação, com data e protocolo | 1 |
| `RF-INC-10` | Gerar o **PDF** do relatório, com identificação da escola, marca de confidencialidade e as assinaturas previstas | 1 |
| `RF-INC-11` | Guardar o histórico: relatório de ano anterior consultável, para mostrar evolução | 2 |
| `RF-INC-12` | Mostrar, ao professor de cada disciplina, **apenas as adaptações** que afetam o trabalho dele — nunca o bloco 2 nem o 3 | 1 |
| `RF-INC-13` | Alertar, no fechamento do ano, aluno com registro de necessidade específica e resultado de reprovação **sem relatório aberto** | 2 |
| `RF-INC-14` | Relacionar o relatório à decisão do conselho de classe, quando houver, sem duplicar a decisão | 2 |
| `RF-INC-15` | Exportar o relatório no formato que a secretaria exigir (`I-06`) | 3 |

## 4. Regras de negócio

### RN-INC-01 · O relatório não muda nota nem resultado
Ele **justifica** uma decisão; não a executa. Reter ou promover continua saindo de `CalcResultado` e, quando houver, da decisão do conselho (M9c, 3.12b). O relatório nunca entra no pacote `calculo`.

### RN-INC-02 · O bloco de objetivos é derivado, nunca digitado
Vem de `objetivo_turma` e `avaliacao`, pelos serviços já existentes. Ninguém digita estado de objetivo dentro do relatório. Se o período estiver fechado, vale o congelado; se aberto, o calculado ao vivo — a mesma regra do boletim.

### RN-INC-03 · Diagnóstico não circula
O bloco 2 **nunca** aparece no boletim, no quadro de médias, em notificação, na área da família, em exportação geral nem em nenhuma API fora deste domínio. O professor de outra disciplina vê **só as adaptações** (`RF-INC-12`).

### RN-INC-04 · Acompanhamento registra existência, não conteúdo
"Faz acompanhamento psicopedagógico semanal desde março" é registro. Qualquer coisa sobre o que acontece na sessão não é, e o campo não existe.

### RN-INC-05 · Toda leitura do bloco 2 é auditada
Na cadeia `acesso` do motor de auditoria ([ADR-0018](../arquitetura/adr/0018-motor-de-auditoria.md)), com usuário, dispositivo e momento. A geração do PDF e o envio à secretaria entram no **mínimo obrigatório** da cadeia `permanente`.

### RN-INC-06 · Enviado é imutável
Relatório enviado à secretaria não é alterado nem excluído. Correção entra como **retificação**, documento novo que aponta para o anterior — a mesma lógica do fechamento de período (RN-05) e da apuração do RH.

### RN-INC-07 · A tramitação é sequencial e rastreada
Rascunho → enviado à coordenação → com parecer da coordenação → decidido pela direção → enviado à secretaria. Cada passo guarda autor, data e texto. Nenhum passo pode ser pulado, e voltar um passo exige motivo.

### RN-INC-08 · Nada fica fixo no código
Catálogos de acompanhamento e de adaptação, limites de texto, opções de recomendação, exigência de parecer e o modelo do PDF vêm de configuração. A nomenclatura e as exigências variam por rede, por estado e por país ([ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md)).

### RN-INC-09 · O relatório é do aluno, não da disciplina
Um por aluno × ano letivo, cobrindo todas as disciplinas. É o que o conselho e a secretaria consideram.

### RN-INC-10 · Sem necessidade registrada, sem relatório
O relatório pressupõe o registro do `RF-INC-01`. Para justificar retenção de aluno **sem** necessidade específica, o instrumento é o conselho de classe (D-96), não este.

## 5. Privacidade — a parte mais séria deste documento

O Alcance passa a guardar **dado de saúde de menor de idade**. É a informação mais sensível que o sistema terá, e ela entra porque a escola tem obrigação legal de produzir o documento — não por conveniência.

| Medida | Detalhe |
| --- | --- |
| **Mínimo necessário** | Registra-se a condição e o que ela exige do ensino. Não se registra histórico clínico, medicação, evolução terapêutica nem relato de sessão |
| **Acesso por papel, não por vínculo** | Bloco 2 e 3: só quem produz e tramita o relatório — professor do aluno, coordenação, direção. Demais professores: só o bloco 4 |
| **Leitura auditada** | `RN-INC-05` |
| **Anexo protegido** | O laudo nunca é servido por caminho direto; sempre por endpoint autenticado que confere o papel |
| **Fora da área da família** | A família **não** acessa o relatório pelo Comunica. Entrega-se em mão, como o documento oficial que é (`I-04`) |
| **Cifrado em repouso** | O texto do bloco 2 e o anexo, com a chave fora do banco |
| **Retenção** | Segue a guarda de documento escolar da rede, a confirmar com a secretaria (`I-07`). Encerrada, o relatório é mantido; o anexo clínico pode sair antes, sem quebrar o documento |
| **Orientação em tela** | Sob cada campo escrito, o que registrar e o que não registrar — como já se faz no ajuste de nota e no informe descritivo |

**Aviso de projeto:** este domínio merece revisão do agente `seguranca-lgpd` **antes** da primeira linha de código, e não ao fim do marco.

## 6. Modelo de dados proposto

Migrações aditivas; nenhuma tabela existente muda de significado.

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `necessidade_aluno` | `id`, `aluno_id`, `descricao` (cifrada), `inicio`, `fim` (nulo), `documento_anexo_id` (nulo), `situacao`, `registrado_por`, `registrado_em` | Uma ativa por aluno |
| `tipo_acompanhamento` | `id`, `nome`, `ativo` | `lower(nome)` entre ativos |
| `acompanhamento_aluno` | `id`, `necessidade_id`, `tipo_acompanhamento_id`, `inicio`, `frequencia`, `origem_informacao`, `ativo` | — |
| `tipo_adaptacao` | `id`, `nome`, `escopo` (`conteudo`, `avaliacao`, `tempo`, `apoio`, `material`, `espaco`), `ativo` | `lower(nome)` entre ativos |
| `adaptacao_aluno` | `id`, `necessidade_id`, `tipo_adaptacao_id`, `turma_disciplina_id` (nulo = todas), `periodo_id` (nulo = o ano), `observacao`, `registrado_por`, `registrado_em` | — |
| `relatorio_percurso` | `id`, `aluno_id`, `ano_letivo_id`, `parecer_professor` (texto), `recomendacao` (`reter`, `promover`, `promover_com_apoio`, `terminalidade`), `situacao` (`rascunho`, `na_coordenacao`, `com_parecer`, `decidido`, `enviado`), `parecer_coordenacao`, `decisao_direcao`, `protocolo_secretaria`, `enviado_em`, `retifica_id` (nulo), mais autor e data de cada passo | `aluno_id + ano_letivo_id` entre não retificados |
| `relatorio_instantaneo` | `id`, `relatorio_percurso_id`, `conteudo` (`jsonb`: o bloco 6 congelado no envio), `gerado_em` | `relatorio_percurso_id` |

`relatorio_instantaneo` existe pela `RN-INC-06`: o documento enviado precisa continuar dizendo o que dizia, mesmo que um período seja reaberto depois.

## 7. Telas

| Tela | Quem | Conteúdo |
| --- | --- | --- |
| Ficha de inclusão do aluno | Professor do aluno, coordenação, direção | Necessidade, acompanhamentos, adaptações, relatórios dos anos |
| Adaptações da turma | Professor de cada disciplina | **Só o bloco 4**, dos alunos com vínculo dele |
| Relatório — edição | Professor | Blocos 2 a 5 e 7 editáveis; bloco 6 montado, só leitura |
| Relatório — tramitação | Coordenação, direção | Parecer, decisão, envio e protocolo |
| Relatório — PDF | Todos os acima | Documento completo, com marca de confidencialidade |
| Pendências de fim de ano | Coordenação | `RF-INC-13` |
| Configuração | Administração | Catálogos, limites, modelo do PDF, exigências da rede |

## 8. Casos de teste

| ID | Caso | Esperado |
| --- | --- | --- |
| `CT-INC-01` | Bloco 6 de aluno com 4 períodos e 8 disciplinas | Todos os objetivos do ano, com o estado de cada um; períodos fechados pelo congelado, abertos pelo ao vivo |
| `CT-INC-02` | Reabrir um período depois do envio | O instantâneo do relatório enviado não muda |
| `CT-INC-03` | Professor de outra disciplina abre a ficha do aluno | Vê só as adaptações; blocos 2 e 3 não vêm na resposta da API |
| `CT-INC-04` | Leitura do bloco 2 | Registro na cadeia `acesso`, com usuário e dispositivo |
| `CT-INC-05` | Alterar relatório enviado | Recusado; só retificação, que aponta para o anterior |
| `CT-INC-06` | Pular a coordenação e enviar à secretaria | Recusado |
| `CT-INC-07` | Relatório sem necessidade registrada | Recusado (`RN-INC-10`) |
| `CT-INC-08` | Aluno com necessidade e resultado reprovado, sem relatório, no fechamento do ano | Aparece nas pendências da coordenação |
| `CT-INC-09` | Buscar o texto do bloco 2 no boletim, no quadro, em notificação e na exportação geral | Nenhuma ocorrência |
| `CT-INC-10` | Família abre o Comunica | Nenhum acesso ao relatório |
| `CT-INC-11` | Recomendação "reter" | Nenhuma nota e nenhum resultado calculado muda |
| `CT-INC-12` | Dois relatórios para o mesmo aluno no mesmo ano | Recusado, salvo retificação |
| `CT-INC-13` | PDF gerado | Marca de confidencialidade presente; geração auditada |
| `CT-INC-14` | Catálogos vazios | A tela orienta a configurar; nada fixo no código |

## 9. Decisões a confirmar

Registrar em [decisoes-pendentes.md](decisoes-pendentes.md) com os próximos números livres (ver a seção 5 da [entrevista de 2026-12-05](entrevistas/2026-12-05-navegacao-e-composicao.md) sobre a numeração).

| ID | Pergunta | Recomendação |
| --- | --- | --- |
| `I-01` | Quem escreve o relatório: o regente, cada professor da disciplina, ou o regente com contribuições? | Regente escreve; professores de disciplina contribuem com o bloco 4 |
| `I-02` | O conselho de classe e o relatório se encontram? Um aluno pode ter os dois? | Sim, e o relatório referencia a decisão sem duplicá-la (`RF-INC-14`) |
| `I-03` | A família assina o relatório ou dá ciência? Como fica registrado? | Ciência registrada em papel, anexada; assinatura eletrônica fica para depois |
| `I-04` | A família pode ver o relatório pelo aplicativo? | **Não.** Documento oficial, entregue em mão |
| `I-05` | A rede usa **terminalidade específica**? Com que nome e em que condições? **(confirmar** com a secretaria de educação; prevista na LDB 9.394/96, art. 59 **)** | Opção configurável, desligada por padrão |
| `I-06` | A secretaria exige formato, formulário ou sistema próprio? | Levantar antes do `RF-INC-15` |
| `I-07` | Por quanto tempo guardar o relatório e o anexo comprobatório? | Confirmar com a secretaria e com a mantenedora |
| `I-08` | Aluno com necessidade específica tem critério de aprovação diferente no perfil de avaliação? | **Não mexer no cálculo.** A diferença é documental, não numérica — senão a nota deixa de significar a mesma coisa para todos |
| `I-09` | Paraguai e Argentina: existe documento equivalente? | Levantar com o `especialista-metodologia-regional` antes do Mercosul |
| `I-10` | O registro de necessidade vem da ficha de saúde (BC-06, M18) ou é próprio? | Próprio, com a fronteira da seção 1: saúde é cuidado diário; isto é percurso pedagógico |

## 10. Marco proposto

**M24 — Inclusão e relatório de percurso** *(número a conferir: M1 a M23 estão tomados)*.

| Item | Valor |
| --- | --- |
| Depende de | **M9c** (resultado do ano, conselho de classe, informe descritivo) e do M5 (boletim, de onde sai o bloco 6) |
| Precede | Nada; não bloqueia módulo nenhum |
| Esforço | 3 a 4 semanas |
| Revisão obrigatória | `seguranca-lgpd` **antes** do código; `especialista-metodologia-regional` nas regras da rede |
| Corte mínimo | `RF-INC-01` a `RF-INC-10`: registrar, montar, tramitar e imprimir. Histórico, alertas e exportação ficam para depois |
| Não entra | Nenhuma mudança em cálculo, nota, resultado ou perfil de avaliação (`RN-INC-01`, `I-08`) |

## 11. O que fazer agora

1. Levar as três lacunas do conselho de classe (seção 1.1) para a **T24 do M9**, antes da migração `000021`.
2. Responder `I-01` a `I-10`, com a secretaria de educação para `I-05`, `I-06` e `I-07`.
3. Pedir a revisão do `seguranca-lgpd` sobre a seção 5.
4. Só então escrever o contrato do marco em `docs/arquitetura/marcos/`.
