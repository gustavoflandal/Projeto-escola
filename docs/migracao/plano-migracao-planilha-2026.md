# Plano de migração — planilha 4ºB 2026

> Derivado de: Especificação do Alcance, seção "Migração" e casos CT-40 a CT-44. Responsável: agente `migracao-planilha`.
> **A professora precisa encontrar a turma inteira no primeiro acesso.** A migração é a carga inicial, não um extra.

## Origem

Arquivo: `docs/projeto-alcance/CHAMADA 4ºB -  2026.xlsx` (atenção: dois espaços antes de "2026"). Contém **dados reais de menores** e não entra no Git.

Abas encontradas: `Calendário 2026`, `Cronograma`, `INSTRUÇÕES`, `Chamada`, `Dias letivos`, `Conteúdo Diário`, `1ºBim`, `2ºBim`, `3ºBim`, `4ºBim`, `Médias 2026`, `Boletim`, `Parâmetros`.

## Mapeamento

| Origem | Volume | Destino |
| --- | --- | --- |
| `Chamada`, coluna de nomes | 12 alunos com número | `aluno` |
| `Dias letivos` | 202 datas em três blocos (seriais Excel) | `dia_letivo` (bimestre derivado pelo intervalo) |
| `Chamada`, grade | `P` / `F` por aluno e data | `chamada` |
| `1ºBim`…`4ºBim` | ≈ 800 objetivos em 24 blocos (6 disciplinas × 4 bimestres) | `objetivo_catalogo` + `objetivo_turma` |
| Grades dos blocos | `A` / `NA` | `avaliacao` |
| `Conteúdo Diário` | 4 blocos de data e conteúdo | `conteudo_diario` |
| `Calendário 2026`, `Cronograma` | 2 imagens | `anexo` da turma (categorias `calendario` e `cronograma`) |
| `Parâmetros` | Legenda `A` / `NA` | Nada (enumeração fixa) |
| `Médias 2026` | Notas (quebradas) e faltas | **Não migra.** Só as **faltas** servem de gabarito; as notas em cache estão corrompidas ([análise](analise-planilha-2026.md#1-a-aba-médias-2026-não-serve-de-gabarito)) |
| `Boletim` | Valores calculados | Não migra |
| Linhas `% Atingido` dos blocos | Nota por aluno, disciplina e bimestre | Não migra; é o **gabarito das notas** |
| `INSTRUÇÕES` | Texto | Nada (vira ajuda contextual) |

Cada bloco de bimestre tem: disciplina, cabeçalho do professor, lista de objetivos (com `Ref.` opcional → `objetivo_turma.referencia`), grade `A`/`NA` e linha de "% atingido". O 2º bimestre não tem bloco de História, e alguns blocos repetem a linha de nomes no meio da lista; o extrator deve ignorá-la. Detalhes em [analise-planilha-2026.md](analise-planilha-2026.md).

A planilha não tem dados de responsáveis (D-07); eles são cadastrados pela regente depois da carga.

Dias letivos sem chamada lançada recebem `sem_registro_historico = true` (D-18).

Língua Inglesa e Educação Física aparecem no boletim mas não têm objetivos. Elas entram como `turma_disciplina` sem objetivos, com professor a definir.

## Conversões

### Datas
Serial do Excel (época 1900): `data = 1899-12-30 + n dias`.

| Serial | Esperado |
| --- | --- |
| 46063 | 2026-02-10 |
| 46161 | 2026-05-19 |
| 46366 | 2026-12-10 |

### Marcações
| Origem | Destino |
| --- | --- |
| `P` | `chamada.estado = P` |
| `F` | `chamada.estado = F` (sem justificativa na origem) |
| Vazia em dia letivo | Nenhum registro (fica como chamada pendente) |
| `A` | `avaliacao.estado = A` |
| `NA` | `avaliacao.estado = NA` |
| Vazia em bloco com objetivos | `avaliacao.estado = NAV`. Com o critério padrão `cadastrados` (ADR-0009), conta no denominador como na planilha |
| Qualquer outro valor | Vai para o relatório de inconsistências; **nunca** é adivinhado |

Normalize antes de comparar: retire espaços e use maiúsculas (`" a "` → `A`). Registre cada normalização no relatório.

## Ferramenta

CLI em Go: `ferramentas/extrator`.

```
extrator ler      --planilha <xlsx> --saida carga.json --relatorio inconsistencias.md
extrator anonimizar --entrada carga.json --saida carga-anon.json     # para testes e homologação
extrator carregar --entrada carga.json --banco <dsn>                  # transação única
extrator conferir --entrada carga.json --banco <dsn> --relatorio conferencia.md
```

- `ler` não toca o banco. Gera um JSON intermediário versionável (sem dados reais no Git) e o relatório de inconsistências: células ambíguas, alunos sem marcação, objetivos duplicados, datas fora de bimestre.
- `carregar` roda em **uma transação**: ou carrega tudo, ou nada. Ele usa o mesmo serviço de domínio da aplicação sempre que possível (validações e auditoria com o usuário "migração").
- `conferir` compara as notas calculadas **pelo serviço `calculo`** com os valores das abas `Médias 2026` e de bimestre.

## Procedimento

1. `extrator ler` sobre o arquivo original → JSON + relatório de inconsistências.
2. Revisar o relatório **com a professora** (células ambíguas, D-02, objetivos duplicados).
3. `carregar` em homologação.
4. `conferir`: as notas do 1º e do 3º bimestre, aluno por aluno e disciplina por disciplina, com a escola no critério `cadastrados`. **Qualquer divergência não prevista na análise bloqueia a migração.**
5. Carregar em produção. A planilha fica preservada como arquivo morto.
6. Operar em paralelo por um bimestre, com a planilha como conferência.

## Critério de aceite

Revisado com base na [análise da planilha](analise-planilha-2026.md#7-critério-de-aceite-revisado):

- **144 notas** (1º e 3º bimestres): **119 iguais** ao "% Atingido" até a primeira casa decimal; **25 como "—"** (História e Ciências do 1º bimestre, sem nenhuma marcação, e A10 em Matemática no 1º bimestre). CT-41 e CT-42.
- Faltas por aluno e bimestre iguais à planilha; os totais anuais são `5, 5, 3, 16, 3, 9, 0, 2, 7, 5, 5, 1` (D-09 resolvida). CT-43.
- Contagem de objetivos por bloco igual à da planilha (23 blocos). CT-44.
- Dias letivos sem chamada em 2026: tratamento em D-18.

## Conferência de referência (RN-03)

Aluno A01, 1º bimestre, todos os objetivos avaliados (os dois critérios coincidem):

| Disciplina | Objetivos | Atingidos | Planilha | Sistema (1 casa) |
| --- | --- | --- | --- | --- |
| Língua Portuguesa | 33 | 18 | 5,4545 | 5,5 |
| Matemática | 19 | 14 | 7,3684 | 7,4 |
| Geografia | 25 | 19 | 7,6000 | 7,6 |
| Arte | 10 | 8 | 8,0000 | 8,0 |

Use esses valores como primeiro teste de fumaça do `conferir`.
