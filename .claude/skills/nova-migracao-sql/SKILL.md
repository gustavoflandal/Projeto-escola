---
name: nova-migracao-sql
description: Como criar uma migração de banco (golang-migrate, PostgreSQL 16) no padrão do Alcance, com nomes em português, restrições de unicidade, desativação lógica, auditoria e down reversível. Use ao criar ou alterar tabelas, índices ou restrições.
---

# Nova migração SQL

Referências: `docs/arquitetura/modelo-de-dados.md`, ADR-0005, especificação, "RN-10 · Unicidade" e "Índices".

## Arquivos
```
migracoes/NNNNNN_<verbo>_<objeto>.up.sql
migracoes/NNNNNN_<verbo>_<objeto>.down.sql
```
`NNNNNN` é o próximo número sequencial com 6 dígitos (veja o maior existente com `ls migracoes`). Exemplos: `000004_criar_chamada`, `000011_adicionar_fechamento`.

## Modelo

```sql
-- 000004_criar_chamada.up.sql
-- RF-CHA-01..05, RN-10 (aluno + dia letivo), CT-31, CT-33
CREATE TYPE estado_chamada AS ENUM ('P', 'F', 'FJ');

CREATE TABLE chamada (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    dia_letivo_id  uuid NOT NULL REFERENCES dia_letivo(id),
    aluno_id       uuid NOT NULL REFERENCES aluno(id),
    estado         estado_chamada NOT NULL,
    justificativa  varchar(300),
    lancado_por    uuid NOT NULL REFERENCES usuario(id),
    lancado_em     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_chamada_dia_aluno UNIQUE (dia_letivo_id, aluno_id),
    CONSTRAINT ck_chamada_fj_justificativa CHECK (estado <> 'FJ' OR justificativa IS NOT NULL)
);
CREATE INDEX ix_chamada_aluno_estado ON chamada (aluno_id, estado);
```

```sql
-- 000004_criar_chamada.down.sql
DROP TABLE IF EXISTS chamada;
DROP TYPE IF EXISTS estado_chamada;
```

## Checklist
- [ ] Comentário no topo com os requisitos e CTs atendidos
- [ ] `snake_case`, português, singular; PK `uuid DEFAULT gen_random_uuid()`
- [ ] Toda FK com índice (a de prefixo de uma `UNIQUE` composta já serve)
- [ ] Unicidades da RN-10 como `UNIQUE`; "entre ativos" via `CREATE UNIQUE INDEX ... WHERE ativo`
- [ ] Entidade com histórico tem `ativo boolean NOT NULL DEFAULT true`, sem `ON DELETE CASCADE`
- [ ] `CHECK` para regras locais (enum, obrigatoriedade condicional, limites)
- [ ] `date` para datas letivas; `timestamptz` para momentos
- [ ] Dinheiro (Lastro): `bigint` em centavos; **nunca** `float`/`real`/`double precision`/`money`
- [ ] Nota congelada: `numeric` com folga para a escala e as casas do perfil (ADR-0017; não fixe 0 a 10 em `CHECK`), nula = traço; o fechamento guarda a versão do perfil
- [ ] Nada de "bimestre" em nome novo de tabela ou coluna: use `periodo` (M7); quantidade de períodos vem do perfil, sem `CHECK (numero BETWEEN 1 AND 4)`
- [ ] `down` desfaz exatamente o `up`
- [ ] Nada de dados reais em migração de semente

## Validar
```
make migrate-up && make migrate-down && make migrate-up
```
(ou `migrate -path migracoes -database "$ALCANCE_BANCO_URL" up` / `down 1`). Rode os testes de integração depois.

## Nunca
- Editar uma migração já aplicada em homologação ou produção: crie outra.
- Implementar fórmula de nota em view ou função SQL (ADR-0002).
- Conceder `UPDATE`/`DELETE` na tabela `auditoria` ao papel da aplicação.
