# Estratégia de testes

> Derivado de: Especificação do Alcance, seções "Plano de testes" e "Requisitos não funcionais" (RNF-13).
> Um erro nas fórmulas chega ao boletim que a família recebe. Por isso o cálculo tem cobertura total.

## Metas de cobertura (RNF-13)

| Alvo | Meta |
| --- | --- |
| `internal/servico/calculo` (fórmulas RN-02 a RN-08, RN-11 a RN-13) | **100%** de linhas e ramos |
| Demais pacotes de `internal/servico` | ≥ 80% |
| Repositório | Coberto por testes de integração (sem meta numérica) |
| Frontend: componentes de grade e estado otimista | Testes de componente para todo comportamento listado na especificação |

## Pirâmide

| Nível | Ferramenta | O que cobre | Onde roda |
| --- | --- | --- | --- |
| Unidade | `go test` (tabela de casos) | Pacote `calculo` puro: CT-01 a CT-15 | Toda alteração, na CI |
| Unidade (front) | Vitest + Testing Library | `CelulaEstado`, ciclo de estados, fila otimista, formatação de nota | CI |
| Integração | `go test` + PostgreSQL real em contêiner (testcontainers ou o `docker compose` de teste) | Autorização (CT-20 a CT-25), unicidade e integridade (CT-30 a CT-35), transações, auditoria | CI |
| Contrato | Teste do cliente TS contra o esquema da API | Formato de requisição e resposta | CI |
| Ponta a ponta | Playwright, perfil de tablet (1024 × 768 e 768 × 1024) | Quatro fluxos: lançar chamada, cadastrar objetivo, avaliar, emitir boletim | CI (noturno) e antes de liberar versão |
| Migração | `go test` no extrator + conferência | CT-40 a CT-44 | Antes de cada carga |
| Desempenho | k6 ou benchmark Go | RNF-01, 02, 03, 05, 06 | Antes de liberar versão |
| Aceitação | Professora com a própria turma | Um bimestre em paralelo com a planilha | Saída da Fase 1 |

## Casos obrigatórios

### Cálculo (unidade, pacote `calculo`)

