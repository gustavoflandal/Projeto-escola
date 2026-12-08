-- Reverte o motor de auditoria. Serve ao desenvolvimento e aos testes: perde os campos novos,
-- os acessos, impressões, registros do motor e as chaves (contrato 3.8).
CREATE TYPE acao_auditoria AS ENUM ('criar', 'alterar', 'excluir', 'exportar');

CREATE TABLE auditoria_antiga (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id      uuid REFERENCES usuario(id),
    entidade        varchar(60) NOT NULL,
    entidade_id     uuid,
    acao            acao_auditoria NOT NULL,
    valor_anterior  jsonb,
    valor_novo      jsonb,
    ocorrido_em     timestamptz NOT NULL DEFAULT now(),
    ip              inet
);

INSERT INTO auditoria_antiga (id, usuario_id, entidade, entidade_id, acao, valor_anterior, valor_novo,
                              ocorrido_em, ip)
SELECT id, usuario_id, entidade, entidade_id,
       (CASE acao WHEN 'cadastro' THEN 'criar' WHEN 'alteracao' THEN 'alterar'
                  WHEN 'exclusao' THEN 'excluir' WHEN 'exportacao' THEN 'exportar' END)::acao_auditoria,
       valor_anterior, valor_novo, ocorrido_em, ip
FROM auditoria
WHERE cadeia = 'permanente' AND acao IN ('cadastro', 'alteracao', 'exclusao', 'exportacao')
  AND entidade IS NOT NULL
ORDER BY ocorrido_em, id;

DROP TABLE auditoria_cadeia;
DROP TABLE auditoria_parametros;
DROP TABLE auditoria_configuracao;
DROP TABLE auditoria;
DROP FUNCTION auditoria_protegida();

ALTER TABLE auditoria_antiga RENAME TO auditoria;
ALTER INDEX auditoria_antiga_pkey RENAME TO auditoria_pkey;
ALTER TABLE auditoria RENAME CONSTRAINT auditoria_antiga_usuario_id_fkey TO auditoria_usuario_id_fkey;
CREATE INDEX ix_auditoria_entidade ON auditoria (entidade, entidade_id, ocorrido_em);
CREATE INDEX ix_auditoria_usuario ON auditoria (usuario_id, ocorrido_em);

CREATE FUNCTION auditoria_imutavel() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'a tabela auditoria aceita apenas inserção';
END;
$$;
CREATE TRIGGER tg_auditoria_imutavel
    BEFORE UPDATE OR DELETE ON auditoria
    FOR EACH ROW EXECUTE FUNCTION auditoria_imutavel();
CREATE TRIGGER tg_auditoria_sem_truncate
    BEFORE TRUNCATE ON auditoria
    FOR EACH STATEMENT EXECUTE FUNCTION auditoria_imutavel();
