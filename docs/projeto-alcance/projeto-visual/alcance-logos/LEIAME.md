# Marca Alcance — arquivos de imagem

## O que escolher

| Situação | Arquivo |
| --- | --- |
| Favicon e ícone de app | `alcance-simbolo-<tema>-32/64/128/256.png` |
| Ícone em alta resolução, loja de apps | `alcance-simbolo-<tema>-512/1024.png` |
| Cabeçalho de site ou sistema | `alcance-horizontal-<tema>-536.png` |
| Apresentação, documento, impressão | `alcance-horizontal-<tema>-1072/2144.png` |
| Onde não houver suporte a transparência | os arquivos `.jpg` |
| Qualquer uso que admita vetor | os arquivos `.svg` — sempre preferir |

`<tema>` é `claro` ou `escuro`.

## Claro ou escuro

A escolha é pelo **fundo**, não pelo tema do aplicativo:

- **claro** — marca para aplicar sobre fundos claros (papel, branco, `#faf8f4`).
- **escuro** — marca para aplicar sobre fundos escuros (`#141311`, preto, imagem escura).

Os PNG têm fundo transparente. Os JPG não admitem transparência e já vêm com o fundo do próprio tema aplicado.

## Importante: a fonte do logotipo

O logotipo horizontal foi rasterizado com **Inter SemiBold**, não com **Figtree**, que é a fonte definida no sistema de design. Figtree não estava disponível no ambiente de geração.

Consequência prática: o símbolo (a matriz de ladrilhos) é exato em qualquer arquivo, porque é pura geometria. A palavra "Alcance" nos PNG e JPG está numa fonte próxima, porém não idêntica.

Antes de publicar a marca em definitivo:

1. Instale Figtree (Google Fonts, licença SIL Open Font).
2. Abra `alcance-horizontal-claro.svg` e `alcance-horizontal-escuro.svg` num editor vetorial.
3. Converta o texto em curvas e exporte de novo.

Feito isso, o SVG deixa de depender da fonte instalada e os rasters passam a ser exatos.

## Cores

| Elemento | Tema claro | Tema escuro |
| --- | --- | --- |
| Ladrilhos de fundo | `#cbe3e4` | `#24474a` |
| Diagonal | `#0e6e72` | `#4fbfc4` |
| Ladrilho final | `#2e7d4f` | `#5fbe85` |
| Palavra "Alcance" | `#1c1a17` | `#f4f0e9` |

## Regras de uso

1. Área de respiro de no mínimo a largura de um ladrilho em volta de toda a marca.
2. Tamanho mínimo: 24px de altura para o símbolo, 120px de largura para a horizontal.
3. Nunca redesenhar, inclinar, contornar, sombrear nem aplicar sobre fotografia.
4. A diagonal nunca muda de direção nem de cor, salvo o ladrilho final, que é sempre o verde de "atingido".
5. Sobre fundo colorido, use a versão de maior contraste — nunca encaixe a marca numa caixa branca.
