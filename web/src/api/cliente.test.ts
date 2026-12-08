import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirAoNaoAutenticado, definirCsrf, ErroApi, obterCsrf, requisitar } from './cliente';
import { entrar, obterEu, sair, solicitarRecuperacao, trocarSenha } from './sessao';

function respostaJson(status: number, corpo?: unknown): Response {
  return new Response(corpo === undefined ? null : JSON.stringify(corpo), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const USUARIO = {
  id: 'u1',
  nome: 'Maria Souza',
  email: 'maria@escola.br',
  perfil: 'professor',
  trocarSenha: false,
};

let fetchMock: ReturnType<typeof vi.fn>;

function cabecalhosDaChamada(indice: number): Record<string, string> {
  const init = fetchMock.mock.calls[indice]?.[1] as RequestInit | undefined;
  return (init?.headers ?? {}) as Record<string, string>;
}

beforeEach(() => {
  fetchMock = vi.fn();
  vi.stubGlobal('fetch', fetchMock);
  definirCsrf(null);
});

afterEach(() => {
  vi.unstubAllGlobals();
  definirAoNaoAutenticado(null);
});

describe('cliente da API', () => {
  it('usa a base /api/v1, credentials same-origin e JSON', async () => {
    fetchMock.mockResolvedValueOnce(respostaJson(200, { ok: true }));
    await requisitar('GET', '/eu');
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/eu');
    expect(init.credentials).toBe('same-origin');
    expect(init.method).toBe('GET');
  });

  it('não envia CSRF no login e guarda o token recebido', async () => {
    fetchMock.mockResolvedValueOnce(respostaJson(200, { usuario: USUARIO, csrf: 'tok-123' }));
    definirCsrf('antigo');
    await entrar('maria@escola.br', 'segredo');
    expect(cabecalhosDaChamada(0)['X-CSRF-Token']).toBeUndefined();
    const init = fetchMock.mock.calls[0]?.[1] as RequestInit;
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body as string)).toEqual({ email: 'maria@escola.br', senha: 'segredo' });
    expect(obterCsrf()).toBe('tok-123');
  });

  it('envia X-CSRF-Token em escrita (POST, PUT, PATCH, DELETE)', async () => {
    definirCsrf('tok-abc');
    for (const metodo of ['POST', 'PUT', 'PATCH', 'DELETE'] as const) {
      fetchMock.mockResolvedValueOnce(respostaJson(204));
      await requisitar(metodo, '/qualquer', metodo === 'DELETE' ? undefined : { a: 1 });
    }
    for (let i = 0; i < 4; i++) {
      expect(cabecalhosDaChamada(i)['X-CSRF-Token']).toBe('tok-abc');
    }
  });

  it('não envia CSRF em GET', async () => {
    definirCsrf('tok-abc');
    fetchMock.mockResolvedValueOnce(respostaJson(200, {}));
    await requisitar('GET', '/turmas');
    expect(cabecalhosDaChamada(0)['X-CSRF-Token']).toBeUndefined();
  });

  it('troca de senha e saída levam o CSRF obtido em GET /eu', async () => {
    fetchMock.mockResolvedValueOnce(
      respostaJson(200, { usuario: USUARIO, csrf: 'do-eu', turmas: [] }),
    );
    await obterEu();
    fetchMock.mockResolvedValueOnce(respostaJson(204));
    await trocarSenha('velha-senha', 'nova-senha-longa');
    fetchMock.mockResolvedValueOnce(respostaJson(204));
    await sair();
    expect(cabecalhosDaChamada(1)['X-CSRF-Token']).toBe('do-eu');
    expect(cabecalhosDaChamada(2)['X-CSRF-Token']).toBe('do-eu');
    expect((fetchMock.mock.calls[2]?.[1] as RequestInit).method).toBe('DELETE');
    expect(obterCsrf()).toBeNull();
  });

  it('não envia CSRF no pedido de recuperação (rota pública)', async () => {
    definirCsrf('tok-abc');
    fetchMock.mockResolvedValueOnce(respostaJson(202));
    await solicitarRecuperacao('maria@escola.br');
    expect(cabecalhosDaChamada(0)['X-CSRF-Token']).toBeUndefined();
  });

  it('converte o envelope de erro em ErroApi com status, código, mensagem e campos', async () => {
    fetchMock.mockResolvedValueOnce(
      respostaJson(422, {
        erro: {
          codigo: 'SENHA_FRACA',
          mensagem: 'A senha é muito fraca.',
          campos: { novaSenha: 'Use pelo menos 10 caracteres.' },
        },
      }),
    );
    const erro = await requisitar('POST', '/senha/troca', {}).catch((e: unknown) => e);
    expect(erro).toBeInstanceOf(ErroApi);
    const e = erro as ErroApi;
    expect(e.status).toBe(422);
    expect(e.codigo).toBe('SENHA_FRACA');
    expect(e.mensagem).toBe('A senha é muito fraca.');
    expect(e.message).toBe('A senha é muito fraca.');
    expect(e.campos).toEqual({ novaSenha: 'Use pelo menos 10 caracteres.' });
  });

  it('erro sem envelope vira ErroApi genérico', async () => {
    fetchMock.mockResolvedValueOnce(new Response('<html>Bad Gateway</html>', { status: 502 }));
    const erro = (await requisitar('GET', '/eu').catch((e: unknown) => e)) as ErroApi;
    expect(erro).toBeInstanceOf(ErroApi);
    expect(erro.status).toBe(502);
    expect(erro.codigo).toBe('ERRO_INESPERADO');
  });

  it('falha de rede vira ErroApi SEM_CONEXAO', async () => {
    fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'));
    const erro = (await requisitar('GET', '/eu').catch((e: unknown) => e)) as ErroApi;
    expect(erro.codigo).toBe('SEM_CONEXAO');
    expect(erro.status).toBe(0);
  });

  it('401 em chamada autenticada aciona o redirecionamento para a entrada', async () => {
    const aoNaoAutenticado = vi.fn();
    definirAoNaoAutenticado(aoNaoAutenticado);
    definirCsrf('tok');
    fetchMock.mockResolvedValueOnce(
      respostaJson(401, { erro: { codigo: 'NAO_AUTENTICADO', mensagem: 'Sessão expirada.' } }),
    );
    await expect(requisitar('GET', '/turmas')).rejects.toMatchObject({ codigo: 'NAO_AUTENTICADO' });
    expect(aoNaoAutenticado).toHaveBeenCalledTimes(1);
    expect(obterCsrf()).toBeNull();
  });

  it('401 no login (credenciais inválidas) não redireciona', async () => {
    const aoNaoAutenticado = vi.fn();
    definirAoNaoAutenticado(aoNaoAutenticado);
    fetchMock.mockResolvedValueOnce(
      respostaJson(401, {
        erro: { codigo: 'CREDENCIAIS_INVALIDAS', mensagem: 'E-mail ou senha incorretos.' },
      }),
    );
    await expect(entrar('x@y.z', 'errada')).rejects.toMatchObject({
      status: 401,
      codigo: 'CREDENCIAIS_INVALIDAS',
    });
    expect(aoNaoAutenticado).not.toHaveBeenCalled();
  });
});
