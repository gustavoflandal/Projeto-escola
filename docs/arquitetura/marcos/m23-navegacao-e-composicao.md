# M23 — Navegação por módulos e composição da interface

> Contrato de implementação. Escrito **antes** do código, como manda o `CLAUDE.md`.
>
> Deriva de: [ADR-0030](../adr/0030-navegacao-por-modulos.md) e da [entrevista de 2026-12-05](../../produto/entrevistas/2026-12-05-navegacao-e-composicao.md).
>
> **Por que agora:** determinação do responsável em 2026-12-05 — estas mudanças precedem o módulo financeiro, o Alcance Comunica, o RH e o Ponto. Cada módulo escrito no padrão atual acrescentaria mais links escritos à mão e mais componentes a converter depois.
>
> **Situação:** a implementar.

## 1. Escopo

**Entra:** a estrutura de navegação em três níveis; o registro declarativo de módulos; o menu da pessoa com o autoatendimento; a barra de contexto no lugar dos `select` nativos; a linha com régua no lugar do cartão em listas homogêneas; a célula de estado como elemento assinatura; a tabela com régua e ênfase no dado; o contraste da escala tipográfica; a limpeza da cor da marca em texto não interativo; e a correção de dois defeitos visuais.

**Não entra:** nenhuma regra de negócio, nenhuma migração, nenhuma rota de API nova, nenhuma mudança de cálculo, nenhuma mudança de paleta. A adoção de Tailwind ou shadcn está **descartada** (ADR-0001 e a entrevista). A repintura na linguagem do SyncroFin **não** faz parte deste marco.

**Opcional neste marco, obrigatório a partir do segundo módulo ligado:** a paleta de comandos (`⌘K`).

## 2. Parte A — Navegação

### 2.1 Os três níveis

```
┌───────────────────────────────────────────────────────────────────────┐
│ [marca]  [Pedagógico ▾]   Hoje   Turma   Relatórios   🔍 ? ☾ Helena ▾ │ ← nível 0 e 1
├───────────────────────────────────────────────────────────────────────┤
│ Turma 4ºB │ Período 2º │ Disciplina Matemática             [Trocar]   │ ← contexto
│ Chamada  Conteúdo  Objetivos  Avaliação  Notas  Instrumentos  …       │ ← nível 2
└───────────────────────────────────────────────────────────────────────┘
```

| Nível | O que é | Quantidade | Comportamento |
| --- | --- | --- | --- |
| 0 | Módulo | 1 a 7, por perfil e por módulo ligado | Seletor que abre **por clique**; não aparece quando só há um módulo |
| 1 | Destinos do módulo | 3 a 6 | Sempre visíveis; **nunca quebram nem rolam** a 1024 px |
| 2 | Abas do objeto aberto | 0 a 10 | Só existem com objeto em contexto; **rolam na horizontal** se não couberem |

### 2.2 Mapa dos 16 destinos de hoje

| Hoje, no cabeçalho | Passa a ser | Nível |
| --- | --- | --- |
| Painel | Pedagógico › **Hoje** | 1 |
| Chamada | Pedagógico › Turma › Chamada | 2 |
| Conteúdo | Pedagógico › Turma › Conteúdo | 2 |
| Objetivos | Pedagógico › Turma › Objetivos | 2 |
| Avaliação | Pedagógico › Turma › Avaliação | 2 |
| Notas | Pedagógico › Turma › Notas | 2 |
| Instrumentos | Pedagógico › Turma › Instrumentos | 2 |
| Alunos | Pedagógico › Turma › Alunos | 2 |
| Calendário | Pedagógico › Turma › Calendário | 2 |
| Grade horária | Pedagógico › Turma › Grade horária (só `organizacao = por_disciplina`) | 2 |
| Arquivos | Pedagógico › Turma › Arquivos | 2 |
| Quadro | Pedagógico › **Relatórios** › Quadro de médias | 2 |
| Performance | Pedagógico › Relatórios › Performance | 2 |
| Contraturno | Pedagógico › **Contraturno** (só com `podeVerContraturno`) | 1 |
| Auditoria | **Administração** › Auditoria | 2 |
| Administração | **Administração** (módulo) | 0 |

