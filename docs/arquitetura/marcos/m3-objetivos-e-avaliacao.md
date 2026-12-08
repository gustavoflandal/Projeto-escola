# Desenho do marco M3 — Objetivos e avaliação

> **Nota (2026-11-13, M7):** "bimestre" neste contrato corresponde a **período** no código, no banco e na API ([ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md)).

> Contrato de implementação do M3 (H-301 a H-311) e do fechamento de bimestre (H-503, movido de M5 para M3). Deriva da especificação (RF-OBJ-01 a 06, RF-AVA-01 a 05, RN-01 a RN-05, RN-09, RN-10, CT-01 a CT-11, CT-16, CT-21, CT-24, CT-32, CT-34, CT-35), de ADR-0002, ADR-0004, ADR-0005, ADR-0009 e das entidades propostas de D-10. Backend e frontend são implementados em paralelo contra este documento. Qualquer mudança de contrato é feita **aqui primeiro**.

## 1. Objetivo do marco

O M3 entrega o núcleo pedagógico do sistema: o professor cadastra objetivos de aprendizagem para cada combinação turma × disciplina × bimestre, preenche a grade de avaliação (estados `A`, `NA`, `NAV`) e acompanha a nota calculada em tempo real. O sistema calcula a nota bimestral a partir das avaliações, conforme a fórmula de RN-02 e os critérios configuráveis de ADR-0009, sem jamais persistir o número calculado (ADR-0002). Ao concluir o bimestre, o professor inicia o fechamento: trata os objetivos com `NAV` pendentes, e o sistema congela a nota (RN-05). O M3 também entrega o serviço puro de cálculo (`internal/servico/calculo`), que é consumido por todas as telas, pelo boletim e pelos relatórios — sem reimplementação em nenhum outro ponto.

O marco substitui a leitura direta das colunas `%A` das abas de bimestre da planilha de 2026.

## 2. Modelo de dados (migrações `000006` e `000007`)

### Migração `000006_objetivos_e_avaliacao`

| Tabela | Campos | Restrições |
| --- | --- | --- |
| `objetivo_catalogo` | `id`, `disciplina_id` (FK, pode ser nulo), `descricao` varchar(500) not null, `referencia` varchar(20), `ativo` bool not null default true, `criado_por` FK usuario, `criado_em` timestamptz | — |
| `objetivo_turma` | `id`, `turma_disciplina_id` FK not null, `bimestre_id` FK not null, `catalogo_id` FK nulo (origem no catálogo, se houver), `descricao` varchar(500) not null, `referencia` varchar(20), `ordem` integer not null, `ativo` bool not null default true, `criado_por` FK usuario not null, `criado_em` timestamptz not null default now(), `atualizado_por` FK usuario, `atualizado_em` timestamptz | — |
| `avaliacao` | `id`, `objetivo_turma_id` FK not null, `aluno_id` FK not null, `estado` text not null check(`A`,`NA`,`NAV`) default `NAV`, `observacao` varchar(500), `avaliado_por` FK usuario, `avaliado_em` timestamptz | único `(objetivo_turma_id, aluno_id)` |

Restrições adicionais:
- `objetivo_turma`: `turma_disciplina_id` deve referenciar um vínculo ativo (`turma_disciplina.ativo`); o serviço valida, o banco não.
- `avaliacao`: o `aluno_id` deve pertencer à turma do objetivo — verificado no serviço (CT-34).
- Auditoria (RNF-15, regra 7): toda alteração de `avaliacao.estado` e toda criação/edição de `objetivo_turma` geram registro na tabela `auditoria` na mesma transação.
- `objetivo_turma.ativo = false` **não** remove registros de `avaliacao`; eles ficam no banco e saem silenciosamente do cálculo (CT-06, ADR-0005).

Índices:
- `ix_avaliacao_objetivo` — `(objetivo_turma_id, aluno_id)` único (grade de avaliação).
- `ix_avaliacao_aluno_estado` — `(aluno_id, estado)` (nota por aluno).
- `ix_objetivo_turma_ordem` — `(turma_disciplina_id, bimestre_id, ordem)` (lista ordenada).
- `ix_objetivo_catalogo_disciplina` — `(disciplina_id)` (busca no catálogo).

### Migração `000007_fechamento`

| Tabela | Campos | Restrições |
| --- | --- | --- |
| `fechamento` | `id`, `turma_disciplina_id` FK not null, `bimestre_id` FK not null, `situacao` text check(`fechado`,`reaberto`) not null default `fechado`, `fechado_por` FK usuario not null, `fechado_em` timestamptz not null, `reaberto_por` FK usuario, `reaberto_em` timestamptz | único `(turma_disciplina_id, bimestre_id)` onde `situacao = 'fechado'` ¹ |
| `nota_fechada` | `fechamento_id` FK not null, `aluno_id` FK not null, `nota` numeric(4,1), `nota_exata` numeric(10,4), `atingidos` integer not null, `avaliados` integer not null, `cadastrados` integer not null, `criterio_denominador` text not null | PK `(fechamento_id, aluno_id)` |

