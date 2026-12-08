# API — Módulo de Ponto

> Derivado de: [convenções de API do Alcance](../../arquitetura/api.md) e [API do RH](../../projeto-rh/03-arquitetura/api.md). Valem: REST sobre `/api/v1`, cookie de sessão, token CSRF em escrita, envelope de erro, paginação de 25 e **404 para recurso fora do alcance**.

## 1. Convenções próprias

| Regra | Detalhe |
| --- | --- |
| Prefixos | `/api/v1/ponto/…` equipe · `/api/v1/ponto/meu/…` autoatendimento · `/api/v1/coletor/…` aplicativo e totem |
| Módulo desligado | Todas as rotas respondem **404** (`CTT-26`) |
| RH desligado | O módulo não liga; a configuração recusa com mensagem clara (`CTT-25`) |
| Papéis | Os do RH (`pessoal_*`), mais `ponto_totem`, que é **de aparelho** |
| Escopo do coletor | A sessão do coletor e a credencial do totem **só** alcançam `/api/v1/coletor/…`; qualquer outra rota responde 404 (`CTT-39`, `CTT-43`) |
| Autoatendimento | Funcionário resolvido **pela sessão**; nenhuma rota `/meu/…` aceita `funcionario_id` do cliente |
| Escrita de marcação | Só por `/api/v1/coletor/marcacoes` e pela importação. **Não existe** rota que crie marcação para outra pessoa (`RNT-02`) |
| Sem rota de alteração | Não existe `PATCH` nem `DELETE` de marcação, em nenhum papel (`RNT-03`) |

## 2. Coletor — `COL`, `APK`

| Método e rota | Quem | O que faz |
| --- | --- | --- |
| `POST /coletor/sessao` | Aparelho pessoal | Vincula o aparelho ao funcionário com um código de pareamento; devolve sessão de longa duração |
| `POST /coletor/totem/sessao` | Aparelho totem | Autentica o aparelho com a credencial cadastrada |
| `GET /coletor/hoje` | Sessão pessoal | Previsto do dia, marcações já feitas, próximo registro esperado, pendências |
| `POST /coletor/marcacoes` | Sessão pessoal ou totem | Cria a marcação. Corpo: `identificador_local`, `tipo`, `momento_aparelho`, `latitude`, `longitude`, `precisao_m`, `local_suspeito`, e, no totem, `identificacao` e o código do funcionário. Devolve `nsr`, `momento_oficial` e código de verificação. **Idempotente** por `identificador_local` + aparelho |
| `POST /coletor/marcacoes/lote` | Sessão pessoal | Envia a fila offline; devolve o resultado item a item, com os já gravados marcados como duplicados |
| `GET /coletor/hora` | Qualquer sessão de coletor | Hora do servidor, para medir a deriva |
| `GET /coletor/versao` | Qualquer | Versão mínima e a mais recente do aplicativo, com o link |
| `GET /coletor/identificacao/{codigo}` | Totem | Confirma que o código corresponde a um funcionário ativo e devolve **apenas** o primeiro nome, para a confirmação na tela. Não lista, não busca, não pagina |
| `GET /coletor/meu/espelho?competencia=` | Sessão pessoal | Espelho do mês |
| `POST /coletor/meu/ajustes` | Sessão pessoal | Solicita ajuste ou abono |

## 3. Escala e previsto — `ESC`, `DOC`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET` `PUT` `/ponto/escalas/{funcionario_id}` | operador, gestor, chefia¹ | Escala semanal com turnos |
| `GET /ponto/previsto?de=&ate=&lotacao_id=` | operador, gestor, coordenação¹, chefia¹ | Jornada prevista do período |
| `POST /ponto/previsto/recalculo` | operador, gestor | Recalcula o previsto de um período aberto |
| `GET` `POST` `PATCH` `/ponto/eventos` | operador, gestor | Evento que gera jornada (reunião, conselho, formação) |
| `GET` `POST` `PATCH` `/ponto/atividades-externas` | coordenação, operador, gestor | Atividade externa autorizada; suspende a cerca |
| `GET /ponto/painel-do-dia` | coordenação, operador, gestor, chefia¹ | Quem está, quem falta, aulas da primeira hora sem professor, pendências |

