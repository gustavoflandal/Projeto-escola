-- D-25: aula extra fora da grade horária (reposição), configurável por escola.
ALTER TABLE escola ADD COLUMN permitir_aula_extra boolean NOT NULL DEFAULT false;
-- A aula extra é sempre gravada; recebe a próxima ordem do dia.
ALTER TABLE aula ADD COLUMN extra boolean NOT NULL DEFAULT false;