¹ A unicidade exige que exista no máximo um fechamento ativo por vínculo + bimestre. A reabertura muda `situacao` para `reaberto` e cria novo registro de `fechamento` ao fechar novamente — de forma que o histórico completo de fechamentos seja preservado. O serviço impede reabrir sem o perfil de coordenação.

- `nota_fechada.nota` é `null` quando nenhum objetivo foi avaliado no bimestre (boletim exibe "—", nunca zero — ADR-0002, regra 1).
- `nota_fechada.criterio_denominador` guarda o critério vigente no momento do fechamento, pois a escola pode mudar o parâmetro depois (ADR-0009, item 5).
- A tabela `nota_fechada` aceita apenas inserção (mesma política da `auditoria`): para alterar, reabre e fecha novamente.

### Resumo do modelo M3

```
turma_disciplina ──< objetivo_turma ──< avaliacao
                                  \
                                   └── objetivo_catalogo (opcional)
turma_disciplina + bimestre ──< fechamento ──< nota_fechada
```

## 3. Permissões

A regra geral é ADR-0004: fora do alcance → **404**, com vínculo mas sem permissão → **403**.

| Recurso | Professor com vínculo na disciplina | Regente (sem disciplina específica) | Coordenação | Administrador | Sem vínculo |
| --- | --- | --- | --- | --- | --- |
| Objetivos (ler, lista) | L (sua disciplina) | L (todas) | L | L | **404** |
| Objetivos (criar, editar, reordenar, desativar) | CLE (sua disciplina) | CLE (sua disciplina) | — (403) | CLE | **404** |
| Avaliações (ler grade) | L (sua disciplina) | L (todas) | L | L | **404** |
| Avaliações (gravar) | E (sua disciplina) | E (sua disciplina) | — (403, CT-24) | E | **404** |
| Fechamento (consultar pendências, fechar) | C (sua disciplina) | C (sua disciplina) | C (pode fechar também) | C | **404** |
| Fechamento (reabrir) | — (403) | — (403) | C (RN-05) | C | **404** |
| Nota calculada (leitura) | L (sua disciplina) | L (todas) | L | L | **404** |

Regras derivadas:
- "Sua disciplina" é determinada pelo vínculo `turma_disciplina.professor_id = sessao.usuarioId`. O serviço resolve a disciplina antes de qualquer leitura ou escrita (ADR-0004).
- CT-21: professor de Arte tenta avaliar objetivo de Matemática → **403** `SEM_PERMISSAO`.
- CT-24: coordenação tenta gravar avaliação → **403** `SEM_PERMISSAO`.
- Professor de outra turma acessa objetivos por UUID direto → **404** (ADR-0004).
- Turma desativada: somente leitura, exceto para a administração (**403** `TURMA_INATIVA`).
- Bimestre fechado: avaliações e objetivos ficam em leitura para o professor (**422** `BIMESTRE_FECHADO`) até reabertura pela coordenação.

## 4. Regras de negócio

O cálculo mora **exclusivamente** em `internal/servico/calculo`. Nenhuma outra camada reimplementa fórmula (regra 2, CLAUDE.md).

### RN-01 — Estados da avaliação

| Estado | Sigla | Entra no numerador | Entra no denominador (`avaliados`) | Conta no total `cadastrados` |
| --- | --- | --- | --- | --- |
| Atingido | `A` | Sim | Sim | Sim |
| Não atingido | `NA` | Não | Sim | Sim |
| Não avaliado | `NAV` | Não | Não | Sim |

`NAV` é o estado inicial de toda avaliação. Ele existe visualmente na grade em tom neutro, nos dois critérios de denominador.

### RN-02 — Nota por disciplina e bimestre (revisada por ADR-0009)

```
O = objetivos ativos da turma naquela disciplina × bimestre
cadastrados = |O|
avaliados   = |{o ∈ O : estado(a,o) ≠ NAV}|

se avaliados == 0        → nota NULA ("—" no boletim, nunca zero)
se criterio = cadastrados → nota = |A| / cadastrados × 10
se criterio = avaliados   → nota = |A| / avaliados   × 10
```

Arredondamento: uma casa decimal, meia unidade para cima (`decimal.Decimal`, nunca `float` — regra 4). Exemplo: 18 ÷ 33 × 10 = 5,4545 → **5,5** (CT-01); 14 ÷ 19 × 10 = 7,3684 → **7,4** (CT-11).

