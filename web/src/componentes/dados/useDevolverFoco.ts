import { useCallback, useRef } from 'react';
import { flushSync } from 'react-dom';

/**
 * Devolve o foco a quem abriu um formulário ou painel quando ele fecha (WCAG 2.4.3).
 *
 * - `lembrar(elemento)` no clique que abre: guarda o elemento e o seu `id`;
 * - `fechar(mudanca)` aplica a mudança de estado que fecha (de forma síncrona) e devolve o foco:
 *   1. ao próprio elemento, se ele continua na página;
 *   2. senão, ao elemento com o mesmo `id` (o botão pode ter sido recriado);
 *   3. senão, ao elemento de reserva (`idReserva`, em geral o título da seção, com tabIndex -1).
 *
 * Por isso os botões que abrem painéis têm `id` estável.
 */
export function useDevolverFoco(idReserva: string) {
  const origem = useRef<{ elemento: HTMLElement | null; id: string | null }>({
    elemento: null,
    id: null,
  });

  /** Guarda quem abriu: o elemento (ou, se omitido, o que tem o foco) ou só um id. */
  const lembrar = useCallback((origemNova?: HTMLElement | string | null) => {
    if (typeof origemNova === 'string') {
      origem.current = { elemento: null, id: origemNova };
      return;
    }
    const ativo =
      origemNova ??
      (document.activeElement instanceof HTMLElement && document.activeElement !== document.body
        ? document.activeElement
        : null);
    origem.current = { elemento: ativo, id: ativo?.id || null };
  }, []);

  const devolver = useCallback(() => {
    const { elemento, id } = origem.current;
    const alvo =
      (elemento?.isConnected ? elemento : null) ??
      (id ? document.getElementById(id) : null) ??
      document.getElementById(idReserva);
    alvo?.focus();
  }, [idReserva]);

  const fechar = useCallback(
    (mudanca: () => void) => {
      flushSync(mudanca);
      devolver();
    },
    [devolver],
  );

  return { lembrar, devolver, fechar };
}
