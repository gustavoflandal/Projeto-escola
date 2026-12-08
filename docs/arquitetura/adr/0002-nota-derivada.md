# 0002 · A nota é derivada e calculada em um único lugar

- **Situação:** Aceita
- **Data:** 2026-10-26
- **Origem:** RN-02, RN-05, RN-06; Especificação, "Arquitetura › Cálculo de notas"; Regras de acesso 2

## Contexto

Na planilha, médias e boletim são fórmulas espalhadas por abas, e telas diferentes acabam discordando. A especificação proíbe qualquer perfil de editar nota diretamente: a nota sempre vem das avaliações.

## Decisão

1. Não existe coluna de nota corrente. A nota é calculada a partir de `avaliacao` (e de `nota_lancada`, na modalidade por notas).
2. Todo cálculo (nota do bimestre, média anual, faltas, frequência, resultado final, taxa de êxito, cobertura) fica no pacote `internal/servico/calculo`, que é **puro**: entra estrutura, sai resultado, sem I/O.
3. Tela, quadro de médias, boletim, PDF, relatórios e análise chamam esse pacote. O frontend **exibe** o que o servidor devolve; não recalcula (a resposta do `PUT /avaliacoes` já traz os totais).
4. O SQL **agrega contadores** (atingidos, avaliados, cadastrados por aluno × disciplina × bimestre) em uma passagem, e o pacote `calculo` aplica as regras sobre eles.
5. Exceções persistidas: a nota congelada no fechamento do bimestre (RN-05) e o valor impresso no PDF entregue.
6. Aritmética exata: a razão de objetivos é tratada como racional ou decimal. O arredondamento (1 casa, meia unidade para cima) só ocorre na saída e no congelamento. O denominador e o critério da média anual são parâmetros da escola ([ADR-0009](0009-criterios-de-calculo-configuraveis.md)).

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Persistir a nota e atualizá-la a cada avaliação | Duplicação de estado; risco de divergência; contraria a especificação |
| Calcular em views SQL | A regra fica fora do código testável com cobertura de 100%; viraria uma segunda implementação |
| Calcular no frontend para responder rápido | Duas implementações que podem discordar |

## Consequências

- **Positivas:** impossível duas telas discordarem; os testes CT-01 a CT-15 cobrem a regra inteira.
- **Negativas:** cada leitura recalcula. É aceitável no volume previsto, e bimestres fechados podem ir para cache.
- **Código:** o agente `guardiao-calculo` revisa toda mudança que toque o pacote `calculo` ou consultas de agregação.
- **Nota de 2026-11-15 (M8b, [ADR-0019](0019-frequencia-por-disciplina.md)):** no fechamento do período, além da nota (RN-05), congelam-se as **contagens da chamada** (aulas dadas, `F` e `FJ`) em `frequencia_fechada`. O percentual de frequência continua derivado: nunca é gravado, e o `calculo` o refaz a partir das contagens (`FrequenciaDaContagem`). A frequência total também não é gravada.
- **Nota de 2026-11-19 (M9a, [ADR-0020](0020-avaliacao-por-prova-na-fase-1.md)):** no fechamento de um período por notas ou mista, congela-se também a **fração exata do percentual por notas** (`notas_numerador` e `notas_denominador`, inteiros) e as partes da composição (modalidade, pesos da mista, instrumentos avaliados) em `nota_fechada`, como as contagens de objetivos. O percentual e a nota continuam derivados: o `calculo` os refaz das partes (`FracaoCongelada`), e a nota nunca é digitada.
