# 0012 · Borda de controle com contraste de 3:1

- **Situação:** Aceita
- **Data:** 2026-10-26
- **Origem:** RNF-12 (WCAG 2.1 AA, critério 1.4.11); [revisão de design do M0](../../qualidade/revisoes/2026-10-26-design-m0.md)

## Contexto

O manual visual reserva `border-200` para a "borda de campo de formulário e de controle interativo em repouso". O campo tem o mesmo fundo do cartão (`surface-200`), então a borda é o único limite visível do controle, e a WCAG 1.4.11 exige 3:1. O `border-200` não atinge esse valor:

| Superfície | Claro | Escuro |
| --- | --- | --- |
| `surface-200` | 2,15:1 | 2,14:1 |
| `surface-100` | 2,02:1 | 2,34:1 |

## Decisão

1. Novo token `border-controle`, que repete os valores de `ink-300` (claro `#8a8378`, escuro `#7d776f`):

| Superfície | Claro | Escuro |
| --- | --- | --- |
| `surface-200` | 3,75:1 | 3,84:1 |
| `surface-100` | 3,54:1 | 4,19:1 |
| `surface-300` | 3,18:1 | 3,40:1 |

2. O `border-controle` é a borda de campo, select, botão secundário e alternador de tema. O `border-200` fica para divisórias em que a borda não é o único sinal do controle.
3. `web/src/estilos/contraste.test.ts` passa a conferir `border-controle` ≥ 3:1 sobre as três superfícies.
4. **Regra preventiva:** células de estado nunca ficam sobre `surface-brand` (linha selecionada). Nesse fundo, as letras caem abaixo de 4,5:1 (A/P 4,44:1 e NA 4,41:1 no claro; F 4,32:1 no escuro). Para destacar uma linha selecionada, use borda ou o cabeçalho da linha, e não o fundo das células.

## Consequências

O manual visual (fonte) fica divergente nesse ponto, como na ADR-0011. A pendência de atualizá-lo está em [docs/design/README.md](../../design/README.md).
