---
name: regras-de-calculo
description: Referência executável das fórmulas do Alcance (nota por objetivos, cobertura, média anual, frequência, resultado final, notas por instrumento, mista, recuperação, arredondamento). Use antes de escrever, alterar ou revisar qualquer código ou teste que calcule nota, média, frequência ou resultado, e na conferência da migração.
---

# Regras de cálculo do Alcance

Fonte: especificação, seções "Regras de negócio e fórmulas" e "Modalidades de avaliação". **A [ADR-0009](../../../docs/arquitetura/adr/0009-criterios-de-calculo-configuraveis.md) prevalece sobre a RN-04 da especificação, e a [ADR-0017](../../../docs/arquitetura/adr/0017-perfil-regional-de-avaliacao.md) prevalece sobre a escala 0–10 fixa e os quatro bimestres fixos.** Decisões relacionadas: ADR-0002, ADR-0006, ADR-0009, ADR-0017, D-01, D-05, D-06, D-15, D-39, D-40.

> **Leia junto a skill `perfil-regional`.** As fórmulas abaixo estão escritas na forma do **modelo Brasil** (escala 0–10, uma casa decimal, quatro bimestres, média simples), que é o comportamento atual e o gabarito da planilha. No código, `× 10`, "4 bimestres", "6,0" e "75%" vêm do perfil. O cálculo tem duas etapas: **percentual de êxito** e depois **nota na escala** (proporcional `mín + % × (máx − mín)`, que no Brasil dá `% × 10`, ou tabela de faixas). A partir do M7, "bimestre" passa a se chamar **período** no código.

## Parâmetros do perfil de avaliação (entrada obrigatória do cálculo)

| Parâmetro | Valores | Modelo Brasil |
| --- | --- | --- |
| `criterio_denominador` | `cadastrados` · `avaliados` | `cadastrados` (igual à planilha) |
| `criterio_media_anual` | `nota_exata` · `nota_arredondada` | `nota_exata` |
| escala (mín, máx, casas) | decimais | 0, 10, 1 |
| conversão | `proporcional` · `tabela` | `proporcional` |
| `nota_aprovacao` (antiga `media_minima`) | decimal na escala | 6,0 |
| `frequencia_minima` | decimal | 75,0 |
| períodos | 2 a 6, com peso | 4 bimestres, peso 1 |
| média final | `simples` · `ponderada` (só essas duas; o `ultimo_periodo` saiu, D-59) | `simples` |
| recuperação | `nenhuma` · `substitutiva` · `paralela` · `exame_final` | conforme a escola |

O pacote `calculo` recebe o perfil como valor; nunca fixa esses parâmetros no código. Eles ficavam na tabela `escola` até o M8 e passam para o perfil do ano letivo.

**Onde o código vive:** só em `internal/servico/calculo`, um pacote **puro** (sem banco, sem relógio, sem HTTP). Qualquer outra implementação é defeito.

## RN-01 · Estados

| Estado | Numerador | Denominador |
| --- | --- | --- |
| `A` | sim | sim |
| `NA` | não | sim |
| `NAV` (inicial) | não | não |

## RN-02 · Nota por objetivos (aluno a, disciplina d, bimestre b)

```
O = objetivos ATIVOS da turma_disciplina no bimestre
atingidos   = |{o ∈ O : av(a,o) = A}|
avaliados   = |{o ∈ O : av(a,o) ∈ {A, NA}}|
cadastrados = |O|
se avaliados == 0                    → NULA ("—"), nos DOIS critérios (D-15)
se criterio_denominador = cadastrados → atingidos / cadastrados × 10   (padrão; igual à planilha)
se criterio_denominador = avaliados   → atingidos / avaliados   × 10
cobertura = "<avaliados> de <cadastrados> objetivos avaliados"   (exibida nos dois critérios)
```

- No critério `cadastrados`, o `NAV` pesa no denominador como `NA`, mas continua sendo um estado distinto na grade.
- Desativar um objetivo o retira dos conjuntos, inclusive retroativamente.
- Uma avaliação ausente na tabela equivale a `NAV`.

## Arredondamento

**Uma casa decimal, meia unidade para cima**, aplicado **somente** na apresentação ou no congelamento. Nada de `float64` decidindo o resultado:

