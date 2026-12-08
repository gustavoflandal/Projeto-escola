// Nível 2 (M23, ADR-0030): abas do objeto aberto (a turma, hoje; um contrato ou um
// funcionário, nos módulos futuros). Só existem com objeto em contexto; rolam na
// horizontal quando não couberem, trazendo a aba corrente à vista.
import { useEffect, useRef } from 'react';
import { NavLink } from 'react-router-dom';
import type { To } from 'react-router-dom';

export interface ItemDestino {
  chave: string;
  rotulo: string;
  to: To;
  atual: boolean;
}

interface Props {
  rotulo: string;
  itens: ItemDestino[];
}

export function AbasDoObjeto({ rotulo, itens }: Props) {
  const refAtual = useRef<HTMLAnchorElement>(null);

  useEffect(() => {
    // jsdom (testes) não implementa scrollIntoView; o encadeamento opcional
    // protege só contra `current` nulo, não contra o método ausente.
    refAtual.current?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' });
  }, [itens]);

  if (itens.length === 0) return null;

  return (
    <nav aria-label={rotulo} className="cabecalho__nav cabecalho__nav--abas">
      {itens.map((item) => (
        <NavLink
          key={item.chave}
          to={item.to}
          ref={item.atual ? refAtual : undefined}
          className="cabecalho__aba"
        >
          {item.rotulo}
        </NavLink>
      ))}
    </nav>
  );
}
