# Documentação — Projeto Alcance

Índice de toda a documentação. Os documentos-fonte foram escritos pelo produto. Os demais são derivados deles para viabilizar o início do desenvolvimento.

> **A documentação é o pilar mestre do projeto.** Tudo o que se decide, descobre ou muda é registrado aqui, de forma clara, na subpasta do tema. Se não está em `docs/`, não foi decidido.

## Regras da documentação

1. **Tudo dentro de `docs/`, em subpastas por tema.** Fora de `docs/` ficam só o `README.md` e o `CLAUDE.md` da raiz e os arquivos de configuração dos agentes em `.claude/`.
2. **Onde cada coisa vai:**

| Tipo de conteúdo | Subpasta | Nome do arquivo |
| --- | --- | --- |
| Especificação original (fonte) | `projeto-alcance/` | não alterar; correções vão para ADR ou decisões |
| Visão, roadmap, backlog | `produto/` | nome do assunto |
| Pergunta aberta ou decisão de produto | `produto/decisoes-pendentes.md` | item `D-nn` |
| Entrevista, reunião, alinhamento | `produto/entrevistas/` | `AAAA-MM-DD-assunto.md` |
| Arquitetura, dados, API, segurança | `arquitetura/` | nome do assunto |
| Contrato de implementação de um marco | `arquitetura/marcos/` | `mN-assunto.md` |
| Capturas de tela (geradas) | `telas/` | `mN/` + `README.md` |
| Decisão estrutural | `arquitetura/adr/` | `NNNN-titulo.md` |
| Design e tokens | `design/` | — |
| Testes e critérios de qualidade | `qualidade/` | — |
| Revisão independente (segurança, design) | `qualidade/revisoes/` | `AAAA-MM-DD-tema-marco.md` |
| Carga e análise de dados legados | `migracao/` | — |
| Convenções, ambiente, operação | `engenharia/` | — |
| Plano de implementação de um marco (tarefa por tarefa) | `engenharia/planos/` | `AAAA-MM-DD-mN-assunto.md` |

3. **Todo documento derivado** começa indicando de onde deriva (`> Derivado de: …`).
4. **Toda decisão** registra data e origem (entrevista, análise, ADR).
5. **Identificadores sempre citados:** `RF-…`, `RN-…`, `RNF-…`, `CT-…`, `ADR-…`, `D-…`, `H-…`.
6. **Atualização na mesma entrega:** mudança de código que altera comportamento atualiza os documentos afetados no mesmo commit.
7. **Português do Brasil**, frases claras, tabelas para comparações, diagramas Mermaid quando ajudarem.
8. **Dados reais de alunos nunca** aparecem nos documentos. Use A01…A12.

## Hierarquia de autoridade

Quando dois documentos divergem, vale o de cima:

1. **ADRs aceitas** em [arquitetura/adr/](arquitetura/adr/) e **decisões 🟢** em [produto/decisoes-pendentes.md](produto/decisoes-pendentes.md). Registram o que foi decidido depois da especificação (ex.: a [ADR-0009](arquitetura/adr/0009-criterios-de-calculo-configuraveis.md) muda a RN-04).
2. **Fontes**, listadas abaixo.
3. **Derivados**: todo o resto desta pasta.

Encontrou divergência entre um derivado e uma fonte? Corrija o derivado. Divergência entre fontes vira item em [produto/decisoes-pendentes.md](produto/decisoes-pendentes.md).

## Fontes

| Documento | Conteúdo |
| --- | --- |
| [projeto-alcance/Especificacao-Sistema-Alcance.md](projeto-alcance/Especificacao-Sistema-Alcance.md) | **Especificação canônica do Alcance**: requisitos (RF), regras de negócio (RN), modalidades de avaliação, modelo de dados, arquitetura, interface, análise pedagógica, anexos, API, segurança, migração, RNF, plano de testes (CT), roadmap |
| [projeto-alcance/projeto-visual/Alcance-Projeto-Visual.md](projeto-alcance/projeto-visual/Alcance-Projeto-Visual.md) | Marca, tokens de cor, tipografia, espaçamento, estados visuais, acessibilidade |
| [projeto-alcance/projeto-visual/alcance-logos/](projeto-alcance/projeto-visual/alcance-logos/) | Arquivos da marca Alcance (SVG, PNG, JPG) |
| Módulo financeiro | [projeto-financeiro/](projeto-financeiro/README.md), neste repositório: especificação, adendos, estudos, plano e identidade histórica. É um módulo do Alcance ([ADR-0027](arquitetura/adr/0027-financeiro-modulo-do-alcance.md)), que substituiu a ADR-0007 e a ADR-0021 |
| `projeto-alcance/CHAMADA 4ºB -  2026.xlsx` | Planilha de origem, com **dados reais de alunos menores**. Base da migração e da conferência das notas |
| ~~projeto-alcance/Sistema de Registro Pedagógico — Especificação Completa.md~~ | **Superada.** Versão anterior da especificação, sem a seção "Modalidades de avaliação". Mantida só como histórico |

