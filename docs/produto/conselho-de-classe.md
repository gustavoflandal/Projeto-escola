# Conselho de classe — módulo de deliberação colegiada

> **Situação:** necessidade levantada pelo responsável em 2026-12-05. Substitui, em escopo, o registro simples previsto na [D-96](decisoes-pendentes.md#d-96--aprovação-pelo-conselho-de-classe-) e no [M9, 3.12b](../arquitetura/marcos/m9-avaliacao-por-prova.md#312b-aprovação-pelo-conselho-de-classe-m9c-d-96).
>
> Derivado de: descrição do responsável ("cada componente do conselho abre a sua tela e registra o seu julgamento quanto à aprovação ou não; número ímpar de julgadores; a tela permite consultar a vida escolar do aluno"); [D-96](decisoes-pendentes.md); [relatório de inclusão](inclusao-e-relatorio-de-retencao.md); [BC-01 Ocorrências](../projeto-plataforma/02-especificacao/especificacao-funcionalidades-complementares.md) (M14).
>
> Identificadores locais: `RF-CON-nn`, `RN-CON-nn`, `CT-CON-nn`, `CC-nn`. Fora daqui, prefixe com `Con:`.

## 1. O que muda em relação ao que está desenhado

A D-96 previa **uma linha gravada**: aluno × disciplina, situação `aprovado_conselho`, justificativa, sem mudar nota. O que o responsável descreveu é **um processo**: sessão, membros, pauta, julgamento individual de cada componente, apuração por maioria e ata.

**A decisão continua sendo o que o cálculo lê.** `decisao_conselho` permanece exatamente como está no M9c — ela deixa de ser digitada à mão e passa a ser **produzida pela apuração do voto**. `CalcResultado` não muda, e o passo 4c da linha anual continua igual.

| Camada | Antes (D-96) | Agora |
| --- | --- | --- |
| Quem decide | Uma pessoa registrando | O colegiado, por voto |
| O que se guarda | A decisão | A sessão, os membros, os votos, a apuração, a ata **e** a decisão |
| Onde entra no cálculo | `decisao_conselho` → passo 4c | **Igual**, sem alteração |

**Consequência de planejamento:** isto não cabe na tarefa T24 do M9. Proposta: o **M9c entrega `decisao_conselho`** como está (para o cálculo ter o gancho), e o módulo de conselho vem num marco próprio, produzindo essa mesma tabela. Assim o M9c não atrasa.

## 2. O ponto do número ímpar

> "O sistema deve exigir sempre um número ímpar de julgadores para que não haja empate."

A intenção está certa, e **número ímpar de membros não garante ausência de empate**. Três buracos:

| Buraco | Exemplo |
| --- | --- |
| **Abstenção** | Cinco membros, um se abstém: quatro votos efetivos, 2 × 2 |
| **Ausência** | Cinco designados, um falta à sessão |
| **Impedimento** | Cinco membros, mas numa aluna específica a professora é a mãe: quatro julgam aquele caso |

O terceiro é o mais traiçoeiro, porque a paridade quebra **em um aluno só**, não na sessão.

E há um quarto, que vem da forma como a composição é montada (seção 2.1): ela é **derivada**, não escolhida. O número de aptos é o que o cadastro produzir — e pode sair par sem que ninguém tenha decidido isso.

**Regra proposta (`RN-CON-03`):** a verificação de paridade acontece **por aluno em pauta**, no momento de abrir o julgamento daquele aluno, e não na criação da sessão. E três travas juntas:

1. **Ímpar de membros aptos** para aquele aluno — descontados os impedidos;
2. **Voto obrigatório**: a apuração só fecha com todos os aptos tendo votado. Não existe abstenção;
3. **Resolução pelo presidente** quando a contagem sai par: ou convoca outro habilitado, ou declara um impedimento com motivo. O sistema **mostra o número e bloqueia**; quem resolve é a pessoa, com o ato registrado na ata.

Com as três, o empate é aritmeticamente impossível. Se a escola quiser permitir abstenção, a alternativa é o **voto de qualidade do presidente** — configurável, desligado por padrão (`CC-04`).

### 2.1 De onde vêm os membros

Determinação do responsável em 2026-12-05: **a habilitação ao conselho é atribuída no módulo de gestão de usuários, e o professor do aluno já entra automaticamente.** Logo, a composição tem duas fontes e nenhuma delas é digitada na sessão:

| Fonte | Quem entra | Quando |
| --- | --- | --- |
| **Automática** | Os professores com vínculo na turma do aluno — o regente, nas turmas unidocentes; os professores de cada disciplina, nas turmas por disciplina ([ADR-0014](../arquitetura/adr/0014-organizacao-da-turma.md)) | Ao abrir a sessão, pelo vínculo vigente |
| **Atribuída** | Usuários com a habilitação de conselho concedida na gestão de usuários — direção, coordenação, orientação e quem mais a escola designar | Ao abrir a sessão, pela habilitação vigente |

Três consequências que o desenho precisa tratar:

- **Ninguém conta duas vezes.** Um coordenador habilitado que também leciona a disciplina em questão é **um** membro.
- **A parte automática é sempre o professor daquela disciplina** (`RN-CON-14`): um, pelo vínculo vigente. Quem leciona outra disciplina para o mesmo aluno não vota naquele item.
- **A composição congela na abertura.** Mudança de vínculo ou de habilitação depois disso não altera a sessão em curso; se alterar algo, é por ato do presidente, registrado.

### 2.2 A conta que decide quantos habilitados a escola precisa

Decidido em 2026-12-05 (`CC-01b`): **votam apenas os professores da disciplina cuja pontuação não foi atingida.** Como esse professor é um só, a aritmética fica simples e tem uma consequência que precisa ser dita à escola antes de ela distribuir habilitações:

> **1 professor + habilitados = total.** Para o total ser ímpar, o número de habilitados **tem de ser par.**

| Habilitados | Aptos por item | Situação |
| --- | --- | --- |
| 2 (direção + coordenação) | 3 | ✅ ímpar |
| 3 (direção + coordenação + orientação) | **4** | ❌ par — todo julgamento ficaria bloqueado |
| 4 | 5 | ✅ ímpar |

É contraintuitivo: **conceder uma habilitação a mais pode travar o conselho inteiro.** Por isso a tela de gestão de usuários deve mostrar a conta no momento da atribuição (`RF-CON-02d`), e não deixar a escola descobrir isso na véspera da reunião.

## 3. Como funciona

```
Sessão (turma × ano letivo × data)
 ├── Membros: presidente (direção) + coordenação + professores da turma  → ímpar
 ├── Pauta: alunos que chegaram ao conselho (reprovados por nota após o exame)
 │     └── Por aluno × disciplina: dossiê → fatores → voto selado → apuração → justificativa da minoria → decisão
 └── Encerramento: ata gerada, imutável; decisões gravadas em decisao_conselho
```

**O voto fica selado até todos votarem.** Nenhum membro vê o voto dos outros antes de registrar o seu. Aberta a apuração, todos os votos ficam visíveis na ata, com autoria. É o mesmo princípio do rascunho e da devolutiva da observação de aula: opinião formada antes de ver a do chefe (`RN-CON-05`).

## 4. Requisitos funcionais

### 4.1 Sessão e membros — `SES`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RF-CON-01` | Abrir sessão de conselho por turma × ano letivo (ou período, se a escola fizer conselho bimestral), com data, local e presidente | 1 |
| `RF-CON-02` | **Montar a composição sozinho** na abertura da sessão, das duas fontes da [seção 2.1](#21-de-onde-vêm-os-membros): professores com vínculo na turma (automático) e usuários com a habilitação de conselho (atribuída). Sem duplicar quem se encaixa nas duas | 1 |
| `RF-CON-02b` | **Atribuir e revogar a habilitação de conselho** na gestão de usuários, com autoria, data e auditoria. É a única porta de entrada manual no colegiado | 1 |
| `RF-CON-02c` | Mostrar a composição derivada ao presidente, com a origem de cada membro e a contagem, **antes** de abrir a pauta | 1 |
| `RF-CON-02d` | Na gestão de usuários, mostrar ao atribuir ou revogar a habilitação **quantos aptos por item** aquilo produz, avisando quando o número ficar par ([seção 2.2](#22-a-conta-que-decide-quantos-habilitados-a-escola-precisa)) | 1 |
| `RF-CON-03` | **Recusar abrir o julgamento de um aluno sem número ímpar de membros aptos** para aquele aluno, dizendo quantos são e quem está impedido | 1 |
| `RF-CON-04` | Registrar impedimento de um membro em um aluno, com motivo | 1 |
| `RF-CON-05` | Resolver contagem par: **convocar** outro habilitado para a sessão ou **declarar impedimento**, sempre com motivo registrado e visível na ata | 1 |
| `RF-CON-05b` | Substituir membro ausente antes da abertura da pauta, mantendo o registro de quem foi substituído | 1 |
| `RF-CON-06` | Montar a pauta automaticamente: **um item por aluno × disciplina** reprovada por nota depois do exame. Um aluno reprovado em três disciplinas gera três itens, que podem terminar diferente | 1 |
| `RF-CON-07` | Acrescentar ou retirar aluno da pauta à mão, com motivo | 2 |

### 4.2 Dossiê do aluno — `DOS`

A tela que cada membro abre. **Tudo gerado, nada digitado.**

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RF-CON-10` | **Objetivos do ano**: todos, por disciplina e período, com `A`/`NA`/`NAV`, totais e percentual | 1 |
| `RF-CON-11` | **Notas e médias**: por período e a final de cada disciplina, com a nota do exame quando houver | 1 |
| `RF-CON-12` | **Frequência**: total do ano e por disciplina, com o mínimo da rede em destaque | 1 |
| `RF-CON-13` | **Resultado calculado antes do conselho**, disciplina a disciplina, deixando claro o que está em jogo | 1 |
| `RF-CON-14` | **Evolução ao longo dos períodos**, para mostrar esforço e recuperação — o gráfico que o painel pedagógico já tem | 1 |
| `RF-CON-15` | **Informes descritivos** dos professores (M9c, 3.12), quando existirem | 2 |
| `RF-CON-16` | **Adaptações** aplicadas ao aluno, quando houver registro de inclusão — **apenas o bloco de adaptações**, nunca diagnóstico nem acompanhamento ([`RN-INC-03`](inclusao-e-relatorio-de-retencao.md#rn-inc-03--diagnóstico-não-circula)) | 1 |
| `RF-CON-17` | **Ocorrências** de comportamento, quando o bloco BC-01 (M14) existir. Até lá, o campo de observação dos professores faz as vezes | 2 |
| `RF-CON-18` | **Comparação discreta com a turma**: onde o aluno está em relação à mediana, sem expor nome de colega | 2 |
| `RF-CON-19` | Histórico de conselhos anteriores do mesmo aluno | 3 |

### 4.3 Julgamento — `JUL`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RF-CON-20` | Cada membro registra **seu** voto: `aprovar` ou `manter o resultado` | 1 |
| `RF-CON-21` | Antes do voto, marcar os **fatores considerados**, de catálogo configurável: disciplina, participação, frequência, esforço, evolução, situação específica — com observação opcional | 1 |
| `RF-CON-22` | **Depois** da apuração, exigir justificativa de quem votou com a minoria, e **não encerrar o item** enquanto faltar alguma (`RN-CON-15`) | 1 |
| `RF-CON-23` | Voto selado: nenhum membro vê o voto alheio antes de votar | 1 |
| `RF-CON-24` | Alterar o próprio voto **enquanto a apuração não abrir**, com o histórico guardado | 1 |
| `RF-CON-25` | Apurar por maioria simples e gravar a decisão; exibir o placar e os votos com autoria | 1 |
| `RF-CON-26` | A aprovação vale **para a disciplina do item**, e só. Nada de aplicar a decisão de uma disciplina em outra (`RN-CON-14`) | 1 |
| `RF-CON-26b` | Percorrer os itens de um mesmo aluno numa sequência só, abrindo o dossiê uma vez, para que o colegiado não reabra o histórico a cada disciplina | 2 |
| `RF-CON-27` | Gerar a **ata** da sessão, imutável, em PDF, com membros, pauta, placares, votos e justificativas | 1 |
| `RF-CON-28` | Reabrir uma sessão encerrada **só** com motivo registrado e nova deliberação; a ata anterior é preservada | 2 |

## 5. Regras de negócio

### RN-CON-01 · O voto não muda nota
A deliberação produz `decisao_conselho` e nada mais. Nota, média, frequência e nota de exame permanecem como foram calculadas, e o boletim mostra as duas coisas: "5,2 · exame 5,5 · aprovado pelo conselho de classe".

### RN-CON-02 · O conselho não corrige frequência
**Confirmada pelo responsável em 2026-12-05 (`CC-03` 🟢).** Aluno reprovado por frequência **não entra na pauta por esse motivo**, e a aprovação pelo conselho não o resolve. A frequência mínima é objetiva e tem natureza legal diferente. Se alguma rede permitir o contrário, é configuração explícita, desligada por padrão.

### RN-CON-03 · Paridade por aluno, não por sessão
A verificação de número ímpar acontece ao abrir o julgamento de **cada aluno**, sobre os membros aptos àquele aluno, descontados os impedidos (seção 2).

### RN-CON-04 · Voto obrigatório, sem abstenção
A apuração de um aluno só abre com todos os membros aptos tendo votado. Membro ausente é substituído antes, não contornado depois.

### RN-CON-05 · Voto selado até a apuração
**Confirmada pelo responsável em 2026-12-05.** Ninguém vê o voto de ninguém antes de votar. Aberta a apuração, tudo fica visível e registrado na ata, com autoria — deliberação de colegiado não é anônima.

### RN-CON-06 · Voto é somente inserção
Enquanto a apuração não abre, alterar o próprio voto grava um registro novo e mantém o anterior no histórico. Depois da apuração, nada muda sem reabrir a sessão com motivo.

### RN-CON-07 · O dossiê é derivado
Nada no dossiê é digitado dentro do conselho. Tudo vem dos serviços que já existem — `apuracao`, `calculo`, `quadro`, `boletim`, `analise` —, com o congelado nos períodos fechados.

### RN-CON-08 · O dossiê não expõe diagnóstico
`RF-CON-16`: adaptações sim, condição e acompanhamento não. Um membro que já tenha acesso a esses blocos por outro papel continua tendo — pelo lugar próprio, não por aqui.

### RN-CON-09 · Abrir o dossiê é leitura auditada
É a tela que mais agrega dado de um menor em um lugar só. Cada abertura vai para a cadeia `acesso`; a apuração, a ata e a reabertura vão para o **mínimo obrigatório** da cadeia `permanente`.

### RN-CON-10 · O dossiê é da sessão
Um membro vê o dossiê **dos alunos da pauta da sessão em que é membro**, e só. Encerrada a sessão, o acesso fica em leitura, pelo prazo configurado.

### RN-CON-11 · Nada fixo no código
Composição do colegiado, catálogo de fatores, maioria exigida, conselho por período ou anual, voto de qualidade, alcance da aprovação nas disciplinas — tudo configuração, por escola e por país ([ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md)).

### RN-CON-15 · A minoria justifica, depois da apuração
**Decidida pelo responsável em 2026-12-05 (`CC-05` 🟢).** Quem vota com a minoria justifica por escrito, e o item não encerra sem isso.

O **momento** é parte da regra, não detalhe de tela: como o voto é selado (`RN-CON-05`), ninguém sabe se divergiu enquanto vota. A sequência é:

1. cada membro marca os **fatores** e vota — a justificativa escrita é opcional aqui;
2. a apuração abre e revela os votos;
3. o sistema identifica quem ficou na minoria e **pede a justificativa a essas pessoas**;
4. o item só encerra com todas entregues, e elas entram na ata ao lado do voto.

Unanimidade não gera pedido nenhum. Como o colegiado está reunido, isso custa segundos — e é o que dá valor à ata: um voto vencido com razão escrita é o que protege a escola se a família questionar.

### RN-CON-14 · O eleitorado é da disciplina
**Decidido pelo responsável em 2026-12-05 (`CC-01b` 🟢).** Cada item da pauta é **aluno × disciplina** reprovada por nota. Votam o professor **daquela** disciplina, pelo **vínculo vigente** — a mesma regra que o M8 já usa para a justificativa do ajuste de nota: vale quem leciona hoje, não quem lançou —, mais os habilitados. Professor de outra disciplina não vota naquele item, ainda que ensine o mesmo aluno.

Isto resolve a terceira lacuna apontada no [documento de inclusão](inclusao-e-relatorio-de-retencao.md#11-as-três-lacunas-do-conselho-de-classe): o alcance é **por disciplina**, exatamente a forma que a `decisao_conselho` do M9c já tem (`turma_disciplina_id + aluno_id`). Nada muda na tabela nem no passo 4c do cálculo.

### RN-CON-12 · A composição é derivada, não digitada
Os membros vêm do vínculo com a turma e da habilitação concedida na gestão de usuários ([seção 2.1](#21-de-onde-vêm-os-membros)). Não existe tela de "montar o conselho" escolhendo nomes: existe tela de **conferir** o que o cadastro produziu, convocar um habilitado a mais e declarar impedimento. Quem muda o colegiado estruturalmente faz isso na gestão de usuários, com auditoria — não dentro da sessão.

### RN-CON-13 · Impedimento é registrado, não presumido
O sistema não adivinha parentesco. O impedimento é declarado por quem preside, com motivo, e aparece na ata.

## 6. Modelo de dados proposto

| Tabela | Campos | Chave única |
| --- | --- | --- |
| `conselho_sessao` | `id`, `turma_id`, `ano_letivo_id`, `periodo_id` (nulo = anual), `data`, `local`, `presidente_id`, `situacao` (`aberta`, `em_deliberacao`, `encerrada`, `reaberta`), `motivo_reabertura`, autor e data de cada passo | `turma_id + ano_letivo_id + periodo_id` entre não encerradas |
| `atribuicao_usuario` **(gestão de usuários)** | `id`, `usuario_id`, `atribuicao` (`conselho_de_classe`, e as que vierem), `concedida_por`, `concedida_em`, `revogada_por` (nulo), `revogada_em` (nulo) | `usuario_id + atribuicao` entre vigentes |
| `conselho_membro` | `id`, `sessao_id`, `usuario_id`, `origem` (`vinculo_turma`, `habilitacao`, `convocado`), `papel` (`presidente`, `coordenacao`, `professor`, `orientacao`, `outro`), `substitui_id` (nulo), `ativo` | `sessao_id + usuario_id` entre ativos — **garante que ninguém conte duas vezes** |
| `conselho_pauta` | `id`, `sessao_id`, `aluno_id`, **`turma_disciplina_id`**, `origem` (`automatica`, `manual`), `motivo` (nulo), `situacao` (`pendente`, `em_julgamento`, `apurada`), `aptos` (inteiro ímpar, gravado na abertura) | `sessao_id + aluno_id + turma_disciplina_id` |
| `conselho_impedimento` | `id`, `pauta_id`, `membro_id`, `motivo`, `registrado_por`, `registrado_em` | `pauta_id + membro_id` |
| `conselho_voto` | `id`, `pauta_id`, `membro_id`, `voto` (`aprovar`, `manter`), `fatores` (`jsonb`), `observacao` (500), `justificativa_divergencia` (500; nulo até a apuração, **obrigatória** para a minoria antes do encerramento), `registrado_em`, `substituido_por` (nulo) | Um vigente por `pauta_id + membro_id`; **somente inserção** |
| `conselho_apuracao` | `id`, `pauta_id`, `votos_aprovar`, `votos_manter`, `resultado` (`aprovado_conselho`, `mantido`), `apurado_por`, `apurado_em` | `pauta_id` — uma apuração por aluno × disciplina |
| `conselho_ata` | `id`, `sessao_id`, `conteudo` (`jsonb`, congelado), `pdf_anexo_id`, `gerada_em` | `sessao_id` + versão |
| `fator_conselho` | `id`, `nome`, `ordem`, `ativo` | `lower(nome)` entre ativos |

**`decisao_conselho` (M9c) não muda.** Cada apuração grava **uma** linha, da disciplina daquele item, com a justificativa derivada do placar e da ata. É o único ponto de contato com o cálculo.

Restrições que o banco garante: voto somente inserção (gatilho); `CHECK (votos_aprovar + votos_manter = aptos)` na apuração; apuração única por pauta; `aptos` ímpar gravado na abertura do julgamento.

## 7. Telas

| Tela | Quem | Conteúdo |
| --- | --- | --- |
| **Sessões** | Coordenação, direção | Lista, abertura, membros, situação |
| **Composição** | Presidente | Membros, papéis, substituições, contagem com aviso de paridade |
| **Pauta** | Membros | Alunos, situação de cada um, o que falta votar |
| **Dossiê do aluno** | Membros da sessão | Seção 4.2 inteira, em uma tela de leitura, sem navegação para fora |
| **Meu voto** | Cada membro | Fatores, voto, observação — sem ver voto alheio |
| **Apuração** | Presidente | Placar, votos com autoria, escolha das disciplinas, gravação da decisão |
| **Ata** | Membros, direção | PDF imutável |
| **Configuração** | Administração | Fatores, maioria, voto de qualidade, conselho por período, alcance nas disciplinas |

O dossiê é a tela mais importante do módulo: é onde a decisão se forma. Vale a pena fazê-la **para ser lida numa reunião, em projetor**, com tipografia grande e o essencial acima da dobra.

## 8. Casos de teste

| ID | Caso | Esperado |
| --- | --- | --- |
| `CT-CON-01` | Abrir julgamento com 4 membros aptos | Recusado, com a contagem e quem está impedido |
| `CT-CON-02` | 5 membros, 1 impedido naquele aluno | Recusado para aquele aluno; os demais seguem normalmente |
| `CT-CON-03` | 5 aptos, 4 votaram | Apuração não abre |
| `CT-CON-04` | Membro tenta ver voto alheio antes da apuração | Não vem na resposta da API, nem escondido na tela |
| `CT-CON-05` | Membro muda o voto antes da apuração | Aceito; o anterior fica no histórico |
| `CT-CON-06` | Membro muda o voto depois da apuração | Recusado |
| `CT-CON-07` | Apuração 3 × 2 por aprovar | `decisao_conselho` gravada nas disciplinas escolhidas; **nenhuma nota muda** |
| `CT-CON-08` | Aluno reprovado por frequência | Não entra na pauta por esse motivo; se entrar por outro, a aprovação não corrige a frequência |
| `CT-CON-09` | Membro abre o dossiê | Registro na cadeia `acesso` |
| `CT-CON-10` | Não-membro abre o dossiê | **404** |
| `CT-CON-11` | Membro abre o dossiê de aluno fora da pauta | **404** |
| `CT-CON-12` | Dossiê de aluno com registro de inclusão | Adaptações presentes; diagnóstico e acompanhamento ausentes da resposta |
| `CT-CON-13` | Ata gerada | Imutável; alterar a sessão exige reabertura com motivo |
| `CT-CON-14` | Reabrir sessão encerrada | Ata anterior preservada; nova deliberação registrada |
| `CT-CON-15` | Substituição de membro ausente | Paridade mantida; a ata mostra quem substituiu quem |
| `CT-CON-18` | Coordenadora habilitada que também leciona na turma | Entra **uma vez**, com as duas origens visíveis |
| `CT-CON-19` | 3 habilitados + 1 professor da disciplina | 4 aptos: julgamento bloqueado, com a conta na tela |
| `CT-CON-22` | Aluno reprovado em 3 disciplinas | 3 itens de pauta, com eleitorados diferentes; podem terminar diferente entre si |
| `CT-CON-23` | Professor de Português vota em item de Matemática | Recusado; não é apto naquele item |
| `CT-CON-24` | Professor substituído durante o ano | Vota quem tem o vínculo vigente, não quem lançou as notas |
| `CT-CON-25` | Atribuir habilitação que torna a conta par | A gestão de usuários avisa antes de concluir |
| `CT-CON-20` | Revogar a habilitação de um membro com a sessão aberta | A sessão em curso não muda; a próxima, sim |
| `CT-CON-21` | Atribuir habilitação na gestão de usuários | Registro em auditoria, com autor e data |
| `CT-CON-16` | Apuração 2 × 1 | O voto vencido é identificado e a justificativa é pedida **depois** da apuração; o item não encerra sem ela |
| `CT-CON-26` | Apuração 3 × 0 | Nenhuma justificativa é pedida; o item encerra direto |
| `CT-CON-27` | Encerrar item com justificativa de minoria pendente | Recusado, nomeando quem falta |
| `CT-CON-17` | Apuração com soma de votos diferente de `aptos` | Recusada pelo banco |

## 9. Decisões a confirmar

Decididas em 2026-12-05 pelo responsável: **`CC-01b`** (vota só o professor da disciplina), **`CC-03`** (o conselho não corrige frequência), **`CC-05`** (a minoria justifica) e o **voto selado** da `RN-CON-05`. A `CC-06` ficou prejudicada. As demais seguem abertas.

| ID | Pergunta | Recomendação |
| --- | --- | --- |
| `CC-01` | Quem recebe a habilitação de conselho na escola-piloto, e quantos são? | Direção, coordenação e orientação; os professores entram pelo vínculo, sem habilitação |
| `CC-01b` 🟢 | Numa turma por disciplina, **todos** os professores votam, ou só os da disciplina em questão? | **Decidido em 2026-12-05: só o professor da disciplina cuja pontuação não foi atingida.** Vira a `RN-CON-14`; o item da pauta passa a ser aluno × disciplina |
| `CC-01c` | Quando a contagem sai par, o presidente convoca ou declara impedimento? Há preferência? | Deixar as duas, com o ato registrado na ata |
| `CC-02` | O conselho é anual ou acontece a cada período? | Suportar os dois; padrão anual |
| `CC-03` 🟢 | O conselho pode aprovar aluno reprovado por frequência? | **Decidido em 2026-12-05: não.** Vira garantia da `RN-CON-02`, com a exceção por configuração desligada por padrão |
| `CC-04` | Se a escola quiser permitir abstenção, vale voto de qualidade do presidente? | Configurável, desligado |
| `CC-05` 🟢 | Voto divergente da maioria exige justificativa? | **Decidido em 2026-12-05: sim**, pedida após a apuração, com o item travado até ser entregue (`RN-CON-15`) |
| `CC-06` ⚪ | A aprovação se aplica a todas as disciplinas reprovadas ou às escolhidas? | **Prejudicada pela `CC-01b`:** há um julgamento por disciplina, logo a decisão vale só para a disciplina do item |
| `CC-07` | Membro externo sem conta no sistema (representante de pais, por exemplo) pode votar? | Na primeira entrega, não: todo membro é usuário, porque o voto precisa de autoria |
| `CC-08` | A família pode pedir a ata? O que se entrega? | Definir com a direção; a ata tem voto nominal |
| `CC-09` | Por quanto tempo guardar atas e votos? | Guarda de documento escolar; confirmar com a secretaria |
| `CC-10` | O conselho delibera sobre aluno com relatório de inclusão, ou o relatório substitui o conselho? | Os dois caminhos coexistem; o dossiê mostra que há relatório, e a ata o referencia |

## 10. Marco proposto

**M25 — Conselho de classe** *(número a conferir)*.

| Item | Valor |
| --- | --- |
| Depende de | **M9b** (exame, de onde sai a pauta) e **M9c** (`decisao_conselho`, que este módulo passa a produzir) |
| Relação com o M9c | O M9c entrega a tabela e o passo 4c do cálculo. **Não espere este módulo para fechar o M9c** |
| Esforço | 3 a 4 semanas; o dossiê é metade |
| Revisão obrigatória | `seguranca-lgpd` (dossiê e auditoria) e `guardiao-calculo` (a garantia de que nenhum voto toca nota) |
| Corte mínimo | Sessão, membros com paridade, pauta automática, dossiê, voto selado, apuração e ata |
| Não entra | Qualquer alteração em nota, média, frequência ou resultado calculado |

## 11. O que fazer agora

1. Responder as `CC-` ainda abertas. A mais urgente passou a ser a **`CC-01`**: quantos habilitados a escola terá, porque esse número precisa ser **par** ([seção 2.2](#22-a-conta-que-decide-quantos-habilitados-a-escola-precisa)).
2. Manter o M9c como está: `decisao_conselho` e o passo 4c, sem esperar este módulo.
3. Levar à **T24 do M9** apenas a terceira lacuna da [seção 1.1 do documento de inclusão](inclusao-e-relatorio-de-retencao.md#11-as-três-lacunas-do-conselho-de-classe) — o alcance por aluno ou por disciplina —, porque ela muda a forma da tabela. As outras duas (fatores e sessão) estão resolvidas aqui.
4. Pedir a revisão do `seguranca-lgpd` sobre o dossiê antes do contrato do marco.
