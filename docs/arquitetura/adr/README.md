# Registro de decisões arquiteturais (ADR)

Cada decisão estrutural fica registrada aqui, com contexto e consequências. Uma ADR **aceita** prevalece sobre a especificação quando há conflito.

Para criar uma nova, use a skill `nova-adr` ou copie [0000-modelo.md](0000-modelo.md) com o próximo número.

| Situação | Significado |
| --- | --- |
| Proposta | Em discussão; ainda não vale |
| Aceita | Vale; o código deve segui-la |
| Substituída por NNNN | Histórico; vale a ADR indicada |
| Rejeitada | Considerada e descartada; mantida para não ser rediscutida |

## Índice

| Nº | Título | Situação |
| --- | --- | --- |
| [0001](0001-monolito-go-react-postgres.md) | Monólito em Go, React e PostgreSQL | Aceita |
| [0002](0002-nota-derivada.md) | A nota é derivada e calculada em um único lugar | Aceita |
| [0003](0003-denominador-objetivos-avaliados.md) | O denominador da nota conta só os objetivos avaliados | Substituída por 0009 |
| [0004](0004-autorizacao-por-vinculo.md) | Autorização por vínculo, com 404 para recurso fora do alcance | Aceita |
| [0005](0005-desativacao-logica-e-auditoria.md) | Desativação lógica e auditoria somente de inserção | Aceita |
| [0006](0006-modalidade-por-turma-disciplina.md) | A modalidade de avaliação é propriedade do vínculo turma × disciplina | Aceita; item 4 substituído pela 0017 e pela 0020; item 1 refinado pela 0020 (vínculo × período) |
| [0007](0007-lastro-produto-separado.md) | O Lastro é um produto separado, acoplável por contrato e eventos | Substituída por 0027; as proibições continuam valendo |
| [0008](0008-instancia-por-escola.md) | Uma instância por escola na Fase 1 | Aceita |
| [0009](0009-criterios-de-calculo-configuraveis.md) | Critérios de cálculo configuráveis por escola, com o padrão da planilha | Aceita; parâmetros movidos para o perfil pela 0017 |
| [0010](0010-autenticacao-e-sessao.md) | Autenticação, sessão e proteção de contas | Aceita |
| [0011](0011-contraste-dos-estados.md) | Tons de texto dos estados para atingir WCAG AA | Aceita |
| [0012](0012-borda-de-controle.md) | Borda de controle com contraste de 3:1 | Aceita |
| [0013](0013-paginacao.md) | Paginação de listas longas | Aceita |
| [0014](0014-organizacao-da-turma.md) | Organização da turma: com regente ou por disciplina | Aceita |
| [0015](0015-aula-e-grade-horaria.md) | Aula como unidade da chamada e grade horária semanal | Aceita |
| [0016](0016-contraturno.md) | Contraturno: matrícula, atividades e perfil de instrutor | Aceita (desenho) |
| [0017](0017-perfil-regional-de-avaliacao.md) | A metodologia de avaliação e o idioma vêm de um perfil regional configurável | Aceita (desenho) |
| [0018](0018-motor-de-auditoria.md) | A auditoria é um motor configurável por tela e ação, com cadeia de integridade e um mínimo obrigatório | Aceita (desenho) |
| [0019](0019-frequencia-por-disciplina.md) | Frequência por disciplina, total para a reprovação e congelada no fechamento | Aceita (desenho) |
| [0020](0020-avaliacao-por-prova-na-fase-1.md) | A avaliação por prova entra na Fase 1, com a modalidade definida por vínculo e período | Aceita (M9a implementado); D-81 a D-89 respondidas |
| [0021](0021-lastro-em-repositorio-proprio.md) | O Lastro fica num repositório próprio; o Alcance guarda só a fronteira | Substituída por 0027 |
| [0027](0027-financeiro-modulo-do-alcance.md) | O financeiro é um módulo do Alcance, no mesmo repositório, banco e binário | Aceita (desenho) |
| [0030](0030-navegacao-por-modulos.md) | A navegação vem de um registro de módulos, e o autoatendimento mora na área da pessoa | Aceita (desenho) |
