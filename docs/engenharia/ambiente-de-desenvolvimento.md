# Ambiente de desenvolvimento

> Atualizado no marco M0 (2026-10-26) com os comandos reais.

## Pré-requisitos

| Ferramenta | Versão | Observação |
| --- | --- | --- |
| Go | **1.25** (fixado em `go.mod`) | Use `GOTOOLCHAIN=local` (os scripts já definem) para não baixar outro toolchain |
| Node.js | 22 LTS | npm 11 |
| Docker + Compose | recente | PostgreSQL 16 e Mailpit |
| Git | recente | — |
| PowerShell 7 (`pwsh`) | — | Windows sem `make` usa `scripts/tarefas.ps1` |

Não é preciso instalar a CLI do `golang-migrate`: as migrações vêm embutidas no binário (`servidor migrar`).

## Repositório

`http://localhost:3000/Gustavo/Projeto-Escola-Alcance.git` (Gitea 1.27), branch principal `main` (D-14). Até 2026-11-19 o repositório se chamava `Projeto-escola`. O módulo financeiro fica **neste** repositório, em `docs/projeto-financeiro/` ([ADR-0027](../arquitetura/adr/0027-financeiro-modulo-do-alcance.md)); até 2026-11-25 tinha repositório próprio, `Projeto-Escola-Lastro` (ADR-0021, substituída).

**Credenciais do Git:** usuário `gustavo`, guardado no **Gerenciador de Credenciais do Windows** (Git Credential Manager, `credential.helper=manager`), com uso autorizado pelo responsável em 2026-10-26. A senha **nunca** é escrita em arquivo do repositório, documento, commit ou log. Para trocá-la, edite a entrada `git:http://localhost:3000` no Gerenciador de Credenciais ou rode `git credential reject` e faça um novo `git push`.

## Portas

Escolhidas para não colidir com outros projetos desta máquina (5432, 8080 e 5173 já estão em uso).

| Serviço | Porta | Endereço |
| --- | --- | --- |
| PostgreSQL 16 (Docker, só `127.0.0.1`) | 5450 | banco de trabalho `alcance_demo`; `alcance_teste` (testes) e `alcance_equiv_demo` (equivalência) |
| API Go | 8090 | `http://localhost:8090/api/v1`, saúde em `/saude` |
| Frontend Vite | 5180 | `http://localhost:5180`, com proxy de `/api` para 8090 |
| Mailpit SMTP | 1030 | recebe os e-mails do sistema |
| Mailpit interface | 8030 | `http://localhost:8030`, para ler os e-mails enviados |

