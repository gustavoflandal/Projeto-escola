# Fronteira — RH, módulo financeiro, folha de pagamento e contabilidade

> Derivado de: [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md); [especificação do módulo financeiro](../../projeto-financeiro/01-especificacao/especificacao-modulo-financeiro.md), seção "Fora do escopo", que exclui a folha de pagamento com a justificativa "outro domínio, outra legislação, outro comprador"; [estudo de necessidades financeiras](../../projeto-financeiro/02-estudos/estudo-necessidades-financeiras-administrativas.md), que registra "Folha e RH — Fora. Correta. Outro domínio e outro comprador".

Este documento existe para que ninguém, em nenhum marco, escreva cálculo de salário dentro do Alcance.

## 1. A pergunta que o documento responde

O módulo financeiro cuida do dinheiro que entra. O RH cuida das pessoas. Entre os dois existe o **custo de pessoal**, que é a maior despesa de uma escola — tipicamente a maior parte da receita de mensalidade. A tentação é fechar o círculo e calcular a folha. A decisão é **não fechar**, e a razão não é técnica.

## 2. As quatro camadas

| Camada | Quem faz | O que é | Está no Alcance? |
| --- | --- | --- | --- |
| **1. Gestão de pessoal** | Escola (secretaria, direção, coordenação) | Quem trabalha, o que leciona, quem faltou, quem cobriu, que documento vence, quanto de formação fez | **Sim — é este módulo** |
| **2. Apuração das variáveis** | Escola, com conferência da direção | Quantos dias de falta, quantas horas extras, quantas aulas substituídas, qual afastamento, em que período | **Sim — subdomínio `APU`** |
| **3. Cálculo da folha** | Escritório de contabilidade ou departamento próprio | Salário, hora-aula, adicional, desconto, INSS, FGTS, IRRF, 13º, férias, rescisão, guias, eSocial | **Não** |
| **4. Contabilidade e provisão** | Contador | Lançamento, centro de custo, provisão de férias e 13º, passivo trabalhista | **Não** |

O Alcance faz 1 e 2, **exporta** o resultado de 2, e nunca entra em 3 nem em 4.

## 3. Por que a folha fica fora

| Razão | Detalhe |
| --- | --- |
| **O erro é caro e silencioso** | Um centavo errado em rubrica de hora-aula, repetido por doze meses e trinta funcionários, vira passivo trabalhista com correção e multa. Não existe "corrigimos na próxima versão" |
| **A regra muda sem avisar** | Tabela de INSS e IRRF, piso do magistério, **convenção coletiva de cada sindicato e de cada ano**, acordo de banco de horas. A convenção é o pior caso: é local, anual e negociada |
| **Já existe quem faça** | Toda escola, até a de uma turma, tem escritório de contabilidade. Nenhuma escola troca o escritório por um módulo de sistema pedagógico |
| **O comprador é outro** | Quem decide a compra do Alcance é a direção pedagógica. Quem decide um sistema de folha é o contador. Vender folha é entrar num mercado com concorrentes consolidados e certificação |
| **Transmissão obrigatória** | eSocial tem versão de leiaute, certificado digital e prazo. Um atraso é multa da escola, causada pelo fornecedor |
| **Desenvolvedor solo** | A Fase 1 do Alcance precisa ficar pronta antes do ano letivo de 2027. Folha consumiria mais do que todo o módulo de RH e entregaria menos valor percebido |

## 4. Onde exatamente passa a linha

### O RH faz
- Guarda a **jornada contratada** (horas semanais, hora-aula, turnos) como parâmetro de verificação da atribuição.
- Guarda **referências de remuneração** apenas se a escola optar ([P-06](../04-projeto/decisoes-pendentes.md#p-06--valor-de-remuneração-no-cadastro)), sempre em **centavos inteiros** (`bigint`), como manda o `CLAUDE.md`, e com acesso restrito à direção.
- Apura e fecha o mês: faltas, atrasos, horas extras, aulas substituídas, afastamentos, adicionais eventuais.
- Exporta a apuração em arquivo com leiaute configurável.
- Guarda o **recibo** que a contabilidade devolver, como documento, se a escola quiser o histórico num lugar só.

### O RH não faz
- Não calcula salário bruto, líquido, proventos nem descontos.
- Não calcula INSS, FGTS, IRRF, 13º, férias em dinheiro, aviso prévio, verba rescisória.
- Não emite holerite, guia, GFIP, DARF, nem transmite eSocial.
- Não faz lançamento contábil nem provisão.
- Não decide se um afastamento é pago pela escola ou pelo INSS: guarda a classificação que a escola informar.

### O módulo financeiro não faz
- Não registra despesa de pessoal, nem contas a pagar de salário. Seu escopo é a receita escolar.
- O **desconto de funcionário** (bolsa de filho de funcionário), que a especificação financeira já prevê, passa a ter fonte confiável: em vez de o fim do vínculo ser "informado à mão", o financeiro **consulta o vínculo ativo** no RH. É o único ponto de integração entre os dois módulos, e é de leitura.

## 5. O contrato de exportação

| Item | Decisão |
| --- | --- |
| Formato | CSV com cabeçalho e Excel (`.xlsx`); leiaute de colunas configurável por escola, sem código novo |
| Conteúdo | Uma linha por funcionário e rubrica apurada, com código de rubrica definido pela escola ou pela contabilidade |
| Período | Mês de competência, com data de corte configurável (muitas escolas cortam no dia 20) |
| Imutabilidade | Mês fechado não muda. Correção entra como **ajuste no mês seguinte**, com justificativa e autoria, nunca reescrevendo o fechado — mesma regra do fechamento pedagógico (RN-05) |
| Conferência | A exportação só é liberada depois da aprovação da direção, e registra em auditoria quem exportou, quando e de quais funcionários |
| Integração direta com sistema de folha | **Fora da primeira entrega.** Reavaliar quando houver uma escola-piloto cuja contabilidade ofereça API ([P-07](../04-projeto/decisoes-pendentes.md#p-07--integração-com-o-sistema-de-folha)) |

## 6. Como responder à pergunta "mas o sistema calcula a folha?"

Resposta curta, para a conversa comercial: *"O Alcance organiza o pessoal da escola e entrega as variáveis fechadas e conferidas para quem faz a sua folha, no formato que o seu escritório pedir. Quem calcula imposto e emite guia continua sendo o seu contador — e é melhor assim, porque a responsabilidade legal é dele."*

Isso não é limitação disfarçada: é o mesmo desenho da regra do financeiro de nunca sancionar aluno por inadimplência. O sistema faz bem o que lhe cabe, e não se mete onde o erro não é reparável.
