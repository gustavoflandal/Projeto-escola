# Painel de performance: números errados (2026-11-13)

> **Situação: corrigido no M7a (2026-11-13).** Ver o [contrato do M7a](../../arquitetura/marcos/m7a-painel-performance.md).

> **Data:** 2026-11-13
> **Origem:** pedido de diagnóstico (sem correção de código) sobre o painel de performance, feito ao agente `guardiao-calculo`.
> **Derivado de:** captura do painel após o M7 ([`docs/telas/painel/01-painel-performance-admin--claro-1024.png`](../../telas/painel/01-painel-performance-admin--claro-1024.png)), turma 4ºB, 1º período selecionado, banco de demonstração `alcance_demo`, com o 4º período ainda aberto.
> **Código analisado:** branch `feat/m7-periodo`, commit `b7e8c1a` (worktree `.worktrees/m7`). As linhas citadas são dessa versão.
> **Regras de referência:** RN-02, RN-04 (revisada pela ADR-0009), RN-06, RN-07, RN-08, D-05, D-15, ADR-0009, ADR-0017 e as regras inegociáveis 2, 3 e 4 do `CLAUDE.md`.

## Resumo

Os números errados do painel têm uma causa comum: **o painel não usa o cálculo do sistema.** Ele tem fórmulas próprias, escritas em SQL (`internal/repositorio/painel.go`), em Go fora do pacote `calculo` (`internal/servico/painel/servico.go`) e no React (`PaginaPerformance.tsx`). Cada bloco da tela usa uma regra diferente das demais. Por isso o topo e a tabela se contradizem e nenhum dos dois segue a RN-08.

O painel foi criado no commit `b24f595` (2026-10-27) sem contrato de marco em `docs/arquitetura/marcos/` e sem nenhum teste: `go test -cover ./internal/servico/painel/...` informa **0,0%** de cobertura.

| # | Sintoma | Causa raiz | Regra ferida |
| --- | --- | --- | --- |
| 1 | Frequência "956%" e faltas "165%" | Soma das presenças de **todos os alunos** dividida pelo número de dias **da turma**; o percentual é calculado no React | RN-07, regra 2 |
| 2 | Topo "1 / 2 / 8" × tabela "8 / 3" | Dois critérios de situação diferentes, ambos inventados: o topo usa a menor nota entre disciplinas com faixa de "recuperação"; a tabela usa a média entre disciplinas | Regra 2, RN-08 |
| 3 | Aprovado e Reprovado com períodos abertos | O topo ignora períodos abertos; a tabela trata "alguma disciplina fechada neste período" como "ano encerrado" | RN-08 |
| 4a | Língua Portuguesa com "—" | Período aberto é exibido como nota nula; o quadro mostra a nota parcial | D-15, regra 2 |
| 4b | "19 / 33" e "Média 5,7" | Universos diferentes: os objetivos contam 8 disciplinas, e a média, só as 7 fechadas | Regra 2, RN-02 |

## Dados conferidos no banco de demonstração

Consultas de leitura em `alcance_demo` (turma 4ºB `13d9a585…`, 1º período `68167551…`):

- 8 disciplinas ativas. No 1º período, **7 estão fechadas e Língua Portuguesa está aberta** (42 avaliações A/NA e 13 NAV). O 4º período não tem nenhum fechamento, mas tem avaliações em todas as disciplinas.
- 11 alunos ativos e 1 inativo (nº 12, Mateus Oliveira Cruz), que tem 16 registros de chamada no 1º período (9 P e 7 F).
- O 1º período tem 52 dias letivos com aula, todos com chamada lançada (uma aula por dia).
- Configuração da escola: `criterio_denominador = cadastrados`, `criterio_media_anual = nota_exata`, `media_minima = 6,0`, `frequencia_minima = 75,0`.

## Defeito 1 — Card "Frequência": 956% de presença

**Sintoma.** A rosca mostra "956% presença"; a legenda mostra "Presenças 956%" e "Faltas 165%".

**Causa raiz (confirmada com os números).**

1. `internal/repositorio/painel.go:258-275` (`FrequenciaResumoPainel`):
   - `presencas` e `faltas` (linhas 260-261) contam **registros de chamada de todos os alunos** (aluno × dia): 497 P e 86 F/FJ;
   - `aulas` (linhas 262-269) conta os **dias letivos da turma**: 52.
   - As três grandezas têm unidades diferentes: duas são somas sobre alunos, a terceira é a contagem de dias de um único aluno.
