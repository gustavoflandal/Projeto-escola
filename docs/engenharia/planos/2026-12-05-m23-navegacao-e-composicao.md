# Plano de implementação — M23, navegação e composição

> Derivado do [contrato do M23](../../arquitetura/marcos/m23-navegacao-e-composicao.md) e da [ADR-0030](../../arquitetura/adr/0030-navegacao-por-modulos.md).
>
> Formato dos planos de M7 e M7b: tarefa a tarefa, na ordem, cada uma com o que entregar e como saber que acabou.

## Ordem e dependências

```
T1 registro ─┬─ T2 seletor ─┬─ T4 cabeçalho ── T5 gaveta ── T6 testes estruturais
             └─ T3 barra ───┘
T7 contexto ── T8 linha com régua ── T9 célula assinatura ── T10 ação de linha
T11 tabela ── T12 tipografia e cor ── T13 defeitos
T14 dicionário ── T15 a11y ── T16 capturas ── T17 documentação
```

A Parte A (T1 a T6) é o que destrava os módulos novos. A Parte B (T7 a T13) é independente: pode ir para um M23b se o prazo apertar, **mas antes do primeiro módulo novo**, porque os componentes criados lá seriam convertidos depois.

## Ordem no roadmap

O `CLAUDE.md` lista como pendentes da Fase 1 o **M6** (H-602 a H-604, homologação com a planilha real) e o **M9b/M9c** (recuperação, exame, informe descritivo).

**A ordem é M6 → M23 → M9b/M9c → módulos novos.** O M9b e o M9c criam telas; se vierem antes, nascem no padrão antigo e o M23 as converte depois — exatamente o motivo pelo qual este marco precede os módulos. O M6 é extrator e conferência, quase não toca interface, e pode correr em paralelo.

## Sessões

Um prompt por sessão, como manda o `prompts/README.md` dos módulos. Use o **prompt de início** no fim deste plano, prefixado pela linha de escopo da sessão.

| # | Escopo | Linha de escopo para prefixar |
| --- | --- | --- |
| **0** | Numeração, sem código | `Nesta sessão não escreva código. Confira se a ADR 0030 está livre em todas as árvores de trabalho; se não, renumere e atualize as referências. Abra o item D-nn em docs/produto/decisoes-pendentes.md com o próximo número livre, usando o texto da seção 5 da entrevista de 2026-12-05. Confirme que M23 e CT-55 estão livres.` |
| **1** | T1 + T6 | `Nesta sessão faça apenas T1 e T6. Escreva os dois testes estruturais ANTES de considerar o registro pronto: são eles que provam que os 16 destinos estão cobertos. Não toque no Cabecalho.tsx ainda.` |
| **2** | T2 a T5 | `Nesta sessão faça T2 a T5. Ao fim, Cabecalho.tsx não pode conter nenhum NavLink escrito à mão, e os testes do T6 seguem verdes.` |
| **3** | T7 a T10 | `Nesta sessão faça T7 a T10, usando a maquete aprovada como alvo visual. Nenhum token muda.` |
| **4** | T11 a T13 | `Nesta sessão faça T11 a T13.` |
| **5** | T14 a T18 | `Nesta sessão faça T14 a T18. O marco não fecha sem as capturas de todas as pastas regeradas nem sem o T18, que é o que faz o padrão valer para as telas futuras.` |

A sessão 1 é a que mais paga: escrever o teste do roteador antes do registro obriga a enumerar os 16 destinos e revela qualquer rota ausente do mapa.

### Três sinais para o responsável conferir

Sem revisar código:

1. **Fim da sessão 2:** `grep -c NavLink web/src/componentes/layout/Cabecalho.tsx` — se ainda houver links escritos à mão, o registro virou enfeite e o próximo módulo repete o problema.
2. **Fim de qualquer sessão:** `git diff docs/design/tokens.json` precisa vir vazio. Token alterado significa que a repintura entrou pela porta dos fundos.
3. **Fim da sessão 5:** as capturas de `docs/telas/`, regeradas e revisadas. É o mecanismo de validação visual do projeto.

## Parte A — navegação

### T1 · Registro de módulos
Criar `web/src/navegacao/modulos.ts` com `Destino`, `Modulo` e `MODULOS`, na forma da seção 2.3 do contrato, cobrindo os 16 destinos do mapa da seção 2.2. `ligado` lê a configuração da escola; `permissao` **chama** `sessao/permissoes.ts`, nunca reimplementa regra.
**Pronto quando:** os 16 destinos estão no registro, com nível, pai e contexto corretos, e o módulo `administracao` já nasce separado do `pedagogico`.

