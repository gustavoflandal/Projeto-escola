import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, useLocation } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Rotas } from '../../App';
import { definirCsrf } from '../../api/cliente';
import { ProvedorSessao } from '../../sessao/ProvedorSessao';
import { ProvedorTema } from '../../tema/ProvedorTema';

const USUARIO = {
  id: 'u1',
  nome: 'Maria Souza',
  email: 'maria@escola.br',
  perfil: 'professor',
  trocarSenha: false,
};

function eu(turmas: unknown[]): Response {
  return new Response(JSON.stringify({ usuario: USUARIO, csrf: 'tok', turmas }), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  });
}

function MostrarBusca() {
  const local = useLocation();
  return <output data-testid="busca">{local.search}</output>;
}

function renderizar(caminho: string) {
  return render(
    <MemoryRouter initialEntries={[caminho]}>
      <ProvedorTema>
        <ProvedorSessao>
          <Rotas />
          <MostrarBusca />
        </ProvedorSessao>
      </ProvedorTema>
    </MemoryRouter>,
  );
}

beforeEach(() => {
  vi.stubGlobal('fetch', vi.fn());
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('SeletorContexto', () => {
  it('sem turmas: avisa e desabilita bimestre e disciplina; limpa a URL inválida', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(eu([]));
    renderizar('/?periodo=2');
    const turma = await screen.findByLabelText('Turma');
    expect(turma).toBeDisabled();
    expect(turma).toHaveDisplayValue('Nenhuma turma vinculada');
    expect(screen.getByLabelText('Bimestre')).toBeDisabled();
    expect(screen.getByLabelText('Disciplina')).toBeDisabled();
    await waitFor(() => expect(screen.getByTestId('busca')).toHaveTextContent(/^$/));
  });

  it('reflete a escolha na URL e a lembra para telas abertas sem parâmetros', async () => {
    const turmas = [
      {
        id: 't1',
        nome: '4º ano B',
        anoLetivo: 2026,
        regente: true,
        disciplinas: [{ id: 'd1', nome: 'Matemática' }],
      },
      { id: 't2', nome: '5º ano A', anoLetivo: 2026, regente: false, disciplinas: [] },
    ];
    vi.mocked(fetch).mockResolvedValueOnce(eu(turmas));
    const u = userEvent.setup();
    const { unmount } = renderizar('/');

    const turma = await screen.findByLabelText('Turma');
    expect(screen.getByLabelText('Bimestre')).toBeDisabled();
    await u.selectOptions(turma, 't1');
    await u.selectOptions(screen.getByLabelText('Bimestre'), '3');
    await u.selectOptions(screen.getByLabelText('Disciplina'), 'd1');

    const busca = new URLSearchParams(screen.getByTestId('busca').textContent ?? '');
    expect(busca.get('turma')).toBe('t1');
    expect(busca.get('periodo')).toBe('3');
    expect(busca.get('disciplina')).toBe('d1');
    unmount();

    // Outra tela aberta sem parâmetros: a escolha volta da memória local e vai para a URL.
    vi.mocked(fetch).mockResolvedValueOnce(eu(turmas));
    renderizar('/');
    await waitFor(() =>
      expect(screen.getByTestId('busca')).toHaveTextContent('turma=t1&periodo=3&disciplina=d1'),
    );
    expect(await screen.findByLabelText('Turma')).toHaveValue('t1');
  });

  it('trocar de turma descarta a disciplina que não pertence à nova turma', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      eu([
        {
          id: 't1',
          nome: '4º ano B',
          anoLetivo: 2026,
          regente: true,
          disciplinas: [{ id: 'd1', nome: 'Matemática' }],
        },
        {
          id: 't2',
          nome: '5º ano A',
          anoLetivo: 2026,
          regente: false,
          disciplinas: [{ id: 'd2', nome: 'Ciências' }],
        },
      ]),
    );
    const u = userEvent.setup();
    renderizar('/?turma=t1&periodo=1&disciplina=d1');
    const turma = await screen.findByLabelText('Turma');
    await u.selectOptions(turma, 't2');
    const busca = new URLSearchParams(screen.getByTestId('busca').textContent ?? '');
    expect(busca.get('turma')).toBe('t2');
    expect(busca.get('periodo')).toBe('1');
    expect(busca.has('disciplina')).toBe(false);
  });

  it('formato M1 de /eu: lista as disciplinas em que o usuário atua na turma escolhida', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      eu([
        {
          id: 't1',
          nome: '4ºB',
          anoLetivo: 2026,
          regente: false,
          disciplinas: [
            { id: 'd-ing', nome: 'Língua Inglesa' },
            { id: 'd-art', nome: 'Arte' },
          ],
        },
        { id: 't0', nome: '3ºA', anoLetivo: 2025, regente: true, disciplinas: [] },
      ]),
    );
    const u = userEvent.setup();
    renderizar('/');
    const turma = await screen.findByLabelText('Turma');
    expect(screen.getByRole('option', { name: '4ºB (2026)' })).toBeInTheDocument();
    expect(screen.getByRole('option', { name: '3ºA (2025)' })).toBeInTheDocument();
    expect(screen.getByLabelText('Disciplina')).toBeDisabled();

    await u.selectOptions(turma, 't1');
    const disciplina = screen.getByLabelText('Disciplina');
    expect(disciplina).toBeEnabled();
    const opcoes = Array.from((disciplina as HTMLSelectElement).options).map((o) => o.text);
    expect(opcoes).toEqual(['Selecione', 'Língua Inglesa', 'Arte']);
  });
});
