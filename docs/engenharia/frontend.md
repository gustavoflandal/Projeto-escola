# Frontend

> Estado do marco M1 (2026-10-26). Complementa [convencoes.md](convencoes.md) e [docs/design/README.md](../design/README.md).

## Stack

| Pacote | Versão | Observação |
| --- | --- | --- |
| React / React DOM | 18.3.1 | — |
| React Router | **7.18** (modo biblioteca) | A 6.x tem dois avisos de segurança corrigidos só na 7.18 (GHSA-wrjc-x8rr-h8h6, redirecionamento aberto; GHSA-337j-9hxr-rhxg). A API usada (`BrowserRouter`, `Routes`, `Navigate`, `useSearchParams`) é a mesma da v6 |
| TypeScript | **6.0** | O typescript-eslint 8.72 ainda não aceita o 7.x |
| Vite | 8.3 | Dev na porta 5180, com proxy de `/api` para 8090 |
| Vitest + Testing Library + jsdom | 5.0 / 16.3 / 30.1 | — |
| ESLint (flat) + Prettier | 10.13 / 3.9 | — |
| Fontes | `@fontsource/figtree`, `@fontsource/ibm-plex-mono` | Locais, sem CDN: a escola pode estar offline |

`npm audit`: 0 vulnerabilidades na criação.

## Estrutura

```
web/
  index.html                 sem script inline (CSP); carrega /tema-inicial.js
  public/
    tema-inicial.js          aplica o tema salvo antes da pintura
    marca/                   símbolo e logotipo, claro e escuro
  scripts/gerar-tokens.mjs   docs/design/tokens.json → src/estilos/tokens.css
  src/
    api/                     cliente HTTP (CSRF, envelope de erro), chamadas de sessão
    sessao/                  provedor de sessão, rota protegida
    tema/                    tema claro/escuro/sistema
    componentes/
      grade/CelulaEstado     célula de estado (A, NA, NAV, P, F, FJ, sem lançamento)
      contexto/              seletor de turma, bimestre e disciplina
      layout/                cabeçalho, marca, molduras
    paginas/                 entrar, senha (troca, recuperação, redefinição), painel, amostra
    estilos/                 tokens.css (gerado), base.css, teste de contraste
```

## Comandos (em `web/`)

| Comando | Faz |
| --- | --- |
| `npm run dev` | Vite em `http://localhost:5180` (gera tokens antes) |
| `npm test` | Vitest |
| `npm run typecheck` | `tsc --noEmit` |
| `npm run lint` | ESLint |
| `npm run build` | Tokens, tipos e build em `web/dist` |
| `npm run tokens` | Regenera `src/estilos/tokens.css` |

## Comportamentos decididos

1. **Cliente da API:**
   - Envia `X-CSRF-Token` em toda escrita autenticada; as rotas públicas (login, recuperação, redefinição) não o enviam.
   - 401 em rota autenticada limpa a sessão e leva para `/entrar`.
   - 403 `TROCA_SENHA_OBRIGATORIA` leva para `/trocar-senha`.
   - Corpo sem envelope vira `ERRO_INESPERADO`; falha de rede vira `SEM_CONEXAO`.
2. **Login:** faz `POST /sessao` e depois `GET /eu`, que traz as turmas. Se o `/eu` falhar, o login vale com a lista de turmas vazia.
3. **Seletor de contexto:**
   - A URL manda: `?turma=&bimestre=&disciplina=`.
   - Sem parâmetros, a escolha volta do `localStorage` (`alcance.contexto`) e é escrita na URL.
   - Seleção fora das turmas do usuário é descartada, e trocar de turma descarta a disciplina que não pertence a ela.
4. **Tema:** claro, escuro ou do sistema, guardado em `localStorage` (`alcance.tema`) com tratamento de erro. O favicon segue `prefers-color-scheme`.
5. **`/amostra-estados` é pública:** não tem dados e serve para conferir o visual dos estados nos dois temas sem backend.
6. **Abaixo de 1024 px:** o cabeçalho recolhe navegação, tema e Sair numa gaveta (o botão "Menu" abre, e Esc fecha), e o seletor desce para uma linha própria. O componente renderiza uma só versão (barra ou gaveta) conforme `matchMedia('(min-width: 1024px)')`, para não duplicar o landmark `Principal` nem os botões no DOM.
7. **Contraste:** as letras das células usam `estado-*-texto` (ADR-0011), garantidos por `src/estilos/contraste.test.ts`.
8. **Formulários** (revisão de design do M0):
   - Os botões de envio **nunca** usam o atributo `disabled`. A validação é feita no envio, com `aria-invalid` e mensagem por campo.
   - Durante o envio, o botão recebe `aria-disabled="true"` e uma `ref` impede o duplo envio.
   - Depois de qualquer erro, local ou do servidor, o foco vai para o primeiro campo inválido.
   - O componente genérico é `componentes/formulario/Campo.tsx`.
   - A validação local de e-mail só confere se o campo está vazio ou sem `@`; o resto fica com o servidor.
   - Os selects do seletor de contexto continuam `disabled` sem turma, porque não são envio.
