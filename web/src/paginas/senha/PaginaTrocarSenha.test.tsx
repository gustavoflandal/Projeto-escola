import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Rotas } from '../../App';
import { definirCsrf } from '../../api/cliente';
import { ProvedorSessao } from '../../sessao/ProvedorSessao';
import { ProvedorTema } from '../../tema/ProvedorTema';

function respostaJson(status: number, corpo?: unknown): Response {
  return new Response(corpo === undefined ? null : JSON.stringify(corpo), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const EU = {
  usuario: {
    id: 'u1',
    nome: 'Maria Souza',
    email: 'maria@escola.br',
    perfil: 'professor',
    trocarSenha: true,
  },
  csrf: 'tok',
  turmas: [],
};

let fetchMock: ReturnType<typeof vi.fn>;

beforeEach(() => {
  fetchMock = vi.fn().mockResolvedValueOnce(respostaJson(200, EU));
  vi.stubGlobal('fetch', fetchMock);
  definirCsrf(null);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

function renderizar() {
  return render(
    <MemoryRouter initialEntries={['/trocar-senha']}>
      <ProvedorTema>
        <ProvedorSessao>
          <Rotas />
        </ProvedorSessao>
      </ProvedorTema>
    </MemoryRouter>,
  );
}

describe('PaginaTrocarSenha', () => {
  it('erro local: foco no primeiro campo com erro, e a mensagem o descreve', async () => {
    const u = userEvent.setup();
    renderizar();
    await u.type(await screen.findByLabelText('Senha atual'), 'senha-antiga');
    await u.type(screen.getByLabelText('Nova senha'), 'curta');
    await u.type(screen.getByLabelText('Confirme a nova senha'), 'outra');
    await u.click(screen.getByRole('button', { name: 'Salvar nova senha' }));

    const nova = screen.getByLabelText('Nova senha');
    expect(nova).toHaveFocus();
    expect(nova).toHaveAttribute('aria-invalid', 'true');
    expect(nova).toHaveAccessibleDescription(/pelo menos 10 caracteres/);
    expect(screen.getByLabelText('Confirme a nova senha')).toHaveAccessibleDescription(
      'A confirmação não é igual à nova senha.',
    );
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('SENHA_ATUAL_INCORRETA do servidor: foco e mensagem na senha atual', async () => {
    fetchMock.mockResolvedValueOnce(
      respostaJson(422, {
        erro: { codigo: 'SENHA_ATUAL_INCORRETA', mensagem: 'A senha atual não confere.' },
      }),
    );
    const u = userEvent.setup();
    renderizar();
    await u.type(await screen.findByLabelText('Senha atual'), 'errada');
    await u.type(screen.getByLabelText('Nova senha'), 'nova-senha-longa');
    await u.type(screen.getByLabelText('Confirme a nova senha'), 'nova-senha-longa');
    await u.click(screen.getByRole('button', { name: 'Salvar nova senha' }));

    const atual = await screen.findByLabelText('Senha atual');
    await vi.waitFor(() => expect(atual).toHaveFocus());
    expect(atual).toHaveAccessibleDescription('A senha atual não confere.');
  });
});
