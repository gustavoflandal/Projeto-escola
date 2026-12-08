# Análise da planilha de 2026

> Investigação feita em 2026-10-26, em modo **somente leitura**, sobre `docs/projeto-alcance/CHAMADA 4ºB -  2026.xlsx`. Os alunos estão anonimizados pela ordem da chamada: **A01 a A12**. A correspondência com os nomes só existe na própria planilha.
> Resolve D-02 e D-09 e corrige premissas da especificação sobre a migração.

## 1. A aba "Médias 2026" não serve de gabarito

Os valores em cache da aba estão quebrados:
- 1º, 2º e 4º bimestres exibem `Verificar nome` em quase todas as disciplinas;
- no 3º bimestre aparecem `A` e `NA` no lugar de notas;
- a média anual é `-` para todos.

**Consequência:** o gabarito da conferência são as linhas **"% Atingido"** de cada bloco nas abas `1ºBim` a `4ºBim`, não a aba de médias. Só a coluna de **faltas** da aba "Médias 2026" é confiável.

## 2. Estrutura dos blocos

Cada aba de bimestre tem blocos por disciplina: título (coluna B), linha `PROF: … BIMESTRE` com os nomes dos alunos (D a O), linha `Ref. | Objetivos`, uma linha por objetivo e a linha `% Atingido`. As colunas P a R são vagas vazias (alunos 13+).

Atenção para o extrator:
- o **2º bimestre não tem bloco de História** (5 disciplinas);
- a linha de nomes de alunos **se repete no meio de alguns blocos** do 2º bimestre (ex.: célula D50 de Matemática) e precisa ser ignorada, não lida como avaliação;
- existem objetivos listados sem nenhuma marcação.

## 3. Situação das avaliações por bloco

Legenda: objetivos cadastrados no bloco; "preenchido" = todos os alunos com `A`/`NA` em todos os objetivos.

| Bimestre | LP | MAT | HIS | GEO | CIÊ | ARTE |
| --- | --- | --- | --- | --- | --- | --- |
| 1º | 33, preenchido | 19, preenchido (exceto A10: tudo vazio) | 20, **nenhuma marcação** | 25, preenchido (exceto A07: 9 vazios; A10: 7 vazios) | 19, **nenhuma marcação** | 10, preenchido |
| 2º | 41, nenhuma marcação | 75, nenhuma marcação | **sem bloco** | 32, nenhuma marcação | 20, nenhuma marcação | 14, nenhuma marcação |
| 3º | 57, preenchido (A10: 5 vazios) | 65 (A07: 1 vazio; A10: 6 vazios) | 46 (A06: 1 vazio; A10: 5 vazios) | 48 (A10: 6 vazios) | 35 (A10: 6 vazios) | 22 (A10: 6 vazios) |
| 4º | 50, nenhuma | 53, nenhuma | 35, nenhuma | 46, 3 objetivos avaliados | 35, nenhuma | 20, 6 objetivos avaliados |

A planilha calcula sempre `A ÷ objetivos cadastrados × 10`, com a célula vazia contando como não atingida.

## 4. D-02 resolvida: alunos com células vazias

| Caso da especificação | O que a planilha mostra |
| --- | --- |
| A10 sem marcação em Matemática, 1º bimestre | Confirmado: 19 vazios, % = 0 |
| A07 sem marcação em Geografia | **Parcial**, não total: 14 `A`, 2 `NA`, 9 vazios no 1º bimestre, % = 5,6 |
| (não citado) A10 no 3º bimestre | 5 a 6 vazios em **todas** as disciplinas (possível ausência em um período) |

Com o critério `cadastrados` ([ADR-0009](../arquitetura/adr/0009-criterios-de-calculo-configuraveis.md)) e as células vazias migradas como `NAV`, o sistema reproduz exatamente esses valores. A exceção é A10 em Matemática no 1º bimestre: nenhum objetivo avaliado resulta em nota **nula** ("—"), e não 0. **Tratamento:** migrar como `NAV` e listar no relatório de inconsistências, para a professora confirmar se A10 cursou a disciplina naquele bimestre.

## 5. D-09 resolvida: totais de faltas

Os 12 números da especificação (`5, 5, 3, 16, 3, 9, 0, 2, 7, 5, 5, 1`) são a coluna **TOTAL anual** da aba "Médias 2026", e não um bimestre.

| Aluno | 1º | 2º | 3º | 4º | Total |
| --- | --- | --- | --- | --- | --- |
| A01 | 3 | 0 | 2 | 0 | 5 |
| A02 | 2 | 0 | 3 | 0 | 5 |
| A03 | 2 | 0 | 1 | 0 | 3 |
| A04 | 6 | 0 | 10 | 0 | 16 |
| A05 | 0 | 0 | 3 | 0 | 3 |
| A06 | 3 | 0 | 3 | 3 | 9 |
| A07 | 0 | 0 | 0 | 0 | 0 |
| A08 | 0 | 0 | 2 | 0 | 2 |
| A09 | 5 | 0 | 1 | 1 | 7 |
| A10 | 2 | 0 | 3 | 0 | 5 |
| A11 | 1 | 0 | 4 | 0 | 5 |
| A12 | 0 | 0 | 1 | 0 | 1 |

Dias letivos previstos: 49, 53, 48 e 52.

## 6. Aba "Chamada"

- 114 linhas × 319 colunas; datas reais (não seriais) nas linhas 3 e 4; alunos a partir da linha 5.
- 1.319 marcações no total: 1.258 `P` e 61 `F` (61 é a soma dos totais acima). Não há `FJ`.
- 1.319 ÷ 12 ≈ 110 dias com chamada lançada, contra 202 previstos. O **2º bimestre não tem chamada lançada** (zero faltas para todos).
- Pela regra RN-07, dia letivo sem chamada não entra no denominador da frequência e vira pendência. Após a migração, o painel vai mostrar muitas chamadas pendentes de 2026. **Tratamento proposto:** a carga marca esses dias como "sem registro histórico" para não poluir o painel, e o boletim de 2026 calcula a frequência só sobre os dias com chamada.

## 7. Critério de aceite revisado

A especificação fala em "144 notas (12 × 6 × 2) do 1º e 3º bimestres". A planilha mostra outra realidade:

| Conjunto | Quantidade | Esperado no sistema (critério `cadastrados`) |
| --- | --- | --- |
| 1º bim: LP, MAT, GEO, ARTE | 48 notas | Iguais ao "% Atingido", até a 1ª casa; exceção: A10/MAT = "—" (planilha: 0) |
| 1º bim: HIS, CIÊ | 24 notas | "—" (planilha: 0, por ausência total de marcação) |
| 3º bim: 6 disciplinas | 72 notas | Iguais ao "% Atingido", até a 1ª casa |
| Faltas (todos os bimestres) | 48 valores + 12 totais | Iguais à tabela da seção 5 |
| Objetivos por bloco | 23 blocos | Contagens da seção 3 |

Total conferido: 144 notas, sendo 119 iguais à planilha e 25 que viram "—" por ausência total de marcação.
