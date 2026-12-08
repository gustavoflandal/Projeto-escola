// Hook que resolve o número do bimestre (1–4) do contexto no UUID do bimestre do ano letivo.
// Necessário porque o contexto armazena o número, mas as rotas do M3 precisam do ID.
import { useMemo } from 'react';
import { listarAnosLetivos } from '../../api/estrutura';
import { useRecurso } from '../dados/useRecurso';

export interface ResultadoPeriodoId {
  periodoId: string | null;
  carregando: boolean;
  erro: unknown;
}

/**
 * Resolve o UUID do bimestre a partir do ano letivo (ano) e do número do bimestre.
 * Carrega a lista de anos letivos uma vez e a mantém em cache.
 */
export function usePeriodoId(
  anoLetivoAno: number | null,
  periodoNumero: number | null,
): ResultadoPeriodoId {
  const recurso = useRecurso('anos-letivos', listarAnosLetivos);

  const periodoId = useMemo(() => {
    if (!anoLetivoAno || !periodoNumero || !recurso.dados) return null;
    const anoLetivo = recurso.dados.find((a) => a.ano === anoLetivoAno);
    if (!anoLetivo) return null;
    const periodo = anoLetivo.periodos.find((b) => b.numero === periodoNumero);
    return periodo?.id ?? null;
  }, [anoLetivoAno, periodoNumero, recurso.dados]);

  return {
    periodoId,
    carregando: recurso.carregando,
    erro: recurso.erro,
  };
}
