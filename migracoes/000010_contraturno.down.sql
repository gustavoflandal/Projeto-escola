-- Reverter migração 000010 — Contraturno (M3b).
-- ATENÇÃO: ALTER TYPE ... ADD VALUE não é reversível em PostgreSQL < 14 sem recriar o tipo.
-- Esta migração destrói dados.

DROP TABLE IF EXISTS contraturno_presenca;
DROP TABLE IF EXISTS contraturno_encontro;
DROP TABLE IF EXISTS contraturno_inscricao;
DROP TABLE IF EXISTS contraturno_atividade;
DROP TABLE IF EXISTS contraturno_matricula;
