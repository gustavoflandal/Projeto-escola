// Nível 1 (M23, ADR-0030): destinos do módulo atual. De 3 a 6 itens; nunca quebra
// nem rola a 1024 px (regra 5 da ADR; verificado por navegacao.largura.test.ts).
import { NavLink } from 'react-router-dom';
import type { To } from 'react-router-dom';

export interface ItemDestino {
  chave: string;
  rotulo: string;
  to: To;
  fim?: boolean;
}

interface Props {
  rotulo: string;
  itens: ItemDestino[];
}

export function BarraDeDestinos({ rotulo, itens }: Props) {
  if (itens.length === 0) return null;
  return (
    <nav aria-label={rotulo} className="cabecalho__nav cabecalho__nav--barra">
      {itens.map((item) => (
        <NavLink key={item.chave} to={item.to} end={item.fim}>
          {item.rotulo}
        </NavLink>
      ))}
    </nav>
  );
}