A cobertura ("3 de 46 objetivos avaliados") é exibida ao lado da nota nos dois critérios (ADR-0009, item 4).

### RN-03 — Equivalência com a planilha

Com `criterio_denominador = cadastrados` (padrão) e todos os objetivos avaliados, RN-02 reproduz exatamente o valor da planilha (CT-41, CT-42). Divergência ocorre apenas em bimestre em andamento, quando há `NAV`.

### RN-04 — Efeito do critério `avaliados`

Com `criterio_denominador = avaliados`, objetivos `NAV` não pesam no denominador. A nota parcial é mais favorável ao aluno em andamento, pois reflete só o que foi trabalhado. A cobertura exibida torna isso transparente.

### RN-05 — Fechamento de bimestre

1. O professor solicita o fechamento da disciplina no bimestre.
2. O serviço lista objetivos ativos com pelo menos um `NAV` entre os alunos ativos da turma.
3. Com pendências, o professor pode: (a) desativar os objetivos não trabalhados, ou (b) marcar os `NAV` restantes como `NA` em lote — ambas as ações reduzem as pendências.
4. Com zero pendências, o serviço calcula a nota final de cada aluno, persiste em `nota_fechada` e cria o registro `fechamento`. A nota calculada nunca é diferente do que a tela já mostrava; o fechamento apenas a congela.
5. Reabertura exige perfil de coordenação; gera novo registro de auditoria; os registros de `nota_fechada` do fechamento anterior ficam intocados.
6. Bimestre fechado: avaliações e objetivos ficam em leitura; `PUT /avaliacoes` responde **422** `BIMESTRE_FECHADO`.

### RN-09 — Integridade referencial

- Objetivo renomeado preserva avaliações; o vínculo é por UUID (CT-07).
- Objetivos reordenados não alteram resultado (CT-09).
- Aluno desativado: suas avaliações ficam no banco; a nota dos demais permanece inalterada (CT-08).
- Objetivo desativado sai dos dois conjuntos do cálculo, inclusive retroativamente (CT-06). O serviço de cálculo trata `ativo = false` como ausência de dados.

### RN-10 — Unicidade

| Entidade | Chave única |
| --- | --- |
| Avaliação | `objetivo_turma_id + aluno_id`; `INSERT ... ON CONFLICT DO UPDATE` (CT-32) |
| Fechamento ativo | `(turma_disciplina_id, bimestre_id)` com `situacao = fechado` |

### CT-16 — Critérios configuráveis

Todos os casos CT-01 a CT-11 são executados duas vezes: com `criterio_denominador = cadastrados` e com `criterio_denominador = avaliados`. Os resultados esperados diferem nos casos CT-04 e CT-05; os demais convergem quando não há `NAV`.

## 5. API REST (`/api/v1`, JSON, CSRF em escrita)

Parâmetros de URL obrigatórios para objetivos e avaliações: `bimestreId` e `disciplinaId` (via query string). O seletor de contexto do frontend garante que sempre estão presentes. Respostas de erro seguem o envelope de `docs/arquitetura/api.md`.

### Objetivos — H-301 a H-306 (RF-OBJ-01 a 06)

#### `GET /turmas/{id}/objetivos?bimestreId=&disciplinaId=`

Retorna a lista ordenada de objetivos da combinação turma × disciplina × bimestre, com totais de avaliação por objetivo (para exibir a taxa de êxito na lista):

```json
{
  "disciplina": { "id": "…", "nome": "Matemática" },
  "bimestre": { "id": "…", "numero": 1 },
  "fechamento": null,
  "objetivos": [
    {
      "id": "…",
      "descricao": "Resolver equações de 1º grau",
      "referencia": "MAT-01",
      "ordem": 1,
      "ativo": true,
      "totalAvaliacoes": { "atingidos": 10, "naoAtingidos": 2, "naoAvaliados": 0 },
      "taxaExito": 0.833,
      "criadoPor": { "id": "…", "nome": "Helena Duarte" },
      "criadoEm": "2026-03-01T10:00:00-03:00"
    }
  ],
  "totais": { "ativos": 55, "cadastrados": 57 }
}
```

- `fechamento` é `null` quando o bimestre está aberto; caso fechado, traz `{ "fechadoEm": "…", "fechadoPor": "…" }`.
- Objetivos inativos aparecem com `ativo: false` para que o professor veja o histórico; eles não entram no cálculo.
- Lista limitada por natureza (máximo esperado: ~100 por disciplina/bimestre); não paginada (ADR-0013).

#### `POST /turmas/{id}/objetivos`

Cria um ou vários objetivos (RF-OBJ-06 — colar vários de uma vez, H-302):

