# Lastro — Estudo de necessidades financeiras e administrativas

> Derivado de: `../01-especificacao/especificacao-modulo-financeiro.md` (26 out 2026). Complementado por `estudo-internacionalizacao-mercosul.md`.
>
> **Nota de 2026-11-29.** Estudo escrito quando o financeiro era o produto separado **Lastro**. Desde a [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) ele é um módulo do Alcance, e o nome foi descontinuado: leia "Lastro" como "módulo financeiro". A análise de necessidades segue valendo; o que o estudo disser sobre produto, banco ou implantação próprios está superado pela ADR. A inconsistência 4 da seção 6 (renomear `RF-` para `RN-`) foi resolvida de outro modo, pelo prefixo `Fin:` na citação; a 6 (título) perdeu objeto.

13 nov 2026

## 1. Objetivo e método

Este estudo responde a uma pergunta: **de tudo o que uma escola particular precisa resolver no financeiro e no administrativo, o que o Lastro atende, o que atende pela metade e o que deixa de fora?**

O método foi ler a especificação inteira, listar cada necessidade real da escola por domínio e classificá-la contra os 66 requisitos funcionais, as 10 regras de cálculo e as seções de conformidade, integração e arquitetura. Onde a especificação depende do estado atual de lei, tributo ou meio de pagamento, conferi em fontes públicas (seção 8) — e é daí que saem os achados mais importantes.

Classificação usada nas tabelas:

| Marca | Significado |
| --- | --- |
| **Coberto** | Há requisito ou regra explícita na especificação |
| **Parcial** | A especificação toca o assunto, mas falta requisito, regra ou caso de teste |
| **Lacuna** | Necessidade real, coerente com o escopo, que a especificação não trata |
| **Fora** | Excluído de propósito; a tabela diz se a exclusão se sustenta |

> Os pontos jurídicos e tributários abaixo são leitura de engenheiro, não parecer. Tudo o que estiver marcado como "validar" deve passar pelo jurídico e pelo contador da escola piloto antes de virar regra de sistema.

## 2. Resumo executivo

1. **A especificação cobre bem o ciclo da receita.** Contratar, faturar, cobrar, receber, conciliar, negociar e prestar contas estão descritos com regra, dado e teste. São 66 requisitos: 44 obrigatórios, 17 importantes, 5 desejáveis.
2. **O lado administrativo que ela atende é o que encosta no dinheiro**: secretaria e atendimento, controle interno (alçadas, auditoria, perfis), conformidade (Lei 9.870, CDC, LGPD), comunicação de cobrança e guarda documental. É bastante, e está bem amarrado.
3. **Três premissas externas mudaram desde que os padrões do documento foram formados**, e alteram decisões de projeto:
   - **Pix Automático** existe desde junho de 2025 e é feito sob medida para mensalidade. Não está na especificação.
   - **NFS-e de padrão nacional** tornou-se obrigatória em 2026. A premissa "cada cidade é um projeto" enfraqueceu, e a integração fiscal fica mais barata do que o documento supõe.
   - **Reforma tributária (IBS/CBS)**: a nota de serviço já carrega campos novos em 2026, e a educação tem alíquota reduzida em 60%. O emissor fiscal precisa nascer parametrizado para isso.
4. **Quatro pontos da especificação pedem correção ou validação jurídica** antes de virar código: parcela de matrícula além da anuidade, taxa de segunda via de documento escolar, a afirmação de que a escola informa pagamentos à Receita, e a ausência da declaração anual de quitação.
5. **A maior lacuna estratégica é a despesa.** Sem contas a pagar, a "previsão de caixa" prometida à direção é só previsão de receita. A recomendação é manter fora da primeira versão, como o documento decide, mas tratar um contas a pagar enxuto como a primeira expansão depois da fase 3.
6. **Há três inconsistências internas** entre prioridade de requisito e roadmap, mais uma colisão de nomenclatura. Estão na seção 6 e já resolvidas no plano de projeto.

## 3. Necessidades financeiras

