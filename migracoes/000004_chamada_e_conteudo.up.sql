-- Marco M2: chamada e conteúdo diário (docs/arquitetura/marcos/m2-chamada-e-conteudo.md).
-- A aula é a unidade de registro (ADR-0015): uma por dia na turma com regente;
-- as da grade horária na turma por disciplina (D-24).

-- Grade horária semanal, versionada pela data de início.
CREATE TABLE grade_horaria (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    turma_id       uuid NOT NULL REFERENCES turma(id),
    vigente_desde  date NOT NULL,
    criada_por     uuid NOT NULL REFERENCES usuario(id),
    criada_em      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_grade_horaria UNIQUE (turma_id, vigente_desde)
);

CREATE TABLE grade_horaria_item (
    grade_horaria_id     uuid NOT NULL REFERENCES grade_horaria(id) ON DELETE CASCADE,
    dia_semana           smallint NOT NULL CHECK (dia_semana BETWEEN 1 AND 6), -- 1 = segunda
    ordem                smallint NOT NULL CHECK (ordem BETWEEN 1 AND 12),
    turma_disciplina_id  uuid NOT NULL REFERENCES turma_disciplina(id),
    PRIMARY KEY (grade_horaria_id, dia_semana, ordem)
);

-- Aula gravada: criada na primeira chamada ou conteúdo; guarda a disciplina do dia.
CREATE TABLE aula (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    dia_letivo_id        uuid NOT NULL REFERENCES dia_letivo(id),
    ordem                smallint NOT NULL CHECK (ordem BETWEEN 1 AND 12),
    turma_disciplina_id  uuid REFERENCES turma_disciplina(id), -- nulo na turma com regente
    criada_em            timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_aula UNIQUE (dia_letivo_id, ordem)
);

CREATE TYPE estado_chamada AS ENUM ('P', 'F', 'FJ');

CREATE TABLE chamada (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    aula_id        uuid NOT NULL REFERENCES aula(id),
    aluno_id       uuid NOT NULL REFERENCES aluno(id),
    estado         estado_chamada NOT NULL,
    justificativa  varchar(300),
    lancado_por    uuid NOT NULL REFERENCES usuario(id),
    lancado_em     timestamptz NOT NULL DEFAULT now(),
    -- CT-31: uma marcação por aluno e aula.
    CONSTRAINT uq_chamada UNIQUE (aula_id, aluno_id),
    -- RF-CHA-03: falta justificada exige motivo; os demais estados não têm.
    CONSTRAINT ck_chamada_justificativa CHECK ((estado = 'FJ') = (justificativa IS NOT NULL))
);
CREATE INDEX ix_chamada_aluno_estado ON chamada (aluno_id, estado);

CREATE TABLE conteudo_aula (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    aula_id         uuid NOT NULL UNIQUE REFERENCES aula(id),
    conteudo        text NOT NULL CHECK (char_length(conteudo) BETWEEN 1 AND 5000),
    registrado_por  uuid NOT NULL REFERENCES usuario(id),
    registrado_em   timestamptz NOT NULL DEFAULT now(),
    atualizado_por  uuid NOT NULL REFERENCES usuario(id),
    atualizado_em   timestamptz NOT NULL DEFAULT now()
);

-- RF-CON-03: disciplinas trabalhadas no dia (turma com regente).
CREATE TABLE conteudo_disciplina (
    conteudo_aula_id  uuid NOT NULL REFERENCES conteudo_aula(id) ON DELETE CASCADE,
    disciplina_id     uuid NOT NULL REFERENCES disciplina(id),
    PRIMARY KEY (conteudo_aula_id, disciplina_id)
);
