# Entrevista — 2026-12-07 · Conteúdo aplicado e bloqueio de edição

> Origem: conversa com o responsável pelo projeto durante a sessão de desenvolvimento.

## Contexto

O responsável pediu três mudanças ao painel e à gestão de conteúdos:

1. No painel, trocar os alertas de "objetivo crítico" por conteúdos programados e não aplicados.
2. Criar um estado "aplicado" para conteúdos, com bloqueio de edição.
3. Proteger objetivos já avaliados contra edição e exclusão.

## Perguntas e respostas

| # | Pergunta | Resposta | Registro |
| --- | --- | --- | --- |
| 1 | "Conteúdo programado" é conteúdo já registrado no sistema ou algo a criar? | Conteúdo já registrado (com título e texto) | D-178 |
| 2 | Conteúdos existentes no banco devem ser considerados aplicados ou não aplicados? | Já aplicados (migração marca `aplicado = true`) | D-178 |
| 3 | Conteúdo aplicado pode ser editado ou excluído? | Não, fica somente leitura | D-178, item 2 |
| 4 | Objetivos podem ser editados depois de avaliados? | Não; ficam inacessíveis para edição e exclusão | D-178, item 4 |
| 5 | Objetivos podem ser incluídos depois do bimestre fechado? | Podem ser incluídos enquanto o bimestre estiver aberto | D-178, item 4 |
| 6 | O link "Ver →" nos alertas deve ser mantido? | Não, remover — está "inócuo, não ajuda nada" | D-178, item 7 |
| 7 | O que deve substituir os alertas de objetivo crítico? | Conteúdos programados e não aplicados | D-178, item 5 |
| 8 | O que "Registrar o conteúdo" deve fazer na pendência? | Abrir tela com conteúdos programados para a data/disciplina com checkbox "Aplicado" | D-178, item 6 |