### 3.1 Precificação e planejamento da receita

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Tabela de preços por série, turno e ano | Plano de pagamento (RF-CTR-01) | Coberto |
| Virar o ano sem redigitar a tabela | Cópia de planos com reajuste percentual (RF-CTR-02) | Coberto |
| Saber o impacto de um reajuste antes de aplicá-lo | Simulação (RF-FAT-07) | Coberto |
| Comunicar a nova anuidade no prazo legal | Registro da data da comunicação (regra de reajuste) | Parcial — falta requisito próprio, o prazo de 45 dias antes do fim da matrícula e o alerta de calendário |
| Justificar o reajuste com planilha de custos | — | Lacuna — a Lei 9.870 liga o reajuste à variação de custos; hoje a escola monta isso em planilha |
| Enxergar bruto, concedido e líquido | Os três números em toda tela de receita (RF-REL-01) | Coberto |
| Projetar a receita dos próximos meses | Painel de previsão de caixa, pelos vencimentos | Parcial — é previsão de entrada, sem saída (ver 3.8) |

### 3.2 Contratação e matrícula financeira

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Contrato digital com aluno, responsável e plano | RF-CTR-03 | Coberto |
| Gerar o PDF do contrato a partir de modelo | RF-CTR-04, RF-ADM-06 | Coberto |
| Assinatura eletrônica com trilha | RF-CTR-08 | Coberto (fase posterior) |
| Responsável financeiro diferente do pedagógico | `vinculo_responsavel.tipo` | Coberto |
| Pais separados dividindo a mensalidade | Rateio entre dois responsáveis (RF-CTR-11) | Coberto, como desejável — na prática é pedido frequente; vale subir de prioridade |
| Atividade extra com vigência própria | Contrato acessório (RF-CTR-07) | Coberto |
| Encerrar contrato na transferência, com rescisão | RF-CTR-06 e regra de rescisão | Coberto |
| Rematrícula em campanha | RF-CTR-09 | Coberto |
| Reserva de vaga ou pré-matrícula paga | — | Lacuna — o valor pago precisa ser compensado na primeira parcela da anuidade |
| Matrícula como parcela do plano | "12 ou 13 parcelas incluindo a matrícula" | Parcial — **validar**: a matrícula é parte da anuidade; falta a trava que garante matrícula + parcelas = anuidade (ver achado 4) |
| Trazer a base do sistema antigo | Importação de alunos por planilha; parcelas em aberto (RF-FAT-09) | Coberto |

### 3.3 Descontos, bolsas e convênios

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Conceder desconto com origem, vigência e autorização | Concessão (RF-CTR-05) | Coberto |
| Regra única e previsível de acúmulo | Soma aditiva, teto de 100%, pontualidade por último | Coberto |
| Desconto de irmão | Tipo de concessão | Parcial — é lançado à mão; falta a detecção automática do segundo filho do mesmo responsável |
| Convênio com empresa, renovado todo ano | Tipo de concessão com vigência | Parcial — falta o cadastro da conveniada e o alerta de comprovação vencida |
| Bolsa de funcionário enquanto durar o vínculo | Tipo de concessão | Parcial — o fim do vínculo é informado à mão |
| Saber quanto a escola concedeu e por quê | RF-REL-04, painel de concessões | Coberto |
| Prestar contas de bolsas de filantropia | RF-REL-08 | Coberto (desejável) |
| Processo de seleção de bolsistas | — | Fora — é processo administrativo com critério socioeconômico; o Lastro registra o resultado |

### 3.4 Faturamento

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Gerar o ano inteiro de uma vez | RF-FAT-01, com prévia (RF-FAT-08) | Coberto |
| Não perder centavo na divisão | Centavos inteiros, resto na primeira parcela | Coberto |
| Cobrar passeio, material, taxa avulsa | Cobrança avulsa por aluno, turma ou lista (RF-FAT-03) | Coberto |
| Refletir mudança de contrato nas parcelas futuras | RF-FAT-04 | Coberto |
| Proporcional de quem entra ou sai no meio do mês | RF-FAT-05 | Coberto |
| Cancelar com motivo e rastro | RF-FAT-06 | Coberto |
| Material didático de terceiro, com repasse | Citado em "itens cobráveis" | Parcial — falta dizer como o repasse é apurado; a nota fiscal e a receita não são da escola |
| Cobrança por consumo (alimentação, período avulso) | — | Lacuna menor — hoje só há item recorrente ou avulso manual |

