import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react';
import {
  aplicarPreferenciaTema,
  lerPreferenciaTema,
  salvarPreferenciaTema,
  sistemaPrefereEscuro,
  type PreferenciaTema,
} from './tema';
import { ContextoTema, type ValorTema } from './contextoTema';

export function ProvedorTema({ children }: { children: ReactNode }) {
  const [preferencia, setPreferencia] = useState<PreferenciaTema>(lerPreferenciaTema);
  const [sistemaEscuro, setSistemaEscuro] = useState<boolean>(sistemaPrefereEscuro);

  useEffect(() => {
    if (typeof window.matchMedia !== 'function') return undefined;
    const consulta = window.matchMedia('(prefers-color-scheme: dark)');
    const aoMudar = (evento: MediaQueryListEvent) => setSistemaEscuro(evento.matches);
    consulta.addEventListener('change', aoMudar);
    return () => consulta.removeEventListener('change', aoMudar);
  }, []);

  useEffect(() => {
    aplicarPreferenciaTema(preferencia);
  }, [preferencia]);

  const definirPreferencia = useCallback((nova: PreferenciaTema) => {
    salvarPreferenciaTema(nova);
    setPreferencia(nova);
  }, []);

  const valor = useMemo<ValorTema>(
    () => ({
      preferencia,
      efetivo: preferencia === 'sistema' ? (sistemaEscuro ? 'escuro' : 'claro') : preferencia,
      definirPreferencia,
    }),
    [preferencia, sistemaEscuro, definirPreferencia],
  );

  return <ContextoTema.Provider value={valor}>{children}</ContextoTema.Provider>;
}