9. **Cabeçalho:** só é fixo (`sticky`) a partir de 1024 px de largura e 501 px de altura. Abaixo disso, o seletor recolhe num resumo de uma linha que abre ao toque, e o cabeçalho mostra só o primeiro nome do usuário (WCAG 1.4.10, zoom de 200%).
10. **Célula de estado:** o nome acessível inclui a letra visível, por exemplo "A01, objetivo 3: Atingido (A)" (WCAG 2.5.3).
11. **CSP:** o servidor envia `script-src 'self'; style-src 'self'`. Nada de `<script>` ou `<style>` inline no HTML. Estilos aplicados por JavaScript (atributo `style` via React) continuam permitidos.

## Contrato de turmas em `GET /eu` (fixado no M1)

```ts
interface TurmaResumo { id: string; nome: string; anoLetivo: number; organizacao: 'unidocente' | 'por_disciplina'; regente: boolean; gerir: boolean; disciplinas: { id: string; nome: string }[] }
```

`disciplinas` lista as disciplinas em que o usuário atua (as suas; todas para coordenação e administração). `gerir` (revisão 2, ADR-0014) habilita as ações de escrita da turma na interface: é verdadeiro para o regente na turma com regente, para a coordenação na turma por disciplina e para a administração. O servidor continua sendo a barreira, e nenhum texto da interface supõe que toda turma tenha regente.

## Revisão de interface — chamada, contraturno, calendário e grade horária (2026-10-29)

- Cabeçalhos de página usam `.pagina-cabecalho` (com `__texto` e `__subtitulo` quando há explicação); o espaçamento vertical vem de `.pilha`/`.pilha--p`, sem `.secao` solto.
- Carregando, vazio e erro usam `EstadoTela` em todas as telas do escopo. O erro mostra a `mensagem` do envelope e o botão "Tentar de novo"; o vazio explica o próximo passo (por exemplo, cadastrar a grade ou o calendário). Telas sem permissão também usam o estado vazio com texto claro.
- `Chamada.css` deixou de redefinir `.aviso--atencao` (agora vem de `base.css`).
- Contraturno: a presença usa `Tabela` (região rolável rotulada) com `.tabela--zebra`, e cada opção P/F fica dentro de `label.marcacao` (alvo de 44 px) com a letra visível; o selo de situação diz só "Ativa"/"Inativa" (antes trazia as letras A/F, reservadas à presença); campos de horário e selects de inscrição ficam dentro de `.campo`; o ID do aluno usa `.identificador`.
- Grade horária: primeira coluna (aula) fixa na rolagem horizontal e linhas alternadas; o rodapé do editor usa `.formulario__rodape`.
- Capturas das telas do escopo seguem no catálogo `ferramentas/telas/telas.mjs` (marcos m2 e m3b); não foram regeradas nesta revisão, porque o comando recria o banco de demonstração e compila `web/dist` com as alterações paralelas de outras telas.

## Revisão de interface — administração e alunos (2026-10-29)