### 3.5 Cobrança e meios de pagamento

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Boleto registrado, um a um e em lote | RF-COB-01, RF-COB-03 | Coberto |
| PIX com QR Code e vencimento | RF-COB-02 | Coberto |
| Cartão com parcelamento | Link de pagamento (RF-COB-06) | Coberto |
| Reemitir vencido sem duplicar a dívida | Parcela ≠ cobrança (RF-COB-04) | Coberto |
| Enviar a cobrança ao responsável | RF-COB-05 | Coberto |
| Carnê do ano | RF-COB-09 | Coberto (desejável) |
| **Pagamento recorrente autorizado uma vez** | — | **Lacuna — Pix Automático** (ver achado 1) |
| Boleto com QR Code PIX no mesmo documento | — | Lacuna menor — a maioria dos bancos já emite boleto híbrido; cabe na interface "emissor de cobrança" |
| Débito automático por convênio bancário | — | Fora na prática — o Pix Automático cobre o mesmo uso sem convênio |
| Cartão recorrente | — | Lacuna menor — avaliar depois do Pix Automático |

### 3.6 Recebimento e conciliação

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Baixa automática sem conferir extrato | Retorno bancário e webhook (RF-REC-01, RF-REC-02) | Coberto |
| Baixa manual justificada | RF-REC-03 | Coberto |
| Pagamento a menor, a maior, em dobro | RF-REC-04, regra de imputação | Coberto |
| Estorno com rastro | RF-REC-05 | Coberto |
| Fila de divergências | RF-REC-06 | Coberto |
| Crédito do responsável aplicado depois | RF-REC-07 | Coberto |
| Fechar o caixa do dia | RF-REC-08 | Coberto |
| Ver o custo do cartão | Taxa do adquirente como lançamento | Coberto |
| Devolver dinheiro ao responsável | "Devolução ou compensação" | Parcial — o módulo não movimenta dinheiro; falta o registro da devolução feita por fora, com comprovante |
| Recebimento em dinheiro no balcão | Baixa manual com forma de pagamento | Parcial — falta recibo impresso e sangria/conferência de caixa físico |
| Conciliar o extrato inteiro, não só a cobrança | Fechamento "confrontado com o extrato" | Parcial — não há importação de extrato (OFX); a confrontação é visual |

### 3.7 Inadimplência e recuperação

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Juros e multa dentro do limite | RF-INA-01, parâmetros com teto | Coberto |
| Lista de devedores por faixa de atraso | RF-INA-02, gráfico de envelhecimento | Coberto |
| Régua de cobrança antes e depois do vencimento | RF-COB-07, RF-COB-08 | Coberto |
| Acordo sem apagar a origem da dívida | RF-INA-03, estado `renegociada` | Coberto |
| Desconto em encargos com alçada | RF-INA-04 | Coberto |
| Dossiê para o jurídico | RF-INA-05 | Coberto |
| Antecipar quem vai atrasar | RF-INA-06 | Coberto (desejável) |
| Protesto e negativação com travas | RF-INA-07 | Coberto (desejável) |
| Responsável pedir negociação sozinho | RF-POR-07 | Coberto |
| Saber quando a dívida prescreve | — | Lacuna menor — alerta de prazo para o dossiê; **validar** o prazo com o jurídico |

### 3.8 Caixa, tesouraria e despesa

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Fechamento diário por forma de pagamento | RF-REC-08, tela de caixa | Coberto |
| Previsão de entradas | Painel de previsão de caixa | Coberto |
| Contas a pagar (fornecedor, aluguel, tributos) | — | Fora — exclusão sustentável na v1; primeira expansão recomendada (ver achado 8) |
| Fluxo de caixa completo, entrada e saída | — | Fora, consequência do item acima |
| Orçamento anual e centro de custo | — | Fora — depende de despesa |
| Folha de pagamento | — | Fora — exclusão correta: outra legislação, outro comprador |
| Antecipação de recebíveis | — | Fora — exclusão correta: produto regulado |