```json
{
  "bimestreId": "…",
  "disciplinaId": "…",
  "objetivos": [
    { "descricao": "Ler textos com fluência e compreensão", "referencia": "LP-01" },
    { "descricao": "Identificar a ideia principal de um parágrafo" }
  ]
}
```

- **Conteúdo (opcional na API, obrigatório na tela, D-37):** `"conteudo": { "data": "2026-02-10", "ordem": 1 }` vincula os objetivos criados ao conteúdo diário daquela data e aula, **na mesma transação** (tabela `conteudo_objetivo`). Os vínculos que o conteúdo já tinha são preservados. Erro: **404** `CONTEUDO_NAO_ENCONTRADO` se não houver conteúdo da turma naquela data e aula, dentro do bimestre; nada é criado.
- A `ordem` de cada novo objetivo é atribuída automaticamente como `max(ordem) + 1` na sequência de chegada.
- Retorna **201** com a lista criada no mesmo formato da listagem.
- Erros: **400** `descricao` (1 a 500 caracteres); **422** `BIMESTRE_FECHADO`; **404** se a turma, disciplina ou bimestre forem inacessíveis.

#### `PATCH /objetivos/{id}`

Edita descrição, referência ou ordem (RF-OBJ-03 e RF-OBJ-04):

```json
{ "descricao": "Novo texto", "referencia": "LP-02", "ordem": 3 }
```

- Todos os campos são opcionais; somente os enviados são alterados.
- Editar a descrição de objetivo já avaliado preserva as avaliações (CT-07).
- Reordenar: ao atribuir `ordem = 3`, o serviço abre espaço empurrando os demais (sem "buracos"); a tela envia todas as ordens em lote ou usa arrastar-e-soltar com `PATCH` individual.
- Gera registro de auditoria somente se houve alteração de valor (RNF-15).
- Erros: **400** por campo; **404**; **422** `BIMESTRE_FECHADO`.

#### `DELETE /objetivos/{id}`

Desativa o objetivo (RF-OBJ-05). Não remove fisicamente (ADR-0005):

- O serviço retorna na resposta quantas avaliações saem do cálculo (`avaliacoesAfetadas`) para que a tela apresente confirmação (H-305).
- **204** no sucesso.
- Erros: **404**; **422** `BIMESTRE_FECHADO`.

#### `GET /catalogo-objetivos?busca=&disciplinaId=&pagina=`

Busca no catálogo da escola (RF-OBJ-08 — para reaproveitar entre turmas; prioridade Importante, mas o endpoint é criado no M3 para viabilizar a criação de objetivos por cópia). Paginado (ADR-0013):

```json
{
  "itens": [
    { "id": "…", "descricao": "…", "referencia": "…", "disciplina": { "id": "…", "nome": "…" } }
  ],
  "total": 320, "pagina": 1, "tamanhoPagina": 25
}
```

### Avaliações — H-307 a H-311 (RF-AVA-01 a 05)

#### `GET /turmas/{id}/avaliacoes?bimestreId=&disciplinaId=`

Retorna a grade completa para montar a tela (RF-AVA-02):

```json
{
  "disciplina": { "id": "…", "nome": "Matemática" },
  "bimestre": { "id": "…", "numero": 1 },
  "fechamento": null,
  "criterio": "cadastrados",
  "objetivos": [
    { "id": "…", "descricao": "…", "referencia": "…", "ordem": 1, "ativo": true }
  ],
  "alunos": [
    { "id": "…", "numero": 1, "nome": "Alice Prado", "ativo": true }
  ],
  "avaliacoes": [
    { "objetivoTurmaId": "…", "alunoId": "…", "estado": "A" }
  ],
  "notasPorAluno": [
    { "alunoId": "…", "nota": 7.4, "atingidos": 14, "avaliados": 19, "cadastrados": 19 }
  ],
  "taxaPorObjetivo": [
    { "objetivoTurmaId": "…", "atingidos": 10, "avaliados": 12, "cadastrados": 12 }
  ]
}
```

- `criterio` espelha `escola.criterio_denominador` em vigor, para que a tela possa exibir a memória de cálculo correta.
- `avaliacoes` lista apenas os pares com estado gravado; par ausente equivale a `NAV` (estado inicial implícito — não há linha no banco).
- `nota` é `null` quando `avaliados == 0`; o JSON nunca traz `0` no lugar de `null` (ADR-0002).
- Alunos inativos (com `data_saida` no bimestre) aparecem com `ativo: false`; suas avaliações são exibidas mas não entram no cálculo de taxa do objetivo.
- Grade nunca paginada (ADR-0013); tamanho máximo esperado: 60 objetivos × 30 alunos = 1.800 células (RNF-01).

#### `PUT /avaliacoes`

Grava avaliações em lote (RF-AVA-03, H-308 e H-309 — marcação individual ou linha/coluna inteira):

