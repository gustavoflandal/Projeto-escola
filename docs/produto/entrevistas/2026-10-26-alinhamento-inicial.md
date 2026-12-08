# Alinhamento inicial — 2026-10-26

- **Participantes:** Gustavo (responsável pelo produto e desenvolvedor) e Claude
- **Objetivo:** responder às perguntas abertas depois da primeira leitura das especificações
- **Resultado:** decisões registradas em [decisoes-pendentes.md](../decisoes-pendentes.md) e na [ADR-0009](../../arquitetura/adr/0009-criterios-de-calculo-configuraveis.md); análise da planilha em [analise-planilha-2026.md](../../migracao/analise-planilha-2026.md)

## Perguntas e respostas

| # | Pergunta | Resposta | Registro |
| --- | --- | --- | --- |
| 1 | Como o Alcance será implantado? | Uma instância por escola | D-08 → [ADR-0008](../../arquitetura/adr/0008-instancia-por-escola.md) aceita |
| 2 | A média anual parte da nota bimestral exata ou da arredondada? | As duas opções devem existir **em configuração** | D-06 → ADR-0009 |
| 3 | A professora aceitou o novo denominador (só avaliados)? | **Não**: ela prefere o critério da planilha | D-01 → ADR-0009 |
| 4 | A coluna "Faltas" do boletim inclui as faltas justificadas? | Sim, **F + FJ juntas** (com destaque para as justificadas) | D-05 |
| 5 | Como tratar o critério da planilha no sistema? | Configurável, com padrão igual à planilha | ADR-0009 |
| 6 | O estado `NAV` continua existindo na grade? | Sim, em cor neutra | ADR-0009 |
| 7 | Em que nível ficam as configurações de cálculo? | Por escola | ADR-0009 |
| 8 | Modalidade por notas e mista entram na Fase 1? | Não, Fase 2 | D-03 |
| 9 | Quanto da análise pedagógica entra na Fase 1? | Alertas + G3 (mapa de calor) + G6 (cobertura) | D-04 |
| 10 | Onde o sistema roda em produção? | Ainda não definido | D-13 (aberta) |
| 11 | Quem desenvolve? | Só o Gustavo, com o Claude | Processo enxuto ([convenções](../../engenharia/convencoes.md)) |
| 12 | Familiaridade com Go + React? | "Aquela que você entender que oferece mais para o projeto" | D-12 → ADR-0001 mantida |
| 13 | Prioridade do Lastro? | Depois da Fase 1 do Alcance | [roadmap](../roadmap.md) |
| 14 | Como versionar? | Já existe repositório; a URL será informada depois | D-14 (aberta) |
| 15 | Professores especialistas usam o sistema na Fase 1? | Sim, avaliam no sistema | D-16 |
| 16 | Prazo da Fase 1? | "O quanto antes" | [roadmap](../roadmap.md) |
| 17 | A planilha com dados reais pode ir para o Git? | Não | D-11 |
| 18 | Como enviar e-mails? | SMTP genérico configurável | D-17 |
| 19 | Investigar na planilha D-02 e D-09? | Sim | Resolvidas em [analise-planilha-2026.md](../../migracao/analise-planilha-2026.md) |
| 20 | Bloco sem nenhuma marcação: mostrar 0 ou "—"? | "—" (nota nula, fora da média anual) | D-15 → ADR-0009 |

## Segunda rodada (pendências restantes)

| # | Pergunta | Resposta | Registro |
| --- | --- | --- | --- |
| 21 | URL do repositório | `http://localhost:3000/Gustavo/Projeto-escola.git` | D-14 |
| 22 | Onde o sistema roda? | A critério do cliente; considerar Docker | D-13 |
| 23 | Dias de 2026 sem chamada viram "sem registro histórico"? | Concordo | D-18 |
| 24 | O Alcance guarda os dados dos pais ou responsáveis? (reformulada, porque a primeira versão não ficou clara) | Sim, já na Fase 1 | D-07 |
| 25 | Lacunas do modelo de dados | A pergunta não ficou clara. Explicação: é uma questão técnica que não depende do usuário | D-10 reclassificada como 🔧 técnica |