> **Atenção à colisão de prefixos:** o Alcance usa `RF-<MÓDULO>-nn` para requisitos funcionais. O módulo financeiro usa `RF-01`…`RF-10` para **regras de cálculo financeiro** e `RF-<SUB>-nn` para requisitos. Ao citar algo do financeiro, prefixe com `Fin:` (ex.: `Fin:RF-02`, `Fin:RF-CTR-01`). O prefixo `Lastro:`, usado até 2026-11-25, está descontinuado (ADR-0027).

## Derivados

### Produto
| Documento | Para quê |
| --- | --- |
| [produto/visao-e-escopo.md](produto/visao-e-escopo.md) | Resumo executivo, personas, escopo e fora de escopo |
| [produto/roadmap.md](produto/roadmap.md) | Fases do Alcance e do Lastro, critérios de saída e dependências |
| [produto/backlog-fase-1.md](produto/backlog-fase-1.md) | Épicos e histórias da Fase 1, ordem de construção em marcos |
| [produto/lacunas-landing-page.md](produto/lacunas-landing-page.md) | O que a landing promete e o sistema ainda não entrega, e o plano para fechar |
| [produto/inclusao-e-relatorio-de-retencao.md](produto/inclusao-e-relatorio-de-retencao.md) | Relatório de percurso individual do aluno com necessidade específica e justificativa de retenção à secretaria de educação (`RF-INC-`, `I-`); e as três lacunas do conselho de classe a resolver na T24 do M9 |
| [produto/conselho-de-classe.md](produto/conselho-de-classe.md) | Módulo de deliberação colegiada: sessão, composição derivada (vínculo + habilitação na gestão de usuários), dossiê da vida escolar, voto selado, paridade por aluno e ata (`RF-CON-`, `CC-`) |
| [produto/decisoes-pendentes.md](produto/decisoes-pendentes.md) | Decisões tomadas e perguntas abertas (D-01…D-18, L-01…L-06) |
| [produto/entrevistas/](produto/entrevistas/) | Registro das conversas de alinhamento com o responsável pelo produto |
| [produto/entrevistas/2026-10-26-alinhamento-inicial.md](produto/entrevistas/2026-10-26-alinhamento-inicial.md) | Alinhamento inicial: 25 perguntas e respostas em duas rodadas |
| [produto/entrevistas/2026-11-15-decisoes-m8.md](produto/entrevistas/2026-11-15-decisoes-m8.md) | Respostas às decisões D-64 a D-75 do M8 (alerta de frequência, justificativa do ajuste, ano encerrado, média do painel, frequência por aula e por disciplina) |
| [produto/entrevistas/2026-12-05-navegacao-e-composicao.md](produto/entrevistas/2026-12-05-navegacao-e-composicao.md) | Identidade do portfólio, composição da interface e navegação por módulos: o que foi medido no código, o que foi decidido e o que foi descartado |

### Arquitetura
| Documento | Para quê |
| --- | --- |
| [arquitetura/visao-geral.md](arquitetura/visao-geral.md) | Camadas, estrutura de pastas, fluxo de uma requisição, cálculo único |
| [arquitetura/modelo-de-dados.md](arquitetura/modelo-de-dados.md) | Diagrama ER, chaves únicas, índices e convenções de esquema |
| [arquitetura/api.md](arquitetura/api.md) | Convenções REST, envelope de erro, catálogo de endpoints |
| [arquitetura/seguranca-e-lgpd.md](arquitetura/seguranca-e-lgpd.md) | Checklist de segurança, autorização por vínculo, LGPD |
| [arquitetura/adr/](arquitetura/adr/) | Registro de decisões arquiteturais |
| [arquitetura/marcos/](arquitetura/marcos/) | Contrato de implementação de cada marco (modelo, permissões, API, telas) |
| [arquitetura/marcos/m7-bimestre-para-periodo.md](arquitetura/marcos/m7-bimestre-para-periodo.md) | Contrato do M7: bimestre passa a período (banco, API, código), sem mudar comportamento |
| [arquitetura/marcos/m7b-motor-de-auditoria.md](arquitetura/marcos/m7b-motor-de-auditoria.md) | Contrato do M7b: motor de auditoria (ADR-0018): captura configurável, mínimo obrigatório, cadeia de integridade, telas e medição P6 |
| [arquitetura/marcos/m8-perfil-de-avaliacao.md](arquitetura/marcos/m8-perfil-de-avaliacao.md) | Contrato do M8 (**implementado**, com a seção "Situação"): perfil de avaliação por ano letivo (ADR-0017): cálculo em duas etapas, média final, D-42, ajustes por série, travamento, ajuste da nota final (D-43) e garantia do modelo Brasil |
| [arquitetura/marcos/m8b-frequencia-por-disciplina.md](arquitetura/marcos/m8b-frequencia-por-disciplina.md) | Contrato do M8b (**implementado**, com a seção "Situação"; [ADR-0019](arquitetura/adr/0019-frequencia-por-disciplina.md)): frequência por disciplina (D-72), reprovação pela frequência total (D-75), frequência congelada no fechamento (D-73) e alertas por risco (D-74) |
| [arquitetura/marcos/m9-avaliacao-por-prova.md](arquitetura/marcos/m9-avaliacao-por-prova.md) | Contrato do M9 (**M9a implementado em 2026-11-19**, com a seção "Situação"; M9b e M9c a implementar; [ADR-0020](arquitetura/adr/0020-avaliacao-por-prova-na-fase-1.md)): avaliação por prova em três entregas. M9a: modalidade por período, instrumentos, grade de notas, ausência, mista e fechamento; M9b: recuperação e exame final; M9c: promovido com pendência (D-44) e informe descritivo (D-45). Perguntas D-81 a D-88 |
| [arquitetura/marcos/m23-navegacao-e-composicao.md](arquitetura/marcos/m23-navegacao-e-composicao.md) | Contrato do M23 (**a implementar**; [ADR-0030](arquitetura/adr/0030-navegacao-por-modulos.md)): navegação em três níveis a partir de um registro de módulos, autoatendimento na área da pessoa, e a composição da interface — linha com régua, célula de estado assinatura, tabela com régua, barra de contexto. Precede os módulos novos |