- `/admin` e `/alunos` abrem com `.pagina-cabecalho` (h1 + subtítulo). Hierarquia: h1 da página, h2 da aba/seção, h3 do formulário.
- Carregando, vazio e erro passam por `paginas/admin/EstadoDados.tsx` (usa `EstadoTela`): o erro mostra a `mensagem` do envelope e "Tentar de novo"; o vazio tem título, texto com o próximo passo e, quando o usuário pode escrever, o botão da ação (Nova disciplina, Novo ano letivo, Incluir aluno, Incluir responsável). Em Turmas sem ano letivo, o vazio leva à aba Anos letivos.
- `paginas/admin/StatusAcao.tsx` é a região de status das ações ("Disciplina X salva."): recebe o foco, vira `.aviso--sucesso` quando tem texto e não ocupa espaço quando vazia (`Admin.css`). `PaginaAlunos` e `PainelResponsaveis` reutilizam os dois componentes.
- Formulários: botões em `.formulario__rodape acoes--fim` (à direita, com divisória). Tabelas: `.tabela--zebra`, coluna Ações à direita (`.admin-col-acoes`, `acoes--fim`). A confirmação de desativação e o botão "Reativar" seguem como estavam (desativação lógica).
- Pendência de componente compartilhado: `Campo` não desenha o asterisco de obrigatório (`.campo__obrigatorio`); só envia `aria-required`. Fica para quem mantém `componentes/formulario`.
- Capturas não regeradas nesta revisão (o comando recria o banco demo e compila `web/dist` com alterações paralelas de outras telas). As de `docs/telas/m1` (04 a 12, 15, 16) estão desatualizadas em relação ao visual novo.

## Telas do M1

| Rota | Arquivos | Observações |
| --- | --- | --- |
| `/admin?aba=` | `paginas/admin/` | Abas no padrão ARIA (setas), aba atual na URL. Coordenação em leitura, sem botões de escrita. A senha temporária fica só no estado da tela e some ao fechar |
| `/alunos` | `paginas/alunos/` | Painel de responsáveis; telefone e e-mail só para regente, coordenação e administração (D-07) |
| `/calendario` | `paginas/calendario/` | Totais por bimestre com a divergência escrita ("Diverge: faltam 31 dias"), não só por cor |

Componentes novos: `componentes/formulario/useFormulario.ts` (erros de campo e foco no primeiro inválido), `Partes.tsx`, `GrupoOpcoes.tsx`; `componentes/dados/` (`useRecurso`, `Confirmacao` em linha com foco em "Cancelar", `Abas`, `Tabela` com `caption` e região rolável); `api/erros.ts` (`mensagemDoErro` e `distribuirErro`, que leva `campos` de 400/409/422 aos campos da tela); `sessao/permissoes.ts`.

## Decisões do M1

1. O foco no campo inválido é feito pelo `id` do campo, não por `ref` (o lint do React Compiler recusa refs devolvidas por hook e usadas na renderização).
2. `vite.config.ts` aceita `ALCANCE_API` para apontar o proxy para outra API (padrão `http://localhost:8090`).
3. Depois de criar turma ou salvar vínculos, a tela recarrega `GET /eu` para o seletor refletir a mudança.
4. Confirmações destrutivas: o botão que abre a confirmação é secundário; só o "Confirmar" usa `alerta-critico`.
5. **Devolução de foco** (revisão de design do M1): todo formulário ou painel em linha usa `componentes/dados/useDevolverFoco`. Ao cancelar, fechar ou salvar, o foco volta ao botão que abriu. Se ele não existir mais, vai ao botão com o mesmo `id`, porque os botões que abrem painéis têm `id` estável. Por último, vai ao título da seção (`tabIndex={-1}`). Painéis ao abrir focam o próprio título.
6. **Linha selecionada:** contorno de 2 px em `brand-100`, e o botão com `aria-pressed` ganha borda e texto próprio ("Responsáveis (aberto)"). O fundo `surface-brand` é só reforço (ADR-0012).
7. **Cabeçalho abaixo de 400 px:** mostra o símbolo de 32 px no lugar do logotipo horizontal, para caberem marca, resumo do contexto e Menu sem alterar a ordem de Tab.
8. **Região rolável das tabelas:** precisa de `position: relative`. Sem isso, os textos ocultos para o leitor de tela escapam da rolagem interna e alargam a página em 320 px.
9. **Erros do servidor com chave composta:** `useFormulario` e `distribuirErro` aceitam `apelidos`, que levam chaves como `bimestres.3.diasPrevistos` ou `intervalo.diasSemana` ao campo da tela.
10. Erros sem `campos` (`BIMESTRES_INVALIDOS`, `RESPONSAVEL_COMPARTILHADO`, `PRINCIPAL_EM_ALTERACAO`…) aparecem na mensagem geral do formulário; `DATA_FORA_DOS_BIMESTRES` lista as datas recusadas.

