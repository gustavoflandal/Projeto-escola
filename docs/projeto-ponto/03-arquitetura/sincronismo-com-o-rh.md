# Sincronismo com o módulo de RH

> Determinação do responsável em 2026-12-05: "este módulo tem de estar em sincronismo com o rh."
>
> **Este documento prevalece** sobre qualquer requisito que o contradiga, nas duas pastas — [projeto-rh](../../projeto-rh/README.md) e projeto-ponto.
>
> Derivado de: [especificação do RH](../../projeto-rh/02-especificacao/especificacao-modulo-rh.md), [ADR-0028 proposta](../../projeto-rh/03-arquitetura/adr-0028-rh-modulo-do-alcance.md) e [ADR-0029 proposta](adr-0029-ponto-modulo-do-alcance.md).

## 1. O princípio: um dono por fato

Dois módulos que tratam do mesmo funcionário só ficam em sincronismo se **cada fato tiver um dono só**. Não há cópia, não há "atualizar o outro lado", não há fila de integração: é o mesmo banco, e cada tabela tem um módulo responsável. O outro lê.

| | Módulo de **RH** (pacote `pessoal`) | Módulo de **Ponto** (pacote `ponto`) |
| --- | --- | --- |
| Pergunta que responde | **Quem** trabalha aqui, com que contrato, e está presente neste período? | **Quando** cada um trabalhou, e quanto isso dá? |
| Unidade | A pessoa e o vínculo | O dia e a marcação |
| Horizonte | Ano, contrato, carreira | Dia, mês, competência |

## 2. Quem é dono de quê

### Dono: RH. O Ponto apenas lê.

| Fato | Onde vive | Por que é do RH |
| --- | --- | --- |
| Funcionário: quem é, situação, desligamento | `funcionario` | É o cadastro da pessoa |
| Cargo, tipo de vínculo, **jornada contratada**, hora-aula do contrato | `cargo`, `tipo_vinculo`, `vinculo_funcional` | É contrato, não jornada realizada |
| Lotação e percentual de carga | `lotacao`, `lotacao_funcionario` | Define alcance de chefia e de relatório |
| Habilitação por disciplina | `habilitacao` | É qualificação |
| Papéis de pessoal | `papel_pessoal` | O Ponto **usa os mesmos papéis**, sem criar outros, exceto o `ponto_totem`, que é de aparelho |
| **Atribuição de aulas publicada** | `atribuicao`, `atribuicao_item`, e a grade do Alcance | É a fonte do previsto docente |
| **Ausência, licença, afastamento** | `ausencia`, `tipo_ausencia` | É situação funcional |
| **Férias**: período aquisitivo, saldo, programação | `periodo_aquisitivo`, `ferias_programacao` | É direito, não jornada |
| **Substituição de aula** | `substituicao`, `aula_afetada` | Nasce da ausência, que é do RH |
| Documento funcional, formação, desempenho | tabelas do RH | Nada a ver com jornada |
| **Apuração do mês para a folha** e exportação | `apuracao`, `apuracao_item` | É o único caminho até a folha |

### Dono: Ponto. O RH apenas lê.

| Fato | Onde vive | Por que é do Ponto |
| --- | --- | --- |
| **Escala** semanal e turnos | `escala_ponto` | É jornada planejada, não contrato |
| **Jornada prevista** de cada dia, inclusive a derivada da grade | `jornada_prevista` | É o dia |
| **Marcação** (de qualquer coletor) | `marcacao` | É o registro |
| Aparelhos autorizados | `aparelho` | É do coletor |
| **Ajuste, abono e aprovação** | `ajuste_marcacao` | É correção de registro |
| **Jornada apurada** do dia: horas, atraso, intervalo, extra | `jornada_apurada` | É o tratamento |
| **Banco de horas** | `banco_horas_ponto` | É compensação de jornada |
| **Espelho** e sua visualização | `espelho`, `espelho_visualizacao` | É o documento do funcionário |
| Fechamento do ponto do mês | `fechamento_ponto` | É o fecho da jornada |
| Arquivos de fiscalização e integridade | `exportacao_ponto` | É do registro |
| Perfil de jornada | `perfil_jornada` | Regras de jornada |

### Fronteira em uma frase

**O RH diz quem deve estar e em que condição; o Ponto diz quando esteve e quanto deu; o RH leva isso à folha.**

## 3. O que atravessa a fronteira, e em que sentido

Nenhuma cópia de dado. Tudo abaixo é **leitura direta no mesmo banco**, por interface explícita, dentro do mesmo processo.

