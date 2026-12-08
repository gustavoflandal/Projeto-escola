-- Migração 000020: recuperação do período e exame final (M9b, contrato do M9, 4.2; RN-13, D-82, D-84, D-93 a D-98).
-- Tudo aqui é política do perfil (ADR-0017, item 6) e partes congeladas: nenhuma nota calculada é guardada.
-- As linhas existentes recebem o padrão (recuperação 'nenhuma', sem exame): nenhum valor calculado muda.

-- 1. Perfil do ano: bloco da recuperação e bloco do exame. Escala (teto e nota própria dentro dela) como
-- ck_perfil_aprovacao; casas e faixas da tabela ficam com o Validar do serviço (como as faixas do M8).
ALTER TABLE perfil_avaliacao
    ADD COLUMN recuperacao_periodo          varchar(12)  NOT NULL DEFAULT 'nenhuma',
    ADD COLUMN recuperacao_teto             numeric(5,2),
    ADD COLUMN recuperacao_peso_periodo     smallint     NOT NULL DEFAULT 1,
    ADD COLUMN recuperacao_peso_recuperacao smallint     NOT NULL DEFAULT 1,
    ADD COLUMN recuperacao_elegibilidade    varchar(20)  NOT NULL DEFAULT 'todos',
    ADD COLUMN exame_oportunidades          smallint     NOT NULL DEFAULT 0,
    ADD COLUMN exame_nota_final             varchar(20)  NOT NULL DEFAULT 'nota_do_exame',
    ADD COLUMN exame_nota_aprovacao         numeric(5,2),
    ADD COLUMN exame_peso_media             smallint     NOT NULL DEFAULT 1,
    ADD COLUMN exame_peso_exame             smallint     NOT NULL DEFAULT 1,
    ADD CONSTRAINT ck_perfil_recuperacao CHECK (recuperacao_periodo IN ('nenhuma', 'substitutiva', 'paralela', 'media')),
    -- D-98 a: o teto só nas formas substitutiva e media.
    ADD CONSTRAINT ck_perfil_recuperacao_teto CHECK (recuperacao_teto IS NULL OR recuperacao_periodo IN ('substitutiva', 'media')),
    ADD CONSTRAINT ck_perfil_recuperacao_teto_escala CHECK (recuperacao_teto BETWEEN escala_minima AND escala_maxima),
    -- D-98 b: pesos de 1 a 10, diferentes de 1 e 1 só na media.
    ADD CONSTRAINT ck_perfil_recuperacao_pesos CHECK (
        recuperacao_peso_periodo BETWEEN 1 AND 10 AND recuperacao_peso_recuperacao BETWEEN 1 AND 10),
    ADD CONSTRAINT ck_perfil_recuperacao_pesos_forma CHECK (
        recuperacao_periodo = 'media' OR (recuperacao_peso_periodo = 1 AND recuperacao_peso_recuperacao = 1)),
    -- D-95: a elegibilidade restrita só com uma forma diferente de 'nenhuma'.
    ADD CONSTRAINT ck_perfil_recuperacao_elegibilidade CHECK (recuperacao_elegibilidade IN ('todos', 'abaixo_da_aprovacao')),
    ADD CONSTRAINT ck_perfil_recuperacao_elegibilidade_forma CHECK (
        recuperacao_periodo <> 'nenhuma' OR recuperacao_elegibilidade = 'todos'),
    ADD CONSTRAINT ck_perfil_exame_oportunidades CHECK (exame_oportunidades BETWEEN 0 AND 3),
    ADD CONSTRAINT ck_perfil_exame_nota_final CHECK (exame_nota_final IN ('nota_do_exame', 'media_com_exame', 'limitada_a_aprovacao')),
    -- D-98 c: a nota própria não existe na limitada_a_aprovacao.
    ADD CONSTRAINT ck_perfil_exame_nota_aprovacao CHECK (exame_nota_aprovacao IS NULL OR exame_nota_final <> 'limitada_a_aprovacao'),
    ADD CONSTRAINT ck_perfil_exame_nota_aprovacao_escala CHECK (exame_nota_aprovacao BETWEEN escala_minima AND escala_maxima),
    ADD CONSTRAINT ck_perfil_exame_pesos CHECK (
        exame_peso_media BETWEEN 1 AND 10 AND exame_peso_exame BETWEEN 1 AND 10),
    ADD CONSTRAINT ck_perfil_exame_pesos_forma CHECK (
        exame_nota_final = 'media_com_exame' OR (exame_peso_media = 1 AND exame_peso_exame = 1));

