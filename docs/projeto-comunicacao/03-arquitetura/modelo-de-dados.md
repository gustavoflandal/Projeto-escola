# Modelo de dados — Alcance Comunica

> Derivado de: [especificação](../02-especificacao/especificacao-modulo-comunicacao.md), [arquitetura](arquitetura.md) e [modelo de dados do Alcance](../../arquitetura/modelo-de-dados.md). Proposta 0.2 (2026-11-22, depois da C-02); o desenho final de cada tabela sai no contrato do marco.

## Convenções

As do Alcance: nomes em português, `snake_case`, chave `uuid`, datas em `timestamptz`, desativação lógica, enumeração como `text` com `CHECK` espelhada em `internal/dominio`, consultas parametrizadas. As tabelas novas entram no **mesmo banco**, pelas migrações do Alcance.

## Tabelas do Alcance usadas (sem cópia)

| Tabela | Uso | Mudança proposta |
| --- | --- | --- |
| `escola` | Nome exibido à família | + opções do módulo (`RFC-ADM-03`) |
| `ano_letivo`, `turma`, `aluno` | Destino e contexto | Nenhuma |
| `responsavel` | Destinatário e titular da conta | Nenhuma nos campos (nome, parentesco, telefone, e-mail) |
| `aluno_responsavel` | Vínculo que define o que a família vê | + `desativado_em`, para registrar o fim do vínculo sem apagar o histórico (`RNC-12`); a confirmar no MC1 |
| `usuario` | Autor de comunicado, interlocutor de conversa | Nenhuma; `perfil_usuario` não ganha valor novo |
| `turma_disciplina`, `turma.regente_id` | Alcance do professor | Nenhuma |
| `anexo` | Arquivos de comunicado e de mensagem | `tipo_vinculo` aceita `comunicado_versao` e `mensagem` |
| `auditoria` e catálogo tela × ação | Registro obrigatório (`RNC-15`) | Entradas novas no catálogo e no mínimo obrigatório |

## Diagrama das tabelas novas

```mermaid
erDiagram
    RESPONSAVEL ||--o| CONTA_RESPONSAVEL : "acessa por"
    CONTA_RESPONSAVEL ||--o{ SESSAO_FAMILIA : abre
    RESPONSAVEL ||--o{ CONVITE_RESPONSAVEL : recebe
    USUARIO ||--o{ COMUNICADO : publica
    CATEGORIA_COMUNICADO ||--o{ COMUNICADO : classifica
    COMUNICADO ||--o{ COMUNICADO_VERSAO : "texto por versão"
    COMUNICADO ||--o{ COMUNICADO_ALVO : destino
    COMUNICADO ||--o{ COMUNICADO_DESTINATARIO : "aluno x responsável"
    COMUNICADO_DESTINATARIO ||--o{ RESPOSTA_HISTORICO : trocas
    ALUNO ||--o{ CONVERSA : contexto
    CANAL_ATENDIMENTO ||--o{ CONVERSA : atende
    CONVERSA ||--o{ MENSAGEM : contem
    MENSAGEM ||--o{ MENSAGEM_LEITURA : "lida por"
    CONTA_RESPONSAVEL ||--o{ DISPOSITIVO_PUSH : assina
```

## Tabelas novas

### Conta da família

| Entidade | Campos principais | Chave única e observações |
| --- | --- | --- |
| `conta_responsavel` | `responsavel_id`, `senha_hash`, `idioma`, `ativa`, `bloqueada_ate`, `falhas`, `criada_em` | Uma por `responsavel`. O e-mail de acesso é o do `responsavel` |
| `convite_responsavel` | `responsavel_id`, `token_hash`, `expira_em`, `aceito_em`, `cancelado_em`, `enviado_por` | Só o hash do token |
| `sessao_familia` | `conta_id`, `token_hash`, `csrf`, `rotulo_dispositivo`, `criada_em`, `ultimo_uso_em`, `expira_em` | Separada de `sessao` (A3) |
| `recuperacao_senha_familia` | Como a da equipe | |
| `aceite_privacidade` | `conta_id`, `versao`, `aceito_em`, `dispositivo` | Só inserção |
| `aviso_privacidade` | `versao`, `texto_pt`, `texto_es`, `publicado_em` | Versionado (`RFC-ADM-04`) |

### Comunicados

| Entidade | Campos principais | Chave única e observações |
| --- | --- | --- |
| `categoria_comunicado` | `nome`, `letra`, `icone`, `ativa` | `lower(nome)` |
| `comunicado` | `autor_id` (`usuario`), `categoria_id`, `tipo_resposta` (`nenhuma`, `ciencia`, `autorizacao`), `situacao` (`rascunho`, `aguardando_liberacao`, `retido`, `agendado`, `publicado`, `cancelado`), `decidido_por`, `decidido_em`, `pedido_retencao` (`editar`, `excluir`), `motivo_retencao`, `publicar_em`, `publicado_em`, `prazo_resposta`, `valido_ate`, `fixado`, `urgente`, `versao_atual` | |
| `comunicado_versao` | `comunicado_id`, `versao`, `titulo`, `corpo`, `criado_por`, `criado_em` | `comunicado_id + versao`; só inserção (`RNC-02`) |
| `comunicado_alvo` | `comunicado_id`, `tipo` (`escola`, `nivel`, `turma`, `aluno`), `alvo_id` | O que o autor escolheu |
| `comunicado_destinatario` | `comunicado_id`, `aluno_id`, `responsavel_id`, `incluido_em`, `tardio`, `lido_em`, `resposta` (`ciente`, `autorizo`, `nao_autorizo`), `respondido_em`, `versao_respondida` | `comunicado_id + aluno_id + responsavel_id`; a lista congelada (`RNC-03`). Inclui o responsável ainda sem conta: ele vê ao ativar |
| `resposta_historico` | `destinatario_id`, `resposta`, `em`, `dispositivo` | Só inserção (`RNC-08`) |
| `ciencia_anotada` | `comunicado_id`, `aluno_id`, `anotado_por`, `texto`, `em` | Ciência recebida em papel (`RNC-08`) |
| `modelo_comunicado` | `titulo`, `corpo`, `categoria_id`, `tipo_resposta` | |

