# API — Alcance Comunica

> Derivado de: [especificação](../02-especificacao/especificacao-modulo-comunicacao.md), [arquitetura](arquitetura.md) e [API do Alcance](../../arquitetura/api.md). Catálogo inicial, revisto em 2026-11-22 depois da C-02; cada marco detalha as suas rotas no contrato.

## Convenções

São as do Alcance, porque é a mesma API: prefixo `/api/v1`, JSON em `camelCase`, datas ISO 8601 com fuso, envelope de erro `{ "erro": { "codigo", "mensagem", "campos" } }`, paginação por cursor, escrita autenticada com `X-CSRF-Token`. Fora do alcance, 404; sem permissão, 403; regra de negócio, 422; conflito de estado, 409; limite, 429.

Toda escrita que cria mensagem ou resposta aceita o cabeçalho `Idempotency-Key` (`RNC-11`).

**Duas portas (decisão A4 da arquitetura):**

| Prefixo | Quem | Sessão |
| --- | --- | --- |
| `/api/v1/familia/…` | Responsáveis | Cookie `alcance_familia` |
| `/api/v1/comunica/…` e as rotas atuais | Equipe da escola | Cookie `alcance_sessao`, como hoje |

A sessão da família é recusada em toda rota fora de `/familia`, e a da equipe, em toda rota dentro dela. Com o módulo desligado, os dois prefixos respondem 404.

Nas tabelas abaixo, a coluna "Quem" indica a porta: rotas de responsável ficam sob `/api/v1/familia`; as demais, sob `/api/v1/comunica`.

## Catálogo

### Conta da família
| Método e rota | O que faz | Quem |
| --- | --- | --- |
| `GET /convites/{token}` | Valida o convite e devolve nome e escola | Público, com limite por IP |
| `POST /convites/{token}/aceite` | Define senha e registra o aceite de privacidade | Público |
| `POST /sessao` · `DELETE /sessao` | Entra e sai | Responsável |
| `GET /eu` | Responsável, alunos alcançados, opções da escola, token CSRF | Responsável |
| `GET /eu/dispositivos` · `DELETE /eu/dispositivos/{id}` | Aparelhos com sessão | Responsável |
| `POST /senha/recuperacao` · `POST /senha/redefinicao` · `POST /senha/troca` | Senha | Responsável |

A equipe continua entrando pelas rotas de sessão que o Alcance já tem.

### Comunicados
| Método e rota | O que faz | Quem |
| --- | --- | --- |
| `GET /caixa-de-entrada?aluno=&categoria=&pendentes=` | Comunicados recebidos | Responsável |
| `GET /comunicados/{id}` | Texto, anexos, situação da própria resposta; marca leitura | Destinatário, autor, coordenação |
| `PUT /comunicados/{id}/resposta` | Ciência ou autorização, por aluno | Responsável |
| `GET /comunicados?meus=` | Enviados | Professor, coordenação |
| `POST /comunicados` · `PUT /comunicados/{id}` | Cria e altera rascunho | Professor, coordenação |
| `POST /comunicados/previa-de-alcance` | Conta alunos e responsáveis do destino | Professor, coordenação |
| `POST /comunicados/{id}/publicacao` | Publica ou agenda | Autor, coordenação |
| `POST /comunicados/{id}/retificacao` · `POST /comunicados/{id}/cancelamento` | `RNC-02` | Autor, coordenação |
| `GET /comunicados/{id}/leitura` | Painel por turma e por aluno | Autor, coordenação |
| `POST /comunicados/{id}/lembrete` | Lembra os pendentes | Autor, coordenação |
| `GET /comunicados/{id}/autorizacoes.(pdf\|csv)` | Exporta | Autor, coordenação |