```json
{
  "turmaId": "…",
  "disciplinaId": "…",
  "bimestreId": "…",
  "alteracoes": [
    { "objetivoTurmaId": "…", "alunoId": "…", "estado": "A" },
    { "objetivoTurmaId": "…", "alunoId": "…", "estado": "NA" }
  ]
}
```

Resposta **200**:

```json
{
  "notasPorAluno": [
    { "alunoId": "…", "nota": 7.4, "atingidos": 14, "avaliados": 19, "cadastrados": 19 }
  ],
  "taxaPorObjetivo": [
    { "objetivoTurmaId": "…", "atingidos": 10, "avaliados": 12, "cadastrados": 12 }
  ]
}
```

- **Idempotente** (CT-32): reenviar o mesmo estado não gera registro de auditoria nem altera o banco.
- **Transacional** (CT-35): um item inválido → nada é gravado; tudo ou nada.
- Upsert: `INSERT ... ON CONFLICT (objetivo_turma_id, aluno_id) DO UPDATE` (CT-32).
- A resposta devolve apenas os totais recalculados dos alunos e objetivos afetados; a tela atualiza as colunas sem nova consulta (RF-AVA-05).
- O cálculo é feito na camada de serviço Go, nunca em SQL de relatório (regra 2).
- Erros:
  - **400** `alteracoes` (lista vazia ou campo inválido em `estado`);
  - **422** `ALUNO_FORA_DA_TURMA` (CT-34): o aluno não é da turma daquele objetivo;
  - **422** `OBJETIVO_FORA_DA_TURMA`: o `objetivoTurmaId` não pertence à turma informada;
  - **422** `BIMESTRE_FECHADO`: bimestre com fechamento ativo;
  - **403** `SEM_PERMISSAO` (CT-21, CT-24);
  - **404** (CT-20).

### Fechamento — RN-05 (H-503, movido de M5 para M3)

#### `GET /turmas/{id}/fechamento?bimestreId=&disciplinaId=`

Consulta o estado do fechamento e lista as pendências `NAV` (pré-requisito para fechar):

```json
{
  "situacao": "aberto",
  "pendenciasNAV": [
    {
      "objetivoId": "…",
      "descricao": "Resolver equações de 2º grau",
      "alunosNAV": [
        { "id": "…", "numero": 3, "nome": "Carlos Melo" }
      ]
    }
  ],
  "totais": { "cadastrados": 57, "avaliados": 55, "comNAV": 2 }
}
```

- `situacao`: `"aberto"`, `"fechado"` ou `"reaberto"`.
- Quando `situacao = "fechado"`, inclui também `{ "fechadoEm": "…", "fechadoPor": { "id": "…", "nome": "…" } }`.

#### `POST /turmas/{id}/fechamento`

Executa o fechamento. Só é aceito quando `pendenciasNAV` estiver vazio (o professor deve tratar as pendências antes, usando `PATCH /objetivos/{id}` para desativar ou `PUT /avaliacoes` para marcar `NA`):

```json
{
  "bimestreId": "…",
  "disciplinaId": "…"
}
```

Resposta **201**:

```json
{
  "id": "…",
  "situacao": "fechado",
  "fechadoPor": { "id": "…", "nome": "Helena Duarte" },
  "fechadoEm": "2026-06-30T17:00:00-03:00",
  "notasFechadas": [
    { "alunoId": "…", "nota": 7.4, "atingidos": 14, "avaliados": 19, "cadastrados": 19, "criterio": "cadastrados" }
  ]
}
```

- Erros: **422** `BIMESTRE_JA_FECHADO`; **422** `NAV_PENDENTE` (ainda há objetivos com `NAV`); **404**.

#### `DELETE /turmas/{id}/fechamento/{fechamentoId}`

Reabre o bimestre. **Somente** perfil `coordenacao` ou `administrador` (RN-05, item 5):

- **204** no sucesso; o registro de `fechamento` tem `situacao` atualizado para `reaberto` e gera auditoria.
- Erros: **403** `SEM_PERMISSAO` (professor tenta reabrir); **404**.

### Catálogo de erros novos do M3

Acrescente ao catálogo em `docs/arquitetura/api.md`:

| Código | Status | Quando |
| --- | --- | --- |
| `OBJETIVO_NAO_ENCONTRADO` | 404 | Objetivo inexistente ou fora do alcance |
| `OBJETIVO_FORA_DA_TURMA` | 422 | `objetivoTurmaId` não pertence à turma informada |
| `ALUNO_FORA_DA_TURMA` | 422 | `alunoId` não é aluno da turma do objetivo (CT-34) |
| `BIMESTRE_FECHADO` | 422 | Tentativa de gravar com fechamento ativo |
| `BIMESTRE_JA_FECHADO` | 422 | Tentativa de fechar bimestre já fechado |
| `NAV_PENDENTE` | 422 | Fechamento solicitado com objetivos `NAV` ainda ativos |
| `FECHAMENTO_NAO_ENCONTRADO` | 404 | Fechamento inexistente ou fora do alcance |

