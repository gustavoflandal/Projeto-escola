# 0003 · O denominador da nota conta só os objetivos avaliados

- **Situação:** **Substituída por [0009](0009-criterios-de-calculo-configuraveis.md)** em 2026-10-26. A professora prefere o critério da planilha (D-01); o critério "avaliados" descrito aqui continua existindo como **opção** de configuração da escola.
- **Data:** 2026-10-26
- **Origem:** RN-01, RN-02, RN-03, RN-04

## Contexto

A planilha divide os `A` pelo total de objetivos cadastrados. No meio do bimestre, isso deprime a nota: no 4º bimestre de Geografia, 2 `A` e 1 `NA` em 46 objetivos (43 nunca trabalhados) resultam em 0,4.

## Decisão

- Três estados: `A` (entra no numerador e no denominador), `NA` (só no denominador) e `NAV` (em nenhum dos dois). `NAV` é o estado inicial.
- `N = |A| / |A ∪ NA| × 10`, considerando só objetivos **ativos** da turma, disciplina e bimestre.
- Denominador zero: nota **nula**. O boletim mostra "—", nunca 0.
- A tela sempre mostra a **cobertura** ao lado da nota: "3 de 46 objetivos avaliados".
- A análise permite alternar entre o critério "avaliados" (padrão) e "cadastrados" (o da planilha) (RF-ANA-03).
- Na migração, a célula vazia vira `NAV`.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Manter o critério da planilha | Deprime a nota em bimestre aberto; lê-se "o aluno está reprovando" |
| Célula vazia = `NA` na migração | Reproduz o defeito que o sistema corrige |

## Consequências

- Com o bimestre fechado e todos os objetivos avaliados, os dois critérios convergem (RN-03). As 144 notas do 1º e do 3º bimestre de 2026 precisam bater.
- Exceção na conferência: alunos que não cursaram a disciplina (D-02).
- O fechamento (RN-05) obriga a tratar os `NAV` restantes: desativar o objetivo ou marcar `NA`.
