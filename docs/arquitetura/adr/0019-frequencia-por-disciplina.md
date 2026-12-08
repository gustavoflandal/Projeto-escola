# 0019 · Frequência por disciplina, total para a reprovação e congelada no fechamento

- **Situação:** Aceita (desenho). O detalhamento (modelo, API, telas e casos de teste) fica no contrato do marco [M8b](../marcos/m8b-frequencia-por-disciplina.md). Três pontos seguem com valor provisório até a resposta do responsável: D-76, D-77 e D-78.
- **Data:** 2026-11-15
- **Origem:** RN-05, RN-07, RN-08, RF-ANA-05; [D-72](../../produto/decisoes-pendentes.md) B (faltas e frequência por disciplina), D-73 B (a frequência congela no fechamento), D-74 A (alerta ordenado por risco) e D-75 A (reprovação pela frequência total, LDB art. 24, VI); D-69 A e D-71 A (falta por aula, sobre as aulas dadas).
- **Estende:** a [ADR-0015](0015-aula-e-grade-horaria.md), que já dizia que "a frequência e as faltas passam a ser por disciplina". **Diverge** da RN-05, que congela só a nota, e da RN-07, que trata a frequência como um valor único da turma.

## Contexto

Na turma por disciplina, a consulta de faltas agrupa a chamada só por aluno e período. A mesma frequência e as mesmas faltas aparecem, então, em todas as disciplinas. A D-72 B pede que cada disciplina mostre as suas faltas, sobre as suas aulas dadas. A D-75 A pede que a reprovação por frequência use a frequência total do aluno, isto é, todas as aulas de todas as disciplinas, e não a de cada disciplina. A D-73 B pede que a frequência de um período fechado congele junto com a nota, como a RN-05 já faz com a nota.

A turma pode mudar de organização no meio do ano (`AlterarTurma`) e pode ter os dois tipos de aula. A regra de pertencimento precisa valer pela aula, e não pela organização atual.

## Decisão

1. **A unidade é a aula dada** (D-71 A): a aula, em dia letivo, com chamada lançada para o aluno. A fórmula continua uma só, `calculo.CalcFrequencia`. O percentual é nulo ("—") sem aula dada, nunca 0%.
2. **Pertencimento pela aula.** A aula com `turma_disciplina_id` pertence àquela disciplina e conta só na linha dela. A aula sem disciplina (turma com regente) pertence à turma e conta na linha de **todas** as disciplinas. Na frequência total, cada aula conta uma vez.
3. **A frequência por disciplina é informativa.** Só a **frequência total anual** entra em `CalcResultado` e no resultado geral do boletim (RN-08, D-75 A). A frequência de uma disciplina nunca reprova nem aprova.
4. **Congelamento (D-73 B).** O fechamento (`turma_disciplina` × período) grava as **contagens** da chamada: aulas dadas, faltas `F` e faltas `FJ`, por aluno e por escopo (`disciplina` ou `turma`), na tabela `frequencia_fechada`, somente inserção. O percentual nunca é gravado: é refeito pelo `calculo`, como a nota do período fechado. Essa é a mesma exceção da regra inegociável 1 para a nota congelada (RN-05), estendida às contagens.
5. **A total não é gravada.** Ela é a soma das partes, cada uma congelada ou ao vivo conforme o fechamento da sua disciplina. Gravar a total criaria uma segunda fonte, que ficaria velha quando outra disciplina fechasse depois.
6. **Aulas da turma (regente).** Congelam quando o período fecha para a turma, isto é, quando a **última** disciplina ativa o fecha. É o valor provisório da D-76 e fica concentrado em um ponto de decisão, para a troca ser pequena.
7. **Reabertura.** O período reaberto volta a ser lido ao vivo; as linhas antigas ficam (somente inserção); o novo fechamento grava linhas novas.
8. **Alunos inativos** com chamada no período também têm linha congelada, para o boletim do aluno transferido não mudar de valor.
9. **Alerta (D-74 A).** O alerta "frequência em risco" usa a total anual, congelada onde houver fechamento, em ordem crescente de frequência.
10. **Unidade "aula" para todos os perfis** neste marco. A contagem por dia e o limite por número de faltas (Argentina, lacuna L8) ficam para o M11. Nenhuma coluna nova de perfil entra agora.
11. **O cálculo continua em um só lugar.** O pacote `calculo` ganha `ContagemChamada` e `FrequenciaDaContagem` (funções) e `FrequenciaTotal` (campo, em `ResultadoPeriodo` e em `LinhaAnual`; não é função). A total conta também as aulas de vínculo desativado (regra 🔧 da 5.2 do contrato): hoje a total já as conta, e tirá-las mudaria o valor. A escolha entre o congelado e o ao vivo, e a soma das partes, ficam em `servico/apuracao`, sem fórmula.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Reprovar pela frequência de cada disciplina | A D-75 A escolheu a frequência total (LDB art. 24, VI): 70% em uma disciplina com 87,5% no total não reprova. |
| Gravar o percentual no fechamento | Criaria um valor derivado persistido. Gravam-se as contagens, e o `calculo` refaz o percentual. |
| Gravar também a total no fechamento | Segunda fonte, velha quando outra disciplina fechasse depois. |
| Colunas novas em `nota_fechada` | Ela tem uma linha por aluno com objetivo; a frequência existe para quem tem chamada, com ou sem objetivo, e tem dois escopos. |
| Pertencimento pela organização atual da turma | A organização pode mudar no meio do ano, e a turma pode ter os dois tipos de aula. |
| Congelar a aula da turma no primeiro fechamento (D-76 B) ou por disciplina (D-76 C) | A B perderia correções feitas antes de terminar o fechamento; a C mostraria faltas diferentes para a mesma chamada. Provisório: A. |

## Consequências

- **Positivas:** cada disciplina mostra as suas faltas; a reprovação segue a lei; o boletim de um período fechado não muda por correção posterior; a turma com regente não muda nenhum valor.
- **Negativas e custos:** uma tabela nova e uma leitura que escolhe entre dado congelado e ao vivo; a correção de chamada de período fechado deixa de aparecer no boletim (D-77: sem aviso, provisório).
- **O que muda no código e nos documentos:** migração `000018_frequencia_fechada` (com preenchimento dos fechamentos existentes); `calculo` e o repositório (bloco 1 do M8b); fechamento, apuração, quadro, boletim, painel e alerta (blocos seguintes); modelo de dados, API, ADR-0015, ADR-0002, ADR-0017, contrato do M8, skills e rastreabilidade, conforme a seção 16 do contrato.
