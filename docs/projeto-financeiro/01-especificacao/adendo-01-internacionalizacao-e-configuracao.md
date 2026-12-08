# Módulo Financeiro — Adendo 01 à especificação: Mercosul, idioma e módulo de configuração

> Derivado de: decisão do responsável em 2026-11-13 (o financeiro acompanha o Alcance no Brasil, Paraguai e Argentina); [ADR-0017](../../arquitetura/adr/0017-perfil-regional-de-avaliacao.md), [ADR-0008](../../arquitetura/adr/0008-instancia-por-escola.md) e D-40 do Alcance; `../02-estudos/estudo-internacionalizacao-mercosul.md`.
>
> **Escrito em 2026-11-13, quando o financeiro era o produto separado Lastro.** Revisto em 2026-11-29 para a [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) (módulo do Alcance): o nome, a invariante 8, a invariante 12 e as linhas de `escola` e `responsavel` da seção 8. O conteúdo de país, moeda e idioma não mudou.

Altera `especificacao-modulo-financeiro.md`. Onde os dois divergirem, **vale o adendo**. A especificação foi realinhada à ADR-0027 em 2026-11-25, e este adendo continua valendo sobre ela; ele vira ADR do módulo financeiro no primeiro marco (MF0).

## 1. Princípio: o mesmo desenho do Alcance

O módulo financeiro não inventa um segundo jeito de ser multipaís. Ele repete o que a ADR-0017 fixou para o Alcance, trocando avaliação por dinheiro:

| No Alcance (ADR-0017) | No módulo financeiro |
| --- | --- |
| Perfil de avaliação por ano letivo | **Perfil financeiro** por ano letivo |
| Modelos prontos: Brasil, Paraguai, Argentina | Os mesmos três modelos, com as regras financeiras |
| Modelo copiado para o perfil e ajustado pela tela | Idem |
| Paraguai e Argentina marcados "a confirmar" | Idem; confirmação é condição para a escola usar |
| Opções definidas e tabelas, nunca fórmula livre | Estratégias em lista fechada, nunca fórmula livre |
| Itens estruturais travam na primeira avaliação | Itens estruturais travam na primeira parcela gerada |
| Itens de política editáveis, com auditoria | Idem, com vigência por data |
| Modelo Brasil reproduz o comportamento atual | Modelo Brasil reproduz a especificação: CF-01 a CF-56 sem alteração |
| Idioma da escola, `pt-BR` ou `es`, dicionário próprio tipado | Idem, com o mesmo mecanismo |
| Uma instância por escola (ADR-0008) | Idem: um banco por escola, sem `escola_id` nas tabelas |

A diferença é uma só: o financeiro tem **travas legais**. Uma escola pode escolher a escala de notas que quiser; não pode escolher uma multa acima do que a lei do país permite.

## 2. Premissas e restrições alteradas

| Item | Texto anterior | Texto novo |
| --- | --- | --- |
| Premissa 5 | A escola opera no Brasil, em português e em reais | A escola opera no Brasil, no Paraguai ou na Argentina. País, região, moeda, fuso e idioma são atributos da escola |
| Premissa 2 | Ciclo mensal, 12 ou 13 parcelas | Ciclo e número de parcelas vêm do plano, com padrão do modelo de país |
| Restrição 2 | Todo cálculo em centavos inteiros | Todo cálculo em inteiros na **menor unidade da moeda**. As casas vêm da moeda: BRL 2, ARS 2, PYG 0 |
| Restrição 1 | Nenhuma sanção pedagógica | Inalterada e global |
| Regra 13 do `CLAUDE.md` | "dinheiro só em centavos inteiros" | "dinheiro só em inteiros na menor unidade da moeda" — a atualizar junto com a ADR |

## 3. Invariantes globais

Não são configuráveis por país, escola ou perfil.

