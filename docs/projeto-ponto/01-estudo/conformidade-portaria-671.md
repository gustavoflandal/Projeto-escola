# Conformidade do registro de ponto — Portaria MTP 671/2021

> **Leitura obrigatória antes de qualquer promessa ao cliente e antes da primeira linha de código do módulo.**
>
> Fonte deste documento: leitura de **fontes secundárias na web em 2026-12-05** (publicações de fornecedores de ponto e documentação técnica de ERP), não o texto oficial da norma e não um parecer jurídico. **Tudo aqui está marcado (confirmar)**: antes de virar código, promessa comercial ou cláusula de contrato, precisa de confirmação de advogado trabalhista ou da contabilidade da escola, contra o texto oficial da Portaria e das perguntas e respostas do Ministério ([Q-01 a Q-06](../04-projeto/questionario-escola-ponto.md)).
>
> Por que o documento existe: um ponto "quase conforme" é pior do que nenhum. Ele dá à escola a sensação de estar protegida e, na fiscalização, não produz os arquivos exigidos. O risco cai sobre a escola **e** sobre o fornecedor.

## 1. O que a norma organizou (confirmar)

A Portaria MTP nº 671, de 8 de novembro de 2021, consolidou normas trabalhistas e, no tema ponto, substituiu as Portarias 1510/2009 e 373/2011. Ela define três tipos de registrador eletrônico, os arquivos de fiscalização e o comprovante entregue ao trabalhador.

| Tipo | O que é | Exigência própria (confirmar) |
| --- | --- | --- |
| **REP-C** | O relógio de ponto físico, na parede | Certificação do equipamento; porta fiscal para o auditor |
| **REP-A** | Registro alternativo | Depende de previsão em acordo ou convenção coletiva |
| **REP-P** | Registro **por programa**: sistema na nuvem, aplicativo, tablet | Registro do programa de computador no INPI; atestado técnico e termo de responsabilidade do fornecedor. **Dispensa acordo coletivo** |

O ponto que interessa ao projeto: o REP-P é o que permite registrar ponto por celular ou tablet **sem** acordo coletivo, e é por isso que todos os aplicativos de ponto do mercado se apresentam como REP-P.