## 6. Telas previstas

| Rota | Tela | Quem acessa | Comportamento |
| --- | --- | --- | --- |
| `/objetivos` | Objetivos da disciplina (H-301 a H-305) | Professor, regente, coordenação (leitura) | Ver abaixo |
| `/avaliacao` | Grade objetivo × aluno (H-307 a H-311) | Professor, regente, coordenação (leitura) | Ver abaixo |

### Tela de objetivos (`/objetivos`)

- Seletor de contexto (turma, disciplina, bimestre) no topo. O seletor pré-seleciona o bimestre corrente e a primeira disciplina vinculada ao professor.
- Lista ordenável por arrastar (RF-OBJ-03). Cada item exibe: número de ordem, referência (se houver), descrição, taxa de êxito da turma (atingidos/avaliados) e estado ativo/inativo.
- **Conteúdos do bimestre (D-37)**: no topo, tabela dos conteúdos diários da turma, do bimestre e da disciplina do contexto (data, aula, conteúdo, objetivos vinculados). **Todo objetivo nasce de um conteúdo**: o botão "Incluir objetivo", no fim da linha, abre o cadastro (descrição + referência opcional) já ligado àquele conteúdo; a disciplina e o bimestre vêm do contexto. Sem conteúdo registrado, a tela orienta a registrá-lo antes na tela de Conteúdo. Com o bimestre fechado, o botão não aparece.
- **Lista "Objetivos do bimestre"**: abaixo da tabela, com ordem, referência, descrição, êxito e as ações de editar, desativar e reativar. Não há mais formulário de objetivo solto.
- **Vários de uma vez** (RF-OBJ-06, H-302): o atalho "Colar vários" saiu da tela com a D-37; o requisito aguarda decisão (D-37, ponto aberto).
- **Editar**: toque na descrição abre campo inline; salva com `PATCH /objetivos/{id}`.
- **Desativar**: confirma com a contagem de avaliações afetadas. Objetivo inativo aparece riscado, com botão "Reativar".
- **Bimestre fechado**: lista em leitura; botão de novo/editar/desativar oculto; aviso "Bimestre encerrado em DD/MM/AAAA".
- **Fechar bimestre** (botão disponível ao professor quando há objetivos): abre o painel de pendências com a lista de `NAV` por objetivo e por aluno. Para cada pendência o professor pode "Desativar objetivo" ou "Marcar todos como NA". Com zero pendências, o botão "Confirmar fechamento" fica disponível.

### Tela de avaliação (`/avaliacao`)

- Grade objetivo × aluno (RF-AVA-02): objetivos nas linhas, alunos nas colunas, espelhando a planilha.
- Primeira coluna fixa: referência + descrição (truncada); primeira linha fixa: número + nome em vertical quando o espaço aperta.
- **Célula**: ciclo `NAV → A → NA → NAV` a cada toque (RF-AVA-01). `NAV` em tom neutro; `A` em verde; `NA` em âmbar (regra 10, CLAUDE.md — nunca só a cor, a célula traz a letra).
- **Marcação em massa** (RF-AVA-04, H-309): toque no cabeçalho da linha → menu "Marcar linha toda como A/NA/NAV"; toque no cabeçalho da coluna → idem para o aluno. Uma única chamada a `PUT /avaliacoes`.
- **Salvamento automático** (RF-AVA-03): a tela envia as alterações em lote (até 400 ms de debounce), com indicação "Salvando…", "Salvo" e "Não salvo — tentar de novo". Sem rede, as marcações ficam na tela marcadas como não salvas.
- **Totais em tempo real** (RF-AVA-05): linha final com a nota parcial de cada aluno (recalculada a cada `PUT`); coluna final com a taxa de êxito do objetivo na turma. A nota exibe a cobertura: "7,4 · 14/19".
- Alvo de toque mínimo de 44 × 44 px (regra 10).
- Navegação por teclado: setas entre células, barra de espaço para avançar o ciclo, `Tab` para o próximo aluno (RNF-12).
- **Bimestre fechado**: grade em leitura; linha com a nota final congelada destacada em fundo diferente; aviso "Fechado em DD/MM/AAAA por Nome".

## 7. Camada de serviço e cálculo

O pacote `internal/servico/calculo` é puro (sem efeitos colaterais, sem I/O). Assinaturas centrais:

