-- Migração 000007: fechamento de bimestre e nota congelada (RN-05, marco M3).

-- fechamento: congela a nota de uma disciplina × turma × bimestre.
-- A unicidade parcial (WHERE situacao = 'fechado') garante no máximo um
-- fechamento ativo por vínculo + bimestre. O histórico completo é preservado.
CREATE TABLE fechamento (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    turma_disciplina_id uuid        NOT NULL REFERENCES turma_disciplina(id),
    bimestre_id         uuid        NOT NULL REFERENCES bimestre(id),
    situacao            text        NOT NULL DEFAULT 'fechado'
                                    CHECK (situacao IN ('fechado', 'reaberto')),
    fechado_por         uuid        NOT NULL REFERENCES usuario(id),
    fechado_em          timestamptz NOT NULL,
    reaberto_por        uuid        REFERENCES usuario(id),
    reaberto_em         timestamptz
);

-- Índice parcial: no máximo um fechamento ativo por vínculo × bimestre.
CREATE UNIQUE INDEX ix_fechamento_ativo
    ON fechamento (turma_disciplina_id, bimestre_id)
    WHERE situacao = 'fechado';

-- nota_fechada: snapshot calculado no momento do fechamento (somente inserção,
-- como a tabela auditoria). Para alterar, reabre e fecha de novo (RN-05 item 5).
CREATE TABLE nota_fechada (
    fechamento_id        uuid        NOT NULL REFERENCES fechamento(id),
    aluno_id             uuid        NOT NULL REFERENCES aluno(id),
    nota                 numeric(4,1),        -- null quando avaliados = 0 (D-15)
    nota_exata           numeric(10,4),
    atingidos            integer     NOT NULL,
    avaliados            integer     NOT NULL,
    cadastrados          integer     NOT NULL,
    criterio_denominador text        NOT NULL, -- guarda o critério no fechamento (ADR-0009 §5)
    PRIMARY KEY (fechamento_id, aluno_id)
);
