# 0009 · Critérios de cálculo configuráveis por escola, com o padrão da planilha

- **Situação:** Aceita. **Parâmetros movidos da tabela `escola` para o perfil de avaliação do ano letivo pela [ADR-0017](0017-perfil-regional-de-avaliacao.md)** (2026-11-13); os critérios e suas regras continuam valendo.
- **Data:** 2026-10-26
- **Origem:** D-01, D-06 e D-15 (alinhamento inicial com o usuário, ver [entrevista](../../produto/entrevistas/2026-10-26-alinhamento-inicial.md)); RN-02, RN-04, RN-06
- **Substitui:** [ADR-0003](0003-denominador-objetivos-avaliados.md)

## Contexto

A especificação (RN-04) propunha dividir só pelos objetivos avaliados. A professora **prefere o critério da planilha**: dividir pelo total de objetivos cadastrados. O produto, porém, quer atender outras escolas, que podem preferir o outro critério. A especificação também não definia se a média anual parte da nota bimestral exata ou da arredondada (D-06).

## Decisão

1. Dois parâmetros na tabela `escola`, editáveis pelo administrador na tela de Parâmetros:

| Parâmetro | Valores | Padrão |
| --- | --- | --- |
| `criterio_denominador` | `cadastrados` (como a planilha) · `avaliados` (RN-04 original) | **`cadastrados`** |
| `criterio_media_anual` | `nota_exata` · `nota_arredondada` | **`nota_exata`** |

2. **Nota por objetivos (RN-02 revisada):**
   ```
   cadastrados = |O|  (objetivos ATIVOS)
   avaliados   = |A| + |NA|
   se avaliados == 0           → nota NULA (boletim "—")
   se criterio = cadastrados   → |A| / cadastrados × 10
   se criterio = avaliados     → |A| / avaliados   × 10
   ```
   A regra "nenhum objetivo avaliado → nula" vale **nos dois critérios** (D-15). Um bloco sem nenhuma marcação nunca vira zero nem entra na média anual.

3. **O estado `NAV` continua existindo** na grade, em cor neutra, nos dois critérios. No critério `cadastrados`, ele pesa no denominador como o `NA`, mas a professora continua vendo o que falta avaliar.

4. **A cobertura** ("3 de 46 objetivos avaliados") aparece ao lado da nota nos dois critérios, porque ela indica que a nota ainda é parcial.

5. **Média anual (RN-06):** com `nota_exata`, ela é calculada sobre a razão exata de cada bimestre e arredondada só no fim; com `nota_arredondada`, sobre as notas já arredondadas a 1 casa. Se houver nota **fechada** (RN-05), vale o valor fechado, conforme o critério em vigor no fechamento.

   > **Esclarecimento (2026-11-14, [D-63](../../produto/decisoes-pendentes.md#d-63--precisão-da-nota-exata-na-média-anual-)):** a "razão exata" é a fração atingidos ÷ denominador × 10, sem nenhum arredondamento intermediário, e a média só é arredondada no fim. A fração do bimestre fechado é refeita a partir das contagens e do critério do denominador gravados em `nota_fechada`. A coluna `nota_exata` (4 casas) continua gravada como registro, mas não entra na média. Até essa data, o sistema somava a exata com 4 casas, o que dava diferença de 0,1 com mais de 38 objetivos num bimestre.

6. **Mudança de parâmetro:** vale para bimestres abertos. Bimestres fechados mantêm os valores congelados. A alteração é registrada em auditoria, e a tela avisa quantos boletins em aberto serão afetados.

7. A memória de cálculo do boletim (RF-BOL-08) informa o critério usado.

8. A análise pedagógica continua permitindo alternar a **visão** entre os dois critérios (RF-ANA-03) sem mudar o parâmetro da escola.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Fixo no critério `avaliados` (ADR-0003) | Rejeitado pela professora |
| Fixo no critério da planilha | Fecha o produto para escolas que preferem o outro critério |
| Configuração por turma × disciplina ou por ano letivo | Mais difícil de explicar no boletim; o usuário escolheu por escola |

## Consequências

- Com o padrão `cadastrados`, a migração reproduz a planilha nos blocos com alguma marcação, inclusive os que têm células vazias. A única divergência intencional são os blocos sem nenhuma marcação, que viram "—" em vez de 0.
- Os casos de teste passam a existir nos dois critérios (ver [estratégia de testes](../../qualidade/estrategia-de-testes.md)).
- O pacote `calculo` recebe os critérios como entrada; ele continua puro.
- O fechamento (RN-05) continua exigindo tratar os `NAV` pendentes.

## Notas de implementação (M8, 2026-11-14)

- Os critérios (`criterio_denominador` e `criterio_media_anual`) saíram da tabela `escola` (migração 000017) e vivem no **perfil de avaliação do ano letivo** (`perfil_avaliacao`). O aviso do alcance (item 6) foi implementado: o `PUT` do perfil devolve e o diálogo mostra quantas disciplinas com período aberto e quantos alunos a mudança atinge.
- O item 5 vale também para o **período aberto**: a média parcial usa a fração exata do período aberto, como a do fechado ([contrato do M8, 15.3](../marcos/m8-perfil-de-avaliacao.md#153-defeito-anterior-corrigido-antes-da-refatoração)). A média com `nota_exata` é feita em fração (`big.Rat`), sem a coluna `nota_exata` de 4 casas ([D-63](../../produto/decisoes-pendentes.md)). O fechamento grava o perfil efetivo num instantâneo, e cada período fechado entra na média com o critério do seu próprio instantâneo.
