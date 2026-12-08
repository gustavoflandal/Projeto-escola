# 0001 · Monólito em Go, React e PostgreSQL

- **Situação:** Aceita
- **Data:** 2026-10-26
- **Origem:** Especificação, "Arquitetura › Stack recomendada"; D-12

## Contexto

O volume é pequeno: dezenas de turmas, centenas de alunos, dezenas de milhares de avaliações por ano (RNF-05: 50 turmas, 1.500 alunos, 500 mil avaliações). Pode ser preciso operar em infraestrutura da própria escola, sem equipe de operação. As grades são densas, com salvamento otimista, e precisam funcionar em tablet.

## Decisão

- **Monólito** com API REST (`/api/v1`) e SPA, implantado como um binário que também serve os arquivos estáticos do frontend.
- **Go (≥ 1.22)** com `chi` (roteamento) e `pgx` (PostgreSQL); migrações com `golang-migrate`.
- **PostgreSQL 16**, aproveitando restrições de unicidade, índices parciais, FKs e `jsonb` para a auditoria.
- **React + TypeScript + Vite**; CSS com variáveis de tema, sem framework de UI pesado.
- PDF gerado no servidor a partir de template HTML, para que o boletim impresso seja idêntico ao da tela.
- Log estruturado em JSON + métricas Prometheus.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Node + TypeScript no backend | Aceitável (linguagem única), mas exige runtime na máquina da escola; Go entrega um binário único |
| Microsserviços | Complexidade operacional sem ganho no volume previsto |
| Framework de UI completo (MUI, Ant) | Peso em tablet e conflito com o sistema de design próprio |
| SQLite | Sem concorrência adequada para 30 professores simultâneos (RNF-06) e com restrições mais fracas |

## Consequências

- **Positivas:** implantação trivial (binário + banco), baixo consumo, tipagem forte nas duas pontas.
- **Negativas:** duas linguagens na equipe; o cliente TypeScript da API precisa ser mantido em sincronia com o servidor (gerar a partir de OpenAPI ou testar o contrato).
- **Código:** estrutura de pastas em [../visao-geral.md](../visao-geral.md).
