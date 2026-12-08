# Design — guia de implementação

> Fonte: [Alcance-Projeto-Visual.md](../projeto-alcance/projeto-visual/Alcance-Projeto-Visual.md). Este guia traduz o manual para quem escreve o frontend; em caso de dúvida, vale o manual.

## Tokens

[tokens.json](tokens.json) é a forma consumível dos tokens. No frontend, ele vira `web/src/estilos/tokens.css`:

```css
:root {
  --surface-100: #faf8f4;
  --estado-atingido: #2e7d4f;
  /* ... */
}
:root[data-tema="escuro"] {
  --surface-100: #141311;
  --estado-atingido: #5fbe85;
  /* ... */
}
@media (prefers-color-scheme: dark) {
  :root:not([data-tema="claro"]) { /* mesmos valores do escuro */ }
}
```

**Regra:** nenhum hexadecimal solto em componente. Toda cor, espaço, raio e tipografia vem de um token. O agente `revisor-design-a11y` verifica isso.

## Fundação visual — revisão de 2026-10-29

Revisão de `base.css`, `componentes.css`, tokens e componentes compartilhados. Nenhuma classe existente foi renomeada ou removida.

### O que mudou

- **Tokens novos** (`tokens.json`): `veu-leve`, `veu-forte`, `sobre-veu-texto`, `sobre-veu-texto-suave`, `sobre-veu-controle`, `sobre-veu-borda` (antes eram `rgba()`/`#ffffff` soltos no lightbox da galeria e no painel de ajuda) e `duracao-curta` (120 ms) e `duracao-media` (240 ms) para transições. A escala tipográfica e a de espaçamento do manual **não mudaram**.
- **Movimento reduzido:** `prefers-reduced-motion: reduce` zera transições e animações em toda a interface. O painel de ajuda agora desliza ao fechar (a visibilidade só some depois da transição).
- **Botões:** transição curta de cor, estado pressionado no primário e no secundário, hover do perigo realmente visível (escurece, além do sublinhado), hover do `botao--link`.
- **Campos:** todos os tipos (`email`, `password`, `text`, `search`, `number`, `url`, `date`, `time`, `tel`, `select`, `textarea`) numa regra só, com fonte de 16 px (evita o zoom automático do Safari no tablet), hover da borda, `textarea` com altura mínima de duas linhas de toque, e erro com borda crítica de 2 px (além da mensagem escrita e do `aria-invalid`).
- **Tabelas:** números tabulares em toda a tabela, cabeçalho em `surface-100` com divisória de 2 px, realce discreto da linha sob o ponteiro (só com `hover: hover`, nunca na linha selecionada), rolagem horizontal sem encadear na página.
- **Cabeçalho:** a linha superior e a barra de navegação alinham com `.conteudo` (80 rem) em telas largas; links com 12 px de respiro, hover e fundo `surface-brand` na página atual (além do sublinhado); links da gaveta ocupam a largura toda no tablet.
- **Paginação:** o seletor de linhas por página ganhou altura mínima de 44 px.
- **Célula de estado:** a opacidade de fundo vem do token `estado-opacidade-fundo` (era 14% fixo).
- **`.conteudo`:** em ≥ 1280 px, mais respiro vertical.
- **`EstadoLista`** (`componentes/dados/Tabela.tsx`) passou a usar o novo `EstadoTela`; as telas que já o usam ganham o visual novo sem mudar código.

### Classes novas para as páginas

