-- 000016_perfil_de_avaliacao
-- M8 (ADR-0017, contrato docs/arquitetura/marcos/m8-perfil-de-avaliacao.md, seção 3): parte aditiva.
-- Cria o perfil de avaliação por ano letivo, copia os parâmetros da escola e acrescenta o que o perfil usa.
-- Nada é removido: as colunas de escola saem na 000017, junto com o NOT NULL do instantâneo (🔧 2026-11-14).

-- 1. Perfil de avaliação: um por ano letivo (3.1). Padrões = modelo Brasil.
CREATE TABLE perfil_avaliacao (
    id                      uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    ano_letivo_id           uuid         NOT NULL UNIQUE REFERENCES ano_letivo(id),
    modelo_origem           varchar(20)  NOT NULL DEFAULT 'brasil',
    versao                  integer      NOT NULL DEFAULT 1,
    travado_em              timestamptz,
    escala_minima           numeric(5,2) NOT NULL DEFAULT 0,
    escala_maxima           numeric(5,2) NOT NULL DEFAULT 10,
    casas_decimais          smallint     NOT NULL DEFAULT 1,
    conversao               varchar(20)  NOT NULL DEFAULT 'proporcional',
    faixas_conversao        jsonb        NOT NULL DEFAULT '[]',
    criterio_denominador    criterio_denominador NOT NULL DEFAULT 'cadastrados',
    criterio_media_anual    criterio_media_anual NOT NULL DEFAULT 'nota_exata',
    media_final             varchar(20)  NOT NULL DEFAULT 'simples',
    nota_aprovacao          numeric(5,2) NOT NULL DEFAULT 6.00,
    base_aprovacao          varchar(10)  NOT NULL DEFAULT 'exibida',
    permite_reprovacao      boolean      NOT NULL DEFAULT true,
    frequencia_minima       numeric(4,1) NOT NULL DEFAULT 75.0,
    falta_justificada_conta boolean      NOT NULL DEFAULT true,
    expressao               varchar(20)  NOT NULL DEFAULT 'numero',
    conceitos               jsonb        NOT NULL DEFAULT '[]',
    ajuste_final            varchar(10)  NOT NULL DEFAULT 'desligado',
    ajuste_final_limite     numeric(5,2),
    alterado_por            uuid         REFERENCES usuario(id),
    alterado_em             timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT ck_perfil_modelo        CHECK (modelo_origem IN ('brasil', 'paraguai', 'argentina')),
    CONSTRAINT ck_perfil_versao        CHECK (versao > 0),
    CONSTRAINT ck_perfil_escala        CHECK (escala_minima >= 0 AND escala_minima < escala_maxima AND escala_maxima <= 100),
    CONSTRAINT ck_perfil_casas         CHECK (casas_decimais BETWEEN 0 AND 2),
    CONSTRAINT ck_perfil_conversao     CHECK (conversao IN ('proporcional', 'tabela')),
    CONSTRAINT ck_perfil_faixas        CHECK (CASE WHEN jsonb_typeof(faixas_conversao) = 'array'
                                              THEN (conversao = 'tabela') = (jsonb_array_length(faixas_conversao) > 0)
                                              ELSE false END),
    CONSTRAINT ck_perfil_media_final   CHECK (media_final IN ('simples', 'ponderada')),
    CONSTRAINT ck_perfil_aprovacao     CHECK (nota_aprovacao BETWEEN escala_minima AND escala_maxima),
    CONSTRAINT ck_perfil_base          CHECK (base_aprovacao IN ('exibida', 'exata')),
    CONSTRAINT ck_perfil_frequencia    CHECK (frequencia_minima BETWEEN 0 AND 100),
    CONSTRAINT ck_perfil_expressao     CHECK (expressao IN ('numero', 'conceito', 'numero_e_conceito')),
    CONSTRAINT ck_perfil_conceitos     CHECK (CASE WHEN jsonb_typeof(conceitos) = 'array'
                                              THEN expressao = 'numero' OR jsonb_array_length(conceitos) > 0
                                              ELSE false END),
    CONSTRAINT ck_perfil_ajuste        CHECK (ajuste_final IN ('desligado', 'limitado', 'livre')),
    CONSTRAINT ck_perfil_ajuste_limite CHECK ((ajuste_final = 'limitado') = (ajuste_final_limite IS NOT NULL)
                                              AND (ajuste_final_limite IS NULL OR ajuste_final_limite > 0))
);
CREATE INDEX ix_perfil_avaliacao_alterado_por ON perfil_avaliacao (alterado_por) WHERE alterado_por IS NOT NULL;

