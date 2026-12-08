// Quantidade de períodos (2 a 6) do ano letivo da turma do contexto. Vem de GET /anos-letivos, o
// mesmo cache de chamada que o `usePeriodoId` usa. Enquanto não chega, ou se falhar, vale 4 (modelo
// Brasil): o seletor nunca fica sem opções e o comportamento com 4 períodos não muda.
import { listarAnosLetivos } from '../../api/estrutura';
import { useRecurso } from '../dados/useRecurso';
import { useTurmaDoContexto } from './useTurmaDoContexto';

export const PERIODOS_PADRAO = 4;

export function useQuantidadePeriodos(): number {
  const { turma } = useTurmaDoContexto();
  const ano = turma?.anoLetivo ?? null;
  const recurso = useRecurso(ano === null ? null : 'anos-letivos', listarAnosLetivos);
  const quantidade = recurso.dados?.find((a) => a.ano === ano)?.periodos.length;
  return quantidade && quantidade >= 1 && quantidade <= 6 ? quantidade : PERIODOS_PADRAO;
}