```go
// arredonda1 devolve x arredondado a 1 casa, meia unidade para cima (x >= 0).
func arredonda1(x *big.Rat) *big.Rat {
    dez := big.NewRat(10, 1)
    v := new(big.Rat).Mul(x, dez)
    v.Add(v, big.NewRat(1, 2))
    piso := new(big.Int).Quo(v.Num(), v.Denom()) // x >= 0, então Quo = piso
    return new(big.Rat).SetFrac(piso, big.NewInt(10))
}
```

| Entrada | Saída | Caso |
| --- | --- | --- |
| 18/33 × 10 = 5,4545… | 5,5 | CT-01 |
| 14/19 × 10 = 7,3684… | 7,4 | CT-11 |
| 2/3 × 10 = 6,666… | 6,7 | CT-05b (critério `avaliados`) |
| 2/46 × 10 = 0,434… | 0,4 | CT-05a (critério `cadastrados`) |
| 19/25 × 10 = 7,6 | 7,6 | RN-03 |
| 46/49 × 100 = 93,877… | 93,9% | CT-12 |

## RN-04 revisada · Cobertura e visão alternativa

O boletim usa o `criterio_denominador` da escola. A análise pode alternar a **visão** para o outro critério (RF-ANA-03), só para comparação, sem mudar o parâmetro.

## RN-05 · Fechamento

1. Lista os objetivos com `NAV` pendente.
2. O professor desativa ou marca `NA` em cada um.
3. Com zero pendência, congela a nota (`nota_fechada`), que passa a ser a definitiva no boletim.
4. Reabrir exige coordenação e gera auditoria.

## RN-06 · Média anual

```
M = soma(N_b para b com nota não nula) / quantidade(b com nota não nula)
```

- `criterio_media_anual = nota_exata`: soma as razões exatas e arredonda só no fim. A "razão exata" é a **fração exata** (`big.Rat`, a `Exata` da `Nota` que `NotaDoPeriodo` devolve), no período aberto e no fechado; a do fechado é refeita a partir das contagens e do `criterio_denominador` de `nota_fechada`. A soma e a divisão são feitas em fração, e o arredondamento acontece uma vez só, no fim (`CalcMediaFinal`, chamada por `CalcLinhaAnual`; `ArredondarRacional`; [D-63](../../../docs/produto/decisoes-pendentes.md)). A coluna `nota_exata` (4 casas) é só registro e **nunca** entra na média. `nota_arredondada`: soma as notas já arredondadas a 1 casa. Se houver nota fechada, usa o valor fechado. A nota exibida do período é sempre a arredondada; só a entrada da média muda.
- Bimestre com nota nula fica fora do divisor (CT-10).
- Final só com todos os períodos do perfil fechados (4 no modelo Brasil); antes disso é parcial.
- Média `ponderada`: `Σ(N_p × peso_p) / Σ peso_p` sobre os períodos com nota (RF-NOT-10). A opção "último período" não existe (D-59).
- Exame final (recuperação do ano, se o perfil prever): aplicado depois da média, só para quem ficou abaixo da aprovação; a média original nunca é apagada.

## RN-07 · Faltas e frequência

```
P = presenças do aluno no bimestre
D = aulas dadas no bimestre, isto é, aulas com chamada lançada para o aluno (D-71 A)
    (turma com regente: uma aula por dia, então D = dias letivos com chamada)
frequencia = D == 0 ? NULA : (D − faltas) / D × 100, limitada a 0..100
faltas = contagem de F + FJ, uma por aula faltada (D-05, D-69 A; o boletim destaca quantas são justificadas)
```