-- 1b. Ajuste do perfil por faixa de séries (3.2). Nulo em uma coluna de sobreposição = herda do perfil do ano.
CREATE TABLE perfil_avaliacao_serie (
    id                  uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    perfil_avaliacao_id uuid         NOT NULL REFERENCES perfil_avaliacao(id),
    nome                varchar(60)  NOT NULL,
    nivel_ensino        varchar(20)  NOT NULL,
    ano_de              smallint     NOT NULL,
    ano_ate             smallint     NOT NULL,
    nota_aprovacao      numeric(5,2),
    base_aprovacao      varchar(10),
    permite_reprovacao  boolean,
    expressao           varchar(20),
    conceitos           jsonb,
    ajuste_final        varchar(10),
    ajuste_final_limite numeric(5,2),
    CONSTRAINT ck_perfil_serie_nivel     CHECK (nivel_ensino IN ('fundamental', 'medio')),
    CONSTRAINT ck_perfil_serie_anos      CHECK (ano_de >= 1 AND ano_de <= ano_ate AND ano_ate <= 9),
    CONSTRAINT ck_perfil_serie_nota      CHECK (nota_aprovacao IS NULL OR nota_aprovacao >= 0),
    CONSTRAINT ck_perfil_serie_base      CHECK (base_aprovacao IS NULL OR base_aprovacao IN ('exibida', 'exata')),
    CONSTRAINT ck_perfil_serie_expressao CHECK (expressao IS NULL OR expressao IN ('numero', 'conceito', 'numero_e_conceito')),
    CONSTRAINT ck_perfil_serie_conceitos CHECK (conceitos IS NULL OR jsonb_typeof(conceitos) = 'array'),
    CONSTRAINT ck_perfil_serie_conceito_lista CHECK (expressao IS NULL OR expressao = 'numero'
                                                     OR conceitos IS NULL OR jsonb_typeof(conceitos) <> 'array'
                                                     OR jsonb_array_length(conceitos) > 0),
    CONSTRAINT ck_perfil_serie_ajuste    CHECK (ajuste_final IS NULL OR ajuste_final IN ('desligado', 'limitado', 'livre')),
    CONSTRAINT ck_perfil_serie_limite    CHECK (ajuste_final IS DISTINCT FROM 'limitado' OR ajuste_final_limite IS NOT NULL),
    CONSTRAINT ck_perfil_serie_limite_so CHECK (ajuste_final_limite IS NULL
                                                OR (ajuste_final IS NOT DISTINCT FROM 'limitado' AND ajuste_final_limite > 0)),
    -- Ajuste vazio não existe: ao menos um item de sobreposição.
    CONSTRAINT ck_perfil_serie_algum     CHECK (num_nonnulls(nota_aprovacao, base_aprovacao, permite_reprovacao,
                                                             expressao, conceitos, ajuste_final) > 0)
);
-- Nome único no perfil (também serve à FK perfil_avaliacao_id).
CREATE UNIQUE INDEX uq_perfil_avaliacao_serie_nome ON perfil_avaliacao_serie (perfil_avaliacao_id, lower(nome));

-- 1c. Ajuste da nota final pelo professor (3.6, D-43). Uma linha por aluno × disciplina.
CREATE TABLE nota_final_ajuste (
    id                  uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    turma_disciplina_id uuid         NOT NULL REFERENCES turma_disciplina(id),
    aluno_id            uuid         NOT NULL REFERENCES aluno(id),
    nota                numeric(5,2) NOT NULL,
    nota_calculada      numeric(5,2) NOT NULL,
    justificativa       varchar(500) NOT NULL,
    ajustado_por        uuid         NOT NULL REFERENCES usuario(id),
    ajustado_em         timestamptz  NOT NULL,
    CONSTRAINT uq_nota_final_ajuste UNIQUE (turma_disciplina_id, aluno_id),
    CONSTRAINT ck_nota_final_ajuste_justificativa CHECK (char_length(btrim(justificativa)) > 0)
);
CREATE INDEX ix_nota_final_ajuste_aluno ON nota_final_ajuste (aluno_id);
CREATE INDEX ix_nota_final_ajuste_usuario ON nota_final_ajuste (ajustado_por);

-- 2. Período (3.3) e turma (3.4).
ALTER TABLE periodo DROP CONSTRAINT periodo_numero_check;
ALTER TABLE periodo ADD CONSTRAINT periodo_numero_check CHECK (numero BETWEEN 1 AND 6);
ALTER TABLE periodo ADD COLUMN peso numeric(4,2) NOT NULL DEFAULT 1;
ALTER TABLE periodo ADD CONSTRAINT ck_periodo_peso CHECK (peso > 0 AND peso <= 10);

