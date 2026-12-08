-- Desfaz a 000016. Recusa, com mensagem clara, o que perderia dado.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM periodo WHERE numero > 4) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000016: há período de número 5 ou 6; remova-o antes';
    END IF;
    IF EXISTS (SELECT 1 FROM nota_fechada WHERE nota IS NOT NULL AND nota <> round(nota, 1)) THEN
        RAISE EXCEPTION 'não é possível desfazer a 000016: há nota fechada com mais de uma casa decimal';
    END IF;
END $$;

ALTER TABLE fechamento DROP COLUMN perfil_efetivo, DROP COLUMN perfil_versao;
ALTER TABLE nota_fechada ALTER COLUMN nota TYPE numeric(4,1);

ALTER TABLE turma
    DROP CONSTRAINT ck_turma_serie,
    DROP CONSTRAINT ck_turma_ano_serie,
    DROP CONSTRAINT ck_turma_nivel,
    DROP COLUMN ano_serie,
    DROP COLUMN nivel_ensino;

ALTER TABLE periodo DROP CONSTRAINT ck_periodo_peso;
ALTER TABLE periodo DROP COLUMN peso;
ALTER TABLE periodo DROP CONSTRAINT periodo_numero_check;
ALTER TABLE periodo ADD CONSTRAINT periodo_numero_check CHECK (numero BETWEEN 1 AND 4);

DROP TABLE nota_final_ajuste;
DROP TABLE perfil_avaliacao_serie;
DROP TABLE perfil_avaliacao;