¹ Limitado por lotação.

## 4. Tratamento, ajustes e fechamento — `TRA`, `AJU`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET /ponto/tratamento?competencia=&lotacao_id=` | operador, gestor, chefia¹ | Grade funcionário × dia, com pendências |
| `GET /ponto/tratamento/{funcionario_id}/{data}` | operador, gestor, chefia¹, coordenação¹ | Detalhe do dia: marcações, ajustes, turnos, apuração, sinais |
| `GET /ponto/ajustes?situacao=solicitado` | operador, gestor, chefia¹ | Fila de solicitações |
| `POST /ponto/ajustes` | operador, gestor | Ajuste de ofício, visível ao funcionário |
| `POST /ponto/ajustes/{id}/decisao` | operador, gestor, chefia¹ | Aprova ou recusa; recusa exige motivo. Acima da alçada, exige `pessoal_gestor` |
| `GET` `POST` `PATCH` `/ponto/motivos` | gestor | Catálogo de motivos de ajuste e abono |
| `GET /ponto/fechamentos` | operador, gestor | Competências e situações |
| `POST /ponto/fechamentos` | operador, gestor | Abre a competência |
| `GET /ponto/fechamentos/{id}/pendencias` | operador, gestor | O que impede fechar |
| `POST /ponto/fechamentos/{id}/conferencia` | operador, gestor | Marca como conferido e gera os espelhos |
| `POST /ponto/fechamentos/{id}/fechamento` | **gestor** | Fecha; torna imutável; libera as variáveis ao RH |
| `GET /ponto/fechamentos/{id}/variaveis` | operador, gestor | Variáveis do mês, em horas e dias |

## 5. Banco de horas, espelho e indicadores

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET /ponto/banco-horas/{funcionario_id}` | operador, gestor, chefia¹ | Saldo e extrato |
| `POST /ponto/banco-horas/compensacoes` | operador, gestor | Programa folga de compensação |
| `GET /ponto/espelhos?competencia=` | operador, gestor | Situação dos espelhos: gerado, visto, contestado |
| `GET /ponto/espelhos/{id}.pdf` | operador, gestor | PDF; auditado |
| `POST /ponto/espelhos/{id}/resposta` | operador, gestor | Responde a uma contestação |
| `GET /ponto/indicadores/presenca-agora` | gestor, coordenação, chefia¹ | `RFT-IND-01` |
| `GET /ponto/indicadores/aderencia?de=&ate=` | gestor, coordenação¹ | `RFT-IND-03` |
| `GET /ponto/indicadores/pendencias` | gestor, operador | `RFT-IND-05` |
| `GET /ponto/indicadores/fora-da-cerca?de=&ate=` | gestor | `RFT-IND-06` |

## 6. Importação — `IMP`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET` `POST` `PATCH` `/ponto/leiautes` | gestor | Leiautes de importação |
| `POST /ponto/importacoes` | operador, gestor | Envia o arquivo; **apenas concilia** e devolve o relatório. Nada é gravado |
| `GET /ponto/importacoes/{id}` | operador, gestor | Conciliação e pendências |
| `POST /ponto/importacoes/{id}/aplicacao` | operador, gestor | Grava as marcações conciliadas, em transação única |
| `POST /ponto/importacoes/{id}/cancelamento` | operador, gestor | Descarta |

