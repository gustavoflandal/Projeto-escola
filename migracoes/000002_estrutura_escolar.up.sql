-- 000002_estrutura_escolar
-- Marco M1 (docs/arquitetura/marcos/m1-estrutura-escolar.md): disciplinas (RF-ADM-02), ano letivo e
-- bimestres (RF-CAL-01), turmas e vínculos (RF-TUR-01/02), alunos (RF-TUR-03..05), responsáveis (D-07)
-- e dias letivos (RF-CAL-02..05, D-18). Unicidades da RN-10.

CREATE TYPE turno AS ENUM ('manha', 'tarde', 'integral');
CREATE TYPE modalidade_avaliacao AS ENUM ('objetivos', 'notas', 'mista');

CREATE TABLE disciplina (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nome               varchar(60) NOT NULL,
    area_conhecimento  varchar(80) NOT NULL DEFAULT '',
    ordem              smallint NOT NULL DEFAULT 0,
    ativa              boolean NOT NULL DEFAULT true
);
CREATE UNIQUE INDEX uq_disciplina_nome ON disciplina (lower(nome));

-- As oito disciplinas do boletim, na ordem do boletim (especificação, "Dicionário — estrutura escolar").
INSERT INTO disciplina (nome, area_conhecimento, ordem) VALUES
    ('Língua Portuguesa', 'Linguagens', 1),
    ('Língua Inglesa', 'Linguagens', 2),
    ('Educação Física', 'Linguagens', 3),
    ('Arte', 'Linguagens', 4),
    ('Matemática', 'Matemática', 5),
    ('História', 'Ciências Humanas', 6),
    ('Geografia', 'Ciências Humanas', 7),
    ('Ciências', 'Ciências da Natureza', 8);

CREATE TABLE ano_letivo (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    ano        smallint NOT NULL UNIQUE CHECK (ano BETWEEN 2000 AND 2100),
    criado_em  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE bimestre (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    ano_letivo_id   uuid NOT NULL REFERENCES ano_letivo(id),
    numero          smallint NOT NULL CHECK (numero BETWEEN 1 AND 4),
    inicio          date NOT NULL,
    fim             date NOT NULL,
    dias_previstos  smallint CHECK (dias_previstos BETWEEN 0 AND 200),
    CONSTRAINT uq_bimestre UNIQUE (ano_letivo_id, numero),
    CONSTRAINT ck_bimestre_datas CHECK (fim >= inicio)
);

CREATE TABLE turma (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    ano_letivo_id  uuid NOT NULL REFERENCES ano_letivo(id),
    nome           varchar(40) NOT NULL,
    turno          turno NOT NULL,
    regente_id     uuid NOT NULL REFERENCES usuario(id),
    ativa          boolean NOT NULL DEFAULT true
);
CREATE UNIQUE INDEX uq_turma_nome ON turma (ano_letivo_id, lower(nome));
CREATE INDEX ix_turma_regente ON turma (regente_id);

CREATE TABLE turma_disciplina (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    turma_id        uuid NOT NULL REFERENCES turma(id),
    disciplina_id   uuid NOT NULL REFERENCES disciplina(id),
    professor_id    uuid REFERENCES usuario(id),
    carga_horaria   smallint CHECK (carga_horaria > 0),
    -- Fase 1: só a modalidade por objetivos (ADR-0006, D-03).
    modalidade      modalidade_avaliacao NOT NULL DEFAULT 'objetivos' CHECK (modalidade = 'objetivos'),
    peso_objetivos  numeric(3,2) NOT NULL DEFAULT 0.50,
    peso_notas      numeric(3,2) NOT NULL DEFAULT 0.50,
    ativo           boolean NOT NULL DEFAULT true,
    CONSTRAINT uq_turma_disciplina UNIQUE (turma_id, disciplina_id),
    CONSTRAINT ck_pesos CHECK (peso_objetivos + peso_notas = 1)
);
CREATE INDEX ix_turma_disciplina_professor ON turma_disciplina (professor_id) WHERE ativo;

CREATE TABLE aluno (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    turma_id         uuid NOT NULL REFERENCES turma(id),
    numero           smallint NOT NULL CHECK (numero BETWEEN 1 AND 9999),
    nome             varchar(120) NOT NULL,
    data_nascimento  date NOT NULL,
    ativo            boolean NOT NULL DEFAULT true,
    data_saida       date,
    observacoes      text NOT NULL DEFAULT '',
    CONSTRAINT ck_aluno_saida CHECK (ativo OR data_saida IS NOT NULL)
);
-- Número de chamada único entre os ativos (RN-10, CT-30).
CREATE UNIQUE INDEX uq_aluno_numero ON aluno (turma_id, numero) WHERE ativo;
CREATE INDEX ix_aluno_turma ON aluno (turma_id);

-- Responsáveis (D-07): sem CPF nem endereço no Alcance.
CREATE TABLE responsavel (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nome        varchar(120) NOT NULL,
    parentesco  varchar(40) NOT NULL DEFAULT '',
    telefone    varchar(20),
    email       varchar(254),
    ativo       boolean NOT NULL DEFAULT true
);
CREATE UNIQUE INDEX uq_responsavel_email ON responsavel (lower(email)) WHERE ativo AND email IS NOT NULL;

CREATE TABLE aluno_responsavel (
    aluno_id        uuid NOT NULL REFERENCES aluno(id),
    responsavel_id  uuid NOT NULL REFERENCES responsavel(id),
    principal       boolean NOT NULL DEFAULT false,
    PRIMARY KEY (aluno_id, responsavel_id)
);
CREATE UNIQUE INDEX uq_responsavel_principal ON aluno_responsavel (aluno_id) WHERE principal;
CREATE INDEX ix_aluno_responsavel_responsavel ON aluno_responsavel (responsavel_id);

CREATE TABLE dia_letivo (
    id                      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    turma_id                uuid NOT NULL REFERENCES turma(id),
    data                    date NOT NULL,
    bimestre_id             uuid NOT NULL REFERENCES bimestre(id),
    letivo                  boolean NOT NULL DEFAULT true,
    motivo_nao_letivo       varchar(100),
    -- RF-CAL-03: bimestre corrigido à mão; a revisão das datas dos bimestres não o recalcula.
    bimestre_corrigido      boolean NOT NULL DEFAULT false,
    -- D-18: só a migração da planilha marca; tira o dia do painel de pendências.
    sem_registro_historico  boolean NOT NULL DEFAULT false,
    CONSTRAINT uq_dia_letivo UNIQUE (turma_id, data),
    CONSTRAINT ck_dia_motivo CHECK (letivo OR motivo_nao_letivo IS NOT NULL)
);
CREATE INDEX ix_dia_letivo_bimestre ON dia_letivo (bimestre_id);
