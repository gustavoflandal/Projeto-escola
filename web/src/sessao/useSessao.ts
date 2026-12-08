import { useContext } from 'react';
import { ContextoSessao, type ValorSessao } from './contextoSessao';

export function useSessao(): ValorSessao {
  const valor = useContext(ContextoSessao);
  if (!valor) throw new Error('useSessao precisa estar dentro de <ProvedorSessao>.');
  return valor;
}