### T2 · `SeletorDeModulo`
Em `web/src/componentes/navegacao/`. Botão com `aria-expanded` e `aria-haspopup="menu"`, abertura por clique, `Escape` que fecha e devolve o foco, setas, `Home`/`End`. Não renderiza nada quando há um módulo só.
**Pronto quando:** `CT-61` e `CT-62` passam.

### T3 · `BarraDeDestinos` e `AbasDoObjeto`
Nível 1 sem rolagem e sem quebra; nível 2 com rolagem horizontal, `scroll-snap` e a aba corrente trazida à vista; nível 2 não renderiza sem objeto em contexto.
**Pronto quando:** `CT-55` a `CT-59` passam.

### T4 · Cabeçalho montado do registro
Reescrever `Cabecalho.tsx` (255 linhas) para percorrer `MODULOS`. **Nenhum `NavLink` escrito à mão.** As chamadas a `podeVerContraturno`, `podeVerAuditoria` e `podeVerAdministracao` saem do corpo do componente e passam a viver no registro.
**Pronto quando:** `grep -c "NavLink" Cabecalho.tsx` só encontra o componente genérico, e `CT-65` e `CT-66` passam.

### T5 · Gaveta abaixo de 1024 px
Montar a gaveta do mesmo registro, preservando o que a revisão de 2026-10-29 corrigiu: **uma só navegação no DOM**, sem landmark nem botão duplicado, com o botão Menu antes do painel na ordem de Tab.
**Pronto quando:** `CT-73` passa.

### T6 · Testes estruturais
`navegacao.rotas.test.ts` e `navegacao.largura.test.ts`, conforme a seção 2.6 do contrato.
**Pronto quando:** `CT-63` e `CT-64` passam, e a largura é verificada para os quatro perfis.

### T6b · Paleta de comandos (opcional neste marco)
`⌘K`/`Ctrl+K` e botão de busca no toque, listando destinos, turmas e alunos; `role="dialog"`, foco preso, `Escape`. **Obrigatória antes do segundo módulo ligado** — não deixe para o marco do módulo.

## Parte B — composição

### T7 · Barra de contexto
`componentes/contexto/BarraDeContexto.tsx`: rótulo em `micro`/`ink-300`, valor em `titulo-p`, filete entre facetas, botão **Trocar** de 44 px que abre o seletor de contexto já existente. Os três `select` nativos saem do cabeçalho.
**Pronto quando:** nenhuma tela mostra `select` nativo no cabeçalho, e `CT-60` passa.

### T8 · Linha com régua
Classe `.lista-regua` em `estilos/componentes.css`: filete de 1 px entre itens, sem borda, sem raio, sem sombra por item, altura mínima de 56 px. Aplicar no painel (pendências e alertas), na chamada e na lista de objetivos. O cartão permanece **só** onde há um objeto único a manipular (confirmação, estado vazio, resumo).
**Pronto quando:** as três telas usam `.lista-regua` e nenhuma delas repete `.cartao` por item de lista.

### T9 · Célula de estado assinatura
Campo de 44 × 44 px, raio 8, fundo do token do estado a `estado-opacidade-fundo`, letra de 20 px peso 700 na cor `*-texto`, sem borda. A linha inteira é o controle, com `aria-label` que diz nome, estado e ação. O rótulo redundante em texto ("Presente", "Falta") sai.
**Pronto quando:** `CT-68` passa e `contraste.test.ts` continua verde sem afrouxar limites.

### T10 · Ação de linha discreta
"Justificar" só na linha que precisa; "Boletim" vira chevron com `aria-label` que nomeia o aluno.
**Pronto quando:** a chamada tem 2 botões "Justificar" no cenário de demonstração, não 11.

### T11 · Tabela com régua
Filetes horizontais; vertical só entre grupos; cabeçalho de grupo sem corte; `.numero` em todas as colunas numéricas; coluna final com peso; frequência abaixo do mínimo em `alerta-critico` com peso **e** ícone; coluna de valor repetido colapsada em nota.
**Pronto quando:** `CT-70` e `CT-71` passam.

### T12 · Tipografia e cor da marca
`h1` de página em `display-m`; cabeçalho de seção em `titulo-p`/`ink-200`; corpo a 16 px no tablet (resolve a pendência registrada em `design/README.md`); `brand-100` fora de texto não interativo.
**Pronto quando:** `CT-72` passa.

### T13 · Os dois defeitos
Barra de totais da chamada sem cobrir linha nenhuma; cabeçalho de grupo do quadro sem corte.
**Pronto quando:** `CT-69` e `CT-70` passam.

## Fechamento

### T14 · Dicionário
Chaves novas em `pt-BR` e `es` (skill `textos-e-idioma`). A compilação falha sem a chave em `es` — confira que falha mesmo.

### T15 · Acessibilidade
Skill `auditoria-a11y-ui` nas telas tocadas, nos dois temas. Achado de gravidade alta impede fechar o marco.

