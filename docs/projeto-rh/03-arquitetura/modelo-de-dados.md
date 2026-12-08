# Modelo de dados — Módulo de RH

> Derivado de: [modelo de dados do Alcance](../../arquitetura/modelo-de-dados.md), cujas convenções de esquema valem integralmente aqui: `snake_case` em português no singular, `id uuid` com `gen_random_uuid()`, FK com índice, `ativo boolean` para desativação lógica, índice único parcial `where ativo`, `timestamptz` para momentos, dinheiro em `bigint` de centavos.
>
> Todas as migrações do módulo são **aditivas** (`RNFP-08`). Nenhuma tabela pedagógica muda de significado; `turma_disciplina.professor_id` continua apontando para `usuario`.

## 1. Tabelas do Alcance reaproveitadas

| Tabela | Uso pelo módulo |
| --- | --- |
| `usuario` | Conta de acesso; ligada a `funcionario` por FK opcional e única. **Nenhuma coluna nova, nenhum valor novo em `perfil`** |
| `escola` | Ganha `pessoal_ligado boolean not null default false` — a única coluna nova em tabela pedagógica, no padrão de `permitir_aula_extra` |
| `ano_letivo`, `periodo` | Atribuição por ano; aviso de férias sobre período em fechamento |
| `turma`, `turma_disciplina`, `disciplina` | Atribuição, habilitação, carga |
| `grade_horaria`, `grade_horaria_item` | Conflito, grade pessoal, aulas afetadas |
| `aula`, `dia_letivo`, `chamada` | Aulas afetadas, substituição, aula não dada |
| `anexo` | Documento funcional: `tipo_vinculo` ganha o valor `funcionario` em migração aditiva, e a `categoria`, os valores `documento_funcional` e `certificado` |
| `auditoria` e o motor | Registro das ações, com o mínimo obrigatório da `RNP-19` |

## 2. Diagrama

```mermaid
erDiagram
  USUARIO ||--o| FUNCIONARIO : "conta (usuario_id)"
  CARGO ||--o{ VINCULO_FUNCIONAL : "cargo_id"
  TIPO_VINCULO ||--o{ VINCULO_FUNCIONAL : "tipo_vinculo_id"
  FUNCIONARIO ||--o{ VINCULO_FUNCIONAL : "histórico funcional"
  FUNCIONARIO ||--o{ LOTACAO_FUNCIONARIO : "onde trabalha"
  LOTACAO ||--o{ LOTACAO_FUNCIONARIO : "lotacao_id"
  FUNCIONARIO ||--o{ HABILITACAO : "disciplina_id"
  FUNCIONARIO ||--o{ ATRIBUICAO_ITEM : "leciona"
  ATRIBUICAO ||--o{ ATRIBUICAO_ITEM : "versão do ano"
  FUNCIONARIO ||--o{ AUSENCIA : "afastamento"
  TIPO_AUSENCIA ||--o{ AUSENCIA : "tipo_ausencia_id"
  AUSENCIA ||--o{ AULA_AFETADA : "gera"
  AULA_AFETADA ||--o| SUBSTITUICAO : "desfecho"
  FUNCIONARIO ||--o{ SUBSTITUICAO : "substituto_id"
  FUNCIONARIO ||--o{ PERIODO_AQUISITIVO : "férias"
  PERIODO_AQUISITIVO ||--o{ FERIAS_PROGRAMACAO : "programação"
  FUNCIONARIO ||--o{ DOCUMENTO_FUNCIONARIO : "documentos"
  TIPO_DOCUMENTO ||--o{ DOCUMENTO_FUNCIONARIO : "tipo_documento_id"
  FUNCIONARIO ||--o{ APONTAMENTO : "ponto"
  FUNCIONARIO ||--o{ FORMACAO_PARTICIPACAO : "formação"
  FORMACAO_ACAO ||--o{ FORMACAO_PARTICIPACAO : "acao_id"
  APURACAO ||--o{ APURACAO_ITEM : "variáveis"
  FUNCIONARIO ||--o{ APURACAO_ITEM : "funcionario_id"
```

## 3. Tabelas novas

