# CLAUDE.md — Projeto Alcance

Guia de trabalho para o Claude Code neste repositório. Leia inteiro antes de qualquer tarefa.

## O que é o projeto

**Alcance** é um sistema web de registro pedagógico por objetivos de aprendizagem. Ele substitui a planilha `CHAMADA 4ºB - 2026.xlsx`: chamada, conteúdo diário, avaliação por objetivo (`A`/`NA`/`NAV`), anexos de evidência, médias, boletim e análise pedagógica.

O **módulo financeiro** (contratos, parcelas, cobrança, inadimplência) é um **módulo do Alcance**: mesmo repositório, banco, binário e implantação, ligado por escola e desligado por padrão ([ADR-0027](docs/arquitetura/adr/0027-financeiro-modulo-do-alcance.md), que substituiu a ADR-0007 e a ADR-0021). No código, o pacote é `financeiro`. Previsto para depois da Fase 1 do Alcance; **nenhuma linha de código existe ainda**. Não escreva código do financeiro sem pedido explícito. O nome "Lastro", do tempo em que era produto separado, está descontinuado.

Estado atual: marcos **M0 (Fundação)**, **M1 (Estrutura escolar)**, **M2 (Chamada e conteúdo diário)**, **M3 (Objetivos e avaliação)**, **M4 (Anexos pedagógicos)**, **M5 (Médias, boletim e análise mínima)**, **M3b (Contraturno)**, **Ajuda contextual**, **M7 (bimestre → período)**, **M7a (painel de performance sobre o cálculo oficial)**, **M7b (motor de auditoria, ADR-0018)**, **M8 (perfil de avaliação)**, **M8b (frequência por disciplina, ADR-0019)** e **M9a (avaliação por prova: modalidade por período, instrumentos, notas e mista, ADR-0020)** implementados. O M6 H-601 (extrator CLI) também está implementado; faltam H-602/603/604 (homologação com a planilha real), conforme o [backlog](docs/produto/backlog-fase-1.md). Em 2026-11-13 a Fase 1 ganhou o **Mercosul** (Paraguai e Argentina, espanhol) e a **avaliação por prova** ([ADR-0017](docs/arquitetura/adr/0017-perfil-regional-de-avaliacao.md), D-39, D-40): marcos M7 (bimestre → período, já implementado), M8 (perfil de avaliação), M9 (prova), M10 (idioma) e M11 (modelos regionais). Cada marco tem um contrato em `docs/arquitetura/marcos/`, escrito **antes** do código. A Fase 1 (substituir a planilha) deve ficar pronta **o quanto antes**, no máximo até o início do ano letivo de 2027. Desenvolvedor solo (Gustavo) com o Claude; uma instância por escola (ADR-0008); hospedagem a critério de cada escola, com entrega em Docker (D-13). Repositório: `http://localhost:3000/Gustavo/Projeto-Escola-Alcance.git` (branch `main`).

## Fontes da verdade (ordem de autoridade)

1. `docs/projeto-alcance/Especificacao-Sistema-Alcance.md`: especificação canônica do Alcance (RF, RN, modelo, API, testes).
2. `docs/projeto-alcance/projeto-visual/Alcance-Projeto-Visual.md`: marca, tokens, tipografia e estados visuais.
3. `docs/arquitetura/adr/`: decisões registradas, que **prevalecem** sobre a especificação quando a contradizem.
4. Demais documentos em `docs/`: derivados das fontes acima.

A especificação do módulo financeiro fica em `docs/projeto-financeiro/01-especificacao/especificacao-modulo-financeiro.md` (ADR-0027). Ao citá-la fora da pasta, use o prefixo `Fin:` (`Fin:RF-02`, `Fin:CF-50`), porque os identificadores colidem com os do Alcance.

`docs/projeto-alcance/Sistema de Registro Pedagógico — Especificação Completa.md` é uma **versão anterior** e está superada, porque não tem a seção "Modalidades de avaliação". Não a use como referência.

Sempre cite o identificador ao implementar ou discutir um requisito: `RF-CHA-02`, `RN-04`, `CT-05`, `RNF-11`. O índice completo da documentação está em [docs/README.md](docs/README.md).

## A documentação é o pilar mestre

