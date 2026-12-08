# Contrato do Marco M8 — Perfil de avaliação

> Escrito antes do código, em 2026-11-14.
> Derivado de: [ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md) (itens 1, 1b, 2, 3, 4, 5b, 6 e 7 e a tabela "Ordem de entrega"), [ADR-0009](../adr/0009-criterios-de-calculo-configuraveis.md), [ADR-0006](../adr/0006-modalidade-por-turma-disciplina.md), [ADR-0018](../adr/0018-motor-de-auditoria.md) e o [contrato do M7b](m7b-motor-de-auditoria.md) (mínimo obrigatório e catálogo), decisões [D-41](../../produto/decisoes-pendentes.md#d-41--série-estruturada-na-turma-e-regra-por-série-), [D-42](../../produto/decisoes-pendentes.md#d-42--aprovação-compara-a-nota-exibida-ou-a-exata-) e [D-43](../../produto/decisoes-pendentes.md#d-43--nota-final-por-julgamento-do-professor-), lacunas L1 a L10 de [modelos-regionais.md](../../produto/modelos-regionais.md), regras inegociáveis 1 a 7 e 11 do `CLAUDE.md`. Atende RN-02, RN-04 a RN-08 e RF-ADM-04.

Este contrato **detalha** a ADR-0017 sem redecidi-la. As decisões técnicas que a ADR não fixa estão marcadas com 🔧. As perguntas ao responsável estão na [seção 16](#16-perguntas-ao-responsável) e foram respondidas em 2026-11-14 (D-59 a D-62).

## Sumário

1. [Objetivo e critério de pronto](#1-objetivo-e-critério-de-pronto)
2. [O que entra no esquema agora e o que fica para depois](#2-o-que-entra-no-esquema-agora-e-o-que-fica-para-depois)
3. [Modelo de dados e migração `000016`](#3-modelo-de-dados-e-migração-000016)
4. [Cálculo (pacote `calculo`)](#4-cálculo-pacote-calculo)
5. [Perfil efetivo e ajustes por série](#5-perfil-efetivo-e-ajustes-por-série)
6. [Travamento: itens estruturais e de política](#6-travamento-itens-estruturais-e-de-política)
7. [Ajuste da nota final pelo professor (D-43)](#7-ajuste-da-nota-final-pelo-professor-d-43)
8. [Permissões](#8-permissões)
9. [Auditoria](#9-auditoria)
10. [API](#10-api)
11. [Telas](#11-telas)
12. [Garantia do modelo Brasil](#12-garantia-do-modelo-brasil)
13. [Testes obrigatórios](#13-testes-obrigatórios)
14. [Ordem de execução](#14-ordem-de-execução)
15. [Fora do escopo, riscos e defeitos anteriores](#15-fora-do-escopo-riscos-e-defeitos-anteriores)
16. [Perguntas ao responsável](#16-perguntas-ao-responsável)
17. [Documentos a atualizar na entrega](#17-documentos-a-atualizar-na-entrega)
18. [Situação](#18-situação)

---

## 1. Objetivo e critério de pronto

**Objetivo.** Tirar do código e da tabela `escola` todo critério de cálculo e colocá-lo num **perfil de avaliação por ano letivo**, com:
- cálculo em duas etapas (percentual de êxito, depois nota na escala, proporcional ou por tabela de faixas);
- média final simples ou ponderada pelos pesos dos períodos (sem a opção "último período", [D-59](../../produto/decisoes-pendentes.md#d-59-a-d-62--perguntas-do-contrato-do-m8-perfil-de-avaliação-));
- aprovação pela nota exibida ou pela exata (D-42);
- ajustes por faixa de séries e série estruturada na turma (D-41);
- travamento dos itens estruturais na primeira avaliação do ano;
- versão do perfil efetivo guardada no fechamento;
- ajuste da nota final pelo professor (D-43), desligado por padrão;
- modelo Brasil copiado ao criar o ano letivo, e uma tela de configuração para a administração.

Com o modelo Brasil, **nada do que o sistema calcula hoje muda** ([seção 12](#12-garantia-do-modelo-brasil)).

**Critério de pronto.** Todos os itens são verificáveis:

| # | Critério | Como verificar |
| --- | --- | --- |
| P1 | Todos os testes passam, e os casos CT-01 a CT-18 mantêm as **mesmas entradas e os mesmos valores esperados** | `make test-go` e `make test-web` com `ALCANCE_BANCO_TESTE_URL`: **0 ignorados**. Revisão do diff de `calculo_test.go` pelo `guardiao-calculo`: nenhum literal de entrada ou de resultado muda |
| P2 | O pacote `calculo` e o pacote `servico/perfil` com **100% de cobertura**; os serviços alterados com pelo menos 80% (RNF-13) | `go test -cover` |
| P3 | **Equivalência sobre o banco de demonstração:** o banco migrado do M7b para o M8 responde igual à linha de base | `ferramentas/equivalencia` ([12.3](#123-equivalência-sobre-o-banco-de-demonstração)): diferença vazia |
| P4 | **Oráculo exaustivo:** a nota e a média do pacote novo, com o perfil Brasil, são iguais às da implementação do M7 congelada | `TestEquivalenciaOraculoNota` e `TestEquivalenciaOraculoMedia` |
| P5 | Nenhum critério fixo no código: sem a constante `dez`, sem `escalaMinima`/`escalaMaxima` no painel, sem `Round(1)` no cálculo de nota e sem vetor `[4]` de períodos | Busca no diff e revisão do `guardiao-calculo` |
| P6 | A migração `000016` sobe e desce, e copia os parâmetros da escola para o perfil de cada ano | `TestMigracao16Reversivel`, `TestMigracao16CopiaParametros` |
| P7 | Toda rota nova está no catálogo de auditoria, e o mínimo cobre as entidades novas | `TestTodaRotaTemTelaEAcao`, `TestCelulasObrigatoriasCobremEntidades`, `TestMinimoPorEntidade` |
| P8 | Capturas em `docs/telas/m8/` e capturas de **todos** os módulos atualizadas (`--todos`) | Catálogo `ferramentas/telas/telas.mjs` |
| P9 | Documentos da [seção 17](#17-documentos-a-atualizar-na-entrega) atualizados | Revisão da entrega |

---

## 2. O que entra no esquema agora e o que fica para depois

**Decisão** 🔧: **o esquema do M8 só tem as colunas que o M8 usa.** Recuperação, pendência (D-44), informe (D-45), modalidades, tipos de instrumento, idioma, vocabulário e documento do aluno entram nas migrações dos seus marcos. Há quatro motivos:
1. **Coluna sem efeito é armadilha.** O caso já existe: `escola.casas_decimais_nota` está no banco e na tela desde o M0, aceita 0 a 2, e o cálculo a ignora (o arredondamento é sempre de uma casa). O administrador acha que configurou e não configurou.
2. **A forma ainda não está decidida.** A D-44 e a D-45 têm o detalhe previsto para o contrato do M9. Uma coluna criada agora provavelmente estaria errada.
3. **Migração é barata.** Não há escola usando o sistema nem dado real a preservar (o mesmo argumento do item 15 da ADR-0017).
4. **Simplicidade** (RNF-05): a tela e a validação ficam do tamanho do que funciona.

O requisito "Paraguai e Argentina cabem sem migração nova" vale para o **cálculo**: escala 1–5 com tabela de faixas, escala 1–10, ciclo só com conceito e série sem reprovação entram já no M8, **com efeito e com teste**.

| Item da ADR-0017, item 1 | Marco | No M8 |
| --- | --- | --- |
| Escala (mínima, máxima, casas) e nota de aprovação | **M8** | Colunas, cálculo e tela |
| Forma de conversão (proporcional, tabela de faixas) | **M8** | Colunas, cálculo e tela |
| Média final (simples ou ponderada; D-59) | **M8** | Coluna, cálculo e tela |
| Frequência mínima e "falta justificada conta" | **M8** | Colunas, cálculo e tela |
| Quantidade de períodos (2 a 6) e peso | **M8** | `periodo` (linhas e `peso`), cálculo e tela. A quantidade é o número de linhas de `periodo` 🔧 |
| Expressão do resultado e tabela de conceitos (ADR-0017, 1b) | **M8** | Colunas, cálculo de exibição e tela |
| Promoção sem reprovação (ADR-0017, 1b) | **M8** | Coluna, cálculo e tela |
| Ajuste da nota final (5b) | **M8** | Colunas, tabela `nota_final_ajuste`, cálculo e tela |
| Recuperação e exame final (5) | M9 | Não existe no esquema. A tela não mostra |
| Pendência de disciplina (D-44) e informe descritivo (D-45) | M9 | Não existe no esquema |
| Modalidades permitidas e tipos de instrumento | M9 | Continua o `CHECK (modalidade = 'objetivos')` de `turma_disciplina` |
| Idioma, nome do período e nome da série | M10 | Não existe no esquema. O texto exibido continua "bimestre" ([15.2](#152-riscos)) |
| Tipo de documento do aluno | M11 | Não existe no esquema |
| Modelos Paraguai e Argentina, com a marca "a confirmar" | M11 | `modelo_origem` aceita só `brasil` na API. O `CHECK` já reserva os três códigos |

---

## 3. Modelo de dados e migração `000016`

Migração `000016_perfil_de_avaliacao` (`up` e `down`). Consultas parametrizadas, como sempre (regra 8).

🔧 **Fatiamento (2026-11-14).** O código anterior à T10 ainda lê `escola.media_minima` e grava fechamentos sem instantâneo. Aplicar tudo de uma vez quebraria a suíte inteira. Por isso a mudança sai em **duas migrações**, sem alterar o modelo final descrito nesta seção:

| Migração | Tarefa | O que faz |
| --- | --- | --- |
| `000016_perfil_de_avaliacao` | T4 | **Aditiva:** passos 1 a 6 da [3.8](#38-ordem-do-up). `fechamento.perfil_versao` e `perfil_efetivo` nascem **anuláveis** (os fechamentos existentes são preenchidos); as colunas de `escola` ficam |
| `000017_escola_sem_parametros` | T10 | Preenche os instantâneos ainda nulos, aplica `SET NOT NULL` e remove as colunas de `escola`. O `down` recria as colunas a partir do perfil (regra do `down` da 3.8) |

Onde esta seção diz "`NOT NULL`" para `perfil_versao` e `perfil_efetivo` ([3.5](#35-fechamento-e-nota_fechada-alteradas)) ou fala das colunas que saem de `escola` ([3.7](#37-escola-alterada)), vale o estado final, depois da `000017`.

### 3.1 `perfil_avaliacao` (nova)

Um perfil por ano letivo, criado na mesma transação do ano ([10.3](#103-anos-letivos)).

| Coluna | Tipo | Nulo | Padrão (modelo Brasil) | Restrição |
| --- | --- | --- | --- | --- |
| `id` | `uuid` PK | não | `gen_random_uuid()` | — |
| `ano_letivo_id` | `uuid` FK `ano_letivo` | não | — | `UNIQUE` |
| `modelo_origem` | `varchar(20)` | não | `'brasil'` | `CHECK IN ('brasil','paraguai','argentina')` |
| `versao` | `integer` | não | `1` | `> 0`. Sobe a cada alteração; serve ao bloqueio otimista e ao fechamento 🔧 |
| `travado_em` | `timestamptz` | sim | `NULL` | Momento da primeira avaliação do ano ([seção 6](#6-travamento-itens-estruturais-e-de-política)) |
| `escala_minima` | `numeric(5,2)` | não | `0` | `0 ≤ mínima < máxima ≤ 100` 🔧 |
| `escala_maxima` | `numeric(5,2)` | não | `10` | idem |
| `casas_decimais` | `smallint` | não | `1` | `BETWEEN 0 AND 2` |
| `conversao` | `varchar(20)` | não | `'proporcional'` | `CHECK IN ('proporcional','tabela')` |
| `faixas_conversao` | `jsonb` | não | `'[]'` | `jsonb_typeof = 'array'`; `(conversao = 'tabela') = (jsonb_array_length > 0)` |
| `criterio_denominador` | enum `criterio_denominador` | não | `'cadastrados'` | O enum do M0 é reaproveitado |
| `criterio_media_anual` | enum `criterio_media_anual` | não | `'nota_exata'` | idem |
| `media_final` | `varchar(20)` | não | `'simples'` | `CHECK IN ('simples','ponderada')` (D-59) |
| `nota_aprovacao` | `numeric(5,2)` | não | `6.00` | `BETWEEN escala_minima AND escala_maxima` |
| `base_aprovacao` | `varchar(10)` | não | `'exibida'` | `CHECK IN ('exibida','exata')` (D-42) |
| `permite_reprovacao` | `boolean` | não | `true` | — |
| `frequencia_minima` | `numeric(4,1)` | não | `75.0` | `BETWEEN 0 AND 100` |
| `falta_justificada_conta` | `boolean` | não | `true` | `true` é a D-05 de hoje |
| `expressao` | `varchar(20)` | não | `'numero'` | `CHECK IN ('numero','conceito','numero_e_conceito')` |
| `conceitos` | `jsonb` | não | `'[]'` | `jsonb_typeof = 'array'`; `expressao = 'numero' OR jsonb_array_length > 0` |
| `ajuste_final` | `varchar(10)` | não | `'desligado'` | `CHECK IN ('desligado','limitado','livre')` (D-43) |
| `ajuste_final_limite` | `numeric(5,2)` | sim | `NULL` | `(ajuste_final = 'limitado') = (limite IS NOT NULL)`; `limite > 0` |
| `alterado_por` | `uuid` FK `usuario` | sim | — | Nulo na migração |
| `alterado_em` | `timestamptz` | não | `now()` | — |

**Listas em `jsonb`** 🔧. As faixas e os conceitos são lidos e gravados inteiros, sempre pelo serviço, e nunca consultados por SQL (a regra 2 proíbe cálculo em SQL de relatório). Duas tabelas filhas não trariam ganho. O serviço valida o conteúdo ([10.2](#102-perfil-de-avaliação)); o banco só garante que é uma lista.

Formatos:
```jsonc
// faixas_conversao: percentual de êxito em pontos percentuais (0 a 100, até 2 casas) → nota
[ { "percentualDe": 0, "nota": 1 }, { "percentualDe": 60, "nota": 2 }, { "percentualDe": 70, "nota": 3 },
  { "percentualDe": 80, "nota": 4 }, { "percentualDe": 90, "nota": 5 } ]
// conceitos: a partir de qual nota exibida vale cada rótulo
[ { "notaDe": 1, "rotulo": "No alcanzó" }, { "notaDe": 4, "rotulo": "En proceso" }, { "notaDe": 6, "rotulo": "Alcanzado" },
  { "notaDe": 8, "rotulo": "Avanzado" }, { "notaDe": 10, "rotulo": "Destacado" } ]
```

O rótulo é **texto digitado pela escola**, como o nome de uma disciplina. Ele não passa pelo dicionário e não é traduzido (ADR-0017, item 11).

### 3.2 `perfil_avaliacao_serie` (nova): ajustes por faixa de séries

| Coluna | Tipo | Nulo | Significado |
| --- | --- | --- | --- |
| `id` | `uuid` PK | não | — |
| `perfil_avaliacao_id` | `uuid` FK | não | — |
| `nome` | `varchar(60)` | não | Ex.: "1º ciclo". Único no perfil (`lower(nome)`) |
| `nivel_ensino` | `varchar(20)` | não | `fundamental` ou `medio` ([3.4](#34-turma-série-estruturada)) |
| `ano_de`, `ano_ate` | `smallint` | não | `1 ≤ ano_de ≤ ano_ate ≤ 9` |
| `nota_aprovacao` | `numeric(5,2)` | sim | Nulo = herda do perfil do ano |
| `base_aprovacao` | `varchar(10)` | sim | idem |
| `permite_reprovacao` | `boolean` | sim | idem |
| `expressao` | `varchar(20)` | sim | idem |
| `conceitos` | `jsonb` | sim | idem. Quando presente, **substitui** a lista do ano (não mistura) |
| `ajuste_final` | `varchar(10)` | sim | idem |
| `ajuste_final_limite` | `numeric(5,2)` | sim | Só com `ajuste_final = 'limitado'` |

`CHECK` de que pelo menos um item de sobreposição não é nulo (ajuste vazio não existe). Os mesmos `CHECK` de domínio da [3.1](#31-perfil_avaliacao-nova) valem para os itens presentes. **Faixas não se sobrepõem** dentro do mesmo nível: o serviço confere na transação, com o perfil travado por `SELECT … FOR UPDATE` 🔧. Por isso não há regra de precedência entre ajustes ([seção 5](#5-perfil-efetivo-e-ajustes-por-série)).

### 3.3 `periodo` (alterada)

| Mudança | Detalhe |
| --- | --- |
| `periodo_numero_check` | De `BETWEEN 1 AND 4` para `BETWEEN 1 AND 6` (ADR-0017, item 14) |
| `peso numeric(4,2) NOT NULL DEFAULT 1` | `ck_periodo_peso CHECK (peso > 0 AND peso <= 10)`. Usado só pela média `ponderada` |

A quantidade de períodos é a quantidade de linhas do ano 🔧: guardá-la também no perfil criaria duas fontes para o mesmo número. O serviço exige de 2 a 6 períodos.

### 3.4 `turma` (alterada): série estruturada

| Coluna | Tipo | Nulo | Restrição |
| --- | --- | --- | --- |
| `nivel_ensino` | `varchar(20)` | sim | `CHECK IN ('fundamental','medio')` |
| `ano_serie` | `smallint` | sim | `BETWEEN 1 AND 9`; `CHECK ((nivel_ensino IS NULL) = (ano_serie IS NULL))` |

Os códigos são internos e em português (regra 11). Eles cobrem os três países sem migração 🔧:
- Brasil: fundamental 1 a 9, médio 1 a 3;
- Paraguai: *Educación Escolar Básica* 1 a 9 (`fundamental`), *Media* 1 a 3 (`medio`);
- Argentina: *primaria* 1 a 7 (`fundamental`), *secundaria* 1 a 6 (`medio`).

O nome exibido ("4º ano", "4.º grado") vem do vocabulário do M10. No M8, a tela mostra o nome brasileiro.

A série é **opcional**, com duas exceções ([5.3](#53-série-obrigatória-e-série-travada)). As turmas existentes ficam sem série.

### 3.5 `fechamento` e `nota_fechada` (alteradas)

| Mudança | Detalhe |
| --- | --- |
| `fechamento.perfil_versao integer NOT NULL` | A `versao` do perfil no momento do fechamento. 🔧 Anulável na `000016`; `NOT NULL` na `000017` |
| `fechamento.perfil_efetivo jsonb NOT NULL` | 🔧 (anulável na `000016`, `NOT NULL` na `000017`) **Instantâneo do perfil efetivo** usado no fechamento, já resolvido para a série da turma (ADR-0017, 1b e item 6), no formato `{"formato": 1, …}` 🔧 |
| `nota_fechada.nota` | De `numeric(4,1)` para `numeric(5,2)`, para caber escala até 100 com 2 casas. Os valores existentes não mudam |

**Por que um instantâneo e não uma tabela de versões** 🔧: o fechamento precisa do perfil **efetivo** (perfil do ano mais o ajuste da série), e a série ou os ajustes podem mudar depois. O instantâneo torna o período fechado independente de tudo o que vem depois. O histórico de cada versão do perfil já está na auditoria, que é obrigatória para ele. Uma tabela de versões duplicaria esse histórico sem uso presente.

#### Formato 1 do instantâneo 🔧 (2026-11-14)

Uma chave por campo de `PerfilEfetivo` ([4.1](#41-tipos)), em camelCase português. O SQL da `000016` monta este JSON e o codificador Go (`servico/perfil.CodificarInstantaneo`, T7) grava **o mesmo**:

```json
{"formato": 1, "escalaMinima": "0", "escalaMaxima": "10", "casas": 1,
 "conversao": "proporcional", "faixas": [],
 "denominador": "cadastrados", "mediaAnual": "nota_exata", "mediaFinal": "simples",
 "notaAprovacao": "6", "baseAprovacao": "exibida", "permiteReprovacao": true,
 "frequenciaMinima": "75", "faltaJustificadaConta": true,
 "expressao": "numero", "conceitos": [],
 "ajuste": "desligado", "limiteAjuste": null}
```

| Chave | Tipo JSON e representação |
| --- | --- |
| `formato` | número inteiro, sempre `1`. Mudança de formato sobe o número |
| `escalaMinima`, `escalaMaxima`, `notaAprovacao`, `frequenciaMinima` | **string** decimal canônica |
| `casas` | número inteiro (0 a 2) |
| `conversao`, `denominador`, `mediaAnual`, `mediaFinal`, `baseAprovacao`, `expressao`, `ajuste` | string com o código do banco (`proporcional`/`tabela`, `cadastrados`/`avaliados`, `nota_exata`/`nota_arredondada`, `simples`/`ponderada`, `exibida`/`exata`, `numero`/`conceito`/`numero_e_conceito`, `desligado`/`limitado`/`livre`) |
| `permiteReprovacao`, `faltaJustificadaConta` | booleano |
| `limiteAjuste` | string decimal canônica, ou `null` (a chave **sempre** existe) |
| `faixas` | lista na ordem do perfil de `{"percentualDe": "<string>", "nota": "<string>"}`; vazia na `proporcional` |
| `conceitos` | lista na ordem do perfil de `{"notaDe": "<string>", "rotulo": "<texto>"}`; vazia se não houver |

- **Decimais como string, e não como número JSON:** `jsonb` e `encoding/json` não preservam a escala de um número de forma igual (`7.40` contra `7.4`), e ler um número em `float64` perde exatidão. A string é lida direto em `decimal.Decimal`, sem passar por ponto flutuante (regra 4). **Forma canônica:** sem zeros à direita, sem expoente e `"0"` para zero (`trim_scale` no PostgreSQL; `decimal.String()` no Go). `"7.40"` nunca aparece.
- **`percentualDe` em pontos percentuais** (0 a 100, até 2 casas), igual a `faixas_conversao` do banco, e **não** em fração. O tipo `FaixaConversao.PercentualDe` do cálculo é uma fração de 0 a 1 ([4.1](#41-tipos)): o codificador Go divide por 100 ao gravar e multiplica ao ler. Assim o SQL da migração apenas copia o valor do banco.
- **Comparação da T8 (`TestInstantaneoMigradoIgualAoDoGo`)**: valor a valor depois de decodificar o JSON, e não por texto. A ordem das chaves do objeto é irrelevante (o `jsonb` as reordena); a ordem das listas `faixas` e `conceitos` é a do perfil e conta.
- O instantâneo guarda o **perfil efetivo**, e não notas: a D-63 não o afeta.

O repositório devolve o instantâneo como `json.RawMessage`; quem o converte para o tipo do cálculo é o pacote `servico/perfil` ([4.1](#41-tipos)), para que o repositório não dependa do serviço.

### 3.6 `nota_final_ajuste` (nova)

| Coluna | Tipo | Nulo | Restrição |
| --- | --- | --- | --- |
| `id` | `uuid` PK | não | É o `entidade_id` da auditoria |
| `turma_disciplina_id` | `uuid` FK | não | — |
| `aluno_id` | `uuid` FK | não | `UNIQUE (turma_disciplina_id, aluno_id)` |
| `nota` | `numeric(5,2)` | não | A nota final ajustada |
| `nota_calculada` | `numeric(5,2)` | não | A nota calculada (exibida) no momento do ajuste, para a memória de cálculo |
| `justificativa` | `varchar(500)` | não | `CHECK (char_length(btrim(justificativa)) > 0)` |
| `ajustado_por` | `uuid` FK `usuario` | não | — |
| `ajustado_em` | `timestamptz` | não | — |

Uma linha por aluno × disciplina, com `INSERT … ON CONFLICT DO UPDATE`. Retirar o ajuste apaga a linha. O histórico completo (valor anterior, valor novo, justificativa, autor) fica na auditoria, que é obrigatória, encadeada e somente de inserção 🔧. A nota calculada **nunca é gravada como nota**: `nota_calculada` é só a referência do momento do ajuste, e o boletim sempre recalcula a atual (regra 1).

### 3.7 `escola` (alterada)

Saem `media_minima`, `frequencia_minima`, `casas_decimais_nota`, `criterio_denominador` e `criterio_media_anual` (ADR-0017, item 1). Ficam os dados institucionais e `permitir_aula_extra`. Os tipos enum continuam, usados pelo perfil.

### 3.8 Ordem do `up`

1. Criar `perfil_avaliacao`, `perfil_avaliacao_serie` e `nota_final_ajuste`.
2. Alterar `periodo` (restrição e `peso`) e `turma` (série).
3. **Copiar os parâmetros:** um perfil para cada `ano_letivo`, com `modelo_origem = 'brasil'`, `versao = 1` e:
   - `nota_aprovacao`, `frequencia_minima`, `criterio_denominador` e `criterio_media_anual` **copiados de `escola`**;
   - `casas_decimais = 1`, **e não o valor da coluna** 🔧. O cálculo sempre arredondou a uma casa e ignorou `casas_decimais_nota`. Copiar a coluna mudaria o comportamento de uma escola que a tenha alterado;
   - escala 0–10, `proporcional`, `simples`, `exibida`, reprovação permitida, falta justificada contando, expressão `numero` e ajuste `desligado`: o comportamento de hoje.
4. **Travar** os perfis dos anos que já têm avaliação `A` ou `NA` ou fechamento: `travado_em = now()`.
5. Alargar `nota_fechada.nota`.
6. **Preencher o instantâneo** dos fechamentos existentes com o perfil do seu ano, montado por `jsonb_build_object` no [formato 1](#formato-1-do-instantâneo--2026-11-14). 🔧 **Sem `SET NOT NULL` na `000016`:** as colunas ficam anuláveis até a `000017`. O teste `TestInstantaneoMigradoIgualAoDoGo` (T8) exige que o JSON montado pelo SQL seja igual, chave a chave, ao que o Go grava.
7. 🔧 **Fora da `000016`.** Na `000017` (T10): preencher os instantâneos ainda nulos, aplicar `SET NOT NULL` e remover as colunas de `escola`.

**`down` da `000016`:** como as colunas de `escola` não saem nela, o `down` só remove tabelas e colunas novas, volta a restrição de `periodo` para 1–4 e `nota_fechada.nota` para `numeric(4,1)`. **`down` da `000017`:** recria as colunas de `escola` com os valores do perfil do ano mais recente (ou o padrão, sem ano), remove as colunas e tabelas novas e volta a restrição de `periodo` para 1–4. O `down` da `000016` **falha com mensagem clara** (`RAISE EXCEPTION`) se houver período de número 5 ou 6, ou nota fechada com mais de uma casa decimal, em vez de perder dado. O `TestMigracao16Reversivel` cobre o caminho feliz e `TestMigracao16DownRecusaDadoQuePerderia`, a recusa.

**Sem ano letivo cadastrado**, os parâmetros da escola não têm para onde ir e se perdem. É aceitável porque nenhuma escola usa o sistema; fica registrado nos [riscos](#152-riscos).

---

## 4. Cálculo (pacote `calculo`)

O pacote continua **puro**, sem banco e sem `dominio`. Ele recebe o perfil efetivo e não sabe de onde ele veio (ADR-0017, 1b). Toda nota, média, conceito, resultado e validação de ajuste da aplicação sai daqui (regra 2). As assinaturas são ilustrativas; os nomes e as regras são o contrato.

### 4.1 Tipos

```go
type FormaConversao string  // "proporcional" | "tabela"
type FormaMediaFinal string // "simples" | "ponderada" (D-59: sem "ultimo_periodo")
type BaseAprovacao string   // "exibida" | "exata"  (D-42)
type Expressao string       // "numero" | "conceito" | "numero_e_conceito"
type ModoAjuste string      // "desligado" | "limitado" | "livre"  (D-43)

type FaixaConversao struct {
    PercentualDe decimal.Decimal // fração de 0 a 1, limite inferior inclusivo
    Nota         decimal.Decimal
}

type Conceito struct {
    NotaDe decimal.Decimal // limite inferior inclusivo, sobre a nota exibida
    Rotulo string
}

// PerfilEfetivo é o perfil do ano já combinado com o ajuste da série da turma.
type PerfilEfetivo struct {
    EscalaMinima, EscalaMaxima decimal.Decimal
    Casas                      int32
    Conversao                  FormaConversao
    Faixas                     []FaixaConversao // ordenadas; vazias na proporcional
    Denominador                CriterioDenominador
    MediaAnual                 CriterioMedia
    MediaFinal                 FormaMediaFinal
    NotaAprovacao              decimal.Decimal
    BaseAprovacao              BaseAprovacao
    PermiteReprovacao          bool
    FrequenciaMinima           decimal.Decimal
    FaltaJustificadaConta      bool
    Expressao                  Expressao
    Conceitos                  []Conceito
    Ajuste                     ModoAjuste
    LimiteAjuste               *decimal.Decimal
}

// Validar confere as invariantes da seção 10.2. O serviço chama antes de gravar;
// o cálculo assume um perfil válido.
func (p PerfilEfetivo) Validar() []ErroCampo
```

`PerfilBrasil()` **não** existe no pacote `calculo`: o modelo é um dado copiado para o banco, definido em `servico/perfil/modelos.go`. Os testes do pacote usam uma fixture própria, `perfilBrasilDeTeste()`, com os mesmos valores.

### 4.2 Etapa 1: percentual de êxito

```go
type Percentual struct {
    Valor                             *big.Rat // fração exata; nil quando avaliados == 0 (D-15, D-63)
    Atingidos, Avaliados, Cadastrados int
}

func PercentualObjetivos(objetivos []EstadoObjetivo, c CriterioDenominador) Percentual
```

- As contagens seguem a RN-02 revisada pela ADR-0009, sem mudança: só objetivos ativos; `NAV` pesa no denominador `cadastrados`.
- `Valor = atingidos ÷ denominador`, como **fração exata** (`big.Rat`, D-63). Nada é truncado antes do arredondamento final.
- `avaliados == 0` → `Valor = nil`, nos dois critérios.

### 4.3 Etapa 2: nota na escala

```go
type Nota struct {
    Exata   *big.Rat        // fração exata, antes do arredondamento (D-63)
    Exibida decimal.Decimal // ArredondarRacional(Exata, p.Casas)
}

func Arredondar(x decimal.Decimal, casas int32) decimal.Decimal    // meia unidade para cima
func ArredondarRacional(x *big.Rat, casas int32) decimal.Decimal  // idem, sobre a fração exata (D-63)
func NotaNaEscala(percentual *big.Rat, p PerfilEfetivo) Nota      // percentual em fração exata (D-63)
func NotaDoPeriodo(objetivos []EstadoObjetivo, p PerfilEfetivo) (Percentual, *Nota) // nil quando Valor é nil
```

- **Proporcional:** `Exata = mín + % × (máx − mín)`, em fração exata. Com o perfil Brasil (`mín = 0`, `máx = 10`), é `atingidos × 10 ÷ denominador`, o mesmo valor da `calculo.RazaoExata` de hoje (D-63), e a nota exibida é a mesma do `CalcNota` (`TestD63_RazaoArredondadaIgualNota`).
- **Tabela de faixas:** `Exata` é a nota da faixa cujo `PercentualDe` é o maior que não passa do percentual. **Bordas** 🔧 (a proposta de modelos-regionais.md, seção 5, fica decidida aqui):
  - o limite inferior é inclusivo e o superior, exclusivo;
  - a última faixa inclui 100%;
  - a primeira faixa começa obrigatoriamente em 0%, então todo percentual cai numa faixa.
- **Exatidão da borda:** o percentual é uma fração exata, e o limite (no máximo 2 casas em pontos percentuais) também vira fração exata. A comparação é exata, sem truncamento, com qualquer quantidade de objetivos 🔧 (D-63).
- **Arredondamento:** `ArredondarRacional(x, casas)` = piso(x × 10^casas + ½) ÷ 10^casas, meia unidade para cima sobre a fração exata (regra 4). Hoje existe com 1 casa (`calculo.ArredondarRacional`); a T5 acrescenta as casas do perfil. Casos: 7,3684 → 7,4 (1 casa); 3,5 → 4 (0 casas); 7,345 → 7,35 (2 casas).
- Nenhum objetivo avaliado → nota `nil`, exibida "—", **em qualquer escala e conversão**.

### 4.4 Média final

```go
type EntradaPeriodo struct {
    Nota *Nota            // nil = período sem nota
    Peso decimal.Decimal
    CriterioMedia CriterioMedia // do instantâneo, se fechado; do perfil atual, se aberto
}

type MediaFinal struct {
    Exata   *big.Rat        // fração exata da média (D-63)
    Exibida decimal.Decimal // ArredondarRacional(Exata, p.Casas)
}

func CalcMediaFinal(periodos []EntradaPeriodo, p PerfilEfetivo) *MediaFinal // nil se nenhum período tem nota
```

- O valor de cada período que entra na conta é `Nota.Exata` com `nota_exata` e `Nota.Exibida` com `nota_arredondada`, **conforme o critério do período**: o do instantâneo do fechamento, se fechado (ADR-0009, item 5), e o do perfil atual, se aberto.
- **`simples`:** soma ÷ quantidade de períodos com nota (RN-06, CT-10).
- **`ponderada`:** Σ(valor × peso) ÷ Σ(peso dos períodos com nota). Período sem nota sai do numerador **e** do divisor (ADR-0017, item 4).
- **Sem `ultimo_periodo`** (D-59): o aluno precisa atingir a **média final** dos períodos, e nunca a nota de um período isolado. Vale para objetivos, prova e mista.
- A soma e a divisão são feitas em fração exata (D-63). `Exibida = ArredondarRacional(Exata, p.Casas)`, só no fim. Período fechado: a fração é refeita a partir das contagens e do instantâneo gravados (`calculo.RazaoExata` hoje), e a coluna `nota_exata` não entra na conta.
- A quantidade de períodos é a do slice, de 2 a 6: acaba o vetor `[4]`.
- 🔧 (2026-11-14, T6) Ponderada com a soma dos pesos zero → `nil`: o perfil válido não tem peso zero, e o pacote nunca divide por zero. Uma `Nota` sem `Exata` (montada fora de `NotaNaEscala`) entra pela `Exibida`, também com `nota_exata`.

### 4.5 Nota final, ajuste e aprovação

```go
type NotaFinal struct {
    Calculada *MediaFinal      // nunca apagada (D-43)
    Ajuste    *decimal.Decimal // nota do professor, quando vale
    Final     *decimal.Decimal // a exibida no boletim: o ajuste, se vale; senão Calculada.Exibida
    Comparada *big.Rat         // o valor comparado com a aprovação (D-42), em fração exata 🔧
    AjusteForaDaRegra bool     // há ajuste gravado que não cabe na regra atual (D-61)
}

func IntervaloDoAjuste(calculada *MediaFinal, p PerfilEfetivo) (min, max decimal.Decimal, ok bool)
func ValidarAjuste(calculada *MediaFinal, proposta decimal.Decimal, p PerfilEfetivo) error
func ComporNotaFinal(calculada *MediaFinal, ajuste *decimal.Decimal, p PerfilEfetivo) NotaFinal
```

- **Comparada (D-42):** com `base = exibida`, é `Final` (o padrão, igual a hoje: `CalcResultado` compara a média já arredondada). Com `base = exata`, é `Calculada.Exata`. Com ajuste válido, é o próprio ajuste, que já está nas casas do perfil.
- 🔧 (2026-11-14, T6) **`Comparada` é `*big.Rat`**, e não `*decimal.Decimal`: com a base exata, um decimal truncaria a dízima da média (7 − 10⁻²⁰ viraria 7 e aprovaria). O resultado compara `Comparada.Cmp(NotaAprovacao.Rat())`. Para exibir, usa-se `Final`. A base da aprovação fica embutida na `Comparada` no momento de `ComporNotaFinal`.
- **Intervalo do ajuste:** `livre` → a escala inteira; `limitado` → `[calculada exibida − limite, calculada exibida + limite]`, cortado na escala. O limite se mede sobre a nota **exibida**, que é a que o professor vê 🔧. `desligado`, ou nota calculada nula → `ok = false` (D-62).
- **`ValidarAjuste`** devolve um destes erros: `ErrAjusteDesligado`, `ErrSemNotaCalculada`, `ErrAjusteForaDaEscala`, `ErrAjusteForaDoLimite` ou `ErrAjusteCasas` (mais casas que o perfil). 🔧 (2026-11-14, T6) Nesta ordem: desligado, sem calculada, casas, escala, limite (7,05 com uma casa é erro de formato, e não de intervalo). O modo `limitado` sem limite e um modo desconhecido valem como `desligado`.
- **`ComporNotaFinal`** aplica o ajuste só se ele passa em `ValidarAjuste` com a nota calculada **atual**. Senão, `Final` é a calculada e `AjusteForaDaRegra = true` (D-61).

### 4.6 Frequência, conceito e resultado

```go
func FaltasParaFrequencia(f ResultadoFaltas, p PerfilEfetivo) int // F + FJ, ou só F
func CalcFrequencia(faltas, totalDias int) *decimal.Decimal       // sem mudança: 1 casa
func ConceitoDe(notaExibida *decimal.Decimal, p PerfilEfetivo) string // "" com expressão "numero" ou nota nil
func CalcResultado(n NotaFinal, frequencia *decimal.Decimal, periodosAbertos int, p PerfilEfetivo) ResultadoFinal
```

- **Frequência:** com `falta_justificada_conta = true`, é a D-05 de hoje. A frequência continua com **uma casa**, fora do perfil 🔧: é um percentual de presença, não uma nota da escala.
- **Conceito:** o rótulo da maior faixa cujo `NotaDe` não passa da nota **exibida** 🔧. O cálculo continua numérico; só a exibição muda (L4).
- **Resultado** (RN-08), nesta ordem:
  1. período aberto → `em_curso`;
  2. `Comparada == nil` → `sem_dados`;
  3. `PermiteReprovacao == false` → **`promovido`** (nova situação, D-60), com os marcadores `abaixoNota` e `abaixoFrequencia` para o acompanhamento;
  4. `Comparada < NotaAprovacao` → `reprovado_nota` (CT-15);
  5. frequência < mínima → `reprovado_frequencia` (CT-14);
  6. senão → `aprovado`.
- `SituacaoDoAluno` (D-47) conta `promovido` junto com `aprovado`.
- 🔧 (2026-11-14, T6) **Tipos:** a situação nova é `SituacaoPromovido` (`"promovido"`). `ResultadoFinal` ganha `AbaixoNota` e `AbaixoFrequencia` (bool), preenchidos só na situação `promovido`. A frequência nula não reprova nem marca, como no M7. `ResultadoFinal.Nota` é `NotaFinal.Final`.
- 🔧 (2026-11-14, T6) **Legado:** até a T10, o `CalcResultado` do M7 continua no pacote com o nome `CalcResultadoM7` (`legado_m7.go`), sem outra mudança; `boletim.go` e `quadro.go` o chamam por esse nome.

### 4.7 Composição de uma linha anual

```go
// 🔧 (2026-11-14, T6): sem nota_exata, de propósito (D-63).
type NotaCongelada struct {
    Nota                              *decimal.Decimal    // nota_fechada.nota; nil se avaliados == 0
    Atingidos, Avaliados, Cadastrados int                 // contagens de nota_fechada
    Denominador                       CriterioDenominador // nota_fechada.criterio_denominador
    Perfil                            PerfilEfetivo       // instantâneo (fechamento.perfil_efetivo)
    FechadoEm                         time.Time           // fechamento.fechado_em: só ordena
}

type PeriodoDaLinha struct {
    Numero  int
    Peso    decimal.Decimal
    Fechado *NotaCongelada      // se fechado
    AoVivo  []EstadoObjetivo    // se aberto
    Faltas  ResultadoFaltas
    Dias    int
}

type ResultadoPeriodo struct {
    Numero        int
    Fechado       bool
    Percentual    Percentual       // fração de êxito e contagens
    Nota          *Nota            // Exata para a média, Exibida para o boletim; nil = "—"
    CriterioMedia CriterioMedia    // o critério com que o período entrou na média
    Conceito      string
    Frequencia    *decimal.Decimal // pelo perfil do período
}

type LinhaAnual struct {
    Periodos   []ResultadoPeriodo
    NotaFinal  NotaFinal
    Conceito   string
    Frequencia *decimal.Decimal
    Resultado  ResultadoFinal
    Perfil     PerfilEfetivo // o perfil que decidiu a linha (PerfilDoResultadoAnual)
}

func PerfilDoResultadoAnual(periodos []PeriodoDaLinha, atual PerfilEfetivo) PerfilEfetivo
func CalcLinhaAnual(periodos []PeriodoDaLinha, ajuste *decimal.Decimal, periodosAbertos int, p PerfilEfetivo) LinhaAnual
func ResultadoGeralBoletim(linhas []LinhaAnual, frequencia *decimal.Decimal, periodosAbertos int) ResultadoFinal
```

O quadro de médias e o boletim passam a chamar só esta função. Hoje os dois serviços repetem a mesma montagem: a escolha entre nota exata e arredondada, a reconstrução dos estados a partir das contagens e a chamada ao resultado. Essa duplicação sai do serviço 🔧.

Também entram no pacote, **sem mudar o resultado**:
- o cálculo de `nota_exata` do fechamento, hoje refeito à mão em `avaliacao/fechamento.go`;
- o "resultado geral" do boletim (a menor média entre as disciplinas), hoje em `boletim.go`. Ele vira `ResultadoGeralBoletim`, com a mesma regra.

**Perfil do resultado anual** 🔧. Com todos os períodos da disciplina fechados, o resultado usa o instantâneo do **fechamento mais recente** da disciplina. Com algum período aberto, usa o perfil atual. É a regra do item 6 da ADR-0017: os itens de política valem para os períodos abertos. Mudar a nota de aprovação depois do ano encerrado não muda resultado nenhum; para aplicá-la, a coordenação reabre o período.

🔧 **Implementação (2026-11-14, T6):**
- **`PerfilDoResultadoAnual`** escolhe esse perfil: o maior `FechadoEm` e, no empate, o período de maior número; com algum período aberto, ou sem períodos, o atual. Ele vale para a forma e as casas da média, o ajuste, a base e a nota de aprovação, a frequência mínima, a falta justificada na frequência anual, os conceitos da final e a reprovação. A `CalcLinhaAnual` o expõe em `LinhaAnual.Perfil`.
- **Cada período pelo seu perfil:** o aberto pelo perfil atual, com os estados ao vivo; o fechado pelo instantâneo. A fração do fechado é refeita das contagens e de `NotaCongelada.Denominador` (o critério gravado em `nota_fechada`, e não o do instantâneo: os fechamentos anteriores ao M8 têm o instantâneo montado pela migração), com a escala e a conversão do instantâneo. A nota gravada vale para a exibição (e para a média com `nota_arredondada`); a fração refeita, para a média com `nota_exata`. Fechado com avaliados e sem nota gravada (dado incoerente): a exibida sai da fração refeita.
- **Períodos abertos:** o resultado usa o maior entre o parâmetro `periodosAbertos` (contado pelo chamador, como no M7) e os períodos abertos da própria linha. Uma linha com período aberto nunca tem resultado final.

**Resultado geral do boletim** 🔧 (decisão do coordenador, 2026-11-14, opção A). `ResultadoGeralBoletim` recebe as linhas anuais das disciplinas e a frequência anual do aluno. Cada disciplina é julgada pela regra do perfil que decidiu a sua linha (`LinhaAnual.Perfil`), e não pelo perfil atual. Nesta ordem:
1. `periodosAbertos > 0`, ou alguma linha em curso → `em_curso`;
2. nenhuma linha com nota final → `sem_dados` (as linhas sem nota ficam de fora);
3. alguma disciplina reprovada por nota pela sua regra → `reprovado_nota`;
4. a frequência anual abaixo da mínima do perfil de alguma disciplina que reprova → `reprovado_frequencia`;
5. nenhuma reprovou e ao menos uma foi promovida → `promovido`, com as marcas `abaixoNota` e `abaixoFrequencia` das promovidas;
6. senão → `aprovado`.

A nota do resultado geral é a nota final da disciplina de menor `Comparada` (no empate, a primeira). Com um perfil só, é a regra do M7: a menor média decide, com a frequência anual (`TestResultadoGeralBoletimIgualAoLegado`). Exemplo com perfis diferentes: Português com média 6,5 e aprovação 6,0 (aprovado) e Matemática com 6,8 e aprovação 7,0 (reprovado) → o geral é "reprovado por aproveitamento", e nunca contradiz uma disciplina.

---

## 5. Perfil efetivo e ajustes por série

### 5.1 Regra

Função pura em `internal/servico/perfil`, com 100% de cobertura:

```go
func Efetivo(p dominio.PerfilAvaliacao, serie *dominio.Serie) calculo.PerfilEfetivo
func CodificarInstantaneo(e calculo.PerfilEfetivo) ([]byte, error)   // formato 1
func DecodificarInstantaneo(raw []byte) (calculo.PerfilEfetivo, error)
func MudancasEstruturais(antes, depois dominio.PerfilAvaliacao) []string // nomes de campo
```

1. Turma **sem série** → o perfil do ano.
2. Turma com série → procura o ajuste cujo nível é o da série e cuja faixa `[ano_de, ano_ate]` contém o ano. **No máximo um** casa, porque as faixas não se sobrepõem ([3.2](#32-perfil_avaliacao_serie-nova-ajustes-por-faixa-de-séries)).
3. Nenhum ajuste casa → o perfil do ano.
4. Um ajuste casa → **cada item não nulo do ajuste substitui o item do ano; cada item nulo herda.** A lista de conceitos do ajuste, quando existe, substitui a do ano inteira.

Não há outra precedência: o ajuste vale sobre o ano, e só um ajuste vale por turma.

**Itens que um ajuste pode sobrepor no M8:** nota de aprovação, base da aprovação (D-42), permite reprovação, expressão, conceitos, modo e limite do ajuste da nota final (D-43). Escala, conversão, média final, critérios da ADR-0009, frequência e períodos são **do ano inteiro**. A ADR-0017 (1b) lista esses itens de sobreposição e deixa quantidade, nome e datas dos períodos iguais para a escola. O M9 acrescenta a recuperação, a pendência (D-44) e o informe (D-45).

### 5.2 Onde o perfil efetivo é resolvido

- **Período aberto:** perfil atual + série atual da turma, lidos uma vez por requisição (`Dados.PerfilDaTurma(ctx, turmaID)`).
- **Período fechado:** o instantâneo do fechamento.
- Os serviços de quadro, boletim, fechamento, grade de avaliação, painel e alertas recebem o perfil por essa leitura, e nenhum deles lê mais a tabela `escola` para calcular.

🔧 **Implementação da T10 (2026-11-14).** Escolhas feitas ao migrar os consumidores, todas sem mudar o que a API devolve para o modelo Brasil (a equivalência fecha sem diferença sobre o banco de demonstração, já na versão 17 do esquema):

- **Pacote `servico/apuracao`** (novo): carrega a turma (`PerfilDaTurma`, períodos com o peso, disciplinas, fechamentos com o instantâneo decodificado de forma **estrita**, notas fechadas, células abertas e faltas) e monta a linha anual de cada aluno por `calculo.CalcLinhaAnual`. O quadro, o boletim e o painel só usam ele; nenhum repete a escolha entre nota exata e arredondada, a reconstrução dos estados nem a chamada ao resultado. Sem fórmula: só junta os dados no formato do cálculo.
- **Fim do `[4]`:** os serviços trabalham com N períodos (listas do tamanho do ano). A API continua devolvendo 4 posições para 4 períodos. O cabeçalho do boletim HTML tem uma coluna por período, com o texto "Nº Bim" até o M10, e as casas do HTML vêm do perfil (`StringFixed(casas)`).
- **Resultado da disciplina no boletim ignora a frequência** (ponto 1). Como no M7, `calculo.CalcResultado` recebe frequência nula nas linhas do boletim (`apuracao.Celula(..., comFrequencia=false)`: as faltas e os dias não entram na linha); a frequência anual do aluno entra só no resultado geral (`ResultadoGeralBoletim`). O quadro, ao contrário, leva a frequência na célula, como sempre. Não mudei o que o boletim mostra.
- **Nota exibida do período fechado** (ponto 2, corrigido na rodada final de 2026-11-14): `Celula.Notas` traz **sempre** a nota exibida (`rp.Nota.Exibida`, nas casas do perfil), com o período aberto ou fechado e com qualquer critério da média anual; a tela é a do M7. A exata de 4 casas do fechamento (`calculo.NotaExataRegistrada`, `nota_fechada.nota_exata`) não vai para a tela: **nem a média do painel (D-48) parte dela** (D-67 B, 2026-11-15; antes havia um campo à parte, `NotasParaMedia`, que mantinha o valor do M7: a média da disciplina na turma, no painel, de 0,5, 0,5 e 2,1 era 1,1 e passou a ser 1,0, como a conta feita no quadro; `TestPainelEBoletimDoPeriodoFechadoComNotaExata`). O fechamento grava a `nota_exata` pelo mesmo `NotaExataRegistrada`.
- **`Nota` nunca montada à mão** (ponto 3): `TestNenhumConsumidorMontaNotaAMao` lê o código-fonte dos serviços, do transporte, da aplicação e das ferramentas e falha se algum monta `calculo.Nota{...}`.
- **`periodosAbertos`** (ponto 4): é a contagem do M7 (períodos que alguma disciplina da turma ainda não fechou); o pacote toma o maior entre ela e os abertos da própria linha.
- **Perfil não validado** (ponto 5): o perfil do ano vem do banco, onde `ck_perfil_faixas` obriga `tabela` a ter faixas (único caso em que `NotaNaEscala` entra em pânico), e o instantâneo é lido por `DecodificarInstantaneo`, que valida (`Validar`). Um fechamento sem instantâneo, ou com um inválido, é erro 500 e não um perfil de reserva (`TestFechamentoSemInstantaneoEErro`).
- **`MediaDasNotas` (D-48)** arredonda nas casas do perfil (`MediaDasNotas(notas, casas)`).
- **Linha de referência do painel** 🔧 (revisão da T10): `escala.notaMinima` e a contagem de "disciplinas abaixo" usam a mesma fonte, o perfil do período (`apuracao.PerfilDoPeriodo`): se todas as disciplinas fecharam o período, o instantâneo do fechamento mais recente; senão, o perfil atual. As presenças do painel seguem a mesma conta da frequência (`FaltasParaFrequencia`).
- **Trava antes da leitura, validação** 🔧 (revisão da T10): no fechamento, a trava do perfil vem antes da leitura dele, na mesma transação (a versão do instantâneo é a da trava), e o perfil efetivo é validado antes do INSERT (422 `PERFIL_INVALIDO`).
- **Limiar do alerta** 🔧: uma fonte só, passada como parâmetro à consulta; só **abaixo** de 80% (D-64 B, 2026-11-15; antes o 80,0 entrava, em divergência com a RF-ANA-05).
- **"Disciplinas abaixo" do painel** compara pela base da aprovação do perfil do período (o instantâneo, se fechado; o atual, se aberto), por `calculo.AbaixoDaAprovacao`. A escala do painel (`escala.minima`, `maxima`, `casasDecimais` e `notaMinima`) vem do perfil efetivo; `casasDecimais` é campo novo. Uma turma toda promovida conta como "aprovada" no painel (D-47, `promovido` junto com `aprovado`).
- **Frequência do painel e do alerta** respeitam "falta justificada conta" (`calculo.FaltasParaFrequencia`). No alerta "frequência em risco", o SQL (`AlunosFrequenciaRiscoDaTurma`) devolve só as contagens de dias dos candidatos (os que faltaram em mais de 20% dos dias, filtro que nunca exclui quem o perfil marcaria), e o percentual sai de `CalcFrequencia`. O limiar passou a **abaixo de 80%** na D-64 (antes incluía o 80,0).
- **Grade de avaliação e lote:** a nota ao vivo sai de `NotaDoPeriodo` pelo perfil efetivo (o instantâneo, se o período está fechado) e traz o `conceito` do perfil (campo novo, omitido quando vazio).
- **Fechamento:** o instantâneo (`perfil_versao`, `perfil_efetivo`) vai no mesmo `INSERT` do fechamento, porque a `000017` o torna `NOT NULL` (`CriarFechamento` recebe a versão e o JSON; `GravarInstantaneoDoFechamento` saiu por falta de uso). O fechamento já trava o perfil (T9).
- **`down` da `000017`** (esclarece a 3.8): cada `down` desfaz a sua migração. O da `000017` recria as colunas da `escola` com os valores do perfil do ano mais recente (ou os padrões do M7) e libera o `NOT NULL`; as tabelas e as colunas novas saem no `down` da `000016`. `repositorio.MigrarPara(url, versao)` leva o esquema a uma versão exata, para os testes das migrações que precisam de uma versão intermediária.
- **`PUT /escola` com um campo removido** responde 400 `CORPO_INVALIDO` (campo desconhecido). A tela de Escola do frontend (`AbaEscola.tsx`) ainda os envia e vai receber 400 até a T14.
- **Fica para a T11 e a T12** (aditivos de 10.7): o bloco `perfil` das respostas, `conceitos` por período, `mediaCalculada`, `conceitoFinal`, `ajuste`, `podeAjustar` e a memória de cálculo do boletim.

### 5.3 Série obrigatória e série travada

| Regra | Código | Por quê |
| --- | --- | --- |
| Se o perfil do ano tem **algum** ajuste por série, criar ou alterar turma sem série é recusado | 422 `SERIE_OBRIGATORIA` | Uma turma sem série escaparia do ajuste sem ninguém perceber 🔧 |
| Gravar ajustes por série com turma ativa do ano ainda sem série é recusado, com a quantidade de turmas na mensagem | 422 `TURMAS_SEM_SERIE` | Idem 🔧 |
| Com o perfil travado, trocar a série de uma turma é recusado **se a troca muda o ajuste aplicável** (outro ajuste, ou de nenhum para algum) | 422 `SERIE_TRAVADA` | Mudaria o perfil efetivo de uma turma já avaliada, o que equivale a uma mudança estrutural 🔧. Corrigir "4º" para "5º" dentro da mesma faixa continua livre |

---

## 6. Travamento: itens estruturais e de política

### 6.1 Quando trava

- O perfil trava na **primeira avaliação lançada no ano**: o primeiro `A` ou `NA` gravado em qualquer turma do ano (`PUT /avaliacoes`), ou o primeiro fechamento. Gravar `NAV` não trava.
- A trava é **persistente** 🔧. O serviço de avaliação grava `travado_em` na **mesma transação** do lançamento (`UPDATE … SET travado_em = $1 WHERE ano_letivo_id = $2 AND travado_em IS NULL`, só depois de um `SELECT` sem bloqueio que encontre a trava ausente) e audita o fato.
- Voltar a avaliação para `NAV` não destrava. A ADR diz "travados até o fim do ano", e **não há destravamento** pela tela nem pela API.
- No M9, o primeiro lançamento de nota de prova também trava.

### 6.2 Lista exata

| Item (campo da API) | Tipo | Observação |
| --- | --- | --- |
| `escala.minima`, `escala.maxima` | **Estrutural** | ADR-0017, item 6 |
| `escala.casasDecimais` | **Estrutural** | Faz parte da escala 🔧 |
| `conversao.forma`, `conversao.faixas` (qualquer item) | **Estrutural** | ADR-0017, item 6 |
| `mediaFinal` | **Estrutural** | ADR-0017, item 6 |
| Quantidade de períodos (`/anos-letivos`) e `periodos[].peso` | **Estrutural** | "Períodos" na ADR-0017, item 6. As **datas** continuam editáveis pelo calendário, como hoje |
| `frequencia.faltaJustificadaConta` | **Estrutural** 🔧 | Mudar esse item reescreveria a frequência já entregue às famílias. **Nota do M8b (D-73 B, [ADR-0019](../adr/0019-frequencia-por-disciplina.md)):** as contagens da chamada dos períodos fechados passam a ser congeladas (`frequencia_fechada`), então o motivo original ("a frequência dos períodos fechados não é congelada") deixa de valer em parte. O item continua estrutural: o congelamento só cobre períodos fechados, e a frequência total do ano reúne períodos fechados e abertos. Reavaliação no M11 ([14.1 do contrato do M8b](m8b-frequencia-por-disciplina.md#141-fora-do-escopo)) |
| `expressao.forma` e `expressao.conceitos[].notaDe` (quantidade e limites), no ano e nos ajustes | **Estrutural** 🔧 | Mudam o que o boletim já entregue diz ("Avanzado" passaria a "Alcanzado") |
| `ajustesSerie`: criar, remover ou mudar a faixa | **Estrutural só se** muda um item estrutural do perfil efetivo de alguma série | Detectado por `MudancasEstruturais`: compara o perfil efetivo antes e depois para cada série possível (2 níveis × 9 anos) 🔧 |
| `aprovacao.nota` (ano e ajustes) | Política | ADR-0017, item 6 |
| `aprovacao.base` (D-42) | Política 🔧 | Critério de aprovação, como a nota |
| `aprovacao.permiteReprovacao` | Política 🔧 | Regra de resultado, como a nota de aprovação |
| `frequencia.minima` | Política | ADR-0017, item 6 |
| `criterioDenominador`, `criterioMediaAnual` | Política | ADR-0017, item 6 (critérios da ADR-0009) |
| `expressao.conceitos[].rotulo` (só o texto) | Política 🔧 | Corrigir um erro de digitação não muda nenhuma nota |
| `ajusteNotaFinal.modo` e `.limite` (ano e ajustes) | Política 🔧 | Valem para os ajustes feitos a partir dali (D-61) |

🔧 (2026-11-14, T7) **Períodos e `MudancasEstruturais`.** A quantidade de períodos e `periodos[].peso` ficam na tabela `periodo`, e não em `dominio.PerfilAvaliacao`; por isso `MudancasEstruturais(antes, depois)` (assinatura da [5.1](#51-regra)) não os enxerga. **Obrigação da T9:** com o perfil travado, o `PUT /perfil-avaliacao` confere o **peso** dos períodos por conta própria e soma `periodos[].peso` ao que `MudancasEstruturais` devolveu antes de responder `PERFIL_TRAVADO`. A **quantidade** de períodos só muda pelo `PUT /anos-letivos` ([10.3](#103-anos-letivos)), que recusa a mudança com o próprio `PERFIL_TRAVADO`. Além disso, o campo `ajustesSerie` é devolvido só quando a mudança do efetivo de uma série não é explicada por um campo do ano já listado.

🔧 (2026-11-14, T8 e T9) **Decisões de implementação do serviço do perfil** (`internal/servico/perfilavaliacao`, pacote irmão do `servico/perfil`, que continua puro e com 100% de cobertura):
- **Nomes dos campos recusados** em `PERFIL_TRAVADO` (`campos`): os de `MudancasEstruturais` (inclusive `ajustesSerie`, sem índice: o contrato não exige o índice) e `periodos.N.peso` (N é a posição no corpo). `camposTravados` do `GET` lista as classes: `escala.minima`, `escala.maxima`, `escala.casasDecimais`, `conversao.forma`, `conversao.faixas`, `mediaFinal`, `periodos.quantidade`, `periodos.peso`, `frequencia.faltaJustificadaConta`, `expressao.forma` e `expressao.conceitos`.
- **`PUT` sem mudança** não sobe a versão nem audita (a versão sobe "a cada alteração"). Uma alteração só nos ajustes por série, só nos pesos ou só na quantidade de períodos sobe a versão em 1.
- **Auditoria do `PUT`:** `valor_anterior` e `valor_novo` do `perfil_avaliacao` trazem só os campos que mudaram (nomes planos da API, como `aprovacao.nota`; decimais em texto canônico) mais `versao`; a quantidade de períodos audita `periodos.quantidade`; a criação do ano traz todos os campos, `versao` e `modeloOrigem`. A trava audita `{travadoEm: null}` → `{travadoEm, motivo}` e **não** sobe a versão.
- **Ordem das conferências do `PUT`:** formato (400, sem banco) → versão (409) → períodos (422) → ids e sobreposição dos ajustes (400 `ajustesSerie.N.id` e 422 `FAIXAS_DE_SERIE_SOBREPOSTAS`) → estrutural com o perfil travado (422) → turmas sem série (422).
- **`SERIE_OBRIGATORIA`** 🔧 (aceita pelo coordenador, 2026-11-14) vale só para a turma **ativa** que fica sem série (criar, trocar ou limpar a série, ou reativar). A turma desativada é só leitura (D-19), e `TURMAS_SEM_SERIE` cobre o resto; por isso renomear uma turma inativa sem série não é recusado. `SERIE_TRAVADA` compara o ajuste aplicável (por id) antes e depois.
- **Série da turma:** só a administração a define (`403` para quem gere a turma e não é administrador). Na alteração, `serie` ausente não muda e `null` limpa.
- **`peso` do período** existe no domínio (`Periodo.Peso`) e no banco, mas só sai no JSON de `GET /anos-letivos` na T12 (hoje `json:"-"`). O `Perfil` do `GET`/`PUT` já traz `periodos[].peso`.
- **Idioma:** o servidor ainda não tem dicionário por idioma; as mensagens dos motivos de validação existem só em pt-BR (`mensagens.go`), com o código do motivo como índice, prontas para o dicionário `es` do M10.
- **Alcance:** `disciplinasComPeriodoAberto` conta as disciplinas ativas de turmas ativas do ano com ao menos um período sem fechamento `fechado`; `alunosAtivos`, os alunos ativos dessas turmas; `turmasSemSerie`, as turmas ativas sem série.

### 6.3 Efeito de uma mudança de política

- Vale para os **períodos abertos**. Os fechados usam o instantâneo, e o resultado anual de um ano todo fechado também ([4.7](#47-composição-de-uma-linha-anual)).
- Fica na auditoria com o valor anterior e o novo (ADR-0009, item 6; mínimo obrigatório).
- **A tela avisa o alcance antes de gravar** (ADR-0009, item 6, que até hoje não foi implementado): "A mudança vale para 64 disciplinas com período aberto, 230 alunos." O número vem do `GET` do perfil ([10.2](#102-perfil-de-avaliação)).

---

## 7. Ajuste da nota final pelo professor (D-43)

Este marco implementa o item 5b da ADR-0017. O contrato do M7b o atribuía ao M9; a entidade `nota_final_ajuste` já está reservada no mínimo obrigatório.

| Regra | Detalhe |
| --- | --- |
| Quando existe | `ajuste_final ≠ 'desligado'` no perfil efetivo da turma. O modelo Brasil vem `desligado` |
| O que se ajusta | **Só a nota final do ano** de um aluno × disciplina. Nunca a nota de um período |
| Quando | Enquanto o **último período** da disciplina não está fechado (422 `PERIODO_FINAL_FECHADO`). Se a coordenação reabre o último período, o ajuste volta a ser possível |
| Quem | O professor que pode lançar avaliação naquela disciplina e turma (a regra de `verificarPodeLancar`), **com perfil `professor`**. Administração e coordenação veem, mas não ajustam: a ADR diz "o professor da disciplina" |
| Valor | Dentro de `IntervaloDoAjuste` e com as casas do perfil |
| Justificativa | Obrigatória, de 1 a 500 caracteres, sem só espaços |
| Aluno | Ativo e da turma (422 `ALUNO_INATIVO`; 404 se de outra turma) |
| Efeito | A nota final do boletim, do quadro e do resultado (RN-08) passa a ser o ajuste. A nota calculada continua sendo calculada e exibida na memória de cálculo, com o ajuste e a justificativa (regra 1) |
| Retirar | `DELETE`: a nota final volta a ser a calculada |
| Fechamento do último período | Recusado enquanto houver ajuste fora da regra na disciplina (422 `AJUSTE_FORA_DA_REGRA`, com os alunos): D-61 |

---

## 8. Permissões

O perfil do usuário vem sempre da sessão (regra 5). Recurso de turma fora do alcance responde **404**; com vínculo e sem permissão, **403** (ADR-0004). As rotas de escola (o perfil) respondem 403 a quem não pode, como `GET /usuarios` hoje.

| Ação | Administração | Coordenação | Professor |
| --- | --- | --- | --- |
| Ver o perfil (`GET …/perfil-avaliacao`) | sim | sim (só leitura) | 403 `SEM_PERMISSAO` |
| Alterar o perfil e os ajustes por série (`PUT`) | sim | 403 | 403 |
| Criar ano letivo (cria o perfil) e mudar a quantidade de períodos | sim | 403 | 403 |
| Ver a lista de modelos | sim | 403 | 403 |
| Definir a série da turma | sim (como hoje, em turmas) | 403 | 403 |
| Ajustar ou retirar o ajuste da nota final | 403 | 403 | Só quem pode lançar na disciplina. Com vínculo na turma e sem a disciplina: 403. Sem vínculo na turma: **404** |
| Ver o ajuste, a nota calculada e a marca "ajustada" | quem vê o quadro e o boletim da turma, como hoje (CT-51) | idem | idem |
| Ver o **texto da justificativa** no quadro (D-65 B, 2026-11-15) | sim | sim | só o professor da disciplina (o mesmo vínculo do ajuste, inclusive depois do fechamento); os demais professores da turma recebem `justificativa: null`. A regra segue o **vínculo atual**, não a autoria: o professor substituído deixa de ver o texto que escreveu, e o substituto vê o do antecessor |
| Ver o texto da justificativa na **tela do boletim** (JSON e memória de cálculo; D-68 B, 2026-11-15) | sim | sim | a mesma regra do quadro: só o professor da disciplina (vínculo atual); os demais professores da turma recebem `justificativa: null` |
| Ver o texto da justificativa no **boletim impresso** (`boletim.html`) | sim | sim | sim: o boletim vai à família. A impressão é exportação de dado de aluno e fica na auditoria (mínimo obrigatório) |

O professor recebe os dados do perfil de que precisa (escala, casas, nota de aprovação, expressão, conceitos, modo do ajuste) **embutidos** nas respostas do quadro, do boletim, da grade e do painel, e não pela rota do perfil.

---

## 9. Auditoria

Tudo pelo caminho **T** do M7b (na transação da mudança; falha ao gravar desfaz a mudança, regras 7 e 9).

### 9.1 Mínimo obrigatório (ADR-0018, item 3)

| Entidade | Quando | `valor_anterior` → `valor_novo` | `alunos_ids` |
| --- | --- | --- | --- |
| `perfil_avaliacao` | Criação do ano (cadastro), `PUT` do perfil, mudança da quantidade de períodos, travamento | Só os campos que mudaram, mais `versao`. No travamento: `{travadoEm: null}` → `{travadoEm, motivo: "primeira_avaliacao" \| "primeiro_fechamento"}` | — |
| `perfil_avaliacao_serie` | Cada ajuste criado, alterado ou removido no `PUT` do perfil | O ajuste inteiro (ou nulo) | — |
| `nota_final_ajuste` | Ajuste novo (cadastro), alterado (alteração) ou retirado (exclusão) | `{nota, justificativa}` → `{nota, notaCalculada, justificativa}` | `[alunoId]` |
| `fechamento` | Como hoje, com `perfilVersao` acrescentado ao `valor_novo` | — | os alunos congelados, como hoje |

Os nomes já estão em `entidadesObrigatorias` (`internal/servico/auditoria/minimo.go`). `escola` continua no mínimo por causa da aula extra (D-56).

### 9.2 Catálogo de telas (acréscimos à tabela 4.1 do M7b)

| Código | Rótulo na matriz | Rota do frontend | Dados de aluno | Acesso | Cadastro | Alteração | Exclusão | Impressão | Exportação |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `admin.perfil_avaliacao` | Administração › Perfil de avaliação | `/admin?aba=perfil-avaliacao` | não | D | **O** 🔧 | **O** | **O** 🔧 | L | — |
| `quadro_medias.ajuste` | Quadro de médias › Ajuste da nota final | `/turmas/:turmaId/quadro` (diálogo) | sim | — | **O** | **O** | **O** | — | — |
| `admin.anos_letivos` (muda) | — | — | — | — | L → **O** 🔧 | L → **O** 🔧 | — | — | — |

`admin.anos_letivos` passa a gravar `perfil_avaliacao`, então as células de escrita viram obrigatórias. Assim o `TestCelulasObrigatoriasCobremEntidades` passa sem exceção nova. Criar ano letivo é raro, e o custo é nulo.

Motivo exibido na matriz: "Os critérios de nota da escola são registro oficial: toda mudança fica registrada (não pode ser desligada)." e "O ajuste de nota final pelo professor sempre fica registrado, com a justificativa."

### 9.3 Rotas → (tela, tipo)

| Método e rota | Tela | Tipo | Objeto |
| --- | --- | --- | --- |
| `GET /modelos-perfil-avaliacao` | `admin.anos_letivos` | `leitura` | — |
| `POST /anos-letivos`, `PUT /anos-letivos/{id}` | `admin.anos_letivos` | `escrita` (mínimo) | — |
| `GET /anos-letivos/{id}/perfil-avaliacao` | `admin.perfil_avaliacao` | `leitura` | `{id}` → `ano_letivo` |
| `PUT /anos-letivos/{id}/perfil-avaliacao` | `admin.perfil_avaliacao` | `escrita` (mínimo) | — |
| `PUT /turmas/{id}/alunos/{alunoId}/disciplinas/{disciplinaId}/ajuste-nota-final` | `quadro_medias.ajuste` | `escrita` (mínimo) | — |
| `DELETE /turmas/{id}/alunos/{alunoId}/disciplinas/{disciplinaId}/ajuste-nota-final` | `quadro_medias.ajuste` | `escrita` (mínimo) | — |

As entradas vão para `internal/transporte/api/catalogo_auditoria.go`, as telas para `internal/servico/auditoria/telas.go` e as rotas do frontend para `web/src/auditoria/telas.json` (M7b, 4.4).

---

## 10. API

Convenções da [api.md](../api.md). **Decimais:** 🔧 (2026-11-14) o formato vale por recurso, e a [10.9](#109-decisões-de-implementação-da-t11-e-da-t12-2026-11-14) o detalha. **Notas de aluno** (`mediaAnual`, `mediaCalculada`, `ajuste.nota`, `podeAjustar`, a memória de cálculo e a entrada do ajuste) são **texto decimal** (`"7.4"`), como os campos de nota que já existiam: a tela só formata e nunca compara nota em ponto flutuante (regra 4). **Configuração** (a rota do perfil da 10.2 e o bloco `perfil` da 10.7) usa **número** JSON. Nota nula é `null`, nunca `0`. Erros pelo envelope e pelo código (ADR-0017, item 10).

### 10.1 Modelos

`GET /modelos-perfil-avaliacao` → `[{ "codigo": "brasil", "nome": "Brasil", "aConfirmar": false }]`. O M11 acrescenta Paraguai e Argentina.

### 10.2 Perfil de avaliação

`GET /anos-letivos/{id}/perfil-avaliacao` → 200:

```jsonc
{
  "anoLetivo": { "id": "…", "ano": 2027 },
  "versao": 3,
  "modeloOrigem": "brasil",
  "travadoEm": null,                       // ou "2027-02-10T08:15:00-03:00"
  "escala": { "minima": 0, "maxima": 10, "casasDecimais": 1 },
  "conversao": { "forma": "proporcional", "faixas": [] },
  "criterioDenominador": "cadastrados",
  "criterioMediaAnual": "nota_exata",
  "mediaFinal": "simples",
  "periodos": [ { "numero": 1, "peso": 1 }, { "numero": 2, "peso": 1 }, { "numero": 3, "peso": 1 }, { "numero": 4, "peso": 1 } ],
  "aprovacao": { "nota": 6.0, "base": "exibida", "permiteReprovacao": true },
  "frequencia": { "minima": 75.0, "faltaJustificadaConta": true },
  "expressao": { "forma": "numero", "conceitos": [] },
  "ajusteNotaFinal": { "modo": "desligado", "limite": null },
  "ajustesSerie": [
    { "id": "…", "nome": "1º ciclo", "nivel": "fundamental", "anoDe": 1, "anoAte": 3,
      "aprovacao": { "nota": null, "base": null, "permiteReprovacao": false },
      "expressao": { "forma": "conceito", "conceitos": [ { "notaDe": 1, "rotulo": "No alcanzó" } ] },
      "ajusteNotaFinal": { "modo": null, "limite": null } }
  ],
  "camposTravados": [],                    // com o perfil travado: os nomes da tabela 6.2 marcados "Estrutural"
  "alcance": { "disciplinasComPeriodoAberto": 64, "alunosAtivos": 230, "turmasSemSerie": 0 }
}
```

`PUT /anos-letivos/{id}/perfil-avaliacao`: o mesmo corpo **sem** `anoLetivo`, `modeloOrigem`, `travadoEm`, `camposTravados` e `alcance`, **com** `versao` obrigatória. Os ajustes por série vão juntos, numa transação e numa versão só 🔧. Um ajuste sem `id` é novo; um `id` ausente da lista é removido. → 200 com o perfil novo.

**Validação** (400 `DADOS_INVALIDOS`, com `campos` no formato `conversao.faixas.2.nota`, `ajustesSerie.0.anoAte`):
- `0 ≤ minima < maxima ≤ 100`; `casasDecimais` de 0 a 2; mínima, máxima, notas e limites com no máximo `casasDecimais` casas;
- `tabela`: de 2 a 20 faixas 🔧, a primeira com `percentualDe = 0`, `percentualDe` crescente e até 100 com até 2 casas, notas dentro da escala e crescentes. `proporcional`: `faixas` vazia;
- `aprovacao.nota` dentro da escala; `frequencia.minima` de 0 a 100, com uma casa;
- `conceitos` (com forma diferente de `numero`): de 2 a 10 🔧, o primeiro com `notaDe` = mínima, `notaDe` crescente e dentro da escala, rótulos de 1 a 40 caracteres e sem repetição;
- `ajusteNotaFinal`: `limitado` exige `limite > 0` e `≤ máxima − mínima`; nos outros modos, `limite = null`;
- `periodos`: os mesmos números do ano (só o peso muda aqui; 422 `PERIODOS_INVALIDOS` em caso contrário); `peso` de 0,01 a 10 com 2 casas;
- `ajustesSerie`: até 10 🔧; nome de 1 a 60, único; nível válido; `1 ≤ anoDe ≤ anoAte ≤ 9`; pelo menos um item não nulo; os mesmos limites dos itens do ano.

| Código | Status | Quando |
| --- | --- | --- |
| `DADOS_INVALIDOS` | 400 | Validação acima |
| `SEM_PERMISSAO` | 403 | Não é administração (no `PUT`) ou é professor (no `GET`) |
| `ANO_LETIVO_NAO_ENCONTRADO` | 404 | Ano inexistente |
| `PERFIL_DESATUALIZADO` | 409 | `versao` diferente da gravada: outra pessoa alterou antes |
| `PERFIL_TRAVADO` | 422 | Mudança estrutural com o perfil travado. `campos` traz cada item recusado: "Não pode mudar depois da primeira avaliação do ano." |
| `FAIXAS_DE_SERIE_SOBREPOSTAS` | 422 | Dois ajustes cobrem a mesma série |
| `TURMAS_SEM_SERIE` | 422 | [5.3](#53-série-obrigatória-e-série-travada) |
| `PERIODOS_INVALIDOS` | 422 | Números de período diferentes dos do ano |

### 10.3 Anos letivos

- `POST /anos-letivos`: o corpo ganha `modelo` (padrão `"brasil"`). Os períodos passam a ser de 2 a 6, numerados a partir de 1. A quantidade **não** precisa ser a do modelo, porque o modelo Brasil só sugere 4 na tela. O perfil é criado na mesma transação, com os valores do modelo. 422 `MODELO_INVALIDO` para código desconhecido. A mensagem de `PERIODOS_INVALIDOS` deixa de dizer "4 bimestres".
- `PUT /anos-letivos/{id}`: aceita acrescentar ou remover períodos, de 2 a 6, só com o perfil destravado (422 `PERFIL_TRAVADO`). Remover um período com objetivo, dia letivo ou fechamento → 422 `PERIODO_EM_USO`. Mudar a quantidade sobe a `versao` do perfil e audita `perfil_avaliacao`. As datas continuam livres, com a regra `DIAS_FORA_DOS_PERIODOS` de hoje.
- `GET /anos-letivos`: cada período ganha `peso`.

### 10.4 Escola

`GET/PUT /escola` perdem `mediaMinima`, `frequenciaMinima`, `casasDecimaisNota`, `criterioDenominador` e `criterioMediaAnual`. Um `PUT` com esses campos responde 400 `CORPO_INVALIDO` (campo desconhecido), como qualquer campo a mais. Não há período de compatibilidade, porque não há cliente externo (o mesmo argumento do M7).

### 10.5 Turmas

`POST /turmas` e `PATCH /turmas/{id}` aceitam `"serie": { "nivel": "fundamental", "ano": 4 }` ou `null`. `GET /turmas`, `GET /turmas/{id}` e `GET /eu` devolvem `serie`. Erros: 400 por campo (`serie.nivel`, `serie.ano`); 422 `SERIE_OBRIGATORIA` e `SERIE_TRAVADA` ([5.3](#53-série-obrigatória-e-série-travada)).

### 10.6 Ajuste da nota final

`PUT /turmas/{id}/alunos/{alunoId}/disciplinas/{disciplinaId}/ajuste-nota-final`, corpo `{ "nota": 7.0, "justificativa": "Trajetória de recuperação no 2º semestre." }` → 200 com a célula do quadro desse aluno e dessa disciplina ([10.7](#107-quadro-de-médias-boletim-grade-e-painel)). É idempotente.

`DELETE` na mesma rota → 204. Sem ajuste gravado → 404 `AJUSTE_NAO_ENCONTRADO`.

| Código | Status | Quando |
| --- | --- | --- |
| `DADOS_INVALIDOS` | 400 | Justificativa vazia ou acima de 500 caracteres; nota com mais casas que o perfil (`campos.nota`) |
| `SEM_PERMISSAO` | 403 | Tem vínculo com a turma, mas não pode ajustar ([seção 8](#8-permissões)) |
| `TURMA_NAO_ENCONTRADA`, `BOLETIM_ALUNO_NAO_ENCONTRADO`, `DISCIPLINA_NAO_ENCONTRADA` | 404 | Fora do alcance; aluno de outra turma; disciplina fora da turma |
| `AJUSTE_DESLIGADO` | 422 | O perfil efetivo da turma não permite ajuste |
| `SEM_NOTA_CALCULADA` | 422 | A nota calculada é nula ("—"): D-62 |
| `AJUSTE_FORA_DO_LIMITE` | 422 | Fora do intervalo; a mensagem traz o intervalo ("de 5,0 a 7,0") |
| `PERIODO_FINAL_FECHADO` | 422 | O último período da disciplina está fechado |
| `ALUNO_INATIVO` | 422 | Aluno desativado |
| `AJUSTE_FORA_DA_REGRA` | 422 | No `POST /turmas/{id}/fechamento` do último período ([seção 7](#7-ajuste-da-nota-final-pelo-professor-d-43)) |

### 10.7 Quadro de médias, boletim, grade e painel

Mudanças **aditivas**, com exceção do tamanho dos vetores, que segue a quantidade de períodos (4 no modelo Brasil, igual a hoje):

- **Todas as respostas** ganham um bloco `perfil`:
  ```jsonc
  "perfil": { "versao": 3, "escala": { "minima": 0, "maxima": 10, "casasDecimais": 1 },
              "notaAprovacao": 6.0, "baseAprovacao": "exibida", "frequenciaMinima": 75.0,
              "expressao": "numero", "conceitos": [], "mediaFinal": "simples",
              "ajusteNotaFinal": "desligado", "quantidadePeriodos": 4 }
  ```
- **`GET /turmas/{id}/medias`**, em cada célula:
  - `notas`, com tamanho igual à quantidade de períodos;
  - `conceitos` (com o mesmo tamanho; só quando a expressão não é `numero`);
  - `mediaAnual`, que continua existindo e passa a ser a **nota final** (igual a hoje quando não há ajuste);
  - `mediaCalculada`;
  - `conceitoFinal`;
  - `ajuste`: `{ nota, notaCalculadaNoAjuste, justificativa, ajustadoPor: {id, nome}, ajustadoEm, valido }` ou `null`. No quadro, `justificativa` é `null` (campo presente) para quem não é o professor da disciplina nem a coordenação ou a administração (D-65 B); no boletim (JSON), a mesma regra (D-68 B); só o boletim impresso (HTML) sempre traz o texto;
  - `podeAjustar`: `{ minimo, maximo }` só para quem pode ajustar agora, senão `null`. O React não calcula o intervalo;
  - 🔧 `resultado` **continua texto** (`"em_curso"`; `promovido` é um valor novo), com `abaixoNota` e `abaixoFrequencia` ao lado (só valem no `promovido`). Não há `resultado.situacao`: ver a [10.9](#109-decisões-de-implementação-da-t11-e-da-t12-2026-11-14).
- **Boletim (JSON e HTML):** os mesmos campos por disciplina, mais a **memória de cálculo** (RF-BOL-08): versão do perfil, escala, conversão (e a faixa usada), critério do denominador e da média, forma da média final, base da aprovação e, havendo ajuste, "nota calculada 6,0; ajustada pelo professor para 7,0; justificativa: …". A justificativa sai no boletim impresso: é texto pedagógico sobre o aluno, coberto pela exportação já auditada (regra 12). Na tela do boletim (JSON e memória de cálculo), ela segue a regra do quadro (D-68 B): `justificativa: null` para quem não a vê lá, e a memória da tela usa o texto sem justificativa.
- **Grade de avaliação:** a nota ao vivo de cada aluno vem do perfil efetivo, com `conceito`.
- **Painel (`/painel/resumo`):** `escala` vem do perfil efetivo (`{minima, maxima, casasDecimais, notaMinima}`; `notaMinima` é a nota de aprovação, e o nome do campo fica por compatibilidade). "Disciplinas abaixo" compara pela base da aprovação. Saem as constantes `escalaMinima` e `escalaMaxima`.

### 10.8 Códigos de erro do M8 (tabela consolidada)

🔧 (2026-11-14, T11 e T12) Todo código criado pelo marco, com o status do tipo de erro (`TipoValidacao` 400, `TipoNaoEncontrado` 404, `TipoConflito` 409, `TipoRegraViolada` 422). O catálogo geral está na [api.md](../api.md#catálogo-de-códigos-de-erro).

| Código | Status | Onde |
| --- | --- | --- |
| `PERFIL_NAO_ENCONTRADO` | 404 | O ano da turma não tem perfil (`PerfilDaTurma`, fechamento, quadro) |
| `AJUSTE_NAO_ENCONTRADO` | 404 | `DELETE` do ajuste sem ajuste gravado |
| `DISCIPLINA_NAO_ENCONTRADA`, `BOLETIM_ALUNO_NAO_ENCONTRADO` | 404 | Ajuste: disciplina fora da turma; aluno de outra turma ou inexistente |
| `PERFIL_DESATUALIZADO` | 409 | `PUT` do perfil com `versao` velha |
| `PERFIL_INVALIDO` | 422 | Fechamento com o perfil efetivo inválido (nada é gravado) |
| `PERFIL_TRAVADO` | 422 | Item estrutural com o perfil travado, incluindo a quantidade de períodos |
| `FAIXAS_DE_SERIE_SOBREPOSTAS`, `TURMAS_SEM_SERIE`, `PERIODOS_INVALIDOS` | 422 | `PUT` do perfil |
| `MODELO_INVALIDO`, `PERIODO_EM_USO` | 422 | `POST`/`PUT /anos-letivos` |
| `SERIE_OBRIGATORIA`, `SERIE_TRAVADA` | 422 | `POST`/`PATCH /turmas` |
| `AJUSTE_DESLIGADO`, `SEM_NOTA_CALCULADA`, `AJUSTE_FORA_DO_LIMITE`, `PERIODO_FINAL_FECHADO`, `ALUNO_INATIVO` | 422 | `PUT /turmas/…/ajuste-nota-final`; `PERIODO_FINAL_FECHADO` também no `DELETE` |
| `AJUSTE_FORA_DA_REGRA` | 422 | `POST /turmas/{id}/fechamento` do último período |

### 10.9 Decisões de implementação da T11 e da T12 (2026-11-14)

- 🔧 **Autorização do ajuste:** `autorizacao.Acesso.ExigirAjustarNotaFinal`: perfil `professor` e `PodeLancar` da disciplina; coordenação e administração, 403 (já têm vínculo com a turma). Ordem real: o transporte decodifica o corpo e os ids do caminho (400 `CORPO_INVALIDO`; id malformado, 404); no serviço, turma (404), poder de ajustar (403), disciplina (404 `DISCIPLINA_NAO_ENCONTRADA`), aluno (404 `BOLETIM_ALUNO_NAO_ENCONTRADO`), campos (400 `DADOS_INVALIDOS`: nota ausente ou que não é número, justificativa), último período (422), aluno ativo (422) e o cálculo (422; só as casas a mais da nota saem como 400 `DADOS_INVALIDOS`, no meio das regras, porque dependem do perfil). `DELETE` pelas mesmas conferências, e `PERIODO_FINAL_FECHADO` vale nos dois.
- 🔧 **Fora da escala e fora do limite** são o mesmo código, `AJUSTE_FORA_DO_LIMITE`: o intervalo da mensagem já vem cortado na escala (`IntervaloDoAjuste`). Mais casas que o perfil: 400 `DADOS_INVALIDOS` com `campos.nota`.
- 🔧 **Concorrência:** o ajuste e o fechamento do último período travam a mesma linha de `turma_disciplina` (`FOR UPDATE`) até o fim da transação. Assim um ajuste não passa entre a conferência do fechamento (D-61) e o fechamento.
- 🔧 **Fechamento e D-61:** só os alunos **ativos** entram na conferência (o fechamento congela as notas deles). A decisão de o ajuste caber ou não é de `calculo.ComporNotaFinal`. O erro traz `campos["alunos.<id>"]`, sem nome de aluno.
- 🔧 **PUT idempotente:** mesma nota, mesma nota calculada, mesma justificativa **e o mesmo autor**: não grava e não audita. Outro professor com os mesmos valores grava e audita (o autor muda; `ajustadoPor` consta no valor anterior e no novo). A auditoria do cadastro leva o `id` da linha; a da alteração, o valor anterior; a da exclusão, só o anterior.
- 🔧 **Efeito no cálculo:** `apuracao.Carregar` lê os ajustes da turma e `Celula` os passa a `calculo.CalcLinhaAnual`. Quadro, boletim e painel recebem o efeito sem fórmula própria. `mediaAnual` continua sendo a nota **final**.
- 🔧 **Formato do JSON (decisão do coordenador, 2026-11-14, revisão da T11 e T12):** os campos novos de **nota de aluno** saem como **texto decimal**, como os vizinhos (`mediaCalculada`, `ajuste.nota`, `ajuste.notaCalculadaNoAjuste`, `podeAjustar.minimo` e `maximo`, os valores da memória de cálculo). Uma forma só por recurso: a tela não compara nota em ponto flutuante. A **entrada** do `PUT` do ajuste aceita texto decimal (`"6.5"`) ou número JSON; `""`, `"null"` entre aspas e qualquer texto que não seja número dão 400 `DADOS_INVALIDOS` em `campos.nota`, e nunca viram 0. A rota do perfil (10.2) e o bloco `perfil` são configuração, e **continuam como número**; no `PUT` do perfil, `""` e `"null"` entre aspas nos números são 400 `CORPO_INVALIDO`.
- 🔧 **`resultado` continua texto.** O 10.7 escreve `resultado.situacao`, mas o campo `resultado` já existe como texto (`"em_curso"`) e não muda de forma. As marcas do `promovido` saem em `abaixoNota` e `abaixoFrequencia`, ao lado de `resultado`.
- 🔧 **Resposta do `PUT` do ajuste:** a célula da disciplina no formato do quadro (`id` é o da disciplina), sem o aluno em volta: o chamador já sabe o aluno.
- 🔧 **Memória de cálculo:** no JSON do boletim, sempre; vem do **perfil que decidiu a linha de cada disciplina** (`LinhaAnual.Perfil`: o instantâneo do fechamento mais recente com todos os períodos fechados, senão o atual), com a versão desse perfil. Mudar a nota de aprovação depois do ano encerrado não reescreve o que o boletim diz ter sido usado. `memoriaCalculo` no topo é a da primeira disciplina; uma disciplina decidida por outro perfil leva a sua em `disciplinas[].memoriaCalculo`. A **faixa usada** de cada período sai no JSON em `disciplinas[].faixasUsadas` (índice em `memoriaCalculo.conversao.faixas`; nulo na conversão proporcional ou sem nota; vem de `calculo.FaixaUsada`, a mesma escolha de `NotaNaEscala`). No HTML, a memória só aparece quando há ajuste do professor na turma do aluno (a comparação da equivalência é linha a linha no HTML e o boletim sem ajuste precisa ficar igual ao de antes do M8), e a faixa usada **não** sai no HTML pelo mesmo motivo; com perfis diferentes entre disciplinas, as linhas saem por disciplina.
- 🔧 **Catálogo de auditoria:** `admin.perfil_avaliacao` e `quadro_medias.ajuste` entram em `telas.go` (matriz da 9.2), `admin.anos_letivos` passa a `DOO-L-`. Decisão do coordenador (2026-11-14, revisão da T11 e T12): `admin.perfil_avaliacao` é `DOOOL-`, porque o `PUT` do perfil cria, altera e remove ajustes por série e a matriz mostra as três células obrigatórias.
- 🔧 **Textos:** o servidor ainda não tem dicionário por idioma. Os textos novos ficam em mapas por chave, em pt-BR: `ajustenota/mensagens.go`, `boletim/textos.go`, `auditoria/textos.go` (rótulos e motivos novos da matriz) e o nome do modelo em `perfil/modelos_lista.go`. **Lista para o M10:** criar `internal/idioma` e o `es`; mover estes mapas, `perfilavaliacao/mensagens.go` e os textos antigos de `escolar`, `avaliacao`, `boletim` (template) e os rótulos e motivos antigos de `auditoria/telas.go` e `configuracao.go`. Exceção registrada: os rótulos e motivos **antigos** da matriz continuam literais.
- 🔧 **`valor_anterior` do ajuste:** `valor_anterior` e `valor_novo` são `{nota, notaCalculada, justificativa, ajustadoPor}`, um superconjunto do que a 9.1 descreve (`{nota, justificativa}`); a calculada de então e o autor ajudam a ler a história.
- 🔧 **Autor do ajuste:** o `PUT` com os mesmos valores de outro professor grava e audita (o autor muda); do mesmo professor, não faz nada.
- 🔧 **LGPD, texto do diálogo do ajuste (para a T15):** "Descreva só o percurso pedagógico. Não registre diagnóstico, saúde, comportamento nem situação familiar." A justificativa sai no boletim impresso e, no quadro e na tela do boletim, só para o professor da disciplina e a coordenação (D-65 B e D-68 B, 2026-11-15; a administração também a vê, 🔧 decisão da equipe).
- 🔧 **Para a T14:** no `PUT` do perfil, `""` (ou `"null"` entre aspas) num campo numérico responde 400 `CORPO_INVALIDO` **sem `campos`**; o formulário não consegue destacar o campo e deve evitar mandar texto vazio (enviar o número ou deixar o campo inválido no cliente).
- 🔧 **Memória por valor:** a memória de cálculo de cada disciplina é comparada com a do topo pelo valor (versão mais JSON normalizado), e não pela representação interna dos decimais. A escolha do fechamento que decide o resultado anual é só do `calculo` (`PeriodoDoResultadoAnual`); a apuração lê a versão desse fechamento.
- 🔧 **Grade:** o `perfil` do período fechado sai com `versao: 0` só se o fechamento não tiver versão gravada. Desde a `000017` `perfil_versao` é `NOT NULL`, então o caso não ocorre; o código mantém o 0 só como valor neutro.
- 🔧 **`web/src/auditoria/telas.json`** ganha `/admin?aba=perfil-avaliacao`. O diálogo do ajuste (`quadro_medias.ajuste`) não tem rota própria, então não entra no mapa.

---

## 11. Telas

Toda tela nova segue o projeto visual: alvo de toque de 44 × 44 px, cor nunca sozinha (regra 10), `NA` âmbar. Os textos seguem a skill `textos-e-idioma`. Se o dicionário do M10 já existir, as chaves entram em `pt-BR` e `es`. Senão, os textos de cada tela nova ficam num módulo `textos.ts` próprio, pronto para a extração 🔧. A ajuda contextual ganha os textos das telas novas.

### 11.1 Administração › Perfil de avaliação (`/admin?aba=perfil-avaliacao&ano=<id>`)

- **Seletor de ano letivo**, com o mais recente selecionado.
- **Faixa de estado:** "Estrutura livre até a primeira avaliação do ano", ou "Estrutura travada desde 10/02/2027 (primeira avaliação). Os itens de política continuam editáveis". Os campos travados aparecem desabilitados, com um ícone de cadeado **e** o texto "travado".
- **Seções, nesta ordem:**
  1. **Escala e conversão:** mínima, máxima, casas, forma. Na tabela de faixas, há uma linha por faixa ("a partir de 60% → nota 2") e uma prévia que o servidor devolve com o perfil salvo. O React não converte. 🔧 (2026-11-14, T14) A prévia saiu do M8: o `GET` do perfil não a devolve, e a própria lista "a partir de X% → nota Y" já é a forma legível da conversão. Se a escola pedir, a prévia volta como campo do `GET`, calculado pelo pacote `calculo`.
  2. **Períodos e média final:** forma da média; os pesos aparecem só com a `ponderada`; critério da média anual (ADR-0009). A quantidade e as datas ficam em Anos letivos, com um link.
  3. **Aprovação:** nota; base (D-42), com o exemplo "6,95 aparece como 7,0: com 'nota exibida', o aluno está aprovado"; permite reprovação.
  4. **Frequência:** mínima; falta justificada conta.
  5. **Critério do denominador** (ADR-0009), com o exemplo da cobertura.
  6. **Expressão do resultado:** número, conceito ou os dois; a tabela de conceitos.
  7. **Ajuste da nota final pelo professor:** desligado, limitado (com o limite) ou livre.
  8. **Ajustes por série:** uma lista com nome e faixa ("1º ciclo: fundamental, 1º a 3º ano"). O editor mostra cada item com a escolha "igual ao ano" ou um valor próprio.
- **Gravar:** um diálogo de confirmação mostra o alcance ("vale para 64 disciplinas com período aberto e 230 alunos") e, com o perfil travado, lembra que só os itens de política mudam.
- **A tela mostra só o que o M8 usa:** nada de recuperação, modalidades, idioma, nome do período ou da série, nem documento do aluno.
- A coordenação vê a tela em modo de leitura. O professor não vê a aba.

### 11.2 Anos letivos e turmas

- **Novo ano letivo:** escolha do modelo (só "Brasil" no M8) e de 2 a 6 períodos, com 4 sugeridos.
- **Turma:** os campos "Nível" (Ensino fundamental, Ensino médio) e "Ano" (1º a 9º), e uma coluna "Série" na lista. Os avisos de `SERIE_OBRIGATORIA` e `SERIE_TRAVADA` aparecem no campo.

### 11.3 Quadro de médias

> Orientação de LGPD do diálogo do ajuste (texto sob o campo da justificativa) e demais decisões de implementação do ajuste: ver a [10.9](#109-decisões-de-implementação-da-t11-e-da-t12-2026-11-14).

- As colunas seguem a quantidade de períodos.
- A média final mostra a nota final. Com ajuste, aparece a marca em texto "ajustada", e a calculada fica no detalhe da célula.
- Com `podeAjustar`, a célula ganha o botão "Ajustar" (44 × 44 px), que abre um diálogo com:
  - a nota calculada;
  - o intervalo permitido, vindo da API;
  - o campo da nota;
  - a justificativa obrigatória, com contador de 500;
  - os botões "Salvar" e "Retirar ajuste".
- Ajuste fora da regra: marca "ajuste a revisar", em texto.
- `promovido` aparece como "Promovido" (D-60).
- O conceito aparece no lugar do número ou ao lado dele, conforme a expressão.

### 11.4 Boletim

A coluna final mostra a nota final e o conceito, conforme a expressão. A memória de cálculo ganha o perfil e o ajuste ([10.7](#107-quadro-de-médias-boletim-grade-e-painel)). O HTML impresso segue a tela.

### 11.5 Capturas (`ferramentas/telas`, pasta `docs/telas/m8/`)

O banco de demonstração ganha um segundo ano letivo, só para as capturas, com um perfil de escala 1–10, tabela de faixas, um ajuste "1º ciclo" com conceito e o ajuste da nota final ligado.

Capturas:
- perfil livre;
- perfil travado;
- tabela de faixas;
- ajustes por série;
- modo de leitura da coordenação;
- turma com série;
- quadro com nota ajustada e com o diálogo de ajuste;
- boletim com a memória de cálculo do ajuste;
- quadro e boletim com conceito.

Tudo em claro e escuro, a 1024 px e no tablet. As capturas existentes do 4ºB (modelo Brasil) não podem mudar ([12.3](#123-equivalência-sobre-o-banco-de-demonstração)).

---

## 12. Garantia do modelo Brasil

É a exigência mais importante do marco (ADR-0017, item 7). Ela é provada em quatro camadas.

### 12.1 Por construção

- O modelo Brasil é o comportamento de hoje, campo a campo: 0–10, uma casa, proporcional, `cadastrados`, `nota_exata`, simples, aprovação 6,0 pela nota exibida, 75% com falta justificada contando, número, sem ajuste.
- A migração copia os valores **efetivos** da escola ([3.8](#38-ordem-do-up)).
- A etapa 2 proporcional, com mínima 0 e máxima 10, calcula `atingidos × 10 ÷ denominador` em fração exata e arredonda essa fração com meia unidade para cima ([4.3](#43-etapa-2-nota-na-escala); D-63). A nota exibida é a mesma do M7, o que o oráculo prova em todas as triplas até 60 objetivos. O caminho do `decimal` e do `Round` do M7 deixou de ser a garantia por construção 🔧 (2026-11-14).
- A comparação com a aprovação usa a nota exibida, como o `CalcResultado` de hoje.
- **Diferenças de valor admitidas no marco**, todas declaradas e feitas antes da refatoração, sobre o código do M7b: a T3 (média parcial com o período aberto) e a [D-63](../../produto/decisoes-pendentes.md#d-63--precisão-da-nota-exata-na-média-anual-) (média anual pela fração exata, e não pela exata com 4 casas). As duas estão na [15.3](#153-defeito-anterior-corrigido-antes-da-refatoração). Nenhuma muda o banco de demonstração, e a T10 continua fechando com diferença vazia.

### 12.2 Casos de teste e oráculo

- **CT-01 a CT-18:** as entradas e os valores esperados não mudam. Só muda a chamada, que passa a receber `perfilBrasilDeTeste()`. O `guardiao-calculo` revisa o diff de `calculo_test.go`, e nenhum literal de entrada ou de resultado pode mudar.
- **Oráculo congelado:** as funções `CalcNota`, `CalcMedia`, `CalcResultado` e `Arredondar` do M7 são copiadas, como estão, para `oraculo_m7_test.go`. Dois testes comparam o pacote novo com elas:
  - **`TestEquivalenciaOraculoNota`:** todas as combinações de `0 ≤ atingidos ≤ avaliados ≤ cadastrados ≤ 60`, nos dois critérios. Exige a mesma nota e as mesmas contagens;
  - **`TestEquivalenciaOraculoMedia`:** 20.000 combinações com semente fixa, de 4 períodos com nota ou nulos, nos dois critérios de média, com notas e frequências nas bordas de 6,0 e 75%. Exige a mesma média e a mesma situação.

### 12.3 Equivalência sobre o banco de demonstração

Uma ferramenta nova, `ferramentas/equivalencia`, que fala com a **API HTTP**. A API é a superfície estável entre as duas versões, então a mesma ferramenta serve antes e depois. Ela entra como admin e grava, em JSON canônico e ordenado:
- `GET /turmas/{id}/medias` de todas as turmas;
- `GET …/boletim` de todos os alunos, e o texto do `boletim.html` sem carimbos de hora;
- `GET /painel/resumo` de cada turma × período;
- `GET /turmas/{id}/alertas`.

**Procedimento:**
1. Na base do M8 (o M7b, antes de qualquer tarefa), cria um banco `alcance_equiv_demo`, roda o `ferramentas/demo` e grava a linha de base.
2. Aplica a correção da [15.3](#153-defeito-anterior-corrigido-antes-da-refatoração) e grava a **segunda** linha de base. A diferença entre as duas só pode estar nas médias parciais listadas ali, e o `guardiao-calculo` aprova essa lista.
3. Sobe o código do M8 **sobre o mesmo banco**, sem recriar os dados. Isso testa a migração `000016` com dados reais de demonstração: fechamentos, avaliações e períodos abertos.
4. Grava de novo e compara com a segunda linha de base. **Cada campo da linha de base precisa ter o mesmo valor; campos novos são ignorados.** A diferença precisa ser vazia.

As linhas de base ficam em `ferramentas/equivalencia/linha-de-base/` (dados fictícios). As capturas do 4ºB conferem o mesmo visualmente.

### 12.4 Integração

- **`TestFechamentoModeloBrasilIgual`:** fechar um período com o perfil migrado grava `nota`, `nota_exata`, contagens e `criterio_denominador` iguais aos do M7 para o mesmo cenário, além do instantâneo.
- **Conferência da planilha:** se a planilha de 2026 estiver disponível na máquina (ela fica fora do Git, D-11), a conferência do extrator (H-601) roda antes e depois, com o mesmo resultado. Senão, fica para o H-603, que vem depois do M8 (ADR-0017).

---

## 13. Testes obrigatórios

### 13.1 Pacote `calculo` (unidade, 100% de cobertura)

| Teste | Caso | Esperado |
| --- | --- | --- |
| CT-01 a CT-18 | Os de hoje, com `perfilBrasilDeTeste()` | Os mesmos valores ([12.2](#122-casos-de-teste-e-oráculo)) |
| `TestEquivalenciaOraculoNota`, `TestEquivalenciaOraculoMedia` | [12.2](#122-casos-de-teste-e-oráculo) | Iguais ao M7 |
| CT-M8-01 `TestFaixasBordas` | Tabela 1–5 de 60% (PY-02): 12/20 = 60%; 23/40 = 57,5%; 9/10 = 90%; 26/29 = 89,66% | 2; 1; 5; 4. Borda inferior inclusiva; 100% na última faixa |
| CT-M8-02 `TestEscala1a5` | 17 de 25 cadastrados (PY-01), tabela de 60%; a mesma entrada com `proporcional` 1–5 e 0 casas | 68% → **2**; contraprova 1 + 0,68 × 4 = 3,72 → **4** |
| CT-M8-03 `TestEscala1a10Tabela` | AR-02: 13/20; 32/50; 19/20; 0 de 12 com tudo `NA` | 7; 6; 10; **1** (nunca 0) |
| CT-M8-04 `TestProporcionalComMinima` | 4/10 em 1–10, 0 casas, `proporcional` | 4,6 → **5** (L3: a tabela é o contorno) |
| CT-M8-05 `TestMediaPonderada` | Notas 6,0; 7,0; 8,0 com pesos 1, 1 e 2. Depois, 6,0; nulo; 9,0 com pesos 1, 2 e 3 | 29 ÷ 4 = 7,25 → **7,3**; 33 ÷ 4 = 8,25 → **8,3** (o período nulo sai do numerador e do divisor) |
| CT-M8-07 `TestAprovacaoD42` | Média exata 6,95, aprovação 7,0, uma casa; e média exata 6,5, aprovação 7, 0 casas | Base exibida: 7,0 → **aprovado**; base exata: **reprovado por aproveitamento**. Com 0 casas: 7 → aprovado pela exibida, reprovado pela exata |
| CT-M8-08 `TestAjusteLimite` | Calculada 6,0, limite 1 | 7,0 aceito; 5,0 aceito; 7,1 `ErrAjusteForaDoLimite`; 7,05 `ErrAjusteCasas`; 11 `ErrAjusteForaDaEscala` no modo livre; modo desligado `ErrAjusteDesligado`; calculada nula `ErrSemNotaCalculada` |
| CT-M8-09 `TestAjusteMudaResultado` | Calculada 5,5 (reprovado) com ajuste 6,0; depois, a calculada muda para 4,5 com limite 1 | Aprovado com `Final` 6,0 e `Calculada` 5,5 preservada; depois `AjusteForaDaRegra`, com `Final` 4,5 e reprovado |
| CT-M8-10 `TestConceito` | Conceitos 1/4/6/8/10; notas exibidas 8, 7,9 e 10; expressão `numero` | "Avanzado", "Alcanzado", "Destacado"; "" |
| CT-M8-11 `TestSemReprovacao` | Média 3, frequência 60%, `permiteReprovacao = false`, ano fechado | `promovido`, com `abaixoNota` e `abaixoFrequencia` |
| CT-M8-12 `TestFaltaJustificadaNaoConta` | F = 2, FJ = 3, 49 dias, `faltaJustificadaConta = false` | (49 − 2) ÷ 49 = **95,9%**; com `true`, 89,8% |
| CT-M8-13 `TestNulaEmQualquerEscala` | Avaliados = 0 com proporcional 0–10, tabela 1–5 e tabela 1–10 | Nota `nil` nos três; não entra na média |
| CT-M8-14 `TestArredondarCasas` | 7,3684 (1 casa); 3,5 (0); 7,345 (2); 18/33 × 10 (1) | 7,4; 4; 7,35; 5,5 |
| CT-M8-15 `TestValidarPerfil` | Faixas sem 0% na primeira; faixas fora de ordem; nota fora da escala; conceitos sem a mínima; limite com o modo livre; mínima ≥ máxima | Um erro por campo, com o nome do campo |
| CT-M8-16 `TestCriterioDoInstantaneo` | Período 1 fechado com `nota_exata`; período 2 fechado com `nota_arredondada` | Cada período entra com o seu critério (ADR-0009, item 5) |
| CT-M8-17 `TestCTM8_17_*` (D-69 A, D-71 A) | 10 dias × 2 aulas: 12 faltas = 40,0%; 4 faltas em 4 dias = 80,0% (não 60,0%); borda de 75% no quadro (5 faltas aprovam, 6 reprovam por frequência); painel por aula | A frequência é sobre as aulas dadas, nunca fora de 0 a 100, igual no quadro, no boletim, no painel e no alerta |

### 13.2 `servico/perfil` (unidade, 100%)

`TestEfetivoSemSerie`, `TestEfetivoNaFaixaSobrepoe`, `TestEfetivoItemNuloHerda`, `TestEfetivoForaDasFaixas`, `TestConceitosDoAjusteSubstituem`, `TestMudancasEstruturaisEscala`, `TestMudancasEstruturaisAjusteComConceito`, `TestAjusteSoDePoliticaNaoEEstrutural`, `TestRotuloNaoEEstrutural`, `TestInstantaneoIdaEVolta`.

### 13.3 Integração (PostgreSQL real)

| Teste | Verifica |
| --- | --- |
| `TestMigracao16Reversivel` | `up`, `down` e `up`, com o esquema esperado |
| `TestMigracao16CopiaParametros` | Uma escola com `media_minima = 7` e `criterio_media_anual = nota_arredondada` gera perfis com esses valores, `casas = 1`, e trava os anos com avaliação |
| `TestMigracao16CopiaParametros`, `TestMigracao16CasasSempreUma`, `TestMigracao16DownRecusaDadoQuePerderia`, `TestMigracao16Restricoes` | 🔧 (T4, em `internal/testebanco/esquema_perfil_test.go`) Cópia com `casas = 1`, trava (`A`/`NA`/fechamento, e não `NAV`), instantâneo preenchido, recusa do `down` e `CHECK`s críticos |
| `TestInstantaneoMigradoIgualAoDoGo` | 🔧 **Vai para a T8** (o codificador Go nasce na T7). Compara o instantâneo do SQL com o do Go, pelo [formato 1](#formato-1-do-instantâneo--2026-11-14) |
| `TestFechamentoModeloBrasilIgual` | [12.4](#124-integração) |
| `TestAnoLetivoCriaPerfil` | Todo ano tem exatamente um perfil, criado na transação; `MODELO_INVALIDO` |
| `TestPrimeiraAvaliacaoTrava` | O primeiro `A`/`NA` trava, com auditoria; `NAV` não trava; voltar a `NAV` não destrava; o primeiro fechamento trava |
| `TestPerfilTravadoRecusaEstrutural` | Estrutural → 422 `PERFIL_TRAVADO` com os campos; política → 200, com a auditoria antes e depois e a `versao` subindo; `PERFIL_DESATUALIZADO` |
| `TestPoliticaValeParaPeriodosAbertos` | Mudar a nota de aprovação muda o resultado só com período aberto; com o ano todo fechado, vale o instantâneo |
| `TestQuantidadeDePeriodos` | 3 e 6 períodos no ano; `PERIODO_EM_USO`; `PERFIL_TRAVADO` na mudança da quantidade |
| `TestAjustePorSerie` | Turma do 1º ano com `permiteReprovacao = false` → `promovido`; a do 4º ano → reprovado |
| `TestSerieObrigatoriaETravada` | `SERIE_OBRIGATORIA`, `TURMAS_SEM_SERIE`, `SERIE_TRAVADA`; troca dentro da mesma faixa aceita |
| `TestAjusteNotaFinal` | O professor da disciplina ajusta; a auditoria guarda nota, calculada, justificativa e `alunos_ids`; o quadro e o boletim mostram a final e a calculada; `DELETE` volta para a calculada |
| `TestAjusteDepoisDoUltimoFechamento` | 422 `PERIODO_FINAL_FECHADO`; depois da reabertura, aceito |
| `TestFechamentoComAjusteForaDaRegra` | 422 `AJUSTE_FORA_DA_REGRA` |
| `TestEscolaSemParametros` | `PUT /escola` com `mediaMinima` → 400 |

### 13.4 Autorização (os 404 primeiro)

| Teste | Esperado |
| --- | --- |
| `TestAjusteProfessorSemVinculo404` | Professor sem vínculo com a turma → **404** |
| `TestAjusteAlunoDeOutraTurma404` | Aluno de outra turma no caminho → **404** |
| `TestAjusteDisciplinaDeOutro403` | Professor com vínculo na turma, mas sem a disciplina → 403 |
| `TestAjusteCoordenacaoEAdmin403` | Coordenação e administração → 403 |
| `TestPerfilPermissoes` | Professor no `GET` → 403; coordenação no `GET` → 200 e no `PUT` → 403 |

### 13.5 Catálogo e mínimo

`TestTodaRotaTemTelaEAcao`, `TestCatalogoSemRotaMorta`, `TestCelulasObrigatoriasCobremEntidades` e `TestTelasDoFrontendExistem` passam com as rotas novas. `TestMinimoPorEntidade` ganha os casos `perfil_avaliacao`, `perfil_avaliacao_serie` e `nota_final_ajuste`, com a célula desligada.

### 13.6 Frontend (Vitest)

- O formulário do perfil mostra o erro de cada campo pelo código da API.
- Com o perfil travado, os campos estruturais ficam desabilitados e com o texto "travado".
- Os pesos aparecem só com a média ponderada.
- O quadro desenha 3 e 6 colunas de período.
- O diálogo de ajuste usa o intervalo de `podeAjustar` e exige a justificativa.
- O boletim mostra a memória de cálculo do ajuste.
- **Nenhuma aritmética de nota no React:** o teste usa respostas falsas com valores que nenhuma conta local reproduziria.

---

## 14. Ordem de execução

Cada tarefa cabe numa revisão e termina com os testes passando. A coluna "Agente" indica quem implementa e, entre parênteses, quem revisa.

| # | Tarefa | Agente |
| --- | --- | --- |
| T1 | **Ferramenta de equivalência** (`ferramentas/equivalencia`) e a primeira linha de base sobre o demo, **na base do M7b, sem nenhuma mudança** | `qa-testes` |
| T2 | **Oráculo congelado:** `oraculo_m7_test.go` e os testes exaustivos, que passam já na base | `guardiao-calculo` |
| T3 | **Correção da média parcial** (ADR-0009, item 5; [15.3](#153-defeito-anterior-corrigido-antes-da-refatoração)) no código atual; segunda linha de base e a lista das células que mudaram | `dev-backend-go` (`guardiao-calculo` aprova a lista) |
| T4 | 🔧 **Migração `000016` (aditiva)** (`up`, `down`, cópia, trava, instantâneo anulável), com `TestMigracao16Reversivel` e `TestMigracao16CopiaParametros`; fixa o formato 1 do instantâneo ([3.5](#35-fechamento-e-nota_fechada-alteradas)). Concluída em 2026-11-14 | `dba-postgres` |
| T5 | **`calculo`, etapas 1 e 2:** tipos, `PercentualObjetivos`, `NotaNaEscala`, `Arredondar(casas)`, `Validar`; CT-01 a CT-18 migrados; CT-M8-01 a 04, 13, 14 e 15. Testes primeiro | `guardiao-calculo` (testes) e `dev-backend-go` |
| T6 | **`calculo`, média e resultado:** `CalcMediaFinal`, `ComporNotaFinal`, ajuste, conceito, frequência, `CalcResultado`, `CalcLinhaAnual`, `ResultadoGeralBoletim`; CT-M8-05 a 12 e 16; 100% de cobertura | `guardiao-calculo` (testes) e `dev-backend-go` |
| T7 | **Domínio e `servico/perfil`:** tipos, modelo Brasil, `Efetivo`, instantâneo, `MudancasEstruturais`; testes da [13.2](#132-servicoperfil-unidade-100) | `dev-backend-go` (`guardiao-calculo`) |
| T8 | **Repositório:** perfil, ajustes por série, trava, série da turma, instantâneo do fechamento, ajuste da nota final, contagem do alcance; 🔧 `TestInstantaneoMigradoIgualAoDoGo` (veio da T4) | `dev-backend-go` (`dba-postgres`) |
| T9 | **Serviço do perfil e dos anos letivos:** `GET`/`PUT`, criação no `POST /anos-letivos`, 2 a 6 períodos, trava na avaliação e no fechamento, auditoria; série na turma | `dev-backend-go` |
| T10 | **Consumidores no cálculo novo:** quadro, boletim (JSON e HTML), fechamento (instantâneo), grade, painel e alertas; `escola` sem parâmetros; 🔧 **migração `000017_escola_sem_parametros`** (preenche instantâneos nulos, `SET NOT NULL`, remove as colunas de `escola`, `down` que as recria a partir do perfil); fim do `[4]`. **Fecha com a equivalência da T1 sem diferença** | `dev-backend-go` (`guardiao-calculo`) |
| T11 | **Ajuste da nota final:** serviço, autorização, auditoria e efeito no quadro, no boletim e no fechamento | `dev-backend-go` |
| T12 | **Transporte:** rotas, códigos de erro, catálogo de auditoria e telas; testes da [13.4](#134-autorização-os-404-primeiro) e da [13.5](#135-catálogo-e-mínimo) | `dev-backend-go` |
| T13 | **Revisão de autorização e LGPD** (ajuste, justificativa no boletim, 404) | `seguranca-lgpd` |
| T14 | **Frontend, administração:** cliente e tipos; Escola sem parâmetros; Anos letivos (modelo e períodos); aba Perfil de avaliação com os ajustes por série; série na turma | `dev-frontend-react` |
| T15 | **Frontend, consumo:** quadro (N períodos, conceito, diálogo de ajuste), boletim (memória), grade, painel (escala) | `dev-frontend-react` (`engenheiro-interfaces`) |
| T16 | **Demonstração e capturas:** o segundo ano do demo, `m8` e `--todos`; conferência de que as capturas do 4ºB não mudaram | `engenheiro-interfaces` (`revisor-design-a11y`) |
| T17 | **Revisão final do cálculo:** equivalência, diff dos CT, cobertura e busca por critério fixo (P1 a P5) | `guardiao-calculo` |
| T18 | **Documentos** da [seção 17](#17-documentos-a-atualizar-na-entrega) e a seção "Situação" deste contrato | `analista-requisitos` (skill `documentar`) |

T1 a T3 vêm antes de tudo e na ordem: sem a linha de base, nada prova a equivalência. As tarefas T4 e T5 a T7 podem correr em paralelo. T14 pode começar depois da T9, contra este contrato.

---

## 15. Fora do escopo, riscos e defeitos anteriores

### 15.1 Fora do escopo

| Fica para depois | Marco |
| --- | --- |
| Instrumentos, prova, modalidade mista e os pesos da mista; o primeiro lançamento de nota que trava o perfil | M9 |
| Recuperação (substitutiva, paralela, exame final, oportunidades), lançamento da recuperação e do exame | M9 |
| Pendência de disciplina (D-44) e informe descritivo (D-45) | M9 |
| Idioma, dicionário `es`, nome do período e da série vindos do perfil, formatos por local | M10 |
| Modelos Paraguai e Argentina ("a confirmar"), tipo de documento do aluno, casos PY e AR como testes de modelo | M11 |
| Lacunas L1 (faixas sobre pontos), L2 (média sobre o percentual acumulado), L3 (proporcional com piso), L6b (promoção por conjunto de disciplinas) e L8 (frequência por número de faltas, atraso) | Só se a escola confirmar, cada uma como opção nova (ADR-0017, consequências) |
| Destravar o perfil depois da primeira avaliação | Rejeitado pela ADR-0017 ("mudar o perfil a qualquer momento") |
| Copiar o perfil do ano anterior ao criar um ano | Não decidido. Possível evolução |
| Ajuste da nota de um período, e não só da final | Fora da D-43 |

### 15.2 Riscos

| Risco | Cuidado |
| --- | --- |
| Diferença invisível de arredondamento na refatoração | Oráculo exaustivo, equivalência sobre o demo migrado, revisão do diff dos CT ([seção 12](#12-garantia-do-modelo-brasil)) |
| `numeric(5,2)` lido como `7.40` e impresso com duas casas no boletim HTML | A formatação usa sempre as casas do perfil (`StringFixed(casas)`). A equivalência compara o texto do HTML |
| Instantâneo montado pelo SQL diferente do montado pelo Go | `TestInstantaneoMigradoIgualAoDoGo` (T8); o campo `formato` permite evoluir |
| Escola brasileira com 3 ou 6 períodos antes do M10 verá "bimestre" na tela | Até o M10, o texto exibido continua "bimestre", como no M7 🔧. Nenhuma escola com quantidade diferente de 4 começa antes do M10, que corre em paralelo e traz o vocabulário |
| Parâmetros da escola perdidos numa instalação sem ano letivo | Aceito: não há escola em produção. A tela de Escola deixa de mostrar os parâmetros, e o perfil nasce com o modelo |
| Trava gravada na transação de toda avaliação aumenta a disputa pela linha do perfil | O `UPDATE` só roda quando a leitura sem bloqueio encontra a trava ausente: uma vez por ano |
| Conflito entre o `PUT` do perfil e a primeira avaliação simultânea | O `PUT` lê o perfil com `FOR UPDATE`; a trava atualiza a mesma linha; as duas operações se serializam, e a segunda vê o estado da primeira |
| Ajuste da nota final usado para contornar o cálculo | Desligado por padrão; limite configurável; justificativa obrigatória; auditoria obrigatória e encadeada; a calculada sempre visível |

### 15.3 Defeito anterior corrigido antes da refatoração

| Defeito | Onde | Efeito hoje | Correção |
| --- | --- | --- | --- |
| Com `nota_exata`, a média anual usa a razão exata dos períodos **fechados**, mas a nota **arredondada** dos períodos **abertos**. A ADR-0009, item 5, manda usar a razão exata de cada período | `quadro.go` e `boletim.go` (`cel.Notas[idx] = res.Nota` no período aberto) | A média parcial pode diferir em 0,1. A média final de um ano todo fechado **não** é afetada, porque todos os períodos vêm do fechamento | Usar a exata no período aberto, na T3, **antes** da refatoração e isolada dela. A segunda linha de base lista as células que mudam, e o `guardiao-calculo` as aprova. É a única diferença de valor admitida no marco 🔧. **Feito (2026-11-14):** a exata do período aberto usa as mesmas 4 casas da gravada no fechamento (`calculo.CasasNotaExata`), para que a média não mude ao fechar o período. A lista de células ficou vazia no demo ([plano, T3](../../engenharia/planos/2026-11-14-m8-perfil-de-avaliacao.md#t3-média-parcial-concluída-em-2026-11-14)) |
| Com `nota_exata`, a média anual soma a exata **com 4 casas** de cada período (`nota_fechada.nota_exata`, `numeric(10,4)`), e não a fração exata. Com mais de 38 objetivos num período, a média pode diferir em 0,1 da conta exata e da planilha, inclusive na aprovação (15/53 e 39/43: 6,0 em vez de 5,9) | `quadro.go` e `boletim.go` | Diferença de 0,1 só com períodos grandes; nenhuma no demo nem com até 20 objetivos por período (`TestD63_SemMudancaAte20Objetivos`) | **[D-63](../../produto/decisoes-pendentes.md#d-63--precisão-da-nota-exata-na-média-anual-), decidida pelo responsável em 2026-11-14:** a média usa a fração exata (`calculo.RazaoExata`, `CalcMediaExata`, `CalcMediaAnual`), refeita a partir das contagens também no período fechado. Feita logo depois da T3, antes da refatoração. Mudança de valor declarada |
| Valor da API `notas` do período fechado com `nota_exata` | `apuracao.Celula` (quadro e boletim) | Na primeira versão do M8, trazia a exata de 4 casas (5,4545), e a tela a mostrava assim | Passa a ser a nota exibida (1 casa no modelo Brasil: 5,5); a tela é a mesma do M7. É mudança declarada de valor da API, não de nota |

**Mudanças declaradas de valor depois da revisão final (respostas do responsável, 2026-11-15):**

| Mudança | Onde | Efeito | Decisão |
| --- | --- | --- | --- |
| O aluno com exatamente 80,0% de frequência sai do alerta "frequência em risco" (79,9% entra) | `analise.limiarFrequenciaEmRisco` e `AlunosFrequenciaRiscoDaTurma` | Só quem tem 80,0% exatos muda; nenhum no demo | [D-64](../../produto/decisoes-pendentes.md) B |
| A média da disciplina na turma no painel (`Disciplinas[].Media` e a evolução) parte da nota **exibida** (as do quadro), e não da exata de 4 casas | `painel` (saiu `NotasParaMedia`) | Diferença de até 0,1 só com período fechado de fração não exata **e** `criterio_media_anual = nota_exata` (o padrão do modelo Brasil): três alunos com 0,5, 0,5 e 2,1 → 1,0, antes 1,1; nenhuma no demo | [D-67](../../produto/decisoes-pendentes.md) B |
| `ajuste.justificativa` do quadro vem `null` para quem não é o professor da disciplina nem a coordenação ou a administração | `quadro.MontarCelula`, `autorizacao.Acesso.VeJustificativaDoAjuste` | Mudança de forma e de visibilidade da API; o boletim não muda | [D-65](../../produto/decisoes-pendentes.md) B |
| `disciplinas[].ajuste.justificativa` do **JSON do boletim** vem `null` para quem não a vê no quadro (mesma regra, `VeJustificativaDoAjuste`); o resto do ajuste não muda. O HTML (`boletim.html`) não muda e continua com o texto, com a impressão auditada | `boletim.DisciplinaBoletim.VeJustificativa`, `ajusteDoBoletimParaJSON` | Mudança de visibilidade da API; o boletim impresso e a equivalência não mudam | [D-68](../../produto/decisoes-pendentes.md) B |

| A frequência da turma por disciplina conta a falta por aula e usa as **aulas dadas** como denominador (antes, `FaltasDaTurma` contava faltas por aula sobre dias; o alerta, faltas e dias) | `repositorio.FaltasDaTurma`, `AlunosFrequenciaRiscoDaTurma`, `calculo.CalcFrequencia` (limita a 0..100) | Só muda a turma por disciplina com mais de uma aula da mesma disciplina no dia: 10 dias × 2 aulas e 12 faltas = 40,0% (antes −20% sobre dias); 3 faltas em 20 aulas = 85,0% no quadro e no alerta (antes 70,0% e 80,0%). Turma com regente: nenhum valor muda. **Lista declarada, a aprovar pelo coordenador e pelo `guardiao-calculo`** (a linha de base **não** foi regravada). Sobre o `alcance_equiv_demo`: **399 diferenças em 62 arquivos**, de 98 conferidos. **7ºA** (por disciplina, todos os 28 alunos, A01 a A28; só frequência e aulas dadas): **396 diferenças** em 61 arquivos, a saber 1 de `medias`, 28 de boletim JSON, 28 de boletim HTML e 4 de painel; `frequenciaAnual` do boletim e de cada disciplina em `medias`, `alunos[].frequencia` e `frequencia.{dias,percentual,presencas}` do painel. Exemplos de pares antigo para novo: 96,3 para 97; 92,6 para 93,9; 90,4 para 92,1; painel do 1º período, 1176 para 1428 aulas e 93,7% para 94,8%. Formato: no JSON o valor sai sem zeros à direita (convenção da API: `"97"`); no HTML, com a casa (`97.0%`). **A frequência de períodos já fechados também muda**: no painel do 7ºA, o 2º período passa de 93,5% para 94,7% e o 3º, de 93,3% para 94,6%. A RN-05 congela só a **nota** do fechamento; nenhuma tabela guarda a frequência no fechamento, então ela é sempre recalculada da chamada (ver a [D-73](../../produto/decisoes-pendentes.md)). **Superado pelo [M8b](m8b-frequencia-por-disciplina.md):** a frequência passa a ser congelada no fechamento (D-73 B, `frequencia_fechada`), a linha de base é regravada sobre a lista desta linha, e o resultado do M8b tem a sua própria lista de diferenças ([seção 11 do contrato do M8b](m8b-frequencia-por-disciplina.md#11-equivalência-mudanças-declaradas)) **4ºB** (regente): **3 diferenças**, todas na ordem dos alertas de frequência (1 arquivo de alertas); os três alertas mantêm os valores (60,7, 79,8 e 59,5). A consulta não tinha `ORDER BY` e passou a ordenar por `al.nome, al.id`; a ordem gravada era incidental. A 5ºA não mudou. Nenhuma nota, média ou resultado mudou | [D-69](../../produto/decisoes-pendentes.md) A e [D-71](../../produto/decisoes-pendentes.md) A |

A D-66 (A) não mudou código: ajuste permitido enquanto o último período estiver aberto.

**Encontrados e corrigidos pela refatoração, sem mudar valor:**
- a `nota_exata` do fechamento refeita fora do pacote `calculo` (`avaliacao/fechamento.go`). Corrigido já na T3: o fechamento grava a `Exata` do `CalcNota`;
- o resultado geral do boletim calculado no serviço;
- a frequência do alerta "frequência em risco" calculada em SQL (`repositorio/analise.go`), que ignoraria a opção "falta justificada conta". O SQL passa a devolver as contagens, e o percentual sai de `CalcFrequencia`. O limiar do alerta não muda (mudou depois, na D-64 B);
- a escala fixa 0–10 no painel.

---

## 16. Perguntas ao responsável

**Respondidas em 2026-11-14** (D-59 a D-62): a 1 mudou o contrato (sai a opção "último período"); a 2, a 3 e a 4 confirmaram a recomendação, que deixa de ser provisória. Texto original: cada pergunta tinha um **valor provisório**, marcado como tal, que o código usaria até a resposta. Trocar depois é uma mudança pequena e localizada no pacote `calculo`. Nenhuma delas afeta o modelo Brasil, que não usa essas opções. Ao serem respondidas, vão para [decisoes-pendentes.md](../../produto/decisoes-pendentes.md) como D-59 a D-62.

| # | Pergunta | Exemplo | Decisão |
| --- | --- | --- | --- |
| 1 | Na escola que usa a nota do **último período** como nota final, o que acontece se o último período ficar sem nota? | O aluno tem 6,0, 7,5 e 8,0 nos três primeiros trimestres, e o último ficou sem nenhum objetivo avaliado | **Decidido (D-59):** a opção "último período" sai do perfil. O aluno precisa atingir a **média final** dos períodos, e não a nota de um período |
| 2 | Numa série **sem reprovação** (ex.: 1º e 2º grado na Argentina), o que o boletim diz e a falta também deixa de reprovar? | Aluno do 1º grado com média 3 em Matemática e 60% de frequência | Diz **"Promovido"**, sem reprovação por nota **nem** por frequência. O quadro marca "abaixo da nota" e "abaixo da frequência" para a escola acompanhar |
| 3 | Um ajuste da nota final que **deixa de caber** na regra continua valendo? Isso acontece quando a nota calculada muda depois, quando a escola reduz o limite ou quando desliga a opção | Calculada 6,0 e limite 1: o professor ajusta para 7,0. Depois, uma correção no último período baixa a calculada para 5,5 | O ajuste **fica registrado, mas não vale** enquanto estiver fora da regra. O quadro mostra "ajuste a revisar", e o último período só fecha depois que o professor refaz ou retira o ajuste |
| 4 | O professor pode dar nota final a um aluno **sem nenhuma nota calculada** ("—")? | Aluno transferido em novembro, sem objetivo avaliado na disciplina | **Não**: o ajuste existe para ajustar uma nota calculada, e sem ela o boletim mostra "—". A alternativa é permitir só no modo "livre" |

---

## 17. Documentos a atualizar na entrega

| Documento | O que muda |
| --- | --- |
| [modelo-de-dados.md](../modelo-de-dados.md) | `perfil_avaliacao`, `perfil_avaliacao_serie`, `nota_final_ajuste`; `periodo.peso` e 1–6; série em `turma`; instantâneo em `fechamento`; `nota_fechada.nota` com 2 casas; `escola` sem parâmetros; linha da migração `000016`; diagrama |
| [api.md](../api.md) | Rotas e códigos da [seção 10](#10-api); a convenção de decimais passa a "casas do perfil"; `/escola` sem parâmetros; períodos de 2 a 6 |
| [ADR-0009](../adr/0009-criterios-de-calculo-configuraveis.md) | Nota: o item 6 (aviso do alcance) foi implementado no M8; o item 5 vale também para o período aberto (defeito da [15.3](#153-defeito-anterior-corrigido-antes-da-refatoração)) |
| [ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md) | Nota de detalhamento: o ajuste da nota final entrou no M8; a quantidade de períodos é o número de linhas de `periodo`; o esquema só tem o que cada marco usa |
| [Contrato do M7b](m7b-motor-de-auditoria.md) | Na 4.3 e na 13, `nota_final_ajuste` entregue no M8, e não no M9; as telas novas da [9.2](#92-catálogo-de-telas-acréscimos-à-tabela-41-do-m7b) |
| [rastreabilidade.md](../../rastreabilidade.md) | RN-02, RN-04 a RN-08 e RF-ADM-04 → M8, com os testes da [seção 13](#13-testes-obrigatórios) |
| [estrategia-de-testes.md](../../qualidade/estrategia-de-testes.md) | Casos CT-M8, o oráculo congelado e a ferramenta de equivalência |
| [decisoes-pendentes.md](../../produto/decisoes-pendentes.md) | D-59 a D-62 ([seção 16](#16-perguntas-ao-responsável)) |
| Roadmap e [backlog](../../produto/backlog-fase-1.md) | Histórias do M8 concluídas; o H-603 liberado |
| Skills `regras-de-calculo` e `perfil-regional` | As funções novas do pacote e a lista do que nunca fica fixo |
| `CLAUDE.md` | "Estado atual" com o M8 implementado. **A alteração é feita pelo responsável ou com a autorização explícita dele** |
| `docs/telas/m8/` e `ferramentas/telas/telas.mjs` | Capturas da [11.5](#115-capturas-ferramentastelas-pasta-docstelasm8) e `--todos` |
| [docs/README.md](../../README.md) | Linha deste contrato no índice |
| Este contrato | A seção "Situação", com a contagem de testes, a cobertura e o resultado da equivalência |

---

## 18. Situação

Atualizada em 2026-11-15, depois de aplicar as respostas do responsável a D-64 a D-67 (PR #19, antes do merge).

| Item | Situação |
| --- | --- |
| T1 a T15 | Entregues e revisadas (ver o [plano](../../engenharia/planos/2026-11-14-m8-perfil-de-avaliacao.md)) |
| T16, demonstração e capturas | Entregue: o banco de demonstração ganhou 2027 e 2028 ([11.5](#115-capturas-ferramentastelas-pasta-docstelasm8)); `docs/telas/m8/` com 50 capturas e `--todos` atualizado |
| T17, revisão final do cálculo e do branch | Entregue, com a rodada de correções (nota do período fechado com as casas do perfil, detalhe do ajuste fora das colunas fixas, coberturas, menores). As pendências para depois do merge estão no [plano](../../engenharia/planos/2026-11-14-m8-perfil-de-avaliacao.md#pendências-depois-do-merge) |
| T18, documentos | Entregue, exceto a linha "Estado atual" do `CLAUDE.md`, que só o responsável altera |

**Testes** (`GOTOOLCHAIN=local go test ./cmd/... ./internal/... ./migracoes/... ./ferramentas/...` com `ALCANCE_BANCO_TESTE_URL`):
- Go: **1.519 testes passam, 0 ignorados, 0 falhas**, em 31 pacotes (os de D-64, D-65 e D-67 incluídos);
- Vitest: **464 testes em 48 arquivos**, todos verdes; `eslint` e `tsc --noEmit` limpos. O `avisoImpressao.test.tsx` é intermitente na suíte completa (anterior ao M8) e não falhou na última rodada.

**Cobertura** (`go test -cover`):

| Pacote | Cobertura |
| --- | --- |
| `servico/calculo` | **100,0%** |
| `servico/perfil` | **100,0%** |
| `servico/perfilavaliacao` | 92,6% |
| `servico/painel` | 94,5% |
| `servico/analise` | 89,2% |
| `servico/apuracao` | 94,3% |
| `servico/quadro` | 87,5% |
| `servico/ajustenota` | 83,9% |
| `servico/avaliacao` | 82,2% |
| `servico/escolar` | 80,3% |
| `servico/boletim` | 84,5% |

**Equivalência (12.3):** a ferramenta fecha com "**Sem diferenças: 98 arquivos**" sobre o banco `alcance_equiv_demo`, a linha de base da T3 contra o código do M8. A rodada final repetiu a conferência: **sem diferenças, 98 arquivos**. Repetida em 2026-11-15, depois de D-64, D-65 e D-67: **sem diferenças, 98 arquivos** (o demo não tem aluno com exatamente 80,0% de frequência, nota fechada de fração não exata nem ajuste visto por quem não é da disciplina).

**Capturas do 4ºB (modelo Brasil):** em `--todos`, as notas, médias, situações e o layout das telas do 4ºB não mudaram. Mudam só o formato (vírgula e casas do perfil, "Final" no lugar de "Méd."), a ausência da cor por nota (T15), a memória de cálculo no boletim, a aba nova da administração e o ruído de data, UUID e ordem de empates dos alertas.

**Demonstração (`ferramentas/demo/segundoano.go`):** 2027 (6 períodos, escala 1 a 10 com tabela de faixas, ajuste da nota final limitado, ajuste "1º ciclo" com nota e conceito, turmas 2ºC e 6ºC da Beatriz, dois ajustes lançados e um deles "a revisar" depois que o limite caiu de 1,0 para 0,5) e 2028 (modelo Brasil, sem avaliação). O 4ºB (2026) não muda.

**Decisões D-64 a D-67** respondidas em 2026-11-15 (ver a [15.3](#153-defeito-anterior-corrigido-antes-da-refatoração)); nada pendente do responsável. **Em aberto:** a prévia da conversão ([11.1](#111-administração--perfil-de-avaliação-adminabaperfil-avaliacaoanoid)) ficou fora do M8; calendário, mapa de calor, cobertura e fechamento ainda dizem "bimestre" (M10); a taxa por objetivo da grade usa `Math.round` no cliente (dívida anterior ao M8: campo na API).