### 3.9 Fiscal e contábil

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Emitir NFS-e do que recebeu | RF-REL-06, emissor fiscal abstrato | Coberto — **premissa a rever** (achado 2) |
| Cancelar a nota junto com o estorno | Regra de integração | Coberto |
| Campos de IBS e CBS na nota | — | **Lacuna** (achado 3) |
| Retenções conforme o regime da escola | Parametrizado | Coberto |
| Informe anual para o imposto de renda do responsável | RF-POR-05, regime de caixa | Coberto — com afirmação a corrigir (achado 6) |
| Declaração anual de quitação de débitos | — | **Lacuna** (achado 7) |
| Entregar os lançamentos ao contador | RF-REL-05, perfil Contador | Coberto |
| Travar o mês depois de fechado | RF-REL-07 | Coberto |
| Guardar XML e PDF pelo prazo legal | Regra de armazenamento | Coberto |
| Escrituração contábil | — | Fora — exclusão correta: é do contador |

### 3.10 Gestão e indicadores

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Painel do dia para quem opera | Operação do dia | Coberto |
| Receita prevista contra realizada | Gráfico F1 | Coberto |
| Inadimplência corrente e acumulada | Indicadores e F3, F4 | Coberto |
| Saber se a régua funciona | Eficiência da régua, F8 | Coberto |
| Retenção e rematrícula | Taxa de rematrícula, funil F7 | Coberto |
| Ticket médio e base de projeção | Indicador | Coberto |
| Visão por unidade e consolidada da mantenedora | Fase 4 | Parcial — o modelo de dados não tem `escola`/`unidade`; se entrar depois, é migração em todas as tabelas (achado 10) |

## 4. Necessidades administrativas

O Lastro não é um sistema de secretaria, mas resolve a parte administrativa que vive colada ao financeiro. É onde a escola pequena mais sente alívio, porque ali a secretária e o financeiro são a mesma pessoa.

### 4.1 Secretaria e atendimento

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Responder "está em dia?" em um olhar | Ficha financeira do aluno | Coberto |
| Segunda via no balcão | Secretaria emite 2ª via | Coberto |
| Saber quem pode rematricular, sem trocar de sistema | Rematrícula informada | Coberto |
| Cadastro de aluno e responsável sem o Alcance | Cadastro próprio no modo isolado | Coberto |
| Atualização cadastral pelo próprio responsável | RF-POR-08 | Coberto |
| Carga inicial por planilha | Importação | Coberto |
| Declarações financeiras (quitação, valores pagos) | Informe de IR e comprovantes | Parcial — falta a declaração de quitação (achado 7) |
| Cobrar taxa de segunda via de documento | Item cobrável "segunda via de documento" | **Validar** (achado 5) |
| Lista de espera, captação e funil de matrícula nova | — | Fora — é CRM de admissões; ponto de contato é a reserva de vaga (3.2) |

### 4.2 Controle interno e governança

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Quem pode fazer o quê | Seis perfis e matriz de permissões | Coberto |
| Limite de valor por pessoa | Alçadas configuráveis (RF-ADM-04) | Coberto |
| Aprovação em vez de bloqueio | Solicitação pendente acima da alçada | Coberto |
| Saber quem alterou o quê | Auditoria somente de inserção (RF-ADM-05) | Coberto |
| Evitar edição retroativa | Imutabilidade e fechamento mensal | Coberto |
| Uma pessoa com dois papéis, de forma declarada | Acúmulo explícito e auditado | Coberto |
| Direção ver o total sem bisbilhotar o caso | Agregado por padrão; abertura individual auditada | Coberto |
| Segregação entre quem emite e quem dá baixa | — | Lacuna menor — a matriz permite ao Operador as duas coisas; em escola maior é ponto de auditoria |

