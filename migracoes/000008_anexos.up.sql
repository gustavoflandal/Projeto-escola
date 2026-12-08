-- Migração 000008 — Anexos (M4)
-- RF-ANX-01..05; ADR-0005 (exclusão lógica).

CREATE TABLE anexo (
    id                  uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    tipo_vinculo        text         NOT NULL CHECK (tipo_vinculo IN ('objetivo_turma','turma')),
    vinculo_id          uuid         NOT NULL,
    categoria           text         NOT NULL CHECK (categoria IN ('evidencia','calendario','cronograma','geral')),
    nome_original       varchar(255) NOT NULL,
    nome_armazenado     varchar(255) NOT NULL UNIQUE,
    mime_type           varchar(100) NOT NULL,
    tamanho_bytes       bigint       NOT NULL CHECK (tamanho_bytes > 0),
    largura_miniatura   integer,
    altura_miniatura    integer,
    excluido_em         timestamptz,
    criado_por          uuid         NOT NULL REFERENCES usuario(id),
    criado_em           timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX ix_anexo_vinculo    ON anexo (tipo_vinculo, vinculo_id)
    WHERE excluido_em IS NULL;
CREATE INDEX ix_anexo_ativo      ON anexo (id)
    WHERE excluido_em IS NULL;
CREATE INDEX ix_anexo_criado_por ON anexo (criado_por);