```go
// internal/servico/calculo

type CriterioDenominador string
const (
    CriterioCadastrados CriterioDenominador = "cadastrados"
    CriterioAvaliados   CriterioDenominador = "avaliados"
)

type EstadoObjetivo struct {
    Estado string  // "A", "NA", "NAV"
    Ativo  bool
}

type ResultadoNota struct {
    Nota        *decimal.Decimal  // nil se avaliados == 0
    Atingidos   int
    Avaliados   int
    Cadastrados int
}

// CalcNota aplica RN-02 revisada (ADR-0009).
func CalcNota(objetivos []EstadoObjetivo, criterio CriterioDenominador) ResultadoNota

// Arredondar aplica o arredondamento de meia unidade para cima a 1 casa decimal.
// Usa decimal.Decimal; nunca float. Ex.: 5,4545 → 5,5; 7,3684 → 7,4.
func Arredondar(x decimal.Decimal) decimal.Decimal
```

O serviço de avaliação (`internal/servico/avaliacao.go`) lê o critério de `escola.criterio_denominador` e passa para `calculo.CalcNota`. Tela, boletim, quadro de médias e fechamento chamam o mesmo serviço.

Assinaturas do serviço de avaliação (esqueleto, para alinhar repositório e transporte):

```go
// internal/servico

func (s *Servico) ListarObjetivos(ctx context.Context, sess dominio.Sessao,
    turmaID, disciplinaID, bimestreID uuid.UUID) (*dominio.GradeObjetivos, error)

func (s *Servico) CriarObjetivos(ctx context.Context, sess dominio.Sessao,
    turmaID uuid.UUID, req dominio.CriarObjetivosReq) ([]dominio.ObjetivoTurma, error)

func (s *Servico) EditarObjetivo(ctx context.Context, sess dominio.Sessao,
    id uuid.UUID, req dominio.EditarObjetivoReq) (dominio.ObjetivoTurma, error)

func (s *Servico) DesativarObjetivo(ctx context.Context, sess dominio.Sessao,
    id uuid.UUID) (avaliacoesAfetadas int, err error)

func (s *Servico) ListarAvaliacoes(ctx context.Context, sess dominio.Sessao,
    turmaID, disciplinaID, bimestreID uuid.UUID) (*dominio.GradeAvaliacao, error)

func (s *Servico) GravarAvaliacoes(ctx context.Context, sess dominio.Sessao,
    req dominio.GravarAvaliacoesReq) (*dominio.ResultadoAvaliacao, error)

func (s *Servico) ConsultarPendenciasFechamento(ctx context.Context, sess dominio.Sessao,
    turmaID, disciplinaID, bimestreID uuid.UUID) (*dominio.PendenciasFechamento, error)

func (s *Servico) FecharBimestre(ctx context.Context, sess dominio.Sessao,
    turmaID, disciplinaID, bimestreID uuid.UUID) (*dominio.Fechamento, error)

func (s *Servico) ReabrirBimestre(ctx context.Context, sess dominio.Sessao,
    fechamentoID uuid.UUID) error
```

## 8. Testes obrigatórios

### Unidade — camada de cálculo (100% de cobertura, RNF-13)

Todos os casos CT-01 a CT-11 executados em ambos os critérios (`cadastrados` e `avaliados`), totalizando CT-16:

| CT | Cenário | Critério `cadastrados` | Critério `avaliados` |
| --- | --- | --- | --- |
| CT-01 | 18 A em 33 avaliados (0 NAV) | 18/33 × 10 = 5,5 | idem |
| CT-02 | Todos A (0 NAV) | 10,0 | 10,0 |
| CT-03 | Todos NA (0 NAV) | 0,0 | 0,0 |
| CT-04 | Todos NAV | **nula** ("—") | **nula** ("—") |
| CT-05 | 2 A, 1 NA, 43 NAV (46 cadastrados) | 2/46 × 10 = **0,4**; cobertura "3 de 46" | 2/3 × 10 = **6,7**; cobertura "3 de 46" |
| CT-06 | Objetivo desativado após avaliado | sai de ambos os conjuntos; nota recalculada | idem |
| CT-07 | Objetivo renomeado | avaliações preservadas; nota inalterada | idem |
| CT-08 | Aluno desativado no meio do bimestre | nota dos demais inalterada | idem |
| CT-09 | Objetivos reordenados | nenhum valor muda | idem |
| CT-10 | Bimestre sem nota (todos NAV) na média anual | não entra no divisor | idem |
| CT-11 | 14/19 × 10 = 7,3684 | exibe **7,4** | idem |

### Integração — serviço (80% de cobertura, RNF-13)

