# Plano de projeto — Módulo de RH

> Derivado de: [especificação](../02-especificacao/especificacao-modulo-rh.md), [arquitetura](../03-arquitetura/arquitetura.md) e [ADR-0028 (proposta)](../03-arquitetura/adr-0028-rh-modulo-do-alcance.md). Formato espelhado no [plano do Alcance Comunica](../../projeto-comunicacao/04-projeto/plano-de-projeto.md).

## 1. Condições para começar

Nenhuma linha de código antes de todas estas:

| Nº | Condição | Situação |
| --- | --- | --- |
| C1 | Fase 1 do Alcance entregue (substituir a planilha), incluindo M6 H-602 a H-604 | Pendente |
| C2 | [ADR-0028](../03-arquitetura/adr-0028-rh-modulo-do-alcance.md) aceita pelo responsável, com revisão dos agentes `arquiteto` e `seguranca-lgpd` | Pendente |
| C3 | Decisões 🔴 de [decisoes-pendentes.md](decisoes-pendentes.md) respondidas: `P-01`, `P-02`, `P-03`, `P-05`, `P-06`, `P-09` | Pendente |
| C4 | [Questionário](questionario-escola-pessoal.md) respondido pela escola-piloto e pela contabilidade | Pendente |
| C5 | Pendências de produção da [ADR-0010](../../arquitetura/adr/0010-autenticacao-e-sessao.md) resolvidas: papel de banco restrito, imagens por digest, segundo fator | Pendente |
| C6 | Contrato do MP0 escrito em `docs/arquitetura/marcos/mp0-*.md` e aprovado | Pendente |

## 2. Fases

| Fase | Entrega | Marcos |
| --- | --- | --- |
| **RH 1 — Saber e atribuir** | A escola tem o quadro no sistema e monta a grade do ano sem conflito | MP0, MP1 |
| **RH 2 — O dia a dia** | Ausência, substituição, ponto, férias e conformidade documental | MP2, MP3, MP4 |
| **RH 3 — Fechar o mês** | Formação, apuração, exportação, indicadores e autoatendimento | MP5, MP6, MP9, MP10 |
| **RH 4 — Desenvolver** | Desempenho, recrutamento e o Mercosul | MP7, MP8, MP11 |

A Fase RH 1 já tem valor isolado: substituir a planilha de atribuição, que é a dor mais citada da coordenação. A Fase RH 2 é a que entrega o indicador de aula não dada.

## 3. Marcos

Cada marco tem contrato em `docs/arquitetura/marcos/mpN-*.md`, escrito **antes** do código, com modelo, permissões, API e telas, como manda o `CLAUDE.md`.

| Marco | Entrega | Requisitos | Depende de |
| --- | --- | --- | --- |
| **MP0 · Fundação** | Módulo ligável; cadastro funcional, cargos, vínculos, lotação, habilitação; papéis; perfil de pessoal; ligação com `usuario` | `RFP-CAD-01` a `09`, `RFP-ADM-01` a `03`, `RFP-ADM-05` | C1 a C6 |
| **MP1 · Atribuição e carga** | Atribuição do ano com verificação de conflito, carga, hora-atividade e habilitação; publicação na grade; grade pessoal | `RFP-ATR-01` a `10`, `RFP-AUT-01`, `RFP-IND-05`, `RFP-IND-08` | MP0 |
| **MP2 · Ponto e jornada** | Escala, apontamento, jornada derivada da aula, fechamento do ponto, calendário | `RFP-PON-01` a `04`, `08` a `10` | MP1 |
| **MP3 · Ausência, substituição e férias** | Tipos de ausência, registro com aulas afetadas, fila de aulas sem professor, substituição com acesso mínimo, férias e escala | `RFP-AFA-01` a `04`, `06` a `08`, `10`; `RFP-SUB-01` a `04`, `07`, `08`; `RFP-IND-02`, `RFP-IND-03` | MP2 |
| **MP4 · Documentos e conformidade** | Catálogo de documentos, anexos, painel de conformidade, alertas, treinamentos obrigatórios | `RFP-DOC-01` a `05`, `09`, `RFP-IND-07` | MP0 |
| **MP5 · Formação continuada** | Ações, participações, horas contra a meta, painel | `RFP-FOR-01` a `05`, `RFP-IND-06` | MP0 |
| **MP6 · Apuração e exportação** | Apuração mensal, ajuste com justificativa, aprovação, fechamento imutável, exportação | `RFP-APU-01` a `08`, `RFP-PON-06`, `RFP-PON-07` | MP2, MP3 |
| **MP7 · Desempenho** | Roteiros, observação de aula com rascunho e devolutiva, plano individual | `RFP-DES-01` a `06` | MP0, decisão `P-08` |
| **MP8 · Recrutamento, admissão e desligamento** | Vagas, candidatos, listas de verificação com pendências bloqueantes | `RFP-REC-01` a `06` | MP1 |
| **MP9 · Autoatendimento** | Meu espaço completo: ponto, férias, documentos, formação, substituições, espelho | `RFP-AUT-02` a `09`, `RFP-AFA-05`, `RFP-DOC-06` | MP2 a MP6 |
| **MP10 · Indicadores** | Painel de pessoal completo, com exportação | `RFP-IND-01`, `04`, `09` | MP6 |
| **MP11 · Mercosul** | Modelos de perfil de pessoal do Paraguai e da Argentina, com questionário por país | `RFP-ADM-03` estendido | MP6, questionários |

