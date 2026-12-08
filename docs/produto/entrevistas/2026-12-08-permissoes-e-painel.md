# 2026-12-08 — Permissões de gestão de turma e painel de pendências

> Origem: mensagens do responsável durante implementação.

## Participantes

- Gustavo (responsável pelo projeto)

## Contexto

Revisão das permissões de acesso a calendário, alunos e responsáveis, e ajustes no painel de pendências (botão de registro de conteúdo, alertas).

## Perguntas e respostas

| # | Pergunta / tema | Resposta | Registro |
| --- | --- | --- | --- |
| 1 | Quem pode editar o calendário da turma? | Administração e coordenação. O professor, mesmo regente, apenas visualiza. | D-179 |
| 2 | O calendário é por turma ou por escola? | É de toda a escola, não da turma. | D-179 |
| 3 | Eventos de turma (passeios, excursões) ficam no calendário? | Não: tela separada, cadastro pela coordenação. | D-180 |
| 4 | Quem edita alunos e responsáveis? | Administração, coordenação e secretaria. O professor só visualiza. | D-179 |
| 5 | Alertas do painel são de objetivos ou conteúdos? | De conteúdo não aplicado. `objetivo_critico` foi substituído por `conteudo_nao_aplicado`. | D-178 |
| 6 | Botão "Registrar o conteúdo" abre diálogo? | Não: vai para uma tela nova (`/aplicar`) com checkbox para registrar aplicação. Se não houver conteúdo programado, o botão fica desativado. | D-178 |
| 7 | Tela de conteúdo sem registros para o contexto selecionado | Deve exibir estado vazio "Nenhum conteúdo registrado". | — |

## Decisões tomadas

- **D-179:** administração e coordenação editam calendário, alunos e responsáveis; professor apenas visualiza. Implementada em `PodeGerirTurma`.
- **D-180:** eventos de turma (passeios, excursões) em tela separada (conceito registrado, sem implementação ainda).
- **D-178 (atualização):** botão "Registrar o conteúdo" leva a `/aplicar` (página dedicada), não mais diálogo; alertas trocados de `objetivo_critico` para `conteudo_nao_aplicado`.