Determinação do responsável pelo projeto: **tudo é documentado, de forma clara, dentro de `docs/`, organizado em subpastas.** As regras de organização estão em [docs/README.md](docs/README.md#regras-da-documentação).

- **Nenhuma decisão existe só na conversa.** Resposta do usuário vai para `docs/produto/decisoes-pendentes.md`, e a entrevista ou reunião que a originou vai para `docs/produto/entrevistas/AAAA-MM-DD-assunto.md`.
- **Decisão estrutural** vira ADR em `docs/arquitetura/adr/`.
- **Investigação ou análise** (planilha, desempenho, incidente) vira documento na subpasta do tema (ex.: `docs/migracao/analise-planilha-2026.md`).
- **Mudança de comportamento** atualiza, na mesma entrega, os documentos afetados (modelo de dados, API, regras, testes, rastreabilidade).
- Uma tarefa **não está pronta** enquanto a documentação dela não estiver atualizada.
- Não crie documentos soltos na raiz nem fora de `docs/`, exceto `README.md` e `CLAUDE.md`.

## Regras inegociáveis

Violar qualquer uma delas é defeito, mesmo que o código "funcione".

1. **A nota é derivada, nunca digitada nem persistida.** Ela vem da contagem de objetivos (RN-02) ou dos instrumentos (RN-11/12). As únicas exceções são a nota congelada no fechamento do período (RN-05), o valor impresso no PDF e o **ajuste da nota final pelo professor**, quando o perfil o permite (D-43, ADR-0017 item 5b). Esse ajuste exige justificativa, entra na auditoria e nunca apaga a nota calculada.
2. **O cálculo vive em um único lugar**, a camada de serviço. Tela, boletim, quadro de médias e relatórios consomem o mesmo cálculo. Nunca reimplemente fórmula no frontend nem em SQL de relatório.
3. **Critérios de cálculo vêm do perfil de avaliação do ano letivo** (ADR-0009, ADR-0017): escala, conversão (proporcional ou tabela de faixas), períodos, média final e recuperação. O cálculo tem duas etapas: percentual de êxito e depois nota na escala. O modelo Brasil reproduz o comportamento atual sem alterar nenhum CT. O denominador é `cadastrados` (padrão, igual à planilha) ou `avaliados`; a média anual parte da nota `exata` (padrão) ou da `arredondada`. Nunca deixe um critério fixo no código. O estado `NAV` existe nos dois critérios. **Nenhum objetivo avaliado resulta em nota nula**, e o boletim exibe "—", nunca zero.
4. **Arredondamento:** casas decimais do perfil (uma no modelo Brasil), meia unidade para cima (7,3684 → 7,4; 18/33 → 5,5). Use decimal exato, nunca `float` em comparação de nota.
5. **Autorização por vínculo** (professor × turma × disciplina) na camada de serviço. Recurso fora do alcance do usuário responde **404**, não 403. O perfil vem da sessão, nunca do cliente.
6. **Desativação lógica.** Aluno, turma ou objetivo com histórico nunca é removido fisicamente. Avaliações se ligam por UUID, nunca por posição.
7. **Auditoria obrigatória** em toda alteração de chamada, avaliação e objetivo: usuário, data, valor anterior e valor novo. A tabela `auditoria` aceita apenas inserção. A partir do M7b, a auditoria é um motor (ADR-0018):
   - a extensão da captura é configurável por tela × ação (acesso, cadastro, alteração, exclusão, impressão, exportação);
   - há um **mínimo obrigatório que nenhuma configuração desliga**: chamada, avaliação, objetivo, fechamento, perfil de avaliação, ajuste de nota, e exportação ou impressão de dados de aluno;
   - todo registro leva identificador do dispositivo e chave de integridade em cadeia (HMAC).

   Toda rota nova entra no catálogo tela/ação.
8. **Consultas parametrizadas sempre.** Nenhum SQL montado por concatenação.
9. **Gravação em lote é transacional:** ou grava tudo, ou nada (CT-35). O `PUT` da chamada do dia é idempotente.
10. **A cor nunca carrega sozinha o significado.** Toda célula traz a letra (`A`, `NA`, `NAV`, `P`, `F`, `FJ`; em espanhol, a letra exibida vem do dicionário, com o mesmo código no banco). Alvo de toque mínimo de 44 × 44 px. `NA` é âmbar, nunca vermelho.
11. **Código, banco e documentação em português do Brasil; interface, mensagens e documentos no idioma da escola** (`pt-BR` ou `es`, ADR-0017). Nenhum texto solto em tela: tudo passa pelo dicionário, e a chave que falta em `es` impede a compilação. Datas e números seguem o local do perfil.
12. **Dados de menores (LGPD).** Nenhum anexo é servido por caminho direto; tudo passa por endpoint autenticado que confere o vínculo. Exportações levam marca de confidencialidade e registro em auditoria.
13. **Módulo financeiro:** dinheiro só em centavos inteiros (`bigint`), nunca ponto flutuante. Nenhum dado financeiro aparece em tela pedagógica, nem para o professor, e nenhuma sanção pedagógica por inadimplência pode existir. Nenhum pacote pedagógico importa pacote financeiro, e nenhum serviço pedagógico consulta o financeiro antes de responder. O perfil de professor não tem rota financeira: é ausência de rota, não permissão negada. Vale desde já, não "quando existir" (ADR-0027).

## Stack (ADR-0001)

| Camada | Escolha |
| --- | --- |
| Banco | PostgreSQL 16 |
| Backend | Go (≥ 1.22) com `chi` e `pgx`; migrações com `golang-migrate` |
| Frontend | React + TypeScript + Vite; CSS com variáveis de tema, sem framework pesado |
| Sessão | Cookie `HttpOnly` + `Secure` + `SameSite=Strict`, token CSRF em escrita |
| PDF | Template HTML renderizado no servidor |
| Implantação | Docker: aplicação + PostgreSQL + proxy reverso com TLS |

## Estrutura planejada

```
/cmd/servidor            binário principal
/internal/dominio        entidades e enumerações (sem dependência de infraestrutura)
/internal/servico        regras RN-01..RN-14, cálculo, autorização por vínculo
/internal/repositorio    acesso ao PostgreSQL (consultas parametrizadas), migração embutida
/internal/transporte/api handlers HTTP, middleware (sessão, CSRF, limite), envelope de erro
/internal/aplicacao      adaptadores que ligam serviços ao repositório (usados pelo binário e pelos testes)
/internal/config         leitura de ALCANCE_* e do .env
/internal/correio        SMTP genérico e envio assíncrono
/internal/testebanco     PostgreSQL de teste: um esquema novo e migrado por teste
/internal/armazenamento  interface de arquivos (local / S3), a partir do M4
/migracoes               SQL versionado (golang-migrate)
/ferramentas/extrator    carga inicial a partir da planilha de 2026 (M6)
/ferramentas/demo        banco de demonstração com dados fictícios (só bancos *_demo)
/ferramentas/telas       capturas de tela automáticas para docs/telas/<marco>/
/web                     cliente React
/web/src/paginas         uma pasta por módulo
/web/src/componentes     grade, seletor de contexto, galeria
/web/src/estilos         tokens de design (de docs/design/tokens.json)
/docs                    documentação
```

As dependências seguem o sentido transporte → serviço → repositório → domínio, nunca o inverso.

## Comandos

Windows sem `make`: `pwsh scripts/tarefas.ps1 <tarefa>`, com as mesmas tarefas. Detalhes e portas em [docs/engenharia/ambiente-de-desenvolvimento.md](docs/engenharia/ambiente-de-desenvolvimento.md).

```
make db          # PostgreSQL (5450) + Mailpit (SMTP 1030, interface 8030)
make backend     # API em :8090 (migra ao iniciar)
make web         # Vite em :5180
make test-go     # testes Go com PostgreSQL real (cada teste cria seu esquema)
make test-web    # Vitest
make lint        # gofmt + go vet + eslint + tsc
make admin NOME="Fulana" EMAIL=fulana@escola.br
cd web && npm run dev|test|lint|typecheck|build|tokens
cd web && npm run build && cd ../ferramentas/telas && npm run capturar -- m1   # capturas de tela
```

- Os tokens de design ficam em `docs/design/tokens.json`; `npm run tokens` gera `web/src/estilos/tokens.css`. Nunca edite o CSS gerado.
- Nada de `<script>` ou `<style>` inline no HTML: a CSP do servidor bloqueia (ver [docs/engenharia/frontend.md](docs/engenharia/frontend.md)).

- Sempre `GOTOOLCHAIN=local` (Go 1.25 fixado no `go.mod`).
- Liste pacotes Go como `./cmd/... ./internal/... ./migracoes/...`; nunca `./...`, que varre `web/node_modules`.
- Testes de integração exigem `ALCANCE_BANCO_TESTE_URL`; sem ela, são **ignorados**, e não aprovados. Confira a saída.

## Como trabalhar

- **Antes de implementar um requisito,** use a skill `implementar-requisito`. Ela cobre leitura da especificação, testes primeiro, camadas, rastreabilidade e definição de pronto.
- **Testes primeiro nas fórmulas.** Os casos CT-01 a CT-15 são a base. A meta é 100% de cobertura nas fórmulas e 80% na camada de serviço (RNF-13).
- **Decisão arquitetural nova ou divergência da especificação:** registre uma ADR (skill `nova-adr`) antes de codificar.
- **Dúvida de produto sem resposta na especificação:** registre em `docs/produto/decisoes-pendentes.md` e pergunte ao usuário. Não invente regra de negócio.
- **Pergunte em linguagem de negócio,** com exemplo concreto ("o sistema deve guardar o telefone dos pais?"), nunca em termos de modelagem. Questões puramente técnicas são resolvidas pela equipe (marcadas 🔧) e apenas comunicadas.
- Mantenha `docs/rastreabilidade.md` atualizado ao concluir requisitos.
- **Toda tela nova ou alterada** gera capturas em `docs/telas/<marco>/` (`ferramentas/telas`): o responsável valida o visual por elas, sem executar o sistema. Acrescente as telas ao catálogo `ferramentas/telas/telas.mjs`.
- **Ao fim de cada fase (marco),** atualize as capturas de **todos** os módulos já desenvolvidos em `docs/telas/`: `cd web && npm run build && cd ../ferramentas/telas && npm run capturar -- --todos`. Determinação do responsável em 2026-11-13. A fase não está concluída sem as capturas atualizadas.
- **Novo marco:** escreva primeiro o contrato em `docs/arquitetura/marcos/mN-*.md` (modelo, permissões, API, telas); backend e frontend trabalham em paralelo contra ele.
- Commits em Conventional Commits, com a descrição em português (`feat(chamada): marca todos presentes em um toque`). Detalhes em `docs/engenharia/convencoes.md`.

## Equipe de agentes (`.claude/agents/`)

| Agente | Modelo | Quando acionar |
| --- | --- | --- |
| `arquiteto` | opus | Desenho de módulo, ADR, revisão de camadas e de dependências |
| `guardiao-calculo` | opus | Qualquer código que toque nota, média, frequência ou resultado final |
| `seguranca-lgpd` | opus | Revisão de autorização, sessão, upload, LGPD |
| `especialista-financeiro` | opus | Desenho do módulo financeiro e a separação pedagógico × financeiro (contratos, parcelas, cobrança, inadimplência, conformidade). Antes `especialista-lastro`, restrito à fronteira (ADR-0027) |
| `especialista-metodologia-regional` | opus | Regras de avaliação do Brasil, Paraguai e Argentina: modelos de perfil com fonte, questionário às escolas, casos de teste por país (ADR-0017) |
| `especialista-idioma` | sonnet | Dicionários `pt-BR` e `es`, extração de textos das telas, tradução neutra e formal, glossário, formatos por local (M10) |
| `analista-requisitos` | sonnet | "O que a especificação diz sobre X?", quebra de RF em histórias, rastreabilidade |
| `dev-backend-go` | sonnet | Implementação em Go: serviço, repositório, transporte |
| `dev-frontend-react` | sonnet | Telas React, grades, estado otimista, offline, tokens |
| `dba-postgres` | sonnet | Migrações, restrições, índices, agregações de médias e análise |
| `qa-testes` | sonnet | Testes de unidade, integração e ponta a ponta; casos CT |
| `migracao-planilha` | sonnet | Extrator da planilha de 2026 e conferência das 144 notas |
| `engenheiro-interfaces` | sonnet | Desenvolver, corrigir e aprimorar UI: telas, bugs visuais, responsividade, tema, a11y, desempenho |
| `revisor-layout-ux` | sonnet | Auditoria e correção de alinhamento, espaçamento e consistência entre telas |
| `revisor-design-a11y` | haiku | Conformidade com o projeto visual e WCAG 2.1 AA (checklist, só leitura) |

**Critério do modelo** (campo `model:` de cada agente):
- **opus:** quando um erro custa caro e passa despercebido, como uma nota errada no boletim, um vazamento de dado de menor, uma decisão estrutural ou dinheiro. São agentes acionados poucas vezes.
- **sonnet:** código e documentos com contrato claro, onde os testes e a revisão pegam o erro. É o volume do dia a dia.
- **haiku:** conferência por checklist, sem edição.
- Mudou o papel de um agente? Reavalie o modelo. O modelo da conversa principal só o responsável troca (`/model`).

## Skills do projeto (`.claude/skills/`)

`documentar` · `consultar-especificacao` · `implementar-requisito` · `regras-de-calculo` · `perfil-regional` · `textos-e-idioma` · `checklist-autorizacao` · `nova-migracao-sql` · `componente-grade` · `nova-adr` · `revisao-pr` · `corrigir-ui` · `tokens-e-tema` · `auditoria-a11y-ui`

- `perfil-regional`: obrigatória em todo código que toque escala, conversão, período, média final, aprovação, recuperação, modalidade, documento do aluno ou nome da série. Lista o que nunca fica fixo no código.
- `textos-e-idioma`: obrigatória em todo texto visível (tela, erro, e-mail, boletim). Cobre dicionários, chaves, espaços para o vocabulário do perfil e formatos por local.

Use `documentar` ao fim de toda tarefa e sempre que o usuário tomar uma decisão.