- `FJ` não é presença, então reduz a frequência (CT-13).
- Dia letivo ou aula sem chamada não entra em `D` e gera pendência.
- **Por disciplina (M8b, ADR-0019, D-72 B):** a aula com `turma_disciplina_id` conta só na linha da disciplina; a aula sem disciplina (turma com regente) conta na linha de todas e, na total, uma só vez. A frequência da disciplina é **informativa** e nunca reprova. Exemplo (CT-M8b-02): LP 20 aulas e 2 faltas = 90,0%; a total de 70 aulas e 5 faltas = 92,9%.
- Quadro, boletim, resultado final, painel e alerta consomem `apuracao` (`ContagemChamada`, `FrequenciaDaContagem`, `FrequenciaTotal`); a fórmula fica só em `CalcFrequencia`. Exemplo: 10 dias × 2 aulas e 12 faltas = 40,0% (e nunca −20%). Sem aula dada, a frequência é nula ("—"), nunca 0%.
- **Congelamento (D-73 B):** o fechamento grava as **contagens** (aulas, `F`, `FJ`) em `frequencia_fechada`, nunca o percentual nem a total. O percentual é refeito pelo `calculo`. Correção de chamada depois do fechamento continua permitida e auditada, mas não muda o período fechado; a reabertura volta a leitura ao vivo. Turma com regente: as aulas da turma congelam quando a última disciplina fecha (D-76 A, provisório).
- **Unidade:** a aula, para todos os perfis, até o M11 (lacuna L8: contagem por dia e limite por número de faltas, a decidir no M11).
- Referência 2026: 49, 53, 48 e 52 dias letivos (202 no total).

## RN-08 · Resultado final

| Condição | Resultado |
| --- | --- |
| Algum bimestre em aberto | Em curso |
| Média ≥ mínima **e** frequência anual ≥ mínima | Aprovado |
| Média ≥ mínima **e** frequência < mínima | Reprovado por frequência (CT-14) |
| Média < mínima | Reprovado por aproveitamento (CT-15) |

A "frequência anual" é a **total** do aluno, de todas as aulas de todas as disciplinas (D-75 A, LDB art. 24, VI), e não a da disciplina. Exemplo (CT-M8b-01): Educação Física com 70,0% e total de 87,5% fica aprovada; a contraprova, julgar EF por 70,0%, daria `reprovado_frequencia`.

Mínimas vindas do perfil: 6,0 e 75% no modelo Brasil.

## RN-11 · Por notas (Fase 1 desde a D-39; marco M9)

```
I = instrumentos ATIVOS com nota lançada para o aluno (ausência fora do cálculo, salvo política "vira zero")
percentual = Σ_i (n_i / max_i) × p_i  /  Σ_i p_i        (etapa 1)
N = conversão do perfil(percentual)                       (etapa 2; no Brasil, percentual × 10)
```

Instrumento sem nota para o aluno fica fora dos dois somatórios. Ausência ≠ zero. Nota acima de `max_i` é recusada (RF-NOT-06).

## RN-12 · Mista (Fase 1 desde a D-39; marco M9)

```
percentual = %_obj × w_obj + %_notas × w_notas,   w_obj + w_notas = 1 (padrão 0,5/0,5)
N = conversão do perfil(percentual)
```

A combinação acontece **no percentual**, antes da conversão. Assim a tabela de faixas do Paraguai é aplicada uma vez só. No modelo proporcional, o resultado é o mesmo da fórmula original da especificação.

Se uma das parcelas for nula, a outra responde sozinha, e o boletim sinaliza a composição reduzida.

**Implementado no M9a (2026-11-19).** Funções do `calculo`: `ValidarLancamento`, `PercentualInstrumentos` (instrumento sem nenhuma nota fica fora; ausência `fora`/`zero`; dispensa fora), `ComporPercentual` (a mista divide pela soma dos pesos), `NotaDoPeriodoComposta`, `PercentualExibido`, `MediaDoInstrumento`, `MemoriaDoInstrumento` e `FracaoCongelada` (a fração exata das notas, congelada no fechamento). O percentual por notas nunca é arredondado antes da composição; a tabela de faixas da mista é aplicada uma vez só, sobre o percentual combinado (D-89 A). Casos: CT-M9-01 a 18. O fechado é refeito só das partes de `nota_fechada`, nunca da modalidade nem dos instrumentos atuais.

## RN-14 · Média final com modalidades diferentes (M9a)

A média final parte da nota (exata ou arredondada, conforme o critério) de cada período, **seja qual for a modalidade dele**; período sem nota fica de fora, nunca é zero (CT-M9-12, 12b, 13).

## RN-13 · Recuperação (Fase 1 desde a D-39; marco M9b, ainda não implementado; política no perfil)

| Política | Nota final do bimestre |
| --- | --- |
| Substitutiva | `max(media, rec)` |
| Média aritmética | `(media + rec) / 2` |
| Média com piso (teto) | `min((media + rec) / 2, teto)`, teto típico 6,0 |
| Paralela | `rec` entra como instrumento comum com peso próprio |

