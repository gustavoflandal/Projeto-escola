# Contrato do Marco M8b — Frequência por disciplina

> Escrito antes do código, em 2026-11-15, para o branch `feat/m8-frequencia` (a partir de `feat/m8-perfil`, que já tem a D-69 A e a D-71 A aplicadas).
> Derivado de: respostas do responsável de 2026-11-15, **D-72 B** (faltas e frequência por disciplina), **D-73 B** (frequência congela no fechamento), **D-74 A** (alerta ordenado por risco) e **D-75 A** (reprovação pela frequência total, LDB art. 24, VI); [D-69](../../produto/decisoes-pendentes.md) A e [D-71](../../produto/decisoes-pendentes.md) A (falta por aula, sobre as aulas dadas); [ADR-0015](../adr/0015-aula-e-grade-horaria.md) ("a frequência e as faltas passam a ser por disciplina"), [ADR-0009](../adr/0009-criterios-de-calculo-configuraveis.md), [ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md), [ADR-0018](../adr/0018-motor-de-auditoria.md); [contrato do M8](m8-perfil-de-avaliacao.md) e [do M7a](m7a-painel-performance.md). Atende RN-05, RN-07, RN-08 e RF-ANA-05. Regras inegociáveis 1, 2, 3, 7, 8 e 9 do `CLAUDE.md`.