## 7. Fiscalização — `FIS`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `POST /ponto/exportacoes/marcacoes` | operador, gestor | **Nível 1:** marcações brutas, com o aviso no cabeçalho de que não é AFD |
| `POST /ponto/exportacoes/tratamento` | operador, gestor | Jornada tratada e histórico de ajustes |
| `POST /ponto/verificacoes-integridade` | operador, gestor | Verifica a cadeia de um período; devolve o NSR da quebra, se houver |
| `POST /ponto/exportacoes/afd` | gestor | **Nível 2 apenas.** No nível 1, a rota **não existe** (404) |
| `POST /ponto/exportacoes/aej` | gestor | **Nível 2 apenas** |
| `GET /ponto/marcacoes/{nsr}/comprovante.pdf` | gestor, operador, e o próprio funcionário | **Nível 2:** comprovante assinado. No nível 1, devolve o **recibo**, sem os termos legais |
| `GET` `POST` `/ponto/documentos-fornecedor` | gestor | **Nível 2:** registro do programa e documentos do fornecedor |

## 8. Administração — `ADM`

| Método e rota | Papel | O que faz |
| --- | --- | --- |
| `GET` `PUT` `/ponto/configuracao/modulo` | gestor | Liga e desliga; recusa ligar sem o RH ligado |
| `GET` `PUT` `/ponto/configuracao/nivel` | gestor | Nível de conformidade; subir para 2 exige os documentos do fornecedor registrados |
| `GET` `PUT` `/ponto/perfil` | gestor | Perfil de jornada; `PUT` sobe a versão |
| `GET` `POST` `/ponto/aparelhos` | gestor | Cadastra aparelho; devolve o código de pareamento (pessoal) ou a credencial (totem) **uma única vez** |
| `POST /ponto/aparelhos/{id}/revogacao` | gestor | Revoga; o aparelho para de registrar no próximo contato |
| `GET` `PUT` `/ponto/configuracao/biometria` | gestor | Liga a face, com o texto de consentimento e o método alternativo |

## 9. Autoatendimento — `ESP`

| Método e rota | O que faz |
| --- | --- |
| `GET /ponto/meu/hoje` | Previsto, marcações, pendências |
| `GET /ponto/meu/marcacoes?de=&ate=` | As próprias marcações, com NSR e código de verificação |
| `GET /ponto/meu/espelho?competencia=` | Espelho do mês |
| `GET /ponto/meu/espelho/{id}.pdf` | PDF do próprio espelho |
| `POST /ponto/meu/espelho/{id}/manifestacao` | Concorda ou contesta |
| `GET` `POST` `/ponto/meu/ajustes` | Os próprios pedidos; solicita novo |
| `GET /ponto/meu/banco-horas` | Saldo e extrato próprios |
| `POST /ponto/meu/consentimento-biometria` | Concede ou revoga o consentimento |

## 10. Erros próprios

| Código | Quando | HTTP |
| --- | --- | --- |
| `ponto_aparelho_nao_autorizado` | Aparelho revogado ou desconhecido | 401 |
| `ponto_marcacao_duplicada` | Dentro do intervalo mínimo entre marcações; informa a existente | 409 |
| `ponto_marcacao_ja_registrada` | Reenvio idempotente; devolve o NSR original | 200 |
| `ponto_deriva_excedida` | Hora do aparelho fora do limite; a marcação **é aceita** e fica pendente | 201 com aviso |
| `ponto_fora_da_cerca` | Fora da área; **aviso**, nunca recusa | 201 com aviso |
| `ponto_funcionario_inativo` | Funcionário desligado ou sem vínculo vigente no RH | 422 |
| `ponto_competencia_fechada` | Qualquer escrita em mês fechado | 409 |
| `ponto_ajuste_pendente` | Fechamento com ajuste sem decisão | 409 |
| `ponto_ajuste_acima_da_alcada` | Decisão exige `pessoal_gestor` | 403 ao próprio solicitante com papel insuficiente; 404 a quem não tem papel algum |
| `ponto_rh_desligado` | Tentativa de ligar o módulo sem o RH | 422 |
| `ponto_nivel_insuficiente` | Rota do nível 2 no nível 1 | 404 (a rota não existe) |
| `ponto_importacao_nao_conciliada` | Aplicar importação com pendência | 409 |
| `ponto_integridade_quebrada` | Verificação encontrou quebra; devolve o NSR | 200 com resultado |
