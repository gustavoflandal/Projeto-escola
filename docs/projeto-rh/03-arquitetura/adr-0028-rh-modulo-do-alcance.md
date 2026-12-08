# 0028 · O RH é um módulo do Alcance, sem folha de pagamento, com funcionário separado de usuário

> **Esta ADR é uma proposta e está nesta pasta, não em `docs/arquitetura/adr/`.** Quando o responsável a aceitar, ela é movida para lá e incluída no [índice](../../arquitetura/adr/README.md). Antes de mover, confira se o número 0028 está livre: os números 0022 a 0025 não existem na pasta nem no índice, e podem estar reservados em alguma árvore de trabalho.

- **Situação:** Proposta (desenho; aguarda o responsável)
- **Data:** 2026-12-05
- **Origem:** pedido do responsável em 2026-12-05 ("documentação necessária para a implementação do projeto-rh, que é o módulo de recursos humanos; foque nas necessidades de uma gestão de pessoal específica de uma escola"); decisões [P-01](../04-projeto/decisoes-pendentes.md#p-01--natureza-do-módulo) e [P-02](../04-projeto/decisoes-pendentes.md#p-02--ordem-no-portfólio)

## Contexto

O Alcance conhece a escola pelo lado pedagógico: turmas, disciplinas, grade horária, aulas, chamada, objetivos e notas. Sobre as **pessoas que fazem a escola funcionar**, ele sabe o mínimo: `usuario` guarda nome, e-mail, senha e perfil (professor, coordenação, administrador), e `turma_disciplina.professor_id` diz quem leciona o quê.

Três forças levam a decidir agora:

1. A plataforma foi definida em 2026-11-24 como **única, com todas as funcionalidades numa só contratação**. A gestão de pessoal é a lacuna que sobra depois do pedagógico, da comunicação e do financeiro — e é a que os concorrentes escolares não cobrem.
2. O módulo financeiro **excluiu a folha de pagamento** do escopo, com a justificativa de que é outro domínio, outra legislação e outro comprador ([ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) e a especificação financeira). Isso deixou a gestão de pessoal sem dono em todo o portfólio.
3. O Alcance é o único sistema da escola que **sabe quais aulas existiam e quais foram dadas**. A ausência de professor e a aula não dada são dados que só ele pode produzir. Fora dele, viram planilha.

As forças novas que o módulo traz:

- o banco passa a guardar **dado sensível de adulto** (atestado, exame ocupacional, antecedentes, avaliação de desempenho) ao lado da nota de menor;
- a escola passa a ter pessoas no sistema **sem conta de acesso** (cozinha, limpeza, portaria, motorista), o que `usuario` não representa;
- a atribuição de aulas passa a **escrever** em tabelas pedagógicas (`turma_disciplina` e a grade horária) que, até aqui, só a coordenação editava à mão.

## Decisão

1. **O RH é um módulo do Alcance.** Mesmo repositório, mesmo binário, mesmo banco, mesma implantação. Não há produto separado, cópia de cadastro nem integração por eventos. No código, o pacote é `pessoal`.
2. **O módulo é ligado por escola e vem desligado** (`escola.pessoal_ligado`, padrão falso). Desligado, as rotas respondem 404, o menu não aparece e o Alcance se comporta exatamente como antes desta ADR.
3. **Não há folha de pagamento.** O módulo apura as variáveis do mês e **exporta**; não calcula salário, encargo, imposto, 13º, férias em dinheiro nem rescisão, e não emite holerite, guia ou evento de eSocial. A justificativa é a mesma que o financeiro usou, e está detalhada na [fronteira](../01-estudo/fronteira-rh-financeiro-folha.md).
4. **`funcionario` é entidade própria, e `usuario` continua sendo apenas a conta de acesso.** A ligação é por FK opcional e única (`funcionario.usuario_id`). `usuario.perfil` **não recebe valor novo**, e `turma_disciplina.professor_id` **continua apontando para `usuario`**, sem mudança: nenhum dos nove marcos já implementados é afetado.
5. **Os papéis do módulo são concedidos a usuários existentes**, em tabela própria (`papel_pessoal`): `pessoal_gestor`, `pessoal_operador`, `pessoal_coordenacao`, `pessoal_chefia`, cada um podendo ser limitado por lotação. Numa escola pequena, a mesma pessoa acumula funções, e isso não deve exigir um segundo login.
6. **A autorização por vínculo ganha um terceiro eixo:** usuário × papel × lotação × funcionário-alvo, com a mesma disciplina dos outros dois ([ADR-0004](../../arquitetura/adr/0004-autorizacao-por-vinculo.md) e [ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md)): verificação no serviço, filtro no SQL, **404** fora do alcance. Um teste percorre o roteador e falha se uma rota do módulo não estiver classificada por papel.
7. **A única escrita do módulo em tabela pedagógica é a publicação da atribuição**, feita pelo serviço `escolar`, em transação única. A substituição **não escreve** chamada nem conteúdo: ela concede ao substituto, por `permissao_aula`, o direito de lançar **uma** aula, delimitada por turma, disciplina e data, com expiração e auditoria.
8. **Nenhum dado de pessoal aparece em tela pedagógica, e nenhum dado pedagógico de aluno entra em avaliação de professor.** Nenhum pacote pedagógico importa `pessoal`, e nenhum serviço pedagógico consulta o RH antes de responder — verificado por teste de arquitetura. Nenhuma rotina calcula índice, nota ou ranking de professor a partir de dado de aluno. Vale desde a primeira linha de código, não "quando existir".
9. **Dado sensível pelo mínimo:** nenhum diagnóstico, CID ou descrição clínica em lugar nenhum; documento sensível guarda apresentação e validade, não teor; remuneração de referência é opcional e desligada por padrão; dado de funcionário desligado é **anonimizado** ao fim da retenção, preservando o indicador sem a pessoa.
10. **Nenhuma regra trabalhista no código.** Carga, hora-atividade, jornada, férias, tipos de ausência, tipos de documento, prazos e alertas vêm do **perfil de pessoal**, versionado, com instantâneo guardado na atribuição publicada e na apuração fechada — o mesmo mecanismo do perfil de avaliação ([ADR-0017](../../arquitetura/adr/0017-perfil-regional-de-avaliacao.md)). A primeira entrega nasce com o modelo Brasil; Paraguai e Argentina entram por configuração.
11. **Migrações apenas aditivas.** A única coluna nova em tabela pedagógica é `escola.pessoal_ligado`, no padrão de `permitir_aula_extra`. `anexo` ganha valores novos de `tipo_vinculo` e `categoria`, de forma aditiva.
12. **O desenvolvimento começa depois da Fase 1 do Alcance** e não disputa o prazo do ano letivo de 2027.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Produto separado, com banco e binário próprios | Perde a razão de existir: o valor está em cruzar ausência de professor com a aula que o Alcance já conhece. Exigiria copiar quadro, grade e aulas, e manter duas implantações |
| Incluir folha de pagamento | Erro irreparável (passivo trabalhista), regra que muda por convenção coletiva anual, obrigação acessória com multa, comprador diferente, e esforço maior que todo o resto do módulo. Ver [fronteira](../01-estudo/fronteira-rh-financeiro-folha.md) |
| Estender `usuario` com os dados funcionais | Metade do quadro da escola não tem login. Além disso, toda verificação de perfil e todo teste de autorização existentes teriam de provar que não aceitam um papel novo |
| Apontar `turma_disciplina.professor_id` para `funcionario` | Quebraria M1 a M9, a migração da planilha, o extrator e dezenas de testes, sem benefício funcional. A ligação opcional resolve |
| Criar perfis novos em `usuario.perfil` para gestor e operador de RH | Mesma objeção da ADR-0026: um esquecimento numa verificação de perfil vira vazamento. Papéis em tabela própria falham fechado |
| Módulo sempre ligado | Obrigaria toda escola a guardar dado sensível de adulto, mesmo sem usar o módulo |
| Deixar a gestão de pessoal para um sistema de RH de mercado | Nenhum conhece aula, hora-aula, hora-atividade, habilitação por disciplina nem substituição. A escola continuaria com a planilha de atribuição |

## Consequências

- **Positivas:**
  - a escola deixa de ter planilha de atribuição de aulas, e passa a ter conflito de horário impossível em vez de improvável;
  - aparecem dois números que nenhum concorrente escolar entrega: **aula não dada por ausência de professor** e **cobertura da substituição**;
  - o módulo herda auditoria, anexos, idiomas, tokens, paginação, sessão e a esteira de testes do Alcance;
  - o desconto de filho de funcionário do módulo financeiro passa a ter fonte confiável, em vez de ser informado à mão;
  - o perfil `instrutor` do contraturno ganha cadastro, contrato e controle de documento.
- **Negativas e custos:**
  - o banco que guarda nota de menor passa a guardar dado sensível de adulto. O backup, o acesso ao banco e o segundo fator deixam de ser recomendação e passam a ser pré-requisito;
  - um defeito do módulo pode afetar o registro pedagógico, por ser o mesmo processo — mesma consequência aceita na ADR-0026 e na ADR-0027;
  - a superfície de autorização cresce: três eixos de vínculo para manter coerentes;
  - a escrita na grade horária cria um segundo caminho para `turma_disciplina`, que precisa de teste rigoroso de transação e de versionamento;
  - mais um módulo disputando o tempo de um desenvolvedor solo.
- **Em aberto, para a revisão e para o contrato do MP0:**
  - como o motor de auditoria identifica a leitura de documento sensível com granularidade de tipo;
  - se a materialização da grade do docente é tabela ou visão, e como garantir a unicidade de horário no banco sem duplicar a grade;
  - como conciliar `permissao_aula` com a verificação de vínculo já existente, sem abrir exceção genérica;
  - qual o procedimento de anonimização e quem o executa.
- **O que muda nos documentos, quando aceita:** `CLAUDE.md` (descrição do módulo, regra inegociável do RH, agente `especialista-pessoal`), `docs/README.md`, `docs/arquitetura/visao-geral.md`, `modelo-de-dados.md`, `api.md`, `seguranca-e-lgpd.md`, `produto/roadmap.md` e `produto/decisoes-pendentes.md`. Nesta data, **nada fora de `docs/projeto-rh/` foi alterado**.
- **Nenhum código muda com esta ADR.**
