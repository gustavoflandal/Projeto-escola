-- Reversão da migração 000012.
ALTER TABLE anexo DROP COLUMN vinculo_turma_id;

ALTER TABLE anexo DROP CONSTRAINT anexo_tipo_vinculo_check;
ALTER TABLE anexo ADD CONSTRAINT anexo_tipo_vinculo_check
    CHECK (tipo_vinculo IN ('objetivo_turma', 'turma'));