1. Dinheiro é inteiro (`bigint`) na menor unidade da moeda. Nenhum ponto flutuante.
2. Lançamento financeiro não se edita; corrige-se por lançamento compensatório.
3. Auditoria é somente de inserção, inclusive para mudança de configuração.
4. Nenhuma sanção pedagógica por inadimplência existe no sistema.
5. Perfil pedagógico não tem rota financeira: 404 por ausência de rota.
6. Cobrança só chega ao responsável financeiro adulto.
7. Nenhum dado de cartão entra no sistema, e o módulo não movimenta dinheiro.
8. O módulo financeiro lê o núcleo e nunca escreve nele; nenhum serviço do núcleo consulta o financeiro antes de responder; desligado, o módulo não aparece em lugar algum. (Até 2026-11-29: "o Lastro não escreve no Alcance, e nenhum dos dois degrada sem o outro", que pressupunha dois produtos.)
9. Regra de país só entra pelo perfil financeiro. Nenhum código de negócio testa o país diretamente.
10. Nenhum texto solto em tela, documento ou mensagem: tudo passa pelo dicionário.
11. Mudança de configuração nunca altera o passado.
12. O cálculo financeiro vive em um único lugar, o pacote de cálculo do módulo (`internal/servico/financeiro/calculo`, proposto no plano), consumido por tela, portal, relatório e documento. Não se confunde com o `internal/servico/calculo` do Alcance, que é o cálculo de notas.

## 4. Perfil financeiro

### 4.1 Camadas

```
Produto              invariantes e padrões globais
  └── Modelo de país Brasil · Paraguai · Argentina (travas legais e padrões)
        └── Perfil financeiro do ano letivo   cópia do modelo, ajustada pela escola
              └── Plano e contrato
```

A escola tem país, região, moeda, fuso e idioma. Região é a província ou o município, e importa quando a regra é subnacional (teto de reajuste na Argentina, feriado local).

### 4.2 Três classes de item

| Classe | Quem define | A escola pode | Exemplo |
| --- | --- | --- | --- |
| **Trava legal** | Modelo de país | Só restringir mais | Teto de multa, janela de horário de cobrança, reajuste no período |
| **Padrão** | Modelo de país | Alterar | Dia de vencimento, número de parcelas, etapas da régua |
| **Livre** | Escola | Definir | Alçadas, modelos de mensagem, descontos próprios |

A tela mostra, em cada item, de onde vem o valor e qual norma sustenta a trava.

### 4.3 Quando o perfil muda

| Itens | Regra |
| --- | --- |
| **Estruturais:** moeda, modelo de preço, modelo de matrícula, base de encargos | Livres até a primeira parcela gerada no ano. Depois, travados até o fim do ano |
| **De política:** percentuais de multa e juros, desconto de pontualidade, régua, alçadas | Editáveis, com vigência por data. Valem para fatos a partir da vigência e ficam na auditoria |

Todo cálculo usa a regra vigente na data do fato. Atraso de junho usa o teto de junho, ainda que o teto mude em julho.

### 4.4 Estratégias

| Ponto de variação | Opções |
| --- | --- |
| Modelo de preço | `anuidade_fixa` · `tabela_com_vigencia` |
| Reajuste no período | `proibido` · `livre` · `com_autorizacao` |
| Matrícula | `parte_da_anuidade` · `valor_proprio` |
| Base de encargos | `valor_contratual` · `valor_atualizado` |
| Vencimento em dia não útil | `prorroga` · `mantem` |
| Momento do documento fiscal | `no_pagamento` · `na_emissao` |
| Correção fiscal após o prazo | `cancelamento` · `nota_de_credito` |

Uma regra de país que não caiba nas opções exige uma opção nova no código, com teste, que passa a servir a todas as escolas — a mesma consequência registrada na ADR-0017.

## 5. Requisitos de configuração — CFG

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-CFG-01 | Manter os modelos de país Brasil, Paraguai e Argentina, com travas, padrões e a marca "a confirmar" | Obrigatório |
| RF-CFG-02 | Criar o perfil financeiro do ano letivo copiando um modelo, com ajuste pela tela | Obrigatório |
| RF-CFG-03 | Impedir que a escola ultrapasse uma trava legal, exibindo a norma | Obrigatório |
| RF-CFG-04 | Travar os itens estruturais na primeira parcela gerada | Obrigatório |
| RF-CFG-05 | Dar vigência por data aos itens de política e calcular com a regra vigente na data do fato | Obrigatório |
| RF-CFG-06 | Auditar toda mudança de perfil com autor, momento, valor anterior e novo | Obrigatório |
| RF-CFG-07 | Selecionar estratégias em lista fechada, por ponto de variação | Obrigatório |
| RF-CFG-08 | Manter calendário de feriados por país e região | Obrigatório |
| RF-CFG-09 | Validar o documento de identificação pelo tipo e país | Obrigatório |
| RF-CFG-10 | Habilitar instrumentos de cobrança e emissor fiscal entre os disponíveis no país | Obrigatório |
| RF-CFG-11 | Bloquear o uso em produção de modelo "a confirmar" até o registro da confirmação | Obrigatório |
| RF-CFG-12 | Registrar o ato de autorização de reajuste quando a estratégia exigir | Importante |
| RF-CFG-13 | Simular o efeito de uma mudança de perfil antes de aplicá-la | Importante |
| RF-CFG-14 | Ativar funcionalidades próprias de um país (informe de IR, declaração de quitação) | Importante |
| RF-CFG-15 | Exportar e importar um perfil, para replicar em outra instância | Desejável |