ALTER TABLE turma
    ADD COLUMN nivel_ensino varchar(20),
    ADD COLUMN ano_serie    smallint,
    ADD CONSTRAINT ck_turma_nivel CHECK (nivel_ensino IN ('fundamental', 'medio')),
    ADD CONSTRAINT ck_turma_ano_serie CHECK (ano_serie BETWEEN 1 AND 9),
    ADD CONSTRAINT ck_turma_serie CHECK ((nivel_ensino IS NULL) = (ano_serie IS NULL));

-- 3. Copiar os parâmetros da escola: um perfil por ano letivo (3.8, passo 3).
-- casas_decimais = 1 e não a coluna: o cálculo sempre arredondou a uma casa e ignorou casas_decimais_nota.
INSERT INTO perfil_avaliacao (ano_letivo_id, nota_aprovacao, frequencia_minima, criterio_denominador,
                              criterio_media_anual, casas_decimais)
SELECT a.id, e.media_minima, e.frequencia_minima, e.criterio_denominador, e.criterio_media_anual, 1
  FROM ano_letivo a CROSS JOIN escola e;

-- 4. Travar os anos que já têm avaliação A ou NA, ou fechamento (3.8, passo 4).
UPDATE perfil_avaliacao p SET travado_em = now()
 WHERE EXISTS (SELECT 1 FROM periodo pe
                 JOIN objetivo_turma ot ON ot.periodo_id = pe.id
                 JOIN avaliacao av ON av.objetivo_turma_id = ot.id AND av.estado IN ('A', 'NA')
                WHERE pe.ano_letivo_id = p.ano_letivo_id)
    OR EXISTS (SELECT 1 FROM periodo pe
                 JOIN fechamento f ON f.periodo_id = pe.id
                WHERE pe.ano_letivo_id = p.ano_letivo_id);

-- 5. Alargar a nota fechada para escalas até 100 com 2 casas. Os valores existentes não mudam.
ALTER TABLE nota_fechada ALTER COLUMN nota TYPE numeric(5,2);

-- 6. Instantâneo do perfil nos fechamentos (3.5). Anuláveis nesta migração; a 000017 aplica o NOT NULL.
ALTER TABLE fechamento
    ADD COLUMN perfil_versao  integer,
    ADD COLUMN perfil_efetivo jsonb;

-- Formato 1 do instantâneo (contrato M8, 3.5): decimais como texto canônico (trim_scale, sem zeros à direita),
-- percentuais das faixas em pontos percentuais, como em faixas_conversao.
UPDATE fechamento f
   SET perfil_versao = p.versao,
       perfil_efetivo = jsonb_build_object(
           'formato', 1,
           'escalaMinima', trim_scale(p.escala_minima)::text,
           'escalaMaxima', trim_scale(p.escala_maxima)::text,
           'casas', p.casas_decimais,
           'conversao', p.conversao,
           'faixas', COALESCE((SELECT jsonb_agg(jsonb_build_object(
                                        'percentualDe', trim_scale((x.item->>'percentualDe')::numeric)::text,
                                        'nota', trim_scale((x.item->>'nota')::numeric)::text) ORDER BY x.ordem)
                                 FROM jsonb_array_elements(p.faixas_conversao) WITH ORDINALITY AS x(item, ordem)),
                              '[]'::jsonb),
           'denominador', p.criterio_denominador::text,
           'mediaAnual', p.criterio_media_anual::text,
           'mediaFinal', p.media_final,
           'notaAprovacao', trim_scale(p.nota_aprovacao)::text,
           'baseAprovacao', p.base_aprovacao,
           'permiteReprovacao', p.permite_reprovacao,
           'frequenciaMinima', trim_scale(p.frequencia_minima)::text,
           'faltaJustificadaConta', p.falta_justificada_conta,
           'expressao', p.expressao,
           'conceitos', COALESCE((SELECT jsonb_agg(jsonb_build_object(
                                          'notaDe', trim_scale((x.item->>'notaDe')::numeric)::text,
                                          'rotulo', x.item->>'rotulo') ORDER BY x.ordem)
                                   FROM jsonb_array_elements(p.conceitos) WITH ORDINALITY AS x(item, ordem)),
                                '[]'::jsonb),
           'ajuste', p.ajuste_final,
           'limiteAjuste', CASE WHEN p.ajuste_final_limite IS NULL THEN NULL
                                ELSE to_jsonb(trim_scale(p.ajuste_final_limite)::text) END)
  FROM periodo pe
  JOIN perfil_avaliacao p ON p.ano_letivo_id = pe.ano_letivo_id
 WHERE pe.id = f.periodo_id;