### Design
| Documento | Para quê |
| --- | --- |
| [design/README.md](design/README.md) | Guia de implementação do projeto visual para o frontend |
| [design/tokens.json](design/tokens.json) | Tokens de design nos dois temas, em formato consumível |

### Qualidade
| Documento | Para quê |
| --- | --- |
| [qualidade/estrategia-de-testes.md](qualidade/estrategia-de-testes.md) | Pirâmide de testes, casos CT obrigatórios, metas de cobertura |
| [qualidade/definicao-de-pronto.md](qualidade/definicao-de-pronto.md) | Definição de preparado (DoR) e de pronto (DoD) |
| [qualidade/revisoes/](qualidade/revisoes/) | Revisões independentes (segurança, design) e a resolução de cada achado; a mais recente: [revisão geral da interface](qualidade/revisoes/2026-10-29-revisao-geral-interface.md) |

### Migração
| Documento | Para quê |
| --- | --- |
| [migracao/plano-migracao-planilha-2026.md](migracao/plano-migracao-planilha-2026.md) | Mapeamento aba → tabela, conversões, procedimento e aceite |
| [migracao/analise-planilha-2026.md](migracao/analise-planilha-2026.md) | Raio-X da planilha: blocos, lacunas, faltas por bimestre, gabarito real (anonimizado) |

### Engenharia
| Documento | Para quê |
| --- | --- |
| [engenharia/convencoes.md](engenharia/convencoes.md) | Nomenclatura, Go, TypeScript, SQL, Git, commits, PR |
| [engenharia/ambiente-de-desenvolvimento.md](engenharia/ambiente-de-desenvolvimento.md) | Portas, tarefas, variáveis de ambiente, testes de integração, CI e imagem |
| [engenharia/frontend.md](engenharia/frontend.md) | Stack, estrutura e comportamentos do frontend |
| [engenharia/ferramenta-de-telas.md](engenharia/ferramenta-de-telas.md) | Por que sete capturas mostravam a tela errada, o que foi corrigido e o que falta |
| [engenharia/ferramenta-equivalencia.md](engenharia/ferramenta-equivalencia.md) | Ferramenta que prova, pela API, que a refatoração do cálculo não mudou nenhuma nota do modelo Brasil (M8, 12.3) |
| [engenharia/planos/2026-11-13-m7-bimestre-para-periodo.md](engenharia/planos/2026-11-13-m7-bimestre-para-periodo.md) | Plano de implementação do M7, tarefa a tarefa |
| [engenharia/planos/2026-11-13-m7b-motor-de-auditoria.md](engenharia/planos/2026-11-13-m7b-motor-de-auditoria.md) | Plano de implementação do M7b, tarefa a tarefa |
| [engenharia/planos/2026-12-05-m23-navegacao-e-composicao.md](engenharia/planos/2026-12-05-m23-navegacao-e-composicao.md) | Plano de implementação do M23, tarefa a tarefa, com o prompt de início |

### Telas
| Documento | Para quê |
| --- | --- |
| [telas/README.md](telas/README.md) | Capturas de tela de cada marco, com dados fictícios, para validar sem executar |
| [modelos/](modelos/) | Imagens de referência enviadas pelo responsável (modelo de layout, contas de demonstração); só dados fictícios |

### Transversal
| Documento | Para quê |
| --- | --- |
| [rastreabilidade.md](rastreabilidade.md) | Requisito obrigatório → tela → endpoint → teste → situação |
