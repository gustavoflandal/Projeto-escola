-- Desfaz a 000018. Os valores congelados depois da migração se perdem, e o código anterior volta a ler a
-- chamada ao vivo, como sempre fez (contrato do M8b, 3.3).
DROP TABLE IF EXISTS frequencia_fechada;
DROP FUNCTION IF EXISTS frequencia_fechada_so_insercao();
