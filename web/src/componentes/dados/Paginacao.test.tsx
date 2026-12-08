import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, useLocation } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { Paginacao } from './Paginacao';
import { fatiar, totalDePaginas, usePaginaNaUrl } from './usePaginaNaUrl';

const ITENS = Array.from({ length: 60 }, (_, i) => `Item ${i + 1}`);

function Lista({ itens = ITENS }: { itens?: string[] }) {
  const [paginaUrl, definir] = usePaginaNaUrl('pagina');
  const totalPaginas = totalDePaginas(itens.length);
  const pagina = Math.min(paginaUrl, totalPaginas);
  const local = useLocation();
  return (
    <>
      <h2 id="lista-titulo" tabIndex={-1}>
        Itens
      </h2>
      <ul>
        {fatiar(itens, pagina).map((i) => (
          <li key={i}>{i}</li>
        ))}
      </ul>
      <Paginacao
        rotulo="itens"
        pagina={pagina}
        totalPaginas={totalPaginas}
        totalItens={itens.length}
        nomeItens="itens"
        aoMudar={definir}
        idInicioLista="lista-titulo"
      />
      <output data-testid="busca">{local.search}</output>
    </>
  );
}

function renderizar(caminho = '/', itens?: string[]) {
  return render(
    <MemoryRouter initialEntries={[caminho]}>
      <Lista itens={itens} />
    </MemoryRouter>,
  );
}

describe('Paginacao', () => {
  it('mostra "Página X de Y" num nav rotulado, com a página atual anunciada', () => {
    renderizar();
    const nav = screen.getByRole('navigation', { name: 'Paginação de itens' });
    expect(nav).toHaveTextContent('Página 1 de 3');
    expect(nav).toHaveTextContent('60 itens');
    expect(screen.getByText('Página 1 de 3')).toHaveAttribute('aria-current', 'page');
    expect(screen.getByText('Página 1 de 3').parentElement).toHaveAttribute('aria-live', 'polite');
    expect(screen.getAllByRole('listitem')).toHaveLength(25);
  });

  it('Próxima e Anterior mudam a página, a URL e levam o foco ao início da lista', async () => {
    const u = userEvent.setup();
    renderizar();
    await u.click(screen.getByRole('button', { name: 'Próxima' }));
    expect(screen.getByText('Página 2 de 3')).toBeInTheDocument();
    expect(screen.getByTestId('busca')).toHaveTextContent('?pagina=2');
    expect(screen.getAllByRole('listitem')[0]).toHaveTextContent('Item 26');
    expect(screen.getByRole('heading', { name: 'Itens' })).toHaveFocus();

    await u.click(screen.getByRole('button', { name: 'Anterior' }));
    expect(screen.getByText('Página 1 de 3')).toBeInTheDocument();
    // A página 1 não aparece na URL.
    expect(screen.getByTestId('busca')).toHaveTextContent(/^$/);
  });

  it('nos limites, o botão fica com aria-disabled, continua focável e não faz nada', async () => {
    const u = userEvent.setup();
    renderizar('/?pagina=3');
    expect(screen.getByText('Página 3 de 3')).toBeInTheDocument();
    expect(screen.getAllByRole('listitem')).toHaveLength(10);
    const proxima = screen.getByRole('button', { name: 'Próxima' });
    expect(proxima).toHaveAttribute('aria-disabled', 'true');
    expect(proxima).toBeEnabled();
    await u.click(proxima);
    expect(screen.getByText('Página 3 de 3')).toBeInTheDocument();
    expect(screen.getByTestId('busca')).toHaveTextContent('?pagina=3');

    await u.click(screen.getByRole('button', { name: 'Anterior' }));
    await u.click(screen.getByRole('button', { name: 'Anterior' }));
    const anterior = screen.getByRole('button', { name: 'Anterior' });
    expect(anterior).toHaveAttribute('aria-disabled', 'true');
    await u.click(anterior);
    expect(screen.getByText('Página 1 de 3')).toBeInTheDocument();
  });

  it('página da URL inválida ou além do fim é tratada', () => {
    renderizar('/?pagina=abc');
    expect(screen.getByText('Página 1 de 3')).toBeInTheDocument();
  });

  it('página além do fim mostra a última', () => {
    renderizar('/?pagina=9');
    expect(screen.getByText('Página 3 de 3')).toBeInTheDocument();
  });

  it('com 25 itens ou menos, não há paginação', () => {
    renderizar('/', ITENS.slice(0, 25));
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
    expect(screen.getAllByRole('listitem')).toHaveLength(25);
  });
});
