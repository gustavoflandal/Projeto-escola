-- Migração 000006: objetivos de aprendizagem e grade de avaliação (marco M3).

-- objetivo_catalogo: catálogo reutilizável da escola.
CREATE TABLE objetivo_catalogo (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    disciplina_id uuid        REFERENCES disciplina(id),
    descricao     varchar(500) NOT NULL,
    referencia    varchar(20),
    ativo         boolean     NOT NULL DEFAULT true,
    criado_por    uuid        NOT NULL REFERENCES usuario(id),
    criado_em     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX ix_objetivo_catalogo_disciplina ON objetivo_catalogo (disciplina_id);

-- objetivo_turma: objetivos de uma disciplina × turma × bimestre.
CREATE TABLE objetivo_turma (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    turma_disciplina_id uuid        NOT NULL REFERENCES turma_disciplina(id),
    bimestre_id         uuid        NOT NULL REFERENCES bimestre(id),
    catalogo_id         uuid        REFERENCES objetivo_catalogo(id),
    descricao           varchar(500) NOT NULL,
    referencia          varchar(20),
    ordem               integer     NOT NULL,
    ativo               boolean     NOT NULL DEFAULT true,
    criado_por          uuid        NOT NULL REFERENCES usuario(id),
    criado_em           timestamptz NOT NULL DEFAULT now(),
    atualizado_por      uuid        REFERENCES usuario(id),
    atualizado_em       timestamptz
);

CREATE INDEX ix_objetivo_turma_ordem ON objetivo_turma (turma_disciplina_id, bimestre_id, ordem);

-- avaliacao: estado por objetivo × aluno (A/NA/NAV).
-- Par (objetivo_turma_id, aluno_id) é único; NAV é o estado implícito quando
-- não há linha — o serviço só persiste avaliações efetivamente gravadas.
CREATE TABLE avaliacao (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    objetivo_turma_id uuid        NOT NULL REFERENCES objetivo_turma(id),
    aluno_id          uuid        NOT NULL REFERENCES aluno(id),
    estado            text        NOT NULL DEFAULT 'NAV'
                                  CHECK (estado IN ('A', 'NA', 'NAV')),
    observacao        varchar(500),
    avaliado_por      uuid        REFERENCES usuario(id),
    avaliado_em       timestamptz,
    UNIQUE (objetivo_turma_id, aluno_id)
);

CREATE INDEX ix_avaliacao_objetivo   ON avaliacao (objetivo_turma_id, aluno_id);
CREATE INDEX ix_avaliacao_aluno_estado ON avaliacao (aluno_id, estado);