### T16 · Capturas
`cd web && npm run build && cd ../ferramentas/telas && npm run capturar -- --todos`. Acrescentar telas novas ao catálogo `ferramentas/telas/telas.mjs`. O responsável valida o visual pelas capturas: **o marco não está concluído sem elas atualizadas**.

### T17 · Documentação (skill `documentar`)
- `docs/design/README.md`: linha com régua, célula assinatura, tabela com régua, barra de contexto, regra da cor da marca, e a pendência do corpo a 16 px marcada como resolvida.
- `docs/projeto-alcance/projeto-visual/Alcance-Projeto-Visual.md`: mesmas regras, por ser fonte da verdade.
- `docs/arquitetura/visao-geral.md`: a pasta `navegacao/` e o registro.
- `docs/rastreabilidade.md`: os requisitos tocados.
- `docs/produto/decisoes-pendentes.md`: abrir o item `D-nn` com o **próximo número livre** (ver a seção 5 da [entrevista](../../produto/entrevistas/2026-12-05-navegacao-e-composicao.md)).
- Mover a [ADR-0030](../../arquitetura/adr/0030-navegacao-por-modulos.md) para o índice de ADRs, **conferindo antes se o número 0030 está livre** nas árvores de trabalho.

### T18 · O padrão permanente — a tarefa que faz o marco durar

Sem esta tarefa, o padrão vale para as telas convertidas e evapora na próxima. Quatro entregas:

1. **`CLAUDE.md`** ganha, em "Regras inegociáveis", um item curto que aponta para a seção de padrões de composição do `docs/design/README.md` e para o registro de módulos — no mesmo tom dos outros itens.
2. **`docs/design/README.md`** ganha a seção **"Padrões de composição"** com as dez regras da seção 10 do [contrato do M23](../../arquitetura/marcos/m23-navegacao-e-composicao.md), cada uma com um exemplo de quando *não* se aplica. Esta seção passa a ser a referência de toda tela nova.
3. **Skill nova `.claude/skills/padroes-de-tela/SKILL.md`**, obrigatória em toda tela ou componente novo, no formato das que já existem. Conteúdo: as dez regras, o que usar em cada caso (régua × cartão, barra de contexto, ação de linha, tabela), como acrescentar um destino ao registro, e a lista do que nunca fazer (menu por `hover`, `select` nativo no cabeçalho, `brand-100` em texto, cartão por item de lista). Acrescente-a à lista de skills do `CLAUDE.md`.
4. **`.claude/skills/revisao-pr/SKILL.md`** ganha os itens novos no checklist: nenhum `NavLink` escrito à mão; destino novo registrado; nenhum menu por `hover`; nenhuma cor de marca em texto não interativo; lista homogênea em régua; tabela sem grade completa; token inalterado.

**Pronto quando:** uma sessão nova que receba "crie a tela X" carrega a skill, encontra as regras e não precisa desta conversa para acertar.

## Prompt de início

```
Implemente o marco M23 conforme docs/arquitetura/marcos/m23-navegacao-e-composicao.md
e a ADR-0030, seguindo docs/engenharia/planos/2026-12-05-m23-navegacao-e-composicao.md
na ordem T1 a T18. Use a skill `implementar-requisito`.

Regras que valem em cada passo:
- Nenhuma migração, nenhuma rota de API, nenhuma mudança de cálculo. Se parecer
  necessário, pare: está fora do marco.
- Nenhum token muda. A paleta, a escala tipográfica e os espaçamentos ficam como
  estão. Adotar Tailwind ou shadcn está descartado (ADR-0001 e a entrevista).
- `Cabecalho.tsx` não pode conter nenhum NavLink escrito à mão ao fim do T4.
- Regra de perfil vive em sessao/permissoes.ts; o registro apenas a chama.
- Nenhum menu abre por hover. O produto é usado em tablet.
- 404, nunca 403, para destino fora do alcance.
- Cor nunca carrega sozinha o significado; alvo de toque de 44 px; WCAG AA.
- Todo texto visível pelo dicionário, com a chave em pt-BR e es.
- Commits em Conventional Commits, citando o identificador:
  `feat(navegacao): monta o cabeçalho do registro de módulos (M23 T4)`.

Antes de declarar pronto, cumpra a seção 8 do contrato inteira, inclusive as
capturas de todas as pastas de docs/telas/ e a atualização do projeto visual.

Dúvida de produto que aparecer: registre em docs/produto/decisoes-pendentes.md e
pergunte. Não invente regra.
```

## O que este marco destrava

Com T1 a T6 prontos, cada módulo novo — financeiro, Comunica, RH, Ponto — custa **uma entrada no registro** e seus destinos, em vez de uma edição no cabeçalho e uma rodada de conserto de navegação. Era a razão da determinação do responsável de fazer isto antes, e não depois.
