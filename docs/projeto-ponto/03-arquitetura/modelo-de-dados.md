# Modelo de dados — Módulo de Ponto

> Derivado de: [modelo de dados do Alcance](../../arquitetura/modelo-de-dados.md), cujas convenções valem integralmente; [modelo de dados do RH](../../projeto-rh/03-arquitetura/modelo-de-dados.md); [fronteira com o RH](sincronismo-com-o-rh.md).
>
> Migrações **aditivas**. A única coluna nova em tabela pedagógica é `escola.ponto_ligado`. Nenhuma tabela do RH muda de dono; três tabelas previstas no RH **nascem aqui** ([migração](sincronismo-com-o-rh.md#52-modelo-de-dados-a-migrar)).

## 1. Diagrama

```mermaid
erDiagram
  FUNCIONARIO ||--o{ ESCALA_PONTO : "escala (RH é dono do funcionário)"
  FUNCIONARIO ||--o{ JORNADA_PREVISTA : "previsto do dia"
  FUNCIONARIO ||--o{ MARCACAO : "registra"
  APARELHO ||--o{ MARCACAO : "origem"
  MARCACAO ||--o{ AJUSTE_MARCACAO : "corrige (sem alterar)"
  FUNCIONARIO ||--o{ JORNADA_APURADA : "tratamento do dia"
  JORNADA_PREVISTA ||--o| JORNADA_APURADA : "compara"
  FUNCIONARIO ||--o{ BANCO_HORAS_PONTO : "saldo"
  FECHAMENTO_PONTO ||--o{ JORNADA_APURADA : "congela"
  FECHAMENTO_PONTO ||--o{ ESPELHO : "um por funcionário"
  ESPELHO ||--o{ ESPELHO_VISUALIZACAO : "viu e contestou"
  CADEIA_MARCACAO ||--|| MARCACAO : "NSR e hash"
  ATIVIDADE_EXTERNA ||--o{ JORNADA_PREVISTA : "suspende a cerca"
  IMPORTACAO ||--o{ MARCACAO : "origem importada"
```

## 2. Tabelas novas

### 2.1 Fundação e marcação — MT0

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `perfil_jornada` | `id`, `modelo_origem` (`brasil`, `paraguai`, `argentina`), `versao`, `nivel_conformidade` (1 ou 2), e os itens da [seção 7 da arquitetura](arquitetura.md#7-perfil-de-jornada): `tolerancia_marcacao_min`, `tolerancia_dia_min`, `arredondamento_min`, `intervalo_entre_turnos_min`, `intervalo_intrajornada` (`jsonb`: faixas), `extra_limite_dia_min`, `extra_destino` (`banco`, `pagamento`), `extra_exige_autorizacao`, `noturno_inicio`, `noturno_fim`, `noturno_hora_reduzida`, `banco_habilitado`, `banco_prazo_meses`, `banco_acordo_anexo_id`, `local_habilitado`, `local_latitude`, `local_longitude`, `local_raio_m`, `deriva_maxima_min`, `intervalo_min_entre_marcacoes_s`, `fila_prazo_envio_h`, `docente_marca_ponto`, `hora_atividade_tratamento` (`na_escola_com_marcacao`, `na_escola_sem_marcacao`, `fora_sem_marcacao`), `aula_como_evidencia`, `alterado_por`, `alterado_em` | Registro único por escola |
| `aparelho` | `id`, `nome` (80), `modo` (`pessoal`, `totem`), `funcionario_id` (FK RH, **nulo** no totem), `lotacao_id` (FK RH, nulo), `credencial_hash`, `identificador_aparelho` (120), `plataforma`, `versao_app` (20), `ultima_marcacao_em`, `ativo`, `revogado_por` (nulo), `revogado_em` (nulo), `criado_por`, `criado_em` | `identificador_aparelho` entre ativos |
| `cadeia_marcacao` | `id`, `ultimo_nsr` (`bigint`), `ultimo_hash` (`bytea`), `id_segredo`, `atualizada_em` | Registro único (uma cadeia por escola/instância) |
| `marcacao` | `id` (uuid v7), `nsr` (`bigint`), `funcionario_id` (FK RH), `tipo` (`entrada`, `saida`, `intervalo_inicio`, `intervalo_fim`), `momento_oficial` (`timestamptz`, hora do servidor), `momento_aparelho` (`timestamptz`, nulo), `deriva_min` (nulo), `origem` (`web`, `app_pessoal`, `totem`, `importacao`), `aparelho_id` (FK, nulo), `identificador_local` (120, nulo: idempotência), `offline` (booleano), `latitude` (nulo), `longitude` (nulo), `precisao_m` (nulo), `distancia_cerca_m` (nulo), `fora_da_cerca` (booleano), `local_suspeito` (booleano: provedor simulado), `identificacao` (`sessao`, `codigo`, `qr`, `face`), `nsr_equipamento` (40, nulo: importação), `importacao_id` (FK, nulo), `hash` (`bytea`), `criada_em` | `nsr`; `identificador_local` + `aparelho_id` (idempotência); **somente inserção, por gatilho** |

- **`marcacao` é somente inserção.** Um gatilho recusa `UPDATE`, `DELETE` e `TRUNCATE`, como a `auditoria` e a `frequencia_fechada` do Alcance já fazem. Não há exceção para papel, para nível de conformidade nem para migração.
- `hash` = SHA-256 do conteúdo canônico da marcação concatenado ao `hash` da marcação de `nsr` anterior. O `nsr` é atribuído com `SELECT ... FOR UPDATE` sobre `cadeia_marcacao`.
- `escola` ganha `ponto_ligado boolean not null default false` — a única coluna nova em tabela pedagógica, no padrão de `permitir_aula_extra` e de `pessoal_ligado`.

### 2.2 Escala e previsto — MT1

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `escala_ponto` | `id`, `funcionario_id`, `dia_semana` (1–7), `turno_numero` (1..n), `entrada`, `saida`, `intervalo_min`, `vigencia_inicio`, `vigencia_fim` (nulo), `criado_por`, `criado_em` | `funcionario_id + dia_semana + turno_numero` entre vigentes |
| `jornada_prevista` | `id`, `funcionario_id`, `data`, `turno_numero`, `entrada_prevista`, `saida_prevista`, `intervalo_previsto_min`, `minutos_previstos`, `origem` (`escala`, `grade`, `evento`, `substituicao`, `atividade_externa`), `referencia_id` (nulo: aula, substituição ou evento), `exige_marcacao` (booleano), `motivo_sem_marcacao` (nulo: ausência, férias, recesso, hora-atividade fora), `perfil_versao`, `calculada_em` | `funcionario_id + data + turno_numero` |
| `evento_jornada` | `id`, `nome` (120), `data_inicio`, `data_fim`, `tipo` (`reuniao`, `conselho`, `formacao`, `evento_escolar`, `outro`), `minutos_previstos`, `criado_por`, `criado_em` | — |
| `evento_jornada_funcionario` | `id`, `evento_jornada_id`, `funcionario_id` | `evento_jornada_id + funcionario_id` |
| `atividade_externa` | `id`, `nome` (120), `data_inicio`, `data_fim`, `local_descricao` (160), `suspende_cerca` (booleano, padrão verdadeiro), `autorizado_por`, `criado_em` | — |
| `atividade_externa_funcionario` | `id`, `atividade_externa_id`, `funcionario_id` | `atividade_externa_id + funcionario_id` |

`jornada_prevista` é **derivada e reprocessável** de período aberto: mudança de escala, grade, ausência, férias, evento ou perfil a recalcula. Período fechado conserva o que foi congelado no fechamento.

### 2.3 Tratamento — MT2

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `jornada_apurada` | `id`, `funcionario_id`, `data`, `minutos_previstos`, `minutos_trabalhados`, `atraso_min`, `saida_antecipada_min`, `intervalo_realizado_min`, `intervalo_irregular` (booleano), `extra_min`, `extra_destino` (`banco`, `pagamento`, `descartado`), `noturno_min`, `falta` (booleano), `abono_id` (nulo), `pendencia` (`nenhuma`, `par_incompleto`, `deriva_excedida`, `sem_previsto`, `ajuste_pendente`), `turnos` (`jsonb`: pares com marcação de origem), `perfil_versao`, `fechamento_ponto_id` (nulo enquanto aberto), `calculada_em` | `funcionario_id + data` |
| `ajuste_marcacao` | `id`, `funcionario_id`, `data`, `marcacao_id` (FK, **nulo** quando é inclusão de marcação faltante), `tipo` (`inclusao`, `desconsideracao`, `abono_dia`, `abono_periodo`), `momento_pretendido` (nulo), `motivo_id` (FK catálogo), `justificativa` (500), `anexo_id` (nulo), `situacao` (`solicitado`, `aprovado`, `recusado`, `cancelado`), `solicitado_por`, `solicitado_em`, `decidido_por` (nulo), `decidido_em` (nulo), `recusa_motivo` (300, nulo) | — |
| `motivo_ajuste` | `id`, `nome` (80), `aplica_a` (`ajuste`, `abono`), `exige_anexo` (booleano), `alcada_minutos` (nulo), `alcada_dias` (nulo), `conta_como_trabalhado` (booleano), `ativo` | `lower(nome)` + `aplica_a` entre ativos |
| `banco_horas_ponto` | `id`, `funcionario_id`, `competencia` (`date`), `credito_min`, `debito_min`, `saldo_min`, `valido_ate`, `fechado_em` (nulo) | `funcionario_id + competencia` |

**`ajuste_marcacao` nunca altera `marcacao`.** A desconsideração não apaga: o tratamento passa a ignorar aquela marcação, e o espelho mostra as duas linhas, a original e o ajuste, com autor, motivo e decisão.

### 2.4 Espelho e fechamento — MT2 e MT5

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `fechamento_ponto` | `id`, `competencia` (`date`), `corte_em`, `situacao` (`aberto`, `conferido`, `fechado`), `perfil_versao`, `perfil_instantaneo` (`jsonb`), `aberto_por`, `aberto_em`, `conferido_por` (nulo), `aprovado_por` (nulo), `fechado_em` (nulo) | `competencia` |
| `espelho` | `id`, `fechamento_ponto_id`, `funcionario_id`, `totais` (`jsonb`: previsto, trabalhado, atraso, extra, noturno, faltas, abonos, saldo), `pdf_anexo_id` (nulo), `gerado_em` | `fechamento_ponto_id + funcionario_id` |
| `espelho_visualizacao` | `id`, `espelho_id`, `visualizado_em`, `manifestacao` (`nenhuma`, `concordo`, `contesto`), `contestacao` (1000, nulo), `respondido_por` (nulo), `resposta` (1000, nulo), `respondido_em` (nulo) | `espelho_id` |
| `variavel_mes` | `id`, `fechamento_ponto_id`, `funcionario_id`, `rubrica` (40), `valor` (`numeric(10,2)`), `unidade` (`horas`, `minutos`, `dias`), `entregue_ao_rh_em` (nulo) | `fechamento_ponto_id + funcionario_id + rubrica` |

- `jornada_apurada` e `variavel_mes` de competência fechada são **somente inserção**, por gatilho, como a `apuracao_item` do RH.
- `variavel_mes` é o que o RH lê ([fronteira, 3.2](sincronismo-com-o-rh.md#32-ponto--rh)). **Nenhum campo em dinheiro** (`RNT-13`).

### 2.5 Importação — MT7

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `leiaute_importacao` | `id`, `nome` (80), `tipo` (`afd`, `csv_posicional`, `csv_delimitado`, `planilha`), `definicao` (`jsonb`), `identificador_funcionario` (`matricula`, `cpf_hash`, `codigo_equipamento`), `ativo` | `lower(nome)` entre ativos |
| `importacao` | `id`, `leiaute_id`, `equipamento` (80), `arquivo_anexo_id`, `arquivo_hash`, `periodo_inicio`, `periodo_fim`, `situacao` (`conciliando`, `aplicada`, `cancelada`), `total_lido`, `total_gravado`, `total_duplicado`, `total_sem_funcionario`, `importado_por`, `importado_em` | `arquivo_hash` (o mesmo arquivo não entra duas vezes) |
| `importacao_pendencia` | `id`, `importacao_id`, `linha`, `conteudo` (300), `motivo` (`funcionario_nao_encontrado`, `duplicada`, `formato`, `fora_do_periodo`) | — |

A importação é **duas fases**: conciliar e mostrar; só então gravar. Nada é gravado antes da conferência (`CTT-21`).

### 2.6 Fiscalização — MT0 (nível 1) e MT8 (nível 2)

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `exportacao_ponto` | `id`, `tipo` (`marcacoes_brutas`, `jornada_tratada`, `historico_ajustes`, `afd`, `aej`, `comprovante`, `espelho`), `nivel_conformidade`, `periodo_inicio`, `periodo_fim`, `funcionarios` (uuid[], nulo = todos), `arquivo_hash`, `assinado` (booleano), `certificado_resumo` (120, nulo), `exportado_por`, `exportado_em` | — |
| `verificacao_integridade` | `id`, `periodo_inicio`, `periodo_fim`, `nsr_inicio`, `nsr_fim`, `resultado` (`integra`, `quebra`), `nsr_problema` (nulo), `detalhe` (500, nulo), `verificada_por`, `verificada_em` | — |
| `documento_fornecedor` (nível 2) | `id`, `tipo` (`registro_inpi`, `atestado_tecnico`, `termo_responsabilidade`), `referencia` (80), `anexo_id`, `valido_de`, `valido_ate` (nulo), `registrado_por`, `registrado_em` | `tipo + referencia` |

### 2.7 Biometria facial (opcional) — MT4

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `consentimento_biometria` | `id`, `funcionario_id`, `concedido_em`, `texto_versao` (20), `revogado_em` (nulo) | `funcionario_id` entre vigentes |

**Não existe tabela de modelo facial no servidor.** O modelo fica cifrado no aparelho do totem (`RNT-A3`). O servidor guarda apenas o consentimento e, na marcação, `identificacao = 'face'`.

## 3. Restrições que o banco garante

| Regra | Mecanismo |
| --- | --- |
| Marcação nunca muda | Gatilho que recusa `UPDATE`, `DELETE` e `TRUNCATE` em `marcacao` |
| NSR sem lacuna e único | `UNIQUE (nsr)` e atribuição sob `FOR UPDATE` na `cadeia_marcacao` |
| Reenvio não duplica | `UNIQUE (aparelho_id, identificador_local)` |
| Marcação de totem exige aparelho de totem | `CHECK`, mais verificação no serviço |
| Aparelho pessoal tem funcionário; totem não tem | `CHECK ((modo='pessoal') = (funcionario_id IS NOT NULL))` |
| Ajuste de inclusão não aponta marcação; os outros apontam | `CHECK ((tipo='inclusao') = (marcacao_id IS NULL))` |
| Justificativa de ajuste não vazia | `CHECK (char_length(trim(justificativa)) > 0)` |
| Recusa de ajuste exige motivo | `CHECK (situacao <> 'recusado' OR recusa_motivo IS NOT NULL)` |
| Competência fechada é imutável | Gatilho em `jornada_apurada` e `variavel_mes` quando `fechamento_ponto.situacao = 'fechado'` |
| Nenhum valor em dinheiro | Nenhuma coluna monetária em nenhuma tabela do módulo; revisão de PR e teste que varre o esquema |
| Turnos previstos não se sobrepõem | `EXCLUDE USING gist` por funcionário e dia |
| Escala vigente sem sobreposição de turno | Índice único parcial |
| Mesmo arquivo não importa duas vezes | `UNIQUE (arquivo_hash)` |

## 4. Índices

| Índice | Para quê |
| --- | --- |
| `ix_marcacao_funcionario_dia` em `(funcionario_id, momento_oficial)` | Espelho, tratamento, histórico |
| `ix_marcacao_nsr` em `(nsr)` | Verificação de integridade, AFD |
| `ix_marcacao_dia` em `(date(momento_oficial))` | Painel do dia |
| `ix_marcacao_ultima_do_dia` parcial | "Quem está na escola agora" |
| `ix_jornada_prevista_dia` em `(data, funcionario_id)` | Previsto do dia e pendências |
| `ix_jornada_apurada_competencia` em `(funcionario_id, data)` | Tratamento e fechamento |
| `ix_ajuste_pendente` em `(situacao) where situacao = 'solicitado'` | Fila de aprovação |
| `ix_marcacao_fora_cerca` parcial `where fora_da_cerca` | Indicador `RFT-IND-06` |
| `ix_variavel_mes` em `(fechamento_ponto_id, funcionario_id)` | Entrega ao RH |

## 5. Migrações previstas

| Migração | Conteúdo | Marco |
| --- | --- | --- |
| `ponto_fundacao` | `escola.ponto_ligado`, `perfil_jornada`, `aparelho`, `cadeia_marcacao`, `marcacao` com o gatilho de somente inserção, `exportacao_ponto`, `verificacao_integridade`; papel `ponto_totem` | MT0 |
| `ponto_previsto` | `escala_ponto`, `jornada_prevista`, `evento_jornada`, `atividade_externa` e as de vínculo | MT1 |
| `ponto_tratamento` | `jornada_apurada`, `motivo_ajuste`, `ajuste_marcacao`, `fechamento_ponto`, `espelho`, `espelho_visualizacao`, `variavel_mes`, com os gatilhos de imutabilidade | MT2 |
| `ponto_banco_horas` | `banco_horas_ponto` | MT6 |
| `ponto_biometria` | `consentimento_biometria` | MT4 |
| `ponto_importacao` | `leiaute_importacao`, `importacao`, `importacao_pendencia` | MT7 |
| `ponto_conformidade` | `documento_fornecedor` e os campos que o leiaute oficial exigir | MT8 |

Todo `down` é reversível e **recusa**, com mensagem clara, apagar marcação, ajuste ou competência fechada — o padrão das migrações `000019` e `000020` do Alcance. Use a skill `nova-migracao-sql`.

## 6. O que não existe neste modelo, de propósito

| Ausência | Por quê |
| --- | --- |
| Coluna de valor, salário, hora ou adicional em dinheiro | `RNT-13`: o módulo apura tempo |
| Tabela de modelo biométrico no servidor | `RNT-A3`: o modelo fica no aparelho |
| Histórico de localização | `RNT-10`: só o instante da marcação |
| Coluna que permita editar marcação | `RNT-03` |
| Tabela de folha, rubrica financeira ou integração bancária | Fronteira com o RH e com a folha |
