-- Migração 000018: frequência congelada no fechamento (M8b, ADR-0019, D-72 B, D-73 B, RN-05).
-- Guarda as CONTAGENS da chamada no fechamento (aulas dadas, F e FJ), nunca o percentual: ele é refeito pelo
-- pacote calculo, como a nota do período fechado. Somente inserção, como nota_fechada: a reabertura não apaga,
-- e o novo fechamento grava linhas novas sob o novo fechamento_id.
--
-- escopo 'disciplina': aulas com turma_disciplina_id igual ao do fechamento.
-- escopo 'turma': aulas sem disciplina (turma com regente). Linha ausente = 0 aula dada no escopo.
-- Entram todos os alunos com chamada no escopo e no período, ativos ou não.

CREATE TABLE frequencia_fechada (
    fechamento_id         uuid        NOT NULL REFERENCES fechamento(id),
    aluno_id              uuid        NOT NULL REFERENCES aluno(id),
    escopo                varchar(10) NOT NULL,
    aulas_dadas           integer     NOT NULL,
    faltas_injustificadas integer     NOT NULL,
    faltas_justificadas   integer     NOT NULL,
    PRIMARY KEY (fechamento_id, aluno_id, escopo),
    CONSTRAINT ck_frequencia_fechada_escopo CHECK (escopo IN ('disciplina', 'turma')),
    CONSTRAINT ck_frequencia_fechada_aulas CHECK (aulas_dadas > 0),
    CONSTRAINT ck_frequencia_fechada_faltas CHECK (
        faltas_injustificadas >= 0 AND faltas_justificadas >= 0
        AND faltas_injustificadas + faltas_justificadas <= aulas_dadas)
);
CREATE INDEX ix_frequencia_fechada_aluno ON frequencia_fechada (aluno_id);

-- D-73: os fechamentos que já existem congelam o valor atual. Só os 'fechado'; os reabertos são histórico.
-- É a mesma agregação de ContagensParaFechamento (repositório).
INSERT INTO frequencia_fechada (fechamento_id, aluno_id, escopo, aulas_dadas,
                                faltas_injustificadas, faltas_justificadas)
SELECT f.id, c.aluno_id,
       CASE WHEN a.turma_disciplina_id IS NULL THEN 'turma' ELSE 'disciplina' END,
       COUNT(*),
       COUNT(*) FILTER (WHERE c.estado = 'F'),
       COUNT(*) FILTER (WHERE c.estado = 'FJ')
FROM fechamento f
JOIN turma_disciplina td ON td.id = f.turma_disciplina_id
JOIN dia_letivo dl ON dl.turma_id = td.turma_id AND dl.periodo_id = f.periodo_id AND dl.letivo
JOIN aula a ON a.dia_letivo_id = dl.id
           AND (a.turma_disciplina_id = f.turma_disciplina_id OR a.turma_disciplina_id IS NULL)
JOIN chamada c ON c.aula_id = a.id
WHERE f.situacao = 'fechado'
GROUP BY f.id, c.aluno_id, (a.turma_disciplina_id IS NULL);

-- Somente inserção no banco, e não só por convenção (revisão do bloco 1, M-8): UPDATE, DELETE e TRUNCATE falham
-- (o TRUNCATE, também o em cascata a partir de fechamento, como na auditoria; revisão do bloco 2, M-2).
-- A reabertura não apaga linhas; o novo fechamento grava linhas novas sob o novo fechamento_id.
CREATE FUNCTION frequencia_fechada_so_insercao() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'frequencia_fechada aceita apenas inserção (%)', TG_OP
        USING ERRCODE = 'integrity_constraint_violation';
END;
$$;
CREATE TRIGGER tg_frequencia_fechada_so_insercao
    BEFORE UPDATE OR DELETE ON frequencia_fechada
    FOR EACH ROW EXECUTE FUNCTION frequencia_fechada_so_insercao();
CREATE TRIGGER tg_frequencia_fechada_sem_truncate
    BEFORE TRUNCATE ON frequencia_fechada
    FOR EACH STATEMENT EXECUTE FUNCTION frequencia_fechada_so_insercao();
