-- Migração 000012 — Suporte a anexos em registros de conteúdo diário.
-- Expande o CHECK de tipo_vinculo para incluir 'conteudo_aula' e adiciona
-- coluna vinculo_turma_id para que o serviço possa reverter ao turmaID
-- sem precisar de uma FK em conteudo_aula (o vinculo_id é um UUID derivado).

ALTER TABLE anexo DROP CONSTRAINT anexo_tipo_vinculo_check;
ALTER TABLE anexo ADD CONSTRAINT anexo_tipo_vinculo_check
    CHECK (tipo_vinculo IN ('objetivo_turma', 'turma', 'conteudo_aula'));

-- turmaID armazenado apenas para o tipo conteudo_aula; NULL nos demais.
ALTER TABLE anexo ADD COLUMN vinculo_turma_id uuid;
