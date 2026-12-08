# Visão e escopo

> Derivado de: Especificação do Alcance, seções "Visão geral", "Atores e permissões" e "Escopo"; Especificação do Lastro, seção "Visão geral".

## Em uma frase

O Alcance registra chamada, conteúdo e avaliação por objetivos de aprendizagem, e calcula médias e boletim de forma auditável, sem as quebras de referência da planilha que substitui.

## O problema

A planilha `CHAMADA 4ºB - 2026.xlsx` sustenta 1 turma, 12 alunos, 4 bimestres, 6 disciplinas, 202 dias letivos e cerca de 800 objetivos. Ela faz toda a integração por referência de célula, e isso gera três problemas:

| Problema | Evidência na planilha | Como o sistema resolve |
| --- | --- | --- |
| Quebra de referência | O boletim exibe `Verificar nome` e carrega aluna de outra turma (`3ºA`) | Relacionamentos por UUID; desativação lógica (RN-09) |
| Nota deprimida | Geografia 4º bim: 2 `A` em 46 objetivos, sendo 43 nunca trabalhados, resulta em nota 0,43 | Estado `NAV` distinto de `NA`; cobertura ao lado da nota; critério de denominador configurável pela escola, com padrão igual à planilha ([ADR-0009](../arquitetura/adr/0009-criterios-de-calculo-configuraveis.md)) |
| Uso individual | Um arquivo, uma máquina | Web multiusuário, isolamento por vínculo, auditoria, backup |

## Objetivos e indicadores

| # | Objetivo | Indicador |
| --- | --- | --- |
| 1 | Registrar sem quebra de integridade | Zero referências inválidas; excluir aluno não afeta os demais |
| 2 | Espaço isolado por professor | Professor vê só as turmas em que leciona, sem configuração manual |
| 3 | Evidências anexadas | Objetivo aceita anexos; galeria por objetivo, bimestre e turma |
| 4 | Cadastro livre de objetivos | Professor cria, edita, reordena e desativa sem apoio técnico |
| 5 | Médias e boletim automáticos e auditáveis | Boletim reproduz a planilha no 1º e no 3º bimestre de 2026 |
| 6 | Lançamento rápido | Chamada de uma turma em até 30 s |

## Personas

| Persona | Contexto de uso | O que importa |
| --- | --- | --- |
| **Professora regente** (usuária primária) | Abre o sistema em sala, de tablet na mão, antes da aula | Chamada em 30 s; grade de avaliação que espelha a planilha; nada entre o login e a grade |
| **Professor especialista** (Inglês, Ed. Física) | Avalia objetivos só da sua disciplina, **já na Fase 1** (D-16) | Ver apenas o que leciona; não lança chamada |
| **Coordenação pedagógica** | Consulta turmas, emite boletins, acompanha indicadores | Visão de todas as turmas; alertas; boletins em lote |
| **Administrador** | Responsável técnico ou secretaria | Usuários, disciplinas, ano letivo, parâmetros, backup |

Perfis do Lastro (operador financeiro, gestor, secretaria, direção, responsável, contador) entram só quando o módulo financeiro for construído.

## Escopo do Alcance

**Dentro:** autenticação; ano letivo e calendário; turmas, alunos e vínculos; chamada; conteúdo diário; catálogo e objetivos da turma; avaliação em três estados; anexos; médias, boletim e PDF; relatórios; análise pedagógica (G1–G12); administração; carga da planilha de 2026; modalidades de avaliação por objetivos, por notas e mista; grade horária das turmas por disciplina (ADR-0015); contraturno, com atividades, inscrições e registro de presença, sem nota e sem valores (ADR-0016).

**Fora:**

| Item | Motivo |
| --- | --- |
| Portal de pais e alunos (pedagógico) | Muda o perfil de segurança e exige consentimento formal |
| Nota numérica digitada diretamente | Contradiz o modelo. A modalidade "por notas" usa instrumentos, não nota final digitada |
| Diário de classe com valor legal | Exige conformidade com a secretaria de educação |
| Integração com sistema acadêmico | Nenhum sistema foi informado |
| Mensageria com responsáveis | Projeto próprio |
| App nativo | Web responsiva atende o tablet |

## Premissas e restrições-chave

- Quatro bimestres; os dias letivos são definidos pela escola, não calculados.
- Um aluno pertence a uma turma por ano letivo. Uma turma tem exatamente um regente.
- Volume pequeno: dezenas de turmas, centenas de alunos. **Não há requisito de escala horizontal.**
- **Restrição dura:** a nota calculada reproduz exatamente a planilha nos bimestres encerrados, sob pena de rejeição.
- A interface precisa funcionar em tablet de 10", em retrato e em paisagem.
- Somente português do Brasil.
- LGPD com dados de menores.

## Lastro em uma frase

Módulo financeiro escolar vendido à parte. Funciona sozinho ou acoplado ao Alcance, sem nunca escrever no núcleo pedagógico, sem expor dívida ao professor e sem permitir sanção pedagógica por inadimplência. Ver [roadmap.md](roadmap.md) para quando entra.