### Conversas
| Método e rota | O que faz | Quem |
| --- | --- | --- |
| `GET /conversas?aluno=` | Lista, com não lidas | Participantes |
| `PUT /conversas` | Abre ou devolve a conversa de `aluno + interlocutor` | Conforme `RFC-CNV-03` |
| `GET /conversas/{id}/mensagens?antes=` | Histórico paginado. À família, só mensagens liberadas; fora da janela de visualização, só a contagem | Participantes, coordenação |
| `POST /conversas/{id}/mensagens` | Envia. De professor, nasce aguardando liberação; fora da janela de envio ou de resposta, 422 `FORA_DA_JANELA` | Participantes |
| `DELETE /mensagens/{id}` | Remove dentro do prazo | Autor |
| `PUT /conversas/{id}/leitura` | Marca lidas até uma mensagem | Participantes |
| `POST /conversas/{id}/encerramento` · `/reabertura` | | Escola |
| `GET /interlocutores?aluno=` | Professores e canais com quem a família pode falar | Responsável |

### Liberação e janela de uso (coordenação)
| Método e rota | O que faz |
| --- | --- |
| `GET /liberacoes?turma=` | Fila: mensagens e comunicados de professores à espera, com tempo de espera |
| `POST /liberacoes/liberacao` | Libera um ou vários itens, em uma transação |
| `POST /liberacoes/{id}/retencao` | Retém, com o pedido (`editar` ou `excluir`) e o motivo. Não aceita texto novo: a coordenação não edita |
| `PUT /mensagens/{id}/reenvio` | O professor edita uma mensagem retida e a devolve à fila |
| `DELETE /mensagens/{id}/envio` | O professor exclui um envio ainda não liberado ou retido |
| `GET /janela-de-uso` · `PUT /janela-de-uso` | Horários de enviar, visualizar e responder, por escola, turma e canal |
| `GET /regras` | Todas as opções da `RNC-17`: valor atual, padrão, tipo e faixa |
| `PUT /regras/{chave}` · `DELETE /regras/{chave}` | Altera (com a `versao`) ou restaura o padrão; aceita `turma` onde a opção permite ajuste |

### Anexos, notificações e tempo real
| Método e rota | O que faz |
| --- | --- |
| `POST /anexos` | Envia arquivo e devolve o identificador a citar na mensagem ou no comunicado |
| `GET /anexos/{id}` · `GET /anexos/{id}/miniatura` | Download autenticado (`RNC-07`) |
| `GET /notificacoes` · `PUT /notificacoes/leitura` | Central |
| `GET /eu/preferencias` · `PUT /eu/preferencias` | Preferências |
| `POST /eu/push` · `DELETE /eu/push/{id}` | Registra e remove a assinatura de push |
| `GET /fluxo` | SSE: eventos `mensagem.nova`, `mensagem.lida`, `comunicado.novo`, `contadores` |

### Aplicativo (público, sem sessão)
| Rota | O que faz |
| --- | --- |
| `GET /comunica/baixar` | Página de download: versão, código de verificação, passo a passo para Android e iPhone |
| `GET /comunica/baixar/alcance-comunica.apk` | O APK da escola |
| `GET /comunica/versao` | Versão atual do APK, para o aviso de atualização |
| `GET /.well-known/assetlinks.json` | Vínculo entre o APK e o endereço da escola (C-22) |

### Administração
| Método e rota | O que faz |
| --- | --- |
| (cadastro de alunos, turmas, responsáveis e vínculos) | Rotas que o Alcance já tem; o Comunica não cria outras |
| `POST /convites` · `GET /convites` · `DELETE /convites/{id}` | Convites, um a um ou por turma |
| `GET /familias/situacao` | Quem ativou, quem não ativou, quem nunca abriu |
| `DELETE /familias/{id}/sessoes` | Encerra as sessões de um responsável |
| `GET/PUT /opcoes` · `/categorias` · `/canais` · `/horarios` · `/modelos` · `/privacidade` | Configuração |
| (auditoria) | As telas de auditoria do Alcance, com as ações novas no catálogo |
| `GET /titulares/{id}/exportacao` | Pedido de titular (`RFC-ADM-06`) |

## Eventos do SSE

O fluxo leva **só identificadores e contadores**: `{ "tipo": "mensagem.nova", "conversaId": "…" }`. O cliente busca o conteúdo pela API, que confere o vínculo de novo. Assim, um erro de roteamento do fluxo nunca vaza texto.
