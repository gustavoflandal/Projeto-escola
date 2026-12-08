# M8 — Perfil de avaliação: plano de implementação

> Derivado de: [contrato do M8](../../arquitetura/marcos/m8-perfil-de-avaliacao.md) e [ADR-0017](../../arquitetura/adr/0017-perfil-regional-de-avaliacao.md). Escrito em 2026-11-14.
>
> O contrato já traz o modelo de dados, as assinaturas, os testes nomeados (seção 13) e a ordem de execução (seção 14). Este plano fatia essa ordem em tarefas, cada uma com ciclo próprio de testes, revisão e commit. A execução é orientada por subagentes, na área isolada `.worktrees/m8`, branch `feat/m8-perfil`.

## Restrições globais

- **Regras inegociáveis:** 1 a 9 e 11 do `CLAUDE.md`, mais a ADR-0017 inteira.
- **Garantia do modelo Brasil (contrato, seção 12):**
  - todas as notas, médias e situações atuais ficam idênticas;
  - a **única** diferença de valor admitida é a correção da média parcial da T3 (contrato 15.3), com a lista de células aprovada pelo `guardiao-calculo`;
  - os casos CT-01 a CT-18 mantêm entradas e resultados.
- **Cálculo:** só no pacote `calculo`, com decimal exato, meia unidade para cima e casas do perfil. Nenhum critério fixo no código. Cobertura de 100% no `calculo` e no `servico/perfil`, e de pelo menos 80% no serviço.
- **Decisões D-59 a D-62 (2026-11-14):**
  - **D-59:** não existe a média final "último período". A média final é sempre simples ou ponderada, e a aprovação compara essa média. O caso CT-M8-06 saiu do contrato.
  - **D-60:** uma série sem reprovação resulta em "Promovido", com as marcas "abaixo da nota" e "abaixo da frequência".
  - **D-61:** um ajuste fora da regra fica registrado sem valer e bloqueia o fechamento do último período (`AJUSTE_FORA_DA_REGRA`).
  - **D-62:** sem nota calculada, não há ajuste (`SEM_NOTA_CALCULADA`).
- **Auditoria:** o perfil e o ajuste de nota pertencem ao mínimo obrigatório (ADR-0018). Toda rota nova entra no catálogo tela×ação.
- **Testes:** com PostgreSQL real e 0 SKIP. Em Go, sempre `GOTOOLCHAIN=local` e os pacotes `./cmd/... ./internal/... ./migracoes/... ./ferramentas/...`.
- **Commits:** Conventional Commits, com `Refs: ADR-0017` e o rodapé de coautoria.

## Tarefas

| # | Tarefa (contrato, seção 14) | Agente | Revisão |
| --- | --- | --- | --- |
| 1 | T1, ferramenta de equivalência e linha de base sobre a base do M7b | `qa-testes` | revisor (sonnet) |
| 2 | T2, oráculo congelado do cálculo do M7 | `guardiao-calculo` | revisor (sonnet) |
| 3 | T3, correção da média parcial e a segunda linha de base | `dev-backend-go` | `guardiao-calculo` aprova a lista |
| 4 | T4, migração `000016` | `dba-postgres` | revisor (sonnet) |
| 5 | T5 e T6, pacote `calculo` nas duas etapas, mais média e resultado (testes primeiro) | `guardiao-calculo` | revisor (opus) |
| 6 | T7, domínio e `servico/perfil` | `dev-backend-go` | `guardiao-calculo` |
| 7 | T8 e T9, repositório e serviço do perfil, dos anos letivos e da série | `dev-backend-go` | revisor (sonnet) |
| 8 | T10, consumidores no cálculo novo, que fecha com a equivalência sem diferença | `dev-backend-go` | `guardiao-calculo` |
| 9 | T11 e T12, ajuste da nota final, transporte e catálogo | `dev-backend-go` | `seguranca-lgpd` (T13) |
| 10 | T14 e T15, frontend da administração e do consumo | `dev-frontend-react` | revisor (sonnet) |
| 11 | T16 e T18, demonstração, capturas (`m8` e `--todos`) e documentos | `engenheiro-interfaces` | coordenador |

