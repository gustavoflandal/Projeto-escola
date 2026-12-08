import { useCallback } from 'react';
import { useSearchParams } from 'react-router-dom';

/** Tamanho padrão de página (ADR-0013). */
export const TAMANHO_PAGINA = 25;

/**
 * Página corrente guardada na URL (ADR-0013), para o "voltar" do navegador funcionar.
 * `parametro` distingue listas na mesma tela (ex.: "paginaUsuarios", "paginaB2").
 * A página 1 não aparece na URL. Valores inválidos valem 1.
 */
export function usePaginaNaUrl(parametro = 'pagina') {
  const [params, setParams] = useSearchParams();
  const lida = Number(params.get(parametro));
  const pagina = Number.isInteger(lida) && lida >= 1 ? lida : 1;

  const definir = useCallback(
    (nova: number, opcoes: { substituir?: boolean } = {}) => {
      setParams(
        (atuais) => {
          const proximos = new URLSearchParams(atuais);
          if (nova <= 1) proximos.delete(parametro);
          else proximos.set(parametro, String(nova));
          return proximos;
        },
        { replace: opcoes.substituir ?? false },
      );
    },
    [parametro, setParams],
  );

  return [pagina, definir] as const;
}

/** Total de páginas (no mínimo 1). */
export function totalDePaginas(total: number, tamanho = TAMANHO_PAGINA): number {
  return Math.max(1, Math.ceil(total / tamanho));
}

/** Fatia local de uma lista que já chegou inteira (alunos, dias do bimestre). */
export function fatiar<T>(lista: readonly T[], pagina: number, tamanho = TAMANHO_PAGINA): T[] {
  const inicio = (pagina - 1) * tamanho;
  return lista.slice(inicio, inicio + tamanho);
}
