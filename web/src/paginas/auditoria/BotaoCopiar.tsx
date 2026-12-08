import { useState } from 'react';
import { TEXTOS_AUDITORIA as T } from '../../auditoria/textos';

/** Copia um texto para a área de transferência e confirma por escrito (não só por cor). */
export function BotaoCopiar({ texto, rotulo }: { texto: string; rotulo: string }) {
  const [copiado, setCopiado] = useState(false);

  async function copiar() {
    try {
      await navigator.clipboard.writeText(texto);
      setCopiado(true);
      setTimeout(() => setCopiado(false), 3000);
    } catch {
      setCopiado(false);
    }
  }

  return (
    <>
      <button
        type="button"
        className="botao botao--secundario"
        aria-label={`${T.copiar}: ${rotulo}`}
        onClick={() => void copiar()}
      >
        {T.copiar}
      </button>
      <span role="status" className="texto-secundario">
        {copiado ? T.copiado : ''}
      </span>
    </>
  );
}
