-- 000017_escola_sem_parametros
-- M8 (ADR-0017, contrato docs/arquitetura/marcos/m8-perfil-de-avaliacao.md, seções 3.7 e 3.8, passo 7): fecha a
-- migração do perfil de avaliação iniciada na 000016.
--   1. preenche o instantâneo dos fechamentos que ainda não o têm (os feitos entre a 000016 e esta);
--   2. torna o instantâneo obrigatório (NOT NULL);
--   3. remove da escola os parâmetros de avaliação, que agora são do perfil do ano letivo (ADR-0017, item 1).
-- A tabela escola fica com os dados institucionais e permitir_aula_extra. Os tipos enum criterio_denominador e
-- criterio_media_anual continuam: o perfil os usa.

-- 1. Instantâneo dos fechamentos sem ele: o perfil EFETIVO da turma da disciplina (o perfil do ano mais o ajuste da
-- série da turma, como servico/perfil.Efetivo), no formato 1 do contrato (3.5). Decimais como texto canônico
-- (trim_scale), percentuais das faixas em pontos percentuais. Cada item que o ajuste sobrepõe (nota e base da
-- aprovação, reprovação, expressão, conceitos, modo do ajuste da nota final e o seu limite) vem do ajuste, se ele
-- traz o item; senão herda o do ano. Os fechamentos que já têm instantâneo são fatos históricos e não são tocados.
WITH efetivo AS (
    SELECT f.id AS fechamento_id,
           p.versao,
           p.escala_minima, p.escala_maxima, p.casas_decimais, p.conversao, p.faixas_conversao,
           p.criterio_denominador, p.criterio_media_anual, p.media_final, p.frequencia_minima,
           p.falta_justificada_conta,
           COALESCE(s.nota_aprovacao, p.nota_aprovacao)         AS nota_aprovacao,
           COALESCE(s.base_aprovacao, p.base_aprovacao)         AS base_aprovacao,
           COALESCE(s.permite_reprovacao, p.permite_reprovacao) AS permite_reprovacao,
           COALESCE(s.expressao, p.expressao)                   AS expressao,
           CASE WHEN s.conceitos IS NOT NULL THEN s.conceitos ELSE p.conceitos END AS conceitos,
           COALESCE(s.ajuste_final, p.ajuste_final)             AS ajuste_final,
           -- o modo e o limite do ajuste andam juntos: um ajuste "livre" não herda o limite do ano.
           CASE WHEN s.ajuste_final IS NOT NULL THEN s.ajuste_final_limite ELSE p.ajuste_final_limite END AS ajuste_final_limite
      FROM fechamento f
      JOIN turma_disciplina td ON td.id = f.turma_disciplina_id
      JOIN turma t ON t.id = td.turma_id
      JOIN periodo pe ON pe.id = f.periodo_id
      JOIN perfil_avaliacao p ON p.ano_letivo_id = pe.ano_letivo_id
      LEFT JOIN LATERAL (
          SELECT x.*
            FROM perfil_avaliacao_serie x
           WHERE x.perfil_avaliacao_id = p.id
             AND x.nivel_ensino = t.nivel_ensino
             AND t.ano_serie BETWEEN x.ano_de AND x.ano_ate
           LIMIT 1
      ) s ON true
     WHERE f.perfil_efetivo IS NULL OR f.perfil_versao IS NULL
)
UPDATE fechamento f
   SET perfil_versao = e.versao,
       perfil_efetivo = jsonb_build_object(
           'formato', 1,
           'escalaMinima', trim_scale(e.escala_minima)::text,
           'escalaMaxima', trim_scale(e.escala_maxima)::text,
           'casas', e.casas_decimais,
           'conversao', e.conversao,
           'faixas', COALESCE((SELECT jsonb_agg(jsonb_build_object(
                                        'percentualDe', trim_scale((x.item->>'percentualDe')::numeric)::text,
                                        'nota', trim_scale((x.item->>'nota')::numeric)::text) ORDER BY x.ordem)
                                 FROM jsonb_array_elements(e.faixas_conversao) WITH ORDINALITY AS x(item, ordem)),
                              '[]'::jsonb),
           'denominador', e.criterio_denominador::text,
           'mediaAnual', e.criterio_media_anual::text,
           'mediaFinal', e.media_final,
           'notaAprovacao', trim_scale(e.nota_aprovacao)::text,
           'baseAprovacao', e.base_aprovacao,
           'permiteReprovacao', e.permite_reprovacao,
           'frequenciaMinima', trim_scale(e.frequencia_minima)::text,
           'faltaJustificadaConta', e.falta_justificada_conta,
           'expressao', e.expressao,
           'conceitos', COALESCE((SELECT jsonb_agg(jsonb_build_object(
                                          'notaDe', trim_scale((x.item->>'notaDe')::numeric)::text,
                                          'rotulo', x.item->>'rotulo') ORDER BY x.ordem)
                                   FROM jsonb_array_elements(e.conceitos) WITH ORDINALITY AS x(item, ordem)),
                                '[]'::jsonb),
           'ajuste', e.ajuste_final,
           'limiteAjuste', CASE WHEN e.ajuste_final_limite IS NULL THEN NULL
                                ELSE to_jsonb(trim_scale(e.ajuste_final_limite)::text) END)
  FROM efetivo e
 WHERE e.fechamento_id = f.id;

-- 2. Instantâneo obrigatório: todo fechamento guarda o perfil com que foi feito (ADR-0017, item 6).
ALTER TABLE fechamento
    ALTER COLUMN perfil_versao SET NOT NULL,
    ALTER COLUMN perfil_efetivo SET NOT NULL;

-- 3. A escola deixa de ter os parâmetros de avaliação (3.7).
ALTER TABLE escola
    DROP COLUMN media_minima,
    DROP COLUMN frequencia_minima,
    DROP COLUMN casas_decimais_nota,
    DROP COLUMN criterio_denominador,
    DROP COLUMN criterio_media_anual;
