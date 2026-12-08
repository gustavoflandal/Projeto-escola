# Modelo de dados

> Derivado de: Especificação do Alcance, seções "Modelo de dados" e "Modalidades de avaliação › Entidades acrescentadas".
> Itens marcados com **(proposta)** preenchem lacunas da especificação (ver D-10 em [decisoes-pendentes](../produto/decisoes-pendentes.md)) e precisam de validação do `arquiteto`.

## Diagrama

```mermaid
erDiagram
    ESCOLA ||--o{ ANO_LETIVO : possui
    ANO_LETIVO ||--|{ PERIODO : "2 a 6 por ano (M8; 4 no modelo Brasil)"
    ANO_LETIVO ||--|| PERFIL_AVALIACAO : "um por ano (M8)"
    PERFIL_AVALIACAO ||--o{ PERFIL_AVALIACAO_SERIE : "ajustes por série"
    TURMA_DISCIPLINA ||--o{ NOTA_FINAL_AJUSTE : "ajuste da nota final (M8)"
    ALUNO ||--o{ NOTA_FINAL_AJUSTE : "recebe"
    ANO_LETIVO ||--o{ TURMA : possui
    USUARIO ||--o{ TURMA : "rege (regente_id)"
    TURMA ||--o{ TURMA_DISCIPLINA : "cursa"
    DISCIPLINA ||--o{ TURMA_DISCIPLINA : "vinculada"
    USUARIO ||--o{ TURMA_DISCIPLINA : "leciona (professor_id)"
    TURMA ||--o{ ALUNO : matricula
    ALUNO ||--o{ ALUNO_RESPONSAVEL : "tem"
    RESPONSAVEL ||--o{ ALUNO_RESPONSAVEL : "responde por"
    TURMA ||--o{ DIA_LETIVO : calendario
    PERIODO ||--o{ DIA_LETIVO : contem
    DIA_LETIVO ||--o{ CHAMADA : registra
    ALUNO ||--o{ CHAMADA : "presenca"
    TURMA ||--o{ CONTEUDO_DIARIO : registra
    OBJETIVO_CATALOGO ||--o{ OBJETIVO_TURMA : "origem"
    TURMA_DISCIPLINA ||--o{ OBJETIVO_TURMA : aplica
    PERIODO ||--o{ OBJETIVO_TURMA : "no período"
    OBJETIVO_TURMA ||--o{ AVALIACAO : recebe
    ALUNO ||--o{ AVALIACAO : "estado A/NA/NAV"
    TURMA_DISCIPLINA ||--o{ FECHAMENTO : "por período (M3)"
    FECHAMENTO ||--o{ FREQUENCIA_FECHADA : "contagens congeladas (M8b)"
    ALUNO ||--o{ FREQUENCIA_FECHADA : "tem"
    TURMA_DISCIPLINA ||--o{ MODALIDADE_PERIODO : "modalidade por período (M9a)"
    PERIODO ||--o{ MODALIDADE_PERIODO : define
    TURMA_DISCIPLINA ||--o{ INSTRUMENTO : "avaliação por notas (M9a)"
    PERIODO ||--o{ INSTRUMENTO : "no período"
    INSTRUMENTO ||--o{ NOTA_LANCADA : recebe
    ALUNO ||--o{ NOTA_LANCADA : "nota, ausência ou dispensa"
    USUARIO ||--o{ AUDITORIA : "autor"
```

`ANEXO` é polimórfico (`escopo` + `referencia_id`) e se liga a objetivo, avaliação, turma ou conteúdo. Por isso não aparece com FK no diagrama.

## Convenções de esquema

| Regra | Detalhe |
| --- | --- |
| Nomes | `snake_case`, em português, no singular: `objetivo_turma`, `dia_letivo` |
| Chave primária | `id uuid primary key default gen_random_uuid()` |
| Chave estrangeira | `<entidade>_id`, sempre com `references` e índice |
| Datas | `date` para datas letivas; `timestamptz` para momentos de registro |
| Enums | Tipo `enum` do PostgreSQL ou `text` com `check`, espelhado em `internal/dominio` |
| Desativação | `ativo boolean not null default true`; nunca `DELETE` em entidade com histórico |
| Unicidade "entre ativos" | Índice único parcial: `... where ativo` |
| Auditoria de linha | `criado_por`, `criado_em` (e `*_por`/`*_em` específicos) |
| Texto livre | Limites da especificação via `varchar(n)` ou `check (char_length(...) <= n)` |
| Dinheiro (Lastro) | `bigint` em centavos; **nunca** `float`/`real`/`double` |

## Situação da implementação

✅ indica tabela criada em migração.

