---
name: perfil-regional
description: Regras para todo código que toque escala de notas, conversão, períodos (antigo bimestre), média final, aprovação, recuperação e exame, frequência mínima, modalidade (objetivos, prova, mista), documento do aluno ou nome da série - itens que vêm do perfil de avaliação do ano letivo (ADR-0017). Lista o que nunca pode ficar fixo no código, quando o perfil trava, como versionar no fechamento e como testar com os modelos Brasil, Paraguai e Argentina.
---

# Perfil regional de avaliação

Fonte: [ADR-0017](../../../docs/arquitetura/adr/0017-perfil-regional-de-avaliacao.md), que estende a [ADR-0009](../../../docs/arquitetura/adr/0009-criterios-de-calculo-configuraveis.md). Decisões: D-39 e D-40. O modelo de dados e a API detalhados ficam nos contratos do **M7** (períodos) e do **M8** (perfil). Se eles divergirem desta skill, o contrato vale e esta skill deve ser corrigida.

## O perfil

Cada **ano letivo** tem um perfil, copiado de um modelo (Brasil, Paraguai, Argentina) e ajustado pelo administrador.

| Grupo | Itens | Tipo |
| --- | --- | --- |
| Escala | mínima, máxima, casas decimais | estrutural |
| Conversão | `proporcional` (`mín + % × (máx − mín)`) ou `tabela` de faixas de percentual em nota | estrutural |
| Períodos | quantidade (2 a 6), nome (singular e plural, no idioma da escola), peso de cada um | estrutural |
| Modalidades | permitidas (`objetivos`, `notas`, `mista`) e a modalidade padrão, tipos de instrumento (lista fixa até o M11) | estrutural (retirar uma permitida em uso: `MODALIDADE_EM_USO`; trava com o primeiro lançamento, inclusive nota, ausência ou dispensa) |
| Pesos padrão da mista | `mista_peso_objetivos` e `mista_peso_notas` do perfil (modelo Brasil 0,5/0,5); cada período pode ter os seus em `modalidade_periodo` | política (M9a, ADR-0020) |
| Média final | `simples` ou `ponderada` (pesos dos períodos); "último período" saiu (D-59) | estrutural |
| Aprovação | nota de aprovação, frequência mínima (aplicada à frequência **total** do aluno, D-75 A, M8b) | política |
| Unidade da falta | **aula** para todos os perfis até o M11; contagem por dia e limite por número de faltas (L8, Argentina) são item a decidir no M11 | a decidir (M11) |
| Frequência | se a falta justificada conta (`falta_justificada_conta`) | estrutural (6.2 do contrato do M8): trava com o perfil e é igual em todo o ano |
| Critérios da ADR-0009 | `criterio_denominador`, `criterio_media_anual` | política |
| Recuperação | `nenhuma`, `substitutiva`, `paralela`, `exame_final` (oportunidades) | política |
| Cadastro | tipo de documento do aluno (CPF, CI, DNI) e validação; nome da série | política |
| Idioma | `pt-BR` ou `es`; local de formato (`pt-BR`, `es-PY`, `es-AR`) | política |

## Nunca fixo no código

Procure no diff. Cada ocorrência abaixo, fora do pacote `calculo` recebendo o perfil ou fora dos dados do modelo, é defeito:

| Padrão | Por quê |
| --- | --- |
| `10`, `dez`, `* 10`, `/ 10` aplicados a nota | a escala vem do perfil |
| `6.0`, `6,0`, `75`, `0.75` como mínimo | a aprovação e a frequência vêm do perfil |
| `4` bimestres, `[4]`, `1..4`, `BETWEEN 1 AND 4`, `numero <= 4` | a quantidade de períodos vem do perfil |
| "bimestre", "trimestre", "série" escritos em tela, e-mail ou boletim | o nome vem do perfil |
| `numeric(4,1)` com `CHECK (... BETWEEN 0 AND 10)` em nota | a escala e as casas vêm do perfil; o banco confere com o perfil no serviço |
| um `if pais == ...` ou `if modelo == ...` decidindo regra | o comportamento sai das opções do perfil, nunca do nome do país |
| `StringFixed(1)`, `Round(1)`, `"%.1f"` ou `toFixed(1)` em nota | as casas vêm do perfil (`escala.casasDecimais`); no React, o texto decimal da API só troca o separador e completa zeros |
| `if nota >= 6`, cor ou marca "abaixo" por nota fixa, linha de referência em 6,0 | a nota de aprovação vem do perfil (`escala.notaMinima`) |
| `modo == "limitado"`, limite de ajuste ou intervalo calculados na tela | o intervalo vem de `IntervaloDoAjuste` (campo `podeAjustar` da API) |
| `min(4, n)`, `periodos.length === 4` ou o tamanho da evolução como quantidade de períodos | a quantidade vem de `periodo` (do ano letivo), nunca do tamanho de uma lista de dados |
| máscara ou validação de CPF fixa | o tipo de documento vem do perfil |
| `modalidade == "objetivos"` fixa, ou modalidade lida de `turma_disciplina` | a modalidade é de cada período (`modalidade_periodo`, com o padrão do perfil: `ModalidadeEfetiva`); a coluna saiu na `000019` |
| pesos `0.5`/`0.5` da mista fixos | vêm do perfil ou do período |