### 3.1 Cadastro — MP0

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `funcionario` | `id`, `usuario_id` (FK `usuario`, **nulo**, único quando preenchido), `nome` (120), `nome_social` (120, nulo), `data_nascimento`, `documento_tipo` (cadastro, varia por país), `documento_numero` (cifrado em repouso, ver [segurança](seguranca-e-lgpd.md)), `telefone` (20), `email`, `admissao`, `situacao` (`ativo`, `afastado`, `desligado`), `desligamento` (data, nulo), `desligamento_motivo_id` (FK, nulo), `observacoes` (500), `ativo`, `criado_por`, `criado_em` | `usuario_id` quando não nulo; `lower(email)` entre ativos |
| `cargo` | `id`, `nome` (80), `docente` (booleano), `jornada_padrao_minutos`, `meta_formacao_horas_ano` (nulo), `ordem`, `ativo` | `lower(nome)` entre ativos |
| `tipo_vinculo` | `id`, `nome` (60), `natureza` (`empregado`, `estatutario`, `temporario`, `autonomo`, `pj`, `estagio`, `voluntario`, `prestador`), `gera_apuracao` (booleano), `exige_jornada` (booleano), `ativo` | `lower(nome)` entre ativos |
| `vinculo_funcional` | `id`, `funcionario_id`, `cargo_id`, `tipo_vinculo_id`, `jornada_contratada_minutos`, `hora_aula_minutos` (nulo: herda do perfil), `remuneracao_referencia_centavos` (`bigint`, **nulo**, só se habilitado — `RNP-20`), `inicio`, `fim` (nulo = vigente), `motivo` (80), `criado_por`, `criado_em` | Um vigente por funcionário: índice único parcial `where fim is null` |
| `lotacao` | `id`, `nome` (80), `tipo` (`unidade`, `setor`, `turno`), `lotacao_pai_id` (FK, nulo), `ativo` | `lower(nome)` + `lotacao_pai_id` entre ativos |
| `lotacao_funcionario` | `id`, `funcionario_id`, `lotacao_id`, `percentual_carga` (`numeric(5,2)`), `principal` (booleano), `inicio`, `fim` | No máximo uma `principal` vigente por funcionário (índice parcial) |
| `habilitacao` | `id`, `funcionario_id`, `disciplina_id` (FK `disciplina`), `origem` (`diploma`, `complementacao`, `notorio_saber`, `em_formacao`), `instituicao` (120, nulo), `conclusao` (nulo), `valido_ate` (nulo), `comprovada` (booleano), `ativo`, `criado_por`, `criado_em` | `funcionario_id + disciplina_id` entre ativos |
| `papel_pessoal` | `id`, `usuario_id` (FK), `papel` (`pessoal_gestor`, `pessoal_operador`, `pessoal_coordenacao`, `pessoal_chefia`), `lotacao_id` (FK, nulo = toda a escola), `concedido_por`, `concedido_em`, `revogado_por` (nulo), `revogado_em` (nulo) | `usuario_id + papel + lotacao_id` entre vigentes |
| `perfil_pessoal` | `id`, `modelo_origem` (`brasil`, `paraguai`, `argentina`), `versao`, e os itens da [seção 7 da arquitetura](arquitetura.md#7-configuração-o-perfil-de-pessoal): `hora_aula_minutos`, `jornada_maxima_semanal_minutos`, `jornada_maxima_diaria_minutos`, `hora_atividade_minima` (`numeric(4,3)`), `intervalo_minimo_minutos`, `turnos_seguidos_maximo`, `ferias_dias`, `ferias_fracionamento`, `corte_apuracao_dia`, `alerta_documento_dias`, `alerta_ferias_dias`, `guarda_remuneracao` (booleano), `alterado_por`, `alterado_em` | Registro único por escola (uma instância por escola) |

### 3.2 Atribuição e carga — MP1

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `atribuicao` | `id`, `ano_letivo_id`, `versao`, `situacao` (`rascunho`, `publicada`, `substituida`), `vigencia_inicio`, `perfil_versao`, `perfil_instantaneo` (`jsonb`), `publicada_por` (nulo), `publicada_em` (nulo), `criado_por`, `criado_em` | `ano_letivo_id + versao`; no máximo uma `publicada` vigente por data |
| `atribuicao_item` | `id`, `atribuicao_id`, `funcionario_id`, `turma_id`, `disciplina_id` (nulo para encargo não docente), `encargo` (nulo ou `coordenacao`, `regencia`, `plantao`, `conselho`, `contraturno`), `hora_aula_semanal` (`numeric(5,2)`), `sem_habilitacao_justificativa` (nulo), `fora_do_contrato_justificativa` (nulo), `criado_por`, `criado_em` | `atribuicao_id + turma_id + disciplina_id` quando `disciplina_id` não nulo |
| `restricao_funcionario` | `id`, `funcionario_id`, `tipo` (`dia_indisponivel`, `turno_indisponivel`, `limite_turmas`, `preferencia`), `valor` (`jsonb`), `vigencia_inicio`, `vigencia_fim` (nulo), `criado_por`, `criado_em` | — |

- O **conflito de horário** é verificado no serviço contra `grade_horaria_item`; o banco guarda como última defesa um índice único sobre `(funcionario_id, dia_semana, horario_inicio)` na materialização da grade do docente.
- A publicação grava `turma_disciplina` e os itens de grade pelo serviço `escolar`, em transação única (`RNP-06`, `CTP-05`).

### 3.3 Ponto e jornada — MP2

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `escala` | `id`, `funcionario_id`, `dia_semana` (1–7), `entrada`, `saida`, `intervalo_minutos`, `vigencia_inicio`, `vigencia_fim` (nulo) | `funcionario_id + dia_semana` entre vigentes |
| `apontamento` | `id`, `funcionario_id`, `data`, `previsto_minutos`, `realizado_minutos`, `atraso_minutos`, `saida_antecipada_minutos`, `extra_minutos`, `origem` (`manual`, `autoatendimento`, `importacao`, `derivado_da_aula`), `ausencia_id` (FK, nulo), `confirmado_por` (nulo), `confirmado_em` (nulo), `observacao` (300) | `funcionario_id + data` |
| `banco_horas` | `id`, `funcionario_id`, `competencia` (`date`, primeiro dia do mês), `credito_minutos`, `debito_minutos`, `saldo_minutos`, `validade`, `fechado_em` (nulo) | `funcionario_id + competencia` |

### 3.4 Ausências e férias — MP3

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `tipo_ausencia` | `id`, `nome` (60), `exige_documento` (booleano), `abonada` (booleano), `conta_apuracao` (booleano), `limite_dias` (nulo), `afeta_atribuicao` (booleano), `quem_registra` (`rh`, `chefia`, `funcionario`), `sensivel` (booleano), `ativo` | `lower(nome)` entre ativos |
| `ausencia` | `id`, `funcionario_id`, `tipo_ausencia_id`, `inicio`, `fim`, `parcial` (booleano), `hora_inicio` (nulo), `hora_fim` (nulo), `dias` (derivado e persistido só no fechamento), `motivo` (300, nulo), `documento_anexo_id` (FK `anexo`, nulo), `previsao_retorno` (nulo), `retorno_efetivo` (nulo), `situacao` (`solicitada`, `registrada`, `aprovada`, `recusada`, `encerrada`), `registrado_por`, `registrado_em`, `aprovado_por` (nulo), `aprovado_em` (nulo) | Sem sobreposição de período por funcionário e tipo: restrição de exclusão (`EXCLUDE USING gist`) |
| `aula_afetada` | `id`, `ausencia_id`, `aula_id` (FK `aula`), `turma_id`, `disciplina_id` (nulo), `situacao` (`pendente`, `resolvida`), `criado_em` | `ausencia_id + aula_id` |
| `periodo_aquisitivo` | `id`, `funcionario_id`, `inicio`, `fim`, `dias_direito`, `dias_gozados`, `concessivo_ate`, `situacao` (`aberto`, `em_gozo`, `encerrado`, `vencido`) | `funcionario_id + inicio` |
| `ferias_programacao` | `id`, `periodo_aquisitivo_id`, `inicio`, `fim`, `dias`, `situacao` (`programada`, `aprovada`, `gozada`, `cancelada`), `choque_dia_letivo` (booleano, derivado no registro), `solicitado_por` (nulo), `aprovado_por` (nulo), `aprovado_em` (nulo) | Sem sobreposição por funcionário (`EXCLUDE USING gist`) |

### 3.5 Substituição — MP3

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `substituicao` | `id`, `aula_afetada_id`, `substituto_id` (FK `funcionario`, **nulo** quando o desfecho não tem substituto), `desfecho` (`substituida_com_conteudo`, `atividade_dirigida`, `nao_dada`), `conta_como_dada` (booleano, do perfil), `conflito_justificativa` (nulo), `decidido_por`, `decidido_em`, `ciencia_em` (nulo) | `aula_afetada_id` (uma decisão por aula afetada) |
| `permissao_aula` | `id`, `usuario_id`, `aula_id`, `substituicao_id`, `concedida_por`, `concedida_em`, `expira_em` | `usuario_id + aula_id` |

`permissao_aula` é o mecanismo da `RNP-09`: acesso mínimo e temporário a **uma** aula, conferido pelo serviço de autorização antes de qualquer lançamento.

### 3.6 Documentos e formação — MP4 e MP5

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `tipo_documento` | `id`, `nome` (80), `obrigatorio_para` (`jsonb`: cargos e vínculos), `tem_validade` (booleano), `alerta_dias` (nulo: herda do perfil), `guarda_teor` (booleano, padrão **falso**), `sensivel` (booleano), `retencao_meses` (nulo), `ativo` | `lower(nome)` entre ativos |
| `documento_funcionario` | `id`, `funcionario_id`, `tipo_documento_id`, `apresentado_em`, `valido_ate` (nulo), `anexo_id` (FK `anexo`, **nulo** quando `guarda_teor` é falso), `conferido_por` (nulo), `conferido_em` (nulo), `situacao` (derivada: `em_dia`, `a_vencer`, `vencido`, `ausente`), `ativo` | `funcionario_id + tipo_documento_id` entre ativos |
| `entrega_material` | `id`, `funcionario_id`, `item` (80), `identificacao` (80, nulo), `entregue_em`, `devolvido_em` (nulo), `registrado_por` | — |
| `formacao_acao` | `id`, `nome` (160), `tipo` (`reuniao`, `htpc`, `curso_interno`, `curso_externo`, `pos_graduacao`, `outro`), `carga_horas` (`numeric(5,1)`), `data_inicio`, `data_fim`, `instituicao` (120, nulo), `ano_letivo_id` (nulo), `ativo`, `criado_por`, `criado_em` | — |
| `formacao_participacao` | `id`, `formacao_acao_id`, `funcionario_id`, `presente` (booleano), `horas_validadas` (`numeric(5,1)`), `certificado_anexo_id` (nulo), `registrado_por`, `registrado_em` | `formacao_acao_id + funcionario_id` |

### 3.7 Desempenho — MP7

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `roteiro_observacao` | `id`, `nome` (80), `itens` (`jsonb`), `escala` (`jsonb`), `ativo` | `lower(nome)` entre ativos |
| `observacao_aula` | `id`, `funcionario_id`, `roteiro_id`, `aula_id` (nulo), `turma_id` (nulo), `data`, `respostas` (`jsonb`), `anotacoes` (2000), `situacao` (`rascunho`, `publicada`), `observado_por`, `publicada_em` (nulo) | — |
| `observacao_resposta` | `id`, `observacao_aula_id`, `texto` (2000), `respondido_em` | `observacao_aula_id` |
| `plano_desenvolvimento` | `id`, `funcionario_id`, `ano_letivo_id`, `metas` (`jsonb`), `situacao`, `criado_por`, `criado_em` | `funcionario_id + ano_letivo_id` |

### 3.8 Apuração — MP6

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `apuracao` | `id`, `competencia` (`date`, primeiro dia do mês), `corte_em`, `situacao` (`aberta`, `conferida`, `fechada`), `perfil_versao`, `perfil_instantaneo` (`jsonb`), `aberta_por`, `aberta_em`, `aprovada_por` (nulo), `aprovada_em` (nulo), `fechada_em` (nulo) | `competencia` |
| `apuracao_item` | `id`, `apuracao_id`, `funcionario_id`, `rubrica` (40), `valor_proposto` (`numeric(10,2)`), `valor_final` (`numeric(10,2)`), `unidade` (`dias`, `horas`, `aulas`, `centavos`), `justificativa` (500, nulo; obrigatória quando difere do proposto), `ajustado_por` (nulo), `ajustado_em` (nulo), `competencia_origem` (nulo: ajuste de mês anterior) | `apuracao_id + funcionario_id + rubrica + competencia_origem` |
| `apuracao_exportacao` | `id`, `apuracao_id`, `formato`, `leiaute`, `funcionarios` (uuid[]), `exportado_por`, `exportado_em`, `resumo_hash` | — |

- `apuracao_item` é **somente inserção** depois do fechamento, garantido por gatilho, como `nota_fechada` e `frequencia_fechada` (`RNP-16`, `CTP-09`).
- O valor proposto nunca é sobrescrito (`RNP-17`).

### 3.9 Recrutamento — MP8

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `vaga` | `id`, `cargo_id`, `lotacao_id` (nulo), `carga_pretendida_minutos`, `requisitos` (1000), `situacao` (`aberta`, `em_selecao`, `encerrada`, `cancelada`), `aberta_em`, `encerrada_em` (nulo) | — |
| `candidato` | `id`, `vaga_id`, `nome` (120), `contato` (120), `curriculo_anexo_id` (nulo), `etapa` (`triagem`, `entrevista`, `aula_teste`, `decisao`), `situacao` (`em_andamento`, `aprovado`, `reprovado`, `desistiu`), `retencao_ate`, `criado_em` | — |
| `checklist_modelo` | `id`, `evento` (`admissao`, `desligamento`), `cargo_id` (nulo), `tipo_vinculo_id` (nulo), `itens` (`jsonb`), `ativo` | — |
| `checklist_execucao` | `id`, `funcionario_id`, `evento`, `itens` (`jsonb`: item, responsável, situação, data), `bloqueado_por` (`jsonb`: pendências que impedem concluir), `concluido_em` (nulo) | `funcionario_id + evento` |

## 4. Restrições que o banco garante

| Regra | Mecanismo |
| --- | --- |
| Um funcionário por conta de acesso | `unique (usuario_id) where usuario_id is not null` |
| Um vínculo vigente por funcionário | `unique (funcionario_id) where fim is null` |
| Ausências do mesmo tipo não se sobrepõem | `EXCLUDE USING gist` com `daterange` |
| Férias não se sobrepõem | `EXCLUDE USING gist` |
| Uma decisão por aula afetada | `unique (aula_afetada_id)` em `substituicao` |
| Substituto obrigatório no desfecho com substituto | `check (desfecho <> 'substituida_com_conteudo' or substituto_id is not null)` |
| Justificativa obrigatória no ajuste da apuração | `check (valor_final = valor_proposto or justificativa is not null)` |
| Apuração fechada é imutável | Gatilho que recusa `UPDATE` e `DELETE` em `apuracao_item` com `apuracao.situacao = 'fechada'` |
| Remuneração só existe se habilitada | `check` contra o perfil, verificado no serviço; a coluna fica nula quando `guarda_remuneracao` é falso |
| Teor de documento sensível só com configuração | `check (anexo_id is null or (select guarda_teor from tipo_documento ...))` pelo serviço, mais revisão de PR |
| Carga não negativa, percentual de lotação entre 0 e 100 | `check` |

## 5. Índices

| Índice | Para quê |
| --- | --- |
| `ix_funcionario_situacao` em `(situacao)` parcial `where ativo` | Quadro de pessoal |
| `ix_vinculo_vigente` em `(funcionario_id) where fim is null` | Carga contratada atual |
| `ix_habilitacao_disciplina` em `(disciplina_id) where ativo` | Candidatos a cobrir (`RFP-SUB-01`) |
| `ix_atribuicao_item_funcionario` em `(atribuicao_id, funcionario_id)` | Grade pessoal e soma de carga |
| `ix_ausencia_periodo` GIST em `daterange(inicio, fim)` | Mapa de ausências e sobreposição |
| `ix_aula_afetada_pendente` em `(situacao) where situacao = 'pendente'` | Fila "aulas sem professor hoje" |
| `ix_documento_validade` em `(valido_ate) where ativo` | Painel de conformidade e alertas |
| `ix_apontamento_competencia` em `(funcionario_id, data)` | Espelho e apuração |
| `ix_apuracao_item_funcionario` em `(apuracao_id, funcionario_id)` | Espelho do funcionário |

## 6. Migrações previstas

| Migração | Conteúdo | Marco |
| --- | --- | --- |
| `pessoal_fundacao` | `escola.pessoal_ligado`, `funcionario`, `cargo`, `tipo_vinculo`, `vinculo_funcional`, `lotacao`, `lotacao_funcionario`, `habilitacao`, `papel_pessoal`, `perfil_pessoal`; valores novos em `anexo.tipo_vinculo` e `anexo.categoria` | MP0 |
| `pessoal_atribuicao` | `atribuicao`, `atribuicao_item`, `restricao_funcionario` | MP1 |
| `pessoal_ponto` | `escala`, `apontamento`, `banco_horas` | MP2 |
| `pessoal_ausencia` | `tipo_ausencia`, `ausencia`, `aula_afetada`, `periodo_aquisitivo`, `ferias_programacao`, `substituicao`, `permissao_aula` | MP3 |
| `pessoal_documento` | `tipo_documento`, `documento_funcionario`, `entrega_material` | MP4 |
| `pessoal_formacao` | `formacao_acao`, `formacao_participacao` | MP5 |
| `pessoal_apuracao` | `apuracao`, `apuracao_item`, `apuracao_exportacao`, com o gatilho de imutabilidade | MP6 |
| `pessoal_desempenho` | `roteiro_observacao`, `observacao_aula`, `observacao_resposta`, `plano_desenvolvimento` | MP7 |
| `pessoal_recrutamento` | `vaga`, `candidato`, `checklist_modelo`, `checklist_execucao` | MP8 |

Toda migração tem `down` reversível que **recusa**, com mensagem clara, apagar dado que perderia histórico — o padrão já adotado nas migrações `000019` e `000020` do Alcance. Use a skill `nova-migracao-sql`.
