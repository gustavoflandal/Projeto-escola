import { useRef } from 'react';
import type { AjusteNotaFinal } from '../../api/tipos';
import { formatarMomento, formatarNota } from '../../util/formato';
import './Nota.css';
import { T_MARCA_AJUSTE } from './textos';

interface Props {
  ajuste: AjusteNotaFinal;
  casas: number;
}

/**
 * Marca em texto de que a nota final foi ajustada pelo professor. "Houve ajuste" vem de
 * `ajuste !== null` e `ajuste.valido`, nunca da comparação entre a média e a calculada.
 * Ajuste fora da regra (D-61) mostra "ajuste a revisar". Nota calculada e justificativa ficam no
 * detalhe, que abre com um toque.
 */
export function MarcaDoAjuste({ ajuste, casas }: Props) {
  const ref = useRef<HTMLDetailsElement>(null);

  // No quadro, as colunas "Resultado" e "Ações" ficam fixas à direita e cobririam o detalhe aberto
  // no tablet. Ao abrir, rola o quadro (cujo `scroll-padding-inline-end` reserva a largura dessas
  // colunas) até a célula inteira ficar visível. Fora do quadro (boletim), não rola nada.
  function aoAlternar() {
    const el = ref.current;
    if (!el || !el.open || !el.closest('.quadro__wrapper')) return;
    el.scrollIntoView({ inline: 'nearest', block: 'nearest' });
  }

  return (
    <details className="ajuste-marca" ref={ref} onToggle={aoAlternar}>
      <summary
        className={`ajuste-marca__resumo${ajuste.valido ? '' : ' ajuste-marca__resumo--revisar'}`}
      >
        {ajuste.valido ? T_MARCA_AJUSTE.ajustada : T_MARCA_AJUSTE.revisar}
      </summary>
      <div className="ajuste-marca__detalhe">
        <p>{T_MARCA_AJUSTE.calculada(formatarNota(ajuste.notaCalculadaNoAjuste, casas))}</p>
        {!ajuste.valido && <p>{T_MARCA_AJUSTE.revisarExplicacao}</p>}
        {ajuste.justificativa !== null && (
          <p>{T_MARCA_AJUSTE.justificativa(ajuste.justificativa)}</p>
        )}
        <p>{T_MARCA_AJUSTE.porQuem(ajuste.ajustadoPor.nome, formatarMomento(ajuste.ajustadoEm))}</p>
      </div>
    </details>
  );
}
