# Benchmark — ClipEscola × plataforma Alcance

> Derivado de: site público da ClipEscola (páginas listadas em "Fontes", consultadas em 2026-11-24); estado do repositório do Alcance no commit `10a4dfc` (branch `feat/m13-email`, 2026-11-22), que reproduz o `main` entregue como versão 1.0 ([entrega-2026-11-22.md](entrega-2026-11-22.md)); documentação do Alcance Comunica ([projeto-comunicacao/](../projeto-comunicacao/README.md)); fronteira do Lastro ([ADR-0007](../arquitetura/adr/0007-lastro-produto-separado.md), [ADR-0021](../arquitetura/adr/0021-lastro-em-repositorio-proprio.md), [roadmap](roadmap.md)).
> Pedido do responsável em 2026-11-24 ([entrevista](entrevistas/2026-11-24-plataforma-unica-benchmark.md)): analisar a ClipEscola, comparar com o Alcance e verificar se atendemos todas as funcionalidades do sistema de referência, considerando que **o nosso produto é uma plataforma única, com tudo numa só contratação**, ao contrário do concorrente, que vende por módulos ([D-166](#entradas-para-decisoes-pendentesmd)).

## 1. Resumo

| Pergunta | Resposta curta |
| --- | --- |
| Atendemos hoje todas as funcionalidades da ClipEscola? | **Não.** Atendemos, com código pronto, o equivalente ao **Diário de Classe** dela (e bem mais do que ele). Comunicação com as famílias, financeiro e matrícula estão **especificados, sem código**. Há **20 lacunas** (`BC-01` a `BC-20`) que não estão em nenhum documento do projeto |
| Onde somos mais fortes | Avaliação pedagógica (objetivos, provas, mista, recuperação, exame, conselho), perfil regional Brasil/Paraguai/Argentina, bilíngue, auditoria com cadeia de integridade, painel pedagógico, contraturno, supervisão da coordenação sobre o que o professor envia às famílias |
| Onde a ClipEscola está à frente | App da família em produção, cobrança (boleto, Pix, cartão, régua), matrícula com assinatura digital, educação infantil (rotina do bebê), loja, lista de materiais, integrações com mais de 100 sistemas, redes com várias unidades |
| O que muda com a "contratação única" | A ClipEscola **não substitui o sistema de gestão da escola**: ela se integra a ele. Para vender tudo numa só contratação, o Alcance precisa cobrir também a parte de secretaria (histórico escolar, documentos, matrícula), que a ClipEscola deixa para o sistema de gestão (lacunas `BC-02`, `BC-09`, `BC-14`) |

Contagem da matriz da seção 4 (75 funcionalidades da referência):

| Situação | Quantidade | % |
| --- | ---: | ---: |
| ✅ Implementado | 8 | 11% |
| 🟨 Parcial | 13 | 17% |
| 📄 Especificado, sem código | 28 | 37% |
| ❌ Lacuna, sem documento | 21 | 28% |
| ⛔ Fora do escopo por decisão registrada | 5 | 7% |

> Leitura: **65% das funcionalidades da referência já têm dono e desenho** no projeto (✅ + 🟨 + 📄). As 8 implementadas são justamente as do Diário de Classe, onde o Alcance vai além da referência. O esforço maior não é desenhar: é **construir o Comunica e o Lastro**, que estão só no papel. Ver o [estágio e o esforço](estagio-esforco-e-roadmap-plataforma.md).

## 2. Como a ClipEscola se organiza

A ClipEscola se apresenta como plataforma de transformação digital para escolas, com um aplicativo único para famílias, professores e gestão (Android, iOS e navegador). O preço **não é publicado**: depende do número de alunos, dos **módulos escolhidos** e do segmento, e sai de uma proposta comercial. Em novembro de 2026 havia uma promoção de R$ 1 por aluno nos primeiros 12 meses para o pacote **Agenda Digital + Diário de Classe**, o que indica que esse é o núcleo de entrada da oferta. O app é gratuito para as famílias; quem paga é a escola.

| Módulo da ClipEscola | O que cobre | Equivalente na plataforma Alcance |
| --- | --- | --- |
| **Agenda Digital** (agenda de recados, comunicados) | Comunicação escola → família, mural, calendário, autorizações, enquetes, formulários, educação infantil | **Alcance Comunica** (módulo do Alcance, só documentado) e, hoje, o **e-mail da coordenação** (M13) |
| **Diário de Classe** | Chamada, conteúdo, notas, ocorrências, boletim, histórico, diário impresso | **Alcance** (núcleo, implementado) |
| **Sala de Aula** | Conteúdos, atividades e avisos por turma e disciplina, com controle de entrega; aulas ao vivo | Mural da turma do Comunica (Fase 2, só leitura); o ambiente virtual de aprendizagem está **fora** do escopo |
| **Entrada e Saída** | Aviso de chegada do responsável, autorização de saída, saída sozinho ou antecipada, histórico | Autorização de saída do Comunica (Fase 2, sem equipamento) |
| **ClipPag** (gestão de pagamentos) | Boleto, Pix, QR dinâmico, cartão em até 12x, link de pagamento, régua de cobrança, conciliação | **Módulo financeiro** do Alcance (só documentado; ADR-0027) |
| **Matrícula Online** | Contrato pelo app, assinatura digital, taxa de matrícula, rematrícula, captação de alunos | Lastro (contratos) + lacuna `BC-14` (assinatura e fluxo) + `BC-15` (captação) |
| **ClipMarket** (loja online) | Uniformes, materiais, ingressos com QR, estoque, repasse, nota fiscal de serviço | Lacuna `BC-16` |
| **Lista de Materiais** | Lista montada pela secretaria, checklist da família, comparador de preços e compra em loja parceira | Lacuna `BC-17` |
| **Atendimento Multicanal** | Atendimento por app, WhatsApp, redes sociais e chat do site num só lugar, ligado à captação | Fora por ora ([C-10](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-10--whatsapp-e-sms)); lacuna `BC-15` |
| **Comunicação Interna** | Avisos e conversa entre os colaboradores, separados da família | Lacuna `BC-10` |
| **Login Unificado** e **Integrações** | Um login para todos; API aberta e integração com mais de 100 sistemas de gestão | Login único da equipe ✅; família com conta própria (ADR do Comunica); lacuna `BC-18` (API e importação) |
| **ClipRegistros** | Rotina de bebês e crianças pequenas | Lacuna `BC-07` |
| **Clip Condicional** | Reforço do aviso só para quem não leu | Especificado (`RFC-COM-09`) |

Segmentos atendidos pela referência: educação infantil, ensino fundamental e médio, cursos de idiomas, redes com várias unidades e, numa versão própria, ensino superior e técnico. Implantação com configuração inicial pela equipe deles em cerca de 2h30 e suporte humano em horário comercial.

## 3. Diferença de modelo comercial

| Aspecto | ClipEscola | Plataforma Alcance (decisão de 2026-11-24) |
| --- | --- | --- |
| Venda | Por módulo, com proposta comercial | **Uma contratação, tudo incluído** ([D-166](#entradas-para-decisoes-pendentesmd)) |
| Papel no ecossistema da escola | Camada de comunicação, pedagógico e pagamento **sobre** o sistema de gestão da escola | **Substitui** a planilha e, com o Lastro, o controle financeiro; para ser "tudo", precisa também da secretaria acadêmica (`BC-02`) |
| Hospedagem | Nuvem do fornecedor | Uma instância por escola, em Docker, onde a escola escolher ([ADR-0008](../arquitetura/adr/0008-instancia-por-escola.md)); ver [D-170](#entradas-para-decisoes-pendentesmd) |
| Família | App nas lojas | Aplicativo web, APK por link e instalação pela tela inicial no iPhone ([C-03](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-03--forma-do-aplicativo)) |
| País | Brasil | Brasil, Paraguai e Argentina, em português e espanhol (M10, M11) |

**Consequência importante:** hoje a documentação trata o **Lastro como produto separado**, vendável sozinho ([ADR-0007](../arquitetura/adr/0007-lastro-produto-separado.md)), e o **Comunica como módulo desligado por padrão**. As duas coisas continuam possíveis tecnicamente, mas a oferta única pede que a escola receba os três como **um produto só**: um contrato, uma instalação, uma entrada, uma marca guarda-chuva. Isso é a pergunta [D-167](#entradas-para-decisoes-pendentesmd).

## 4. Matriz de cobertura, função a função

Legenda: ✅ implementado · 🟨 parcial · 📄 especificado, sem código · ❌ lacuna, sem documento · ⛔ fora por decisão registrada.
"Onde" indica o produto ou módulo dono: **ALC** (Alcance, núcleo pedagógico), **COM** (Alcance Comunica), **LAS** (Lastro), **novo** (ainda sem dono).

### 4.1 Diário de Classe

| # | Funcionalidade da referência | Onde | Situação | Evidência ou lacuna |
| --- | --- | --- | --- | --- |
| 1 | Chamada pelo celular, tablet ou computador | ALC | ✅ | M2: chamada do dia em menos de 30 s, "todos presentes", por aula na turma por disciplina (RF-CHA-01 a 06, ADR-0015) |
| 2 | Conteúdo trabalhado registrado logo após a aula | ALC | ✅ | M2: RF-CON-01, 02; anexos e objetivos ligados ao conteúdo |
| 3 | Notas por bimestre, trimestre ou época, conforme a escola | ALC | ✅ | M7 (2 a 6 períodos), M8 (perfil de avaliação), M9a (provas e mista), M9b (recuperação e exame) |
| 4 | Família vê as avaliações e a média parcial no app | COM | 📄 | Janela pedagógica, Fase 3 do Comunica (`JAN`). A referência tem isso no pacote de entrada: ver [D-168](#entradas-para-decisoes-pendentesmd) |
| 5 | Ocorrências em ficha por aluno, com histórico, acessíveis à coordenação | novo | ❌ | **BC-01** |
| 6 | Boletim configurável, gerado das notas | ALC | ✅ | M5, M8, M9: tela e PDF, memória de cálculo, informe descritivo (M9c) |
| 7 | Boletim entregue às famílias quando a escola libera, com notificação | COM | 📄 | Fase 3 (`JAN`), com liberação pela coordenação |
| 8 | Histórico escolar | novo | ❌ | **BC-02** |
| 9 | Diário de classe impresso para a Secretaria de Educação | ALC | 🟨 | Grade de chamada e conteúdo existem; exportação do período em PDF (RF-CHA-09, RF-CON-06) é "Importante", fora da Fase 1. Documento oficial consolidado: **BC-02** |
| 10 | Direção e coordenação acompanham as turmas em tempo real | ALC | ✅ | M7a (painel de performance), alertas, mapa de calor, cobertura (M5) |
| 11 | Perfis professor, coordenação, direção, responsáveis | ALC/COM | 🟨 | Administração, coordenação, professor, regente, instrutor ✅. "Direção" não é perfil próprio (hoje é administração ou coordenação). Responsável 📄 (Comunica) |
| 12 | Pais veem notas e frequência só se a escola quiser | COM | 📄 | `JAN`, com liberação pela coordenação |

### 4.2 Agenda Digital e comunicação

| # | Funcionalidade da referência | Onde | Situação | Evidência ou lacuna |
| --- | --- | --- | --- | --- |
| 13 | Comunicado por turma, série ou escola inteira | ALC/COM | 🟨 | M13: a coordenação envia **e-mail** aos responsáveis de uma turma ou de um aluno ✅. Por nível e escola, no app, com ciência: `RFC-COM-02` 📄 |
| 14 | Confirmação de leitura por família, com histórico | COM | 📄 | `RFC-COM-06`, painel de leitura `RFC-PAI-01 a 03`. O M13 guarda o resultado de **entrega** de cada e-mail, não a leitura |
| 15 | Envio agendado | COM | 📄 | `RFC-COM-04` |
| 16 | Repetir um comunicado (recorrência) | COM | ❌ | **BC-03** (modelos reutilizáveis existem em `RFC-COM-10`, mas não a repetição automática) |
| 17 | Escolher se o responsável pode responder | COM | 📄 | `RFC-COM-03` (nenhuma, ciência, autorização) e `RFC-COM-13` |
| 18 | Mensagem para uma família específica | ALC/COM | 🟨 | M13 por e-mail ✅; no app, `RFC-COM-02` e conversas `RFC-CNV` 📄 |
| 19 | Reforço só para quem ainda não leu | COM | 📄 | `RFC-COM-09` |
| 20 | Recado oficial separado de conversa pessoal (alternativa ao WhatsApp) | COM | 📄 | `RFC-CNV`, `RNC-04`; **liberação pela coordenação** de tudo o que o professor envia (`RNC-16`), que a referência não mostra |
| 21 | Conversas em tempo real entre escola e família | COM | 📄 | `RFC-CNV-01 a 16` |
| 22 | Mural da turma com fotos e vídeos | COM | 📄 | Espaço da turma, Fase 2 ([C-18](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-18--espaço-da-turma)). **Vídeo** não está previsto: **BC-04** |
| 23 | Fotos e vídeos por aluno, turma ou escola, guardados na nuvem | COM | 🟨 | Destinos previstos; anexos só imagem, PDF e escritório (`RFC-ANX-01`); vídeo: **BC-04** |
| 24 | Cardápio da semana | novo | ❌ | **BC-05** |
| 25 | Materiais para atividades em sala | COM | 📄 | Espaço da turma (Fase 2) |
| 26 | Gestão de eventos, com confirmação de presença | COM | 📄 | Calendário `AGD`, Fase 2 (confirmação de presença prevista) |
| 27 | Calendário acadêmico e de datas comemorativas para a família | ALC/COM | 🟨 | Calendário letivo da equipe ✅ (M1); calendário da família preenchido pelo Alcance 📄 (`AGD`, [C-19](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-19--calendário-da-família)) |
| 28 | Atestados médicos enviados pela família | novo | ❌ | **BC-06** (dado de saúde de menor) |
| 29 | Autorização de passeio | COM | 📄 | Comunicado com resposta "autorização" (`RFC-COM-03`, `RFC-COM-07`) |
| 30 | Pesquisas e enquetes com pais e alunos | COM | 📄 | `ENQ`, Fase 2 |
| 31 | Formulário de alergias e medicamentos | novo | ❌ | **BC-06** |
| 32 | Diário da criança, ficha do bebê, rotina (sono, alimentação, fralda) aplicada à turma com exceções | novo | ❌ | **BC-07** |
| 33 | Acompanhamento da adaptação de alunos novos | novo | ❌ | **BC-07** |
| 34 | Agendamento de atendimento pela família, presencial ou remoto | novo | ❌ | **BC-08** |
| 35 | Atendimento remoto | novo | ❌ | **BC-08** (link de videochamada externa) |
| 36 | Atualização cadastral pela família, por formulário | novo | ❌ | **BC-09** |
| 37 | Comunicação interna entre colaboradores | novo | ❌ | **BC-10** |
| 38 | App para iOS, Android e navegador | COM | 📄 | Aplicativo web, APK por link, tela inicial no iPhone ([C-03](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-03--forma-do-aplicativo)); lojas na Fase 3 |
| 39 | Contadores de não lidos por módulo | COM | 📄 | `RFC-NOT-07` (obrigatório) |
| 40 | App gratuito para as famílias | — | ✅ | Coerente com a oferta única: a escola contrata, a família não paga |

### 4.3 Sala de aula virtual

| # | Funcionalidade da referência | Onde | Situação | Evidência ou lacuna |
| --- | --- | --- | --- | --- |
| 41 | Conteúdos, atividades e avisos por turma e disciplina, com controle de entrega | — | ⛔ | Estudo do Comunica, seção 6: "outro produto". O mural só de leitura entra na Fase 2. Reavaliar: **BC-11**, [D-171](#entradas-para-decisoes-pendentesmd) |
| 42 | Transmissão de aulas ao vivo | — | ⛔ | Idem, **BC-11** |

### 4.4 Entrada e saída

| # | Funcionalidade da referência | Onde | Situação | Evidência ou lacuna |
| --- | --- | --- | --- | --- |
| 43 | Autorizações de saída e histórico | COM | 📄 | `SAI`, Fase 2 ([C-20](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-20--autorização-de-saída), [C-21](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-21--regras-da-autorização-de-saída)) |
| 44 | "Estou chegando": o responsável avisa que chegou para buscar | novo | ❌ | **BC-12** |
| 45 | Saída sozinho e saída antecipada | COM | 🟨 | Depende das regras da C-21; não listadas explicitamente: **BC-12** |
| 46 | Controle de acesso físico (catraca, registro automático) | — | ⛔ | Estudo do Comunica, seção 6 (exige equipamento) |

### 4.5 Financeiro (ClipPag)

| # | Funcionalidade da referência | Onde | Situação | Evidência ou lacuna |
| --- | --- | --- | --- | --- |
| 47 | Boleto com vencimento e cobrança automática | LAS | 📄 | Lastro, Fase 1 |
| 48 | Pix e QR Code dinâmico | LAS | 📄 | Lastro, Fase 1 |
| 49 | Cartão de crédito em até 12x, com antecipação; cartão de débito | LAS | 📄 | Lastro, Fase 3 (cartão). Nunca guardar dado de cartão: usar o intermediador de pagamento (PCI fica com ele) |
| 50 | Link de pagamento por WhatsApp, e-mail ou SMS | LAS | 🟨 | E-mail sim; WhatsApp e SMS fora ([C-10](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-10--whatsapp-e-sms)): **BC-13** |
| 51 | Régua de cobrança automática | LAS | 📄 | Lastro, Fase 3 |
| 52 | Aviso de atraso no app, com pagamento ali mesmo | LAS/COM | 📄 | Portal do responsável (Lastro, Fase 1) e avisos do Lastro no Comunica (Fase 3), só ao responsável financeiro |
| 53 | Cobrança de eventos, matrícula e rematrícula, além da mensalidade | LAS | 📄 | Planos e contratos do Lastro; atividades do contraturno já emitem eventos para a cobrança (ADR-0016). Conferir no repositório do Lastro |
| 54 | Conciliação bancária automática | LAS | 📄 | Baixa por retorno (Fase 1); conciliação assistida (Fase 3) |
| 55 | Relatórios financeiros em tempo real | LAS | 📄 | Painéis, Fase 3 |
| 56 | Segurança de dados bancários, LGPD, cópia na nuvem | LAS/ALC | 🟨 | Desenho LGPD do Alcance ✅; cópia de segurança diária no guia de implantação, operada pela escola |
| 57 | Nota fiscal de serviço | LAS | 📄 | NFS-e, Lastro Fase 3 (a referência só emite na loja) |

### 4.6 Matrícula online e captação

| # | Funcionalidade da referência | Onde | Situação | Evidência ou lacuna |
| --- | --- | --- | --- | --- |
| 58 | Contrato de matrícula enviado pelo app | LAS/COM | 🟨 | Contratos no Lastro 📄; envio e aceite pelo app: **BC-14** |
| 59 | Assinatura digital do contrato pelo celular | novo | ❌ | **BC-14** |
| 60 | Cobrança da taxa de matrícula e da primeira mensalidade | LAS | 📄 | Lastro, Fase 1 |
| 61 | Rematrícula digital para famílias já cadastradas | LAS | 🟨 | "Rematrícula informada" na Fase 2 do Lastro; fluxo pelo app: **BC-14** |
| 62 | Gestão de interessados (leads), captação e retenção | novo | ❌ | **BC-15** |
| 63 | Atendimento multicanal (app, WhatsApp, redes sociais, chat do site) | — | ⛔ | [C-10](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-10--whatsapp-e-sms); **BC-15**, [D-173](#entradas-para-decisoes-pendentesmd) |

### 4.7 Loja online (ClipMarket) e lista de materiais

| # | Funcionalidade da referência | Onde | Situação | Evidência ou lacuna |
| --- | --- | --- | --- | --- |
| 64 | Catálogo de produtos (uniforme, material), pedidos e estoque | novo | ❌ | **BC-16** |
| 65 | Ingressos de eventos com QR Code | novo | ❌ | **BC-16** |
| 66 | Repasse automático (split) e comissões | novo | ❌ | **BC-16** |
| 67 | Pagamento da loja por Pix, cartão, boleto ou link | LAS | 📄 | Usaria os meios do Lastro |
| 68 | Lista de materiais montada pela secretaria, checklist da família, marcar o que já tem | novo | ❌ | **BC-17** |
| 69 | Comparador de preços e compra em loja parceira | novo | ❌ | **BC-17** (depende de parceria comercial) |

### 4.8 Plataforma

| # | Funcionalidade da referência | Onde | Situação | Evidência ou lacuna |
| --- | --- | --- | --- | --- |
| 70 | Login único para alunos, professores e responsáveis | ALC/COM/LAS | 🟨 | Equipe: um login, com segundo fator (M12) ✅. Família: conta própria, **de propósito** (área isolada, ADR do Comunica). Lastro: OIDC com o Alcance como provedor (L-03). Alunos: [C-04](../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-04--alunos-acessam) |
| 71 | API aberta e integração com mais de 100 sistemas de gestão | novo | ❌ | **BC-18**. Existe só a API de leitura prevista para o Lastro (ADR-0007) |
| 72 | Redes de ensino com várias unidades | — | ⛔ | Uma instância por escola ([ADR-0008](../arquitetura/adr/0008-instancia-por-escola.md)); **BC-19**, [D-170](#entradas-para-decisoes-pendentesmd) |
| 73 | Educação infantil, fundamental e médio, idiomas, superior | ALC | 🟨 | Fundamental e médio ✅ (séries, níveis, perfil). Infantil sem rotina (`BC-07`). Idiomas e superior não analisados |
| 74 | Implantação expressa pela equipe do fornecedor | ALC | ✅ | Pacote Docker, guia de [implantação](../engenharia/implantacao.md), extrator da planilha, demonstração. Falta um **roteiro comercial de implantação**: **BC-20** |
| 75 | Suporte e central de ajuda | ALC | ✅ | Manual (ajuda contextual) em pt-BR e es. O processo de suporte (canal, horário, níveis) não existe: **BC-20** |

## 5. Lacunas sem documento (`BC-nn`)

O prefixo `BC` (benchmark ClipEscola) não colide com os do projeto (`G1`…`G12` são gráficos; `L1`…`L6` são lacunas da landing; `L-01`… são decisões do Lastro).

| ID | Lacuna | Dono proposto | Por que importa | Risco ou cuidado | Onda (proposta) |
| --- | --- | --- | --- | --- | --- |
| **BC-01** | Ocorrências pedagógicas e disciplinares, com ficha e histórico por aluno | ALC | Está no Diário de Classe da referência, isto é, no pacote de entrada | Dado sensível de menor: autorização por vínculo, auditoria; nunca exposto à família sem liberação | 1 |
| **BC-02** | Secretaria acadêmica: histórico escolar, diário de classe oficial em PDF, declarações, transferência entre turmas (RF-TUR-06) | ALC | Necessária para "substituir tudo" (a referência deixa isso ao sistema de gestão) | Formato oficial varia por país e, no Brasil, por rede; pedir modelos às escolas | 4 |
| **BC-03** | Repetição automática de comunicado | COM | Pequena; avisos semanais | — | 3 |
| **BC-04** | Vídeo em comunicados e no mural | COM | Muito usado na educação infantil | Armazenamento e banda na instância da escola; limite de tamanho; autorização de imagem (C-12) | 3 |
| **BC-05** | Cardápio semanal | COM | Pedido comum das famílias | — | 3 |
| **BC-06** | Saúde: alergias, medicamentos, atestados enviados pela família | ALC/COM | Segurança do aluno | **Dado sensível de saúde de menor (LGPD, art. 11)**: base legal, acesso mínimo, retenção, nunca em notificação; decisão [D-172](#entradas-para-decisoes-pendentesmd) | 3 |
| **BC-07** | Educação infantil: rotina diária (sono, alimentação, troca), diário da criança, adaptação; aplicar à turma e ajustar exceções | COM | Abre o segmento infantil | Mesmo cuidado com dado de saúde quando houver | 3 |
| **BC-08** | Agendamento de atendimento (reunião com a família), presencial ou remoto | COM | Tira a marcação do telefone | Agenda do professor; link externo de vídeo | 3 |
| **BC-09** | Atualização cadastral pela família (dados, contatos, responsáveis) | COM → ALC | Mantém o cadastro do Alcance certo; base da matrícula | A escola aprova a mudança antes de valer (como `RFC-PES-05`) | 1 |
| **BC-10** | Comunicação interna da equipe | ALC | Tira avisos da equipe do WhatsApp | Separada por completo da área da família | 3 |
| **BC-11** | Sala de aula virtual (atividades com entrega) e aulas ao vivo | novo | A referência oferece | Escopo grande; hoje declarado "outro produto"; decisão [D-171](#entradas-para-decisoes-pendentesmd) | 5 |
| **BC-12** | "Estou chegando", saída sozinho e saída antecipada | COM | Complementa a autorização de saída (C-20) | Sem GPS; o aviso é ação do responsável | 3 |
| **BC-13** | Envio por WhatsApp e SMS (lembretes, link de pagamento) | COM/LAS | Taxa de leitura | Custo por mensagem; dado de menor em plataforma de terceiro (C-10) | 5 |
| **BC-14** | Matrícula e rematrícula online: contrato, aceite eletrônico com registro, taxa | LAS + COM | Fecha o ciclo comercial da escola | Validade jurídica: assinatura eletrônica simples com trilha (Lei 14.063/2020) ou certificado; regras do Paraguai e da Argentina a pesquisar | 2 |
| **BC-15** | Captação: interessados, funil, visitas, atendimento multicanal | novo | Venda de vagas | Integrações pagas (WhatsApp Business, redes sociais); decisão [D-173](#entradas-para-decisoes-pendentesmd) | 5 |
| **BC-16** | Loja da escola: produtos, pedidos, estoque, ingressos com QR, repasse | LAS | Receita extra da escola | Fiscal (NFS-e e, para produto, NF-e/ICMS); intermediador com split | 5 |
| **BC-17** | Lista de materiais com checklist da família | COM | Barato e muito visível em dezembro | O comparador e a compra em loja parceira dependem de parceria | 5 |
| **BC-18** | API aberta e importação/exportação (alunos por CSV, RF-TUR-07; envio a sistemas de governo) | ALC | Facilita a troca de sistema e a adoção por redes | Autenticação de máquina, escopo por papel, auditoria | 4 |
| **BC-19** | Redes com várias unidades: visão consolidada, cadastro central | ALC | Segmento de redes | Choca com a [ADR-0008](../arquitetura/adr/0008-instancia-por-escola.md); decisão [D-170](#entradas-para-decisoes-pendentesmd) | 5 |
| **BC-20** | Operação comercial: roteiro de implantação em horas, processo de suporte, central de ajuda pública | negócio | Vender "tudo numa contratação" exige implantar e atender rápido | Não é código; é processo | 1 |

## 6. Onde a plataforma Alcance já é superior

| Diferencial | Onde está |
| --- | --- |
| Avaliação por **objetivos de aprendizagem**, com cobertura visível, além de prova e mista no mesmo ano | M3, M9a; ADR-0020 |
| Recuperação (substitutiva, paralela, média com teto), exame final, promovido com pendência, informe descritivo, conselho de classe | M9b, M9c |
| **Perfil de avaliação por ano** (escala, conversão, aprovação, frequência), com modelos do Brasil, Paraguai e Argentina | M8, M11; ADR-0017 |
| Interface, boletim e e-mails em **português e espanhol**, com o fuso da escola | M10; ADR-0022 (idioma) |
| Frequência por disciplina, congelada no fechamento, com alertas por risco | M8b; ADR-0019 |
| **Painel pedagógico** sobre o cálculo oficial (o mesmo do boletim) | M7a |
| **Auditoria com cadeia de integridade** (HMAC), mínimo obrigatório e captura configurável | M7b; ADR-0018 |
| Segundo fator para administração e coordenação; banco com privilégio mínimo | M12; ADR-0023, ADR-0024 |
| Contraturno (atividades, inscrições, presença), já ligado à cobrança futura | M3b; ADR-0016 |
| **Toda mensagem do professor à família passa pela coordenação**, que não edita, só libera ou retém; regras configuráveis por escola | Comunica: `RNC-16`, `RNC-17` |
| Calendário da família que se preenche sozinho (dias não letivos, provas) e "o que foi dado hoje" sem digitação extra | Comunica Fase 2, sobre M1, M2 e M9a |
| Separação absoluta entre pedagógico e financeiro: nenhuma sanção pedagógica por inadimplência | Regra inegociável 13; ADR-0007 |
| Dados na infraestrutura que a escola escolher | ADR-0008 |

## 7. Conclusão

1. **Para dizer "temos tudo o que a ClipEscola tem"** faltam, nesta ordem de peso: construir o **Comunica** (Fases 1 e 2), construir o **Lastro** (Fases 1 a 3) e fechar as lacunas **BC-01, 09, 14** (que pesam no pacote de entrada e na matrícula) e as de rotina **BC-03 a 08, 10, 12**.
2. **Para a oferta única ser mais completa que a soma dos módulos da referência**, a secretaria acadêmica (**BC-02**) entra: é o que permite à escola dispensar o sistema de gestão que a ClipEscola pressupõe.
3. Loja, lista de materiais, captação, multiunidade e sala de aula virtual (**BC-11, 13, 15 a 19**) são diferenciais de módulos pagos da referência e podem vir depois, sem prejudicar a oferta inicial.

O esforço, a ordem e o calendário estão em [estagio-esforco-e-roadmap-plataforma.md](estagio-esforco-e-roadmap-plataforma.md).

## Entradas para decisoes-pendentes.md

As decisões e perguntas deste estudo estão redigidas, prontas para copiar, na [seção 7 do documento de estágio](estagio-esforco-e-roadmap-plataforma.md#7-entradas-para-decisoes-pendentesmd-d-165-a-d-174). Elas não foram gravadas direto em `decisoes-pendentes.md` porque a árvore de trabalho local está num branch antigo ([seção 2.3](estagio-esforco-e-roadmap-plataforma.md#23-saúde-do-repositório)).

## Fontes

- [ClipEscola — página inicial](https://clipescola.com/)
- [Agenda Digital](https://clipescola.com/agenda-digital)
- [Diário de Classe](https://clipescola.com/diario-de-classe)
- [Gestão de mensalidades (ClipPag)](https://clipescola.com/gestao-mensalidades-escolares)
- [Loja online (ClipMarket)](https://clipescola.com/loja-online-escolar)
- [Lista de materiais](https://clipescola.com/lista-de-materiais)
- [Perguntas frequentes](https://clipescola.com/faq)
- [Segmento educação infantil](https://clipescola.com/segmentos/ensino-infantil)
- [Ficha do app na App Store](https://apps.apple.com/br/app/clipescola/id1061679567) e [ClipCampus](https://apps.apple.com/us/app/-/id1288674382) (saída sozinho e antecipada)

Limites: a análise usa só o que é público. Telas internas, preços e detalhes de cada módulo precisariam de uma demonstração comercial. Nenhuma marca, texto ou imagem da ClipEscola foi copiada para o produto.
