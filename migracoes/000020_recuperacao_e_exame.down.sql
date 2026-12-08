-- Desfaz a 000020. Recusa, com mensagem clara, o que perderia dado (padrão do M8 e da 000019).
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM nota_lancada n JOIN instrumento i ON i.id = n.instrumento_id
                WHERE i.tipo IN ('recuperacao', 'exame')) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000020: há nota lançada de recuperação ou de exame; remova-a antes';
    END IF;
    IF EXISTS (SELECT 1 FROM instrumento WHERE tipo IN ('recuperacao', 'exame')) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000020: há instrumento de recuperação ou de exame; remova-o antes';
    END IF;
    IF EXISTS (SELECT 1 FROM perfil_avaliacao
                WHERE recuperacao_periodo <> 'nenhuma' OR recuperacao_teto IS NOT NULL
                   OR recuperacao_peso_periodo <> 1 OR recuperacao_peso_recuperacao <> 1
                   OR recuperacao_elegibilidade <> 'todos'
                   OR exame_oportunidades <> 0 OR exame_nota_final <> 'nota_do_exame' OR exame_nota_aprovacao IS NOT NULL
                   OR exame_peso_media <> 1 OR exame_peso_exame <> 1) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000020: há perfil com item de recuperação ou de exame fora do padrão';
    END IF;
    IF EXISTS (SELECT 1 FROM perfil_avaliacao_serie
                WHERE num_nonnulls(recuperacao_periodo, recuperacao_teto, recuperacao_peso_periodo,
                                   recuperacao_peso_recuperacao, recuperacao_elegibilidade,
                                   exame_oportunidades, exame_nota_final, exame_nota_aprovacao,
                                   exame_peso_media, exame_peso_exame) > 0) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000020: há ajuste por série com item de recuperação ou de exame preenchido';
    END IF;
    IF EXISTS (SELECT 1 FROM nota_fechada WHERE recuperacao_numerador IS NOT NULL) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000020: há fração de recuperação congelada em nota fechada';
    END IF;
    IF EXISTS (SELECT 1 FROM fechamento WHERE perfil_efetivo->>'formato' = '2') THEN
        RAISE EXCEPTION 'não é possível desfazer a 000020: há fechamento com instantâneo do perfil no formato 2';
    END IF;
END $$;

-- Os CHECK que citam as colunas caem junto com elas.
ALTER TABLE nota_fechada
    DROP COLUMN recuperacao_numerador,
    DROP COLUMN recuperacao_denominador;

DROP INDEX uq_instrumento_exame_oportunidade;
ALTER TABLE instrumento
    DROP CONSTRAINT ck_instrumento_rec_exame_ausencia_fora,
    DROP CONSTRAINT ck_instrumento_exame_sem_periodo,
    DROP CONSTRAINT ck_instrumento_exame_sem_peso,
    DROP CONSTRAINT ck_instrumento_tipo,
    DROP COLUMN oportunidade,
    ALTER COLUMN periodo_id SET NOT NULL,
    ALTER COLUMN peso SET NOT NULL,
    ADD CONSTRAINT ck_instrumento_tipo CHECK (tipo IN ('prova', 'trabalho', 'seminario', 'participacao', 'projeto', 'outro'));

ALTER TABLE perfil_avaliacao_serie
    DROP CONSTRAINT ck_perfil_serie_algum,
    DROP COLUMN recuperacao_periodo,
    DROP COLUMN recuperacao_teto,
    DROP COLUMN recuperacao_peso_periodo,
    DROP COLUMN recuperacao_peso_recuperacao,
    DROP COLUMN recuperacao_elegibilidade,
    DROP COLUMN exame_oportunidades,
    DROP COLUMN exame_nota_final,
    DROP COLUMN exame_nota_aprovacao,
    DROP COLUMN exame_peso_media,
    DROP COLUMN exame_peso_exame,
    ADD CONSTRAINT ck_perfil_serie_algum CHECK (num_nonnulls(nota_aprovacao, base_aprovacao, permite_reprovacao,
                                                             expressao, conceitos, ajuste_final) > 0);

ALTER TABLE perfil_avaliacao
    DROP COLUMN recuperacao_periodo,
    DROP COLUMN recuperacao_teto,
    DROP COLUMN recuperacao_peso_periodo,
    DROP COLUMN recuperacao_peso_recuperacao,
    DROP COLUMN recuperacao_elegibilidade,
    DROP COLUMN exame_oportunidades,
    DROP COLUMN exame_nota_final,
    DROP COLUMN exame_nota_aprovacao,
    DROP COLUMN exame_peso_media,
    DROP COLUMN exame_peso_exame;