### 4.3 Conformidade e proteção de dados

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Não aplicar sanção pedagógica por dívida | Ausência de funcionalidade, verificada em teste | Coberto |
| Não expor dívida ao professor | Rotas inexistentes para o perfil | Coberto |
| Recusa de rematrícula como decisão humana | Sugerida, nunca automática | Coberto |
| Cobrança dentro do CDC | Janela de horário, teto de frequência, canal restrito | Coberto |
| LGPD: mínimo necessário, CPF cifrado, retenção | Seção de conformidade | Coberto |
| Atender pedido do titular | Acesso e correção pelo portal | Parcial — falta o fluxo de pedido de eliminação e o relatório de dados do titular |
| Registro das operações de tratamento e de incidentes | — | Lacuna menor — obrigação da escola; o sistema pode entregar o inventário de dados pronto |

### 4.4 Comunicação com as famílias

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Avisar antes, no dia e depois do vencimento | Régua por evento e prazo | Coberto |
| Modelos de mensagem revisados | RF-ADM-06 | Coberto |
| Histórico de tudo o que foi dito | Contato de cobrança registrado | Coberto |
| Canal de mensagem instantânea | "E-mail e mensagem" | Parcial — o canal não é nomeado; WhatsApp exige provedor oficial, modelo aprovado e custo por mensagem; SMS é o plano B |
| Portal para pagar e sair | Portal do responsável | Coberto |
| Comunicado financeiro em massa (reajuste, calendário) | — | Lacuna menor — reaproveita a infraestrutura da régua |

### 4.5 Gestão documental

| Necessidade da escola | Como o Lastro atende | Situação |
| --- | --- | --- |
| Contrato guardado e recuperável | `contrato.documento_id` | Coberto |
| Aditivo com aceite em mudança de valor | RF-CTR-10 | Coberto |
| Comprovantes e notas para baixar | Portal | Coberto |
| Dossiê de cobrança montado | RF-INA-05 | Coberto |
| Comprovação de convênio e de bolsa anexada | — | Lacuna menor — a concessão guarda "critério" em texto, não o documento |

### 4.6 Administrativo fora do escopo

| Domínio | Decisão da especificação | Avaliação |
| --- | --- | --- |
| Folha e RH | Fora | Correta. Outro domínio e outro comprador |
| Compras e estoque de material | Fora | Correta |
| Cantina, PDV e maquininha | Fora | Correta. Há um gancho comercial futuro com produto próprio de PDV, sem acoplar agora |
| Patrimônio e manutenção | Não citado | Fora, por coerência |
| Transporte escolar | Não citado | Fora; se a escola cobrar, entra como contrato acessório |
| Cobrança judicial | Fora, com dossiê | Correta |

## 5. Achados

Em ordem de impacto sobre o projeto.

### Achado 1 — Pix Automático não está na especificação

O Banco Central liberou o Pix Automático em 16 de junho de 2025: o responsável autoriza uma vez, define um valor máximo, e o débito ocorre a cada vencimento, sem convênio bancário e em qualquer dia. Mensalidade escolar é um dos usos citados em praticamente todo material sobre o produto.

Para o Lastro isso importa mais do que parece: ataca o indicador 2 (baixa automática), reduz a inadimplência por esquecimento, que é a mais barata de eliminar, e é argumento de venda imediato.

**Recomendação.** Incluir como requisito Importante, na fase 3, com três cuidados: a autorização é uma entidade nova (mandato por contrato, com valor máximo e situação); a parcela com desconto de pontualidade e a parcela proporcional precisam caber no valor máximo autorizado; e o cancelamento pelo responsável, feito no app do banco, tem de voltar ao Lastro e reativar a cobrança normal.

### Achado 2 — A NFS-e deixou de ser "cada cidade, um projeto"

A especificação trata a NFS-e como a integração mais trabalhosa e recomenda intermediador. Desde janeiro de 2026 todos os municípios devem estar integrados ao padrão nacional, e desde 1º de setembro de 2026 as empresas do Simples Nacional emitem obrigatoriamente por ele. O ambiente nacional oferece emissor web e API. Lucro Presumido e Lucro Real ainda seguem a regra da prefeitura, com migração em curso, e houve relatos de instabilidade na plataforma no início de 2026.