- **M0 (`000001_fundacao`):** `escola` (com `unica = true`, garantindo uma única linha), `usuario`, `sessao`, `recuperacao_senha`, `auditoria` (com gatilhos que recusam `UPDATE`, `DELETE` e `TRUNCATE`).
- **M1 (`000002_estrutura_escolar`):** `disciplina` (semente com as 8 do boletim), `ano_letivo`, `bimestre` (com `dias_previstos`; renomeada para `periodo` no M7), `turma`, `turma_disciplina` (modalidade restrita a `objetivos`, D-03; a coluna saiu na `000019`, M9a), `aluno` (número único entre ativos), `responsavel` e `aluno_responsavel` (D-07), `dia_letivo` (com `sem_registro_historico`, D-18). Detalhes no [contrato do M1](marcos/m1-estrutura-escolar.md#2-modelo-migração-000002_estrutura_escolar).
- **M5 (sem nova migração):** Quadro de médias, boletim, alertas, G3 e G6 são inteiramente derivados. Para períodos fechados, a nota vem de `nota_fechada` (a fração é refeita das contagens, com o instantâneo do fechamento); para períodos abertos, é calculada ao vivo sobre uma query agregada de `avaliacao` + `objetivo_turma`. Frequência vem de `chamada`. A montagem é do pacote `servico/apuracao` e a conta, de `calculo.CalcLinhaAnual` (M8, T10; antes, `calculo.CalcNota` e `calculo.CalcResultado`). Nenhum valor intermediário é persistido (ADR-0002). Ver [contrato do M5](marcos/m5-medias-boletim.md#3-modelo-de-dados) para a query de suporte.
- **M4 (`000008_anexos`):** `anexo` — tabela polimórfica de evidências e documentos (RF-ANX-01, RF-ANX-02). Campos: `id`, `tipo_vinculo` (`objetivo_turma` | `turma`), `vinculo_id`, `categoria` (`evidencia` | `calendario` | `cronograma` | `geral`), `nome_original`, `nome_armazenado` (derivado do UUID, nunca do nome do arquivo — evita path traversal), `mime_type` (detectado por magic bytes), `tamanho_bytes`, `largura_miniatura` (nulo para não-imagem), `altura_miniatura` (nulo para não-imagem), `excluido_em` (remoção lógica por 30 dias — ADR-0005), `criado_por` (FK `usuario`), `criado_em`. A FK polimórfica não é expressa no banco; o serviço resolve a turma do vínculo antes de qualquer acesso (ADR-0004). Índices: `ix_anexo_vinculo` em `(tipo_vinculo, vinculo_id)`, `ix_anexo_criado_por` em `(criado_por)`, `ix_anexo_ativo` parcial em `(tipo_vinculo, vinculo_id) where excluido_em is null`. Detalhes no [contrato do M4](marcos/m4-anexos.md#2-modelo-de-dados-migração-000008_anexos).
- **M9a (`000019_avaliacao_por_notas`, [ADR-0020](adr/0020-avaliacao-por-prova-na-fase-1.md); RN-11, RN-12, RN-14):** (1) `modalidade_periodo`: uma linha por `turma_disciplina_id + periodo_id` (`uq_modalidade_periodo`), com `modalidade` (`objetivos`, `notas`, `mista`), `peso_objetivos` e `peso_notas` (`numeric(3,2)`, existem se e só se a modalidade é a mista, cada um entre 0 e 1 exclusive, somando 1: `ck_modalidade_periodo_pesos`), `alterado_por` e `alterado_em`; sem linha, vale o padrão do perfil. (2) `instrumento`: `tipo` (`prova`, `trabalho`, `seminario`, `participacao`, `projeto`, `outro`), `referencia` (20), `descricao` (500), `peso` (`numeric(3,1)`, 0,1 a 10,0), `valor_maximo` (`numeric(6,2)`, de 0 exclusive a 1000), `data`, `politica_ausencia` (`zero` ou `fora`), `ativo` (desativação lógica), autoria e data de criação e de atualização; índice parcial `ix_instrumento_vinculo` entre ativos. (3) `nota_lancada`: `valor` (`numeric(6,2)`, `>= 0`), `ausente` e `dispensado`, com `CHECK` de **exatamente um** entre valor, ausência e dispensa (`ck_nota_lancada_situacao`); pendente é a **ausência de linha**; única por `instrumento_id + aluno_id`. Os gatilhos `tg_nota_ate_o_maximo` e `tg_instrumento_maximo_ate_a_nota` recusam nota acima do máximo e redução do máximo abaixo de uma nota lançada (defesa do banco; o serviço confere antes). (4) `perfil_avaliacao` ganha `modalidades` (permitidas), `modalidade_padrao` (dentro das permitidas), `mista_peso_objetivos` e `mista_peso_notas` (padrão 0,50 e 0,50, somando 1). (5) `nota_fechada` ganha as **partes** congeladas: `modalidade`, `peso_objetivos`, `peso_notas`, `notas_numerador` e `notas_denominador` (inteiros em `numeric` **sem precisão**, porque o denominador cresce com o mmc dos máximos) e `instrumentos_avaliados`; a fração existe se e só se algum instrumento foi avaliado, e o período por objetivos não a tem. A nota e o percentual continuam derivados (ADR-0002): só a fração exata das notas é congelada, como as contagens de objetivos. (6) `turma_disciplina` **perde** `modalidade`, `peso_objetivos`, `peso_notas` e `ck_pesos`; o extrator deixou de gravá-los no mesmo commit. As linhas existentes recebem o padrão (`objetivos`, 0,5 e 0,5): nenhum comportamento muda. **`down`:** recusa, com mensagem clara, o que perderia dado: instrumento, nota lançada, período (`modalidade_periodo` ou `nota_fechada`) com modalidade diferente de `objetivos`, e perfil com modalidade padrão, modalidades permitidas ou pesos padrão da mista diferentes do padrão da `000019`. `turma_disciplina` volta como no M1. Testes: `TestMigracao19Reversivel`, `TestMigracao19DownRecusaDadoQuePerderia`, `TestMigracao19Restricoes`, `TestMigracao19FracaoGrande`. Ver [contrato do M9](marcos/m9-avaliacao-por-prova.md#4-modelo-de-dados-e-migrações-000019-a-000021).
- **M8b (`000018_frequencia_fechada`, [ADR-0019](adr/0019-frequencia-por-disciplina.md)):** tabela `frequencia_fechada`, com as **contagens** da chamada congeladas no fechamento (D-73 B): `fechamento_id` (FK), `aluno_id` (FK, índice `ix_frequencia_fechada_aluno`), `escopo` (`disciplina` ou `turma`, `CHECK`), `aulas_dadas` (`> 0`), `faltas_injustificadas` (`F`) e `faltas_justificadas` (`FJ`), com `CHECK (faltas_injustificadas + faltas_justificadas <= aulas_dadas)`. PK `(fechamento_id, aluno_id, escopo)`. **Somente inserção, garantida por gatilho** (`UPDATE` e `DELETE` falham); a reabertura não apaga, e o novo fechamento grava linhas sob o novo `fechamento_id`. `escopo = 'disciplina'` são as aulas da disciplina do fechamento; `escopo = 'turma'`, as aulas sem disciplina (turma com regente). Linha ausente = 0 aula dada no escopo. Guarda alunos ativos e inativos com chamada no período. **O percentual e a frequência total nunca são gravados** (ADR-0002, ADR-0019 itens 4 e 5). O `up` preenche os fechamentos existentes (`situacao = 'fechado'`) com o valor atual; o `down` apaga a tabela e a função do gatilho. Nenhuma outra tabela muda. Ver [contrato do M8b](marcos/m8b-frequencia-por-disciplina.md#3-modelo-de-dados-e-migração-000018).
- **M8 (`000017_escola_sem_parametros`, ADR-0017; T10):** fecha a migração do perfil. (1) Preenche o instantâneo dos fechamentos que ainda não o têm (os feitos entre a `000016` e a `000017`) com o perfil **efetivo** da turma da disciplina: o perfil do ano mais o ajuste da série da turma (o ajuste que cobre `nivel_ensino` e `ano_serie` sobrepõe cada item que traz; `conceitos NULL` herda, `'[]'` substitui), no formato 1 e igual, chave a chave, ao que o Go grava (`TestMigracao17PreencheOInstantaneoNulo`). O instantâneo já gravado não é tocado. (2) `fechamento.perfil_versao` e `fechamento.perfil_efetivo` passam a `NOT NULL`: o serviço grava o instantâneo no mesmo `INSERT` do fechamento. (3) `escola` perde `media_minima`, `frequencia_minima`, `casas_decimais_nota`, `criterio_denominador` e `criterio_media_anual`; ficam `id`, `unica`, `nome`, `cnpj`, `endereco` e `permitir_aula_extra`. Os tipos enum `criterio_denominador` e `criterio_media_anual` continuam, usados pelo perfil. **`down`:** recria as cinco colunas, com o tipo, o padrão e a restrição da `000001`, e os valores do perfil do ano mais recente (ou os padrões do M7, sem ano; uma aprovação acima de 10, que o M7 não guardava, volta ao padrão, e uma com duas casas é arredondada a uma), e libera o `NOT NULL` do instantâneo. As tabelas e as colunas novas do perfil saem no `down` da `000016`. `GET` e `PUT /escola` perdem os cinco campos. O Go calcula tudo pelo perfil: `PerfilDaTurma` para o período aberto e o instantâneo para o fechado.
- **M8 (`000016_perfil_de_avaliacao`, ADR-0017; parte aditiva):** tabelas `perfil_avaliacao` (um por ano letivo, `UNIQUE (ano_letivo_id)`; escala, casas, conversão com `faixas_conversao` em `jsonb`, critérios, média final, aprovação, frequência, expressão com `conceitos` em `jsonb`, ajuste da nota final, `versao` e `travado_em`; `CHECK`s de domínio e cruzados), `perfil_avaliacao_serie` (ajuste por faixa de séries: itens nulos herdam; `CHECK` de ao menos um item; nome único por `lower(nome)`) e `nota_final_ajuste` (uma linha por `turma_disciplina_id + aluno_id`; justificativa não vazia). Colunas novas: `periodo.peso` (`numeric(4,2)`, `ck_periodo_peso`), `turma.nivel_ensino` e `turma.ano_serie` (`ck_turma_serie`: andam juntos), `fechamento.perfil_versao` e `fechamento.perfil_efetivo` (instantâneo no formato 1; anuláveis na `000016` e **`NOT NULL`** desde a `000017`). Alterados: `periodo_numero_check` passa a 1 a 6 e `nota_fechada.nota` a `numeric(5,2)`. A migração copia os parâmetros da escola para um perfil por ano (com `casas_decimais = 1`), trava os anos com avaliação `A`/`NA` ou fechamento e preenche o instantâneo dos fechamentos existentes. As colunas de `escola` continuam na `000016` e saem na `000017_escola_sem_parametros`. Ver [contrato do M8](marcos/m8-perfil-de-avaliacao.md#3-modelo-de-dados-e-migração-000016). **Uso (T8 e T9, 2026-11-14):** o repositório (`internal/repositorio/perfil.go`) lê e grava o perfil com os ajustes por série preservando a diferença entre `conceitos NULL` (herda) e `'[]'` (lista vazia), grava a trava com `UPDATE ... WHERE travado_em IS NULL`, lê a série da turma e o perfil numa leitura (`PerfilDaTurma`), guarda e lê o instantâneo do fechamento e conta o alcance do perfil. `faixas_conversao` e `conceitos` são gravados com **números** JSON (`{"percentualDe": 62.5, "nota": 2.25}`). Todo ano criado pelo serviço nasce com o seu perfil na mesma transação; o extrator da planilha insere o perfil com os padrões (modelo Brasil). O perfil **só é alterado pelo serviço** `perfilavaliacao`, com `FOR UPDATE`; a trava (`travado_em`) é gravada na transação do primeiro `A`/`NA` e do primeiro fechamento e nunca é removida. A `versao` sobe em 1 a cada alteração (perfil, ajustes por série, pesos ou quantidade de períodos); a trava não a muda.
- **M7b (`000015_motor_de_auditoria`, ADR-0018):** a `auditoria` é recriada **particionada**: `LIST (cadeia)` em `permanente` e `acesso`, e cada cadeia por `RANGE (ocorrido_em)` mensal em UTC, com partição `*_padrao` de reserva (o uso dela gera "atenção" na verificação). A chave primária é `(cadeia, ocorrido_em, id)`. `acao` deixa de ser enum e vira `text` com `CHECK` (nove valores); `entidade` passa a aceitar nulo; entram `dispositivo`, `navegador`, `tela`, `alunos_ids` (só ids), `mac_origem`, `sequencia`, `chave` e `selada_em`. Os `CHECK` garantem que acesso só vai para a cadeia `acesso` e que selagem é tudo ou nada. Índices: usuário, entidade, tela e ação, GIN em `alunos_ids`, sequência e parcial dos pendentes de selagem. O gatilho `tg_auditoria_protegida` recusa `DELETE` e `TRUNCATE` (também em cada folha) e só admite o `UPDATE` da selagem única. A migração copia o legado (tela `legado`) e grava a gênese das duas cadeias. Tabelas novas: `auditoria_configuracao` (`tela`, `acao`, `ligado`, `alterado_por`, `alterado_em`; chave `(tela, acao)`), `auditoria_parametros` (linha única: `retencao_acesso_meses` de 1 a 60, `versao` para o bloqueio otimista) e `auditoria_cadeia` (`ultima_sequencia`, `ultima_chave`, `id_segredo`, `atualizada_em`: o estado da cadeia, usado para detectar remoção da cauda e troca de segredo). Detalhes no [contrato do M7b](marcos/m7b-motor-de-auditoria.md#3-modelo-de-dados).
- **M3, fechamento (`000007_fechamento`):** `fechamento` (por `turma_disciplina_id + periodo_id`, guarda situação e datas) e `nota_fechada` (valor congelado por aluno, com o critério em vigor no momento — ADR-0009). Detalhes no [contrato do M3](marcos/m3-objetivos-e-avaliacao.md#2-modelo-de-dados-migrações-000006-e-000007).
- **M3 (`000006_objetivos_e_avaliacao`):** `objetivo_catalogo` (texto reaproveitável), `objetivo_turma` (aplicado a turma × disciplina × período) e `avaliacao` (estado A/NA/NAV por aluno e objetivo; upsert). Detalhes no [contrato do M3](marcos/m3-objetivos-e-avaliacao.md#2-modelo-de-dados-migrações-000006-e-000007).
- **M7 (`000014_bimestre_para_periodo`):** só renomeações, sem mudar dado nem comportamento: tabela `periodo`; colunas `dia_letivo.periodo_id`, `dia_letivo.periodo_corrigido`, `objetivo_turma.periodo_id`, `fechamento.periodo_id`; restrições `periodo_pkey`, `uq_periodo`, `ck_periodo_datas`, `periodo_numero_check`, `periodo_dias_previstos_check`, `periodo_ano_letivo_id_fkey`, `dia_letivo_periodo_id_fkey`, `objetivo_turma_periodo_id_fkey`, `fechamento_periodo_id_fkey`; índice `ix_dia_letivo_periodo`. Ver [contrato do M7](marcos/m7-bimestre-para-periodo.md).
- **M2, aula extra (`000005_aula_extra`):** `escola.permitir_aula_extra` (padrão falso) e `aula.extra` (D-25).
- **D-178 (`000022_conteudo_aplicado`):** `conteudo_aula.aplicado` (boolean, padrão `false`; conteúdos existentes migrados com `true`). Conteúdo aplicado fica somente leitura.
- **M2 (`000004_chamada_e_conteudo`):** `grade_horaria` e `grade_horaria_item` (versão por data), `aula` (unidade de registro, ADR-0015), `chamada` (única por aula e aluno; `FJ` exige justificativa), `conteudo_aula` e `conteudo_disciplina`. Detalhes no [contrato do M2](marcos/m2-chamada-e-conteudo.md#3-modelo-migração-000004_chamada_e_conteudo).
- **M1, revisão 2 (`000003_organizacao_turma`):** `turma.organizacao` e `regente_id` opcional, com a restrição `ck_turma_regente` (ADR-0014). Turmas existentes ficam `unidocente`.

## Entidades da especificação

| Entidade | Campos | Chave única |
| --- | --- | --- |
| `usuario` ✅ | `id`, `nome`, `email`, `senha_hash` (argon2id PHC), `perfil` (`professor`, `coordenacao`, `administrador`), `ativo`, `trocar_senha`, `falhas_login`, `bloqueado_ate`, `ultimo_acesso`, `ultimo_ip`, `criado_em` | `lower(email)` |
| `escola` ✅ | `id`, `nome`, `cnpj`, `endereco`, `logo_anexo_id`, `permitir_aula_extra`. **Desde a `000017` (M8) não tem mais** `media_minima`, `frequencia_minima`, `casas_decimais_nota`, `criterio_denominador` nem `criterio_media_anual`: são do **perfil de avaliação** de cada ano letivo (ADR-0017; [ADR-0009](adr/0009-criterios-de-calculo-configuraveis.md)) | registro único (ADR-0008) |
| `ano_letivo` ✅ | `id`, `ano`, ... | `ano` |
| `periodo` ✅ (era `bimestre`, M7) | `id`, `ano_letivo_id`, `numero` (1–6, M8), `inicio`, `fim`, `dias_previstos`, `peso` (M8) | `ano_letivo_id + numero` |
| `perfil_avaliacao` ✅ (M8, `000016`) | `id`, `ano_letivo_id`, `modelo_origem` (`brasil`, `paraguai`, `argentina`), `versao`, `travado_em`, `escala_minima`, `escala_maxima`, `casas_decimais` (0 a 2), `conversao` (`proporcional`, `tabela`), `faixas_conversao` (jsonb), `criterio_denominador`, `criterio_media_anual`, `media_final` (`simples`, `ponderada`), `nota_aprovacao`, `base_aprovacao` (`exibida`, `exata`), `permite_reprovacao`, `frequencia_minima`, `falta_justificada_conta`, `expressao` (`numero`, `conceito`, `numero_e_conceito`), `conceitos` (jsonb), `ajuste_final` (`desligado`, `limitado`, `livre`), `ajuste_final_limite`, `alterado_por`, `alterado_em`; **M9a (`000019`):** `modalidades` (permitidas), `modalidade_padrao`, `mista_peso_objetivos`, `mista_peso_notas` | `ano_letivo_id` (um perfil por ano) |
| `perfil_avaliacao_serie` ✅ (M8, `000016`) | `id`, `perfil_avaliacao_id`, `nome`, `nivel_ensino` (`fundamental`, `medio`), `ano_de`, `ano_ate`, e os itens que sobrepõem o perfil (nulo herda): `nota_aprovacao`, `base_aprovacao`, `permite_reprovacao`, `expressao`, `conceitos`, `ajuste_final`, `ajuste_final_limite`; ao menos um item preenchido | `perfil_avaliacao_id + lower(nome)` |
| `nota_final_ajuste` ✅ (M8, `000016`) | `id`, `turma_disciplina_id`, `aluno_id`, `nota`, `nota_calculada` (a calculada na hora do ajuste), `justificativa` (1 a 500, não vazia), `ajustado_por`, `ajustado_em`. Nunca apaga a nota calculada (RN-05, D-43) | `turma_disciplina_id + aluno_id` |
| `disciplina` ✅ | `id`, `nome`, `area_conhecimento`, `ordem`, `ativa` | `nome` |
| `turma` ✅ | `id`, `ano_letivo_id`, `nome`, `turno` (`manha`, `tarde`, `integral`), `organizacao` (`unidocente`, `por_disciplina`; ADR-0014), `regente_id` (obrigatório se `unidocente`, nulo se `por_disciplina`: restrição `ck_turma_regente`), `ativa`, `nivel_ensino` e `ano_serie` (série estruturada, M8: nulos ou os dois preenchidos) | `ano_letivo_id + nome` |
| `turma_disciplina` ✅ | `id`, `turma_id`, `disciplina_id`, `professor_id`, `carga_horaria`. **Desde a `000019` (M9a) não tem mais** `modalidade`, `peso_objetivos` nem `peso_notas`: a modalidade é de cada período (`modalidade_periodo`, [ADR-0020](adr/0020-avaliacao-por-prova-na-fase-1.md)) | `turma_id + disciplina_id` |
| `aluno` ✅ | `id`, `turma_id`, `numero`, `nome`, `data_nascimento`, `ativo`, `data_saida`, `observacoes` | `turma_id + numero` **entre ativos** |
| `dia_letivo` ✅ | `id`, `turma_id`, `data`, `periodo_id`, `letivo`, `motivo_nao_letivo`, `sem_registro_historico` (D-18; só a migração marca) | `turma_id + data` |
| `chamada` | `id`, `dia_letivo_id`, `aluno_id`, `estado` (`P`, `F`, `FJ`), `justificativa` (obrigatória se `FJ`), `lancado_por`, `lancado_em` | `dia_letivo_id + aluno_id` |
| `conteudo_diario` | `id`, `turma_id`, `data`, `periodo_id`, `conteudo`, `registrado_por`, `registrado_em` | `turma_id + data` |
| `objetivo_catalogo` | `id`, `descricao`, `disciplina_id`, ... | — |
| `objetivo_turma` | `id`, `turma_disciplina_id`, `periodo_id`, `catalogo_id` (nulo), `descricao` (500), `referencia` (20), `ordem`, `ativo`, `criado_por`, `criado_em` | — |
| `avaliacao` | `id`, `objetivo_turma_id`, `aluno_id`, `estado` (`A`, `NA`, `NAV`; padrão `NAV`), `observacao` (500), `avaliado_por`, `avaliado_em` | `objetivo_turma_id + aluno_id` |
| `anexo` | `id`, `tipo_vinculo` (`objetivo_turma`, `turma`; extensível em migrações futuras para `conteudo`, `avaliacao`), `vinculo_id`, `categoria` (`evidencia`, `calendario`, `cronograma`, `geral`), `nome_original`, `nome_armazenado` (derivado do UUID), `mime_type` (magic bytes), `tamanho_bytes`, `largura_miniatura` (nulo para não-imagem), `altura_miniatura` (nulo para não-imagem), `excluido_em`, `criado_por` FK, `criado_em` | `nome_armazenado` (único) |
| `auditoria` ✅ | Particionada (M7b, ADR-0018): `id` (uuid v7), `cadeia` (`permanente` ou `acesso`), `ocorrido_em`, `usuario_id`, `dispositivo` (uuid), `ip` (inet), `navegador` (300), `tela` (60), `acao` (`acesso`, `cadastro`, `alteracao`, `exclusao`, `impressao`, `exportacao`, `genese`, `corte`, `descarte`), `entidade`, `entidade_id`, `alunos_ids` (uuid[], só ids), `valor_anterior` e `valor_novo` (jsonb), `mac_origem` (HMAC de 32 bytes), `sequencia`, `chave` (32 bytes) e `selada_em` (preenchidos uma única vez pelo selador) | `(cadeia, ocorrido_em, id)`; **somente inserção**, mais a selagem única. Ver a seção abaixo |

### Responsáveis (Fase 1; decidido em D-07)

| Entidade | Campos | Chave única |
| --- | --- | --- |
| `responsavel` ✅ | `id`, `nome` (120), `parentesco` (40, ex.: mãe, pai, avó), `telefone` (20), `email`, `ativo` (autor e data ficam na `auditoria`) | `lower(email)` entre ativos |
| `aluno_responsavel` ✅ | `aluno_id`, `responsavel_id`, `principal` (booleano) | `aluno_id + responsavel_id`; no máximo um `principal` por aluno (índice único parcial `where principal`) |

- **Sem CPF nem endereço** (minimização, LGPD). Esses dados são do responsável **financeiro** e pertencem ao Lastro.
- Um responsável pode ter vários alunos (irmãos), o que evita cadastro duplicado.
- Alterações são auditadas (dado pessoal de terceiros).
- No acoplamento com o Lastro, esta entidade é exposta pela API de leitura ([ADR-0007](adr/0007-lastro-produto-separado.md)).

### Modalidade por notas (Fase 1, M9a; ver D-03, D-39 e a [ADR-0020](adr/0020-avaliacao-por-prova-na-fase-1.md))

| Entidade | Campos | Chave única |
| --- | --- | --- |
| `modalidade_periodo` ✅ (M9a, `000019`) | `id`, `turma_disciplina_id`, `periodo_id`, `modalidade`, `peso_objetivos` e `peso_notas` (só na mista), `alterado_por`, `alterado_em` | `turma_disciplina_id + periodo_id` |
| `instrumento` ✅ (M9a, `000019`) | `id`, `turma_disciplina_id`, `periodo_id`, `tipo`, `referencia`, `descricao`, `peso` (0,1–10,0), `valor_maximo` (até 1000), `data`, `politica_ausencia` (`zero`, `fora`), `ativo`, `criado_por`, `criado_em`, `atualizado_por`, `atualizado_em` | — |
| `nota_lancada` ✅ (M9a, `000019`) | `id`, `instrumento_id`, `aluno_id`, `valor`, `ausente`, `dispensado` (exatamente um entre os três), `lancado_por`, `lancado_em`. Sem observação nesta entrega | `instrumento_id + aluno_id` |
| Acréscimos da `000020` (M9b, recuperação e exame) | `instrumento`: `tipo` aceita `recuperacao` e `exame`; `oportunidade` (1 a 3, só no exame); `periodo_id` e `peso` anuláveis (nulos se e só se `tipo = 'exame'`); ausência sempre `fora` na recuperação e no exame; `UNIQUE (turma_disciplina_id, oportunidade) WHERE tipo = 'exame' AND ativo`. `perfil_avaliacao`: `recuperacao_periodo`, `recuperacao_teto`, `recuperacao_peso_periodo`, `recuperacao_peso_recuperacao`, `recuperacao_elegibilidade`, `exame_oportunidades`, `exame_nota_final`, `exame_nota_aprovacao`, `exame_peso_media`, `exame_peso_exame` (padrão: sem recuperação, sem exame). `perfil_avaliacao_serie`: as mesmas dez, anuláveis; cada bloco sobrepõe inteiro (`num_nulls` 0 ou 4). `nota_fechada`: `recuperacao_numerador` e `recuperacao_denominador` (fração exata da melhor recuperação, `numeric` sem precisão, nula por objetivos). O `down` recusa apagar dado | [Contrato do M9, 4.2](marcos/m9-avaliacao-por-prova.md#42-000020_recuperacao_e_exame-m9b) |
| `politica_recuperacao` (proposta original da especificação) | `id`, `escola_id`, `tipo`, `teto`, `ativa`. **Não será criada como tabela:** no M9b a recuperação e o exame entram como itens do perfil e tipos de instrumento (`000020`, [contrato do M9, 4.2](marcos/m9-avaliacao-por-prova.md#42-000020_recuperacao_e_exame-m9b)) | — |

## Entidades propostas (lacunas — D-10)

| Entidade | Por quê | Campos sugeridos | Fase |
| --- | --- | --- | --- |
| `fechamento` ✅ (migração 000007, M3) | RN-05 congela a nota e permite reabertura auditada | `id`, `turma_disciplina_id`, `periodo_id`, `situacao` (`fechado`\|`reaberto`), `fechado_por`, `fechado_em`, `reaberto_por`, `reaberto_em`, `perfil_versao` e `perfil_efetivo` (instantâneo do perfil efetivo, formato 1; `NOT NULL` desde a `000017`, M8); único ativo por `turma_disciplina_id + periodo_id` | 1 |
| `nota_fechada` ✅ (migração 000007, M3) | Valor congelado por aluno no fechamento | `fechamento_id`, `aluno_id`, `nota` (numeric(5,2) desde a `000016`, nulo = traço), `nota_exata` (numeric(10,4); só registro, fora da média desde a D-63), `atingidos`, `avaliados`, `cadastrados`, `criterio_denominador` (vigente no fechamento; com as contagens, refaz a fração exata do período para a média anual, D-63); PK `(fechamento_id, aluno_id)` — somente inserção. **M9a (`000019`):** mais `modalidade`, `peso_objetivos` e `peso_notas` (mista), `notas_numerador` e `notas_denominador` (fração exata do percentual por notas, inteiros) e `instrumentos_avaliados` | 1 |
| `frequencia_fechada` ✅ (migração 000018, M8b) | Contagens da chamada congeladas no fechamento (RN-05 estendida, D-73 B); o percentual é refeito pelo `calculo` | `fechamento_id`, `aluno_id`, `escopo` (`disciplina`\|`turma`), `aulas_dadas`, `faltas_injustificadas`, `faltas_justificadas`; PK `(fechamento_id, aluno_id, escopo)`; somente inserção (gatilho) | 1 |
| `anexo` ✅ (migração 000008, M4) | Evidências fotográficas e documentos ligados a objetivo ou turma (RF-ANX-01, RF-ANX-02) | `id`, `tipo_vinculo` (`objetivo_turma`\|`turma`), `vinculo_id` (FK polimórfica sem FK declarada), `categoria` (`evidencia`\|`calendario`\|`cronograma`\|`geral`), `nome_original`, `nome_armazenado` (UUID, sem extensão), `mime_type` (detectado por magic bytes), `tamanho_bytes`, `largura_miniatura`, `altura_miniatura` (nulos para documentos), `excluido_em` (remoção lógica), `criado_por`, `criado_em` | 1 |
| `sessao` ✅ (migração 000001) | Sessão em cookie com expiração por inatividade de 8 h | `token_hash` (PK, SHA-256 do token), `usuario_id`, `csrf_token`, `criada_em`, `ultima_atividade`, `ip`, `user_agent` | 1 |
| `recuperacao_senha` ✅ (migração 000001) | Link de 30 min, de uso único | `token_hash` (PK), `usuario_id`, `criado_em`, `expira_em`, `usado_em` | 1 |
| ~~`tentativa_login`~~ | Substituída: o bloqueio usa `usuario.falhas_login` e `usuario.bloqueado_ate` (ADR-0010); o bloqueio fica auditado em `auditoria` | — | — |
| `conteudo_diario_disciplina` **(proposta)** | "Lista de FK" de disciplinas | `conteudo_diario_id`, `disciplina_id` | 2 (RF-CON-03) |

## Regras de integridade que o banco garante

| Regra | Mecanismo |
| --- | --- |
| Aluno único por número entre ativos | `create unique index ... on aluno(turma_id, numero) where ativo` |
| Uma chamada por aluno e dia | `unique(dia_letivo_id, aluno_id)`; gravação por `INSERT ... ON CONFLICT DO UPDATE` (CT-31) |
| Uma avaliação por aluno e objetivo | `unique(objetivo_turma_id, aluno_id)`; upsert (CT-32) |
| `FJ` exige justificativa | `check (estado <> 'FJ' or justificativa is not null)` |
| Concessão: percentual **ou** valor (Lastro) | `check` exclusivo |
| Auditoria imutável | Gatilho que recusa `DELETE`, `TRUNCATE` e todo `UPDATE`, exceto a selagem única (`selada_em` nulo para preenchido, sem mudar o conteúdo). Pendência: `GRANT UPDATE` por coluna no papel da aplicação |

Regras que o banco **não** expressa sozinho, e que são responsabilidade do serviço com teste de integração:
- o aluno avaliado pertence à turma do objetivo (CT-34);
- chamada só em dia com `letivo = true` (CT-33);
- a data do dia letivo cai dentro do período associado.

## Índices (da especificação)

| Índice | Colunas | Finalidade |
| --- | --- | --- |
| `ix_avaliacao_objetivo` | `objetivo_turma_id, aluno_id` (único) | Montar a grade |
| `ix_avaliacao_aluno` | `aluno_id, estado` | Nota por aluno |
| `ix_chamada_dia` | `dia_letivo_id, aluno_id` (único) | Grade de chamada |
| `ix_chamada_aluno_estado` | `aluno_id, estado` | Contar faltas |
| `ix_objetivo_turma` | `turma_disciplina_id, periodo_id, ordem` | Lista ordenada |
| `ix_dia_letivo_turma` | `turma_id, data` (único) | Calendário |
| `ix_anexo_vinculo` | `tipo_vinculo, vinculo_id` | Galeria por objetivo ou turma |
| `ix_anexo_ativo` | `(tipo_vinculo, vinculo_id) where excluido_em is null` | Galeria filtrando excluídos (índice parcial) |
| `ix_anexo_criado_por` | `criado_por` | "Meus anexos" e permissão de exclusão |
| `ix_auditoria_entidade` | `entidade, entidade_id, ocorrido_em` | Histórico |

## Professor regente

"Regente" **não** é um valor de `usuario.perfil`. Ele é derivado de `turma.regente_id`: um usuário de perfil `professor` é regente **daquela** turma. Toda verificação de permissão de regência consulta a turma, nunca o perfil.

Turmas **por disciplina** (6º ao 9º ano, ADR-0014) não têm regente: cada disciplina tem seu professor em `turma_disciplina`, e a coordenação gerencia alunos, responsáveis e calendário. A regra de quem gere a turma fica em `dominio.PodeGerirTurma`, usada por `autorizacao.Acesso.PodeGerir`.