Resultado por perfil, com os módulos de hoje:

| Perfil | Nível 0 | Nível 1 do Pedagógico |
| --- | --- | --- |
| Professor | — (um módulo só: o seletor não aparece) | Hoje · Turma · Relatórios |
| Coordenação | Pedagógico · Administração | Hoje · Turma · Contraturno · Relatórios |
| Administração | Pedagógico · Administração | idem |
| Instrutor | — | Contraturno |

**Nenhum perfil passa de 4 itens no nível 1.** Com os cinco módulos previstos, o pior caso (direção) é 7 no nível 0 e 6 no nível 1 — ainda uma linha.

### 2.3 O registro

Arquivo novo: `web/src/navegacao/modulos.ts`. Nenhum texto solto: `rotulo` é **chave de dicionário**.

```ts
export interface Destino {
  chave: string;              // única no sistema; usada no teste do roteador
  rotulo: string;             // chave de dicionário
  para: string;               // rota
  nivel: 1 | 2;
  pai?: string;               // chave do destino de nível 1, quando nivel === 2
  contexto?: 'turma';         // leva o contexto na busca (search: navegar)
  visivel?: (c: ContextoNav) => boolean;  // condições como organizacao === 'por_disciplina'
}

export interface Modulo {
  chave: 'pedagogico' | 'administracao' | 'comunica' | 'financeiro' | 'pessoal' | 'ponto';
  rotulo: string;             // chave de dicionário
  icone: string;
  ordem: number;
  ligado: (e: Escola) => boolean;       // o interruptor por escola
  permissao: (u: Usuario) => boolean;   // reaproveita sessao/permissoes.ts
  destinos: Destino[];
}

export const MODULOS: Modulo[] = [ /* pedagogico, administracao */ ];
```

Regras:

1. `Cabecalho.tsx` **não contém nenhum `NavLink` escrito à mão**: ele percorre o registro.
2. Módulo com `ligado` falso ou `permissao` falsa **não aparece e suas rotas não existem**. O roteador monta as rotas a partir do mesmo registro; rota ausente responde 404 pela rota curinga já existente (`path="*"`).
3. `sessao/permissoes.ts` ganha o mapa módulo → permissão e **continua sendo a única fonte** das regras de perfil. O registro chama as funções que já existem; não reimplementa regra.
4. Toda rota de tela tem entrada no registro. O teste de 2.6 falha se não tiver.

### 2.4 Componentes novos (`web/src/componentes/navegacao/`)

| Componente | Papel | Regras |
| --- | --- | --- |
| `SeletorDeModulo` | Troca de módulo | `<button aria-expanded aria-haspopup="menu">`; abre por **clique**, nunca `hover`; `Escape` fecha e devolve o foco; `↑`/`↓` percorrem; `Home`/`End`; some quando há um módulo só |
| `BarraDeDestinos` | Nível 1 | `<nav aria-label>` com `NavLink` e `aria-current="page"`; nunca rola, nunca quebra |
| `AbasDoObjeto` | Nível 2 | `<nav>` com rolagem horizontal (`overflow-x: auto`, `scroll-snap`), aba corrente trazida à vista; some sem objeto em contexto |
| `MenuDaPessoa` | Área da pessoa | Mesmas regras de teclado do seletor. Itens: meus dados, trocar senha, sair — e, quando RH/Ponto estiverem ligados, meu ponto, minhas férias, meus documentos |
| `PaletaDeComandos` | Acesso direto (opcional) | `⌘K`/`Ctrl+K` e botão de busca para toque; lista destinos, turmas e alunos; `role="dialog"` com foco preso e `Escape` |

### 2.5 Acessibilidade e toque

- Todo alvo de toque ≥ 44 × 44 px (`alvo-toque-minimo`).
- Nenhum menu depende de `hover` para abrir. `hover` só realça.
- O estado atual é indicado por **sublinhado e peso**, além da cor (cor nunca sozinha — regra inegociável 10).
- A gaveta de navegação abaixo de 1024 px continua existindo, agora montada do mesmo registro, mantendo o que a revisão de 2026-10-29 corrigiu: **uma só versão da navegação no DOM**, sem landmarks nem botões duplicados.

