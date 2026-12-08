import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf, ErroApi } from './cliente';
import * as api from './perfilAvaliacao';
import { erroApi, servidorFalso } from '../testes/servidorFalso';

beforeEach(() => definirCsrf('tok-m8'));
afterEach(() => {
  vi.unstubAllGlobals();
  definirCsrf(null);
});

describe('cliente do perfil de avaliação (M8)', () => {
  it('leituras: GET sem CSRF; o PUT leva CSRF e o corpo como está', async () => {
    const s = servidorFalso({
      'GET /modelos-perfil-avaliacao': {
        corpo: [{ codigo: 'brasil', nome: 'Brasil', aConfirmar: false }],
      },
      'GET /anos-letivos/a%2F27/perfil-avaliacao': { corpo: { versao: 3 } },
      'PUT /anos-letivos/a27/perfil-avaliacao': { corpo: { versao: 4 } },
    });
    expect(await api.listarModelosPerfil()).toHaveLength(1);
    await api.obterPerfilAvaliacao('a/27');
    await api.salvarPerfilAvaliacao('a27', { versao: 3 } as api.CorpoPerfil);
    expect(s.recebidas[0]?.cabecalhos['X-CSRF-Token']).toBeUndefined();
    expect(s.recebidas[2]?.cabecalhos['X-CSRF-Token']).toBe('tok-m8');
    expect(s.de('PUT', '/anos-letivos/a27/perfil-avaliacao')[0]?.corpo).toEqual({ versao: 3 });
  });

  it('o envelope de 409 vira ErroApi com o código PERFIL_DESATUALIZADO', async () => {
    servidorFalso({
      'PUT /anos-letivos/a27/perfil-avaliacao': erroApi(
        409,
        'PERFIL_DESATUALIZADO',
        'Outra pessoa alterou.',
      ),
    });
    const erro = await api
      .salvarPerfilAvaliacao('a27', { versao: 1 } as api.CorpoPerfil)
      .catch((e: unknown) => e);
    expect(erro).toBeInstanceOf(ErroApi);
    expect(erro).toMatchObject({ status: 409, codigo: 'PERFIL_DESATUALIZADO' });
  });
});
