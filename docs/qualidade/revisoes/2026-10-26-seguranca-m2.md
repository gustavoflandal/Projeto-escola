# Revisão de segurança e LGPD — backend do M2 (chamada e conteúdo)

- **Data:** 2026-10-26
- **Revisor:** agente `seguranca-lgpd` (leitura independente do código; não editou nada)
- **Escopo:** `migracoes/000004`, `internal/repositorio/diario.go`, `internal/servico/diario/`, `PodeLancar`/`ExigirLancar` em `autorizacao`, `internal/transporte/api/diario.go`
- **Resultado:** nenhum achado crítico. Um alto, três médios e seis baixos, todos tratados abaixo. Os testes de regressão estão em `TestRevisaoDeSegurancaM2` e `TestHojeNoFusoDaEscola` (`internal/servico/diario/diario_test.go`).

## Achados e tratamento

| Gravidade | Achado | Tratamento |
| --- | --- | --- |
| Alta (LGPD) | A justificativa de falta convidava a registrar dado de saúde ("consulta médica") e o texto ia para a auditoria, que só aceita inserção: um pedido de correção ou eliminação ficaria impossível | A auditoria guarda só `temJustificativa`, nunca o texto. O exemplo do contrato, da tela, dos testes e da demonstração passou a ser neutro ("declaração apresentada pela família"), e a tela orienta a não registrar saúde, como já fazia no campo de observações (`seguranca-e-lgpd.md`) |
| Média (LGPD) | Qualquer pessoa com vínculo de leitura via o motivo das faltas justificadas | O motivo vai só para quem lança a aula, quem gere a turma, a coordenação e a administração; os demais recebem `justificativa: null` com o estado `FJ` |
| Média (autorização) | Professora regente promovida a coordenação continuava lançando chamada e gerindo a turma, porque o vínculo (`regente_id`, `professor_id`) não muda com o perfil | `PodeLancar` exige perfil `professor` (fora a administração), e `PodeGerirTurma` só trata como regente quem tem perfil `professor`. Vale também para o M1 |
| Média (integridade) | "Hoje" vinha do fuso do servidor; a imagem roda em UTC, e às 21h30 em Brasília o sistema já aceitaria a data seguinte | `dominio.DataDe` calcula a data em `America/Sao_Paulo` (`dominio.FusoEscola`); o binário embute a base de fusos (`time/tzdata`) |
| Baixa | Turma sem bimestres escondia as pendências de todas as turmas | A turma é pulada |
| Baixa | Regravar a grade da mesma data era auditado como criação, sem o estado anterior | Auditoria `alterar` com os itens anteriores |
| Baixa | Duas gravações simultâneas da mesma grade davam 500 | Trava da turma (`FOR UPDATE`) antes de substituir a versão |
| Baixa | `PUT` com lote vazio criava a aula e fixava a disciplina do dia | 400 `marcacoes` |
| Baixa | Conteúdo reenviado sem mudança gerava auditoria | Comparação antes de gravar (idempotente, como a chamada) |
| Baixa (desempenho) | `/painel/pendencias` recalcula tudo a cada página: cerca de 9 consultas por turma | **Aceito por ora.** Só usuários autenticados chegam aqui, e a escola-alvo tem poucas turmas (ADR-0008). Revisar no M5, com o painel da coordenação, se a medição pedir |
| Informativo | `bimestre=0` (ano todo) nos conteúdos não estava no contrato | Documentado no contrato |
| Informativo | O teste de API não cobria 404/403 nas rotas do diário | Acrescentado em `TestFluxoChamadaEConteudo` |

## Conferido e correto (segundo o revisor)

- Autorização por vínculo em todas as rotas, com 404 sem vínculo, inclusive na escrita.
- Aluno de outra turma no corpo derruba o lote inteiro (CT-34, CT-35).
- A gravação concorrente na mesma aula é serializada por `GarantirAula` (`ON CONFLICT` seguido de `FOR UPDATE`).
- CT-31 sem auditoria repetida.
- SQL todo parametrizado, com busca de curingas escapados.
- CSRF nos `PUT`.
- O log não grava corpo nem nomes.
