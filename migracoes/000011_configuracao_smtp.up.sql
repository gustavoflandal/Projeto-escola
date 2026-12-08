-- Migração 000011 — Configuração SMTP persistida no banco
-- Permite que o administrador ajuste parâmetros de envio de e-mail
-- pela tela de administração, sem reiniciar o servidor.

CREATE TABLE configuracao_smtp (
    singleton       boolean  PRIMARY KEY DEFAULT true CHECK (singleton),
    habilitado      boolean  NOT NULL DEFAULT false,
    host            text     NOT NULL DEFAULT 'localhost',
    porta           integer  NOT NULL DEFAULT 1030,
    usuario         text     NOT NULL DEFAULT '',
    senha           text     NOT NULL DEFAULT '',
    nome_remetente  text     NOT NULL DEFAULT 'Alcance',
    email_remetente text     NOT NULL DEFAULT 'nao-responda@alcance.local'
);

INSERT INTO configuracao_smtp DEFAULT VALUES;
