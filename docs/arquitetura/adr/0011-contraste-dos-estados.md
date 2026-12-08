# 0011 · Tons de texto dos estados para atingir WCAG AA

- **Situação:** Aceita
- **Data:** 2026-10-26
- **Origem:** RNF-12 (WCAG 2.1 AA); projeto visual, "Estados do registro"; verificação feita no marco M0

## Contexto

O manual visual define que a célula de estado tem fundo da cor do estado a 14% e "a letra, em cor plena, carrega o contraste de 4,5:1". Medido com a fórmula da WCAG sobre o fundo composto (cartão `surface-200` e página `surface-100`), a afirmação não se confirma no tema claro. A letra da célula usa o estilo `celula` (13 px, peso 600) e não é "texto grande", então o mínimo é 4,5:1.

| Estado | Tema claro | Tema escuro |
| --- | --- | --- |
| `A` / `P` (`#2e7d4f`) | **4,20:1** | 5,80:1 |
| `NA` (`#b4690e`) | **3,56:1** | 6,19:1 |
| `F` | 5,19:1 | 5,39:1 |
| `FJ` | 4,84:1 | 5,70:1 |
| `NAV` (`ink-300` sobre `surface-300`) | **3,18:1** | **3,40:1** |

## Decisão

1. As cores de estado do manual continuam valendo para **preenchimento**, gráficos e marca (o ladrilho verde do símbolo não muda).
2. A **letra** das células usa novos tokens `estado-*-texto`, escurecidos só o necessário no tema claro:

| Token | Claro | Escuro | Contraste mínimo (claro) |
| --- | --- | --- | --- |
| `estado-atingido-texto` / `estado-presente-texto` | `#296e46` | igual ao estado | 4,84:1 |
| `estado-nao-atingido-texto` | `#91540b` | igual ao estado | 4,82:1 |
| `estado-falta-texto` | `#b3261e` (sem mudança) | igual ao estado | 4,91:1 |
| `estado-falta-justificada-texto` | `#86571e` | igual ao estado | 4,80:1 |
| `estado-nao-avaliado-texto` | `#5c564d` (= `ink-200`) | `#a8a197` (= `ink-200`) | 6,16:1 |

3. Um teste automatizado (`web/src/estilos/contraste.test.ts`) calcula o contraste de todos os estados nos dois temas, a partir de `docs/design/tokens.json`, e falha abaixo de 4,5:1. Qualquer mudança de paleta passa por ele.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Escurecer as cores de estado no manual inteiro | Muda a marca e os gráficos sem necessidade |
| Aumentar a letra da célula para "texto grande" (≥ 18,66 px em negrito) | Reduz a densidade da grade, que precisa caber em tablet |
| Reduzir a opacidade do fundo | Enfraquece a leitura por cor da grade, que é o uso principal |

## Consequências

- A diferença visual é pequena: o mesmo matiz, um pouco mais escuro na letra.
- O manual visual (fonte) fica divergente nesse ponto. Esta ADR prevalece, e a pendência de atualizar o manual está registrada em [docs/design/README.md](../../design/README.md).