| ID | Cenário | Esperado |
| --- | --- | --- |
| CT-01 | 18 `A` em 33 avaliados | 5,5 |
| CT-02 | Todos `A` | 10,0 |
| CT-03 | Todos `NA` | 0,0 |
| CT-04 | Todos `NAV` (qualquer critério) | Nula; boletim "—", nunca 0; fora da média anual (D-15) |
| CT-05a | 2 `A`, 1 `NA`, 43 `NAV`, critério `cadastrados` (padrão) | 0,4; cobertura "3 de 46" |
| CT-05b | Mesmo cenário, critério `avaliados` | 6,7; cobertura "3 de 46" |
| CT-06 | Objetivo desativado após avaliado | Sai do numerador e do denominador |
| CT-07 | Objetivo renomeado | Nota inalterada |
| CT-08 | Aluno desativado no meio do bimestre | Nota dos demais inalterada |
| CT-09 | Objetivos reordenados | Nenhum valor muda |
| CT-10 | Bimestre sem nota | Fora do divisor da média anual |
| CT-11 | Arredondamento de 7,3684 | 7,4 |
| CT-12 | 46 presenças em 49 dias | 93,9% |
| CT-M8-17 | Frequência por aula (D-69 A, D-71 A): 10 dias × 2 aulas; 12 faltas / 3 faltas; 0 e 100 nas pontas; falta justificada conta e não conta | 40,0% (entra no alerta) / 85,0% (não entra) / nunca fora de 0 a 100. Dias e aulas separados: 4 faltas em 4 dias distintos de 10 dias × 2 aulas dão 80,0% (e não 60,0%) e não entram no alerta. Borda do quadro: 5 faltas em 20 aulas = 75,0% aprovado na frequência; 6 = 70,0% reprovado. Painel: 36 aulas, 86,1%. Mesmo número no quadro, no boletim, no painel e no alerta; turma com regente e por disciplina (ADR-0015). Turma com regente inalterada (CT-12, CT-13). `TestCTM8_17_CalcFrequenciaPorAula`, `TestCTM8_17_QuadroPorAula`, `TestCTM8_17_PainelPorAula`, `TestFrequenciaPorAula`, `TestFrequenciaPorAulaFaltaJustificada`, `TestFrequenciaPorAulaFaltaJustificadaNoAlerta`, `TestFrequenciaPorAulaTurmaPorDisciplina` |
| CT-13 | Falta justificada | Conta como ausência e entra na coluna Faltas, com destaque (D-05) |
| CT-14 | Média 6,2 e frequência 70% | Reprovado por frequência |
| CT-15 | Média 5,9 e frequência 95% | Reprovado por aproveitamento |
| CT-16 | 14 `A`, 2 `NA`, 9 `NAV` em 25, critério `cadastrados` | 5,6 (igual à planilha, A07/GEO 1º bim) |
| CT-17 | Média anual com `nota_exata` vs `nota_arredondada` (bimestres 5,45 e 7,35 exatos) | Exata: (5,4545+7,35)/2 = 6,40… → 6,4; arredondada: (5,5+7,4)/2 = 6,45 → 6,5 |
| CT-18 | Faltas no boletim com 5 `F` e 2 `FJ` | Coluna "7 (2 just.)"; frequência considera as 7 ausências (D-05) |
| CT-19 | Admin troca `criterio_denominador` com um bimestre fechado | Bimestre fechado inalterado; abertos recalculados; auditoria registrada |
| M8-T3 | Média parcial com `nota_exata`: período 1 fechado e período 2 aberto (`TestM8T3_*`, no `calculo`, no quadro e no boletim) | O aberto entra pela fração exata, como o fechado (D-63): 10,0 + 2/3 → 8,3 (arredondada: 8,4); 1/3 + 11/12 → 6,3; 1/3 + 5/12 → 3,8. A média é a mesma antes e depois de fechar o período 2 (52.900 pares de até 20 objetivos). A nota exibida do período continua arredondada |
| D-63 | Média anual com `nota_exata` pela fração exata (`TestD63_*`) | 15/53 + 39/43 → 5,9 e 1/47 + 37/39 → 4,8, com o período 2 aberto e depois de fechado (com a exata de 4 casas, davam 6,0 e 4,9). Até 20 objetivos por período, nenhuma média muda em relação ao cálculo anterior (52.900 pares). A nota exibida do período é a mesma do `CalcNota` em todas as triplas até 60 |
| CT-M8-01 a 16 | Casos do perfil de avaliação (M8): faixas e bordas, escalas 1–5 e 1–10, proporcional com mínima, média ponderada, D-42, ajuste da nota final e seu limite, conceito, sem reprovação, falta justificada, nota nula em qualquer escala, arredondamento por casas, validação do perfil e critério do instantâneo | Valores da seção 13.1 do [contrato do M8](../arquitetura/marcos/m8-perfil-de-avaliacao.md) |
| Oráculo do M7 | `oraculo_m7_test.go` guarda `CalcNota`, `CalcMedia`, `CalcResultado` e `Arredondar` do M7, como estavam. `TestEquivalenciaOraculoNota` (todas as triplas até 60 objetivos, nos dois critérios) e `TestEquivalenciaOraculoMedia` (20.000 combinações, semente fixa) comparam o pacote novo com elas | Mesma nota, mesmas contagens, mesma média e mesma situação |
| CT-M8b-01, 01b, 02, 05, 06, 07, 08, 12, 13 | Frequência por disciplina e total (M8b, ADR-0019; unidade, `calculo`, 100%): reprovação pela total (EF 70,0% com total de 87,5% aprova; a inversa, LP 100,0% com total de 69,4%, reprova), falta do dia por disciplina (90,0%, 90,0%, 90,0%, 100,0%; total 92,9%), regência sem mudança (93,9%), disciplina sem aula dada (nula, "—"), sem chamada, falta justificada na total, aula sem disciplina em todas as linhas (92,8%, 95,7%, total 94,4%), `Mais` | Valores da seção 12.1 do [contrato do M8b](../arquitetura/marcos/m8b-frequencia-por-disciplina.md#121-pacote-calculo-unidade-100). `TestCTM8b01_ReprovacaoPelaTotal`, `TestCTM8b01b_*`, `TestCTM8b02_*`, `TestCTM8b05_*`, `TestCTM8b06_*`, `TestCTM8b07_*`, `TestCTM8b08_*`, `TestCTM8b12_*`, `TestContagemChamadaMais` |
| CT-M8b-02i, 03, 03b, 04, 04b, 09, 10, 11, 14 | Quadro, congelamento, reabertura, alerta, regência e migração (M8b; integração com PostgreSQL real) | Seção 12.2 do contrato: MAT congelada em 90,0% depois de uma correção de chamada, e volta ao vivo na reabertura; alerta em ordem de risco (59,5%, 59,5%, 60,7%, 78,6%, 79,8%) com corte em 5; total congelada manda no alerta; migração preenche igual ao fechamento. `TestFrequenciaPorDisciplinaNoQuadro`, `TestFrequenciaCongeladaNoFechamento`, `TestFrequenciaCongeladaFicaAposCorrecaoEReabertura`, `TestAlertaOrdenadoPorRisco`, `TestAlertaOrdenadoPorRiscoComObjetivoCritico`, `TestRegenciaCongelaComOUltimoFechamento`, `TestMigracao18PreencheIgualAoFechamento`, `TestAlunoInativoCongelado`, `TestAlertaUsaTotalCongelada`, `TestMigracao18Reversivel`, `TestMigracao18Restricoes`, `TestMigracao18SomenteInsercao`, `TestBoletimHTMLFrequenciaSoPorDisciplina`, `TestFechamentoGravaFrequenciaNaTransacao`, `TestQuadroTotalUmaOrigem` (teste-guarda da origem única da total) |
| CT-M8b-04c, 04d, 04e, 04f (D-79 C) | Alerta com o nome do aluno e a contagem fora da lista (integração com PostgreSQL real; API em `alertas_test.go`) | Cenário do CT-M8b-04: o nº 3 (Carla, 59,5%) abre a lista, o nº 9 (Iris) fica fora e a contagem é 1; com o objetivo crítico, ficam fora 2; sem corte, 0; aluno inativo fora da lista e da contagem; JSON com `aluno`, `frequencia` em texto e `frequenciaEmRiscoForaDaLista`; 404 sem vínculo. Vitest: nome e frequência com vírgula, aviso no singular e no plural, sem aviso com 0 |
| M8b, frontend | Vitest: a coluna "Frequência" do quadro e a do boletim só com `frequenciaPorDisciplina`; nenhuma aritmética de frequência no React (as respostas falsas trazem valores que nenhuma conta local reproduziria) | Seção 12.3 do contrato |
| CT-M9-01 a 18 (M9a; unidade, `calculo`, 100%) | Avaliação por prova: média ponderada (6,2), máximos diferentes e meia unidade (7,3), arredondamento só no fim, ausência (`fora` 7,3 e `zero` 4,4; zero lançado não é ausência), nenhum avaliado é nulo, validação do lançamento, mista (6,6 e 6,4; os dois critérios 6,0 e 6,6), composição reduzida, tabela de faixas e bordas (a confirmar), média final com modalidades diferentes (6,9; ponderada 7,1), fechado refeito das partes, instrumento sem nenhuma nota fora do cálculo | Valores da seção 12.1 do [contrato do M9](../arquitetura/marcos/m9-avaliacao-por-prova.md#121-pacote-calculo-unidade-100). `TestCTM9_01_*` a `TestCTM9_18_*` (com 07b, 07c, 10b, 11b, 12b), `TestCompostaComObjetivosIgualAoM8`, `TestMemoriaDoInstrumento` |
| CT-M9-40 a 51 (M9a; integração com PostgreSQL real) | Migração `000019` (sobe, desce, recusa dado, restrições, fração grande), modalidade por período, lote transacional, trava do perfil no primeiro lançamento, gatilho do máximo, fechamento e reabertura por notas, quadro e boletim, cópia de instrumentos, análise só por objetivos, fechamento na transação | Seção 12.2 do contrato. `TestMigracao19*`, `TestModalidadePorPeriodo`, `TestLoteNotasTransacional`, `TestPrimeiroLancamentoTravaPerfil`, `TestFechamentoPorNotas`, `TestReaberturaPorNotas`, `TestFechamentoNotasNaTransacao`, `TestCopiarInstrumentos`, `TestPainelEGradeDeObjetivosPorModalidade` |
| M9a, autorização e frontend | 404 antes de 403 nas rotas novas (`TestNotasProfessorSemVinculo404`, `TestInstrumentoDeOutraTurma404`, `TestModalidadeProfessor403`); catálogo (`TestTelasDoM9aNoCatalogo`); Vitest `PaginaNotas`, `PaginaInstrumentos`, `PaginaModalidade`, `SecaoModalidades`: nenhuma aritmética de nota no React | Seções 12.3 a 12.5 do contrato |
| Equivalência | `ferramentas/equivalencia` grava o JSON canônico da API (quadros, boletins em JSON e HTML, painel, alertas) sobre o banco de demonstração; ver [ferramenta-equivalencia.md](../engenharia/ferramenta-equivalencia.md) | "Sem diferenças: 98 arquivos" entre a linha de base e o código do M8 |

Todo caso afetado por parâmetro (CT-01 a CT-11) roda **nos dois critérios**; quando os valores coincidem (todos os objetivos avaliados), o teste afirma a igualdade.

Acrescente sempre os casos de borda: meia unidade exata (x,x5 → para cima), denominador 1, objetivo único desativado, bimestre com 1 aluno, frequência sem nenhuma chamada lançada (`D = 0`).

**Teste de propriedade sugerido:** para quaisquer contagens válidas, `0 ≤ nota ≤ 10`, e reordenar ou renomear não altera a nota.

### Autorização (integração)

| ID | Cenário | Esperado |
| --- | --- | --- |
| CT-20 | Professor acessa turma sem vínculo pela URL | 404 |
| CT-21 | Professor de Arte avalia objetivo de Matemática | 403 |
| CT-22 | Professor não regente lança chamada | 403 |
| CT-23 | Professor acessa anexo de outra turma | 404 |
| CT-24 | Coordenação tenta editar avaliação | 403 |
| CT-25 | Sessão expirada em requisição de escrita | 401, sem perda da marcação local |

### Integridade (integração)

| ID | Cenário | Esperado |
| --- | --- | --- |
| CT-30 | Dois alunos com o mesmo número na turma | 409 |
| CT-31 | Chamada duplicada para aluno e data | Atualiza, não duplica |
| CT-32 | Avaliação duplicada para aluno e objetivo | Atualiza, não duplica |
| CT-33 | Chamada em data não letiva | 422 |
| CT-34 | Avaliação de aluno de outra turma | 422 |
| CT-35 | Lote com um item inválido | Nada é gravado |

### Migração

| ID | Cenário | Esperado |
| --- | --- | --- |
| CT-40 | Serial 46063 | 10/02/2026 |
| CT-41 | Notas do 1º bimestre (72) | 47 iguais ao "% Atingido"; 25 "—" (HIS, CIÊ sem marcação; A10/MAT) |
| CT-42 | Notas do 3º bimestre (72) | Iguais ao "% Atingido" |
| CT-43 | Faltas por aluno e bimestre | Iguais à tabela de [analise-planilha-2026.md](../migracao/analise-planilha-2026.md#5-d-09-resolvida-totais-de-faltas) |
| CT-44 | Objetivos por bloco (23 blocos) | Contagem igual à da planilha |

O gabarito são as linhas "% Atingido" das abas de bimestre; a aba "Médias 2026" está quebrada e não serve.

## Convenções de teste

- Go: testes em tabela (`[]struct{ nome string; ... }`), com `t.Run(caso.nome, ...)`. O nome do caso começa pelo ID: `"CT-05 cobertura parcial"`.
- Um teste de integração por regra de autorização, com fixtures que criem professor regente, especialista, coordenação e um professor sem vínculo.
- Fixtures usam dados **anonimizados** (A01…A12), nunca nomes reais.
- Banco de teste recriado por pacote (migração do zero) para garantir que as migrações funcionem.
- Bug encontrado vira teste antes da correção.
- **Concorrência:** toda regra que lê e depois grava um estado (contador de falhas, unicidade, lotes) ganha um teste com N goroutines em paralelo contra o banco real (ex.: `TestBloqueioSobConcorrencia`). Testes sequenciais não pegam condição de corrida.
- **Ignorado não é aprovado:** sem `ALCANCE_BANCO_TESTE_URL`, os testes de integração são ignorados. Confira na saída que eles rodaram; um pacote de integração que termina em menos de 1 s geralmente não rodou.
- **Revisões independentes** ficam registradas em [revisoes/](revisoes/), com a resolução de cada achado.

## Acessibilidade

A auditoria automatizada (axe-core no Playwright) roda em toda tela nos dois temas. A auditoria manual (teclado e leitor de tela) acontece antes da liberação da Fase 1.
