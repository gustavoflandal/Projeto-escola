import { createContext } from 'react';

export interface ValorAjuda {
  aberto: boolean;
  alternarAjuda: () => void;
  fecharAjuda: () => void;
}

export const ContextoAjuda = createContext<ValorAjuda | null>(null);
