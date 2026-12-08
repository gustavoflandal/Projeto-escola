import { createContext } from 'react';
import type { PreferenciaTema, TemaEfetivo } from './tema';

export interface ValorTema {
  preferencia: PreferenciaTema;
  efetivo: TemaEfetivo;
  definirPreferencia: (preferencia: PreferenciaTema) => void;
}

export const ContextoTema = createContext<ValorTema | null>(null);