2. `web/src/paginas/painel-performance/PaginaPerformance.tsx:155` calcula `presencas / aulas × 100` = 497 / 52 × 100 = **955,8 → 956%**. A linha 178 faz o mesmo nas faltas: 86 / 52 × 100 = **165%**.
3. A consulta (linhas 270-275) **não filtra `aluno.ativo`**: as 9 presenças e as 7 faltas do aluno inativo entram na soma (497 = 488 + 9; 86 = 79 + 7).
4. `aulas` conta dias **com aula cadastrada**, e não dias **com chamada lançada**, como manda a RN-07. No banco de demonstração as duas contagens coincidem (52), mas um dia com aula e sem chamada infla `D`.
5. O percentual é calculado no frontend com `Math.round` sobre `number` (ponto flutuante binário). Isso fere a regra 2 (cálculo em um só lugar) e a regra 4 (nenhum `float` decidindo arredondamento).

**Suspeitas.** "Percentual multiplicado por 100 duas vezes": **descartada**. O backend devolve contagens e o React multiplica uma só vez. "Soma de presenças de todos os alunos dividida pelo total de dias de um só aluno": **confirmada**.

**Valor correto com os dados de demonstração.** Somando só os alunos ativos: P = 488, F = 77, FJ = 2, e `D` = 567 registros aluno × dia com chamada lançada. Pela RN-07 (`calculo.CalcFrequencia(F + FJ, D)`):

- frequência da turma = 488 / 567 × 100 = 86,067… → **86,1%**;
- faltas = 79 (13,9%), das quais **2 justificadas**, destacadas à parte (D-05).

A média simples das frequências individuais daria 86,0%. A escolha entre as duas leituras é a decisão pendente P-4, adiante.

**Correção proposta.** Remover `FrequenciaResumoPainel`. Somar, por aluno ativo, as faltas e os dias com chamada lançada no período, usando os mesmos dados que o quadro já lê (`FaltasDaTurma`, `internal/repositorio/quadro.go:95-117`, por aluno e período). O percentual sai de `calculo.CalcFrequencia(ΣF + ΣFJ, ΣD)`. O endpoint devolve o percentual já arredondado, as faltas totais e as faltas justificadas; o React só exibe. A frequência mínima vem da escola (depois do M8, do perfil), nunca de constante.

## Defeito 2 — KPIs do topo × tabela "Alunos"

**Sintoma.** O topo mostra "1 Aprovados, 2 Em recuperação, 8 Reprovados" (11 alunos); a tabela mostra 8 "Aprovado" e 3 "Reprovado".

**Causa raiz.** O mesmo painel tem dois critérios de situação, e nenhum deles é o do pacote `calculo`.

| Bloco | Onde | Critério |
| --- | --- | --- |
| KPIs do topo | `internal/repositorio/painel.go:125-144` (`SituacaoAlunosPainel`) | **Menor** `nota_exata` entre as disciplinas fechadas do período: ≥ 6,0 aprovado; entre 5,0 e 6,0 "recuperação"; < 5,0 reprovado. Limites fixos no SQL, sem frequência e sem noção de período aberto |
| Tabela | `internal/servico/painel/servico.go:222-270` (`construirAlunoResumo`, `calcSituacaoPeriodo`) sobre `painel.go:336-347` | **Média** das `nota_exata` das disciplinas fechadas do período (`ROUND(AVG(...), 1)` no SQL), comparada com `notaMinima = 6.0` e `freqMinima = 75.0` fixos em `servico.go:196-199` |

Conferência com o banco:

| Aluno | Menor nota (topo) | Média entre disciplinas (tabela) | Frequência | Topo | Tabela |
| --- | --- | --- | --- | --- | --- |
| 1 Alice | 0,0 (Geografia) | 5,7 | 96,2% | Reprovado | Reprovado (nota) |
| 2 Bento | 0,0 | 6,4 | 94,2% | Reprovado | Aprovado |
| 4 Davi | 5,0 | 8,6 | 96,2% | Recuperação | Aprovado |
| 10 João Pedro | 7,5 | 8,9 | 58,8% | **Aprovado** | Reprovado (frequência) |

