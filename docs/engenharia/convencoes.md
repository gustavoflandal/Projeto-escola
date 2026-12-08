# Convenções de engenharia

## Idioma

- **Domínio em português:** entidades, tabelas, colunas, tipos de domínio, rotas, campos JSON, mensagens e documentação. Ex.: `ObjetivoTurma`, `objetivo_turma`, `/dias-letivos`, `alunoId`.
- **Infraestrutura no idioma da biblioteca:** `ctx`, `err`, `http.Handler`, `useState`. Não traduza o que vem do ecossistema.
- Acentos **nunca** em identificadores de código, só em texto: `avaliacao`, `NaoAtingido`, mas "Avaliação" na interface.
- Siglas de estado ficam como na especificação: `A`, `NA`, `NAV`, `P`, `F`, `FJ`.

## Go (backend)

| Tema | Regra |
| --- | --- |
| Formatação | `gofmt` + `goimports`; `golangci-lint` na CI |
| Pacotes | Nomes curtos, minúsculos, em português: `servico/chamada`, `repositorio`, `calculo` |
| Erros de domínio | Declarados em `internal/dominio` (`ErrNaoEncontrado`, `ErrProibido`, `ErrConflito`, `ErrRegraViolada`) e mapeados para HTTP **somente** no transporte |
| Contexto | `context.Context` como primeiro parâmetro de toda função com I/O |
| Transações | Abertas no serviço; o repositório recebe a transação (`pgx.Tx`) por parâmetro ou por interface |
| SQL | Em constantes ou arquivos `.sql`; parâmetros `$1, $2…`; **nunca** `fmt.Sprintf` com valor de usuário |
| Decimal | Nota tratada como razão exata ou `decimal`. Proibido comparar `float64` de nota |
| Tempo | Injetar um relógio (`func() time.Time`) onde a regra depende de "hoje" (pendências, alertas) |
| Testes | Em tabela, com nome do caso iniciando pelo ID (`CT-05 ...`) |

## TypeScript / React (frontend)

| Tema | Regra |
| --- | --- |
| Estrito | `strict: true`; sem `any` implícito |
| Lint | ESLint + Prettier; `tsc --noEmit` na CI |
| Componentes | `PascalCase` em português: `GradeAvaliacao`, `CelulaEstado`, `SeletorContexto` |
| Páginas | `web/src/paginas/<modulo>/`; uma pasta por módulo do mapa de telas |
| Estilo | CSS com variáveis de `tokens.css`; CSS Modules ou arquivos por componente; nada de cor solta |
| Estado de servidor | Biblioteca de cache de consulta (ex.: TanStack Query) com atualização otimista nas grades |
| Nota | O frontend **não calcula** nota; exibe o que a API devolve |
| Acessibilidade | Rótulo em todo controle; `aria-label` com o estado por extenso nas células |

## SQL e migrações

- `golang-migrate`, arquivos `migracoes/NNNNNN_descricao.up.sql` e `.down.sql` (numeração sequencial de 6 dígitos).
- Uma migração = uma mudança coesa. Nunca edite uma migração já aplicada em homologação: crie outra.
- Toda FK com índice. Toda unicidade da RN-10 como restrição de banco.
- Ver a skill `nova-migracao-sql`.

## Git

### Branches
- `main`: sempre implantável.
- `feat/<id>-descricao-curta` (ex.: `feat/H-201-chamada-do-dia`), `fix/…`, `docs/…`, `chore/…`.

### Commits: Conventional Commits, em português
```
<tipo>(<escopo>): <descrição no imperativo, minúscula, sem ponto>

[corpo opcional: o porquê]

Refs: RF-CHA-02, H-201
```
Tipos: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `chore`, `ci`, `build`.
Escopos: `chamada`, `avaliacao`, `objetivos`, `calculo`, `boletim`, `anexos`, `auth`, `calendario`, `turmas`, `admin`, `migracao`, `web`, `infra`, `docs`.

Exemplo: `feat(chamada): marca todos presentes em um toque`

### Pull requests
- Título no formato do commit.
- A descrição cita requisitos e histórias, os CTs cobertos e capturas de tela (tablet) quando houver interface.
- Checklist da [definição de pronto](../qualidade/definicao-de-pronto.md).
- Revisão com a skill `revisao-pr`.

## Dados sensíveis

- Nada de dados reais de alunos em código, fixtures, logs, issues ou PRs. Use A01…A12.
- `.env` nunca é versionado; `.env.exemplo` sim.
