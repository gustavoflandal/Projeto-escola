-- M7b: motor de auditoria (ADR-0018, contrato docs/arquitetura/marcos/m7b-motor-de-auditoria.md, seção 3).
-- A tabela auditoria passa a ser particionada (cadeia, mês em UTC), a ação vira text com CHECK
-- (o enum acao_auditoria sai) e ganham vida a cadeia de integridade e a configuração do motor.

-- 1. Preserva o legado e libera os nomes dos objetos antigos.
ALTER TABLE auditoria RENAME TO auditoria_legado;
ALTER INDEX auditoria_pkey RENAME TO auditoria_legado_pkey;
DROP INDEX ix_auditoria_entidade;
DROP INDEX ix_auditoria_usuario;

-- 2. Nova tabela particionada.
CREATE TABLE auditoria (
    id             uuid         NOT NULL,
    cadeia         text         NOT NULL,
    ocorrido_em    timestamptz  NOT NULL,
    usuario_id     uuid         REFERENCES usuario(id),
    dispositivo    uuid,
    ip             inet,
    navegador      varchar(300),
    tela           varchar(60)  NOT NULL,
    acao           text         NOT NULL,
    entidade       varchar(60),
    entidade_id    uuid,
    alunos_ids     uuid[],
    valor_anterior jsonb,
    valor_novo     jsonb,
    mac_origem     bytea,
    sequencia      bigint,
    chave          bytea,
    selada_em      timestamptz,
    PRIMARY KEY (cadeia, ocorrido_em, id),
    CONSTRAINT ck_auditoria_cadeia CHECK (cadeia IN ('permanente', 'acesso')),
    CONSTRAINT ck_auditoria_acao CHECK (acao IN ('acesso', 'cadastro', 'alteracao', 'exclusao',
                                                 'impressao', 'exportacao', 'genese', 'corte', 'descarte')),
    CONSTRAINT ck_auditoria_cadeia_acesso CHECK (cadeia = 'permanente' OR acao IN ('acesso', 'genese')),
    CONSTRAINT ck_auditoria_selagem CHECK ((sequencia IS NULL) = (chave IS NULL)
                                       AND (chave IS NULL) = (selada_em IS NULL)),
    CONSTRAINT ck_auditoria_mac_tamanho CHECK (mac_origem IS NULL OR octet_length(mac_origem) = 32),
    CONSTRAINT ck_auditoria_chave_tamanho CHECK (chave IS NULL OR octet_length(chave) = 32)
) PARTITION BY LIST (cadeia);

CREATE INDEX ix_auditoria_usuario   ON auditoria (usuario_id, ocorrido_em);
CREATE INDEX ix_auditoria_entidade  ON auditoria (entidade, entidade_id, ocorrido_em);
CREATE INDEX ix_auditoria_tela_acao ON auditoria (tela, acao, ocorrido_em);
CREATE INDEX ix_auditoria_alunos    ON auditoria USING gin (alunos_ids);
CREATE INDEX ix_auditoria_sequencia ON auditoria (cadeia, sequencia);
CREATE INDEX ix_auditoria_pendente  ON auditoria (cadeia, ocorrido_em, id) WHERE selada_em IS NULL;

-- Proteção (contrato 3.7): sem DELETE, sem TRUNCATE; UPDATE só para a selagem única.
CREATE FUNCTION auditoria_protegida() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE'
       AND OLD.selada_em IS NULL AND NEW.selada_em IS NOT NULL
       AND NEW.id             IS NOT DISTINCT FROM OLD.id
       AND NEW.cadeia         IS NOT DISTINCT FROM OLD.cadeia
       AND NEW.ocorrido_em    IS NOT DISTINCT FROM OLD.ocorrido_em
       AND NEW.usuario_id     IS NOT DISTINCT FROM OLD.usuario_id
       AND NEW.dispositivo    IS NOT DISTINCT FROM OLD.dispositivo
       AND NEW.ip             IS NOT DISTINCT FROM OLD.ip
       AND NEW.navegador      IS NOT DISTINCT FROM OLD.navegador
       AND NEW.tela           IS NOT DISTINCT FROM OLD.tela
       AND NEW.acao           IS NOT DISTINCT FROM OLD.acao
       AND NEW.entidade       IS NOT DISTINCT FROM OLD.entidade
       AND NEW.entidade_id    IS NOT DISTINCT FROM OLD.entidade_id
       AND NEW.alunos_ids     IS NOT DISTINCT FROM OLD.alunos_ids
       AND NEW.valor_anterior IS NOT DISTINCT FROM OLD.valor_anterior
       AND NEW.valor_novo     IS NOT DISTINCT FROM OLD.valor_novo
       AND (OLD.mac_origem IS NULL OR NEW.mac_origem IS NOT DISTINCT FROM OLD.mac_origem)
    THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'a tabela auditoria aceita apenas inserção e a selagem única';
END;
$$;
CREATE TRIGGER tg_auditoria_protegida
    BEFORE UPDATE OR DELETE ON auditoria
    FOR EACH ROW EXECUTE FUNCTION auditoria_protegida();
CREATE TRIGGER tg_auditoria_sem_truncate
    BEFORE TRUNCATE ON auditoria
    FOR EACH STATEMENT EXECUTE FUNCTION auditoria_protegida();

-- Partições. O TRUNCATE direto numa folha não dispara o gatilho da mãe, então cada folha
-- recebe o seu (nomes calculados, sem entrada de usuário).
CREATE TABLE auditoria_permanente PARTITION OF auditoria FOR VALUES IN ('permanente')
    PARTITION BY RANGE (ocorrido_em);
