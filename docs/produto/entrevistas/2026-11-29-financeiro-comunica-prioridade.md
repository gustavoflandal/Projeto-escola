# Entrevista — foco em Comunica e financeiro, e primeiras decisões do financeiro

> **Data:** 2026-11-29 · **Com:** Gustavo (responsável pelo projeto) · **Registro:** [D-176](../decisoes-pendentes.md#d-176--corte-da-onda-5-e-foco-em-comunica-e-financeiro-) (branch `feat/m13-email`), L-04, L-05, L-07, L-08 (abaixo)

## Como a conversa começou

Com o M19 (educação infantil) mergeado e o M18 (saúde do aluno) com o contrato em andamento, o responsável revisou a ordem do roadmap da plataforma única (D-166) e pediu para tirar a Onda 5 (comércio e expansão) do planejamento ativo, priorizando o Comunica e o financeiro.

Ao perguntar se havia alguma decisão pendente nesses dois módulos, o responsável instruiu a usar **só** a documentação já existente dentro deste repositório, em `docs/projeto-financeiro/` e `docs/projeto-comunicacao/` — não o repositório externo `Projeto-Escola-Lastro`, que está sendo descontinuado (D-99).

## Perguntas e respostas

| Pergunta | Resposta | Registro |
| --- | --- | --- |
| Deixar de fora a Onda 5 (comércio e expansão) e focar no financeiro e no Comunica? | Sim, nessa ordem de prioridade (Comunica primeiro, recomendado pela equipe por já ter especificação e arquitetura prontas) | [D-176](../decisoes-pendentes.md#d-176--corte-da-onda-5-e-foco-em-comunica-e-financeiro-) |
| O M18, já em andamento, deve terminar o contrato antes da virada de foco? | Sim, deixar terminar | — |
| L-07 · Ligar o módulo financeiro exige expor o sistema à internet? | Expor o portal do responsável (opção recomendada: o RF-POR exige acesso de fora; a secretaria pode continuar só na rede local) | docs/produto/decisoes-pendentes.md, L-07 |
| L-08 · O portal do responsável usa a conta do Comunica ou conta própria? | Usa a conta do Comunica (opção recomendada, coerente com a D-166 e com o Comunica entrando primeiro) | docs/produto/decisoes-pendentes.md, L-08 |
| L-05 · Qual o primeiro banco ou intermediador de pagamento? | Ainda não há escola-piloto real (mesmo caso da D-169): decidir quando houver uma; o adaptador de cobrança nasce trocável | docs/produto/decisoes-pendentes.md, L-05 |
| Se houver necessidade de emissão de documento fiscal (NFS-e), que ferramenta usar? | Usar o **Fiscal Hub** (`D:\Projeto-Fiscal-Hub`, projeto próprio do responsável), em vez de integrar direto com a API nacional de NFS-e ou um intermediador genérico | Ver nota abaixo; afeta L-13 (emissor fiscal), hoje na Fase 3 do financeiro |

L-04 (política de recusa de rematrícula) não foi perguntada: a recomendação já registrada ("sempre decisão humana, com motivo") é de baixo risco e foi decidida por delegação, a revisar pelo responsável.

## Nota sobre o Fiscal Hub

O responsável tem um projeto próprio, `D:\Projeto-Fiscal-Hub`, para emissão de documento fiscal. Quando o financeiro chegar à Fase 3 (NFS-e, hoje L-13 do plano), a integração deve usar essa ferramenta como o adaptador `EmissorFiscal`, em vez de implementar a chamada à API nacional de NFS-e ou a um intermediador genérico diretamente no módulo financeiro. Ninguém leu o código do Fiscal Hub ainda: o desenho exato da integração (API, formato de troca, autenticação) fica para quando a Fase 3 começar a ser desenhada.

## O que falta reconciliar

`docs/projeto-financeiro/03-planejamento/plano-de-projeto.md` ainda descreve o financeiro como **produto separado** (banco, binário e `go.mod` próprios, OIDC, portas distintas — a redação de antes da D-99/ADR-0027). A especificação (`01-especificacao/`) já foi realinhada em 2026-11-25, mas este plano de projeto não. A reconciliação (arquitetura, decisões e as entradas L-04/05/07/08 acima) é a próxima tarefa, do `especialista-financeiro`.

**Feito em 2026-11-29:** o [plano de projeto](../../projeto-financeiro/03-planejamento/plano-de-projeto.md) foi reescrito (versão 3). A especificação, o adendo 01 e os estudos tiveram reparados os restos do desenho de produto separado. A L-13 recebeu a intenção do Fiscal Hub, e as L-10 a L-15 entraram no registro de decisões.
