-- M2: título obrigatório no conteúdo diário (D-177).
-- Conteúdos existentes ganham título derivado dos primeiros 80 caracteres do texto.
ALTER TABLE conteudo_aula ADD COLUMN titulo varchar(120) NOT NULL DEFAULT '';

UPDATE conteudo_aula SET titulo = LEFT(conteudo, 80) WHERE titulo = '';

ALTER TABLE conteudo_aula ALTER COLUMN titulo DROP DEFAULT;
