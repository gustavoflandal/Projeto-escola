import { useContext } from 'react';
import { ContextoSelecao, type ValorContexto } from './contextoSelecao';

export function useContextoSelecao(): ValorContexto {
  const valor = useContext(ContextoSelecao);
  if (!valor) throw new Error('useContextoSelecao precisa estar dentro de <ProvedorContexto>.');
  return valor;
}
