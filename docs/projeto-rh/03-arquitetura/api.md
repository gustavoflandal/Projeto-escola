# API — Módulo de RH

> Derivado de: [convenções de API do Alcance](../../arquitetura/api.md). Valem integralmente: REST sobre `/api/v1`, cookie de sessão `HttpOnly`, token CSRF em toda escrita, envelope de erro padrão, paginação de 25 ([ADR-0013](../../arquitetura/adr/0013-paginacao.md)) e **404 para recurso fora do alcance do usuário** ([ADR-0004](../../arquitetura/adr/0004-autorizacao-por-vinculo.md)).

## 1. Convenções próprias

| Regra | Detalhe |
| --- | --- |
| Prefixo | `/api/v1/pessoal/…` para a equipe; `/api/v1/pessoal/meu/…` para o autoatendimento |
| Módulo desligado | **Todas** as rotas respondem 404, sem corpo que revele a existência do módulo (`CTP-10`) |
| Classificação obrigatória | Toda rota declara o papel mínimo e se é limitada por lotação. Um teste percorre o roteador e falha se alguma rota não estiver classificada |
| Autoatendimento | O funcionário é resolvido **pela sessão**. Nenhuma rota `/meu/…` aceita `funcionario_id` do cliente |
| Campos restritos | Remuneração e desempenho **não são serializados** para quem não tem papel, em vez de serem escondidos na tela (`CTP-12`) |
| Sessão da família | Recusada em todas as rotas do módulo ([ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md)) |

## 2. Cadastro e configuração — `CAD`, `ADM`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET /pessoal/funcionarios` | operador, gestor, coordenação¹, chefia¹ | Lista com busca e filtros, paginada |
| `POST /pessoal/funcionarios` | operador, gestor | Cadastra |
| `GET /pessoal/funcionarios/{id}` | operador, gestor, coordenação¹, chefia¹ | Ficha, com os campos que o papel alcança |
| `PATCH /pessoal/funcionarios/{id}` | operador, gestor | Altera dados cadastrais |
| `POST /pessoal/funcionarios/{id}/vinculos` | operador, gestor | Novo vínculo (encerra o vigente) |
| `GET /pessoal/funcionarios/{id}/vinculos` | operador, gestor | Histórico funcional |
| `PUT /pessoal/funcionarios/{id}/lotacoes` | operador, gestor | Define lotações e percentuais |
| `GET /pessoal/funcionarios/{id}/habilitacoes` | operador, gestor, coordenação | Habilitações |
| `PUT /pessoal/funcionarios/{id}/habilitacoes` | operador, gestor | Grava habilitações |
| `POST /pessoal/funcionarios/{id}/desligamento` | gestor | Abre o desligamento; devolve as pendências bloqueantes |
| `GET /pessoal/funcionarios/{id}/ficha.pdf` | operador, gestor | PDF com marca de confidencialidade; registra em auditoria |
| `GET` `POST` `PATCH` `/pessoal/cargos` | gestor | Catálogo de cargos |
| `GET` `POST` `PATCH` `/pessoal/tipos-vinculo` | gestor | Catálogo de vínculos |
| `GET` `POST` `PATCH` `/pessoal/lotacoes` | gestor | Catálogo de lotações |
| `GET` `PUT` `/pessoal/perfil` | gestor | Perfil de pessoal; `PUT` sobe a versão |
| `GET` `POST` `DELETE` `/pessoal/papeis` | gestor | Concede e revoga papéis; sempre auditado |
| `GET` `PUT` `/pessoal/configuracao/modulo` | gestor | Liga e desliga o módulo (`escola.pessoal_ligado`) |

¹ Limitado por lotação e à ficha reduzida.

## 3. Atribuição e carga — `ATR`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET /pessoal/atribuicoes?ano_letivo_id=` | coordenação, gestor | Versões da atribuição do ano |
| `POST /pessoal/atribuicoes` | coordenação, gestor | Cria rascunho, opcionalmente copiando o ano anterior |
| `GET /pessoal/atribuicoes/{id}` | coordenação, gestor | Rascunho com itens, conflitos e avisos |
| `PUT /pessoal/atribuicoes/{id}/itens` | coordenação, gestor | Grava itens em lote, transacional; **422** com a lista de conflitos quando houver |
| `GET /pessoal/atribuicoes/{id}/verificacao` | coordenação, gestor | Conflitos, carga por docente, hora-atividade, habilitação |
| `POST /pessoal/atribuicoes/{id}/publicacao` | coordenação, gestor | Publica: grava `turma_disciplina` e a grade em transação única |
| `GET /pessoal/atribuicoes/{id}/comparacao?com={id}` | coordenação, gestor | Diferenças entre versões |
| `GET /pessoal/funcionarios/{id}/grade?semana=` | coordenação, gestor, operador | Grade pessoal do docente |
| `GET` `PUT` `/pessoal/funcionarios/{id}/restricoes` | coordenação, gestor | Preferências e restrições |

