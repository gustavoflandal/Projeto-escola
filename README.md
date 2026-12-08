<p align="center">
  <img src="docs/projeto-alcance/projeto-visual/alcance-logos/alcance-horizontal-claro.svg" alt="Alcance" width="268">
</p>

<p align="center"><em>Cada objetivo, cada aluno, cada dia.</em></p>

# Alcance

Sistema web de registro pedagógico por objetivos de aprendizagem, para escolas de ensino fundamental.

O Alcance substitui uma planilha de chamada e avaliação, `CHAMADA 4ºB - 2026.xlsx`, por uma aplicação multiusuário. Ele preserva o método de trabalho da professora e elimina três problemas da planilha:

1. **Quebra de referência.** Na planilha, excluir uma linha corrompe médias e boletim. No sistema, as avaliações se ligam por identificador.
2. **Nota sem contexto.** O sistema separa "não atingido" (`NA`) de "ainda não avaliado" (`NAV`), mostra a cobertura do bimestre ao lado da nota e deixa a escola escolher o critério de cálculo, com padrão igual ao da planilha ([ADR-0009](docs/arquitetura/adr/0009-criterios-de-calculo-configuraveis.md)).
3. **Uso individual.** O sistema oferece acesso simultâneo, isolamento por professor, auditoria e cópia de segurança.

## Status

🟢 **Fase 1 em construção.** Os marcos M0 (fundação), M1 (estrutura escolar), M2 (chamada e conteúdo diário), M3 (objetivos e avaliação), M3b (contraturno), M4 (anexos pedagógicos), M5 (médias, boletim e análise) e a ajuda contextual estão implementados. Falta fechar o M6: o extrator da planilha existe (H-601), mas a homologação com a planilha real ainda não foi feita (H-602 a H-604). A Fase 1 deve ficar pronta, no máximo, até o início do ano letivo de 2027.

As telas de cada marco estão em [docs/telas/](docs/telas/README.md) — com a ressalva de [sete capturas que mostram a tela errada](docs/engenharia/ferramenta-de-telas.md). O que ainda está em aberto está nas [decisões](docs/produto/decisoes-pendentes.md) e no [backlog da Fase 1](docs/produto/backlog-fase-1.md).

> A documentação é o pilar mestre do projeto: tudo é registrado em [`docs/`](docs/README.md), organizado em subpastas.

## Produtos

| Produto | Papel | Situação |
| --- | --- | --- |
| **Alcance** | Registro pedagógico: chamada, objetivos, avaliação, anexos, médias, boletim, análise | Fase 1 em construção (M0–M5 e M3b prontos) |
| **Lastro** | Financeiro escolar acoplável: contratos, parcelas, cobrança, inadimplência | Especificado; começa depois do Alcance |

Os dois são produtos independentes, cada um com banco e binário próprios, e compartilham um único sistema de design. *Alcance mede o avanço, Lastro sustenta a operação.*

## Funcionalidades da Fase 1

- Autenticação com sessão segura e recuperação de senha
- Ano letivo, bimestres e calendário de dias letivos por turma
- Turmas, alunos e vínculo professor × turma × disciplina
- Chamada do dia em até 30 segundos ("Todos presentes" + exceções), com salvamento automático
- Conteúdo diário
- Objetivos de aprendizagem: cadastro, cadastro em lote, reordenação, desativação
- Grade de avaliação objetivo × aluno com três estados (`A`, `NA`, `NAV`)
- Anexos de evidência em objetivos
- Médias e boletim em tela e em PDF, sempre calculados e nunca digitados
- Carga inicial da planilha de 2026, com conferência das 144 notas já apuradas

## Stack

| Camada | Tecnologia |
| --- | --- |
| Backend | Go, `chi`, `pgx`, `golang-migrate` |
| Banco | PostgreSQL 16 |
| Frontend | React, TypeScript, Vite |
| Infraestrutura | Docker (aplicação, PostgreSQL e proxy reverso com TLS) |

As justificativas estão em [ADR-0001](docs/arquitetura/adr/0001-monolito-go-react-postgres.md).

## Estrutura do repositório

```
.
├── CLAUDE.md                 guia para o Claude Code (regras inegociáveis, fluxo)
├── README.md
├── .claude/
│   ├── agents/               equipe de agentes especializados
│   └── skills/               fluxos de trabalho reutilizáveis
└── docs/
    ├── README.md             índice da documentação
    ├── projeto-alcance/      especificação canônica e projeto visual (fontes)
    ├── produto/              visão, roadmap, backlog da Fase 1, decisões pendentes
    ├── arquitetura/          visão geral, modelo de dados, API, segurança, ADRs
    ├── design/               tokens de design e guia de implementação visual
    ├── qualidade/            estratégia de testes, definição de pronto
    ├── migracao/             plano de carga da planilha de 2026
    ├── engenharia/           convenções e ambiente de desenvolvimento
    └── rastreabilidade.md    requisito → tela → endpoint → teste
```

O código vive em `cmd/`, `internal/`, `migracoes/` e `web/`, conforme [docs/arquitetura/visao-geral.md](docs/arquitetura/visao-geral.md). A landing page pública está em `landing-page/` ([D-38](docs/produto/decisoes-pendentes.md#d-38--landing-page-do-alcance-)).

## Por onde começar

| Você quer… | Leia |
| --- | --- |
| Entender o produto | [docs/produto/visao-e-escopo.md](docs/produto/visao-e-escopo.md) |
| Ver o que será construído primeiro | [docs/produto/backlog-fase-1.md](docs/produto/backlog-fase-1.md) |
| Entender a arquitetura | [docs/arquitetura/visao-geral.md](docs/arquitetura/visao-geral.md) |
| Conhecer as regras de cálculo | [Especificação, seção "Regras de negócio e fórmulas"](docs/projeto-alcance/Especificacao-Sistema-Alcance.md) |
| Preparar a máquina | [docs/engenharia/ambiente-de-desenvolvimento.md](docs/engenharia/ambiente-de-desenvolvimento.md) |
| Saber o que ainda está em aberto | [docs/produto/decisoes-pendentes.md](docs/produto/decisoes-pendentes.md) |

## Desenvolvimento assistido por IA

O repositório já traz uma equipe de agentes e um conjunto de skills para o Claude Code. As regras de trabalho estão no [CLAUDE.md](CLAUDE.md).

| Agentes | Skills |
| --- | --- |
| `arquiteto`, `analista-requisitos`, `dev-backend-go`, `dev-frontend-react`, `dba-postgres`, `guardiao-calculo`, `qa-testes`, `seguranca-lgpd`, `migracao-planilha`, `revisor-design-a11y`, `especialista-lastro` | `consultar-especificacao`, `implementar-requisito`, `regras-de-calculo`, `checklist-autorizacao`, `nova-migracao-sql`, `componente-grade`, `nova-adr`, `revisao-pr` |

## Privacidade

O sistema trata dados pessoais de crianças. Toda decisão de projeto segue a LGPD (Lei 13.709/2018), no melhor interesse do menor. Os detalhes estão em [docs/arquitetura/seguranca-e-lgpd.md](docs/arquitetura/seguranca-e-lgpd.md).

**A planilha original em `docs/projeto-alcance/` contém dados reais de alunos. Não a publique em repositório público.**
