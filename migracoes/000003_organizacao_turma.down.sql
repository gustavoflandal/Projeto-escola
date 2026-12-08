-- Reverter exige que não haja turma por disciplina (regente_id voltaria a ser obrigatório).
ALTER TABLE turma
    DROP CONSTRAINT ck_turma_regente,
    ALTER COLUMN regente_id SET NOT NULL,
    DROP COLUMN organizacao;
DROP TYPE organizacao_turma;