O único "Aprovado" do topo (João Pedro) é reprovado por frequência na tabela, porque o critério do topo ignora a frequência.

**Outros problemas do mesmo trecho:**

- O conjunto de alunos do topo (`painel.go:111-124`) vem de **quem tem chamada na turma em qualquer período** ou nota fechada. O da tabela vem de `aluno.turma_id` (`painel.go:362`). Os totais podem divergir; aqui coincidem por acaso.
- "Em recuperação" não existe na RN-08. A recuperação só existe quando o perfil a define (ADR-0017, M8): é uma etapa posterior à média anual, nunca uma faixa de nota de período.
- `servico.go:196-199`, `painel.go:138-140` e `PaginaPerformance.tsx:461-472` (`corMedia`, `corFreq`, limites 6,0, 5,0 e 75) fixam no código o que vem da escola. Isso fere a regra 3, ADR-0009 e ADR-0017. As comparações no React usam `parseFloat`, o que fere a regra 4.
- O selo da tabela (`PaginaPerformance.tsx:478-483`) mostra "Reprovado" tanto para `reprovado_nota` quanto para `reprovado_frequencia`. A RN-08 distingue "Reprovado por aproveitamento" de "Reprovado por frequência".

**Suspeita "critério de situação próprio do painel, com recuperação inventada": confirmada** (dois critérios próprios, não um).

**Regra ferida.** Regra 2 (o cálculo vive em um único lugar) e RN-08.

**Correção proposta.** Os KPIs e a tabela saem da **mesma lista**, montada pelo serviço do quadro (`quadro.Servico.MontarQuadro`, `internal/servico/quadro/quadro.go:71-255`), que já aplica `calculo.CalcNota`, `CalcMedia`, `CalcFrequencia` e `CalcResultado` com os critérios e mínimos da escola. Os KPIs passam a ser a contagem das situações da tabela, sem consulta própria. Remover `SituacaoAlunosPainel`, o campo `recuperacao` da API (`internal/transporte/api/painel.go:150-156`, `web/src/api/painel-performance.ts:30-36`) e o card "Em recuperação". Os limites das cores vêm da API, como sinalizadores (`abaixoDaMinima`), e não de constantes do React.

## Defeito 3 — Situação antes da hora

**Sintoma.** O 4º período está aberto, e mesmo assim a tabela mostra Aprovado e Reprovado. O topo mostra até "Em recuperação".

**Causa raiz.**

- **Topo:** `SituacaoAlunosPainel` (`painel.go:109-153`) não verifica período aberto. Basta existir nota fechada no período escolhido para o aluno ser classificado.
- **Tabela:** `servico.go:237` passa `d.NotaFechada != nil` como `periodoEncerrado`. Só que `NotaFechada` é a média de **qualquer** disciplina fechada do aluno no período (`painel.go:336-347`). Com 7 de 8 disciplinas fechadas no 1º período, o painel conclui que o período (e o resultado) está encerrado. Língua Portuguesa continua aberta no 1º período, e o 4º período inteiro está aberto.
- Mais grave: a RN-08 é um **resultado anual por aluno e disciplina** (média anual RN-06 e frequência anual). `calcSituacaoPeriodo` aplica o resultado anual a **um período isolado** e à média entre disciplinas. Para isso usa as constantes `calculo.Situacao*` sem chamar `calculo.CalcResultado`. A própria regra `periodosAbertos > 0 → SituacaoEmCurso` (`internal/servico/calculo/media.go:145-148`) foi copiada para outro sentido.

**Regra ferida.** RN-08 ("Bimestres em aberto → Em curso") e regra 2.

**Valor correto com os dados de demonstração.** O quadro conta os períodos abertos em `quadro.go:164-173`: o 1º, porque Língua Portuguesa não fechou, e o 4º. Logo, `periodosAbertos = 2` e `CalcResultado` devolve **Em curso para os 11 alunos, em todas as disciplinas**. O painel deveria mostrar 11 "Em curso", 0 aprovados e 0 reprovados.