- Matriz de permissões da seção 3: professor da disciplina, professor de outra disciplina (CT-21), coordenação (CT-24), administração, sem vínculo (CT-20).
- CT-32: avaliação duplicada (upsert); CT-34: aluno de outra turma; CT-35: lote com item inválido → rollback.
- Auditoria: somente se houve alteração de estado; reenvio igual não gera registro.
- Fechamento: com NAV pendente → **422** `NAV_PENDENTE`; sem pendência → cria `fechamento` e `nota_fechada`; reabertura por professor → **403**; por coordenação → sucesso e auditoria.
- `BIMESTRE_FECHADO`: `PUT /avaliacoes` e `POST /objetivos` rejeitados após fechamento.
- Objetivo desativado retroativamente: nota recalculada corretamente.
- Nota nula não vira zero: `nota_fechada.nota IS NULL` quando `avaliados = 0`.
- Critérios: CT-05 diverge entre `cadastrados` (0,4) e `avaliados` (6,7).

### API (transporte)

- Formatos JSON das seções 5 (corpos e respostas).
- 400/403/404/422 com os códigos do catálogo.
- CSRF obrigatório em `POST`/`PUT`/`PATCH`/`DELETE`.

### Frontend

- Ciclo `NAV → A → NA → NAV` na célula da grade.
- Salvamento automático com debounce, erro e tentativa de novo.
- Marcação em massa (linha inteira, coluna inteira) → única chamada `PUT`.
- Totais atualizados em tempo real (nota e cobertura).
- Grade em leitura quando `fechamento` não é `null`.
- Painel de fechamento: lista de pendências, ações "Desativar" e "Marcar NA", botão de confirmação habilitado só com zero pendências.
- Acessibilidade: navegação por teclado, anúncio do estado por extenso ("Atingido", "Não atingido", "Não avaliado").

### Capturas (`docs/telas/m3/`)

- Tela de objetivos: tabela de conteúdos com objetivos vinculados, cadastro do objetivo a partir do conteúdo, lista com taxa de êxito e modo edição inline.
- Grade de avaliação: 57 × 12, preenchida, com totais na linha e coluna finais (temas claro e escuro; tablet e desktop).
- Painel de fechamento: lista de pendências `NAV`; estado pós-fechamento (bimestre encerrado).
- Permissão negada: grade em leitura para coordenação (sem botões de gravar).

## 9. Fora do M3

- **Médias e boletim** (RF-BOL-01 a RF-BOL-06, RN-06 a RN-08): M5. O serviço de cálculo criado no M3 será consumido diretamente por M5.
- **Quadro de médias** (`GET /turmas/{id}/medias`): M5.
- **Alertas pedagógicos** (RF-ANA-05, G3, G6): M5.
- **Catálogo compartilhado e cópia de objetivos** (RF-OBJ-07, RF-OBJ-08): Fase 2.
- **Objetivos recorrentes** (RF-OBJ-09) e **vínculo BNCC** (RF-OBJ-10): Fase 4.
- **Observação por avaliação** (RF-AVA-07) e **histórico visível ao professor** (RF-AVA-08): Fase 3.
- **Objetivos críticos** (RF-AVA-06): M5.
- **Modalidade por notas e mista** (RF-NOT): Fase 2 (ADR-0006; a coluna `modalidade` em `turma_disciplina` já existe).
- **Offline persistente** (RNF-11): Fase 3.

## 10. Definição de pronto do M3

- [ ] Migrações `000006` e `000007` aplicáveis do zero e revertíveis.
- [ ] Pacote `internal/servico/calculo` com 100% de cobertura; CT-01 a CT-11 passando nos dois critérios (CT-16).
- [ ] Cobertura de testes na camada de serviço ≥ 80% (RNF-13).
- [ ] Todos os endpoints da seção 5 funcionando, com os códigos de erro corretos.
- [ ] Matriz de permissões da seção 3 coberta por testes de integração: CT-20, CT-21, CT-24.
- [ ] CT-32, CT-34 e CT-35 passando.
- [ ] Nota nula nunca serializada como `0`; `nota_fechada.nota IS NULL` quando não há avaliados.
- [ ] Fechamento: fluxo completo (verificar pendências, tratar NAV, fechar, reabrir com coordenação) com auditoria.
- [ ] Telas `/objetivos` e `/avaliacao` funcionando em tablet 10" (RNF-10) e passando pela grade 57 × 12 sem travamento (RNF-01 ≤ 1,5 s).
- [ ] `NA` âmbar, nunca vermelho; letra visível em todas as células; alvo 44 × 44 px (regra 10).
- [ ] Capturas de tela em `docs/telas/m3/` (seção 8).
- [ ] `docs/rastreabilidade.md` atualizado com RF-OBJ-01..06, RF-AVA-01..05 e RN-05 marcados como "pronto".
- [ ] `docs/arquitetura/api.md` atualizado com os novos códigos de erro do M3.
- [ ] `docs/arquitetura/modelo-de-dados.md` atualizado com as tabelas criadas neste marco.
