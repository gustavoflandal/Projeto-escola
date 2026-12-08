import { Outlet } from 'react-router-dom';
import { ProvedorContexto } from '../contexto/ProvedorContexto';
import { AvisoImpressao } from '../../auditoria/AvisoImpressao';
import { Cabecalho } from './Cabecalho';

/** Moldura das telas autenticadas: cabeçalho com marca, seletor de contexto e conta. */
export function LayoutAutenticado() {
  return (
    <ProvedorContexto>
      <Cabecalho />
      <AvisoImpressao />
      <Outlet />
    </ProvedorContexto>
  );
}
