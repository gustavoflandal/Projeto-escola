-- Migração 000019: avaliação por notas (M9a, ADR-0020, contrato do M9, 4.1; RN-11, RN-12, RN-14).
-- A modalidade passa de coluna de turma_disciplina (só 'objetivos', M1) a uma linha por disciplina da turma
-- por período (modalidade_periodo), com o padrão no perfil do ano. Entram os instrumentos e as notas lançadas.
-- A nota continua derivada: nada aqui guarda nota calculada; nota_fechada ganha só as PARTES congeladas
-- (modalidade, pesos e a fração exata do percentual por notas), como as contagens de objetivos.

-- Modalidade de um período (ADR-0020, itens 2 e 3). Sem linha, vale perfil_avaliacao.modalidade_padrao.
CREATE TABLE modalidade_periodo (
    id                  uuid                 PRIMARY KEY DEFAULT gen_random_uuid(),
    turma_disciplina_id uuid                 NOT NULL REFERENCES turma_disciplina(id),
    periodo_id          uuid                 NOT NULL REFERENCES periodo(id),
    modalidade          modalidade_avaliacao NOT NULL,
    peso_objetivos      numeric(3,2),
    peso_notas          numeric(3,2),
    alterado_por        uuid                 NOT NULL REFERENCES usuario(id),
    alterado_em         timestamptz          NOT NULL DEFAULT now(),
    CONSTRAINT uq_modalidade_periodo UNIQUE (turma_disciplina_id, periodo_id),
    -- Os pesos existem se e só se a modalidade é a mista; somam 1, cada um estritamente entre 0 e 1.
    CONSTRAINT ck_modalidade_periodo_pesos CHECK (
        (modalidade = 'mista') = (peso_objetivos IS NOT NULL)
        AND (peso_objetivos IS NULL) = (peso_notas IS NULL)
        AND (peso_objetivos IS NULL OR (
            peso_objetivos > 0 AND peso_objetivos < 1
            AND peso_notas > 0 AND peso_notas < 1
            AND peso_objetivos + peso_notas = 1)))
);

-- Instrumento de avaliação por notas do período (RF-NOT-02). Desativação lógica (regra 6).
CREATE TABLE instrumento (
    id                  uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    turma_disciplina_id uuid          NOT NULL REFERENCES turma_disciplina(id),
    periodo_id          uuid          NOT NULL REFERENCES periodo(id),
    tipo                varchar(20)   NOT NULL,
    referencia          varchar(20),
    descricao           varchar(500)  NOT NULL,
    peso                numeric(3,1)  NOT NULL,
    valor_maximo        numeric(6,2)  NOT NULL,
    data                date          NOT NULL,
    politica_ausencia   varchar(4)    NOT NULL,
    ativo               boolean       NOT NULL DEFAULT true,
    criado_por          uuid          NOT NULL REFERENCES usuario(id),
    criado_em           timestamptz   NOT NULL DEFAULT now(),
    atualizado_por      uuid          REFERENCES usuario(id),
    atualizado_em       timestamptz,
    CONSTRAINT ck_instrumento_tipo CHECK (tipo IN ('prova', 'trabalho', 'seminario', 'participacao', 'projeto', 'outro')),
    CONSTRAINT ck_instrumento_referencia CHECK (referencia IS NULL OR char_length(btrim(referencia)) > 0),
    CONSTRAINT ck_instrumento_descricao CHECK (char_length(btrim(descricao)) > 0),
    CONSTRAINT ck_instrumento_peso CHECK (peso BETWEEN 0.1 AND 10.0),
    CONSTRAINT ck_instrumento_valor_maximo CHECK (valor_maximo > 0 AND valor_maximo <= 1000),
    CONSTRAINT ck_instrumento_politica CHECK (politica_ausencia IN ('zero', 'fora'))
);
CREATE INDEX ix_instrumento_vinculo ON instrumento (turma_disciplina_id, periodo_id) WHERE ativo;

-- Situação de um aluno num instrumento: exatamente uma entre nota, ausência e dispensa (RN-11; a dispensa é o
-- provisório da sub-pergunta da D-88). Pendente = sem linha. Limpar a célula apaga a linha, e o valor anterior
-- fica na auditoria.
CREATE TABLE nota_lancada (
    id             uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    instrumento_id uuid         NOT NULL REFERENCES instrumento(id),
    aluno_id       uuid         NOT NULL REFERENCES aluno(id),
    valor          numeric(6,2),
    ausente        boolean      NOT NULL DEFAULT false,
    dispensado     boolean      NOT NULL DEFAULT false,
    lancado_por    uuid         NOT NULL REFERENCES usuario(id),
    lancado_em     timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT uq_nota_lancada UNIQUE (instrumento_id, aluno_id),
    CONSTRAINT ck_nota_lancada_valor CHECK (valor IS NULL OR valor >= 0),
    CONSTRAINT ck_nota_lancada_situacao CHECK ((valor IS NOT NULL)::int + ausente::int + dispensado::int = 1)
);
CREATE INDEX ix_nota_lancada_aluno ON nota_lancada (aluno_id);

