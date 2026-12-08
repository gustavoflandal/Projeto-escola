# Roadmap

> Derivado de: Especificação do Alcance, seção "Roadmap"; Especificação do Lastro, seção "Roadmap e decisões".

## Marco externo

**A Fase 1 do Alcance deve entrar em uso o quanto antes** (decidido em 2026-10-26), no máximo até o início do ano letivo de 2027, que é a janela em que a troca da planilha acontece sem atropelo. A carga e a conferência da planilha de 2026 rodam em homologação ainda em 2026.

Contexto de execução: desenvolvedor solo com o Claude. Os marcos M0–M6 do [backlog](backlog-fase-1.md) devem ser entregues em sequência, sem trabalho paralelo em outro produto.

## Alcance

| Fase | Entrega | Critério de saída |
| --- | --- | --- |
| **1 — Substituir a planilha** | Autenticação, turma, alunos, calendário, chamada, conteúdo diário, objetivos, avaliação, anexos de objetivo, médias, boletim (tela e PDF), painel de pendências, carga da 4ºB de 2026 | A professora opera um bimestre inteiro sem recorrer à planilha; as 144 notas conferem |
| **2 — Escala para a escola** | Múltiplas turmas e professores, perfil de coordenação, catálogo compartilhado, cópia entre turmas e bimestres, relatórios de frequência e de objetivos críticos, boletins em lote | Todas as turmas do ano letivo operando no sistema |
| **3 — Operação em sala** | Offline com sincronização (RNF-11), captura por câmera, evidência por aluno, observações por avaliação, histórico de alteração visível | Chamada e avaliação lançadas com rede instável, sem perda de dado |
| **4 — Evolução pedagógica** | BNCC, relatório de evolução do aluno, comparação entre turmas, painel da coordenação, exportação ao sistema acadêmico | — |

### Ajustes ao roadmap da especificação (decididos em 2026-10-26)

| Item | Prioridade na especificação | Fase | Origem |
| --- | --- | --- | --- |
| Critérios de cálculo configuráveis (denominador e média anual) | — (novo) | **Fase 1** | ADR-0009 |
| Perfil de avaliação por ano letivo (escala, conversão, períodos, ajuste da nota final) | — (novo) | **Fase 1** (M8, implementado em 2026-11-14) | ADR-0017, D-41 a D-43 |
| Frequência por disciplina, total para a reprovação e congelada no fechamento | — (novo) | **Fase 1** (M8b, implementado em 2026-11-15) | ADR-0019, D-72 a D-75 |
| Professores especialistas avaliando no sistema | — | **Fase 1** | D-16 |
| Modalidade por notas e mista (RF-NOT-01 a 08) | Obrigatório | ~~Fase 2~~ **Fase 1** desde 2026-11-13 (D-39): M9a (RF-NOT-01 a 06, 08, 09, 11) implementado em 2026-11-19; M9b (RF-NOT-07, recuperação e exame) e M9c a fazer | D-03, D-39, ADR-0020 |
| Alertas no painel (RF-ANA-05), G3 e G6 | Obrigatório | **Fase 1** | D-04 |
| G1, G2, G4, G5, G7, G8 | Obrigatório | **Fase 2** | D-04 |
| Offline (RNF-11) | RNF | **Fase 3**; na Fase 1, salvamento otimista com reenvio | Roadmap da especificação |
| Grade horária e chamada por aula (turmas por disciplina) | — (novo) | **Fase 1** (M2) | D-23, D-24, ADR-0014, ADR-0015 |
| Contraturno: atividades extracurriculares, reforço e horário livre | — (novo) | **Fase 1** (M3b, depois do M3) | D-26 a D-31, ADR-0016 |

## Lastro

O Lastro começa **depois** da Fase 1 do Alcance (decidido em 2026-10-26). Com um desenvolvedor solo, ele só corre em paralelo com as Fases 2 e 3 do Alcance se houver nova decisão.

| Fase | Entrega | Critério de saída |
| --- | --- | --- |
| **1 — Cobrar um ano letivo** | Planos, contratos, concessões, parcelas, boleto e PIX, baixa por retorno e manual, portal do responsável. Roda **isolado**, com cadastro próprio | Uma escola real fatura, cobra e concilia um mês sem planilha paralela |
| **2 — Acoplar** | Contrato de leitura e eventos do Alcance, reconciliação, identidade compartilhada (OIDC), rematrícula informada | Aluno cadastrado uma única vez |
| **3 — Cobrar bem** | Régua de cobrança, acordos, cartão, conciliação assistida, painéis, NFS-e | Mais de 95% de baixas automáticas |
| **4 — Escalar** | Multiunidade, exportação contábil parametrizável, previsão de caixa, filantropia, negativação com travas | — |

### Dependência cruzada

A Fase 2 do Lastro (acoplar) exige que o Alcance mantenha a entidade **responsável**, que entra **já na Fase 1** do Alcance (D-07), e emita quatro eventos (`matricula.efetivada`, `matricula.encerrada`, `turma.alterada`, `ano_letivo.aberto`), mais os do contraturno (`contraturno.matricula_iniciada`, `contraturno.matricula_encerrada`, `atividade.inscricao_iniciada`, `atividade.inscricao_encerrada`, ADR-0016), que alimentam a cobrança de atividade extracurricular. Os eventos ficam para a Fase 2 do Lastro.

## Riscos principais

| Risco | Mitigação |
| --- | --- |
| Divergência de nota na migração | Conferir as 144 notas antes de produção; operar um bimestre em paralelo |
| Critério de cálculo diferente do esperado pela escola | Critérios configuráveis com padrão igual à planilha (ADR-0009); cobertura exibida ao lado da nota |
| Hospedagem varia por cliente (D-13) | Entrega em Docker, portável entre VPS e computador da escola; guia de implantação no M6 |
| Desenvolvedor solo | Escopo enxuto por marco; testes automatizados como rede de segurança; documentação como memória do projeto |
| Rede instável na escola | Fase 3 traz offline; até lá, lançamento também pelo computador |
| Grade lenta com muitos objetivos | Rolagem virtual e cabeçalho fixo desde a Fase 1 |
| Prazo de 2027 | O backlog da Fase 1 tem marcos com corte claro; funcionalidades "Importante" ficam fora |
