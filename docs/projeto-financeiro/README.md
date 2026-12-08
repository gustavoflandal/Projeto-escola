# Módulo Financeiro — Documentação

> **Derivado de:** [ADR-0027](../arquitetura/adr/0027-financeiro-modulo-do-alcance.md), que trouxe o financeiro para dentro do Alcance e substituiu a [ADR-0007](../arquitetura/adr/0007-lastro-produto-separado.md) e a [ADR-0021](../arquitetura/adr/0021-lastro-em-repositorio-proprio.md).

Gestão financeira escolar: contratos, mensalidades, descontos, cobrança, recebimento e inadimplência. **É um módulo do Alcance** — mesmo repositório, banco, binário e implantação — ligado por escola e desligado por padrão. Atende Brasil, Paraguai e Argentina, em português e espanhol.

Começa **depois da Fase 1 do Alcance**, que tem prioridade. Nenhuma linha de código existe ainda.

## História, em uma linha

A documentação nasceu em 2026-10-26 para um **produto separado chamado Lastro**; em 2026-11-19 foi para um repositório próprio (ADR-0021); em **2026-11-25** o responsável decidiu trazê-la para dentro do Alcance, como módulo, e o nome Lastro foi descontinuado (ADR-0027). Os documentos abaixo vieram de volta com o histórico preservado, recuperados do histórico git deste repositório.

## Conteúdo

| Pasta | Conteúdo | Comece por |
| --- | --- | --- |
| `01-especificacao/` | Especificação e adendos | [`especificacao-modulo-financeiro.md`](01-especificacao/especificacao-modulo-financeiro.md) |
| `02-estudos/` | Análises que alimentam decisões | [`estudo-paridade-clipescola.md`](02-estudos/estudo-paridade-clipescola.md) |
| `03-planejamento/` | Plano de projeto: stack, escopo, fases, riscos | [`plano-de-projeto.md`](03-planejamento/plano-de-projeto.md) |
| `04-prompts/` | Prompts de sessão de desenvolvimento | [`prompt-inicio-projeto.md`](04-prompts/prompt-inicio-projeto.md) |
| `05-identidade-visual/` | Marca do Lastro, **histórico, sem uso previsto** | [`logos-lastro/LEIAME.md`](05-identidade-visual/logos-lastro/LEIAME.md) |

## Ordem de leitura

1. **[ADR-0027](../arquitetura/adr/0027-financeiro-modulo-do-alcance.md)** — o que o módulo é hoje, e o que deixou de ser. Prevalece sobre tudo o resto.
2. **[Especificação](01-especificacao/especificacao-modulo-financeiro.md)** — requisitos, fórmulas, modelo de dados, conformidade, testes.
3. **[Adendo 01](01-especificacao/adendo-01-internacionalizacao-e-configuracao.md)** — Mercosul, idioma e perfil financeiro; prevalece sobre a especificação.
4. **[Estudo de paridade](02-estudos/estudo-paridade-clipescola.md)** — o que falta frente à concorrência, e em que fase entra.
5. **[Estudo de necessidades](02-estudos/estudo-necessidades-financeiras-administrativas.md)** — o que a escola precisa e o que o módulo atende.
6. **[Plano de projeto](03-planejamento/plano-de-projeto.md)** — visão de conjunto: stack, banco, arquitetura de módulo, fases, marcos e riscos. Reescrito para o módulo em 2026-11-29 (versão 3).

## Estado dos documentos frente à ADR-0027

| Documento | Estado |
| --- | --- |
| `especificacao-modulo-financeiro.md` | **Realinhado.** Cabeçalho, nome e identidade, integração com o núcleo, modelo de dados, arquitetura interna, plano de testes e roadmap reescritos. As seções de negócio seguem como foram escritas |
| `adendo-01-internacionalizacao-e-configuracao.md` | Vale. Revisto em 2026-11-29: nome, invariantes 8 e 12, e as linhas de `escola` e `responsavel` do modelo de dados, que punham dado financeiro em tabela do núcleo |
| `estudo-necessidades-financeiras-administrativas.md` | Vale: trata do que a escola precisa, não de topologia. Nota de leitura acrescentada em 2026-11-29 ("Lastro" = módulo financeiro) |
| `estudo-internacionalizacao-mercosul.md` | Vale. Nota de leitura acrescentada em 2026-11-29 |
| `estudo-paridade-clipescola.md` | Novo, de 2026-11-25 |
| `plano-de-projeto.md` | **Realinhado** em 2026-11-29 (versão 3): stack, banco, código, fases, decisões, arquitetura, marcos e riscos do módulo dentro do Alcance |
| `prompt-inicio-projeto.md` | **Superado na premissa**, com aviso no topo. Escrito para iniciar um produto separado; será reescrito com o contrato do MF0 |

## Convenções

- **Citação:** os identificadores do módulo colidem com os do Alcance — o Alcance usa `RF-<MÓDULO>-nn` para requisitos funcionais, e aqui `RF-01` a `RF-10` são **regras de cálculo financeiro** e `RF-<SUB>-nn` são requisitos. Fora desta pasta, cite com o prefixo `Fin:` (`Fin:RF-02`, `Fin:RF-CTR-01`, `Fin:CF-50`). O prefixo `Lastro:`, usado até 2026-11-25, está descontinuado.
- Decisões, entrevistas, ADRs e contratos de marco ficam nos lugares do repositório: `docs/produto/` e `docs/arquitetura/`.
- Parâmetro legal do Paraguai ou da Argentina sem confirmação aparece como `?` ou "a confirmar".
- Dinheiro sempre em **centavos inteiros** (regra inegociável 13 do `CLAUDE.md`).

## Histórico

| Data | Mudança |
| --- | --- |
| 26 out 2026 | Especificação e identidade visual (como produto "Lastro") |
| 13 nov 2026 | Reorganização em `docs/`; estudo de necessidades; plano de projeto; prompt de início |
| 13 nov 2026 | Mercosul e espanhol: estudo de internacionalização, adendo 01, plano versão 2 |
| 19 nov 2026 | Documentação levada para repositório próprio (ADR-0021) |
| **25 nov 2026** | **Trazida de volta como módulo do Alcance (ADR-0027).** Nome "Lastro" descontinuado; especificação realinhada; estudo de paridade com a ClipEscola acrescentado |
| 29 nov 2026 | Plano de projeto reescrito para o módulo (versão 3); restos do desenho de produto separado reparados na especificação, no adendo 01 e nos estudos; intenção do Fiscal Hub como emissor fiscal (L-13); decisões L-04, L-07 e L-08 refletidas |
