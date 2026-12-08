-- Desfaz a 000019. Recusa, com mensagem clara, o que perderia dado (padrão do M8).
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM instrumento) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000019: há instrumento de avaliação; remova-o antes';
    END IF;
    IF EXISTS (SELECT 1 FROM nota_lancada) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000019: há nota lançada; remova-a antes';
    END IF;
    IF EXISTS (SELECT 1 FROM modalidade_periodo WHERE modalidade <> 'objetivos') THEN
        RAISE EXCEPTION 'não é possível desfazer a 000019: há período com modalidade diferente de objetivos';
    END IF;
    IF EXISTS (SELECT 1 FROM perfil_avaliacao WHERE modalidade_padrao <> 'objetivos') THEN
        RAISE EXCEPTION 'não é possível desfazer a 000019: há perfil com modalidade padrão diferente de objetivos';
    END IF;
    IF EXISTS (SELECT 1 FROM perfil_avaliacao
               WHERE NOT (modalidades @> ARRAY['objetivos','notas','mista']::modalidade_avaliacao[]
                      AND modalidades <@ ARRAY['objetivos','notas','mista']::modalidade_avaliacao[])) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000019: há perfil com modalidades permitidas diferentes do padrão (objetivos, notas e mista)';
    END IF;
    IF EXISTS (SELECT 1 FROM perfil_avaliacao WHERE mista_peso_objetivos <> 0.5 OR mista_peso_notas <> 0.5) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000019: há perfil com pesos padrão da mista diferentes de 0,5 e 0,5';
    END IF;
    IF EXISTS (SELECT 1 FROM nota_fechada WHERE modalidade <> 'objetivos') THEN
        RAISE EXCEPTION 'não é possível desfazer a 000019: há nota fechada com modalidade diferente de objetivos';
    END IF;
END $$;

-- turma_disciplina volta como no M1: só a modalidade por objetivos, pesos 0,5 e 0,5.
ALTER TABLE turma_disciplina
    ADD COLUMN modalidade     modalidade_avaliacao NOT NULL DEFAULT 'objetivos' CHECK (modalidade = 'objetivos'),
    ADD COLUMN peso_objetivos numeric(3,2)         NOT NULL DEFAULT 0.50,
    ADD COLUMN peso_notas     numeric(3,2)         NOT NULL DEFAULT 0.50,
    ADD CONSTRAINT ck_pesos CHECK (peso_objetivos + peso_notas = 1);

-- Os CHECK que citam as colunas caem junto com elas.
ALTER TABLE nota_fechada
    DROP COLUMN modalidade,
    DROP COLUMN peso_objetivos,
    DROP COLUMN peso_notas,
    DROP COLUMN notas_numerador,
    DROP COLUMN notas_denominador,
    DROP COLUMN instrumentos_avaliados;

ALTER TABLE perfil_avaliacao
    DROP COLUMN modalidades,
    DROP COLUMN modalidade_padrao,
    DROP COLUMN mista_peso_objetivos,
    DROP COLUMN mista_peso_notas;

DROP TABLE nota_lancada;
DROP TABLE instrumento;
DROP TABLE modalidade_periodo;
DROP FUNCTION nota_ate_o_maximo();
DROP FUNCTION instrumento_maximo_ate_a_nota();
