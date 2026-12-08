# Revisão de segurança — marco M1

- **Data:** 2026-10-26
- **Revisor:** agente `seguranca-lgpd`, com revisão independente e sondas executadas numa cópia do repositório
- **Escopo:** backend do M1 (estrutura escolar), conforme o [contrato do M1](../../arquitetura/marcos/m1-estrutura-escolar.md)
- **Resultado:** 1 achado alto, 2 médios, 9 baixos e 4 "a verificar". Todos foram corrigidos, registrados como decisão ou mantidos como pendência explícita.

## Achados e resolução

| # | Gravidade | Achado | Resolução | Teste de regressão |
| --- | --- | --- | --- | --- |
| 1 | **Alta** | O reaproveitamento de responsável por e-mail permitia à regente de uma turma **sobrescrever o cadastro de família de outra turma** e depois desviar o contato | **Corrigido.** O e-mail só reaproveita um cadastro quem gere todas as turmas onde ele já está vinculado, ou o administrador. O reaproveitamento nunca sobrescreve dados. Cadastro compartilhado com turma fora do alcance só tem nome e contatos alterados por quem gere todas elas (403 `RESPONSAVEL_COMPARTILHADO`) | `TestResponsavelDeOutraTurma` |
| 2 | Média | A auditoria do reaproveitamento perdia o valor anterior | **Corrigido.** O reaproveitamento não altera mais o cadastro, e a alteração audita o antes e o depois | `TestMinimizacaoNaAuditoria` |
| 3 | Média | A trava do `DROP SCHEMA` da demonstração era contornável com `?dbname=` | **Corrigido.** O nome efetivo do banco vem de `pgx.ParseConfig`, o `current_database()` é conferido depois de conectar, e a demonstração recusa produção | `ferramentas/demo` `TestConfigDemo` |
| 4 | Baixa | Corrida no responsável "principal" gerava 500 | **Corrigido.** O aluno é travado, e a violação vira 409 `PRINCIPAL_EM_ALTERACAO` | `TestPrincipalConcorrente` |
| 5 | Baixa | `cargaHoraria` acima do `smallint` gerava 500 | **Corrigido.** Limite de 1 a 2000 | `TestLimitesDeEntrada` |
| 6 | Baixa | *Deadlock* com dois administradores rebaixando um ao outro | **Corrigido.** Os administradores são travados primeiro, em ordem fixa | `TestAdministracaoDeUsuarios` (concorrência) |
| 7 | Baixa | Turma desativada continuava aceitando escrita | **Decidido (D-19):** somente leitura para quem não é administrador (403 `TURMA_INATIVA`) | `TestTurmaInativaSomenteLeitura` |
| 8 | Baixa | `dataSaida` sem validação | **Corrigido.** Precisa ser posterior ao nascimento e no máximo um ano à frente | `TestLimitesDeEntrada` |
| 9 | Baixa | Dia com bimestre corrigido à mão travava a revisão das datas dos bimestres | **Corrigido.** Coluna `bimestre_corrigido`; os demais dias são rederivados quando as datas mudam | `TestBimestresAposCorrecao` |
| 10 | Baixa | O `PATCH` de responsável permitia testar se um e-mail existe | **Aceito:** o conflito agora só ocorre para quem já gere o cadastro (achado 1) | — |
| 11 | Baixa | A renumeração era auditada como "aluno" com o id da turma | **Corrigido.** Entidade `turma` | — |
| 12 | Média (LGPD) | A auditoria guardava o aluno inteiro e os contatos | **Corrigido em parte.** Em alterações, só os campos que mudaram; telefone e e-mail mascarados. **Pendente:** política de retenção ou anonimização da auditoria (D-21) | `TestMinimizacaoNaAuditoria` |
| 13 | Baixa | Alterar ou desativar aluno sem a trava da numeração | **Corrigido.** `TravarAlunosDaTurma` | — |
| 14 | Baixa | Dias incluídos sem travar o ano letivo | **Corrigido.** `FOR SHARE` no ano letivo em `IncluirDias` e `AlterarDia` | — |
| 15 | Produto | O especialista vê as observações e o nascimento dos alunos | **Decidido (D-20):** pode ver; os contatos dos responsáveis seguem ocultos | `TestResponsaveis` (D-07) |

## O que o revisor confirmou como correto

- Vínculo conferido no serviço, antes de qualquer leitura, em toda rota com `turmaId`, `alunoId` ou `diaId`. ID inexistente ou malformado dá o mesmo 404.
- Responsável de outro aluno pelo ID dá 404 (exige a ligação aluno + responsável).
- Listagens filtradas no SQL; vínculo inativo deixa de dar acesso; o regente anterior perde o acesso na troca.
- Perfil sempre da sessão, relido do banco a cada requisição. Mudar perfil ou desativar encerra as sessões.
- D-07: contatos omitidos para quem não é regente nem coordenação ou administração.
- Senha temporária com cerca de 96 bits de `crypto/rand`, mostrada uma vez, fora da auditoria e dos logs.
- SQL parametrizado, JSON estrito, limites de tamanho, lote de dias limitado.
- Auditoria na mesma transação em todas as escritas do M1.