11. **Paginação** (revisão 2, ADR-0013): componente único `componentes/dados/Paginacao.tsx` com `usePaginaNaUrl`, `totalDePaginas` e `fatiar`. Mostra "Página X de Y · N itens" com Anterior e Próxima de 44 px, dentro de `<nav aria-label="Paginação de …">`, com `aria-live="polite"`. Nos limites, os botões usam `aria-disabled`, sem `disabled`, para não perderem o foco. A página fica na URL e no histórico (`pagina`, `paginaUsuarios`, `paginaTurmas`, `paginaB1`…`paginaB4`), e a página 1 não aparece. Com uma página só, o componente não aparece. Se a lista encolher, a tela vai para a última página existente.
12. **Foco ao trocar de página:** vai ao início da lista. Em alunos, é o parágrafo visível "Mostrando 26 a 30 de 30 alunos.", porque a 320 px o `caption` fica cortado pela rolagem da tabela. Nas outras listas, vai ao título da seção.
13. **Sem piscar entre páginas:** `useRecurso` tem a opção `manterAnterior`, que mantém a tabela visível enquanto a próxima página carrega.
14. **Professores nos seletores** (regente e vínculos): `listarProfessoresAtivos()` percorre `GET /usuarios` em páginas de 100 até cobrir o `total`.
15. **Busca de usuários:** envio por Enter ou botão, "Limpar busca" devolve o foco ao campo, e a resposta é anunciada ("N contas encontradas para…"). Buscar ou mudar o filtro de inativos volta à página 1.

## Telas do M2

| Rota | Arquivos | Observações |
| --- | --- | --- |
| `/chamada` | `paginas/chamada/` (`PaginaChamada`, `ChamadaDaAula`, `SeletorData`, `filaChamada`) | `?data=` e `?aula=N`; data futura bloqueada sem consultar o servidor |
| `/chamada/grade` | `paginas/chamada/PaginaGradeMensal.tsx` | `?mes=`; na turma por disciplina usa a disciplina do contexto |
| `/conteudo` | `paginas/conteudo/` | `?editar=AAAA-MM-DD&aula=N` abre o editor (atalho do painel) |
| `/grade-horaria` | `paginas/gradeHoraria/` | Só no menu da turma por disciplina |
| `/` | `paginas/painel/` | Pendências paginadas no servidor |

## Decisões do M2

1. **Fila de gravação da chamada** (`filaChamada.ts`): armazenamento externo lido com `useSyncExternalStore`. Toques são agrupados em até 400 ms e só as marcações alteradas vão no `PUT`; o envio seguinte espera o anterior. Erro 4xx desfaz o lote e mostra a mensagem; falta de rede, 401 e 5xx mantêm as marcações como "Não salvo — tentar de novo".
2. **Desfazer** devolve uma marcação a "sem marcação" só enquanto ela ainda está na fila. Depois de salva, a tela orienta a corrigir pelo cartão, porque o M2 não tem "desmarcar" (o contrato não prevê estado nulo).
3. **Toque longo** de 550 ms abre a justificativa; o botão "Justificar" é a alternativa por teclado. Setas, Home e End movem entre cartões.
4. **Totais do rodapé** vêm do servidor; entre o toque e a resposta aparece "Atualizando os totais…". Nenhuma conta de frequência no frontend.
5. **Motivo da falta justificada:** a tela orienta a não registrar informação de saúde (revisão de segurança do M2) e mostra só "FJ · Falta justificada" quando o servidor devolve o motivo nulo.
6. **Menu:** os links levam só turma, bimestre e disciplina do contexto, não `data`, `pagina` ou outros parâmetros da tela atual.
7. **Editor de conteúdo** lê as aulas do dia em `GET /turmas/{id}/chamada/{data}` e, na turma com regente, as disciplinas marcáveis em `GET /turmas/{id}`.
8. **401 durante a gravação** leva a `/entrar` e perde a marcação ainda não enviada; a fila persistente é da Fase 3 (RNF-11).
9. **Aula extra (D-25, seção 8 do contrato M2)** (`paginas/chamada/AulaExtra.tsx`):
   - O botão "Aula extra" só aparece na turma por disciplina, em dia letivo até hoje, com `permitirAulaExtra` ligado em `GET /escola` (lido só nessa situação; erro na leitura apenas esconde o botão) e com ao menos uma disciplina que o usuário lança: as do `/eu` filtradas por `podeLancarAula` (professor: as suas; administração: todas; coordenação: nenhuma). Também aparece quando o dia não tem aula na grade.
   - A escolha da disciplina abre em linha (sem janela modal), com foco na opção marcada; com uma só disciplina ela já vem marcada. Esc ou Cancelar fecham e devolvem o foco ao botão.
   - A aula criada (201) entra na lista local (sem nova leitura do dia), fica selecionada (`?aula=N`) e o foco vai ao título da aula, quando a lista e a URL já refletem a mudança.
   - A marca "extra" vai por escrito no rótulo da aula (`rotuloAula`: "6ª aula extra · Matemática"), usado no seletor, no título, no editor de conteúdo e no painel, e na descrição da opção ("Aula extra, fora da grade horária").
   - "Excluir aula extra" usa `Confirmacao` (foco em Cancelar) e só aparece enquanto a aula está vazia na tela: sem marcação salva, na fila ou em envio, e sem conteúdo. Depois do 204, a aula sai da lista, `?aula` é removido e o foco vai ao título da aula que passa a ficar selecionada.
   - Erros 422 (`AULA_EXTRA_DESATIVADA`, `LIMITE_DE_AULAS`, `AULA_DA_GRADE`, `AULA_COM_REGISTRO`) usam a `mensagem` do envelope e, sem ela, os textos de reserva de `MENSAGENS_M2` (`api/erros.ts`).
   - Administração › Escola: a caixa "Permitir aula extra fora da grade horária" explica os dois comportamentos na ajuda; a coordenação vê "Permitida"/"Não permitida" com a explicação. O `PUT /escola` leva o objeto inteiro, com o campo novo.

