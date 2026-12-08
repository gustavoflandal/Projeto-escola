import type { Ref } from 'react';
import './BarraDeContexto.css';

export interface ItemContexto {
  rotulo: string;
  valor: string;
}

interface Props {
  itens: ItemContexto[];
  /** Sem nenhuma turma vinculada, não há o que trocar: o botão some. */
  semTrocar?: boolean;
  expandido: boolean;
  idPainel: string;
  refBotao: Ref<HTMLButtonElement>;
  aoAlternar: () => void;
}

/**
 * Barra de contexto (M23, ADR-0030, T7): rótulo em `micro`/`ink-300` e valor em `titulo-p`,
 * no lugar dos três `select` nativos antes sempre visíveis no cabeçalho. O botão "Trocar"
 * abre o painel com o `SeletorContexto` existente (mesmo mecanismo em qualquer largura).
 */
export function BarraDeContexto({ itens, semTrocar, expandido, idPainel, refBotao, aoAlternar }: Props) {
  return (
    <div className="barra-contexto">
      <dl className="barra-contexto__itens">
        {itens.map((item) => (
          <div className="barra-contexto__item" key={item.rotulo}>
            <dt className="barra-contexto__rotulo">{item.rotulo}</dt>
            <dd className="barra-contexto__valor">{item.valor}</dd>
          </div>
        ))}
      </dl>
      {!semTrocar && (
        <button
          ref={refBotao}
          type="button"
          className="botao botao--secundario barra-contexto__trocar"
          aria-expanded={expandido}
          aria-controls={idPainel}
          onClick={aoAlternar}
        >
          Trocar
        </button>
      )}
    </div>
  );
}
