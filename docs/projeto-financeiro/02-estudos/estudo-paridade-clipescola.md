# Estudo de paridade — módulo financeiro × ClipEscola

> **Derivado de:** [benchmark-clipescola.md](../../produto/benchmark-clipescola.md) (itens 47 a 69 e lacunas `BC-13` a `BC-18`); [requisitos LP-01 a LP-10](../../projeto-plataforma/06-fronteira-lastro/requisitos-para-o-lastro.md); [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md); consulta a `www.clipescola.com` em 2026-11-25, por determinação do responsável.

## 1. Para que serve este documento

O responsável pediu, em 2026-11-25, que o módulo financeiro fosse alinhado às funcionalidades da ClipEscola. Este documento diz, função por função, **o que a referência tem, o que a nossa especificação já cobre e o que falta** — e aponta cada lacuna para a fase que a resolve.

**Limite da fonte pública.** O site da ClipEscola nomeia dez módulos (Agenda Digital, Atendimento Multicanal, Diário de Classe, **Gestão de Mensalidades — ClipPag**, **Matrícula Online**, Entrada e Saída, Comunicação Interna, **Loja Online — ClipMarket**, Login Unificado e Integrações), além do ClipRegistros e do Clip Condicional. Mas **não detalha as funcionalidades do financeiro**: do ClipPag, diz apenas que cobra mensalidades, e apresenta resultados comerciais (queda de 65% na inadimplência, mais de R$ 1 bi movimentados) que são indicadores, não recursos. Matrícula Online e ClipMarket aparecem como módulos, sem descrição.

Por isso a base de comparação aqui é o **`benchmark-clipescola.md` do próprio projeto**, que é mais detalhado que a página pública, e não o site. Onde o benchmark também não alcança, o item fica marcado **a confirmar** — e a forma de confirmar é uma demonstração comercial ou a documentação de cliente, não a página inicial.

## 2. Quadro de paridade

Situação: ✅ coberto pela especificação · 🟨 parcial · ❌ lacuna · ⛔ fora do escopo por decisão

### 2.1 Cobrança e recebimento (ClipPag)

| # | Função da referência | Situação | Onde está na nossa especificação | Fase |
| --- | --- | --- | --- | --- |
| 47 | Boleto com vencimento e cobrança automática | ✅ | Requisitos `COB`; integração "Boleto" | 1 |
| 48 | PIX, inclusive QR dinâmico | ✅ | Integração "PIX" | 1 |
| 49 | Cartão de crédito, com parcelamento | ✅ | Integração "Cartão" | 3 |
| 50 | Link de pagamento por e-mail, WhatsApp ou SMS | 🟨 | E-mail sim (LP-06). WhatsApp e SMS fora por ora (C-10) — **`BC-13`** | 3 |
| 51 | Régua de cobrança automática | ✅ | Requisitos `INA`; "Cobrança: limites de conduta" | 3 |
| 52 | Aviso de atraso no app, com pagamento ali mesmo | ✅ | Portal do responsável (`POR`); avisos pela categoria "Financeiro" do Comunica, só ao responsável financeiro (LP-10) | 1 e 3 |
| 53 | Cobrança de eventos, matrícula e rematrícula, além da mensalidade | ✅ | "Itens cobráveis além da mensalidade"; contraturno já emite item cobrável ([ADR-0016](../../arquitetura/adr/0016-contraturno.md)) | 1 |
| 54 | Conciliação bancária | ✅ | Integração "Conciliação bancária"; meta de 95% de baixa automática | 1 e 3 |
| 55 | Relatórios financeiros em tempo real | ✅ | "Indicadores e painéis" | 3 |
| 56 | Negativação e protesto | ✅ | "Negativação e protesto", com travas | 5 |
| 57 | Nota fiscal de serviço | ✅ | Integração "NFS-e" | 3 |

**Onde somos mais exigentes que a referência:** as fórmulas `RF-01` a `RF-10` (ordem de aplicação de descontos, juros e multa, proporcional de entrada e saída, rescisão, ordem de imputação do pagamento, arredondamento em centavos inteiros, imutabilidade) estão escritas e com casos de teste `CF-01` a `CF-32`. A referência não publica nada equivalente.

### 2.2 Matrícula e contrato (Matrícula Online)

| # | Função da referência | Situação | Onde está | Fase |
| --- | --- | --- | --- | --- |
| 58 | Contrato de matrícula enviado pelo app | 🟨 | Contratos em `CTR` ✅; envio e aceite pelo portal — LP-01, LP-03, **`BC-14`** | 2 |
| 59 | Assinatura digital do contrato pelo celular | ❌ | **`BC-14`**. LP-03 pede a trilha da `RNP-07` (conta autenticada, código por e-mail, data, aparelho, versão, hash) e PDF assinado | 2 |
| 60 | Cobrança da taxa de matrícula e da primeira mensalidade | ✅ | LP-02; "Itens cobráveis" | 2 |
| 61 | Rematrícula digital para famílias já cadastradas | 🟨 | "Rematrícula" ✅ no conceito; fluxo pelo portal — LP-04, **`BC-14`** | 2 |
| 62 | Gestão de interessados (leads), captação e retenção | ❌ | **`BC-15`**. Não está na especificação do financeiro | a decidir |
| 63 | Atendimento multicanal ligado à captação | ⛔ | C-10 e **`BC-15`** | — |