```mermaid
flowchart LR
  subgraph nucleo["Núcleo pedagógico"]
    G[grade horária e aula]
    C[chamada]
    CAL[calendário do ano letivo]
  end
  RH["Módulo de RH<br/>pacote pessoal"]
  PT["Módulo de Ponto<br/>pacote ponto"]
  G --> PT
  C --> PT
  CAL --> PT
  RH -- "funcionário, vínculo, jornada contratada" --> PT
  RH -- "ausência, férias, substituição" --> PT
  RH -- "atribuição publicada" --> PT
  PT -- "variáveis tratadas do mês" --> RH
  PT -- "saldo de banco de horas, em horas" --> RH
  nucleo -.->|proibido| RH
  nucleo -.->|proibido| PT
```

### 3.1 RH → Ponto

| O que o Ponto lê | Para quê | Quando |
| --- | --- | --- |
| Funcionário ativo e vínculo vigente | Saber de quem esperar marcação e qual a jornada contratada | Ao montar o previsto e ao tratar |
| Atribuição publicada e grade | Derivar a jornada prevista do docente (`RFT-DOC-01`) | Ao gerar o previsto do período |
| Ausência, licença e férias | Remover a expectativa de marcação; nada de falta nem pendência (`RNT-14`) | Ao gerar o previsto e ao reprocessar |
| Substituição | Criar jornada esperada do substituto (`RFT-DOC-04`) | No dia, ao registrar a substituição |
| Lotação e papéis | Autorização e alcance | Em toda rota |
| Desligamento | Encerrar a expectativa de marcação a partir da data | Ao desligar |

### 3.2 Ponto → RH

| O que o RH lê | Formato | Quando |
| --- | --- | --- |
| Variáveis tratadas do mês: dias trabalhados, faltas, atrasos, horas a mais, intervalos não concedidos, adicional noturno, substituições cumpridas | **Em horas, minutos e dias. Nunca em dinheiro** (`RNT-13`) | No fechamento do ponto, antes do fechamento da apuração |
| Saldo de banco de horas não compensado | Em horas | No fechamento |
| Pendências que impedem fechar a apuração | Lista | A qualquer momento |
| Jornada apurada de um funcionário, para a ficha | Resumo | Sob consulta |

### 3.3 Regras do sincronismo

| Nº | Regra |
| --- | --- |
| S1 | **Nenhuma cópia de dado entre os módulos.** Mesmo banco, leitura direta, interface explícita. Quem copia cria duas verdades |
| S2 | **Nenhum dos dois escreve na tabela do outro.** Toda escrita passa pelo serviço do dono do fato |
| S3 | **O Ponto não liga sem o RH ligado** (`CTT-25`). O contrário é permitido: RH sozinho funciona, com o subdomínio de jornada ausente |
| S4 | **A apuração do RH não fecha sem o ponto do mês fechado**, quando o módulo de ponto está ligado |
| S5 | Mudança no RH que afete o previsto (ausência, férias, atribuição, desligamento) **reprocessa** o período aberto do ponto, sem tocar em marcação (`RNT-15`) |
| S6 | O Ponto **nunca** escreve na folha, nem fala com sistema de folha: o caminho é Ponto → RH → folha, e só |
| S7 | Os dois módulos usam os **mesmos papéis** (`pessoal_*`). O único papel novo é `ponto_totem`, que é de aparelho e não de pessoa |
| S8 | Os dois têm **perfis de configuração separados**: `perfil_pessoal` (RH) e `perfil_jornada` (Ponto). Nenhum item aparece nos dois |
| S9 | Nenhum dos dois é importado por pacote pedagógico, e o Ponto não importa o pacote `pessoal` ao contrário: a dependência é só Ponto → RH |
| S10 | Desligar o módulo de ponto não apaga nada: as marcações ficam, e o RH volta a apurar à mão |

## 4. Interface entre os dois módulos

Uma interface pequena e explícita, declarada no pacote `ponto`, implementada pelo `pessoal` — para que a dependência seja visível e testável:

```
// o Ponto declara o que precisa do RH; o RH implementa
FuncionariosAtivosEm(data) []FuncionarioJornada   // id, vínculo, jornada contratada, lotação, docente?
AusenciasEm(funcionarioID, periodo) []Ausencia     // tipo, período, afeta previsto?
FeriasEm(funcionarioID, periodo) []Ferias
AtribuicaoVigenteEm(data) []ItemDeGrade            // turma, disciplina, dia, horário, docente
SubstituicoesEm(data) []Substituicao               // substituto, aula, horário
```

```
// o RH declara o que precisa do Ponto; o Ponto implementa
VariaveisDoMes(competencia) []VariavelPorFuncionario  // rubrica, valor em horas/dias
SaldoBancoDeHoras(funcionarioID, competencia) Horas
PendenciasDoMes(competencia) []Pendencia
PontoDoMesEstaFechado(competencia) bool
```

Um teste de arquitetura garante que **nenhuma outra função** atravessa a fronteira, e que o acesso nunca é por SQL direto na tabela do outro módulo.

