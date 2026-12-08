import type { ReactNode } from 'react';
import { MarcaTravado } from './Partes';

/** Ajuda do campo: a marca de travado, quando for o caso, antes do texto de apoio. */
export function ajudaDoCampo(travado: boolean, ajuda?: ReactNode): ReactNode {
  if (!travado) return ajuda;
  return (
    <>
      <MarcaTravado />
      {ajuda ? <> {ajuda}</> : null}
    </>
  );
}
