# 0014 · Organização da turma: com regente ou por disciplina

- **Situação:** Aceita (M1); a parte de chamada e frequência será detalhada no contrato do M2
- **Data:** 2026-10-26
- **Origem:** orientação do responsável pelo produto e entrevista de 2026-10-26 (D-23)
- **Diverge da especificação:** premissa 3 ("uma turma tem exatamente um professor regente") e RN-07 (frequência pela chamada diária) passam a valer só para turmas **com regente**

## Contexto

A especificação nasceu de uma turma do 4º ano com professora regente. A escola também tem turmas do 6º ao 9º ano em que **cada matéria é dada por um professor**, e as duas organizações convivem na mesma escola.

## Decisão

1. A turma tem o campo **`organizacao`**, escolhido no cadastro:

| | `unidocente` (com regente) | `por_disciplina` |
| --- | --- | --- |
| Uso típico | 1º ao 5º ano | 6º ao 9º ano |
| Regente | Obrigatório (`regente_id`) | Não existe (`regente_id` nulo) |
| Quem gerencia alunos, responsáveis, calendário e dados da turma | Regente e administração | **Coordenação** e administração |
| Chamada (M2) | Diária, pelo regente (RN-07) | **Por aula**, cada professor na sua disciplina |
| Faltas no boletim (M2) | Total do bimestre | **Por disciplina** |
| Reprovação por frequência (M2) | Presenças ÷ dias letivos | Presenças ÷ **total de aulas** do período |

2. Nos dois tipos, cada disciplina da turma tem seu professor (`turma_disciplina.professor_id`), e o professor avalia só a sua disciplina (ADR-0004).
3. A autorização "gerir a turma" passa a ser: **administração**; o **regente**, se a turma for com regente; a **coordenação**, se for por disciplina. A regra fica num único ponto (`autorizacao.Acesso.PodeGerir`), e o servidor informa no `GET /eu` (`gerir`) para a interface só mostrar o que o usuário pode fazer.
4. O banco garante a coerência: turma com regente precisa de `regente_id`; turma por disciplina não pode ter.
5. Mudar a organização de uma turma é ação do administrador. Ao passar para "com regente", é obrigatório indicar o regente.

## Consequências

- **M2:** a chamada ganha a noção de **aula** nas turmas por disciplina. Falta decidir como o sistema sabe quantas aulas cada disciplina tem por dia: grade horária semanal ou lançamento livre pelo professor (D-24).
- **M5:** o boletim e a frequência ganham a variante por disciplina.
- A planilha de 2026 (4ºB) é uma turma com regente; a migração não muda.
