# 0016 · Contraturno: matrícula, atividades e perfil de instrutor

- **Situação:** Aceita (desenho). O detalhamento (modelo, API e telas) fica para o contrato do marco M3b, escrito antes do código.
- **Data:** 2026-10-26
- **Origem:** pedido do responsável pelo produto e entrevista de 2026-10-26 (D-26 a D-31)
- **Diverge da especificação:** a especificação não trata de contraturno. Esta ADR acrescenta um módulo, um perfil (`instrutor`) e um dado que interessa ao Lastro (inscrições com vigência).

## Contexto

Parte dos alunos fica na escola depois do período de aula, no **contraturno**: atividades extracurriculares (skate, futebol, balé, música), reforço escolar e horário livre. As atividades:
- não geram nota;
- precisam de registro do professor ou instrutor que as conduz;
- geram **cobrança adicional** na mensalidade;
- reúnem alunos de turmas diferentes.

## Decisão

1. **Dois níveis de participação** (D-27):
   - **Matrícula no contraturno**: o aluno está no programa de contraturno no ano letivo, com data de início e de fim.
   - **Atividade**: tem horário fixo na semana e um responsável. Cada atividade vale para **todos os matriculados** no contraturno (ex.: horário livre) ou só para os **inscritos** naquela modalidade (ex.: balé), também com início e fim.
2. **Grupos próprios** (D-26): a atividade tem lista de participantes que mistura turmas e idades. Ela **não** é uma turma regular, não tem objetivos, avaliação nem nota. As regras de cálculo (RN-02 a RN-08) não se aplicam.
3. **Encontros** derivados do horário fixo (D-29), como as aulas da grade horária (ADR-0015). O sistema aponta encontro passado sem presença.
4. **Registro por encontro** (D-28): presença (`P`/`F`), atividade realizada (texto) e observação opcional por aluno, sem nota.
5. **Perfil `instrutor`** (D-30): login próprio, para quem conduz atividades sem ser professor. Ele vê só as atividades em que é responsável e, delas, só o nome dos participantes. Não vê turmas regulares, notas, observações do cadastro do aluno nem contatos de responsáveis. Um professor também pode ser o responsável por uma atividade (ex.: reforço).
6. **Gestão só pela coordenação** (D-31): criar atividades, definir horário e responsável, matricular e inscrever alunos. A administração cria as contas de instrutor (RF-ADM-01) e consulta.
7. **Frequência separada** (D-31): a presença no contraturno não entra na frequência escolar (RN-07), nem no boletim, nem na reprovação por frequência.
8. **Cobrança no Lastro** (D-31, ADR-0007): o Alcance guarda matrículas e inscrições com vigência. O Lastro, na sua Fase 2 (acoplar), lê esses dados ou recebe eventos e cobra como "atividade extracurricular, recorrente, com vigência própria", como a especificação financeira já prevê. **Nenhum valor em dinheiro existe no Alcance** (regra 13).

## Consequências

- Novo marco **M3b — Contraturno**, depois do M3 e dentro da Fase 1 (D-31).
- A matriz de permissões ganha uma coluna (`instrutor`), e a autorização ganha o vínculo "responsável pela atividade". A atividade fora do alcance responde 404, como a turma (ADR-0004).
- Novos eventos para o Lastro: `contraturno.matricula_iniciada`, `contraturno.matricula_encerrada`, `atividade.inscricao_iniciada` e `atividade.inscricao_encerrada`, com o mesmo prazo dos demais (Fase 2 do Lastro).
- **LGPD:** a observação por aluno segue a orientação do campo de observação ("registro pedagógico; não registre comportamento nem saúde").
- O instrutor é terceiro com acesso a dados de menores. A escola deve formalizar esse acesso, e o sistema registra em auditoria cada gravação dele.
