-- ADR-0014: turma com regente (1º ao 5º ano) ou com um professor por
-- disciplina (6º ao 9º ano). As turmas existentes continuam com regente.
CREATE TYPE organizacao_turma AS ENUM ('unidocente', 'por_disciplina');

ALTER TABLE turma
    ADD COLUMN organizacao organizacao_turma NOT NULL DEFAULT 'unidocente',
    ALTER COLUMN regente_id DROP NOT NULL,
    -- Turma com regente precisa dele; turma por disciplina não tem regente.
    ADD CONSTRAINT ck_turma_regente CHECK ((organizacao = 'unidocente') = (regente_id IS NOT NULL));