**Correção proposta.** Usar `cel.Resultado.Situacao` do quadro. Juntar a situação das disciplinas na situação do aluno exige uma regra que a especificação não define (decisão pendente P-1). Se a escola quiser também um indicador **por período** ("abaixo da nota de aprovação neste período"), ele precisa de outro nome e de outra cor, e não pode usar as palavras do resultado final (decisão pendente P-3).

## Defeito 4a — Língua Portuguesa com "—" em "Médias por disciplina" e barras na "Evolução"

**Sintoma.** No 1º período, Língua Portuguesa mostra "—" na média, mas tem barras na "Evolução bimestral".

**Causa raiz.** `MediasDisciplinaPainel` (`painel.go:47-74`) e `EvolucaoPeriodosPainel` (`painel.go:78-104`) só leem `nota_fechada`. Língua Portuguesa não está fechada no 1º período, então a média é `NULL` e o React mostra "—". As barras visíveis de Língua Portuguesa são do 2º e do 3º período, que estão fechados. No grupo "1º Bim" da evolução há **7 barras**, sem Língua Portuguesa, e o grupo "4º Bim" fica vazio, embora haja avaliações em todas as disciplinas.

**É coerente?** Entre os dois gráficos, sim: ambos escondem os períodos abertos. Com o resto do sistema, **não**:

- pela D-15, "—" significa "nenhum objetivo avaliado". Língua Portuguesa tem 42 avaliações no 1º período, e o quadro de médias mostra a nota parcial de cada aluno (`quadro.go:206-222`). A média da turma seria 66 / 11 = **6,0**;
- a média da turma é calculada em SQL (`ROUND(AVG(nota_exata), 1)`). Ela ignora `criterio_media_anual` e arredonda fora do pacote `calculo`, o que fere a regra 2;
- o eixo e as barras usam a escala 0–10 fixa (`PaginaPerformance.tsx:235`, `336`, `339`, `397`), o que fere a ADR-0017.

**Correção proposta.** Calcular a média da disciplina no período sobre as notas de `cel.Notas[período]` do quadro, com uma função pura nova no pacote `calculo` (média das notas não nulas; nula se não houver nenhuma; arredondamento só na saída). Período aberto aparece **com o rótulo "parcial"**, nunca como "—" (decisão pendente P-2). A escala do eixo vem da API.

## Defeito 4b — "Objetivos atingidos" e "Média" da tabela

**Sintoma.** Alice aparece com "19 / 33" e "Média 5,7".

**Causa raiz.** As duas colunas são do **período selecionado**, não do ano, mas medem universos diferentes:

- "19 / 33" (`painel.go:323-335`) soma os objetivos das **8 disciplinas** no 1º período, inclusive Língua Portuguesa, que está aberta: 2+4+4+0+3+1+3+2 = 19 atingidos sobre 4×7 + 5 = 33;
- "5,7" (`painel.go:336-347`) é a média das `nota_exata` das **7 disciplinas fechadas**: (5 + 10 + 10 + 0 + 7,5 + 2,5 + 5) / 7 = 5,714… → 5,7. Com Língua Portuguesa (3/5 → 6,0), a média das 8 seria 46 / 8 = 5,75 → **5,8**.

Nenhuma das duas colunas equivale a algo que o pacote `calculo` produza. O `calculo` não tem "média do aluno entre disciplinas no período", e "19 / 33" não é a nota de nenhuma disciplina. Os limites não ficam claros na tela. Além disso, quando não há nota fechada, `servico.go:228-235` **reimplementa a RN-02** com o critério `cadastrados` fixo (comentário "CriterioCadastrados") e somando objetivos de todas as disciplinas. Isso fere a regra 2 e a regra 3 (ADR-0009), além de ignorar `CalcNota`.

`AlunosResumoPainel` e `ObjetivosResumoPainel` (`painel.go:286-305`) contam linhas de `avaliacao`, como o quadro (`quadro.go:42-61`). Por isso, um objetivo ativo sem linha de avaliação para o aluno fica fora do denominador. Isso é coerente com o quadro, mas `ObjetivosResumoPainel` não filtra o aluno inativo.

**Correção proposta.** A tabela mostra o que o quadro já calcula: a nota de cada disciplina no período e a frequência do aluno no período. Se o produto quiser uma "média do aluno no período", ela vira uma função do `calculo`, com teste, sobre as mesmas disciplinas da coluna de objetivos (decisão pendente P-3). A coluna de objetivos deve mostrar a **cobertura** no formato da RN-04 revisada ("avaliados de cadastrados"), ou deixar claro que soma todas as disciplinas.