| Classe | Uso |
| --- | --- |
| `.pilha`, `.pilha--p`, `.pilha--g` | Coluna com espaço de 16, 8 ou 24 px entre filhos |
| `.agrupar` | Linha que quebra, filhos centralizados, 8/12 px |
| `.acoes--fim`, `.acoes--entre` | Variações de `.acoes` (à direita; pontas opostas) |
| `.formulario__rodape` | Rodapé de formulário com divisória e ações |
| `.pagina-cabecalho`, `__texto`, `__subtitulo` | h1 + subtítulo + ações da página |
| `.texto-leitura`, `.texto-forte`, `.texto-micro`, `.texto-erro` | Texto: linha de 70 caracteres, ênfase, piso 11,5 px, erro fora de campo |
| `.campo__obrigatorio` | Asterisco após o rótulo (acompanhe de texto para leitor de tela) |
| `.numero` | Qualquer número em coluna (`tabular-nums`); em tabela alinha à direita |
| `.identificador` | Texto em IBM Plex Mono (UUID, código) |
| `.grade-cartoes` | Grade responsiva de cartões (mín. 16 rem; 14 rem no tablet) |
| `.metrica`, `__valor`, `__rotulo` | Valor em destaque com rótulo; nota nula escreve "—" |
| `.cartao--compacto`, `.cartao--sutil` | Cartão com menos respiro; cartão sem borda sobre `surface-300` |
| `.aviso--atencao`, `.aviso--sucesso` | Novas variantes de `.aviso` (o texto diz o que houve; a cor só reforça) |
| `.estado-tela`, `--erro`, `--carregando`, `__titulo`, `__texto` | Bloco de carregando/vazio/erro |
| `.esqueleto` | Barra neutra para carregamento de lista |
| `.tabela--zebra`, `.tabela--cabecalho-fixo`, `.regiao-tabela--alta` | Linhas alternadas; cabeçalho que acompanha a rolagem vertical |
| `.tabela .centro`, `.tabela .sem-quebra` | Coluna centralizada; coluna sem quebra de linha |

Componente React: `componentes/dados/EstadoTela.tsx` (`estado`: `carregando` / `vazio` / `erro`, `titulo`, `acao`); em erro, passe a `mensagem` do envelope.

### Adoção nas páginas de avaliação (2026-10-29)

- `avaliacao`, `objetivos`, `conteudo`, `boletim` e `quadro` usam `EstadoTela` para carregando, vazio e erro (erro com a `mensagem` do envelope e "Tentar de novo"); `PaginaAvaliacao`, `PaginaObjetivos` e `QuadroMedias` usam `.pagina-cabecalho`.
- Mapa de calor e cobertura passaram de `h3` para `h2` (a página só tinha `h1`); o tamanho visual vem da classe e não mudou.
- CSS: tooltip do mapa de calor sem `surface-400`/hex de reserva (agora `ink-100` sobre `ink-invertido`), transições com `duracao-*`, `10px` virou `fonte-micro`, notas do quadro de médias alinhadas à direita com números tabulares.
- `secao__cabecalho` permanece nos cabeçalhos de seção de `PaginaConteudo`, `ListaObjetivos` e na barra de ações do `Boletim` (`boletim-cabecalho-nav` é escondida na impressão).

### Divergências e pendências

- A escala do manual (corpo 15 px, `celula` 13 px, `micro` 11,5 px) foi mantida por ser a fonte de autoridade. Para tablet, 16 px no corpo seria mais confortável; exige decisão e atualização do manual.
- Resolvido em 2026-10-29: `Cabecalho.tsx` renderiza só uma versão da navegação e dos controles (barra em ≥ 1024 px, gaveta abaixo), por `useSyncExternalStore` sobre `matchMedia`; antes, barra e gaveta coexistiam no DOM com landmarks e botões duplicados (problema também para leitor de tela). Na ordem de Tab, o botão Menu vem antes do painel de contexto.

## Estados do registro

São o vocabulário visual central. Use sempre o componente `CelulaEstado`; nunca recrie a célula.

| Estado | Letra | Fundo | Texto ([ADR-0011](../arquitetura/adr/0011-contraste-dos-estados.md)) |
| --- | --- | --- | --- |
| Atingido | `A` | `estado-atingido` a 14% | `estado-atingido-texto` |
| Não atingido | `NA` | `estado-nao-atingido` a 14% | `estado-nao-atingido-texto` |
| Não avaliado | `NAV` | `surface-300` | `estado-nao-avaliado-texto` |
| Presente | `P` | `estado-presente` a 14% | `estado-presente-texto` |
| Falta | `F` | `estado-falta` a 14% | `estado-falta-texto` |
| Falta justificada | `FJ` | `estado-falta-justificada` a 14% | `estado-falta-justificada-texto` |
| Chamada sem lançamento | — | `surface-300` com traço diagonal | `estado-nao-avaliado-texto` |

