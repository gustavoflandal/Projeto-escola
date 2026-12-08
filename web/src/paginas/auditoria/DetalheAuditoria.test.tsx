import { screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { detalhe } from '../../testes/dadosAuditoria';
import { USUARIOS, erroApi, eu, renderizarApp, servidorFalso } from '../../testes/servidorFalso';
import { compararEstados } from './compararEstados';

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

const ID = '0190a1b2-0000-7000-8000-000000000001';

describe('/auditoria/:id: detalhe', () => {
  it('mostra antes e depois por campo, com a marca textual "alterado" só no que mudou', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      [`GET /auditoria/${ID}`]: { corpo: detalhe() },
    });
    renderizarApp(`/auditoria/${ID}`);

    const linhaSituacao = (await screen.findByRole('rowheader', { name: /situacao/ })).closest(
      'tr',
    ) as HTMLElement;
    expect(within(linhaSituacao).getByText('alterado')).toBeInTheDocument();
    expect(within(linhaSituacao).getByText('F')).toBeInTheDocument();
    expect(within(linhaSituacao).getByText('P')).toBeInTheDocument();
    const linhaObs = screen
      .getByRole('rowheader', { name: /observacao/ })
      .closest('tr') as HTMLElement;
    expect(within(linhaObs).queryByText('alterado')).not.toBeInTheDocument();
    expect(screen.getByRole('columnheader', { name: 'Antes' })).toBeInTheDocument();
    expect(screen.getByRole('columnheader', { name: 'Depois' })).toBeInTheDocument();

    expect(screen.getByText(/Beatriz Souza, aluno não encontrado/)).toBeInTheDocument();
    expect(screen.getByText(/Mozilla\/5.0/)).toBeInTheDocument();
    expect(screen.getByText('9f2c1ab07d3e44f2aa11')).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: /Copiar: Chave de integridade/ }),
    ).toBeInTheDocument();
  });

  it('cadastro mostra só "Depois"; exclusão, só "Antes"', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      [`GET /auditoria/${ID}`]: {
        corpo: detalhe({ acao: 'cadastro', valorAnterior: null, valorNovo: { nome: 'Novo' } }),
      },
    });
    const { unmount } = renderizarApp(`/auditoria/${ID}`);
    await screen.findByRole('columnheader', { name: 'Depois' });
    expect(screen.queryByRole('columnheader', { name: 'Antes' })).not.toBeInTheDocument();
    expect(screen.queryByText('alterado')).not.toBeInTheDocument();
    unmount();

    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      [`GET /auditoria/${ID}`]: {
        corpo: detalhe({ acao: 'exclusao', valorAnterior: { nome: 'Velho' }, valorNovo: null }),
      },
    });
    renderizarApp(`/auditoria/${ID}`);
    await screen.findByRole('columnheader', { name: 'Antes' });
    expect(screen.queryByRole('columnheader', { name: 'Depois' })).not.toBeInTheDocument();
  });

  it('acesso sem estados mostra "Sem estados registrados."; aguardando selagem sem chave', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      [`GET /auditoria/${ID}`]: {
        corpo: detalhe({
          acao: 'acesso',
          valorAnterior: null,
          valorNovo: null,
          selagem: { selado: false, cadeia: 'acesso', sequencia: null },
        }),
      },
    });
    renderizarApp(`/auditoria/${ID}`);
    expect(await screen.findByText('Sem estados registrados.')).toBeInTheDocument();
    expect(screen.getByText('Aguardando selagem')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Copiar/ })).not.toBeInTheDocument();
  });

  it('404 mostra "Registro não encontrado"', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      [`GET /auditoria/${ID}`]: erroApi(404, 'NAO_ENCONTRADO', 'Não encontrado.'),
    });
    renderizarApp(`/auditoria/${ID}`);
    expect(await screen.findByText('Registro não encontrado')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Voltar para a lista' })).toBeInTheDocument();
  });

  it('professor não vê o detalhe', async () => {
    servidorFalso({ 'GET /eu': eu(USUARIOS.regente) });
    renderizarApp(`/auditoria/${ID}`);
    expect(
      await screen.findByRole('heading', { name: 'Página não encontrada' }),
    ).toBeInTheDocument();
  });
});

describe('compararEstados', () => {
  it('campo só de um lado conta como alterado', () => {
    const r = compararEstados({ a: 1, b: 2 }, { b: 2, c: 3 });
    expect(r.modo).toBe('comparacao');
    expect(r.linhas.find((l) => l.campo === 'a')).toMatchObject({
      alterado: true,
      depois: undefined,
    });
    expect(r.linhas.find((l) => l.campo === 'b')?.alterado).toBe(false);
    expect(r.linhas.find((l) => l.campo === 'c')).toMatchObject({
      alterado: true,
      antes: undefined,
    });
  });
});