## Telas do M8 — administração (perfil de avaliação, T14)

| Rota | Arquivos | Observações |
| --- | --- | --- |
| `/admin?aba=perfil-avaliacao&ano=<id>` | `paginas/admin/perfil/` | Administração edita; coordenação vê em leitura (`fieldset disabled`); professor não entra em `/admin`. Abre no ano mais recente; o ano escolhido vai para a URL |
| `/admin?aba=escola` | `AbaEscola.tsx` | Sem os parâmetros de cálculo (agora do perfil do ano). O `PUT /escola` leva só nome, CNPJ, endereço e aula extra |
| `/admin?aba=anos-letivos` | `AbaAnosLetivos.tsx` | Modelo (de `GET /modelos-perfil-avaliacao`) e de 2 a 6 períodos, 4 sugeridos |
| `/admin?aba=turmas` | `AbaTurmas.tsx` | Campos Nível e Ano e coluna Série |

Padrões novos:

1. **Textos por tela.** O dicionário do M10 ainda não existe, então os textos das telas do M8 ficam em módulos prontos para a extração: `paginas/admin/perfil/textos.ts` (perfil) e `paginas/admin/textosM8.ts` (escola, anos letivos, série). Nenhum texto novo fica solto no JSX. Nomes de período: `TEXTOS_ANOS.nomePeriodo` devolve "bimestre" com 4 períodos e "período" nos demais, provisório até o nome do período vir do perfil (M10/M11).
2. **Números do perfil.** O formulário guarda cada número como o texto digitado (`FormPerfil` em `perfil/formulario.ts`) e só o converte em número JSON ao montar o corpo (`formParaCorpo`, com `lerDecimal` para a vírgula). Não há aritmética de nota: conversão de faixa, alcance e os limites são do servidor. As notas de aluno (T15) seguem texto decimal, formatadas com `formatarDecimal`.
3. **Campo numérico vazio.** `""` no `PUT` do perfil dá 400 `CORPO_INVALIDO` sem `campos` (contrato 10.9). `validarPresenca` recusa no cliente, com a mensagem no próprio campo, antes de abrir a confirmação. É só presença e formato.
4. **Erros por caminho.** Os `campos` do servidor (`conversao.faixas.2.nota`, `ajustesSerie.0.anoAte`, `periodos.1.peso`) viram ids de elemento por `idDoCampo` (`perfil-conversao-faixas-2-nota`). `caminhosDosCampos` dá a ordem da tela ao `useFormulario`, para o foco ir ao primeiro erro. `FAIXAS_DE_SERIE_SOBREPOSTAS` e `TURMAS_SEM_SERIE` caem na lista de ajustes por série.
5. **Itens travados.** `camposTravados` do `GET` desabilita o campo (`desabilitado` em `Campo`, `CampoSelecao`, `CaixaMarcacao` e `GrupoOpcoes`) e a `ajuda` traz `MarcaTravado`: ícone de cadeado e o texto "travado" (a cor nunca sozinha). Os itens de política seguem editáveis. Nos conceitos travados, só o nome (rótulo) edita.
6. **Gravar com confirmação.** O envio valida, abre um `<dialog>` nativo com o alcance que o `GET` devolveu (disciplinas com período aberto e alunos ativos) e, com o perfil travado, lembra que só os itens de política mudam. O foco inicial é "Cancelar". `PERFIL_DESATUALIZADO` (409) mostra o aviso com "Recarregar o perfil"; a tela remonta com `key` do ano e da versão.
7. **Ajustes por série.** Cada item tem "Igual ao ano" (vai como `null`) ou "Valor próprio" (`ItemHerdavel`). Conceitos: `null` herda; lista, mesmo vazia, substitui. Um ajuste sem `id` é novo; o `id` ausente da lista remove.
8. **Anos letivos.** O `PUT /anos-letivos/{id}` nunca leva `peso` (o backend recusa; o peso se edita no perfil). Mudar a quantidade com o perfil travado (`PERFIL_TRAVADO`) ou remover período em uso (`PERIODO_EM_USO`) aparece no campo "Quantidade de períodos".
9. **Série da turma.** `serie` só vai quando muda: ausente não mexe, `null` limpa. `SERIE_OBRIGATORIA` e `SERIE_TRAVADA` aparecem no campo.
10. **Componentes compartilhados.** `Campo`, `CampoSelecao`, `CaixaMarcacao` e `GrupoOpcoes` ganharam `desabilitado`; `GrupoOpcoes` ganhou `nota` (texto ligado por `aria-describedby`) e o `id` no `fieldset`, para o foco no erro.
11. **Sem prévia da conversão.** O contrato (11.1) prevê uma prévia da tabela de faixas devolvida pelo servidor, mas o `GET` do perfil não a traz. A tela mostra só as faixas editáveis; a prévia espera a API.

