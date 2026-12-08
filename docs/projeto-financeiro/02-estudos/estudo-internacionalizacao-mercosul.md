# Lastro — Estudo de internacionalização: Brasil, Argentina e Paraguai

> Derivado de: decisão do responsável em 2026-11-13; ADR-0017, ADR-0008 e D-40 do Alcance; `estudo-necessidades-financeiras-administrativas.md`.
>
> **Nota de 2026-11-29.** Estudo escrito quando o financeiro era o produto separado **Lastro**, "complementar" ao Alcance. Desde a [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) ele é um módulo do Alcance, e o nome foi descontinuado: leia "Lastro" como "módulo financeiro". A análise por país segue valendo; o risco de "Alcance e Lastro divergirem na base multipaís" deixa de existir, porque é o mesmo código.

13 nov 2026

## 1. O que mudou

O Alcance passa a atender Brasil e Mercosul, começando por Argentina e Paraguai. O Lastro, como produto complementar, acompanha: interface em português e espanhol, e um módulo de configuração que carrega as regras de cada país.

Isso derruba a premissa 5 da especificação ("a escola opera no Brasil, sob legislação brasileira, em português e em reais") e, com ela, várias decisões que pareciam universais e eram brasileiras. Este estudo separa o que continua valendo em qualquer país do que passa a ser parâmetro, e mostra o que cada país exige.

> Leitura de engenheiro sobre fontes públicas, não parecer. Cada país precisa de um advogado e de um contador locais antes do primeiro piloto. O que não consegui confirmar está marcado como **a levantar**.

## 2. Resumo executivo

1. **Traduzir é a parte fácil.** O trabalho real está em seis coisas que mudam de país para país: moeda, modelo de preço, meio de pagamento, documento fiscal, limites legais de cobrança e proteção de dados.
2. **A regra "dinheiro em centavos" precisa virar "inteiro na menor unidade da moeda".** O guarani não tem centavos. Um sistema que assume duas casas decimais cobra errado no Paraguai por um fator de cem.
3. **A anuidade fixa é uma regra brasileira.** Na Argentina a cuota é reajustada várias vezes dentro do ano letivo, e nas escolas com aporte estatal o teto é autorizado pela província mês a mês. O plano de pagamento precisa de tabela de preço com vigência, não de um valor anual único.
4. **A posição ética do produto sobrevive intacta.** Brasil e Paraguai proíbem em lei a sanção pedagógica por dívida; a Argentina tem orientação no mesmo sentido, a confirmar. A invariante "nenhuma sanção pedagógica" continua global, e passa a ser também argumento de venda nos três países.
5. **O módulo de configuração repete o desenho que o Alcance aprovou na ADR-0017.** Um *perfil financeiro* por ano letivo, criado a partir de um modelo de país (Brasil, Paraguai, Argentina) e ajustado pela escola, com opções definidas em vez de fórmulas. O que o financeiro acrescenta são as travas legais e a vigência por data.
6. **Flexibilidade tem limite.** Regra de país entra por parâmetro e por estratégia nomeada, escolhida numa lista. Não entra por fórmula digitada pela escola: num sistema financeiro isso é não ter como testar o que se cobra.
7. **Sequência recomendada:** preparar a base multipaís na fase 0, lançar no Brasil, abrir o Paraguai em seguida e a Argentina por último. A Argentina é o mercado maior e o mais difícil: inflação, regulação provincial e fatura obrigatória por pagamento.

## 3. O que é global e o que é de país

