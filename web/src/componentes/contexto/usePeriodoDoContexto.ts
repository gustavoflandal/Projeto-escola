// O período do contexto (número da URL) resolvido no período do ano letivo da turma, com as datas.
import { useMemo } from 'react';
import { listarAnosLetivos } from '../../api/estrutura';
import type { Periodo } from '../../api/tipos';
import { useRecurso } from '../dados/useRecurso';

export interface ResultadoPeriodo {
  periodo: Periodo | null;
  /** Todos os períodos do ano da turma, para seletores (cópia de instrumentos). */
  periodosDoAno: (anoLetivo: number) => Periodo[];
  carregando: boolean;
  erro: unknown;
}

export function usePeriodoDoContexto(
  anoLetivo: number | null,
  numero: number | null,
): ResultadoPeriodo {
  const recurso = useRecurso('anos-letivos', listarAnosLetivos);
  const dados = recurso.dados;
  const periodo = useMemo(() => {
    if (!anoLetivo || !numero || !dados) return null;
    return dados.find((a) => a.ano === anoLetivo)?.periodos.find((p) => p.numero === numero) ?? null;
  }, [anoLetivo, numero, dados]);
  const periodosDoAno = (ano: number): Periodo[] =>
    (dados?.find((a) => a.ano === ano)?.periodos ?? []).slice().sort((a, b) => a.numero - b.numero);
  return { periodo, periodosDoAno, carregando: recurso.carregando, erro: recurso.erro };
}