-- Gatilho defensivo: o serviço confere o valor contra o máximo (com FOR SHARE no lançamento e FOR UPDATE na
-- mudança do máximo); o banco recusa o que escapar. O FOR SHARE aqui impede que o máximo mude entre a leitura e
-- a gravação da nota.
CREATE FUNCTION nota_ate_o_maximo() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    maximo numeric(6,2);
BEGIN
    IF NEW.valor IS NULL THEN
        RETURN NEW;
    END IF;
    SELECT valor_maximo INTO maximo FROM instrumento WHERE id = NEW.instrumento_id FOR SHARE;
    IF NEW.valor > maximo THEN
        RAISE EXCEPTION 'nota acima do valor máximo do instrumento (% > %)', NEW.valor, maximo
            USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER tg_nota_ate_o_maximo
    BEFORE INSERT OR UPDATE ON nota_lancada
    FOR EACH ROW EXECUTE FUNCTION nota_ate_o_maximo();

-- O outro lado: reduzir o valor máximo abaixo de uma nota lançada é recusado.
CREATE FUNCTION instrumento_maximo_ate_a_nota() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM nota_lancada WHERE instrumento_id = NEW.id AND valor > NEW.valor_maximo) THEN
        RAISE EXCEPTION 'o valor máximo do instrumento não pode ficar abaixo de uma nota lançada'
            USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER tg_instrumento_maximo_ate_a_nota
    BEFORE UPDATE OF valor_maximo ON instrumento
    FOR EACH ROW WHEN (NEW.valor_maximo < OLD.valor_maximo)
    EXECUTE FUNCTION instrumento_maximo_ate_a_nota();

-- Perfil do ano: as modalidades permitidas, a padrão e os pesos padrão da mista (modelo Brasil: 0,5 / 0,5).
-- As linhas existentes recebem o padrão: nenhuma muda de comportamento.
ALTER TABLE perfil_avaliacao
    ADD COLUMN modalidades          modalidade_avaliacao[] NOT NULL DEFAULT '{objetivos,notas,mista}',
    ADD COLUMN modalidade_padrao    modalidade_avaliacao   NOT NULL DEFAULT 'objetivos',
    ADD COLUMN mista_peso_objetivos numeric(3,2)           NOT NULL DEFAULT 0.50,
    ADD COLUMN mista_peso_notas     numeric(3,2)           NOT NULL DEFAULT 0.50,
    ADD CONSTRAINT ck_perfil_modalidades CHECK (cardinality(modalidades) >= 1),
    ADD CONSTRAINT ck_perfil_modalidade_padrao CHECK (modalidade_padrao = ANY (modalidades)),
    ADD CONSTRAINT ck_perfil_mista_pesos CHECK (
        mista_peso_objetivos > 0 AND mista_peso_objetivos < 1
        AND mista_peso_notas > 0 AND mista_peso_notas < 1
        AND mista_peso_objetivos + mista_peso_notas = 1);

-- Período fechado: a modalidade, os pesos e a fração exata do percentual por notas. numerador e denominador são
-- inteiros em numeric SEM precisão: o denominador cresce com o mmc dos máximos (37 a 61 dígitos em casos válidos),
-- e um numeric(40,0) impediria o período de fechar. O CHECK de trunc garante o inteiro.
-- As linhas existentes ficam 'objetivos', sem fração e com zero instrumento, o que satisfaz os CHECK novos.
ALTER TABLE nota_fechada
    ADD COLUMN modalidade             modalidade_avaliacao NOT NULL DEFAULT 'objetivos',
    ADD COLUMN peso_objetivos         numeric(3,2),
    ADD COLUMN peso_notas             numeric(3,2),
    ADD COLUMN notas_numerador        numeric,
    ADD COLUMN notas_denominador      numeric,
    ADD COLUMN instrumentos_avaliados integer              NOT NULL DEFAULT 0,
    ADD CONSTRAINT ck_nota_fechada_pesos CHECK (
        (modalidade = 'mista') = (peso_objetivos IS NOT NULL)
        AND (peso_objetivos IS NULL) = (peso_notas IS NULL)
        AND (peso_objetivos IS NULL OR (
            peso_objetivos > 0 AND peso_objetivos < 1
            AND peso_notas > 0 AND peso_notas < 1
            AND peso_objetivos + peso_notas = 1))),
    ADD CONSTRAINT ck_nota_fechada_fracao CHECK (
        (notas_numerador IS NULL) = (notas_denominador IS NULL)
        AND (notas_numerador IS NULL OR (
            notas_numerador >= 0 AND notas_numerador = trunc(notas_numerador)
            AND notas_denominador > 0 AND notas_denominador = trunc(notas_denominador)
            AND notas_numerador <= notas_denominador))),
    ADD CONSTRAINT ck_nota_fechada_instrumentos CHECK (instrumentos_avaliados >= 0),
    -- A fração existe se e só se algum instrumento foi avaliado (composição reduzida congelada coerente).
    ADD CONSTRAINT ck_nota_fechada_fracao_instrumentos CHECK ((notas_numerador IS NULL) = (instrumentos_avaliados = 0)),
    -- O período por objetivos não tem fração de notas.
    ADD CONSTRAINT ck_nota_fechada_objetivos_sem_notas CHECK (modalidade <> 'objetivos' OR notas_numerador IS NULL);

-- A modalidade deixa de ser coluna de turma_disciplina (ADR-0020, item 2). Nenhum código a lê; o extrator da
-- planilha deixou de escrevê-la no mesmo commit. A restrição inline modalidade = 'objetivos' cai junto.
ALTER TABLE turma_disciplina
    DROP CONSTRAINT ck_pesos,
    DROP COLUMN modalidade,
    DROP COLUMN peso_objetivos,
    DROP COLUMN peso_notas;
