# Módulo Financeiro do Alcance

> **Origem:** especificação escrita em 2026-10-26, quando o financeiro era um produto separado chamado **Lastro**. Realinhada em 2026-11-25 pela [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md), que o trouxe para dentro do Alcance: mesmo repositório, banco, binário e implantação. As seções de negócio (modelo escolar, requisitos, fórmulas, ciclo da parcela, integrações, conformidade, testes) seguem valendo como foram escritas; as de topologia, nome e acoplamento foram reescritas. O alinhamento funcional com a concorrência está no [estudo de paridade](../02-estudos/estudo-paridade-clipescola.md).
>
> Onde esta especificação e a ADR-0027 divergirem, **vale a ADR** (`CLAUDE.md`, fontes da verdade).

## Visão geral

O módulo financeiro cuida do dinheiro da escola: contratos, mensalidades, descontos, cobrança, recebimento e inadimplência. É um **módulo do Alcance**, no mesmo sistema, ligado por escola e **desligado por padrão** — a escola que só quer o registro pedagógico não vê o financeiro em lugar algum.

### Por que módulo interno, e não produto separado

Até 2026-11-19 o financeiro era desenhado como produto separado, com banco, binário e implantação próprios, acoplado por API de leitura e eventos. A [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) reverteu isso. As razões, em ordem de peso:

**A plataforma é vendida numa só contratação.** Decisão do responsável em 2026-11-24: ao contrário do concorrente, que vende por módulos, o Alcance oferece todas as funcionalidades numa contratação única. Dois produtos, com duas marcas, duas instalações e dois bancos contrariam a forma de vender.

**O precedente do Comunica funcionou.** A [ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md) recusou o mesmo padrão de produto separado para o módulo de comunicação e provou que a separação pode ser garantida **dentro** do mesmo processo, por rotas, sessão e perfis próprios, com teste que percorre o roteador.

**O acoplamento custava caro e entregava pouco.** Cópia local de aluno, responsável e turma; quatro eventos; contrato de leitura versionado; reconciliação inicial por nome e data de nascimento. Tudo isso existia para permitir vender o financeiro sozinho — o que deixou de ser objetivo. Para um desenvolvedor solo, era custo sem retorno, e cada cópia de cadastro é uma classe de defeito.

**O que não mudou:** a separação entre pedagógico e financeiro continua sendo **requisito de arquitetura**, não configuração. Ela só deixou de ser consequência da topologia e passou a ser garantida por estrutura e por teste. As proibições estão adiante, e nenhuma delas foi afrouxada.

### O que o módulo resolve

| Problema na escola | O que o módulo faz |
| --- | --- |
| Contrato em papel, reajuste manual por planilha | Contrato digital com plano, descontos e vigência |
| Mensalidade calculada à mão, aluno a aluno | Geração automática das parcelas do ano |
| Boleto emitido um a um no site do banco | Emissão em lote, com PIX e cartão |
| Baixa manual conferindo extrato | Conciliação automática por retorno bancário |
| Inadimplência descoberta tarde demais | Régua de cobrança e painel de risco |
| Bolsa e desconto sem controle de impacto | Receita prevista contra receita concedida |
| Secretaria sem saber quem pode rematricular | Situação financeira visível no ato da rematrícula |

### Objetivos

| # | Objetivo | Indicador de sucesso |
| --- | --- | --- |
| 1 | Gerar e cobrar o ano letivo inteiro sem planilha | Zero parcelas criadas manualmente numa escola em regime |
| 2 | Conciliar recebimentos sem conferência manual | Acima de 95% das baixas automáticas |
| 3 | Antecipar a inadimplência em vez de constatá-la | Risco sinalizado antes do vencimento, não depois |
| 4 | Ficar invisível quando desligado | Com o módulo desligado, o Alcance se comporta de forma idêntica: rotas em 404, nenhum menu, nenhuma coluna |
| 5 | Separar dinheiro de pedagogia | Professor nunca vê situação financeira de aluno |
| 6 | Manter a escola dentro da lei | Nenhuma sanção pedagógica por inadimplência é possível no sistema |

O objetivo 5 merece destaque desde já. Em muitos sistemas escolares a situação financeira vaza para a tela do professor, e a consequência é conhecida: o aluno inadimplente passa a ser tratado de outro modo. O módulo trata essa separação como requisito de arquitetura, não como configuração — e, por estar agora no mesmo banco e no mesmo processo, ela depende de teste e de revisão, não da distância física entre dois sistemas.

### Para quem

Usuário primário é o operador financeiro ou a secretaria, que emite, cobra e dá baixa. Usuário secundário é a direção, que acompanha receita e inadimplência. O responsável financeiro pelo aluno é usuário externo, pelo portal: consulta faturas, paga e baixa comprovantes.

## Nome e identidade

**Uma marca: Alcance.** O módulo não tem nome comercial próprio, não tem logotipo próprio e não tem matiz próprio. Na interface ele é a área "Financeiro" do Alcance; no código, o pacote é `financeiro`.

O nome **Lastro** foi descontinuado pela ADR-0027, como produto e como marca. A identidade visual criada para ele — símbolo, logotipo horizontal, claro e escuro, em SVG, PNG e JPG — fica preservada em [05-identidade-visual/logos-lastro](../05-identidade-visual/logos-lastro/LEIAME.md) como registro histórico, sem uso previsto. A decisão L-01 (aprovação do nome) e a L-02 (matiz próprio por produto) perderam objeto.

O sistema de design continua um só, versionado em um lugar só: os tokens de `docs/design/tokens.json`. O módulo financeiro consome os mesmos tokens, a mesma tipografia (Figtree e IBM Plex Mono), os mesmos componentes e os mesmos padrões de grade e formulário do resto do Alcance. Ele não acrescenta nada visual próprio além dos ícones de domínio que a seção de interface descreve.

## Integração com o núcleo

O módulo faz parte do Alcance. Não há dois produtos, não há fronteira entre sistemas e não há nada a acoplar.

| Aspecto | Como é |
| --- | --- |
| Repositório | O mesmo do Alcance |
| Binário | O mesmo; o módulo é um pacote `internal/servico/financeiro` e um grupo de rotas |
| Banco | O mesmo PostgreSQL, nas mesmas migrações |
| Implantação | A mesma; nada a instalar à parte |
| Cadastro de aluno, turma, ano letivo e responsável | **O do Alcance**, lido por chave estrangeira |
| Identidade | A conta que o usuário já tem; nada de OIDC entre produtos |
| Sistema de design | O mesmo, com os mesmos tokens |

### O que caiu com a ADR-0027

O desenho anterior previa uma fronteira entre dois produtos. Nada disso existe mais, e nenhum documento derivado deve voltar a citá-los como vigentes:

| O que havia | O que vale agora |
| --- | --- |
| Contrato de leitura versionado, com quatro recursos | Leitura direta das tabelas do Alcance, por chave estrangeira |
| Quatro eventos (`matricula.efetivada`, `matricula.encerrada`, `turma.alterada`, `ano_letivo.aberto`) | Os mesmos fatos, lidos pelo financeiro no mesmo banco **depois** da gravação do núcleo — nunca dentro da transação nem no caminho de resposta de um serviço do núcleo (proibição 2). O mecanismo é fixado no contrato do primeiro marco ([plano, seção 6](../03-planejamento/plano-de-projeto.md#6-arquitetura-de-referência)) |
| Cópia local de aluno, responsável e turma, com `origem` e `id_externo` | Nenhuma cópia; nenhuma reconciliação por nome e data de nascimento |
| Identidade compartilhada por OIDC, com o Alcance como provedor (L-03) | A sessão do Alcance; a L-03 perdeu objeto |
| Passo de configuração para ligar o acoplamento | Uma chave por escola, que liga ou desliga o módulo |
| Versionamento de contrato entre produtos | Nenhum; o módulo evolui com o resto do sistema |
| O financeiro rodando sozinho, sem o Alcance | Não existe. O módulo é parte do Alcance |

### O que o módulo lê do núcleo

Leitura direta, por chave estrangeira, sem cópia:

| Dado | Por que o financeiro precisa |
| --- | --- |
| Aluno (identificador, nome, situação de matrícula) | A parcela é devida por um aluno matriculado |
| Turma, série, turno e ano letivo | O plano de pagamento é por série e ano |
| Responsável e vínculo com o aluno (D-07) | O contrato é firmado com o responsável, não com o aluno |
| Matrícula e sua situação, com data | Transferência ou desligamento interrompe o faturamento |
| Atividades do contraturno (ADR-0016) | Geram item cobrável |

O **responsável financeiro**, com CPF e endereço, é cadastro do módulo, em tabela própria ligada ao `responsavel` do Alcance por chave estrangeira. O `responsavel` pedagógico continua sem CPF e sem endereço, como a D-07 definiu.

### O que o módulo nunca faz

Proibições de arquitetura, verificadas em teste (CF-41, CF-50 a CF-56), não recomendações. Elas valiam quando o financeiro era outro produto e **valem igual** agora que é o mesmo processo — com mais rigor, porque a topologia já não as garante sozinha:

1. **Escrever no núcleo.** O módulo lê aluno, turma, matrícula e responsável. Não altera nenhum deles, nem nota, chamada ou objetivo.
2. **Bloquear operação pedagógica.** Nenhuma chamada, avaliação, boletim ou consulta pedagógica consulta o financeiro antes de responder. Nenhum serviço pedagógico chama serviço financeiro.
3. **Expor dívida ao professor.** O perfil de professor não tem acesso a nenhuma rota do módulo. Não é permissão negada: é ausência de rota. Um teste percorre o roteador e falha se uma rota financeira não estiver classificada.
4. **Marcar o aluno.** Nenhum indicador de situação financeira existe em tela pedagógica — sem ícone, sem cor, sem ordenação por devedor, sem filtro.
5. **Reter documento escolar.** Boletim, histórico e declaração são emitidos pelo núcleo e não consultam o módulo. A seção de conformidade explica a base legal.
6. **Aparecer quando desligado.** Com o módulo desligado, as rotas respondem 404 e nenhum menu, coluna ou relatório muda.

A regra 3 é a que exige disciplina real. É tentador dar à coordenação uma visão "completa" do aluno. A visão completa é exatamente o que a lei e a ética escolar pedem que não exista nessa tela.

### O Alcance sem o módulo

Com o módulo desligado, o Alcance é o que a especificação do pedagógico descreve, sem lacuna visível: nenhum menu vazio, nenhuma tela que peça ativação, nenhuma coluna em branco. A escola que nunca ligar o financeiro não deve perceber que ele existe. Isso é o objetivo 4, e é caso de teste.

## Atores e permissões

O módulo traz perfis próprios. Nenhum perfil do núcleo ganha capacidade financeira por herança, e nenhum perfil financeiro enxerga dado pedagógico além do mínimo para identificar o aluno.

### Perfis

| Perfil | Quem é | Alcance |
| --- | --- | --- |
| Operador financeiro | Auxiliar do setor financeiro | Emite, cobra, dá baixa, negocia dentro de limites |
| Gestor financeiro | Responsável pelo setor | Tudo do operador, mais descontos, bolsas, cancelamentos e estornos |
| Secretaria | Atendimento e matrícula | Consulta situação, emite segunda via, registra contrato; não dá baixa |
| Direção | Mantenedora ou diretor | Leitura de todos os painéis e relatórios; nenhuma operação |
| Responsável | Pai, mãe ou responsável legal | Portal externo: suas próprias faturas e as dos alunos sob sua responsabilidade |
| Contador | Escritório contábil, usuário externo | Exportações e documentos fiscais, somente leitura |

### Matriz de permissões

Legenda: **C** criar · **L** ler · **E** editar · **X** excluir · **A** aprovar · **—** sem acesso

| Recurso | Operador | Gestor | Secretaria | Direção | Responsável | Contador |
| --- | --- | --- | --- | --- | --- | --- |
| Plano de pagamento | L | C L E X | L | L | — | — |
| Contrato | C L E | C L E X | C L E | L | L (os seus) | — |
| Desconto e bolsa | L | C L E X A | L | L | L (os seus) | — |
| Parcela | C L E | C L E X | L | L | L (as suas) | L |
| Emissão de cobrança | C L | C L | C L (2ª via) | L | L (as suas) | — |
| Baixa de pagamento | C L | C L E X | — | L | — | L |
| Estorno | — | C L A | — | L | — | L |
| Negociação e acordo | C L | C L E A | — | L | L (os seus) | — |
| Régua de cobrança | L | C L E X | L | L | — | — |
| Caixa e conciliação | C L | C L E | — | L | — | L |
| Nota fiscal | C L | C L E X | L | L | L (as suas) | L |
| Painéis financeiros | L | L | L (limitado) | L | — | — |
| Exportação contábil | — | C L | — | L | — | C L |
| Parâmetros do módulo | — | C L E | — | L | — | — |

### Separação entre pedagógico e financeiro

A regra é simétrica e vale nos dois sentidos:

1. **Professor e coordenação não acessam o módulo.** Não há permissão a conceder: as rotas do financeiro não existem para esses perfis.
2. **O financeiro vê do aluno apenas identificação.** Nome, turma, ano, situação de matrícula e responsável. Não vê nota, falta, objetivo, anexo nem observação.
3. **Um mesmo usuário pode acumular perfis** — em escola pequena a secretária costuma ser as duas coisas. O acúmulo é explícito, registrado e auditado, nunca implícito.
4. **A direção vê os dois lados**, porque é quem responde pela escola. Ainda assim, vê o financeiro agregado por padrão; abrir o caso de um aluno específico é ação registrada em auditoria.

### Alçadas

Operações de valor pedem alçada, configurável por escola. Os padrões sugeridos:

| Operação | Operador | Gestor | Direção |
| --- | --- | --- | --- |
| Desconto pontual numa parcela | até 10% | até 50% | acima de 50% |
| Bolsa contratual | — | até 50% | acima de 50% |
| Cancelamento de parcela | — | sim | — |
| Estorno de pagamento | — | sim | acima de valor configurado |
| Acordo de parcelamento | até 6 parcelas | até 12 | acima de 12 |
| Baixa manual sem retorno bancário | sim, com justificativa | sim | — |

Toda operação acima da alçada gera solicitação pendente, não erro. Quem tem alçada aprova ou recusa, com justificativa, e tudo fica na trilha de auditoria.

## Escopo

### Dentro do escopo

- Planos de pagamento por série, ano letivo e turno
- Contrato de prestação de serviços educacionais, com vigência e responsável financeiro
- Descontos, bolsas e convênios, com regra de aplicação e vigência
- Geração das parcelas do ano letivo e de cobranças avulsas
- Emissão de boleto, PIX e link de cartão
- Recebimento, baixa automática por retorno bancário e baixa manual
- Régua de cobrança por mensagem, com histórico
- Negociação, acordo de parcelamento e renegociação
- Inadimplência, com painel de risco e indicadores
- Caixa, conciliação bancária e fechamento diário
- Emissão de NFS-e e informe anual de pagamento para imposto de renda
- Exportação contábil
- Portal do responsável
- Rematrícula com verificação de situação financeira

### Fora do escopo

| Item | Motivo |
| --- | --- |
| Contabilidade completa | Plano de contas, razão e balanço são do contador; o módulo exporta, não escritura |
| Folha de pagamento de funcionários | Outro domínio, outra legislação, outro comprador |
| Contas a pagar e tesouraria | Possível fase futura; o foco inicial é a receita, que é o problema da escola |
| Compra e estoque de material | Negócio distinto, frequentemente terceirizado |
| Cobrança judicial | O módulo prepara o dossiê; a ação é do jurídico |
| Antecipação de recebíveis | Produto financeiro, exige licença própria |
| Maquininha e PDV presencial | A cantina é outro negócio |
| Emissão de certificado digital | Infraestrutura da escola, não do sistema |

### Premissas

1. A escola é pessoa jurídica com CNPJ, emite NFS-e e tem conta bancária própria.
2. O ciclo de cobrança é mensal, com parcela de matrícula e geralmente doze ou treze parcelas por ano.
3. O contrato é firmado com um responsável financeiro maior de idade, que pode não ser o responsável pedagógico.
4. Um aluno tem um contrato vigente por ano letivo; um responsável pode ter vários alunos.
5. A escola opera no Brasil, sob legislação brasileira, em português e em reais.

### Restrições

1. **Nenhuma sanção pedagógica por inadimplência é possível no sistema.** Não é configuração: é ausência de funcionalidade. A seção de conformidade traz a base legal.
2. Valores monetários nunca usam ponto flutuante. Todo cálculo é em centavos inteiros, com arredondamento explícito e documentado.
3. Nenhum dado de cartão trafega ou é armazenado pelo módulo. O pagamento por cartão ocorre no ambiente do adquirente.
4. O módulo não inicia transferência de dinheiro. Ele emite cobrança e registra recebimento; movimentação bancária é da escola.
5. Toda operação que altera valor devido é irreversível por edição: corrige-se por lançamento compensatório, com rastro.

## Modelo de negócio escolar

A receita de uma escola tem forma própria: é contratada uma vez por ano, cobrada em parcelas iguais, corroída por descontos de várias origens e interrompida no meio do caminho por transferências. O módulo modela isso em quatro camadas.

### As quatro camadas

| Camada | O que define | Quem mantém |
| --- | --- | --- |
| Plano | Quanto custa a série, no ano, com que calendário de vencimento | Gestor financeiro, uma vez por ano |
| Contrato | Que aluno, que responsável, que plano, que descontos, que vigência | Secretaria, na matrícula |
| Parcela | Quanto é devido, quando, por quem | Gerado pelo sistema |
| Cobrança | Como aquela parcela foi apresentada para pagamento | Gerado na emissão |

A separação entre parcela e cobrança é o que permite reemitir um boleto vencido sem criar nova dívida: a parcela é a obrigação, a cobrança é o instrumento. Uma parcela pode ter várias cobranças ao longo da vida; a dívida continua sendo uma só.

### Plano de pagamento

| Campo | Regra |
| --- | --- |
| Série e ano letivo | Chave do plano; o módulo lê a série do núcleo |
| Turno | Integral costuma ter valor próprio |
| Valor anual | Valor cheio do serviço no ano |
| Número de parcelas | Normalmente 12; algumas escolas usam 13 incluindo a matrícula |
| Valor da matrícula | Parcela de entrada, se houver |
| Dia de vencimento | Dia do mês; a escola costuma oferecer 5, 10 ou 15 |
| Mês da primeira parcela | Geralmente fevereiro, podendo ser janeiro |
| Desconto de pontualidade | Percentual até o vencimento, se a escola adotar |
| Vigência | Ano letivo a que o plano pertence |

O valor anual é a referência legal: a Lei 9.870/1999 trata a anuidade escolar como o valor contratado, dividido em parcelas. Modelar assim — anual primeiro, parcela depois — evita a distorção comum de tratar a mensalidade como preço e perder o total contratado de vista.

### Itens cobráveis além da mensalidade

| Tipo | Natureza | Observação |
| --- | --- | --- |
| Matrícula ou rematrícula | Parcela do plano | Costuma ser a primeira |
| Material didático | Avulso ou parcelado | Pode ser de terceiro, com repasse |
| Uniforme | Avulso | Frequentemente fora do sistema |
| Atividade extracurricular | Recorrente, vigência própria | Esportes, idiomas, robótica |
| Período integral ou contraturno | Recorrente | Pode ser contratado no meio do ano |
| Passeio e evento | Avulso | Cobrança pontual, por turma |
| Segunda via de documento | Avulso | Valor pequeno, alto volume |
| Taxa de reposição | Avulso | Prova de segunda chamada, por exemplo |

Atividades recorrentes com vigência própria são o caso que mais quebra sistemas financeiros escolares: o aluno entra no judô em maio e sai em setembro, e isso tem de alterar quatro parcelas sem tocar nas demais. O modelo trata cada item recorrente como contrato acessório, com vigência independente do contrato principal.

### Descontos e bolsas

| Tipo | Origem | Aplicação típica |
| --- | --- | --- |
| Pontualidade | Política da escola | Percentual até o vencimento |
| Irmão | Política da escola | Percentual no segundo filho em diante |
| Antecipação anual | Política da escola | Pagamento à vista do ano |
| Convênio | Empresa ou entidade conveniada | Percentual, com comprovação anual |
| Bolsa de estudo | Concessão da escola | Percentual ou valor, com vigência e critério |
| Filantropia | Obrigação legal da entidade | Bolsa integral ou parcial, com prestação de contas |
| Funcionário | Benefício | Percentual, enquanto durar o vínculo |
| Negociação pontual | Decisão comercial | Parcela específica, com alçada |

Cada concessão guarda **origem, percentual ou valor, vigência, critério e quem autorizou**. Sem isso a escola não consegue responder a duas perguntas que a direção sempre faz: quanto de receita foi concedida este ano, e por quê.

### Receita bruta, concedida e líquida

O módulo trabalha os três números o tempo todo:

- **Bruta** — a soma dos valores de tabela de todos os contratos vigentes.
- **Concedida** — o total de descontos e bolsas aplicados.
- **Líquida** — o que a escola efetivamente espera receber.

Muitas escolas só enxergam a líquida, e descobrem tarde que estão concedendo vinte por cento da receita. Exibir os três lado a lado, em toda tela de receita prevista, é decisão de produto, não detalhe de relatório.

## Requisitos funcionais

Identificação `RF-<submódulo>-<número>`. Prioridade: **Obrigatório** entra na primeira versão do módulo, **Importante** na segunda, **Desejável** fica no backlog.

### Planos e contratos — CTR

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-CTR-01 | Cadastrar plano de pagamento por série, turno e ano letivo | Obrigatório |
| RF-CTR-02 | Copiar os planos do ano anterior aplicando reajuste percentual | Obrigatório |
| RF-CTR-03 | Registrar contrato vinculando aluno, responsável financeiro e plano | Obrigatório |
| RF-CTR-04 | Gerar contrato em PDF a partir de modelo com os dados preenchidos | Obrigatório |
| RF-CTR-05 | Conceder descontos e bolsas ao contrato, com origem, vigência e alçada | Obrigatório |
| RF-CTR-06 | Encerrar contrato por transferência ou desligamento, apurando a rescisão | Obrigatório |
| RF-CTR-07 | Contratar item recorrente acessório com vigência própria | Obrigatório |
| RF-CTR-08 | Assinar contrato eletronicamente, com registro de aceite e trilha | Importante |
| RF-CTR-09 | Executar campanha de rematrícula em lote para o ano seguinte | Importante |
| RF-CTR-10 | Exigir aceite do responsável em alteração contratual de valor | Importante |
| RF-CTR-11 | Registrar segundo responsável financeiro com rateio entre eles | Desejável |

### Faturamento — FAT

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-FAT-01 | Gerar as parcelas do ano letivo a partir do contrato | Obrigatório |
| RF-FAT-02 | Aplicar descontos vigentes no momento da geração de cada parcela | Obrigatório |
| RF-FAT-03 | Lançar cobrança avulsa para um aluno, uma turma ou uma lista | Obrigatório |
| RF-FAT-04 | Recalcular parcelas futuras quando contrato ou desconto mudar | Obrigatório |
| RF-FAT-05 | Calcular proporcional em entrada ou saída no meio do mês | Obrigatório |
| RF-FAT-06 | Cancelar parcela com motivo e trilha de auditoria | Obrigatório |
| RF-FAT-07 | Simular o impacto de um reajuste antes de aplicá-lo | Importante |
| RF-FAT-08 | Conferir, antes de gerar, a prévia das parcelas com totais por série | Importante |
| RF-FAT-09 | Importar parcelas em aberto do sistema anterior | Importante |

### Cobrança — COB

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-COB-01 | Emitir boleto bancário registrado para uma parcela | Obrigatório |
| RF-COB-02 | Emitir cobrança PIX com QR Code e chave aleatória por parcela | Obrigatório |
| RF-COB-03 | Emitir em lote todas as cobranças de um vencimento | Obrigatório |
| RF-COB-04 | Reemitir cobrança vencida com novo vencimento, sem criar nova dívida | Obrigatório |
| RF-COB-05 | Enviar a cobrança ao responsável por e-mail e mensagem | Obrigatório |
| RF-COB-06 | Gerar link de pagamento por cartão, com parcelamento | Importante |
| RF-COB-07 | Configurar régua de cobrança por evento e prazo | Importante |
| RF-COB-08 | Registrar todo contato de cobrança, automático ou manual | Importante |
| RF-COB-09 | Emitir carnê anual em PDF único | Desejável |

### Recebimento — REC

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-REC-01 | Importar retorno bancário e dar baixa automática por identificação | Obrigatório |
| RF-REC-02 | Receber confirmação de PIX e cartão por webhook do provedor | Obrigatório |
| RF-REC-03 | Registrar baixa manual com forma de pagamento e justificativa | Obrigatório |
| RF-REC-04 | Tratar pagamento a menor, a maior e em duplicidade | Obrigatório |
| RF-REC-05 | Estornar pagamento com motivo, alçada e lançamento compensatório | Obrigatório |
| RF-REC-06 | Apontar divergências de conciliação em fila de tratamento | Obrigatório |
| RF-REC-07 | Aplicar crédito em favor do responsável em parcela futura | Importante |
| RF-REC-08 | Fechar o caixa do dia com totais por forma de pagamento | Importante |

### Inadimplência — INA

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-INA-01 | Calcular juros e multa sobre parcela vencida conforme parâmetros | Obrigatório |
| RF-INA-02 | Listar inadimplentes por faixa de atraso, com valor e contato | Obrigatório |
| RF-INA-03 | Registrar acordo de parcelamento, gerando as parcelas do acordo | Obrigatório |
| RF-INA-04 | Conceder desconto em juros e multa dentro da alçada | Obrigatório |
| RF-INA-05 | Montar dossiê de cobrança com contrato, parcelas e histórico de contato | Importante |
| RF-INA-06 | Prever risco de inadimplência a partir do histórico do responsável | Desejável |
| RF-INA-07 | Integrar com serviço de protesto ou negativação, com trava de conformidade | Desejável |

### Portal do responsável — POR

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-POR-01 | Acessar com credencial própria e ver todos os alunos sob sua responsabilidade | Obrigatório |
| RF-POR-02 | Consultar faturas em aberto, pagas e vencidas | Obrigatório |
| RF-POR-03 | Baixar segunda via de boleto e copiar código PIX | Obrigatório |
| RF-POR-04 | Baixar comprovante de pagamento e nota fiscal | Obrigatório |
| RF-POR-05 | Baixar informe anual de pagamentos para imposto de renda | Obrigatório |
| RF-POR-06 | Consultar o contrato vigente e seus descontos | Importante |
| RF-POR-07 | Solicitar negociação de débito pelo portal | Importante |
| RF-POR-08 | Atualizar os próprios dados cadastrais, com confirmação da secretaria | Importante |

### Relatórios e fechamento — REL

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-REL-01 | Receita prevista do ano, em bruta, concedida e líquida | Obrigatório |
| RF-REL-02 | Recebido no período, por forma de pagamento e por série | Obrigatório |
| RF-REL-03 | Posição de inadimplência por faixa de atraso | Obrigatório |
| RF-REL-04 | Relatório de descontos e bolsas concedidos, por origem | Obrigatório |
| RF-REL-05 | Exportação contábil em layout acordado com o escritório | Obrigatório |
| RF-REL-06 | Emitir NFS-e dos recebimentos, individual ou em lote | Obrigatório |
| RF-REL-07 | Fechamento mensal com bloqueio de lançamentos retroativos | Importante |
| RF-REL-08 | Prestação de contas de bolsas para entidade filantrópica | Desejável |

### Administração — ADM

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-ADM-01 | Configurar juros, multa, correção e desconto de pontualidade | Obrigatório |
| RF-ADM-02 | Cadastrar conta bancária, convênio e credenciais de cobrança | Obrigatório |
| RF-ADM-03 | Configurar dados fiscais da escola para NFS-e | Obrigatório |
| RF-ADM-04 | Definir alçadas por perfil | Obrigatório |
| RF-ADM-05 | Consultar trilha de auditoria financeira por usuário e período | Obrigatório |
| RF-ADM-06 | Gerir modelos de contrato e de mensagem da régua | Importante |

## Regras de negócio e fórmulas

Todo cálculo opera sobre **centavos inteiros**. Ponto flutuante não entra no módulo: `0,1 + 0,2` em binário não é `0,3`, e numa escola com mil alunos esse resíduo vira divergência de conciliação todo mês.

### RF-01 · Valor da parcela

```latex
P_{base} = \left\lfloor \frac{V_{anual}}{n} \right\rfloor
```

A divisão em centavos deixa resto. O resto é somado à **primeira** parcela, não distribuído nem jogado na última: o responsável confere o total no ato da matrícula, e é a primeira parcela que ele vê primeiro.

| Anuidade | Parcelas | Parcela base | Resto | Primeira parcela |
| --- | --- | --- | --- | --- |
| R$ 12.000,00 | 12 | R$ 1.000,00 | — | R$ 1.000,00 |
| R$ 10.000,00 | 12 | R$ 833,33 | R$ 0,04 | R$ 833,37 |
| R$ 9.550,00 | 11 | R$ 868,18 | R$ 0,02 | R$ 868,20 |

### RF-02 · Ordem de aplicação dos descontos

A ordem muda o valor final, e por isso é fixa e não configurável:

1. **Descontos contratuais** (bolsa, irmão, convênio, funcionário) incidem sobre o valor da parcela, de forma **cumulativa aditiva**, nunca em cascata.
2. **Desconto de pontualidade** incide depois, sobre o valor já descontado, e só se o pagamento ocorrer até o vencimento.
3. **Negociação pontual** é lançamento à parte, sobre o valor resultante.

```latex
P_{liquida} = P_{base} \times \left( 1 - \sum_{i} d_i \right) \times (1 - d_{pont})
```

Cumulativa aditiva significa que bolsa de 30% e irmão de 10% dão 40% de desconto, não 37%. Cascata seria `0,7 × 0,9 = 0,63`. A diferença parece pequena e não é: num contrato de R$ 12.000 são R$ 360 por ano, por aluno. A escolha aditiva é a que o responsável entende quando lê o contrato, e é a que o contrato deve declarar.

O somatório dos descontos contratuais é **limitado a 100%**. Bolsa integral mais desconto de irmão não gera crédito.

### RF-03 · Juros e multa por atraso

```latex
V_{devido} = P_{liquida} + P_{liquida} \times m + P_{liquida} \times \frac{j}{30} \times a
```

onde `m` é a multa, `j` o juro mensal e `a` os dias de atraso.

| Parâmetro | Padrão sugerido | Limite usual no Brasil |
| --- | --- | --- |
| Multa | 2% | 2% em relação de consumo |
| Juros de mora | 1% ao mês, pro rata die | 1% ao mês |
| Correção monetária | Desligada | Índice contratado, se previsto |

O desconto de pontualidade **não** entra na base de juros e multa: a base é o valor contratual sem ele. Tratar o desconto perdido como acréscimo é prática que a Justiça costuma entender como multa disfarçada acima do limite.

> Os limites acima refletem a prática corrente sob o Código de Defesa do Consumidor e a Lei 9.870/1999. Não sou advogado: antes de ir a produção, confirme os parâmetros e o texto do contrato com o jurídico da escola.

### RF-04 · Proporcional de entrada e saída

Aluno que entra ou sai no meio do mês paga proporcional aos dias de vínculo:

```latex
P_{proporcional} = \left\lfloor P_{liquida} \times \frac{d_{vinculo}}{d_{mes}} \right\rfloor
```

- Contam-se dias corridos, não dias letivos.
- O dia da matrícula conta; o dia do desligamento conta.
- A parcela de matrícula nunca é proporcionalizada.
- Item recorrente acessório segue a mesma regra, pela sua própria vigência.

### RF-05 · Rescisão contratual

Na transferência ou no desligamento:

1. Parcelas vencidas e não pagas permanecem devidas, com os acréscimos.
2. A parcela do mês corrente é proporcionalizada por RF-04.
3. Parcelas futuras são canceladas, não excluídas.
4. Itens recorrentes acessórios encerram na mesma data.
5. Crédito a favor do responsável, se houver, gera devolução ou compensação — a escola escolhe a política.
6. A matrícula paga não é devolvida, salvo política própria da escola.

### RF-06 · Reajuste anual

O reajuste incide sobre o **valor anual** do plano, nunca sobre a parcela, e vale para contratos do ano seguinte. Contrato vigente não é reajustado no meio do ano letivo — a Lei 9.870/1999 fixa a anuidade para o período contratado.

A escola informa a nova anuidade aos responsáveis com antecedência mínima legal antes do início da matrícula. O sistema registra a data dessa comunicação, porque é ela que sustenta a cobrança do novo valor.

### RF-07 · Ordem de imputação do pagamento

Quando um pagamento não cobre tudo o que está em aberto, a ordem é fixa:

1. Multa e juros da parcela mais antiga
2. Principal da parcela mais antiga
3. Parcela seguinte, na mesma ordem

Pagamento a menor **não** quita a parcela: deixa saldo residual, com a parcela em estado de pagamento parcial. Pagamento a maior gera crédito em favor do responsável, nunca baixa de parcela futura sem comando explícito.

### RF-08 · Acordo de parcelamento

O acordo consolida um conjunto de parcelas vencidas em um novo conjunto:

1. Apura-se o saldo devedor atualizado na data do acordo.
2. Aplica-se o desconto negociado em juros e multa, dentro da alçada.
3. Geram-se as parcelas do acordo, com vencimentos próprios.
4. As parcelas originais passam a `renegociada` — não são canceladas nem quitadas.
5. Quebrado o acordo, as parcelas do acordo vencem e o histórico original permanece visível.

O estado `renegociada` existe para que a escola nunca perca de vista a origem da dívida. Quitar a original e criar outra apagaria o histórico que sustenta uma eventual cobrança judicial.

### RF-09 · Arredondamento

| Situação | Regra |
| --- | --- |
| Divisão da anuidade | Piso em centavos; resto na primeira parcela |
| Percentual de desconto | Piso em centavos, favorecendo o responsável |
| Juros pro rata | Piso em centavos |
| Multa | Arredondamento comercial, meio centavo para cima |
| Proporcional | Piso em centavos |

O princípio: na dúvida de um centavo, a favor de quem paga. É irrelevante no caixa e elimina a classe de reclamação mais chata de responder.

### RF-10 · Imutabilidade

Nenhum lançamento financeiro é editado após criado. Correção é lançamento novo, de sinal contrário, com motivo e referência ao original. A trilha de auditoria guarda autor, momento, valor anterior e valor novo de toda operação, e é somente de inserção.

## Ciclo de vida da parcela

&#91;embedded content: ciclo da parcela · 7 estados, 9 transições\]

Nenhuma transição apaga a parcela, e nenhuma apaga o histórico da anterior. Essa é a propriedade que sustenta uma eventual cobrança judicial: a escola precisa conseguir demonstrar a origem da dívida três anos depois.

### Os estados

| Estado | Significado | Sai para |
| --- | --- | --- |
| `prevista` | Gerada a partir do contrato, ainda sem cobrança emitida | `emitida`, `cancelada` |
| `emitida` | Cobrança gerada e enviada, dentro do prazo | `paga`, `parcial`, `vencida`, `cancelada` |
| `vencida` | Passou o vencimento sem quitação; acumula juros e multa | `paga`, `parcial`, `renegociada` |
| `parcial` | Pagamento a menor; resta saldo | `paga`, `vencida`, `renegociada` |
| `paga` | Quitada integralmente | `vencida` (por estorno) |
| `renegociada` | Substituída por parcelas de acordo; permanece visível | estado final |
| `cancelada` | Anulada por rescisão ou erro, com motivo | estado final |

### Transições que exigem cuidado

**`emitida` para `vencida`** ocorre por passagem de tempo, não por ação de usuário. A rotina roda na virada do dia, no fuso da escola. Parcela com vencimento em sábado, domingo ou feriado bancário só vence no primeiro dia útil seguinte — do contrário a escola cobra juros de quem não teve como pagar.

**`paga` para `vencida`** é o estorno, e é a única transição que anda para trás. Exige alçada, motivo e gera lançamento compensatório. O caso real mais comum é devolução de débito pelo banco dias depois da baixa automática.

**`vencida` para `renegociada`** não quita nem cancela. A parcela original fica congelada no valor apurado na data do acordo, e as parcelas novas nascem referenciando-a.

**Reemissão não é transição.** Gerar segunda via de uma parcela vencida cria nova cobrança, não novo estado: a parcela segue `vencida` até ser paga. É por isso que parcela e cobrança são entidades distintas.

### Estados proibidos

Não existe estado que impeça o aluno de assistir aula, fazer prova, receber boletim ou ser rematriculado. A inadimplência produz cobrança, nunca sanção pedagógica. A seção de conformidade traz a base legal.

## Modelo de dados

O módulo usa o **mesmo banco** do Alcance, nas mesmas migrações. Ele não copia cadastro: referencia aluno, turma, ano letivo, matrícula e responsável por **chave estrangeira**.

### Por que referenciar, não copiar

O desenho anterior mantinha cópia local de aluno, responsável e turma, com os campos `origem` e `id_externo`, sincronizada por evento. Aquilo existia porque eram dois bancos, em dois produtos que precisavam funcionar separados. Com a [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) há um banco só, e a cópia deixa de ter razão de ser — e passa a ser um risco: dois registros do mesmo aluno que podem divergir.

Então: **nenhuma tabela financeira duplica dado de cadastro.** Os campos `origem` e `id_externo` não existem, e não há reconciliação por nome e data de nascimento. A integridade é do banco, por chave estrangeira.

A exceção é o **responsável financeiro**, que não é cópia: é informação nova, que o pedagógico não tem e não deve ter (CPF, endereço de cobrança). Fica em tabela própria, ligada ao `responsavel` do Alcance por chave estrangeira.

### Entidades de cadastro

| Entidade | Campos principais |
| --- | --- |
| `responsavel_financeiro` | `id`, `responsavel_id` (chave estrangeira para o `responsavel` do Alcance), `cpf`, `endereco`, `ativo` |
| `vinculo_financeiro` | `id`, `responsavel_financeiro_id`, `aluno_id` (chave estrangeira para o `aluno` do Alcance), `percentual_rateio` |

Não há entidade `aluno` nem `responsavel` no módulo: os dois são os do Alcance. Nome, e-mail e telefone do responsável são **lidos** do `responsavel` do Alcance, nunca copiados; o módulo guarda só o que o pedagógico não tem e não deve ter. O vínculo pedagógico entre responsável e aluno continua no núcleo; `vinculo_financeiro` diz apenas quem responde pela dívida de qual aluno, e em que proporção.

`cpf` é dado sensível sob a LGPD e recebe tratamento próprio: a seção de conformidade detalha. O adendo 01 o generaliza em `documento_tipo` e `documento_numero`, cifrado.

Os nomes desta seção são lógicos. O nome físico das tabelas no banco comum (prefixo `financeiro_`, proposto no [plano](../03-planejamento/plano-de-projeto.md#banco-no-docker-local)) é fixado no contrato do primeiro marco.

### Entidades contratuais

| Entidade | Campos principais |
| --- | --- |
| `plano` | `id`, `ano_letivo`, `serie`, `turno`, `valor_anual_centavos`, `num_parcelas`, `dia_vencimento`, `mes_primeira_parcela`, `percentual_pontualidade`, `ativo` |
| `contrato` | `id`, `aluno_id`, `responsavel_financeiro_id`, `plano_id`, `inicio_vigencia`, `fim_vigencia`, `situacao`, `assinado_em`, `documento_id` |
| `contrato_acessorio` | `id`, `contrato_id`, `item_id`, `valor_centavos`, `inicio_vigencia`, `fim_vigencia` |
| `item_cobravel` | `id`, `nome`, `tipo`, `recorrente`, `valor_padrao_centavos`, `ativo` |
| `concessao` | `id`, `contrato_id`, `tipo`, `percentual`, `valor_centavos`, `inicio_vigencia`, `fim_vigencia`, `motivo`, `autorizado_por`, `autorizado_em` |

Uma concessão tem percentual **ou** valor, nunca os dois. A restrição é de banco, não de formulário.

### Entidades financeiras

| Entidade | Campos principais |
| --- | --- |
| `parcela` | `id`, `contrato_id`, `aluno_id`, `responsavel_id`, `competencia`, `numero`, `vencimento`, `valor_bruto_centavos`, `valor_desconto_centavos`, `valor_liquido_centavos`, `estado`, `parcela_origem_id` |
| `cobranca` | `id`, `parcela_id`, `meio` (boleto, pix, cartão), `identificador_externo`, `linha_digitavel`, `codigo_pix`, `vencimento`, `valor_centavos`, `situacao`, `emitida_em` |
| `pagamento` | `id`, `parcela_id`, `cobranca_id`, `valor_centavos`, `pago_em`, `creditado_em`, `meio`, `identificador_externo`, `conciliado`, `registrado_por` |
| `lancamento` | `id`, `parcela_id`, `tipo` (juros, multa, desconto, estorno, ajuste), `valor_centavos`, `motivo`, `criado_por`, `criado_em` |
| `acordo` | `id`, `responsavel_id`, `saldo_original_centavos`, `desconto_centavos`, `num_parcelas`, `firmado_em`, `situacao` |
| `acordo_parcela_origem` | `acordo_id`, `parcela_id` |
| `credito` | `id`, `responsavel_id`, `valor_centavos`, `origem`, `saldo_centavos`, `criado_em` |

Em todas as entidades financeiras, `responsavel_id` referencia `responsavel_financeiro`, nunca diretamente o `responsavel` do Alcance.

O campo `lancamento` é o que torna a imutabilidade possível: o valor devido de uma parcela é o líquido mais a soma dos lançamentos, nunca um campo editado.

```latex
V_{devido} = valor\_liquido + \sum lancamentos
```

### Entidades operacionais

| Entidade | Campos principais |
| --- | --- |
| `regua_cobranca` | `id`, `nome`, `ativa`, `etapas` |
| `regua_etapa` | `id`, `regua_id`, `dias_relativos`, `evento` (antes, no, após vencimento), `canal`, `modelo_id` |
| `contato_cobranca` | `id`, `parcela_id`, `canal`, `destinatario`, `enviado_em`, `situacao`, `resposta` |
| `conta_bancaria` | `id`, `banco`, `agencia`, `conta`, `convenio`, `carteira`, `ativa` |
| `remessa` / `retorno` | `id`, `conta_id`, `arquivo`, `processado_em`, `qtd_registros`, `qtd_divergencias` |
| `divergencia` | `id`, `retorno_id`, `linha`, `motivo`, `situacao`, `tratada_por` |
| `nota_fiscal` | `id`, `pagamento_id`, `numero`, `serie`, `emitida_em`, `situacao`, `xml_id`, `pdf_id` |

O módulo **não tem tabela de auditoria própria**: as ações financeiras são registradas pelo motor de auditoria do Alcance ([ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md)), como descreve a seção "Arquitetura interna".

### Chaves únicas

| Entidade | Chave |
| --- | --- |
| `parcela` | contrato + competência + número |
| `plano` | ano letivo + série + turno |
| `contrato` | aluno + ano letivo, entre vigentes |
| `responsavel_financeiro` | `responsavel_id`, entre ativos |
| `pagamento` | identificador externo do provedor |
| `nota_fiscal` | número + série |

### Representação de dinheiro

Todo valor é `bigint` em centavos. Nenhuma coluna monetária é `float`, `double` ou `real`. Percentuais são `numeric(5,2)`, aplicados sobre centavos com arredondamento explícito conforme RF-09. Datas de vencimento e competência são `date`, sem fuso; momentos de registro são `timestamptz` no fuso da escola.

## Integrações

O módulo não movimenta dinheiro: emite cobrança e registra o que o banco informa ter recebido. Toda integração é com sistema de terceiro, e a estratégia é isolá-las atrás de uma interface própria, porque cada escola chega com um banco diferente.

### Camada de abstração

Três interfaces internas, com uma implementação por provedor:

| Interface | O que define | Implementações previstas |
| --- | --- | --- |
| Emissor de cobrança | Emitir, consultar, cancelar e reemitir | Banco por API, banco por CNAB, gateway |
| Recebedor | Confirmar pagamento por retorno ou webhook | CNAB 240/400, webhook PIX, webhook de gateway |
| Emissor fiscal | Emitir, cancelar e consultar NFS-e | Fiscal Hub, ferramenta própria do responsável (L-13, intenção de 2026-11-29) |

A primeira escola define a primeira implementação. Escrever a interface antes dela é o que evita reescrever o módulo na segunda escola.

### Boleto

| Aspecto | Decisão |
| --- | --- |
| Registro | Sempre registrado; boleto sem registro não é mais aceito |
| Emissão | Preferência por API; CNAB como alternativa para bancos sem API |
| Nosso número | Gerado pelo módulo, sequencial por convênio, nunca reaproveitado |
| Vencimento em dia não útil | Prorroga para o primeiro dia útil |
| Instrução de protesto | Desligada por padrão, ligada só por decisão expressa da escola |
| Segunda via | Nova cobrança sobre a mesma parcela, com novo vencimento |

### PIX

| Aspecto | Decisão |
| --- | --- |
| Modalidade | Cobrança com vencimento, para permitir juros e multa |
| Identificação | `txid` próprio por cobrança, correlacionado à parcela |
| Confirmação | Webhook, com consulta de reconciliação periódica como rede de segurança |
| QR Code | Gerado na emissão e exibido no portal e no e-mail |

O webhook é confirmação, não verdade única. A rotina de reconciliação consulta o provedor para pagamentos que o webhook possa ter perdido — webhook é entrega melhor-esforço, e o pai que pagou e continua sendo cobrado é um problema de atendimento caro.

### Cartão

Nenhum dado de cartão entra no módulo. O responsável é levado ao ambiente do adquirente, e o módulo recebe apenas a confirmação. Isso mantém a escola e o produto fora do escopo de certificação PCI-DSS, que é um custo que nem a escola nem você querem assumir.

A taxa do adquirente é registrada como lançamento próprio, para que o relatório de recebimento mostre bruto e líquido.

### Conciliação bancária

1. O arquivo de retorno, ou o webhook, chega com identificador, valor e data de crédito.
2. O módulo casa pelo identificador da cobrança — nunca por nome e valor, que produzem falso positivo.
3. Casou e o valor bate: baixa automática.
4. Casou e o valor não bate: pagamento parcial ou a maior, conforme RF-07, com sinalização.
5. Não casou: vira divergência, em fila de tratamento humano.
6. Fim do dia: fechamento com totais por forma de pagamento, confrontados com o extrato.

A meta é acima de 95% de baixas automáticas. Abaixo disso, a causa quase sempre é identificador mal gerado, não volume.

### Nota fiscal de serviço

NFS-e é municipal, e cada município tem padrão próprio — é a integração mais trabalhosa e a mais subestimada. A recomendação original era usar um intermediador que abstraísse as prefeituras, em vez de integrar direto com a primeira.

**Intenção registrada em 2026-11-29 (L-13):** a emissão usará o **Fiscal Hub** (`D:\Projeto-Fiscal-Hub`), ferramenta própria do responsável, como implementação da interface "Emissor fiscal", no lugar da API nacional da NFS-e ou de um intermediador genérico. O código do Fiscal Hub ainda não foi lido; o desenho da integração fica para a Fase 3 ([plano](../03-planejamento/plano-de-projeto.md#nfs-e-pelo-fiscal-hub-intenção-registrada-não-desenho)). Ele recebe só dado fiscal, nunca dado pedagógico.

| Aspecto | Decisão |
| --- | --- |
| Momento da emissão | Na confirmação do pagamento, não na emissão da cobrança |
| Tomador | O responsável financeiro, pelo CPF |
| Cancelamento | Acompanha o estorno, dentro do prazo do município |
| Retenções | Conforme regime tributário da escola, parametrizado |
| Armazenamento | XML e PDF guardados pelo prazo legal |

### Informe anual para imposto de renda

A escola é obrigada a informar à Receita os pagamentos recebidos por responsável, e o responsável precisa do informe para deduzir despesa com instrução. O módulo gera o informe por responsável e por ano, somando os pagamentos efetivamente creditados — regime de caixa, não de competência. É a distinção que mais gera erro nesse documento.

### Exportação contábil

Layout acordado com o escritório de contabilidade da escola, exportado por competência. O módulo não escritura: entrega os lançamentos classificados e deixa o plano de contas com quem é do ramo.

### Falhas de integração

| Falha | Comportamento |
| --- | --- |
| Provedor fora do ar na emissão | Fila com repetição e recuo progressivo; a parcela continua `prevista` |
| Webhook duplicado | Idempotência pelo identificador externo; segunda chamada não cria segundo pagamento |
| Retorno processado duas vezes | Detecção por hash do arquivo, com recusa |
| Provedor confirma pagamento de parcela cancelada | Vira crédito do responsável e alerta ao gestor |
| NFS-e recusada pela prefeitura | Fila de reemissão, com o motivo exibido |

A idempotência não é detalhe: provedores reenviam webhooks, e um pagamento duplicado no sistema vira devolução indevida.

## Interface

Mesmo sistema de design do Alcance, mesmos componentes, mesma densidade. O que muda é a natureza do dado: dinheiro exige conferência antes da ação, e a interface precisa tornar a conferência fácil em vez de rápida.

### Princípios próprios do financeiro

1. **Nada salva sozinho.** O oposto do Alcance. Lá, a marcação de presença grava a cada toque; aqui, toda operação de valor exige confirmação explícita, com o valor repetido na confirmação.
2. **O valor aparece antes do botão.** Nenhuma ação de cobrança, baixa ou cancelamento é confirmada sem que a tela mostre quanto, de quem e referente a quê.
3. **Operação em lote mostra a prévia.** Emitir 400 boletos pede conferência de totais por série antes, não um relatório de erros depois.
4. **O irreversível avisa.** Estorno, cancelamento e fechamento de mês declaram o que não poderá ser desfeito.
5. **Número é monoespaçado e alinhado à direita.** Coluna de valores se confere com o olho correndo na vertical.

### Mapa de telas

| Tela | Caminho | Função |
| --- | --- | --- |
| Painel | `/` | Recebido hoje, a vencer, inadimplência, pendências |
| Contratos | `/contratos` | Lista e edição; concessões |
| Novo contrato | `/contratos/novo` | Matrícula financeira em passos |
| Planos | `/planos` | Tabela de preços por série e ano |
| Parcelas | `/parcelas` | Consulta ampla com filtros |
| Aluno | `/alunos/:id` | Ficha financeira: contrato, parcelas, histórico |
| Emissão | `/cobrancas/emitir` | Emissão em lote com prévia |
| Recebimento | `/recebimentos` | Importação de retorno, baixa manual, divergências |
| Inadimplência | `/inadimplencia` | Faixas de atraso, régua, dossiês |
| Acordos | `/acordos` | Simulação e firmamento |
| Caixa | `/caixa` | Fechamento diário e conciliação |
| Fiscal | `/fiscal` | NFS-e, informes, exportação contábil |
| Relatórios | `/relatorios` | Receita, concessões, recebimento |
| Configuração | `/config` | Juros, contas, alçadas, régua, modelos |

### Ficha financeira do aluno

A tela mais usada pela secretaria, e a que define a percepção do produto no atendimento. Precisa responder em um olhar: está em dia? quanto deve? desde quando? já foi cobrado?

- Cabeçalho com nome, turma, responsável financeiro e **uma** frase de situação: em dia, em atraso há N dias, ou em acordo.
- Linha do tempo das parcelas do ano, com estado por cor e letra.
- Painel lateral com totais: contratado, pago, em aberto, vencido.
- Histórico de contatos de cobrança, com canal e data.
- Ações contextuais: segunda via, baixa, negociação — cada uma respeitando a alçada do usuário.

### Emissão em lote

Fluxo em três passos, sem atalho:

1. **Seleção** — competência, série, forma de cobrança; o sistema mostra quantas parcelas entram.
2. **Prévia** — totais por série e por forma, mais a lista de exceções: contratos sem responsável, sem e-mail, com concessão vencida. A emissão não prossegue com exceção bloqueante.
3. **Confirmação** — valor total e quantidade repetidos; a emissão roda em segundo plano com acompanhamento.

### Portal do responsável

Interface distinta, com projeto visual próprio: quem usa é um pai no celular, à noite, querendo pagar e sair. O portal fica na conta da família do Comunica (L-08) e é exposto à internet (L-07); só o responsável financeiro o vê.

- Entrada direta na fatura em aberto mais próxima do vencimento. Sem painel, sem menu antes disso.
- Botão de copiar código PIX em destaque; boleto e cartão abaixo.
- Vários filhos: um seletor no topo, com a situação consolidada.
- Histórico com comprovante e nota fiscal baixáveis.
- Informe de imposto de renda visível em janeiro e fevereiro, escondido no resto do ano.
- Nenhuma informação pedagógica. O portal financeiro não mostra nota, falta nem boletim, embora use a mesma conta da família do Comunica. Na conta da família, a área financeira e a janela pedagógica do Comunica são áreas separadas: nunca a mesma tela, e nenhum aviso de cobrança junto de boletim ou frequência.

A última regra é a mesma separação da seção de permissões, vista do outro lado. Misturar boletim e boleto na mesma tela é o que faz a família ler a cobrança como condição do desempenho escolar.

### Acessibilidade

Herda o sistema do Alcance: contraste de 4,5:1, foco visível, navegação por teclado, alvo de 44px. O portal do responsável acrescenta uma exigência própria — funcionar em celular antigo e conexão ruim, porque é exatamente a família com dificuldade de pagar que costuma ter o aparelho mais limitado.

## Indicadores e painéis

O módulo de análise do Alcance responde "o aluno aprendeu?". Este responde "a escola se sustenta?". A disciplina é a mesma: cada indicador precisa apontar uma ação possível.

### Indicadores

| Indicador | Fórmula | O que revela |
| --- | --- | --- |
| Receita prevista | Soma do líquido das parcelas do ano | Quanto a escola espera receber |
| Taxa de concessão | concedido ÷ bruto | Quanto da tabela a escola abre mão |
| Inadimplência corrente | vencido em aberto ÷ vencido no período | Saúde da cobrança no mês |
| Inadimplência acumulada | vencido em aberto total ÷ faturado no ano | Dívida que se acumula |
| Prazo médio de recebimento | média dos dias entre vencimento e crédito | Se o atraso é cultural ou pontual |
| Eficiência da régua | pagos após contato ÷ contatos feitos | Se a cobrança funciona |
| Taxa de rematrícula | rematriculados ÷ matriculados do ano anterior | Retenção, que é receita futura |
| Ticket médio | receita líquida ÷ alunos ativos | Base para projeção |
| Risco de evasão por dívida | alunos com 3 ou mais parcelas vencidas | Lista de conversa, não de corte |

O último indicador exige cuidado de produto: ele existe para a escola **procurar a família e negociar**, não para preparar desligamento. A tela que o apresenta traz essa frase.

### Painéis

| Painel | Para quem | O que mostra |
| --- | --- | --- |
| Operação do dia | Operador | Recebido hoje, a vencer amanhã, divergências, fila de tratamento |
| Cobrança | Operador e gestor | Faixas de atraso, régua em curso, acordos ativos |
| Receita | Gestor e direção | Prevista, concedida e líquida por mês, com realizado sobreposto |
| Concessões | Gestor e direção | Descontos por origem, com evolução no ano |
| Previsão de caixa | Direção | Receita esperada pelos próximos meses, pelos vencimentos |
| Retenção | Direção | Rematrícula por série, com histórico |

### Gráficos

| # | Gráfico | Pergunta que responde | Tipo |
| --- | --- | --- | --- |
| F1 | Previsto contra realizado | A receita está entrando como planejado? | Linhas sobrepostas, por mês |
| F2 | Composição da receita | Quanto da tabela vira caixa? | Barras empilhadas: líquido e concedido |
| F3 | Envelhecimento da dívida | A dívida está envelhecendo ou girando? | Barras por faixa de atraso |
| F4 | Inadimplência por série | Onde a dívida se concentra? | Barras por série |
| F5 | Curva de recebimento | Quando o dinheiro de fato entra? | Linha acumulada a partir do vencimento |
| F6 | Concessões por origem | Qual política custa mais? | Barras ordenadas |
| F7 | Funil da rematrícula | Onde a retenção se perde? | Funil: elegíveis, contatados, firmados |
| F8 | Eficiência da régua | Qual etapa da cobrança funciona? | Barras por etapa |

F3 é o que a direção mais usa. Dívida que envelhece — migrando de 30 para 60 e 90 dias — é sinal diferente de dívida que entra e sai na mesma faixa, e o total em aberto esconde essa diferença.

### Cruzamento com o pedagógico

Acoplado, surge a tentação de cruzar inadimplência com desempenho. A recomendação é **não oferecer esse cruzamento**.

O achado seria real: dificuldade financeira familiar correlaciona com desempenho escolar. Mas o uso previsível do relatório numa escola não é apoio pedagógico — é justificar tratamento diferenciado de quem deve. O custo ético supera o ganho analítico, e a decisão de não construir é mais segura que a de construir com aviso.

Se a escola quiser apoiar alunos em vulnerabilidade, o caminho é o inverso e já existe: o Alcance aponta quem precisa de reforço pedagógico, sem perguntar quem deve.

## Conformidade e ética

Esta seção descreve o entendimento corrente da legislação brasileira aplicável. **Não sou advogado.** Antes de ir a produção, submeta o contrato, os parâmetros de cobrança e as travas descritas aqui ao jurídico da escola.

### O que a escola não pode fazer com aluno inadimplente

A Lei 9.870/1999 e o Código de Defesa do Consumidor delimitam a cobrança escolar. O entendimento consolidado é que a escola **não pode**:

| Prática | Situação |
| --- | --- |
| Suspender ou impedir a frequência às aulas | Vedada |
| Impedir a realização de provas e avaliações | Vedada |
| Reter boletim, histórico escolar ou declaração | Vedada |
| Expor o aluno a constrangimento por causa da dívida | Vedada |
| Separar aluno inadimplente em sala ou atividade | Vedada |
| Transferir compulsoriamente no meio do ano letivo | Vedada |

A escola **pode** cobrar, aplicar juros e multa dentro dos limites, negociar, protestar, negativar e recusar a **rematrícula** para o ano seguinte — esta última é o instrumento legítimo que a lei lhe deixa.

### Como o sistema materializa isso

Não como aviso na tela, mas como ausência de funcionalidade:

1. Não existe campo, estado ou marcação de aluno que o núcleo consulte para liberar ou negar operação pedagógica.
2. Boletim, histórico e declaração são emitidos pelo núcleo pedagógico, que não chama nenhum serviço financeiro.
3. A ficha financeira do aluno não exibe dado pedagógico, e a tela pedagógica não exibe dado financeiro.
4. Não há relatório que cruze dívida com desempenho, presença ou comportamento.
5. A régua de cobrança só endereça o **responsável financeiro**, nunca o aluno. Não há canal de cobrança que chegue a menor de idade.

A regra 5 é fácil de violar sem perceber: basta o e-mail de contato do aluno entrar como destinatário possível. O modelo de dados separa os dois para que não possa acontecer.

### Rematrícula

É a única negativa que o sistema suporta, e ela é **sugerida, nunca automática**. Na campanha de rematrícula, o contrato com pendência aparece sinalizado, com o valor em aberto e um caminho direto para negociação. A decisão de recusar é de uma pessoa, registrada com motivo.

Recusa automática por regra configurável não entra no produto. Transformar a decisão em parâmetro é como escolas acabam negando vaga por dívida de R$ 80.

### Negativação e protesto

Disponíveis, com três travas:

1. Só após a régua de cobrança completa, com registro dos contatos.
2. Só sobre dívida do responsável financeiro, maior de idade.
3. Só por decisão explícita, com alçada de gestor, nunca em lote automático.

O nome do aluno nunca aparece em registro de inadimplência. Quem contrata é o responsável.

### LGPD

| Aspecto | Tratamento |
| --- | --- |
| Base legal | Execução de contrato, e obrigação legal para os dados fiscais |
| Dados do aluno | Mínimo necessário: identificação, turma, situação de matrícula |
| Dados do responsável | Identificação, contato, CPF e endereço, para contrato e nota fiscal |
| CPF | Armazenado cifrado, exibido mascarado, íntegro só na emissão fiscal e no contrato |
| Dado de cartão | Nunca coletado nem armazenado |
| Retenção | Dados fiscais pelo prazo legal; dados de cobrança por cinco anos após a quitação |
| Compartilhamento | Banco, intermediador fiscal e, se acionado, serviço de proteção ao crédito — todos declarados ao titular |
| Direitos do titular | Acesso e correção pelo portal; eliminação limitada pela obrigação fiscal |

Dívida é dado pessoal sensível na prática, ainda que a LGPD não use esse termo para ela. Vazamento de lista de inadimplentes de uma escola é incidente grave, com dano reputacional imediato. Tratar a lista com o mesmo cuidado de um dado de saúde é a postura correta.

### Cobrança: limites de conduta

O CDC veda cobrança que exponha o consumidor a ridículo ou que interfira indevidamente em seu trabalho, descanso ou lazer. Na prática, o módulo restringe:

| Regra | Implementação |
| --- | --- |
| Horário | Mensagens só entre 8h e 20h, dias úteis; configurável para menos, nunca para mais |
| Frequência | Teto de contatos por parcela por semana |
| Canal | Nunca ao aluno, nunca a terceiros, nunca ao empregador |
| Linguagem | Modelos revisados; nenhum termo de ameaça ou constrangimento |
| Registro | Todo contato gravado, com data, canal e conteúdo |

O registro protege a escola tanto quanto a família: numa eventual ação por cobrança abusiva, é o histórico que demonstra a conduta.

### Auditoria

Toda operação financeira é registrada com autor, momento, valor anterior e novo. A trilha é somente de inserção, e nenhum perfil pode alterá-la. Operações sensíveis — estorno, cancelamento, desconto acima de alçada, acesso à ficha individual pela direção — ficam destacadas na consulta.

## Arquitetura interna

Um banco, um binário, um sistema de design. O módulo é um pacote de serviço e um grupo de rotas dentro do Alcance, ligado por escola.

### Onde o módulo mora

| Camada | Onde |
| --- | --- |
| Domínio | `internal/dominio` — entidades financeiras, sem dependência de infraestrutura |
| Serviço | `internal/servico/financeiro` — fórmulas RF-01 a RF-10, alçadas, autorização |
| Repositório | `internal/repositorio` — consultas parametrizadas, nas mesmas migrações |
| Transporte | `internal/transporte/api` — grupo de rotas `/api/v1/financeiro/…` |
| Integrações | `internal/financeiro/integracao` — boleto, PIX, cartão, NFS-e, por trás da camada de abstração |
| Cliente | `web/src/paginas/financeiro` — mesmos tokens e dicionários; o portal do responsável no cliente da família (`web/src/familia`, ADR-0026) |

As dependências seguem o sentido do resto do projeto: transporte → serviço → repositório → domínio. **Nenhum pacote pedagógico importa pacote financeiro**, e um teste de dependência entre pacotes quebra se isso mudar (CF-46).

Para esse teste enxergar a fronteira, o código financeiro de cada camada precisa ficar em **subpacote próprio** (`internal/dominio/financeiro`, `internal/repositorio/financeiro`, `internal/transporte/api/financeiro`). `internal/dominio` e `internal/repositorio` são hoje pacotes únicos, e um arquivo financeiro dentro deles seria alcançável pelo pedagógico sem nenhum import novo. É uma proposta do [plano, seção 6](../03-planejamento/plano-de-projeto.md#6-arquitetura-de-referência), a confirmar no contrato do primeiro marco.

### Como o módulo é ligado

Uma chave de configuração por escola, no mesmo molde do Comunica (ADR-0026, item 2). Desligada — o padrão —:

- as rotas `/api/v1/financeiro/…` respondem 404, não 403: para quem está fora, elas não existem;
- o menu não mostra a área financeira;
- nenhuma migração deixa de rodar: as tabelas existem vazias, o que mantém uma só linha de migração para todas as escolas.

### Perfis e autorização

O módulo acrescenta ao controle de acesso do Alcance os perfis da matriz de permissões (operador e gestor financeiro, secretaria, direção e contador); o responsável entra pelo portal, com a conta da família do Comunica (L-08). **Papel pedagógico não concede nada no financeiro:** ser coordenador não dá acesso a contrato, parcela ou cobrança. A atribuição é separada, de propósito, e a autorização é verificada na camada de serviço, como manda a [ADR-0004](../../arquitetura/adr/0004-autorizacao-por-vinculo.md).

O perfil de **professor** não recebe nenhuma rota financeira, em nenhuma hipótese (proibição 3).

### Dinheiro

Valor monetário é `bigint` em **centavos inteiros**, nunca ponto flutuante — regra inegociável 13 do `CLAUDE.md`. Comparação, soma e rateio acontecem em centavos; a conversão para exibição é responsabilidade da camada de apresentação, com o local do perfil regional ([ADR-0017](../../arquitetura/adr/0017-perfil-regional-de-avaliacao.md)).

### Auditoria

As ações financeiras entram no catálogo tela × ação do motor de auditoria ([ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md)). Entram no **mínimo obrigatório, que nenhuma configuração desliga**: emissão, cancelamento e alteração de parcela; baixa e estorno; concessão e remoção de desconto ou bolsa; acordo; aceite de contrato; e qualquer exportação de dado financeiro de aluno.

## Plano de testes

Erro de cálculo aqui vira cobrança indevida. A camada financeira exige cobertura total, e os casos abaixo são o piso.

### Cálculo de parcela e desconto

| ID | Cenário | Esperado |
| --- | --- | --- |
| CF-01 | Anuidade R$ 10.000,00 em 12 parcelas | 11 de R$ 833,33 e a primeira de R$ 833,37 |
| CF-02 | Bolsa 30% e irmão 10% | 40% de desconto, não 37% |
| CF-03 | Bolsa 100% mais irmão 10% | Desconto limitado a 100%; parcela zero, sem crédito |
| CF-04 | Pontualidade 5% sobre parcela já com 40% | Incide sobre o líquido, não sobre o bruto |
| CF-05 | Concessão vigente só de março a junho | Aplica em 4 parcelas; as demais sem desconto |
| CF-06 | Desconto alterado após parcelas geradas | Recalcula só as futuras; as emitidas permanecem |

### Juros, multa e proporcional

| ID | Cenário | Esperado |
| --- | --- | --- |
| CF-10 | Parcela de R$ 1.000,00 com 15 dias de atraso, multa 2% e juros 1% ao mês | R$ 1.025,00 |
| CF-11 | Vencimento em sábado | Vence no primeiro dia útil seguinte; sem juros antes disso |
| CF-12 | Atraso de zero dia, pago no vencimento | Sem multa nem juros; pontualidade aplicada |
| CF-13 | Desconto de pontualidade perdido | Não entra na base de juros e multa |
| CF-14 | Matrícula no dia 16 de um mês de 31 dias | Proporcional de 16/31 |
| CF-15 | Desligamento no dia 10 | Proporcional de 10 dias; futuras canceladas |
| CF-16 | Parcela de matrícula em entrada no meio do mês | Não proporcionalizada |

### Pagamento e conciliação

| ID | Cenário | Esperado |
| --- | --- | --- |
| CF-20 | Pagamento exato | Parcela `paga`, nota fiscal enfileirada |
| CF-21 | Pagamento a menor | Parcela `parcial`, saldo correto, sem quitação |
| CF-22 | Pagamento a maior | Parcela `paga` e crédito ao responsável |
| CF-23 | Dois pagamentos da mesma parcela | Segundo vira crédito, nunca segunda baixa |
| CF-24 | Webhook duplicado | Um único pagamento registrado |
| CF-25 | Retorno bancário reprocessado | Recusado por hash; nada duplicado |
| CF-26 | Pagamento parcial cobrindo só juros e multa | Imputação conforme RF-07; principal intacto |
| CF-27 | Pagamento de parcela cancelada | Crédito ao responsável e alerta |
| CF-28 | Estorno após baixa | Parcela volta a `vencida`, com lançamento compensatório |

### Acordo e renegociação

| ID | Cenário | Esperado |
| --- | --- | --- |
| CF-30 | Acordo de 3 parcelas vencidas em 6 novas | Originais em `renegociada`, novas criadas com referência |
| CF-31 | Acordo quebrado | Parcelas do acordo vencem; originais seguem visíveis |
| CF-32 | Desconto em juros acima da alçada | Vira solicitação pendente, não erro |

### Módulo ligado e desligado

| ID | Cenário | Esperado |
| --- | --- | --- |
| CF-40 | Módulo desligado; chamada a qualquer rota financeira | 404 em todas |
| CF-41 | Módulo desligado; telas, menus e relatórios do Alcance | Nenhuma tela, menu, coluna ou relatório financeiro existe |
| CF-42 | Módulo ligado e depois desligado | Dados financeiros preservados; nada passa a aparecer no pedagógico |
| CF-43 | Matrícula efetivada duas vezes | Um contrato, não dois (idempotência no serviço) |
| CF-44 | Matrícula encerrada | Parcelas futuras canceladas, corrente proporcionalizada |
| CF-45 | Aluno sem responsável financeiro cadastrado | Contrato não é emitido; erro de negócio explícito |
| CF-46 | Serviço pedagógico tentando chamar serviço financeiro | O teste de dependência entre pacotes falha |

### Separação e conformidade

| ID | Cenário | Esperado |
| --- | --- | --- |
| CF-50 | Professor tenta acessar rota do financeiro | 404; a rota não existe para o perfil |
| CF-51 | Emissão de boletim com parcelas vencidas | Emitido normalmente, sem qualquer consulta ao financeiro |
| CF-52 | Tela pedagógica de aluno inadimplente | Idêntica à de qualquer outro aluno |
| CF-53 | Régua de cobrança com e-mail do aluno cadastrado | Nunca endereçada ao aluno |
| CF-54 | Mensagem de cobrança às 22h | Agendada para a janela permitida |
| CF-55 | Busca por relatório que cruze dívida e nota | Não existe no produto |
| CF-56 | Recusa de rematrícula | Exige decisão humana com motivo; sem regra automática |

### Critérios de aceite

| Área | Aceite |
| --- | --- |
| Faturamento | Ano letivo de uma escola de 300 alunos gerado e conferido sem ajuste manual |
| Emissão | 300 cobranças emitidas em lote, com prévia conferida |
| Conciliação | Acima de 95% de baixas automáticas num mês real |
| Portal | Responsável paga pelo celular em menos de um minuto, sem ajuda |
| Módulo desligado | CF-40 e CF-41 passando numa instalação com o módulo desligado, e a suíte do Alcance verde sem nenhuma alteração |
| Conformidade | CF-50 a CF-56 passando, verificados por alguém de fora do time |

### Estratégia

1. Cobertura total da camada de cálculo, com os casos CF-01 a CF-32 como base, em centavos inteiros.
2. Testes de propriedade sobre as fórmulas: para qualquer anuidade e número de parcelas, a soma das parcelas é exatamente a anuidade.
3. Testes de integração com ambiente de homologação do banco, nunca em produção.
4. Testes de separação pedagógico × financeiro: um teste percorre o roteador e falha se uma rota financeira não estiver classificada; outro varre as telas e os relatórios pedagógicos procurando dado financeiro.
5. Operação em paralelo com o sistema atual da escola por um ciclo mensal completo antes do corte.

## Roadmap e decisões

### Fases

O módulo começa **depois da Fase 1 do Alcance** (substituir a planilha), que tem prioridade. As ondas abaixo seguem a prioridade dos requisitos LP-01 a LP-10 da plataforma.

**Fase 1 — Cobrar um ano letivo.** Planos, contratos, concessões, geração de parcelas, emissão de boleto e PIX, baixa por retorno e manual, portal do responsável financeiro, relatórios básicos. O cadastro de aluno, turma e responsável **já vem do Alcance**: não há importação por planilha nem cadastro paralelo.

Critério de saída: uma escola real fatura, cobra e concilia um mês inteiro sem planilha paralela.

**Fase 2 — Matrícula e contrato digital.** Contrato do ano preparado a partir da pré-matrícula aprovada (LP-01), taxa de matrícula e primeira parcela no aceite (LP-02), aceite pelo responsável financeiro com trilha e PDF assinado (LP-03), rematrícula (LP-04) e tela de situação do contrato para a secretaria (LP-05). Cobre a lacuna BC-14.

Critério de saída: uma família matricula e aceita o contrato pelo portal, sem papel.

**Fase 3 — Cobrar bem.** Régua de cobrança configurável, acordos, cartão, conciliação assistida de divergências, painéis de inadimplência, NFS-e e link de pagamento por e-mail (LP-06, BC-13).

Critério de saída: acima de 95% de baixas automáticas e queda mensurável na inadimplência da escola piloto.

**Fase 4 — Loja e materiais.** Catálogo, pedidos, estoque, ingressos com QR Code, repasse e nota fiscal (LP-07, BC-16); lista de materiais com checklist da família (BC-17). **Fora do planejamento ativo desde 2026-11-29:** a D-176 (registrada na linha `feat/m13-email`) cortou a Onda 5, onde estavam BC-16 e BC-17; volta só com demanda real de uma escola cliente.

Critério de saída: a escola vende uniforme e ingresso de evento pelo sistema, com estoque e repasse corretos.

**Fase 5 — Escalar.** Exportação contábil parametrizável, previsão de caixa, prestação de contas de filantropia, negativação com travas.

### Riscos

| Risco | Impacto | Mitigação |
| --- | --- | --- |
| Integração bancária subestimada | Fase 1 escorrega meses | Começar por um banco com API documentada; CNAB depois |
| NFS-e municipal | Cada cidade é um projeto | Emitir pelo Fiscal Hub (L-13), atrás da interface "Emissor fiscal"; desenho na Fase 3 |
| Erro de cálculo em produção | Cobrança indevida e dano de confiança | Centavos inteiros, cobertura total, paralelo de um mês |
| Escola pedir trava por inadimplência | Pressão comercial contra a conformidade | Posição firmada em contrato e no material de venda |
| Concorrência estabelecida | O financeiro escolar é mercado disputado | Entrar pela plataforma única: um cadastro só e nada a integrar, sem nunca levar dado financeiro a tela pedagógica |
| Responsável sem e-mail válido | Régua não entrega | Validação na matrícula e canal alternativo |
| Escopo do módulo | Virar ERP genérico e perder o foco | Fora do escopo declarado, revisado a cada fase |

### Decisões que dependem de você

As decisões L-01 (nome), L-02 (matiz próprio por produto), L-03 (provedor de identidade) e L-06 (financeiro isolado como prioridade) **perderam objeto** com a ADR-0027: não há mais dois produtos, duas marcas nem venda isolada. A situação das demais, em 2026-11-29 (registro em [decisoes-pendentes.md](../../produto/decisoes-pendentes.md#do-módulo-financeiro-registradas-pela-especificação-financeira)):

1. **Política de recusa de rematrícula** (L-04) — 🟢 sempre decisão humana, com motivo registrado (por delegação, a revisar pelo responsável).
2. **Primeiro banco a integrar** (L-05) — 🟡 aberta: sem escola piloto, não há provedor; o adaptador de cobrança nasce trocável. Determina o cronograma da Fase 1 mais que qualquer outra escolha.
3. **Ligar o módulo exige expor o sistema à internet?** (L-07) — 🟢 expõe o portal do responsável; a secretaria pode ficar só na rede da escola.
4. **O portal usa a conta da família do Comunica ou conta própria?** (L-08) — 🟢 a conta do Comunica, que entra antes do financeiro (D-176).
5. **Retenção do CPF e dos dados de cobrança** (L-09) — 🟡 aberta. Matéria de LGPD, com revisão do `seguranca-lgpd`.
6. **Emissor fiscal no Brasil** (L-13) — 🟢 intenção: o Fiscal Hub; desenho na Fase 3.

As pendências técnicas da arquitetura de módulo (papel de banco, nome físico das tabelas, como o financeiro percebe os fatos do núcleo, rotas do portal na sessão da família) estão no [plano de projeto, seção 5.2](../03-planejamento/plano-de-projeto.md#52-pendentes).

### O que não decidir agora

Modelo de preço do pacote, abertura de API pública para terceiros (BC-18) e rede com várias unidades por mantenedora (BC-19, ADR-0008). As três ficam melhores depois da primeira escola usando o financeiro em regime.

## Glossário

| Termo | Significado |
| --- | --- |
| Lastro | Nome descontinuado do módulo financeiro, de quando ele era produto separado (ADR-0027) |
| Alcance | Nome da plataforma, da qual o financeiro é um módulo |
| Acoplamento | Termo do desenho anterior (ADR-0007): ligação entre dois produtos por API e eventos. Não existe mais desde a ADR-0027; o módulo é ligado ou desligado por uma chave da escola |
| Anuidade | Valor total contratado pelo ano letivo, que a Lei 9.870/1999 toma como referência |
| Plano de pagamento | Tabela de preço por série, turno e ano, com calendário de vencimento |
| Contrato | Vínculo entre aluno, responsável financeiro e plano, com vigência |
| Contrato acessório | Item recorrente com vigência própria: integral, esporte, idioma |
| Parcela | A obrigação de pagar um valor numa data; existe uma vez |
| Cobrança | O instrumento que apresenta a parcela para pagamento; pode haver várias por parcela |
| Concessão | Desconto ou bolsa aplicado ao contrato, com origem, vigência e autorização |
| Receita bruta | Soma dos valores de tabela dos contratos vigentes |
| Receita concedida | Total de descontos e bolsas aplicados |
| Receita líquida | O que a escola espera receber, após concessões |
| Lançamento | Movimento que altera o valor devido de uma parcela: juros, multa, desconto, estorno |
| Baixa | Registro de que uma parcela foi paga |
| Conciliação | Casamento entre o que o banco informa e o que o sistema esperava |
| Retorno bancário | Arquivo do banco com os pagamentos recebidos |
| CNAB | Padrão de arquivo de troca entre empresa e banco, nos formatos 240 e 400 |
| Nosso número | Identificador do boleto no convênio da escola |
| Régua de cobrança | Sequência configurada de contatos em torno do vencimento |
| Acordo | Consolidação de parcelas vencidas em parcelas novas |
| Renegociada | Estado da parcela substituída por um acordo; permanece visível |
| Estorno | Reversão de uma baixa, com lançamento compensatório |
| Crédito | Saldo em favor do responsável, por pagamento a maior ou devolução |
| Inadimplência corrente | Vencido em aberto sobre vencido no período |
| Envelhecimento da dívida | Migração do débito entre faixas de atraso ao longo do tempo |
| Responsável financeiro | Quem assina o contrato e responde pela dívida; sempre maior de idade |
| Rematrícula | Renovação do contrato para o ano seguinte; única negativa legítima por dívida |
| NFS-e | Nota fiscal de serviço eletrônica, de competência municipal |
| Regime de caixa | Apuração pela data do crédito, usada no informe de imposto de renda |
| Centavo inteiro | Representação monetária do módulo; nunca ponto flutuante |
| LGPD | Lei Geral de Proteção de Dados, Lei 13.709/2018 |
| CDC | Código de Defesa do Consumidor, Lei 8.078/1990 |