## Outros defeitos encontrados

| Onde | Problema | Regra |
| --- | --- | --- |
| `internal/repositorio/painel.go:156-227` | `FrequenciaCoberturaPainel` é código morto: o React não chama mais `buscarFrequenciaCobertura`. Ele também calcula frequência no SQL, com `dl.data` entre `inicio` e `fim` em vez de `periodo_id` | Regra 2 |
| `internal/servico/painel/servico.go:76-91` | `PeriodosDisponiveis` devolve os períodos do ano letivo **mais recente**, e não os do ano da turma escolhida | Correção de dados |
| `PaginaPerformance.tsx:228`, `674` e o título "Evolução bimestral" | Vocabulário "bimestre" fixo; deve vir do perfil (M7/M10) | ADR-0017, regra 11 |
| `internal/transporte/api/painel.go` e `docs/arquitetura/api.md` | Os nove endpoints `/painel/*` do painel de performance não estão no documento da API, e o painel não tem RF nem contrato. A Fase 1 previa só alertas, G3 e G6 (decisões pendentes, linha 83) | Documentação |

## Suspeitas: o que foi confirmado e o que foi descartado

| Suspeita | Resultado | Onde |
| --- | --- | --- |
| Fórmula reimplementada no SQL ou no frontend | **Confirmada**, em seis lugares | `painel.go:52`, `85`, `128-140`, `164`, `192`, `339`; `servico.go:229-233`; `PaginaPerformance.tsx:155`, `178`, `214`, `461-472` |
| Percentual multiplicado por 100 duas vezes | **Descartada** | A API devolve contagens; o React multiplica uma vez |
| Soma das presenças de todos os alunos ÷ dias de um só aluno | **Confirmada** | `painel.go:258-275` + `PaginaPerformance.tsx:155` |
| Critério de situação próprio, com "recuperação" inventada | **Confirmada**, com dois critérios distintos | `painel.go:125-144`; `servico.go:195-270` |

## Correção recomendada (visão de conjunto)

1. **Uma fonte só.** O serviço do painel passa a depender do serviço do quadro e deixa de ter SQL de nota, média, frequência e situação. `MontarQuadro` já faz a autorização por vínculo, lê os critérios e mínimos da escola, usa a nota congelada nos períodos fechados e a nota ao vivo (`CalcNota`) nos abertos, e chama `CalcResultado`.
2. **Uma requisição só.** Hoje a página faz sete requisições, que podem refletir estados diferentes do banco. Trocá-las por um único `GET /painel/resumo?turmaId=&periodoId=`, montado a partir de um único quadro, garante que topo, gráficos e tabela venham do mesmo instante.
3. **Funções novas no pacote `calculo`, puras e com cobertura de 100%:**
   - média das notas não nulas de um conjunto (disciplina na turma; aluno no período, se a P-3 a aprovar);
   - frequência agregada, que reaproveita `CalcFrequencia(ΣF + ΣFJ, ΣD)`;
   - situação do aluno a partir das situações das disciplinas, depois da decisão P-1.
4. **O quadro passa a expor a frequência por período** (ele já lê `FaltasDaTurma` por aluno e período, mas só devolve a frequência anual).
5. **O React só exibe.** Sai toda a aritmética e todos os limites; a API entrega percentuais e notas já arredondados, sinalizadores de abaixo do mínimo e a escala.
6. **Remover** `SituacaoAlunosPainel`, `MediasDisciplinaPainel`, `EvolucaoPeriodosPainel`, `FrequenciaResumoPainel`, `FrequenciaCoberturaPainel`, o trecho `nota_aluno` de `AlunosResumoPainel` e as constantes `notaMinima` e `freqMinima` de `servico.go`.
7. **Antes do código,** escrever o contrato do painel em `docs/arquitetura/marcos/` e registrar os endpoints em `docs/arquitetura/api.md`.

### CTs afetados

Nenhum valor esperado de CT-01 a CT-15 muda. A correção faz o painel **consumir** funções que esses casos já cobrem: CT-01, CT-04, CT-05, CT-06 e CT-11 (`CalcNota` e `Arredondar`), CT-10 (`CalcMedia`), CT-12 e CT-13 (`CalcFrequencia` e `CalcFaltas`), CT-14 e CT-15 (`CalcResultado`). Se algum desses esperados precisar mudar, a correção está errada.

