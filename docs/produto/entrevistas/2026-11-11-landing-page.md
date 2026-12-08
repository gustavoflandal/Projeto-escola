# Entrevista — landing page do Alcance

**Data:** 2026-11-11 · **Com:** Gustavo Landal (responsável pelo projeto) · **Assunto:** página pública de apresentação do Alcance.

> Origem: pedido de replicar, para o Alcance, o que já havia sido feito para o SyncroFin Enterprise.

## Perguntas e respostas

| Pergunta | Resposta | Registro |
| --- | --- | --- |
| Em que endereço a landing deve ficar, já que o Alcance é marca própria e não pertence ao SyncroFin? | `syncrofin.com.br/alcance` — mesmo desenho do `/pdv-lev` e do `/enterprise`, sem DNS nem certificado novo | [D-38](../decisoes-pendentes.md#d-38--landing-page-do-alcance-) |
| Como os arquivos chegam à VPS, se o repositório do Alcance fica no Gitea local? | Repositório público próprio no GitHub, `gustavoflandal/Landing-page-alcance`; a VPS clona e atualiza com `git pull` | [D-38](../decisoes-pendentes.md#d-38--landing-page-do-alcance-) |
| Quantas das ~95 capturas entram no catálogo? | Seleção curada, cerca de vinte — as telas que apresentam o produto, sem variantes de tema nem de tablet | [D-38](../decisoes-pendentes.md#d-38--landing-page-do-alcance-) |
| Onde a landing fica guardada? | Também dentro do projeto, em `landing-page/`, além do repositório no GitHub | [D-38](../decisoes-pendentes.md#d-38--landing-page-do-alcance-) |

## O que saiu disso

- Página estática publicada no repositório e copiada para `landing-page/`: HTML, CSS e um `<dialog>` para ampliar as telas, sem build, sem dependência e sem requisição a terceiros. A fonte Figtree é servida junto com a página, e a paleta sai de [`docs/design/tokens.json`](../../design/tokens.json), de modo que a página acompanha o tema claro ou escuro do visitante.
- Entrega por contêiner nginx atrás do Caddy da VPS, na porta local 8092 (8090 e 8091 já estão ocupadas pelo PDV-Lev e pelo Enterprise).
- **Apenas capturas de dados fictícios.** O repositório é público e o sistema trata dados de menores (LGPD): nenhum arquivo de `docs/projeto-alcance/` com dados reais foi tocado.

## Descoberta no caminho

Ao montar o catálogo, uma varredura de hash nas capturas revelou que **sete das 95 telas de `docs/telas/` mostram uma tela diferente da que a legenda promete**, por falha silenciosa da ferramenta que as gera. Quatro delas estavam na seleção inicial da landing e foram retiradas.

O diagnóstico, a correção aplicada e as pendências estão em [engenharia/ferramenta-de-telas.md](../../engenharia/ferramenta-de-telas.md).
