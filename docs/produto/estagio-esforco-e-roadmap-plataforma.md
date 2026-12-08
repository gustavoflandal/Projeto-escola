# Estágio do projeto, esforço restante e roadmap da plataforma única

> Derivado de: repositório do Alcance no commit `10a4dfc` (branch `feat/m13-email`, 2026-11-22), que contém a versão 1.0 entregue no `main` ([entrega-2026-11-22.md](entrega-2026-11-22.md)); [backlog](backlog-fase-1.md), [roadmap](roadmap.md) e [rastreabilidade](../rastreabilidade.md) desse commit; documentação do Alcance Comunica ([projeto-comunicacao/](../projeto-comunicacao/README.md)); [benchmark com a ClipEscola](benchmark-clipescola.md).
> Pedido do responsável em 2026-11-24 ([entrevista](entrevistas/2026-11-24-plataforma-unica-benchmark.md)): "verifique o estágio em que se encontra o projeto para que possamos mensurar o esforço e alinhar o roadmap", com a premissa de uma **plataforma única, tudo numa só contratação** (D-166).

## 1. Resumo executivo

| Item | Situação em 2026-11-24 |
| --- | --- |
| **Alcance (núcleo pedagógico)** | **Versão 1.0 entregue em 2026-11-22.** Todos os marcos de código da Fase 1, do M0 ao M13, estão implementados. Faltam revisões independentes do M12 e do M13 e a **homologação com a planilha real (M6)**, que depende do responsável e da professora |
| **Alcance Comunica** (comunicação com as famílias) | Documentação completa (estudo, especificação, arquitetura, plano, prompts). **Nenhum código.** Precisa ser conciliada com o `main` (seção 6) |
| **Financeiro** | Documentação em `docs/projeto-financeiro/`, neste repositório (ADR-0027, de 2026-11-25; antes em repositório próprio). **Nenhum código** |
| **Cobertura da ClipEscola** | 8 de 75 funcionalidades implementadas, 13 parciais, 28 especificadas, 21 lacunas, 5 fora por decisão ([benchmark](benchmark-clipescola.md#1-resumo)) |
| **Esforço até a oferta única competitiva** (Alcance + Comunica + Lastro + matrícula) | **26 a 41 dias de trabalho** no ritmo observado, mais a homologação externa do meio de pagamento |
| **Esforço até cobrir tudo o que a referência oferece** | **69 a 114 dias de trabalho** |
| **Bloqueio imediato** | A árvore de trabalho `D:\Projeto-Escolar-Alcance` está **num branch antigo**, com conflito de um stash e com os documentos do Comunica numerados de forma que colidem com o `main` (seção 2.3) |

## 2. Estágio atual

### 2.1 Alcance: marcos

| Marco | Tema | Situação |
| --- | --- | --- |
| M0 a M5 | Fundação, estrutura escolar, chamada e conteúdo, objetivos e avaliação, contraturno (M3b), anexos, médias, boletim e análise mínima | ✅ |
| M6 | Migração e aceite | 🟨 H-601 (extrator) pronto. **H-602 a H-604 dependem do responsável e da professora**: é o critério de saída da Fase 1 |
| M7, M7a, M7b | Períodos de 2 a 6, painel de performance, motor de auditoria | ✅ |
| M8, M8b | Perfil de avaliação, frequência por disciplina | ✅ |
| M9a, M9b, M9c | Prova e mista; recuperação e exame; pendência, informe e conselho de classe | ✅ (2026-11-19 e 20) |
| M10 | Idioma (pt-BR, es-PY, es-AR) e fuso da escola | ✅ (2026-11-20 e 21); dívidas C3 e C6 registradas |
| M11 | Modelos regionais do Paraguai e da Argentina | 🟨 Implementado; **PR pendente** com a saída dos testes; regras dos países "a confirmar" até as escolas responderem |
| M12 | Endurecimento para produção: segundo fator (TOTP), papéis de banco com privilégio mínimo, segredos em arquivo | 🟨 Implementado; **capturas (T10) e revisão de segurança independente (T11) em andamento**. Libera o H-603 |
| M13 | E-mail da coordenação às famílias e aos professores | 🟨 Implementado; **revisão de segurança (T10) em andamento**; capturas suspensas (D-153) |

Pendências do responsável listadas na [entrega](entrega-2026-11-22.md#o-que-fica-com-o-responsável):

1. Homologação M6 (H-602 a H-604).
2. Revisar as decisões tomadas por delegação, **D-100 a D-163**.
3. Decisões abertas: D-21 (retenção da auditoria), D-138, acessibilidade e layout.
4. **Projeto de atualização do layout** (D-153), com as capturas suspensas até lá.
5. Limpar a árvore de trabalho principal (seção 2.3).
6. Limitações conhecidas: Let's Encrypt real e Linux de verdade não testados; IP do cliente no Docker Desktop do Windows; testes do Vitest intermitentes com a máquina carregada.

Rastreabilidade (commit `10a4dfc`): **136 ✅, 11 🟨, 1 ⬜**. Os 🟨 são, em grande parte, as revisões do M11 ao M13 e duas interfaces que a [landing](lacunas-landing-page.md) promete e a tela ainda não oferece (reordenar objetivos, RF-OBJ-03; colar vários objetivos, RF-OBJ-06).

### 2.2 Comunica e Lastro

| Produto ou módulo | Documentado | Código | Condição para começar |
| --- | --- | --- | --- |
| Alcance Comunica | Estudo, especificação (`RFC-`, `RNC-`, `RNFC-`, `CTC-`), arquitetura, modelo de dados, API, segurança e LGPD, plano (MC0 a MC9), decisões `C-01` a `C-25`, prompts | Nenhum | C-15: "depois da Fase 1". O código da Fase 1 está pronto; falta só o M6, que é de calendário ([D-168](#d-168--ordem-do-portfólio-depois-da-versão-10-)) |
| Financeiro | Especificação, regras financeiras, plano e identidade histórica, em `docs/projeto-financeiro/` (ADR-0027) | Nenhum | "Depois da Fase 1 do Alcance" (decidido em 2026-10-26); D-167 |

Três entregas do `main` cumprem pré-requisitos que a documentação do Comunica ainda trata como pendentes:

| O Comunica pede | O `main` já tem |
| --- | --- |
| Segundo fator para administração e coordenação antes de ligar o módulo (`RFC-ACE-10`) | M12, [ADR-0023](../arquitetura/adr/0023-segundo-fator-totp.md) |
| Interface e mensagens bilíngues desde o primeiro marco (`RNC-14`) | M10, [ADR-0022](../arquitetura/adr/0022-idioma-local-e-fuso-da-escola.md) (idioma) |
| E-mail como meio de notificação (`RFC-NOT-01`, `RFC-NOT-06`) | M13, [ADR-0025](../arquitetura/adr/0025-email-da-coordenacao.md): conta de envio cifrada, histórico por destinatário, restrição de contato pedida pela família |

### 2.3 Saúde do repositório

| Achado | Efeito | O que fazer |
| --- | --- | --- |
| A pasta `D:\Projeto-Escolar-Alcance` está no branch **`feat/m9b-recuperacao`**, 223 commits atrás do `feat/m13-email`. O `main` local também está desatualizado (2026-10-27) | Quem abre a pasta vê um projeto do meio do M9b; foi por isso que a documentação do Comunica nasceu sobre uma base antiga | Seguir o passo 5 da [entrega](entrega-2026-11-22.md#o-que-fica-com-o-responsável) e fazer `git pull` do `main` no Gitea |
| `CLAUDE.md`, `docs/design/README.md` e `PaginaPerformance.tsx` com **conflito de stash** (marcadores `<<<<<<<`) | O `CLAUDE.md` que o Claude Code lê está corrompido nessa pasta | Mesmo passo 5 |
| O worktree `D:\alcance-wt-m9b` (branch `feat/m13-email`) aparece como **"prunable"**: a pasta pode não existir mais | O trabalho está seguro no remoto, mas não há cópia de trabalho atual na máquina | `git worktree prune` e trabalhar no `main` atualizado |
| Os documentos do Comunica estão **fora do Git** (`??`) e usam **ADR-0022** e **D-99**, números que no `main` já são do **idioma** (ADR-0022) e de uma **dívida do Vitest** (D-99) | Ao mesclar, dois documentos diferentes teriam o mesmo identificador | **Feito nesta entrega:** renumerados para **ADR-0026** e **D-165** (seção 6). Faltam as entradas nos índices, a aplicar sobre o `main` |
| `.claude/agents/frontend-developer.md` fora do Git | É de outro projeto (PCP-Lev), segundo a entrega | Remover, como diz o passo 5 |

### 2.4 Tamanho e ritmo

| Medida (commit `10a4dfc`) | Valor |
| --- | ---: |
| Go de produção (linhas) | 55.391 |
| Go de teste (linhas) | 61.657 |
| Funções de teste Go | 1.156 |
| TypeScript/React de produção (linhas) | 43.955 |
| Arquivos de teste do frontend (Vitest) | 99, com 976 testes |
| Migrações | 25 |
| Rotas da API | 142 |
| ADRs | 25 |
| Decisões registradas | D-01 a D-164 |
| Commits | 516 |
| **Dias com commits** | **11** (26, 27 e 29/10; 13, 14, 15, 19, 20, 21 e 22/11) |

Ritmo observado: cerca de **20 marcos em 11 dias de trabalho**, isto é, de **0,5 a 1,5 dia por marco** com contrato escrito antes, testes primeiro e revisores independentes. É um ritmo alto, possível porque cada marco tem contrato fechado e a equipe de agentes trabalha em paralelo. **As estimativas da seção 4 usam esse ritmo e valem só se ele se mantiver.**

## 3. O que a premissa "plataforma única" muda

1. **O pacote vendido é Alcance + Comunica + Lastro.** Nenhum dos três é "opcional" do ponto de vista comercial. O Comunica continua podendo ser desligado por escola (ele expõe a instância à internet), mas vem incluído.
2. **A integração entre os três sobe de prioridade.** O roadmap atual deixa o acoplamento do Lastro (identidade única, cadastro do aluno uma vez só) para a Fase 2 do Lastro. Na oferta única, uma escola que contrata não pode cadastrar o aluno duas vezes: o acoplamento entra no **primeiro corte comercial** ([D-167](#d-167--como-o-lastro-entra-na-contratação-única-)).
3. **A secretaria acadêmica entra no escopo.** A ClipEscola não substitui o sistema de gestão da escola; a oferta única só substitui "tudo" se tiver histórico escolar, documentos oficiais e matrícula (BC-02, BC-09, BC-14).
4. **Implantação e suporte viram parte do produto** (BC-20): contratar tudo de uma vez só funciona se a escola começa a usar rápido.

## 4. Esforço restante

### 4.1 Método

- Unidade: **dia de trabalho** do responsável com o Claude, no ritmo da seção 2.4.
- Faixa: o menor valor supõe contrato sem surpresa; o maior, uma rodada extra de perguntas e de correções de revisão.
- Fora da conta: o tempo de **dependências externas** (escola, professora, banco ou intermediador de pagamento, lojas de aplicativos), mostrado à parte.
- Para comparar: o M10 (idioma em todas as telas) levou cerca de 1,5 dia; o M12 e o M13, cerca de 1 dia cada.

### 4.2 Por onda

| Onda | Conteúdo | Dias de trabalho | Dependência externa |
| --- | --- | ---: | --- |
| **0 · Fechar a versão 1.0** | Limpeza da árvore; revisões T10/T11 do M12 e T10 do M13; PR do M11; reordenar e colar objetivos (RF-OBJ-03, 06); projeto de layout (D-153) e capturas; revisão das decisões delegadas pelo responsável | **5 a 8** | **M6:** carga, conferência das 144 notas e **um período em paralelo** com a planilha (calendário: do início do ano letivo de 2027 até o fim do 1º período) |
| **1 · Canal oficial** | Comunica Fase 1 (MC0 a MC9), sobre o M13; BC-01 ocorrências; BC-09 atualização cadastral; BC-20 roteiro de implantação e suporte | **9 a 13** | Piloto de um mês numa turma (MC9); revisão de segurança externa |
| **2 · Financeiro e matrícula** | Lastro Fase 1 (planos, contratos, parcelas, boleto e Pix, baixa, portal do responsável); Lastro Fase 2 (identidade única, contrato de leitura e eventos); BC-14 matrícula e rematrícula online com aceite eletrônico | **12 a 20** | Credenciamento e homologação com banco ou intermediador de pagamento (**4 a 8 semanas**, em paralelo) |
| **3 · Rotina da escola** | Comunica Fase 2 (espaço da turma, calendário, saída, enquetes); BC-03, 04, 05, 06, 07, 08, 10, 12 | **10 a 17** | Parecer LGPD sobre dados de saúde (BC-06) |
| **4 · Janela pedagógica e secretaria** | Comunica Fase 3 (boletim e frequência para a família, avisos do Lastro); BC-02 secretaria acadêmica; Lastro Fase 3 (régua, acordos, cartão, conciliação, painéis, NFS-e); BC-18 API e importação | **12 a 20** | Modelos oficiais de histórico por país; NFS-e por município; credenciamento de cartão |
| **5 · Comércio e expansão** | BC-16 loja; BC-17 lista de materiais; BC-15 captação; BC-19 várias unidades; BC-11 sala de aula virtual; BC-13 WhatsApp e SMS; aplicativo nas lojas | **21 a 36** | Parcerias comerciais; revisão da Apple e do Google; provedor de WhatsApp |
| **Total** | | **69 a 114** | |

### 4.3 Marcos de negócio

| Marco | Ondas | Dias de trabalho acumulados | Com 2 dias/semana | Com 3 dias/semana (ritmo observado) |
| --- | --- | ---: | --- | --- |
| **A · Paridade com o pacote de entrada da ClipEscola** (Agenda Digital + Diário de Classe) | 0 + 1 | 14 a 21 | de 12/01 a 06/02/2027 | de 27/12/2026 a 12/01/2027 |
| **B · Oferta única vendável** (+ cobrança, identidade única, matrícula online) | + 2 | 26 a 41 | de 23/02 a 17/04/2027 | de 24/01 a 28/02/2027 |
| **C · Paridade com os módulos principais da referência** | + 3 e 4 | 48 a 78 | de 11/05 a 24/08/2027 | de 16/03 a 25/05/2027 |
| **D · Cobertura total** | + 5 | 69 a 114 | de 24/07 a 28/12/2027 | de 04/05 a 17/08/2027 |

> As datas partem de 24/11/2026 e **não incluem** as dependências externas da tabela 4.2 nem férias. A homologação do M6 corre em paralelo e só termina no fim do 1º período de 2027, seja qual for o ritmo.

### 4.4 Riscos para a estimativa

| Risco | Efeito | Mitigação |
| --- | --- | --- |
| O ritmo de 2026-11 não se repete (disponibilidade do responsável, marcos menos fechados) | Estimativas dobram | Medir os dias reais por marco e recalibrar a cada onda |
| O Lastro depende de um banco ou intermediador que não cabe no desenho | Onda 2 atrasa | Escolher o primeiro intermediador antes do contrato do marco (L-05) |
| O Comunica abre a instância à internet | Exige revisão de segurança externa antes do piloto | Já previsto no MC9; M12 já entregou o segundo fator |
| Dados de saúde e de menores (BC-06, BC-07) | Risco jurídico | Parecer LGPD antes do contrato do marco |
| Regras do Paraguai e da Argentina não confirmadas | M11 e BC-02 parados para esses países | Questionários já existem; não vender lá antes das respostas |

## 5. Roadmap proposto da plataforma única

```mermaid
flowchart LR
    O0["Onda 0<br/>Fechar a 1.0<br/>+ M6 em paralelo"] --> O1["Onda 1<br/>Canal oficial<br/>(Comunica F1)"]
    O1 --> O2["Onda 2<br/>Financeiro e matrícula<br/>(Lastro F1 + F2)"]
    O2 --> O3["Onda 3<br/>Rotina<br/>(Comunica F2)"]
    O3 --> O4["Onda 4<br/>Janela pedagógica<br/>e secretaria"]
    O4 --> O5["Onda 5<br/>Comércio e expansão"]
    O1 -. marco A .-> A((A))
    O2 -. marco B .-> B((B))
    O4 -. marco C .-> C((C))
    O5 -. marco D .-> D((D))
```

Princípios da ordem:

1. **Comunicação antes de dinheiro.** O pacote de entrada da referência é comunicação + diário; o Comunica reaproveita o que o Alcance já tem e é o que a família vê todo dia.
2. **Acoplar o Lastro junto com a Fase 1 dele.** Na oferta única, o cadastro duplicado não é aceitável.
3. **Antecipar a janela pedagógica se a venda pedir.** O boletim para a família está na Fase 3 do Comunica, mas a referência oferece no pacote de entrada; a [D-168](#d-168--ordem-do-portfólio-depois-da-versão-10-) propõe trazê-lo para a Onda 3.
4. **Cada onda termina com um piloto.** Nada vai à escola seguinte sem uma escola real usar por um ciclo.

Com as respostas às perguntas D-167 a D-173, este roadmap substitui as seções "Alcance" e "Lastro" do [roadmap.md](roadmap.md), que hoje tratam os produtos em separado.

## 6. Conciliação da documentação do Comunica com o `main`

A documentação do Comunica foi escrita em 2026-11-22 sobre a árvore antiga (seção 2.3). O que foi feito em 2026-11-24 e o que falta:

| Item | Antes | Depois | Situação |
| --- | --- | --- | --- |
| ADR do Comunica | `0022-alcance-comunica-modulo-do-alcance.md` (colide com a ADR-0022 de idioma do `main`) | **`0026-alcance-comunica-modulo-do-alcance.md`**, e todas as citações em `docs/projeto-comunicacao/`, na entrevista de 2026-11-22 e na própria ADR | ✅ renomeado |
| Decisão do módulo | D-99 (colide com a D-99 do Vitest no `main`) | **D-165** | ✅ citações trocadas |
| `docs/README.md`, `docs/arquitetura/adr/README.md`, `docs/produto/decisoes-pendentes.md` | Linhas do Comunica acrescentadas sobre as versões antigas desses arquivos (modificações locais) | Descartar essas modificações locais e aplicar as entradas da seção 7 sobre o `main` | ⏳ depois da limpeza |
| Pré-requisitos já cumpridos | `RFC-ACE-10` e o README do Comunica tratam o segundo fator e as pendências da ADR-0010 como pendentes | Atualizar para "cumprido pelo M12" | ⏳ no contrato do MC0 |
| E-mail | Especificação do Comunica prevê o próprio envio de e-mail | Reaproveitar a conta de envio, o histórico e a restrição de contato do M13 ([D-174](#d-174--comunica-e-o-e-mail-da-coordenação-m13-)) | ⏳ no contrato do MC0 |

Comandos para limpar a árvore **sem perder** os documentos novos (todos estão fora do Git e sobrevivem à troca de branch):

```powershell
cd D:\Projeto-Escolar-Alcance
git reset -q
git checkout HEAD -- CLAUDE.md docs/design/README.md web/src/paginas/painel-performance/PaginaPerformance.tsx
git checkout HEAD -- docs/README.md docs/arquitetura/adr/README.md docs/produto/decisoes-pendentes.md
Remove-Item .claude/agents/frontend-developer.md
git fetch origin
git checkout main
git pull
git worktree prune
```

Depois, aplicar a seção 7 e os índices (prompt da seção 8).

## 7. Entradas para decisoes-pendentes.md (D-165 a D-174)

> Redigidas para colar no `decisoes-pendentes.md` do `main`, que termina na D-164. Se o `main` já tiver passado da D-164, renumere na ordem.

### Linhas da tabela "Resumo"

```markdown
| D-165 | Módulo de comunicação escola ↔ família (pais, professores e coordenação) | 🟢 (2026-11-22): chama-se **Alcance Comunica** e é **parte do Alcance**, não outro produto ([ADR-0026](../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md)); documentação em [projeto-comunicacao/](../projeto-comunicacao/README.md); APK por link, sem loja. Registrada antes como D-99 numa árvore antiga e renumerada em 2026-11-24 |
| D-166 | Plataforma única: tudo numa só contratação | 🟢 (2026-11-24): Alcance, Comunica e Lastro são vendidos como uma plataforma só, ao contrário da referência de mercado, que vende por módulo ([benchmark](benchmark-clipescola.md)) |
| D-167 | Como o Lastro entra na contratação única | 🟡 Antes do contrato do primeiro marco do Lastro |
| D-168 | Ordem do portfólio depois da versão 1.0 | 🟡 Antes do MC0 do Comunica |
| D-169 | Quais lacunas do benchmark (BC-01 a BC-20) entram, e em que onda | 🟡 Antes da Onda 1 |
| D-170 | Hospedagem na oferta única e redes com várias unidades | 🟡 Antes da primeira venda |
| D-171 | Sala de aula virtual e aulas ao vivo | 🟡 Antes da Onda 5 |
| D-172 | Dados de saúde do aluno (alergias, medicamentos, atestados) | 🟡 Antes da Onda 3 |
| D-173 | WhatsApp, SMS e captação de alunos | 🟡 Antes da Onda 5 (dialoga com a C-10) |
| D-174 | Comunica e o e-mail da coordenação (M13) | 🔧 Técnica: resolvida no contrato do MC0 |
```

### D-165 · Módulo de comunicação escola ↔ família 🟢

Conteúdo da antiga D-99 da árvore de 2026-11-22, com a ADR renumerada:

- **Pedido (2026-11-22):** documentação para o desenvolvimento do aplicativo de comunicação acessado por pais, professores e coordenação, numa pasta nova com documentação e prompts.
- **Nome (2026-11-22): Alcance Comunica.** "Clip Escola" era nome de trabalho; ClipEscola é marca de uma plataforma existente. No código, `comunica`.
- **Natureza (2026-11-22): parte do Alcance.** Mesmo repositório, binário e banco; diferente do Lastro. Registrado na [ADR-0026](../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md): módulo desligado por padrão, com conta, sessão e rotas da família separadas das da equipe.
- **Aplicativo e ordem (2026-11-22):** um só aplicativo web, empacotado como APK para Android e instalado pela tela inicial no iPhone (C-03); começa depois da Fase 1 do Alcance (C-15), revisto na D-168.
- **Em aberto:** perguntas `C-` do módulo ([decisões](../projeto-comunicacao/04-projeto/decisoes-pendentes.md)).
- **Renumeração (2026-11-24):** a D-99 e a ADR-0022 já existiam no `main` com outro assunto; os identificadores do Comunica passaram a D-165 e ADR-0026 ([estágio, seção 6](estagio-esforco-e-roadmap-plataforma.md#6-conciliação-da-documentação-do-comunica-com-o-main)).
- **Origem:** [entrevista de 2026-11-22](entrevistas/2026-11-22-modulo-comunicacao.md).

### D-166 · Plataforma única: tudo numa só contratação 🟢

- **Decisão (2026-11-24):** "O nosso projeto é uma plataforma única que deverá oferecer todas as funcionalidades disponíveis em uma só contratação, diferentemente do concorrente que oferece por módulos."
- **Consequências:**
  - o pacote é Alcance + Comunica + Lastro; o Comunica continua com chave por escola, por segurança, mas vem incluído;
  - o acoplamento do Lastro (identidade única, cadastro uma vez só) sobe para o primeiro corte comercial (D-167);
  - a secretaria acadêmica e a matrícula online entram no escopo (BC-02, BC-09, BC-14);
  - implantação e suporte passam a fazer parte do produto (BC-20);
  - o roadmap passa a ser por ondas da plataforma ([estágio, seção 5](estagio-esforco-e-roadmap-plataforma.md#5-roadmap-proposto-da-plataforma-única)).
- **Não muda:** a separação entre pedagógico e financeiro (regra inegociável 13, ADR-0007), a autorização por vínculo e o isolamento da área da família.
- **Origem:** [entrevista de 2026-11-24](entrevistas/2026-11-24-plataforma-unica-benchmark.md).

### D-167 · Como o Lastro entra na contratação única 🟡

**Exemplo:** a escola assina um contrato só. A secretária cadastra o aluno A01 no Alcance. Ela precisa cadastrá-lo de novo no financeiro? A família entra com a mesma senha no aplicativo e no portal de pagamento?

| Opção | O que é | Prós | Contras |
| --- | --- | --- | --- |
| **A** | O Lastro continua **produto técnico separado** (repositório, banco e programa próprios, ADR-0007 e ADR-0021), mas é **entregue junto**: um pacote de instalação, um login (OIDC, com o Alcance como provedor, L-03), uma marca guarda-chuva. O acoplamento (Fase 2 do Lastro) entra junto com a Fase 1 dele | Mantém a separação pedagógico × financeiro que já está desenhada e testável; nenhum documento do Lastro precisa ser refeito | Duas bases e dois programas para operar; a integração precisa estar pronta antes da primeira venda |
| **B** | O Lastro vira **módulo do Alcance**, como o Comunica (mesmo repositório, programa e banco) | Uma instalação só; nenhuma integração | Revoga a ADR-0007 e a ADR-0021; a separação passa a depender só de disciplina de código; o desenho do Lastro precisa ser revisto |

**Recomendação: A.** A oferta única é uma decisão comercial e de experiência; ela não exige juntar os bancos. O que muda é a ordem: o acoplamento deixa de ser fase posterior. A venda do Lastro sozinho (L-06) deixa de ser prioridade.

### D-168 · Ordem do portfólio depois da versão 1.0 🟡

**Exemplo:** o código da Fase 1 está pronto e o M6 só termina no fim do 1º período de 2027. Começamos o Comunica agora, enquanto o M6 corre, ou esperamos?

| Opção | O que é |
| --- | --- |
| **A** | Onda 0 e, logo em seguida, **Comunica MC0 já**, em paralelo ao M6 (a C-15 fica cumprida pelo código da Fase 1); depois o Lastro |
| **B** | Lastro antes do Comunica |
| **C** | Esperar o fim do M6 para começar qualquer produto novo |

**Recomendação: A**, e também trazer a **janela pedagógica** (boletim e frequência para a família, hoje na Fase 3 do Comunica) para junto da Fase 2 dele, porque a referência a oferece no pacote de entrada. O M6 depende da professora e do calendário, não do desenvolvimento.

### D-169 · Quais lacunas do benchmark entram, e em que onda 🟡

A proposta está na [seção 5 do benchmark](benchmark-clipescola.md#5-lacunas-sem-documento-bc-nn): BC-01, BC-09 e BC-20 na Onda 1; BC-14 na 2; BC-03 a 08, 10 e 12 na 3; BC-02 e BC-18 na 4; BC-11, 13, 15 a 17 e 19 na 5. **Recomendação:** aprovar a proposta e revisar a Onda 5 com a primeira escola cliente.

### D-170 · Hospedagem na oferta única e redes com várias unidades 🟡

**Exemplo:** uma escola contrata a plataforma e não tem servidor nem quem cuide dele. E uma rede com cinco unidades quer ver todas num painel.

| Opção | O que é |
| --- | --- |
| **A** | Manter **uma instância por escola** (ADR-0008) e oferecer, dentro do contrato, a **hospedagem gerenciada** por nós (uma instância por escola numa VPS nossa), além da instalação na escola. Rede: uma instância por unidade, com painel consolidado depois (BC-19) |
| **B** | Passar a **multi-inquilino** (várias escolas num banco) |

**Recomendação: A** agora. A ADR-0008 continua valendo e o isolamento entre escolas fica físico. B só com demanda real de redes, por ADR.

### D-171 · Sala de aula virtual e aulas ao vivo 🟡

| Opção | O que é |
| --- | --- |
| **A** | Fora do produto: o espaço da turma aceita **link** para a ferramenta que a escola já usa (sala virtual ou videochamada) |
| **B** | Atividades com entrega e correção dentro do Comunica (Onda 5 ou depois) |

**Recomendação: A**, revisada na Onda 5. É o item mais caro da lista e o menos ligado ao núcleo do Alcance.

### D-172 · Dados de saúde do aluno 🟡

**Exemplo:** a família de A04 informa alergia a amendoim e envia um atestado. A escola guarda isso no sistema?

| Opção | O que é |
| --- | --- |
| **A** | Não guardar ficha de saúde: o atestado chega como anexo de conversa ou comunicado, com a retenção do Comunica |
| **B** | Ficha de saúde do aluno (alergias, medicamentos, contatos de emergência, atestados), visível só a quem a escola autorizar, com base legal registrada, auditoria de cada leitura, nunca em notificação |

**Recomendação: B**, depois de um parecer do `seguranca-lgpd`. Alergia é informação de segurança do aluno; deixá-la solta em conversas é pior para a proteção do dado.

### D-173 · WhatsApp, SMS e captação de alunos 🟡

Complementa a [C-10](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-10--whatsapp-e-sms). **Recomendação:** manter fora até a Onda 5. Quando entrar, começar por **aviso sem conteúdo** por SMS ou WhatsApp oficial ("Nova mensagem da escola"), com a mesma regra do push (`RNC-06`). A captação (funil de interessados, atendimento por redes sociais) fica para depois, com a primeira escola que pedir.

### D-174 · Comunica e o e-mail da coordenação (M13) 🔧

O M13 já entrega o envio de e-mail da coordenação aos responsáveis, com conta de envio cifrada, histórico por destinatário, restrição de contato e guarda de 5 anos. **Decisão técnica:** o Comunica reaproveita esse correio, o histórico e a restrição de contato; o "Escrever" do M13 passa a ser um dos meios do comunicado. O contrato do MC0 registra como os dois convivem e quais telas mudam. Não depende do responsável.

## 8. Como retomar com o Claude Code

> **Atualização de 2026-11-24:** as funcionalidades novas (BC-01 a BC-20) estão especificadas em [docs/projeto-plataforma/](../projeto-plataforma/README.md), com plano (M14 a M22, MC10 a MC14), perguntas `PU-` e prompts. O prompt 1 abaixo foi substituído pelo [prompt 00 daquela pasta](../projeto-plataforma/prompts/00-conciliar-com-o-main.md), que também indexa a pasta nova.

**Prompt 1 — conciliar e indexar** (depois dos comandos da seção 6):

```text
Leia docs/produto/estagio-esforco-e-roadmap-plataforma.md (seções 6 e 7) e docs/produto/benchmark-clipescola.md.
No main atualizado:
1. Acrescente a decisoes-pendentes.md as linhas e as seções D-165 a D-174 da seção 7, sem alterar as existentes.
2. Acrescente ao docs/README.md: a linha de docs/projeto-comunicacao/ (com D-165 e ADR-0026), o benchmark, o estágio e as entrevistas de 2026-11-22 e 2026-11-24.
3. Acrescente a ADR-0026 ao docs/arquitetura/adr/README.md.
4. No roadmap.md, acrescente uma seção "Plataforma única (D-166)" que aponte para o estágio, marcada como proposta até as respostas da D-167 a D-173.
5. Na documentação do Comunica, marque RFC-ACE-10 e as pendências da ADR-0010 como cumpridas pelo M12, e registre a D-174.
Use a skill documentar. Faça um commit só de documentação, em Conventional Commits.
```

**Prompt 2 — responder às perguntas** (com o responsável):

```text
Apresente-me as decisões D-167 a D-173, uma por vez, em linguagem de negócio, com o exemplo e a recomendação. Registre cada resposta na própria decisão e na entrevista do dia, e atualize o roadmap da plataforma.
```

**Prompt 3 — começar a Onda 1** (depois da D-168):

```text
Siga docs/projeto-comunicacao/prompts/03-contrato-de-marco.md para escrever o contrato do MC0 em docs/arquitetura/marcos/mc0-area-da-familia.md, levando em conta a D-174 (reaproveitar o correio do M13) e o segundo fator do M12. Inclua no plano as lacunas BC-01 (ocorrências) e BC-09 (atualização cadastral) como marcos próprios, com contrato antes do código.
```
