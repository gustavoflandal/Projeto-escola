# Entrevista — navegação, composição da interface e identidade do portfólio

- **Data:** 2026-12-05
- **Com:** responsável pelo projeto
- **Origem:** conversa sobre padronizar a identidade visual do portfólio sob a marca SyncroFin, que derivou para a composição da interface do Alcance e para a navegação da plataforma
- **Resultado:** [ADR-0030](../../arquitetura/adr/0030-navegacao-por-modulos.md) e o [contrato do M23](../../arquitetura/marcos/m23-navegacao-e-composicao.md)

## 1. Identidade visual do portfólio

O responsável levantou padronizar a identidade dos sistemas sob a marca **SyncroFin**, tomando como referência o SyncroFin Enterprise.

**Medição feita no código (2026-12-05):** o Alcance tem 179 tokens gerados de `docs/design/tokens.json`, 1.788 usos de `var(--…)` no CSS, **zero** cores literais no CSS fora do arquivo gerado e **zero** nos `.tsx`. O Enterprise é Tailwind 4 + shadcn/ui, com o tema inteiro num `index.css` de 221 linhas e a aparência em classes utilitárias espalhadas por 239 componentes.

| Decisão | Registro |
| --- | --- |
| **A paleta do Alcance fica** | O responsável: "eu gosto da paleta de cores do alcance". Creme, tinta quente e verde-petróleo permanecem |
| **Adotar Tailwind e shadcn no Alcance: descartado** | Contraria a ADR-0001, reescreve 6.267 linhas de CSS, descarta o pipeline `tokens.json → tokens.css` e, com ele, o teste de contraste. 6 a 10 semanas, ganho funcional zero |
| **O que não agradou foi a suíte de componentes** | "não gosto muito da suith de componentes, não os acho muito elegantes" |
| **Repintura na linguagem do SyncroFin: adiada** | Não foi decidida. Se um dia acontecer, vem **depois** da composição, para não regerar as capturas duas vezes |

## 2. Composição da interface

Análise das capturas de `docs/telas/` (painel, chamada e quadro de médias) e da camada de componentes. Conclusão apresentada e aceita: **a fundação está boa — tokens, estados, acessibilidade e a revisão de 2026-10-29. O que pesa é a composição.**

Seis pontos, todos aceitos:

1. O cartão virou recipiente padrão: 24 caixas idênticas no painel, 11 na chamada, com 48 botões repetidos.
2. A navegação é uma faixa de 12 a 16 abas que quebra em duas linhas.
3. Três `select` nativos e um `input[type=date]` nativo no topo de toda tela.
4. Ação de linha repetida como botão contornado, dezenas de vezes.
5. A tabela é uma grade completa, e o dado que decide reprovação por frequência não tem nenhuma ênfase.
6. Dois defeitos: a barra de totais da chamada cobre os alunos 3 e 4, e o cabeçalho de grupo do quadro sai cortado ("Língua Ingles").

Mais um achado aceito: **a cor da marca está em texto não interativo** (títulos de seção), o que quebra o contrato de cor.

**Direção aprovada:** "o diário, não o painel" — estrutura por régua e alinhamento em vez de caixa, com a célula de estado (`A`/`NA`/`NAV`, `P`/`F`/`FJ`) como elemento assinatura. Maquete das telas de chamada e quadro de médias apresentada no canvas de design, com os tokens atuais. Resposta do responsável: **"gostei muito do resultado proposto"**.

## 3. Navegação

**Pergunta do responsável:** com muitos destinos, como evitar a quebra em várias linhas? Adotar uma barra de menus por área, que abre ao passar o mouse?

**Resposta da equipe, aceita:** não por `hover` — o produto é usado em tablet, onde `hover` não existe, e menu de `hover` exige equivalente de teclado e gestão de foco que ele não dá. Além disso esconde atrás de dois toques o que é usado todo dia.

**Restrição acrescentada pelo responsável, que mudou a proposta:** "lembre-se que ainda estamos só no pedagógico, posteriormente teremos comunicação, financeiro, ponto e rh". Com os cinco módulos, a plataforma passa de 45 destinos, e uma barra de cinco itens não sobreviveria.

**Estrutura acordada:** três níveis (módulo → destinos do módulo → abas do objeto), registro declarativo de módulos no lugar dos links escritos à mão, e o autoatendimento no menu da pessoa — de modo que a professora não ganhe módulo nenhum quando RH e Ponto entrarem. Detalhes na [ADR-0030](../../arquitetura/adr/0030-navegacao-por-modulos.md).

## 4. Determinação final

> "Gere a documentação para que a IA implementadora faça essas alterações **agora, antes de começar novos módulos**."

Daí o marco [M23](../../arquitetura/marcos/m23-navegacao-e-composicao.md), que precede o financeiro, o Comunica, o RH e o Ponto.

## 5. Item a registrar em decisoes-pendentes.md

A equipe **não numerou** o item: os títulos deste arquivo vão até `D-99`, mas `D-100` e `D-138` a `D-176` são citados em outros documentos, o que indica itens em árvores de trabalho não visíveis aqui. A IA implementadora deve abrir o item com o **próximo número livre**, no formato:

> **D-nn · Navegação por módulos e composição da interface** 🟢 — Decidido em 2026-12-05: três níveis de navegação, registro de módulos, autoatendimento na área da pessoa, nenhum menu por `hover`, e a composição "o diário, não o painel". Paleta do Alcance mantida; adoção de Tailwind/shadcn descartada. Origem: esta entrevista. ADR-0030, marco M23.
