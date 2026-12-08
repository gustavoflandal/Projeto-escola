import { useContext } from 'react';
import { ContextoAjuda } from './contextoAjuda';

export function useAjuda() {
  const contexto = useContext(ContextoAjuda);
  if (!contexto) {
    throw new Error('useAjuda deve ser usado dentro de AjudaProvider');
  }
  return contexto;
}
