import type { NotaTexto, PerfilResumo } from '../../api/tipos';
import { valorExibido } from './formatoDeNota';
import './Nota.css';

interface Props {
  nota: NotaTexto | null;
  conceito: string | undefined;
  expressao: PerfilResumo['expressao'];
  casas: number;
}

/** Nota na célula: número, conceito ou os dois (o conceito vai numa segunda linha, em texto). */
export function ValorDeNota({ nota, conceito, expressao, casas }: Props) {
  const v = valorExibido(nota, conceito, expressao, casas);
  return (
    <>
      {v.principal}
      {v.secundario !== '' && <span className="nota__conceito">{v.secundario}</span>}
    </>
  );
}
