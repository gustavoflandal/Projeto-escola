# 0020 · A avaliação por prova entra na Fase 1, com a modalidade definida por vínculo e período

- **Situação:** Aceita (desenho). O detalhamento (modelo, API, telas e casos de teste) fica no [contrato do M9](../marcos/m9-avaliacao-por-prova.md). Os pontos de produto que a especificação e as decisões não respondem seguem com valor provisório até a resposta do responsável: D-81 a D-89. Revista em 2026-11-15 pelo parecer do `guardiao-calculo` (D-89, trava do perfil, fração em `numeric` sem precisão, instrumento sem nota, dispensa, extrator). Item 7 ampliado em 2026-11-19 com as respostas da D-82 a D-84 e em 2026-11-20 com as da D-93 a D-98 ([nota do M9b](#nota-do-m9b-2026-11-19-t15)).
- **Data:** 2026-11-15
- **Origem:** [D-39](../../produto/decisoes-pendentes.md#d-39--modalidade-por-notas-antes-de-2027-) (a avaliação por prova entra na Fase 1 e reverte a [D-03](../../produto/decisoes-pendentes.md#d-03--modalidade-por-notas-e-mista-)); especificação, seção "Modalidades de avaliação" (RN-11 a RN-14, RF-NOT-01 a RF-NOT-13); [ADR-0017](0017-perfil-regional-de-avaliacao.md), itens 1, 3, 5 e 6; [D-44](../../produto/decisoes-pendentes.md#d-44--aluno-promovido-devendo-disciplina-) e [D-45](../../produto/decisoes-pendentes.md#d-45--informe-descritivo-por-aluno-).
- **Substitui:** o item 4 da [ADR-0006](0006-modalidade-por-turma-disciplina.md) ("Fase 1: só `objetivos`"), que a ADR-0017 já havia substituído em parte. **Refina** o item 1 da ADR-0006 (a modalidade passa do vínculo para o vínculo × período) e o item 5 da ADR-0017 (recuperação do período e exame final passam a ser dois itens independentes do perfil).
- **Diverge da especificação:** no lugar da modalidade (`turma_disciplina.modalidade`, `peso_objetivos`, `peso_notas`), na fórmula da mista com conversão por tabela (provisório da D-89, conforme a ADR-0017, até a resposta do responsável), na tabela `politica_recuperacao` e na orientação da grade. Os detalhes estão nos itens 2, 4, 8 e 10.

## Contexto

A especificação prevê três modalidades de avaliação (objetivos, notas e mista) e diz que "a modalidade é propriedade do vínculo turma × disciplina" e que "a mesma turma pode mudar de modalidade entre bimestres" (RN-14: "uma turma que mudou de método no meio do ano ainda fecha o ano"). A [D-03](../../produto/decisoes-pendentes.md#d-03--modalidade-por-notas-e-mista-) deixou as notas para a Fase 2, e o item 4 da ADR-0006 travou a coluna em `objetivos`. Em 2026-11-13, a D-39 trouxe a avaliação por prova para a Fase 1, e a ADR-0017 definiu o cálculo em duas etapas: o percentual de êxito, igual para as três modalidades, e depois a nota na escala do perfil.

O que o código tem hoje:
- `turma_disciplina.modalidade` com `CHECK (modalidade = 'objetivos')` e as colunas de peso da mista, que nenhum código do servidor lê; o único que as escreve é o extrator da planilha (`ferramentas/extrator/carregar.go`, com `'objetivos'`), corrigido junto com a migração `000019`;
- o pacote `calculo` com `PercentualObjetivos`, `NotaNaEscala` e `CalcLinhaAnual`;
- o fechamento congela as **contagens** de objetivos (`nota_fechada`) e o instantâneo do perfil, e refaz a fração exata a partir delas (D-63);
- a gravação em período fechado é recusada (`PERIODO_FECHADO`).

Dois problemas aparecem quando a modalidade fica só no vínculo. Primeiro, trocar a modalidade "entre bimestres" mudaria a modalidade dos períodos anteriores. Segundo, um período fechado e depois reaberto seria recalculado na modalidade nova, sem nenhum lançamento nela.

## Decisão

1. **As três modalidades valem na Fase 1** (D-39). As tabelas `instrumento` e `nota_lancada` entram no marco M9 (migração `000019`), e não na Fase 2.
2. **A modalidade é do vínculo × período.** Uma tabela `modalidade_periodo` guarda a modalidade e os pesos da mista de cada disciplina da turma em cada período. Sem linha, vale a **modalidade padrão do perfil do ano** (`perfil_avaliacao.modalidade_padrao`; `objetivos` no modelo Brasil, que é o comportamento de hoje). As colunas `modalidade`, `peso_objetivos` e `peso_notas` saem de `turma_disciplina`, para não haver duas fontes.
   - A modalidade de um período só muda com o período **aberto e sem nenhum lançamento** (nenhum `A`/`NA`, nenhuma nota, ausência ou dispensa). Assim, um período com lançamentos nunca muda de modalidade, e a reabertura de um período fechado o recalcula na mesma modalidade em que ele foi lançado.
   - Os pesos da mista mudam enquanto o período está aberto e ficam na auditoria. Os **pesos padrão** da mista ficam no perfil do ano (modelo Brasil 0,5 / 0,5), como item de política, e não no código.
   - Quem escolhe a modalidade segue o provisório da D-87 (administração e coordenação).
3. **O perfil do ano ganha as modalidades permitidas e a padrão** (ADR-0017, item 1). Acrescentar uma modalidade permitida é sempre aceito; retirar uma em uso é recusado. A modalidade padrão é item **estrutural** (trava na primeira avaliação do ano, ADR-0017, item 6).
4. **A nota por prova é outra fonte do percentual de êxito** (ADR-0017, item 3), e não uma fórmula paralela:
   - **notas:** `P = Σ (nota ÷ valor máximo × peso) ÷ Σ peso`, sobre os instrumentos com nota do aluno. No modelo Brasil (0 a 10, proporcional), `10 × P` é a fórmula da RN-11;
   - **mista:** `P = (P_objetivos × w_objetivos + P_notas × w_notas) ÷ (w_objetivos + w_notas)`, e só depois a etapa 2 (os pesos somam 1; a divisão protege contra dado incoerente). Com conversão proporcional, isso é igual à RN-12, e o modelo Brasil não depende de pergunta nenhuma. Com tabela de faixas, combinar percentuais é diferente de combinar notas, e o resultado pode virar de reprovado para aprovado. Vale o **provisório da D-89, conforme a ADR-0017** (os percentuais), até a resposta do responsável;
   - se uma parcela da mista não tem dado, a outra responde sozinha (RN-12), com a marca de composição reduzida;
   - a fração é exata (`big.Rat`) do começo ao fim, e o arredondamento acontece uma vez, na nota exibida (regra 4, D-63);
   - nenhum instrumento avaliado → nota nula, exibida "—".
5. **Ausência é diferente de zero** (RN-11, RF-NOT-04). Cada instrumento tem a política de ausência (`zero` ou `fora`), escolhida pelo professor. Instrumento sem nota nem ausência para o aluno é **pendente** e fica fora dos dois somatórios. O padrão da política segue o provisório da D-81 (`fora`).
   - O aluno que entrou na turma depois da prova pode ser marcado **dispensado**: fica fora dos dois somatórios em qualquer política e não é pendência (provisório da sub-pergunta da D-88).
   - Um instrumento sem **nota** para nenhum aluno não entra no cálculo de ninguém, mesmo com ausências lançadas e política `zero` (texto da especificação).
6. **Fechamento por notas.** O fechamento grava, por aluno, a modalidade, os pesos da mista e a **fração exata** do percentual das notas (numerador e denominador inteiros, em `numeric` sem precisão com `CHECK` de inteiro, porque o denominador cresce com o mmc dos máximos e passa de 40 dígitos em casos válidos), ao lado das contagens de objetivos que já grava. A nota do período fechado é refeita dessas partes com o instantâneo do perfil, como no D-63; a composição do período fechado vem só do que foi congelado, nunca da modalidade atual. O fechamento exige zero pendência de nota, como exige zero `NAV` (RN-05; provisório da D-88). Instrumentos e notas de período fechado não mudam (`PERIODO_FECHADO`).
7. **Recuperação e exame final** (ADR-0017, item 5) são **dois itens independentes** do perfil, ambos de política:
   - **recuperação do período:** `nenhuma`, `substitutiva` (o maior entre o percentual do período e o da recuperação), `paralela` (a recuperação entra como instrumento com peso próprio) ou `media` (média com pesos entre o período e a recuperação), acrescentada pela D-82 B, com teto opcional na `substitutiva` e na `media` (nota do M9b, abaixo);
   - **exame final:** de 0 (sem exame) a 3 oportunidades, depois do último período, só para quem ficou abaixo da aprovação, e a forma da nota final depois do exame (D-84 A, com C e D por opção). O exame não é período.

   A ADR-0017 os listava como uma escolha única. Separar permite a combinação comum no Brasil (recuperação durante o bimestre e exame no fim do ano) sem fórmula livre. A média original nunca é apagada (RN-13). As regras de produto do M9b que o contrato tratava como técnicas (recuperação sem média original, ausência na recuperação, exame com frequência abaixo da mínima, exame depois de uma reabertura) foram sub-perguntas da D-82 e da D-84, respondidas em 2026-11-15.
8. **Sem a tabela `politica_recuperacao`.** A política fica no perfil do ano, com ajuste por série (ADR-0017, 1b), e não numa tabela por escola, porque a instância já é uma escola (ADR-0008) e a regra precisa estar no instantâneo do fechamento.
9. **Tipos de instrumento:** a lista fixa da especificação (prova, trabalho, seminário, participação, projeto, outro; recuperação e exame no M9b), com o rótulo vindo do dicionário do idioma. O tipo só tem efeito no cálculo para recuperação e exame. O perfil **não** guarda uma lista de tipos neste marco, ao contrário do que o item 1 da ADR-0017 previa: uma lista sem efeito no cálculo seria coluna sem uso (contrato do M8, seção 2). O M11 reavalia, com os tipos do Paraguai e da Argentina.
10. **Grade de notas com alunos nas linhas e instrumentos nas colunas** 🔧. A especificação diz, na mesma seção, "instrumentos nas linhas" e "a coluna final traz a média do aluno; a linha final traz a média da turma no instrumento", que só fecha com alunos nas linhas. O avanço por `Enter` para o próximo aluno também. A média parcial é recalculada **a cada nota salva**, pelo servidor, e não "a cada tecla", porque o React não faz conta de nota (regra 2).
11. **Auditoria:** `instrumento`, `nota_lancada` e `modalidade_periodo` entram no mínimo obrigatório da ADR-0018 (o lançamento de nota de prova é o equivalente da avaliação). **Qualquer lançamento** de nota no ano (valor, ausência ou dispensa) trava o perfil, como o primeiro `A` ou `NA` (contrato do M8, 6.1). A ausência trava porque, com a política `zero`, ela sozinha já produz uma nota (0,0); a regra única não depende da política.
12. **D-44 e D-45** são opções do perfil, desligadas por padrão. A pendência "só registrar" e o informe descritivo entram no M9; o "acompanhar no ano seguinte" depende de identificar o aluno de um ano para o outro, que não existe na Fase 1 (D-85).
13. **Entrega em três marcos:** M9a (modalidade, instrumentos, lançamento, mista e fechamento), M9b (recuperação e exame final) e M9c (pendência e informe). Cada um com migração própria e o modelo Brasil por objetivos inalterado.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Manter só `objetivos` na Fase 1 (D-03) | Revertida pelo responsável na D-39 |
| Modalidade só no vínculo, para o ano inteiro | Mais simples, mas contraria a especificação ("a mesma turma pode mudar de modalidade entre bimestres") e a RN-14 |
| Modalidade no vínculo, com a troca permitida entre períodos | Uma reabertura recalcularia o período antigo na modalidade nova, sem lançamentos nela, e a nota viraria "—" |
| Modalidade no vínculo mais exceção por período | Duas fontes: mudar o padrão do vínculo mudaria períodos já lançados |
| Fórmula da RN-11 com "× 10" fixo | Fixa a escala 0–10 no código (ADR-0017 e regra 3). O percentual de êxito, convertido pela etapa 2, dá o mesmo número no modelo Brasil |
| Mista combinando as notas (RN-12 literal) | Com tabela de faixas, a nota já perdeu informação. A ADR-0017 combina os percentuais. **Em aberto na D-89**: se o responsável escolher as notas, a troca fica em `ComporPercentual` e no CT-M9-11 |
| Fração congelada em `numeric(40,0)` | Estoura com 12 instrumentos de máximos com 2 casas (61 dígitos medidos), e o período não fecha |
| Ausência sem travar o perfil (como o `NAV`) | Com a política `zero`, a ausência sozinha dá nota 0,0; trocar a política criaria notas sem lançamento novo |
| Congelar no fechamento uma cópia de cada nota lançada | As notas de período fechado já não mudam (`PERIODO_FECHADO`). A fração exata, ao lado das contagens, segue o padrão da D-63 sem uma tabela nova |
| Gravar a média do período por notas com 4 casas | Perde exatidão, o defeito corrigido pela D-63 |
| Recuperação e exame como escolha única (texto da ADR-0017) | Impede a combinação mais comum no Brasil. Dois itens fechados continuam sendo opções definidas |
| Tabela `politica_recuperacao` por escola | A instância é por escola, e a política precisa ir para o instantâneo do perfil |

## Consequências

- **Positivas:**
  - a escola que avalia por prova usa o Alcance em 2027;
  - a prova entra no mesmo cálculo das outras modalidades, testado e num lugar só;
  - a mudança de método entre períodos funciona, inclusive com reabertura;
  - o modelo Brasil por objetivos não muda nenhum valor: sem linha em `modalidade_periodo`, tudo continua por objetivos.
- **Negativas e custos:**
  - três marcos no caminho da Fase 1, o primeiro do tamanho do M3;
  - uma tela de configuração a mais (modalidade por período);
  - a mista com tabela de faixas dá número diferente da RN-12 literal (exemplos no CT-M9-11, em que o resultado chega a virar), o que depende da D-89 e precisa constar na ajuda;
  - a dispensa (provisório da D-88) pode ser usada para tirar uma prova ruim da média: fica na auditoria e na memória de cálculo;
  - a migração `000019` muda também o extrator da planilha, cujos testes não rodam em `make test-go` e precisam ser rodados à parte;
  - o exame final lançado depois do último fechamento não tem fechamento próprio: a correção posterior fica só na auditoria.
- **O que muda no código ou nos documentos:**
  - **Código:** migrações `000019` a `000021`; o `INSERT` de `turma_disciplina` do extrator (`ferramentas/extrator`); pacote `calculo` (percentual por instrumentos, composição da mista, recuperação, exame, pendência); `servico/perfil` (modalidade efetiva, instantâneo formatos 2 e 3); serviços de modalidade, instrumentos, notas, exame e informe; fechamento; apuração, quadro, boletim, painel e análise; telas de modalidade, instrumentos, grade de notas, exame e informe.
  - **CLAUDE.md:** a regra 3 ganha a menção à modalidade por período e à ausência (texto sugerido no contrato, seção 16). Só o responsável altera.
  - **Documentos:** [ADR-0006](0006-modalidade-por-turma-disciplina.md) (itens 1 e 4), [ADR-0017](0017-perfil-regional-de-avaliacao.md) (itens 1, 5 e 6), [modelo de dados](../modelo-de-dados.md), [API](../api.md), [decisões](../../produto/decisoes-pendentes.md) (D-81 a D-89), [backlog](../../produto/backlog-fase-1.md), [roadmap](../../produto/roadmap.md), [rastreabilidade](../../rastreabilidade.md), [estratégia de testes](../../qualidade/estrategia-de-testes.md) e as skills `regras-de-calculo`, `perfil-regional` e `componente-grade`.

## Nota do M9b (2026-11-19, T15)

Revista em 2026-11-20 (rodada 2 da T15), com as respostas da D-93 a D-98. As respostas da D-82 (B), da D-83 (A) e da D-84 (A, com C e D como opções) ampliam o item 7 sem mudar a decisão estrutural: recuperação e exame continuam dois itens independentes, ambos de política, sem fórmula livre. O detalhe está no [contrato do M9](../marcos/m9-avaliacao-por-prova.md#39-recuperação-do-período-m9b), seções 3.9, 3.10, 3.13, 4.2 e 5.3 a 5.6.

1. **Recuperação:** quatro formas fechadas (`nenhuma`, `substitutiva`, `paralela`, `media`), com dois modificadores: o teto, opcional na `substitutiva` e na `media`, e os pesos inteiros do período e da recuperação, só na `media` (D-98 a e b, 2026-11-20). A "média aritmética" da D-82 é a `media` com pesos 1 e 1 sem teto, e a "média com teto" é a mesma com teto: uma forma só evita duas maneiras de dizer a mesma coisa. A elegibilidade (`todos` ou `abaixo_da_aprovacao`, D-95) diz quem pode fazer a recuperação. Sem média no período, a recuperação não cria nota; a falta nela nunca vale zero; na mista, ela age sobre o período inteiro; na disciplina só por objetivos, a recuperação é reavaliar os objetivos (D-94 A).
2. **O teto é dado em nota, e a conta é feita em percentual** (D-82 B, "segue a D-89 A"). A média entre o período e a recuperação é feita nos percentuais e convertida uma vez. O teto limita a nota convertida, o que é o mesmo que limitar o percentual, porque a conversão é monotônica. Para a igualdade valer, o teto fica na escala, com as casas do perfil e, na tabela, igual à nota de uma faixa. Assim o princípio do item 4 (a tabela aplicada uma vez, sobre percentuais) vale também para a recuperação, sem tabela inversa.
3. **Exame:** oportunidades e a forma da nota final: `nota_do_exame` (padrão), `media_com_exame` e `limitada_a_aprovacao`. A nota própria de aprovação é opcional na A e na C (D-98 c), e a C tem pesos inteiros (D-98 b). A opção C combina **notas**, e não percentuais, porque a média do ano já é média de notas (ADR-0017, item 4), e a média entra pelo critério da média anual do perfil (D-97). O exame vale nas três modalidades, não corrige a frequência e não é anulado pela reabertura. A aprovação pelo conselho de classe (D-96) vem depois do exame, no M9c, sem mudar nota.
4. **O resultado do ano passa a respeitar a aprovação no exame**, e não só a comparação da nota final com a aprovação do ano: na opção C, aprova-se com a nota própria.
5. **Todos os itens novos são de política** (ADR-0017, item 6): não reinterpretam nada do que foi lançado, e o período fechado leva a fração da recuperação e o instantâneo. O instantâneo continua no formato 1 enquanto os itens do M9b estão no padrão, e passa ao formato 2 só quando algum difere. No ajuste por série, o bloco da recuperação e o do exame sobrepõem inteiros. As regras do exame vêm do perfil do último fechamento de cada linha.
6. **Decisões do responsável (2026-11-20):** [D-93](../../produto/decisoes-pendentes.md#d-93--a-recuperação-ou-o-exame-podem-baixar-a-nota-) A (a recuperação e o exame nunca baixam a nota), [D-94](../../produto/decisoes-pendentes.md#d-94--recuperação-na-disciplina-avaliada-só-por-objetivos-) A, [D-95](../../produto/decisoes-pendentes.md#d-95--quem-pode-fazer-a-recuperação-do-período-) a [D-98](../../produto/decisoes-pendentes.md#d-98--opções-extras-da-recuperação-e-do-exame-no-m9b-).