## Telas do M8 — consumo do perfil (quadro, boletim, grade, painel e seletor, T15)

| Rota | Arquivos | Observações |
| --- | --- | --- |
| `/turmas/:id/quadro` | `paginas/quadro/` | Coluna "Frequência" (`frequenciaTotal`, M8b), fixa ao lado do resultado. Uma coluna por período do perfil (`perfil.quantidadePeriodos`), nota final, conceito, marca "ajustada", "Promovido" e botão "Ajustar" |
| `/turmas/:id/alunos/:id/boletim` | `paginas/boletim/` | Coluna "Nota final", memória de cálculo (`MemoriaDeCalculo.tsx`). M8b: com `frequenciaPorDisciplina`, coluna "Frequência" por disciplina, frase e legenda do "—" no rodapé (D-78 A); faltas e frequência só exibidas (`faltasAnuais`), nunca somadas |
| `/avaliacao` | `paginas/avaliacao/GradeAvaliacao.tsx` | Nota ao vivo pelo bloco `perfil` (casas, conceito) |
| `/painel-performance` | `paginas/painel-performance/` | Casas da escala e linha da nota de aprovação do servidor |
| Seletor de contexto | `componentes/contexto/` | Períodos de 1 a 6, pela quantidade do ano da turma (`useQuantidadePeriodos`) |

Padrões novos:

1. **Nota é texto.** `NotaTexto` (`api/tipos.ts`) é o texto decimal do servidor. `formatarNota(texto, casas)` (`util/formato.ts`) só troca o ponto pela vírgula e completa as casas do perfil com zeros; não converte em número e não arredonda. Nulo vira "—". Os tipos do quadro e do boletim foram corrigidos para o formato real da API (`id` da disciplina, notas em texto).
2. **Sem corte fixo.** O quadro não colore mais a nota por valor (antes havia um `< 6` fixo). O significado fica em texto: resultado, "ajustada", "Promovido".
3. **Houve ajuste** vem de `ajuste !== null` e `ajuste.valido` (`componentes/nota/MarcaDoAjuste.tsx`); `valido = false` mostra "ajuste a revisar". Nunca se compara `mediaAnual` com `mediaCalculada`.
4. **Expressão.** `valorExibido` (`componentes/nota/formatoDeNota.ts`) escolhe número, conceito ou os dois conforme `perfil.expressao`.
5. **Diálogo de ajuste** (`paginas/quadro/DialogoAjusteNota.tsx`): `<dialog>` modal, foco inicial no campo da nota, Tab preso, `Esc` e "Cancelar" fecham e o foco volta ao botão "Ajustar" (`useDevolverFoco`). O intervalo da API é só informação: nada é comparado no cliente; o texto digitado vai no `PUT` (vírgula por ponto). Só presença é conferida antes de enviar. Erros: `AJUSTE_FORA_DO_LIMITE`, `AJUSTE_FORA_DA_ESCALA`, `AJUSTE_CASAS` e `campos.nota` vão ao campo da nota; `campos.justificativa`, ao da justificativa; os demais (`PERIODO_FINAL_FECHADO`, `AJUSTE_DESLIGADO`, `SEM_NOTA_CALCULADA`, 403, 404) ao aviso do diálogo, e os que mostram dado velho recarregam o quadro. A orientação de LGPD (10.9) fica logo abaixo da justificativa. Salvar troca a célula pela resposta do servidor; retirar (204) busca o quadro de novo.
6. **Justificativa do ajuste (D-65 B, D-68 B).** Quem vê o texto é decisão do servidor: a `justificativa` do quadro e do JSON do boletim vem `null` para quem não é o professor da disciplina nem a coordenação ou a administração. A tela só mostra o que vem (`ajuste.justificativa !== null`), sem rótulo vazio; o arquivo `politicaDaJustificativa.ts` foi removido. `MemoriaDeCalculo` usa os ramos `...SemJustificativa` quando vem `null`. Só o boletim impresso (HTML do servidor) sempre traz o texto.
7. **Painel.** As linhas de referência (barras e evolução) usam `escala.notaMinima` do servidor, com o valor em texto; as casas vêm de `escala.casasDecimais`. A posição na escala é só geometria.
8. **Seletor.** `Periodo` vai de 1 a 6. `useQuantidadePeriodos` lê `GET /anos-letivos` e usa 4 se a resposta não chegar. Nome provisório do período (`util/periodo.ts`): "bimestre" com 4, "período" nos demais, até o M10/M11. `PaginaAvaliacao` e `PaginaConteudo` seguem o mesmo nome.
9. **Textos.** `paginas/quadro/textos.ts`, `paginas/boletim/textos.ts` e `componentes/nota/textos.ts`, prontos para a extração do M10.
10. **Capturas.** O banco de demonstração tem 2026 (4ºB, modelo Brasil, sem ajuste), 2027 (6 períodos, escala 1–10 com tabela, conceito e ajuste da nota final, turmas 2ºC e 6ºC) e 2028 (perfil livre). As capturas de ajuste, diálogo e conceito usam o 6ºC e o 2ºC de 2027 (`beatriz@demo.alcance`); o 4ºB não muda. Telas que listam por ano (turmas) escolhem 2026 na ação do catálogo.

Fica para a T16: o segundo ano letivo do demo (escala 1–10, tabela, conceito, 6 períodos, ajuste ligado) e as capturas de quadro e boletim com conceito, de ajuste fora da regra e do seletor com 6 períodos. Fora do escopo e ainda com "bimestre" fixo: calendário, mapa de calor, cobertura e fechamento de período.

## Telas do M9a — avaliação por prova (T11)

Contrato: [m9-avaliacao-por-prova.md](../arquitetura/marcos/m9-avaliacao-por-prova.md), seções 9, 10 e 12.5. O frontend foi feito contra a seção 9, com a API simulada nos formatos do contrato.

| Rota | Arquivos | Observações |
| --- | --- | --- |
| `/turmas/:turmaId/modalidade` (`turmas.modalidade`) | `paginas/modalidade/` | Seletor por período com o motivo em texto quando travado ("Já tem lançamento: a modalidade não muda", "Fechado"); pesos só na mista, com "soma 1,00" em texto; só coordenação e administração editam (D-87). Os pesos padrão vêm do perfil (`obterPerfilAvaliacao`), nunca do código |
| `/instrumentos` (`instrumentos`) | `paginas/instrumentos/` | Lista por data, formulário e cópia em `DialogoModal`; política de ausência padrão "fica fora" (D-81); mudar peso, máximo ou política com nota lançada pede confirmação ("As médias do período serão recalculadas.") |
| `/notas` (`notas.grade`) | `paginas/notas/` | Grade aluno × instrumento (`GradeNotas`, `CelulaNota` memoizada), fila otimista (`filaNotas.ts`), memória de cálculo (`MemoriaNotas`) e fechamento (`PainelFechamentoNotas`) |
| Admin › Perfil de avaliação | `paginas/admin/perfil/SecaoModalidades.tsx` | Permitidas, padrão (estrutural, "travado" em texto) e pesos padrão da mista (política) |
| Quadro | `paginas/quadro/DetalhePeriodos.tsx`, `DialogoDetalhe.tsx` | Botão "Detalhe" só quando algum período é por notas ou mista; "N de M instrumentos avaliados" no período por notas, nunca "0 de 0 objetivos" |
| Boletim (tela) | `paginas/boletim/MemoriaDeNotas.tsx` | Modalidade de cada período e tabela de instrumentos (`memoriaNotas`) |
| `/avaliacao` | `paginas/avaliacao/` | Com `modalidade: "notas"`, a grade de objetivos fica em leitura, com aviso e link para `/notas` |