-- 2. Ajuste por série: as mesmas dez colunas, anuláveis. Cada bloco sobrepõe inteiro: ou os quatro itens
-- obrigatórios do bloco vêm juntos, ou nenhum (bloco nulo = herda o do ano). O teto e a nota própria são
-- anuláveis dentro do bloco preenchido (nulo = sem teto / com a aprovação do ano). A escala não está na série:
-- o serviço confere o teto e a nota própria contra o perfil efetivo de cada ajuste.
ALTER TABLE perfil_avaliacao_serie
    ADD COLUMN recuperacao_periodo          varchar(12),
    ADD COLUMN recuperacao_teto             numeric(5,2),
    ADD COLUMN recuperacao_peso_periodo     smallint,
    ADD COLUMN recuperacao_peso_recuperacao smallint,
    ADD COLUMN recuperacao_elegibilidade    varchar(20),
    ADD COLUMN exame_oportunidades          smallint,
    ADD COLUMN exame_nota_final             varchar(20),
    ADD COLUMN exame_nota_aprovacao         numeric(5,2),
    ADD COLUMN exame_peso_media             smallint,
    ADD COLUMN exame_peso_exame             smallint,
    ADD CONSTRAINT ck_perfil_serie_recuperacao CHECK (
        recuperacao_periodo IS NULL OR recuperacao_periodo IN ('nenhuma', 'substitutiva', 'paralela', 'media')),
    ADD CONSTRAINT ck_perfil_serie_recuperacao_bloco CHECK (
        num_nulls(recuperacao_periodo, recuperacao_peso_periodo, recuperacao_peso_recuperacao, recuperacao_elegibilidade) IN (0, 4)),
    ADD CONSTRAINT ck_perfil_serie_recuperacao_teto_bloco CHECK (recuperacao_teto IS NULL OR recuperacao_periodo IS NOT NULL),
    ADD CONSTRAINT ck_perfil_serie_recuperacao_teto CHECK (recuperacao_teto IS NULL OR recuperacao_periodo IN ('substitutiva', 'media')),
    ADD CONSTRAINT ck_perfil_serie_recuperacao_pesos CHECK (
        (recuperacao_peso_periodo IS NULL OR recuperacao_peso_periodo BETWEEN 1 AND 10)
        AND (recuperacao_peso_recuperacao IS NULL OR recuperacao_peso_recuperacao BETWEEN 1 AND 10)),
    ADD CONSTRAINT ck_perfil_serie_recuperacao_pesos_forma CHECK (
        recuperacao_periodo IS NULL OR recuperacao_periodo = 'media'
        OR (recuperacao_peso_periodo = 1 AND recuperacao_peso_recuperacao = 1)),
    ADD CONSTRAINT ck_perfil_serie_recuperacao_elegibilidade CHECK (
        recuperacao_elegibilidade IS NULL OR recuperacao_elegibilidade IN ('todos', 'abaixo_da_aprovacao')),
    ADD CONSTRAINT ck_perfil_serie_recuperacao_elegibilidade_forma CHECK (
        recuperacao_periodo IS NULL OR recuperacao_periodo <> 'nenhuma' OR recuperacao_elegibilidade = 'todos'),
    ADD CONSTRAINT ck_perfil_serie_exame_oportunidades CHECK (exame_oportunidades IS NULL OR exame_oportunidades BETWEEN 0 AND 3),
    ADD CONSTRAINT ck_perfil_serie_exame_nota_final CHECK (
        exame_nota_final IS NULL OR exame_nota_final IN ('nota_do_exame', 'media_com_exame', 'limitada_a_aprovacao')),
    ADD CONSTRAINT ck_perfil_serie_exame_bloco CHECK (
        num_nulls(exame_oportunidades, exame_nota_final, exame_peso_media, exame_peso_exame) IN (0, 4)),
    ADD CONSTRAINT ck_perfil_serie_exame_nota_aprovacao_bloco CHECK (exame_nota_aprovacao IS NULL OR exame_nota_final IS NOT NULL),
    ADD CONSTRAINT ck_perfil_serie_exame_nota_aprovacao CHECK (exame_nota_aprovacao IS NULL OR exame_nota_final <> 'limitada_a_aprovacao'),
    ADD CONSTRAINT ck_perfil_serie_exame_pesos CHECK (
        (exame_peso_media IS NULL OR exame_peso_media BETWEEN 1 AND 10)
        AND (exame_peso_exame IS NULL OR exame_peso_exame BETWEEN 1 AND 10)),
    ADD CONSTRAINT ck_perfil_serie_exame_pesos_forma CHECK (
        exame_nota_final IS NULL OR exame_nota_final = 'media_com_exame'
        OR (exame_peso_media = 1 AND exame_peso_exame = 1));