**Recomendação.** Manter a interface "emissor fiscal" abstrata, como está. Mudar a ordem: primeira implementação pela API nacional; intermediador como segunda, para municípios e regimes que ainda não migraram. A decisão final depende do regime tributário e do município da escola piloto — passa a ser pergunta de onboarding.

### Achado 3 — Reforma tributária: a nota já pede campos novos

A LC 214/2025 dá aos serviços de educação redução de 60% nas alíquotas de IBS e CBS; entidades sem fins lucrativos seguem imunes. Em 2026 as alíquotas são de teste, a CBS entra de fato em 2027 e o IBS transita de 2029 a 2033. Desde janeiro de 2026 o enquadramento depende de códigos informados por item na nota (CST e classificação tributária de IBS/CBS).

**Recomendação.** O Lastro não calcula tributo — isso é do contador. Mas `RF-ADM-03` (dados fiscais) precisa prever os códigos de classificação por item cobrável, e o item cobrável precisa dizer se é serviço educacional do rol beneficiado ou não: mensalidade é, uniforme e passeio provavelmente não. É um campo a mais agora ou uma migração depois.

### Achado 4 — Matrícula cobrada além da anuidade

A especificação admite "12 ou 13 parcelas incluindo a matrícula". Pela Lei 9.870 a matrícula é uma das parcelas da anuidade; cobrá-la como valor adicional ao total contratado é prática apontada como irregular por órgãos de defesa do consumidor.

**Recomendação.** O modelo já está certo ao partir do valor anual. Falta tornar isso invariável: `valor_matrícula + Σ parcelas = valor_anual`, verificado no cadastro do plano e em teste de propriedade. E a reserva de vaga paga deve ser compensada na primeira parcela.

### Achado 5 — Taxa de segunda via de documento escolar

A tabela de itens cobráveis lista "segunda via de documento" como avulso de alto volume. Há entendimento de que documentos escolares essenciais (histórico, declaração de transferência) estão cobertos pela anuidade e não podem ser cobrados à parte.

**Recomendação.** Manter o item cobrável genérico, mas não sugerir esse exemplo no produto, e validar com o jurídico quais documentos admitem taxa. Isso conversa com a proibição 5 da especificação: o Lastro nunca condiciona documento escolar.

### Achado 6 — Informe de imposto de renda

A especificação afirma que "a escola é obrigada a informar à Receita os pagamentos recebidos por responsável". Não encontrei base para uma declaração desse tipo feita por escolas; o que as fontes descrevem é o contrário: o contribuinte informa nome e CNPJ da instituição e o valor pago, e guarda o comprovante. A dedução por instrução tem teto anual por pessoa (R$ 3.561,50 nas declarações recentes).

**Recomendação.** O informe continua valioso e o regime de caixa continua correto — só muda a justificativa: é um serviço ao responsável e redução de atendimento em março e abril, não obrigação acessória. Corrigir o texto e **validar com o contador**. Atenção ao rateio: com dois responsáveis financeiros, o informe é por CPF pagador.

### Achado 7 — Declaração anual de quitação

A Lei 12.007/2009 obriga prestadores de serviço a emitir, todo ano, declaração de quitação dos débitos do ano anterior. A especificação não a prevê.

**Recomendação.** Requisito novo no portal, ao lado do informe de IR: gerada automaticamente para contratos sem saldo em aberto no ano. Custo baixo, pois usa os mesmos dados. **Validar** prazo e forma com o jurídico.

### Achado 8 — Sem despesa, a previsão de caixa é meia previsão

O painel "previsão de caixa" entrega à direção a receita esperada. A pergunta que a direção faz é outra: vai sobrar ou faltar? A exclusão de contas a pagar é defensável na primeira versão — o problema que vende é a receita —, mas é a ausência que mais empurra a escola para manter um segundo sistema.