**Bordas de controle:** campos, selects, botões secundários e o alternador usam `border-controle` (≥ 3:1, [ADR-0012](../arquitetura/adr/0012-borda-de-controle.md)). O `border-200` fica só para divisórias e sinais decorativos: o contorno de *hover* da célula e o traço diagonal do "sem lançamento", que já mostra "—" como texto.

**Proibido:** célula de estado sobre `surface-brand`. Para destacar a linha selecionada, use borda ou o cabeçalho da linha (ADR-0012).

> **Divergência do manual:** o manual usa a cor plena do estado (e `ink-300` no NAV) para a letra, o que não atinge 4,5:1 no tema claro. Os tokens `*-texto` corrigem isso (ADR-0011), e `web/src/estilos/contraste.test.ts` impede regressão. O mesmo vale para a borda de controle (ADR-0012). **Pendência:** atualizar o manual visual de origem com esses valores.

1. **A letra vem sempre.** Nenhum estado se comunica só por cor.
2. Ciclo fixo da avaliação: `NAV → A → NA → NAV`.
3. Alvo de toque de **44 × 44 px**, mesmo que a célula desenhada seja menor (área estendida).
4. `NA` é âmbar. Vermelho é reservado a falta e a alerta crítico.
5. O mapa de calor (G3) usa as mesmas três cores. Um estado nunca muda de cor entre telas.
6. O leitor de tela anuncia o estado por extenso ("Atingido", não "A").

## Tipografia

Figtree para toda a interface; IBM Plex Mono só para identificadores técnicos. Piso de 11,5 px (`micro`), usado só em eixo e rodapé. Texto que precisa ser lido não desce de 13 px. A base é 16 px, ajustável até 200% sem perda de função.

## Layout e comportamento

- **Seletor de contexto** (turma, bimestre, disciplina) sempre visível no topo. A escolha persiste entre telas e entra na URL.
- **Salvamento sem botão** nas grades, com indicador discreto ("salvo" / "salvando" / "não sincronizado") e desfazer com um toque.
- Abaixo de **1024 px**: a grade de avaliação rola na horizontal com a coluna de objetivos fixa; a chamada vira coluna única de cartões; o menu recolhe em gaveta.
- Grades: primeira coluna e primeira linha fixas; nomes de aluno em vertical quando o espaço aperta; rolagem virtual para muitos objetivos.

## Acessibilidade (WCAG 2.1 AA, RNF-12)

- Contraste de 4,5:1 em texto; 3:1 em texto ≥ 24 px, bordas de controle, ícones e foco.
- Anel de foco (`foco`, 2 px + 2 px de folga) em todo elemento focalizável; nunca `outline: none` sem substituto.
- Navegação completa por teclado nas grades: setas entre células, espaço para alternar, `Enter` para avançar na grade de notas.
- Todo campo tem rótulo associado.

## A evitar

Gradientes, sombras decorativas, cartões com faixa colorida à esquerda, ícones emoji e ilustração de criança estilizada. A interface deve parecer um instrumento, não uma brochura.

## Marca

| Uso | Arquivo (sempre prefira SVG) |
| --- | --- |
| Favicon | `alcance-simbolo-<tema>-32/64.png` |
| Cabeçalho | `alcance-horizontal-<tema>.svg` (144 px de largura) ou o símbolo (32 px) |
| Tela de entrada | `alcance-horizontal-<tema>.svg` (220 px de largura) |
| Boletim impresso | `alcance-horizontal-claro.svg` |

`<tema>` é escolhido pelo **fundo**: `claro` sobre fundo claro, `escuro` sobre fundo escuro. SVG em `<img>` não herda `currentColor`, então a troca de tema troca o arquivo.

**Pendência da marca:** o texto dos logotipos horizontais foi rasterizado com Inter, não Figtree. Antes de publicar em definitivo, converta o texto em curvas com Figtree (ver o LEIAME da pasta de logos).
