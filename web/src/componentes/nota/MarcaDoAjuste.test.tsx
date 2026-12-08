// A marca do ajuste no quadro rola o quadro ao abrir o detalhe, para que as colunas fixas à direita
// ("Resultado" e "Ações") não o cubram (revisão final do M8, I1).
import { fireEvent, render, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ajusteDeTeste } from '../../testes/dadosM8';
import { MarcaDoAjuste } from './MarcaDoAjuste';

const rolar = vi.fn();

beforeEach(() => {
  rolar.mockClear();
  Element.prototype.scrollIntoView = rolar;
});

afterEach(() => {
  // @ts-expect-error o jsdom não define scrollIntoView; remove o mock
  delete Element.prototype.scrollIntoView;
});

function abrir(container: HTMLElement) {
  const detalhes = container.querySelector('details') as HTMLDetailsElement;
  detalhes.open = true;
  fireEvent(detalhes, new Event('toggle'));
  return detalhes;
}

describe('MarcaDoAjuste: detalhe visível sob as colunas fixas do quadro', () => {
  it('no quadro, ao abrir, rola o detalhe para dentro da vista', async () => {
    const { container } = render(
      <div className="quadro__wrapper">
        <MarcaDoAjuste ajuste={ajusteDeTeste()} casas={1} />
      </div>,
    );
    expect(rolar).not.toHaveBeenCalled();
    abrir(container);
    await waitFor(() => expect(rolar).toHaveBeenCalledTimes(1));
    expect(rolar).toHaveBeenCalledWith({ inline: 'nearest', block: 'nearest' });
  });

  it('ao fechar, não rola', () => {
    const { container } = render(
      <div className="quadro__wrapper">
        <MarcaDoAjuste ajuste={ajusteDeTeste()} casas={1} />
      </div>,
    );
    const detalhes = container.querySelector('details') as HTMLDetailsElement;
    detalhes.open = false;
    fireEvent(detalhes, new Event('toggle'));
    expect(rolar).not.toHaveBeenCalled();
  });

  it('fora do quadro (boletim), não rola a página', () => {
    const { container } = render(<MarcaDoAjuste ajuste={ajusteDeTeste()} casas={1} />);
    abrir(container);
    expect(rolar).not.toHaveBeenCalled();
  });
});