### Conversas

| Entidade | Campos principais | Chave única e observações |
| --- | --- | --- |
| `canal_atendimento` | `nome`, `mensagem_fora_do_horario`, `ativo` | `lower(nome)` |
| `canal_membro` | `canal_id`, `usuario_id` | |
| `conversa` | `aluno_id`, `ano_letivo_id`, `tipo` (`professor`, `canal`), `professor_id` ou `canal_id`, `situacao` (`aberta`, `encerrada`), `ultima_mensagem_em` | `aluno_id + ano_letivo_id + professor_id` e `aluno_id + ano_letivo_id + canal_id` (`RNC-04`); `CHECK` de exatamente um interlocutor |
| `mensagem` | `conversa_id`, `autor_usuario_id` **ou** `autor_responsavel_id` (`CHECK` de exatamente um), `corpo`, `chave_idempotencia`, `comunicado_citado_id`, `enviada_em`, `situacao` (`aguardando_liberacao`, `liberada`, `retida`, `excluida_pelo_autor`), `versao` (cada edição do professor após retenção cria nova versão, com a anterior preservada), `decidida_por` (nulo na liberação automática), `decidida_em`, `pedido_retencao` (`editar`, `excluir`), `motivo_retencao`, `removida_em`, `removida_por` | Autor + `chave_idempotencia` (`RNC-11`). Mensagem de responsável e de coordenação nasce `liberada`; de professor, `aguardando_liberacao` se a opção estiver ligada no momento do envio (`RNC-16`, `RNC-17`); `CHECK`: pedido e motivo obrigatórios se e só se `retida`. Índice parcial da fila em `(enviada_em) where situacao = 'aguardando_liberacao'` |
| `mensagem_leitura` | `mensagem_id`, leitor (`usuario_id` ou `responsavel_id`), `lida_em` | |

Os participantes de uma conversa **não** são gravados: derivam de `aluno_responsavel` e do vínculo docente no momento do acesso. É isso que faz o fim de vínculo cortar o acesso na hora (`RNC-12`).

### Notificações e apoio

| Entidade | Campos principais | Observações |
| --- | --- | --- |
| `janela_uso` | `escopo` (`escola`, `turma`, `canal`), `escopo_id`, `permissao` (`enviar`, `visualizar`, `responder`), `dia_semana`, `inicio`, `fim` | `RNC-05`. Sem linha no escopo: herda da escola |
| `comunica_configuracao` | `chave`, `escopo` (`escola`, `turma`), `escopo_id`, `valor` (`jsonb`), `versao`, `alterado_por`, `alterado_em` | As opções da `RNC-17`. `chave + escopo + escopo_id` única. As chaves válidas, o tipo, a faixa e o padrão vêm de **um catálogo no código** (`internal/dominio`); linha ausente = padrão. O serviço recusa chave desconhecida e valor fora da faixa. Alteração com bloqueio otimista pela `versao` e auditoria |
| `dispositivo_push` | dono (`conta_id` ou `usuario_id`), `endpoint`, chaves da assinatura, `rotulo`, `ultimo_sucesso_em` | `endpoint` único; removido ao receber 410 |
| `preferencia_notificacao` | dono, `tipo`, `push`, `email` (`imediato`, `resumo`, `desligado`) | |
| `notificacao` | destinatário (`conta_id` ou `usuario_id`), `tipo`, `referencia_tipo`, `referencia_id`, `meio` (`central`, `push`, `email`), `situacao` (`pendente`, `enviada`, `falhou`, `descartada`), `nao_antes_de`, `tentativas`, `lida_em` | A fila (A8); índice parcial dos pendentes por `nao_antes_de` |

## Índices que importam

| Consulta | Índice |
| --- | --- |
| Caixa de entrada do responsável | `comunicado_destinatario (responsavel_id, lido_em)` e `(responsavel_id, aluno_id)` |
| Painel de leitura | `comunicado_destinatario (comunicado_id, aluno_id)` |
| Lista de conversas | `conversa (aluno_id, ultima_mensagem_em desc)` |
| Mensagens de uma conversa | `mensagem (conversa_id, enviada_em)` |
| Alcance da família | `aluno_responsavel (responsavel_id) where desativado_em is null` |
| Fila | `notificacao (nao_antes_de) where situacao = 'pendente'` |

## Volume esperado (escola de 500 alunos, um ano)

Cerca de 900 responsáveis, 300 comunicados (270 mil linhas de destinatário), 60 mil mensagens e 5 GB de anexos. Somado ao que o Alcance já guarda, continua cabendo em uma instância simples. O volume de anexos passa a ser o maior item do backup.

## Migrações

- Só aditivas: nenhuma tabela pedagógica perde coluna nem muda de significado.
- O `down` de cada migração recusa apagar comunicado publicado, mensagem ou resposta, como já fazem as migrações do M9.
- Com o módulo desligado, as tabelas existem e ficam vazias.