## 6. Requisitos de idioma — LOC

Mesmo mecanismo do Alcance (ADR-0017, parte 2).

| ID | Requisito | Prioridade |
| --- | --- | --- |
| RF-LOC-01 | Interface em `pt-BR` e `es`, este com uma tradução única, neutra e formal ("usted") | Obrigatório |
| RF-LOC-02 | O idioma é da escola e vale para telas, portal, e-mails, mensagens de cobrança e documentos | Obrigatório |
| RF-LOC-03 | Dicionário próprio tipado no frontend e no servidor; chave faltando em `es` impede a compilação | Obrigatório |
| RF-LOC-04 | Datas, números e moeda formatados pelo local derivado do perfil (`pt-BR`, `es-PY`, `es-AR`) | Obrigatório |
| RF-LOC-05 | A API devolve códigos de erro; a tela traduz pelo código | Obrigatório |
| RF-LOC-06 | Os dados não mudam com o idioma: estados e tipos mantêm o código interno em português | Obrigatório |
| RF-LOC-07 | Modelos de contrato, mensagem e recibo por país e idioma, redigidos para a jurisdição | Obrigatório |
| RF-LOC-08 | Vocabulário que varia entre países (nome da parcela, do documento fiscal, do documento pessoal) vem do perfil | Obrigatório |
| RF-LOC-09 | Regra de lint impede texto solto em JSX | Obrigatório |

Ponto de atenção para decidir: o portal do responsável é usado por quem não é funcionário da escola. Numa escola de fronteira, parte das famílias fala o outro idioma. A decisão D-40 descartou idioma por usuário no Alcance; o adendo segue essa decisão também no portal, e registra o caso para reavaliação se uma escola pedir.

## 7. Modelos de país

Classe: **T** trava legal · **P** padrão. Paraguai e Argentina estão **a confirmar**; `?` marca o que precisa de especialista local. O Brasil vem da especificação.

### 7.1 Moeda e formato

| Item | Classe | Brasil | Paraguai | Argentina |
| --- | --- | --- | --- | --- |
| `moeda.codigo` | T | BRL | PYG | ARS |
| `moeda.casas` | T | 2 | 0 | 2 |
| `idioma` | P | pt-BR | es | es |
| `local` | P | pt-BR | es-PY | es-AR |
| `fuso` | P | America/Sao_Paulo | America/Asuncion | America/Argentina/Buenos_Aires |

### 7.2 Preço e contrato

| Item | Classe | Brasil | Paraguai | Argentina |
| --- | --- | --- | --- | --- |
| `preco.modelo` | T | `anuidade_fixa` | `anuidade_fixa` ? | `tabela_com_vigencia` |
| `preco.reajuste_no_periodo` | T | `proibido` | ? | `livre` ou `com_autorizacao`, por região e regime |
| `preco.antecedencia_divulgacao_dias` | T | 45 | ? | ? |
| `matricula.modelo` | T | `parte_da_anuidade` | ? | ? |
| `plano.num_parcelas` | P | 12 | 10 ? | 10 ? |
| `plano.mes_primeira_parcela` | P | fevereiro | fevereiro | março |

### 7.3 Encargos e descontos