-- "Ao menos um item preenchido" passa a contar os dois blocos.
ALTER TABLE perfil_avaliacao_serie
    DROP CONSTRAINT ck_perfil_serie_algum,
    ADD CONSTRAINT ck_perfil_serie_algum CHECK (num_nonnulls(
        nota_aprovacao, base_aprovacao, permite_reprovacao, expressao, conceitos, ajuste_final,
        recuperacao_periodo, recuperacao_peso_periodo, recuperacao_peso_recuperacao, recuperacao_elegibilidade,
        exame_oportunidades, exame_nota_final, exame_peso_media, exame_peso_exame) > 0);

-- 3. Instrumento: recuperação (do período, com peso) e exame (sem período, sem peso, com oportunidade).
ALTER TABLE instrumento
    DROP CONSTRAINT ck_instrumento_tipo,
    ALTER COLUMN periodo_id DROP NOT NULL,
    ALTER COLUMN peso DROP NOT NULL,
    ADD COLUMN oportunidade smallint,
    ADD CONSTRAINT ck_instrumento_tipo CHECK (tipo IN (
        'prova', 'trabalho', 'seminario', 'participacao', 'projeto', 'outro', 'recuperacao', 'exame')),
    ADD CONSTRAINT ck_instrumento_exame_sem_periodo CHECK ((tipo = 'exame') = (periodo_id IS NULL)),
    ADD CONSTRAINT ck_instrumento_exame_sem_peso CHECK ((tipo = 'exame') = (peso IS NULL)),
    ADD CONSTRAINT ck_instrumento_exame_oportunidade CHECK ((tipo = 'exame') = (oportunidade IS NOT NULL)),
    ADD CONSTRAINT ck_instrumento_oportunidade_faixa CHECK (oportunidade IS NULL OR oportunidade BETWEEN 1 AND 3),
    -- D-82, sub-pergunta 2 A: a falta na recuperação e no exame nunca vale zero.
    ADD CONSTRAINT ck_instrumento_rec_exame_ausencia_fora CHECK (tipo NOT IN ('recuperacao', 'exame') OR politica_ausencia = 'fora');
-- Uma oportunidade por vínculo entre os ativos (RN-10, "entre ativos"). Atende também a busca do exame por vínculo.
CREATE UNIQUE INDEX uq_instrumento_exame_oportunidade ON instrumento (turma_disciplina_id, oportunidade)
    WHERE tipo = 'exame' AND ativo;

-- 4. Período fechado: a fração exata da melhor recuperação (P_rec), nas formas substitutiva e media. Mesmas
-- restrições da fração das notas (numeric sem precisão, inteiros por trunc). Nula por objetivos (D-94 A).
ALTER TABLE nota_fechada
    ADD COLUMN recuperacao_numerador   numeric,
    ADD COLUMN recuperacao_denominador numeric,
    ADD CONSTRAINT ck_nota_fechada_recuperacao_fracao CHECK (
        (recuperacao_numerador IS NULL) = (recuperacao_denominador IS NULL)
        AND (recuperacao_numerador IS NULL OR (
            recuperacao_numerador >= 0 AND recuperacao_numerador = trunc(recuperacao_numerador)
            AND recuperacao_denominador > 0 AND recuperacao_denominador = trunc(recuperacao_denominador)
            AND recuperacao_numerador <= recuperacao_denominador))),
    ADD CONSTRAINT ck_nota_fechada_recuperacao_objetivos CHECK (recuperacao_numerador IS NULL OR modalidade <> 'objetivos');