### 2.3 Loja e materiais (ClipMarket)

| # | Função da referência | Situação | Onde está | Fase |
| --- | --- | --- | --- | --- |
| 64 | Catálogo de produtos, pedidos e estoque | ❌ | **`BC-16`**, LP-07 | 4 |
| 65 | Ingressos de eventos com QR Code | ❌ | **`BC-16`**, LP-07 | 4 |
| 66 | Repasse automático (split) e comissões | ❌ | **`BC-16`**, LP-07 | 4 |
| 67 | Pagamento da loja por PIX, cartão, boleto ou link | ✅ | Usa a camada de abstração de meios de pagamento já especificada | 4 |
| 68 | Lista de materiais da secretaria, com checklist da família | ❌ | **`BC-17`** | 4 |
| 69 | Comparador de preços e compra em loja parceira | ⛔ | **`BC-17`**; depende de parceria comercial | — |

## 3. O que a ADR-0027 mudou neste quadro

Três itens melhoraram só por o financeiro ter virado módulo interno:

| Item | Antes (produto separado) | Agora |
| --- | --- | --- |
| Cadastro do aluno para cobrar | Cópia local sincronizada por evento, com reconciliação por nome e data de nascimento | Chave estrangeira para o aluno do Alcance |
| Situação de matrícula para interromper o faturamento | Evento `matricula.encerrada`, com entrega ao menos uma vez e processamento idempotente | Leitura direta da matrícula no mesmo banco, depois da gravação do núcleo e fora do caminho de resposta dele; o mecanismo é fixado no primeiro marco ([plano, seção 6](../03-planejamento/plano-de-projeto.md#6-arquitetura-de-referência)) |
| Situação do contrato na rematrícula (LP-05) | Tela consultada pela secretaria, sem o Alcance poder ler | Consulta direta, respeitando a proibição 4 (nada disso aparece em tela pedagógica) |

E um item ficou **mais exigente**: a separação pedagógico × financeiro. Antes ela vinha de graça, porque eram dois bancos e dois binários. Agora é o mesmo processo, e passa a depender dos testes `CF-40` a `CF-46` e `CF-50` a `CF-56` e da revisão do `seguranca-lgpd`.

## 4. Onde ainda estamos atrás

| Lacuna | O que é | Impacto comercial | Fase |
| --- | --- | --- | --- |
| **`BC-14`** | Aceite e assinatura digital do contrato pelo celular | **Alto.** É o que a referência vende como "Matrícula Online", e a escola compara direto | 2 |
| **`BC-16`** | Loja: catálogo, estoque, ingressos, repasse | Médio. Receita adicional para a escola; diferencial visível | 4 |
| **`BC-13`** | Link de pagamento por WhatsApp | Médio. A família responde mais no WhatsApp que no e-mail | 3, depois da D-173 |
| **`BC-17`** | Lista de materiais com checklist | Baixo a médio | 4 |
| **`BC-15`** | Captação de leads | Fora do financeiro; decisão de produto | a decidir |

## 5. Onde já somos superiores

- **Fórmulas publicadas e testadas.** `RF-01` a `RF-10` e os casos `CF-01` a `CF-32`, em centavos inteiros, com teste de propriedade: para qualquer anuidade e número de parcelas, a soma das parcelas é exatamente a anuidade.
- **Conformidade escrita como ausência de funcionalidade.** A seção "Conformidade e ética" proíbe, por arquitetura, retenção de documento, marcação do aluno e sanção pedagógica por inadimplência. A referência não publica compromisso equivalente.
- **Cobrança nunca chega ao aluno.** A régua endereça só o responsável financeiro; o modelo de dados separa os contatos para que não seja possível errar.
- **Contratação única.** A referência vende por módulos e **não substitui o sistema de gestão da escola**: ela se integra a ele. O Alcance substitui a planilha e, com este módulo, o controle financeiro — numa só contratação (decisão de 2026-11-24).
- **Mercosul.** Português e espanhol, com as regras de cada país no perfil ([adendo 01](../01-especificacao/adendo-01-internacionalizacao-e-configuracao.md), [ADR-0017](../../arquitetura/adr/0017-perfil-regional-de-avaliacao.md)). A referência atende o Brasil.

## 6. O que confirmar numa próxima rodada

A página pública não responde, e convém confirmar antes de fechar o escopo da Fase 3:

1. Quais meios de pagamento o ClipPag suporta de fato, e com quais adquirentes.
2. Se a régua de cobrança é configurável pela escola ou fixa.
3. Se há conciliação por retorno bancário (CNAB) ou só por API da adquirente.
4. Se a NFS-e sai para mensalidade ou apenas para venda da loja — o benchmark sugere que a referência só emite na loja.
5. Como a assinatura do contrato é feita juridicamente (certificado, biometria, trilha de auditoria).

Fonte adequada: demonstração comercial ou documentação de cliente. O site não basta.
