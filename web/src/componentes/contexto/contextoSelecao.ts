import { createContext } from 'react';
import type { Selecao } from './selecao';

export interface ValorContexto {
  selecao: Selecao;
  alterar: (parcial: Partial<Selecao>) => void;
}

export const ContextoSelecao = createContext<ValorContexto | null>(null);
