ALTER TABLE fechamento RENAME CONSTRAINT fechamento_periodo_id_fkey TO fechamento_bimestre_id_fkey;
ALTER TABLE fechamento RENAME COLUMN periodo_id TO bimestre_id;

ALTER TABLE objetivo_turma RENAME CONSTRAINT objetivo_turma_periodo_id_fkey TO objetivo_turma_bimestre_id_fkey;
ALTER TABLE objetivo_turma RENAME COLUMN periodo_id TO bimestre_id;

ALTER INDEX ix_dia_letivo_periodo RENAME TO ix_dia_letivo_bimestre;
ALTER TABLE dia_letivo RENAME CONSTRAINT dia_letivo_periodo_id_fkey TO dia_letivo_bimestre_id_fkey;
ALTER TABLE dia_letivo RENAME COLUMN periodo_corrigido TO bimestre_corrigido;
ALTER TABLE dia_letivo RENAME COLUMN periodo_id TO bimestre_id;

ALTER TABLE periodo RENAME CONSTRAINT uq_periodo TO uq_bimestre;
ALTER TABLE periodo RENAME CONSTRAINT ck_periodo_datas TO ck_bimestre_datas;
ALTER TABLE periodo RENAME CONSTRAINT periodo_dias_previstos_check TO bimestre_dias_previstos_check;
ALTER TABLE periodo RENAME CONSTRAINT periodo_numero_check TO bimestre_numero_check;
ALTER TABLE periodo RENAME CONSTRAINT periodo_ano_letivo_id_fkey TO bimestre_ano_letivo_id_fkey;
ALTER TABLE periodo RENAME CONSTRAINT periodo_pkey TO bimestre_pkey;
ALTER TABLE periodo RENAME TO bimestre;