Ao fim: **revisão final do cálculo** (T17, `guardiao-calculo`), revisão final do branch inteiro e PR para `feat/painel-performance`.

## Execução

### T3: média parcial, concluída em 2026-11-14

**O que mudou** (contrato, [15.3](../../arquitetura/marcos/m8-perfil-de-avaliacao.md#153-defeito-anterior-corrigido-antes-da-refatoração)):
- `calculo.CalcNota` devolve também a `Exata`, a razão com `CasasNotaExata` (4) casas e meia unidade para cima. É o mesmo valor que o fechamento grava em `nota_fechada.nota_exata` (`numeric(10,4)`).
- No quadro e no boletim, a média anual sai de um vetor próprio (`notasMedia`), separado da nota exibida. Com `nota_exata`, o período aberto entra pela `Exata`; a nota exibida continua arredondada.
- O fechamento grava `res.Exata` em vez de refazer a razão à mão (`avaliacao/fechamento.go`). O valor gravado não muda.
- Os dois ramos (fechado e aberto) tratam como exata todo critério diferente de `nota_arredondada`.

**Revisão do `guardiao-calculo`:** a primeira versão usava a razão com 16 dígitos no período aberto e foi reprovada. Contra o fechado com 4 casas, a média parcial podia piorar em relação ao M7 (1/3 fechado + 11/12 aberto: 6,2 em vez de 6,3) e mudar no momento do fechamento. Com as 4 casas, a média parcial é igual à média depois do fechamento em todos os 52.900 pares de até 20 objetivos.

**Testes novos:** `TestM8T3_ExataQuatroCasas`, `TestM8T3_ExataNulaSemAvaliado`, `TestM8T3_ExataExaustiva` (79.300 casos contra racional exato), `TestM8T3_MediaParcialIgualAposFechamento` (52.900 pares), `TestM8T3_MediaParcialQuadro`, `TestM8T3_MediaParcialBoletim`, `TestM8T3_MediaParcialQuadroIgualAposFechamento` e `TestM8T3_MediaParcialBoletimIgualAposFechamento` (1/3 + 11/12 = 6,3 e 1/3 + 5/12 = 3,8, iguais antes e depois de fechar). CT-01 a CT-18 e os oráculos do M7 não mudaram. Cobertura do `calculo`: 100%. Suíte Go inteira com PostgreSQL real: 0 falha, 0 SKIP.

**Segunda linha de base:** idêntica à primeira (`Sem diferenças: 98 arquivos`). A lista de células que mudam é **vazia**, e o `guardiao-calculo` a aprovou. Motivo: no demo, todo período tem 4 ou 5 objetivos, então a razão de toda célula aberta (83 com nota) já é exata com uma casa. Por isso a T3 é provada pelos testes de integração, e não pela equivalência. O demo não muda, para não invalidar a linha de base. Detalhes em [ferramenta de equivalência](../ferramenta-equivalencia.md#procedimento-dos-quatro-passos-contrato-123).

**Pendências que saíram da T3:**
- [D-63](../../produto/decisoes-pendentes.md#d-63--precisão-da-nota-exata-na-média-anual-): com mais de 38 objetivos num período, a "exata" com 4 casas pode dar 0,1 de diferença da razão exata da ADR-0009, inclusive na aprovação. Decidida no mesmo dia e feita logo em seguida (abaixo).
- **Para a T5/T6:** a ADR-0009, item 5, diz que o período fechado vale "conforme o critério em vigor no fechamento", mas o quadro e o boletim usam o critério atual da escola. O instantâneo do perfil no fechamento precisa resolver isso.

### D-63: média anual pela fração exata, concluída em 2026-11-14

**Decisão do responsável:** "A média tem de ser exata" ([entrevista](../../produto/entrevistas/2026-11-14-media-exata.md)). A correção entrou logo depois da T3 e antes da T4/T5, como mudança de valor declarada e isolada. Assim a refatoração do cálculo (T5/T6) já nasce com a regra certa; o contrato (seções 4.2 a 4.4, 12.1 e 15.3) foi ajustado.

**O que mudou:**
- `calculo.RazaoExata` devolve a fração exata do período (`big.Rat`, atingidos × 10 ÷ denominador).
- `calculo.ArredondarRacional` arredonda a fração com meia unidade para cima.
- `calculo.CalcMediaExata` soma as frações e arredonda uma vez, no fim.
- `calculo.CalcMediaAnual` escolhe entre essa média e a `CalcMedia` (notas arredondadas) pelo critério da escola.
- O quadro e o boletim montam a fração do período fechado a partir das contagens e do `criterio_denominador` gravados em `nota_fechada`. O repositório passou a ler essa coluna. A `nota_exata` (4 casas) continua gravada, mas não entra mais na média.
- Não mudam: a nota exibida de cada período, a média com `nota_arredondada`, o `CalcMedia` e os oráculos do M7.

**Testes novos:** `TestD63_RazaoExata`, `TestD63_RazaoNulaSemAvaliado`, `TestD63_ArredondarRacional`, `TestD63_MediaExata` (15/53 + 39/43 → 5,9; 1/47 + 37/39 → 4,8), `TestD63_CalcMediaAnualEscolheCriterio`, `TestD63_SemMudancaAte20Objetivos` (52.900 pares iguais ao cálculo anterior), `TestD63_RazaoArredondadaIgualNota` (todas as triplas até 60), `TestD63_MediaExataQuadro` e `TestD63_MediaExataBoletim` (com o período 2 aberto e depois de fechado). Cobertura do `calculo`: 100%. Suíte Go inteira: 0 falha, 0 SKIP.

**Equivalência:** sem diferenças (98 arquivos). Com 4 ou 5 objetivos por período, a fração exata e a exata de 4 casas dão a mesma média.

## Pendências depois do merge

Itens que a triagem da revisão final (T17 e revisão do branch inteiro, 2026-11-14) mandou para depois do merge. Nenhum muda valor de nota nem quebra regra inegociável; o `situacaoTextoResultado` (código morto) já saiu nesta rodada.

| Item | Origem | Destino |
| --- | --- | --- |
| `Numero.UnmarshalJSON` aceita o literal `null` como zero nos campos por valor (faixas, conceitos, pesos) | Revisão final | Correção no pacote `perfilavaliacao`, com teste de `null` em cada campo por valor |
| Fixture `AulaExtra.test.tsx` com os campos removidos da escola | Revisão final | Limpeza do teste, junto da próxima mudança na tela de aula extra |
| Teste que garanta que os `DEFAULT` da `000016` sejam iguais a `perfil.ModeloBrasil()` | Revisão final | Teste de migração em `internal/testebanco` |
| Taxa de êxito do objetivo calculada fora do `calculo` em três lugares e com `float` (anterior ao M8) | T17, I2 | Criar `calculo.TaxaExito` e trocar os três lugares; guardião do cálculo revisa. Fecha o campo "taxa" na API que hoje a grade arredonda no cliente |
| Itens da ferramenta de equivalência | T1 | Lista da revisão da T1, em marco de manutenção da ferramenta |
| Seletor "Bimestre" sem `?turma=` | Revisão final | M10 (idioma e vocabulário do perfil) |
| `quadro.go` decide os conceitos por `t.Perfil.Expressao`; o boletim já usa o perfil da disciplina no período. Mesmo valor hoje (expressão é estrutural) | T17 (2ª verificação), R2 | Alinhar o quadro ao boletim |
| `.claude/agents/guardiao-calculo.md` (invariante 6) ainda cita "último período", que saiu com a D-59 | T17 (2ª verificação) | O responsável altera a definição do agente |
| "Bimestre" fixo no calendário, no mapa de calor, na cobertura e no fechamento | Revisão final | M10 |
| Ordem instável dos alertas empatados | Revisão final | Critério de desempate (aluno, depois id) no repositório de análise |
| `avisoImpressao.test.tsx` e `sobrecarga_test.go` instáveis | Revisão final | Estabilizar os dois testes (anteriores ao M8) |
| Boletim HTML com ponto na tabela e vírgula na memória | Revisão final | M10 (formatos por local) |
| Testes fracos registrados pelas revisões: o ciclo de três, `TestValidarPerfil` sem o motivo, a trava sem a ordem, os de cobertura | Revisões das tarefas | Reforçar os testes, sem mudar código de produção |
| `NotaTexto` com o `Decimal` exposto | Revisão final | Encapsular o decimal em `dominio.NotaTexto` |
| Cosméticos: `zero/um/cem`, `'=('`, a reformatação de `tipos.ts`, o contador do `EditorAjustesSerie`, as datas em `AbaAnosLetivos`, o token do "travado" | Revisão final | Limpeza oportuna, junto da próxima mudança em cada arquivo |
| D-64 a D-67 | Decisões pendentes | **Respondidas em 2026-11-15** e aplicadas no branch do M8 ([entrevista](../../produto/entrevistas/2026-11-15-decisoes-m8.md)); nada pendente do responsável |
| `Cache-Control: no-store` nas respostas de `/api/v1` com dados de aluno (`internal/transporte/api/respostas.go`) | Revisão de segurança e LGPD das D-64 a D-67 (2026-11-15) | 🔧 Acrescentar o cabeçalho na escrita das respostas JSON, com teste |
| Reavaliar o `private, max-age=3600` dos anexos (`internal/transporte/api/anexos.go:187, 205`) | Revisão de segurança e LGPD das D-64 a D-67 (2026-11-15) | 🔧 Decidir entre `no-store` e um prazo menor, pesando o custo para a galeria |
| D-68, D-69 e D-71 (feitas), D-70 | Respostas do responsável (2026-11-15, [entrevista](../../produto/entrevistas/2026-11-15-decisoes-m8.md)) | D-68 B aplicada no branch (JSON do boletim). D-69 A e D-71 A **aplicadas** no branch (frequência por aula sobre as aulas dadas; CT-M8-17; lista da equivalência na 15.3 do contrato, a aprovar). Era a **[D-71](../../produto/decisoes-pendentes.md#d-71--frequência-com-a-falta-contada-por-aula-sobre-os-dias-letivos-ou-sobre-as-aulas-dadas-)** (denominador: dias ou aulas)  (respondida). D-70 adiada para o M11 ([L11](../../produto/modelos-regionais.md#l11--limiar-do-alerta-frequência-em-risco-e-a-frequência-mínima-do-perfil)) |
| `painel/servico.go` calcula `Presencas = somaDias − faltas` fora do `calculo`; com a falta justificada não contando (opção do perfil), as fatias da rosca somam mais que as aulas dadas. Anterior à D-71 | Revisão do guardião da D-71 (2026-11-15) | Levar a conta das presenças para o pacote `calculo` (uma função), com teste da opção "falta justificada não conta" |
| `CalcFrequencia` limita o resultado a 0..100 em silêncio, como defesa contra contagem inconsistente do chamador | Revisão do guardião da D-71 (2026-11-15) | **Aceito**; registrado. Se um dia a contagem inconsistente precisar aparecer, o chamador deve recusá-la antes (o corte não é erro) |
| D-72 (faltas por disciplina ou do aluno no dia), D-73 (congelar a frequência do período fechado) e D-74 (limite de 5 alertas) | Revisão do guardião da D-71 (2026-11-15) | **Pendentes do responsável** ([decisões](../../produto/decisoes-pendentes.md)); os provisórios são o comportamento atual |