Saída real de `go test -cover` em `feat/m7-periodo`:

```
ok   alcance/internal/servico/calculo  coverage: 100.0% of statements
     alcance/internal/servico/painel   coverage: 0.0% of statements
ok   alcance/internal/servico/quadro   coverage: 0.0% of statements
```

O 0,0% do quadro vem dos testes que exigem `ALCANCE_BANCO_TESTE_URL`: sem essa variável, eles são ignorados.

## Decisões de produto necessárias

A especificação não responde às perguntas abaixo, e o guardião não decide regra de negócio. Elas devem ser registradas em `docs/produto/decisoes-pendentes.md` e levadas ao responsável. Os testes alternativos estão na seção seguinte.

- **P-1 — Situação do aluno no painel.** A RN-08 dá o resultado **por disciplina**. Para o painel mostrar uma situação por aluno, qual regra vale? Exemplo: a Alice está aprovada em seis disciplinas e reprovada em Geografia. Ela aparece como (a) "Reprovada", porque reprova em alguma disciplina, (b) "Aprovada em 6 de 7 disciplinas", ou (c) o topo conta disciplinas e não alunos? Em todos os casos, um período aberto resulta em "Em curso".
- **P-2 — Período aberto nos gráficos.** Com Língua Portuguesa ainda aberta no 1º período, o painel deve mostrar a média parcial (6,0, como o quadro) com a marca "parcial", ou deixar a disciplina de fora com o aviso "período em aberto"? Nunca "—", que significa "nada avaliado".
- **P-3 — Coluna "Média" da tabela.** A professora quer ver uma média do aluno entre as disciplinas no período? Se sim, ela parte da nota exata ou da arredondada de cada disciplina, e entram as disciplinas abertas? Se não, a tabela mostra só a frequência e a cobertura.
- **P-4 — Frequência da turma.** A frequência da turma é o total de presenças sobre o total de dias com chamada de todos os alunos (86,1% no exemplo) ou a média das frequências de cada aluno (86,0%)?
- **P-5 — "Em recuperação".** O card só volta quando o perfil de avaliação (M8) tiver recuperação configurada. Até lá, ele sai do painel?

## Casos de teste que deveriam existir e não existem

O pacote `painel` não tem nenhum teste. Faltam os casos abaixo.

**Pacote `calculo` (puro; os casos de Paraguai e Argentina ficam "a confirmar" até a escola responder, conforme o `especialista-metodologia-regional`):**

| ID proposto | Caso | Esperado |
| --- | --- | --- |
| TP-01 | Média da disciplina na turma com todas as notas nulas | nula ("—"), nunca 0 (CT-04, D-15) |
| TP-02 | Média com notas nulas e não nulas misturadas | as nulas ficam fora do divisor |
| TP-03 | Média na borda do arredondamento: 46/8 = 5,75 | 5,8 (meia unidade para cima) |
| TP-04 | Média com `criterio_media_anual` = `nota_exata` e = `nota_arredondada` | um esperado para cada valor da opção |
| TP-05 | Frequência agregada da demonstração: ΣP 488, ΣF 77, ΣFJ 2, ΣD 567 | 86,1%; faltas 79, justificadas 2 |
| TP-06 | Frequência agregada com ΣD = 0 | nula, nunca 0% nem divisão por zero |
| TP-07 | Situação do aluno a partir das disciplinas, com uma disciplina em curso | "Em curso" (para cada alternativa da P-1) |
| TP-08 | O mesmo conjunto nos modelos Brasil, Paraguai e Argentina (escala 1–5, 1–10 e 1–12; tabela de faixas nas bordas) | Brasil igual ao quadro; demais "a confirmar" |

**Serviço `painel` (com dados falsos, sem banco):**

