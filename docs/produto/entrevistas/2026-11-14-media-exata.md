# Entrevista: precisão da média anual

**Data:** 2026-11-14 · **Com:** responsável pelo projeto · **Assunto:** a média anual com o critério `nota_exata` deve sair da conta exata, mesmo que algumas médias calculadas pelo sistema mudem 0,1?

## Contexto

Na T3 do M8, o `guardiao-calculo` encontrou um problema na média anual. O sistema guarda a nota exata de cada bimestre fechado com quatro casas (`nota_fechada.nota_exata`, `numeric(10,4)`) e calcula a média sobre esses valores. Com mais de 38 objetivos num bimestre, o resultado pode diferir em 0,1 da conta exata, que é a que a planilha faz e a que a ADR-0009, item 5, determina.

## Perguntas e respostas

| Pergunta | Resposta | Registro |
| --- | --- | --- |
| Quando um bimestre tem muitos objetivos (a partir de uns 40), a média anual deve seguir a conta exata, como a planilha, mesmo que algumas médias mudem 0,1? Exemplo: 15 de 53 objetivos no 1º bimestre e 39 de 43 no 2º dão 5,9 na conta exata, e o sistema mostra 6,0. Recomendação: corrigir depois do M8 | "A média tem de ser exata." | [D-63](../decisoes-pendentes.md#d-63--precisão-da-nota-exata-na-média-anual-) |

## Consequências

- A média anual com `nota_exata` passa a usar a fração exata de cada bimestre (atingidos ÷ denominador × 10), sem nenhum arredondamento intermediário. O arredondamento acontece uma vez só, no fim. A fração do bimestre fechado é refeita a partir das contagens e do critério do denominador gravados no fechamento.
- A correção entra **agora**, antes da refatoração do cálculo do M8 (T5/T6), como mudança de valor declarada e isolada, igual à T3. Assim a refatoração já nasce com a regra certa e não precisa ser refeita depois 🔧. A data foi decidida pela equipe: a resposta fixou a regra, e o momento é uma questão técnica.
- Os exemplos viram testes: 15/53 + 39/43 → 5,9; 1/47 + 37/39 → 4,8.
