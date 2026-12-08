// Seletor de contexto com 1 a 6 períodos (M8, T15): a quantidade vem do ano letivo da turma.
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';
import { lerDaUrl } from './selecao';

function anoComPeriodos(n: number) {
  return {
    corpo: [
      {
        id: 'al-2026',
        ano: 2026,
        periodos: Array.from({ length: n }, (_, i) => ({
          id: `p-${i + 1}`,
          numero: i + 1,
          inicio: '2026-02-01',
          fim: '2026-12-01',
          diasPrevistos: 40,
        })),
      },
    ],
  };
}

function abrir(periodos: number, caminho = '/?turma=t1') {
  servidorFalso({
    'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    'GET /anos-letivos': anoComPeriodos(periodos),
  });
  return renderizarApp(caminho);
}

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('Seletor de contexto: períodos do ano da turma', () => {
  it('com 6 períodos, oferece os 6, chamados de "período"', async () => {
    abrir(6);
    const seletor = await screen.findByLabelText('Período');
    await waitFor(() => expect(seletor.querySelectorAll('option')).toHaveLength(7));
    const rotulos = Array.from(seletor.querySelectorAll('option')).map((o) => o.textContent);
    expect(rotulos).toEqual([
      'Selecione',
      '1º período',
      '2º período',
      '3º período',
      '4º período',
      '5º período',
      '6º período',
    ]);
  });

  it('com 3 períodos, oferece só os 3', async () => {
    abrir(3);
    const seletor = await screen.findByLabelText('Período');
    await waitFor(() => expect(seletor.querySelectorAll('option')).toHaveLength(4));
  });

  it('com 4 períodos, nada muda: "Bimestre" e 4 opções', async () => {
    abrir(4);
    const seletor = await screen.findByLabelText('Bimestre');
    await waitFor(() => expect(seletor.querySelectorAll('option')).toHaveLength(5));
    expect(screen.getByRole('option', { name: '4º bimestre' })).toBeInTheDocument();
    expect(screen.queryByRole('option', { name: '5º bimestre' })).not.toBeInTheDocument();
  });

  it('o 6º período escolhido vai para a URL e volta selecionado', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(6);
    const seletor = await screen.findByLabelText('Período');
    await waitFor(() => expect(seletor.querySelectorAll('option')).toHaveLength(7));
    await u.selectOptions(seletor, '6');
    await waitFor(() => expect(screen.getByLabelText('Período')).toHaveValue('6'));
  });

  it('sem resposta do ano letivo, vale o padrão de 4 períodos', async () => {
    servidorFalso({ 'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]) });
    renderizarApp('/?turma=t1');
    const seletor = await screen.findByLabelText('Bimestre');
    expect(seletor.querySelectorAll('option')).toHaveLength(5);
  });
});

describe('selecao: números de período da URL', () => {
  it.each([1, 2, 3, 4, 5, 6])('aceita o período %i', (n) => {
    expect(lerDaUrl(new URLSearchParams(`periodo=${n}`)).periodo).toBe(n);
  });

  it.each(['0', '7', 'x', ''])('recusa %j', (valor) => {
    expect(lerDaUrl(new URLSearchParams(`periodo=${valor}`)).periodo).toBeNull();
  });
});