| ID proposto | Caso | Esperado |
| --- | --- | --- |
| TP-09 | Os KPIs somam o total e batem com a contagem de selos da tabela | igualdade sempre |
| TP-10 | Qualquer período aberto (o 4º, ou uma disciplina do 1º) | todos "Em curso" no topo e na tabela (RN-08) |
| TP-11 | Todos os períodos fechados: média 5,9 com frequência 90%; média 6,0 com frequência 74,9%; média 6,0 com frequência 75,0% | reprovado por aproveitamento (CT-15); reprovado por frequência (CT-14); aprovado |
| TP-12 | Escola com média mínima 5,0 e frequência mínima 70% | o painel segue a escola; nada fixo |
| TP-13 | `criterio_denominador` = `cadastrados` e = `avaliados` | a nota do painel é igual à do quadro nos dois casos |
| TP-14 | Disciplina aberta com avaliações | nota parcial, nunca "—" (conforme a P-2) |
| TP-15 | Aluno inativo com chamada e avaliações | fora de frequência, KPIs, objetivos e tabela |
| TP-16 | Objetivo desativado depois de avaliado | sai do numerador e do denominador do painel (CT-06) |
| TP-17 | Objetivos e média sobre o mesmo conjunto de disciplinas | mesmas disciplinas nas duas colunas |
| TP-18 | Professor sem vínculo com a turma | 404 em todos os endpoints do painel |

**Integração (PostgreSQL real), com o cenário da demonstração como dado de teste:** frequência 86,1%, 11 "Em curso" e média parcial de Língua Portuguesa no 1º período igual a 6,0 (ou fora, conforme a P-2).

**Frontend (Vitest):**

| ID proposto | Caso | Esperado |
| --- | --- | --- |
| TP-19 | A rosca de frequência exibe o percentual recebido da API | nunca acima de 100%; nenhuma aritmética no componente |
| TP-20 | Selos da situação | "Reprovado por frequência" e "Reprovado por aproveitamento" distintos; nenhum "Em recuperação" |
| TP-21 | Nota nula e nota 0,0 | "—" e "0,0", respectivamente |
| TP-22 | Escala vinda da API (1–12) | eixo e barras na escala recebida |

## Prioridade

**P0, antes de qualquer demonstração à escola e antes da homologação do M6.** Corrigir os defeitos 2 e 3. Um aluno marcado como "Reprovado" com o ano em curso é o erro mais caro: ele induz uma decisão pedagógica errada e desacredita o sistema diante da coordenação. O defeito 1 (956%) entra junto, porque tem a mesma causa (fórmula fora do `calculo`) e é o erro mais visível.

Recomendação: **não remendar o SQL.** Reescrever o serviço do painel sobre o quadro em uma única entrega (itens 1 a 6 da correção) e responder às decisões P-1 a P-5 antes. Até lá, ocultar o topo de KPIs, a coluna "Situação" e o card "Frequência", ou o painel inteiro.

Fazer isso **antes do M8** (perfil de avaliação): cada fórmula duplicada no painel teria de ser reescrita para escala, faixas, pesos de período e recuperação. Ligado ao quadro, o painel ganha o perfil sem trabalho extra.

**P1:** o defeito 4a (Língua Portuguesa com "—"), o 4b (universos diferentes) e a escala 0–10 fixa nos gráficos.

**P2:** o código morto `FrequenciaCoberturaPainel`, os períodos do ano errado em `PeriodosDisponiveis`, o vocabulário "bimestre" e a documentação dos endpoints na API.

## Observações fora do escopo (a confirmar com o guardião em outra tarefa)

- `quadro.go:206-222`: com `criterio_media_anual = nota_exata`, os períodos **abertos** entram em `CalcMedia` com a nota já **arredondada**, porque `CalcNota` só devolve a nota arredondada, enquanto os fechados entram com a nota exata. Isso não afeta o resultado final (período aberto implica "Em curso"), mas afeta a média anual parcial exibida.
- `dominio.Escola.MediaMinima` e `FrequenciaMinima` são `float64` (`internal/dominio/escolar.go:43-44`), convertidos com `decimal.NewFromFloat` (`quadro.go:86-87`). Os valores 6,0 e 75,0 são exatos, mas o tipo deve passar a ser decimal no M8 (regra 4).
- `FaltasDaTurma` (`quadro.go:100-102`) conta `total_dias` com `COUNT(DISTINCT dl.id)` e as faltas por linha de chamada. Em dia com mais de uma aula com chamada, as faltas podem passar dos dias. A demonstração tem uma aula por dia, então o caso não aparece.