Padrões novos:

1. **Nenhuma conta de nota no React.** Média, percentual, faixa, "entra ou não" e as médias por instrumento vêm da API; enquanto o lote não volta, a média da linha e a da coluna mostram "…". Os testes usam respostas cujos valores nenhuma conta local reproduz.
2. **Conferência da nota digitada em centésimos inteiros** (`util/centesimos.ts`, `paginas/notas/interpretar.ts`): recusa acima do máximo ("Máximo 10,0"), mais de 2 casas e texto que não é número, sem ponto flutuante e sem chamar a API. O servidor continua a autoridade. A soma "soma 1,00" dos pesos da mista usa a mesma leitura, só para o texto.
3. **Célula com estado em texto:** número, "Aus.", "Disp." ou vazio (nome acessível "pendente"); campo de 44 × 44 px (`--alvo-toque-minimo`), `inputmode="decimal"`. Teclado: `Enter` desce (no fim da coluna, vai ao topo da próxima), `Tab` avança de instrumento, setas movem entre células, `A` num campo vazio marca ausente, `Alt` + seta para baixo (ou a tecla de menu) abre "Ausente / Dispensar (não estava na turma) / Limpar". A dispensa não tem atalho. O botão "⋯" da célula é o caminho por toque e fica fora da ordem de Tab.
4. **Fila (`FilaNotas`):** janela de 400 ms, um `PUT /notas` por lote; erro de rede ou 5xx mantém a célula como não salva ("Não salvo — tentar de novo"); 4xx volta a célula ao valor anterior com a mensagem do envelope; "Desfazer" grava de novo o valor anterior, mesmo depois de enviado. Ao sair da tela, o que está na fila é enviado.
5. **Fechamento:** `PainelFechamentoNotas` lista `pendenciasNotas` por instrumento; "Marcar ausente" numa prova com política `zero` pede confirmação ("Nesta prova a ausência vale zero", D-88); "Dispensar" grava direto. Pendência de NAV na mista leva à grade de objetivos.
6. **Sem rolagem virtual** na grade de notas: o máximo esperado é 30 alunos × 12 instrumentos (ADR-0013), e a célula é memoizada. Se uma turma passar disso, a skill `componente-grade` pede a virtualização.
7. **Textos:** `paginas/notas/textos.ts`, `paginas/instrumentos/textos.ts`, `paginas/modalidade/textos.ts`, `paginas/boletim/textos.ts` (bloco `T_MEMORIA_NOTAS_BOLETIM`), `paginas/quadro/textos.ts` (`T_DETALHE`) e `paginas/avaliacao/textosM9.ts`, prontos para o dicionário do M10. Ajuda contextual: `web/public/ajuda/notas.md`, `instrumentos.md`, `modalidade.md` e acréscimos em `quadro.md`, `boletim.md` e `avaliacao.md`.
8. **Fora desta tarefa:** capturas e demonstração (T12), exame final, recuperação e informe (M9b e M9c).

## Lacunas conhecidas (próximos marcos)

- O regente (turma com regente) e a coordenação (turma por disciplina) podem alterar nome e turno da turma pela API, mas ainda não há tela para isso: `/admin` continua só leitura para a coordenação.
- A carga horária do vínculo não aparece na interface: a representação da turma ainda não a devolve.

## Ainda não existe (próximos marcos)

Playwright em perfil tablet, axe-core automatizado, fila offline persistente (RNF-11) e navegação completa por teclado na grade de avaliação. A linha de demonstração da amostra já aceita ←/→/Home/End e espaço.