| Assunto | Global (vale sempre) | De país (configurável) |
| --- | --- | --- |
| Dinheiro | Inteiro, sem ponto flutuante | Moeda, casas decimais, formato, arredondamento de caixa |
| Lançamentos | Imutáveis, com compensação | — |
| Auditoria | Somente inserção | Prazo de retenção |
| Sanção pedagógica | Não existe no sistema | — |
| Separação pedagógico × financeiro | Rota inexistente para o perfil | — |
| Cobrança só ao responsável adulto | Sempre | Idade de maioridade, janela de horário, teto de frequência |
| Modelo de preço | Parcela é obrigação, cobrança é instrumento | Anuidade fixa ou tabela com reajuste no ano; quem autoriza o reajuste |
| Matrícula | — | Parte da anuidade (BR) ou valor próprio (**a levantar** em AR e PY) |
| Encargos por atraso | Fórmula de multa mais juros pro rata | Tetos, base de cálculo, se há correção monetária |
| Descontos | Ordem fixa de aplicação, teto de 100% | Quais tipos existem, pontualidade permitida ou não |
| Meios de pagamento | Portas `EmissorCobranca` e `Recebedor` | Adaptadores e instrumentos de cada país |
| Documento fiscal | Porta `EmissorFiscal` | Tipo de documento, momento de emissão, prazos de cancelamento |
| Identificação de pessoa | Tipo mais número, com validador | CPF/CNPJ, DNI/CUIL/CUIT, CI/RUC |
| Calendário | Vencimento em dia não útil prorroga | Feriados nacionais e locais, meses do ano letivo, fuso |
| Proteção de dados | Mínimo necessário, documento cifrado | Lei, prazos, direitos do titular, autoridade |
| Negativação | Travas de conformidade | Birôs, regras de registro e de prazo |
| Idioma | Nenhum texto fixo no código | Idioma da escola: `pt-BR` ou `es`; formato por local; modelos de contrato e mensagem |

A invariante 10 do plano (matrícula mais parcelas igual à anuidade) deixa de ser global: passa a ser regra do modelo Brasil.

## 4. Brasil

Já estudado no documento anterior. Para efeito de comparação: anuidade contratada e fixa no período, divulgada com 45 dias de antecedência; multa de 2% e juros de 1% ao mês como prática corrente; boleto, PIX e Pix Automático; NFS-e de padrão nacional; IBS e CBS com redução de 60% para a educação; LGPD.

## 5. Argentina

### 5.1 Preço e reajuste

É o ponto que mais afeta o modelo. A cuota sobe ao longo do ano: nas escolas bonaerenses com aporte estatal, as altas autorizadas somavam 24% de janeiro a meados de 2026, e novas faixas foram liberadas para agosto, setembro, novembro e dezembro. Há dois regimes convivendo:

- **Com aporte estatal:** o valor só muda com autorização da autoridade provincial, que publica tetos por categoria de estabelecimento.
- **Sem aporte:** liberdade para fixar o arancel. O governo nacional desregulou cuotas e matrículas, mas províncias como San Juan mantiveram esquema próprio.

Consequências para o Lastro:

1. O plano precisa de **tabela de preço versionada por vigência**; a parcela futura é recalculada quando entra uma nova versão.
2. A regra `RN-06` (reajuste só no ano seguinte) vira parâmetro: `reajuste_no_periodo = proibido | livre | com_autorização`.
3. No modo "com autorização", o reajuste guarda o ato que o autoriza (número, data, teto) e o sistema recusa valor acima do teto.
4. A unidade é a **província**, não o país. O modelo da Argentina depende da região da escola.
5. A receita prevista do ano deixa de ser um número fechado: é projeção com a tabela vigente, e a tela precisa dizer isso.

### 5.2 Inadimplência

A associação do setor (AIEPA) estimou a morosidade média em 11% em 2026, com tendência de alta, e o padrão descrito por quem assessora escolas é de alongamento do prazo de pagamento mais do que de evasão. Com inflação alta, dívida em atraso perde valor — os encargos por mora e a eventual atualização do valor devido são **a levantar** com advogado local: limites, base e forma contratual.

### 5.3 Meios de pagamento

| Instrumento | Uso no Lastro |
| --- | --- |
| Transferência imediata e QR interoperável (Transferencias 3.0) | Equivalente funcional ao PIX com QR |
| DEBIN recorrente e DEBIN programado | Débito recorrente autorizado, em pesos ou dólares; papel do Pix Automático |
| Cartão de crédito e débito | Link de pagamento, como no Brasil |
| Redes de cobrança presencial e carteiras digitais | **A levantar** quais a escola piloto usa; entram como adaptador |

Não existe boleto. O conceito genérico passa a ser "instrumento de cobrança", e "boleto" fica como um dos tipos do modelo brasileiro.

### 5.4 Fiscal