### Marco mínimo defensável

Se o tempo apertar, o corte é **MP0 + MP1 + MP3**: o quadro, a atribuição sem conflito e a aula sem professor resolvida. É o que já justifica o módulo para a coordenação e a direção. MP2 pode ser substituído temporariamente pela jornada derivada da aula, sem relógio de ponto.

## 4. Histórias

Numeração `HP-nnn` por marco. As histórias abaixo são o suficiente para começar; as demais entram no contrato de cada marco.

### MP0 — Fundação

| ID | História | Pronto quando |
| --- | --- | --- |
| `HP-001` | Ligar e desligar o módulo por escola | Desligado, toda rota responde 404 e o menu não aparece (`CTP-10`) |
| `HP-002` | Cadastrar cargos, tipos de vínculo e lotações | Catálogos com desativação lógica e nome único entre ativos |
| `HP-003` | Cadastrar funcionário com vínculo vigente | Um vínculo vigente por funcionário, garantido pelo banco |
| `HP-004` | Ligar funcionário a usuário existente | FK única; a mesma pessoa não existe duas vezes (`RNP-01`) |
| `HP-005` | Registrar habilitação por disciplina | Única por funcionário e disciplina entre ativas |
| `HP-006` | Conceder e revogar papéis do módulo | Auditado; tela mostra quem tem o que |
| `HP-007` | Configurar o perfil de pessoal | Versionado; nenhum valor do perfil fixo no código |
| `HP-008` | Listar e buscar o quadro | Paginação de 25, filtros por cargo, vínculo, lotação, turno e situação |
| `HP-009` | Desativar funcionário sem perder histórico | Nada que ele registrou é alterado (`CTP-15`) |
| `HP-010` | Autorização do módulo, com 404 fora do alcance | `CTP-11`, `CTP-12`, `CTP-13` verdes; teste do roteador cobre todas as rotas |

### MP1 — Atribuição e carga

| ID | História | Pronto quando |
| --- | --- | --- |
| `HP-101` | Abrir a atribuição de um ano letivo, copiando o anterior | Rascunho não afeta nada |
| `HP-102` | Atribuir turma × disciplina com carga em hora-aula | Conversão num lugar só |
| `HP-103` | Recusar conflito de horário | `CTP-01` verde, com a aula em conflito nomeada |
| `HP-104` | Avisar carga fora do contrato e hora-atividade abaixo do mínimo | `CTP-02` e `CTP-03` verdes |
| `HP-105` | Avisar atribuição sem habilitação | `CTP-04` verde; entra no indicador |
| `HP-106` | Publicar a atribuição na grade do Alcance | `CTP-05` verde: tudo ou nada |
| `HP-107` | Versionar a atribuição por data de vigência | A versão anterior permanece |
| `HP-108` | Mostrar a grade pessoal e a grade da turma | Conflitos em destaque; funciona em tablet |
| `HP-109` | Painel de carga horária | `RFP-IND-08` |

### MP3 — Ausência, substituição e férias

| ID | História | Pronto quando |
| --- | --- | --- |
| `HP-301` | Catálogo de tipos de ausência configurável | Nenhum tipo fixo no código |
| `HP-302` | Registrar ausência e listar as aulas afetadas | `CTP-06` verde; nenhuma aula removida |
| `HP-303` | Fila "aulas sem professor hoje" | Abre em menos de 2 s; usável em celular |
| `HP-304` | Listar candidatos a cobrir, ordenados | Habilitado, livre, com carga, mesma lotação |
| `HP-305` | Registrar o desfecho da aula afetada | Três desfechos exclusivos (`RNP-08`) |
| `HP-306` | Conceder acesso mínimo ao substituto | `CTP-08` verde: 404 em tudo o mais |
| `HP-307` | Indicador de aula não dada e de cobertura | `CTP-25` verde: a frequência do aluno não muda |
| `HP-308` | Férias: período aquisitivo, saldo e programação | Sem sobreposição, garantida pelo banco |
| `HP-309` | Programar férias docente sobre o calendário | `CTP-16` verde |
| `HP-310` | Escala de férias do administrativo no recesso | Cobertura mínima por setor configurável |

## 5. Esforço

Estimativa grosseira, em semanas de um desenvolvedor solo com o Claude, para calibrar expectativa — **não é compromisso**.

