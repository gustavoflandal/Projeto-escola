# Contrato do Marco M3b — Contraturno

> **Nota (2026-11-13, M7):** "bimestre" neste contrato corresponde a **período** no código, no banco e na API ([ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md)).

> Escrito antes do código, em 2026-10-27.
> Derivado de: [ADR-0016](../adr/0016-contraturno.md), [backlog H-M3b](../../produto/backlog-fase-1.md),
> decisões D-26 a D-32 (todas resolvidas).

## 1. Objetivo

Registrar a presença de alunos nas atividades extracurriculares do contraturno. Não gera nota, não afeta
a frequência escolar (RN-07), não entra no boletim nem na reprovação por frequência.

## 2. Regras de negócio

- O contraturno funciona **nos mesmos dias letivos** da escola (D-32a); sem calendário próprio.
- Os estados de presença são apenas **P** (presente) e **F** (falta) — sem FJ (D-32d).
- A **coordenação** vê presença e observações de todos os alunos em todas as atividades (D-32b).
- O **instrutor** vê apenas as atividades em que é responsável e, delas, apenas o nome dos
  participantes (ADR-0016). Não vê turmas regulares, notas, contatos de responsáveis.
- A **regente** não acessa o contraturno diretamente (D-32b).
- **Horário livre** registra presença como qualquer outra atividade (D-32c).
- Exclusão lógica: nenhum registro com histórico é removido fisicamente (ADR-0005).
- Toda gravação gera auditoria (regra §7).

## 3. Perfil `instrutor`

Novo perfil adicionado ao enum `perfil` da tabela `usuario` e ao domínio Go.
- Criado pela administração (RF-ADM-01 já contempla qualquer perfil).
- Só enxerga atividades em que é `responsavel_id` → 404 para as demais (ADR-0004).
- Não tem acesso a nenhuma rota das turmas regulares.

## 4. Modelo de dados

```sql
-- Matrícula no programa de contraturno
contraturno_matricula (
    id, aluno_id FK aluno, inicio DATE, fim DATE nullable,
    criado_por FK usuario, criado_em, excluido_em
)

-- Atividade extracurricular (skate, futebol, reforço, horário livre…)
contraturno_atividade (
    id, nome varchar(120), descricao text nullable,
    responsavel_id FK usuario,  -- instrutor ou professor
    dias_semana smallint[],     -- 0=dom, 1=seg … 6=sab
    hora_inicio TIME, hora_fim TIME,
    ativa boolean,
    criado_por FK usuario, criado_em, excluido_em
)

-- Inscrição em atividade específica (para os que optam por ela)
contraturno_inscricao (
    id, matricula_id FK contraturno_matricula, atividade_id FK contraturno_atividade,
    inicio DATE, fim DATE nullable,
    criado_por FK usuario, criado_em, excluido_em
)

-- Encontro (ocorrência de uma atividade num dia letivo)
contraturno_encontro (
    id, atividade_id FK contraturno_atividade, data DATE,
    UNIQUE (atividade_id, data), excluido_em
)

-- Presença por aluno num encontro
contraturno_presenca (
    id, encontro_id FK contraturno_encontro, aluno_id FK aluno,
    estado CHAR(1) CHECK (estado IN ('P','F')),
    observacao text nullable,
    lancado_por FK usuario, lancado_em,
    UNIQUE (encontro_id, aluno_id)
)
```

## 5. Permissões por perfil

| Ação | Admin | Coordenação | Professor | Instrutor |
|---|---|---|---|---|
| Criar/editar atividade | ✓ | ✓ | — | — |
| Matricular aluno no contraturno | ✓ | ✓ | — | — |
| Inscrever aluno em atividade | ✓ | ✓ | — | — |
| Listar atividades | ✓ | ✓ todas | — | Só as suas |
| Listar participantes | ✓ | ✓ | — | Só nome (sem contatos) |
| Registrar presença/observação | ✓ | ✓ | — | Só as suas |
| Ver presença e observações | ✓ | ✓ | — | Só as suas |

## 6. API REST

```
# Atividades
GET    /api/v1/contraturno/atividades
POST   /api/v1/contraturno/atividades
GET    /api/v1/contraturno/atividades/:id
PATCH  /api/v1/contraturno/atividades/:id

# Encontros (gerados automaticamente ao listar ou registrar presença)
GET    /api/v1/contraturno/atividades/:id/encontros
GET    /api/v1/contraturno/atividades/:id/encontros/:encontroId
PUT    /api/v1/contraturno/atividades/:id/encontros/:encontroId/presencas   (idempotente, batch)

# Matrículas e inscrições (coordenação/admin)
GET    /api/v1/contraturno/matriculas
POST   /api/v1/contraturno/matriculas
DELETE /api/v1/contraturno/matriculas/:id
POST   /api/v1/contraturno/inscricoes
DELETE /api/v1/contraturno/inscricoes/:id
```

## 7. Telas

| Tela | Rota | Perfil |
|---|---|---|
| Lista de atividades + painel do instrutor | `/contraturno/atividades` | Coord, Instrutor |
| Grade de presença de um encontro | `/contraturno/atividades/:id/encontros/:encontroId` | Coord, Instrutor |
| Painel da coordenação (matrículas e inscrições) | `/contraturno/matriculas` | Coord |

## 8. O que este marco **não** inclui

- Nota ou avaliação de desempenho no contraturno.
- Frequência do contraturno no boletim ou no resultado final.
- Eventos para o Lastro (reservados para a Fase 2, ADR-0016).
- Exportação/relatórios (Fase 2).