A Resolução Geral 5824/2026 da ARCA (ex-AFIP) passou a exigir de colégios privados comprovante eletrônico por cada pagamento recebido — cuota, matrícula ou atividade adicional. A emissão automatizada é pelos web services de fatura eletrônica (WSFE), que devolvem o código de autorização (CAE); a numeração é por ponto de venda, e o pedido precisa informar a condição do receptor perante o IVA.

Para o Lastro: a regra brasileira de emitir a nota **na confirmação do pagamento** coincide com a exigência argentina, o que é uma boa notícia para a porta fiscal. O tipo de comprovante (B ou C) depende da condição tributária da escola — parâmetro de onboarding.

### 5.5 Conformidade e dados

- Sanção por dívida: há orientação oficial de que o aluno não seja prejudicado nem tenha documentação retida por mora; base legal precisa **a levantar**, possivelmente provincial.
- Defesa do consumidor: Lei 24.240. Proteção de dados: Lei 25.326. Ambas citadas de conhecimento geral, sem consulta nesta data.
- Identificação: DNI para pessoa, CUIL/CUIT para efeitos fiscais.

## 6. Paraguai

### 6.1 Moeda

O guarani (PYG) não tem subunidade em uso: os valores são inteiros. É o caso que obriga a abandonar a palavra "centavos" no modelo. Efeitos práticos: divisão da anuidade deixa resto em guaranis inteiros, percentuais arredondam para o guarani, e as telas nunca mostram vírgula decimal.

### 6.2 Preço e reajuste

O Ministério de Educação (MEC) não regula o valor das cuotas: é acordo entre a família e a instituição. A associação do setor relata que as escolas costumam ajustar pelo índice de inflação. Modelo próximo ao brasileiro, com mais liberdade. Regras de prazo de divulgação e de reajuste durante o ano: **a levantar**.

### 6.3 Inadimplência e conformidade

A Lei 5738/16 proíbe negar exame ou reter notas por atraso de cuota, e veda qualquer medida que afete a permanência e o acesso à educação; a sanção vai de 5 a 50 salários mínimos. É o mesmo desenho da regra brasileira, e o Lastro já nasce conforme. O MEC registra que colégios descumprem essa lei com frequência — um sistema que torna o descumprimento impossível é argumento comercial, não só jurídico.

### 6.4 Meios de pagamento

| Instrumento | Uso no Lastro |
| --- | --- |
| Transferência instantânea pelo SPI, com alias e QR | Equivalente funcional ao PIX; 39,6 milhões de transferências em outubro de 2025 |
| Débito automático e cartão | Conforme o banco e a processadora da escola |
| Redes de cobrança presencial | **A levantar** com a escola piloto |

### 6.5 Fiscal

A fatura eletrônica corre pelo SIFEN (e-Kuatia), da DNIT (ex-SET). A adesão é obrigatória por grupos designados em resolução, com calendário que segue até 2027; quem não foi designado pode aderir voluntariamente. O documento é um XML assinado com certificado do contribuinte, transmitido em até 72 horas; a fatura aprovada só pode ser cancelada em 48 horas, e depois disso corrige-se por nota de crédito. O IVA é de 10%, 5% ou isento por item — o enquadramento da educação é **a levantar** com contador local.

Para o Lastro: o prazo curto de cancelamento muda o fluxo de estorno. No Paraguai, estorno depois de 48 horas gera nota de crédito, não cancelamento. A porta fiscal precisa das duas operações.

### 6.6 Dados pessoais

A Lei 7593/2025, promulgada em 27 de novembro de 2025, é a primeira lei geral de proteção de dados do país, cria uma agência nacional e entra em vigor após 24 meses — portanto no fim de 2027. Inspira-se no modelo europeu e exige encarregado de proteção de dados. Dados de crédito já são regidos pela Lei 6534/2020, que continua em vigor e interessa diretamente à negativação.

Identificação: cédula de identidade (CI) para pessoa, RUC para efeitos fiscais.

## 7. Quadro comparativo

