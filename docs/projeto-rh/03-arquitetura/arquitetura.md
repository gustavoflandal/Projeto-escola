# Arquitetura — Módulo de RH do Alcance

> Derivado de: [visão geral da arquitetura do Alcance](../../arquitetura/visao-geral.md), [ADR-0001](../../arquitetura/adr/0001-monolito-go-react-postgres.md), [ADR-0004](../../arquitetura/adr/0004-autorizacao-por-vinculo.md), [ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md), [ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md), [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) e [ADR-0028 (proposta)](adr-0028-rh-modulo-do-alcance.md).

## 1. Onde o módulo mora

Mesmo repositório, mesmo binário, mesmo banco, mesma implantação. No código, o pacote é `pessoal`.

```
/internal/dominio/pessoal          entidades e enumerações do módulo (sem infraestrutura)
/internal/servico/pessoal          regras RNP-01..RNP-23, conflito, carga, apuração
/internal/servico/pessoal/carga    conversão hora-aula ↔ hora-relógio, hora-atividade, conflito
/internal/servico/pessoal/apuracao variáveis do mês, fechamento, exportação
/internal/repositorio/pessoal      acesso ao PostgreSQL, consultas parametrizadas
/internal/transporte/api/pessoal   handlers HTTP do módulo e do autoatendimento
/migracoes                         SQL versionado, aditivo (0000NN_pessoal_*)
/web/src/paginas/pessoal           telas da equipe
/web/src/paginas/pessoal/meu       autoatendimento
```

As dependências seguem o sentido do Alcance: transporte → serviço → repositório → domínio.

## 2. Fronteiras de dependência

```mermaid
flowchart LR
  subgraph pedagogico["Pacotes pedagógicos"]
    E[escolar] --> C[diario/chamada]
    C --> A[avaliacao]
    A --> AP[apuracao/calculo]
  end
  subgraph modulos["Módulos"]
    P[pessoal]
    F[financeiro]
    CM[comunica]
  end
  P -->|lê| E
  P -->|lê| C
  P -->|escreve atribuição| E
  F -->|lê vínculo ativo| P
  CM -->|avisa substituto| P
  pedagogico -.->|proibido| P
```

| Regra | Verificação |
| --- | --- |
| Nenhum pacote pedagógico importa `pessoal` | Teste de arquitetura varre as importações e falha (`CTP-24`) |
| Nenhum serviço pedagógico consulta o RH antes de responder | Revisão de PR e o mesmo teste |
| `pessoal` **lê** `escolar`, `diario` e a grade; **escreve** apenas a atribuição e os itens de grade | Pelo serviço `escolar`, nunca por SQL direto nas tabelas pedagógicas |
| `financeiro` lê de `pessoal` só o vínculo ativo, para o desconto de funcionário | Interface pequena e explícita, declarada em `pessoal` |
| O perfil de professor **não tem rota de RH** | Ausência de rota, não permissão negada |

## 3. O que o módulo lê do núcleo

| Tabela / serviço | Para quê |
| --- | --- |
| `usuario` | Ligar funcionário a conta de acesso (`RNP-01`); conceder papéis do módulo |
| `escola` | Ligar ou desligar o módulo; identidade nos relatórios |
| `ano_letivo`, `periodo` | Atribuição por ano, aviso de férias sobre fechamento |
| `turma`, `turma_disciplina`, `disciplina` | Atribuição, habilitação, carga |
| `grade_horaria`, `grade_horaria_item` | Conflito de horário, grade pessoal, aulas afetadas |
| `aula`, `dia_letivo` | Aulas afetadas por ausência, substituição, aula não dada |
| `chamada` | Confirmar se a aula foi efetivamente registrada |
| `anexo` | Guardar documento funcional pelo mesmo armazenamento e endpoint autenticado |
| `auditoria` e o motor ([ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md)) | Registro das ações do módulo, com o mínimo obrigatório da `RNP-19` |
| Dicionário de idioma | Todo texto visível, `pt-BR` e `es` |

## 4. O que o módulo escreve no núcleo

Só uma coisa, e por um caminho só: a **publicação da atribuição** (`RFP-ATR-09`) grava `turma_disciplina` e os itens da grade horária, chamando o serviço `escolar` dentro de uma transação única. Nenhuma outra escrita em tabela pedagógica existe.

A substituição **não escreve** chamada nem conteúdo: ela concede ao substituto a permissão de fazer isso pelas rotas pedagógicas já existentes, delimitada a uma aula (`RNP-09`).

## 5. Autorização

A autorização por vínculo do Alcance ([ADR-0004](../../arquitetura/adr/0004-autorizacao-por-vinculo.md)) ganha um **terceiro eixo**, depois de professor × turma × disciplina e de responsável × aluno ([ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md)):

```
usuario × papel do módulo × lotação × funcionário-alvo
```

