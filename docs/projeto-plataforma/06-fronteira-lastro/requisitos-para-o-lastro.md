# Requisitos pedidos ao módulo financeiro

> ⚠️ **Superado em parte (2026-11-25).** A [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) trouxe o financeiro para dentro do Alcance: **não existe mais fronteira entre produtos**. Os requisitos `LP-01` a `LP-10` abaixo continuam valendo como **pedidos de funcionalidade**, e serão reescritos com a numeração do projeto no primeiro marco do módulo; o que fala de contrato de leitura, eventos, repositório do Lastro ou identidade federada **não vale mais**. A documentação do módulo está em [docs/projeto-financeiro/](../../projeto-financeiro/README.md).


> Derivado de: [D-166, D-167](../../produto/estagio-esforco-e-roadmap-plataforma.md#7-entradas-para-decisoes-pendentesmd-d-165-a-d-174), [benchmark](../../produto/benchmark-clipescola.md) (BC-13, BC-14, BC-16), [ADR-0007](../../arquitetura/adr/0007-lastro-produto-separado.md), [ADR-0021](../../arquitetura/adr/0021-lastro-em-repositorio-proprio.md).

Este documento é o **lado do Alcance da fronteira** (ADR-0021, item 3). O desenho fica no repositório do Lastro: leve cada `LP-` para lá ([prompt 05](../prompts/05-levar-requisitos-ao-lastro.md)) e registre lá o identificador que o requisito ganhar.

## 1. Premissa

Com a D-167 na opção A, o Lastro continua com banco e programa próprios e é **entregue junto**: mesma instalação, entrada pela conta da família do Comunica (OIDC, Alcance como provedor, L-03), mesma marca guarda-chuva. O acoplamento (Fase 2 do Lastro) vem **junto com a Fase 1**.

## 2. Requisitos

| ID | Pedido | Origem | Prio | Onda |
| --- | --- | --- | --- | --- |
| **LP-01** | Ao receber `prematricula.aprovada`, preparar o **contrato** do ano com o plano escolhido pela secretaria | BC-14, M17 | M | 2 |
| **LP-02** | **Taxa de matrícula** e primeira parcela cobradas no momento do aceite | BC-14 | M | 2 |
| **LP-03** | **Aceite do contrato** pelo responsável financeiro, no portal do Lastro, com a trilha da `RNP-07` (conta autenticada, código por e-mail, data, aparelho, versão, hash) e PDF assinado com a trilha | BC-14, PU-07 | M | 2 |
| **LP-04** | Ao receber `rematricula.intencao_registrada`, abrir o contrato do ano seguinte para quem confirmou | BC-14 | M | 2 |
| **LP-05** | Tela "situação do contrato" para a secretaria consultar antes de efetivar, **sem** que o Alcance leia essa situação (RNP-08) | BC-14 | M | 2 |
| **LP-06** | **Link de pagamento** por e-mail (pelo correio do M13 ou próprio); WhatsApp e SMS só depois da D-173 | BC-13 | I | 3 |
| **LP-07** | **Loja da escola**: catálogo, pedidos, estoque, ingressos com QR Code, repasse, NFS-e e, para produto, a nota fiscal que couber | BC-16, D-167 | D | 5 |
| **LP-08** | Ler o **responsável financeiro** pelo contrato de leitura v2 (papéis do estudante, M15) | M15 | M | 1–2 |
| **LP-09** | Entrada única: o portal do responsável aceita a identidade da família do Comunica (OIDC) | D-167 | M | 2 |
| **LP-10** | Avisos financeiros à família enviados pela categoria "Financeiro" do Comunica, só ao responsável financeiro (Comunica, Fase 3) | Comunica | I | 4 |

## 3. Proibições que continuam

Iguais às da ADR-0007: o Lastro não escreve no núcleo, não bloqueia ato pedagógico, não expõe dívida ao professor, não marca o aluno e não retém documento escolar. Os itens acima foram escritos para respeitá-las: o contrato e o aceite ficam no Lastro; a vaga, a turma e os documentos, no Alcance.

## 4. Mudanças na fronteira a registrar nos dois repositórios

| Mudança | No Alcance | No Lastro |
| --- | --- | --- |
| Contrato de leitura v2 (estudante e papéis) | ADR do M15 | Adendo da especificação |
| Eventos `prematricula.aprovada`, `rematricula.intencao_registrada`, `estudante.responsavel_financeiro_alterado` | [Arquitetura, seção 4](../03-arquitetura/arquitetura-e-dados.md#4-eventos) e ADR-0007 (nota) | Assinantes |
| Entrada única | ADR do Comunica (ADR-0026) e L-03 | Integração OIDC |