| Item | Classe | Brasil | Paraguai | Argentina |
| --- | --- | --- | --- | --- |
| `mora.multa_max_pct` | T | 2,00 | ? | ? |
| `mora.juros_mensal_max_pct` | T | 1,00 | ? | ? |
| `mora.base` | T | `valor_contratual` | ? | ? |
| `mora.correcao_monetaria` | T | desligada, salvo contrato | ? | ? |
| `vencimento.dia_nao_util` | T | `prorroga` | `prorroga` ? | `prorroga` ? |
| `desconto.acumulo` | T | aditivo, teto de 100% | idem | idem |
| `desconto.pontualidade_permitida` | T | sim | ? | ? |

### 7.4 Cobrança

| Item | Classe | Brasil | Paraguai | Argentina |
| --- | --- | --- | --- | --- |
| `cobranca.instrumentos` | T | boleto, pix, pix_automatico, cartao | spi_qr, debito_automatico, cartao | transferencia_qr, debin, cartao |
| `regua.janela_horario` | T | 8h–20h, dias úteis | ? | ? |
| `negativacao.disponivel` | T | sim, com travas | sim ?, sob a Lei 6534/2020 | ? |

### 7.5 Fiscal

| Item | Classe | Brasil | Paraguai | Argentina |
| --- | --- | --- | --- | --- |
| `fiscal.documento` | T | NFS-e | fatura eletrônica SIFEN | fatura eletrônica ARCA, com CAE |
| `fiscal.momento` | T | `no_pagamento` | ? | `no_pagamento` |
| `fiscal.correcao_apos_prazo` | T | `cancelamento` | `nota_de_credito` | ? |
| `fiscal.prazo_cancelamento_horas` | T | do município | 48 | ? |
| `fiscal.classificacao_por_item` | T | CST e classificação de IBS/CBS | alíquota de IVA | condição do receptor perante o IVA |
| `fiscal.informe_anual` | P | informe de IR e declaração de quitação | ? | ? |

### 7.6 Pessoa e dados

| Item | Classe | Brasil | Paraguai | Argentina |
| --- | --- | --- | --- | --- |
| `pessoa.documentos` | T | CPF, CNPJ | CI, RUC | DNI, CUIL, CUIT |
| `dados.lei` | T | LGPD | Lei 7593/2025, vigente em 2027 | Lei 25.326 |
| `dados.retencao_cobranca_anos` | T | 5 | ? | ? |

## 8. Alterações no modelo de dados

Sem `escola_id` nem `unidade_id`: uma instância por escola (ADR-0008). Multiunidade (BC-19) saiu do planejamento ativo em 2026-11-29 (D-176) e segue a ADR-0008 do Alcance.

| Entidade | Alteração |
| --- | --- |
| `escola` (do Alcance) | **Nenhuma coluna financeira.** País, fuso e idioma são os da escola e do perfil regional do Alcance (ADR-0017), lidos, não copiados. `moeda` e o regime de preço (`preco.modelo`) são itens do `perfil_financeiro`; a região, se o Alcance não a tiver, também. (Até 2026-11-29 esta linha acrescentava `moeda` e `regime_preco` à `escola`, o que poria dado financeiro numa tabela do núcleo) |
| `perfil_financeiro` (nova) | `ano_letivo`, `modelo_origem`, `versao`, `confirmado_em`, `confirmado_por`, itens estruturais |
| `perfil_item` (nova) | `perfil_id`, `chave`, `valor`, `classe`, `inicio_vigencia`, `fim_vigencia` |
| Colunas monetárias | `*_centavos` passa a `*_valor` (`bigint`, menor unidade). A moeda é a da escola, gravada no perfil |
| `responsavel_financeiro` | `cpf` passa a `documento_tipo` e `documento_numero` (cifrado). O `responsavel` do Alcance **não muda**: continua sem documento e sem endereço (D-07, ADR-0027, item 8) |
| `plano` | `valor_anual_centavos` sai; entra `plano_preco` com `plano_id`, `inicio_vigencia`, `fim_vigencia`, `valor`, `ato_autorizacao_id` |
| `cobranca` | `meio` referencia os instrumentos do país; `linha_digitavel` e `codigo_pix` viram `dados_instrumento` |
| `nota_fiscal` | Renomeada `documento_fiscal`, com `tipo`, `codigo_autorizacao`, `documento_origem_id` (nota de crédito) |
| `feriado` (nova) | `regiao`, `data`, `nome`, `bancario` |
| `ato_autorizacao` (nova) | `numero`, `data`, `teto_pct`, `vigencia`, `documento_id` |
| `modelo_texto` (nova) | `chave`, `idioma`, `versao`, `conteudo` |

