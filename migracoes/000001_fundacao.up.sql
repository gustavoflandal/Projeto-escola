-- 000001_fundacao
-- Marco M0: escola e parâmetros (RF-ADM-03/04, ADR-0008, ADR-0009), usuários (RF-ADM-01, RF-AUT-01..04),
-- sessão (RF-AUT-02), recuperação de senha (RF-AUT-03) e auditoria somente de inserção (ADR-0005, RNF-15).

CREATE TYPE perfil_usuario AS ENUM ('professor', 'coordenacao', 'administrador');
CREATE TYPE criterio_denominador AS ENUM ('cadastrados', 'avaliados');
CREATE TYPE criterio_media_anual AS ENUM ('nota_exata', 'nota_arredondada');
CREATE TYPE acao_auditoria AS ENUM ('criar', 'alterar', 'excluir');

-- Registro único: uma instância por escola (ADR-0008).
CREATE TABLE escola (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    unica                boolean NOT NULL DEFAULT true UNIQUE CHECK (unica),
    nome                 varchar(160) NOT NULL,
    cnpj                 varchar(18),
    endereco             varchar(300),
    media_minima         numeric(3,1) NOT NULL DEFAULT 6.0 CHECK (media_minima BETWEEN 0 AND 10),
    frequencia_minima    numeric(4,1) NOT NULL DEFAULT 75.0 CHECK (frequencia_minima BETWEEN 0 AND 100),
    casas_decimais_nota  smallint NOT NULL DEFAULT 1 CHECK (casas_decimais_nota BETWEEN 0 AND 2),
    criterio_denominador criterio_denominador NOT NULL DEFAULT 'cadastrados',
    criterio_media_anual criterio_media_anual NOT NULL DEFAULT 'nota_exata'
);
INSERT INTO escola (nome) VALUES ('Escola');

CREATE TABLE usuario (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nome           varchar(120) NOT NULL,
    email          varchar(254) NOT NULL,
    senha_hash     text NOT NULL,
    perfil         perfil_usuario NOT NULL,
    ativo          boolean NOT NULL DEFAULT true,
    trocar_senha   boolean NOT NULL DEFAULT true,
    falhas_login   smallint NOT NULL DEFAULT 0,
    bloqueado_ate  timestamptz,
    ultimo_acesso  timestamptz,
    ultimo_ip      inet,
    criado_em      timestamptz NOT NULL DEFAULT now()
);
-- E-mail único sem distinção de maiúsculas (RN-10).
CREATE UNIQUE INDEX uq_usuario_email ON usuario (lower(email));

-- Sessão em cookie: guarda-se só o hash do token (RF-AUT-02).
CREATE TABLE sessao (
    token_hash        bytea PRIMARY KEY,
    usuario_id        uuid NOT NULL REFERENCES usuario(id),
    csrf_token        text NOT NULL,
    criada_em         timestamptz NOT NULL DEFAULT now(),
    ultima_atividade  timestamptz NOT NULL DEFAULT now(),
    ip                inet,
    user_agent        varchar(300)
);
CREATE INDEX ix_sessao_usuario ON sessao (usuario_id);

-- Link de recuperação: 30 minutos, uso único, guardado como hash (RF-AUT-03).
CREATE TABLE recuperacao_senha (
    token_hash  bytea PRIMARY KEY,
    usuario_id  uuid NOT NULL REFERENCES usuario(id),
    criado_em   timestamptz NOT NULL DEFAULT now(),
    expira_em   timestamptz NOT NULL,
    usado_em    timestamptz
);
CREATE INDEX ix_recuperacao_usuario ON recuperacao_senha (usuario_id);

-- Trilha de alterações: somente inserção (ADR-0005).
CREATE TABLE auditoria (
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