As decisões técnicas que as respostas do responsável não fixam estão marcadas com 🔧. As perguntas de produto que restam estão na [seção 15](#15-perguntas-ao-responsável), cada uma com um valor provisório.

> **Registro pendente:** no momento em que este contrato foi escrito, as D-72 a D-75 ainda não estavam em `decisoes-pendentes.md`. A T0 as registra, com a entrevista `2026-11-15-decisoes-m8`.

## Sumário

1. [Objetivo e critério de pronto](#1-objetivo-e-critério-de-pronto)
2. [As regras, em uma página](#2-as-regras-em-uma-página)
3. [Modelo de dados e migração `000018`](#3-modelo-de-dados-e-migração-000018)
4. [Cálculo (pacote `calculo`)](#4-cálculo-pacote-calculo)
5. [Leitura: congelado ou ao vivo (`servico/apuracao`)](#5-leitura-congelado-ou-ao-vivo-servicoapuracao)
6. [Fechamento e reabertura](#6-fechamento-e-reabertura)
7. [Alerta "frequência em risco" (D-74)](#7-alerta-frequência-em-risco-d-74)
8. [Permissões e auditoria](#8-permissões-e-auditoria)
9. [API](#9-api)
10. [Telas e capturas](#10-telas-e-capturas)
11. [Equivalência: mudanças declaradas](#11-equivalência-mudanças-declaradas)
12. [Casos de teste (CT-M8b)](#12-casos-de-teste-ct-m8b)
13. [Tarefas](#13-tarefas)
14. [Fora do escopo e riscos](#14-fora-do-escopo-e-riscos)
15. [Perguntas ao responsável](#15-perguntas-ao-responsável)
16. [Documentos a atualizar na entrega](#16-documentos-a-atualizar-na-entrega)
17. [Situação](#17-situação)

---

## 1. Objetivo e critério de pronto

**Objetivo.** Hoje, na turma por disciplina, `FaltasDaTurma` (`internal/repositorio/quadro.go`) agrupa a chamada só por aluno × período. Por isso a mesma frequência e as mesmas faltas aparecem em todas as disciplinas. Depois deste marco:
- cada disciplina mostra **as suas** faltas e a sua frequência, sobre as suas aulas dadas (D-72 B, ADR-0015);
- a **reprovação por frequência** usa a **frequência total** do aluno: todas as aulas de todas as disciplinas (D-75 A). A frequência por disciplina é **informativa**;
- a frequência de um período fechado **congela** junto com a nota (D-73 B, RN-05);
- os alertas "frequência em risco" saem do mais em risco para o menos (D-74 A).

Na **turma com regente**, nenhum valor muda (CT-12 a CT-14 e as capturas do 4ºB iguais).

**Critério de pronto:**

| # | Critério | Como verificar |
| --- | --- | --- |
| P1 | Todos os testes passam; CT-01 a CT-18, CT-M8-01 a CT-M8-16 e `TestCT71_CalcFrequenciaPorAula` com as **mesmas entradas e os mesmos valores esperados** | `make test-go` e `make test-web` com `ALCANCE_BANCO_TESTE_URL`: **0 ignorados**. O `guardiao-calculo` revisa o diff dos testes |
| P2 | `calculo` com **100%** de cobertura; `apuracao`, `quadro`, `boletim`, `analise`, `painel` e `avaliacao` com pelo menos 80% (RNF-13) | `go test -cover` |
| P3 | Casos CT-M8b-01 a CT-M8b-14 implementados com os valores da [seção 12](#12-casos-de-teste-ct-m8b) | Revisão do `guardiao-calculo` |
| P4 | A migração `000018` sobe, desce e sobe; preenche os fechamentos existentes com o valor atual | `TestMigracao18Reversivel`, `TestMigracao18PreencheIgualAoFechamento` |
| P5 | **Equivalência:** sobre `alcance_equiv_demo`, só aparecem as diferenças da [seção 11](#11-equivalência-mudanças-declaradas) | `ferramentas/equivalencia comparar` contra a linha de base da T0 |
| P6 | Nenhuma fórmula de frequência fora do `calculo`; nenhuma consulta de frequência em SQL de relatório | Busca no diff: `AlunosFrequenciaRiscoDaTurma` e `FaltasDaTurma` removidas; nenhum `* 100` de frequência fora do pacote |
| P7 | Capturas em `docs/telas/m8b/` e `--todos` atualizado | Catálogo `ferramentas/telas/telas.mjs` |
| P8 | Documentos da [seção 16](#16-documentos-a-atualizar-na-entrega) atualizados, com a ADR-0019 | Revisão da entrega |

---

## 2. As regras, em uma página

### 2.1 Unidade da contagem

A unidade continua sendo a **aula dada**: a aula (linha de `aula`) com chamada lançada para o aluno, em dia letivo (D-71 A). A fórmula continua uma só, `calculo.CalcFrequencia`: `(aulas dadas − faltas) / aulas dadas × 100`, uma casa, limitada a 0..100, nula sem aula dada.

### 2.2 A quem cada aula pertence 🔧

A regra é pela **aula**, e não pela organização atual da turma, porque a administração pode mudar a organização no meio do ano (`AlterarTurma`), e a turma pode ter os dois tipos de aula:

| Aula | Pertence a | Conta na linha de | Conta na total |
| --- | --- | --- | --- |
| `turma_disciplina_id = td` (turma por disciplina) | A disciplina `td` | Só da disciplina `td` | Uma vez |
| `turma_disciplina_id IS NULL` (turma com regente, ADR-0015, item 1) | A turma | **Todas** as disciplinas (a chamada é da turma, RN-07) | Uma vez |

Consequências:
- **Turma com regente:** a linha de cada disciplina = a total = a frequência da turma, igual a hoje. Nenhum CT muda.
- **Turma por disciplina:** a linha mostra só as aulas daquela disciplina; a total soma todas.
- **Disciplina sem nenhuma aula dada** (o caso das sete disciplinas do 7ºA no demo): frequência nula, exibida **"—"**, e faltas 0. **Nunca 0%** (o mesmo princípio da regra 3 para a nota).

### 2.3 Frequência total e reprovação (D-75 A)

- **Total do aluno no período** = todas as aulas dadas da turma ao aluno, cada uma uma vez.
- **Total anual** = soma dos períodos. É ela, e só ela, que entra em `CalcResultado` (RN-08, CT-14) e no resultado geral do boletim (`ResultadoGeralBoletim`).
- A frequência por disciplina **nunca reprova**. Exemplo da D-75: Educação Física com 70% e as outras sete com 90% dão 87,5% no total, e o aluno **não** reprova por frequência, em nenhuma disciplina (CT-M8b-01).
- O inverso também vale: uma disciplina com 100% numa total de 69,4% mostra "Reprovado por frequência" na linha dessa disciplina, porque a reprovação é do aluno.
- Hoje, na turma por disciplina, a linha já usa todas as aulas da turma, isto é, a total. Por isso **nenhum resultado muda** neste marco; muda só a frequência e as faltas exibidas por disciplina.

### 2.4 Congelamento (D-73 B)

- O fechamento (`turma_disciplina` × período) grava as **contagens** da chamada de cada aluno: aulas dadas, faltas `F` e faltas `FJ`. O percentual nunca é gravado: ele é refeito pelo `calculo`, como a nota do período fechado é refeita das contagens (D-63). É a mesma exceção da regra 1 para a nota congelada (RN-05).
- Depois de fechado, corrigir ou acrescentar chamada daquele período **não muda** a frequência daquela disciplina naquele período, nem a parte dela na total.
- A total **não é gravada** 🔧: ela é a soma das partes, cada uma congelada ou ao vivo conforme o fechamento da sua disciplina. Gravar a total em cada fechamento criaria uma segunda fonte, que ficaria velha quando outra disciplina fechasse depois.
- **Aulas da turma (regente):** congelam quando o período fecha **para a turma**, isto é, quando todas as disciplinas ativas o fecharam (provisório, [pergunta 1](#15-perguntas-ao-responsável)).
- **Reabertura** (RN-05, item 5): o período reaberto volta a ser lido ao vivo; o novo fechamento congela de novo, com os valores daquele momento.

### 2.5 Alerta (D-74 A)

O alerta "frequência em risco" usa a **total anual**, congelada onde houver fechamento, e mostra os alunos **do mais em risco para o menos**. O limiar de 80% (D-64 B, D-70 adiada para o M11) e o limite de 5 alertas continuam.

**Acréscimo da D-79 C (2026-11-15):** o alerta diz **quem** é o aluno (`aluno: {id, numero, nome}` e `frequencia`, o mesmo valor da total anual) e, quando o corte em 5 esconde alunos com frequência em risco, o painel avisa "e mais N alunos com frequência em risco" (`frequenciaEmRiscoForaDaLista`). Nenhum cálculo mudou: a ordem, o limite de 5 e o limiar de 80% são os mesmos. A contagem considera só o tipo `frequencia_em_risco` e não inclui aluno inativo.

### 2.6 Perfil regional

A unidade "aula" vale para **todos os perfis** neste marco. A Argentina conta a falta **por dia** e, no secundário, por número de faltas ([lacuna L8](../../produto/modelos-regionais.md#l8--frequência-por-número-de-faltas-e-fração-de-falta-argentina)). Isso fica para o contrato do M11, com o `especialista-metodologia-regional` ([14.1](#141-fora-do-escopo)). Nenhuma coluna nova de perfil entra agora: coluna sem efeito é armadilha (contrato do M8, seção 2).

---

## 3. Modelo de dados e migração `000018`

Migração `000018_frequencia_fechada` 🔧 (o próximo número livre no momento da T2; confira `migracoes/` antes, porque outro trabalho corre no mesmo branch). Consultas parametrizadas (regra 8). Skill `nova-migracao-sql`.

### 3.1 `frequencia_fechada` (nova)

Contagens da chamada congeladas no fechamento. Somente inserção, **garantida por gatilho** (`UPDATE` e `DELETE` falham, como na auditoria; a `nota_fechada` só segue a convenção): a reabertura não apaga, e o novo fechamento grava linhas novas sob o novo `fechamento_id`.

| Coluna | Tipo | Nulo | Restrição |
| --- | --- | --- | --- |
| `fechamento_id` | `uuid` FK `fechamento` | não | — |
| `aluno_id` | `uuid` FK `aluno` | não | Índice `ix_frequencia_fechada_aluno` |
| `escopo` | `varchar(10)` | não | `CHECK (escopo IN ('disciplina','turma'))` |
| `aulas_dadas` | `integer` | não | `> 0` |
| `faltas_injustificadas` | `integer` | não | `>= 0` (estado `F`) |
| `faltas_justificadas` | `integer` | não | `>= 0` (estado `FJ`) |

- `PRIMARY KEY (fechamento_id, aluno_id, escopo)`.
- `CHECK (faltas_injustificadas + faltas_justificadas <= aulas_dadas)`.
- **`escopo = 'disciplina'`:** aulas com `turma_disciplina_id` igual ao do fechamento. **`escopo = 'turma'`:** aulas sem disciplina ([2.2](#22-a-quem-cada-aula-pertence-)). Linha ausente = 0 aulas dadas naquele escopo.
- **Alunos:** todos os que têm chamada no escopo e no período, **ativos ou não** 🔧. O boletim do aluno transferido também lê o valor congelado (hoje ele lê o ao vivo, e o número não pode mudar por causa do congelamento).
- **Por que uma tabela, e não colunas em `nota_fechada`** 🔧: `nota_fechada` tem uma linha por aluno com objetivo; a frequência existe para quem tem chamada, com ou sem objetivo, e tem dois escopos. A nota e a frequência ficam separadas, e nenhuma das duas precisa de linha vazia.

### 3.2 `up`

1. Criar a tabela, as restrições e o índice.
2. **Preencher os fechamentos existentes com o valor atual** (D-73), só os de `situacao = 'fechado'` (os reabertos são histórico e ninguém os lê):

   ```sql
   INSERT INTO frequencia_fechada (fechamento_id, aluno_id, escopo, aulas_dadas,
                                   faltas_injustificadas, faltas_justificadas)
   SELECT f.id, c.aluno_id,
          CASE WHEN a.turma_disciplina_id IS NULL THEN 'turma' ELSE 'disciplina' END,
          COUNT(*),
          COUNT(*) FILTER (WHERE c.estado = 'F'),
          COUNT(*) FILTER (WHERE c.estado = 'FJ')
   FROM fechamento f
   JOIN turma_disciplina td ON td.id = f.turma_disciplina_id
   JOIN dia_letivo dl ON dl.turma_id = td.turma_id AND dl.periodo_id = f.periodo_id AND dl.letivo
   JOIN aula a ON a.dia_letivo_id = dl.id
              AND (a.turma_disciplina_id = f.turma_disciplina_id OR a.turma_disciplina_id IS NULL)
   JOIN chamada c ON c.aula_id = a.id
   WHERE f.situacao = 'fechado'
   GROUP BY f.id, c.aluno_id, (a.turma_disciplina_id IS NULL);
   ```

   É a mesma agregação que o repositório usa no fechamento ([6](#6-fechamento-e-reabertura)); `TestMigracao18PreencheIgualAoFechamento` compara as duas.

**Coerência com o banco de equivalência:** como o preenchimento usa o valor atual, a leitura congelada é igual à ao vivo no momento da migração. Migrar `alcance_equiv_demo` para a `000018` **sem** o código de leitura novo dá diferença vazia (passo da T9).

### 3.3 `down`

`DROP TABLE frequencia_fechada;` e a função do gatilho. Os valores congelados depois da migração se perdem, e o código anterior volta a ler a chamada ao vivo, como sempre fez. É aceitável porque nenhuma escola usa o sistema; não há dado que o código anterior precise e que o `down` apague 🔧. `TestMigracao18Reversivel` faz `up`, `down` e `up` e confere o esquema.

### 3.4 O que não muda no esquema

`fechamento`, `nota_fechada`, `chamada`, `aula` e `perfil_avaliacao` ficam como estão. O instantâneo do perfil (`fechamento.perfil_efetivo`) já guarda `faltaJustificadaConta` e `frequenciaMinima`, que o cálculo do período fechado usa.

---

## 4. Cálculo (pacote `calculo`)

O pacote continua puro. Assinaturas ilustrativas; os nomes e as regras são o contrato.

### 4.1 Tipos e funções novas

```go
// ContagemChamada são as aulas dadas (com chamada lançada para o aluno, D-71 A) e as faltas
// de um escopo (a linha de uma disciplina ou a total) num período ou no ano.
type ContagemChamada struct {
    Aulas  int
    Faltas ResultadoFaltas // Total = F + FJ; Justificadas; Injustificadas
}

// Mais soma duas contagens (a total e o ano são somas de partes).
func (c ContagemChamada) Mais(o ContagemChamada) ContagemChamada

// FrequenciaDaContagem = CalcFrequencia(FaltasParaFrequencia(c.Faltas, p), c.Aulas).
// Nula sem aula dada ("—", nunca 0%).
func FrequenciaDaContagem(c ContagemChamada, p PerfilEfetivo) *decimal.Decimal
```

`CalcFrequencia` e `FaltasParaFrequencia` não mudam.

### 4.2 Linha anual

```go
type PeriodoDaLinha struct {
    // … campos do M8, sem mudança …
    Faltas ResultadoFaltas // escopo da LINHA: aulas da disciplina + aulas da turma (2.2)
    Dias   int             // aulas dadas do mesmo escopo (o nome fica por compatibilidade, D-71)
    Total  ContagemChamada // D-75: todas as aulas da turma no período; zero = sem frequência no resultado
}

type ResultadoPeriodo struct {
    // … campos do M8 …
    Frequencia      *decimal.Decimal // da linha (informativa)
    FrequenciaTotal *decimal.Decimal // novo
}

type LinhaAnual struct {
    // … campos do M8 …
    Frequencia      *decimal.Decimal // da linha (informativa, D-72)
    FrequenciaTotal *decimal.Decimal // novo: a que decide a reprovação (D-75)
}
```

`CalcLinhaAnual` (assinatura sem mudança):
1. `Frequencia` de cada período e da linha: como hoje, pelo escopo da linha.
2. `FrequenciaTotal` de cada período: `FrequenciaDaContagem(per.Total, perfil do período)`; anual: soma dos `Total` dos períodos com o perfil das regras anuais (`PerfilDoResultadoAnual`, como a frequência anual de hoje).
3. **`CalcResultado(l.NotaFinal, l.FrequenciaTotal, …)`**: o resultado da linha passa a receber a total, e não a da linha.

`CalcResultado` e `ResultadoGeralBoletim` mantêm as assinaturas; o parâmetro `frequencia` passa a ser documentado como **frequência total** (D-75). O comentário de `CalcFrequencia` passa a citar a D-72 e a D-75.

**Registro do bloco 1 (P1):** as entradas de `linha_anual_test.go` que montam `PeriodoDaLinha` com `Faltas`/`Dias` e esperam resultado por frequência ganharam `Total` igual à mesma contagem (`Faltas`/`Dias`), porque o resultado agora lê a total. Nenhum valor esperado mudou. O `guardiao-calculo` revisa esse diff.

**Garantia de não mudar valor** 🔧: na turma com regente, o chamador preenche `Faltas`/`Dias` e `Total` com a mesma contagem (só há aulas da turma), então `Frequencia == FrequenciaTotal` e o resultado é o de hoje. Na turma por disciplina, `Total` é exatamente o que `Faltas`/`Dias` traziam até agora (todas as aulas da turma), então o resultado também é o de hoje (CT-M8b-05 e equivalência).

### 4.3 O que fica fora do `calculo` (e por quê)

A **escolha** entre a contagem congelada e a ao vivo, e a soma das partes, ficam em `servico/apuracao`, que já escolhe entre `NotaCongelada` e `AoVivo` no M8 (seção 5.2 do contrato do M8). Não há fórmula ali: só seleção de dado e soma de contagens com `ContagemChamada.Mais`. Todo percentual sai de `FrequenciaDaContagem` ou `CalcFrequencia` (regra 2).

---

## 5. Leitura: congelado ou ao vivo (`servico/apuracao`)

### 5.1 Fontes

| Leitura (repositório) | O que devolve | Substitui |
| --- | --- | --- |
| `ChamadaDaTurma(ctx, turmaID)` | Contagens ao vivo agrupadas por aluno × período × `aula.turma_disciplina_id` (nulo = aula da turma): aulas, `F`, `FJ`. Uma consulta, sem N+1 | `FaltasDaTurma` |
| `FrequenciasFechadasDaTurma(ctx, turmaID)` | Linhas de `frequencia_fechada` dos fechamentos `fechado` da turma, com `turma_disciplina_id` e `periodo_id` do fechamento | — |

### 5.2 Regras de composição

Para o aluno *a* e o período *P*:

| Parte | Valor efetivo |
| --- | --- |
| **Própria da disciplina** `td` | A linha `escopo = 'disciplina'` do fechamento ativo de (`td`, *P*), se existe; senão, ao vivo |
| **Da turma** (aulas sem disciplina) | Se **todas** as disciplinas ativas da turma têm fechamento ativo em *P*: a linha `escopo = 'turma'` do fechamento **mais recente** (maior `fechado_em`; no empate, a primeira disciplina na ordem do quadro, a mesma escolha de `PerfilDoPeriodo`). Senão, ao vivo. (Provisório: [pergunta 1](#15-perguntas-ao-responsável)) |
| **Linha** (`td`, *P*) | Própria de `td` + da turma |
| **Total** (*P*) | Soma das próprias de **todas** as disciplinas da turma com aula, ativas ou não 🔧 (hoje a total já conta as aulas de vínculo desativado) + da turma |
| **Anual** | Soma dos períodos |

Funções novas de `apuracao.Turma`:

```go
type OpcoesCelula struct {
    // TotalNoResultado: o resultado da linha considera a frequência total (quadro). Falso, a
    // total fica zero e o resultado ignora a frequência, como o boletim do M7 sempre fez.
    TotalNoResultado bool
}

func (t *Turma) Celula(alunoID, tdID uuid.UUID, o OpcoesCelula) Celula // a linha sempre leva as suas contagens
func (t *Turma) ChamadaDaLinha(alunoID, tdID uuid.UUID, i int) calculo.ContagemChamada
func (t *Turma) ChamadaTotal(alunoID uuid.UUID, i int) calculo.ContagemChamada
func (t *Turma) ChamadaTotalAnual(alunoID uuid.UUID) calculo.ContagemChamada
func (t *Turma) FrequenciaTotalAnual(alunoID uuid.UUID) *decimal.Decimal // substitui FrequenciaAnual
```

Saem `FaltasDoPeriodo`, `FaltasAnuais` e `FrequenciaAnual`, substituídas pelas acima, para que nenhum consumidor misture a contagem da linha com a total.

### 5.3 Quem lê o quê

| Consumidor | Por disciplina (informativa) | Total (decide) |
| --- | --- | --- |
| **Quadro** (`quadro.MontarCelula`) | `frequenciaAnual`, `faltasAnuais` e `Periodos[].FrequenciaPeriodo` da célula: `Linha.Frequencia` e `ChamadaDaLinha` | `Resultado` (`Celula` com `TotalNoResultado = true`); `AlunoQuadro.Frequencia[i]` = `ChamadaTotal`; campos novos do aluno ([9.1](#91-quadro-de-médias-get-turmasidmedias)) |
| **Boletim JSON** | `disciplinas[].faltas[]` = `ChamadaDaLinha`; `disciplinas[].frequenciaAnual` e `faltasAnuais` (novos) | `frequenciaAnual`, `faltasAnuais`, `faltasJustificadasAnuais` do topo = `ChamadaTotalAnual`; `ResultadoGeralBoletim(linhas, FrequenciaTotalAnual, …)` |
| **Boletim HTML** | Coluna "Faltas" por disciplina; coluna "Frequência" só na turma por disciplina ([10.2](#102-boletim-tela-e-impresso)) | Rodapé "Frequência anual" |
| **Painel** (`/painel/resumo`) | — | `alunos[].frequencia` e `frequencia` da turma no período, a partir de `AlunoQuadro.Frequencia[i]` (já congelada). Nenhuma mudança no serviço do painel |
| **Alerta** | — | `FrequenciaTotalAnual` ([7](#7-alerta-frequência-em-risco-d-74)) |
| **Resultado** (quadro, boletim, painel D-47) | — | `LinhaAnual.FrequenciaTotal` e `ResultadoGeralBoletim` |
| **Telas de chamada** (grade mensal, chamada do dia) | Não mudam: mostram o **registro**, sempre ao vivo | — |

O perfil para o percentual: o do período (instantâneo, se fechado) nos valores por período; o das regras anuais nos anuais, como no M8. Como `faltaJustificadaConta` é item estrutural (contrato do M8, 6.2), os dois coincidem.

---

## 6. Fechamento e reabertura

### 6.1 `FecharPeriodo` (`internal/servico/avaliacao/fechamento.go`)

Na mesma transação, depois das notas e antes do `INSERT` do fechamento:

```go
// Repositório: a mesma agregação do preenchimento da 000018, para um vínculo e um período.
ContagensParaFechamento(ctx context.Context, tdID, periodoID uuid.UUID) ([]dominio.FrequenciaFechada, error)

// CriarFechamento ganha as frequências e grava tudo no mesmo INSERT em lote (regra 9).
CriarFechamento(ctx, tdID, periodoID, usuarioID uuid.UUID, versao int, instantaneo []byte,
    notas []dominio.NotaFechada, frequencias []dominio.FrequenciaFechada) (*dominio.Fechamento, error)
```

```go
type EscopoFrequencia string // "disciplina" | "turma"

type FrequenciaFechada struct {
    AlunoID                                  uuid.UUID
    Escopo                                   EscopoFrequencia
    Aulas, FaltasInjustificadas, FaltasJustificadas int
}
```

Falha em qualquer gravação desfaz o fechamento inteiro (regra 9).

### 6.2 Reabertura

Sem mudança de código: `ReabrirPeriodo` muda a `situacao` e audita, como hoje. As linhas de `frequencia_fechada` do fechamento reaberto ficam (somente inserção); a leitura ([5.1](#51-fontes)) só considera fechamentos `fechado`, então o período volta a ser lido ao vivo. O novo fechamento congela de novo.

### 6.3 Concorrência 🔧

Uma chamada gravada em paralelo com o fechamento pode ficar de fora da contagem congelada, se for confirmada depois da leitura. É o mesmo comportamento de uma correção feita logo depois do fechamento, e a chamada continua na auditoria. Não há trava nova: o volume é pequeno (RNF-05) e o caso não muda nota.

---

## 7. Alerta "frequência em risco" (D-74)

`analise.ListarAlertas`:
1. Autorização como hoje (`autorizacao.Turma`, 404 fora do alcance).
2. **Fonte única** 🔧: `apuracao.Carregar` e `FrequenciaTotalAnual` de cada aluno **ativo**. Sai `repositorio.AlunosFrequenciaRiscoDaTurma` e o filtro em SQL. Assim o alerta mostra a mesma total do quadro e do boletim, congelada onde houver fechamento, sem uma segunda contagem.
3. Entra quem tem total **abaixo** de 80% (`limiarFrequenciaEmRisco`, D-64 B); total nula não entra.
4. **Ordem** (D-74 A) 🔧: frequência exibida crescente (o mesmo número que o alerta mostra, uma casa); no empate, número de chamada crescente; depois o `id` do aluno. É uma ordem total, estável entre execuções.
5. A ordem entre tipos não muda: objetivos críticos, depois frequência em risco, depois registro em atraso. O corte em **5** vem depois da ordenação, então, entre os alertas de frequência, ficam os mais em risco.

> **Correção (T0, 2026-11-15):** ao escrever este contrato, suspeitou-se que `AlunosFrequenciaRiscoDaTurma` (`internal/repositorio/analise.go`) ainda dividisse por dias. Não divide: a consulta usa `COUNT(*)` por aula, e um teste de mutação confirma. A T7 remove a consulta de qualquer forma, para o alerta ter uma fonte só.

---

## 8. Permissões e auditoria

- **Nenhuma rota nova**, então o catálogo de auditoria (ADR-0018) não muda. Nenhuma regra de autorização muda: quem vê o quadro e o boletim da turma (CT-51) vê as frequências por disciplina de todas as disciplinas, como já vê as notas.
- **Fechamento:** já está no mínimo obrigatório (ADR-0018, item 3). As contagens congeladas entram na mesma transação do registro do fechamento; o `valor_novo` não muda 🔧 (as contagens são derivadas da chamada, que tem auditoria própria, e ficam em `frequencia_fechada`).
- **Chamada corrigida depois do fechamento:** continua permitida e auditada, como hoje. Ela só não muda o período fechado. O aviso na tela é a [pergunta 2](#15-perguntas-ao-responsável).
- **Boletim impresso:** a coluna nova é dado do próprio aluno; a impressão continua auditada (regra 12).
- Por isso o `seguranca-lgpd` **não** é revisor obrigatório deste marco. Se a resposta à pergunta 2 acrescentar algo à tela de chamada, também não muda autorização.

---

## 9. API

Convenções da [api.md](../api.md). Frequência e nota de aluno continuam como **texto decimal** (`"87.5"`), nula como `null`, nunca `0`. Nenhuma lista muda de tamanho.

### 9.1 Quadro de médias (`GET /turmas/{id}/medias`)

| Campo | Situação | Sentido |
| --- | --- | --- |
| `alunos[].disciplinas[].frequenciaAnual` | **Sentido muda** | Frequência do aluno **na disciplina** (aulas da disciplina + aulas da turma). Turma com regente: o mesmo valor de hoje. `null` sem aula dada |
| `alunos[].disciplinas[].faltasAnuais` | **Sentido muda** | Faltas (`F` + `FJ`) na disciplina |
| `alunos[].disciplinas[].faltasJustificadasAnuais` | Novo | `FJ` na disciplina |
| `alunos[].disciplinas[].resultado`, `abaixoFrequencia` | Sentido explicitado | Decididos pela **total** (D-75). Valor igual ao de hoje |
| `alunos[].frequenciaTotal` | **Novo** | Frequência total anual do aluno (texto decimal ou `null`) |
| `alunos[].faltasTotais`, `alunos[].faltasJustificadasTotais` | Novos | Faltas de todas as aulas da turma no ano |

### 9.2 Boletim (`GET …/boletim`)

| Campo | Situação | Sentido |
| --- | --- | --- |
| `disciplinas[].faltas[]` | **Sentido muda** | Faltas da disciplina por período |
| `disciplinas[].frequenciaAnual` | Novo | Frequência na disciplina (`null` sem aula) |
| `disciplinas[].faltasAnuais`, `faltasJustificadasAnuais` | Novos 🔧 | A soma por disciplina, que hoje o React faz (`faltasTotaisDaDisciplina`). Com o campo, a tela só exibe (regra 2) |
| `frequenciaAnual`, `faltasAnuais`, `faltasJustificadasAnuais` (topo) | Sentido explicitado | **Total** do aluno (o que já são hoje), congelada onde houver fechamento |
| `frequenciaPorDisciplina` | Novo 🔧 | `true` quando a turma é por disciplina: a tela mostra a coluna "Frequência" ([10.2](#102-boletim-tela-e-impresso)) |

`boletim.html`: ver [10.2](#102-boletim-tela-e-impresso).

### 9.3 Painel e alertas

- `/painel/resumo`: nenhum campo muda. `alunos[].frequencia` e `frequencia` são a **total** do período, agora congelada onde houver fechamento.
- `GET /turmas/{id}/alertas`: mesma forma. Muda a **ordem** dos `frequencia_em_risco` (D-74) e a fonte (total congelada).

### 9.4 Erros

Nenhum código novo.

---

## 10. Telas e capturas

Regras 10 e 11: texto sempre junto do número, alvo de 44 × 44 px, textos em `textos.ts` do módulo (o dicionário `es` é do M10).

### 10.1 Quadro de médias

- **Coluna nova "Frequência"** por aluno, entre as disciplinas e "Resultado", com `alunos[].frequenciaTotal` ("87,5%" ou "—"). Cabeçalho com dica (texto visível na legenda, não só `title`): "Frequência em todas as aulas do ano. É ela que decide a reprovação por frequência (mínimo de {frequenciaMinima}%)". O mínimo vem de `perfil.frequenciaMinima`, nunca fixo.
- A frequência por disciplina **não** entra na grade (já há uma coluna por período e a final de cada disciplina); ela aparece no boletim.
- `aria-label` da célula: "Frequência total de {aluno}: 87,5%".

### 10.2 Boletim (tela e impresso)

- A coluna "Faltas" passa a ser a da disciplina (na turma com regente, igual a hoje).
- **Coluna nova "Frequência" por disciplina só na turma por disciplina** (`frequenciaPorDisciplina`) 🔧. Na turma com regente, ela repetiria a frequência da turma em todas as linhas; sem ela, o boletim do 4ºB fica igual, linha a linha. (Mostrar a coluna à família é a [pergunta 3](#15-perguntas-ao-responsável).)
- **Rodapé:** "Frequência anual" continua, com a total. Na turma por disciplina, uma linha a mais: "A reprovação por frequência considera a frequência anual em todas as disciplinas, e não a de cada uma."
- O React deixa de somar as faltas por disciplina (usa `disciplinas[].faltasAnuais`).

### 10.3 Painel e alertas

Sem mudança visual. A lista do painel inicial passa a vir em ordem de risco.

### 10.4 Capturas (`docs/telas/m8b/`)

- Quadro do 7ºA com a coluna "Frequência";
- boletim do 7ºA (tela) com "—" nas disciplinas sem aula e a frequência por disciplina;
- boletim impresso do 7ºA;
- quadro e boletim do 4ºB, para conferir que nada mudou além da coluna total no quadro;
- painel inicial com os alertas em ordem de risco.

Claro e escuro, 1024 px e tablet. Depois, `npm run capturar -- --todos` (determinação de 2026-11-13). **A captura recria `alcance_demo`** (o banco do `.env` de desenvolvimento): avise antes de rodar.

**Demo** 🔧: para a captura mostrar a D-72 e a D-75, o `ferramentas/demo` ganha, **só no 7ºA**, chamada de Língua Portuguesa e Educação Física em parte dos dias, com um aluno abaixo de 75% em Educação Física e acima no total. Isso muda só `alcance_demo` (as capturas), nunca `alcance_equiv_demo`, que não é recriado.

---

## 11. Equivalência: mudanças declaradas

Procedimento sobre `alcance_equiv_demo` (nunca recriado; [ferramenta-equivalencia.md](../../engenharia/ferramenta-equivalencia.md)):

1. **T0, linha de base pós-D-71.** A lista declarada da D-69/D-71 (399 diferenças em 98 arquivos, só no 7ºA; contrato do M8, 15.3) ainda não foi aprovada, e a linha de base não foi regravada. Sem essa aprovação e a regravação, a comparação do M8b misturaria as duas mudanças. O alerta da linha de base já conta aulas (conferido na T0, [7](#7-alerta-frequência-em-risco-d-74)).
2. Migrar para a `000018` com o código **anterior** ao de leitura (só a migração): **diferença vazia**.
3. Código completo do M8b sobre o mesmo banco: só as diferenças abaixo.

**Deve mudar (e só isto):**

| Arquivo | Caminho | Mudança |
| --- | --- | --- |
| `medias/<7ºA>.json` | `alunos[].disciplinas[].frequenciaAnual`, `faltasAnuais` | Matemática: **mesmo valor** (só ela tem chamada, então a total de hoje é a dela). As outras disciplinas: `null` e `0` |
| `boletim/<7ºA>/*.json` | `disciplinas[].faltas[]` | Matemática igual; as outras, `{"total": 0, "justificadas": 0}` |
| `boletim/<7ºA>/*.html` | Tabela de disciplinas e rodapé | "Faltas" das outras disciplinas passa a "0"; coluna "Frequência" nova ("—" nas outras, o valor de hoje em Matemática); a linha explicativa do rodapé |
| `alertas/*.json` | Ordem dos itens `frequencia_em_risco` | Só a ordem (D-74). Ex.: 4ºB passa de 79,8 / 59,5 / 60,7 (linha de base antiga, em ordem de bytes do nome) a 59,5 / 60,7 / 79,8 (por risco). Mesmos valores e mesma quantidade |

Se a T9 encontrar chamada do 7ºA em outra disciplina além de Matemática, cada uma passa a mostrar a sua contagem, e a lista entra no relatório da T9 para o `guardiao-calculo` aprovar.

**Não pode mudar:**
- nenhuma nota, média, conceito, ajuste, `resultado`, `abaixoNota` ou `abaixoFrequencia`, em nenhum arquivo;
- **4ºB e 5ºA** (turmas com regente): `medias`, boletim JSON e **HTML** idênticos, exceto a ordem dos alertas;
- os 12 arquivos `painel-resumo` (a frequência do painel já é a total);
- `frequenciaAnual`, `faltasAnuais` e `faltasJustificadasAnuais` do topo de todos os boletins;
- a quantidade de itens de qualquer lista.

Campos novos são ignorados pela ferramenta. A linha de base do M8b só é regravada depois que o `guardiao-calculo` e o coordenador aprovarem o relatório da T9.

---

## 12. Casos de teste (CT-M8b)

Perfil Brasil (aprovação 6,0, frequência mínima 75%, falta justificada contando), salvo indicação.

### 12.1 Pacote `calculo` (unidade, 100%)

| ID | Teste | Entrada | Esperado |
| --- | --- | --- | --- |
| CT-M8b-01 | `TestCTM8b01_ReprovacaoPelaTotal` (D-75) | 8 disciplinas, 20 aulas cada no ano, nota final 7,0 em todas. Educação Física com 6 faltas; as outras sete com 2 faltas cada | Linha de EF: frequência **70,0%**; as outras, **90,0%**. Total: 160 aulas, 20 faltas → **87,5%** em todas as linhas. Resultado **aprovado** nas 8, inclusive EF; `ResultadoGeralBoletim` aprovado. Contraprova no teste: julgar EF pelos seus 70,0% daria `reprovado_frequencia` |
| CT-M8b-01b | idem, o inverso | Língua Portuguesa com 20 aulas e 0 falta; as outras sete com 20 aulas e 7 faltas cada | LP: **100,0%**, as outras 65,0%; total 111/160 = **69,4%** → `reprovado_frequencia` em todas as linhas, inclusive LP |
| CT-M8b-02 | `TestCTM8b02_FaltaDoDiaPorDisciplina` (D-72) | Turma por disciplina. Antes do dia: LP 18, MAT 18, EF 9 e CIE 20 aulas, todas com presença. No dia, 5 aulas (LP × 2, MAT × 2, EF × 1) e o aluno falta às 5 | LP 20 aulas, 2 faltas → **90,0%**; MAT 20, 2 → **90,0%**; EF 10, 1 → **90,0%**; CIE 20, 0 → **100,0%**. Faltas por linha: 2, 2, 1, 0. Total: 70 aulas, 5 faltas → 65/70 = **92,9%**. Antes do M8b, as quatro linhas mostravam 92,9% e 5 faltas |
| CT-M8b-05 | `TestCTM8b05_RegenciaSemMudanca` | CT-12 (46 presenças em 49 dias), CT-13 (FJ) e CT-14 (reprovado por frequência), na forma de linha anual com `Faltas`/`Dias` = `Total` | Os valores de hoje: **93,9%**; `Frequencia == FrequenciaTotal` em toda linha; mesmas situações |
| CT-M8b-06 | `TestCTM8b06_DisciplinaSemAulaDada` (7ºA) | MAT 30 aulas, 3 faltas; LP sem nenhuma aula dada | MAT **90,0%**; LP frequência **nula** ("—", nunca 0%) e 0 falta; total **90,0%**; o resultado de LP sai da total |
| CT-M8b-07 | `TestCTM8b07_SemChamada` | Nenhuma aula dada | Linha e total nulas; não reprova por frequência (como hoje) |
| CT-M8b-08 | `TestCTM8b08_FaltaJustificadaNaTotal` | EF 20 aulas com 4 `F` e 4 `FJ`; MAT 20 aulas sem falta | Com `faltaJustificadaConta = true`: EF **60,0%**, total 32/40 = **80,0%**. Com `false`: EF **80,0%**, total 36/40 = **90,0%** |
| CT-M8b-12 | `TestCTM8b12_AulaSemDisciplinaContaEmTodas` | Turma com regente no 1º período (49 aulas sem disciplina, 3 faltas) e por disciplina no 2º (LP 20 aulas e 2 faltas; MAT 20 aulas e 0 falta) | LP: 69 aulas, 5 faltas → **92,8%**; MAT: 69 aulas, 3 faltas → **95,7%**; total: 89 aulas, 5 faltas → **94,4%** |
| CT-M8b-13 | `TestContagemChamadaMais` | Soma e contagem zero | Cobertura de `Mais` e `FrequenciaDaContagem` |

### 12.2 Integração (PostgreSQL real)

| ID | Teste | Cenário | Esperado |
| --- | --- | --- | --- |
| CT-M8b-02i | `TestFrequenciaPorDisciplinaNoQuadro` | O CT-M8b-02 com a chamada gravada direto nas tabelas (a rota da chamada por disciplina exige a grade horária); o dono da aula gravado pela API está coberto em `diario_test.go` ("a aula gravada guarda a disciplina do dia") | Quadro e boletim com os valores do CT-M8b-02; `alunos[].frequenciaTotal = "92.9"` |
| CT-M8b-03 | `TestFrequenciaCongeladaNoFechamento` (D-73) | MAT e LP, 20 aulas cada no 1º período. MAT fecha com 2 `F` (90,0%). Depois, uma falta de MAT do período vira `P`, e uma aula de MAT é acrescentada numa data do período. Uma presença de LP (aberta) vira `F` | MAT continua **20 aulas, 2 faltas, 90,0%**; LP 1 falta, **95,0%** (ao vivo); total 3/40 → **92,5%**. A auditoria da chamada registra as duas correções |
| CT-M8b-03b | `TestReaberturaVoltaAoVivo` | Continuação: a coordenação reabre MAT, depois fecha de novo | Reaberto: MAT 21 aulas, 1 falta → **95,2%**. Fechado de novo: congela 95,2%. As linhas do fechamento reaberto continuam no banco |
| CT-M8b-04 | `TestAlertaOrdenadoPorRisco` (D-74) | 84 aulas por aluno no ano. Faltas: nº 3 = 34; nº 7 = 34; nº 5 = 33; nº 1 = 18; nº 2 = 17; nº 9 = 17; nº 4 = 16. Sem objetivo crítico nem registro em atraso | 5 alertas, nesta ordem: nº 3 (**59,5%**), nº 7 (59,5%), nº 5 (**60,7%**), nº 1 (**78,6%**), nº 2 (**79,8%**). O nº 9 (79,8%) fica fora pelo limite de 5; o nº 4 (68/84 = 81,0%) não entra |
| CT-M8b-04b | idem, com 1 objetivo crítico | Mesmo cenário | Objetivo crítico primeiro; depois nº 3, nº 7, nº 5 e nº 1 |
| CT-M8b-09 | `TestRegenciaCongelaComOUltimoFechamento` (provisório, pergunta 1) | Turma com regente, 1º período com 49 aulas e 3 faltas. LP fecha no dia 10; no dia 12 uma falta vira `P`; MAT e as demais fecham no dia 15; no dia 16 uma presença vira `F` | Dia 13: todas as linhas e a total em 47/49 = **95,9%** (o período ainda não fechou para a turma). Depois do dia 15: congela **95,9%**; a correção do dia 16 não muda nada |
| CT-M8b-10 | `TestMigracao18PreencheIgualAoFechamento` | Fechamentos criados antes da `000018` (turma por disciplina e com regente; um reaberto) | As linhas preenchidas são iguais às que `ContagensParaFechamento` devolve; o reaberto fica sem linha; quadro, boletim, painel e alerta iguais antes e depois da migração |
| CT-M8b-11 | `TestAlunoInativoCongelado` | Aluno com chamada no período, desativado depois do fechamento | Tem linha em `frequencia_fechada`; o boletim dele mostra o valor congelado |
| CT-M8b-14 | `TestAlertaUsaTotalCongelada` | A total ao vivo daria 78,0%, mas o período fechado congelou valores que dão 81,0% | Sem alerta |
| — | `TestMigracao18Reversivel`, `TestMigracao18Restricoes` | `up`, `down`, `up`; `CHECK`s de escopo, aulas > 0 e faltas ≤ aulas | Esquema esperado; violações recusadas |
| — | `TestBoletimHTMLFrequenciaSoPorDisciplina` | Boletim impresso do 4ºB e do 7ºA | 4ºB sem a coluna e sem a linha nova; 7ºA com as duas |
| — | `TestFechamentoGravaFrequenciaNaTransacao` | Falha forçada na gravação das contagens | Nada gravado: nem fechamento, nem notas, nem auditoria (regra 9) |

### 12.3 Frontend (Vitest)

- O quadro mostra `frequenciaTotal` como veio ("87,5%"; `null` → "—"), com a dica que cita `perfil.frequenciaMinima`.
- O boletim mostra a coluna "Frequência" só com `frequenciaPorDisciplina = true` e usa `disciplinas[].faltasAnuais`, sem somar.
- **Nenhuma aritmética de frequência no React:** as respostas falsas trazem valores que nenhuma conta local reproduziria.

---

## 13. Tarefas

Cada tarefa cabe numa revisão e termina com os testes passando. O `guardiao-calculo` revisa **todas** as que tocam frequência, resultado ou fechamento. O `seguranca-lgpd` não é obrigatório, porque nenhuma tarefa muda autorização ([8](#8-permissões-e-auditoria)); se alguma passar a mudar, ele entra.

| # | Tarefa | Depende de | Implementa | Revisa |
| --- | --- | --- | --- | --- |
| T0 | **Pré-requisitos:** registrar D-72 a D-75 em `decisoes-pendentes.md` (com a entrevista); aprovação da lista D-69/D-71 pelo coordenador; conferir o alerta da linha de base ([7](#7-alerta-frequência-em-risco-d-74)); **regravar a linha de base** sobre `alcance_equiv_demo` | — | `qa-testes` e `analista-requisitos` | `guardiao-calculo` |
| T1 | **ADR-0019** "Frequência por disciplina, total para a reprovação e congelada no fechamento" (skill `nova-adr`): itens [2.2](#22-a-quem-cada-aula-pertence-) a [2.6](#26-perfil-regional); registra a divergência com a RN-05 (que só congela a nota) e com a RN-07; índice das ADRs | — | `arquiteto` | `guardiao-calculo` |
| T2 | **Migração `000018`** (`up`, `down`, preenchimento), `TestMigracao18Reversivel` e `TestMigracao18Restricoes` | T1 | `dba-postgres` | `guardiao-calculo` |
| T3 | **`calculo`:** `ContagemChamada`, `FrequenciaDaContagem`, `Total` na linha, `FrequenciaTotal`, resultado pela total; CT-M8b-01, 01b, 02, 05, 06, 07, 08, 12 e 13; **testes primeiro**; 100% | T1 | `guardiao-calculo` (testes) e `dev-backend-go` | `guardiao-calculo` |
| T4 | **Repositório e domínio:** `ChamadaDaTurma`, `FrequenciasFechadasDaTurma`, `ContagensParaFechamento`, `CriarFechamento` com as frequências, `dominio.FrequenciaFechada`; `TestMigracao18PreencheIgualAoFechamento` | T2 | `dev-backend-go` | `dba-postgres`, `guardiao-calculo` |
| T5 | **Fechamento** grava as contagens na transação; `TestFechamentoGravaFrequenciaNaTransacao`, CT-M8b-03, 03b e 11 | T3, T4 | `dev-backend-go` | `guardiao-calculo` |
| T6 | **Apuração e consumidores:** composição da [5.2](#52-regras-de-composição); quadro (célula e aluno), boletim JSON e HTML, painel; saem `FaltasDaTurma`, `FaltasDoPeriodo`, `FaltasAnuais`, `FrequenciaAnual`; CT-M8b-02i, 09 e 10 | T3, T4 | `dev-backend-go` | `guardiao-calculo` |
| T7 | **Alerta:** fonte `apuracao`, ordem D-74, corte de 5; sai `AlunosFrequenciaRiscoDaTurma`; CT-M8b-04, 04b e 14 | T6 | `dev-backend-go` | `guardiao-calculo` |
| T8 | **Transporte:** campos da [seção 9](#9-api); testes de formato do JSON | T6 | `dev-backend-go` | `guardiao-calculo` (sentido dos campos) |
| T9 | **Equivalência:** passos 2 e 3 da [seção 11](#11-equivalência-mudanças-declaradas); relatório com a lista de diferenças | T0, T2, T6 a T8 | `qa-testes` | `guardiao-calculo` aprova; coordenador aprova antes de regravar |
| T10 | **Frontend:** coluna "Frequência" do quadro; boletim (coluna, rodapé, sem soma no React); textos; se a pergunta 2 for respondida "sim", o aviso na chamada | T8 (pode começar contra este contrato) | `dev-frontend-react` | `engenheiro-interfaces`, `revisor-design-a11y` |
| T11 | **Demo e capturas:** chamada extra só no 7ºA de `alcance_demo` ([10.4](#104-capturas-docstelasm8b)); `docs/telas/m8b/`; `--todos`; conferência do 4ºB | T10 | `engenheiro-interfaces` | `revisor-design-a11y` |
| T12 | **Revisão final do cálculo:** P1 a P6, diff dos CT, cobertura, busca de fórmula de frequência fora do pacote | T3 a T9 | `guardiao-calculo` | — |
| T13 | **Documentos** da [seção 16](#16-documentos-a-atualizar-na-entrega) e a seção "Situação" | todas | `analista-requisitos` (skill `documentar`) | `arquiteto` |

T2 e T3 correm em paralelo depois da T1. T10 pode começar depois da T1, contra a seção 9.

---

## 14. Fora do escopo e riscos

### 14.1 Fora do escopo

| Fica para depois | Onde |
| --- | --- |
| **Unidade da falta por perfil** (por aula ou por dia) e limite por **número de faltas**, com o atraso como fração (Argentina, [L8](../../produto/modelos-regionais.md#l8--frequência-por-número-de-faltas-e-fração-de-falta-argentina)). Com a unidade "dia", a frequência por disciplina não teria sentido para a reprovação | Contrato do M11, com o `especialista-metodologia-regional`. Até lá, "aula" para todos os perfis |
| Limiar do alerta ligado ao perfil ([D-70](../../produto/decisoes-pendentes.md), adiada) | M11 |
| Alerta de frequência baixa **numa disciplina** (a D-75 a torna informativa) | Só se a escola pedir |
| Tornar "falta justificada conta" um item de política: com o congelamento, o motivo da 6.2 do contrato do M8 ("a frequência dos períodos fechados não é congelada") deixa de valer em parte, mas o instantâneo já resolve os fechados | Reavaliar no M11; continua estrutural. **Se virar item de política, unificar a origem da total anual**: hoje o quadro mostra a total pelo perfil que decidiu a linha e o boletim e o alerta a calculam pelo perfil atual (`FrequenciaTotalAnual`), e só coincidem porque a opção é estrutural. `TestQuadroTotalUmaOrigem` é o teste-guarda |
| Corte de 5 alertas com 5 objetivos críticos, que esconde todo alerta de frequência | Comportamento do M5, sem pedido de mudança |

### 14.2 Riscos

| Risco | Cuidado |
| --- | --- |
| Uma mudança de valor escondida na regência | CT-M8b-05; 4ºB e 5ºA idênticos na equivalência, inclusive o HTML |
| Total contada duas vezes na turma com regente (a aula da turma está em toda linha) | A total soma a parte da turma **uma vez** ([5.2](#52-regras-de-composição)); CT-M8b-12 |
| Linha de base do M8b misturada com a da D-69/D-71 | T0 antes de tudo |
| Captura recria `alcance_demo` | Avisar antes de rodar (T11) |
| Correção da chamada depois do fechamento que "não aparece" para o professor | Pergunta 2 |
| Número da migração em conflito com outro trabalho no branch | Conferir `migracoes/` na T2 |
| O demo corrige uma chamada do 4ºB em 2026-10-23 (`ferramentas/demo/auditoria.go`) depois dos fechamentos | A T11 confere que a data é do 4º período (aberto); se for de período fechado, as capturas mostram o valor congelado e a diferença entra no relatório |

---

## 15. Perguntas ao responsável

Cada pergunta teve um valor provisório, que o código usou até a resposta. **Em 2026-11-15 o responsável respondeu as três: D-76 A, D-77 B e D-78 A** (registradas em `decisoes-pendentes.md`); os valores recomendados viraram decisões, e a coluna "provisório" abaixo é só o histórico. Acréscimo depois do M8b: a **D-79 C** (nome do aluno no alerta e aviso "e mais N alunos", [2.5](#25-alerta-d-74-a)).

| # | Pergunta | Exemplo | Alternativas | Recomendação e provisório |
| --- | --- | --- | --- | --- |
| 1 | **Turma com regente:** quando a frequência do bimestre deve ficar congelada, no fechamento da primeira disciplina ou só quando todas fecharam? | A professora fecha Português no dia 10. No dia 12 chega um atestado e ela troca uma falta do dia 3 por presença. Ela fecha Matemática e as outras no dia 15. A falta corrigida deve aparecer no boletim? | **A:** congela quando a última disciplina fecha o bimestre. A correção do dia 12 vale para todas as disciplinas. **B:** congela no primeiro fechamento; a correção do dia 12 não vale para nenhuma. **C:** cada disciplina congela no seu fechamento; Português mostra a falta e Matemática não, para a mesma chamada | **A** (decisão D-76 A, 2026-11-15). Na turma com regente a chamada é uma só, e o boletim não pode mostrar faltas diferentes para a mesma chamada (o que a C faria). A B perderia correções feitas antes de terminar o fechamento |
| 2 | Quando o professor corrige a chamada de um bimestre **já fechado**, a tela deve avisar que a frequência do boletim não muda? | O professor de Matemática troca uma falta de março por presença em junho, com o 1º bimestre fechado. A chamada grava, mas o boletim continua com a falta | **A:** aviso em texto na tela de chamada ("Bimestre fechado em Matemática: esta correção fica registrada, mas não muda a frequência do boletim. Para isso, peça à coordenação para reabrir."). **B:** sem aviso. **C:** bloquear a correção | **A**. A C muda a regra de hoje (a chamada continua editável). **Decisão D-77 B** (2026-11-15): sem aviso, sem tela nova |
| 3 | O **boletim entregue à família** deve mostrar a frequência de cada disciplina (turma por disciplina)? | No 7º ano, o boletim mostraria "Educação Física: 70%" e, no rodapé, "Frequência anual: 87,5%" e "Aprovado" | **A:** mostra a coluna, com a frase "A reprovação por frequência considera a frequência anual em todas as disciplinas". **B:** mostra só as faltas por disciplina e a frequência anual | **A** (decisão D-78 A, 2026-11-15), porque a D-72 decidiu a frequência por disciplina e a frase evita a leitura de que 70% reprova. Na turma com regente, a coluna não aparece nas duas |

Questões técnicas resolvidas pela equipe (🔧) e só comunicadas: a regra da aula sem disciplina (2.2), a total não gravada (2.4), a tabela separada (3.1), o congelamento dos alunos inativos (3.1), a ordem de desempate do alerta (7), a coluna total no quadro (10.1) e a chamada extra no demo (10.4).

---

## 16. Documentos a atualizar na entrega

| Documento | O que muda |
| --- | --- |
| `docs/arquitetura/adr/0019-*.md` e índice | ADR nova (T1) |
| [ADR-0015](../adr/0015-aula-e-grade-horaria.md) | Nota: frequência por disciplina implementada no M8b; aula sem disciplina conta em todas as linhas |
| [ADR-0002](../adr/0002-nota-derivada.md) e [ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md) | Nota: contagens da chamada congeladas no fechamento (o percentual continua derivado); unidade "aula" fixa até o M11 |
| [modelo-de-dados.md](../modelo-de-dados.md) | `frequencia_fechada`, migração `000018`, diagrama |
| [api.md](../api.md) | Campos da [seção 9](#9-api), com o sentido de cada um |
| [Contrato do M8](m8-perfil-de-avaliacao.md) | Na 6.2, o motivo de "falta justificada conta" ser estrutural; na 15.3, referência a este contrato |
| [decisoes-pendentes.md](../../produto/decisoes-pendentes.md) | D-72 a D-75 (T0) e as perguntas da [seção 15](#15-perguntas-ao-responsável) como D-76 a D-78 |
| [modelos-regionais.md](../../produto/modelos-regionais.md) | L8: a unidade "aula" vale para todos os perfis até o M11 |
| Skills `regras-de-calculo` e `perfil-regional` | RN-07 por disciplina, RN-08 pela total, congelamento; a unidade da falta como item a decidir no M11 |
| [ferramenta-equivalencia.md](../../engenharia/ferramenta-equivalencia.md) | Linha de base pós-D-71 (T0) e o resultado da T9 |
| [estrategia-de-testes.md](../../qualidade/estrategia-de-testes.md) | Casos CT-M8b |
| [rastreabilidade.md](../../rastreabilidade.md) | RN-05, RN-07, RN-08 e RF-ANA-05 → M8b |
| Roadmap e [backlog](../../produto/backlog-fase-1.md) | Marco M8b |
| `docs/telas/m8b/` e `ferramentas/telas/telas.mjs` | [10.4](#104-capturas-docstelasm8b) e `--todos` |
| [docs/README.md](../../README.md) | Linha deste contrato no índice (feito na T13) |
| `CLAUDE.md` | "Estado atual" com o M8b. **Só o responsável altera, ou com a autorização explícita dele** |

---

## 17. Situação

Contrato escrito em 2026-11-15. Em 2026-11-15, no branch `feat/m8-frequencia`:
- **Bloco 1 (T1 a T4)** pronto e revisado: ADR-0019, migração `000018`, `calculo` e repositório.
- **Bloco 2 (T5 a T8)** implementado: o fechamento grava as contagens na transação (`TestFechamentoGravaFrequenciaNaTransacao`); a apuração compõe a chamada (própria da disciplina, aulas da turma e total) e quadro, boletim JSON e HTML a consomem; o alerta lê a total e sai em ordem de risco; a API leva os campos da seção 9. Saíram `FaltasDaTurma`, `FaltasDoPeriodo`, `FaltasAnuais`, `FrequenciaAnual` e `AlunosFrequenciaRiscoDaTurma`.
- **Pontos de decisão** (D-76 A, D-77 B e D-78 A, confirmados pelo responsável em 2026-11-15), cada um em um lugar só: D-76 A em `apuracao.Turma.fechamentoQueCongelaATurma`; D-77 B (sem aviso na tela de chamada); D-78 A em `boletim.mostraFrequenciaPorDisciplina`.
- **Bloco 3 (T10 e T11)** implementado: coluna "Frequência" do quadro (`alunos[].frequenciaTotal`, com a dica visível e o mínimo do perfil); no boletim, a coluna por disciplina, a frase e a legenda do "—" só com `frequenciaPorDisciplina` (tela e impresso; D-78 A, em `Boletim.tsx`); o React deixou de somar faltas (`disciplinas[].faltasAnuais`); sem aviso na chamada (D-77 B). Demo: chamada de Língua Portuguesa e Educação Física no 7ºA, com o aluno nº 5 abaixo de 75% em Educação Física e acima no total. Capturas em `docs/telas/m8b/`.
- **T9 (equivalência) aprovada** (`guardiao-calculo` e coordenador). A linha de base da T9 é `ferramentas/equivalencia/linha-de-base-m8b/` (a final, depois do bloco 3 e da T12, é `linha-de-base-m8b-final/`); o resultado está em [ferramenta-equivalencia.md](../../engenharia/ferramenta-equivalencia.md).
- **Bloco 3 revisado** pelo `revisor-design-a11y`: a coluna "Frequência" do quadro ficou **fixa ao lado de "Resultado"**, com as larguras exatas das colunas da direita, e o boletim cabe em 768 px. Capturas atualizadas em `docs/telas/m8b/`.
- **T13 (documentos da seção 16) feita:** ADR-0002, 0015 e 0017, modelo de dados, API, contrato do M8, `decisoes-pendentes.md` (D-72 a D-78, mais a D-79 e a dívida D-80 vindas das revisões), `modelos-regionais.md` (L8), skills `regras-de-calculo` e `perfil-regional`, `estrategia-de-testes.md`, `rastreabilidade.md`, backlog (M8b, H-8b1 a H-8b6), roadmap e índice. O `CLAUDE.md` não foi tocado: o "Estado atual" com o M8b é do responsável.
- **Pendências novas:** [D-79](../../produto/decisoes-pendentes.md) (nome do aluno no alerta e corte em 5, respondida com C e implementada depois do M8b) e [D-80](../../produto/decisoes-pendentes.md) (ponto decimal no alerta e data ISO no boletim impresso, dívida do M10).
- **T12 (revisão final do cálculo) aprovada** pelo `guardiao-calculo` ([P1 a P6](#1-objetivo-e-critério-de-pronto) cumpridos; 1664 testes Go, 0 ignorados; `calculo` 100%). O único achado importante, `PeriodosAbertos` contando o fechamento de vínculo desativado (um período parecia fechado com uma disciplina reaberta), foi corrigido com teste antes (`TestPeriodoAbertoIgnoraVinculoDesativado`, commit `1d8cfef`). A equivalência final deu só a linha da legenda do "—" nos 28 boletins impressos do 7ºA, aprovada; a linha de base final é `ferramentas/equivalencia/linha-de-base-m8b-final/`.
- **M8b concluído em 2026-11-15.** D-76 A, D-77 B e D-78 A deixaram de ser provisórias: são decisões do responsável de 2026-11-15.
- **Acréscimo depois do M8b: D-79 C** (branch `feat/d79-alerta`). O alerta "frequência em risco" mostra o nome do aluno e o painel avisa "e mais N alunos com frequência em risco" quando o corte em 5 esconde alguém. Serviço `analise` (`ResultadoAlertas`), API (`aluno`, `frequencia`, `frequenciaEmRiscoForaDaLista`), tela (`PainelAlertas`, textos em `paginas/painel/textos.ts`). CT-M8b-04c a 04f.