## 9. Alterações nas regras de cálculo

Na especificação, `RF-01` a `RF-10`; citadas fora desta pasta como `Fin:RF-01` a `Fin:RF-10` (o prefixo `Lastro:` está descontinuado).

| Regra | Alteração |
| --- | --- |
| `Fin:RF-01` Valor da parcela | Vale para `anuidade_fixa`. Em `tabela_com_vigencia`, a parcela é o valor da tabela vigente na competência |
| `Fin:RF-03` Juros e multa | Percentuais e base vêm do perfil; os tetos são travas |
| `Fin:RF-06` Reajuste | Segue `preco.reajuste_no_periodo`. Parcela já emitida nunca é recalculada |
| `Fin:RF-09` Arredondamento | "Centavo" lê-se "menor unidade da moeda". O princípio — na dúvida, a favor de quem paga — é global |
| Matrícula + parcelas = anuidade | Vale quando `matricula.modelo = parte_da_anuidade` |

## 10. Casos de teste novos

| ID | Cenário | Esperado |
| --- | --- | --- |
| CF-60 | Anuidade de ₲ 10.000.000 em 12 parcelas | 11 de ₲ 833.333 e a primeira de ₲ 833.337; nenhuma casa decimal |
| CF-61 | Desconto de 15% sobre ₲ 833.333 | Piso em guarani inteiro, a favor do responsável |
| CF-62 | Modelo Brasil | CF-01 a CF-56 passam sem nenhuma alteração |
| CF-63 | Nova tabela de preço em agosto, modelo `tabela_com_vigencia` | Parcelas de agosto em diante recalculadas; emitidas inalteradas |
| CF-64 | Reajuste acima do teto do ato de autorização | Recusado, com a referência do ato |
| CF-65 | Reajuste no meio do ano com modelo Brasil | Recusado: estratégia `proibido` |
| CF-66 | Escola configura multa acima da trava do país | Recusado, com a norma exibida |
| CF-67 | Teto de juros muda em 1º de julho | Atraso de junho com o teto antigo; de julho, com o novo |
| CF-68 | Troca de moeda depois da primeira parcela gerada | Recusada: item estrutural travado |
| CF-69 | Estorno 72 horas depois, modelo Paraguai | Gera nota de crédito, não cancelamento |
| CF-70 | Chave de texto ausente em `es` | O sistema não compila |
| CF-71 | Vencimento em feriado da região da escola | Prorroga para o próximo dia útil |
| CF-72 | Documento RUC informado em escola argentina | Recusado pelo validador |
| CF-73 | Código de negócio consulta o país diretamente | Falha em teste de arquitetura |
| CF-74 | Escola em produção com modelo "a confirmar" | Bloqueado até o registro da confirmação |
| CF-75 | Modelo de teste fictício: moeda sem decimais, reajuste livre | Toda a suíte de cálculo passa |

## 11. Glossário pt ↔ es

Versão inicial, a revisar por falante nativo junto com o glossário do Alcance (M11). Espanhol único; o que variar entre Paraguai e Argentina vai para o perfil.

| Português | Espanhol |
| --- | --- |
| Mensalidade | Cuota |
| Anuidade | Arancel anual |
| Matrícula | Matrícula |
| Rematrícula | Reinscripción |
| Responsável financeiro | Responsable de pago |
| Plano de pagamento | Plan de pago |
| Bolsa | Beca |
| Desconto | Descuento |
| Parcela | Cuota |
| Cobrança | Cobro |
| Vencimento | Vencimiento |
| Inadimplência | Morosidad |
| Multa e juros | Recargo e intereses |
| Baixa | Imputación de pago |
| Estorno | Reversión |
| Acordo de parcelamento | Convenio de pago |
| Régua de cobrança | Circuito de cobranza |
| Conciliação | Conciliación |
| Nota fiscal | Factura |
| Segunda via | Duplicado |
| Alçada | Nivel de autorización |
| Trilha de auditoria | Registro de auditoría |

"Mensalidade" e "parcela" convergem em "cuota". No banco continuam distintas; na tela, o contexto resolve.
