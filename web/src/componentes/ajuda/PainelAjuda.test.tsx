import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { AjudaProvider } from './AjudaContexto';
import { PainelAjuda } from './PainelAjuda';
import { useAjuda } from './useAjuda';

/** Botão de teste que dispara o contexto de ajuda. */
function BotaoAbrirAjuda() {
  const { alternarAjuda, aberto } = useAjuda();
  return (
    <button type="button" onClick={alternarAjuda} data-testid="btn-alternar-ajuda">
      {aberto ? 'Painel aberto' : 'Painel fechado'}
    </button>
  );
}

/** Renderiza o painel com o botão de controle e o roteador. */
function renderizar(caminho = '/') {
  return render(
    <MemoryRouter initialEntries={[caminho]}>
      <AjudaProvider>
        <BotaoAbrirAjuda />
        <PainelAjuda />
      </AjudaProvider>
    </MemoryRouter>,
  );
}

beforeEach(() => {
  // Mock padrão para fetch de arquivos de ajuda
  vi.stubGlobal(
    'fetch',
    vi.fn().mockResolvedValue(
      new Response('# Título da ajuda\n\nConteúdo de teste.', {
        status: 200,
        headers: { 'Content-Type': 'text/plain' },
      }),
    ),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('PainelAjuda', () => {
  it('renderiza fechado por padrão', () => {
    renderizar();
    // aria-hidden=true oculta do accessibility tree; buscamos pelo data-testid
    const painel = screen.getByTestId('painel-ajuda');
    expect(painel).toHaveAttribute('aria-hidden', 'true');
    expect(painel).not.toHaveClass('ajuda-painel--aberto');
  });

  it('abre ao clicar no botão de ajuda via contexto', async () => {
    const u = userEvent.setup();
    renderizar();

    const botao = screen.getByTestId('btn-alternar-ajuda');
    await u.click(botao);

    const painel = screen.getByTestId('painel-ajuda');
    expect(painel).toHaveAttribute('aria-hidden', 'false');
    expect(painel).toHaveClass('ajuda-painel--aberto');
  });

  it('fecha com a tecla Escape quando aberto', async () => {
    const u = userEvent.setup();
    renderizar();

    await u.click(screen.getByTestId('btn-alternar-ajuda'));

    const painel = screen.getByTestId('painel-ajuda');
    expect(painel).toHaveAttribute('aria-hidden', 'false');

    await u.keyboard('{Escape}');

    expect(painel).toHaveAttribute('aria-hidden', 'true');
  });

  it('fecha ao clicar no botão Fechar dentro do painel', async () => {
    const u = userEvent.setup();
    renderizar();

    await u.click(screen.getByTestId('btn-alternar-ajuda'));

    const painel = screen.getByTestId('painel-ajuda');
    expect(painel).toHaveAttribute('aria-hidden', 'false');

    // Usa within para encontrar o botão fechar especificamente dentro do painel
    const botaoFechar = within(painel).getByRole('button', { name: 'Fechar ajuda' });
    await u.click(botaoFechar);

    expect(painel).toHaveAttribute('aria-hidden', 'true');
  });

  it('exibe o conteúdo carregado ao abrir (mock de fetch)', async () => {
    const u = userEvent.setup();
    renderizar('/chamada');

    await u.click(screen.getByTestId('btn-alternar-ajuda'));

    // Verifica que o fetch foi chamado com o arquivo correto
    await waitFor(() => {
      expect(vi.mocked(fetch)).toHaveBeenCalledWith('/ajuda/chamada.md');
    });

    const painel = screen.getByTestId('painel-ajuda');

    // Verifica que o conteúdo renderizado aparece dentro do painel
    await waitFor(() => {
      expect(within(painel).getByRole('heading', { level: 1 })).toHaveTextContent(
        'Título da ajuda',
      );
      expect(within(painel).getByText('Conteúdo de teste.')).toBeInTheDocument();
    });
  });

  it('exibe mensagem de erro quando o fetch falha', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response(null, { status: 404 })),
    );

    const u = userEvent.setup();
    renderizar();

    await u.click(screen.getByTestId('btn-alternar-ajuda'));

    await waitFor(() => {
      expect(
        screen.getByText('Não foi possível carregar o conteúdo de ajuda.'),
      ).toBeInTheDocument();
    });
  });

  it('carrega o arquivo correto para a rota /objetivos', async () => {
    const u = userEvent.setup();
    renderizar('/objetivos');

    await u.click(screen.getByTestId('btn-alternar-ajuda'));

    await waitFor(() => {
      expect(vi.mocked(fetch)).toHaveBeenCalledWith('/ajuda/objetivos.md');
    });
  });

  it('carrega geral.md para rotas desconhecidas', async () => {
    const u = userEvent.setup();
    renderizar('/rota-inexistente');

    await u.click(screen.getByTestId('btn-alternar-ajuda'));

    await waitFor(() => {
      expect(vi.mocked(fetch)).toHaveBeenCalledWith('/ajuda/geral.md');
    });
  });
});
