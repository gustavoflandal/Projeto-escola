-- M7 (ADR-0017): "bimestre" passa a "período". Só troca de nomes, sem mover dado.
ALTER TABLE bimestre RENAME TO periodo;
ALTER TABLE periodo RENAME CONSTRAINT bimestre_pkey TO periodo_pkey;
ALTER TABLE periodo RENAME CONSTRAINT bimestre_ano_letivo_id_fkey TO periodo_ano_letivo_id_fkey;
ALTER TABLE periodo RENAME CONSTRAINT bimestre_numero_check TO periodo_numero_check;
ALTER TABLE periodo RENAME CONSTRAINT bimestre_dias_previstos_check TO periodo_dias_previstos_check;
ALTER TABLE periodo RENAME CONSTRAINT ck_bimestre_datas TO ck_periodo_datas;
ALTER TABLE periodo RENAME CONSTRAINT uq_bimestre TO uq_periodo;

ALTER TABLE dia_letivo RENAME COLUMN bimestre_id TO periodo_id;
ALTER TABLE dia_letivo RENAME COLUMN bimestre_corrigido TO periodo_corrigido;
ALTER TABLE dia_letivo RENAME CONSTRAINT dia_letivo_bimestre_id_fkey TO dia_letivo_periodo_id_fkey;
ALTER INDEX ix_dia_letivo_bimestre RENAME TO ix_dia_letivo_periodo;

ALTER TABLE objetivo_turma RENAME COLUMN bimestre_id TO periodo_id;
ALTER TABLE objetivo_turma RENAME CONSTRAINT objetivo_turma_bimestre_id_fkey TO objetivo_turma_periodo_id_fkey;

ALTER TABLE fechamento RENAME COLUMN bimestre_id TO periodo_id;
ALTER TABLE fechamento RENAME CONSTRAINT fechamento_bimestre_id_fkey TO fechamento_periodo_id_fkey;
