# Contrato do Marco M7 — Bimestre passa a período

> Escrito antes do código, em 2026-11-13.
> Derivado de: [ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md), parte 3 (itens 14 e 15), e [D-40](../../produto/decisoes-pendentes.md#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-).

## Objetivo

Trocar o nome do conceito "bimestre" por **período** no banco, no código, na API e nas ferramentas, **sem nenhuma mudança de comportamento**. Isso prepara o M8, em que a quantidade e o nome dos períodos passam a vir do perfil de avaliação.

**Critério de pronto:**
- todos os testes atuais passam, com os mesmos casos e os mesmos valores esperados;
- nenhum identificador de código, coluna, tabela, campo JSON ou parâmetro de API contém "bimestre" (exceções abaixo);
- as telas ficam idênticas, pixel por pixel, às capturas anteriores.

## Fora do escopo do M7

| Fica como está | Por quê | Marco |
| --- | --- | --- |
| Texto exibido ao usuário ("1º bimestre", "Fechar o bimestre") | O nome do período virá do perfil, no idioma da escola | M8, M10 |
| `CHECK (numero BETWEEN 1 AND 4)` e o cálculo da média com até 4 notas | A quantidade de períodos virá do perfil | M8 |
| As migrações já aplicadas (000001 a 000013) | Migração aplicada não se edita | — |
| Registros antigos da `auditoria` com a chave `bimestre` no conteúdo | A tabela só aceita inserção (regra 7). Registros novos usam `periodo` | — |
| Nomes de aba e texto **lidos da planilha** pelo extrator ("1º Bimestre") | São dados de entrada, não identificadores | — |
| Especificação (`docs/projeto-alcance/`) | Fonte original, não se altera. Lá, "bimestre" se lê como "período" (ADR-0017) | — |

## Passo 0 — liberar a palavra "período"

Hoje "período" já tem dois outros sentidos no código. Eles mudam de nome **antes** da troca principal:

| Onde | Hoje | Passa a |
| --- | --- | --- |
| `internal/dominio/diario.go` | `DiaDoPeriodo` | `DiaDoIntervalo` |
| `internal/repositorio/diario.go`, `internal/servico/diario/diario.go` | `DiasDoPeriodo`, `AulasDoPeriodo` | `DiasDoIntervalo`, `AulasDoIntervalo` |
| `internal/servico/diario/aulas.go` e chamadores | tipo `periodo`, `carregarPeriodo` | `intervalo`, `carregarIntervalo` |
| `ferramentas/extrator` (`carga.json`, structs) | `turma.periodo` ("manhã") | `turma.turno` |

## Mapa de nomes

### Banco: migração `000014_bimestre_para_periodo`

| Hoje | Passa a |
| --- | --- |
| tabela `bimestre` | `periodo` |
| `dia_letivo.bimestre_id`, `objetivo_turma.bimestre_id`, `fechamento.bimestre_id` (e qualquer outra coluna `bimestre_id`) | `periodo_id` |
| `dia_letivo.bimestre_corrigido` | `periodo_corrigido` |
| `uq_bimestre`, `ck_bimestre_datas`, `ix_dia_letivo_bimestre` | `uq_periodo`, `ck_periodo_datas`, `ix_dia_letivo_periodo` |
| restrições com nome gerado: `bimestre_pkey`, `bimestre_ano_letivo_id_fkey`, `bimestre_numero_check`, `bimestre_dias_previstos_check`, `dia_letivo_bimestre_id_fkey`, `objetivo_turma_bimestre_id_fkey`, `fechamento_bimestre_id_fkey` | o mesmo nome com `periodo` |

Nomes conferidos no banco em 2026-11-13: 4 colunas, 9 restrições e 3 índices. A pkey e a `uq` renomeiam o índice junto.

Usar só `ALTER TABLE … RENAME` e `ALTER … RENAME CONSTRAINT` e `ALTER INDEX … RENAME`, sem recriar tabela nem mover dado. O `down` desfaz exatamente o `up`. Antes de escrever, liste os nomes reais com `\d` no banco de teste, porque os nomes gerados pelo PostgreSQL precisam ser conferidos e não deduzidos.

### Go

| Hoje | Passa a |
| --- | --- |
| `Bimestre`, `Bimestres`, `BimestreResumo` | `Periodo`, `Periodos`, `PeriodoResumo` |
| `BimestreID`, `BimestreNumero`, `bimestreID`, `bimestresAbertos` | `PeriodoID`, `PeriodoNumero`, `periodoID`, `periodosAbertos` |
| `FecharBimestreReq`, `fecharBimestre`, `reabrirBimestre`, `lerContextoBimestre` | `FecharPeriodoReq`, `fecharPeriodo`, `reabrirPeriodo`, `lerContextoPeriodo` |
| qualquer outro identificador, comentário técnico ou nome de arquivo com `bimestre` | o mesmo com `periodo` |
| nomes de teste (`TestFechamentoBimestre…`) | com `Periodo`. **O identificador CT no nome continua igual** |

### API (JSON e parâmetros)

| Hoje | Passa a |
| --- | --- |
| campos `bimestreId`, `bimestreNumero`, `bimestre`, `bimestres` | `periodoId`, `periodoNumero`, `periodo`, `periodos` |
| parâmetros de consulta `bimestreId`, `bimestre` | `periodoId`, `periodo` |
| rota `GET /painel/bimestres` | `GET /painel/periodos` |
| códigos de erro `BIMESTRE_FECHADO`, `BIMESTRE_JA_FECHADO`, `BIMESTRE_NAO_ENCONTRADO`, `ANALISE_BIMESTRE_INVALIDO`, `BIMESTRES_INVALIDOS`, `DIAS_FORA_DOS_BIMESTRES`, `DATA_FORA_DOS_BIMESTRES` | `PERIODO_FECHADO`, `PERIODO_JA_FECHADO`, `PERIODO_NAO_ENCONTRADO`, `ANALISE_PERIODO_INVALIDO`, `PERIODOS_INVALIDOS`, `DIAS_FORA_DOS_PERIODOS`, `DATA_FORA_DOS_PERIODOS`. A **mensagem** de texto não muda |
| campo `bimestreCorrigido` (dia letivo) | `periodoCorrigido` |
| `linkAcao` dos alertas (`bimestre=`) | `periodo=` |
| chaves de campo nos erros de validação (`bimestres.3.diasPrevistos`) | `periodos.3.diasPrevistos` |

Ainda não há cliente externo nem escola usando o sistema, então não há período de compatibilidade: o nome antigo deixa de existir. [api.md](../api.md) e [modelo-de-dados.md](../modelo-de-dados.md) são atualizados na mesma entrega.

### Frontend

| Hoje | Passa a |
| --- | --- |
| tipos e campos em `web/src/api/*.ts` | conforme a API acima |
| parâmetro da URL do seletor de contexto `?bimestre=` | `?periodo=` |
| variáveis, props, hooks, nomes de arquivo e de componente com `bimestre`/`Bimestre` | `periodo`/`Periodo` |
| gancho `useBimestreId` | `usePeriodoId` |
| classes CSS `boletim__th-bimestre`, `quadro__th-bimestre` | `boletim__th-periodo`, `quadro__th-periodo` |
| id do seletor de contexto `<id>-bimestre` | `<id>-periodo` |
| **textos exibidos** | **não mudam** (fora do escopo) |

Os testes que procuram texto exibido continuam iguais. Os que usam nomes de campo ou de parâmetro mudam junto.

### Ferramentas

- `ferramentas/demo`, `ferramentas/telas` e `ferramentas/extrator` seguem o mapa acima.
- No extrator, a chave `bimestre` do `carga.json` passa a `periodo`, e `turma.periodo` passa a `turma.turno` (passo 0).
- O tipo de inconsistência `data_fora_bimestre` passa a `data_fora_periodo`.
- O nome das abas lidas da planilha não muda.

## Ordem de execução

1. Passo 0 (intervalo e turno), com os testes passando.
2. Migração 000014, com `up` e `down` testados no banco de teste.
3. Backend: domínio, repositório, serviço e transporte, com `go vet` e todos os testes Go passando.
4. Frontend: cliente da API, tipos, seletor de contexto e telas, com `tsc`, ESLint e Vitest passando.
5. Ferramentas (demo, telas, extrator).
6. Documentos: api.md, modelo-de-dados.md e a nota nos contratos M1 a M6 ("bimestre" se lê como "período", ADR-0017).
7. Conferência final:
   - a busca por `imestre` em `internal/`, `migracoes/000014*`, `web/src/` e `ferramentas/` só encontra texto exibido, migrações antigas e nomes de aba;
   - as capturas de M2, M3 e M5 iguais às anteriores.

## Riscos

| Risco | Cuidado |
| --- | --- |
| Uma troca automática pegar texto exibido | Trocar por identificador, não por busca cega. Revisar o diff de `.tsx` procurando mudanças entre aspas e em JSX |
| Nome de restrição gerado diferente do esperado | Ler os nomes reais no banco antes de escrever a migração |
| Teste que monta JSON à mão com `bimestreId` | A busca final por `imestre` nos testes pega o caso |
| Conflito com trabalho em andamento | O M7 começa num branch próprio, com a árvore limpa |

## Situação: implementado em 2026-11-13

- Migração `000014_bimestre_para_periodo` com `up` e `down` testados (`TestMigracao14Reversivel`, `TestEsquemaSemBimestre`).
- Testes ao final: **Go 159 testes de nível superior (326 contando subtestes), 0 falhas, 0 ignorados**, com `ALCANCE_BANCO_TESTE_URL` definida; **Vitest 284 testes em 29 arquivos**. `tsc`, ESLint e `go vet` limpos. A linha de base era 272 testes Go e 284 Vitest (o Go foi contado de outra forma e não é comparável um a um).
- Capturas regeneradas (m1, m2, m3, m3b, m5, painel): calendário, avaliação, quadro de médias e grades saíram idênticos byte a byte. As diferenças restantes vêm de datas relativas à execução e de carimbos de hora. Três falhas da ferramenta de telas **já existiam antes do M7** e não têm relação com ele: seletores `#pp-turma`/`#pp-periodo` do painel de performance que não existem no código, tabpanel "Cobertura" (o rótulo real é "Cobertura por disciplina") e capturas 03 e 04 do M3 idênticas. Ficam registradas para correção à parte.

## Defeitos anteriores encontrados durante o M7 (fora do escopo, a corrigir à parte)

Nenhum deles foi introduzido pelo M7, que não muda comportamento. Todos já existiam na base.

| Defeito | Onde | Efeito | Quando corrigir |
| --- | --- | --- | --- |
| O link do alerta "objetivo crítico" leva o UUID do período, mas o seletor só aceita o número de 1 a 4 | `internal/servico/analise/analise.go` (`linkAcao`), `web/src/componentes/contexto/selecao.ts` (`lerPeriodo`) | O alerta abre a avaliação sem o período escolhido. O dado de teste usa `periodo=1` e esconde o problema | Junto com a etapa 1 do [plano de lacunas](../../produto/lacunas-landing-page.md) (correções nos alertas) |
| A conferência do extrator junta `periodo` por `ano_letivo_id = turma_id` | `ferramentas/extrator/conferir.go` (`buscarTurmaDisciplinaEPeriodo`) | A primeira consulta nunca casa; o caminho alternativo cobre | M6 (H-602/H-603) |
| A ferramenta de telas procura `#pp-turma` e `#pp-periodo` na tela de Performance, que não existem; procura a aba "Cobertura", que se chama "Cobertura por disciplina"; m3/03 e m3/04 saem idênticas; e apaga a imagem antes de falhar | `ferramentas/telas/telas.mjs`, `capturar.mjs` | Capturas da Performance e da G6 não se renovam | Junto com as pendências de [ferramenta-de-telas.md](../../engenharia/ferramenta-de-telas.md) |
| `api.md` não documenta as rotas `/painel/*` da Performance | `docs/arquitetura/api.md` | Documentação incompleta | Próxima entrega que tocar o painel |