Exceção conhecida (M9a): as casas de apresentação que não são da nota do perfil têm **constantes nomeadas** no `calculo` (`CasasNotaLancada` = 2, `CasasMediaInstrumento` = 1, `CasasPercentualExibido` = 1). Não as troque por número solto nem por `StringFixed` fora do pacote.

Depois do M7, "bimestre" não existe mais em código nem em banco, só **período** (`periodo`, `periodoId`).

## O cálculo (pacote `calculo`, único lugar)

```
etapa 1: percentual exato em [0,1]
  objetivos → atingidos ÷ denominador(ADR-0009)        (nulo se nenhum avaliado)
  notas     → Σ(nota_i ÷ max_i × p_i) ÷ Σ p_i           (instrumentos com nota lançada; RN-11)
  mista     → combinação pelos pesos da mista; parcela nula fica fora (RN-12)
etapa 2: nota na escala do perfil
  proporcional → mín + % × (máx − mín)
  tabela       → faixa que contém o %, com limites inclusivos definidos no contrato M8
arredondamento: casas do perfil, meia unidade para cima, decimal exato (regra 4), só na saída ou no congelamento
média final: simples | ponderada, sobre os períodos com nota; período sem nota fica de fora, nunca é zero
```

- O pacote recebe o perfil como valor (struct) e não lê o banco.
- A cobertura do pacote continua em 100%, e cada opção do perfil é testada.

## No código (M8)

- **Perfil efetivo:** `servico/perfil.Efetivo(perfilDoAno, serie)` aplica o ajuste por série da faixa que cobre a série da turma (item nulo herda do ano). Toda consulta de cálculo recebe o perfil efetivo da turma, e o período fechado, o do instantâneo do fechamento (`CodificarInstantaneo` e `DecodificarInstantaneo`).
- **Trava:** `MudancasEstruturais(antes, depois)` lista os itens estruturais alterados; o primeiro `A` ou `NA` do ano trava o perfil (`perfil_avaliacao.travado_em`), e `NAV` não trava.
- **Erros:** `PERFIL_TRAVADO`, `PERFIL_DESATUALIZADO` (409), `PERIODO_EM_USO`, `SERIE_OBRIGATORIA`, `SERIE_TRAVADA`, `AJUSTE_FORA_DA_REGRA` e os do ajuste da nota final; ver [api.md](../../../docs/arquitetura/api.md).
- **Capturas:** o banco de demonstração tem 2026 (modelo Brasil, o 4ºB, que não muda), 2027 (1 a 10 com tabela, conceito, ajuste da nota final) e 2028 (perfil livre).

## Quando o perfil muda

| Itens | Regra |
| --- | --- |
| Estruturais | Livres até a **primeira avaliação lançada no ano** (objetivo marcado ou nota de instrumento). Depois disso, o serviço recusa a alteração com 422 e uma mensagem explicando o motivo |
| De política | Editáveis, valem para os períodos **abertos** e ficam na auditoria, com valor anterior e novo |

O **fechamento do período** (RN-05) grava a versão do perfil usada. Boletim de período fechado usa a versão gravada, nunca o perfil atual.

## Testes obrigatórios

1. **Modelo Brasil = comportamento atual.** CT-01 a CT-15 e a conferência das 144 notas passam **sem alterar nenhum valor esperado**. Se for preciso mudar um esperado, o cálculo novo está errado.
2. **Cada opção do perfil** tem teste: escala 1–5, 1–10 e 1–12; casas 0 e 1; tabela de faixas com os valores exatos nas bordas; média `ponderada` (o `ultimo_periodo` saiu, D-59); exame final.
3. **Modelos Paraguai e Argentina** com os casos do `especialista-metodologia-regional`, marcados "a confirmar" até a escola responder o questionário.
4. **Travamento:** alterar item estrutural depois de uma avaliação lançada → 422. Alterar item de política → vale para o período aberto e não muda o fechado.
5. **Fechamento versionado:** mudar o perfil depois de fechar o período não altera a nota fechada.

## Quem aciona quem
- Mudou o cálculo → `guardiao-calculo`.
- Regra de país, modelo ou questionário → `especialista-metodologia-regional`.
- Texto que mostra item do perfil → skill `textos-e-idioma`.
- Migração do perfil ou dos períodos → skill `nova-migracao-sql` e `dba-postgres`.
