CREATE TABLE conteudo_objetivo (
    conteudo_vinculo_id uuid NOT NULL,
    objetivo_turma_id   uuid NOT NULL REFERENCES objetivo_turma(id),
    PRIMARY KEY (conteudo_vinculo_id, objetivo_turma_id)
);
CREATE INDEX ix_conteudo_objetivo_objetivo ON conteudo_objetivo(objetivo_turma_id);
