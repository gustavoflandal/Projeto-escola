# 0015 · Aula como unidade da chamada e grade horária semanal

- **Situação:** Aceita (M2)
- **Data:** 2026-10-26
- **Origem:** D-23 (chamada por aula nas turmas por disciplina) e D-24 (grade horária semanal), ADR-0014
- **Diverge da especificação:** a especificação liga `chamada` direto a `dia_letivo` e `conteudo_diario` a `turma + data`. Aqui as duas se ligam a uma **aula**. Na turma com regente há uma aula por dia, e as unicidades da especificação continuam valendo.

## Contexto

Na turma com regente a chamada é do dia: uma marcação por aluno e por dia letivo (RN-07). Na turma por disciplina (ADR-0014), cada professor faz a chamada **da sua aula**, e um dia pode ter duas aulas de Matemática. A frequência e as faltas passam a ser por disciplina. O responsável escolheu a grade horária semanal (D-24): o sistema precisa saber quais aulas existem em cada dia, para montar a chamada e apontar o que ficou sem lançar.

Duas estruturas de chamada diferentes (por dia e por aula) duplicariam consultas, telas, totais, pendências e auditoria.

## Decisão

1. **Aula** é a unidade de registro: `aula (id, dia_letivo_id, ordem, turma_disciplina_id)`.
   - Turma com regente: **uma** aula por dia letivo, `ordem = 1` e `turma_disciplina_id` nulo (a chamada é da turma, RN-07).
   - Turma por disciplina: uma aula por posição da grade horária naquele dia, com a disciplina.
2. `chamada (aula_id, aluno_id, estado, justificativa)`, única por `(aula_id, aluno_id)`. `conteudo_aula (aula_id, conteudo, …)`, único por `aula_id`. Na turma com regente isso equivale a "única por aluno e dia" e "única por turma e data", como na especificação.
3. **Grade horária** versionada por data de início: `grade_horaria (turma_id, vigente_desde)` e `grade_horaria_item (grade_horaria_id, dia_semana 1–6, ordem, turma_disciplina_id)`. Para uma data, vale a versão mais recente com `vigente_desde ≤ data`. Mudar a grade no meio do ano não reescreve o passado.
4. A linha de `aula` é **criada na primeira gravação** (chamada ou conteúdo), copiando a disciplina da grade vigente. Antes disso, a aula é **prevista**: derivada da grade, sem linha no banco. A aula gravada não muda se a grade mudar depois.
5. **Pendência** (RF-CHA-07, RF-REL-01) = aula prevista ou gravada, em dia letivo passado ou de hoje, **sem nenhuma marcação** ou sem conteúdo, exceto dias com `sem_registro_historico` (D-18). Chamada parcial não é pendência, porque o aluno não tem data de entrada na turma.
6. A regra "quem lança a chamada desta aula" fica num único ponto do serviço:
   - turma com regente: o regente e a administração;
   - turma por disciplina: o professor do vínculo da aula e a administração;
   - coordenação: só leitura nas duas.
   - Quem cadastra a grade horária: quem gere a turma (ADR-0014), ou seja, coordenação e administração na turma por disciplina.

## Consequências

- Uma única API, uma única tela de chamada e uma única grade mensal, parametrizadas pela aula. Na turma com regente a interface não mostra a palavra "aula".
- O total de aulas previstas por disciplina (denominador da frequência por disciplina no M5) sai da grade horária e dos dias letivos.
- Aula extra fora da grade (reposição): configurável por escola (D-25), como aula gravada com `extra = true` e a próxima ordem do dia.
- `carga_horaria` de `turma_disciplina` continua informativa; a grade horária é a fonte das aulas.
- **Nota de 2026-11-15 (D-69 A, D-71 A):** a frequência na turma por disciplina conta a falta por aula e é calculada sobre as **aulas dadas**, isto é, as aulas com chamada lançada para o aluno: `(aulas dadas − aulas faltadas) / aulas dadas`. É o mesmo critério de "dia com chamada" da turma com regente (uma aula por dia), e o valor dela não mudou. A grade horária continua a fonte das aulas **previstas** e das pendências; o denominador da frequência são as aulas efetivamente dadas.
- **Nota de 2026-11-15 (M8b, [ADR-0019](0019-frequencia-por-disciplina.md)):** a frase "a frequência e as faltas passam a ser por disciplina" foi implementada no [M8b](../marcos/m8b-frequencia-por-disciplina.md) (D-72 B). Cada aula pertence à disciplina que a deu; a **aula sem disciplina** (turma com regente) conta na linha de **todas** as disciplinas e, na frequência total, uma só vez. A frequência por disciplina é informativa: a reprovação usa a frequência total (D-75 A).
