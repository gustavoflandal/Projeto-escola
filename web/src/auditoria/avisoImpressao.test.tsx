import { act, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../api/cliente';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../testes/servidorFalso';
import { avisarImpressao, reiniciarAvisosDeImpressao } from './registrarImpressao';

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
  reiniciarAvisosDeImpressao();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

function imprimir() {
  act(() => {
    window.dispatchEvent(new Event('beforeprint'));
  });
}

describe('aviso de impressão', () => {
  it('beforeprint envia um POST com a tela do telas.json e a turma do contexto', async () => {
    const { de } = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'POST /auditoria/impressao': { status: 204 },
      'GET /turmas/t1/alunos': { corpo: [] },
    });
    renderizarApp('/alunos?turma=t1');
    await screen.findByRole('heading', { name: /Alunos/ });

    imprimir();
    await waitFor(() => expect(de('POST', '/auditoria/impressao')).toHaveLength(1));
    expect(de('POST', '/auditoria/impressao')[0]?.corpo).toEqual({ tela: 'alunos', turmaId: 't1' });

    // disparos repetidos em menos de 10 s são agrupados
    imprimir();
    imprimir();
    await new Promise((r) => setTimeout(r, 30));
    expect(de('POST', '/auditoria/impressao')).toHaveLength(1);
  });

  it('o 500 mostra um aviso visível de que a impressão não foi registrada', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'POST /auditoria/impressao': erroApi(500, 'ERRO_INTERNO', 'falhou'),
      'GET /turmas/t1/alunos': { corpo: [] },
    });
    renderizarApp('/alunos?turma=t1');
    await screen.findByRole('heading', { name: /Alunos/ });
    imprimir();
    expect(await screen.findByRole('alert')).toHaveTextContent(/não foi registrada/);
  });

  it.each([
    [403, 'SEM_PERMISSAO'],
    [400, 'TELA_INVALIDA'],
  ])('o %i mostra a faixa de impressão não registrada', async (status, codigo) => {
    vi.spyOn(console, 'error').mockImplementation(() => undefined);
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'POST /auditoria/impressao': erroApi(status, codigo, 'x'),
      'GET /turmas/t1/alunos': { corpo: [] },
    });
    renderizarApp('/alunos?turma=t1');
    await screen.findByRole('heading', { name: /Alunos/ });
    imprimir();
    expect(await screen.findByRole('alert')).toHaveTextContent(/não foi registrada/);
  });

  it('o 404 não mostra a faixa', async () => {
    const { de } = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'POST /auditoria/impressao': erroApi(404, 'NAO_ENCONTRADO', 'x'),
      'GET /turmas/t1/alunos': { corpo: [] },
    });
    renderizarApp('/alunos?turma=t1');
    await screen.findByRole('heading', { name: /Alunos/ });
    imprimir();
    await waitFor(() => expect(de('POST', '/auditoria/impressao')).toHaveLength(1));
    await new Promise((r) => setTimeout(r, 30));
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('o 429 mostra a faixa de limite atingido, sem quebrar a tela', async () => {
    const { de } = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'POST /auditoria/impressao': erroApi(429, 'MUITAS_REQUISICOES', 'devagar'),
      'GET /turmas/t1/alunos': { corpo: [] },
    });
    renderizarApp('/alunos?turma=t1');
    await screen.findByRole('heading', { name: /Alunos/ });
    imprimir();
    await waitFor(() => expect(de('POST', '/auditoria/impressao')).toHaveLength(1));
    await new Promise((r) => setTimeout(r, 30));
    expect(await screen.findByRole('alert')).toHaveTextContent(/limite de avisos/);
    expect(screen.getByRole('heading', { name: /Alunos/ })).toBeInTheDocument();
  });
});

describe('avisarImpressao: objeto por tela', () => {
  it('boletim leva turmaId e alunoId da rota', async () => {
    const { de } = servidorFalso({ 'POST /auditoria/impressao': { status: 204 } });
    const r = await avisarImpressao({
      caminho: '/turmas/t9/alunos/a3/boletim',
      busca: '',
      turmaDoContexto: 't1',
    });
    expect(r).toBe('registrado');
    expect(de('POST', '/auditoria/impressao')[0]?.corpo).toEqual({
      tela: 'boletim',
      turmaId: 't9',
      alunoId: 'a3',
    });
  });

  it('presença do contraturno leva atividadeId', async () => {
    const { de } = servidorFalso({ 'POST /auditoria/impressao': { status: 204 } });
    await avisarImpressao({
      caminho: '/contraturno/atividades/at7/encontros',
      busca: '',
      turmaDoContexto: null,
    });
    expect(de('POST', '/auditoria/impressao')[0]?.corpo).toEqual({
      tela: 'contraturno.presenca',
      atividadeId: 'at7',
    });
  });

  it('a aba da administração escolhe a tela pela consulta', async () => {
    const { de } = servidorFalso({ 'POST /auditoria/impressao': { status: 204 } });
    await avisarImpressao({ caminho: '/admin', busca: '?aba=auditoria', turmaDoContexto: null });
    expect(de('POST', '/auditoria/impressao')[0]?.corpo).toEqual({ tela: 'admin.auditoria' });
  });

  it('depois da janela de 10 s, avisa de novo; 404 é ignorado sem alarme', async () => {
    let agora = 1000;
    const { de } = servidorFalso({ 'POST /auditoria/impressao': { status: 204 } });
    const ctx = { caminho: '/calendario', busca: '', turmaDoContexto: 't1' };
    expect(await avisarImpressao(ctx, () => agora)).toBe('registrado');
    expect(await avisarImpressao(ctx, () => agora)).toBe('agrupado');
    agora += 10_001;
    expect(await avisarImpressao(ctx, () => agora)).toBe('registrado');
    expect(de('POST', '/auditoria/impressao')).toHaveLength(2);

    servidorFalso({ 'POST /auditoria/impressao': erroApi(404, 'NAO_ENCONTRADO', 'x') });
    expect(await avisarImpressao({ ...ctx, caminho: '/chamada' }, () => agora)).toBe('recusado');
    servidorFalso({ 'POST /auditoria/impressao': erroApi(401, 'NAO_AUTENTICADO', 'x') });
    expect(await avisarImpressao({ ...ctx, caminho: '/calendario' }, () => agora + 20_000)).toBe(
      'falhou',
    );
    servidorFalso({ 'POST /auditoria/impressao': erroApi(403, 'SEM_PERMISSAO', 'x') });
    expect(await avisarImpressao({ ...ctx, caminho: '/conteudo' }, () => agora)).toBe('falhou');
  });

  it('rota desconhecida não envia nada', async () => {
    const { recebidas } = servidorFalso({});
    expect(await avisarImpressao({ caminho: '/nada', busca: '', turmaDoContexto: null })).toBe(
      'sem_tela',
    );
    expect(recebidas).toHaveLength(0);
  });
});
