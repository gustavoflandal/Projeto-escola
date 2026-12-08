# Marca Lastro — arquivos de imagem

Marca do módulo financeiro. Mesma gramática visual do Alcance: matriz de cinco por cinco ladrilhos, mesmo passo, mesmo raio, mesma paleta. A figura é outra — base preenchida sustentando um eixo vertical, silhueta de T invertido, contra a diagonal ascendente do Alcance.

## O que escolher

| Situação | Arquivo |
| --- | --- |
| Favicon e ícone de app | `lastro-simbolo-<tema>-32/64/128/256.png` |
| Ícone em alta resolução, loja de apps | `lastro-simbolo-<tema>-512/1024.png` |
| Cabeçalho de site ou sistema | `lastro-horizontal-<tema>-488.png` |
| Apresentação, documento, impressão | `lastro-horizontal-<tema>-976/1952.png` |
| Onde não houver suporte a transparência | os arquivos `.jpg` |
| Qualquer uso que admita vetor | os arquivos `.svg` — sempre preferir |

`<tema>` é `claro` ou `escuro`.

## Claro ou escuro

A escolha é pelo **fundo**, não pelo tema do aplicativo:

- **claro** — marca para aplicar sobre fundos claros (papel, branco, `#faf8f4`).
- **escuro** — marca para aplicar sobre fundos escuros (`#141311`, preto, imagem escura).

Os PNG têm fundo transparente. Os JPG já vêm com o fundo do próprio tema aplicado.

## Cores

| Elemento | Tema claro | Tema escuro |
| --- | --- | --- |
| Ladrilhos de fundo | `#cbe3e4` | `#24474a` |
| Base e eixo | `#0e6e72` | `#4fbfc4` |
| Ladrilho que encima o eixo | `#2e7d4f` | `#5fbe85` |
| Palavra "Lastro" | `#1c1a17` | `#f4f0e9` |

## Importante: a fonte do logotipo

O logotipo horizontal foi rasterizado com **Inter SemiBold**, não com **Figtree**, que é a fonte do sistema de design — Figtree não estava disponível no ambiente de geração.

O símbolo é exato em qualquer arquivo, porque é pura geometria. A palavra "Lastro" nos PNG e JPG está numa fonte próxima, porém não idêntica.

Antes de publicar em definitivo: instale Figtree, abra os dois SVG horizontais num editor vetorial, converta o texto em curvas e exporte de novo.

## Regras de uso

1. Área de respiro de no mínimo a largura de um ladrilho em volta de toda a marca.
2. Tamanho mínimo: 24px de altura para o símbolo, 110px de largura para a horizontal.
3. Nunca redesenhar, inclinar, contornar, sombrear nem aplicar sobre fotografia.
4. A base nunca é parcial, e o eixo nunca sai do centro.
5. **Nunca combinar com a marca do Alcance numa marca única.** Acoplados, o cabeçalho mostra a marca do produto em que o usuário está.
