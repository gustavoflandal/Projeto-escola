-- Migração 000010 — Contraturno (M3b)
-- ADR-0016; contrato docs/arquitetura/marcos/m3b-contraturno.md.
-- Sem nota, sem interferência na frequência escolar. Estados de presença: P e F apenas.

-- Adiciona o perfil instrutor ao enum (ADD VALUE IF NOT EXISTS é idempotente).
ALTER TYPE perfil_usuario ADD VALUE IF NOT EXISTS 'instrutor';

-- Matrícula no programa de contraturno.
CREATE TABLE contraturno_matricula (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    aluno_id    uuid        NOT NULL REFERENCES aluno(id),
    inicio      date        NOT NULL,
    fim         date,
    criado_por  uuid        NOT NULL REFERENCES usuario(id),
    criado_em   timestamptz NOT NULL DEFAULT now(),
    excluido_em timestamptz,
    CONSTRAINT ck_contraturno_matricula_datas CHECK (fim IS NULL OR fim >= inicio)
);

CREATE INDEX ix_contraturno_matricula_aluno ON contraturno_matricula (aluno_id)
    WHERE excluido_em IS NULL;

-- Atividade extracurricular (skate, balé, reforço, horário livre…)
CREATE TABLE contraturno_atividade (
    id             uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    nome           varchar(120) NOT NULL,
    descricao      text,
    responsavel_id uuid         NOT NULL REFERENCES usuario(id),
    dias_semana    smallint[]   NOT NULL DEFAULT '{}',
    hora_inicio    time         NOT NULL,
    hora_fim       time         NOT NULL,
    ativa          boolean      NOT NULL DEFAULT true,
    criado_por     uuid         NOT NULL REFERENCES usuario(id),
    criado_em      timestamptz  NOT NULL DEFAULT now(),
    excluido_em    timestamptz,
    CONSTRAINT ck_contraturno_atividade_horario CHECK (hora_fim > hora_inicio)
);

CREATE INDEX ix_contraturno_atividade_responsavel ON contraturno_atividade (responsavel_id)
    WHERE excluido_em IS NULL;

-- Inscrição de um aluno matriculado em uma atividade específica.
CREATE TABLE contraturno_inscricao (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    matricula_id  uuid        NOT NULL REFERENCES contraturno_matricula(id),
    atividade_id  uuid        NOT NULL REFERENCES contraturno_atividade(id),
    inicio        date        NOT NULL,
    fim           date,
    criado_por    uuid        NOT NULL REFERENCES usuario(id),
    criado_em     timestamptz NOT NULL DEFAULT now(),
    excluido_em   timestamptz,
    CONSTRAINT uq_contraturno_inscricao UNIQUE (matricula_id, atividade_id),
    CONSTRAINT ck_contraturno_inscricao_datas CHECK (fim IS NULL OR fim >= inicio)
);

CREATE INDEX ix_contraturno_inscricao_atividade ON contraturno_inscricao (atividade_id)
    WHERE excluido_em IS NULL;

-- Encontro: ocorrência de uma atividade num dia letivo.
CREATE TABLE contraturno_encontro (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    atividade_id uuid        NOT NULL REFERENCES contraturno_atividade(id),
    data         date        NOT NULL,
    excluido_em  timestamptz,
    CONSTRAINT uq_contraturno_encontro UNIQUE (atividade_id, data)
);

CREATE INDEX ix_contraturno_encontro_atividade ON contraturno_encontro (atividade_id)
    WHERE excluido_em IS NULL;

-- Presença de um aluno num encontro.
CREATE TABLE contraturno_presenca (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    encontro_id uuid        NOT NULL REFERENCES contraturno_encontro(id),
    aluno_id    uuid        NOT NULL REFERENCES aluno(id),
    estado      char(1)     NOT NULL CHECK (estado IN ('P', 'F')),
    observacao  text,
    lancado_por uuid        NOT NULL REFERENCES usuario(id),
    lancado_em  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_contraturno_presenca UNIQUE (encontro_id, aluno_id)
);

CREATE INDEX ix_contraturno_presenca_encontro ON contraturno_presenca (encontro_id);