**Divergência encontrada nas fontes, a resolver com advogado:** parte das publicações afirma que o REP-P precisa de homologação do Ministério do Trabalho; outra parte afirma que o documento oficial de perguntas e respostas sobre a Portaria, atualizado em abril de 2025, diz que para o REP-P **basta o registro no INPI**. As duas leituras não podem estar certas, e a diferença muda o custo e o prazo do nível 2. Item [T-01](../04-projeto/decisoes-pendentes.md#t-01--nível-de-conformidade) e [Q-02](../04-projeto/questionario-escola-ponto.md).

## 2. O que um REP-P precisa produzir (confirmar)

| Artefato | O que é | Quem gera |
| --- | --- | --- |
| **Marcação imutável** | A marcação registrada não pode ser alterada nem apagada. Leva **número sequencial de registro (NSR)** e código de integridade | O coletor e o armazenamento |
| **Comprovante de registro de ponto** | Entregue ou disponibilizado **a cada marcação**: cabeçalho, identificação do empregador e do empregado, data e hora, NSR e — exclusivo do REP-P — o **hash SHA-256** da marcação. No REP-P pode ser um PDF assinado | O registrador |
| **AFD — Arquivo Fonte de Dados** | O arquivo **bruto** com todas as marcações, em leiaute oficial, assinado digitalmente, entregue prontamente quando o auditor pedir | O registrador |
| **AEJ — Arquivo Eletrônico de Jornada** | A jornada **tratada**: marcações com os ajustes, abonos, horas extras e compensações, em leiaute oficial, assinado | O Programa de Tratamento de Registro de Ponto |
| **Espelho de ponto** | Relatório individual, com acesso **mensal** ao trabalhador | O Programa de Tratamento de Registro de Ponto |
| **PTRP — Programa de Tratamento de Registro de Ponto** | O programa que recebe as marcações brutas e produz o AEJ e o espelho, com os tratamentos | O sistema |
| **Assinatura digital** | Comprovante e AFD assinados com certificado digital válido, emitido por autoridade da ICP-Brasil (padrão PAdES, no caso do PDF) | O fornecedor ou a escola, conforme o desenho |

**Consequência de projeto:** a assinatura exige **certificado digital ICP-Brasil**. Isso significa decidir de quem é o certificado — da escola (e-CNPJ) ou do fornecedor — e como ele é guardado e usado por um servidor. É um requisito de infraestrutura, não um detalhe de implementação ([T-04](../04-projeto/decisoes-pendentes.md#t-04--de-quem-é-o-certificado-digital)).

## 3. Regras de jornada que o tratamento precisa respeitar (confirmar)

Vêm da CLT, não da Portaria, e **todas** entram no perfil de jornada como configuração, nunca no código:

| Regra | Referência citada nas fontes (confirmar) |
| --- | --- |
| Registro de ponto obrigatório a partir de 20 trabalhadores no estabelecimento | CLT art. 74, § 2º |
| Tolerância de até 5 minutos por marcação, no máximo 10 minutos por dia; além disso, é jornada | CLT art. 58, § 1º |
| Intervalo intrajornada conforme a duração da jornada | CLT art. 71 |
| Banco de horas por acordo individual escrito ou acordo coletivo, com prazo de compensação | CLT art. 59 |
| Adicional noturno e hora noturna reduzida | CLT art. 73 |
| Descanso semanal remunerado | Lei 605/1949 |
| Jornada do professor, hora-aula e hora-atividade | Convenção coletiva de cada base, mais a Lei 11.738/2008 nas redes públicas |

**A escola pequena é o caso mais comum do Alcance.** Uma escola com até 20 funcionários pode não ser obrigada a manter registro de ponto (confirmar), o que não a impede de querer controlar jornada — e é exatamente o público do **nível 1** abaixo. Já uma escola com 30 ou 40 funcionários é obrigada, e aí a conformidade deixa de ser opcional.

## 4. Os dois níveis do módulo

Esta é a decisão central do módulo, proposta na [ADR-0029](../03-arquitetura/adr-0029-ponto-modulo-do-alcance.md) e pendente de resposta em [T-01](../04-projeto/decisoes-pendentes.md#t-01--nível-de-conformidade).

### Nível 1 — Ponto gerencial e programa de tratamento (padrão, de entrada)

O módulo registra, trata, mostra o espelho e entrega as variáveis ao RH. **Não se apresenta como REP-P** e não promete conformidade.

| Serve para | Não serve para |
| --- | --- |
| Escola que quer controle interno de jornada e não é obrigada ao registro formal | Escola obrigada que queira trocar o relógio pelo celular |
| Escola que **já tem** relógio REP-C na parede e precisa de um programa de tratamento: o módulo **importa o AFD** do relógio e produz o tratamento, o espelho e a apuração (subdomínio `IMP`) | Produzir AFD próprio com valor de fiscalização |
| Professor cuja jornada é conferida pela aula dada, não por marcação | — |

O caminho do AFD importado é o de maior valor por menor risco: a escola mantém o relógio homologado que já tem, e o Alcance passa a ser o **cérebro** da jornada, com a vantagem de conhecer as aulas, as substituições e o calendário escolar. Nenhum concorrente escolar faz isso; nenhum sistema de ponto genérico sabe o que é hora-atividade.

### Nível 2 — REP-P conforme a Portaria 671 (opcional, por decisão explícita)

O módulo passa a ser um registrador eletrônico de ponto por programa. Entrega AFD e AEJ assinados, comprovante por marcação e espelho, com marcação imutável, NSR e hash.

**O que isso exige do responsável, não do código:**

| Obrigação | Custo e consequência |
| --- | --- |
| Registro do programa no INPI | Taxa, prazo e um pedido por programa (confirmar) |
| Atestado técnico e termo de responsabilidade do fornecedor | **Gustavo passa a responder como fornecedor de REP-P** por cada escola que usar o módulo nesse nível |
| Certificado digital ICP-Brasil | Custo anual e guarda segura da chave |
| Leiautes oficiais de AFD e AEJ | Implementação exata, com validação contra o leiaute; erro de leiaute reprova na fiscalização |
| Manter-se em dia com alterações da norma | Risco contínuo, não pontual |
| Eventual homologação ministerial | **Em dúvida nas fontes** (seção 1); se existir, muda o prazo por completo |

**Recomendação da equipe:** começar e vender o **nível 1**, com o caminho do AFD importado como diferencial, e tratar o nível 2 como um marco próprio (`MT8`), condicionado a uma decisão consciente do responsável, com advogado, depois de haver escola pagando. Enquanto o nível 2 não existir, **nenhum material comercial, landing page ou tela pode dizer "conforme a Portaria 671"**.

## 5. Como o módulo se protege de prometer o que não cumpre

| Guarda | Onde |
| --- | --- |
| O nível de conformidade é **configuração visível**, e a tela de ponto mostra em que nível a escola está | `RFT-ADM-02` |
| No nível 1, as telas e os relatórios trazem a frase "controle interno de jornada; não substitui registrador eletrônico de ponto onde ele for exigido" | `RNT-19` |
| Nenhuma tela, relatório ou arquivo do nível 1 se chama AFD, AEJ ou comprovante de registro de ponto | `RNT-19` |
| A marcação é imutável **nos dois níveis**, porque é boa prática e porque permite subir de nível sem recriar o passado | `RNT-03` |
| NSR, hash da marcação e cadeia de integridade existem desde o `MT0`, mesmo no nível 1 | `RNT-04` |
| A exportação do nível 1 declara, no próprio arquivo, que não é AFD | `RFT-FIS-01` |

A decisão de guardar NSR e hash desde o início, mesmo sem conformidade, é o que torna o nível 2 um acréscimo em vez de uma reescrita.

## 6. Mercosul

Paraguai e Argentina têm regras próprias de registro de jornada, e nada do que está acima se aplica a eles. O módulo nasce com o **modelo Brasil** do perfil de jornada e trata país como configuração, como faz o perfil de avaliação do Alcance e o perfil de pessoal do RH. A conformidade formal fora do Brasil fica fora de escopo até haver cliente ([T-12](../04-projeto/decisoes-pendentes.md#t-12--países)).
