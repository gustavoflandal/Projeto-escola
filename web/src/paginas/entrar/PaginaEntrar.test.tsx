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

const NAO_AUTENTICADO = respostaJson(401, {
  erro: { codigo: 'NAO_AUTENTICADO', mensagem: 'Faça login para continuar.' },
});

function usuario(trocarSenha: boolean) {
  return {
    id: 'u1',
    nome: 'Maria Souza',
    email: 'maria@escola.br',
    perfil: 'professor' as const,
    trocarSenha,
  };
}

let fetchMock: ReturnType<typeof vi.fn>;

beforeEach(() => {
  fetchMock = vi.fn();
  vi.stubGlobal('fetch', fetchMock);
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

function renderizar(caminho = '/entrar') {
  return render(
    <MemoryRouter initialEntries={[caminho]}>
      <ProvedorTema>
        <ProvedorSessao>
          <Rotas />
        </ProvedorSessao>
      </ProvedorTema>
    </MemoryRouter>,
  );
}

async function preencherEEntrar() {
  const u = userEvent.setup();
  await u.type(await screen.findByLabelText('E-mail'), 'maria@escola.br');
  await u.type(screen.getByLabelText('Senha'), 'senha-qualquer');
  await u.click(screen.getByRole('button', { name: 'Entrar' }));
}

describe('PaginaEntrar', () => {
  it('mostra a logo, os campos e o link de recuperação', async () => {
    fetchMock.mockResolvedValueOnce(NAO_AUTENTICADO.clone());
    renderizar();
    expect(await screen.findByRole('heading', { name: 'Entrar' })).toBeInTheDocument();
    expect(screen.getByRole('img', { name: 'Alcance' })).toHaveAttribute('width', '220');
    expect(screen.getByRole('link', { name: 'Esqueci minha senha' })).toHaveAttribute(
      'href',
      '/recuperar-senha',
    );
  });

  it('exibe a mensagem do envelope de erro', async () => {
    fetchMock.mockResolvedValueOnce(NAO_AUTENTICADO.clone()).mockResolvedValueOnce(
      respostaJson(401, {
        erro: {
          codigo: 'CREDENCIAIS_INVALIDAS',
          mensagem:
            'E-mail ou senha incorretos. Depois de várias tentativas o acesso fica bloqueado.',
        },
      }),
    );
    renderizar();
    await preencherEEntrar();
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'E-mail ou senha incorretos. Depois de várias tentativas o acesso fica bloqueado.',
    );
    // Continua na tela de entrada, com a senha limpa, inválida e com o foco (WCAG 2.4.3).
    expect(screen.getByRole('heading', { name: 'Entrar' })).toBeInTheDocument();
    const senha = screen.getByLabelText('Senha');
    expect(senha).toHaveValue('');
    expect(senha).toHaveFocus();
    expect(senha).toHaveAttribute('aria-invalid', 'true');
    expect(senha).toHaveAccessibleDescription(/E-mail ou senha incorretos/);
  });

  it('com campos vazios, o botão segue habilitado e o envio aponta o erro de cada campo', async () => {
    fetchMock.mockResolvedValueOnce(NAO_AUTENTICADO.clone());
    const u = userEvent.setup();
    renderizar();
    const botao = await screen.findByRole('button', { name: 'Entrar' });
    expect(botao).toBeEnabled();
    expect(botao).not.toHaveAttribute('aria-disabled');

    await u.click(botao);
    const email = screen.getByLabelText('E-mail');
    expect(email).toHaveFocus();
    expect(email).toHaveAttribute('aria-invalid', 'true');
    expect(email).toHaveAccessibleDescription('Informe o e-mail.');
    expect(screen.getByLabelText('Senha')).toHaveAccessibleDescription('Informe a senha.');
    // Nenhuma chamada além da verificação inicial de sessão.
    expect(fetchMock).toHaveBeenCalledTimes(1);

    await u.type(email, 'maria@escola.br');
    await u.click(botao);
    expect(screen.getByLabelText('Senha')).toHaveFocus();
  });

  it('durante o envio usa aria-disabled e ignora o segundo envio', async () => {
    let liberar: (r: Response) => void = () => undefined;
    fetchMock
      .mockResolvedValueOnce(NAO_AUTENTICADO.clone())
      .mockReturnValueOnce(new Promise<Response>((r) => (liberar = r)));
    const u = userEvent.setup();
    renderizar();
    await preencherEEntrar();
    const botao = screen.getByRole('button', { name: 'Entrando…' });
    expect(botao).toHaveAttribute('aria-disabled', 'true');
    expect(botao).toBeEnabled();
    await u.click(botao);
    expect(fetchMock).toHaveBeenCalledTimes(2);
    liberar(
      respostaJson(401, {
        erro: { codigo: 'CREDENCIAIS_INVALIDAS', mensagem: 'E-mail ou senha incorretos.' },
      }),
    );
    expect(await screen.findByRole('alert')).toHaveTextContent('E-mail ou senha incorretos.');
  });

  it('redireciona para a troca de senha quando trocarSenha é verdadeiro', async () => {
    fetchMock
      .mockResolvedValueOnce(NAO_AUTENTICADO.clone())
      .mockResolvedValueOnce(respostaJson(200, { usuario: usuario(true), csrf: 'tok' }))
      .mockResolvedValueOnce(
        respostaJson(200, { usuario: usuario(true), csrf: 'tok', turmas: [] }),
      );
    renderizar();
    await preencherEEntrar();
    expect(await screen.findByRole('heading', { name: 'Trocar senha' })).toBeInTheDocument();
    expect(screen.getByText(/primeiro acesso/i)).toBeInTheDocument();
  });

  it('vai para o painel quando não precisa trocar a senha', async () => {
    fetchMock
      .mockResolvedValueOnce(NAO_AUTENTICADO.clone())
      .mockResolvedValueOnce(respostaJson(200, { usuario: usuario(false), csrf: 'tok' }))
      .mockResolvedValueOnce(
        respostaJson(200, { usuario: usuario(false), csrf: 'tok', turmas: [] }),
      );
    renderizar();
    await preencherEEntrar();
    expect(await screen.findByRole('heading', { name: 'Painel' })).toBeInTheDocument();
    expect(screen.getByText(/Você ainda não tem turma vinculada/)).toBeInTheDocument();
    expect(screen.getAllByText('Nenhuma turma vinculada').length).toBeGreaterThan(0);
  });

  it('rota protegida sem sessão leva para /entrar', async () => {
    fetchMock.mockResolvedValueOnce(NAO_AUTENTICADO.clone());
    renderizar('/');
    expect(await screen.findByRole('heading', { name: 'Entrar' })).toBeInTheDocument();
  });

  it('com troca de senha pendente, o painel leva para /trocar-senha', async () => {
    fetchMock.mockResolvedValueOnce(
      respostaJson(200, { usuario: usuario(true), csrf: 'tok', turmas: [] }),
    );
    renderizar('/');
    expect(await screen.findByRole('heading', { name: 'Trocar senha' })).toBeInTheDocument();
  });
});