### 2.6 Testes do roteador e da barra

Além dos casos CT, dois testes estruturais:

- `navegacao.rotas.test.ts`: percorre as rotas do roteador e falha se existir rota de tela sem entrada no registro, ou entrada apontando para rota inexistente.
- `navegacao.largura.test.ts`: para cada perfil (`professor`, `coordenacao`, `administrador`, `instrutor`) e cada combinação de módulos ligados, soma a largura dos rótulos do nível 1 e falha se passar da largura útil a 1024 px.

## 3. Parte B — Composição

Cada item diz onde mexer. Nenhum muda token: a paleta, a escala e os espaçamentos ficam como estão.

| # | Mudança | Onde |
| --- | --- | --- |
| B1 | **Barra de contexto** no lugar dos três `select` nativos: rótulo em `micro`/`ink-300` e valor em `titulo-p`, separados por filete, com um botão **Trocar** que abre o seletor de contexto | `Cabecalho.tsx`, `Cabecalho.css`, componente novo `componentes/contexto/BarraDeContexto.tsx` |
| B2 | **Linha com régua** no lugar do cartão em listas homogêneas: filete de 1 px, sem borda, sem raio, sem sombra por item; altura mínima de 56 px | `estilos/componentes.css` (classe nova `.lista-regua`), aplicada no painel (pendências e alertas), na chamada e na lista de objetivos |
| B3 | **Célula de estado como assinatura**: campo de 44 × 44 px, raio 8, fundo tingido pelo token do estado a `estado-opacidade-fundo`, letra de 20 px peso 700 na cor `*-texto`. Sem borda. A linha inteira é o controle; o rótulo redundante em texto sai (a letra carrega o significado) | `componentes/grade/CelulaEstado.css`, `paginas/chamada/Chamada.css` |
| B4 | **Ação de linha discreta**: "Justificar" só na linha que precisa; "Boletim" vira chevron no fim da linha, com `aria-label` que nomeia o aluno | `paginas/chamada/`, `paginas/quadro/QuadroMedias.css`, `.tabela__acoes` |
| B5 | **Tabela com régua**: filetes horizontais; vertical só entre grupos de coluna; cabeçalho de grupo com espaço para o nome inteiro; números tabulares à direita (classe `.numero`, já existente); coluna final com peso; **frequência abaixo do mínimo em `alerta-critico`, com peso e ícone** — cor nunca sozinha; coluna de valor repetido colapsada em nota de rodapé | `estilos/componentes.css` (`.tabela`), `paginas/quadro/QuadroMedias.css` |
| B6 | **Contraste na escala**: `h1` de página passa a `display-m` (32 px, já no token, hoje sem uso); cabeçalho de seção vai a `titulo-p` em `ink-200`; corpo a 16 px no tablet, resolvendo a pendência registrada em `design/README.md` | `estilos/base.css`, `.pagina-cabecalho`, `.secao__cabecalho` |
| B7 | **Cor da marca só no interativo**: `brand-100` sai de título de página e de cabeçalho de seção | `base.css`, `componentes.css` e as páginas que a usam em texto |
| B8 | **Defeito:** a barra de totais da chamada cobre os alunos 3 e 4 (elemento fixo sem compensação de rolagem) | `paginas/chamada/Chamada.css` |
| B9 | **Defeito:** cabeçalho de grupo do quadro sai cortado ("Língua Ingles") | `paginas/quadro/QuadroMedias.css` |

**Referência visual:** a maquete das telas de chamada e quadro de médias, aprovada pelo responsável em 2026-12-05, está no canvas de design do projeto. Ela usa os tokens atuais e serve de alvo para B1 a B5.

## 4. O que não muda

Modelo de dados, migrações, rotas de API, envelope de erro, regras de cálculo, perfil de avaliação, auditoria, paleta, escala de espaçamento e tokens. **Nenhuma migração neste marco.**