| Marco | Semanas | Observação |
| --- | --- | --- |
| MP0 | 3 a 4 | Cadastro, papéis, perfil e autorização; a autorização é o trabalho real |
| MP1 | 4 a 5 | O conflito de horário e a publicação transacional são o miolo |
| MP2 | 2 a 3 | Mais simples se o apontamento do docente vier da aula (`P-05`) |
| MP3 | 4 a 5 | Maior valor percebido; a `permissao_aula` exige cuidado de segurança |
| MP4 | 2 | Reaproveita anexos |
| MP5 | 1 a 2 | Simples |
| MP6 | 3 a 4 | Imutabilidade, ajuste e leiaute configurável |
| MP7 | 2 a 3 | Depende da decisão `P-08` |
| MP8 | 2 a 3 | As listas de verificação valem mais que o recrutamento |
| MP9 | 2 a 3 | Telas, pouca regra |
| MP10 | 1 a 2 | Consultas agregadas |
| MP11 | 2 a 3 | Por país, depois do questionário |
| **Total** | **28 a 39** | Fase RH 1 + RH 2: 15 a 19 semanas |

## 6. Riscos

| Risco | Impacto | Mitigação |
| --- | --- | --- |
| **Virar folha de pagamento por pedido do cliente** | Alto | A [fronteira](../01-estudo/fronteira-rh-financeiro-folha.md) é documento e argumento comercial; a ADR-0028 item 3 é regra de código |
| **Dado sensível de adulto no banco da nota de menor** | Alto | Minimização dura, situação em vez de teor, retenção e anonimização, pré-requisitos da ADR-0010 |
| **Erro na atribuição publicada estragar a grade do ano** | Alto | Transação única, versionamento por vigência, comparação entre versões, `CTP-05` |
| **`permissao_aula` abrir brecha de autorização** | Alto | Escopo de uma aula com expiração, teste do roteador, revisão do `seguranca-lgpd` antes de liberar o MP3 |
| **Avaliar professor pela nota do aluno** | Alto, reputacional e técnico | Proibição explícita (`RNP-14`), sem rotina que o faça; decisão `P-08` registrada |
| **Regra trabalhista errada no código** | Médio-alto | Tudo no perfil de pessoal, nada fixo; toda citação legal marcada "(confirmar)" até o questionário voltar |
| **Disputar o prazo da Fase 1** | Médio | Começa depois dela (C1); o corte mínimo é MP0+MP1+MP3 |
| **Escopo inflar com clima, LMS e disciplina** | Médio | Fora do escopo documentado, com justificativa |
| **Mercosul exigir regra incompatível** | Médio | MP11 depois do questionário por país; catálogos em vez de enumerações |
| **A escola não ter os dados para carregar** | Médio | Importação por planilha com conferência (`RFP-CAD-12`), no padrão do extrator do M6 |

## 7. Equipe de agentes e skills

| Agente | Papel no módulo |
| --- | --- |
| `arquiteto` | Contrato de cada marco, revisão de camadas e das fronteiras de dependência |
| `seguranca-lgpd` | **Obrigatório** no MP0 (autorização e papéis), no MP3 (`permissao_aula`) e no MP4 (documento sensível) |
| `especialista-pessoal` (**novo, a criar**, modelo opus) | Regras de gestão de pessoal escolar: carga, hora-atividade, substituição, férias no calendário escolar, apuração. Mesmo papel que o `especialista-financeiro` tem no financeiro |
| `especialista-metodologia-regional` | Modelos de perfil de pessoal por país, no MP11 |
| `especialista-idioma` | Dicionários `pt-BR` e `es` de todas as telas novas |
| `dev-backend-go`, `dev-frontend-react`, `dba-postgres`, `qa-testes` | Implementação |
| `engenheiro-interfaces`, `revisor-layout-ux`, `revisor-design-a11y` | Telas, especialmente a fila de aulas sem professor, usada em celular |

Skills novas sugeridas: `pessoal-regras-de-carga` (conversão, conflito, hora-atividade, como testar) e `checklist-dado-sensivel` (o que nunca se guarda e como provar em revisão).

## 8. Definição de pronto

Além da [definição de pronto do Alcance](../../qualidade/definicao-de-pronto.md):

1. Requisito citado pelo identificador no commit e em `docs/rastreabilidade.md`.
2. Testes dos `CTP-` do marco verdes, com PostgreSQL real.
3. Cobertura: 100% em carga, conflito, hora-atividade, saldo de férias e apuração; 80% na camada de serviço do módulo.
4. Teste de arquitetura provando que nenhum pacote pedagógico importa `pessoal` (`CTP-24`).
5. Teste do roteador provando que toda rota nova está classificada por papel.
6. Capturas de tela em `docs/telas/<marco>/`, com dados fictícios `F01`…`F12`.
7. Dicionários `pt-BR` e `es` completos; a compilação falha sem a chave em `es`.
8. Catálogo de auditoria do módulo atualizado, com o mínimo obrigatório da `RNP-19`.
9. Documentação atualizada na mesma entrega, pela skill `documentar`.
10. Revisão do `seguranca-lgpd` registrada em `docs/qualidade/revisoes/`, nos marcos em que é obrigatória.
11. Medição de `RNFP-11`: nenhuma rota pedagógica ficou mais lenta.