## 4. Ponto e jornada — `PON`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET` `PUT` `/pessoal/funcionarios/{id}/escala` | operador, gestor, chefia¹ | Escala semanal |
| `GET /pessoal/ponto?competencia=&lotacao_id=` | operador, gestor, chefia¹ | Espelho do mês por funcionário |
| `PUT /pessoal/ponto/{funcionario_id}/{data}` | operador, gestor, chefia¹ | Grava apontamento do dia |
| `POST /pessoal/ponto/importacao` | operador, gestor | Importa arquivo de relógio; devolve a conciliação antes de gravar |
| `POST /pessoal/ponto/fechamento` | operador, gestor | Fecha o ponto da competência |
| `GET /pessoal/banco-horas/{funcionario_id}` | operador, gestor | Extrato e saldo |

## 5. Ausências, férias e substituição — `AFA`, `SUB`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET /pessoal/ausencias?de=&ate=&lotacao_id=` | operador, gestor, coordenação¹ | Mapa de ausências (sem documento para a coordenação) |
| `POST /pessoal/ausencias` | operador, gestor, chefia¹ | Registra; devolve as **aulas afetadas** já calculadas |
| `PATCH /pessoal/ausencias/{id}` | operador, gestor | Altera período ou tipo; recalcula aulas afetadas |
| `POST /pessoal/ausencias/{id}/encerramento` | operador, gestor | Registra o retorno efetivo |
| `GET /pessoal/aulas-afetadas?data=&situacao=pendente` | coordenação, operador, gestor | Fila "aulas sem professor" |
| `GET /pessoal/aulas-afetadas/{id}/candidatos` | coordenação, operador, gestor | Candidatos a cobrir, ordenados (`RFP-SUB-01`) |
| `PUT /pessoal/aulas-afetadas/{id}/desfecho` | coordenação, operador, gestor | Registra o desfecho; cria `permissao_aula` quando houver substituto; **422** em conflito, salvo justificativa de gestor |
| `GET /pessoal/substitutos` | coordenação, operador, gestor | Banco de substitutos com disponibilidade |
| `GET /pessoal/ferias?competencia=` | operador, gestor | Saldos, programações e escala |
| `POST /pessoal/ferias/programacoes` | operador, gestor | Programa; devolve avisos de choque com o calendário |
| `POST /pessoal/ferias/programacoes/{id}/aprovacao` | gestor | Aprova |

## 6. Documentos e formação — `DOC`, `FOR`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET /pessoal/conformidade?lotacao_id=&situacao=` | operador, gestor, coordenação² | Matriz de conformidade |
| `GET /pessoal/funcionarios/{id}/documentos` | operador, gestor | Documentos e validades |
| `POST /pessoal/funcionarios/{id}/documentos` | operador, gestor | Registra; anexo só se o tipo guardar teor |
| `GET /pessoal/documentos/{id}/arquivo` | operador, gestor | Endpoint autenticado; **registra a leitura na cadeia `acesso`** da auditoria (`CTP-18`) |
| `GET` `POST` `PATCH` `/pessoal/tipos-documento` | gestor | Catálogo |
| `GET` `POST` `PATCH` `/pessoal/formacoes` | coordenação, operador, gestor | Ações de formação |
| `PUT /pessoal/formacoes/{id}/participacoes` | coordenação, operador, gestor | Presença em lote |
| `GET /pessoal/formacoes/resumo?ano_letivo_id=` | coordenação, gestor | Horas por funcionário e por cargo, contra a meta |

² Só a situação (em dia, a vencer, vencido, ausente), nunca o documento.

## 7. Desempenho — `DES`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET` `POST` `PATCH` `/pessoal/observacoes` | coordenação, gestor | Observação de aula; rascunho visível só ao autor |
| `POST /pessoal/observacoes/{id}/publicacao` | coordenação, gestor | Publica como devolutiva; torna imutável |
| `GET` `PUT` `/pessoal/funcionarios/{id}/plano-desenvolvimento` | coordenação, gestor | Plano individual |
| `GET` `POST` `PATCH` `/pessoal/roteiros-observacao` | gestor | Roteiros |