| Tema | Brasil | Argentina | Paraguai |
| --- | --- | --- | --- |
| Moeda e casas | BRL, 2 | ARS, 2 (cobrança em USD possível em alguns meios) | PYG, 0 |
| Idioma (formato) | pt-BR | es (es-AR) | es (es-PY) |
| Termo corrente | mensalidade, anuidade | cuota, arancel | cuota |
| Preço | Anuidade fixa no período | Reajuste durante o ano; teto provincial se houver aporte | Livre, acordo com a família |
| Sanção pedagógica por dívida | Vedada (Lei 9.870) | Orientação contrária; base a levantar | Vedada (Lei 5738/16) |
| Pagamento instantâneo | PIX | Transferência e QR interoperável | SPI com alias e QR |
| Débito recorrente | Pix Automático | DEBIN recorrente e programado | Débito automático |
| Título bancário | Boleto registrado | Não há | Não há |
| Documento fiscal | NFS-e nacional | Fatura eletrônica ARCA, com CAE, por pagamento | Fatura eletrônica SIFEN |
| Cancelamento fiscal | Prazo do município | A levantar | 48 horas; depois, nota de crédito |
| Identificação | CPF, CNPJ | DNI, CUIL, CUIT | CI, RUC |
| Nível subnacional relevante | Município (fiscal) | Província (preço) | — |
| Proteção de dados | LGPD | Lei 25.326 | Lei 7593/2025, vigente em 2027 |
| Ano letivo típico | Fevereiro a dezembro | Março a dezembro | Fevereiro a novembro |

## 8. O módulo de configuração

### 8.1 Princípio

Regra de país não se escreve no código de negócio, e o Lastro não cria um segundo mecanismo: usa o que o Alcance fixou na ADR-0017 para a avaliação. Lá, um **perfil de avaliação** por ano letivo nasce de um modelo de país e é ajustado pela tela. Aqui, um **perfil financeiro** faz o mesmo papel.

### 8.2 Camadas

```
Produto              invariantes e padrões globais
  └── Modelo de país Brasil · Paraguai · Argentina
        └── Perfil financeiro do ano letivo   cópia do modelo, ajustada pela escola
              └── Plano e contrato
```

Cada instalação atende uma escola (ADR-0008), então não há nível de mantenedora nem de unidade. A escola tem país e região; a região entra quando a regra é subnacional.

### 8.3 Três classes de item

| Classe | Quem define | A escola pode | Exemplo |
| --- | --- | --- | --- |
| **Trava legal** | Modelo de país | Só restringir mais | Teto de multa, janela de horário de cobrança, reajuste no período |
| **Padrão** | Modelo de país | Alterar livremente | Dia de vencimento, número de parcelas, etapas da régua |
| **Livre** | Escola | Definir | Alçadas, modelos de mensagem, descontos próprios |

A trava legal é o que o financeiro acrescenta ao desenho do Alcance, e é o que impede a flexibilidade de virar risco.

### 8.4 Quando o perfil muda

Como no Alcance: itens **estruturais** (moeda, modelo de preço, modelo de matrícula) ficam livres até a primeira parcela gerada no ano e depois travam; itens **de política** (percentuais, régua, alçadas) continuam editáveis. A diferença é que no financeiro a política tem **vigência por data**: lei muda, teto muda, e a parcela de março precisa ser recalculável com a regra de março.

### 8.5 Opções em lista fechada

| Ponto de variação | Opções |
| --- | --- |
| Modelo de preço | `anuidade_fixa` · `tabela_com_vigencia` |
| Reajuste no período | `proibido` · `livre` · `com_autorizacao` |
| Matrícula | `parte_da_anuidade` · `valor_proprio` |
| Base de encargos | `valor_contratual` · `valor_atualizado` |
| Vencimento em dia não útil | `prorroga` · `mantem` |
| Momento do documento fiscal | `no_pagamento` · `na_emissao` |
| Correção fiscal após prazo | `cancelamento` · `nota_de_credito` |

Opção nova é código novo, com teste. A escola não digita fórmula — a mesma escolha que o responsável fez para o cálculo de notas.

### 8.6 Modelos "a confirmar"

Paraguai e Argentina saem marcados "a confirmar", e o sistema bloqueia o uso em produção até o registro da confirmação com a escola e com os especialistas locais.

### 8.7 Catálogo

Os itens de cada modelo de país estão no adendo (`../01-especificacao/adendo-01-internacionalizacao-e-configuracao.md`).

