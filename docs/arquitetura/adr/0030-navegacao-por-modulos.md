# 0030 · A navegação vem de um registro de módulos, e o autoatendimento mora na área da pessoa

- **Situação:** Aceita (desenho; decidida pelo responsável em 2026-12-05)
- **Data:** 2026-12-05
- **Origem:** [entrevista de 2026-12-05](../../produto/entrevistas/2026-12-05-navegacao-e-composicao.md); determinação do responsável: "gere a documentação para que a IA implementadora faça essas alterações agora, antes de começar novos módulos"
- **Marco:** [M23](../marcos/m23-navegacao-e-composicao.md)

> **Antes de mover esta ADR para o índice, confira o número.** Os números 0022 a 0025 não existem nesta pasta nem no índice, e as ADRs 0028 e 0029 estão propostas em [docs/projeto-rh](../../projeto-rh/03-arquitetura/adr-0028-rh-modulo-do-alcance.md) e [docs/projeto-ponto](../../projeto-ponto/03-arquitetura/adr-0029-ponto-modulo-do-alcance.md). Se 0030 estiver tomado em alguma árvore de trabalho, use o próximo livre e atualize as referências.

## Contexto

O cabeçalho tem hoje **16 destinos escritos à mão** em `Cabecalho.tsx`, com `podeVerContraturno`, `podeVerAuditoria` e `podeVerAdministracao` no meio da lista. A 1024 px a barra **quebra em duas linhas**, com "Arquivos" e "Performance" órfãos embaixo — o sinal mais visível de inacabado na interface.

Três forças tornam isso urgente agora, e não depois:

1. **A plataforma vai quadruplicar de tamanho.** Com comunicação, financeiro, ponto e RH, a contagem passa de 45 destinos. Uma lista plana não sobrevive ao segundo módulo, e cada módulo novo escrito no padrão atual acrescenta mais `NavLink` e mais condições ao mesmo arquivo.
2. **Doze dos dezesseis destinos atuais não são destinos.** São **visões do mesmo objeto**: a turma, naquele período, naquela disciplina. O próprio código diz isso — eles carregam `search: navegar`, e dois são `/turmas/:turmaId/…`. Só fazem sentido depois que o contexto foi escolhido.
3. **O que a professora ganha com RH e Ponto não é navegação, é autoatendimento.** O próprio espelho, as próprias férias, os próprios documentos. Os dois desenhos já separam isso (`RH:RFP-AUT-*` e as rotas `/ponto/meu/…`, resolvidas pela sessão).

E duas restrições que descartam a solução óbvia: o produto é usado **em tablet, em pé, com o dedo** — onde `hover` não existe —, e a conformidade WCAG 2.1 AA é requisito (RNF-12), com auditoria por checklist.

## Decisão

1. **A navegação é construída de um registro declarativo de módulos**, em `web/src/navegacao/modulos.ts`. Cada módulo declara chave, rótulo (chave de dicionário, nunca texto solto), ícone, destinos, permissão exigida e a chave que diz se está ligado na escola. O cabeçalho **lê o registro**; nenhum link é escrito à mão.
2. **Três níveis, em duas faixas fixas:**
   - **módulo** — seletor à esquerda, trocado poucas vezes ao dia;
   - **destinos do módulo** — de 3 a 6, na mesma faixa do seletor;
   - **abas do objeto** — só existem quando há um objeto aberto (a turma, um contrato, um funcionário), abaixo da barra de contexto, herdando o contexto dela.