**Recomendação.** Manter fora das fases 1 a 3. Renomear o painel para "previsão de recebimento", que é o que ele mostra. Planejar um contas a pagar enxuto (fornecedor, título, vencimento, baixa, categoria) como fase 5, sem plano de contas nem escrituração, e só depois de uma escola piloto pedir.

### Achado 9 — Reajuste: prazo e planilha de custos

A regra de reajuste registra a data da comunicação, mas não o prazo. A Lei 9.870 exige divulgação da proposta de contrato, do valor da anuidade e do número de vagas por classe com 45 dias de antecedência da data final de matrícula, e liga o reajuste à variação de custos.

**Recomendação.** Requisito próprio no submódulo de contratos: calendário de rematrícula com a data-limite calculada, alerta ao gestor e registro da publicação. A planilha de custos fica como anexo do reajuste, sem cálculo — o sistema guarda, não elabora.

### Achado 10 — Multiunidade precisa entrar no modelo desde o início

Múltiplas unidades por mantenedora estão na fase 4, mas nenhuma entidade do modelo de dados carrega `escola` ou `unidade`. Acrescentar isso depois significa migrar todas as tabelas e revisar todas as chaves únicas (plano, nosso número, numeração de nota).

**Recomendação.** Colocar `unidade_id` em todas as entidades desde a fase 0, com uma única unidade padrão. A funcionalidade fica para a fase 4; o custo de não quebrar o banco é pago agora, quando é quase zero.

> **Revisto em 13 nov 2026.** O Alcance decidiu, na ADR-0008, por uma instância por escola, sem `escola_id` nas tabelas, com reavaliação na Fase 2. O Lastro usa a mesma stack e segue a mesma decisão: a recomendação acima fica registrada como custo conhecido, a reavaliar junto com o Alcance, e **não** entra na fase 0.

### Achado 11 — O diagrama do ciclo da parcela não está no arquivo

A seção "Ciclo de vida da parcela" traz só um marcador de conteúdo incorporado. O Anexo A deste estudo reconstrói o diagrama a partir da tabela de estados.

## 6. Inconsistências internas da especificação

| # | Onde | Problema | Resolução adotada no plano |
| --- | --- | --- | --- |
| 1 | RF-REL-06 × roadmap | NFS-e é "Obrigatório" (primeira versão), mas o roadmap a coloca na fase 3 | Fase 1 emite nota por fora; NFS-e sobe para a fase 2B se a escola piloto exigir |
| 2 | RF-INA-03 e RF-INA-04 × roadmap | Acordo é "Obrigatório", mas está na fase 3 | Acordo simples entra na fase 1; simulação e alçadas finas ficam na fase 3 |
| 3 | RF-REL-05 × roadmap | Exportação contábil é "Obrigatório", mas "parametrizável" só na fase 4 | Exportação em CSV fixo na fase 1; layout parametrizável na fase 4 |
| 4 | Regras de negócio | As regras usam o prefixo `RF-01` a `RF-10`, que colide com os requisitos `RF-<submódulo>-<n>` | Renomear para `RN-01` a `RN-10` |
| 5 | Painel | "Previsão de caixa" mostra só receita | Renomear para "previsão de recebimento" |
| 6 | Título do arquivo | O documento ainda se chama "Alcance Financeiro" | Nome do arquivo já ajustado; título interno a atualizar quando o nome "Lastro" for confirmado |

## 7. Recomendações de escopo

| Item | Origem | Destino sugerido |
| --- | --- | --- |
| `unidade_id` em todas as entidades | Achado 10 | Não entra: segue a ADR-0008 do Alcance; reavaliar na fase 4 |
| Invariante matrícula + parcelas = anuidade | Achado 4 | Fase 0, no motor de cálculo |
| Classificação tributária por item cobrável | Achado 3 | Fase 0 (modelo), fase da NFS-e (uso) |
| Renomear regras para `RN-` | Seção 6 | Fase 0 |
| Calendário de rematrícula com prazo de 45 dias | Achado 9 | Fase 2 |
| Declaração anual de quitação | Achado 7 | Fase 1, junto do informe de IR |
| Reserva de vaga compensável | 3.2 | Fase 2 |
| Detecção automática de irmãos | 3.3 | Fase 2 |
| Registro de devolução feita por fora | 3.6 | Fase 1 |
| Pix Automático | Achado 1 | Fase 3 |
| NFS-e pela API nacional | Achado 2 | Fase 3, ou antes conforme a escola piloto |
| Importação de extrato para conciliação | 3.6 | Fase 3 |
| Rateio entre dois responsáveis | 3.2 | Subir de Desejável para Importante |
| Contas a pagar enxuto | Achado 8 | Fase 5, sob demanda |

