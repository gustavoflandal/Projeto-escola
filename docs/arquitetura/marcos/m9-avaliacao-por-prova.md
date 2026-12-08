# Contrato do Marco M9 — Avaliação por prova

> Escrito antes do código, em 2026-11-15, no branch `feat/m9-prova`.
> Derivado de: especificação, seção "Modalidades de avaliação" (RN-11 a RN-14, RF-NOT-01 a RF-NOT-13), RN-05, RN-06, RN-08 e RF-BOL-08; [ADR-0020](../adr/0020-avaliacao-por-prova-na-fase-1.md) (escrita com este contrato), [ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md) (itens 1, 1b, 3, 5, 6 e 7), [ADR-0006](../adr/0006-modalidade-por-turma-disciplina.md), [ADR-0002](../adr/0002-nota-derivada.md), [ADR-0009](../adr/0009-criterios-de-calculo-configuraveis.md), [ADR-0018](../adr/0018-motor-de-auditoria.md) e [ADR-0019](../adr/0019-frequencia-por-disciplina.md); decisões [D-39](../../produto/decisoes-pendentes.md#d-39--modalidade-por-notas-antes-de-2027-), D-40, D-42, [D-44](../../produto/decisoes-pendentes.md#d-44--aluno-promovido-devendo-disciplina-), [D-45](../../produto/decisoes-pendentes.md#d-45--informe-descritivo-por-aluno-), D-59 a D-63 e D-72 a D-80; lacunas L1, L7 e L10 de [modelos-regionais.md](../../produto/modelos-regionais.md); contratos do [M3](m3-objetivos-e-avaliacao.md), do [M8](m8-perfil-de-avaliacao.md) e do [M8b](m8b-frequencia-por-disciplina.md). Regras inegociáveis 1 a 12 do `CLAUDE.md`.

As decisões técnicas que a especificação, as ADRs e as decisões não fixam estão marcadas com 🔧. As perguntas de produto estão na [seção 15](#15-perguntas-ao-responsável) (D-81 a D-89), cada uma com um valor provisório, concentrado em um ponto do código para a troca ser pequena.

> **Revisão de 2026-11-15** (parecer do `guardiao-calculo` sobre `a7dd6d2`): pergunta nova D-89 (mista com tabela de faixas); o extrator deixa de gravar `turma_disciplina.modalidade` na T2; a fração congelada passa a `numeric` sem precisão; qualquer lançamento trava o perfil; o instrumento sem nenhuma nota fica fora do cálculo, como diz a especificação; a dispensa do aluno que chegou depois da prova (provisório da sub-pergunta da D-88); os pesos padrão da mista vêm do perfil; casos CT-M9-07b, 12b, 18 e as bordas por notas; regras do M9b que eram 🔧 viram sub-perguntas da D-82 e da D-84.

> **Revisão de 2026-11-19 (T15, antes do código do M9b)**: as regras do M9b passam a seguir as respostas da D-82 (B, com as sub-perguntas 1 A e 2 A), da D-83 (A) e da D-84 (A, com C e D como opções do perfil, sub-perguntas 1 A e 2 A). Mudaram a [3.9](#39-recuperação-do-período-m9b), a [3.10](#310-exame-final-m9b), a [3.13](#313-itens-estruturais-e-de-política), a [4.2](#42-000020_recuperacao_e_exame-m9b), a [5.3](#53-recuperação-m9b), a [5.4](#54-exame-final-m9b), a [5.6](#56-linha-anual), a auditoria, a API, as telas e os casos CT-M9-20 a 27, mais os casos novos CT-M9-33 a 39b. Duas perguntas novas, com provisório e sem bloquear o código: [D-93](../../produto/decisoes-pendentes.md#d-93--a-recuperação-ou-o-exame-podem-baixar-a-nota-) (a recuperação por média ou o exame da opção C podem baixar a nota?) e [D-94](../../produto/decisoes-pendentes.md#d-94--recuperação-na-disciplina-avaliada-só-por-objetivos-) (recuperação na disciplina avaliada só por objetivos).

> **Revisão de 2026-11-20 (T15, rodada 2)**: respostas do responsável à D-93 (A) e à D-94 (A) e decisões novas D-95 (quem pode fazer a recuperação), D-96 (conselho de classe, no M9c), D-97 (média do ano na opção C) e D-98 (teto também na substitutiva, pesos e nota própria na opção A). As formas `media_aritmetica` e `media_com_teto` viraram a forma `media` com teto opcional. Aplicadas as correções dos pareceres do `guardiao-calculo` (B1 a B16 e a ressalva R3) e do `especialista-metodologia-regional`.

## Sumário

1. [Objetivo e critério de pronto](#1-objetivo-e-critério-de-pronto)
2. [Corte do marco: M9a, M9b e M9c](#2-corte-do-marco-m9a-m9b-e-m9c)
3. [As regras, em poucas páginas](#3-as-regras-em-poucas-páginas)
4. [Modelo de dados e migrações `000019` a `000021`](#4-modelo-de-dados-e-migrações-000019-a-000021)
5. [Cálculo (pacote `calculo`)](#5-cálculo-pacote-calculo)
6. [Apuração, fechamento e consumidores](#6-apuração-fechamento-e-consumidores)
7. [Permissões](#7-permissões)
8. [Auditoria](#8-auditoria)
9. [API](#9-api)
10. [Telas, capturas e demonstração](#10-telas-capturas-e-demonstração)
11. [Equivalência](#11-equivalência)
12. [Casos de teste (CT-M9)](#12-casos-de-teste-ct-m9)
13. [Tarefas](#13-tarefas)
14. [Fora do escopo e riscos](#14-fora-do-escopo-e-riscos)
15. [Perguntas ao responsável](#15-perguntas-ao-responsável)
16. [Documentos a atualizar na entrega](#16-documentos-a-atualizar-na-entrega)
17. [Situação](#17-situação)

---

## 1. Objetivo e critério de pronto

**Objetivo.** A escola que avalia por prova usa o Alcance no início de 2027 (D-39). Depois deste marco:
- cada disciplina da turma, em cada período, é avaliada por **objetivos**, por **notas** ou de forma **mista** (RF-NOT-01, RN-14, ADR-0020);
- o professor cadastra os instrumentos do período (RF-NOT-02, RF-NOT-09) e lança as notas numa grade aluno × instrumento, com salvamento automático (RF-NOT-03 a RF-NOT-06);
- a nota do período sai do **mesmo cálculo em duas etapas** do M8: a prova é outra fonte do percentual de êxito (ADR-0017, item 3), e a mista combina os dois percentuais (RN-12, RF-NOT-11);
- a memória de cálculo mostra cada instrumento (RF-NOT-08);
- a recuperação do período e o exame final seguem o perfil (RN-13, RF-NOT-07, ADR-0017, item 5);
- o aluno pode ser promovido com pendência (D-44), e o boletim pode trazer um informe descritivo (D-45), quando o perfil liga essas opções.

Com o modelo Brasil por objetivos, **nada do que o sistema calcula hoje muda**.

**Critério de pronto** (vale para cada sub-marco, com os seus casos):

| # | Critério | Como verificar |
| --- | --- | --- |
| P1 | Todos os testes passam; CT-01 a CT-18, CT-M8-01 a CT-M8-17, CT-M8b-01 a CT-M8b-14, `TestEquivalenciaOraculoNota` e `TestEquivalenciaOraculoMedia` com as **mesmas entradas e os mesmos valores esperados**; os testes do extrator (`carga_test.go`, `carga_perfil_test.go`) passam com banco | `make test-go` e `make test-web` com `ALCANCE_BANCO_TESTE_URL`: **0 ignorados**. **Mais** `go test ./ferramentas/extrator/... ./ferramentas/demo/... ./ferramentas/equivalencia/...` com a mesma variável, porque `make test-go` (`PACOTES_GO` no `Makefile` e `$pacotes` em `scripts/tarefas.ps1`) cobre só `./cmd/... ./internal/... ./migracoes/...` e não pega a quebra do extrator ([4.1](#turma_disciplina-alterada)). O `guardiao-calculo` revisa o diff dos testes: só a forma da chamada de `CalcLinhaAnual` pode mudar ([5.6](#56-linha-anual)) e, no M9b, o literal `"formato":2` do caso "CT-M8 formato desconhecido" (`internal/servico/perfil/perfil_test.go:519`), que passa a `"formato":99` ([4.2](#42-000020_recuperacao_e_exame-m9b)) |
| P2 | `calculo` e `servico/perfil` com **100%** de cobertura; serviços novos e alterados com pelo menos 80% (RNF-13) | `go test -cover` |
| P3 | Casos CT-M9 do sub-marco implementados com os valores da [seção 12](#12-casos-de-teste-ct-m9) | Revisão do `guardiao-calculo` |
| P4 | **Equivalência vazia** sobre `alcance_equiv_demo` contra `ferramentas/equivalencia/linha-de-base-d79/`: o banco de equivalência não usa prova | [Seção 11](#11-equivalência) |
| P5 | A migração do sub-marco sobe, desce e sobe; o `down` recusa apagar dado | `TestMigracao19Reversivel` (e 20, 21), `TestMigracao19DownRecusaDadoQuePerderia` |
| P6 | Nenhuma fórmula de nota fora do `calculo`: nenhuma divisão por `valor_maximo`, média de instrumento, composição da mista ou recuperação em serviço, SQL ou React | Busca no diff; `TestNenhumConsumidorMontaNotaAMao` passa |
| P7 | Toda rota nova está no catálogo de auditoria; o mínimo cobre `instrumento`, `nota_lancada` e `modalidade_periodo` (e `informe_descritivo` no M9c) | `TestTodaRotaTemTelaEAcao`, `TestCelulasObrigatoriasCobremEntidades`, `TestMinimoPorEntidade` |
| P8 | Os 404 primeiro: todas as rotas novas respondem 404 fora do alcance | Testes da [12.3](#123-autorização-os-404-primeiro); revisão do `seguranca-lgpd` |
| P9 | Capturas em `docs/telas/m9/` e `--todos` atualizado ao fim de cada sub-marco | Catálogo `ferramentas/telas/telas.mjs` |
| P10 | Documentos da [seção 16](#16-documentos-a-atualizar-na-entrega) atualizados | Revisão da entrega |

---

## 2. Corte do marco: M9a, M9b e M9c

O M9 completo tem o tamanho de três marcos M8b. Ele é dividido em três entregas, cada uma com migração, testes, equivalência e capturas próprias.

| Sub-marco | Conteúdo | Requisitos | Migração | Perguntas que precisa antes |
| --- | --- | --- | --- | --- |
| **M9a** | Modalidade por período, modalidades do perfil, instrumentos (com cópia), lançamento de notas, ausência, mista, memória de cálculo, fechamento e reabertura por notas, quadro e boletim | RF-NOT-01 a 06, 08, 09, 11; RN-11, RN-12, RN-14 | `000019_avaliacao_por_notas` | D-81, D-87, D-88 (com a sub-pergunta do aluno que chegou depois da prova). A D-89 não bloqueia: só a mista com tabela de faixas depende dela |
| **M9b** | Recuperação do período (substitutiva, paralela e média, com teto opcional, pesos e elegibilidade), exame final com oportunidades, nota própria, pesos e nota final depois do exame por opção do perfil (D-84 A, C e D), nota sem recuperação preservada | RF-NOT-07; RN-13; ADR-0017, item 5 | `000020_recuperacao_e_exame` | D-82, D-83 e D-84 (2026-11-15); D-93 a D-98 (2026-11-20). Todas respondidas |
| **M9c** | Promovido com pendência, só "registrar" (D-44); informe descritivo por período ou no fim do ano (D-45); aprovação pelo conselho de classe (D-96) | D-44, D-45, D-96; L7, L10 | `000021_pendencia_e_informe` | D-85, D-86, D-96 (com os detalhes da T24) |

**Recomendação: começar o M9a já, o M9b logo depois, e o M9c depois das respostas da D-85 e da D-86.** Os motivos:
1. **O M9a é o mínimo para uma escola brasileira por prova** em fevereiro de 2027: com ele, a escola cadastra provas, lança notas, fecha o bimestre e imprime o boletim. Ele está no caminho crítico e depende só de três perguntas de padrão (D-81, D-87, D-88), todas com provisório seguro.
2. **O M9b muda o resultado do ano** (exame) e a nota do período (substitutiva). As regras de nota depois do exame e de "média com teto" variam muito entre escolas e países (D-82, D-84, L7). Separar evita que uma resposta pendente atrase o M9a. A recuperação só é usada no fim do primeiro bimestre de 2027 (abril), e o exame, em dezembro.
3. **O M9c serve principalmente ao Paraguai e à Argentina**, cujos modelos ficam "a confirmar" até o M11. Ele não tem cálculo de nota (o informe) ou mexe só no resultado geral do aluno (a pendência). Pode correr em paralelo com o M10 e o M11, e o "acompanhar no ano seguinte" fica para quando houver identidade do aluno entre anos (D-85).

O marco M8 já entregou o ajuste da nota final (D-43) e o peso por período na média anual (RF-NOT-10). A importação de notas por planilha (RF-NOT-12) e o lançamento fora da grade (RF-NOT-13) ficam fora ([14.1](#141-fora-do-escopo)).

---

## 3. As regras, em poucas páginas

### 3.1 Modalidade por vínculo × período (ADR-0020, itens 2 e 3)

| Regra | Detalhe |
| --- | --- |
| Valores | `objetivos`, `notas`, `mista` |
| Onde fica | Uma linha de `modalidade_periodo` por disciplina da turma × período. **Sem linha, vale `perfil_avaliacao.modalidade_padrao`** do ano (modelo Brasil: `objetivos`). A turma pertence a um ano, então a regra é por turma × disciplina × ano, com a granularidade do período que a especificação pede ("a mesma turma pode mudar de modalidade entre bimestres") |
| Pesos da mista | `peso_objetivos + peso_notas = 1`, cada um entre 0,01 e 0,99, com 2 casas 🔧. **Pesos padrão no perfil** (`mista_peso_objetivos`, `mista_peso_notas`; modelo Brasil 0,5 / 0,5, o exemplo da RN-12; PY e AR "a confirmar", [modelos-regionais.md](../../produto/modelos-regionais.md)). Eles valem no período sem linha quando a modalidade padrão é `mista` e preenchem a tela quando a coordenação escolhe a mista num período. Nenhum peso da mista fica fixo no código (regra 3) |
| Quando a modalidade muda | Só com o período **aberto e sem lançamento**: nenhum `A`/`NA` nos objetivos do período e nenhuma linha de `nota_lancada` (nota, ausência ou dispensa) nos instrumentos do período. Assim, a reabertura de um período nunca o recalcula numa modalidade em que ele não foi lançado |
| Quando os pesos mudam | Enquanto o período está aberto, com auditoria 🔧. O período fechado congela os pesos ([3.8](#38-fechamento-e-reabertura)) |
| Onde se escolhe | Na configuração da disciplina da turma, e nunca na tela de lançamento (especificação, "Interface"). Quem: administração e coordenação (provisório da [D-87](#15-perguntas-ao-responsável)) |
| Perfil do ano | `modalidades` (as permitidas, ao menos uma) e `modalidade_padrao` (uma das permitidas). Acrescentar uma permitida é sempre aceito; retirar uma em uso (algum período de turma ativa do ano com ela, contando o padrão) é recusado (`MODALIDADE_EM_USO`). A **padrão é estrutural** (trava no primeiro lançamento do ano). Os **pesos padrão da mista** são de política: mudam só os períodos abertos sem linha própria, e o período fechado usa os pesos congelados em `nota_fechada` ([3.13](#313-itens-estruturais-e-de-política)) |
| Lançamento incompatível | Nota em período por `objetivos`, ou `A`/`NA` em período por `notas`: 422 `MODALIDADE_INCOMPATIVEL`. A mista aceita os dois |
| Modelo Brasil | Permitidas: as três 🔧 (nenhuma muda cálculo enquanto ninguém a escolhe). Padrão: `objetivos`. Nenhum vínculo do banco atual ganha linha |

A modalidade efetiva de um período é resolvida por uma função pura, num lugar só 🔧:

```go
// servico/perfil
func ModalidadeEfetiva(linha *dominio.ModalidadePeriodo, p dominio.PerfilAvaliacao) calculo.Composicao
```

### 3.2 Instrumento (RF-NOT-02)

| Campo | Regra |
| --- | --- |
| Tipo | M9a: `prova`, `trabalho`, `seminario`, `participacao`, `projeto`, `outro`. M9b acrescenta `recuperacao` e `exame`. Rótulo pelo dicionário (ADR-0020, item 9) |
| Referência | Rótulo curto da coluna da grade, de 1 a 20 caracteres, opcional (padrão `P1`, `P2`… sugerido pela tela) 🔧, como a referência do objetivo |
| Descrição | Conteúdo cobrado e critérios, de 1 a 500 caracteres, obrigatória |
| Peso | De 0,1 a 10,0, uma casa (especificação). A recuperação tem peso, que só conta na forma `paralela`. Sem peso no exame (M9b) |
| Valor máximo | Maior que 0 e até 1000, até 2 casas 🔧. Padrão na tela: a máxima da escala do perfil (10 no modelo Brasil, como a especificação) |
| Data | Dentro do período; não precisa ser dia letivo (especificação). A **recuperação** tem data a partir do início do período, sem limite no fim 🔧: ela costuma ser aplicada depois do último dia do período, e o que a limita é o fechamento (`PERIODO_FECHADO`). O **exame** tem data depois do fim do último período, sem limite no fim (o exame de fevereiro do Paraguai e da Argentina cai no ano civil seguinte) (M9b) |
| Política de ausência | `zero` ou `fora`, escolhida pelo professor por instrumento (RN-11). Padrão da tela: provisório da [D-81](#15-perguntas-ao-responsável) (`fora`). Na **recuperação** e no **exame**, é sempre `fora` (D-82, sub-pergunta 2 A; no exame, a ausência é "não aprovado nessa oportunidade"), com `CHECK` no banco ([4.2](#42-000020_recuperacao_e_exame-m9b)) |
| Ordem na grade | Por data, depois pela criação 🔧. Sem coluna de ordem |
| Desativação | Lógica (regra 6). O instrumento desativado sai do cálculo, e as notas ficam (como o objetivo, CT-06) |
| Período fechado | Criar, alterar, desativar ou reativar: 422 `PERIODO_FECHADO` |
| Período por objetivos | Criar instrumento: 422 `MODALIDADE_INCOMPATIVEL`. Os instrumentos que ficaram de um período que mudou de modalidade antes de qualquer lançamento são ignorados pelo cálculo e aparecem na tela com o aviso "não entra no cálculo: o período é avaliado por objetivos" 🔧 |
| Valor máximo reduzido | Recusado se algum aluno tem nota acima do novo máximo (422 `NOTA_ACIMA_DO_MAXIMO`, com a lista) |
| Tipo trocado | Só sem nota lançada 🔧 (422 `TIPO_COM_NOTAS`), porque recuperação e exame mudam o cálculo |
| Cópia (RF-NOT-09) | De outra turma ou período em que o professor lança na disciplina de origem. Copia tipo, referência, descrição, peso, valor máximo e política; **não** copia notas. A data é a mesma distância do início do período de origem, limitada ao fim do período de destino 🔧. Destino aberto e por `notas` ou `mista` |

### 3.3 Lançamento e ausência (RF-NOT-03, 04, 06)

| Situação do aluno no instrumento | Registro | No cálculo |
| --- | --- | --- |
| **Nota** | `valor` de 0 até o valor máximo, até `CasasNotaLancada` (2) casas 🔧 | Entra: `valor ÷ máximo`, com o peso |
| **Ausente**, política `zero` | `ausente = true`, sem valor | Entra como 0 (percentual 0), com o peso |
| **Ausente**, política `fora` | `ausente = true`, sem valor | Fora dos dois somatórios |
| **Dispensado** (provisório da sub-pergunta da [D-88](#15-perguntas-ao-responsável): o aluno não estava na turma na data do instrumento) | `dispensado = true`, sem valor | Fora dos dois somatórios, **qualquer que seja a política**; não é pendência de fechamento |
| **Pendente** (nada lançado) | Sem linha | Fora dos dois somatórios; a tela mostra quantos instrumentos faltam (RN-11) |

- Zero é desempenho; ausência é fato administrativo (RN-11). A ausência **não** vem da chamada: o instrumento não precisa cair em dia letivo, e a prova pode ser aplicada em outra data 🔧 (ver D-81).
- A **dispensa** existe para o aluno que entrou na turma depois da prova: sem ela, ele bloquearia o fechamento (D-88 A) ou receberia zero pelo atalho "Marcar ausente" numa prova com política `zero`. Ela é marcada à mão por quem lança, fica na auditoria e aparece na memória de cálculo ("dispensado: não estava na turma"). Se a resposta da D-88 for outra, a troca fica em `PercentualInstrumentos` e na regra de pendência.
- Nota acima do máximo, negativa ou com mais de 2 casas é recusada no campo (RF-NOT-06) e no servidor. A comparação na tela usa inteiros em centésimos, sem ponto flutuante (regra 4) 🔧; o servidor é a autoridade.
- **Qualquer lançamento trava o perfil**: o primeiro valor, a primeira ausência ou a primeira dispensa do ano, na mesma transação, como o primeiro `A`/`NA` (contrato do M8, 6.1). A analogia com o `NAV` não vale: o `NAV` sozinho dá nota nula, mas a ausência com política `zero` sozinha dá **0,0** (CT-M9-05c), uma nota no boletim; e trocar a política de `fora` para `zero` criaria notas sem lançamento novo. A regra única não depende da política.
- **Instrumento aplicado** é o que tem **nota** (valor) de ao menos um aluno. Um instrumento sem nota para nenhum aluno (só ausências, só dispensas ou nada) não entra no cálculo de ninguém, qualquer que seja a política, e não gera pendência de fechamento. É o texto da especificação ("um instrumento sem **nota** lançada para nenhum aluno não entra no cálculo"); a versão anterior deste contrato dizia "sem lançamento", o que daria zero à turma inteira ausente numa prova com política `zero`. Com a turma toda ausente, ninguém recebe zero: a prova é tratada como não aplicada, e o `GET` do fechamento a lista como aviso (CT-M9-18).
- Aluno inativo: mesma regra da grade de objetivos de hoje (a T5 confere e registra); a nota dele nunca entra na média da turma no instrumento.

### 3.4 Percentual de êxito por notas (RN-11 na etapa 1 do M8)

Para o aluno *a*, no período, sobre o conjunto `I` dos instrumentos **ativos, aplicados ([3.3](#33-lançamento-e-ausência-rf-not-03-04-06)) e não de recuperação** em que o aluno entra no cálculo (nota, ou ausência com política `zero`; a dispensa fica fora):

```
P_notas = Σ_{i ∈ I} (v_i ÷ max_i × p_i) ÷ Σ_{i ∈ I} p_i        (v_i = 0 na ausência com política zero)
```

- `I` vazio → `P_notas` nulo ("—", nunca zero).
- A etapa 2 do M8 (`NotaNaEscala`) converte `P_notas` na escala do perfil, proporcional ou por tabela. No modelo Brasil, `NotaNaEscala` dá `10 × P_notas`, que é exatamente a fórmula da RN-11.
- Os instrumentos de recuperação entram conforme a política do M9b ([3.9](#39-recuperação-do-período-m9b)).

### 3.5 Mista (RN-12, RF-NOT-11)

```
P_mista = (P_objetivos × w_objetivos + P_notas × w_notas) ÷ (w_objetivos + w_notas)
```

- Os pesos somam 1 pela restrição do banco e pela validação, e então a divisão não muda o número. Ela existe para que um dado incoerente nunca produza percentual acima de 1.
- `P_objetivos` é o `PercentualObjetivos` de hoje, com o critério do denominador do perfil (ADR-0009). Os dois critérios são testados na mista (CT-M9-07b).
- Uma parcela nula → a outra responde sozinha, sem peso, e o período ganha a marca **composição reduzida** (RN-12). As duas nulas → nota nula.
- Com conversão **proporcional**, o resultado é igual à RN-12 escrita sobre as notas: a conversão é afim e os pesos somam 1. **O modelo Brasil não depende da D-89.** Com **tabela de faixas**, combinar os percentuais (ADR-0017, item 3) e combinar as notas (RN-12 literal) dão números diferentes, e o resultado pode virar de reprovado para aprovado (exemplos na [D-89](#15-perguntas-ao-responsável)). **Provisório da D-89, conforme a ADR-0017: combinar os percentuais** e aplicar a tabela uma vez. A troca, se a resposta for outra, fica só em `ComporPercentual` e `NotaDoPeriodoComposta` (CT-M9-11, "a confirmar").
- A outra leitura literal, combinar as parcelas **já arredondadas** (CT-M9-08: 6,1 contra 6,0), não é pergunta: a regra 4 do `CLAUDE.md` e a D-63 ("a média tem de ser exata") a resolvem.

### 3.6 Arredondamento

Uma vez só, no fim (regra 4, D-63). `P_notas`, `P_mista`, a recuperação e a média final são frações exatas (`big.Rat`). A nota exibida é `ArredondarRacional(Exata, casas do perfil)`, meia unidade para cima. Nenhuma parcela é arredondada antes de entrar na outra (CT-M9-03 e CT-M9-08).

### 3.7 Média do período e média final

- A nota do período é a nota na escala do percentual do período e, no M9b, a nota depois da recuperação ([3.9](#39-recuperação-do-período-m9b)).
- A média final (RN-06, RN-14, ADR-0017, item 4) **não muda**: `CalcMediaFinal` recebe as notas dos períodos, de qualquer modalidade, com o critério da média anual de cada período (ADR-0009, item 5). Período sem nota sai do numerador e do divisor.
- O resultado (RN-08) não muda, inclusive a frequência total (D-75 A) e o ajuste da nota final (D-43). No M9b, só o exame final o muda, e só para quem estava reprovado por nota ([3.10](#310-exame-final-m9b)).

### 3.8 Fechamento e reabertura

| Regra | Detalhe |
| --- | --- |
| Pendência | Por objetivos: zero `NAV` (RN-05, como hoje). Por notas: zero **pendência de nota**, isto é, nenhum aluno ativo sem nota, ausência nem dispensa num instrumento ativo, não de recuperação e **aplicado** (com nota de algum aluno, [3.3](#33-lançamento-e-ausência-rf-not-03-04-06)) (provisório da [D-88](#15-perguntas-ao-responsável), por analogia com a RN-05). Na mista, as duas. Erro: 422 `NOTA_PENDENTE` |
| Atalhos do fechamento | Para cada aluno pendente: "Marcar ausente" e "Dispensar: não estava na turma" (provisório da sub-pergunta da D-88). Numa prova com política `zero`, o atalho "Marcar ausente" avisa "Nesta prova a ausência vale zero" antes de gravar |
| O que congela | Em `nota_fechada`, por aluno: a modalidade, os pesos da mista, a **fração exata** de `P_notas` (numerador e denominador inteiros), a quantidade de instrumentos avaliados, as contagens de objetivos (como hoje), a nota exibida e a exata de registro. No M9b, a fração da melhor recuperação do aluno, nas formas `substitutiva` e `media` ([3.9](#39-recuperação-do-período-m9b)) |
| Quem tem linha | Por objetivos: como hoje. Por notas e mista: todo aluno ativo da turma, com nota nula quando nada foi avaliado 🔧 |
| Depois de fechado | Notas, instrumentos e modalidade do período: 422 `PERIODO_FECHADO`. A nota do período fechado é refeita das partes congeladas com o instantâneo (como a D-63 faz com as contagens) |
| Composição do período fechado | Vem **só de `nota_fechada`** (modalidade, pesos, fração e contagens), **nunca** de `ModalidadeEfetiva` nem dos pesos atuais do perfil ou de `modalidade_periodo`. A apuração não lê a modalidade do período fechado (CT-M9-16). **Exceção implementada:** quando o fechamento **não tem linha** do aluno (por exemplo, aluno que entrou depois do fechamento), não há composição congelada a ler, e vale a **modalidade efetiva** (`ModalidadeEfetiva`), só para o rótulo e para a grade e as pendências; não há nota a mostrar ("—"), então nenhum número muda |
| O que vem do congelado e o que é lido ao vivo | No período fechado, os **números derivados** (percentual, parcelas, pesos, instrumentos avaliados, nota) vêm de `nota_fechada`. A **lista de instrumentos**, as **notas individuais**, o percentual de cada instrumento na memória e `instrumentosAplicados` são **lidos ao vivo**, e a imutabilidade deles é garantida pelo `PERIODO_FECHADO` (criar, editar, desativar, copiar e lançar recusam sob a trava do vínculo). Congelar a lista exigiria mudança de modelo (ADR) e não está no M9a |
| Reabertura | Como hoje (RN-05, item 5). O período volta a ser lido ao vivo, **na mesma modalidade** (ela não muda com lançamento, [3.1](#31-modalidade-por-vínculo--período-adr-0020-itens-2-e-3)). As linhas antigas de `nota_fechada` ficam |
| Instrumento sem nenhuma nota | Não é pendência e não entra no cálculo, mesmo com ausências ou dispensas lançadas. O `GET` do fechamento o lista como aviso ("2 instrumentos sem nenhuma nota não entram no cálculo") |

### 3.9 Recuperação do período (M9b)

Itens de política do perfil (ADR-0020, item 7; [D-82](../../produto/decisoes-pendentes.md#d-82--recuperação-por-média-além-da-substitutiva-e-da-paralela-) B; [D-95](../../produto/decisoes-pendentes.md#d-95--quem-pode-fazer-a-recuperação-do-período-) e [D-98](../../produto/decisoes-pendentes.md#d-98--opções-extras-da-recuperação-e-do-exame-no-m9b-) a e b), com ajuste por série (ADR-0017, 1b). O bloco inteiro sobrepõe junto no ajuste por série ([4.2](#42-000020_recuperacao_e_exame-m9b)):
- `recuperacao_periodo` (a forma): `nenhuma` (padrão; modelo Brasil), `substitutiva`, `paralela` ou `media`;
- `recuperacao_teto`: opcional, em nota na escala do perfil, só nas formas `substitutiva` e `media` (D-98 a); nulo = sem teto;
- `recuperacao_peso_periodo` e `recuperacao_peso_recuperacao`: inteiros de 1 a 10 🔧, padrão 1 e 1, diferentes de 1 e 1 só na `media` (D-98 b);
- `recuperacao_elegibilidade`: `todos` (padrão) ou `abaixo_da_aprovacao` (D-95).

**As quatro formas da D-82 viram três formas com dois modificadores** (D-98 a) 🔧. A "média aritmética" da D-82 é a `media` com pesos 1 e 1, sem teto; a "média com teto" é a `media` com pesos 1 e 1 e com teto. Como o teto passou a valer também na `substitutiva`, manter uma forma `media_com_teto` deixaria duas maneiras de dizer a mesma coisa. A simplificação não muda nenhum número: os CT-M9-33 e 34 têm os mesmos valores com os nomes novos.

A prova de recuperação vale só nos períodos por `notas` e `mista`. No período por `objetivos`, a recuperação é reavaliar os objetivos ([D-94](../../produto/decisoes-pendentes.md#d-94--recuperação-na-disciplina-avaliada-só-por-objetivos-) A).

Notação, para um aluno num período:
- `P_orig` é o percentual do período **sem a recuperação**: o de [3.4](#34-percentual-de-êxito-por-notas-rn-11-na-etapa-1-do-m8) e [3.5](#35-mista-rn-12-rf-not-11), sem os instrumentos de recuperação, em todas as formas;
- `P_rec` é o **maior** percentual `valor ÷ máximo` entre os instrumentos de recuperação ativos em que o aluno tem nota 🔧 (várias recuperações no período: vale a melhor); nulo sem nenhuma nota de recuperação;
- `N(·)` é a etapa 2 (`NotaNaEscala`), `N_orig = N(P_orig)`, e `w_p`, `w_r` são os pesos do período e da recuperação.

| Forma | Nota do período |
| --- | --- |
| `nenhuma` | `N_orig`. Criar instrumento de tipo `recuperacao`: 422 `RECUPERACAO_DESLIGADA`. Os que existirem de antes (política mudada) são ignorados no cálculo, com aviso na grade |
| `substitutiva` | `N(max(P_orig, P_rec))`: a recuperação substitui a média do período quando for maior (RN-13). Com teto, limitada ao teto |
| `paralela` | A recuperação é um instrumento comum de `P_notas`, com peso próprio (RN-13): `N` do percentual com a recuperação. Sem teto e sem os pesos do perfil (o peso é o do instrumento) |
| `media` | `N((w_p × P_orig + w_r × P_rec) ÷ (w_p + w_r))`. Com teto, limitada ao teto |

Em todas as formas com etapa própria (`substitutiva` e `media`), a nota final do período é a maior entre `N_orig` e a nota da conta (a recuperação nunca baixa a nota, [D-93](../../produto/decisoes-pendentes.md#d-93--a-recuperação-ou-o-exame-podem-baixar-a-nota-) A).

Exemplo com os mesmos lançamentos em todas as formas (CT-M9-23): P1 4,0/10 e T1 5,6/10, peso 1 cada (`P_orig` = 0,48, nota 4,8); recuperação 7,5/10 com peso 2 no instrumento.

| Forma | Conta | Nota |
| --- | --- | --- |
| `nenhuma` | 0,48 | **4,8** |
| `substitutiva` | max(0,48; 0,75) = 0,75 | **7,5** |
| `substitutiva` com teto 6,0 | min(6,0; 7,5) | **6,0** (limitada ao teto) |
| `paralela` | (0,4 + 0,56 + 0,75 × 2) ÷ 4 = 0,615 | 6,15 → **6,2** |
| `media` 1 e 1 (a "média aritmética" da D-82) | (0,48 + 0,75) ÷ 2 = 0,615 | 6,15 → **6,2** |
| `media` 1 e 1 com teto 6,0 (a "média com teto") | min(6,0; 6,15) | **6,0** (limitada ao teto) |
| `media` 2 e 1 | (2 × 0,48 + 0,75) ÷ 3 = 0,57 | 5,7 → **5,7** |

Regras comuns:
- **Quem pode fazer** (D-95). Com `todos`, qualquer aluno. Com `abaixo_da_aprovacao`, só o aluno cuja nota do período **sem a recuperação** (`N_orig`) está abaixo da aprovação, pela base da D-42 (`AbaixoDaAprovacao`) 🔧. No modelo Brasil (base `exibida`), é a nota exibida nas casas do perfil contra a nota de aprovação: 5,95 aparece 6,0 e não está abaixo de 6,0. Com a base `exata`, 5,95 está abaixo. A base da D-42 é a regra única de "abaixo da aprovação" do sistema, e por isso vale aqui também. O aluno sem média não está abaixo de nada e não pode fazer a recuperação. A nota de recuperação de quem não pode fazê-la é recusada no lançamento (422 `RECUPERACAO_NAO_APLICAVEL`). Se ela já existia e o aluno deixou de poder (outra nota do período mudou), o cálculo a ignora, e a memória diz "acima da aprovação: a recuperação não vale". A aprovação usada é a do perfil do período. Na `paralela`, `N_orig` é a nota do período sem os instrumentos de recuperação, e na mista é a do **período inteiro**, e não só da parte das provas (D-83 A; CT-M9-20c h).
- **Sem média, a recuperação não cria nota** (D-82, sub-pergunta 1 A). Com `P_orig` nulo, a nota do período é nula ("—"), qualquer que seja a nota da recuperação. Na `paralela`, a recuperação nunca forma `P_notas` sozinha: sem nenhum instrumento comum que entre no cálculo do aluno, `P_notas` é nulo. Na mista com `paralela`, a parcela das notas fica nula, e a de objetivos responde sozinha, com a marca de composição reduzida (RN-12).
- **A falta na recuperação nunca vale zero, em nenhuma forma** (D-82, sub-pergunta 2 A), inclusive na `paralela`. A política de ausência do instrumento de recuperação é sempre `fora` (`CHECK` no banco). A ausência, como a falta de lançamento, deixa o aluno como estava. A recuperação não aceita dispensa (400 `DADOS_INVALIDOS`) 🔧: quem não faz a recuperação simplesmente não tem nota nela.
- **A recuperação nunca baixa a nota do período** (D-93 A, 2026-11-20). Na `media`, a conta abaixo de `N_orig` é descartada; com teto, também quando o aluno já estava acima do teto. Na `substitutiva` sem teto, isso já decorre da RN-13.
- **Recuperação aplicada** é a que deixa a nota exata do período **maior** que `N_orig`. Igual ou menor, ela é "não aplicada", e a memória diz por quê ("a recuperação não superou a média"). Na tabela de faixas, uma recuperação maior em percentual pode cair na mesma faixa e não ser aplicada (CT-M9-21b).
- **Mista** (D-83 A): na `substitutiva` e na `media`, a recuperação se combina com o percentual do **período inteiro** (`P_orig = P_mista`), e não só com a parte das provas. Na `paralela`, ela entra na parcela das notas.
- **Pendência:** a recuperação não gera pendência de fechamento 🔧, porque só alguns alunos a fazem. Ela precisa ser lançada **antes** do fechamento do período; depois, 422 `PERIODO_FECHADO`, como qualquer instrumento.
- **A média original nunca é apagada** (RN-13). O quadro, o boletim e a memória mostram "4,8 → 7,5 (recuperação substitutiva)" ou "4,0 → 6,0 (recuperação: média, limitada a 6,0)". O fechamento congela as partes: as de [3.8](#38-fechamento-e-reabertura), que refazem `P_orig`, mais a fração de `P_rec`; a forma, o teto, os pesos e a elegibilidade vão no instantâneo do perfil ([4.2](#42-000020_recuperacao_e_exame-m9b)).
- **Na `paralela` não há "nota sem recuperação"** 🔧. A recuperação é um instrumento como os outros (RN-13) e aparece na tabela de instrumentos da memória, com o tipo "recuperação" e o peso. Mostrar uma nota sem ela exigiria congelar uma terceira fração, que nenhuma regra usa. Nada é apagado: cada nota lançada continua na memória.

**O teto em nota e a combinação em percentual** (D-82 B, "segue a D-89 A"):
1. A conta entre o período e a recuperação é feita **nos percentuais** e convertida **uma vez** pela etapa 2, como na mista (D-89 A). O teto, dado em nota, limita a nota que sai da conversão, comparado na fração exata (`Exata`).
2. Isso é o mesmo que limitar o percentual. A etapa 2 é monotônica: a proporcional é crescente, e a tabela tem percentuais e notas estritamente crescentes (validação do M8). Para uma função monotônica, `min(teto, N(P)) = N(min(P, P_t))` para qualquer `P_t` com `N(P_t) = teto`. Não é preciso inverter a tabela, e a regra não depende da conversão.
3. Para a igualdade valer, o teto fica **dentro da escala**, **com as casas do perfil** e, na conversão por tabela, **igual à nota de uma faixa** (`Validar`, [5.3](#53-recuperação-m9b)). Com as casas do perfil, arredondar depois do limite dá o mesmo que limitar a nota arredondada.
4. **Percentual e faixa do período limitado** (parecer do `guardiao-calculo`, item 9, e rodada 3) 🔧. Depende de a recuperação ter sido aplicada:
   - **aplicada e limitada ao teto** (`Aplicada && LimitadaAoTeto`, como no CT-M9-34b a): `Valor` é o percentual **combinado** (o que a conta deu), com a marca obrigatória. A faixa usada **não** é informada (`FaixaUsada` não é chamada, e o boletim traz `null` naquela posição de `faixasUsadas`), porque a faixa do combinado não é a da nota. A memória diz "a conta deu 79,0% (nota 3), limitada ao teto 2". Nenhum consumidor mostra o combinado sem a marca;
   - **limitada e não aplicada** (o aluno já estava acima do que o teto deixa, como nos CT-M9-20d c e 34 e): a nota é a original, `Valor` é o percentual **original** e a faixa usada **aparece**, a do original. A marca `LimitadaAoTeto` fica só para a memória ("a conta passou do teto e não superou a média");
   - **não limitada:** `Valor` é o combinado, se aplicada, ou o original, e a faixa aparece.
5. No modelo Brasil (0 a 10, proporcional), o resultado é igual à RN-13 escrita sobre as notas: (4,0 + 8,0) ÷ 2 = 6,0, e com 10,0 na recuperação, 7,0 limitado a 6,0. Na tabela de faixas, a média dos percentuais difere da média das notas, pela mesma razão da D-89, e o resultado pode virar de aprovado para reprovado (CT-M9-34b e 34c).

### 3.10 Exame final (M9b)

Itens de política do perfil, com ajuste por série (ADR-0017, 1b; [D-84](../../produto/decisoes-pendentes.md#d-84--nota-final-e-aprovação-depois-do-exame-final-) A, com C e D como opções; [D-97](../../produto/decisoes-pendentes.md#d-97--média-do-ano-no-exame-da-opção-c-) e [D-98](../../produto/decisoes-pendentes.md#d-98--opções-extras-da-recuperação-e-do-exame-no-m9b-) b e c). O bloco inteiro sobrepõe junto no ajuste por série:
- `exame_oportunidades`: 0 (sem exame; padrão e modelo Brasil) a 3;
- `exame_nota_final`: `nota_do_exame` (D-84 A, padrão), `media_com_exame` (D-84 C) ou `limitada_a_aprovacao` (D-84 D);
- `exame_nota_aprovacao`: a nota própria de aprovação no exame, opcional na `nota_do_exame` (D-98 c) e na `media_com_exame`; nula = a aprovação do ano. Na `limitada_a_aprovacao`, sempre nula;
- `exame_peso_media` e `exame_peso_exame`: inteiros de 1 a 10 🔧, padrão 1 e 1, diferentes de 1 e 1 só na `media_com_exame` (D-98 b).

| Regra | Detalhe |
| --- | --- |
| O que é | Um instrumento de tipo `exame`, da disciplina da turma, **sem período**, com `oportunidade` de 1 até o máximo do perfil, valor máximo e data depois do fim do último período. **Nenhuma validação limita a data ao fim do ano letivo nem ao ano civil**: o exame pode cair em fevereiro ou março do ano seguinte (Paraguai e Argentina). A única conferência é "depois do fim do último período" |
| Modalidades | Vale nas três, inclusive na disciplina avaliada só por objetivos (D-83 A): o exame é do ano, e não do método. A média do ano que ele corrige é a de [3.7](#37-média-do-período-e-média-final), de qualquer modalidade |
| Quem faz | Só o aluno com a disciplina **reprovada por nota** com todos os períodos fechados: média não nula, `Comparada < NotaAprovacao` (pela base da D-42, já com o ajuste da D-43) e reprovação permitida. Isso inclui quem também está abaixo da frequência mínima (D-84, sub-pergunta 1 A). O aluno aprovado por nota e reprovado **só** por frequência não faz o exame: o exame não corrige falta. Lançar para outro aluno: 422 `EXAME_NAO_APLICAVEL` |
| Oportunidades | Em ordem. A oportunidade *k* só vale para quem não foi aprovado nas anteriores; a ausência e a falta de lançamento contam como "não aprovado". A nota lançada numa oportunidade que o perfil deixou de ter (política reduzida depois) é ignorada |
| Quando | O lançamento exige **todos os períodos da disciplina fechados** (422 `PERIODOS_ABERTOS`). O exame só muda a nota final com todos os períodos da disciplina fechados |
| Nota do exame | `N(valor ÷ máximo)`: o percentual convertido pela etapa 2, na escala do perfil (PY-05, AR-05). A ausência não tem nota. O exame não aceita dispensa (400 `DADOS_INVALIDOS`) 🔧 |
| Aprovação e nota final | Pela forma do perfil, na tabela abaixo. A primeira oportunidade que aprova decide |
| Sem aprovação | Em todas as formas, a nota final continua a média (ou o ajuste da D-43), e as notas do exame aparecem ao lado (D-84 A; na `media_com_exame`, D-93 A, item 2) |
| Conselho de classe (M9c) | Depois do exame, o conselho de classe pode aprovar o aluno ([3.12b](#312b-aprovação-pelo-conselho-de-classe-m9c-d-96), [D-96](../../produto/decisoes-pendentes.md#d-96--aprovação-pelo-conselho-de-classe-)). O M9b só garante o espaço: o resultado do exame não fecha a linha, e a decisão do conselho entra depois dele, sem mudar nenhuma nota |
| Resultado | A disciplina aprovada no exame tem a situação `aprovado`, ou `reprovado_frequencia` com a frequência abaixo da mínima. Na `media_com_exame`, o aluno aprova com a nota própria, que pode ser menor que a aprovação do ano: por isso o resultado passa a respeitar a marca "aprovado no exame", e não só a comparação da nota final com a aprovação do ano ([5.4](#54-exame-final-m9b)) |
| Média original | Nunca é apagada: a média calculada e o ajuste ficam, e o boletim mostra "média 5,2 · exame 6,5 · aprovado no exame" |
| Frequência | O exame não corrige a frequência (D-84, sub-pergunta 1 A). Com a frequência total abaixo da mínima, o resultado é `reprovado_frequencia` (D-75 A), mesmo com o exame aprovado. A nota do exame aparece e fica guardada para o caso de a frequência ser revista, por exemplo com uma falta justificada lançada depois |
| Reabertura depois do exame | A reabertura não anula o exame (D-84, sub-pergunta 2 A). Enquanto houver período aberto na disciplina, o resultado é "em curso" e o exame não muda a nota final. Depois do novo fechamento, o exame volta a valer se o aluno continuar reprovado por nota. Se a média nova já aprovar, o exame deixa de contar, e as notas dele aparecem só na memória de cálculo. Na `media_com_exame`, a conta é refeita com a média nova |
| Promovido sem reprovação (D-60) | Exame não aplicável 🔧 |
| Ajuste da nota final (D-43) | É anterior ao último fechamento. O exame parte da nota final já ajustada 🔧 |
| Perfil que decide | O da linha anual (`PerfilDoResultadoAnual`): com o ano todo fechado, o instantâneo do último fechamento (contrato do M8, 4.7: "mudar a aprovação depois do ano encerrado não muda resultado nenhum") 🔧. A escola configura o exame **antes** de fechar o último período; depois, só reabrindo. A tela do perfil avisa ([10.5](#105-m9b-e-m9c)) |
| Fechamento do exame | Não há. A nota lançada pode ser corrigida, sempre com auditoria obrigatória ([8.1](#81-mínimo-obrigatório-adr-0018-item-3), [14.2](#142-riscos)) 🔧 |

| Forma (`exame_nota_final`) | Aprova quando | Nota final com a aprovação |
| --- | --- | --- |
| `nota_do_exame` (D-84 A, padrão) | A nota do exame alcança a nota própria (D-98 c) ou, sem ela, a aprovação do ano, pela base da D-42 | A nota do exame, e nunca abaixo da média (D-93 A): com a nota própria abaixo da aprovação do ano, um exame entre a nota própria e a média aprova, e a nota final continua a média (média 5,5, nota própria 4,0, exame 4,5: aprovado com 5,5). A média e o exame entram pelo mesmo critério da `media_com_exame` |
| `media_com_exame` (D-84 C) | A conta `(p_m × média + p_e × exame) ÷ (p_m + p_e)`, com os pesos do perfil (padrão 1 e 1, D-98 b), alcança a nota própria ou, sem ela, a aprovação do ano, pela base da D-42. A média é o ajuste, se vale; senão, a média do ano pelo **critério da média anual do perfil** (D-97): com `nota_exata`, a fração exata da média e a nota exata do exame; com `nota_arredondada`, a média exibida e a nota exibida do exame. A conta é arredondada uma vez, no fim (regra 4). Cada oportunidade faz a conta com a média do ano, e não com o exame anterior 🔧 | A conta, e nunca abaixo da média (D-93 A): se a conta ficar abaixo da média, o aluno aprova e a nota final continua a média |
| `limitada_a_aprovacao` (D-84 D) | A nota do exame alcança a aprovação do ano, pela base da D-42 (sem nota própria) | A nota de aprovação do ano |

Exemplos:
- D-84 (aprovação 6,0, média 5,2, exame 6,5): `nota_do_exame` aprova com **6,5**; `media_com_exame` com nota própria 5,0 aprova com (5,2 + 6,5) ÷ 2 = 5,85 → **5,9**; `limitada_a_aprovacao` aprova com **6,0**.
- D-97 (média exibida 5,2, exata 5,15, exame 6,5, nota própria 5,0): com `nota_exata`, (5,15 + 6,5) ÷ 2 = 5,825 → **5,8**; com `nota_arredondada`, (5,2 + 6,5) ÷ 2 = 5,85 → **5,9**.
- D-98 b (média 3,5, exame 6,5, nota própria 5,0): pesos 1 e 1, (3,5 + 6,5) ÷ 2 = **5,0**, aprovado; pesos 6 e 4, (3,5 × 6 + 6,5 × 4) ÷ 10 = 4,7, reprovado, e a nota final continua 3,5.
- D-98 c (uma casa; média 2,0, exame 5,0, nota própria 4,0): `nota_do_exame` aprova com **5,0**; `media_com_exame` dá (2,0 + 5,0) ÷ 2 = 3,5, reprovado. É a regra documentada da Província de Buenos Aires até 2024 (CT-M9-26).

### 3.11 Promovido com pendência (M9c, D-44)

Item de política `pendencia` do perfil, com ajuste por série:

| Valor | Efeito |
| --- | --- |
| `nao_permitir` (padrão; modelo Brasil) | Como hoje |
| `registrar` | No resultado **geral** do aluno: se, depois dos exames, ele está reprovado **por nota** em 1 até `pendencia_maximo` disciplinas e **não** está reprovado por frequência, o resultado é **"promovido com pendência em <disciplinas>"** (situação nova `promovido_com_pendencia`). Cada disciplina pendente continua `reprovado_nota`, com a marca `pendente` |
| `acompanhar` (D-44 C) | **Fora do M9.** Exige reconhecer o aluno no ano seguinte, que a Fase 1 não tem (o aluno pertence a uma turma de um ano; a rematrícula é da Fase 2 do roadmap). Ver [D-85](#15-perguntas-ao-responsável) |

Provisórios da D-85: `pendencia_maximo` padrão 2 🔧 (configurável de 1 a 5); reprovado por frequência não fica com pendência.

### 3.12 Informe descritivo (M9c, D-45)

| Regra | Detalhe |
| --- | --- |
| Perfil | `informe_momento`: `desligado` (padrão; modelo Brasil), `periodo` ou `fim_do_ano`; `informe_obrigatorio` (booleano). Ajuste por série (D-45) |
| Unidade | Um texto por aluno × disciplina × período (ou × ano, no `fim_do_ano`), provisório da [D-86](#15-perguntas-ao-responsável) |
| Quem escreve | Quem pode lançar avaliação na disciplina (o professor da disciplina ou o regente, D-45) |
| Tamanho | De 1 a 2.000 caracteres, sem só espaços 🔧 |
| Obrigatório | Com `informe_obrigatorio`, o fechamento do período (ou do último período, no `fim_do_ano`) exige um informe para cada aluno ativo: 422 `INFORME_PENDENTE`, com a lista |
| Período fechado | O informe congela com o período: alterar → 422 `PERIODO_FECHADO` 🔧 |
| Boletim | Sai no boletim impresso, abaixo da disciplina. Na tela do boletim e no quadro, segue a regra da justificativa do ajuste (D-65 B, D-68 B): o professor de outra disciplina recebe `null` (provisório da D-86) |
| Cálculo | Nenhum. Não entra no pacote `calculo` |
| LGPD | Orientação sob o campo: "Descreva só o percurso pedagógico. Não registre diagnóstico, saúde, comportamento nem situação familiar." (a mesma do ajuste, M8 10.9) |

### 3.12b Aprovação pelo conselho de classe (M9c, D-96)

Decidido pelo responsável em 2026-11-20 ([D-96](../../produto/decisoes-pendentes.md#d-96--aprovação-pelo-conselho-de-classe-)): entra no **M9c**.

| Regra | Detalhe |
| --- | --- |
| O que é | Uma decisão registrada por aluno × disciplina, que dá à disciplina a situação própria **`aprovado_conselho`** ("aprovado pelo conselho de classe") |
| Quando | Depois do exame: com todos os períodos da disciplina fechados e, se o perfil tem exame, depois dele. É o último passo da linha anual, depois do exame e antes do resultado ([5.6](#56-linha-anual)) |
| Justificativa e auditoria | Justificativa obrigatória; a decisão entra no mínimo obrigatório da auditoria (ADR-0018), como o ajuste da nota final |
| Nota | **Nenhuma nota muda.** A nota calculada, o ajuste e o exame ficam como estão. É um fato registrado ao lado do cálculo, como o ajuste (regra 1) |
| Boletim | "5,2 · exame 5,5 · aprovado pelo conselho de classe" |
| A detalhar na T24 | Quem registra (coordenação, administração ou o professor); se vale para o reprovado por frequência; se cabe sem exame no perfil; se é opção do perfil ou sempre disponível; a relação com o promovido com pendência (3.11). São perguntas de produto, a registrar na T24 com exemplo, se a D-96 não as responder |

**O que o M9b garante** 🔧: nenhuma regra do exame impede essa situação depois. `AplicarExame` só muda `Final`, `Comparada` e `Exame` da `NotaFinal`; ele não grava nada nem fecha a linha. O resultado continua sendo decidido por último, em `CalcResultado`, que no M9c recebe a decisão do conselho em `ExtrasDaLinha`.

### 3.13 Itens estruturais e de política

| Item | Sub-marco | Tipo | Observação |
| --- | --- | --- | --- |
| `modalidades.padrao` | M9a | **Estrutural** | Mudaria a modalidade de todos os períodos sem linha, já lançados (ADR-0017, item 6: "modalidades") |
| `modalidades.permitidas` | M9a | Acrescentar: livre. Retirar: só sem uso 🔧 | Retirar uma em uso → 422 `MODALIDADE_EM_USO` |
| `modalidades.pesosMista` (pesos padrão da mista) | M9a | Política 🔧 | Valem nos períodos abertos sem linha própria com a padrão `mista` e como sugestão da tela; o fechado usa os pesos congelados. Sem ajuste por série neste marco. A skill `perfil-regional` passa a listá-los como política ([seção 16](#16-documentos-a-atualizar-na-entrega)) |
| Modalidade de um período (vínculo) | M9a | Livre só sem lançamento | Não é item do perfil ([3.1](#31-modalidade-por-vínculo--período-adr-0020-itens-2-e-3)) |
| Pesos da mista (vínculo × período) | M9a | Livres com o período aberto | Auditados |
| Peso, valor máximo e política de ausência do instrumento | M9a | Livres com o período aberto | Auditados; o valor máximo não desce abaixo de uma nota lançada |
| Bloco `recuperacao`: forma, teto, pesos e elegibilidade | M9b | Política, o bloco junto | ADR-0017, item 6, que lista a recuperação entre os itens de política. O teto só na `substitutiva` e na `media`; os pesos diferentes de 1 e 1 só na `media`; `abaixo_da_aprovacao` só com uma forma diferente de `nenhuma`. Vale para os períodos abertos; os fechados usam a fração congelada e o instantâneo |
| Bloco `exame`: oportunidades, forma da nota final, nota própria e pesos | M9b | Política, o bloco junto | A nota própria na `nota_do_exame` e na `media_com_exame`; os pesos diferentes de 1 e 1 só na `media_com_exame`. Vale para o resultado do ano; com o ano todo fechado, o instantâneo do último fechamento de cada linha decide ([6.2](#62-servicoapuracao)) |
| `pendencia.modo`, `pendencia.maximo` | M9c | Política 🔧 | Regra de resultado, como `permiteReprovacao` (contrato do M8, 6.2) |
| `informe.momento`, `informe.obrigatorio` | M9c | Política 🔧 | Não muda nenhuma nota |

**Por que os itens do M9b são de política, e não estruturais** (ADR-0017, item 6) 🔧:
1. **Não reinterpretam nada do que foi lançado.** Os estruturais (escala, conversão, períodos, modalidade padrão, média final) mudariam o sentido de um `A`, de uma nota sobre o máximo ou da média do ano já entregue. A recuperação e o exame agem **depois** da etapa 1, sobre percentuais e notas já calculados, como a nota de aprovação.
2. **O período fechado não muda.** Ele leva a fração da recuperação e o instantâneo com o bloco da recuperação. Mudar a política muda só os períodos abertos e, no exame, o resultado do ano antes do último fechamento, como a nota de aprovação (contrato do M8, 4.7).
3. **A validação depende só de itens estruturais já travados.** O teto e a nota própria do exame são conferidos contra a escala, as casas e a tabela, que não mudam depois do primeiro lançamento. Assim, uma política válida nunca fica inválida no meio do ano.
4. **A ADR-0017 já os classifica assim:** o item 6 põe a "recuperação" entre os itens de política, e a ADR-0020 (item 7) separa recuperação e exame em dois itens, ambos de política. As opções da D-82, da D-84, da D-95 e da D-98 são valores desses itens, e não itens de outra natureza.

### 3.14 O que não muda

- Os casos e o comportamento do modelo Brasil por objetivos: sem linha em `modalidade_periodo`, a modalidade é `objetivos` e a linha anual é a do M8b.
- A frequência (M8b), o ajuste da nota final (M8), o conceito, a média final e o resultado por disciplina.
- O boletim HTML de uma turma sem nenhum período por notas: igual, linha a linha.

---

## 4. Modelo de dados e migrações `000019` a `000021`

Skill `nova-migracao-sql`. Consultas parametrizadas (regra 8). Confira `migracoes/` antes de numerar: outro trabalho pode correr no mesmo branch. Cada migração só tem o que o seu sub-marco usa (contrato do M8, seção 2).

### 4.1 `000019_avaliacao_por_notas` (M9a)

#### `modalidade_periodo` (nova)

| Coluna | Tipo | Nulo | Restrição |
| --- | --- | --- | --- |
| `id` | `uuid` PK | não | `gen_random_uuid()`. É o `entidade_id` da auditoria 🔧 |
| `turma_disciplina_id` | `uuid` FK `turma_disciplina` | não | `UNIQUE (turma_disciplina_id, periodo_id)` |
| `periodo_id` | `uuid` FK `periodo` | não | — |
| `modalidade` | `modalidade_avaliacao` (enum do M1, reaproveitado) | não | — |
| `peso_objetivos` | `numeric(3,2)` | sim | `(modalidade = 'mista') = (peso_objetivos IS NOT NULL)`; `> 0 AND < 1` |
| `peso_notas` | `numeric(3,2)` | sim | idem; `peso_objetivos + peso_notas = 1` |
| `alterado_por` | `uuid` FK `usuario` | não | — |
| `alterado_em` | `timestamptz` | não | — |

O serviço confere que o período é do ano da turma.

#### `instrumento` (nova)

| Coluna | Tipo | Nulo | Restrição |
| --- | --- | --- | --- |
| `id` | `uuid` PK | não | — |
| `turma_disciplina_id` | `uuid` FK | não | Índice `ix_instrumento_vinculo (turma_disciplina_id, periodo_id) WHERE ativo` |
| `periodo_id` | `uuid` FK `periodo` | não (M9a) | No M9b passa a anulável, só para o exame |
| `tipo` | `varchar(20)` | não | M9a: `CHECK IN ('prova','trabalho','seminario','participacao','projeto','outro')` |
| `referencia` | `varchar(20)` | sim | — |
| `descricao` | `varchar(500)` | não | `char_length(btrim(descricao)) > 0` |
| `peso` | `numeric(3,1)` | não (M9a) | `BETWEEN 0.1 AND 10.0` |
| `valor_maximo` | `numeric(6,2)` | não | `> 0 AND <= 1000` |
| `data` | `date` | não | Dentro do período: o serviço confere |
| `politica_ausencia` | `varchar(4)` | não | `CHECK IN ('zero','fora')` |
| `ativo` | `boolean` | não | `true` |
| `criado_por`, `criado_em` | `uuid` FK, `timestamptz` | não | — |
| `atualizado_por`, `atualizado_em` | `uuid` FK, `timestamptz` | sim | — |

#### `nota_lancada` (nova)

| Coluna | Tipo | Nulo | Restrição |
| --- | --- | --- | --- |
| `id` | `uuid` PK | não | — |
| `instrumento_id` | `uuid` FK | não | `UNIQUE (instrumento_id, aluno_id)` (RN-10, por analogia com a avaliação) |
| `aluno_id` | `uuid` FK | não | Índice `ix_nota_lancada_aluno` |
| `valor` | `numeric(6,2)` | sim | `>= 0` |
| `ausente` | `boolean` | não | — |
| `dispensado` | `boolean` | não | Padrão `false`. `CHECK ((valor IS NOT NULL)::int + ausente::int + dispensado::int = 1)`: exatamente uma situação, nota, ausência ou dispensa (provisório da sub-pergunta da D-88) |
| `lancado_por`, `lancado_em` | `uuid` FK, `timestamptz` | não | — |

- **Valor até o máximo:** o serviço confere, com a linha do instrumento lida com `FOR SHARE` no lançamento e `FOR UPDATE` na mudança do máximo 🔧. Um gatilho defensivo (`tg_nota_ate_o_maximo`) recusa `valor > instrumento.valor_maximo` no `INSERT`/`UPDATE` de `nota_lancada` e a redução do máximo abaixo de uma nota existente.
- **Limpar** uma célula apaga a linha; o valor anterior fica na auditoria (como voltar a `NAV`) 🔧.
- **Sem `observacao`** 🔧: a especificação a lista, mas nenhum requisito a usa, e texto livre sobre o aluno em cada célula é risco de LGPD sem uso presente (contrato do M8, seção 2). Entra se a escola pedir.

#### `turma_disciplina` (alterada)

Saem `modalidade`, `peso_objetivos`, `peso_notas` e `ck_pesos` (ADR-0020, item 2). Nenhum código de `internal/` nem de `web/src` as lê (só um comentário em `calculo/nota.go`), e os `INSERT` dos testes e de `repositorio/turmas.go` não as citam. **Mas o extrator da planilha as escreve:** `ferramentas/extrator/carregar.go:432` faz `INSERT INTO turma_disciplina (id, turma_id, disciplina_id, modalidade) VALUES (…, 'objetivos')`. Depois da `000019`, a carga falharia com "column does not exist", e essa carga é o caminho crítico do M6 (H-602/603).

- **Na T2, junto com a migração:** tirar `modalidade` do `INSERT` do extrator (o valor `'objetivos'` passa a vir do padrão do perfil) e rodar `go test ./ferramentas/extrator/...` com `ALCANCE_BANCO_TESTE_URL` (`carga_test.go` e `carga_perfil_test.go` usam o banco).
- **Atenção:** `make test-go` não pega essa quebra. `PACOTES_GO` (`Makefile`) e `$pacotes` (`scripts/tarefas.ps1`) são `./cmd/... ./internal/... ./migracoes/...`, sem `ferramentas/`. A validação de cada sub-marco do M9 roda também os pacotes Go de `ferramentas/` (P1). Incluí-los em `PACOTES_GO` e em `$pacotes`, com os caminhos explícitos (`./ferramentas/extrator/... ./ferramentas/demo/... ./ferramentas/equivalencia/...`, nunca `./ferramentas/...`, que varre o `node_modules` de `ferramentas/telas`), é recomendado 🔧 e cabe na T2.

#### `perfil_avaliacao` (alterada)

| Coluna | Tipo | Padrão | Restrição |
| --- | --- | --- | --- |
| `modalidades` | `modalidade_avaliacao[]` | `'{objetivos,notas,mista}'` | `cardinality(modalidades) >= 1`; sem repetição (serviço) |
| `modalidade_padrao` | `modalidade_avaliacao` | `'objetivos'` | `modalidade_padrao = ANY (modalidades)` |
| `mista_peso_objetivos` | `numeric(3,2)` | `0.50` | `> 0 AND < 1` |
| `mista_peso_notas` | `numeric(3,2)` | `0.50` | `> 0 AND < 1`; `mista_peso_objetivos + mista_peso_notas = 1` |

#### `nota_fechada` (alterada)

| Coluna | Tipo | Nulo | Restrição |
| --- | --- | --- | --- |
| `modalidade` | `modalidade_avaliacao` | não | Padrão `'objetivos'` (preenche as linhas existentes) |
| `peso_objetivos`, `peso_notas` | `numeric(3,2)` | sim | Só na mista, como em `modalidade_periodo` |
| `notas_numerador` | `numeric` (sem precisão) | sim | Fração exata de `P_notas`, reduzida. `>= 0`; `CHECK (notas_numerador = trunc(notas_numerador))` (inteiro) |
| `notas_denominador` | `numeric` (sem precisão) | sim | `> 0`; `CHECK (notas_denominador = trunc(notas_denominador))`; os dois nulos juntos; `numerador <= denominador` |
| `instrumentos_avaliados` | `integer` | não | Padrão 0; `>= 0` |

Restrições da tabela (novas):
- `CHECK ((notas_numerador IS NULL) = (instrumentos_avaliados = 0))`: a fração existe se e só se algum instrumento foi avaliado. Assim, a composição reduzida congelada fica coerente (mista sem parcela de notas → fração nula e zero instrumentos).
- `CHECK (modalidade <> 'objetivos' OR notas_numerador IS NULL)`: o período por objetivos não tem fração de notas.

- As contagens de objetivos (`atingidos`, `avaliados`, `cadastrados`) continuam `NOT NULL`: zero na modalidade `notas` 🔧.
- **Por que numerador e denominador** 🔧: o percentual por notas é uma fração (`8/10 × 2 + 45/100 × 2 …`), que um `numeric` com casas fixas trunca (o defeito corrigido pela D-63). Duas colunas inteiras guardam o `big.Rat` reduzido sem perda.
- **Por que `numeric` sem precisão** 🔧: o denominador cresce com o mmc dos máximos, que se comporta como um produto. O `guardiao-calculo` mediu 37 dígitos com 12 instrumentos de máximos primos inteiros até 1000 (997, 991, 983, …) e **61 dígitos** com 12 máximos de 2 casas cujos centésimos são primos perto de 100.000. Os dois casos são válidos pelo contrato (máximo até 1000, 2 casas, sem limite de instrumentos), e um `numeric(40,0)` estouraria no `INSERT`, impedindo o período de fechar. O `numeric` sem precisão do PostgreSQL guarda até 131.072 dígitos antes da vírgula, e o `CHECK` de `trunc` garante o inteiro. Limitar a quantidade de instrumentos foi descartado: seria regra de produto sem pedido.
- A tabela continua de somente inserção por convenção (a reabertura grava um fechamento novo).

#### Ordem do `up` e `down`

`up`: criar `modalidade_periodo`, `instrumento`, `nota_lancada` (com o gatilho); alterar `perfil_avaliacao` (as linhas existentes recebem o padrão, inclusive os pesos 0,5 / 0,5); alterar `nota_fechada` (as linhas existentes ficam `objetivos`, sem fração e com zero instrumentos, o que satisfaz os `CHECK` novos); remover as colunas de `turma_disciplina`. O ajuste do extrator entra no mesmo commit ([acima](#turma_disciplina-alterada)).

`down`: falha com `RAISE EXCEPTION` e mensagem clara se existe instrumento, nota lançada, linha de `modalidade_periodo` diferente de `objetivos`, perfil com padrão diferente de `objetivos` ou com pesos padrão da mista diferentes de 0,5 / 0,5, ou `nota_fechada` com modalidade diferente de `objetivos`, em vez de perder dado (padrão do M8). Senão, desfaz tudo e recria as colunas de `turma_disciplina` com o `CHECK (modalidade = 'objetivos')` do M1.

**Instantâneo do perfil:** continua no **formato 1** 🔧. A modalidade e os pesos congelam em `nota_fechada`, e `modalidades`, `modalidade_padrao` e os pesos padrão da mista não entram no cálculo de um período fechado.

### 4.2 `000020_recuperacao_e_exame` (M9b)

| Tabela | Mudança |
| --- | --- |
| `perfil_avaliacao`, bloco da recuperação | `recuperacao_periodo varchar(12) NOT NULL DEFAULT 'nenhuma' CHECK IN ('nenhuma','substitutiva','paralela','media')`; `recuperacao_teto numeric(5,2)` anulável, com `CHECK (recuperacao_teto IS NULL OR recuperacao_periodo IN ('substitutiva','media'))`; `recuperacao_peso_periodo` e `recuperacao_peso_recuperacao smallint NOT NULL DEFAULT 1 CHECK BETWEEN 1 AND 10`, com `CHECK (recuperacao_periodo = 'media' OR (recuperacao_peso_periodo = 1 AND recuperacao_peso_recuperacao = 1))`; `recuperacao_elegibilidade varchar(20) NOT NULL DEFAULT 'todos' CHECK IN ('todos','abaixo_da_aprovacao')`, com `CHECK (recuperacao_periodo <> 'nenhuma' OR recuperacao_elegibilidade = 'todos')` 🔧 |
| `perfil_avaliacao`, bloco do exame | `exame_oportunidades smallint NOT NULL DEFAULT 0 CHECK BETWEEN 0 AND 3`; `exame_nota_final varchar(20) NOT NULL DEFAULT 'nota_do_exame' CHECK IN ('nota_do_exame','media_com_exame','limitada_a_aprovacao')`; `exame_nota_aprovacao numeric(5,2)` anulável, com `CHECK (exame_nota_aprovacao IS NULL OR exame_nota_final <> 'limitada_a_aprovacao')`; `exame_peso_media` e `exame_peso_exame smallint NOT NULL DEFAULT 1 CHECK BETWEEN 1 AND 10`, com `CHECK (exame_nota_final = 'media_com_exame' OR (exame_peso_media = 1 AND exame_peso_exame = 1))` 🔧 |
| `perfil_avaliacao`, escala | O teto e a nota própria ficam dentro da escala, como `ck_perfil_aprovacao` (`CHECK (recuperacao_teto BETWEEN escala_minima AND escala_maxima)` e o mesmo para `exame_nota_aprovacao`). As casas do perfil e, na tabela, o teto igual à nota de uma faixa ficam com o `Validar` ([5.3](#53-recuperação-m9b)), como as faixas do M8 |
| `perfil_avaliacao_serie` | As mesmas dez colunas, anuláveis. **Cada bloco sobrepõe inteiro** (parecer do `guardiao-calculo`, item 10) 🔧: `CHECK (num_nulls(recuperacao_periodo, recuperacao_peso_periodo, recuperacao_peso_recuperacao, recuperacao_elegibilidade) IN (0, 4))` e `CHECK (recuperacao_teto IS NULL OR recuperacao_periodo IS NOT NULL)`; o mesmo para o exame, com `exame_oportunidades`, `exame_nota_final`, `exame_peso_media` e `exame_peso_exame`, e a nota própria anulável dentro do bloco. Bloco todo nulo = herda o do ano; bloco preenchido com o teto (ou a nota própria) nulo = **sem** teto (ou com a aprovação do ano), e não "herda o teto". Os `CHECK` de coerência do perfil valem também na série, com o bloco preenchido. A restrição "ao menos um item preenchido" passa a contar os dois blocos. A escala e a tabela não estão na série: o `Validar` roda sobre o perfil efetivo de **cada** ajuste por série ([5.3](#53-recuperação-m9b)) |
| `instrumento` | `tipo` aceita `recuperacao` e `exame`; `periodo_id` anulável com `CHECK ((tipo = 'exame') = (periodo_id IS NULL))`; `peso` anulável com `CHECK ((tipo = 'exame') = (peso IS NULL))`; `oportunidade smallint` com `CHECK ((tipo = 'exame') = (oportunidade IS NOT NULL))` e `BETWEEN 1 AND 3`; `UNIQUE (turma_disciplina_id, oportunidade) WHERE tipo = 'exame' AND ativo` 🔧; `CHECK (tipo NOT IN ('recuperacao','exame') OR politica_ausencia = 'fora')` (D-82, sub-pergunta 2 A) |
| `nota_fechada` | `recuperacao_numerador`, `recuperacao_denominador` `numeric` sem precisão, anuláveis, com as mesmas restrições da fração das notas (inteiros por `CHECK` de `trunc`, nulos juntos, `0 <= numerador <= denominador`); `CHECK (recuperacao_numerador IS NULL OR modalidade <> 'objetivos')` (D-94 A). É a fração da melhor recuperação do aluno (`P_rec`), gravada nas formas `substitutiva` e `media` do perfil do fechamento, e nula sem nota de recuperação ou com o aluno fora da elegibilidade (D-95). Nessas duas formas, `notas_numerador` e `notas_denominador` guardam `P_notas` **sem** a recuperação; na `paralela`, **com** ela (só se o aluno pode fazê-la). A forma do instantâneo diz como ler as duas frações, e o serviço garante a coerência 🔧 |

- **O exame não tem coluna nova em `nota_fechada`** 🔧: ele não tem fechamento, e a nota final depois do exame é derivada a cada leitura, das notas lançadas e do instantâneo (regra 1, ADR-0002).
- **Por que o teto e a nota própria em `numeric(5,2)`**: o mesmo tipo da nota de aprovação, que cobre a escala até 100 com 2 casas (contrato do M8).

**Instantâneo, formato 2** 🔧: o formato 1 mais `"recuperacaoPeriodo"`, `"recuperacaoTeto"` (texto decimal ou `null`), `"recuperacaoPesoPeriodo"`, `"recuperacaoPesoRecuperacao"`, `"recuperacaoElegibilidade"`, `"exameOportunidades"`, `"exameNotaFinal"`, `"exameNotaAprovacao"` (texto decimal ou `null`), `"examePesoMedia"` e `"examePesoExame"`.
- **`CodificarInstantaneo` grava o formato 1 quando todos os itens do M9b estão no padrão** (`nenhuma`, sem teto, pesos 1 e 1, `todos`, 0 oportunidades, `nota_do_exame`, sem nota própria, pesos 1 e 1; o peso 0 conta como 1, por `calculo.PesoEfetivo`, e o formato 2 grava sempre `PesoEfetivo`, nunca 0), e o formato 2 só quando algum difere (parecer do `guardiao-calculo`, item 12). Assim, o instantâneo do modelo Brasil continua byte a byte o mesmo, e nenhum teste nem a equivalência mudam.
- `DecodificarInstantaneo` lê os formatos 1 e 2; o 1 vale com todos os itens do M9b no padrão, que é o comportamento de todo fechamento anterior. `TestInstantaneoFormato1LidoComoSemRecuperacao` e `TestInstantaneoBrasilContinuaFormato1`.
- O caso do M8 "formato desconhecido" (`perfil_test.go:519`, que hoje usa `"formato":2`) passa a usar `"formato":99`, porque o 2 deixa de ser desconhecido. É a **única troca de literal de teste existente** permitida no M9b, além da forma da chamada de `CalcLinhaAnual` (P1).

`down`: recusa, com `RAISE EXCEPTION` e mensagem clara, se houver:
- instrumento de tipo `recuperacao` ou `exame`;
- perfil com qualquer item do M9b fora do padrão;
- ajuste por série com **qualquer** das colunas novas preenchida (parecer do `guardiao-calculo`, item 13 b);
- fração de recuperação congelada;
- fechamento com instantâneo no **formato 2** (item 13 a), que o código anterior não sabe ler.

### 4.3 `000021_pendencia_e_informe` (M9c)

| Tabela | Mudança |
| --- | --- |
| `perfil_avaliacao` | `pendencia varchar(12) NOT NULL DEFAULT 'nao_permitir' CHECK IN ('nao_permitir','registrar')`; `pendencia_maximo smallint` com `(pendencia = 'registrar') = (pendencia_maximo IS NOT NULL)` e `BETWEEN 1 AND 5`; `informe_momento varchar(10) NOT NULL DEFAULT 'desligado' CHECK IN ('desligado','periodo','fim_do_ano')`; `informe_obrigatorio boolean NOT NULL DEFAULT false` (só `true` com o informe ligado) |
| `perfil_avaliacao_serie` | Os mesmos quatro, anuláveis |
| `informe_descritivo` (nova) | `id` PK; `aluno_id` FK; `turma_disciplina_id` FK; `periodo_id` FK anulável (nulo = fim do ano); `texto varchar(2000)` com `btrim` não vazio; `escrito_por`, `escrito_em`. `UNIQUE (aluno_id, turma_disciplina_id, periodo_id) NULLS NOT DISTINCT` (PostgreSQL 16). A forma depende da D-86 |
| `decisao_conselho` (nova, D-96) | `id` PK; `turma_disciplina_id` FK; `aluno_id` FK; `situacao varchar(20) NOT NULL CHECK IN ('aprovado_conselho')`; `justificativa` de 1 a 500 caracteres, com `btrim` não vazio (como `nota_final_ajuste`); `registrado_por`, `registrado_em`. `UNIQUE (turma_disciplina_id, aluno_id)`. Desfazer a decisão apaga a linha, com o valor anterior na auditoria. Sem nota: a decisão não grava nenhum número (3.12b). Colunas a mais dependem das perguntas da T24 |

**Instantâneo, formato 3** 🔧: o 2 mais `"pendencia"` e `"pendenciaMaximo"` (que decidem o resultado geral). O informe não entra: não muda nota nem resultado. O decodificador lê 1 a 3 (os anteriores valem como `nao_permitir`).

---

## 5. Cálculo (pacote `calculo`)

O pacote continua **puro**, sem banco e sem `dominio`. Assinaturas ilustrativas; os nomes e as regras são o contrato. Testes primeiro (skill `regras-de-calculo`), 100% de cobertura.

### 5.1 Tipos novos (M9a)

```go
type Modalidade string // "objetivos" | "notas" | "mista"; "" vale "objetivos" (compatível com o M8)

type PoliticaAusencia string // "zero" | "fora"

// Composicao é a modalidade efetiva de um período e os pesos da mista.
type Composicao struct {
    Modalidade               Modalidade
    PesoObjetivos, PesoNotas decimal.Decimal // só na mista; somam 1
}

// Lancamento é a situação de um aluno num instrumento.
type Lancamento struct {
    Valor      *decimal.Decimal // nil sem nota
    Ausente    bool
    Dispensado bool             // provisório da sub-pergunta da D-88; fora dos dois somatórios
    // Valor == nil && !Ausente && !Dispensado: pendente
}

// Instrumento é um instrumento ativo do período com o lançamento de UM aluno.
type Instrumento struct {
    Peso        decimal.Decimal
    ValorMaximo decimal.Decimal
    Ausencia    PoliticaAusencia
    Aplicado    bool // algum aluno tem nota (valor) neste instrumento; falso → fora do cálculo de todos (3.3)
    Recuperacao bool // tipo recuperacao (M9b); falso no M9a
    Lancamento  Lancamento
}

// PercentualNotas é a etapa 1 por notas (RN-11).
type PercentualNotas struct {
    Valor                                       *big.Rat // nil sem instrumento que entra; fração exata
    Avaliados, Ausentes, Dispensados, Pendentes int      // Ausentes: com política fora (os com zero contam em Avaliados); só instrumentos aplicados
}

// Casas fixas de exibição e de lançamento 🔧. Não são nota na escala do perfil (essa usa
// as casas do perfil); ficam nomeadas para a busca de "nunca fixo" da skill perfil-regional.
const (
    CasasNotaLancada       = 2 // valor digitado num instrumento (RF-NOT-06)
    CasasMediaInstrumento  = 1 // média da turma num instrumento, na escala do instrumento
    CasasPercentualExibido = 1 // percentual em pontos (62,0%) na memória de cálculo
)

// PercentualPeriodo é o percentual composto do período.
type PercentualPeriodo struct {
    Composicao Composicao
    Objetivos  Percentual      // o de hoje (contagens)
    Notas      PercentualNotas
    Valor      *big.Rat        // o percentual do período; nil = "—"
    Reduzida   bool            // mista com uma parcela nula (RN-12)
    // M9b: nil com a forma nenhuma ou paralela; senão, a etapa da recuperação (5.3).
    // Valor passa a ser o percentual que produziu a nota: o combinado, se a recuperação
    // foi aplicada; senão, o original (inclusive quando a conta passou do teto e não foi
    // aplicada). A faixa usada é omitida só com Aplicada && LimitadaAoTeto (3.9, item 4).
    Recuperacao *ResultadoRecuperacao
}
```

### 5.2 Funções novas (M9a)

```go
// ValidarLancamento confere um valor contra o instrumento, nesta ordem:
// ErrNotaNegativa, ErrNotaCasas (mais de CasasNotaLancada casas), ErrNotaAcimaDoMaximo.
func ValidarLancamento(valor, maximo decimal.Decimal) error

// PercentualInstrumentos é a RN-11 sobre um aluno: Σ(v/max × p) ÷ Σp, em fração exata,
// sobre os instrumentos aplicados com nota do aluno e os aplicados em que ele está ausente
// com política zero (v = 0). Pendentes, dispensados, ausentes com política fora e todo
// instrumento não aplicado ficam fora dos dois somatórios. Os de recuperação seguem
// a política do perfil (M9b); no M9a não existem.
func PercentualInstrumentos(is []Instrumento, p PerfilEfetivo) PercentualNotas

// ComporPercentual junta as parcelas pela composição: objetivos → obj.Valor; notas →
// notas.Valor; mista → (obj × w_obj + notas × w_notas) ÷ (w_obj + w_notas), ou a parcela
// não nula sozinha (Reduzida), ou nil. Provisório da D-89: combina percentuais.
func ComporPercentual(c Composicao, obj Percentual, notas PercentualNotas) PercentualPeriodo

// NotaDoPeriodoComposta é a etapa 1 mais a etapa 2 para qualquer modalidade.
// Com Composicao objetivos, é exatamente NotaDoPeriodo(objetivos, p).
func NotaDoPeriodoComposta(c Composicao, objetivos []EstadoObjetivo, is []Instrumento, p PerfilEfetivo) (PercentualPeriodo, *Nota)

// NotaDaParcela converte uma parcela sozinha na escala (para a tela da mista mostrar
// "objetivos 7,0 · notas 6,2"); nil com a parcela nula.
func NotaDaParcela(percentual *big.Rat, p PerfilEfetivo) *Nota

// PercentualExibido arredonda um percentual a CasasPercentualExibido casa em pontos
// percentuais, meia unidade para cima (62,0%), para a memória de cálculo. Só exibição.
func PercentualExibido(r *big.Rat) decimal.Decimal

// MediaDoInstrumento é a média da turma num instrumento, na escala do próprio
// instrumento, com CasasMediaInstrumento casa 🔧, sobre os alunos com nota (ausentes,
// dispensados e pendentes fora; o chamador passa só os alunos ativos). nil sem nota.
func MediaDoInstrumento(ls []Lancamento) (media *decimal.Decimal, lancados, ausentes, dispensados, pendentes int)

// FracaoCongelada converte a fração exata em (numerador, denominador) inteiros e
// reduzidos, para nota_fechada; a volta é big.Rat.SetFrac, na apuração.
func FracaoCongelada(r *big.Rat) (num, den *big.Int)
```

- `ErrNotaNegativa`, `ErrNotaCasas` e `ErrNotaAcimaDoMaximo` são erros do pacote; o serviço os traduz em `DADOS_INVALIDOS` (400, negativa e casas) e `NOTA_ACIMA_DO_MAXIMO` (422).
- `NotaDoPeriodo` (M8) continua existindo e passa a ser `NotaDoPeriodoComposta` com `objetivos`, sem mudar o resultado.

### 5.3 Recuperação (M9b)

```go
type FormaRecuperacao string

const (
    RecuperacaoNenhuma      FormaRecuperacao = "nenhuma" // padrão; "" vale nenhuma (compatível com o M8 e o M9a)
    RecuperacaoSubstitutiva FormaRecuperacao = "substitutiva"
    RecuperacaoParalela     FormaRecuperacao = "paralela"
    RecuperacaoMedia        FormaRecuperacao = "media" // D-82 "média aritmética" (1 e 1) e "média com teto" (1 e 1, com teto)
)

type ElegibilidadeRecuperacao string

const (
    RecuperacaoTodos              ElegibilidadeRecuperacao = "todos" // padrão; "" vale todos
    RecuperacaoAbaixoDaAprovacao  ElegibilidadeRecuperacao = "abaixo_da_aprovacao"
)

// PerfilEfetivo ganha (M9b), com "" valendo o padrão em todos os códigos:
//   Recuperacao               FormaRecuperacao
//   TetoRecuperacao           *decimal.Decimal // opcional; só com substitutiva e media
//   PesoPeriodoRecuperacao    int              // 1 a 10; padrão 1 (0 vale 1: o perfil montado à mão no M8)
//   PesoRecuperacao           int              // 1 a 10; padrão 1
//   ElegibilidadeRecuperacao  ElegibilidadeRecuperacao
//   ExameOportunidades        int
//   ExameNotaFinal            FormaNotaExame   // 5.4
//   ExameNotaAprovacao        *decimal.Decimal // opcional; nota_do_exame e media_com_exame; nil = NotaAprovacao
//   ExamePesoMedia, ExamePesoExame int         // 1 a 10; padrão 1 e 1
//
// Validar (parecer do guardiao-calculo, item 11) aceita "" e 0 nos campos novos (valem o
// padrão) e confere, um erro por campo, nesta precedência:
//   - enumerações: MotivoValorDesconhecido;
//   - teto: MotivoNaoPermitido com nenhuma ou paralela; depois MotivoForaDaEscala,
//     MotivoCasasDemais e, na tabela, MotivoForaDaTabela (novo: não é a nota de nenhuma faixa);
//   - pesos: 0 vale 1, pelo auxiliar PesoEfetivo (como "" nos códigos: os perfis montados à
//     mão nos testes do M8 têm os campos novos zerados e continuam válidos, P1); negativo ou acima de 10 dá
//     MotivoForaDoIntervalo; diferentes de 1 e 1 fora da media (ou da media_com_exame) dá
//     MotivoNaoPermitido. O peso 0 explícito no corpo da API é recusado antes, pela leitura do
//     PUT /perfil (400 DADOS_INVALIDOS, fora_do_intervalo), porque ali 0 não é "ausente";
//   - abaixo_da_aprovacao com nenhuma: MotivoNaoPermitido;
//   - ExameOportunidades fora de 0 a 3: MotivoForaDoIntervalo;
//   - nota própria: MotivoNaoPermitido na limitada_a_aprovacao; depois MotivoForaDaEscala e
//     MotivoCasasDemais.
// O serviço roda Validar sobre o perfil do ano e sobre o perfil EFETIVO de cada ajuste por
// série (item 10), com o campo prefixado por "ajustesSerie.N.".

// PesoEfetivo é o ÚNICO lugar em que o peso 0 vale 1 (rodada 3, item 4): 0 → 1; qualquer
// outro valor volta igual (o Validar já recusou o negativo e o acima de 10). Usado por
// AplicarRecuperacao e AplicarExame (nunca dividem por zero), pela decisão do formato do
// instantâneo em CodificarInstantaneo (o 0 conta como padrão, e o perfil grava o formato 1) e
// pela gravação do formato 2 (escreve PesoEfetivo, isto é, 1 e nunca 0).
func PesoEfetivo(peso int) int

// ResultadoRecuperacao é a etapa da recuperação de um aluno num período (3.9).
type ResultadoRecuperacao struct {
    Forma          FormaRecuperacao
    Original       *Nota    // a nota do período sem a recuperação, N(P_orig); nil = "—"
    Melhor         *big.Rat // P_rec: o melhor valor ÷ máximo das recuperações com nota; nil sem nota
    Elegivel       bool     // D-95: todos, ou Original abaixo da aprovação (AbaixoDaAprovacao)
    Combinado      *big.Rat // substitutiva: max; media: (w_p × P_orig + w_r × P_rec) ÷ (w_p + w_r); nil sem efeito
    LimitadaAoTeto bool     // N(Combinado).Exata passou do teto
    Aplicada       bool     // a nota exata final ficou maior que Original.Exata
}

// MelhorRecuperacao devolve P_rec: o maior valor ÷ máximo entre os instrumentos ativos com
// Recuperacao = true em que o aluno tem nota. Ausência, dispensa (dado incoerente: o serviço a
// recusa), falta de lançamento e instrumento inválido (máximo não positivo) ficam fora. nil sem
// nenhuma nota (D-82, sub-pergunta 2 A).
func MelhorRecuperacao(is []Instrumento) *big.Rat

// ElegivelARecuperacao é a regra da D-95: true com todos; com abaixo_da_aprovacao, true só se
// original não é nil e AbaixoDaAprovacao(*original, p) (a base da D-42). O serviço usa a mesma
// função para RECUPERACAO_NAO_APLICAVEL, com o perfil do período.
func ElegivelARecuperacao(original *Nota, p PerfilEfetivo) bool

// AplicarRecuperacao é a etapa entre a etapa 1 (P_orig) e a nota do período, nas formas
// substitutiva e media (3.9):
//   - original nil → Original nil, nota nil (D-82, sub-pergunta 1 A);
//   - não elegível (D-95) ou melhor nil → a nota original, não aplicada;
//   - substitutiva → C = max(original, melhor); media → C = (w_p × original + w_r × melhor) ÷ (w_p + w_r),
//     com w_p = PesoEfetivo(PesoPeriodoRecuperacao) e w_r = PesoEfetivo(PesoRecuperacao);
//   - a nota da conta é N(C), convertida uma vez (D-89 A); com teto, Exata = min(teto,
//     N(C).Exata), Exibida arredondada nas casas do perfil, e LimitadaAoTeto se N(C).Exata > teto;
//   - se a nota da conta é menor ou igual à original, vale a original, com Aplicada = false
//     (D-93 A).
// Com nenhuma ou paralela, devolve a nota original e Forma, sem efeito (o chamador não usa).
func AplicarRecuperacao(original *big.Rat, melhor *big.Rat, p PerfilEfetivo) (ResultadoRecuperacao, *Nota)
```

- **Os instrumentos de recuperação em `P_notas`** (rodada 3, item 2). A conta das notas passa a receber se inclui ou não a recuperação: `percentualInstrumentos(is []Instrumento, comRecuperacao bool) PercentualNotas`, função interna do pacote.
  - Sem recuperação: os instrumentos com `Recuperacao = true` ficam fora, em todas as formas.
  - Com recuperação (só na `paralela`): cada recuperação com nota entra como instrumento comum, com o seu peso, e **conta em `Avaliados`**; a ausência é sempre fora, qualquer que seja o campo `Ausencia` (D-82, sub-pergunta 2 A).
  - Em qualquer modo, se nenhum instrumento **comum** entra no cálculo do aluno, `Valor` é nil e **as contagens são as dos instrumentos comuns**, com `Avaliados = 0` (parecer do `guardiao-calculo`, item 5): a recuperação nunca forma a parcela sozinha (D-82, sub-pergunta 1 A), e vale o `CHECK ((notas_numerador IS NULL) = (instrumentos_avaliados = 0))` do fechamento.
  - **Em todas as formas** 🔧, a recuperação nunca conta em `Ausentes`, `Dispensados` nem `Pendentes`, e não entra em `instrumentosAplicados` nem em `MediaDoInstrumento` da cobertura ("3 de 4 instrumentos avaliados"): ela é feita só por alguns alunos.
  - A função pública `PercentualInstrumentos(is, p)` do M9a **mantém a assinatura** e é `percentualInstrumentos(is, false)` 🔧: os testes do M9a a chamam com dois argumentos, e o P1 só permite mudar a forma da chamada de `CalcLinhaAnual`. Nenhum teste do M9a tem instrumento de recuperação, então nenhum resultado muda.
- `NotaDoPeriodoComposta(c, objetivos, is, p)` mantém a assinatura e **decide a recuperação em duas passadas** (rodada 3, item 2):
  1. compõe o período **sem** a recuperação (`percentualInstrumentos(is, false)` e `ComporPercentual`), o que dá `P_orig` e `N_orig` do **período inteiro**, na mista também (D-83 A);
  2. aplica `ElegivelARecuperacao(N_orig, p)`. Na `paralela` com o aluno elegível, refaz a parcela das notas com `percentualInstrumentos(is, true)` e compõe de novo; não elegível, fica a passada 1. Na `substitutiva` e na `media`, chama `MelhorRecuperacao` e `AplicarRecuperacao` sobre o `P_orig` composto.

  Assim, na mista com `paralela`, a elegibilidade nunca é decidida só pela parte das provas (CT-M9-20c h). Com `objetivos`, continua exatamente `NotaDoPeriodo` (CT-M9-17) e ignora os instrumentos, inclusive os de recuperação (D-94 A).
- **`perfil.Efetivo`** (parecer do `guardiao-calculo`, item 10): o ajuste por série sobrepõe o **bloco inteiro** da recuperação (forma, teto, pesos e elegibilidade) e o **bloco inteiro** do exame (oportunidades, forma da nota final, nota própria e pesos), nunca campo a campo ([4.2](#42-000020_recuperacao_e_exame-m9b)). `TestEfetivoSobrepoeBlocoInteiro`: o ano com `media` e teto 6,0 e a série com `substitutiva` sem teto dá `substitutiva` **sem** teto, e não com o teto herdado.
- **Onde cada coisa entra nas duas etapas:**

  | Regra | Etapa 1 (percentual) | Etapa 2 (escala) | Depois da etapa 2 |
  | --- | --- | --- | --- |
  | Elegibilidade (D-95) | `P_orig` | `N_orig`, comparada à aprovação pela base da D-42 | Decide se a recuperação entra |
  | `paralela` | Dentro de `P_notas` | Uma vez, sobre o período | — |
  | `substitutiva` | `max(P_orig, P_rec)` | Uma vez, sobre o combinado | Teto opcional; nunca abaixo de `N_orig` (D-93 A) |
  | `media` | `(w_p × P_orig + w_r × P_rec) ÷ (w_p + w_r)` | Uma vez, sobre o combinado | Teto opcional; nunca abaixo de `N_orig` (D-93 A) |
  | Exame (5.4) | `valor ÷ máximo` do exame | Uma vez, sobre o exame | Combinação com a média do ano, que é feita em notas, como a média final (RN-06) |

- O "nunca abaixo" e o teto comparam frações exatas (`Nota.Exata`), e a nota exibida é sempre `ArredondarRacional(Exata, casas)`, uma vez (regra 4). Nenhum percentual da recuperação é arredondado antes da conta (CT-M9-33 f). A nota limitada ao teto entra na média final pela `Exata` limitada, e nunca pela da conta (CT-M9-34 j).
- **`Valor` e a faixa com o teto** (3.9, item 4): `PercentualPeriodo.Valor` é o combinado **só** quando a recuperação foi aplicada; senão, é o original. A faixa é omitida **só** com `Aplicada && LimitadaAoTeto`: aí `FaixaUsada` não é chamada, e a posição de `faixasUsadas` é `null`. Limitada e não aplicada (CT-M9-20d c, 34 e), `Valor` é o original e a faixa aparece.

### 5.4 Exame final (M9b)

```go
type FormaNotaExame string

const (
    ExameNotaDoExame          FormaNotaExame = "nota_do_exame"        // D-84 A, padrão; "" vale esta
    ExameMediaComExame        FormaNotaExame = "media_com_exame"      // D-84 C
    ExameLimitadaAAprovacao   FormaNotaExame = "limitada_a_aprovacao" // D-84 D
)

type Exame struct {
    Oportunidade int
    ValorMaximo  decimal.Decimal
    Lancamento   Lancamento // ausência, dispensa (dado incoerente, vale ausência) ou pendente = não aprovado
}

// MotivoExame diz por que o exame não se aplica à linha ("" = aplicável).
type MotivoExame string

const (
    ExameDesligado       MotivoExame = "desligado"         // ExameOportunidades = 0
    ExamePeriodosAbertos MotivoExame = "periodos_abertos"  // algum período da própria linha aberto
    ExameSemMedia        MotivoExame = "sem_media"         // Calculada nil ("—")
    ExameSemReprovacao   MotivoExame = "sem_reprovacao"    // PermiteReprovacao = false (D-60)
    ExameAprovadoNaMedia MotivoExame = "aprovado_na_media" // Comparada >= NotaAprovacao
)

type OportunidadeExame struct {
    Oportunidade int
    Nota         *Nota // N(valor ÷ máximo); nil sem nota (ausente, dispensado ou pendente)
    ComExame     *Nota // só media_com_exame, com média: a conta com os pesos, exata e arredondada uma vez
    Aprova       bool  // sempre false quando o exame não se aplica
    Ignorada     bool  // depois da oportunidade que aprovou, acima de ExameOportunidades ou repetida
}

type ResultadoExame struct {
    Aplicavel     bool
    Motivo        MotivoExame
    Forma         FormaNotaExame
    Limiar        decimal.Decimal     // a nota que aprova: a própria (D-98 c) ou NotaAprovacao
    Oportunidades []OportunidadeExame // em ordem de oportunidade, só as recebidas; preenchida mesmo sem aplicar
    AprovadoEm    int                 // oportunidade que aprovou; 0 = nenhuma, e sempre 0 sem aplicar
}

// AplicarExame (3.10; D-84 A, com C e D por opção do perfil). Devolve só a NotaFinal, com o
// resultado em NotaFinal.Exame (parecer do guardiao-calculo, item 6 b). Regras do retorno:
//   (a) Exame é nil se e só se p.ExameOportunidades == 0 && len(exames) == 0: os testes do M8,
//       que comparam a NotaFinal inteira (DeepEqual), não mudam;
//   (c) AprovadoEm = 0 sempre que Aplicavel = false;
//   (d) Oportunidades vem preenchida mesmo quando o exame não se aplica, com Aprova = false,
//       para a memória e o GET /exames mostrarem o que foi lançado;
//   (f) dispensa vale como ausência (sem nota, não aprova). Oportunidade repetida (dado que o
//       UNIQUE do banco recusa): vale a primeira na ordem recebida, e as outras ficam Ignorada;
//       a apuração passa os exames ordenados por (oportunidade, criado_em).
// abertos é a quantidade de períodos abertos da PRÓPRIA linha, e não a do chamador. Aplicável só
// com ExameOportunidades > 0, abertos = 0, Calculada não nil, PermiteReprovacao e
// Comparada < NotaAprovacao (a do ano); senão, Final e Comparada não mudam, e Motivo diz por quê.
// O limiar é ExameNotaAprovacao, se não nil, senão NotaAprovacao. A primeira oportunidade que
// aprova decide:
// A base e a nota do exame, nas formas nota_do_exame e media_com_exame: base = o ajuste
// válido; senão, pelo critério da média anual do perfil (D-97): nota_exata → Calculada.Exata e
// exame.Exata; nota_arredondada → Calculada.Exibida e exame.Exibida.
//   - nota_do_exame: aprova se a nota do exame (exibida ou exata, pela base da D-42) alcança o
//     limiar; Final = a exibida do exame e Comparada = a do exame, salvo se a nota do exame
//     (pelo critério acima) < base: então o aluno aprova, e Final e Comparada ficam os da média
//     (D-93 A; rodada 3, item 1). Só acontece com a nota própria abaixo da aprovação do ano
//     (D-98 c), que deixa um exame entre a nota própria e a média aprovar;
//   - media_com_exame: ComExame.Exata = (p_m × base + p_e × exame) ÷ (p_m + p_e), com p_m =
//     PesoEfetivo(ExamePesoMedia) e p_e = PesoEfetivo(ExamePesoExame), Exibida arredondada uma
//     vez. Aprova se ComExame, pela base da D-42, alcança o limiar. Final = ComExame.Exibida e
//     Comparada = a de ComExame, salvo se ComExame.Exata < base: então o aluno aprova e Final e
//     Comparada ficam os da média (D-93 A);
//   - limitada_a_aprovacao: aprova se a nota do exame alcança NotaAprovacao; Final =
//     NotaAprovacao e (e) Comparada = NotaAprovacao.
// Sem aprovação, Final e Comparada não mudam (D-84 A; D-93 A, item 2). Calculada e Ajuste
// nunca mudam. Nada aqui impede a decisão do conselho de classe do M9c, que vem depois (3.12b).
func AplicarExame(n NotaFinal, exames []Exame, abertos int, p PerfilEfetivo) NotaFinal

// OportunidadesElegiveis devolve as oportunidades em que o aluno ainda pode receber nota:
// nenhuma se o exame não se aplica; senão, de 1 até a primeira que aprovou (inclusive, para
// correção) ou até ExameOportunidades. O serviço usa para EXAME_NAO_APLICAVEL, com o MESMO
// perfil de AplicarExame: PerfilDoResultadoAnual da linha (parecer do guardiao-calculo, item 8).
func OportunidadesElegiveis(r ResultadoExame, p PerfilEfetivo) []int
```

- `NotaFinal` ganha `Exame *ResultadoExame` (regra (a) acima) e o método `AprovadaNoExame() bool` (`Exame != nil && Exame.AprovadoEm > 0`).
- **`CalcResultado` e `ResultadoGeralBoletim` passam a respeitar a aprovação no exame:** `abaixoNota` vira `!n.AprovadaNoExame() && Comparada < NotaAprovacao`. Sem exame, o comportamento é exatamente o de hoje. É preciso porque o aluno pode aprovar com a nota própria, menor que a do ano (5,9 com aprovação 6,0), e porque, pela D-93 A, a nota final pode ficar a média (5,8) com o aluno aprovado. A frequência continua julgada em `CalcResultado`, sem mudança (D-84, sub-pergunta 1 A).
- **Perfil único** (parecer do `guardiao-calculo`, item 8): `AplicarExame`, `OportunidadesElegiveis` e as conferências do serviço (`EXAME_DESLIGADO`, `EXAME_NAO_APLICAVEL`, `OPORTUNIDADE_INVALIDA`) usam o mesmo `PerfilDoResultadoAnual` da linha, e nunca o perfil atual. Com o ano todo fechado, é o instantâneo do último fechamento **de cada linha**: duas disciplinas da mesma turma, fechadas antes e depois de uma mudança de política, seguem regras de exame diferentes (ressalva R3; CT-M9-66) 🔧.
- **A média do ano na opção C segue o critério da média anual do perfil** (D-97 A, 2026-11-20): com `nota_exata` (padrão), a fração exata; com `nota_arredondada`, a nota exibida. A nota do exame entra pelo mesmo critério 🔧, para as duas parcelas serem tratadas igual. A combinação é em notas, e não em percentuais, porque a média do ano já é uma média de notas (RN-06, ADR-0017, item 4), e não existe percentual do ano (a média sobre o percentual acumulado é a lacuna L2, fora do M9).

### 5.5 Pendência (M9c)

```go
type ModoPendencia string // "nao_permitir" | "registrar"
// PerfilEfetivo ganha Pendencia ModoPendencia e PendenciaMaximo int.

const SituacaoPromovidoComPendencia Situacao = "promovido_com_pendencia"

// ResultadoGeralComPendencia é o ResultadoGeralBoletim (M8) mais a regra da D-44 "registrar":
// reprovado só por nota, em 1 a PendenciaMaximo disciplinas, e sem reprovação por frequência →
// promovido com pendência, com o índice das linhas pendentes. O perfil que decide é o do aluno
// (6.2). Com "nao_permitir", é exatamente ResultadoGeralBoletim.
func ResultadoGeralComPendencia(linhas []LinhaAnual, frequencia *decimal.Decimal, periodosAbertos int, p PerfilEfetivo) (ResultadoFinal, []int)
```

O informe (D-45) não tem cálculo.

**Conselho de classe (M9c, D-96, 3.12b):** `SituacaoAprovadoConselho Situacao = "aprovado_conselho"`. `ExtrasDaLinha` ganha a decisão registrada, e `CalcResultado` a aplica no passo 4c da linha (5.6), depois do exame e sem tocar em `NotaFinal`. A regra exata (de que situações ela parte, e a relação com a pendência) fica para a T24.

### 5.6 Linha anual

```go
type PeriodoDaLinha struct {
    // … campos do M8 e do M8b, sem mudança …
    Composicao   Composicao    // zero = objetivos: os testes existentes não mudam
    Instrumentos []Instrumento // ao vivo, período aberto
}

type NotaCongelada struct {
    // … campos do M8, sem mudança …
    Composicao            Composicao // de nota_fechada
    PercentualNotas       *big.Rat   // notas_numerador / notas_denominador (sem a recuperação, salvo na paralela)
    InstrumentosAvaliados int
    PercentualRecuperacao *big.Rat   // M9b: recuperacao_numerador / recuperacao_denominador (P_rec); nil sem nota
}

type ResultadoPeriodo struct {
    // … campos do M8 e do M8b …
    Composto PercentualPeriodo // modalidade, parcelas, reduzida e, no M9b, Composto.Recuperacao
}

// M9b: os extras da linha saem de parâmetros soltos para uma estrutura.
type ExtrasDaLinha struct {
    Ajuste *decimal.Decimal // D-43, como hoje
    Exames []Exame          // M9b; vazio sem exame lançado
    // M9c: Conselho *DecisaoConselho (3.12b, D-96). O campo não existe no M9b; o lugar
    // dele na ordem da linha (passo 4c) já está reservado.
}

func CalcLinhaAnual(periodos []PeriodoDaLinha, extras ExtrasDaLinha, periodosAbertos int, p PerfilEfetivo) LinhaAnual
```

- **M9a:** a assinatura de `CalcLinhaAnual` não muda. `notaDaLinha` passa a usar `NotaDoPeriodoComposta` no período aberto e, no fechado, a fração refeita das partes congeladas: objetivos pelas contagens (como hoje), notas por `PercentualNotas`, mista pela composição congelada, com a escala e a conversão do instantâneo. A nota gravada vale para a exibição, como hoje.
- **No período fechado, a composição vem só de `NotaCongelada.Composicao`** (de `nota_fechada`). `PeriodoDaLinha.Composicao` e `Instrumentos` são ignorados quando há `NotaCongelada`, e a apuração nem os preenche. Cuidado com a armadilha do código atual: `notaDaLinha` devolve nil quando as contagens de objetivos são zero, o que derrubaria o período fechado por notas, que tem as contagens zeradas. A condição passa a ser a da modalidade congelada (CT-M9-16).
- **M9b:** o parâmetro `ajuste` passa a `ExtrasDaLinha`. É a única mudança na forma das chamadas dos testes existentes; nenhum literal de entrada ou de resultado muda (P1). A ordem dentro da linha é:
  1. por período, a etapa 1 (`P_orig`), a recuperação ([5.3](#53-recuperação-m9b)) e a etapa 2: o período aberto por `NotaDoPeriodoComposta`; o fechado por `notaDaLinha`, que refaz `P_orig` das partes congeladas e chama `AplicarRecuperacao` com `NotaCongelada.PercentualRecuperacao` e o bloco da recuperação do **instantâneo** (nunca do perfil atual); a nota gravada continua valendo para a exibição;
  2. média final (`CalcMediaFinal`, sem mudança), sobre as notas dos períodos **depois** da recuperação (a `Exata` limitada, quando há teto);
  3. ajuste (D-43, `ComporNotaFinal`, sem mudança);
  4. exame (`AplicarExame`, com os períodos abertos **da própria linha** e o perfil `PerfilDoResultadoAnual`);
  4b. **conceito da nota final depois do exame** (`ConceitoDe(l.NotaFinal.Final, doAno)`, parecer do `guardiao-calculo`, item 7): o conceito acompanha a nota final que o boletim mostra, e não a média de antes do exame. Sem exame, é o mesmo valor de hoje;
  4c. (M9c) decisão do conselho de classe (3.12b), sem mudar nenhuma nota;
  5. resultado (`CalcResultado`, que respeita `AprovadaNoExame` e, no M9c, a decisão do conselho).
- `FaixaUsada` passa a receber `Composto.Valor`, para a memória mostrar a faixa da mista e das notas, salvo com `Aplicada && LimitadaAoTeto` ([5.3](#53-recuperação-m9b)).

### 5.7 Onde cada fórmula fica

| Fórmula | Função | Arquivo 🔧 |
| --- | --- | --- |
| `v ÷ max × p`, somatórios e ausência | `PercentualInstrumentos` | `calculo/notas.go` |
| Composição da mista e composição reduzida | `ComporPercentual` | `calculo/composicao.go` |
| Etapa 2 | `NotaNaEscala` (sem mudança) | `calculo/nota.go` |
| Validação da nota lançada | `ValidarLancamento` | `calculo/notas.go` |
| Média da turma no instrumento | `MediaDoInstrumento` | `calculo/notas.go` |
| Recuperação (substitutiva, média com pesos, teto, elegibilidade e o "nunca abaixo") | `MelhorRecuperacao`, `ElegivelARecuperacao`, `AplicarRecuperacao` | `calculo/recuperacao.go` (M9b) |
| Recuperação paralela (as duas passadas e a elegibilidade sobre o período inteiro) | `percentualInstrumentos` (interna), `NotaDoPeriodoComposta` | `calculo/notas.go`, `calculo/composicao.go` |
| Peso 0 vale 1 | `PesoEfetivo` | `calculo/recuperacao.go` (M9b) |
| Exame final (as três formas e as oportunidades) | `AplicarExame`, `OportunidadesElegiveis` | `calculo/exame.go` (M9b) |
| Resultado com a aprovação no exame | `CalcResultado`, `ResultadoGeralBoletim` | `calculo/resultado.go` |
| Validação do teto e da nota própria do exame | `PerfilEfetivo.Validar` | `calculo/perfil.go` |
| Pendência | `ResultadoGeralComPendencia` | `calculo/resultado.go` (M9c) |
| Modalidade efetiva (sem fórmula) | `perfil.ModalidadeEfetiva` | `servico/perfil/modalidade.go` |

---

## 6. Apuração, fechamento e consumidores

### 6.1 Leituras novas (repositório)

| Leitura | O que devolve |
| --- | --- |
| `ModalidadesDaTurma(ctx, turmaID)` | Linhas de `modalidade_periodo` da turma |
| `InstrumentosDaTurma(ctx, turmaID)` | Instrumentos ativos de todos os vínculos e períodos (e os exames, no M9b) |
| `NotasDaTurma(ctx, turmaID)` | Lançamentos dos instrumentos ativos, sem N+1 |
| `FechamentosDaTurma` (existente) | Ganha as colunas novas de `nota_fechada` |
| `PendenciasNotas(ctx, tdID, periodoID)` | Instrumentos aplicados (com nota de algum aluno) e os alunos ativos sem nota, ausência nem dispensa |
| `ExisteLancamentoNoPeriodo(ctx, tdID, periodoID)` | Para a regra de troca da modalidade |

### 6.2 `servico/apuracao`

- `Carregar` lê, além do de hoje, a modalidade de cada vínculo × período **aberto** (resolvida por `perfil.ModalidadeEfetiva`), os instrumentos e as notas, e monta `PeriodoDaLinha.Composicao` e `Instrumentos` para cada aluno, com `Instrumento.Aplicado` marcado pelo fato "existe nota lançada neste instrumento". Sem fórmula: só monta os dados no formato do `calculo`.
- No período **fechado**, a composição vem só de `nota_fechada` ([3.8](#38-fechamento-e-reabertura), [5.6](#56-linha-anual)); `ModalidadeEfetiva` não é chamada.
- **Cobertura no quadro:** `DadosPeriodo` (hoje com as contagens de objetivos, `apuracao.go:460`) ganha `InstrumentosAvaliados` e `InstrumentosAplicados`, para o período por notas não aparecer como "0 de 0 objetivos avaliados" ([9.6](#96-quadro-de-médias-boletim-e-painel)).
- **M9b:** marca `Instrumento.Recuperacao` nos instrumentos de tipo `recuperacao` do período aberto; monta `NotaCongelada.PercentualRecuperacao` da fração congelada; monta `ExtrasDaLinha.Exames` com os exames ativos do vínculo e os lançamentos do aluno. Sem fórmula: a forma, o teto e as regras do exame chegam ao `calculo` pelo `PerfilEfetivo` (o atual no período aberto, o instantâneo no fechado, `PerfilDoResultadoAnual` no exame).
- **Perfil que decide o exame e a pendência** 🔧: o da linha (`PerfilDoResultadoAnual`), como o resultado anual do M8. A pendência é do aluno: usa o perfil efetivo da turma pela mesma escolha do `PerfilDoPeriodo` do último período (o instantâneo do fechamento mais recente com todas as disciplinas fechadas; senão, o atual).

### 6.3 Fechamento (`servico/avaliacao/fechamento.go`)

- `ConsultarPendenciasFechamento` devolve também a modalidade, `pendenciasNotas` e `instrumentosSemNota` (o nome do código e da [9.5](#95-fechamento-m9a-mudanças-em-rotas-existentes); a versão anterior deste contrato dizia `instrumentosSemLancamento`).
- `FecharPeriodo`, na mesma transação: confere `NAV_PENDENTE` (objetivos e mista), `NOTA_PENDENTE` (notas e mista), `INFORME_PENDENTE` (M9c, com o informe obrigatório); calcula cada aluno por `NotaDoPeriodoComposta`; grava as partes ([3.8](#38-fechamento-e-reabertura)) com `FracaoCongelada`. Falha em qualquer gravação desfaz tudo (regra 9).
- A auditoria do fechamento acrescenta `modalidade` e `pesos` ao `valor_novo` 🔧.
- **M9b:** o fechamento grava, por aluno elegível (D-95), a fração de `MelhorRecuperacao` (`FracaoCongelada`) nas formas `substitutiva` e `media`, e `notas_numerador`/`notas_denominador` sem a recuperação; na `paralela`, a fração das notas com a recuperação e nenhuma fração de recuperação. A nota gravada é a do período **depois** da recuperação. A recuperação não entra em `NOTA_PENDENTE` nem em `instrumentosSemNota`. A auditoria do fechamento acrescenta `recuperacao: { forma, teto, pesos, elegibilidade }` e, por aluno com a recuperação aplicada, `{ alunoId, notaSemRecuperacao, nota }` ao `valor_novo`, porque a RN-13 manda a auditoria guardar os dois valores 🔧.
- **Concorrência** 🔧: o lançamento de notas usa a mesma proteção que o `PUT /avaliacoes` usa hoje contra o fechamento simultâneo; a T6 confere e, se não houver, acrescenta `FOR SHARE` na linha de `turma_disciplina` no lançamento (o fechamento já a trava com `FOR UPDATE`, M8 10.9).

### 6.4 Consumidores

| Consumidor | Mudança |
| --- | --- |
| Quadro, boletim JSON e HTML, painel | Recebem tudo pela `apuracao`; campos novos na [9.6](#96-quadro-de-médias-boletim-e-painel) |
| Grade de objetivos (`GET /turmas/{id}/avaliacoes`) | Ganha `modalidade`. No período por `notas`, a grade vem em leitura com o aviso; `PUT /avaliacoes` recusa (422 `MODALIDADE_INCOMPATIVEL`). Na mista, a nota do aluno mostrada é a do período composto e `parcelaObjetivos` traz a nota só dos objetivos 🔧. **Em `notas`** (implementado), `notasPorAluno[]` traz todo aluno ativo com `nota` = a nota do período por notas (só leitura), sem `parcelaObjetivos`; `atingidos`, `avaliados` e `cadastrados` contam só objetivos e **não compõem a nota**, e a tela não os mostra como cobertura |
| Análise G3 (mapa de calor) e G6 (cobertura) | Só períodos por `objetivos` ou `mista` (especificação, "Efeito sobre o restante"). No período por `notas`, a resposta traz `modalidade: "notas"` e a tela diz "Não se aplica: o período é avaliado por notas" |
| Alerta "objetivos críticos" | Só objetivos de períodos por `objetivos` ou `mista` 🔧 |
| Alertas de frequência, painel de performance | Sem mudança (a frequência não depende da modalidade) |
| Extrator da planilha (M6) | A carga de 2026 continua toda por objetivos (especificação, "Migração"), mas o `INSERT` de `turma_disciplina` perde a coluna `modalidade` na T2 ([4.1](#turma_disciplina-alterada)); `go test ./ferramentas/extrator/...` com banco |

---

## 7. Permissões

Regra geral da ADR-0004: fora do alcance → **404**; com vínculo e sem permissão → **403**. O perfil vem da sessão (regra 5). "Instrumentos e notas seguem as mesmas regras de vínculo dos objetivos" (especificação), isto é, as da seção 3 do [contrato do M3](m3-objetivos-e-avaliacao.md#3-permissões).

| Recurso | Professor com vínculo na disciplina | Professor da turma sem a disciplina | Coordenação | Administração | Sem vínculo com a turma |
| --- | --- | --- | --- | --- | --- |
| Ver a modalidade por período | L | L | L | L | **404** |
| Alterar a modalidade e os pesos (provisório D-87) | 403 | 403 | E | E | **404** |
| Ver instrumentos e a grade de notas | L | L (todas, como os objetivos) | L | L | **404** |
| Criar, editar, desativar e copiar instrumento | E (sua disciplina) | 403 | 403 | E (como os objetivos) | **404** |
| Lançar notas (`PUT /notas`) | E | 403 (CT-21) | 403 (CT-24) | E | **404** |
| Origem da cópia de instrumentos | Só turma e disciplina em que ele lança; senão **404** | — | — | Qualquer | — |
| Fechar e reabrir | Como no M3 | Como no M3 | Como no M3 | Como no M3 | **404** |
| Criar, editar e desativar instrumento de recuperação ou de exame (M9b) | E (sua disciplina) | 403 | 403 | E | **404** |
| Lançar recuperação (`PUT /notas`) e exame (`PUT /exames`) (M9b) | E | 403 | 403 | E | **404** |
| Escrever o informe (M9c) | E | 403 | 403 | 403 🔧 (como o ajuste, só quem ensina) | **404** |
| Ver o texto do informe na tela (M9c, provisório D-86) | Sim | `null` | Sim | Sim | **404** |
| Memória de cálculo | Quem vê o quadro e o boletim (CT-51) | idem | idem | idem | **404** |

Regras derivadas:
- `PATCH /instrumentos/{id}` com o id de outra turma ou de vínculo fora do alcance → **404** `INSTRUMENTO_NAO_ENCONTRADO`; com vínculo na turma e sem a disciplina → 403.
- Lote com aluno de outra turma → 422 `ALUNO_FORA_DA_TURMA` (CT-34); com instrumento de outro vínculo ou período → 422 `INSTRUMENTO_FORA_DO_CONTEXTO`. Nada é gravado (CT-35).
- Turma desativada: só leitura, exceto a administração (403 `TURMA_INATIVA`, D-19).
- As respostas da D-82, da D-83 e da D-84 não mudam as permissões: a recuperação e o exame são instrumento e nota lançada, com as regras de vínculo dos objetivos. Quem altera a forma da recuperação, o teto e as regras do exame é quem altera o perfil (administração, contrato do M8).
- O `seguranca-lgpd` revisa as rotas novas (T10, T19 e T27).

---

## 8. Auditoria

Tudo pelo caminho **T** do M7b: na transação da mudança; falha ao gravar desfaz a mudança (regras 7 e 9).

### 8.1 Mínimo obrigatório (ADR-0018, item 3)

| Entidade | Sub-marco | Quando | `valor_anterior` → `valor_novo` | `alunos_ids` |
| --- | --- | --- | --- | --- |
| `modalidade_periodo` | M9a | Criação e alteração de cada período | `{modalidade, pesoObjetivos, pesoNotas}` | — |
| `instrumento` | M9a | Cadastro, alteração (só os campos que mudaram), desativação e reativação, cópia (um cadastro por instrumento) | Campos do instrumento; decimais em texto canônico | — |
| `nota_lancada` | M9a | Nota nova (cadastro), alterada (alteração), limpa (exclusão); ausência e dispensa idem | `{valor, ausente, dispensado}` → `{valor, ausente, dispensado}` | `[alunoId]` |
| `fechamento` | M9a, b | Como hoje, com `modalidade` e `pesos` no `valor_novo`; no M9b, também `recuperacao: { forma, teto }` e os alunos com a recuperação aplicada (`notaSemRecuperacao` e `nota`), como a RN-13 manda ([6.3](#63-fechamento-servicoavaliacaofechamentogo)) | — | Como hoje |
| `perfil_avaliacao` | M9a, b, c | Como no M8; os campos novos entram nos "campos que mudaram" (no M9b: `recuperacao.periodo`, `recuperacao.teto`, `exame.oportunidades`, `exame.notaFinal`, `exame.notaAprovacao`, também nos ajustes por série) | — | — |
| `instrumento` de tipo `recuperacao` ou `exame` | M9b | Como qualquer instrumento; o exame leva `oportunidade` | Campos do instrumento | — |
| `nota_lancada` da **recuperação** | M9b | Nota nova, alterada e limpa; ausência idem | `{valor, ausente}` → `{valor, ausente}` | `[alunoId]` |
| `nota_lancada` do **exame** | M9b | Nota nova, alterada e limpa; ausência idem, inclusive depois do ano encerrado (o exame não tem fechamento, 3.10) | `{valor, ausente}` → `{valor, ausente}`, mais `oportunidade` no `valor_novo` | `[alunoId]` |
| `informe_descritivo` | M9c | Cadastro, alteração e exclusão | O texto inteiro | `[alunoId]` |
| `decisao_conselho` | M9c (D-96) | Cadastro e exclusão | `{situacao, justificativa}`, com a nota final e o resultado de antes no `valor_novo` | `[alunoId]` |

O exame e a recuperação são `instrumento` e `nota_lancada`, entidades que já estão em `entidadesObrigatorias` (`internal/servico/auditoria/minimo.go`) desde o M9a. **A nota de recuperação e a de exame entram no mínimo obrigatório** (ADR-0018, item 3: "avaliação"): nenhuma configuração da matriz desliga o registro delas, nas telas `notas.grade` (recuperação) e `notas.exame` (exame). Elas mudam a nota do período e o resultado do ano, e o exame, sem fechamento, só tem a auditoria como registro de correção. `TestMinimoNotaDeRecuperacaoEExame` (CT-M9-65) confere que as duas são gravadas com as células da tela marcadas como desligadas na configuração. O `PUT /notas` e o `PUT /exames` idempotentes não gravam nem auditam o que não mudou (CT-32).

### 8.2 Catálogo de telas (acréscimos à matriz do M7b)

Formato da matriz: acesso, cadastro, alteração, exclusão, impressão, exportação (`D` desligado, `L` ligado, `O` obrigatório, `-` não se aplica).

| Código | Rótulo | Rota do frontend | Dados de aluno | Matriz | Sub-marco |
| --- | --- | --- | --- | --- | --- |
| `turmas.modalidade` | Turma › Modalidade de avaliação | `/turmas/:turmaId/modalidade` | não | `DOO-L-` | M9a |
| `instrumentos` | Avaliação › Instrumentos | `/instrumentos` | não | `DOOOL-` (como `objetivos`) | M9a |
| `notas.grade` | Avaliação › Notas | `/notas` | sim | `LOOOO-` (corrigida na T14; antes `L-O-O-`, como `avaliacao.grade`) | M9a |
| `notas.exame` | Avaliação › Exame final | `/notas/exame` | sim | `LOOO--` (T15; antes `L-O-O-`) | M9b |
| `informe` | Avaliação › Informe descritivo | `/informes` | sim | `LOOO--` | M9c |

**Por que `notas.grade` é `LOOOO-` e não `L-O-O-`:** nota nova, alterada e limpa entram no mínimo obrigatório da ADR-0018 (item 3, "avaliação"), e a auditoria de `nota_lancada` usa as três ações (cadastro, alteração e exclusão); `TestCelulasObrigatoriasCobremEntidades` exige a célula obrigatória de cada ação usada. A `avaliacao.grade` é `L-O-O-` porque a avaliação só faz alteração (o upsert de `NAV`). Vale o que está na tabela. A `notas.exame` (M9b) grava `nota_lancada` do mesmo modo (nota nova, alterada e limpa), e por isso passa a `LOOO--` na T15: cadastro, alteração e exclusão obrigatórios, e impressão e exportação "não se aplica", porque a tela do exame não imprime nem exporta (o exame sai no boletim, que já está no mínimo como impressão de dados de aluno).

Motivo exibido nas células obrigatórias: "A nota de prova é registro oficial: todo lançamento fica registrado (não pode ser desligado)."

### 8.3 Rotas → (tela, tipo)

| Método e rota | Tela | Tipo | Sub-marco |
| --- | --- | --- | --- |
| `GET /turmas/{id}/modalidades` | `turmas.modalidade` | `leitura` | M9a |
| `PUT /turmas/{id}/disciplinas/{disciplinaId}/modalidades` | `turmas.modalidade` | `escrita` (mínimo) | M9a |
| `GET /turmas/{id}/instrumentos` | `instrumentos` | `leitura` | M9a |
| `POST /turmas/{id}/instrumentos` | `instrumentos` | `escrita` (mínimo) | M9a |
| `PATCH /instrumentos/{id}` | `instrumentos` | `escrita` (mínimo) | M9a |
| `POST /turmas/{id}/instrumentos/copiar` | `instrumentos` | `escrita` (mínimo) | M9a |
| `GET /turmas/{id}/notas` | `notas.grade` | `leitura` | M9a |
| `PUT /notas` | `notas.grade` | `escrita` (mínimo) | M9a |
| `GET /turmas/{id}/exames` | `notas.exame` | `leitura` | M9b |
| `PUT /exames` | `notas.exame` | `escrita` (mínimo) | M9b |
| `GET /turmas/{id}/informes` | `informe` | `leitura` | M9c |
| `PUT`, `DELETE /turmas/{id}/alunos/{alunoId}/informe` | `informe` | `escrita` (mínimo) | M9c |

As entradas vão para `internal/transporte/api/catalogo_auditoria.go`, as telas para `internal/servico/auditoria/telas.go` (rótulos pelo mapa de textos, como `rotulo.admin.perfil_avaliacao`) e as rotas do frontend para `web/src/auditoria/telas.json`.

---

## 9. API

Convenções da [api.md](../api.md) e do M8 (10.9): **notas de aluno, valores lançados, pesos, máximos e médias em texto decimal** (`"8.5"`), nunca `0` no lugar de `null`; a entrada aceita texto decimal ou número JSON lido sem ponto flutuante, e `""` dá 400. Configuração do perfil continua em número. Erros pelo envelope e pelo código (ADR-0017, item 10). CSRF em toda escrita.

### 9.1 Modalidade por período (M9a)

`GET /turmas/{id}/modalidades?disciplinaId=` → 200:

```jsonc
{
  "disciplina": { "id": "…", "nome": "Matemática" },
  "permitidas": ["objetivos", "notas", "mista"],
  "padrao": "objetivos",
  "periodos": [
    { "periodoId": "…", "numero": 1, "modalidade": "objetivos", "pesos": null,
      "origem": "padrao",        // "padrao" (sem linha) ou "definida"
      "fechado": true, "temLancamento": true, "podeAlterarModalidade": false, "podeAlterarPesos": false },
    { "periodoId": "…", "numero": 2, "modalidade": "mista", "pesos": { "objetivos": "0.3", "notas": "0.7" },
      "origem": "definida", "fechado": false, "temLancamento": false, "podeAlterarModalidade": true, "podeAlterarPesos": true }
  ]
}
```

`PUT /turmas/{id}/disciplinas/{disciplinaId}/modalidades`, corpo `{ "periodos": [ { "periodoId": "…", "modalidade": "mista", "pesos": { "objetivos": "0.3", "notas": "0.7" } } ] }`. Só os períodos listados mudam, numa transação. → 200 com o corpo do `GET`. Idempotente: o mesmo valor não grava nem audita.

| Código | Status | Quando |
| --- | --- | --- |
| `DADOS_INVALIDOS` | 400 | `pesos` ausentes na mista, presentes fora dela, fora de 0,01–0,99, mais de 2 casas ou soma diferente de 1 (`campos: periodos.N.pesos`) |
| `SEM_PERMISSAO` | 403 | Não é coordenação nem administração (provisório D-87) |
| `TURMA_NAO_ENCONTRADA`, `DISCIPLINA_NAO_ENCONTRADA`, `PERIODO_NAO_ENCONTRADO` | 404 | Fora do alcance; disciplina fora da turma; período de outro ano |
| `MODALIDADE_NAO_PERMITIDA` | 422 | Fora de `perfil.modalidades` |
| `MODALIDADE_COM_LANCAMENTO` | 422 | O período já tem lançamento (`campos: periodos.N.modalidade`) |
| `PERIODO_FECHADO` | 422 | Período fechado |

### 9.2 Perfil de avaliação (acréscimos ao `GET`/`PUT` do M8)

| Campo | Sub-marco | Formato |
| --- | --- | --- |
| `modalidades` | M9a | `{ "permitidas": ["objetivos","notas","mista"], "padrao": "objetivos", "pesosMista": { "objetivos": 0.5, "notas": 0.5 } }` (os pesos em número, como a configuração do perfil; 0,01 a 0,99, 2 casas, soma 1) |
| `recuperacao` | M9b | `{ "periodo": "nenhuma", "teto": null, "pesos": { "periodo": 1, "recuperacao": 1 }, "elegibilidade": "todos" }`. `periodo`: `nenhuma`, `substitutiva`, `paralela` ou `media`; `teto` em número (6.0) ou `null`, só na `substitutiva` e na `media`; `pesos` inteiros de 1 a 10, diferentes de 1 e 1 só na `media`; `elegibilidade`: `todos` ou `abaixo_da_aprovacao` |
| `exame` | M9b | `{ "oportunidades": 0, "notaFinal": "nota_do_exame", "notaAprovacao": null, "pesos": { "media": 1, "exame": 1 } }`. `notaFinal`: `nota_do_exame`, `media_com_exame` ou `limitada_a_aprovacao`; `notaAprovacao` em número ou `null` (= a aprovação do ano), na `nota_do_exame` e na `media_com_exame`; `pesos` inteiros de 1 a 10, diferentes de 1 e 1 só na `media_com_exame` |
| `pendencia` | M9c | `{ "modo": "nao_permitir", "maximo": null }` |
| `informe` | M9c | `{ "momento": "desligado", "obrigatorio": false }` |
| `ajustesSerie[]` | M9b, M9c | `recuperacao`, `exame`, `pendencia` e `informe`, com `null` para herdar o bloco inteiro: a forma e o seu valor sobrepõem juntos ([4.2](#42-000020_recuperacao_e_exame-m9b)) |
| `camposTravados` | M9a | Ganha `modalidades.padrao`. Os itens do M9b não entram: são de política ([3.13](#313-itens-estruturais-e-de-política)) |

Erros novos: 422 `MODALIDADE_EM_USO` (retirar uma permitida em uso, com `campos: modalidades.permitidas`); `PERFIL_TRAVADO` com `modalidades.padrao`; 400 `DADOS_INVALIDOS` para os valores fora da enumeração, `modalidades.padrao` fora das permitidas e `modalidades.pesosMista` fora das regras (`campos: modalidades.pesosMista`). **M9b:** 400 `DADOS_INVALIDOS` com `campos: recuperacao.teto` (com `nenhuma` ou `paralela`, fora da escala, com mais casas que o perfil ou, na tabela, diferente da nota de toda faixa, nessa ordem), `recuperacao.pesos.*` e `exame.pesos.*` (fora de 1 a 10, inclusive 0 explícito, ou diferentes de 1 e 1 fora da forma que os usa), `recuperacao.elegibilidade` (desconhecida, ou `abaixo_da_aprovacao` com `nenhuma`), `exame.oportunidades` (fora de 0 a 3) e `exame.notaAprovacao` (na `limitada_a_aprovacao`, fora da escala ou com casas demais). Os mesmos erros nos ajustes por série, com `campos: ajustesSerie.N.…`, conferidos sobre o perfil efetivo de cada série. O motivo vem de `Validar` ([5.3](#53-recuperação-m9b)).

### 9.3 Instrumentos (M9a)

`GET /turmas/{id}/instrumentos?disciplinaId=&periodoId=&incluirInativos=false` → 200:

```jsonc
{
  "modalidade": "notas", "fechado": false,
  "fechamento": null,                          // acrescentado: { "fechadoEm": "…" } (mais id, situacao e fechadoPor, como em GET /avaliacoes) quando fechado; o aviso da tela usa a data
  "perfil": { "escala": { "minima": "0", "maxima": "10", "casasDecimais": 1 } },   // acrescentado: o máximo padrão do formulário
  "instrumentos": [
    { "id": "…", "tipo": "prova", "referencia": "P1", "descricao": "Frações e decimais", "data": "2027-03-10",
      "peso": "2", "valorMaximo": "10", "politicaAusencia": "fora", "ativo": true,
      "totais": { "lancados": 25, "ausentes": 2, "dispensados": 0, "pendentes": 1 }, "aplicado": true }
  ]
}
```

**Acrescentados na conciliação com o frontend (T8/T14):** `perfil.escala` (máxima e casas decimais da escala do perfil, que o formulário usa como valor máximo padrão) e `fechamento` (`{ fechadoEm, … }` ou `null`, no mesmo formato de `GET /avaliacoes`). Não estavam no desenho original.

`POST /turmas/{id}/instrumentos`, corpo `{ disciplinaId, periodoId, tipo, referencia, descricao, peso, valorMaximo, data, politicaAusencia }` → 201 com o instrumento.

`PATCH /instrumentos/{id}`: qualquer subconjunto dos campos editáveis e `ativo` → 200. Mudar `peso`, `valorMaximo` ou `politicaAusencia` muda médias do período aberto: a resposta traz `mediasAfetadas: true` para a tela recarregar a grade.

`POST /turmas/{id}/instrumentos/copiar`, corpo `{ "origem": { "turmaId", "disciplinaId", "periodoId" }, "destino": { "disciplinaId", "periodoId" } }` → 201 `{ "instrumentos": [ … ] }`, na ordem da origem. Copia só os ativos e não de exame.

| Código | Status | Quando |
| --- | --- | --- |
| `DADOS_INVALIDOS` | 400 | Campos fora das regras da [3.2](#32-instrumento-rf-not-02) |
| `SEM_PERMISSAO` | 403 | Com vínculo na turma, mas não lança na disciplina |
| `INSTRUMENTO_NAO_ENCONTRADO`, `TURMA_NAO_ENCONTRADA`, `DISCIPLINA_NAO_ENCONTRADA`, `PERIODO_NAO_ENCONTRADO` | 404 | Fora do alcance; a origem da cópia fora do alcance do professor |
| `DATA_FORA_DO_PERIODO` | 422 | Data fora do período |
| `PERIODO_FECHADO` | 422 | Período fechado |
| `MODALIDADE_INCOMPATIVEL` | 422 | Período por `objetivos` |
| `NOTA_ACIMA_DO_MAXIMO` | 422 | Máximo reduzido abaixo de uma nota (`campos: alunos.<id>`, sem nome) |
| `TIPO_COM_NOTAS` | 422 | Troca de tipo com nota lançada |
| `TURMA_INATIVA` | 403 | Turma desativada |

### 9.4 Grade de notas (M9a)

`GET /turmas/{id}/notas?disciplinaId=&periodoId=` → 200. Nunca paginada (ADR-0013): 30 alunos × 12 instrumentos no máximo esperado.

```jsonc
{
  "disciplina": { "id": "…", "nome": "Matemática" },
  "periodo": { "id": "…", "numero": 1 },
  "composicao": { "modalidade": "mista", "pesos": { "objetivos": "0.5", "notas": "0.5" } },
  "fechamento": null,                 // como em GET /avaliacoes
  "perfil": { …, "conversao": "proporcional" },  // o bloco do M8 (instantâneo, se fechado), mais a forma da conversão: "proporcional" | "faixas" (acrescentado)
  "instrumentos": [ { "id": "…", "tipo": "prova", "referencia": "P1", "descricao": "…", "data": "2027-03-10",
                      "peso": "2", "valorMaximo": "10", "politicaAusencia": "fora" } ],
  "alunos": [ { "id": "…", "numero": 1, "nome": "…", "ativo": true } ],
  "lancamentos": [ { "instrumentoId": "…", "alunoId": "…", "valor": "8.5", "ausente": false, "dispensado": false } ],
  "mediasPorAluno": [
    { "alunoId": "…",
      "nota": "6.6", "percentual": "66.0",           // o período composto; null = "—"
      "conceito": "",                                 // como no M8
      "parcelaObjetivos": { "nota": "7.0", "atingidos": 14, "avaliados": 20, "cadastrados": 20 },  // só na mista
      "parcelaNotas": { "nota": "6.2", "percentual": "62.0" },                                      // na notas e na mista
      "instrumentosAvaliados": 3, "instrumentosAplicados": 4,   // instrumentosAplicados: acrescentado ("3 de 4")
      "instrumentosPendentes": 1, "ausencias": 0, "dispensas": 0,
      "composicaoReduzida": false,
      "memoria": [ { "instrumentoId": "…", "situacao": "avaliado",   // avaliado | ausente_zero | ausente_fora | dispensado | pendente | nao_aplicado
                     "percentual": "70.0", "peso": "2", "entra": true } ],
      "faixaUsada": null }                            // índice na tabela do perfil, como no boletim do M8
  ],
  "mediaPorInstrumento": [ { "instrumentoId": "…", "media": "6.8", "lancados": 25, "ausentes": 2, "dispensados": 0, "pendentes": 1, "aplicado": true } ]
}
```

- **`memoria[].situacao` na recuperação (M9b, T18) 🔧:** ganha o código **`nao_fez`** (o aluno não fez a recuperação; nunca `pendente`, porque só alguns alunos a fazem), além de `avaliado`, `ausente_fora` e `nao_aplicado` (forma `nenhuma`). A memória traz também `papel` (`comum` ou `recuperacao`), `melhor` e `motivo` (`sem_media`, `acima_da_aprovacao`, `nao_superou`, `teto_nao_superou`, `desligada`), e `recuperacao.conta` com os números da conta; tudo vem de `calculo.MemoriaDoPeriodo`.
- **Acrescentados na conciliação com o frontend:** `mediasPorAluno[].instrumentosAplicados` e, no bloco `perfil`, `conversao` (`proporcional` ou `tabela`, o mesmo valor do perfil), que a memória de cálculo diz ao professor.
- Tudo que é número derivado (`nota`, `percentual`, `media`, `memoria[].percentual`) vem do `calculo`. A tela só mostra (regra 2).
- Período fechado: a nota e as parcelas vêm de `nota_fechada`; a lista de instrumentos, as notas individuais e `instrumentosAplicados` são lidos ao vivo, protegidos por `PERIODO_FECHADO` ([3.8](#38-fechamento-e-reabertura)).
- `lancamentos` só traz os pares com nota ou ausência; par ausente é pendente.
- Período por `objetivos`: 422 `MODALIDADE_INCOMPATIVEL` 🔧 (a tela leva o professor para a grade de objetivos).
- **M9b:** `instrumentos[]` traz os de tipo `recuperacao`, com `tipo` e, no bloco `perfil`, `recuperacao: { forma, teto, pesos, elegibilidade }`. `mediasPorAluno[]` ganha `recuperacao`: `{ "forma": "substitutiva", "notaSemRecuperacao": "4.8", "melhor": "75.0", "elegivel": true, "aplicada": true, "limitadaAoTeto": false }` ou `null` (forma `nenhuma` ou `paralela`); `nota` e `percentual` passam a ser os do período **depois** da recuperação. Na `memoria[]`, o instrumento de recuperação tem `papel: "recuperacao"` (e `entra: false` nas formas com etapa própria, porque ele não entra em `P_notas`); na `paralela`, `papel: "comum"`. Com a forma `nenhuma`, `situacao: "nao_aplicado"` e o aviso "recuperação desligada no perfil".

`PUT /notas`, corpo:

```jsonc
{ "turmaId": "…", "disciplinaId": "…", "periodoId": "…",
  "alteracoes": [
    { "instrumentoId": "…", "alunoId": "…", "valor": "8.5" },
    { "instrumentoId": "…", "alunoId": "…", "ausente": true },
    { "instrumentoId": "…", "alunoId": "…", "dispensado": true },  // não estava na turma (provisório D-88)
    { "instrumentoId": "…", "alunoId": "…", "valor": null }        // limpa: volta a pendente
  ] }
```

→ 200 `{ "mediasPorAluno": [ …dos alunos afetados… ], "mediaPorInstrumento": [ …dos instrumentos afetados… ] }`.

- **Transacional** (regra 9, CT-35): um item inválido → nada é gravado, nada é auditado; a resposta 400/422 traz o item (`campos: alteracoes.N.valor`).
- **Idempotente** (CT-32): o mesmo valor não grava nem audita. O mesmo par duas vezes no lote: 400 🔧.
- Até 2.000 alterações por lote 🔧 (a grade inteira cabe).
- Trava o perfil no primeiro lançamento do ano, seja valor, ausência ou dispensa ([3.3](#33-lançamento-e-ausência-rf-not-03-04-06)).

| Código | Status | Quando |
| --- | --- | --- |
| `DADOS_INVALIDOS` | 400 | Lista vazia ou acima do limite; mais de uma situação no mesmo item (`valor`, `ausente: true`, `dispensado: true`); valor negativo, com mais de 2 casas ou que não é número; par repetido |
| `SEM_PERMISSAO` | 403 | CT-21, CT-24 |
| `TURMA_NAO_ENCONTRADA` (e os demais 404) | 404 | CT-20 |
| `NOTA_ACIMA_DO_MAXIMO` | 422 | RF-NOT-06; a mensagem traz o limite ("O máximo deste instrumento é 10,0") |
| `ALUNO_FORA_DA_TURMA` | 422 | CT-34 |
| `INSTRUMENTO_FORA_DO_CONTEXTO` | 422 | Instrumento de outro vínculo ou período, ou desativado |
| `PERIODO_FECHADO` | 422 | Período fechado |
| `MODALIDADE_INCOMPATIVEL` | 422 | Período por `objetivos` |

### 9.5 Fechamento (M9a; mudanças em rotas existentes)

- `GET /turmas/{id}/fechamento` ganha `modalidade`, `pendenciasNotas: [{ instrumentoId, referencia, descricao, politicaAusencia, alunos: [{ id, numero, nome }] }]`, `instrumentosSemNota: [{ instrumentoId, referencia }]` (os não aplicados, [3.3](#33-lançamento-e-ausência-rf-not-03-04-06); mesmo nome na [6.3](#63-fechamento-servicoavaliacaofechamentogo)) e `totais.notasPendentes`. Na modalidade `notas`, `pendenciasNAV` vem vazia. A `politicaAusencia` serve ao aviso do atalho "Marcar ausente" ([3.8](#38-fechamento-e-reabertura)).
- `POST /turmas/{id}/fechamento`: 422 `NOTA_PENDENTE` (novo); `notasFechadas[]` ganha `modalidade`, `percentual` e `instrumentosAvaliados`.
- `PUT /avaliacoes`: 422 `MODALIDADE_INCOMPATIVEL` (novo) no período por `notas`.
- `GET /turmas/{id}/avaliacoes`: ganha `modalidade`. **Em um período por `notas`**, `notasPorAluno[]` traz todo aluno ativo com `nota` = a nota do período (só leitura), sem `parcelaObjetivos`; ali `atingidos`, `avaliados` e `cadastrados` contam só objetivos e **não compõem a nota**, e a tela não os mostra como cobertura. **Na mista**, `nota` é a do período composto e `parcelaObjetivos` traz a nota só dos objetivos. A resposta do `PUT /avaliacoes` segue o mesmo formato.

### 9.6 Quadro de médias, boletim e painel

Mudanças **aditivas**. Na turma sem período por notas, os valores existentes não mudam.

| Rota | Campo | Sub-marco | Sentido |
| --- | --- | --- | --- |
| `GET /turmas/{id}/medias` | `alunos[].disciplinas[].modalidades[]` | M9a | Código da modalidade de cada período |
| idem | `…composicaoReduzida[]` | M9a | `true` no período misto com uma parcela só |
| idem | `…cobertura[]` | M9a | Por período: `{ "objetivos": { "avaliados", "cadastrados" } \| null, "instrumentos": { "avaliados", "aplicados" } \| null }`. No período por notas, o detalhe da célula mostra "3 de 4 instrumentos avaliados", e **nunca** "0 de 0 objetivos avaliados"; na mista, as duas linhas; por objetivos, como hoje |
| idem | `…recuperacoes[]` | M9b | Por período: `{ "forma": "media", "teto": "6.0", "notaSemRecuperacao": "4.0", "aplicada": true, "limitadaAoTeto": true, "elegivel": true }` ou `null` (sem recuperação aplicável, forma `nenhuma` ou `paralela`) |
| idem | `…notasSemRecuperacao[]` | M9b | Atalho do campo acima: a nota antes da recuperação quando ela foi aplicada, ou `null` |
| idem | `…exame` | M9b | `{ "forma": "nota_do_exame", "aplicavel": true, "motivo": null, "oportunidades": [ { "oportunidade": 1, "nota": "5.5", "comExame": null, "aprova": false }, { "oportunidade": 2, "nota": "6.5", "comExame": null, "aprova": true } ], "aprovadoEm": 2 }`, ou `null` sem exame lançado. Na `media_com_exame`, `comExame` traz a conta (`"5.9"`). `motivo` é o código de `MotivoExame` quando o exame não se aplica (por exemplo, `aprovado_na_media` depois de uma reabertura). `mediaAnual` passa a ser a nota final depois do exame, e `mediaCalculada` continua a média |
| idem | `…pendente` | M9c | `true` na disciplina pendente |
| idem | `alunos[].resultadoGeral` 🔧 | M9c | Só se a tela do quadro mostrar o geral; senão, só o boletim |
| `GET …/boletim` | `disciplinas[].modalidades[]` | M9a | **Formato implementado.** Uma posição por período, alinhada a `notas[]` (como `faltas` e `faixasUsadas`): a modalidade do período, a congelada se fechado ("a memória de cálculo passa a indicar a modalidade", especificação) |
| idem | `disciplinas[].memoriaNotas[]` | M9a | **Formato implementado.** Uma posição por período: `null` nos períodos por `objetivos`, e o campo **é omitido** quando nenhum período da disciplina é por `notas` ou `mista`. Cada posição traz `periodoNumero`, `modalidade`, `instrumentos[]` (`referencia`, `descricao`, `tipo`, `data`, `peso`, `valorMaximo`, `valor`, `situacao`, `percentual`, `entra`, `politicaAusencia`), `percentualNotas`, `instrumentosAvaliados`, `instrumentosAplicados`, `parcelaObjetivos`, `pesos`, `composicaoReduzida` (RF-NOT-08). No período fechado, os números vêm de `nota_fechada`, e a lista de instrumentos, as notas individuais e `instrumentosAplicados` são lidos ao vivo ([3.8](#38-fechamento-e-reabertura)) |
| idem | `disciplinas[].periodos[]`, `memoriaCalculo.modalidades[]` | — | **Não existem.** O desenho original os previa; o JSON do boletim não tem `periodos[]` na disciplina, e `memoriaCalculo` é do perfil, compartilhado entre as disciplinas, enquanto a modalidade é por disciplina × período. Valem `modalidades[]` e `memoriaNotas[]` acima |
| idem | `disciplinas[].faixasUsadas[]` | M9a | Passa a vir do percentual **composto** (notas e mista), e não só dos objetivos |
| idem | os campos do quadro acima | M9b, M9c | Idem |
| idem | `resultado` (geral) | M9c | Valor novo `promovido_com_pendencia`, com `pendencias: [{ disciplinaId, nome }]` |
| idem | `disciplinas[].informes[]` | M9c | Por período (ou o do ano), `{ periodoNumero, texto }`, com `texto: null` para quem não o vê |
| `GET …/boletim.html` | Bloco "Memória de cálculo" | M9a | Só quando algum período do aluno é por `notas` ou `mista`: por período, a modalidade e a lista de instrumentos (referência, nota/máximo, peso). **Sem período por notas, o HTML não muda** |
| idem | Linha da recuperação e do exame | M9b | Recuperação: "1º bim.: 4,8 → 7,5 (recuperação substitutiva)", "4,8 → 6,2 (recuperação: média aritmética)", "4,0 → 6,0 (recuperação: média com teto 6,0)"; na paralela, a recuperação aparece só na lista de instrumentos. Exame: "Exame final: 6,5 (aprovado na 2ª oportunidade)"; na `media_com_exame`, "Exame final: 6,5 · média com o exame: 5,9 (aprovado)"; na `limitada_a_aprovacao`, "Exame final: 6,5 · nota final limitada à aprovação: 6,0". O exame que deixou de contar depois de uma reabertura não sai no impresso 🔧 (fica na memória da tela) |
| idem | Informe, "Promovido com pendência" | M9c | Abaixo da disciplina; no resultado geral |
| `/painel/resumo` | — | — | Sem mudança de forma: as notas vêm do quadro |

### 9.7 Exame final (M9b)

`GET /turmas/{id}/exames?disciplinaId=` → 200:

```jsonc
{
  "oportunidades": 2, "periodosAbertos": 0,
  "regra": { "notaFinal": "media_com_exame", "notaAprovacao": "5.0", "aprovacaoDoAno": "6.0",
             "pesos": { "media": 1, "exame": 1 }, "criterioMediaAnual": "nota_exata" },  // do perfil que decide a linha (3.10, PerfilDoResultadoAnual)
  "instrumentos": [ { "id": "…", "oportunidade": 1, "descricao": "…", "data": "2027-12-10", "valorMaximo": "10" } ],
  "alunos": [ { "id": "…", "numero": 7, "nome": "…", "mediaFinal": "5.2", "mediaCalculada": "5.2",
                "elegivelEm": [1, 2], "aplicavel": true, "motivo": null,
                "reprovadoPorFrequencia": false,                       // com true, a tela avisa "o exame não corrige a frequência"
                "oportunidades": [ { "oportunidade": 1, "nota": "5.5", "comExame": "5.4", "aprova": true } ],
                "aprovadoEm": 1, "notaFinal": "5.4" } ],
  "lancamentos": [ { "instrumentoId": "…", "alunoId": "…", "valor": "5.5", "ausente": false } ]
}
```

- Aparecem os alunos reprovados por nota com todos os períodos fechados, inclusive os também reprovados por frequência (D-84, sub-pergunta 1 A), e, em leitura, os que têm nota de exame lançada mas deixaram de precisar dele depois de uma reabertura (`aplicavel: false`, `motivo: "aprovado_na_media"`) 🔧.
- Todos os números (`notaFinal`, `comExame`, `aprova`, `elegivelEm`) vêm do `calculo` (`AplicarExame`, `OportunidadesElegiveis`). A tela só mostra (regra 2).

`PUT /exames`: corpo e regras do `PUT /notas` (transacional, idempotente, auditado), sem `periodoId`. Limpar uma nota (`valor: null`) é sempre aceito para quem tem nota lançada, mesmo sem o exame se aplicar 🔧, para que a correção nunca fique presa. Erros próprios:

| Código | Status | Quando |
| --- | --- | --- |
| `DADOS_INVALIDOS` | 400 | Como no `PUT /notas`; mais `dispensado: true` (o exame não tem dispensa) |
| `EXAME_DESLIGADO` | 422 | O perfil que decide a linha tem 0 oportunidades |
| `PERIODOS_ABERTOS` | 422 | Algum período da disciplina aberto, inclusive por reabertura |
| `EXAME_NAO_APLICAVEL` | 422 | Aluno fora de `elegivelEm` naquela oportunidade: aprovado na média, sem média, reprovado só por frequência, promovido sem reprovação (D-60) ou já aprovado numa oportunidade anterior (`campos: alteracoes.N.alunoId`) |
| `OPORTUNIDADE_INVALIDA` | 422 | Instrumento de exame com oportunidade acima do máximo do perfil |

O instrumento de exame é criado por `POST /turmas/{id}/instrumentos` com `tipo: "exame"`, `oportunidade` e sem `periodoId` nem `peso`; a `politicaAusencia` é sempre `fora` (enviar `zero` dá 400). Vale nas três modalidades (D-83 A), porque não depende de período. Recuperação: `tipo: "recuperacao"`, com período e peso (o peso só conta na `paralela`), `politicaAusencia` sempre `fora`; 422 `RECUPERACAO_DESLIGADA` com a forma `nenhuma`, e 422 `MODALIDADE_INCOMPATIVEL` em período por `objetivos` (D-94 A). A cópia de instrumentos (RF-NOT-09) copia as recuperações; com a forma `nenhuma` no destino, a cópia inteira é recusada com `RECUPERACAO_DESLIGADA` (regra 9) 🔧.

`PUT /notas` com instrumento de recuperação: `dispensado: true` dá 400 `DADOS_INVALIDOS`; `ausente: true` é aceito e fica fora do cálculo. Com `abaixo_da_aprovacao` (D-95), a nota ou a ausência de recuperação para um aluno que não pode fazê-la dá **422 `RECUPERACAO_NAO_APLICAVEL`** (`campos: alteracoes.N.alunoId`, sem nome), e nada do lote é gravado (regra 9). A conferência usa `ElegivelARecuperacao` sobre a nota do período **sem a recuperação**, recalculada na mesma transação com as outras alterações do lote, e o perfil do período. Limpar uma nota de recuperação (`valor: null`) é sempre aceito 🔧, para a correção nunca ficar presa.

### 9.8 Informe descritivo (M9c)

- `GET /turmas/{id}/informes?disciplinaId=&periodoId=` (sem `periodoId` = fim do ano) → `{ "momento": "periodo", "obrigatorio": true, "alunos": [ { "id", "numero", "nome", "texto": "…" | null, "escritoPor", "escritoEm" } ] }`.
- `PUT /turmas/{id}/alunos/{alunoId}/informe`, corpo `{ disciplinaId, periodoId | null, texto }` → 200. `DELETE` com os mesmos parâmetros em consulta → 204.
- Erros: 400 `DADOS_INVALIDOS` (texto); 403; 404; 422 `INFORME_DESLIGADO`, `INFORME_PERIODO_INVALIDO` (período informado com o momento `fim_do_ano`, ou o contrário), `PERIODO_FECHADO`, `ALUNO_INATIVO`; no fechamento, 422 `INFORME_PENDENTE`.

### 9.9 Códigos de erro novos (tabela consolidada)

| Código | Status | Sub-marco |
| --- | --- | --- |
| `INSTRUMENTO_NAO_ENCONTRADO` | 404 | M9a |
| `MODALIDADE_NAO_PERMITIDA`, `MODALIDADE_COM_LANCAMENTO`, `MODALIDADE_INCOMPATIVEL`, `MODALIDADE_EM_USO` | 422 | M9a |
| `NOTA_ACIMA_DO_MAXIMO`, `INSTRUMENTO_FORA_DO_CONTEXTO`, `DATA_FORA_DO_PERIODO`, `TIPO_COM_NOTAS`, `NOTA_PENDENTE` | 422 | M9a |
| `RECUPERACAO_DESLIGADA`, `RECUPERACAO_NAO_APLICAVEL`, `EXAME_DESLIGADO`, `PERIODOS_ABERTOS`, `EXAME_NAO_APLICAVEL`, `OPORTUNIDADE_INVALIDA` | 422 | M9b |
| `INFORME_DESLIGADO`, `INFORME_PERIODO_INVALIDO`, `INFORME_PENDENTE` | 422 | M9c |

As mensagens ficam em mapas por chave em pt-BR (`servico/notas/mensagens.go` e afins), prontas para o dicionário `es` do M10, como no M8 (10.9).

---

## 10. Telas, capturas e demonstração

Regras 10 e 11: a cor nunca sozinha (toda célula traz número ou texto), alvo de toque de 44 × 44 px, `NA` âmbar. Textos num `textos.ts` por módulo (`web/src/paginas/notas/textos.ts`, `instrumentos/textos.ts`, `modalidade/textos.ts`); se o dicionário do M10 já existir, as chaves entram em `pt-BR` e `es` (skill `textos-e-idioma`). Skills `componente-grade` e `corrigir-ui`. A ajuda contextual ganha os textos das telas novas.

### 10.1 Turma › Modalidade de avaliação (M9a)

- Acesso pela disciplina na tela da turma ("Modalidade de avaliação"). Uma linha por período: número, modalidade (seletor com as permitidas), pesos (dois campos, só na mista, com a soma conferida em texto: "soma 1,00"), estado.
- Período travado: seletor desabilitado com o texto "Já tem lançamento: a modalidade não muda" ou "Fechado". Nunca só o cadeado.
- Aviso ao trocar: "A modalidade só muda enquanto o período não tem nenhum lançamento."
- Professor: só leitura (provisório D-87).

### 10.2 Avaliação › Instrumentos (`/instrumentos`, M9a)

- Seletor de contexto (turma, disciplina, período), como em Objetivos.
- Lista ordenada por data: referência, descrição, tipo, data, "peso 2 · vale 10", política ("ausência fica fora" / "ausência vale zero"), totais ("25 lançadas · 2 ausentes · 1 pendente"), ações editar, desativar e reativar.
- Botões "Novo instrumento" e "Copiar de outra turma ou período" (diálogo com a origem e a prévia da lista).
- Período por objetivos: aviso e sem botão de criar. Período fechado: leitura, com "Fechado em DD/MM/AAAA".
- Mudar peso ou máximo com notas lançadas: confirmação "As médias do período serão recalculadas."

### 10.3 Avaliação › Notas (`/notas`, M9a): grade aluno × instrumento

Espelha a grade de objetivos ([contrato do M3](m3-objetivos-e-avaliacao.md#tela-de-avaliação-avaliacao)), com **alunos nas linhas e instrumentos nas colunas** (ADR-0020, item 10).

- **Cabeçalhos fixos:** coluna do aluno (número e nome) à esquerda; linha dos instrumentos no topo (referência, tipo, data, "peso 2 · vale 10").
- **Célula:** campo numérico (`inputmode="decimal"`), 44 × 44 px no mínimo. Estados, todos com texto: número ("8,5"); **"Aus."** (ausente), com a política na legenda; **"Disp."** (dispensado: não estava na turma), com a legenda; vazio com o rótulo acessível "pendente". Nota acima do máximo: borda de erro **e** a mensagem "Máximo 10,0" sob o campo; o valor não é enviado. Coluna de instrumento sem nenhuma nota: o cabeçalho diz "ainda sem nota: não entra no cálculo".
- **Ausência e dispensa:** botões "Ausente" e "Dispensar (não estava na turma)" no menu da célula, e a tecla `A` no campo vazio para a ausência 🔧. A dispensa não tem atalho de teclado, para não ser marcada por engano.
- **Teclado:** `Enter` desce para o próximo aluno; `Tab` vai para o próximo instrumento; setas entre células (RNF-12).
- **Salvamento otimista:** cada célula guarda o valor digitado e entra num lote com 400 ms de espera; estados "Salvando…", "Salvo" e "Não salvo — tentar de novo", em texto. Sem rede, as células ficam marcadas como não salvas. Erro do servidor volta a célula ao valor anterior, com a mensagem.
- **Coluna final (média parcial, RF-NOT-05):** a `nota` do servidor e "3 de 4 instrumentos"; enquanto o lote não volta, "…" (o React não calcula, regra 2). Na mista: "objetivos 7,0 · notas 6,2" e, se for o caso, "composição reduzida: só notas".
- **Linha final (média da turma no instrumento):** "6,8 · 2 aus. · 1 pend.".
- **Memória de cálculo (RF-NOT-08):** tocar a média do aluno abre um diálogo com a tabela instrumento a instrumento (referência, nota/máximo, percentual, peso, entra ou não e por quê), o percentual do período, a conversão (proporcional, ou a faixa usada) e a nota. Na mista, as duas parcelas e os pesos.
- **Período fechado:** grade em leitura, aviso "Fechado em DD/MM/AAAA por Nome", média congelada destacada com texto "congelada".
- **Fechar período:** o mesmo painel do M3, com a lista de pendências de nota por instrumento e os atalhos "Marcar ausente" e "Dispensar (não estava na turma)" por aluno. Numa prova com política `zero`, "Marcar ausente" pede confirmação com o texto "Nesta prova a ausência vale zero" ([3.8](#38-fechamento-e-reabertura)).

### 10.4 Quadro de médias e boletim (M9a)

- **Quadro:** mesma grade. O detalhe da célula (o mesmo do ajuste do M8) mostra a modalidade do período, a composição reduzida e a cobertura certa para a modalidade: "3 de 4 instrumentos avaliados" no período por notas (nunca "0 de 0 objetivos"), as duas linhas na mista ([9.6](#96-quadro-de-médias-boletim-e-painel)). Sem marca nova na célula 🔧.
- **Boletim (tela):** a memória de cálculo ganha a modalidade de cada período e, para os períodos por notas, a tabela de instrumentos (`memoriaNotas`). **Impresso:** o bloco da [9.6](#96-quadro-de-médias-boletim-e-painel), só com período por notas.

### 10.5 M9b e M9c

- **Recuperação:** coluna de tipo "Recuperação" na grade, com o rótulo do tipo no cabeçalho e a forma do perfil na legenda ("Recuperação substitutiva: vale a maior", "Recuperação: média com o bimestre, limitada a 6,0", "Só para quem está abaixo da aprovação"). A coluna final mostra "4,8 → 7,5 (recuperação)" quando ela foi aplicada, "limitada ao teto 6,0" quando o teto cortou, "a recuperação não superou a média" quando não foi aplicada e "acima da aprovação: a recuperação não vale" com `abaixo_da_aprovacao` (D-95). Com `abaixo_da_aprovacao`, a célula de recuperação do aluno que não pode fazê-la fica em leitura, com esse texto, e o servidor recusa o lançamento (`RECUPERACAO_NAO_APLICAVEL`). A memória de cálculo mostra a conta da forma: "média entre 48,0% e 75,0% = 61,5% → 6,2". Na célula, "Aus." da recuperação tem a legenda "ausência na recuperação não muda a nota". Sem média no período, a coluna final diz "—: sem média, a recuperação não cria nota".
- **Exame final (`/notas/exame`):** lista dos alunos que fazem o exame, com a média final, uma coluna por oportunidade e o estado em texto ("aprovado na 2ª", "continua abaixo"). Na `media_com_exame`, cada oportunidade mostra também a conta ("com o exame: 5,9"); na `limitada_a_aprovacao`, "nota final: 6,0 (limitada à aprovação)". O aluno também abaixo da frequência mínima tem o aviso "O exame não corrige a frequência: o resultado continua reprovado por frequência". O aluno cujo exame deixou de contar depois de uma reabertura aparece em leitura, com "aprovado na média: o exame não conta mais".
- **Perfil (administração):** seção "Modalidades" (M9a), "Recuperação e exame" (M9b), "Pendência" e "Informe" (M9c), com o mesmo padrão de travado/política do M8. Na "Recuperação e exame": a forma (quatro opções, cada uma com uma frase de exemplo com números), o teto opcional na substitutiva e na média (com a sugestão da nota de aprovação), os pesos só na média, quem pode fazer a recuperação (todos ou só quem está abaixo da aprovação), as oportunidades, a forma da nota final depois do exame (três opções, com o exemplo da D-84), a nota própria opcional ("vazio = a aprovação do ano") e os pesos só na média com o exame. Aviso fixo: "As regras do exame valem pelo perfil do último fechamento do ano: configure antes de fechar o último período."
- **Informe (`/informes`):** lista de alunos com o texto, contador de 2.000 e a orientação de LGPD.
- **Quadro e boletim:** "Promovido com pendência em Matemática"; o informe abaixo da disciplina.

### 10.6 Capturas (`docs/telas/m9/`)

Claro e escuro, 1024 px e tablet. Depois de cada sub-marco, `npm run capturar -- --todos` (determinação de 2026-11-13). **A captura recria `alcance_demo`**: avise antes de rodar.

| Sub-marco | Capturas |
| --- | --- |
| M9a | Modalidade por período (com período travado); instrumentos (lista, novo, cópia); grade de notas (aberta, com ausência, com nota acima do máximo recusada, com pendente); grade mista com composição reduzida; memória de cálculo; fechamento com pendência de nota; período fechado; quadro e boletim (tela e impresso) com período por notas; perfil com a seção Modalidades; grade de objetivos num período por notas (aviso) |
| M9b | Grade com recuperação substitutiva, paralela e média com teto (com o teto cortando); recuperação não aplicada; exame final nas formas `nota_do_exame` e `media_com_exame`, com um aluno também reprovado por frequência; quadro e boletim (tela e impresso) com "4,8 → 7,5" e o exame; perfil com Recuperação e exame |
| M9c | Perfil com Pendência e Informe; tela de informe; boletim com o informe e "Promovido com pendência" |

### 10.7 Demonstração (`ferramentas/demo`)

- **Só em `alcance_demo`** 🔧: a semeadura de prova roda só quando `current_database()` é exatamente `alcance_demo`. Em qualquer outro banco `*_demo`, incluindo `alcance_equiv_demo`, ela é pulada com aviso. `TestDemoNotasSoNoAlcanceDemo`.
- **M9a:** uma turma nova de 2026, **8ºA** (modelo Brasil, 4 bimestres, organização por disciplina): Matemática por **notas** nos quatro bimestres (três instrumentos por bimestre, pesos 1 a 3, um de valor máximo 100, uma ausência com política `zero` e outra `fora`, um aluno pendente no bimestre aberto); Ciências **mista** 0,4 / 0,6, com um aluno sem objetivo avaliado (composição reduzida); Língua Portuguesa por objetivos no 1º bimestre e por notas a partir do 2º (RN-14); as demais por objetivos. 1º a 3º bimestres fechados, o 4º aberto. Em 2027 (perfil 1–10 com tabela), uma disciplina do 6ºC por notas, para a captura da faixa usada.
- **M9b:** recuperação e exame num ajuste por série ou num perfil que não mude o 8ºA nem o banco de equivalência 🔧: em 2027, uma disciplina por notas com recuperação `media` e teto 6,0 e um aluno com o teto cortando; uma com `substitutiva` e um aluno com a recuperação não aplicada; e, num ano de demonstração com todos os períodos fechados, um aluno com exame final em duas oportunidades. A T21 escolhe onde, sem mudar o 8ºA.
- **M9c:** um ajuste por série em 2027 com pendência "registrar" e informe por período.
- Seletores de turma das capturas dos outros módulos passam a listar o 8ºA: diferença esperada nas capturas de `--todos`, sem mudança de valor.
- Nomes fictícios, como hoje; nos documentos, A01…

---

## 11. Equivalência

Procedimento sobre `alcance_equiv_demo` (nunca recriado; [ferramenta-equivalencia.md](../../engenharia/ferramenta-equivalencia.md)), contra **`ferramentas/equivalencia/linha-de-base-d79/`**, em cada sub-marco:

1. Migrar para a versão do sub-marco (`000019`, `000020` ou `000021`) com o código **anterior**: diferença vazia. **Como fazer:** o servidor migra ao iniciar a partir das migrações embutidas, então "migrar com o código anterior" só é possível com o binário da **T2** (código anterior mais a migração do sub-marco e o ajuste do extrator). O passo roda com o binário compilado do commit da T2 aplicado sobre o código anterior (num `git worktree`, se a T3 já tiver entrado no branch); sem isso, o passo não foi feito e o relatório diz que não foi, como a ressalva do M8b em [ferramenta-equivalencia.md](../../engenharia/ferramenta-equivalencia.md). Para a `000019`, isso exige que nenhum código do servidor leia as colunas que saem de `turma_disciplina` (confirmado: nenhum lê; o único que as escrevia é o extrator, corrigido na T2).
2. Código completo do sub-marco sobre o mesmo banco: **diferença vazia**. O banco de equivalência não tem turma por notas, então nenhuma nota, média, resultado, boletim JSON ou HTML pode mudar. Campos novos (`modalidades[]`, `composicaoReduzida[]`, `memoriaCalculo.modalidades`, o bloco `modalidades` do perfil) são ignorados pela ferramenta.
3. Se aparecer qualquer diferença, ela é defeito até o `guardiao-calculo` provar o contrário. A linha de base não é regravada no M9.

**Não pode mudar:** nenhum arquivo de `medias`, boletim (JSON e HTML), `painel-resumo` e `alertas` das três turmas de 2026 do banco de equivalência; a quantidade de itens de qualquer lista.

O oráculo congelado do M7 (`TestEquivalenciaOraculoNota`, `TestEquivalenciaOraculoMedia`) continua passando. Um teste novo, `TestCompostaComObjetivosIgualAoM8`, compara `NotaDoPeriodoComposta` com `objetivos` contra `NotaDoPeriodo` em todas as triplas até 60 objetivos, nos dois critérios.

---

## 12. Casos de teste (CT-M9)

Perfil **Brasil** (0–10, uma casa, proporcional, `cadastrados`, `nota_exata`, aprovação 6,0 pela nota exibida, 75%), salvo indicação. Perfil **PY**: 1–5, 0 casas, tabela de 60% (1 = [0, 60); 2 = [60, 70); 3 = [70, 80); 4 = [80, 90); 5 = [90, 100]), aprovação 2. Perfil **AR**: 1–10, 0 casas, tabela de 10 faixas de [modelos-regionais.md](../../produto/modelos-regionais.md#tabela-do-modelo-argentina), aprovação 7. Valores calculados à mão, em fração exata; "→" indica o arredondamento final.

**Os casos com os perfis PY e AR são "a confirmar"** (ADR-0017, item 2): os dois modelos ainda não foram confirmados por uma escola, e os valores esperados mudam se a escala, a tabela ou a aprovação mudarem no M11. O teste leva o sufixo do caso e um comentário `// a confirmar (ADR-0017, item 2)`; a mista com tabela depende também da D-89. Os casos do perfil Brasil não dependem dessas confirmações.

### 12.1 Pacote `calculo` (unidade, 100%)

| ID | Teste | Entrada | Esperado |
| --- | --- | --- | --- |
| CT-M9-01 | `TestCTM9_01_MediaPonderada` (RN-11) | P1 7,0/10 peso 2; T1 8,0/10 peso 1; P2 45/100 peso 2 | (0,7·2 + 0,8·1 + 0,45·2) ÷ 5 = 3,1 ÷ 5 = **0,62** → **6,2**. Contraprova pela RN-11: (14 + 8 + 9) ÷ 5 = 6,2. Rodado com `cadastrados` e com `avaliados`: **6,2** nos dois (o critério do denominador não muda `P_notas`) |
| CT-M9-02 | `TestCTM9_02_MaximosDiferentesEMeiaUnidade` | P1 85/100 peso 1; T1 6,0/10 peso 1 | (0,85 + 0,6) ÷ 2 = **0,725** → 7,25 → **7,3** (meia unidade para cima) |
| CT-M9-03 | `TestCTM9_03_ArredondaSoNoFim` | (a) P1 6,25/10 peso 1; T1 7,0/10 peso 1. (b) três instrumentos 7/10, 8/10, 8/10, peso 1 | (a) 0,6625 → 6,625 → **6,6**; contraprova errada (arredondar a prova antes, 6,3): 6,65 → 6,7. (b) `Exata` = **23/3** (7,666…) → **7,7** |
| CT-M9-04 | `TestCTM9_04_Ausencia` (RN-11, RF-NOT-04) | P1 8,0/10 peso 2; P2 ausente peso 2; T1 6,0/10 peso 1 | Política `fora`: 2,2 ÷ 3 = 0,7333… → **7,3**, `Ausentes = 1`. Política `zero`: 2,2 ÷ 5 = 0,44 → **4,4**. P2 com nota **0,0** lançada (não ausente), em qualquer política: **4,4**. P2 pendente: **7,3**, `Pendentes = 1`. P2 **dispensado** (provisório da D-88), nas duas políticas: **7,3**, `Dispensados = 1`, `Pendentes = 0`. (Todos os instrumentos aplicados) |
| CT-M9-05 | `TestCTM9_05_NenhumAvaliadoEhNulo` | (a) dois instrumentos pendentes; (b) um ausente `fora` e um pendente; (c) um ausente `zero` só, num instrumento aplicado (outro aluno tem nota); (d) perfil AR com (c) — a confirmar; (e) um dispensado só | (a), (b) e (e): nota **nil** ("—"), sem entrar na média final; (c) percentual 0 → **0,0** (avaliado: zero por política, nunca "—"); (d) 0% → **1** (piso da escala, nunca 0) |
| CT-M9-06 | `TestCTM9_06_ValidarLancamento` (RF-NOT-06) | Máximo 10: 10,5; 10,0; −1; 7,255; 0. Máximo 100: 100 | `ErrNotaAcimaDoMaximo`; aceito; `ErrNotaNegativa`; `ErrNotaCasas`; aceito; aceito |
| CT-M9-07 | `TestCTM9_07_Mista` (RN-12) | Objetivos 14 `A` e 6 `NA` em 20 cadastrados (0,7); notas do CT-M9-01 (0,62) | 0,5/0,5: 0,66 → **6,6**. 0,3/0,7: 0,21 + 0,434 = 0,644 → **6,4**. Contraprova pela RN-12: 7,0 × 0,3 + 6,2 × 0,7 = 6,44 |
| CT-M9-07b | `TestCTM9_07b_MistaNosDoisCriterios` (RN-12, ADR-0009) | Mista 0,5/0,5. Objetivos 7 `A`, 3 `NA` e 2 `NAV` em 12 cadastrados; notas 31/50 (0,62, o CT-M9-01) | `cadastrados`: (7/12 + 31/50) ÷ 2 = (350/600 + 372/600) ÷ 2 = **361/600** = 0,60166… → **6,0**. `avaliados`: (7/10 + 31/50) ÷ 2 = (35/50 + 31/50) ÷ 2 = **33/50** = 0,66 → **6,6** |
| CT-M9-07c | `TestCTM9_07c_PesosForaDaSomaUm` (dado incoerente) | `Composicao` mista com pesos 0,6/0,6 (que o banco recusa); objetivos 1,0; notas 1,0 | `ComporPercentual` divide pela soma: (0,6 + 0,6) ÷ 1,2 = **1** (nunca 1,2) → **10,0** |
| CT-M9-08 | `TestCTM9_08_MistaSemArredondarParcelas` | Objetivos 7 `A` e 5 `NA` em 12 (7/12); P1 6,25/10 (0,625); 0,5/0,5 | (7/12 + 5/8) ÷ 2 = **29/48** = 0,60416… → **6,0**. Contraprova errada (parcelas exibidas 5,8 e 6,3): 6,05 → 6,1 |
| CT-M9-09 | `TestCTM9_09_ComposicaoReduzida` | Mista 0,5/0,5. (a) objetivos todos `NAV` e notas 0,62; (b) objetivos 0,7 e nenhum instrumento avaliado; (c) as duas vazias | (a) **6,2**, `Reduzida`; (b) **7,0**, `Reduzida`; (c) **nil**, não reduzida |
| CT-M9-10 | `TestCTM9_10_NotasComTabela` (PY-03, AR-03), **a confirmar** | PY: prova 28/40 peso 4; trabalho 18/20 peso 2. PY com pesos 1/1. AR: 4/10 peso 1. AR proporcional 1–10, 0 casas | PY: 4,6 ÷ 6 = 0,7666… → faixa [70, 80) → **3**. Pesos 1/1: 0,80 → **4** (borda inclusiva). AR: 0,40 → [35, 45) → **4**. Proporcional: 1 + 0,4 × 9 = 4,6 → **5** (L3) |
| CT-M9-10b | `TestCTM9_10b_BordasDaTabelaComNotas`, **a confirmar** | PY: uma prova 30/50 peso 1; outra versão com 29,99/50. AR: uma prova 13/20 peso 1; outra com 12,99/20 | PY: 30/50 = **60%** → faixa [60, 70) → **2**, a borda da aprovação, **aprovado**; 29,99/50 = 59,98% → **1**, reprovado. AR: 13/20 = **65%** → faixa [65, 75) → **7**, a borda da aprovação, **aprovado**; 12,99/20 = 64,95% → **6**, reprovado |
| CT-M9-11 | `TestCTM9_11_MistaComTabelaCombinaPercentuais` (provisório da D-89, conforme a ADR-0017, item 3), **a confirmar** | PY, 0,5/0,5. (a) Objetivos 4 `A` em 10 (0,40); prova 41/50 (0,82). (b) Objetivos 11 `A` em 20 (0,55); prova 31/50 (0,62). (c) Objetivos 0 `A` e 20 `NA` em 20 (0); prova 45/50 (0,90) | (a) 0,61 → faixa [60, 70) → **2**; pela RN-12 literal (notas 1 e 4): 2,5 → 3. (b) 0,585 → **1, reprovado**; pela RN-12 literal (notas 1 e 2): 1,5 → 2, aprovado. (c) 0,45 → **1, reprovado**; pela RN-12 literal (notas 1 e 5): **3**, aprovado. Vale o provisório da D-89 (percentuais). Se a resposta for "notas", o teste alternativo `TestCTM9_11b_MistaComTabelaCombinaNotas` espera 3, 2 e 3, com a média das notas arredondada a 0 casas, meia unidade para cima |
| CT-M9-12 | `TestCTM9_12_MediaFinalComModalidadesDiferentes` (RN-14) | 1º objetivos 14 `A` em 19 (140/19); 2º notas 0,62; 3º mista do CT-M9-08 (145/24); 4º notas 8,0/10 | `nota_exata`: (140/19 + 31/5 + 145/24 + 8) ÷ 4 = **62951/9120** = 6,9025… → **6,9**. `nota_arredondada`: (7,4 + 6,2 + 6,0 + 8,0) ÷ 4 = **6,9** |
| CT-M9-12b | `TestCTM9_12b_MediaPonderadaComModalidadesDiferentes` (RF-NOT-10, RN-14) | Os quatro períodos do CT-M9-12, média final `ponderada` com pesos 1, 1, 1 e 2 | `nota_exata`: (140/19 + 31/5 + 145/24 + 2 × 8) ÷ 5 = (16800 + 14136 + 13775 + 36480)/2280 ÷ 5 = **81191/11400** = 7,1220… → **7,1** (irredutível). `nota_arredondada`: (7,4 + 6,2 + 6,0 + 2 × 8,0) ÷ 5 = 35,6 ÷ 5 = 7,12 → **7,1** |
| CT-M9-13 | `TestCTM9_13_PeriodoPorNotasSemNota` (CT-10) | Períodos 6,0; "—" (notas, nenhum avaliado); 8,0; 7,0 | 21 ÷ 3 = **7,0** |
| CT-M9-14 | `TestCTM9_14_MediaDoInstrumento` | Ativos: 6,0; 7,0; 8,0; um ausente; um pendente | **7,0**; lançados 3, ausentes 1, pendentes 1 (o inativo com 2,0 não é passado) |
| CT-M9-15 | `TestCTM9_15_InstrumentoDesativado` (CT-06) | CT-M9-01 com P2 desativado (não passado) | 2,2 ÷ 3 = 0,7333… → **7,3** |
| CT-M9-16 | `TestCTM9_16_FechadoRefeitoDasPartes` | (a) `NotaCongelada` notas com fração 31/50 e contagens de objetivos **zeradas**; (b) mista com contagens 7/12, fração 5/8 e pesos 0,5/0,5; instantâneo Brasil. (c) `NotaCongelada` notas com fração 23/30 (o CT-M9-10) e **instantâneo PY**, com o perfil atual Brasil (a confirmar). (d) `NotaCongelada` notas com 31/50, mas `PeriodoDaLinha.Composicao` atual `objetivos` com 7 `A` em 10 e instrumentos ao vivo diferentes | (a) **6,2**, nunca nil (a armadilha de `notaDaLinha` com contagens zero); (b) **6,0**; os dois iguais ao ao vivo. (c) **3**, pela tabela do instantâneo, e não 7,7 pelo perfil atual. (d) **6,2**: a composição vem só de `nota_fechada`, e a modalidade efetiva atual e os instrumentos ao vivo são ignorados. `FracaoCongelada(29/48)` = (29, 48) e volta |
| CT-M9-17 | `TestCompostaComObjetivosIgualAoM8` | Todas as triplas até 60 objetivos, dois critérios | `NotaDoPeriodoComposta(objetivos)` = `NotaDoPeriodo` |
| CT-M9-18 | `TestCTM9_18_InstrumentoSemNenhumaNota` (especificação, "sem nota lançada para nenhum aluno") | P1 8,0/10 peso 2 (aplicado); P2 peso 2, política `zero`, **a turma toda ausente** (`Aplicado = false`); T1 6,0/10 peso 1. Outra versão: P2 só com dispensas | Nas duas: P2 fora do cálculo de todos, 2,2 ÷ 3 = 0,7333… → **7,3** (e não 4,4); P2 não conta em `Ausentes` nem em `Dispensados` e não é pendência |

**M9b** (reescritos na T15 e de novo na rodada 2, com as respostas da D-82 a D-84 e da D-93 a D-98 e as correções das revisões; toda conta nova ou alterada refeita à mão, em fração exata, e conferida duas vezes). Convenções:
- "Média 5,2" é `MediaFinal{Exata: 26/5, Exibida: 5,2}`, salvo outra exata indicada; "P1 4,0/10" é um instrumento comum aplicado, peso 1, salvo outro peso.
- Aprovação 6,0 pela nota exibida (base `exibida`, D-42), frequência mínima 75% e critério da média anual `nota_exata`, salvo indicação.
- `media` sem indicação tem pesos 1 e 1 e nenhum teto; a elegibilidade é `todos`; no exame, os pesos são 1 e 1.
- "D-93 A" é a resposta do responsável (2026-11-20). O valor da alternativa B, descartada, fica ao lado só como contraprova.
- "Perfil com tabela 1–5" é um perfil de teste com a tabela do modelo PY (1 = [0, 60); 2 = [60, 70); 3 = [70, 80); 4 = [80, 90); 5 = [90, 100]; 0 casas). Os casos com ele testam a regra numa tabela de faixas e **não** são casos do Paraguai: nenhuma fonte mostra recuperação por período lá (parecer do `especialista-metodologia-regional`). Os casos do PY e da AR continuam "a confirmar".

| ID | Teste | Entrada | Esperado |
| --- | --- | --- | --- |
| CT-M9-20 | `TestCTM9_20_Substitutiva` (RN-13) | `substitutiva`. P1 4,0/10 e T1 5,6/10: `P_orig` = (0,4 + 0,56) ÷ 2 = **12/25** = 0,48 (4,8). Recuperação: (a) 7,5/10; (b) 4,0/10 (menor que a média); (c) 4,8/10 (igual); (d) 6,0/10 e 7,0/10, em duas recuperações; (e) ausente; (f) 15/20 (outro máximo); (g) 6,25/10 | (a) max(0,48; 0,75) → **7,5**, `Original` **4,8**, aplicada; (b) **4,8**, não aplicada; (c) **4,8**, não aplicada (igual não supera); (d) vale a melhor, 0,7 → **7,0**; (e) **4,8**, não aplicada, nunca zero; (f) 0,75 → **7,5**; (g) 0,625 → 6,25 → **6,3** (meia unidade para cima) |
| CT-M9-20b | `TestCTM9_20b_SemMediaNaoCriaNota` (D-82, sub-pergunta 1 A) | P1 e T1 com ausência `fora` (outra versão: os dois pendentes): `P_orig` nulo. Recuperação 7,0/10, rodada em `substitutiva`, `media`, `media` com teto 6,0 e `paralela` (recuperação peso 2) | Nas quatro configurações: nota **nil** ("—"), não aplicada, e o período fica fora da média final, como no CT-10 |
| CT-M9-20c | `TestCTM9_20c_Elegibilidade` (D-95) | `substitutiva`, salvo indicação. (a) `todos`, P1 6,5/10 (nota 6,5, acima da aprovação 6,0) e recuperação 9,0/10; (b) o mesmo com `abaixo_da_aprovacao`; (c) `abaixo_da_aprovacao`, P1 4,0 e T1 5,6 (4,8) e recuperação 7,5/10; (d) `abaixo_da_aprovacao`, P1 5,95/10 (exata 5,95, exibida 6,0) e recuperação 9,0/10, nas bases exibida e exata; (e) `abaixo_da_aprovacao`, sem média, recuperação 7,0/10; (f) `paralela` e `abaixo_da_aprovacao`, P1 6,5/10 peso 1 e recuperação 9,0/10 peso 1; (g) o (f) com `todos`; (h) `paralela` e `abaixo_da_aprovacao` na **mista** 0,5/0,5: objetivos 9 `A` em 10 cadastrados (0,9), P1 4,0/10 e recuperação 8,0/10, peso 1; outra versão com `todos` | (a) **9,0**, aplicada (o exemplo da D-95); (b) `Elegivel = false`: **6,5**, a recuperação não vale; no lançamento, 422 `RECUPERACAO_NAO_APLICAVEL` (CT-M9-63); (c) **7,5**; (d) base exibida: 6,0 não está abaixo de 6,0, **não elegível**, fica **6,0** (exata 5,95); base exata: 5,95 < 6,0, elegível, **9,0**; (e) **nil**, não elegível; (f) sem a recuperação, 6,5, não elegível: a recuperação fica fora de `P_notas`, **6,5**; (g) (0,65 + 0,9) ÷ 2 = 0,775 → 7,75 → **7,8**; (h) passada 1, sem a recuperação: (0,9 + 0,4) ÷ 2 = **13/20** = 0,65 → 6,5, não está abaixo de 6,0, **não elegível**: **6,5**. A implementação errada, que decidisse pela parte das provas (4,0, elegível): parcela (0,4 + 0,8) ÷ 2 = 0,6 e período (0,9 + 0,6) ÷ 2 = 0,75 → 7,5. Com `todos`: **7,5** |
| CT-M9-20d | `TestCTM9_20d_SubstitutivaComTeto` (D-98 a) | `substitutiva`, teto 6,0. P1 4,0 e T1 5,6 (`P_orig` 0,48), salvo indicação. Recuperação: (a) 9,0/10; (b) 5,5/10; (c) P1 6,5/10 (6,5) e recuperação 9,0/10; (d) 6,0/10 | (a) max(0,48; 0,9) → 9,0 → **6,0**, limitada, aplicada (o exemplo da D-98); (b) **5,5**, aplicada, não limitada; (c) min(6,0; 9,0) = 6,0 < 6,5: fica **6,5**, não aplicada, `LimitadaAoTeto` (D-93 A), e `Valor` = 0,65, o original; (d) **6,0**, igual ao teto, não limitada |
| CT-M9-21 | `TestCTM9_21_RecuperacaoNaMista` (D-83 A) | Mista 0,5/0,5: objetivos 5 `A` e 5 `NA` em 10 cadastrados (0,5); notas P1 4,0/10 (0,4); `P_orig` = 0,45 (4,5). (a) `substitutiva`, recuperação 7,0/10; (b) `media`, 7,0/10; (c) `media` com teto 6,0, 10,0/10; (d) `paralela`, recuperação 7,0/10 peso 1; (e) `substitutiva`, objetivos todos `NAV` (composição reduzida, só notas: 0,4) e recuperação 7,0/10 | (a) max(0,45; 0,70) → **7,0**, o bimestre inteiro; contraprova "só a parte das provas" (D-83 B, descartada): (0,5 + 0,7) ÷ 2 = 0,6 → 6,0; (b) (0,45 + 0,70) ÷ 2 = 0,575 → 5,75 → **5,8**; (c) (0,45 + 1,0) ÷ 2 = 0,725 → 7,25 → **6,0**, limitada ao teto; (d) `P_notas` = (0,4 + 0,7) ÷ 2 = 0,55; mista (0,5 + 0,55) ÷ 2 = 0,525 → 5,25 → **5,3**; (e) **7,0**, ainda `Reduzida` |
| CT-M9-21b | `TestCTM9_21b_SubstitutivaComTabela` (perfil com tabela 1–5) | Perfil com tabela 1–5, aprovação 2, `substitutiva`. P1 29/50 (0,58, nota 1). Recuperação: (a) 13/20 (0,65); (b) 59/100 (0,59) | (a) 0,65 → faixa [60, 70) → **2**, aprovado, `Original` **1** preservado; (b) 0,59 → faixa [0, 60) → **1**: o percentual subiu e a nota não, **não aplicada** |
| CT-M9-22 | `TestCTM9_22_Paralela` (RN-13) | `paralela`. P1 4,0/10 e T1 5,6/10, peso 1 cada; recuperação com peso 2. (a) recuperação 7,5/10; (b) recuperação pendente; (c) ausente; (d) mista 0,5/0,5 com objetivos 0,5 e, nas notas, **só P1 (ausente, `fora`), sem T1**, e recuperação 7,0/10 | (a) (0,4 + 0,56 + 0,75 × 2) ÷ 4 = 2,46 ÷ 4 = **0,615** → 6,15 → **6,2**, `Avaliados = 3` (P1, T1 e a recuperação); (b) **4,8**, `Avaliados = 2`; (c) **4,8**, nunca zero (contraprova com zero, D-82 sub-pergunta 2 B, descartada: 0,96 ÷ 4 = 0,24 → 2,4), `Avaliados = 2`, e a recuperação não conta em `Ausentes`; (d) nenhum instrumento comum entra, e a recuperação não forma sozinha a parcela das notas: `Valor` nil e `Avaliados = 0` (o `CHECK` do fechamento), **5,0** só pelos objetivos, `Reduzida` |
| CT-M9-23 | `TestCTM9_23_MesmosLancamentosEmTodasAsFormas` | P1 4,0/10 e T1 5,6/10, peso 1 cada; recuperação 7,5/10, peso 2 no instrumento | `nenhuma` **4,8** (a recuperação é ignorada, com aviso); `substitutiva` **7,5**; `substitutiva` com teto 6,0: **6,0**, limitada; `paralela` **6,2**; `media` (0,48 + 0,75) ÷ 2 = 0,615 → **6,2**; `media` com teto 6,0: 6,15 → **6,0**, limitada; `media` 2 e 1: (0,96 + 0,75) ÷ 3 = 0,57 → **5,7**. Trocar a forma com o período aberto muda a nota; com o período fechado, não muda (CT-M9-39) |
| CT-M9-24 | `TestCTM9_24_ExameBrasil` (D-84 A) | `nota_do_exame`, 1 oportunidade. Média 5,2, frequência total 90%, salvo indicação. (a) exame 6,5/10; (b) 5,5/10; (c) ausente; (d) média 6,0 com exame 9,0 lançado; (e) frequência 70% e exame 7,0/10; (f) `permiteReprovacao = false`, média 3,0; (g) 2 oportunidades, 5,5 e 6,5; outra versão, ausente e 6,0; outra, 6,5 e 9,0; (h) 59,5/100, nas bases exibida e exata; (i) nenhum período com nota; (j) `exameOportunidades = 0` com exame 9,0 lançado; (k) média 7,0 e frequência 70%; (l) um período da linha aberto; (m) nota própria 4,0 (D-98 c): média 2,0 e exame 5,0/10; a mesma entrada na `media_com_exame` com nota própria 4,0; (n) `exameOportunidades = 0` e nenhum exame recebido; (o) 2 oportunidades: dispensado na 1ª e 6,5 na 2ª; (p) oportunidade 1 recebida duas vezes, 5,5 e depois 6,5 (dado incoerente); (q) perfil com conceitos "Insuficiente" a partir de 0 e "Suficiente" a partir de 6,0, com a entrada (a); (r) nota própria 4,0, média 5,5 (exata 11/2) e exame 4,5/10 | (a) **aprovado**, final **6,5**, calculada 5,2, `AprovadoEm = 1`; (b) **reprovado_nota**, final **5,2**, exame 5,5 ao lado; (c) **reprovado_nota**, final 5,2; (d) `aprovado_na_media`, **aprovado** com **6,0**; `Oportunidades` = [{1, nota 9,0, `Aprova` false}] e `AprovadoEm = 0`; (e) final **7,0**, **reprovado_frequencia** (D-84, sub-pergunta 1 A); (f) `sem_reprovacao`, **promovido**; (g) **aprovado na 2ª**, com **6,5**; ausente e 6,0: aprovado na 2ª com **6,0** (a borda inclui); 6,5 e 9,0: aprovado na 1ª com **6,5**, e a 2ª é ignorada; (h) 0,595 → exata 5,95, exibida **6,0**: base exibida, **aprovado** com 6,0; base exata, 5,95 < 6,0, **reprovado_nota** com 5,2; (i) `sem_media`, **sem_dados**; (j) `desligado`, **reprovado_nota** com 5,2; (k) `aprovado_na_media`, **reprovado_frequencia** (o exame não corrige falta); (l) `periodos_abertos`, **em_curso**, final 5,2; (m) `nota_do_exame`: 5,0 ≥ 4,0, **aprovado com 5,0**; `media_com_exame`: (2,0 + 5,0) ÷ 2 = 3,5 < 4,0, **reprovado_nota**, final 2,0; (n) `Exame` **nil**, e a `NotaFinal` é igual, campo a campo, à do M8 (`DeepEqual`); (o) a dispensa vale ausência: **aprovado na 2ª** com **6,5**; (p) vale a primeira (5,5), e a outra fica `Ignorada`: **reprovado_nota** com 5,2; (q) o conceito da linha é **"Suficiente"**, o da nota final 6,5 depois do exame, e não "Insuficiente", o da média 5,2 (passo 4b); (r) 4,5 ≥ 4,0 aprova, mas 4,5 < 5,5: **aprovado**, final **5,5** e `Comparada` a da média (D-93 A, rodada 3; com a B, descartada, 4,5) |
| CT-M9-25 | `TestCTM9_25_ExamePY` (PY-05), **a confirmar** | PY, `nota_do_exame`, 2 oportunidades (a quantidade, 1 ou 2, **a confirmar**). Etapas 1 e 1 (média final 1). 1ª oportunidade 29/50 (58%); 2ª 36/50 (72%). Variante com `limitada_a_aprovacao`, **sem fonte, a confirmar** | 1ª: 58% → **1**, continua reprovado. 2ª: 72% → faixa [70, 80) → **3**, **aprovado com 3**, `AprovadoEm = 2`; a média 1 fica guardada. Variante: **aprovado com 2** |
| CT-M9-26 | `TestCTM9_26_ExameAR` (AR-05), **a confirmar** | AR (1–10, 0 casas, tabela, aprovação 7), 2 oportunidades. Média final 5. (a) `nota_do_exame` sem nota própria: 1ª 6/10, 2ª 8/10; (b) `nota_do_exame` com nota própria 4 (D-98 c; regra da Província de Buenos Aires na Res. 587/11, revogada pela 1650/24, vigência **a confirmar**): 1ª 6/10, 2ª 8/10 lançada; (c) média final 2 e 1ª 5/10, com nota própria 4, em `nota_do_exame` e em `media_com_exame`, nas bases exibida e exata; (d) `nota_do_exame` com nota própria 4, média final 5 e 1ª 4/10 | (a) 1ª: 60% → faixa [55, 65) → **6**, reprovado; 2ª: 80% → faixa [75, 85) → **8**, **aprovado com 8**; a média 5 fica guardada; (b) 6 ≥ 4: **aprovado na 1ª com 6**, e a 2ª fica `Ignorada`; (c) `nota_do_exame`: 5 ≥ 4, **aprovado com 5**; `media_com_exame`: (2 + 5) ÷ 2 = 3,5 → exibida **4** (0 casas, meia unidade para cima): base exibida, 4 ≥ 4, **aprovado com 4**; base exata, 3,5 < 4, **reprovado_nota** com 2. Com 0 casas, o exemplo da D-98 c (3,5 reprovado) só vale na base exata; (d) 40% → faixa [35, 45) → 4 ≥ 4 aprova, mas 4 < 5: **aprovado**, final **5** (D-93 A, rodada 3; com a B, 4); a confirmar |
| CT-M9-27 | `TestCTM9_27_OrdemAjusteExame` (D-43) | Ajuste limitado a ±1; calculada 5,2. (a) ajuste 5,7 e exame 6,5/10, `nota_do_exame`; (b) ajuste 6,0 e exame 6,5 lançado; (c) `media_com_exame` com nota própria 5,0, ajuste 5,7 e exame 6,5 | (a) o exame parte de 5,7 (reprovado) e aprova com **6,5**; calculada 5,2 e ajuste 5,7 na memória; (b) aprovado pelo ajuste, com **6,0**, `aprovado_na_media`; (c) (5,7 + 6,5) ÷ 2 = **6,1**, aprovado: a base é o ajuste, e não a calculada |
| CT-M9-33 | `TestCTM9_33_MediaSemTeto` (RN-13, "média aritmética" da D-82 B; pesos da D-98 b) | `media`, sem teto, pesos 1 e 1 salvo indicação. `P_orig` 0,48 = 12/25 (P1 4,0 e T1 5,6), salvo indicação. Recuperação: (a) 8,0/10; (b) 3,0/10 (menor que a média); (c) ausente; (d) 4,8/10 (igual); (e) só P1 4,0/10 (`P_orig` 0,4) e recuperação 8,0/10; (f) três instrumentos 4/10, 5/10 e 5/10 (`P_orig` = 14/30 = **7/15**, nota 4,7) e recuperação 6,0/10; (g) recuperação 6,5/10; (h) pesos 2 e 1, recuperação 8,0/10; (i) pesos 1 e 2, recuperação 8,0/10; (j) pesos 2 e 1, recuperação 3,0/10; (k) o (a) com os pesos **0 e 0** no `PerfilEfetivo` (perfil montado à mão) | (a) (0,48 + 0,80) ÷ 2 = 0,64 → **6,4**; (b) (0,48 + 0,30) ÷ 2 = 0,39 → 3,9 < 4,8: fica **4,8**, não aplicada (D-93 A; com a B, **3,9**); (c) **4,8**; (d) **4,8**, não aplicada; (e) (0,4 + 0,8) ÷ 2 = 0,6 → **6,0** (o exemplo da D-82); (f) (7/15 + 9/15) ÷ 2 = **8/15** = 0,5333… → **5,3**; contraprova errada, arredondando antes: (4,7 + 6,0) ÷ 2 = 5,35 → 5,4; (g) (0,48 + 0,65) ÷ 2 = 0,565 → 5,65 → **5,7** (meia unidade para cima); (h) (2 × 12/25 + 20/25) ÷ 3 = **44/75** = 0,58666… → 5,8666… → **5,9**; (i) (12/25 + 2 × 20/25) ÷ 3 = **52/75** = 0,69333… → **6,9**; (j) (2 × 0,48 + 0,3) ÷ 3 = 1,26 ÷ 3 = 0,42 → 4,2 < 4,8: fica **4,8**, não aplicada (D-93 A); (k) `PesoEfetivo` dá 1 e 1: (0,48 + 0,80) ÷ 2 = 0,64 → **6,4**, o mesmo do (a), sem divisão por zero |
| CT-M9-34 | `TestCTM9_34_MediaComTeto` (RN-13, "média com teto" da D-82 B) | `media`, pesos 1 e 1, teto 6,0. P1 4,0/10 (`P_orig` 0,4), salvo indicação. Recuperação: (a) 8,0/10; (b) 10,0/10; (c) 6,0/10; (d) 2,0/10; (e) P1 6,5/10 (`P_orig` 0,65, acima do teto) e recuperação 9,0/10; (f) ausente; (g) P1 4,5/10 e recuperação 6,0/10; (h) P1 4,5/10 e recuperação 7,6/10; (i) P1 4,5/10 e recuperação 7,58/10; (j) nota anual (`CalcLinhaAnual`, `nota_exata`, média simples): 1º período o (i); 2º por notas, P1 6,08/10 (exata 6,08, exibida 6,1); 3º e 4º "—" | (a) (0,4 + 0,8) ÷ 2 = 0,6 → **6,0**, igual ao teto: **não** limitada, aplicada; (b) 0,7 → 7,0 → **6,0**, limitada (o exemplo da D-82); (c) 0,5 → **5,0**, abaixo do teto, aplicada; (d) 0,3 → 3,0 < 4,0: fica **4,0**, não aplicada (D-93 A; com a B, **3,0**); (e) (0,65 + 0,9) ÷ 2 = 0,775 → 7,75 → 6,0 < 6,5: fica **6,5**, não aplicada, `LimitadaAoTeto`, e `Valor` = 0,65, o original (D-93 A; com a B, **6,0**); (f) **4,0**; (g) (0,45 + 0,6) ÷ 2 = 0,525 → 5,25 → **5,3**; (h) (0,45 + 0,76) ÷ 2 = 0,605 → exata 6,05 > 6,0 → `Exata` = **6** (6/1), exibida **6,0**, limitada: o teto compara a exata, e não a exibida (6,05 seria exibida 6,1); (i) (0,45 + 0,758) ÷ 2 = 0,604 = **151/250** → nota exata 151/25 = 6,04 > 6,0 → `Exata` **6**, exibida **6,0**, `LimitadaAoTeto`; (j) (6 + 6,08) ÷ 2 = 6,04 → **6,0**; a implementação errada, que levasse a exata da conta (6,04) para a média anual: (6,04 + 6,08) ÷ 2 = 6,06 → 6,1 |
| CT-M9-34b | `TestCTM9_34b_RecuperacaoPorMediaComTabela` (perfil com tabela 1–5) | Perfil com tabela 1–5, aprovação 2. (a) `media` com teto 2: P1 29/50 (0,58, nota 1) e recuperação 20/20 (1,0, nota 5); (b) `media` com teto 2: P1 11/20 (0,55, nota 1) e recuperação 31/50 (0,62, nota 2); (c) `media` sem teto: P1 9/20 (0,45, nota 1) e recuperação 40/50 (0,80, nota 4); (d) `media` com teto 2: P1 37/50 (0,74, nota 3, acima do teto) e recuperação 20/20 (1,0) | (a) (0,58 + 1,0) ÷ 2 = 0,79 → faixa [70, 80) → 3 → **2**, limitada e aplicada; `Valor` = 0,79 com a marca, e `FaixaUsada` não informada (`Aplicada && LimitadaAoTeto`); limitar o percentual a qualquer valor da faixa da nota 2, [60%, 70%), dá o mesmo **2** ([3.9](#39-recuperação-do-período-m9b)); (b) (0,55 + 0,62) ÷ 2 = 0,585 → **1**, não aplicada; pela média das notas (D-89 B, descartada): (1 + 2) ÷ 2 = 1,5 → 2; (c) (0,45 + 0,80) ÷ 2 = 0,625 → **2**; pela média das notas: (1 + 4) ÷ 2 = 2,5 → 3; (d) (0,74 + 1,0) ÷ 2 = 0,87 → faixa [80, 90) → 4 → teto 2 < 3: fica **3**, não aplicada, `LimitadaAoTeto`; `Valor` = 0,74, o original, e a faixa usada **aparece**: a de [70, 80) (rodada 3, item 3) |
| CT-M9-34c | `TestCTM9_34c_MediaComTabelaAR` (AR), **a confirmar** | AR (1–10, 0 casas, tabela de 10 faixas, aprovação 7). `media` sem teto. P1 9/20 (0,45, nota 5) e recuperação 8/10 (0,80, nota 8) | (0,45 + 0,80) ÷ 2 = 0,625 → faixa [55, 65) → **6**, **reprovado**. Pela média das notas (D-89 B, descartada): (5 + 8) ÷ 2 = 6,5 → 7, aprovado. O resultado vira, como no CT-M9-11: a regra da D-89 fica a confirmar com cada escola de tabela (parecer do `especialista-metodologia-regional`) |
| CT-M9-35 | `TestCTM9_35_ExameMediaComExame` (D-84 C, D-97, D-98 b) | `media_com_exame`, nota própria 5,0, pesos 1 e 1, aprovação do ano 6,0, `nota_exata`, 1 oportunidade, salvo indicação. (a) média 5,2 e exame 6,5/10; (b) média exata **103/20** (5,15, exibida 5,2) e exame 6,5, com `nota_exata` e com `nota_arredondada`; (c) média 3,0 e exame 6,0; (d) média 5,8 e exame 4,4; (e) 2 oportunidades, média 5,2, exames 3,0 e 5,0; (f) média 4,0 e exame 6,0; (g) média 4,0 e exame 5,95/10, nas bases exibida e exata, e depois com `nota_arredondada`; (h) média 3,5 e exame 6,5, pesos 6 e 4, e depois 1 e 1; (i) nota própria nula (= aprovação do ano, 6,0), média 5,2 e exame 6,5; (j) o (a) com os pesos do exame **0 e 0** no `PerfilEfetivo` | (a) (5,2 + 6,5) ÷ 2 = 5,85 → **5,9**, aprovado (o exemplo da D-84); (b) `nota_exata`: (103/20 + 130/20) ÷ 2 = **233/40** = 5,825 → **5,8**; `nota_arredondada`: (5,2 + 6,5) ÷ 2 = 5,85 → **5,9** (o exemplo da D-97); aprovado nos dois; (c) (3,0 + 6,0) ÷ 2 = 4,5 < 5,0: **reprovado_nota**, final **3,0** (D-93 A, item 2; com a B, 4,5); (d) (5,8 + 4,4) ÷ 2 = 5,1 ≥ 5,0: **aprovado**, final **5,8** (D-93 A; com a B, **5,1**); (e) 1ª: (5,2 + 3,0) ÷ 2 = 4,1, reprovado; 2ª: (5,2 + 5,0) ÷ 2 = 5,1 ≥ 5,0, **aprovado na 2ª**, mas 5,1 < 5,2: final **5,2** (D-93 A; com a B, 5,1). Cada oportunidade faz a conta com a média, e não com o exame anterior; (f) (4,0 + 6,0) ÷ 2 = **5,0**, aprovado (a borda inclui); (g) `nota_exata`: (4,0 + 5,95) ÷ 2 = 4,975 → exibida 5,0: base exibida, **aprovado** com **5,0**; base exata, 4,975 < 5,0, **reprovado_nota** com **4,0**; `nota_arredondada`: o exame entra por 6,0, (4,0 + 6,0) ÷ 2 = 5,0, **aprovado com 5,0** nas duas bases; (h) pesos 6 e 4: (3,5 × 6 + 6,5 × 4) ÷ 10 = 47/10 = 4,7 < 5,0, **reprovado_nota**, final 3,5; pesos 1 e 1: (3,5 + 6,5) ÷ 2 = **5,0**, **aprovado com 5,0** (o exemplo da D-98 b); (i) 5,9 < 6,0: **reprovado_nota**, final 5,2; (j) `PesoEfetivo` dá 1 e 1: **5,9**, aprovado, o mesmo do (a), sem divisão por zero |
| CT-M9-36 | `TestCTM9_36_ExameLimitadoAAprovacao` (D-84 D) | `limitada_a_aprovacao`, aprovação 6,0, 1 oportunidade. Média 5,2. Exame: (a) 6,5/10; (b) 5,5/10; (c) 6,0/10; (d) 59,5/100, nas bases exibida e exata | (a) **aprovado com 6,0**, `Comparada` = 6,0, exame 6,5 ao lado (o exemplo da D-84); (b) **reprovado_nota**, final 5,2; (c) **aprovado com 6,0**; (d) base exibida: 5,95 → 6,0 ≥ 6,0, **aprovado com 6,0**; base exata: 5,95 < 6,0, **reprovado_nota** com 5,2 |
| CT-M9-37 | `TestCTM9_37_ExameNaDisciplinaPorObjetivos` (D-83 A) | Quatro bimestres por objetivos, 10 cadastrados em cada: 5 `A`, 5 `A`, 6 `A` e 5 `A` (notas 5,0; 5,0; 6,0; 5,0). `nota_do_exame`, 1 oportunidade; exame 7,0/10. Rodado com `nota_exata` e `nota_arredondada` | Média (5 + 5 + 6 + 5) ÷ 4 = **21/4** = 5,25 → **5,3**, reprovado, exame aplicável; **aprovado com 7,0**, calculada 5,3. O mesmo nos dois critérios da média anual |
| CT-M9-38 | `TestCTM9_38_ReaberturaDepoisDoExame` (D-84, sub-pergunta 2 A) | Antes: média 5,2 e exame 6,5/10 (`nota_do_exame`): aprovado com 6,5. Depois da reabertura de um bimestre: (a) refechado, média 5,6; (b) refechado, média 6,1; (c) ainda aberto, média ao vivo 5,6; (d) refechado, média 5,6, com exames 5,5 (1ª) e 6,5 (2ª); (e) `media_com_exame` (nota própria 5,0), refechado com média 5,6 | (a) **aprovado com 6,5**: o exame continua valendo; (b) **aprovado com 6,1**, `aprovado_na_media`: o exame não conta e fica só na memória; (c) **em_curso**, final 5,6, `periodos_abertos`; (d) **aprovado na 2ª**, com **6,5**; (e) (5,6 + 6,5) ÷ 2 = 6,05 → **6,1**, aprovado (antes, 5,9: a conta é refeita com a média nova) |
| CT-M9-39 | `TestCTM9_39_FechadoComRecuperacaoRefeitoDasPartes` | `NotaCongelada` por notas, instantâneo no formato 2. (a) `PercentualNotas` 12/25 e `PercentualRecuperacao` 3/4, instantâneo `substitutiva`, perfil atual `nenhuma`; (b) 2/5 e 1/1, instantâneo `media` com teto 6,0; (c) 7/15 e 3/5, instantâneo `media` sem teto; (d) 12/25, sem recuperação, instantâneo no formato 1; (e) mista congelada 0,5/0,5, objetivos 5 de 10, notas 2/5 e recuperação 7/10, `substitutiva`; (f) os dados de (a) com o perfil atual `media` com teto 6,0; (g) 13/20 (6,5), sem fração de recuperação (aluno não elegível no fechamento), instantâneo `substitutiva` com `abaixo_da_aprovacao` | (a) **7,5**, `Original` **4,8**: a forma vem do instantâneo; (b) (0,4 + 1) ÷ 2 = 0,7 → **6,0**, limitada; (c) (7/15 + 9/15) ÷ 2 = 8/15 → **5,3**; (d) **4,8** (o formato 1 vale `nenhuma`); (e) `P_orig` 0,45 → **7,0**; (f) **7,5**, e não (0,48 + 0,75) ÷ 2 = 0,615 → 6,15 → 6,0: o perfil atual não muda o período fechado; (g) **6,5** |
| CT-M9-39b | `TestCTM9_39b_ValidarRecuperacaoEExame` | Brasil (0–10, 1 casa) e perfil com tabela 1–5 (0 casas). (a) forma `"media_com_teto"` (o nome antigo); (b) teto 6,0 com `paralela`, e com `nenhuma`; (c) `substitutiva` com teto 6,0; (d) teto 11,0; (e) teto 6,05; (f) teto 11,05; (g) tabela 1–5: teto 2,5; teto 5,5; (h) tabela com as notas 1, 3 e 5: teto 4; teto 3,5; (i) pesos da recuperação −1 ou 11; pesos 0; pesos 2 e 1 com `substitutiva`; (j) elegibilidade `"metade"`; `abaixo_da_aprovacao` com `nenhuma`; (k) `exameOportunidades` 4 ou −1; (l) nota própria 11,0; 5,05; 2,5 na tabela 1–5; nota própria com `limitada_a_aprovacao`; (m) pesos do exame 6 e 4 com `nota_do_exame`, e com `media_com_exame`; (n) `""` e 0 em todos os campos novos (perfil do M8 montado à mão); (o) no serviço: ajuste por série com o bloco `media` e teto 11,0; (p) tabela 1–5 com teto 2; Brasil `media` com teto 6,0 e pesos 2 e 1; nota própria 4,0 com `nota_do_exame` | (a) `valor_desconhecido` em `recuperacao.periodo`; (b) `nao_permitido` em `recuperacao.teto` nas duas; (c) válido (D-98 a); (d) `fora_da_escala`; (e) `casas_demais`; (f) `fora_da_escala` (vem antes de `casas_demais`); (g) `casas_demais`; `fora_da_escala`; (h) `fora_da_tabela` (novo); `casas_demais` (vem antes de `fora_da_tabela`); (i) `fora_do_intervalo`; válido, vale 1 (o 0 explícito no corpo da API dá 400, CT-M9-63); `nao_permitido`; (j) `valor_desconhecido`; `nao_permitido`; (k) `fora_do_intervalo` em `exame.oportunidades`; (l) `fora_da_escala`; `casas_demais`; `casas_demais`; `nao_permitido`; (m) `nao_permitido`; válido; (n) válido, e o efetivo tem todos os padrões; (o) erro em `ajustesSerie.0.recuperacao.teto`, `fora_da_escala`, conferido sobre o efetivo da série; (p) válidos |

**M9c:**

| ID | Teste | Entrada | Esperado |
| --- | --- | --- | --- |
| CT-M9-30 | `TestCTM9_30_PendenciaRegistrar` (D-44, provisório D-85) | `registrar`, máximo 2. Matemática e Ciências reprovadas por nota, as outras aprovadas, frequência total 90% | Geral **promovido_com_pendencia**, pendentes [Matemática, Ciências]; cada uma `reprovado_nota` com `pendente` |
| CT-M9-31 | idem, limites | (a) 3 reprovadas; (b) 1 reprovada e frequência 70%; (c) `nao_permitir` com 1 reprovada | (a) **reprovado_nota**; (b) **reprovado_frequencia**; (c) **reprovado_nota** (como hoje) |
| CT-M9-32 | `TestCTM9_32_PendenciaDepoisDoExame` | Matemática reprovada, aprovada no exame; Ciências reprovada | Pendente só Ciências |

### 12.2 Integração (PostgreSQL real)

| ID | Teste | Verifica |
| --- | --- | --- |
| CT-M9-40 | `TestMigracao19Reversivel`, `TestMigracao19DownRecusaDadoQuePerderia`, `TestMigracao19Restricoes`, `TestMigracao19FracaoGrande` | `up`/`down`/`up`; recusa com instrumento e com pesos padrão da mista diferentes de 0,5/0,5; `CHECK` de valor, ausência e dispensa (exatamente uma), pesos do perfil e do período, frações inteiras (`trunc`), fração nula se e só se `instrumentos_avaliados = 0`, fração nula no período por objetivos, e o gatilho do máximo. **Fração grande:** `FracaoCongelada` de 12 instrumentos com máximos primos inteiros (997, 991, 983, 977, 971, 967, 953, 947, 941, 937, 929, 919; denominador de cerca de 37 dígitos) e de 12 com máximos de 2 casas cujos centésimos são primos distintos perto de 100.000 (cerca de 61 dígitos) grava em `nota_fechada` e volta como a mesma fração |
| CT-M9-41 | `TestModalidadePorPeriodo` | Sem linha → padrão; sem linha com a padrão `mista` → os pesos padrão do perfil; troca com o período vazio aceita; com `A` → `MODALIDADE_COM_LANCAMENTO`; com nota, com ausência só ou com dispensa só → idem; fechado → `PERIODO_FECHADO`; fora das permitidas → `MODALIDADE_NAO_PERMITIDA`; auditoria |
| CT-M9-42 | `TestLancamentoIncompativel` | `PUT /notas` em período por objetivos e `PUT /avaliacoes` em período por notas → `MODALIDADE_INCOMPATIVEL`; a mista aceita os dois |
| CT-M9-43 | `TestLoteNotasTransacional` (CT-35, CT-32) | Lote de 5 com um 10,5 → nada gravado, nada auditado; reenvio igual → nenhuma auditoria; limpar → linha apagada e auditada |
| CT-M9-44 | `TestPrimeiroLancamentoTravaPerfil` | Qualquer lançamento trava, com auditoria: (a) o primeiro valor; (b) a primeira ausência sozinha, em instrumento com política `fora` e com política `zero`; (c) a primeira dispensa sozinha. Depois de travado, mudar a modalidade padrão → `PERFIL_TRAVADO` |
| CT-M9-45 | `TestMaximoReduzidoComNotaAcima` | Máximo de 10 para 8 com nota 9 → `NOTA_ACIMA_DO_MAXIMO`; o gatilho recusa o `UPDATE` direto |
| CT-M9-46 | `TestFechamentoPorNotas` | `NOTA_PENDENTE` com um aluno sem nota; depois de "ausente", fecha; o mesmo com "dispensado" (o aluno que entrou depois da prova, provisório da D-88): fecha, e a média dele não tem a prova; `nota_fechada` com `notas`, 31/50 e a nota 6,2; `PUT /notas` e `PATCH /instrumentos` → `PERIODO_FECHADO`; instrumento sem nenhuma nota (só ausências) não bloqueia e aparece em `instrumentosSemNota` |
| CT-M9-47 | `TestReaberturaPorNotas` | Reaberto: lido ao vivo na mesma modalidade; nota alterada; fechado de novo congela o valor novo; as linhas antigas ficam |
| CT-M9-48 | `TestQuadroEBoletimComNotas` | O CT-M9-12 gravado pela API: quadro com 6,9 e as modalidades; boletim JSON com `memoriaNotas`; HTML com o bloco; turma só por objetivos com o HTML igual ao de antes |
| CT-M9-49 | `TestCopiarInstrumentos` (RF-NOT-09) | Copia tipo, referência, peso, máximo e política, sem notas; data deslocada e limitada; origem fora do alcance → 404 |
| CT-M9-50 | `TestAnaliseSoPorObjetivos` | G3 e G6 de período por notas: "não se aplica"; objetivos de período por notas fora do alerta "objetivos críticos" |
| CT-M9-51 | `TestFechamentoNotasNaTransacao` | Falha forçada na gravação de `nota_fechada` → nada gravado (regra 9) |
| CT-M9-59 | `TestMigracao20Reversivel`, `TestMigracao20DownRecusaDadoQuePerderia`, `TestMigracao20Restricoes` (M9b) | `up`/`down`/`up`; o `down` recusa com instrumento de recuperação ou de exame, com perfil com qualquer item do M9b fora do padrão, com ajuste por série com qualquer coluna nova preenchida, com fração de recuperação congelada e com fechamento de instantâneo no formato 2; `CHECK` do teto só na `substitutiva` e na `media`, dos pesos de 1 a 10 e iguais a 1 fora da forma que os usa, da elegibilidade com `nenhuma`, da nota própria fora da `limitada_a_aprovacao`, do bloco inteiro na série (`num_nulls` 0 ou 4), teto e nota própria dentro da escala, exame sem período e sem peso, oportunidade única por vínculo, ausência sempre `fora` na recuperação e no exame, fração de recuperação inteira e nula no período por objetivos |
| CT-M9-60 | `TestExameFluxo` (M9b) | `PERIODOS_ABERTOS`; `EXAME_DESLIGADO`; `EXAME_NAO_APLICAVEL` para o aprovado na média, o sem média, o reprovado só por frequência e o promovido (D-60); 2ª oportunidade para quem passou na 1ª → `EXAME_NAO_APLICAVEL`; `dispensado` → `DADOS_INVALIDOS`; o aluno reprovado por nota e por frequência é listado com `reprovadoPorFrequencia`; o CT-M9-37 gravado pela API (exame na disciplina por objetivos); quadro e boletim com `exame` nas três formas (CT-M9-24 a, 35 a, 36 a) |
| CT-M9-61 | `TestRecuperacaoCongelada` (M9b) | `substitutiva` congelada no fechamento: `notas_*` sem a recuperação e a fração da melhor; `paralela` sem fração de recuperação; mudar a forma para `paralela`, ou o teto de 6,0 para 5,0, não muda o período fechado e muda o aberto; a auditoria do fechamento traz a forma, o teto e os dois valores (RN-13) |
| CT-M9-62 | `TestInstantaneoFormato1LidoComoSemRecuperacao`, `TestInstantaneoBrasilContinuaFormato1` (M9b) | Fechamentos anteriores ao M9b valem com todos os itens do M9b no padrão; `CodificarInstantaneo` do perfil Brasil, e de qualquer perfil com os itens do M9b no padrão, grava o formato 1, byte a byte igual ao de antes; com um item fora do padrão, grava o formato 2 com os dez campos, e a volta dá o mesmo perfil. **Peso 0** (rodada 3, item 4): um perfil com os itens do M9b no padrão e os quatro pesos em 0 grava o **formato 1**, byte a byte igual ao do mesmo perfil com os pesos em 1 (`PesoEfetivo` conta o 0 como padrão); um perfil com `media` e teto 6,0 e os pesos em 0 grava o formato 2 com `"recuperacaoPesoPeriodo":1`, `"recuperacaoPesoRecuperacao":1`, `"examePesoMedia":1` e `"examePesoExame":1`, e nunca 0 |
| CT-M9-63 | `TestRecuperacaoLancamento` (M9b) | `RECUPERACAO_DESLIGADA` com a forma `nenhuma`; `MODALIDADE_INCOMPATIVEL` em período por objetivos (D-94 A); `politicaAusencia: "zero"` → 400; `dispensado` → 400; ausência aceita e fora do cálculo; data depois do fim do período aceita; a recuperação não gera `NOTA_PENDENTE` nem entra em `instrumentosSemNota`; cópia com a forma `nenhuma` no destino → `RECUPERACAO_DESLIGADA`, nada copiado. **Elegibilidade (D-95):** com `abaixo_da_aprovacao`, a nota de recuperação do aluno com 6,5 (aprovação 6,0) → 422 `RECUPERACAO_NAO_APLICAVEL` e nada do lote gravado; a do aluno com 4,8 → aceita, nota 7,5; um lote que baixa a P1 do aluno de 6,5 para 5,0 e lança a recuperação na mesma ida → aceito (a conferência usa a nota recalculada no lote); limpar a recuperação de quem deixou de poder fazê-la → aceito. **Perfil:** peso 0 explícito no `PUT /perfil` → 400 `fora_do_intervalo` |
| CT-M9-66 | `TestRegrasDoExamePorLinha` (M9b, ressalva R3 do `guardiao-calculo`) | Na mesma turma, Matemática fecha o último bimestre com o perfil em `nota_do_exame` e 1 oportunidade; a administração muda o perfil para `media_com_exame`, nota própria 5,0 e 2 oportunidades; Ciências fecha depois. Aluno com média 5,2 nas duas e exame 6,5 na 1ª: Matemática **aprovado com 6,5** (A, pelo instantâneo dela) e 2ª oportunidade → `OPORTUNIDADE_INVALIDA`; Ciências **aprovado com 5,9** (C, pelo instantâneo dela) e 2ª aceita. O `GET /exames` de cada disciplina mostra a sua regra (`regra`), e a tela do perfil mostra o aviso de [3.10](#310-exame-final-m9b) |
| CT-M9-64 | `TestReaberturaDepoisDoExame` (M9b, D-84 sub-pergunta 2 A) | O CT-M9-38 (a), (b) e (c) pela API: reabrir não apaga as notas do exame; com o bimestre aberto, `PUT /exames` → `PERIODOS_ABERTOS` e o quadro em curso; refechado, o exame volta a valer ou deixa de contar |
| CT-M9-65 | `TestMinimoNotaDeRecuperacaoEExame` (M9b, ADR-0018 item 3) | Com a configuração da matriz tentando desligar `notas.grade` e `notas.exame`, a nota nova, alterada e limpa da recuperação e do exame é auditada, com valor anterior e novo, `alunos_ids`, dispositivo e a cadeia HMAC; a mudança da forma, do teto e das regras do exame no perfil e nos ajustes por série também |
| CT-M9-70 | `TestInformeObrigatorio` (M9c) | `INFORME_PENDENTE` no fechamento; depois de escrever, fecha; informe de período fechado → `PERIODO_FECHADO`; boletim impresso com o texto |

### 12.3 Autorização (os 404 primeiro)

| Teste | Esperado |
| --- | --- |
| `TestNotasProfessorSemVinculo404` | `GET /turmas/{id}/notas`, `GET /instrumentos`, `PUT /notas`, `GET /modalidades` de turma sem vínculo → **404** (CT-20) |
| `TestInstrumentoDeOutraTurma404` | `PATCH /instrumentos/{id}` de outra turma → **404** |
| `TestCopiaDeOrigemForaDoAlcance404` | Origem da cópia em turma sem vínculo → **404** |
| `TestNotasProfessorDeOutraDisciplina403` | Professor de Arte lança nota de Matemática → 403 (CT-21) |
| `TestNotasCoordenacao403` | Coordenação lança nota → 403 (CT-24) |
| `TestModalidadeProfessor403` | Professor altera a modalidade → 403 (provisório D-87) |
| `TestNotasAlunoDeOutraTurma422` | Aluno de outra turma no lote → 422 `ALUNO_FORA_DA_TURMA` (CT-34) |
| `TestExameEInformeSemVinculo404` (M9b, M9c) | **404** |
| `TestExameProfessorDeOutraDisciplina403`, `TestExameCoordenacao403` (M9b) | 403 (CT-21, CT-24) |

### 12.4 Catálogo e mínimo

`TestTodaRotaTemTelaEAcao`, `TestCatalogoSemRotaMorta`, `TestCelulasObrigatoriasCobremEntidades` e `TestTelasDoFrontendExistem` passam com as rotas novas. `TestMinimoPorEntidade` ganha `instrumento`, `nota_lancada`, `modalidade_periodo` (e `informe_descritivo` no M9c), com a célula desligada.

### 12.5 Frontend (Vitest)

- A grade mostra o que o servidor devolve; **nenhuma aritmética de nota no React**: as respostas falsas trazem médias que nenhuma conta local reproduziria.
- A célula recusa 10,5 com máximo 10 sem chamar a API, por comparação em centésimos inteiros; `Enter` desce, `Tab` avança.
- "Aus.", "Disp." e "pendente" têm texto e nome acessível; a célula tem 44 × 44 px.
- O atalho "Marcar ausente" do fechamento pede confirmação numa prova com política `zero`.
- O detalhe do quadro num período por notas mostra "N de M instrumentos avaliados", e nunca "0 de 0 objetivos".
- Lote com debounce; "Não salvo — tentar de novo" com erro de rede; volta ao valor anterior com 422.
- A memória de cálculo mostra a tabela do servidor; a mista mostra as duas parcelas e "composição reduzida".
- Modalidade: seletor desabilitado com o texto do motivo; pesos só na mista.
- **M9b:** a coluna final mostra "4,8 → 7,5", "limitada ao teto", "a recuperação não superou a média" e "acima da aprovação: a recuperação não vale" a partir dos campos do servidor (`recuperacao.aplicada`, `limitadaAoTeto`, `elegivel`), sem conta local; o campo do teto só aparece na substitutiva e na média, os pesos só na média e na média com o exame, e a nota própria fica oculta na limitada à aprovação; o exame mostra `comExame` e "o exame não corrige a frequência" quando o servidor manda.

---

## 13. Tarefas

Cada tarefa cabe numa revisão e termina com os testes passando. O `guardiao-calculo` revisa toda tarefa que toca nota, média, fechamento ou resultado; o `seguranca-lgpd`, as rotas e a autorização; o `revisor-design-a11y`, as telas.

### 13.1 M9a

| # | Tarefa | Depende de | Implementa | Revisa |
| --- | --- | --- | --- | --- |
| T0 (feita) | **Pré-requisitos:** registrar as respostas de D-81, D-87 e D-88, com a sub-pergunta do aluno que chegou depois da prova (ou manter os provisórios); conferir que `linha-de-base-d79/` compara vazio com o código atual | — | `analista-requisitos`, `qa-testes` | coordenador |
| T1 (feita) | **ADR-0020** (escrita com este contrato); notas nas ADR-0006 e ADR-0017 | — | `arquiteto` | `guardiao-calculo` |
| T2 (feita) | **Migração `000019`** com gatilho, preenchimento, `CHECK` das frações (`numeric` sem precisão) e de `nota_lancada`, e `down` que recusa; CT-M9-40. **No mesmo commit, o extrator:** tirar `modalidade` do `INSERT` de `turma_disciplina` (`ferramentas/extrator/carregar.go:432`) e rodar `go test ./ferramentas/extrator/...` com `ALCANCE_BANCO_TESTE_URL` (`carga_test.go`, `carga_perfil_test.go`). Recomendado: os pacotes Go de `ferramentas/` em `PACOTES_GO` e em `scripts/tarefas.ps1` ([4.1](#turma_disciplina-alterada)) | T1 | `dba-postgres` (migração), `migracao-planilha` (extrator) | `guardiao-calculo` |
| T3 (feita) | **`calculo`, M9a:** tipos, constantes de casas, `ValidarLancamento`, `PercentualInstrumentos` (com aplicado e dispensa), `ComporPercentual` (divide pela soma dos pesos), `NotaDoPeriodoComposta`, `NotaDaParcela`, `PercentualExibido`, `MediaDoInstrumento`, `FracaoCongelada`, `notaDaLinha` composta (composição do fechado só da `NotaCongelada`); CT-M9-01 a 18, com 07b, 07c, 10b e 12b; **testes primeiro**; 100% | T1 | `guardiao-calculo` (testes) e `dev-backend-go` | `guardiao-calculo` |
| T4 (feita) | **Domínio, `servico/perfil` e repositório:** `ModalidadeEfetiva` (100%, com os pesos padrão do perfil), modalidades e pesos padrão no perfil (GET/PUT, `MODALIDADE_EM_USO`, trava do padrão), leituras da [6.1](#61-leituras-novas-repositório), gravação de instrumentos, notas (com dispensa) e `modalidade_periodo` | T2 | `dev-backend-go` | `dba-postgres`, `guardiao-calculo` |
| T5 (feita) | **Serviços de modalidade, instrumentos (com cópia) e notas:** regras da [3.1 a 3.3](#3-as-regras-em-poucas-páginas), lote transacional e idempotente, trava do perfil, auditoria do mínimo; CT-M9-41 a 45 e 49 | T3, T4 | `dev-backend-go` | `guardiao-calculo`, `seguranca-lgpd` |
| T6 (feita) | **Fechamento e reabertura** por notas e mista; `NOTA_PENDENTE`; `MODALIDADE_INCOMPATIVEL` no `PUT /avaliacoes`; concorrência; CT-M9-46, 47 e 51 | T5 | `dev-backend-go` | `guardiao-calculo` |
| T7 (feita) | **Apuração e consumidores:** `Carregar` com instrumentos e modalidade; quadro, boletim JSON e HTML (memória), grade de objetivos, análise G3/G6 e alerta; CT-M9-48 e 50 | T3, T4, T6 | `dev-backend-go` | `guardiao-calculo` |
| T8 (feita) | **Transporte:** rotas, códigos, catálogo, telas, `telas.json`; testes da [12.3](#123-autorização-os-404-primeiro) e da [12.4](#124-catálogo-e-mínimo) | T5 a T7 | `dev-backend-go` | `seguranca-lgpd` |
| T9 (feita; passo 1 em `961c100` e passo 2 em `0ca170f`, 2026-11-19) | **Equivalência** da [seção 11](#11-equivalência): passo 1 com o binário da T2, passo 2 com o código completo, relatório | T2, T7, T8 | `qa-testes` | `guardiao-calculo`; coordenador |
| T10 ✅ (2026-11-19, aprovada com ressalvas; `b580b43`) | **Revisão de autorização e LGPD** das rotas do M9a | T8 | `seguranca-lgpd` | — |
| T11 (feita) | **Frontend:** perfil (Modalidades), modalidade por período, instrumentos (com cópia), grade de notas com memória, fechamento, quadro e boletim; `textos.ts`; testes da [12.5](#125-frontend-vitest) | T8 (pode começar depois da T1, contra a [seção 9](#9-api)) | `dev-frontend-react` | `engenheiro-interfaces`, `revisor-design-a11y` |
| T12 (feita em 2026-11-19: `ferramentas/demo/notas.go`, `docs/telas/m9/`) | **Demonstração e capturas** do M9a ([10.6](#106-capturas-docstelasm9), [10.7](#107-demonstração-ferramentasdemo)); `--todos` | T11 | `engenheiro-interfaces` | `revisor-design-a11y` |
| T13 (feita em 2026-11-19: aprovada com ressalvas, ver a [seção 17](#17-situação)) | **Revisão final do cálculo do M9a:** P1 a P6 (inclusive os pacotes de `ferramentas/`), diff dos CT, cobertura, busca de fórmula fora do pacote | T3 a T9 | `guardiao-calculo` | — |
| T14 (feita em 2026-11-19) | **Documentos** do M9a da [seção 16](#16-documentos-a-atualizar-na-entrega) e a "Situação" | todas do M9a | `analista-requisitos` (skill `documentar`) | `arquiteto` |

T2 e T3 correm em paralelo depois da T1. A T11 começa depois da T1.

### 13.2 M9b (depois das respostas de D-82, D-83 e D-84)

| # | Tarefa | Depende de | Implementa | Revisa |
| --- | --- | --- | --- | --- |
| T15 (feita em 2026-11-20, em duas rodadas, sem commit) | **Confirmar as regras** com as respostas: rodada 1 (2026-11-19) com a D-82 a D-84; rodada 2 (2026-11-20) com a D-93 a D-98 e os pareceres do `guardiao-calculo` e do `especialista-metodologia-regional`. Seções [3.9](#39-recuperação-do-período-m9b), [3.10](#310-exame-final-m9b), [3.12b](#312b-aprovação-pelo-conselho-de-classe-m9c-d-96), [3.13](#313-itens-estruturais-e-de-política), [4.2](#42-000020_recuperacao_e_exame-m9b), [5.3](#53-recuperação-m9b) a [5.6](#56-linha-anual), auditoria, API e telas; CT-M9-20 a 27, 20b a 20d, 21b, 33 a 39b e 59 a 66; PY-05 e AR-05 conferidos; notas nas ADR-0017 e ADR-0020 | M9a, respostas | `arquiteto` | `especialista-metodologia-regional`, `guardiao-calculo` |
| T16 | **Migração `000020`** e instantâneo formato 2 (gravado só fora do padrão); troca do literal `"formato":2` por `99` no caso do M8; CT-M9-59 e 62 | T15 | `dba-postgres` | `guardiao-calculo` |
| T17 | **`calculo`, M9b:** `MelhorRecuperacao`, `ElegivelARecuperacao`, `AplicarRecuperacao`, a paralela em `PercentualInstrumentos`, `AplicarExame`, `OportunidadesElegiveis`, `AprovadaNoExame` em `CalcResultado` e `ResultadoGeralBoletim`, o conceito depois do exame, `Validar` dos itens novos, `perfil.Efetivo` por bloco, `ExtrasDaLinha`; CT-M9-20 a 27, 20b a 20d, 21b e 33 a 39b; testes primeiro; 100% | T15 | `guardiao-calculo` e `dev-backend-go` | `guardiao-calculo` |
| T18 | **Serviços e rotas:** tipos novos, exames, elegibilidade, fechamento com a recuperação, quadro, boletim; CT-M9-60, 61 e 63 a 66 | T16, T17 | `dev-backend-go` | `guardiao-calculo` |
| T19 | **Revisão de autorização** das rotas do exame | T18 | `seguranca-lgpd` | — |
| T20 | **Equivalência** (vazia) | T18 | `qa-testes` | `guardiao-calculo` |
| T21 | **Frontend e capturas** do M9b | T18 | `dev-frontend-react`, `engenheiro-interfaces` | `revisor-design-a11y` |
| T22 | **Revisão final do cálculo** do M9b | T17 a T20 | `guardiao-calculo` | — |
| T23 | **Documentos** do M9b | todas do M9b | `analista-requisitos` | `arquiteto` |

### 13.3 M9c (depois das respostas de D-85 e D-86)

| # | Tarefa | Depende de | Implementa | Revisa |
| --- | --- | --- | --- | --- |
| T24 | **Confirmar as regras** da [3.11](#311-promovido-com-pendência-m9c-d-44), da [3.12](#312-informe-descritivo-m9c-d-45) e da [3.12b](#312b-aprovação-pelo-conselho-de-classe-m9c-d-96) (conselho de classe, D-96: quem registra, de que situações parte, relação com a pendência); registrar as perguntas que a D-96 não responder | M9b, respostas | `arquiteto` | `especialista-metodologia-regional` |
| T25 | **Migração `000021`** (com `decisao_conselho`), instantâneo formato 3, `ResultadoGeralComPendencia`, situação `aprovado_conselho` no passo 4c da linha; CT-M9-30 a 32 e os casos do conselho | T24 | `dba-postgres`, `guardiao-calculo`, `dev-backend-go` | `guardiao-calculo` |
| T26 | **Serviços e rotas** do informe, da pendência e do conselho de classe (com auditoria no mínimo); CT-M9-70 | T25 | `dev-backend-go` | `guardiao-calculo` |
| T27 | **Revisão de autorização e LGPD** (texto do informe, visibilidade, boletim) | T26 | `seguranca-lgpd` | — |
| T28 | **Frontend, capturas, equivalência e documentos** do M9c | T26 | `dev-frontend-react`, `engenheiro-interfaces`, `qa-testes`, `analista-requisitos` | `revisor-design-a11y`, `guardiao-calculo`, `arquiteto` |

---

## 14. Fora do escopo e riscos

### 14.1 Fora do escopo

| Fica para depois | Onde |
| --- | --- |
| Importar notas de uma planilha (RF-NOT-12, Importante) | Depois do M9, se a escola pedir |
| Lançar nota de um aluno fora da grade (RF-NOT-13, Desejável) | Idem |
| Observação por nota lançada (`nota_lancada.observacao` da especificação) | Só se a escola pedir ([4.1](#41-000019_avaliacao_por_notas-m9a)) |
| Pendência "acompanhar no ano seguinte" (D-44 C) | Depende da identidade do aluno entre anos (rematrícula, Fase 2 do roadmap); D-85 |
| Faixas sobre pontos inteiros e "peso igual ao máximo" (L1, Paraguai); média sobre o percentual acumulado (L2) | M11, se a escola confirmar. O peso continua de 0,1 a 10 (especificação) |
| Período intermediário sem nota, só com o informe (L10, `exibir_nota_no_periodo`) | M11 |
| Lista de tipos de instrumento por perfil (ADR-0017, item 1) | M11 (ADR-0020, item 9) |
| Fechamento próprio do exame final | Só se a escola pedir ([14.2](#142-riscos)) |
| Ausência vinda da chamada do dia da prova | D-81 |
| Rótulos `es` das telas | M10 (os `textos.ts` ficam prontos para a extração) |

### 14.2 Riscos

| Risco | Cuidado |
| --- | --- |
| Mudança de valor escondida no modelo Brasil por objetivos | `Composicao` zero = objetivos; `TestCompostaComObjetivosIgualAoM8`; equivalência vazia; oráculo do M7 |
| Fração de notas truncada ou estourada no fechamento | Numerador e denominador inteiros em `numeric` sem precisão; CT-M9-16 e CT-M9-40 (61 dígitos) |
| A `000019` quebra a carga da planilha (M6) sem nenhum teste falhar | O extrator muda na T2; `go test` dos pacotes de `ferramentas/` no P1, porque `make test-go` não os inclui |
| Professor confunde ausência com zero | Política visível no cabeçalho e na legenda; texto "Aus." na célula; memória diz por que entrou ou não; confirmação no atalho do fechamento |
| Dispensa usada para tirar uma prova ruim da média | Só quem lança marca; auditoria obrigatória; "dispensado" na memória e no boletim da tela; a coordenação vê na auditoria. A D-88 pode trocar a dispensa pela data de entrada na turma |
| Mista com tabela diferente da RN-12 literal | Provisório da D-89; ADR-0020, item 4; CT-M9-11 "a confirmar"; texto na ajuda. O Brasil não é afetado |
| Exame corrigido depois do ano encerrado, sem fechamento | Auditoria obrigatória; a coordenação vê na tela de auditoria. Se a escola pedir, um fechamento do exame |
| Escola liga o exame (ou muda a forma) depois de fechar o último período, e nada acontece | As regras do exame vêm do instantâneo do último fechamento ([3.10](#310-exame-final-m9b)). Aviso fixo na tela do perfil; o `GET /exames` diz `EXAME_DESLIGADO` pela regra do instantâneo, e não pela atual |
| Média com teto numa tabela de faixas dá número diferente da RN-13 escrita sobre notas | A conta segue a D-89 A (CT-M9-34b), e a ajuda explica. O Brasil não é afetado |
| A recuperação ou o exame da opção C baixam a nota de alguém | D-93 A: nunca baixam. Os casos CT-M9-20d, 33, 34 e 35 conferem o "nunca abaixo" |
| Aluno acima da aprovação tira a recuperação e depois uma correção o põe abaixo (ou o contrário), com `abaixo_da_aprovacao` | A elegibilidade é recalculada a cada leitura sobre a nota sem a recuperação; a recuperação de quem deixou de poder é ignorada, com o motivo na memória, e pode ser limpa (CT-M9-63) |
| Duas disciplinas da mesma turma com regras de exame diferentes, por uma mudança de política entre os fechamentos | 🔧 mantido (ressalva R3): cada linha segue o instantâneo do seu último fechamento; aviso fixo na tela do perfil e a `regra` no `GET /exames` (CT-M9-66) |
| Reabertura muda a modalidade | Impossível: a modalidade não muda com lançamento (CT-M9-47) |
| Valor acima do máximo por corrida entre o lançamento e a redução do máximo | `FOR SHARE`/`FOR UPDATE` na linha do instrumento e o gatilho defensivo |
| Grade lenta com 30 × 12 células salvas a cada tecla | Debounce e lote; o servidor recalcula só os alunos e instrumentos afetados |
| Captura recria `alcance_demo`; dado de prova no banco de equivalência | Avisar antes; semeadura só em `alcance_demo` (`TestDemoNotasSoNoAlcanceDemo`) |
| Número da migração em conflito com outro trabalho no branch | Conferir `migracoes/` na T2, T16 e T25 |
| Respostas do M9b e M9c chegarem tarde | Os provisórios estão num ponto só do código; o M9a não depende deles |

---

## 15. Perguntas ao responsável

Só o que a especificação, as ADRs e as decisões não respondem. Cada pergunta tem um **provisório**, que o código usa até a resposta, concentrado em um ponto para a troca ser pequena. Registradas em [decisoes-pendentes.md](../../produto/decisoes-pendentes.md) como D-81 a D-89, todas respondidas em 2026-11-15 (as respostas estão lá; a tabela abaixo é o texto original das perguntas), e D-93 a D-98, abertas na T15 e respondidas em 2026-11-20 (D-93 A, D-94 A; D-95 a D-98 decididas na mesma conversa). Nenhuma delas afeta o modelo Brasil por objetivos.

| # | Pergunta | Exemplo | Alternativas | Recomendação e provisório | Precisa antes do |
| --- | --- | --- | --- | --- | --- |
| D-81 | Quando o aluno **falta no dia da prova**, o que o sistema sugere ao professor: a falta vale zero ou fica fora da média? (O professor pode trocar em cada prova.) A falta lançada na chamada daquele dia deve marcar o aluno como ausente na prova sozinha? | Prova de Matemática valendo 10, peso 2. O aluno A07 faltou. Com "fora", a média dele é a dos outros trabalhos; com "zero", a prova entra com 0 | **A:** padrão "fica fora"; ausência marcada à mão. **B:** padrão "vale zero"; à mão. **C:** A, e a falta da chamada marca a ausência sozinha | **A** (provisório). "Zero é desempenho, ausência é fato" (especificação), e muitas escolas aplicam segunda chamada. A C erra quando a prova é aplicada em outro dia | M9a |
| D-82 | Além de "substitutiva" e "paralela", a escola precisa das recuperações por **média** da especificação? | Média do bimestre 4,0 e recuperação 8,0. Substitutiva: 8,0. Média aritmética: 6,0. Média com teto 6,0: 6,0 (nunca passa de 6,0, mesmo com 10 na recuperação) | **A:** só substitutiva e paralela (a lista da ADR-0017). **B:** A mais "média aritmética" e "média com teto" (com o teto configurável) | **B**, porque são comuns no Brasil e cabem como opções fechadas, testadas. **Provisório: A** (as duas ficam fora até a resposta). **Sub-perguntas:** (1) o aluno sem média no bimestre ("—") que faz a recuperação ganha nota? Provisório: não. (2) Quem falta na recuperação fica como estava, inclusive na "paralela"? Provisório: sim, a falta na recuperação nunca vale zero | M9b |
| D-83 | Na disciplina **mista**, a recuperação substitui a nota do bimestre inteira ou só a parte das provas? E a disciplina **por objetivos** pode ter exame final? | Mista 50/50: objetivos 5,0 e provas 4,0 dão 4,5. Recuperação 7,0. Inteira: 7,0. Só a parte das provas: (5,0 + 7,0) ÷ 2 = 6,0 | **A:** substitui o bimestre inteiro; exame vale nas três modalidades. **B:** substitui só a parte das provas; exame nas três. **C:** A, mas sem exame na disciplina por objetivos | **A** (provisório): é a leitura literal da RN-13 ("substitui a média do bimestre"), e o exame é do ano, não do método | M9b |
| D-84 | Depois do **exame final**, qual nota fica no boletim e com quanto o aluno passa? | Aprovação 6,0. Média do ano 5,2; exame 6,5 | **A:** a nota do exame substitui a final, e aprova com a mesma nota do ano (6,5, aprovado). **B:** o maior entre a média e o exame. **C:** a média entre a média do ano e o exame, com nota própria para aprovar (ex.: (5,2 + 6,5) ÷ 2 = 5,85 ≥ 5,0, aprovado com 5,9). **D:** A, mas a nota final fica limitada à nota de aprovação (aprovado com 6,0) | **A** como padrão (provisório), com **C** e **D** como opções do perfil se a primeira escola brasileira as usar. A é o que os modelos do Paraguai e da Argentina sugerem (PY-05, AR-05). **Sub-perguntas:** (1) o aluno já reprovado por falta pode fazer o exame? Provisório: pode, mas continua reprovado por frequência. (2) Se a escola reabre um bimestre depois do exame e a média muda, o exame continua valendo? Provisório: sim, enquanto o aluno continuar abaixo da aprovação | M9b |
| D-85 | **Promovido com pendência** (D-44): até quantas disciplinas o aluno pode dever? A pendência vale para quem reprovou por falta? E aceita deixar o "acompanhar no ano seguinte" para quando o sistema reconhecer o aluno de um ano para o outro (rematrícula, Fase 2)? | Aluno reprovado em Matemática e Ciências, com 90% de frequência: "promovido com pendência em Matemática e Ciências". Com três disciplinas, ou com 70% de frequência, reprovado | **A:** limite configurável (padrão 2), só por nota, "acompanhar" depois. **B:** sem limite. **C:** A, mas o "acompanhar" já na Fase 1 (exige criar a rematrícula antes) | **A** (provisório). O "acompanhar" precisa saber que o aluno do 7º ano de 2027 é o mesmo do 6º de 2026, e hoje cada ano tem o seu cadastro | M9c |
| D-86 | **Informe descritivo** (D-45): um texto por disciplina ou um texto geral por aluno? Quem vê o texto além da família? | Paraguai: "Logra leer textos breves con fluidez…". Por disciplina, cada professor escreve o seu; geral, o regente escreve um só | **A:** um por aluno × disciplina, escrito por quem ensina; na tela, o professor de outra disciplina não vê (como a justificativa do ajuste, D-65 e D-68). **B:** um geral por aluno, escrito pelo regente ou pela coordenação. **C:** os dois | **A** (provisório), porque a D-45 diz "escrito pelo professor da disciplina (ou pelo regente)" | M9c |
| D-87 | **Quem escolhe** se uma disciplina é avaliada por objetivos, por notas ou mista? | A escola decide que Matemática do 8ºA passa a ser por provas no 2º bimestre | **A:** administração e coordenação; o professor vê. **B:** também o professor da disciplina. **C:** só a administração | **A** (provisório): a especificação trata a troca como "decisão pedagógica, não um clique de conveniência" | M9a |
| D-88 | Para **fechar o bimestre** por notas, todo aluno precisa ter nota ou "ausente" em cada prova aplicada? | Prova P2 lançada para 27 dos 28 alunos; A12 ficou sem nada. O fechamento é recusado até a professora lançar a nota ou marcar "ausente" | **A:** exige, como hoje o fechamento exige zero objetivo sem avaliação (RN-05). **B:** fecha, e o aluno sem nota fica sem aquela prova na média, com aviso | **A** (provisório), pela RN-05. Uma prova sem nenhuma nota lançada não bloqueia: ela não foi aplicada. **Sub-pergunta: e o aluno que entrou na turma depois da prova?** Exemplo: P1 em 10/03, valendo 10, política "vale zero"; A29 chega transferido em 02/04. No fechamento, A29 bloqueia o bimestre, e "Marcar ausente" daria a ele **zero** numa prova que ele não podia ter feito. Alternativas: (a) a professora marca "dispensado: não estava na turma", e a prova fica fora da média dele; (b) o sistema dispensa sozinho pela data de entrada na turma (exige guardar essa data, que o cadastro não tem); (c) a professora troca a prova para "ausência fica fora" (vale para todos os ausentes). **Provisório: (a)**: ele fica fora da prova, sem zero e sem bloquear o fechamento; o atalho "Marcar ausente" avisa "nesta prova a ausência vale zero" | M9a |
| D-89 | Na disciplina **mista** com escala de faixas (1 a 5, Paraguai), a nota sai da **combinação dos percentuais** ou da **média das duas notas**? | Paraguai, 50/50: objetivos 11 de 20 (55%, nota 1) e prova 31/50 (62%, nota 2). Percentuais: 58,5%, nota **1, reprovado**. Notas: (1 + 2) ÷ 2 = 1,5, nota **2, aprovado**. Objetivos 0 de 20 e prova 45/50 (90%): percentuais 45%, nota **1**; notas (1 + 5) ÷ 2 = **3** | **A:** percentuais (ADR-0017; a tabela é aplicada uma vez). **B:** notas (RN-12 ao pé da letra). **C:** opção do perfil | **A** (provisório). A nota de cada parte já perdeu informação na tabela; a prática paraguaia de somar os pontos e converter uma vez (lacuna L1) vai no mesmo sentido. **Não afeta o Brasil** (conversão proporcional: as duas contas dão o mesmo número) | M11, ou antes de qualquer escola com tabela usar a mista. **Não bloqueia o M9a** |
| D-93 | **A recuperação ou o exame podem baixar a nota?** (1) Na recuperação por média, e no exame da opção C aprovado, a conta pode dar menos que a nota que o aluno já tinha. (2) No exame da opção C sem aprovação, a nota final fica a média do ano ou a conta? | (1) Média aritmética: bimestre 5,0, recuperação 3,0 → 4,0. Média com teto 6,0: bimestre 6,5, recuperação 9,0 → 6,0. Exame C (nota própria 5,0): média 5,8, exame 4,4 → 5,1, aprovado. (2) Média 3,0, exame 6,0 → 4,5, abaixo de 5,0 | (1) **A:** nunca baixa: fica a maior entre a nota anterior e a conta (5,0; 6,5; aprovado com 5,8). **B:** a conta ao pé da letra (4,0; 6,0; aprovado com 5,1). (2) **A:** a média do ano (3,0), como na opção A do exame. **B:** a conta (4,5) | **Resposta (2026-11-20): A nos dois itens**; a B foi descartada | M9b |
| D-94 | **Recuperação na disciplina avaliada só por objetivos.** A escola que recupera por prova pode lançar uma prova de recuperação numa disciplina avaliada só por objetivos, ou a recuperação ali é sempre reavaliar os objetivos? | Ciências do 4ºB, por objetivos, perfil com recuperação substitutiva. A aluna A05 tem 4,0 no 1º bimestre (8 de 20 objetivos). Hoje, a professora reavalia os objetivos depois da retomada (de `NA` para `A`), e a nota sobe sozinha | **A:** só reavaliando os objetivos, como hoje e como a planilha. **B:** também uma prova de recuperação, que substitui (ou faz média com) a nota do bimestre inteiro, como na mista (D-83 A) | **Resposta (2026-11-20): A.** A prova de recuperação vale só nas modalidades por notas e mista | M9b |
| D-95 | **Quem pode fazer a recuperação do período?** | Aluno com 6,5, aprovação 6,0, tira 9,0 na substitutiva | Todos; ou só quem está abaixo da aprovação | **Resposta (2026-11-20):** opção do perfil, `todos` (padrão) ou `abaixo_da_aprovacao`; com a segunda, 422 `RECUPERACAO_NAO_APLICAVEL` | M9b |
| D-96 | **Aprovação pelo conselho de classe** | "5,2 · exame 5,5 · aprovado pelo conselho de classe" | — | **Resposta (2026-11-20):** situação própria, registrada depois do exame, com justificativa e auditoria, sem mudar a nota; no M9c | M9c |
| D-97 | **Média do ano na opção C do exame** | Média exibida 5,2 (exata 5,15), exame 6,5: 5,8 ou 5,9 | Exata; arredondada; o critério do perfil | **Resposta (2026-11-20):** segue o critério da média anual do perfil (`nota_exata` padrão, ou `nota_arredondada`) | M9b |
| D-98 | **Opções extras no M9b** | (a) recuperação 9,0 com teto 6,0 na substitutiva → 6,0; (b) média 3,5, exame 6,5: 1 e 1 → 5,0, 6 e 4 → 4,7; (c) média 2, exame 5, nota própria 4: A → aprovado com 5 | — | **Resposta (2026-11-20):** as três entram; cinco outras ficam para o M11 (lacunas em `modelos-regionais.md`) | M9b |

Questões técnicas resolvidas pela equipe (🔧) e só comunicadas: a modalidade por período com a padrão no perfil (3.1), os pesos padrão da mista no perfil, como política (3.1, 3.13), a orientação da grade (ADR-0020, item 10), a fração exata congelada em `numeric` sem precisão (4.1), o instantâneo por formato (4.1 a 4.3), recuperação e exame como itens separados (ADR-0020, item 7), sem `observacao` na nota (4.1), o limite do lote, as casas fixas nomeadas da média do instrumento e do percentual exibido (5.1), a semeadura só em `alcance_demo` (10.7). Saíram desta lista e viraram sub-perguntas, por serem regra de produto: a recuperação sem média original e a ausência na recuperação (D-82), o exame com frequência abaixo da mínima e o exame depois de uma reabertura (D-84).

Questões técnicas do M9b (T15), resolvidas pela equipe e só comunicadas: o teto aplicado à nota convertida, que equivale ao teto em percentual (3.9); o teto dentro da escala, nas casas do perfil e igual a uma nota da tabela; vale a melhor de várias recuperações; a data da recuperação sem limite no fim; nem recuperação nem exame aceitam dispensa; sem "nota sem recuperação" na paralela; todos os itens do M9b como política (3.13); a forma e o seu valor sobrepostos juntos no ajuste por série; a média do ano pela fração exata na opção C do exame; cada oportunidade da opção C calculada com a média do ano; o resultado respeitando a aprovação no exame; o exame só vale com os períodos da própria disciplina fechados; as regras do exame pelo instantâneo do último fechamento; a matriz `LOOO--` da tela do exame.

Na rodada 2 (2026-11-20): as formas `media_aritmetica` e `media_com_teto` viram uma forma `media` com teto opcional (D-98 a); os pesos inteiros de 1 a 10; o bloco inteiro da recuperação e o do exame sobrepostos juntos no ajuste por série; a elegibilidade comparada pela base da D-42 (`AbaixoDaAprovacao`); a nota própria opcional também na opção C (nula = a aprovação do ano); a nota do exame pelo mesmo critério da média anual na opção C; o peso 0 aceito como padrão no `Validar` e recusado no corpo da API; o percentual combinado como `Valor` com a marca e sem faixa quando limitado ao teto; o formato 1 do instantâneo quando o M9b está no padrão; a recuperação fora das contagens de ausência, dispensa e pendência; dispensa no exame como ausência e oportunidade repetida pela primeira recebida.

Duas regras que pareciam escolha da equipe seguem a especificação ou o parecer do `guardiao-calculo`, sem pergunta: **qualquer lançamento trava o perfil** ([3.3](#33-lançamento-e-ausência-rf-not-03-04-06)), e o **instrumento sem nenhuma nota** fica fora do cálculo de todos, mesmo com a turma toda ausente numa prova "vale zero" (texto da especificação, CT-M9-18).

---

## 16. Documentos a atualizar na entrega

| Documento | O que muda | Sub-marco |
| --- | --- | --- |
| [ADR-0020](../adr/0020-avaliacao-por-prova-na-fase-1.md) e o índice | Nova (escrita com este contrato) | M9a |
| [ADR-0006](../adr/0006-modalidade-por-turma-disciplina.md) | Itens 1 e 4 refinados e substituídos pela ADR-0020 (feito com este contrato) | M9a |
| [ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md) | Nota do M9: modalidade padrão estrutural; recuperação e exame como dois itens; tipos de instrumento fixos até o M11 (feito com este contrato; completar com o resultado de cada sub-marco) | M9a, M9b |
| [ADR-0002](../adr/0002-nota-derivada.md) | Nota: a fração das notas congelada no fechamento (o percentual continua derivado) | M9a |
| [modelo-de-dados.md](../modelo-de-dados.md) | `modalidade_periodo`, `instrumento`, `nota_lancada`, colunas de `perfil_avaliacao` e `nota_fechada`, `turma_disciplina` sem modalidade; `informe_descritivo`; migrações `000019` a `000021`; diagrama (sai "fase 2") | cada um |
| [api.md](../api.md) | Rotas, campos e códigos da [seção 9](#9-api) | cada um |
| [decisoes-pendentes.md](../../produto/decisoes-pendentes.md) | D-81 a D-89 (feito com este contrato e com a revisão); as respostas; D-39, D-44 e D-45 apontam para cá | cada um |
| [modelos-regionais.md](../../produto/modelos-regionais.md) | L7 e L10: o que o M9 cobre e o que fica para o M11 | M9b, M9c |
| Skills `regras-de-calculo`, `perfil-regional`, `componente-grade` e `checklist-autorizacao` | Funções novas; a modalidade e a recuperação na lista do que nunca fica fixo; os pesos padrão da mista passam de "estrutural" a "política" na tabela da `perfil-regional`, e as constantes de casas nomeadas (5.1) entram como exceção conhecida; a grade numérica; as rotas novas | cada um |
| [estrategia-de-testes.md](../../qualidade/estrategia-de-testes.md) | Casos CT-M9 | cada um |
| [rastreabilidade.md](../../rastreabilidade.md) | RF-NOT-01 a 09 e 11, RN-11 a RN-14, D-44, D-45 → M9a/b/c | cada um |
| Roadmap e [backlog](../../produto/backlog-fase-1.md) | Marcos M9a, M9b e M9c, com as histórias; a linha 171 do backlog deixa de dizer que RF-NOT está fora | M9a |
| [ferramenta-equivalencia.md](../../engenharia/ferramenta-equivalencia.md) | Resultado das equivalências | cada um |
| `docs/telas/m9/` e `ferramentas/telas/telas.mjs` | [10.6](#106-capturas-docstelasm9) e `--todos` | cada um |
| [docs/README.md](../../README.md) | Linha deste contrato (feito com este contrato) | M9a |
| `CLAUDE.md` | **Só o responsável altera.** Texto sugerido abaixo | cada um |

**Texto sugerido para o `CLAUDE.md`** (o responsável decide):
- "Estado atual": acrescentar "**M9a (avaliação por prova: modalidade por período, instrumentos, notas e mista)**" e, depois, M9b e M9c, quando implementados.
- Regra 3, depois de "O cálculo tem duas etapas…": "A modalidade (objetivos, notas ou mista) é de cada disciplina da turma em cada período (ADR-0020). Na avaliação por prova, a nota dividida pelo valor máximo é a outra fonte do percentual de êxito, nunca uma fórmula paralela; ausência não é zero, salvo quando o professor escolhe assim; a recuperação nunca apaga a média original."

---

## 17. Situação

Contrato escrito em 2026-11-15, junto com a [ADR-0020](../adr/0020-avaliacao-por-prova-na-fase-1.md) e as perguntas D-81 a D-88. Revisto no mesmo dia pelo parecer do `guardiao-calculo` (aprovado com ressalvas; nenhum valor de CT estava errado): pergunta D-89, sub-perguntas na D-82, D-84 e D-88, e as correções listadas no início do documento. 

### Estado em 2026-11-19

**M9a implementado (T0 a T14).** Falta só o merge.

| Item | Situação |
| --- | --- |
| Revisão de autorização e LGPD (T10) | Aprovada com ressalvas pelo `seguranca-lgpd`: nada de gravidade crítica, alta ou média. As duas ressalvas baixas foram tratadas em `b580b43`. O lote de notas agora só trava e lê os instrumentos do vínculo e do período, com o filtro no SQL. E `TestNotasInstrumentoDeOutraTurma422` fixa que a professora que também ensina noutra turma não lança nota dela por um lote desta turma; o teste foi conferido por mutação |
| Revisão final do cálculo (T13) | Aprovada com ressalvas pelo `guardiao-calculo`: **nenhum defeito de fórmula**. Um defeito de casas decimais na parcela de objetivos da mista no boletim impresso foi corrigido em `1a7a367` (`TestMemoriaMistaParcelaComAsCasasDoPerfil`). Os testes de 4 pacotes falhavam por esgotar a tabela de travas do PostgreSQL, resolvido com `max_locks_per_transaction=256` em `e45ddcc` |
| Equivalência (T9, [seção 11](#11-equivalência)) | Passo 1 (`961c100`) e passo 2 (`0ca170f`), cada um com **1 diferença em 98 arquivos**: só o alerta "dias letivos sem chamada" do 7ºA, que depende do relógio ([D-90](../../produto/decisoes-pendentes.md)). O banco já estava na versão 19 quando o passo 1 rodou, então ele exercita o código anterior sobre o esquema migrado, e não a execução da `000019`. Detalhes em [ferramenta-equivalencia.md](../../engenharia/ferramenta-equivalencia.md) |
| Bateria completa (P1) | **1946 testes Go aprovados, 0 falhas e 0 ignorados**, com os pacotes `ferramentas/extrator`, `ferramentas/demo` e `ferramentas/equivalencia`; Vitest **562/562** |
| Demonstração e capturas (T12) | 8ºA na demonstração (`ferramentas/demo/notas.go`) e 60 capturas em [docs/telas/m9/](../../telas/m9/README.md), com `--todos` atualizado |
| Perguntas | D-81 a D-89 respondidas em 2026-11-15; o M9b e o M9c podem começar |

**Próximo passo:** o M9b (T15, confirmar as regras da recuperação e do exame com as respostas de D-82 a D-84).

### Estado em 2026-11-20 (T15 do M9b, rodada 2)

**Contrato do M9b atualizado antes do código**, no branch `feat/m9b-recuperacao`, em duas rodadas: a de 2026-11-19, com as respostas da D-82 a D-84, e a de 2026-11-20, com as respostas da D-93 a D-98 e os pareceres do `guardiao-calculo` e do `especialista-metodologia-regional`. **A T15 está feita.** Sem commit: o coordenador faz o commit depois de conferir.

| Item | Situação |
| --- | --- |
| Regras da recuperação | [3.9](#39-recuperação-do-período-m9b): formas `nenhuma`, `substitutiva`, `paralela` e `media` (a "média aritmética" e a "média com teto" da D-82 viram a `media` com teto opcional, D-98 a); teto também na substitutiva; pesos inteiros na média (D-98 b); elegibilidade `todos` ou `abaixo_da_aprovacao` (D-95); nunca baixa a nota (D-93 A); a prova de recuperação só em notas e mista (D-94 A) |
| Regras do exame | [3.10](#310-exame-final-m9b): `nota_do_exame` (padrão, com nota própria opcional, D-98 c), `media_com_exame` (pesos, D-98 b; média do ano pelo critério da média anual, D-97) e `limitada_a_aprovacao`; nunca baixa a nota e, sem aprovação, a final é a média (D-93 A); espaço para o conselho de classe do M9c (D-96) |
| Teto em nota e cálculo em percentual | Segue a D-89 A: a conta é feita nos percentuais e convertida uma vez, e o teto limita a nota convertida, o que equivale a limitar o percentual porque a etapa 2 é monotônica. Com o teto, `Valor` é o combinado com a marca, e a faixa não é informada |
| Modelo | `000020` com os blocos da recuperação e do exame (dez colunas, todas de política), sobrepostos inteiros na série; instantâneo no formato 1 enquanto o M9b está no padrão; `down` com as cinco recusas ([4.2](#42-000020_recuperacao_e_exame-m9b)) |
| Conselho de classe | [3.12b](#312b-aprovação-pelo-conselho-de-classe-m9c-d-96), [4.3](#43-000021_pendencia_e_informe-m9c) e [13.3](#133-m9c-depois-das-respostas-de-d-85-e-d-86): no M9c, com os detalhes a confirmar na T24 |
| Casos | CT-M9-20 a 27 reescritos; CT-M9-20b a 20d, 21b, 33 a 39b (unidade) e 59 a 66 (integração), com as correções do `guardiao-calculo` (35 e, 22 d, 39 f, 34 h a j) |
| PY-05 e AR-05 | **Cabem:** PY-05 com `nota_do_exame` e 1 ou 2 oportunidades (aprovado com 3; a variante "com teto", sem fonte, com `limitada_a_aprovacao`); AR-05 com `nota_do_exame` (aprovado com 8) e a variante da Província de Buenos Aires com nota própria 4 (aprovado em dezembro com 6), que saiu da L7 pela D-98 c. **Continuam lacuna** em [modelos-regionais.md](../../produto/modelos-regionais.md#l7--aprovação-própria-no-exame-e-disciplina-pendente-para-o-ano-seguinte): o nome de cada oportunidade, que no Paraguai varia por grado; a data das oportunidades (o calendário paraguaio de 2025 põe as duas em fevereiro, e em 2026-01-09 o MEC anunciou levar o exame para dezembro); e as cinco regras da D-98 que ficam para o M11 ([L12](../../produto/modelos-regionais.md#l12--regras-de-recuperação-e-exame-fora-do-m9b)). Todos os valores do PY e da AR continuam "a confirmar" (ADR-0017, item 2) |

**Rodada 3 (2026-11-20, quatro correções do `guardiao-calculo` sobre `50bd2e7`):**
1. o exame na `nota_do_exame` com nota própria também nunca baixa a nota (D-93 A): casos CT-M9-24 (r) e 26 (d);
2. na `paralela`, a elegibilidade sai de `NotaDoPeriodoComposta`, em duas passadas, sobre o período inteiro, inclusive na mista: caso CT-M9-20c (h);
3. a faixa usada só some com `Aplicada && LimitadaAoTeto`; limitada e não aplicada, `Valor` é o original e a faixa aparece: casos CT-M9-20d (c), 34 (e) e 34b (d);
4. o peso 0 vale 1 num único auxiliar, `calculo.PesoEfetivo`, no cálculo e no instantâneo: casos CT-M9-33 (k), 35 (j) e 62.

A 4.2 recebeu só uma frase (o 0 conta como 1 na decisão do formato do instantâneo), exigida pela correção 4.

**Próximo passo:** a T16 (migração `000020`, em curso com o `dba-postgres`) e a T17 (`calculo`, testes primeiro), em paralelo.