3. **O seletor de módulo abre por clique, nunca por `hover`.** Botão de verdade, com `aria-expanded`, fechamento por `Escape`, navegação por setas e foco devolvido ao botão. A razão é o tablet antes da acessibilidade: num aparelho de toque, menu de `hover` vira um toque que abre e outro que navega.
4. **O autoatendimento mora no menu da pessoa**, junto de trocar senha e sair — não na navegação do sistema. As rotas `/meu/…` do RH e do Ponto entram ali. Consequência pretendida: **a professora não ganha nenhum módulo novo** quando RH e Ponto forem ligados.
5. **A faixa de nível 1 nunca quebra nem rola**, em nenhum perfil, a 1024 px. A faixa de nível 2 **rola na horizontal** quando precisar, com a aba corrente visível. Os dois comportamentos são testados.
6. **Paleta de comandos** (`⌘K` / `Ctrl+K`, e um botão de busca para o toque) dá acesso direto a qualquer destino e a qualquer turma ou aluno. É opcional neste marco e **obrigatória a partir do segundo módulo ligado**.
7. **Módulo desligado ou destino fora do alcance do perfil não aparece, e a rota não existe:** 404, nunca 403, como já vale no servidor ([ADR-0004](0004-autorizacao-por-vinculo.md)). O registro é o mesmo interruptor do lado do cliente, coerente com a [ADR-0026](0026-alcance-comunica-modulo-do-alcance.md), a [ADR-0027](0027-financeiro-modulo-do-alcance.md) e as propostas 0028 e 0029.
8. **A cor da marca é reservada ao que é interativo.** Título de página e cabeçalho de seção passam a tinta neutra. Hoje `brand-100` aparece em texto não clicável, o que quebra o contrato de cor da interface.
9. **O registro é a única fonte da navegação.** Um teste percorre o roteador e falha se existir rota de tela sem entrada correspondente no registro.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Manter a lista plana e deixar quebrar em duas linhas | Já está ruim com 16; com 45 é impraticável |
| Menu que abre ao passar o mouse, agrupando por área | Não há `hover` em tablet; exige equivalente de teclado e gestão de foco que o `:hover` não dá; esconde atrás de dois toques o que é usado todo dia; e é o idioma do aplicativo desktop dos anos 90 |
| Barra lateral fixa com os módulos | Come 240 px dos 1024 justamente nas telas que precisam de largura — a grade da chamada e o quadro de médias. Reavaliar se um dia o alvo principal virar o desktop |
| Mega-menu com todos os destinos | Mesmos problemas do menu de `hover`, com mais área e mais a esconder |
| Um aplicativo por módulo, com troca por link | Perde o contexto compartilhado (turma, período) e obriga a autenticar a navegação entre eles |
| Deixar o autoatendimento como módulo na barra | Faria a professora ganhar dois módulos que ela nunca administra, só consulta sobre si mesma |

## Consequências

- **Positivas:** cada módulo novo custa **uma entrada no registro**, não uma edição no cabeçalho; a barra é estável e previsível por perfil; a acessibilidade vem por construção, num componente só, em vez de 45 links; o interruptor de módulo do cliente passa a ser o mesmo conceito já decidido no servidor; e a paleta de comandos resolve o crescimento sem mexer na barra.
- **Negativas e custos:** um clique a mais para trocar de módulo; o registro vira ponto único de falha e precisa de teste próprio; a refatoração do `Cabecalho.tsx` (255 linhas) acontece agora, com um módulo, em vez de nunca; e o menu da pessoa ganha responsabilidade que hoje não tem.
- **Em aberto, para o contrato do M23:** se "Contraturno" é destino do Pedagógico ou módulo próprio (a proposta é destino, para não dar módulo a quem tem um destino só); como o seletor se comporta quando a escola tem um módulo só (proposta: não aparece); e se a paleta de comandos entra já no M23 ou logo depois.
- **O que muda no código:** `web/src/navegacao/` (nova), `componentes/layout/Cabecalho.tsx` e `.css`, `sessao/permissoes.ts` (ganha o mapa módulo → permissão), `estilos/base.css` e `componentes.css`. **Nenhuma migração, nenhuma rota de API, nenhuma regra de cálculo.**
- **O que muda nos documentos:** este índice, [docs/README.md](../../README.md), [docs/design/README.md](../../design/README.md), [Alcance-Projeto-Visual.md](../../projeto-alcance/projeto-visual/Alcance-Projeto-Visual.md) e `docs/rastreabilidade.md`.
