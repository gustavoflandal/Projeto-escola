# Ferramenta de telas — captura silenciosamente errada

> Origem: investigação em 2026-11-11, ao montar o catálogo de telas da landing page do Alcance (ver [D-38](../produto/decisoes-pendentes.md#d-38--landing-page-do-alcance-)).

## Os dois modos da ferramenta (atualizado em 2026-11-13)

| Comando | Gera | Para quê |
| --- | --- | --- |
| `npm run capturar -- m3` | `docs/telas/m3/`: as telas de **um marco**, em tema claro e escuro a 1024 px e em tablet a 768 px | Validar uma entrega |
| `npm run capturar -- --todos` | `docs/telas/<marco>/` de **todos** os marcos (`m1, m2, m3, m3b, m4, m5, ajuda, painel`; o `m0` já está no `m1`), com as variantes de sempre, o `README.md` de cada marco e o índice geral | Atualizar tudo ao fim de cada fase |

O `--todos` atende a uma determinação do responsável em 2026-11-13: após o término de cada fase, as capturas de todos os módulos são atualizadas em `docs/telas/`. Ele recria o banco e sobe o servidor uma vez só. A checagem de capturas idênticas vale por pasta de marco, então a mesma página em dois marcos (por exemplo o painel da regente em `m1/03` e `m2/09`) não é problema, pois cada marco tem a sua pasta.

Antes dos dois modos: `cd web && npm run build`. Os dois recriam o banco `alcance_demo`, então pare a API de desenvolvimento antes. Uma tela que falha na interação não gera foto e é listada no fim da execução.

## O achado

Sete das 95 capturas de `docs/telas/` **não mostram a tela que a legenda promete.** A ferramenta não falhou: ela gravou, sem reclamar, a tela de base da rota.

Isso é grave neste projeto em particular, porque o [CLAUDE.md](../../CLAUDE.md) determina que *"toda tela nova ou alterada gera capturas em `docs/telas/<marco>/`: o responsável valida o visual por elas, sem executar o sistema"*. Uma tela errada na documentação não é um incômodo: é uma validação feita sobre algo que não existe.

| Captura | O que a legenda promete | O que a imagem mostra |
| --- | --- | --- |
| `m5/04-mapa-calor-g3` | G3, mapa de calor objetivo × aluno | a aba "Grade de avaliação" |
| `m5/05-cobertura-g6` | G6, cobertura por disciplina | a mesma aba "Grade de avaliação" |
| `m4/01-objetivos-com-galeria` | galeria de anexos expandida | a lista de objetivos, sem galeria nenhuma |
| `m4/02-lightbox-imagem` | o visualizador em tamanho real | a mesma lista de objetivos |
| `m4/04-grade-com-indicador-clipe` | ícone de clipe no cabeçalho do objetivo | a aba "Grade de avaliação", igual às duas do M5 |
| `m3/04-grade-fechada` | grade em leitura, bimestre encerrado | a grade aberta, igual a `m3/03` |
| `m2/11-admin-escola-aula-extra` | a opção de aula extra em destaque | a mesma captura de `m1/04-admin-escola` |

As sete foram encontradas por uma varredura de hash: capturas **byte a byte idênticas** entre si.

## As três causas

### 1. O seletor não casa com nada, e o clique é pulado sem erro

As abas da tela de avaliação são `role="tab"` ([`PaginaAvaliacao.tsx`](../../web/src/paginas/avaliacao/PaginaAvaliacao.tsx)), mas o catálogo procurava por `role="button"`:

```js
const btn = page.getByRole("button", { name: /mapa de calor/i });
if (await btn.isVisible()) await btn.click();   // ← nunca clica
```

Um locator do Playwright que não encontra elemento nenhum responde `false` a `isVisible()` **sem lançar erro**. O `if` transforma a falha em silêncio, a tela permanece na aba de base e a foto sai dali. O mesmo padrão existia em `m3b/03-presenca-futebol`.

### 2. A interação falhava, e a foto era tirada assim mesmo

As entradas do M4 esperam por `[aria-label^="Ver anexos de"]`, que **não existe em lugar nenhum do frontend**. O `waitForSelector` estourava o tempo e lançava erro — mas o `capturar.mjs` capturava a exceção, anotava numa lista e **seguia tirando a foto**:

```js
try { await tela.acao(page); }
catch (e) { erros.push(...); }      // ← e a foto é tirada do mesmo jeito
await page.screenshot({ ... });
```

A lista só aparecia no fim, sob o título "Erros de JavaScript nas páginas" — nome que não descreve o problema —, e o arquivo errado já estava gravado.

### 3. Faltava a interação, e ninguém notou

`m3/04-grade-fechada` não tem `acao` nenhuma e usa a mesma rota de `m3/03`. Nada encerra o bimestre antes da foto, então a grade sai aberta. `m4/04` e `m2/11` são variações disso: a entrada existe, a rota está certa, mas não há passo que leve a tela ao estado descrito.

## O que foi corrigido

Em [`ferramentas/telas/capturar.mjs`](../../ferramentas/telas/capturar.mjs):

1. **Interação que falha não vira foto.** A exceção passa a interromper aquela captura: nenhum arquivo é gravado e a tela entra numa lista de falhas própria. Uma tela faltando é um defeito visível; uma tela errada, não.
2. **Capturas idênticas reprovam a execução.** Ao fim de cada marco, a ferramenta compara o hash de todos os arquivos gerados. Duas imagens iguais byte a byte significam que pelo menos uma mostra a tela errada — é a assinatura exata de um clique que não aconteceu. Esta é a única checagem que pega a causa 1.
3. **Relatório separado por tipo de problema**, com `exitCode` 1 em qualquer um dos três: telas sem foto, capturas idênticas e erros de JavaScript na página.

Em [`ferramentas/telas/telas.mjs`](../../ferramentas/telas/telas.mjs):

4. **`abrirAba(page, nome)`**, helper novo: clica na aba por `role="tab"` e **espera o `tabpanel` correspondente aparecer**. Sem a conferência do painel, um clique sem efeito voltaria a passar despercebido. Aplicado a `m5/04` e `m5/05`.
5. **Nenhum `if (await …isVisible())` sobrou** guardando um clique obrigatório.

## O que continua pendente

Resolvido em 2026-11-13 (correções em `telas.mjs` e no demo, todas as capturas regeneradas com `--todos`):

| Item | Resolução |
| --- | --- |
| **M4, galeria e lightbox.** O seletor "Ver anexos de" não existe mais: desde a D-37 a galeria de evidências vive no conteúdo diário (`/conteudo`), não na lista de objetivos. | As telas passaram a `m4/01-conteudo-com-galeria` e `m4/02-lightbox-imagem`, em `/conteudo` do 4ºB. O demo anexa duas imagens e um PDF ao conteúdo de 10/02 (`ferramentas/demo/anexos.go`). |
| **M4, indicador de clipe.** `m4/04` prometia um clipe com a contagem de anexos no cabeçalho do objetivo na grade; esse indicador não existe no frontend. | Entrada removida do catálogo (a foto mostraria uma funcionalidade inexistente). |
| **M4, arquivos da turma.** Página sai vazia por falta de semente. | **Continua pendente:** semear anexos de turma em `ferramentas/demo`. |
| **M5, cobertura G6.** O painel se chama "Cobertura por disciplina" e a aba "Cobertura". | `abrirAba` aceita o nome do painel à parte. |
| **Painel de performance.** A página não tem selects `#pp-turma`/`#pp-periodo`; turma e período vêm da URL. | Rota com `?turma=&periodo=1` e espera pelo gráfico de evolução e pela tabela de alunos. |
| **`m3/04-grade-fechada`.** | Aponta para o 2º bimestre de Matemática do 7ºA, que o demo já fecha, e espera o aviso "Fechado em". `m3/03` passou a abrir a disciplina da grade pela URL. |
| **`m2/11-aula-extra`.** Idêntica a `m1/04`. | A interação foca a opção "Permitir aula extra", e a foto mostra o foco e a explicação dos dois comportamentos. |
| **Duplicata entre marcos.** | Cada marco tem a sua pasta e a checagem vale por pasta; o par `m1/03` e `m2/09` (mesma página) deixou de ser um problema. |

## Lição que vale além desta ferramenta

Um passo de automação que "tenta" fazer algo e segue adiante quando não consegue não produz um resultado pior: produz um resultado **errado com aparência de certo**, que é mais caro, porque ninguém vai conferir. Onde a interação é condição para o artefato fazer sentido, ela é obrigatória — e o artefato, quando ela não acontece, não deve existir.
