# Contrato do Marco M7b — Motor de auditoria

> Escrito antes do código, em 2026-11-13.
> Derivado de: [ADR-0018](../adr/0018-motor-de-auditoria.md) (fonte deste contrato), [ADR-0005](../adr/0005-desativacao-logica-e-auditoria.md), [D-46](../../produto/decisoes-pendentes.md#d-46--motor-de-auditoria-configurável-e-íntegro-) e [D-43](../../produto/decisoes-pendentes.md#d-43--nota-final-por-julgamento-do-professor-), regras inegociáveis 5, 7, 9 e 12 do `CLAUDE.md`, [ADR-0010](../adr/0010-autenticacao-e-sessao.md) (sessão), [ADR-0013](../adr/0013-paginacao.md) (paginação) e [segurança e LGPD](../seguranca-e-lgpd.md). Implementa `RF-ADM-05` e a rota `GET /auditoria` da especificação, e atende `RNF-15`.

Este contrato **detalha** a ADR-0018 sem redecidi-la. As decisões técnicas que a ADR não fixa estão marcadas com 🔧. As decisões que dependem do responsável estão na [seção 17](#17-perguntas-ao-responsável), com um valor provisório que permite começar o código.

## Sumário

1. [Objetivo e critério de pronto](#1-objetivo-e-critério-de-pronto)
2. [Os quatro caminhos de gravação](#2-os-quatro-caminhos-de-gravação)
3. [Modelo de dados](#3-modelo-de-dados)
4. [Catálogo de telas e ações](#4-catálogo-de-telas-e-ações)
5. [Captura](#5-captura)
6. [Identificador do dispositivo](#6-identificador-do-dispositivo)
7. [Cadeia de integridade](#7-cadeia-de-integridade)
8. [API](#8-api)
9. [Telas](#9-telas)
10. [Pacotes e assinaturas](#10-pacotes-e-assinaturas)
11. [Testes obrigatórios](#11-testes-obrigatórios)
12. [Ordem de execução](#12-ordem-de-execução)
13. [Fora do escopo](#13-fora-do-escopo)
14. [Riscos](#14-riscos)
15. [Defeitos anteriores corrigidos neste marco](#15-defeitos-anteriores-corrigidos-neste-marco)
16. [Documentos a atualizar na entrega](#16-documentos-a-atualizar-na-entrega)
17. [Perguntas ao responsável](#17-perguntas-ao-responsável)

---

## 1. Objetivo e critério de pronto

**Objetivo.** Transformar a tabela `auditoria` num motor com seis capacidades:
- captura configurável por **tela × ação** (acesso, cadastro, alteração com os dois estados, exclusão, impressão, exportação);
- **mínimo obrigatório** que a configuração não desliga;
- **identificador do dispositivo**, IP e navegador em todo registro;
- **cadeia de integridade** com HMAC, verificável na tela e na linha de comando;
- consulta pela interface, com filtros, paginação e exportação;
- custo de captura que não pesa na requisição do professor.

Este marco vem antes do M8 (perfil de avaliação e ajuste da nota final, D-43) e do M9 (prova), que precisam nascer auditados (ADR-0018, item 9). 🔧 O ajuste da nota final foi entregue no **M8**, e não no M9 (2026-11-14).

**Critério de pronto.** Todos os itens são verificáveis:

| # | Critério | Como verificar |
| --- | --- | --- |
| P1 | Todos os testes atuais passam sem mudar os valores esperados, e os testes da [seção 11](#11-testes-obrigatórios) passam | `make test-go` e `make test-web` com `ALCANCE_BANCO_TESTE_URL` definida: **0 ignorados** |
| P2 | Toda rota de `/api/v1` tem entrada no catálogo | `TestTodaRotaTemTelaEAcao` |
| P3 | O mínimo obrigatório é gravado com qualquer configuração | `TestMinimoNaoDesligavel`, `TestMinimoPorEntidade` |
| P4 | Adulteração, remoção, inserção fora da ordem e remoção da cauda são detectadas | os testes de integridade da seção 11.1 |
| P5 | A fila é esvaziada na parada | `TestFilaEsvaziadaNaParada` |
| P6 | **Sobrecarga de no máximo 2 ms por requisição comum** | Medição abaixo, com o resultado registrado na seção "Situação" deste contrato |
| P7 | As migrações `000015` sobem e descem | `TestMigracao15Reversivel` |
| P8 | Telas com capturas em `docs/telas/m7b/` | Catálogo `ferramentas/telas` atualizado |
| P9 | Documentos da [seção 16](#16-documentos-a-atualizar-na-entrega) atualizados | Revisão da entrega |

**Requisição comum** é uma leitura que devolve JSON (por exemplo, `GET /turmas/{id}/alunos`) ou uma escrita de um registro (por exemplo, `PATCH /alunos/{id}`). Exportação, verificação de integridade e gravação em lote ficam fora da meta.

**Como medir a meta de 2 ms (P6)** 🔧. A medição tem duas partes:

1. **Micro: `BenchmarkSobrecargaCaptura`** (`internal/transporte/api`). Um roteador com um handler trivial é medido em dois modos:
   - sem os middlewares `dispositivo`, `origemAuditoria` e `capturarAcesso`;
   - com os três middlewares e a fila real.

   A diferença de `ns/op` precisa ficar **abaixo de 2 ms**. O valor esperado é da ordem de dezenas de microssegundos.
2. **Integração: `TestSobrecargaCapturaAcesso`**, com o banco de teste. O teste faz 2.000 requisições `GET /api/v1/turmas/{id}/alunos` em blocos alternados de 100, com a captura de acesso ligada e desligada.
   - O teste repete a medição com 200 requisições `PATCH /alunos/{id}`, que são gravação transacional.
   - **Aceite:** a diferença da **mediana** e a diferença do **p95** entre os modos são de no máximo 2 ms, nos dois casos.
   - O teste imprime a tabela de tempos. O resultado vai para a seção "Situação" na entrega.

---

## 2. Os quatro caminhos de gravação

Todo registro segue exatamente um destes caminhos. A regra é: **o mínimo obrigatório nunca passa pela fila** 🔧, porque a fila em memória se perde se o processo cair de forma abrupta, e o mínimo não pode ser perdido.

| Caminho | O que grava | Quando o registro existe | Cadeia | Falha ao gravar |
| --- | --- | --- | --- | --- |
| **T: transacional** | Cadastro, alteração e exclusão, **obrigatórios ou configurados** | Na mesma transação da mudança (regra 7) | `permanente` | A mudança inteira é desfeita (regra 9) |
| **S: síncrono** | Exportação e impressão com dados de aluno, acesso às telas de auditoria, registros do motor (`corte`, `descarte`) | Antes da resposta. Na exportação, antes do primeiro byte do arquivo | `permanente` | A resposta é 500, e nada é entregue (falha fechada) |
| **F: fila** | Acesso configurável, impressão sem dados de aluno | Até 2 s depois da resposta | `acesso` (acesso) ou `permanente` (impressão) | Nova tentativa. Se a fila encher, há descarte contado ([5.5](#55-fila-em-lote)) |
| **M: migração** | Registros anteriores ao M7b e a gênese das duas cadeias | Na migração `000015` | ambas | — |

**Alteração configurável continua transacional** 🔧. A ADR-0018, item 7, manda "as demais capturas configuráveis" para a fila. O contrato mantém na transação as alterações configuráveis, como cadastro de aluno ou de usuário, por três motivos:
- elas já são gravadas assim hoje, e mover para a fila seria um retrocesso de atomicidade;
- o serviço é quem conhece o valor anterior;
- o custo é desprezível, porque escritas são raras e já abrem transação.

A fila fica com o que a ADR quis aliviar: o volume das **leituras**. Esta é uma interpretação mais estrita, e não mais frouxa, da ADR. Ela é registrada como nota na ADR-0018 na entrega.

---

## 3. Modelo de dados

### 3.1 Tabela `auditoria` (nova forma)

A tabela é recriada como **particionada**, com o mesmo nome. Os registros existentes são copiados ([3.4](#34-migração-dos-registros-existentes-e-gênese)).

| Coluna | Tipo | Nulo | Origem | Observação |
| --- | --- | --- | --- | --- |
| `id` | `uuid` | não | aplicação (UUID v7) 🔧 | Gerado na aplicação porque entra no conteúdo assinado. O v7 é ordenado no tempo e favorece o índice |
| `cadeia` | `text` | não | motor | `permanente` ou `acesso` ([3.3](#33-duas-cadeias-e-particionamento-mensal)) |
| `ocorrido_em` | `timestamptz` | não | aplicação 🔧 | Relógio do servidor da aplicação, em UTC, truncado em microssegundos. Não usa `DEFAULT now()`, porque entra no conteúdo assinado |
| `usuario_id` | `uuid` FK `usuario` | sim | sessão | Nulo em registros do sistema (gênese, corte, linha de comando) |
| `dispositivo` | `uuid` | sim | cookie ([seção 6](#6-identificador-do-dispositivo)) | Nulo em registros do sistema e nos legados |
| `ip` | `inet` | sim | `ipDe(r)` (ADR-0010, item 10) | — |
| `navegador` | `varchar(300)` | sim | `User-Agent`, truncado | Mesmo limite de `sessao.user_agent` |
| `tela` | `varchar(60)` | não | catálogo ([seção 4](#4-catálogo-de-telas-e-ações)) | `legado` nos registros anteriores ao M7b; `sistema` nos registros do motor |
| `acao` | `text` + `CHECK` | não | catálogo ou serviço | Ver [3.2](#32-ação-text-com-check-em-vez-de-enum) |
| `entidade` | `varchar(60)` | **sim** (antes `NOT NULL`) | serviço ou catálogo | Um acesso a uma lista (ex.: `GET /usuarios`) não tem objeto |
| `entidade_id` | `uuid` | sim | serviço ou parâmetro da rota | — |
| `alunos_ids` | `uuid[]` | sim | serviço ou parâmetro da rota 🔧 | Alunos a que o registro se refere, **só por id** (LGPD). Atende ao filtro "aluno" da ADR-0018, item 8 |
| `valor_anterior` | `jsonb` | sim | serviço | Estado anterior. Mesma minimização de hoje: só os campos que mudaram, contatos mascarados |
| `valor_novo` | `jsonb` | sim | serviço | Estado novo |
| `mac_origem` | `bytea` (32) | sim | aplicação, na gravação 🔧 | HMAC do conteúdo ([7.1](#71-conteúdo-canônico)). Prova que o registro nasceu na aplicação |
| `sequencia` | `bigint` | sim | selador | Posição na cadeia. Nula até a selagem |
| `chave` | `bytea` (32) | sim | selador | Chave de integridade da cadeia |
| `selada_em` | `timestamptz` | sim | selador | Momento da selagem (informativo, fora do conteúdo assinado) |

Restrições e índices (SQL ilustrativo):

```sql
CREATE TABLE auditoria (
    id uuid NOT NULL, cadeia text NOT NULL, ocorrido_em timestamptz NOT NULL,
    -- … demais colunas da tabela acima …
    PRIMARY KEY (cadeia, ocorrido_em, id),               -- a chave inclui as colunas de partição
    CONSTRAINT ck_auditoria_cadeia CHECK (cadeia IN ('permanente', 'acesso')),
    CONSTRAINT ck_auditoria_acao   CHECK (acao IN ('acesso','cadastro','alteracao','exclusao',
                                                   'impressao','exportacao','genese','corte','descarte')),
    CONSTRAINT ck_auditoria_cadeia_acesso CHECK (cadeia = 'permanente' OR acao IN ('acesso','genese')),
    CONSTRAINT ck_auditoria_selagem CHECK ((sequencia IS NULL) = (chave IS NULL)
                                       AND (chave IS NULL) = (selada_em IS NULL))
) PARTITION BY LIST (cadeia);

CREATE INDEX ix_auditoria_usuario   ON auditoria (usuario_id, ocorrido_em);
CREATE INDEX ix_auditoria_entidade  ON auditoria (entidade, entidade_id, ocorrido_em);
CREATE INDEX ix_auditoria_tela_acao ON auditoria (tela, acao, ocorrido_em);
CREATE INDEX ix_auditoria_alunos    ON auditoria USING gin (alunos_ids);
CREATE INDEX ix_auditoria_sequencia ON auditoria (cadeia, sequencia);
CREATE INDEX ix_auditoria_pendente  ON auditoria (cadeia, ocorrido_em, id) WHERE selada_em IS NULL;
```

A unicidade de `(cadeia, sequencia)` **não** é imposta pelo banco: em tabela particionada, um índice único precisa conter `ocorrido_em`. Uma sequência duplicada é detectada pela verificação (`SEQUENCIA_DUPLICADA`, [7.4](#74-verificação)).

### 3.2 Ação: `text` com `CHECK` em vez de enum

**Decisão** 🔧: o enum `acao_auditoria` é **substituído** por `text` com `CHECK`, e os valores passam ao vocabulário da ADR-0018:

| Valor antigo (enum) | Valor novo | Uso |
| --- | --- | --- |
| `criar` | `cadastro` | — |
| `alterar` | `alteracao` | Inclui a reabertura de fechamento e a renumeração |
| `excluir` | `exclusao` | Inclui a desativação lógica (ADR-0005) |
| `exportar` | `exportacao` | — |
| — | `acesso` | Novo |
| — | `impressao` | Novo |
| — | `genese`, `corte`, `descarte` | Registros do próprio motor ([seção 7](#7-cadeia-de-integridade) e [5.5](#55-fila-em-lote)) |

Há quatro motivos para trocar o enum por `text`:
1. **Reversibilidade.** Valor de enum não sai com `ALTER TYPE`, e é por isso que o `down` da `000009` ficou vazio. Com `CHECK`, o `down` desta migração é exato.
2. **Evolução.** O M8 e o M9 podem precisar de valores novos. Trocar um `CHECK` é uma migração reversível de uma linha.
3. **Custo zero.** A tabela é recriada de qualquer forma pelo particionamento, então a conversão acontece na cópia.
4. **Vocabulário único.** O nome no banco, no Go, na API e na tela é o mesmo da ADR e da matriz.

No Go, `dominio.AcaoAuditoria` ganha as constantes `AcaoAcesso`, `AcaoCadastro`, `AcaoAlteracao`, `AcaoExclusao`, `AcaoImpressao`, `AcaoExportacao`, `AcaoGenese`, `AcaoCorte` e `AcaoDescarte`. As antigas `AuditoriaCriar`, `AuditoriaAlterar`, `AuditoriaExcluir` e `AuditoriaExportar` são renomeadas em todos os chamadores, numa troca mecânica nos 9 pacotes de serviço.

### 3.3 Duas cadeias e particionamento mensal

**Duas cadeias independentes** 🔧. Cada uma tem sua sequência e sua chave encadeada.

| Cadeia | Contém | Retenção |
| --- | --- | --- |
| `permanente` | Tudo, exceto o acesso configurável: alterações (obrigatórias ou não), exportações, impressões, **acesso às telas de auditoria** (mínimo), registros do motor e legados | Sem remoção no M7b. A política fica para a D-21 |
| `acesso` | Somente o acesso configurável (fila) | Configurável em meses ([3.5](#35-configuração-e-retenção)) |

**Por que duas cadeias.** A retenção apaga partições de acesso (ADR-0018, item 6). Numa cadeia única, os acessos ficariam intercalados com as alterações, e cada partição apagada abriria milhares de buracos entre registros permanentes. Com duas cadeias, a retenção remove só um **trecho inicial** da cadeia `acesso`, descrito por poucas faixas no registro de corte, e a cadeia `permanente` nunca tem buraco.

**O acesso obrigatório fica na cadeia `permanente`.** O acesso às telas de auditoria faz parte do mínimo, e a retenção não pode apagá-lo.

**Partições** (SQL ilustrativo):

```sql
CREATE TABLE auditoria_permanente PARTITION OF auditoria FOR VALUES IN ('permanente')
    PARTITION BY RANGE (ocorrido_em);
CREATE TABLE auditoria_acesso     PARTITION OF auditoria FOR VALUES IN ('acesso')
    PARTITION BY RANGE (ocorrido_em);
CREATE TABLE auditoria_permanente_2026_11 PARTITION OF auditoria_permanente
    FOR VALUES FROM ('2026-11-01 00:00+00') TO ('2026-12-01 00:00+00');
CREATE TABLE auditoria_permanente_padrao PARTITION OF auditoria_permanente DEFAULT;  -- rede de segurança
-- idem para auditoria_acesso_AAAA_MM e auditoria_acesso_padrao
```

- O limite dos meses é em **UTC** 🔧. A retenção é contada em meses inteiros, e a diferença de fuso de algumas horas não importa.
- A **manutenção de partições** ([7.6](#76-manutenção-de-partições)) cria, na partida e uma vez por dia, o mês corrente e os **dois seguintes** das duas cadeias.
- A partição `padrao` só recebe registros se a manutenção falhar. Se ela tiver registros, o servidor grava um alerta no log, e a verificação mostra "atenção".

### 3.4 Migração dos registros existentes e gênese

Migração `000015_motor_de_auditoria.up.sql`, em ordem:

1. `ALTER TABLE auditoria RENAME TO auditoria_legado`. Os gatilhos dela não impedem `RENAME` nem `DROP`.
2. Criar a nova `auditoria` particionada ([3.1](#31-tabela-auditoria-nova-forma)), as partições mensais do mês de `min(ocorrido_em)` do legado (ou do mês corrente, se o legado estiver vazio) até o mês corrente + 2, e as partições `padrao`.
   - A criação usa um bloco `DO` com `format('%I', …)` sobre nomes calculados, sem entrada de usuário.
3. Inserir a **gênese** de cada cadeia, sem chave:

   | Campo | Valor |
   | --- | --- |
   | `tela` | `sistema` |
   | `acao` | `genese` |
   | `ocorrido_em` | momento da migração |
   | `valor_novo` (cadeia `permanente`) | `{"formato": 1, "migracao": "000015", "legado": {"quantidade": N, "resumo": "<sha256 hex>"}}` |
   | `valor_novo` (cadeia `acesso`) | `{"formato": 1, "migracao": "000015"}` |

   O `resumo` é calculado em SQL: `sha256` da lista de `id::text` do legado, ordenada por `(ocorrido_em, id)` e unida por vírgula.
4. Copiar o legado:
   ```sql
   INSERT INTO auditoria (id, cadeia, ocorrido_em, usuario_id, ip, tela, acao, entidade, entidade_id,
                          valor_anterior, valor_novo)
   SELECT id, 'permanente', ocorrido_em, usuario_id, ip, 'legado',
          CASE acao WHEN 'criar' THEN 'cadastro' WHEN 'alterar' THEN 'alteracao'
                    WHEN 'excluir' THEN 'exclusao' WHEN 'exportar' THEN 'exportacao' END,
          entidade, entidade_id, valor_anterior, valor_novo
   FROM auditoria_legado;
   ```
   Os campos `dispositivo`, `navegador`, `alunos_ids`, `mac_origem`, `sequencia`, `chave` e `selada_em` ficam nulos.
5. `DROP TABLE auditoria_legado` e `DROP TYPE acao_auditoria`.
6. Criar as tabelas de [3.5](#35-configuração-e-retenção) e [3.6](#36-estado-da-cadeia), e a função e os gatilhos de [3.7](#37-gatilhos-e-privilégios).

**Os registros antigos entram na cadeia pela gênese.** A migração não conhece o segredo, então não calcula chave. Na primeira execução, o selador ([7.2](#72-selador-único)) faz cinco passos:
1. encontra a gênese da cadeia `permanente` sem selo;
2. recalcula o `resumo` sobre os registros com `tela = 'legado'` e compara com o da gênese:
   - **se confere,** calcula `mac_origem` da gênese e de cada legado, e os sela nesta ordem: gênese (sequência 1), depois os legados por `(ocorrido_em, id)`;
   - **se não confere,** não sela, grava um erro no log e a verificação mostra `LEGADO_DIVERGENTE`;
3. depois desse primeiro selamento, o selador **nunca mais** calcula `mac_origem`.

Um registro sem `mac_origem` é aceito pela verificação **só** quando é a gênese ou um dos N legados selados logo depois dela. Qualquer outro registro sem `mac_origem` é `ORIGEM_AUSENTE`.

A integridade dos registros **anteriores** ao M7b não é provada pelo motor. Ela começa a ser garantida a partir da selagem da gênese. Essa limitação vai para [segurança e LGPD](../seguranca-e-lgpd.md).

### 3.5 Configuração e retenção

```sql
-- Matriz tela × ação. Guarda só as células configuráveis que a administração alterou;
-- a célula ausente vale o padrão do catálogo (seção 4.1).
CREATE TABLE auditoria_configuracao (
    tela         varchar(60) NOT NULL,
    acao         text        NOT NULL CHECK (acao IN ('acesso','cadastro','alteracao','exclusao',
                                                      'impressao','exportacao')),
    ligado       boolean     NOT NULL,
    alterado_por uuid        NOT NULL REFERENCES usuario(id),
    alterado_em  timestamptz NOT NULL,
    PRIMARY KEY (tela, acao)
);

-- Parâmetros gerais do motor: uma linha (instância por escola, ADR-0008).
CREATE TABLE auditoria_parametros (
    unica                 boolean     PRIMARY KEY DEFAULT true CHECK (unica),
    retencao_acesso_meses smallint    NOT NULL DEFAULT 12 CHECK (retencao_acesso_meses BETWEEN 1 AND 60),
    versao                integer     NOT NULL DEFAULT 1,     -- concorrência otimista do PUT
    alterado_por          uuid        REFERENCES usuario(id),
    alterado_em           timestamptz
);
INSERT INTO auditoria_parametros DEFAULT VALUES;
```

- O padrão de 12 meses e o teto de 60 meses (os 5 anos da LGPD na especificação) são provisórios, até a [pergunta 4](#17-perguntas-ao-responsável).
- O banco não conhece o catálogo de telas. A validação de `tela` e da ação disponível é do serviço.

**Onde mora o mínimo obrigatório: no serviço, não no banco** 🔧. O mínimo é uma lista constante em Go (`internal/servico/auditoria/minimo.go`), por três motivos:
- **Não é dado.** Ele não pode variar por instalação, e uma linha no banco poderia ser alterada por quem tem acesso ao banco, que é justamente quem a auditoria vigia.
- **A regra é por entidade e não só por tela.** Um objetivo criado pela tela de conteúdo (D-37) é obrigatório mesmo com `conteudo × cadastro` desligado. Um `CHECK` sobre `(tela, acao)` não expressa isso.
- **É testável.** Um teste unitário fixa a lista, e outro confere a coerência com o catálogo ([4.3](#43-mínimo-obrigatório)).

Uma linha da `auditoria_configuracao` que tente desligar uma célula obrigatória é ignorada pelo motor e recusada pela API (`422 MINIMO_OBRIGATORIO`).

**A configuração fica em memória** (ADR-0018, item 2):
- é carregada na partida;
- é trocada atomicamente (`atomic.Pointer`) depois do `COMMIT` do `PUT`;
- nenhuma requisição consulta o banco para saber se deve registrar.

Isso vale para uma instância por escola (ADR-0008). Com mais de um processo, a configuração ficaria defasada; esse cenário não é suportado e está nos riscos.

### 3.6 Estado da cadeia

```sql
CREATE TABLE auditoria_cadeia (
    cadeia           text PRIMARY KEY CHECK (cadeia IN ('permanente', 'acesso')),
    ultima_sequencia bigint      NOT NULL,
    ultima_chave     bytea       NOT NULL,
    id_segredo       bytea       NOT NULL,   -- 8 bytes de HMAC(segredo, "alcance/auditoria/id-segredo")
    atualizada_em    timestamptz NOT NULL
);
```

- A tabela é escrita só pelo selador, na mesma transação da selagem. Ela evita procurar a última chave em todas as partições.
- A tabela **não é fonte de verdade**: a verificação a confere contra o último registro selado (`CABECA_DIVERGENTE`).
- O `id_segredo` permite recusar a partida com um segredo diferente do que selou a cadeia ([7.3](#73-o-segredo-alcance_auditoria_segredo)).

### 3.7 Gatilhos e privilégios

A função `auditoria_imutavel()` é substituída por `auditoria_protegida()`, que recusa:
- todo `DELETE`;
- todo `TRUNCATE` (gatilho de instrução, criado **em cada partição folha** pela manutenção de partições, porque o `TRUNCATE` direto numa folha não dispara o gatilho da tabela-mãe);
- todo `UPDATE`, **exceto a selagem única**, que precisa cumprir todas estas condições:
  - `OLD.selada_em IS NULL` e `NEW.selada_em IS NOT NULL`;
  - todas as colunas de conteúdo (`id` … `valor_novo`) são iguais (`IS NOT DISTINCT FROM`);
  - `OLD.mac_origem IS NULL OR NEW.mac_origem = OLD.mac_origem`. O `mac_origem` só é preenchido quando estava nulo, o que acontece apenas no selamento da gênese.

O gatilho de linha é criado na tabela-mãe e o PostgreSQL 16 o replica nas partições.

**Privilégio de colunas** 🔧. Quando a pendência "papel de banco com privilégio mínimo" ([segurança e LGPD](../seguranca-e-lgpd.md#pendências-antes-da-produção)) for resolvida, o papel de execução recebe:
- `INSERT` em `auditoria`;
- `UPDATE (mac_origem, sequencia, chave, selada_em)` em `auditoria`;
- nenhum `DELETE` nem `TRUNCATE`.

O M7b deixa essa concessão escrita na pendência. Ela não é aplicada aqui, porque hoje a aplicação é dona do esquema.

### 3.8 `down` reversível

`000015_motor_de_auditoria.down.sql`:

1. Recriar `CREATE TYPE acao_auditoria AS ENUM ('criar','alterar','excluir','exportar')`, que é o estado da `000014`.
2. Criar `auditoria_antiga` com a forma exata da `000001`.
3. Copiar de `auditoria` só os registros da cadeia `permanente` com ação `cadastro`, `alteracao`, `exclusao` ou `exportacao`, convertendo para o valor antigo. **Acessos, impressões e registros do motor são descartados**, porque não cabem no enum antigo.
4. `DROP TABLE auditoria` (com as partições), `auditoria_configuracao`, `auditoria_parametros`, `auditoria_cadeia` e `DROP FUNCTION auditoria_protegida()`.
5. Renomear `auditoria_antiga` para `auditoria` e recriar `ix_auditoria_entidade`, `ix_auditoria_usuario`, `auditoria_imutavel()`, `tg_auditoria_imutavel` e `tg_auditoria_sem_truncate` com os nomes originais.

O `down` serve ao desenvolvimento e aos testes. Ele **perde** os campos novos, os acessos e as chaves, e nunca roda em produção. `TestMigracao15Reversivel` confere que o esquema depois do `down` é igual ao da `000014`: mesmas colunas, tipos, índices, gatilhos e valores do enum.

---

## 4. Catálogo de telas e ações

### 4.1 Telas

- O **código de tela** é estável: não muda quando o rótulo muda.
- Ele representa a **área funcional** que a rota da API serve, e não um componente React.
- Uma rota pertence a uma única tela.
- **Dados de aluno** marca as telas que mostram dados individuais de aluno. Nelas, impressão e exportação são obrigatórias (ADR-0018, item 3; regra 12).
- **Padrão** é o valor provisório de uma célula configurável enquanto a administração não a altera.
  - Cadastro, alteração e exclusão nascem **ligados**, o que preserva a cobertura de hoje, e impressão também.
  - O acesso segue a [pergunta 3](#17-perguntas-ao-responsável). Provisoriamente, nasce ligado nas telas com dados de aluno e desligado nas demais.

Legenda: **O** = obrigatório (travado na matriz) · **L** = configurável, nasce ligado · **D** = configurável, nasce desligado · — = não se aplica à tela.

| Código | Rótulo na matriz | Rota do frontend | Dados de aluno | Acesso | Cadastro | Alteração | Exclusão | Impressão | Exportação |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `sessao` | Entrada e senha | `/entrar`, `/trocar-senha`, `/recuperar-senha`, `/redefinir-senha` | não | L (entrada) | — | L | — | — | — |
| `painel` | Painel inicial | `/` | sim | L | — | — | — | O | — |
| `painel.performance` | Performance | `/painel-performance` | sim | L | — | — | — | O | — |
| `admin.escola` | Administração › Escola | `/admin?aba=escola` | não | D | O 🔧 | O 🔧 | — | L | — |
| `admin.disciplinas` | Administração › Disciplinas | `/admin?aba=disciplinas` | não | D | L | L | — | L | — |
| `admin.usuarios` | Administração › Usuários | `/admin?aba=usuarios` | não | D | L | L | — | L | — |
| `admin.anos_letivos` | Administração › Anos letivos | `/admin?aba=anos-letivos` | não | D | O 🔧 | O 🔧 | — | L | — |
| `admin.perfil_avaliacao` | Administração › Perfil de avaliação | `/admin?aba=perfil-avaliacao` | não | D | O 🔧 | O 🔧 | O 🔧 | L | — |
| `admin.turmas` | Administração › Turmas | `/admin?aba=turmas` | não | D | L | L | — | L | — |
| `admin.email` | Administração › E-mail | `/admin?aba=email` | não | D | — | L | — | L | — |
| `admin.auditoria` | Administração › Auditoria | `/admin?aba=auditoria` | não | O | — | O | — | L | — |
| `auditoria.consulta` | Auditoria › Registros | `/auditoria`, `/auditoria/:id` | sim | O | — | — | — | O | O |
| `auditoria.verificacao` | Auditoria › Integridade | `/auditoria?aba=integridade` | não | O | — | — | — | L | — |
| `alunos` | Alunos e responsáveis | `/alunos` | sim | L | L | L | L | O | — |
| `calendario` | Calendário | `/calendario` | não | D | L | L | L | L | — |
| `chamada.dia` | Chamada do dia | `/chamada` | sim | L | O | O | O 🔧 | O | — |
| `chamada.grade` | Chamada › Grade do mês | `/chamada/grade` | sim | L | — | — | — | O | — |
| `conteudo` | Conteúdo diário | `/conteudo` | não | D | L | L | — | L | — |
| `grade_horaria` | Grade horária | `/grade-horaria` | não | D | L | L | — | L | — |
| `objetivos` | Objetivos | `/objetivos` | não | D | O | O | O | L | — |
| `fechamento` | Fechamento do período | `/objetivos` (painel de fechamento) | sim | L | O | O | — | O | — |
| `avaliacao.grade` | Avaliação › Grade | `/avaliacao` | sim | L | — | O | — | O | — |
| `analise.matriz` | Avaliação › Mapa de calor | `/avaliacao` (aba) | sim | L | — | — | — | O | — |
| `analise.cobertura` | Avaliação › Cobertura | `/avaliacao` (aba) | não | D | — | — | — | L | — |
| `anexos` | Anexos | `/turmas/:turmaId/anexos` e anexos de objetivo e de aula | sim | L | L | — | L | O | — |
| `quadro_medias` | Quadro de médias | `/turmas/:turmaId/quadro` | sim | L | — | — | — | O | — |
| `quadro_medias.ajuste` | Quadro de médias › Ajuste da nota final | `/turmas/:turmaId/quadro` (diálogo) | sim | — | O 🔧 | O 🔧 | O 🔧 | — | — |
| `boletim` | Boletim | `/turmas/:turmaId/alunos/:alunoId/boletim` | sim | L | — | — | — | O | O |
| `contraturno.atividades` | Contraturno › Atividades | `/contraturno/atividades` | sim | L | L | L | L | O | — |
| `contraturno.presenca` | Contraturno › Presença | `/contraturno/atividades/:id/encontros` | sim | L | — | L | — | O | — |
| `contraturno.matriculas` | Contraturno › Matrículas | `/contraturno/matriculas` | sim | L | L | — | L | O | — |

Notas da tabela:
- A exclusão de `chamada.dia` é a remoção de **aula extra**.
- Telas reservadas, que **não** aparecem na matriz:
  - `sistema`: registros do motor e da linha de comando;
  - `legado`: registros anteriores ao M7b.
- `/amostra-estados` não usa a API e fica fora do catálogo.
- **O M8 e o M9 acrescentam as suas telas** neste catálogo, no contrato de cada um. Exemplos: `admin.perfil_avaliacao`, com alteração obrigatória; e a tela do ajuste da nota final (D-43), com alteração obrigatória.

### 4.2 Rotas da API → (tela, tipo)

Cada rota de `/api/v1` tem um **tipo de captura**:

| Tipo | Ação registrada | Quem grava | Caminho |
| --- | --- | --- | --- |
| `leitura` | `acesso`, se a célula estiver ligada e a resposta for 2xx | middleware `capturarAcesso` | F |
| `leitura_obrigatoria` | `acesso`, sempre | o serviço, antes de devolver os dados | S |
| `escrita` | `cadastro`, `alteracao` ou `exclusao`, conforme o que o serviço fez | o serviço, na transação, com a tela vinda da origem | T |
| `exportacao` | `exportacao` | o serviço, antes do primeiro byte | S |
| `impressao` | `impressao` | `POST /auditoria/impressao` | S ou F |
| `entrada` | `acesso` da tela `sessao`, com o usuário que acabou de entrar | middleware, depois do handler | F |
| `ignorar` | nada | — | — |

O **objeto** diz qual parâmetro preenche `entidade`, `entidade_id` e `alunos_ids` no registro de acesso. Nas escritas, o serviço preenche o objeto.

**Sessão e conta**

| Método e rota | Tela | Tipo | Objeto |
| --- | --- | --- | --- |
| `POST /sessao` | `sessao` | `entrada` | `usuario` = quem entrou |
| `POST /senha/recuperacao` | `sessao` | `ignorar` (sem sessão; o pedido não muda dado auditável) | — |
| `POST /senha/redefinicao` | `sessao` | `escrita` | — |
| `GET /eu` | `sessao` | `ignorar` (lido em toda página; só os dados do próprio usuário) | — |
| `DELETE /sessao` | `sessao` | `ignorar` | — |
| `POST /senha/troca` | `sessao` | `escrita` | — |

**Administração e cadastro escolar**

| Método e rota | Tela | Tipo | Objeto |
| --- | --- | --- | --- |
| `GET /escola` | `admin.escola` | `leitura` | — |
| `PUT /escola` | `admin.escola` | `escrita` | — |
| `GET /disciplinas` | `admin.disciplinas` | `leitura` | — |
| `POST /disciplinas`, `PATCH /disciplinas/{id}` | `admin.disciplinas` | `escrita` | — |
| `GET /usuarios` | `admin.usuarios` | `leitura` | — |
| `POST /usuarios`, `PATCH /usuarios/{id}`, `POST /usuarios/{id}/senha-temporaria` | `admin.usuarios` | `escrita` | — |
| `GET /anos-letivos` | `admin.anos_letivos` | `leitura` | — |
| `GET /modelos-perfil-avaliacao` 🔧 | `admin.anos_letivos` | `leitura` | — |
| `GET /anos-letivos/{id}/perfil-avaliacao` 🔧 | `admin.perfil_avaliacao` | `leitura` | `{id}` → `ano_letivo` |
| `PUT /anos-letivos/{id}/perfil-avaliacao` 🔧 | `admin.perfil_avaliacao` | `escrita` (mínimo) | — |
| `POST /anos-letivos`, `PUT /anos-letivos/{id}` | `admin.anos_letivos` | `escrita` (mínimo 🔧: grava `perfil_avaliacao`) | — |
| `GET /turmas` | `admin.turmas` | `leitura` | — |
| `GET /turmas/{id}` | `admin.turmas` | `leitura` | `{id}` → `turma` |
| `POST /turmas`, `PATCH /turmas/{id}`, `PUT /turmas/{id}/disciplinas` | `admin.turmas` | `escrita` | — |
| `GET /configuracao/smtp` | `admin.email` | `leitura` | — |
| `PUT /configuracao/smtp` | `admin.email` | `escrita` | — |
| `GET /turmas/{id}/alunos` | `alunos` | `leitura` | `{id}` → `turma` |
| `POST /turmas/{id}/alunos`, `POST /turmas/{id}/alunos/renumerar` | `alunos` | `escrita` | — |
| `PATCH /alunos/{id}`, `DELETE /alunos/{id}`, `POST /alunos/{id}/reativar` | `alunos` | `escrita` | — |
| `GET /alunos/{id}/responsaveis` | `alunos` | `leitura` | `{id}` → `aluno` e `alunos_ids` |
| `POST /alunos/{id}/responsaveis`, `PATCH /alunos/{id}/responsaveis/{responsavelId}`, `DELETE /alunos/{id}/responsaveis/{responsavelId}` | `alunos` | `escrita` | — |
| `GET /turmas/{id}/dias-letivos` | `calendario` | `leitura` | `{id}` → `turma` |
| `POST /turmas/{id}/dias-letivos`, `PATCH /dias-letivos/{id}`, `DELETE /dias-letivos/{id}` | `calendario` | `escrita` | — |

**Diário**

| Método e rota | Tela | Tipo | Objeto |
| --- | --- | --- | --- |
| `GET /turmas/{id}/chamada` | `chamada.grade` | `leitura` | `{id}` → `turma` |
| `GET /turmas/{id}/chamada/{data}` | `chamada.dia` | `leitura` | `{id}` → `turma` |
| `PUT /turmas/{id}/chamada/{data}` | `chamada.dia` | `escrita` (mínimo) | — |
| `POST /turmas/{id}/chamada/{data}/aulas-extras`, `DELETE /turmas/{id}/chamada/{data}/aulas/{ordem}` | `chamada.dia` | `escrita` (mínimo) | — |
| `GET /turmas/{id}/conteudos` | `conteudo` | `leitura` | `{id}` → `turma` |
| `PUT /turmas/{id}/conteudos/{data}` | `conteudo` | `escrita` | — |
| `GET /turmas/{id}/grade-horaria` | `grade_horaria` | `leitura` | `{id}` → `turma` |
| `PUT /turmas/{id}/grade-horaria` | `grade_horaria` | `escrita` | — |
| `GET /painel/pendencias` | `painel` | `leitura` | — |

**Objetivos, avaliação e fechamento**

| Método e rota | Tela | Tipo | Objeto |
| --- | --- | --- | --- |
| `GET /turmas/{id}/objetivos` | `objetivos` | `leitura` | `{id}` → `turma` |
| `POST /turmas/{id}/objetivos`, `PATCH /objetivos/{id}`, `DELETE /objetivos/{id}` | `objetivos` | `escrita` (mínimo) | — |
| `GET /catalogo-objetivos` | `objetivos` | `leitura` | — |
| `GET /turmas/{id}/avaliacoes` | `avaliacao.grade` | `leitura` | `{id}` → `turma` |
| `PUT /avaliacoes` | `avaliacao.grade` | `escrita` (mínimo) | — |
| `GET /turmas/{id}/fechamento` | `fechamento` | `leitura` | `{id}` → `turma` |
| `POST /turmas/{id}/fechamento`, `DELETE /turmas/{id}/fechamento/{fechamentoId}` | `fechamento` | `escrita` (mínimo) | — |

**Anexos**

| Método e rota | Tela | Tipo | Objeto |
| --- | --- | --- | --- |
| `GET /objetivos/{id}/anexos` | `anexos` | `leitura` | `{id}` → `objetivo_turma` |
| `GET /turmas/{id}/anexos` | `anexos` | `leitura` | `{id}` → `turma` |
| `GET /turmas/{turmaId}/conteudos/{data}/aulas/{ordem}/anexos` | `anexos` | `leitura` | `{turmaId}` → `turma` |
| `GET /anexos/{id}/conteudo`, `GET /anexos/{id}/miniatura` | `anexos` | `leitura` | `{id}` → `anexo` |
| `POST /objetivos/{id}/anexos`, `POST /turmas/{id}/anexos`, `POST /turmas/{turmaId}/conteudos/{data}/aulas/{ordem}/anexos`, `DELETE /anexos/{id}` | `anexos` | `escrita` | — |

**Médias, boletim e análise**

| Método e rota | Tela | Tipo | Objeto |
| --- | --- | --- | --- |
| `GET /turmas/{id}/medias` | `quadro_medias` | `leitura` | `{id}` → `turma` |
| `GET /turmas/{id}/alunos/{alunoId}/boletim` | `boletim` | `leitura` | `{alunoId}` → `aluno` e `alunos_ids` |
| `GET /turmas/{id}/alunos/{alunoId}/boletim.html` | `boletim` | `exportacao` (mínimo) | `{alunoId}` → `aluno` e `alunos_ids` |
| `GET /turmas/{id}/alertas` | `painel` | `leitura` | `{id}` → `turma` |
| `GET /analise/matriz` | `analise.matriz` | `leitura` | consulta `turmaId` → `turma` |
| `GET /analise/cobertura` | `analise.cobertura` | `leitura` | consulta `turmaId` → `turma` |

**Painel de performance**

| Método e rota | Tela | Tipo | Objeto |
| --- | --- | --- | --- |
| `GET /painel/turmas`, `/painel/periodos`, `/painel/medias-disciplina`, `/painel/evolucao-periodos`, `/painel/situacao-alunos`, `/painel/frequencia-cobertura`, `/painel/frequencia-resumo`, `/painel/objetivos-resumo`, `/painel/alunos-resumo` | `painel.performance` | `leitura` | — |

**Contraturno**

| Método e rota | Tela | Tipo | Objeto |
| --- | --- | --- | --- |
| `GET /contraturno/atividades`, `GET /contraturno/atividades/{id}`, `GET /contraturno/atividades/{id}/participantes` | `contraturno.atividades` | `leitura` | `{id}` → `contraturno_atividade` |
| `POST /contraturno/atividades`, `DELETE /contraturno/atividades/{id}`, `PATCH /contraturno/atividades/{id}/reativar`, `DELETE /contraturno/atividades/{id}/permanente` | `contraturno.atividades` | `escrita` | — |
| `GET /contraturno/atividades/{id}/encontros`, `GET /contraturno/atividades/{id}/encontros/{encontroId}` | `contraturno.presenca` | `leitura` | `{id}` → `contraturno_atividade` |
| `PUT /contraturno/atividades/{id}/encontros/{data}/presencas` | `contraturno.presenca` | `escrita` | — |
| `GET /contraturno/matriculas` | `contraturno.matriculas` | `leitura` | — |
| `POST /contraturno/matriculas`, `DELETE /contraturno/matriculas/{id}`, `POST /contraturno/inscricoes`, `DELETE /contraturno/inscricoes/{id}` | `contraturno.matriculas` | `escrita` | — |

**Auditoria (rotas novas, [seção 8](#8-api))**

| Método e rota | Tela | Tipo | Objeto |
| --- | --- | --- | --- |
| `GET /auditoria`, `GET /auditoria/{id}` | `auditoria.consulta` | `leitura_obrigatoria` | `{id}` → `auditoria` |
| `GET /auditoria/exportacao` | `auditoria.consulta` | `exportacao` (mínimo) | — |
| `GET /auditoria/verificacao` | `auditoria.verificacao` | `leitura_obrigatoria` | — |
| `GET /auditoria/configuracao` | `admin.auditoria` | `leitura_obrigatoria` | — |
| `PUT /auditoria/configuracao` | `admin.auditoria` | `escrita` (mínimo) | — |
| `POST /auditoria/impressao` | tela informada no corpo | `impressao` | do corpo |

`GET /saude` está fora de `/api/v1` e fora do catálogo. Os arquivos estáticos do frontend também não são auditados.

### 4.3 Mínimo obrigatório

O mínimo da ADR-0018, item 3, é verificado em **duas camadas** independentes:

1. **Por entidade, no motor** (`minimo.go`). Este é o que garante o mínimo. Um registro de `cadastro`, `alteracao` ou `exclusao` é obrigatório quando a `entidade` está nesta lista, **qualquer que seja a tela**:

   | Item da ADR-0018 | Entidades (nome gravado hoje) |
   | --- | --- |
   | Chamada | `chamada` (marcação) e `aula` (aula extra) 🔧 |
   | Avaliação | `avaliacao` |
   | Objetivo | `objetivo_turma` |
   | Fechamento e reabertura | `fechamento` |
   | Perfil de avaliação e ajustes por série (ADR-0017) | `escola` (parâmetros de cálculo de hoje, ADR-0009) 🔧; `perfil_avaliacao` e `perfil_avaliacao_serie`, entregues no M8 |
   | Ajuste da nota final (D-43) | `nota_final_ajuste`, entregue no **M8** (antes previsto para o M9) |
   | Configuração da auditoria | `auditoria_configuracao`, `auditoria_parametros` |

   Também é obrigatório:
   - todo registro de `exportacao` ou `impressao` cuja tela tem **dados de aluno**, ou que leva `alunos_ids`;
   - todo `acesso` às telas `admin.auditoria`, `auditoria.consulta` e `auditoria.verificacao`.

   O M8 e o M9 acrescentam os nomes de entidade definitivos nesta lista, nos seus contratos. O M8 entregou `perfil_avaliacao`, `perfil_avaliacao_serie` e `nota_final_ajuste`, com as telas novas do [catálogo do M8, 9.2](m8-perfil-de-avaliacao.md#92-catálogo-de-telas-acréscimos-à-tabela-41-do-m7b). A lista já reserva os nomes acima.
2. **Por célula, no catálogo.** Uma célula `(tela, ação)` é marcada **O** quando qualquer registro que ela produz cai no item 1. Essa marca serve à matriz: trava a célula e mostra o motivo. Também serve ao `PUT`, que recusa o desligamento.

O teste `TestCelulasObrigatoriasCobremEntidades` confere a coerência: toda célula de escrita cujas rotas gravam uma entidade obrigatória está marcada **O**.

Quando uma tela grava entidades obrigatórias e não obrigatórias, a célula fica configurável e a matriz mostra a nota "objetivos criados aqui são sempre registrados". É o caso de `conteudo × cadastro`, que também cria objetivos (D-37).

**O motivo exibido na matriz** vem do catálogo, em linguagem de escola. Exemplos:
- "A chamada é registro oficial: toda mudança fica registrada (regra da escola, não pode ser desligada)."
- "Imprimir ou exportar dados de aluno sempre fica registrado (LGPD)."
- "Quem abre ou muda a auditoria fica sempre registrado."

### 4.4 Como uma rota nova entra no catálogo

1. A rota é declarada no roteador `chi`, como hoje.
2. Na mesma entrega, ela ganha uma entrada em `internal/transporte/api/catalogo_auditoria.go`:
   ```go
   "GET /api/v1/turmas/{id}/medias": {Tela: "quadro_medias", Tipo: TipoLeitura, Objeto: Objeto{Entidade: "turma", Param: "id"}},
   ```
3. Se for uma tela nova, ela entra em `internal/servico/auditoria/telas.go`, com código, rótulo, grupo, ações disponíveis, dados de aluno, padrões, células obrigatórias e motivo. Se a tela tiver rota no frontend, ela entra também em `web/src/auditoria/telas.json`, que é o mapa rota do frontend → tela, usado só pela impressão.
4. O contrato do marco lista a tela e as rotas no seu catálogo, como esta seção faz.

**Testes que travam o esquecimento:**

- **`TestTodaRotaTemTelaEAcao`** monta o roteador real (`NovoRoteador`) e percorre todas as rotas com `chi.Walk`. Para cada par `MÉTODO padrão` sob `/api/v1`:
  - exige uma entrada no catálogo, inclusive as do tipo `ignorar`, que são explícitas;
  - exige que a tela da entrada exista em `telas.go`;
  - exige que a ação implícita esteja entre as disponíveis da tela.

  Uma rota sem entrada **faz o teste falhar** com a mensagem `rota sem tela de auditoria: POST /api/v1/… (inclua em catalogo_auditoria.go)`.
- **`TestRotaSemMapeamentoFalha`** é o teste do teste. Ele chama a função `conferirCatalogo(roteador, catalogo)` com um roteador de mentira que tem uma rota a mais, e exige o erro que nomeia essa rota.
- **`TestCatalogoSemRotaMorta`**: toda entrada do catálogo corresponde a uma rota existente.
- **`TestTelasDoFrontendExistem`**: lê `web/src/auditoria/telas.json` e exige que cada código exista em `telas.go`.

Em execução, uma rota sem entrada (que só ocorreria se o teste fosse ignorado) é registrada com a tela `sistema` e gera um erro no log. A requisição não é recusada.

---

## 5. Captura

### 5.1 Origem do registro

- `dominio.Ator` ganha os campos `Tela`, `Dispositivo` e `Navegador`, ao lado de `IP`.
- A função `ator(r)` do transporte os preenche a partir do contexto da requisição.
- O serviço recebe a origem como dado de domínio e **não conhece HTTP**.
- Chamadas fora de HTTP (linha de comando, rotinas, extrator do M6) usam a tela `sistema`, sem dispositivo.

Cadeia de middlewares em `/api/v1` (o que muda em relação a hoje está em **negrito**):

```
ClientIPFrom* → Recoverer → registrarAcesso (log) → cabecalhosSeguranca → NoCache
  → **dispositivo**                         (lê ou emite o cookie, seção 6)
  → [grupo sem sessão]  limitarPorIP → **origemAuditoria** → handler
  → [grupo com sessão]  exigirSessao → exigirCSRF → [exigirSenhaTrocada] → **origemAuditoria** → handler
```

`origemAuditoria` fica no grupo **interno** do `chi`. Ali, o middleware roda depois do casamento da rota, e `chi.RouteContext(ctx).RoutePattern()` já está disponível. Ele faz duas coisas:
1. **Antes** do handler: procura `MÉTODO padrão` no catálogo e põe no contexto a tela e o tipo, além do dispositivo, do navegador e do IP.
2. **Depois** do handler, para `leitura` e `entrada`: se a resposta foi 2xx, monta o registro de acesso, consulta a política em memória e chama `Motor.Enfileirar`, que não bloqueia ([5.5](#55-fila-em-lote)).
   - Na `entrada`, o handler `entrar` informa o usuário que acabou de entrar pelo mesmo ponteiro de contexto que o log já usa.

### 5.2 Middleware de acesso: o que entra no registro

| Campo | Valor no acesso |
| --- | --- |
| `tela` | Do catálogo |
| `acao` | `acesso` |
| `entidade`, `entidade_id` | Do parâmetro indicado no catálogo. UUID malformado deixa o campo nulo, e a rota já responde 404 |
| `alunos_ids` | `[alunoId]` quando o objeto é um aluno |
| `valor_novo` | `null`. Os parâmetros de consulta não são gravados (minimização) |

Respostas 4xx e 5xx **não** geram acesso. A tentativa negada fica fora do escopo e está na [pergunta 6](#17-perguntas-ao-responsável).

### 5.3 Gravação transacional (caminho T)

- Os serviços continuam chamando `RegistrarAuditoria(ctx, reg)` dentro da transação, como hoje (ADR-0005, item 5).
- O adaptador de `internal/aplicacao` passa a decorar essa chamada com `Motor.Preparar`, que faz cinco coisas:
  1. decide se grava: grava se for obrigatório ([4.3](#43-mínimo-obrigatório)) ou se a célula `(ator.Tela, acao)` estiver ligada;
  2. gera o `id` (v7) e `ocorrido_em`;
  3. define a `cadeia`;
  4. completa a origem;
  5. calcula o `mac_origem`.
- **O serviço não decide a política, e o repositório só insere.** O helper `auditar` de cada pacote passa a copiar a origem do ator e, quando conhece, os `alunos_ids`. Por exemplo, a chamada informa o aluno da marcação, e a avaliação informa os alunos alterados no lote.
- Se a inserção falhar, a transação é desfeita, e a mudança não acontece (regras 7 e 9). **Nenhum chamador ignora o erro**: o contraturno hoje ignora, e isso é corrigido aqui ([seção 15](#15-defeitos-anteriores-corrigidos-neste-marco)).

### 5.4 Gravação síncrona sem transação de negócio (caminho S)

| Caso | Momento | Se falhar |
| --- | --- | --- |
| `GET …/boletim.html` (exportação) | Depois de montar o boletim e **antes** de escrever o cabeçalho da resposta | 500 `ERRO_INTERNO`, sem arquivo. Hoje a falha só vai para o log ([seção 15](#15-defeitos-anteriores-corrigidos-neste-marco)) |
| `GET /auditoria/exportacao` | Depois de contar as linhas e antes do primeiro byte | 500, sem arquivo |
| `GET /auditoria`, `/auditoria/{id}`, `/auditoria/verificacao`, `/auditoria/configuracao` | No serviço, antes de ler os dados pedidos | 500, sem dados |
| `POST /auditoria/impressao` obrigatória | Antes de responder 204 | 500 |
| `corte` e `descarte` | Na transação da retenção ou da fila | A retenção é desfeita, ou a fila tenta de novo |

Um acesso obrigatório registra a **tentativa autorizada**. Se a consulta falhar depois da gravação, o registro de acesso permanece.

### 5.5 Fila em lote

| Parâmetro | Valor 🔧 | Justificativa |
| --- | --- | --- |
| Estrutura | Canal Go com buffer, um único gravador em segundo plano | Simples; uma instância por escola (ADR-0008) |
| Capacidade | **10.000** registros | Cerca de 10 MB no pior caso; equivale a minutos de pico numa escola |
| Lote | Até **500** registros, ou a cada **2 s**, o que vier primeiro | Poucas escritas por minuto; o atraso visível na consulta fica abaixo de 2 s |
| Gravação | `COPY` (`pgx.CopyFrom`) na tabela-mãe, que distribui pelas partições | Uma ida ao banco por lote |
| Envio pela requisição | `select` com `default`: **nunca bloqueia** | Mantém a meta de 2 ms |
| Falha do banco | O lote fica num buffer de nova tentativa, com espera exponencial de 1 s a 30 s. Enquanto isso, o canal continua recebendo | Uma queda breve do banco não perde registros |

**Quando a fila enche:**
- **Mínimo obrigatório:** nunca está na fila (seção 2), então não há o que perder.
- **Capturas configuráveis:** o registro novo é **descartado e contado** 🔧. Quando a fila volta a ter espaço, o gravador insere de forma síncrona, na cadeia `permanente`, um registro com:
  - `tela = 'sistema'` e `acao = 'descarte'`;
  - `valor_novo = {"quantidade": n, "primeiroEm": t1, "ultimoEm": t2}`.

  O servidor também grava um alerta no log.

  **Justificativa:** bloquear a requisição do professor por causa de uma captura opcional fere a meta de eficiência e transforma a auditoria num ponto de indisponibilidade. Descartar em silêncio fere a confiança. O registro de descarte deixa a **lacuna visível e íntegra** na própria cadeia, e a tela de integridade mostra o total descartado desde a partida.

### 5.6 Esvaziamento na parada

Ordem em `cmd/servidor` (`servir`), ao receber `SIGTERM` ou `Interrupt`:

1. `srv.Shutdown(ctx)`, como hoje: para de aceitar conexões e espera os handlers em andamento.
2. `motor.Encerrar(ctx)`:
   - fecha o canal;
   - grava tudo o que restou, em lotes;
   - grava o registro de `descarte` pendente, se houver;
   - executa uma última passada do selador.
3. `banco.Fechar()`.

O prazo total de desligamento passa de 15 s para **25 s** 🔧: 12 s para o HTTP (`srv.Shutdown`), 5 s para a fila (`Motor.Encerrar`, que pode passar até 5 s do prazo recebido), 3 s para a última passada do selador (`Selador.UltimaPassada`) e o resto de folga: 12 + 5 + 5 + 3 = 25 s no pior caso. O compose de produção precisa de `stop_grace_period: 30s`. Se o banco não responder dentro do prazo, o log registra quantos registros configuráveis foram perdidos, sem conteúdo. O mínimo não é afetado, porque não passa pela fila.

### 5.7 Impressão avisada pelo navegador

A impressão acontece no navegador (Ctrl+P ou o menu de impressão), sem passar pelo servidor.

- O `LayoutAutenticado` escuta o evento `beforeprint` e envia `POST /auditoria/impressao` com:
  - a tela, obtida de `web/src/auditoria/telas.json` pela rota atual;
  - o objeto: `turmaId` do seletor de contexto e `alunoId` dos parâmetros da rota.
- Os disparos repetidos em menos de 10 s na mesma página são agrupados.
- O limite de 30 avisos por minuto por usuário é cobrado **antes** da deduplicação. Acima dele, a impressão obrigatória não é gravada (resposta 429), e a tela mostra a faixa de que a impressão NÃO foi registrada.
- O servidor confere o vínculo do ator com o objeto antes de gravar ([8.6](#86-post-auditoriaimpressao)). Isso impede que alguém forje registros de impressão sobre alunos fora do seu alcance.

O botão "Imprimir / Baixar PDF" do boletim já é uma **exportação** registrada no servidor (`boletim.html`) e não envia aviso de impressão.

---

## 6. Identificador do dispositivo

| Item | Definição 🔧 |
| --- | --- |
| Nome do cookie | `alcance_dispositivo` |
| Valor | `<uuid v4>.<assinatura>`, em que a assinatura é `base64url(HMAC-SHA256(segredo, "alcance/dispositivo/v1" ‖ uuid))[:16]` |
| Atributos | `HttpOnly`; `Secure` quando `ALCANCE_COOKIE_SEGURO=true`; `SameSite=Strict`; `Path=/api`; `Max-Age=34560000` (400 dias, o máximo aceito pelos navegadores) |
| Quando é gerado | Na primeira requisição a `/api/v1` sem cookie válido, inclusive `POST /sessao`, de modo que a entrada já tem dispositivo |
| Renovação | Reemitido com o mesmo valor a cada `POST /sessao` bem-sucedido, o que estende o prazo |
| Cookie inválido | Assinatura que não confere ou formato errado: é tratado como ausente, e um novo identificador é emitido. Não há erro para o usuário |
| Gravado no registro | Só o UUID (coluna `dispositivo`) |

A **assinatura** impede que alguém escolha um identificador arbitrário pela ferramenta do navegador, como o de outra máquina. Ela não impede que o cookie seja copiado com acesso físico à máquina.

O cookie é persistente e, por isso, diferente do cookie de sessão (ADR-0010, item 5). Isso é intencional: ele identifica a **máquina**, e não a pessoa. Num tablet compartilhado, ele continua o mesmo entre usuários diferentes, e é isso que se quer registrar.

A limitação da ADR-0018, item 5, aparece na tela de auditoria como texto fixo: "O dispositivo é reconhecido por um cookie do navegador. Se os cookies forem apagados, ou se outro navegador for usado, a mesma máquina aparece como um dispositivo novo."

Na LGPD, o cookie é estritamente necessário à segurança do serviço e não exige consentimento. Isso é registrado em [segurança e LGPD](../seguranca-e-lgpd.md).

---

## 7. Cadeia de integridade

### 7.1 Conteúdo canônico

Notação: `‖` é concatenação de bytes, e `campo(b) = uint32_big_endian(len(b)) ‖ b`. O prefixo de tamanho elimina a ambiguidade entre campos.

**Assinatura de origem**, calculada na gravação por `Motor.Preparar`:

```
mac_origem = HMAC-SHA256(segredo,
    "alcance/auditoria/origem/v1"
    ‖ campo(id) ‖ campo(cadeia) ‖ campo(ocorrido_em) ‖ campo(usuario_id)
    ‖ campo(dispositivo) ‖ campo(ip) ‖ campo(navegador) ‖ campo(tela) ‖ campo(acao)
    ‖ campo(entidade) ‖ campo(entidade_id) ‖ campo(alunos_ids)
    ‖ campo(valor_anterior) ‖ campo(valor_novo))
```

**Chave da cadeia**, calculada pelo selador:

```
chave(n) = HMAC-SHA256(segredo,
    "alcance/auditoria/cadeia/v1"
    ‖ campo(cadeia) ‖ campo(sequencia em decimal) ‖ campo(mac_origem) ‖ campo(chave(n-1)))
chave(0) = 32 bytes zero   -- antecessora da gênese
```

**Serialização de cada campo** (UTF-8):

| Campo | Forma canônica |
| --- | --- |
| UUID (`id`, `usuario_id`, `dispositivo`, `entidade_id`) | 36 caracteres minúsculos com hífens; nulo = vazio |
| `ocorrido_em` | `AAAA-MM-DDTHH:MM:SS.ffffffZ`, em UTC, com 6 casas |
| `ip` | `netip.Addr.Unmap().WithZone("").String()`; nulo = vazio. A zona IPv6 (`fe80::1%eth0`) é descartada, porque o `inet` do PostgreSQL não a guarda |
| `navegador`, `tela`, `acao`, `entidade`, `cadeia` | Texto exato; nulo = vazio |
| `alunos_ids` | UUIDs ordenados de forma crescente e unidos por vírgula; nulo ou vazio = vazio |
| `valor_anterior`, `valor_novo` | **JSON canônico**, abaixo; **nulo ou JSON `null` = campo vazio** (SQL NULL e JSON null são a mesma coisa, inclusive nil com tipo, como `(*T)(nil)` ou `json.RawMessage(nil)`) |

**JSON canônico** 🔧. O `jsonb` reordena chaves e remove espaços, então o texto gravado pela aplicação não é o texto lido do banco. Os dois lados aplicam a mesma normalização:
1. `json.Unmarshal` num `any` (números como `float64`);
2. reserialização com chaves de objeto ordenadas por byte, sem espaços, números no formato mais curto de `float64` (como na RFC 8785) e strings com o escape mínimo.

Na gravação, o valor do serviço passa por `json.Marshal` e depois pelas duas etapas. Na verificação, o `jsonb` lido passa pelas mesmas duas etapas. `TestCanonicoJSONBIdempotente` garante que os dois caminhos coincidem: o teste grava e lê de volta valores com decimais, Unicode, aninhamento e listas.

**Limite dos números** 🔧. Números em `valor_*` são canonicalizados por `float64`. Valores que não sobrevivem à ida e volta (inteiros acima de 2^53 ou com mais de 15 dígitos significativos) não têm garantia de detecção de troca. Os valores de domínio do Alcance (notas com uma casa, contagens pequenas e ids como texto) ficam dentro do limite.

**Vetores fixos** (`TestVetoresDoCanonico`): três registros com segredo conhecido e `mac_origem` e `chave` esperados em hexadecimal. O vetor 2 é sintético (sequência 2 da cadeia `acesso`, com a chave da `permanente` como antecessora). Os vetores congelam o formato `v1`. Mudar o formato exige `v2`, mantendo a verificação do `v1`.

### 7.2 Selador único

- Uma goroutine (`auditoria.Selador`) roda **a cada 1 s** e também quando a fila termina de gravar um lote.
- **Exclusão mútua:** a passada começa com `pg_try_advisory_xact_lock(<constante do selador>, hashtext(current_schema()))`. Se outra conexão tiver a trava (por exemplo, um segundo processo iniciado por engano), a passada é pulada. Isso garante um único selador, mesmo fora da premissa da ADR-0008.
  - 🔧 **A segunda chave é o hash do esquema corrente.** A trava consultiva vale para o banco inteiro, não para o esquema. Em produção há um só esquema, então a chave não muda nada; nos testes de integração, que criam um esquema por teste, ela impede que testes paralelos disputem a mesma trava.
  - O corte por retenção ([7.5](#75-corte-por-retenção)) usa a mesma trava. A manutenção de partições usa uma trava própria, bloqueante, da mesma forma por esquema.

Passada, por cadeia, numa transação:

1. Ler `auditoria_cadeia` com `FOR UPDATE`. Se a linha não existir, fazer o selamento da gênese ([3.4](#34-migração-dos-registros-existentes-e-gênese)).
2. Selecionar até **1.000** registros sem selo, nesta ordem: **primeiro a gênese da cadeia, se estiver sem selo; depois os demais por `(ocorrido_em, id)`**. Isso mantém a gênese como sequência 1 (3.4) e coloca os legados logo depois dela, em ordem cronológica. O índice parcial `ix_auditoria_pendente` cobre só os registros sem selo, então a ordenação é barata.
3. Para cada um, em ordem: `sequencia = ultima + 1`, calcular a `chave` e fazer o `UPDATE` da selagem única ([3.7](#37-gatilhos-e-privilégios)).
4. Atualizar `auditoria_cadeia` e confirmar.

**Ordem:** a sequência reflete a **ordem de selagem**, e não a de `ocorrido_em`. Um registro inserido depois, com `ocorrido_em` anterior ao de registros já selados (transação longa, fila atrasada ou relógio), é selado na primeira passada em que for visível e recebe `última_sequência + 1`. Ele nunca fica sem selo e nunca é inserido no meio da cadeia. A verificação lê por `sequencia`. A consulta continua ordenada por `ocorrido_em`.

**Ancoragem fora do banco** 🔧. A cada hora, e na parada, o selador grava no log do servidor, que fica fora do banco, a cabeça de cada cadeia: `cadeia`, `sequencia` e os primeiros 16 caracteres hexadecimais da `chave`. A tela de integridade mostra a mesma cabeça para a escola anotar, se quiser. É o que permite perceber a **remoção da cauda** feita por quem também altera `auditoria_cadeia` ([seção 14](#14-riscos)).

### 7.3 O segredo `ALCANCE_AUDITORIA_SEGREDO`

| Item | Definição 🔧 |
| --- | --- |
| Formato | Base64 padrão de **no mínimo 32 bytes** aleatórios. Exemplo de geração: `openssl rand -base64 32`, ou `[Convert]::ToBase64String((1..32 \| % {Get-Random -Max 256}) -as [byte[]])` no PowerShell |
| Onde | Variável de ambiente do servidor e da linha de comando. **Nunca** no banco, nunca no repositório e nunca no log |
| Fora do desenvolvimento (`homologacao`, `producao`) | **Obrigatória.** Ausente, inválida ou com menos de 32 bytes: `config.Ler()` falha com "ALCANCE_AUDITORIA_SEGREDO é obrigatória fora do desenvolvimento (base64 de pelo menos 32 bytes)", e o binário não inicia |
| No desenvolvimento, sem a variável | Usa um segredo fixo e público (`alcance-desenvolvimento-inseguro`), registra um aviso no log na partida, e a verificação responde `segredoDeDesenvolvimento: true`. A tela mostra o aviso |
| Segredo diferente do que selou a cadeia | Na partida, o servidor compara `id_segredo` com `auditoria_cadeia.id_segredo`. Se forem diferentes, fora do desenvolvimento **recusa iniciar**, com a mensagem "o segredo da auditoria não é o mesmo que selou a trilha; restaure o segredo correto". No desenvolvimento, só avisa |
| Cópia de segurança | O segredo é guardado junto com o procedimento de backup (ADR-0018, consequências). Sem ele, os registros antigos deixam de ser verificáveis. O texto vai para [segurança e LGPD](../seguranca-e-lgpd.md#backup) |

**Selar com outro segredo é recusado também no desenvolvimento** 🔧. A conferência do `id_segredo` (e a da cabeça ausente com registros já selados) acontece **dentro** de `SelarPendentes`, sob a trava consultiva e na mesma transação da selagem, e não antes dela. O repositório devolve `dominio.ErrSegredoDiferente` ou `dominio.ErrCabecaAusente`, e nada é selado. A diferença entre desenvolvimento e produção fica só na partida do servidor: fora do desenvolvimento ela recusa iniciar; no desenvolvimento ela avisa, mas o selador continua recusando selar a cadeia com o segredo errado.

`internal/config` ganha `AuditoriaSegredo []byte`. O valor só é passado para `auditoria.NovoMotor` e para o cookie de dispositivo.

### 7.4 Verificação

**Algoritmo**, por cadeia, primeiro a `permanente`, porque ela autentica os cortes da `acesso`:

1. Ler os registros **selados** em ordem de `sequencia`, por cursor e em blocos de 5.000, sem carregar tudo na memória.
2. Para cada registro, com `esperada = anterior + 1` e `chave_ant` = chave do anterior válido:
   - `sequencia < esperada` → `SEQUENCIA_DUPLICADA`;
   - `sequencia > esperada` → procurar, nos cortes já validados, uma faixa `[esperada, sequencia-1]`:
     - se encontrar, `chave_ant = faixa.chaveFinal` e o caminho segue;
     - se não encontrar, `SEQUENCIA_AUSENTE`;
   - recalcular `mac_origem` a partir do conteúdo:
     - se for diferente do gravado, `CONTEUDO_ALTERADO`;
     - se o `mac_origem` for nulo fora da gênese ou do legado, `ORIGEM_AUSENTE`;
   - recalcular `chave` com `chave_ant`: se for diferente da gravada, `ELO_QUEBRADO`.
3. **Ao encontrar uma quebra, a verificação reancora:** `chave_ant` passa a ser a chave **gravada** no registro, e a verificação continua. Assim, ela localiza cada adulteração, em vez de só a primeira, até um máximo de 100 ocorrências listadas.
4. No fim, comparar o último registro com `auditoria_cadeia`. Se a sequência ou a chave forem diferentes, `CABECA_DIVERGENTE`.
5. Informar também:
   - os registros **pendentes de selagem** e o mais antigo deles. Pendente há mais de 5 min é `SELAGEM_ATRASADA` (situação "atenção");
   - registros na partição `padrao`;
   - o total de descartes da fila desde a partida.

**Situação de cada cadeia:** `integra`, `atencao` (sem quebra, mas com selagem atrasada, partição padrão em uso ou segredo de desenvolvimento) ou `quebrada`.

**Ponto de quebra:** a primeira ocorrência. A verificação informa "íntegra da sequência 1 até a `quebra.sequencia − 1`", com o id, a data e o motivo do registro.

**Execução:**
- **Tela:** `GET /auditoria/verificacao` ([8.3](#83-get-auditoriaverificacao)), síncrona, uma verificação de cada vez no processo.
- **Linha de comando:** `servidor auditoria-verificar [--cadeia permanente|acesso] [--json]`. O código de saída é 0 se íntegra, 1 se quebrada e 2 em caso de erro. Serve para rotina agendada e para a perícia com o banco restaurado.

Meta de tempo: 1 milhão de registros em até 30 s numa máquina de desenvolvimento, medida por `BenchmarkVerificacao`. Se for excedida, o próximo passo é a verificação incremental ([seção 13](#13-fora-do-escopo)).

### 7.5 Corte por retenção

A rotina diária (`auditoria.Retencao`), com a trava consultiva do selador, faz:

1. Calcular o limite: primeiro dia do mês UTC corrente − `retencao_acesso_meses`.
2. Listar as partições `auditoria_acesso_AAAA_MM` inteiramente anteriores ao limite.
3. Se houver registro sem selo nelas, adiar para a próxima execução.
4. Numa transação (que começa com `SET LOCAL lock_timeout`; ver a nota abaixo):
   1. Ler as sequências das partições vencidas e agrupá-las em **faixas contíguas** `{de, ate, quantidade, chaveFinal}`, em que `chaveFinal` é a chave do registro `ate`. Em geral, é uma única faixa. Pode haver mais quando um registro de fim de mês foi selado depois de um do mês seguinte.
   2. Inserir de forma síncrona, na cadeia **`permanente`**, o registro:
      - `tela = 'sistema'` e `acao = 'corte'`;
      - `valor_novo = {"cadeia": "acesso", "particoes": [...], "quantidade": n, "faixas": [...], "limite": "AAAA-MM-DD", "retencaoMeses": m}`.
   3. Obter o lock exclusivo das partições vencidas e **contar de novo** os registros sem selo nelas (um registro atrasado pode ter entrado desde a primeira conferência). Se houver algum, adiar.
   4. `ALTER TABLE auditoria_acesso DETACH PARTITION …` e `DROP TABLE …`.
5. Confirmar a transação.

A transação começa com `SET LOCAL lock_timeout` (5 s). Se o `DETACH` ou o `DROP` não obtiverem o lock no prazo, ou se surgirem pendentes, a transação inteira é desfeita, inclusive o registro de corte, e o corte é adiado para a próxima execução, sem erro fatal (o repositório devolve `OcupadoOuAdiado`).

🔧 **O registro de corte é montado por um callback.** O repositório calcula as faixas dentro da transação e chama `montar(InfoCorte)`, que devolve o registro já assinado (`mac_origem`); o repositório o grava e só aceita `cadeia = permanente` com `acao = corte`. Isso substitui o parâmetro `corte dominio.RegistroAuditoria` ilustrado na seção 10, porque o conteúdo do registro (as faixas) só existe depois de lidas as partições, e o `mac_origem` depende dele. A assinatura final é `CortarParticoesAcesso(ctx, limite time.Time, montar func(dominio.InfoCorte) (dominio.RegistroAuditoria, error)) (dominio.ResultadoCorte, error)`.

A verificação da cadeia `acesso` aceita **só** os buracos descritos por faixas de cortes **íntegros** na cadeia `permanente`.
- Uma partição de `acesso` apagada sem corte aparece como `SEQUENCIA_AUSENTE`.
- Uma partição de `permanente` apagada por qualquer meio aparece como `SEQUENCIA_AUSENTE`, porque a `permanente` não admite corte no M7b.

O corte **nunca** atinge a cadeia `permanente`. A retenção dos registros permanentes continua pendente na D-21.

### 7.6 Manutenção de partições

A mesma rotina diária, e também a partida do servidor, faz:
- cria as partições do mês corrente e dos dois seguintes das duas cadeias, se faltarem;
- cria nelas o gatilho de `TRUNCATE`;
- alerta no log quando a partição `padrao` tem registros. Esse alerta também aparece na verificação.

A rotina usa SQL de definição com nomes montados por `format('%I')` a partir de datas calculadas. É a única montagem de SQL do motor, e não envolve entrada de usuário (regra 8).

---

## 8. API

Base: `/api/v1`. O envelope de erro é o de [respostas.go](../api.md): `{"erro": {"codigo", "mensagem", "campos"?}}`.

**Permissões** (ADR-0004; [segurança e LGPD](../seguranca-e-lgpd.md#autorização-a-regra-central)):

| Rota | Administração | Coordenação | Professor | Instrutor | Sem sessão |
| --- | --- | --- | --- | --- | --- |
| `GET /auditoria`, `GET /auditoria/{id}` | 200 | 200 | **404** | **404** | 401 |
| `GET /auditoria/exportacao` | 200 | 200 ([pergunta 2](#17-perguntas-ao-responsável)) | **404** | **404** | 401 |
| `GET /auditoria/verificacao` | 200 | 200 | **404** | **404** | 401 |
| `GET /auditoria/configuracao` | 200 | 200 (leitura) | **404** | **404** | 401 |
| `PUT /auditoria/configuracao` | 200 | **403** `SEM_PERMISSAO` | **404** | **404** | 401 |
| `POST /auditoria/impressao` | 204 | 204 | 204 se o objeto está no alcance, senão **404** | 204 se o objeto está no alcance, senão **404** | 401 |

- A coordenação recebe 403 no `PUT`, e não 404, porque ela **vê** o recurso: segue o padrão da Administração em leitura (contrato M1, seção 4).
- O professor e o instrutor não sabem que o recurso existe, por isso 404 `NAO_ENCONTRADO`.
- O perfil vem da sessão (regra 5).
- As escritas exigem `X-CSRF-Token` (ADR-0010).

### 8.1 `GET /auditoria`

Lista paginada dos registros (ADR-0013).

| Parâmetro | Tipo | Padrão | Regra |
| --- | --- | --- | --- |
| `de`, `ate` | data `AAAA-MM-DD` | os últimos 7 dias, até hoje | `ate ≥ de`; intervalo de no máximo **366 dias** |
| `usuarioId` | UUID | — | — |
| `tela` | código do catálogo, incluindo `sistema` e `legado` | — | Código desconhecido → 400 |
| `acao` | uma das 9 ações | — | Valor desconhecido → 400 |
| `entidade` | texto, até 60 caracteres | — | — |
| `entidadeId` | UUID | — | — |
| `alunoId` | UUID | — | Usa `alunos_ids @> ARRAY[$1]` (índice GIN) **ou** `entidade = 'aluno' AND entidade_id = $1` |
| `dispositivo` | UUID | — | — |
| `pagina`, `tamanhoPagina` | inteiros | 1, 25 | `tamanhoPagina ≤ 100` |

**Resposta 200:**

```json
{
  "itens": [{
    "id": "…", "ocorridoEm": "2026-11-13T14:02:11.123456Z",
    "usuario": { "id": "…", "nome": "Helena Souza" },
    "tela": { "codigo": "chamada.dia", "rotulo": "Chamada do dia" },
    "acao": "alteracao",
    "entidade": "chamada", "entidadeId": "…",
    "quantidadeAlunos": 1,
    "dispositivo": "…", "ip": "10.0.0.15", "navegadorResumo": "Chrome 131 · Android",
    "temEstados": true,
    "selagem": { "selado": true, "cadeia": "permanente", "sequencia": 18234 }
  }],
  "total": 412, "pagina": 1, "tamanhoPagina": 25
}
```

- A ordem é `ocorrido_em DESC, id DESC`.
- `usuario` é nulo nos registros do sistema. Um usuário desativado aparece com o nome e a marca `"ativo": false`.
- O `navegadorResumo` é derivado no serviço por uma regra simples de apresentação (família e sistema). O texto completo fica no detalhe.
- **Efeito:** registra um `acesso` obrigatório com `valor_novo = {"filtros": {...}}`. Os filtros só contêm ids.

**Erros:**
- 400 `FILTRO_INVALIDO`, com `campos`, para parâmetro malformado, tela ou ação desconhecida, ou `tamanhoPagina` acima do limite;
- 400 `INTERVALO_INVALIDO` para `ate < de` ou mais de 366 dias.

### 8.2 `GET /auditoria/{id}`

Detalhe de um registro.

**Resposta 200:** os campos da lista, mais:
- `navegador` (texto completo);
- `alunos: [{id, nome | null}]`. O nome é resolvido **na leitura**, e não gravado. Fica `null` se o aluno não existir mais;
- `valorAnterior`, `valorNovo` (o JSON gravado);
- `selagem: {selado, cadeia, sequencia, chave (hex), seladaEm}`.

**Efeito:** acesso obrigatório com `entidade = 'auditoria'`.

**Erros:** 404 `NAO_ENCONTRADO`, para id inexistente ou malformado.

### 8.3 `GET /auditoria/verificacao`

Parâmetro opcional: `cadeia=permanente|acesso`. Sem ele, verifica as duas.

**Resposta 200:**

```json
{
  "verificadaEm": "…", "duracaoMs": 4120, "segredoDeDesenvolvimento": false,
  "cadeias": [{
    "cadeia": "permanente", "situacao": "quebrada",
    "verificados": 48211, "primeiraSequencia": 1, "ultimaSequencia": 48211,
    "integraAte": 18233,
    "quebra": { "sequencia": 18234, "registroId": "…", "ocorridoEm": "…", "motivo": "CONTEUDO_ALTERADO" },
    "ocorrencias": [ { "sequencia": 18234, "registroId": "…", "motivo": "CONTEUDO_ALTERADO" } ],
    "cortes": [],
    "cabeca": { "sequencia": 48211, "chaveResumo": "9f2c…" },
    "pendentesSelagem": 3, "pendenteMaisAntigo": "…",
    "registrosNaParticaoPadrao": 0
  }],
  "fila": { "pendentes": 12, "descartadosDesdePartida": 0 }
}
```

- `motivo` ∈ `SEQUENCIA_DUPLICADA`, `SEQUENCIA_AUSENTE`, `CONTEUDO_ALTERADO`, `ORIGEM_AUSENTE`, `ELO_QUEBRADO`, `CABECA_DIVERGENTE`, `LEGADO_DIVERGENTE`.
- `quebra` é `null` quando a cadeia está íntegra.
- A cadeia `acesso` traz `cortes: [{registroId, ocorridoEm, faixas, quantidade}]`.

**Efeito:** acesso obrigatório, com o resultado resumido em `valor_novo` (situação por cadeia e a sequência da quebra).

**Erros:**
- 409 `VERIFICACAO_EM_ANDAMENTO` (só uma de cada vez no processo);
- 400 `FILTRO_INVALIDO`, para cadeia desconhecida.

### 8.4 `GET /auditoria/configuracao` e `PUT /auditoria/configuracao`

**`GET`, resposta 200:**

```json
{
  "versao": 7,
  "retencaoAcessoMeses": 12,
  "alteradoPor": { "id": "…", "nome": "…" }, "alteradoEm": "…",
  "grupos": [{
    "rotulo": "Diário",
    "telas": [{
      "codigo": "chamada.dia", "rotulo": "Chamada do dia", "dadosDeAluno": true,
      "celulas": [
        { "acao": "acesso",    "disponivel": true,  "ligado": true,  "obrigatorio": false, "padrao": true },
        { "acao": "alteracao", "disponivel": true,  "ligado": true,  "obrigatorio": true,
          "motivo": "A chamada é registro oficial: toda mudança fica registrada." },
        { "acao": "exportacao","disponivel": false }
      ],
      "nota": null
    }]
  }]
}
```

Os grupos, em ordem: Entrada · Administração · Auditoria · Cadastro escolar · Diário · Objetivos e avaliação · Resultados · Anexos · Contraturno.

**`GET`, efeito:** acesso obrigatório (tela `admin.auditoria`).

**`PUT`, corpo:**

```json
{ "versao": 7, "retencaoAcessoMeses": 12,
  "celulas": [ { "tela": "alunos", "acao": "acesso", "ligado": false } ] }
```

- O corpo traz só as células configuráveis que se quer fixar. Uma célula ausente volta ao padrão do catálogo, e a operação é uma substituição completa.
- O corpo é validado com `decodificar` estrito.

**`PUT`, efeito:**
- numa transação: substitui as linhas de `auditoria_configuracao`, atualiza `auditoria_parametros` (incrementa `versao`) e grava uma `alteracao` **obrigatória** com `valor_anterior` e `valor_novo` contendo **só as células e o prazo que mudaram**;
- depois do `COMMIT`: troca a política em memória.

**`PUT`, resposta 200:** a mesma do `GET`, já atualizada.

**`PUT`, erros:**

| Status | Código | Quando |
| --- | --- | --- |
| 400 | `CORPO_INVALIDO` | JSON inválido ou campo desconhecido |
| 400 | `CELULA_INVALIDA` (com `campos`, ex.: `celulas.3`) | Tela inexistente, ação não disponível na tela, ou célula repetida |
| 400 | `RETENCAO_INVALIDA` | Fora de 1 a 60 |
| 422 | `MINIMO_OBRIGATORIO` (com `campos`) | Tentativa de desligar uma célula obrigatória. Mensagem: "Este registro faz parte do mínimo obrigatório e não pode ser desligado." |
| 409 | `CONFIGURACAO_DESATUALIZADA` | `versao` diferente da atual: outra pessoa salvou antes 🔧 |
| 403 | `SEM_PERMISSAO` | Coordenação |

Uma redução do prazo de retenção tem efeito na próxima rotina diária. A tela avisa disso antes de salvar ([9.1](#91-administração--auditoria-matriz-e-retenção)).

### 8.5 `GET /auditoria/exportacao`

- **Parâmetros:** os mesmos filtros de [8.1](#81-get-auditoria), sem paginação.
- **Resposta 200:**
  - `Content-Type: text/csv; charset=utf-8`;
  - `Content-Disposition: attachment; filename="auditoria-AAAA-MM-DD-a-AAAA-MM-DD.csv"`;
  - BOM UTF-8 e separador `;`, para abrir no Excel em português.
- **Conteúdo:**
  - **Linha 1:** a marca de confidencialidade (regra 12): `CONFIDENCIAL — contém referências a alunos menores (LGPD). Gerado por <nome> em <data e hora>. Uso restrito à escola.`
  - **Linha 2:** cabeçalho. As colunas são: `ocorrido_em; usuario; tela; acao; entidade; entidade_id; alunos_ids; dispositivo; ip; navegador; cadeia; sequencia; chave; valor_anterior; valor_novo`.
  - **Alunos só por id**, como no registro (ADR-0018, item 4).
- **Limite:** 50.000 linhas.
- **Efeito:** antes do primeiro byte, grava uma `exportacao` obrigatória com `valor_novo = {"filtros": {...}, "linhas": n}`.
- **Erros:**
  - 400, como em 8.1;
  - 422 `EXPORTACAO_GRANDE`, com a mensagem "A exportação passaria de 50.000 linhas. Reduza o período ou acrescente filtros."

### 8.6 `POST /auditoria/impressao`

- **Corpo:** `{ "tela": "boletim", "turmaId": "…"?, "alunoId": "…"?, "atividadeId": "…"? }`.
- **O objeto é definido por tela** (`objetoPorTela` em `servico/auditoria`), e o que não se aplica à tela é **ignorado**: não é conferido nem gravado.
  | Tipo de objeto | Telas | Objeto aceito |
  | --- | --- | --- |
  | turma (padrão) | alunos, chamada, avaliação, fechamento, mapa de calor, anexos, quadro de médias, boletim, calendário, conteúdo, grade horária, objetivos, cobertura | `turmaId` e, opcionalmente, `alunoId` (sem `turmaId`, a turma vem do aluno) |
  | atividade | `contraturno.presenca` | `atividadeId`, conferida pelo serviço do contraturno (instrutor responsável, coordenação e administração) |
  | nenhum | `painel`, `painel.performance`, `admin.*`, `auditoria.*`, `contraturno.atividades`, `contraturno.matriculas`, `sessao` | nenhum |
- **Regras:**
  1. A tela precisa existir e ter a impressão disponível; senão, 400 `TELA_INVALIDA`.
  2. Telas `admin.*` e `auditoria.*` exigem administração ou coordenação; senão, 404.
  3. Objeto de turma: o serviço confere o vínculo de leitura do ator com a turma (ou com a turma do aluno), pela mesma regra das rotas da turma (ADR-0004); se `turmaId` e `alunoId` forem dados, o aluno precisa ser da turma. Fora do alcance, 404.
  4. Objeto de atividade fora do alcance (atividade alheia ou inexistente), 404.
  5. **Uma impressão obrigatória nunca é recusada por falta de objeto** (não existe mais `OBJETO_OBRIGATORIO`): sem objeto, o registro é gravado com a entidade vazia. Isso garante que a impressão de presença, matrículas, painel e telas da auditoria fique registrada.
  6. **Agrupamento** 🔧: um segundo aviso do mesmo usuário, com a mesma tela e o mesmo objeto, em menos de 10 s responde 204 sem gravar de novo. Só começa a valer depois de uma gravação bem-sucedida.
  7. **Limite de taxa** 🔧: 30 avisos por minuto por usuário (balde de fichas, o mesmo `limitador` das rotas sem sessão); o excedente responde 429 `MUITAS_REQUISICOES`.
- **Gravação:**
  - obrigatória (tela com dados de aluno): síncrona, cadeia `permanente`;
  - configurável: fila, se a célula estiver ligada.
- **Resposta:** 204, sem corpo.

### 8.7 Linha de comando

| Comando | Efeito |
| --- | --- |
| `servidor auditoria-verificar [--cadeia …] [--json]` | Verificação de [7.4](#74-verificação). Exige `ALCANCE_AUDITORIA_SEGREDO`, exceto no desenvolvimento |

---

## 9. Telas

Todas as telas usam os componentes existentes:
- `EstadoTela`, para carregando, vazio e erro;
- `Abas`;
- o componente único de paginação (ADR-0013).

Também usam os tokens de tema. Nada de `<script>` ou `<style>` em linha (CSP).

**Navegação:** o item "Auditoria" no menu do `LayoutAutenticado` aparece **só** para administração e coordenação (`podeVerAuditoria(usuario)` em `sessao/permissoes.ts`). Para o professor e o instrutor, a rota `/auditoria` mostra `PaginaNaoEncontrada`, coerente com o 404 da API.

### 9.1 Administração › Auditoria (matriz e retenção)

**Rota:** `/admin?aba=auditoria`. É uma aba nova em `PaginaAdmin`. A administração edita, e a coordenação vê em leitura, com o aviso já existente "Você vê estes dados em modo de leitura".

| Elemento | Comportamento |
| --- | --- |
| Introdução | "Escolha o que fica registrado em cada tela. Os itens com cadeado fazem parte do **mínimo obrigatório** e não podem ser desligados." |
| Matriz | Tabela com cabeçalho fixo. As linhas são as telas, agrupadas com `<th scope="rowgroup">`. As colunas são as seis ações, com `<th scope="col">` |
| Célula configurável | `input type="checkbox"` nativo, com rótulo acessível "Registrar <ação> em <tela>" e texto visível **"Registrar"** ou **"Não registrar"** ao lado. A área de toque é de **44 × 44 px** |
| Célula obrigatória | Caixa marcada e `disabled`, com ícone de cadeado e o texto **"Obrigatório"**. Um botão "Por quê?" (44 px) abre o motivo do catálogo num balão ligado por `aria-describedby`. O motivo também é lido pelo leitor de tela sem abrir o balão |
| Célula indisponível | "—", com texto para leitor de tela "não se aplica" |
| Nota da tela | Quando há, por exemplo "Objetivos criados aqui são sempre registrados", aparece abaixo do nome da tela |
| Retenção | Campo numérico "Guardar os registros de **acesso** por ___ meses" (1 a 60), com a explicação: "Os acessos mais antigos são apagados em blocos de um mês. Alterações, impressões e exportações não são apagadas." |
| Salvar | O botão "Salvar configuração" fica ativo só com mudança. Uma confirmação mostra o resumo ("3 registros ligados, 1 desligado, retenção de 12 para 6 meses"). Na redução da retenção, avisa: "Acessos com mais de 6 meses serão apagados na próxima rotina diária." |
| Restaurar padrão | O botão volta todas as células configuráveis ao padrão, ainda sem salvar |
| Conflito (409) | "Outra pessoa alterou a configuração enquanto você editava. Recarregue para ver a versão atual.", com o botão "Recarregar" |
| Última alteração | "Alterada por <nome> em <data>" |

**Regra 10:** o estado nunca é só cor. Cada célula traz o texto "Registrar", "Não registrar" ou "Obrigatório", e o cadeado é um reforço.

### 9.2 Auditoria › Registros (consulta)

**Rota:** `/auditoria` (aba padrão "Registros"; `?aba=integridade` para a verificação). Os filtros ficam na URL (`?de=&ate=&usuario=&tela=&acao=&aluno=&pagina=`), para o "voltar" do navegador funcionar.

| Elemento | Comportamento |
| --- | --- |
| Filtros | Período (de e até, padrão dos últimos 7 dias); Usuário (lista com busca); Tela (lista agrupada como na matriz); Ação (as seis ações e "Registros do sistema"); Aluno (turma e depois aluno, pelos seletores existentes); Dispositivo (preenchido ao clicar num dispositivo da lista). Botões "Filtrar" e "Limpar" |
| Lista | Tabela com as colunas Data e hora · Usuário · Tela · Ação · Objeto · Dispositivo · Selagem. A ação aparece como **texto** ("Alteração"), sem depender de cor |
| Selagem | Texto "Selado nº 18.234" ou "Aguardando selagem", e nunca só um ícone |
| Exportar | O botão "Exportar planilha (CSV)" baixa com os filtros atuais e avisa antes: "A planilha contém referências a alunos e fica registrada na auditoria." Em 422, mostra a mensagem da API |
| Aviso fixo | O texto sobre o dispositivo reconhecido por cookie ([seção 6](#6-identificador-do-dispositivo)) |
| Linha | Toda a linha leva ao detalhe (`/auditoria/:id`), com alvo de 44 px |

**Estados:**
- **carregando:** "Carregando registros…";
- **vazio:** "Nenhum registro neste período com estes filtros." e o botão "Limpar filtros";
- **erro:** a mensagem da API e "Tentar de novo";
- **400 de intervalo:** a mensagem junto do campo de data.

### 9.3 Detalhe do registro (dois estados)

**Rota:** `/auditoria/:id`.

- **Cabeçalho:** data e hora, usuário, tela, ação e objeto. Quando há alunos, mostra os nomes resolvidos, ou "aluno não encontrado".
- **Origem:** dispositivo, IP e navegador completo.
- **Dois estados:** duas colunas, **"Antes"** e **"Depois"**, com os campos alinhados por chave.
  - Um campo que mudou recebe a marca textual **"alterado"**, além do destaque de fundo.
  - Um campo só de um lado mostra "(não havia)" ou "(removido)".
  - No cadastro, só "Depois"; na exclusão, só "Antes"; no acesso, na impressão e na exportação, mostra os parâmetros gravados ou "Sem estados registrados".
  - A comparação é de **apresentação**, feita no frontend sobre o JSON gravado. Não há regra de negócio nela.
- **Integridade:** cadeia, sequência, chave (hexadecimal com botão "Copiar") e data da selagem, ou "Aguardando selagem".
- **Estados:** carregando, e erro ou 404 ("Registro não encontrado").
- **Voltar:** volta para a lista com os filtros preservados.

### 9.4 Auditoria › Integridade

**Rota:** `/auditoria?aba=integridade`.

| Elemento | Comportamento |
| --- | --- |
| Introdução | "A verificação confere, registro a registro, se a trilha foi alterada, apagada ou reordenada desde que foi gravada." |
| Botão | "Verificar agora". Durante a execução, o estado é "Verificando… pode levar alguns segundos" (`aria-live="polite"`) e o botão fica desativado |
| Resultado por cadeia | Um cartão para "Registros permanentes" e outro para "Registros de acesso". Cada cartão mostra a situação em **texto e ícone**: "Íntegra", "Atenção" ou "Quebra encontrada" |
| Íntegra | "48.211 registros verificados (nº 1 a nº 48.211)." |
| Quebra | "Íntegra do nº 1 ao nº 18.233. O registro nº 18.234, de 13/11/2026 14:02, foi **alterado depois de gravado**.", com o link "Ver o registro" e a lista das demais ocorrências. Cada motivo tem uma frase simples (ex.: `SEQUENCIA_AUSENTE` → "um registro foi apagado") |
| Cortes | "Acessos anteriores a 01/11/2025 foram apagados pela retenção (12.340 registros), conforme a configuração." |
| Atenção | Selagem atrasada, partição padrão em uso, descartes da fila ou **segredo de desenvolvimento** ("Esta instalação usa a chave de teste; a verificação não tem valor de prova."). Cada item tem o seu texto |
| Cabeça da cadeia | "Marca atual: nº 48.211 · 9f2c…", com o botão "Copiar". O texto de apoio diz: "Anote esta marca periodicamente; ela permite provar que registros recentes não foram apagados." |
| 409 | "Uma verificação já está em andamento. Aguarde e tente de novo." |

A cor reforça e nunca substitui o texto. "Atenção" usa o tom âmbar do sistema, e não vermelho (regra 10). A quebra usa o tom de erro, com o texto explícito.

### 9.5 Acessibilidade e responsividade

- WCAG 2.1 AA (RNF-12): foco visível, ordem de tabulação lógica, tabelas com cabeçalhos associados, `aria-live` nos resultados, contraste dos tokens.
- Alvo de 44 × 44 px em toda caixa de seleção, botão, linha clicável e controle de paginação.
- Em 768 px, a matriz rola na horizontal com a primeira coluna (tela) fixa, e a lista de registros vira cartões empilhados com os mesmos rótulos.
- Revisão pelo agente `revisor-design-a11y` antes da entrega.

### 9.6 Capturas (`ferramentas/telas`)

Um novo grupo `m7b` em `telas.mjs`, nas variantes padrão (claro-1024, escuro-1024, claro-768), gerando `docs/telas/m7b/`:

| Arquivo | Papel | Rota e preparação |
| --- | --- | --- |
| `01-admin-auditoria-matriz` | ADMIN | `/admin?aba=auditoria`, com um balão "Por quê?" aberto |
| `02-admin-auditoria-leitura` | COORD | `/admin?aba=auditoria` |
| `03-auditoria-registros` | ADMIN | `/auditoria`, com a demonstração povoada |
| `04-auditoria-registros-vazio` | ADMIN | `/auditoria` com um filtro que não encontra nada |
| `05-auditoria-detalhe-alteracao` | ADMIN | Detalhe de uma alteração de chamada (dois estados) |
| `06-auditoria-integridade-integra` | ADMIN | `/auditoria?aba=integridade`, depois de clicar em "Verificar agora" |
| `07-auditoria-integridade-quebra` | ADMIN | Idem, com a resposta da API **interceptada** pela ferramenta (`page.route`), sem adulterar o banco de demonstração |

`ferramentas/demo` passa a gerar registros de auditoria variados: acessos, alterações de chamada e de avaliação, uma exportação de boletim e uma impressão. Lembrete: `npm run capturar` recria o banco `alcance_demo`.

---

## 10. Pacotes e assinaturas

As dependências seguem o sentido transporte → serviço → repositório → domínio. Assinaturas ilustrativas:

```go
// internal/dominio/auditoria.go
type AcaoAuditoria string            // acesso, cadastro, alteracao, exclusao, impressao, exportacao, genese, corte, descarte
type Cadeia string                   // permanente, acesso
type RegistroAuditoria struct {
    ID uuid.UUID; Cadeia Cadeia; OcorridoEm time.Time
    UsuarioID *uuid.UUID; Dispositivo *uuid.UUID; IP, Navegador, Tela string
    Acao AcaoAuditoria; Entidade string; EntidadeID *uuid.UUID; AlunosIDs []uuid.UUID
    ValorAnterior, ValorNovo any
    MACOrigem []byte
}
// Ator ganha Tela, Dispositivo (*uuid.UUID) e Navegador.

// internal/servico/auditoria  (pacote novo)
func NovoMotor(segredo []byte, cat *Catalogo, pol *Politica, g GravadorLote, log *slog.Logger, cfg ConfigFila) *Motor
func (m *Motor) Preparar(reg dominio.RegistroAuditoria) (dominio.RegistroAuditoria, bool) // decide e assina
func (m *Motor) Obrigatorio(reg dominio.RegistroAuditoria) bool
func (m *Motor) Enfileirar(reg dominio.RegistroAuditoria)                              // não bloqueia
func (m *Motor) Encerrar(ctx context.Context) error

func MACOrigem(segredo []byte, reg dominio.RegistroAuditoria) ([]byte, error)   // puro; 100% de cobertura
func Chave(segredo []byte, c dominio.Cadeia, seq int64, mac, anterior []byte) []byte
func JSONCanonico(v any) ([]byte, error)

func NovoSelador(segredo []byte, r RepositorioCadeia, log *slog.Logger) *Selador
func (s *Selador) Executar(ctx context.Context)                          // laço; uma passada por segundo
func Verificar(ctx context.Context, segredo []byte, r LeitorCadeia, c dominio.Cadeia) (ResultadoCadeia, error)
func (r *Retencao) Executar(ctx context.Context, agora time.Time) error   // partições e corte

type Servico struct{ … }
func (s *Servico) Listar(ctx context.Context, ator dominio.Ator, f Filtro) (Pagina, error)
func (s *Servico) Detalhar(ctx context.Context, ator dominio.Ator, id uuid.UUID) (Detalhe, error)
func (s *Servico) Exportar(ctx context.Context, ator dominio.Ator, f Filtro, w io.Writer) error
func (s *Servico) VerificarIntegridade(ctx context.Context, ator dominio.Ator, c *dominio.Cadeia) (Verificacao, error)
func (s *Servico) LerConfiguracao(ctx context.Context, ator dominio.Ator) (Configuracao, error)
func (s *Servico) GravarConfiguracao(ctx context.Context, ator dominio.Ator, req GravarConfiguracaoReq) (Configuracao, error)
func (s *Servico) RegistrarImpressao(ctx context.Context, ator dominio.Ator, req ImpressaoReq) error

// internal/repositorio/auditoria.go
func (r *Repos) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error   // INSERT; reg já preparado
func (r *Repos) InserirAuditoriaLote(ctx context.Context, regs []dominio.RegistroAuditoria) error // COPY
func (r *Repos) SelarPendentes(ctx context.Context, c dominio.Cadeia, limite int, selar func(...)) (int, error)
func (r *Repos) PercorrerCadeia(ctx context.Context, c dominio.Cadeia, fn func(RegistroSelado) error) error
func (r *Repos) ListarAuditoria(ctx context.Context, f Filtro, pagina, tamanho int) ([]Linha, int, error)
func (r *Repos) GarantirParticoes(ctx context.Context, meses []time.Time) error
func (r *Repos) CortarParticoesAcesso(ctx context.Context, ate time.Time, corte dominio.RegistroAuditoria) error

// internal/transporte/api
catalogo_auditoria.go   // map "MÉTODO padrão" → EntradaCatalogo; conferirCatalogo(chi.Routes, catalogo) error
dispositivo.go          // middleware do cookie alcance_dispositivo
auditoria.go            // handlers da seção 8; origemAuditoria e capturarAcesso
```

O decorador de `RegistrarAuditoria` com `Motor.Preparar` fica em `internal/aplicacao`, que já liga serviços ao repositório. Os 9 serviços mantêm a chamada de hoje.

O `Servico` de auditoria confere o perfil (`ator.VeEscolaToda()`), e não o repositório (ADR-0004).

---

## 11. Testes obrigatórios

Os testes de integração usam o banco real (`internal/testebanco`). Para simular adulteração, os testes usam o papel dono do esquema de teste, com `ALTER TABLE … DISABLE TRIGGER`, que é o que um invasor com acesso ao banco faria.

### 11.1 Integridade

| Teste | Cenário | Resultado esperado |
| --- | --- | --- |
| `TestCadeiaIntegra` | 1.000 registros mistos, pelos quatro caminhos, selados | `integra` nas duas cadeias; `CABECA` confere |
| `TestAdulteracaoDetectada` | Alterar `valor_novo` do registro nº k direto no banco | `quebrada`, `quebra.sequencia = k`, `CONTEUDO_ALTERADO`, `integraAte = k−1`. Os registros depois de k não aparecem como ocorrências (reancoragem) |
| `TestAdulteracaoComNovaChaveDetectada` | Alterar o conteúdo e recalcular `mac_origem` e `chave` com **outro** segredo | `CONTEUDO_ALTERADO` em k |
| `TestRemocaoDetectada` | Apagar o registro nº k | `SEQUENCIA_AUSENTE` em k |
| `TestRemocaoDaCaudaDetectada` | Apagar os 3 últimos registros sem tocar em `auditoria_cadeia` | `CABECA_DIVERGENTE` |
| `TestInsercaoForaDeOrdemDetectada` | Inserir um registro com `sequencia = k` já existente e chave inventada | `SEQUENCIA_DUPLICADA` ou `ELO_QUEBRADO` em k |
| `TestInsercaoForjadaSemOrigemDetectada` | Inserir um registro sem selo e sem `mac_origem`, que o selador sela | `ORIGEM_AUSENTE` nessa sequência |
| `TestParticaoPermanenteApagadaDetectada` | `DROP` de uma partição mensal da cadeia `permanente` | `SEQUENCIA_AUSENTE` |
| `TestParticaoAcessoSemCorteDetectada` | `DROP` de uma partição de acesso fora da rotina | `SEQUENCIA_AUSENTE` na cadeia `acesso` |
| `TestCorteRetencaoMantemCadeia` | Rotina de retenção com 3 meses vencidos, incluindo um registro de fim de mês selado depois de um do mês seguinte | `integra`; o corte lista as faixas; a partição sai |
| `TestSegredoDiferenteRecusaPartida` | Partida em `producao` com outro segredo | Erro com a mensagem de [7.3](#73-o-segredo-alcance_auditoria_segredo) |
| `TestSemSegredoForaDoDesenvolvimento` | `config.Ler()` em `homologacao` sem a variável | Erro |
| `TestLegadoSeladoNaGenese` | Migração com 50 legados e primeira passada | Gênese nº 1, legados nº 2 a 51, `integra` |
| `TestLegadoDivergente` | Um legado a mais inserido antes da primeira passada | Não sela; `LEGADO_DIVERGENTE` |
| `TestVetoresDoCanonico`, `TestCanonicoJSONBIdempotente` | [7.1](#71-conteúdo-canônico) | Valores fixos; o caminho de ida e volta pelo `jsonb` coincide |
| `TestSeladorUnico` | Dois seladores em paralelo sobre 5.000 pendentes | Nenhuma sequência duplicada; `integra` |
| `TestSeladoSoUmaVez` | `UPDATE` de um registro já selado, ou de um campo de conteúdo antes da selagem | O gatilho recusa |
| `TestAuditoriaImutavel` (o atual, ampliado) | `DELETE` e `TRUNCATE` na tabela-mãe e numa partição folha | Recusados |

### 11.2 Mínimo obrigatório e configuração

| Teste | Esperado |
| --- | --- |
| `TestMinimoNaoDesligavel` | O `PUT` que desliga `chamada.dia × alteracao` responde 422 `MINIMO_OBRIGATORIO`. Com uma linha `ligado = false` inserida **direto** em `auditoria_configuracao`, gravar a chamada ainda produz o registro |
| `TestMinimoPorEntidade` | Com `conteudo × cadastro` desligado, criar um objetivo pela tela de conteúdo (D-37) produz o registro `objetivo_turma` |
| `TestMinimoListaFixa` | A lista de [4.3](#43-mínimo-obrigatório) é exatamente a esperada; qualquer mudança exige atualizar o teste |
| `TestCelulasObrigatoriasCobremEntidades` | Coerência entre o catálogo e o mínimo |
| `TestConfiguravelLigaEDesliga` | `alunos × alteracao` desligado: nenhum registro; ligado: o registro aparece. Os dois `PUT` ficam auditados |
| `TestConfiguracaoSemConsultaPorRequisicao` | Depois da partida, 100 requisições não consultam `auditoria_configuracao` (contador de consultas no repositório de teste) |
| `TestConfiguracaoConcorrente` | Dois `PUT` com a mesma `versao`: o segundo recebe 409 |
| `TestExportacaoFalhaFechada` | Com a gravação da auditoria forçada a falhar, `boletim.html` responde 500 e não entrega o arquivo |
| `TestGravacaoTransacionalDesfaz` | A falha na auditoria de uma marcação desfaz o `PUT` da chamada inteiro (CT-35) |
| `TestContraturnoAuditadoNaTransacao` | Correção da [seção 15](#15-defeitos-anteriores-corrigidos-neste-marco) |

### 11.3 Fila e parada

| Teste | Esperado |
| --- | --- |
| `TestFilaEsvaziadaNaParada` | 1.234 acessos enfileirados, seguidos de `Encerrar`: os 1.234 estão no banco e selados |
| `TestFilaGravaPorTamanhoEPorTempo` | 500 registros gravam na hora; 3 registros gravam em até 2 s |
| `TestFilaCheiaDescartaERegistra` | Capacidade 10, banco travado, 25 envios: 15 descartados e um registro `descarte` com `quantidade = 15`. A requisição não bloqueia |
| `TestFilaReenviaAposFalhaDoBanco` | O banco cai e volta: nenhum registro perdido abaixo da capacidade |
| `TestMinimoNuncaNaFila` | Exportação, acesso à auditoria e impressão obrigatória estão no banco **antes** da resposta |

### 11.4 Autorização (matriz)

`TestMatrizAutorizacaoAuditoria`, orientado por tabela: as 7 rotas da [seção 8](#8-api) × {administração, coordenação, professor regente, professor especialista, instrutor, sem sessão}, com os status da tabela de permissões. Inclui também:
- `PUT` sem `X-CSRF-Token` → 403 `CSRF_INVALIDO`;
- `POST /auditoria/impressao` com turma fora do vínculo → 404, e **nenhum registro** gravado;
- `POST /auditoria/impressao` com aluno de outra turma → 404;
- professor em `GET /auditoria/{id}` com id existente → 404, igual ao inexistente.

### 11.5 Catálogo, dispositivo, captura e migração

| Teste | Esperado |
| --- | --- |
| `TestTodaRotaTemTelaEAcao`, `TestRotaSemMapeamentoFalha`, `TestCatalogoSemRotaMorta`, `TestTelasDoFrontendExistem` | [4.4](#44-como-uma-rota-nova-entra-no-catálogo) |
| `TestCookieDispositivo` | Emitido na primeira requisição com os atributos de [seção 6](#6-identificador-do-dispositivo). Reutilizado nas seguintes. Assinatura adulterada gera um novo. Gravado no registro |
| `TestAcessoCapturado` | `GET /turmas/{id}/alunos` com 200 gera o acesso com tela, turma, dispositivo, IP e navegador. Com 404 não gera |
| `TestEntradaCapturada` | `POST /sessao` bem-sucedido gera o acesso da tela `sessao` com o usuário |
| `TestMigracao15Reversivel` | `up` com legados, depois `down` (esquema igual ao da `000014`; legados de volta com o valor antigo da ação), depois `up` de novo |
| `TestParticoesCriadasAFrente`, `TestParticaoPadraoAlertada` | [7.6](#76-manutenção-de-partições) |
| `BenchmarkSobrecargaCaptura`, `TestSobrecargaCapturaAcesso`, `BenchmarkVerificacao` | [seção 1](#1-objetivo-e-critério-de-pronto) e [7.4](#74-verificação) |

### 11.6 Frontend (Vitest)

| Teste | Esperado |
| --- | --- |
| `MatrizAuditoria.test.tsx` | A célula obrigatória fica desabilitada, com o texto "Obrigatório" e o motivo associado por `aria-describedby`. A coordenação vê tudo desabilitado e sem botão salvar. O 409 mostra a mensagem de conflito. A redução da retenção mostra o aviso |
| `ConsultaAuditoria.test.tsx` | Os filtros vão para a URL. Paginação. Estados vazio e erro. A ação aparece como texto |
| `DetalheAuditoria.test.tsx` | Duas colunas; o campo alterado tem a marca textual "alterado"; os casos de cadastro, exclusão e acesso |
| `IntegridadeAuditoria.test.tsx` | Estados íntegra, quebra (com o link do registro), atenção e carregando |
| `avisoImpressao.test.ts` | `beforeprint` envia um único `POST` com a tela de `telas.json` e os ids do contexto; os disparos repetidos em 10 s são agrupados |
| `permissoes.test.ts` | O item "Auditoria" no menu só aparece para administração e coordenação |

---

## 12. Ordem de execução

1. **Domínio e funções puras:** `AcaoAuditoria`, `Cadeia`, `RegistroAuditoria`, `Ator`; `JSONCanonico`, `MACOrigem`, `Chave` e os vetores, com testes primeiro e 100% de cobertura.
2. **Migração `000015`** (`up` e `down`), com `TestMigracao15Reversivel`.
3. **Repositório:** inserção com as colunas novas, `COPY`, selagem, percurso da cadeia, listagem, partições e corte.
4. **Motor:** `Preparar`, mínimo, política em memória, fila, selador, retenção e verificação.
5. **Integração com os 9 serviços:** troca das constantes, origem e `alunos_ids` no helper `auditar`, decorador em `internal/aplicacao`, e correções da [seção 15](#15-defeitos-anteriores-corrigidos-neste-marco).
6. **Transporte:** cookie de dispositivo, catálogo e os seus testes, middlewares, handlers da [seção 8](#8-api), parada ordenada em `cmd/servidor` e o subcomando `auditoria-verificar`.
7. **Configuração:** `ALCANCE_AUDITORIA_SEGREDO` em `internal/config`, `.env.exemplo` e a validação fora do desenvolvimento.
8. **Frontend:** cliente da API, `telas.json`, aviso de impressão, aba da matriz, consulta, detalhe e integridade.
9. **Demonstração e capturas** (`m7b`).
10. **Medição P6** e registro do resultado.
11. **Documentos** da [seção 16](#16-documentos-a-atualizar-na-entrega).

---

## 13. Fora do escopo

| Fica para depois | Por quê | Quando |
| --- | --- | --- |
| Retenção ou anonimização dos registros **permanentes** | Depende da D-21 (política de LGPD com a escola) | Antes da produção (D-21) |
| Rotação do segredo do HMAC | Exige um registro de "troca de chave" na cadeia e a guarda dos segredos antigos. Sem incidente, não há uso presente | Quando houver necessidade (nova ADR) |
| Tentativas de acesso negadas (403/404) na trilha | Volume e ruído; o log do servidor já guarda rota e status | Depende da [pergunta 6](#17-perguntas-ao-responsável) |
| Verificação incremental, a partir do último ponto verificado | O volume previsto cabe na verificação completa (RNF-05) | Se `BenchmarkVerificacao` passar da meta |
| Alerta automático (e-mail) quando a verificação encontra quebra | Útil, mas é uma rotina e uma política de aviso à parte | Depois da Fase 1 |
| Envio para serviço externo de log ou SIEM | Rejeitado pela ADR-0018 (ADR-0008 e LGPD) | Integração opcional futura |
| Carimbo de tempo externo (ICP-Brasil) ou ancoragem pública da cabeça | Custo e dependência externa; a ancoragem no log e a anotação manual bastam para a escola | Sob demanda |
| Papel de banco com privilégio mínimo | Já é uma pendência antes da produção. O M7b só deixa a concessão descrita ([3.7](#37-gatilhos-e-privilégios)) | Antes da produção |
| Identificação física da máquina | Impossível num sistema web (ADR-0018, item 5) | — |
| Auditoria do Lastro | Produto separado, com banco próprio (ADR-0007) | Fase do Lastro |
| Telas e entidades do perfil de avaliação e do ajuste da nota final | Nascem nos seus marcos, já com a célula obrigatória reservada | M8 e M9 |
| Mais de uma instância do servidor | Fora da premissa (ADR-0008); a política em memória e a fila são por processo | — |

---

## 14. Riscos

| Risco | Efeito | Cuidado |
| --- | --- | --- |
| Perda do segredo | Os registros antigos deixam de ser verificáveis | O segredo entra no procedimento de backup. A partida recusa um segredo diferente (`id_segredo`) |
| Vazamento do segredo junto com o banco | Quem tem os dois pode refazer a cadeia | O segredo fica fora do banco e do repositório; a cabeça é ancorada no log e na anotação da escola. A rotação fica fora do escopo |
| Remoção da cauda com ajuste de `auditoria_cadeia` | Os últimos registros somem sem quebra interna | Ancoragem horária da cabeça no log do servidor (fora do banco) e anotação pela escola ([7.2](#72-selador-único)) |
| Limpeza total (tabela e estado) | A cadeia recomeça do zero | A nova gênese tem data recente e não tem legados. A tela mostra a data da gênese. Detectável pela comparação com o backup e com a cabeça anotada |
| JSON canônico diferente entre gravação e leitura | Falsas quebras `CONTEUDO_ALTERADO` | `TestCanonicoJSONBIdempotente` com valores variados; versão `v1` congelada por vetores |
| Partição do mês ausente | Registros caem na partição `padrao`, e criar a partição daquele mês depois falha | Criação com 2 meses de folga, na partida e todo dia; alerta no log e na verificação |
| Transação longa atrasa a selagem | "Aguardando selagem" por mais tempo | A selagem não depende de ordem por data; `SELAGEM_ATRASADA` só depois de 5 min |
| Volume de acessos maior que o previsto | Tabela grande, consulta lenta | Retenção, partições, índices, intervalo máximo de 366 dias na consulta e exportação limitada |
| Fila cheia por banco lento | Perda de acessos configuráveis | O registro de `descarte` torna a perda visível; o mínimo nunca está na fila |
| Queda abrupta do processo (`kill -9`) | Perda dos acessos ainda na fila (até 2 s) | Aceito para as capturas configuráveis; o mínimo é síncrono |
| Privilégios de definição de dados (partições, `DROP`) quando o papel mínimo existir | A rotina de retenção falha | A rotina passa a usar a conexão do papel de migração. Registrado na pendência de produção |
| Sobrecarga acima de 2 ms | Fere a meta | Medição P6 antes da entrega; a captura na requisição é só busca em mapa e envio sem bloqueio |
| Cookie de dispositivo copiado | Duas máquinas com o mesmo identificador | Limitação documentada; o IP e o navegador acompanham o registro |

---

## 15. Defeitos anteriores corrigidos neste marco

Encontrados ao ler o código para este contrato. Eles ferem o mínimo obrigatório ou a regra 7, por isso a correção faz parte do M7b.

| Defeito | Onde | Efeito hoje | Correção |
| --- | --- | --- | --- |
| A auditoria do contraturno é gravada **fora da transação** e com o **erro ignorado** (`_ = …RegistrarAuditoria`) | `internal/servico/contraturno/servico.go` (6 pontos) | A atividade, a matrícula, a inscrição ou a presença podem ser gravadas sem registro | Gravar na transação da mudança e propagar o erro (caminho T). Teste: `TestContraturnoAuditadoNaTransacao` |
| A falha ao auditar a exportação do boletim só vai para o log, e o arquivo é entregue | `internal/transporte/api/quadro.go` (`boletimHTML`) | Exportação de dados de aluno sem registro (regra 12) | Falha fechada: 500, sem arquivo (caminho S). Teste: `TestExportacaoFalhaFechada` |

**Encontrado durante o M7b e não corrigido aqui** (registrado em 2026-11-14 pela revisão da Tarefa 5):

| Defeito | Onde | Efeito | Encaminhamento |
| --- | --- | --- | --- |
| "Excluir atividade" do contraturno faz **exclusão física** da atividade, mesmo com histórico de encontros e presenças | `internal/servico/contraturno/servico.go` (`ExcluirAtividade`) | Fere a regra inegociável 6 (desativação lógica). A partir do M7b a exclusão ao menos fica na auditoria | Corrigir em entrega própria (H-3B8 do [backlog](../../produto/backlog-fase-1.md)): exclusão física só sem histórico; com histórico, desativar |

**Situação (Tarefa 5, 2026-11-14): corrigidos.** O contraturno grava cada mudança e o seu registro na mesma transação e propaga o erro (`TestContraturnoAuditadoNaTransacao`, em `internal/aplicacao`). Além dos 6 pontos, a desativação, a reativação e a exclusão de atividade passaram a ser auditadas. A exportação do boletim responde 500 sem o arquivo (`TestExportacaoFalhaFechada`, em `internal/transporte/api`).

---

## 16. Documentos a atualizar na entrega

| Documento | O que muda |
| --- | --- |
| [modelo-de-dados.md](../modelo-de-dados.md) | Nova forma da `auditoria` (colunas, `CHECK`, duas cadeias, partições), `auditoria_configuracao`, `auditoria_parametros`, `auditoria_cadeia`, gatilho de selagem única, índices novos e a linha da migração `000015` |
| [api.md](../api.md) | Rotas da [seção 8](#8-api), saindo da lista de "fases posteriores"; nota em `boletim.html` (falha fechada); a regra de que toda rota nova entra no catálogo de auditoria |
| [seguranca-e-lgpd.md](../seguranca-e-lgpd.md) | Item novo no checklist ("rota nova no catálogo de auditoria"); o cookie de dispositivo como estritamente necessário; o segredo no procedimento de backup; a concessão de colunas na pendência do papel mínimo; o limite da integridade dos registros anteriores ao M7b; a linha "Exportações" passa a citar o motor |
| [ambiente-de-desenvolvimento.md](../../engenharia/ambiente-de-desenvolvimento.md) | `ALCANCE_AUDITORIA_SEGREDO` na tabela de variáveis (padrão de desenvolvimento inseguro; obrigatória fora dele; como gerar); o subcomando `servidor auditoria-verificar`; `.env.exemplo` |
| [rastreabilidade.md](../../rastreabilidade.md) | `RF-ADM-05` e `RNF-15` → M7b, com os testes da seção 11; regras 7 e 12 |
| `CLAUDE.md` | **Regra 7** reescrita: o mínimo obrigatório da ADR-0018 é gravado na transação, a captura é configurável além dele, a tabela só aceita inserção e a selagem única, e há cadeia de integridade. Em "Estado atual", o M7b passa a implementado. **A alteração é feita pelo responsável ou com a autorização explícita dele**, porque é o arquivo de regras do projeto |
| [ADR-0018](../adr/0018-motor-de-auditoria.md) | Nota de detalhamento: alteração configurável na transação ([seção 2](#2-os-quatro-caminhos-de-gravação)), mínimo nunca na fila, duas cadeias e `mac_origem` |
| [ADR-0005](../adr/0005-desativacao-logica-e-auditoria.md) | Nota "estendida pela ADR-0018 (M7b)" nos itens 4 a 6 |
| Roadmap e [backlog](../../produto/backlog-fase-1.md) | As histórias do M7b concluídas |
| `docs/telas/m7b/` e `ferramentas/telas/telas.mjs` | Capturas da [9.6](#96-capturas-ferramentastelas) |
| [decisoes-pendentes.md](../../produto/decisoes-pendentes.md) | As respostas da [seção 17](#17-perguntas-ao-responsável), quando vierem, e o vínculo da D-21 com a retenção dos permanentes |
| Este contrato | A seção "Situação", com os números da medição P6 e a contagem de testes |

---

## 17. Perguntas ao responsável (respondidas em 2026-11-13: provisórios aprovados, D-52 a D-58)

Feitas em linguagem de escola. Cada uma tem um **valor provisório** que o código usa até a resposta, e trocar o valor depois é só configuração ou uma linha de catálogo. Na entrega, as perguntas vão para `decisoes-pendentes.md`.

1. **A coordenação vê o que todos fizeram, inclusive a administração?** Por exemplo, a coordenadora consegue ver que o administrador mudou a configuração da auditoria, ou que outra coordenadora abriu o boletim de um aluno?
   *Provisório:* sim, a coordenação vê todos os registros, sem exceção.
2. **A coordenação pode baixar a planilha da auditoria?** A ADR-0018 dá a tela inteira à administração e à coordenação. A planilha tem referências a alunos e fica registrada.
   *Provisório:* sim. A coordenação **vê** a configuração, mas só a administração a **altera**.
3. **Ao instalar o sistema, o registro de quem abriu cada tela começa ligado?** Por exemplo, registrar toda vez que uma professora abre a lista de alunos ou o boletim.
   *Provisório:* ligado nas telas com dados de aluno (alunos, chamada, avaliação, boletim, anexos, contraturno) e desligado nas demais (calendário, disciplinas, grade horária).
4. **Por quanto tempo guardar o registro de quem abriu cada tela?** As alterações, impressões e exportações não são apagadas; a política delas segue a D-21.
   *Provisório:* 12 meses, com a escola podendo escolher de 1 a 60 meses.
5. **O mínimo que não pode ser desligado deve incluir também estes dois itens?**
   - a mudança dos parâmetros de cálculo da escola, como a média mínima e o critério de contagem de objetivos;
   - a inclusão ou remoção de uma aula extra na chamada.

   *Provisório:* sim para os dois. Os parâmetros da escola são hoje o que o "perfil de avaliação" será no M8, e a aula extra muda a frequência.
6. **Quando alguém tenta abrir algo fora do seu alcance, isso deve aparecer na auditoria?** Por exemplo, uma professora digita o endereço do boletim de um aluno de outra turma e recebe "não encontrado".
   *Provisório:* não aparece no M7b. Fica só no log técnico do servidor.
7. **Abrir a foto ou o anexo de um aluno deve ser sempre registrado,** sem a escola poder desligar?
   *Provisório:* não é obrigatório. Fica ligado por padrão, conforme a pergunta 3, e a escola pode desligar.

---

## Situação: implementado em 2026-11-14

**Testes (P1).** Go: 801 aprovados, 0 falhas, **0 ignorados**, com `ALCANCE_BANCO_TESTE_URL` definida (`go test -count=1 -cover` em `./cmd/... ./internal/... ./migracoes/... ./ferramentas/...`). Vitest: 37 arquivos, **341 testes** aprovados. `go vet`, `tsc --noEmit` e `eslint .` sem avisos.

**Coberturas (Go).** `internal/servico/auditoria` 88,6%; `internal/transporte/api` 61,5%; `internal/aplicacao` 40,8%; `internal/servico/calculo` 100%; `cmd/servidor` 35,4%.

**P6: sobrecarga da captura.** Medida em 2026-11-14, na máquina de desenvolvimento (Windows, loopback, PostgreSQL local), pelo método da [seção 1](#1-objetivo-e-critério-de-pronto):

| Parte | Medida | Resultado |
| --- | --- | --- |
| Micro, `BenchmarkSobrecargaCaptura` (3 execuções de 2 s) | `sem_captura` ≈ 9,7 µs/op (28 alocações); `com_captura` ≈ 37,2 µs/op (74 alocações) | **+27,5 µs** por requisição, muito abaixo de 2 ms |
| Integração, `TestSobrecargaCapturaAcesso`, 3 execuções | `GET /turmas/{id}/alunos`, 2.000 requisições (1.000 por modo, blocos de 100) | ver tabela abaixo |
| Integração | `PATCH /alunos/{id}`, 200 requisições (100 por modo) | ver tabela abaixo |

Tempos por requisição, execução 1 e execução 3 (as três passaram; a execução 2 ficou entre as duas):

| Requisição | Modo | Média | Mediana | p95 | p99 |
| --- | --- | --- | --- | --- | --- |
| GET (execução 1) | com captura | 6,76 ms | 6,83 ms | 7,90 ms | 8,29 ms |
| GET (execução 1) | sem captura | 6,88 ms | 7,04 ms | 8,00 ms | 8,30 ms |
| GET (execução 1) | diferença | -0,13 ms | -0,21 ms | -0,09 ms | -0,01 ms |
| GET (execução 3) | com captura | 6,54 ms | 6,67 ms | 8,27 ms | 8,79 ms |
| GET (execução 3) | sem captura | 6,35 ms | 6,38 ms | 8,12 ms | 8,56 ms |
| GET (execução 3) | diferença | +0,19 ms | +0,29 ms | +0,15 ms | +0,23 ms |
| PATCH (execução 1) | com captura | 17,45 ms | 17,64 ms | 19,17 ms | 20,06 ms |
| PATCH (execução 1) | sem captura | 16,44 ms | 16,51 ms | 17,45 ms | 17,67 ms |
| PATCH (execução 1) | diferença | +1,01 ms | +1,13 ms | +1,72 ms | +2,39 ms |
| PATCH (execução 3) | com captura | 17,94 ms | 18,09 ms | 19,34 ms | 20,40 ms |
| PATCH (execução 3) | sem captura | 17,83 ms | 17,85 ms | 19,45 ms | 20,29 ms |
| PATCH (execução 3) | diferença | +0,11 ms | +0,24 ms | -0,11 ms | +0,12 ms |

**Resultado: meta atendida.** Em todas as execuções, a diferença da mediana e a do p95 ficaram abaixo de 2 ms, nos dois casos. A diferença do GET está dentro do ruído (sinal ora negativo, ora positivo). No PATCH, a execução 1 mostrou +1,7 ms no p95 (e +2,39 ms no p99, fora da meta, que cobre só mediana e p95); com 100 amostras por modo, o p95 é pouco estável, e as execuções 2 e 3 deram -1,18 ms e -0,11 ms. **Ressalva do método:** o modo "sem captura" desliga o middleware de acesso (o serviço de auditoria sai do transporte), mas a auditoria transacional da alteração (mínimo obrigatório) continua ligada nos dois modos, porque faz parte dos serviços. A medição isola, portanto, o custo do cookie de dispositivo, da resolução da origem e do acesso pela fila.

**Capturas (P8).** `docs/telas/m7b/` com as 7 telas do catálogo (21 imagens: claro 1024, escuro 1024 e claro 768 de cada uma), e capturas atualizadas de todos os módulos (`npm run capturar -- --todos`, 115 imagens). O banco de demonstração passou a gravar a auditoria pelo motor real (segredo de desenvolvimento), com acessos, alteração de objetivo, de avaliação e de chamada, uma impressão e duas exportações, e a cadeia selada ao final.

**Pendências registradas** (nenhuma bloqueia o aceite do marco):
- **Subcomando de migração de segredo** (de desenvolvimento para real): hoje, trocar o segredo exige recomeçar a trilha ou manter o original.
- **M3 da Tarefa 6:** contagem de repetições na deduplicação das impressões (hoje a repetição em 10 s é descartada sem contar).
- **`-race` em CI com CGO:** a suíte não rodou com o detector de corrida neste ambiente; rodar em CI.
- **Busca de aluno por nome** na consulta (endpoint novo); hoje o filtro de aluno escolhe a turma e depois o aluno, e o filtro de usuário é uma lista sem busca.
- **`GRANT UPDATE` por coluna** (`mac_origem`, `sequencia`, `chave`, `selada_em`) no papel mínimo da aplicação (junto da pendência do papel de banco em [seguranca-e-lgpd.md](../seguranca-e-lgpd.md)).
- **Minors do motor e da integração** anotados em `.superpowers/sdd/progress.md` (fora do Git): M6 (TOCTOU do `ResumoLegado` antes da primeira selagem), M7 (corte sem selo até a próxima passada), M9 (configuráveis recusados após o encerramento ficam fora da contagem), M10 (`primeiroEm` do descarte), M12 (custo de `LerGenese` e `LerCabeca` por passada), ordenação dos pendentes sem índice, `ObterAuditoria` por id varrendo partições.
- **Sem `alunos_ids`** em turma, dia letivo e desativação de objetivo, e nos anexos (decisão de produto, baixo impacto).
- **Matriz de configuração em 1024 px:** a coluna "Exportação" fica além da borda e exige rolagem horizontal; vale um ajuste de largura mínima na revisão de layout.
