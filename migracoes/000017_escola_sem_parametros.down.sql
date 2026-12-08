-- Desfaz a 000017: devolve à escola os parâmetros de avaliação e libera o instantâneo do fechamento.
-- Cada coluna volta com o tipo, o padrão e a restrição que tinha na 000001, com o valor do perfil do ano letivo mais
-- recente (ou o padrão do M7, se não há ano). O que o M7 não sabia guardar (nota de aprovação acima de 10, numa escala
-- até 100) volta ao padrão em vez de violar a restrição da coluna; a nota de aprovação com duas casas é arredondada a uma.
-- As tabelas e as colunas novas do perfil saem no down da 000016.

ALTER TABLE escola
    ADD COLUMN media_minima         numeric(3,1) NOT NULL DEFAULT 6.0  CHECK (media_minima BETWEEN 0 AND 10),
    ADD COLUMN frequencia_minima    numeric(4,1) NOT NULL DEFAULT 75.0 CHECK (frequencia_minima BETWEEN 0 AND 100),
    ADD COLUMN casas_decimais_nota  smallint     NOT NULL DEFAULT 1    CHECK (casas_decimais_nota BETWEEN 0 AND 2),
    ADD COLUMN criterio_denominador criterio_denominador NOT NULL DEFAULT 'cadastrados',
    ADD COLUMN criterio_media_anual criterio_media_anual NOT NULL DEFAULT 'nota_exata';

UPDATE escola e
   SET media_minima         = CASE WHEN p.nota_aprovacao BETWEEN 0 AND 10 THEN round(p.nota_aprovacao, 1) ELSE 6.0 END,
       frequencia_minima    = p.frequencia_minima,
       casas_decimais_nota  = p.casas_decimais,
       criterio_denominador = p.criterio_denominador,
       criterio_media_anual = p.criterio_media_anual
  FROM (SELECT pa.*
          FROM perfil_avaliacao pa
          JOIN ano_letivo a ON a.id = pa.ano_letivo_id
         ORDER BY a.ano DESC
         LIMIT 1) p;

ALTER TABLE fechamento
    ALTER COLUMN perfil_versao DROP NOT NULL,
    ALTER COLUMN perfil_efetivo DROP NOT NULL;