CREATE TABLE auditoria_acesso PARTITION OF auditoria FOR VALUES IN ('acesso')
    PARTITION BY RANGE (ocorrido_em);
CREATE TABLE auditoria_permanente_padrao PARTITION OF auditoria_permanente DEFAULT;
CREATE TABLE auditoria_acesso_padrao PARTITION OF auditoria_acesso DEFAULT;

DO $$
DECLARE
    v_atual   timestamp := date_trunc('month', now() AT TIME ZONE 'UTC');
    v_inicio  timestamp;
    v_mes     timestamp;
    v_cadeia  text;
    v_nome    text;
BEGIN
    SELECT date_trunc('month', min(ocorrido_em) AT TIME ZONE 'UTC') INTO v_inicio FROM auditoria_legado;
    v_inicio := LEAST(COALESCE(v_inicio, v_atual), v_atual);

    FOREACH v_cadeia IN ARRAY ARRAY['permanente', 'acesso'] LOOP
        -- A cadeia de acesso nasce vazia: só o mês corrente em diante.
        v_mes := CASE WHEN v_cadeia = 'permanente' THEN v_inicio ELSE v_atual END;
        WHILE v_mes <= v_atual + interval '2 months' LOOP
            v_nome := format('auditoria_%s_%s', v_cadeia, to_char(v_mes, 'YYYY_MM'));
            EXECUTE format('CREATE TABLE %I PARTITION OF %I FOR VALUES FROM (%L) TO (%L)',
                           v_nome, 'auditoria_' || v_cadeia,
                           (v_mes AT TIME ZONE 'UTC')::text,
                           ((v_mes + interval '1 month') AT TIME ZONE 'UTC')::text);
            EXECUTE format('CREATE TRIGGER tg_auditoria_sem_truncate BEFORE TRUNCATE ON %I '
                           'FOR EACH STATEMENT EXECUTE FUNCTION auditoria_protegida()', v_nome);
            v_mes := v_mes + interval '1 month';
        END LOOP;
        v_nome := format('auditoria_%s_padrao', v_cadeia);
        EXECUTE format('CREATE TRIGGER tg_auditoria_sem_truncate BEFORE TRUNCATE ON %I '
                       'FOR EACH STATEMENT EXECUTE FUNCTION auditoria_protegida()', v_nome);
    END LOOP;
END;
$$;

-- 3. Gênese de cada cadeia (sem chave; o selador sela na primeira passada, contrato 3.4).
INSERT INTO auditoria (id, cadeia, ocorrido_em, tela, acao, valor_novo)
SELECT gen_random_uuid(), 'permanente', now(), 'sistema', 'genese',
       jsonb_build_object('formato', 1, 'migracao', '000015',
         'legado', jsonb_build_object(
            'quantidade', (SELECT count(*) FROM auditoria_legado),
            'resumo', encode(sha256(convert_to(COALESCE(
                (SELECT string_agg(id::text, ',' ORDER BY ocorrido_em, id) FROM auditoria_legado), ''),
                'UTF8')), 'hex')));
INSERT INTO auditoria (id, cadeia, ocorrido_em, tela, acao, valor_novo)
VALUES (gen_random_uuid(), 'acesso', now(), 'sistema', 'genese',
        jsonb_build_object('formato', 1, 'migracao', '000015'));

-- 4. Copia o legado para a cadeia permanente, com o vocabulário novo.
INSERT INTO auditoria (id, cadeia, ocorrido_em, usuario_id, ip, tela, acao, entidade, entidade_id,
                       valor_anterior, valor_novo)
SELECT id, 'permanente', ocorrido_em, usuario_id, ip, 'legado',
       CASE acao::text WHEN 'criar' THEN 'cadastro' WHEN 'alterar' THEN 'alteracao'
                       WHEN 'excluir' THEN 'exclusao' WHEN 'exportar' THEN 'exportacao' END,
       entidade, entidade_id, valor_anterior, valor_novo
FROM auditoria_legado;

-- 5. Remove o legado e o enum.
DROP TABLE auditoria_legado;
DROP FUNCTION auditoria_imutavel();
DROP TYPE acao_auditoria;

-- 6. Configuração, parâmetros e estado das cadeias (contrato 3.5 e 3.6).
CREATE TABLE auditoria_configuracao (
    tela         varchar(60) NOT NULL,
    acao         text        NOT NULL CHECK (acao IN ('acesso', 'cadastro', 'alteracao', 'exclusao',
                                                      'impressao', 'exportacao')),
    ligado       boolean     NOT NULL,
    alterado_por uuid        NOT NULL REFERENCES usuario(id),
    alterado_em  timestamptz NOT NULL,
    PRIMARY KEY (tela, acao)
);
CREATE INDEX ix_auditoria_configuracao_usuario ON auditoria_configuracao (alterado_por);

CREATE TABLE auditoria_parametros (
    unica                 boolean     PRIMARY KEY DEFAULT true CHECK (unica),
    retencao_acesso_meses smallint    NOT NULL DEFAULT 12 CHECK (retencao_acesso_meses BETWEEN 1 AND 60),
    versao                integer     NOT NULL DEFAULT 1,
    alterado_por          uuid        REFERENCES usuario(id),
    alterado_em           timestamptz
);
CREATE INDEX ix_auditoria_parametros_usuario ON auditoria_parametros (alterado_por);
INSERT INTO auditoria_parametros DEFAULT VALUES;

CREATE TABLE auditoria_cadeia (
    cadeia           text        PRIMARY KEY CHECK (cadeia IN ('permanente', 'acesso')),
    ultima_sequencia bigint      NOT NULL,
    ultima_chave     bytea       NOT NULL,
    id_segredo       bytea       NOT NULL,
    atualizada_em    timestamptz NOT NULL
);