**Lição registrada:** perguntas ao usuário devem ser feitas em linguagem de negócio, com exemplo concreto, e não em termos de modelagem. Questões puramente técnicas são resolvidas pela equipe e apenas comunicadas.

## Orientações durante a implementação

| Data | Orientação | Registro |
| --- | --- | --- |
| 2026-10-26 | "É importante a captura de screenshots das telas do sistema, assim posso validar sem executar." | Capturas automáticas em `docs/telas/<marco>/` ([definição de pronto](../../qualidade/definicao-de-pronto.md)) |
| 2026-10-26 | Credenciais do Gitea autorizadas para uso no projeto | Guardadas no Gerenciador de Credenciais do Windows, nunca em arquivo ([ambiente](../../engenharia/ambiente-de-desenvolvimento.md#repositório)) |
| 2026-10-26 | "Sim pode": o professor especialista pode ver observações e data de nascimento dos alunos | D-20 decidida |
| 2026-10-26 | "Páginas com listas muito longas devem ser paginadas" | D-22, [ADR-0013](../../arquitetura/adr/0013-paginacao.md) |
| 2026-10-26 | Há turmas com regente para todas as matérias e turmas (6º ao 9º) com um professor por disciplina. Respostas: chamada **por aula**, por cada professor; faltas **por disciplina** no boletim; alunos e calendário cadastrados pela **coordenação**; os dois tipos convivem na mesma escola | D-23, [ADR-0014](../../arquitetura/adr/0014-organizacao-da-turma.md); D-24 aberta para o M2 |
| 2026-10-26 | "saidas em pt-br": todas as respostas ao responsável em português | Preferência de trabalho |
| 2026-10-26 | Aula extra fora da grade (reposição): "isso deve ser algo configurável no sistema" | D-25: parâmetro da escola, desligado por padrão |
| 2026-10-26 | **Contraturno:** atividades depois do período de aula, como skate, futebol, balé, música, reforço e horário livre. Não geram nota, são registradas por professor ou instrutor e geram cobrança adicional. Respostas: as atividades misturam turmas; instrutor com perfil próprio; registro de presença, atividade realizada e observação por aluno; cobrança no Lastro; horário fixo, com matrícula no contraturno e atividades para todos ou só inscritos; gestão só da coordenação; frequência separada; implementar depois do M3, na Fase 1 | D-26 a D-31, [ADR-0016](../../arquitetura/adr/0016-contraturno.md); D-32 aberta |
| 2026-10-26 | Aulas do dia nas turmas por disciplina: **grade horária semanal** cadastrada pela escola ("Siga para próxima fase do roadmap": início do M2) | D-24, [ADR-0015](../../arquitetura/adr/0015-aula-e-grade-horaria.md) |

## Orientação geral recebida

> "A documentação deve ser o pilar mestre do projeto, por isso tudo deve ser documentado de forma clara, e armazenado dentro da pasta docs em estrutura de subpastas."

Essa orientação virou regra no [CLAUDE.md](../../../CLAUDE.md) e em [docs/README.md](../../README.md#regras-da-documentação).

## Justificativa registrada para a escolha da stack (pergunta 12)

Mantida a ADR-0001 (Go + React + PostgreSQL), porque:
- o binário único de Go mantém aberta a opção de rodar em um computador da escola (D-13 ainda indefinida) sem instalar runtime;
- com um desenvolvedor solo, a operação simples pesa mais que a linguagem única;
- React + TypeScript é o ecossistema mais maduro para grades densas com estado otimista;
- o Claude escreve as duas linguagens com a mesma fluência, o que reduz o custo de alternar entre elas.