A média original nunca é apagada; os dois valores ficam na memória de cálculo.

## Indicadores de análise

| Indicador | Fórmula |
| --- | --- |
| Taxa de êxito do objetivo | alunos `A` ÷ alunos avaliados (`A`+`NA`) naquele objetivo |
| Objetivo crítico | êxito < 50% com ≥ 8 alunos avaliados |
| Evolução | nota do bimestre − nota do anterior |
| Queda acentuada | queda > 2 pontos entre bimestres na mesma disciplina |
| Dispersão | desvio padrão das notas da turma no bimestre |

## Funções do pacote `calculo` (M8)

O perfil entra como `calculo.PerfilEfetivo` (resolvido por `servico/perfil.Efetivo(perfilDoAno, serieDaTurma)`; o ajuste por série substitui só os itens que traz). As funções abaixo são o **único** caminho de cálculo; quadro, boletim, grade, painel, alertas e fechamento chamam o mesmo.

| Função | O que faz |
| --- | --- |
| `PercentualObjetivos(estados, criterio)` | Etapa 1: percentual exato (`big.Rat`); nulo sem avaliado |
| `NotaNaEscala(percentual, perfil)` | Etapa 2: proporcional ou tabela de faixas; arredonda nas casas do perfil, meia unidade para cima |
| `NotaDoPeriodo(estados, perfil)` | As duas etapas juntas |
| `FaixaUsada(percentual, perfil)` | Qual faixa da tabela converteu (memória de cálculo) |
| `Arredondar`, `ArredondarRacional` | Casas do perfil, decimal exato |
| `CalcMediaFinal(periodos, perfil)` | Média final simples ou ponderada, sobre os períodos com nota, com o critério de cada período (D-63: fração exata) |
| `ComporNotaFinal(calculada, ajuste, perfil)` | Nota final = ajuste do professor, se existir e valer; a calculada nunca se apaga |
| `IntervaloDoAjuste`, `ValidarAjuste` | Intervalo permitido e conferência (limite, casas, escala, nota calculada nula) |
| `CalcFrequencia`, `FaltasParaFrequencia` | Frequência, com a falta justificada contando ou não |
| `ConceitoDe(notaExibida, perfil)` | Rótulo do conceito, se a expressão pede |
| `AbaixoDaAprovacao`, `CalcResultado` | D-42: compara a nota exibida ou a exata; sem reprovação resulta em `promovido` |
| `CalcLinhaAnual`, `PerfilDoResultadoAnual`, `PeriodoDoResultadoAnual` | Linha anual completa (notas, final, resultado) |
| `ResultadoGeralBoletim`, `SituacaoDoAluno`, `MediaDasNotas` | Agregados do boletim e do painel |
| `(PerfilEfetivo).Validar()` | Invariantes do perfil, um erro por campo |

A nota **nunca** é digitada nem persistida, salvo o valor congelado no fechamento (RN-05) e o ajuste do professor (D-43), que exige justificativa, entra na auditoria e não apaga a calculada. O frontend exibe o texto decimal que a API manda (nota nula é "—", nunca "0") e não faz conta de nota.

## Casos que todo teste do pacote deve ter
CT-01 a CT-15 (ver `docs/qualidade/estrategia-de-testes.md`), **sem mudar nenhum valor esperado no modelo Brasil**, mais os casos de borda: meia unidade exata, denominador 1, `D = 0`, todos os objetivos desativados, nota máxima com um único objetivo. Com o perfil: escalas 1–5, 1–10 e 1–12; casas 0 e 1; bordas exatas da tabela de faixas; média ponderada; exame final; e os casos dos modelos Paraguai e Argentina.

## Gabarito da migração
Use as linhas "% Atingido" das abas de bimestre, **não** a aba "Médias 2026", que está quebrada. Ver `docs/migracao/analise-planilha-2026.md`.
A01, 1º bimestre: LP 18/33 = 5,4545; MAT 14/19 = 7,3684; GEO 19/25 = 7,6; ARTE 8/10 = 8,0.
A07, GEO 1º bimestre (9 vazios): critério `cadastrados` 14/25 = 5,6 (igual à planilha).