## 9. Idiomas

Segue a parte 2 da ADR-0017, sem desvio.

1. **O idioma é da escola** e vale para telas, portal, e-mails, mensagens de cobrança e documentos. Não há preferência por usuário.
2. **Dois idiomas: `pt-BR` e `es`.** Um espanhol só, neutro e formal. O que varia entre Paraguai e Argentina fica no perfil, não em duas traduções.
3. **Dicionário próprio tipado**, no frontend e no servidor. Chave faltando em `es` impede a compilação; lint impede texto solto em JSX.
4. **Formato pelo local** derivado do perfil (`pt-BR`, `es-PY`, `es-AR`): data, número e, sobretudo, moeda.
5. **Os dados não mudam com o idioma.** Estados da parcela e tipos de lançamento ficam com o código em português no banco.
6. **Vocabulário de domínio controlado.** O glossário pt ↔ es do adendo é revisado por falante nativo junto com o do Alcance. Tradução literal de termo financeiro é a forma mais rápida de perder a confiança da secretaria.
7. **Modelos de documento por país.** Contrato, mensagens da régua e recibos não se traduzem: redigem-se para cada jurisdição, com revisão jurídica local.
8. **Código, banco e documentação seguem em português** (regra 11 do Alcance).

Um ponto próprio do Lastro: o portal é usado pela família, não por funcionário. Em escola de fronteira, parte das famílias fala o outro idioma. O adendo segue a decisão D-40 também no portal e registra o caso para reavaliar se uma escola pedir.

## 10. Impacto na especificação

| Onde | Hoje | Passa a ser |
| --- | --- | --- |
| Premissa 5 | Brasil, português, reais | Brasil, Paraguai e Argentina; `pt-BR` e `es`; moeda da escola |
| Restrição 2 e `RN-09` | Centavos inteiros | Inteiro na menor unidade da moeda; expoente vem da moeda |
| Modelo de dados | Colunas `*_centavos`; `cpf` | Colunas `*_valor` na menor unidade; `documento_tipo` e `documento_numero` |
| Plano | `valor_anual` único | Tabela de preço com vigência; estratégia de modelo de preço |
| `RN-06` | Reajuste só no ano seguinte | Estratégia por país e região |
| Cobrança | Boleto, PIX, cartão | Instrumento de cobrança genérico; tipos por país |
| Fiscal | NFS-e | Documento fiscal genérico; cancelamento e nota de crédito |
| Informe de IR e quitação | Requisitos gerais | Funcionalidades do modelo Brasil |
| Conformidade | Lei 9.870, CDC, LGPD | Uma seção por país, com as travas correspondentes |
| Cadastro | Sem país | `pais`, `regiao`, `moeda`, `fuso` e `idioma` na escola (linha única, ADR-0008) |
| Contrato com o Alcance | Quatro recursos | Mesmos recursos, com o tipo de documento vindo do perfil regional do Alcance |
| Testes | CF em reais | Mesmos casos repetidos em ARS e PYG; casos próprios por país |

## 11. Riscos novos

| Risco | Resposta |
| --- | --- |
| Escopo triplicar antes da primeira escola | Base multipaís na fase 0; modelos de país confirmados só com piloto local identificado |
| Regra de país assumida sem especialista local | Modelo "a confirmar" fica bloqueado em produção até a confirmação |
| Configuração flexível demais para testar | Estratégias em lista fechada; travas legais; teste de cada combinação suportada |
| Inflação argentina tornar a previsão de receita enganosa | Tela declara que é projeção com a tabela vigente |
| Três integrações fiscais e três de pagamento | Portas estáveis; um adaptador por vez; intermediário onde existir |
| Espanhol traduzido por máquina | Glossário controlado e revisão por falante nativo de cada país |
| Suporte e operação em dois idiomas | Decidir antes do piloto quem atende a escola no idioma dela |
| Alcance e Lastro divergirem na base multipaís | O Lastro adota a ADR-0017 e a ADR-0008; desvio só com ADR própria |

## 12. Recomendações

