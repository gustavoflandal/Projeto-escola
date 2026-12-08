-- Conteúdo aplicado: permite planejar e depois confirmar a aplicação.
ALTER TABLE conteudo_aula ADD COLUMN aplicado boolean NOT NULL DEFAULT false;
UPDATE conteudo_aula SET aplicado = true;