| Situação | Resposta |
| --- | --- |
| Usuário sem papel do módulo em qualquer rota `/api/v1/pessoal/…` (exceto `/meu/…`) | 404 |
| Papel limitado por lotação acessando outra lotação | 404 |
| `pessoal_operador` acessando remuneração ou desempenho | 404, e o campo nem é serializado |
| Qualquer usuário acessando `/api/v1/pessoal/meu/…` | Só os próprios dados, resolvidos pela sessão, nunca por id vindo do cliente |
| Sessão da família em qualquer rota do módulo | 404 |

O papel vem da sessão, nunca do cliente. Um teste percorre o roteador e falha se uma rota do módulo não estiver classificada por papel — o mesmo recurso que a ADR-0026 adotou para separar família e equipe.

## 6. Cálculo em um lugar só

O Alcance tem a regra de que a nota é calculada em um único lugar. O módulo de RH tem quatro cálculos com a mesma exigência, todos em `servico/pessoal/carga` e `servico/pessoal/apuracao`:

| Cálculo | Entra | Sai |
| --- | --- | --- |
| Conversão de carga | Hora-aula, minutos por hora-aula, carga contratada | Carga em hora-relógio, diferença contra o contrato |
| Hora-atividade | Jornada, aulas atribuídas, mínimo do perfil | Proporção e situação (dentro ou abaixo) |
| Saldo de férias | Admissão, períodos aquisitivos, dias gozados e programados, regras do perfil | Saldo e período concessivo |
| Apuração do mês | Ponto, ausências, substituições, adicionais, corte do mês | Variáveis propostas por funcionário e rubrica |

Tela, relatório, exportação e autoatendimento consomem o mesmo cálculo. Nenhuma fórmula é reimplementada no frontend nem em SQL de relatório.

## 7. Configuração: o perfil de pessoal

O módulo copia o padrão que o Alcance usa para a avaliação ([ADR-0017](../../arquitetura/adr/0017-perfil-regional-de-avaliacao.md)): nada de regra fixa no código.

| Grupo | Exemplos de item |
| --- | --- |
| Carga | Minutos da hora-aula, jornada máxima semanal e diária, mínimo de hora-atividade, limite de turnos seguidos, intervalo mínimo entre jornadas |
| Ausência | Catálogo de tipos, com exige documento, abonada, conta na apuração, limite de dias, quem registra |
| Férias | Dias por período, regra de fracionamento, antecedência de aviso, cobertura mínima por setor |
| Documento | Catálogo por cargo e vínculo, com obrigatório, validade, antecedência de alerta, guarda teor ou só situação |
| Apuração | Dia de corte, rubricas, leiaute da exportação, arredondamento |
| Alertas | Antecedências, destinatários, canal |
| Papéis | Quais papéis existem e o que cada um alcança |

O perfil é versionado e **trava** o que já foi usado: a atribuição publicada e a apuração fechada guardam o **instantâneo** do perfil vigente, como o fechamento pedagógico guarda `perfil_efetivo`. Mudar o perfil não reescreve o passado.

## 8. Mercosul

A primeira entrega nasce com o **modelo Brasil** do perfil de pessoal. Paraguai e Argentina entram como outros modelos de perfil, com o mesmo mecanismo e sem código novo, depois de um questionário por país, no formato dos [questionários de regras](../../produto/questionario-regras-paraguai.md) já existentes.

A interface está nos dois idiomas desde o primeiro marco; o que fica para depois é o **conjunto de regras trabalhistas** de cada país, não a tradução. Cargo, vínculo, tipo de ausência e tipo de documento são cadastro justamente por isso (`RNP-23`).

## 9. Desempenho

| Risco | Tratamento |
| --- | --- |
| Verificação de conflito na atribuição inteira | Carregar a grade do ano em memória uma vez por sessão de atribuição e verificar em memória; o banco guarda a restrição de unicidade como última defesa |
| Painel de conformidade com muitos funcionários | Consulta agregada, com índice por tipo de documento e validade |
| Apuração do mês | Cálculo em lote por funcionário, em transação, com o resultado persistido no fechamento |
| Impacto nas rotas pedagógicas | `RNFP-11`: medir antes e depois; o módulo não entra em nenhum caminho de leitura pedagógico |

## 10. Implantação

Nada muda: um contêiner da aplicação, um do PostgreSQL, proxy reverso com TLS. O módulo **não** exige exposição à internet, diferente do Alcance Comunica: o autoatendimento do funcionário fica no mesmo endereço que a equipe já usa. Se a escola quiser que o professor consulte de casa, a exposição passa a ser a mesma decisão do Comunica, e as pendências de produção da [ADR-0010](../../arquitetura/adr/0010-autenticacao-e-sessao.md) (segundo fator, papel de banco restrito) viram pré-requisito.

## 11. O Alcance sem o módulo

Desligado, o módulo não existe para o usuário (`RNP-21`): rotas em 404, menu ausente, nenhum alerta, nenhuma coluna nova em tela. As tabelas novas ficam vazias. Toda migração do módulo é aditiva (`RNFP-08`), e nenhuma tabela pedagógica muda de significado.