1. Tratar multipaís como requisito da fase 0, porque moeda, país e idioma atravessam todas as tabelas e todas as telas. Acrescentar depois custa uma reescrita.
2. Escrever o modelo Brasil já como modelo, e não como regra embutida. É a prova de que a arquitetura funciona antes de existir o segundo país.
3. Montar um modelo de teste fictício, com moeda sem decimais e reajuste no período, só para a suíte. Garante que nada dependa de ser Brasil sem esperar o Paraguai.
4. Abrir o Paraguai antes da Argentina: moeda estável, preço livre, lei de inadimplência igual à brasileira, um único nível de regra.
5. Entrar na Argentina por escolas sem aporte estatal, onde o reajuste é livre, e só depois atender o regime com teto provincial.
6. Contratar, para cada país, uma revisão jurídica e contábil com escopo fechado: a lista "a levantar" deste estudo.

## 13. Fontes consultadas

- Argentina, cuotas e regulação — [iProfesional, morosidade e aumentos](https://www.iprofesional.com/actualidad/461357-sube-deuda-en-colegios-privados-y-morosidad-llega-al-11-por-ciento-en-argentina.amp), [iProfesional, regime de autorização](https://www.iprofesional.com/management/461612-los-colegios-privados-reclaman-un-aumento-retroactivo-y-esto-podria-pasar-con-las-cuotas), [Diario de Cuyo, desregulação](https://www.diariodecuyo.com.ar/economia/desregulacion-de-cuotas-en-colegios-privados-en-san-juan-anunciaron-que-todavia-no-se-aplicara-1797577.html), [La Capital, novembro e dezembro](https://www.lacapitalmdp.com/autorizan-aumentos-de-las-cuotas-en-los-colegios-privados/)
- Argentina, fiscal — [BAE Negocios, RG 5824/2026](https://www.baenegocios.com/economia/colegios-y-prepagas-en-la-mira-de-arca-los-obligan-a-emitir-facturas-electronicas-con-cada-pago-2993/), [Invopop, WSFE](https://docs.invopop.com/compliance/argentina), [TributoSimple, condição perante o IVA](https://tributosimple.com/arca-rechazara-facturas-electronicas-si-no-informas-la-condicion-frente-al-iva-de-tu-cliente/)
- Argentina, pagamentos — [Marval, DEBIN programado](https://www.marval.com/Publicacion/el-bcra-moderniza-los-pagos-17074?lang=es), [Infobae, Transferencias 3.0](https://www.infobae.com/economia/2025/11/02/dinero-digital-y-transformacion-financiera-en-argentina-innovacion-seguridad-e-inclusion/)
- Paraguai, inadimplência — [Hoy, Lei 5738/16](https://www.hoy.com.py/nacionales/2024/11/07/mec-advierte-a-colegios-no-pueden-negar-derecho-a-examen-por-mora-en-cuotas), [ABC, MEC e cuotas](https://www.abc.com.py/nacionales/mec-alumnos-deben-rendir-pese-a-mora-1645227.html), [Última Hora, ajuste por inflação](https://www.ultimahora.com/colegios-privados-podrian-ajustar-sus-cuotas-este-ano-y-les-preocupa-el-alto-nivel-de-morosidad)
- Paraguai, fiscal — [DNIT, novos faturadores](https://www.dnit.gov.py/web/portal-institucional/w/dnit-designa-nuevos-facturadores-electr%C3%B3nicos), [YoFacturo, guia do SIFEN](https://yo-facturo.com/py/), [Shared Services Link, calendário até 2027](https://www.sharedserviceslink.com/news/paraguay-extends-rollout-through-2027)
- Paraguai, dados e pagamentos — [Ferrere, Lei 7593](https://ferrere.com/es/novedades/paraguay-adopta-su-ley-de-proteccion-de-datos-personales/), [IAPP, transição de dois anos](https://iapp.org/news/a/paraguay-da-un-paso-hacia-un-marco-moderno-de-protecci-n-de-la-privacidad), [La Nación, SPI](https://www.lanacion.com.py/tapa-lnpm/2025/11/28/ln-pm-edicion-del-28-de-noviembre/)
- De conhecimento geral, sem consulta nesta data: guarani sem subunidade (ISO 4217), Leis 24.240 e 25.326 da Argentina, meses típicos do ano letivo.