## 8. Fontes consultadas

- Pix Automático — [Contabilizei](https://www.contabilizei.com.br/contabilidade-online/pix-automatico-o-que-e-e-como-vai-funcionar/), [Teletime](https://teletime.com.br/04/06/2025/pix-automatico-para-pagamentos-recorrentes-fica-disponivel-dia-16/), [Jornal Contábil](https://www.jornalcontabil.com.br/noticia/pix-automatico-passa-a-valer-veja-como-funciona/)
- NFS-e padrão nacional — [Contábeis](https://www.contabeis.com.br/noticias/71679/nfs-e-nacional-sera-obrigatoria-para-municipios-a-partir-de-2026/), [Fenacon](https://fenacon.org.br/reforma-tributaria/nota-fiscal-de-servico-eletronica-nfs-e-sera-obrigatoria-a-partir-de-janeiro-de-2026/), [Jettax](https://www.jettax.com.br/?p=27477), [Nota Gateway](https://notagateway.com.br/?p=12500)
- Reforma tributária e educação — [SINEPE-PE](https://www.sinepe-pe.org.br/imagens/noticias/REFORMA-TRIBUTARIA-O-QUE-AS-ESCOLAS-PRIVADAS-PRECISAM-SABER.pdf), [Taxup](https://taxup.com.br/reforma-tributaria-educacao/), [Migalhas](https://www.migalhas.com.br/depeso/442311/reforma-tributaria-53-a-educacao-na-lc-214-25)
- Lei 9.870/1999 — [texto na Câmara](https://www2.camara.leg.br/legin/fed/lei/1999/lei-9870-23-novembro-1999-369698-normaatualizada-pl.pdf), [Procon Campinas](https://procon.campinas.sp.gov.br/sites/procon.campinas.sp.gov.br/files/arquivos-pesquisa/material%20escolar%202024.pdf), [Idec](https://idec.org.br/node/21530), [Times Brasil](https://timesbrasil.com.br/brasil/rematricula-escolar-exige-atencao-a-reajustes-e-novas-regras-de-mensalidade/)
- Imposto de renda, despesa com instrução — [B3 Bora Investir](https://borainvestir.b3.com.br/noticias/imposto-de-renda/como-declarar-gastos-com-educacao-no-imposto-de-renda/), [Econet](https://blog.econeteditora.com.br/despesa-com-instrucao-na-daa/)
- Lei 12.007/2009 (declaração de quitação) — citada de conhecimento geral, sem consulta nesta data; conferir o texto antes de implementar.

## Anexo A — Ciclo de vida da parcela (reconstruído)

Sete estados e as transições da tabela da especificação.

```mermaid
stateDiagram-v2
    [*] --> prevista
    prevista --> emitida: cobrança emitida
    prevista --> cancelada: rescisão ou erro
    emitida --> paga: pagamento integral
    emitida --> parcial: pagamento a menor
    emitida --> vencida: virada do dia útil
    emitida --> cancelada: rescisão ou erro
    vencida --> paga: pagamento com encargos
    vencida --> parcial: pagamento a menor
    vencida --> renegociada: acordo firmado
    parcial --> paga: saldo quitado
    parcial --> vencida: saldo vence
    parcial --> renegociada: acordo firmado
    paga --> vencida: estorno (com alçada)
    renegociada --> [*]
    cancelada --> [*]
```

A tabela de estados soma mais de nove transições quando se contam todas as saídas; o cabeçalho do diagrama original fala em nove. Vale conferir contra o original antes de fixar a máquina de estados em código.