## 5. O que muda na documentação do RH

A documentação do RH, escrita em 2026-12-05 antes deste pedido, tem um subdomínio `PON` que **agora pertence a este módulo**. Enquanto a migração abaixo não for feita, os dois documentos se sobrepõem e **a especificação do RH não deve ser implementada na parte de ponto**.

### 5.1 Requisitos a migrar

| Requisito do RH | Destino | Observação |
| --- | --- | --- |
| `RH:RFP-PON-01` escala semanal | `Ponto:RFT-ESC-01` | Sai do RH |
| `RH:RFP-PON-02` jornada do docente derivada da grade | `Ponto:RFT-ESC-03` e `Ponto:RFT-DOC-01` | Sai do RH |
| `RH:RFP-PON-03` apontamento do dia | `Ponto:RFT-COL-01` e `Ponto:RFT-TRA-02` | Sai do RH |
| `RH:RFP-PON-04` apontamento pelo próprio funcionário | `Ponto:RFT-COL-05` e `Ponto:RFT-AJU-03` | Sai do RH |
| `RH:RFP-PON-05` importar arquivo de relógio | `Ponto:RFT-IMP-01` a `05` | Sai do RH |
| `RH:RFP-PON-06` hora extra com autorização | `Ponto:RFT-TRA-06` | Sai do RH |
| `RH:RFP-PON-07` banco de horas | `Ponto:RFT-BAN-01` a `04` | Sai do RH |
| `RH:RFP-PON-08` aula não dada ligada à ausência | **Fica no RH**, renumerado no subdomínio `SUB` | É substituição, não jornada |
| `RH:RFP-PON-09` fechar o ponto do mês com espelho | `Ponto:RFT-TRA-10` e `Ponto:RFT-ESP-01` | Sai do RH |
| `RH:RFP-PON-10` calendário: dia não letivo, recesso, feriado | `Ponto:RFT-ESC-04` | Sai do RH |
| `RH:RFP-AUT-02` espelho de ponto no autoatendimento | `Ponto:RFT-ESP-01` e `Ponto:RFT-APK-12` | Sai do RH |

### 5.2 Modelo de dados a migrar

| Tabela no RH | Destino |
| --- | --- |
| `escala` | Ponto, como `escala_ponto` |
| `apontamento` | Ponto, substituída por `marcacao` + `jornada_apurada` (o apontamento diário do RH não tem a imutabilidade exigida) |
| `banco_horas` | Ponto, como `banco_horas_ponto` |

A migração `pessoal_ponto`, prevista no [modelo de dados do RH](../../projeto-rh/03-arquitetura/modelo-de-dados.md#6-migrações-previstas), **não deve ser criada**: suas tabelas nascem no módulo de ponto, com imutabilidade e cadeia de integridade.

### 5.3 Marcos e decisões a ajustar no RH

| Item do RH | Ajuste |
| --- | --- |
| Marco `MP2 · Ponto e jornada` | **Deixa de existir** no RH; vira os marcos `MT0` a `MT3` deste módulo |
| `MP3` (dependia do `MP2`) | Passa a depender do `MP1`, e o previsto/jornada vem do módulo de ponto quando ele existir |
| `MP6 · Apuração` (dependia de `MP2` e `MP3`) | Passa a depender de `MP3` e, quando o ponto estiver ligado, do fechamento do ponto (regra S4) |
| Decisão `RH:P-05` apontamento de ponto do docente | Passa a ser `Ponto:T-07`, com o escopo ampliado (hora-atividade fora da escola) |
| Decisão `RH:P-11` banco de horas | Passa a ser `Ponto:T-09` |
| Esforço do RH | Cai 2 a 3 semanas (o `MP2`), que passam para este módulo |
| Agente `especialista-pessoal` | Continua, com o `especialista-jornada` ao lado, para jornada, tratamento e conformidade |

### 5.4 Como aplicar

O prompt [00-sincronizar-com-o-rh.md](../prompts/00-sincronizar-com-o-rh.md) aplica a migração acima na pasta `docs/projeto-rh/`, numa sessão só, sem escrever código. Até que ele rode, vale este documento.

## 6. Risco de não fazer o sincronismo

| Se ficar como está | Consequência |
| --- | --- |
| Dois lugares especificando escala e apontamento | O primeiro marco implementado cria tabela duplicada, e a segunda implementação quebra a primeira |
| Apontamento do RH sem imutabilidade | Marcação alterável: perde o valor probatório, que é a razão de existir do módulo |
| Banco de horas em dois lugares | Saldos divergentes entre o espelho e a apuração — o pior defeito possível num módulo de ponto |
| Apuração sem a regra S4 | Folha fechada com ponto aberto, e correção na competência seguinte todo mês |