## 5. Telas afetadas

Painel · Chamada · Objetivos · Avaliação · Notas · Quadro de médias · Boletim · Alunos · Calendário · Conteúdo · Arquivos · Contraturno · Auditoria · Administração · Entrar (só a marca). Ou seja, **todas** — por isso as capturas de todas as pastas de `docs/telas/` são regeradas ao fim, como manda o `CLAUDE.md`.

## 6. Casos de teste

Numeração a partir de `CT-55` (o maior em uso é `CT-54`).

| ID | Caso | Esperado |
| --- | --- | --- |
| `CT-55` | Perfil `professor`, 1024 px | Nível 1 com 3 itens, em uma linha; seletor de módulo ausente |
| `CT-56` | Perfil `administrador`, 1024 px | Nível 0 com 2 módulos e nível 1 com 4 itens, em uma linha |
| `CT-57` | Perfil `instrutor` | Vê só Contraturno; nenhuma rota pedagógica existe para ele |
| `CT-58` | Abas da turma a 768 px | Rolam na horizontal; a aba corrente aparece; **não quebram** |
| `CT-59` | Sem turma em contexto | O nível 2 não é renderizado |
| `CT-60` | Trocar de turma pela barra de contexto | O nível 2 se mantém na mesma aba, com o contexto novo |
| `CT-61` | Seletor de módulo com o teclado | `Enter` abre, setas percorrem, `Escape` fecha e devolve o foco ao botão |
| `CT-62` | Seletor de módulo sem ponteiro (toque) | Abre no toque; nenhuma abertura depende de `hover` |
| `CT-63` | Rota de tela sem entrada no registro | O teste do roteador falha |
| `CT-64` | Entrada do registro apontando para rota inexistente | O teste do roteador falha |
| `CT-65` | Módulo desligado na escola | Não aparece no seletor e suas rotas respondem 404 |
| `CT-66` | Destino fora do alcance do perfil | Não aparece e a rota responde **404**, nunca 403 |
| `CT-67` | Autoatendimento | Está no menu da pessoa, e **não** na barra de navegação |
| `CT-68` | Célula de estado | Letra presente em todos os estados; contraste ≥ 4,5:1 nos dois temas; alvo ≥ 44 px |
| `CT-69` | Chamada, barra de totais | Nenhuma linha de aluno é coberta, em nenhuma largura |
| `CT-70` | Quadro, cabeçalho de grupo | Nome da disciplina inteiro, sem corte, com duas disciplinas |
| `CT-71` | Quadro, frequência abaixo do mínimo | Cor de alerta **mais** peso **mais** ícone com `aria-label` |
| `CT-72` | Busca por `brand-100` em texto não interativo | Nenhuma ocorrência |
| `CT-73` | Gaveta abaixo de 1024 px | Uma só navegação no DOM; sem landmark nem botão duplicado |

O `contraste.test.ts` existente continua valendo e **não pode ser afrouxado**.

## 7. Dicionário

Chaves novas em `pt-BR` e `es` (a chave ausente em `es` impede a compilação): rótulos dos módulos, rótulos dos destinos de nível 1, `Trocar`, rótulos do menu da pessoa, rótulos acessíveis do seletor, da paleta e dos chevrons de linha. Use a skill `textos-e-idioma`.

## 8. Definição de pronto

Além da [definição de pronto](../../qualidade/definicao-de-pronto.md) do projeto:

1. `CT-55` a `CT-73` verdes, mais os dois testes estruturais de 2.6.
2. `Cabecalho.tsx` sem nenhum `NavLink` escrito à mão.
3. Nenhuma regra de perfil duplicada: o registro chama `sessao/permissoes.ts`.
4. `contraste.test.ts` verde, sem alteração de limites.
5. Auditoria da skill `auditoria-a11y-ui` nas telas tocadas, nos dois temas.
6. Capturas de **todas** as pastas de `docs/telas/` regeradas e revisadas pelo responsável.
7. `docs/design/README.md` e `Alcance-Projeto-Visual.md` atualizados com a linha com régua, a célula assinatura, a tabela com régua, a barra de contexto e a regra da cor da marca.
8. `docs/rastreabilidade.md` atualizado.
9. Item `D-nn` aberto em `docs/produto/decisoes-pendentes.md` com o próximo número livre (ver a seção 5 da entrevista).
10. Nenhuma rota, migração ou regra de cálculo alterada — conferido no diff.
11. `CLAUDE.md`, `docs/design/README.md`, a skill `padroes-de-tela` e o checklist da skill `revisao-pr` atualizados (T18): sem isso o padrão não sobrevive à próxima tela.
12. Uma tela nova, criada numa sessão limpa depois do marco, sai no padrão **sem** instrução adicional. É o teste de aceite do T18.

## 9. Riscos

| Risco | Mitigação |
| --- | --- |
| Regressão visual em telas não revisadas | As capturas de todas as pastas são o mecanismo de conferência; revisar antes de fechar |
| Regressão de acessibilidade na navegação nova | `auditoria-a11y-ui` obrigatória; os testes de teclado são casos CT, não verificação manual |
| O registro virar lugar de regra de negócio | Ele só chama `permissoes.ts`; revisão de PR recusa regra nova ali |
| Marco crescer para dentro da repintura SyncroFin | Fora de escopo, declarado na seção 1 |
| Atrasar a Fase 1 | O marco não toca em cálculo, migração nem API; se o prazo apertar, a Parte A sozinha já destrava os módulos novos, e a Parte B pode ir para um M23b |


## 10. O padrão daqui em diante

Estas dez regras não descrevem este marco: descrevem **toda tela do Alcance e de qualquer módulo futuro** — financeiro, Comunica, RH, Ponto. Elas vão para `docs/design/README.md` e para a skill `padroes-de-tela` na tarefa T18, e para o checklist da `revisao-pr`.

| # | Regra | Exceção legítima |
| --- | --- | --- |
| 1 | **Lista de itens homogêneos é linha com régua**, nunca cartão por item | O cartão fica para um objeto único a manipular: confirmação, estado vazio, resumo do dia, um registro em foco |
| 2 | **Contexto vive na barra de contexto**, com rótulo e valor — turma e período no pedagógico, competência no ponto, funcionário no RH. Nunca `select` nativo no cabeçalho | Filtro dentro de uma tela continua sendo campo de formulário |
| 3 | **Ação repetida por linha é discreta**: ícone ou link, só na linha que precisa. Botão contornado é para a ação principal da tela | Lista de até três itens com uma ação cada |
| 4 | **Tabela é régua, não grade**: filetes horizontais, vertical só entre grupos de coluna | Nenhuma |
| 5 | **O dado que decide algo carrega a ênfase**: peso, cor e um segundo sinal não cromático (ícone ou texto). Valor repetido em toda a coluna vira nota de rodapé | Nenhuma |
| 6 | **Números em `.numero`**, tabulares, alinhados à direita | Número que é identificador, não quantidade |
| 7 | **`h1` de página em `display-m`; cabeçalho de seção em `titulo-p`/`ink-200`** | Nenhuma |
| 8 | **`brand-100` só no que é interativo.** Título e cabeçalho de seção em tinta neutra | A marca em si, no logotipo |
| 9 | **Destino novo entra no registro de módulos**; nenhum `NavLink` escrito à mão. Nível 1 nunca rola nem quebra; nível 2 rola na horizontal | Nenhuma |
| 10 | **Nenhum menu abre por `hover`**; estado continua levando a letra junto da cor; alvo de toque de 44 px | Nenhuma |

**Como isso sobrevive ao tempo:** a regra 9 é verificada por teste (seção 2.6), as regras 5, 8 e 10 por casos `CT`, e todas as dez pelo checklist da `revisao-pr` e pela skill `padroes-de-tela`, que é obrigatória em tela ou componente novo. Uma tela criada numa sessão limpa, depois deste marco, precisa sair no padrão **sem** instrução adicional — é o aceite do T18.