**Bancos** ([D-91](../produto/decisoes-pendentes.md#d-91--um-só-banco-de-trabalho-e-seed-de-volume-)):
- **`alcance_demo`** é o único banco de trabalho: desenvolvimento, demonstração e capturas. Os dados são fictícios, e as capturas o apagam e recriam sem backup.
- **`alcance_teste`** recebe um esquema novo por teste, descartado no fim.
- **`alcance_equiv_demo`** guarda a base da equivalência e nunca é recriado.
- O banco `alcance` é só o padrão do contêiner e fica vazio.

O PostgreSQL sobe com `max_locks_per_transaction=256` (`docker-compose.yml`). Com o padrão (64), a tabela de travas esgota (`SQLSTATE 53200`) quando vários pacotes de teste migram esquemas ao mesmo tempo. Depois de mudar o `docker-compose.yml`, recrie o contêiner com `docker compose up -d --wait db`; os dados ficam no volume.

## Primeira execução

```bash
git clone http://localhost:3000/Gustavo/Projeto-Escola-Alcance.git && cd Projeto-Escola-Alcance
cp .env.exemplo .env
docker compose up -d --wait                         # PostgreSQL + Mailpit
cd web && npm ci && cd ..
go run ./cmd/servidor criar-admin "Seu Nome" voce@escola.br   # imprime a senha temporária
```

Depois, em dois terminais: `go run ./cmd/servidor` (API) e `cd web && npm run dev` (frontend). Acesse `http://localhost:5180`, entre com a senha temporária e troque-a. Para conferir o e-mail de recuperação, abra o Mailpit em `http://localhost:8030`.

## Tarefas

| Makefile | Windows (`pwsh scripts/tarefas.ps1 …`) | Faz |
| --- | --- | --- |
| `make db` | `db` | Sobe PostgreSQL e Mailpit e espera ficarem saudáveis |
| `make backend` | `backend` | Roda a API (aplica as migrações ao iniciar) |
| `make web` | `web` | Roda o Vite |
| `make test-go` | `test-go` | Testes Go com PostgreSQL real (`alcance_teste`), com cobertura |
| `make test-web` | `test-web` | Testes do frontend (Vitest) |
| `make test` | `test` | Os dois |
| `make lint` | `lint` | `gofmt`, `go vet`, ESLint e `tsc --noEmit` |
| `make migrate-up` / `migrate-down` | `migrate-up` / `migrate-down` | Aplica ou desfaz uma migração |
| `make admin NOME=… EMAIL=…` | `admin "Nome" email` | Cria administrador com senha temporária |
| `make build` | `build` | Compila frontend e binário |
| `make docker` | `docker` | Gera a imagem de produção `alcance:dev` |

Os pacotes Go são sempre listados como `./cmd/... ./internal/... ./migracoes/...`, porque `./...` varreria `web/node_modules`.

## Comandos do binário

```
servidor                         inicia a API (e o frontend, se ALCANCE_WEB_DIR estiver definido)
servidor migrar [up|down]        aplica todas ou desfaz uma migração
servidor criar-admin NOME EMAIL  cria administrador com senha temporária e troca obrigatória
servidor auditoria-verificar [--cadeia permanente|acesso] [--json]
                                 verifica a trilha de auditoria (saída 0 íntegra, 1 quebrada, 2 erro)
```

## Variáveis de ambiente

O binário lê `.env` (se existir) sem sobrescrever variáveis já definidas. O modelo é o `.env.exemplo`.

| Variável | Padrão | Uso |
| --- | --- | --- |
| `ALCANCE_AMBIENTE` | `desenvolvimento` | `desenvolvimento`, `homologacao` ou `producao`; fora do desenvolvimento exige cookie seguro e URL pública `https://` |
| `ALCANCE_PORTA` | `8090` | Porta HTTP |
| `ALCANCE_BANCO_URL` | — (obrigatória) | Conexão PostgreSQL |
| `ALCANCE_BANCO_TESTE_URL` | — | Banco dos testes de integração; sem ela, esses testes são ignorados |
| `ALCANCE_EXIGIR_BANCO_TESTE` | — | `1` faz os testes falharem (em vez de ignorar) sem banco; usado na CI |
| `ALCANCE_URL_PUBLICA` | `http://localhost:5180` | Base dos links enviados por e-mail; obrigatória com `https://` fora do desenvolvimento |
| `ALCANCE_COOKIE_SEGURO` | `false` (dev) / `true` (demais) | Atributo `Secure` do cookie e HSTS |
| `ALCANCE_PROXIES_CONFIAVEIS` | vazio | Faixas CIDR do proxy reverso, separadas por vírgula; só delas o `X-Forwarded-For` é aceito. Vazio = IP da conexão (ADR-0010) |
| `ALCANCE_AUDITORIA_SEGREDO` | vazio (dev usa um segredo público de teste, com aviso no log) | Segredo HMAC da trilha de auditoria (ADR-0018): base64 de pelo menos 32 bytes (`openssl rand -base64 32`). **Obrigatório fora do desenvolvimento**; o servidor recusa iniciar sem ele, com ele curto, ou com um segredo diferente do que selou a trilha. Guarde junto do backup |
| `ALCANCE_WEB_DIR` | vazio | Diretório do frontend compilado servido pelo binário |
| `ALCANCE_SMTP_HOST`, `_PORTA`, `_USUARIO`, `_SENHA`, `_REMETENTE` | `localhost`, `1030` | SMTP genérico (D-17); envio assíncrono; fora de localhost exige STARTTLS |

## Banco de demonstração e capturas de tela

- `go run ./ferramentas/demo` (com `ALCANCE_BANCO_URL` apontando para `alcance_demo`) recria o banco de demonstração com dados **fictícios**: escola, ano de 2026, turmas 4ºB e 5ºA (com regente) e 7ºA (por disciplina, ADR-0014), alunos inventados (12 no 4ºB, 28 no 7ºA), responsáveis, o calendário do 1º bimestre, a grade horária do 7ºA, chamadas e conteúdos fictícios até 13/3/2026 (com pendências de propósito) e 28 contas, para a lista de usuários passar de uma página. A ferramenta só aceita bancos cujo nome termina em `_demo` (conferido pelo pgx e pelo `current_database()`) e nunca roda em produção.
- **8ºA (M9a):** turma de 2026 por disciplina, com 10 alunos inventados, para a avaliação por prova: Matemática por notas nos quatro bimestres (1º ao 3º fechados, 4º aberto, com ausência que vale zero e que fica fora, dispensa, aluno pendente e um instrumento ainda sem nota), Língua Portuguesa por objetivos no 1º e por notas depois, Ciências mista 0,4 / 0,6 no 3º e 4º (um aluno sem objetivo avaliado: composição reduzida), História e Geografia por objetivos, e Arte, Educação Física e Língua Inglesa sem lançamento (a modalidade ainda pode mudar). No 6ºC de 2027, o 3º período de Língua Portuguesa é por notas (faixa da tabela). Tudo é gravado pelos serviços, nunca como nota digitada. **A semeadura de prova roda só quando `current_database()` é exatamente `alcance_demo`**: em `alcance_equiv_demo` ou outro `*_demo` ela é pulada com aviso (`TestDemoNotasSoNoAlcanceDemo`).
- **Seed de volume (D-91)**, em `ferramentas/demo/volume.go`: uma escola média no mesmo `alcance_demo`, junto com a demonstração acima, para ver grades e listas cheias e medir o desempenho (RNF-01 e RNF-05). **Roda só quando `current_database()` é exatamente `alcance_demo`** (como a semeadura de prova): em `alcance_equiv_demo` ou outro `*_demo` é pulado com aviso (`TestDemoVolumeSoNoAlcanceDemo`). Dados fictícios e reprodutíveis (gerador com semente fixa, 20261027). O que cria, no ano letivo de 2026 (modelo Brasil, 4 bimestres), tudo pelos serviços:
  - **Turmas:** 1º ao 9º ano, duas por série (**18 turmas**), com os nomes `1ºD`, `1ºE`, ..., `9ºD`, `9ºE`. A demonstração só usa as letras A, B e C (4ºB, 5ºA, 7ºA, 8ºA; 2ºC e 6ºC de 2027), então o catálogo de capturas, que localiza as turmas por nome, não muda. Série estruturada preenchida; turno da manhã na letra D e da tarde na E.
  - **Organização:** 1º ao 5º ano com regente (uma por turma); 6º ao 9º ano por disciplina (ADR-0014), como o 7ºA.
  - **Alunos:** 28 por turma (**504**), nomes inventados e distintos, nascidos conforme a série; cerca de 70% com responsável principal (telefone; e-mail em 40% deles).
  - **Professores:** 26 contas `professor01@demo.alcance` a `professor26@demo.alcance` (senha `Demonstracao-2026`): 10 regentes e, para cada uma das 8 disciplinas, um professor por letra (as turmas D de um lado, as E do outro). Nos anos iniciais, Inglês e Educação Física têm o professor no vínculo, mas quem lança é a administração (na turma com regente só o regente e a administração lançam, ADR-0015), como no 4ºB.
  - **Calendário:** dias úteis dos quatro períodos, com o Carnaval não letivo. Nos anos finais, grade horária de cinco aulas por dia (a das turmas E tem a ordem invertida).
  - **Chamada e conteúdo, de 9/2 a 24/10/2026** (a data fixa da demonstração é 27/10/2026): anos iniciais, uma aula por dia lançada pelo regente, com a disciplina do dia em rodízio; anos finais, as aulas de Matemática e de Língua Portuguesa, lançadas pelos professores delas (as demais disciplinas ficam sem chamada, como no 7ºA). Faltas: em cada turma, 23 alunos com 1% a 6% de faltas, 3 com 12% a 18% e 2 em risco de reprovação por frequência (28% a 36%); 15% das faltas são justificadas.
  - **Objetivos e avaliação:** quatro objetivos por disciplina e período. A chance de NA depende da habilidade sorteada do aluno e da disciplina (Matemática e Geografia mais difíceis; Arte e Educação Física mais leves). Períodos 1 a 3: só A e NA, e **fechados**. 4º período: **aberto**, com cerca de 4% de NAV e o último objetivo ainda sem avaliação para parte da turma.
  - **Avaliação por prova:** nas oito turmas dos anos finais, Matemática e Língua Portuguesa por notas nos quatro períodos (três instrumentos por período, pesos 2, 1 e 3; o último vale zero para quem falta; ausência e dispensa raras), períodos 1 a 3 fechados e o 4º aberto, com o último instrumento ainda sem nota. A nota nunca é gravada: só os lançamentos.
  - **Tempo e tamanho (medidos em 2026-11-19, máquina de desenvolvimento, PostgreSQL em contêiner local):** o seed leva cerca de **2 min 10 s** (23 s para turmas, alunos e calendário, em sequência; 1 min 50 s para o ano inteiro, com 12 trabalhadores, um por turma). A chamada é gravada uma vez por aula (130 mil marcações) e as avaliações em lote por disciplina e período. O volume gera cerca de 212 mil registros de auditoria; o selador roda junto com o seed (como na aplicação), e o `go run ./ferramentas/demo` completo, com a demonstração anterior (cerca de 1 min 40 s), leva cerca de **8,5 min** (sem selar em paralelo foram 11,5 min). O banco fica com **273 MB**: 24 turmas, 566 alunos, 5.109 aulas, 140 mil marcações de chamada, 58 mil avaliações por objetivo, 5 mil notas lançadas e 12,5 mil notas fechadas. `npm run capturar -- --todos` completo: 16,5 min (inclui recriar o banco).
  - **Tempos de leitura pela API (turma cheia, 28 alunos; mediana e máximo das 18 turmas, uma requisição por vez, localhost):** quadro de médias 77 ms (máx. 84 ms); alertas 60 ms; grade mensal da chamada 28 ms; conteúdo de um período 15 ms; lista de alunos 10 ms; grade de avaliação por objetivos (384 consultas) 35 ms (máx. 59 ms); grade de notas (48 consultas) 30 ms (máx. 39 ms). O RNF-01 pede 60 objetivos × 30 alunos em até 1,5 s: o seed tem 4 objetivos por disciplina e período, então a folga é grande, mas o caso de 60 objetivos não foi medido aqui.
- Contas de demonstração, com a senha `Demonstracao-2026`: `admin@demo.alcance`, `coordenacao@demo.alcance`, `helena@demo.alcance` (regente do 4ºB), `rafael@demo.alcance` (Língua Inglesa) `laura@demo.alcance` (Matemática no 7ºA) e `beatriz@demo.alcance` (regente do 2ºC e do 6ºC de 2027, anos do M8 com escala 1–10, tabela de faixas, conceito e ajuste da nota final; o ano de 2028 fica livre, sem avaliação).
- `cd web && npm run build && cd ../ferramentas/telas && npm install && npm run capturar -- m1` recria o banco de demonstração, sobe o servidor na porta 8091 e fotografa as telas do catálogo `ferramentas/telas/telas.mjs` com o Microsoft Edge instalado. As imagens vão para `docs/telas/<marco>/`, com um `README.md` gerado.

## Testes de integração

Cada teste cria um **esquema PostgreSQL próprio** no banco `alcance_teste`, aplica as migrações do zero e o remove ao final (`internal/testebanco`). Por isso os pacotes podem rodar em paralelo e as migrações são exercitadas a cada execução.

## CI

`.gitea/workflows/ci.yml` roda no Gitea Actions: formatação, `go vet` e testes Go com PostgreSQL de serviço, e lint, typecheck, testes e build do frontend.

## Imagem de produção

`Dockerfile` em três estágios (Node → Go → distroless sem shell, usuário sem privilégios). A imagem define `ALCANCE_AMBIENTE=producao` e cookie seguro, e serve o frontend de `/app/web`. `ALCANCE_URL_PUBLICA` e `ALCANCE_PROXIES_CONFIAVEIS` não têm padrão e são definidas por implantação. O `docker compose` de produção, com proxy reverso e TLS, fica para o M6 (D-13).

### Segredo da auditoria na homologação e na produção (ADR-0018)

- **Homologação e produção sempre com segredo real**, desde o primeiro dia: `ALCANCE_AMBIENTE=homologacao` (ou `producao`) com `ALCANCE_AUDITORIA_SEGREDO` gerado por `openssl rand -base64 32`. O servidor recusa iniciar sem ele, com um valor curto, ou com o **segredo público de desenvolvimento** (mesmo informado em base64). O extrator (`extrator carregar`) lê as mesmas variáveis e recusa gravar sem segredo fora do desenvolvimento.
- **Guarde o segredo junto do backup.** Sem ele, os registros antigos deixam de ser verificáveis, e o servidor recusa iniciar com um segredo diferente do que selou a trilha ("o segredo da auditoria não é o mesmo que selou a trilha; restaure o segredo correto").
- **Banco que já foi selado com o segredo de desenvolvimento** (por exemplo, uma homologação criada antes desta regra): a trilha selada com o segredo público não tem valor de prova e não pode ser reassinada com o segredo real. Os caminhos possíveis são (1) recriar o banco de homologação (recomendado, pois ele não tem dados oficiais), ou (2) manter o segredo de desenvolvimento só em `ALCANCE_AMBIENTE=desenvolvimento`. Um subcomando de migração de segredo (re-selagem com registro de corte) **não existe** e fica como pendência.
- Compose de produção: `stop_grace_period: 30s`. A parada ordenada leva até 25 s (HTTP 12 s, fila de auditoria e selagem), e o padrão de 10 s do Docker mataria o processo antes de a fila ser gravada.