## 8. Apuração — `APU`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET /pessoal/apuracoes` | operador, gestor | Competências e situações |
| `POST /pessoal/apuracoes` | operador, gestor | Abre a competência e propõe as variáveis |
| `GET /pessoal/apuracoes/{id}` | operador, gestor | Variáveis propostas e finais, por funcionário |
| `PATCH /pessoal/apuracoes/{id}/itens` | operador, gestor | Ajusta com justificativa obrigatória |
| `POST /pessoal/apuracoes/{id}/aprovacao` | **gestor** | Aprova |
| `POST /pessoal/apuracoes/{id}/fechamento` | **gestor** | Fecha; torna imutável |
| `POST /pessoal/apuracoes/{id}/exportacao` | operador, gestor | Exporta (CSV, `.xlsx`); exige aprovação (`CTP-20`); auditado |

## 9. Indicadores — `IND`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET /pessoal/indicadores/absenteismo?de=&ate=` | gestor, coordenação³ | `RFP-IND-01` |
| `GET /pessoal/indicadores/aulas-nao-dadas?periodo_id=` | gestor, coordenação | `RFP-IND-02` e `RFP-IND-03` |
| `GET /pessoal/indicadores/rotatividade?ano=` | gestor | `RFP-IND-04` |
| `GET /pessoal/indicadores/habilitacao?ano_letivo_id=` | gestor, coordenação | `RFP-IND-05` |
| `GET /pessoal/indicadores/formacao?ano_letivo_id=` | gestor, coordenação | `RFP-IND-06` |
| `GET /pessoal/indicadores/conformidade` | gestor | `RFP-IND-07` |
| `GET /pessoal/indicadores/carga?ano_letivo_id=` | gestor, coordenação | `RFP-IND-08` |

³ Restrito aos docentes da sua coordenação.

## 10. Autoatendimento — `AUT`

Todas resolvem o funcionário pela sessão. Usuário sem funcionário vinculado recebe **404**.

| Método e rota | O que faz |
| --- | --- |
| `GET /pessoal/meu/resumo` | Carga, pendências, próximos eventos |
| `GET /pessoal/meu/grade?semana=` | A própria grade |
| `GET /pessoal/meu/ponto?competencia=` | O próprio espelho |
| `POST /pessoal/meu/ponto/solicitacoes` | Solicita ajuste de apontamento |
| `GET /pessoal/meu/ferias` | Saldo, períodos, programações |
| `POST /pessoal/meu/ferias/solicitacoes` | Solicita período |
| `GET /pessoal/meu/ausencias` | As próprias ausências |
| `POST /pessoal/meu/ausencias` | Justifica ausência e envia atestado; **sem campo de diagnóstico** (`CTP-19`) |
| `GET /pessoal/meu/documentos` | Os próprios documentos e validades |
| `POST /pessoal/meu/documentos` | Envia documento para conferência |
| `GET /pessoal/meu/formacao` | Horas e certificados |
| `POST /pessoal/meu/formacao/certificados` | Envia certificado |
| `GET /pessoal/meu/substituicoes` | Substituições que lhe couberam |
| `POST /pessoal/meu/substituicoes/{id}/ciencia` | Confirma ciência |
| `GET /pessoal/meu/devolutivas` | Observações publicadas |
| `POST /pessoal/meu/devolutivas/{id}/resposta` | Responde |
| `GET /pessoal/meu/espelho?competencia=` | Espelho da apuração |

## 11. Erros próprios

Seguem o envelope do Alcance (`codigo`, `mensagem`, `detalhes`). Nenhuma mensagem revela dado de outro funcionário.

| Código | Quando | HTTP |
| --- | --- | --- |
| `pessoal_modulo_desligado` | Qualquer rota com o módulo desligado — **não é usado em resposta**: a rota simplesmente não existe | 404 |
| `pessoal_conflito_horario` | Atribuição ou substituição em conflito; `detalhes` nomeia a aula | 422 |
| `pessoal_carga_fora_do_contrato` | Carga acima ou abaixo da contratada; **aviso**, não bloqueio | 200 com avisos |
| `pessoal_hora_atividade_insuficiente` | Abaixo do mínimo do perfil; aviso | 200 com avisos |
| `pessoal_sem_habilitacao` | Docente sem habilitação na disciplina; aviso | 200 com avisos |
| `pessoal_justificativa_obrigatoria` | Superar aviso, ou ajustar apuração, sem justificativa | 422 |
| `pessoal_ausencia_sobreposta` | Período que se sobrepõe a outra ausência do mesmo tipo | 409 |
| `pessoal_apuracao_fechada` | Alteração em competência fechada | 409 |
| `pessoal_apuracao_sem_aprovacao` | Exportar antes da aprovação | 409 |
| `pessoal_desligamento_bloqueado` | Pendências; `detalhes` lista os períodos sem fechar | 409 |
