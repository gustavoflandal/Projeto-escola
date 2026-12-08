import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { MATEMATICA, turma7A } from '../../testes/dadosChamada';
import {
  USUARIOS,
  eu,
  paginado,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const PENDENCIAS = [
  {
    turma: { id: 't1', nome: '4ºB' },
    data: '2026-03-16',
    ordem: 1,
    disciplina: null,
    semChamada: true,
    semConteudo: true,
    temConteudoProgramado: true,
  },
  {
    turma: { id: 't7', nome: '7ºA' },
    data: '2026-03-13',
    ordem: 2,
    disciplina: MATEMATICA,
    semChamada: false,
    semConteudo: true,
    temConteudoProgramado: true,
  },
];

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('Painel — pendências', () => {
  it('lista as aulas pendentes com atalhos para a chamada e o conteúdo', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin, [turmaResumo(false), turma7A()]),
      'GET /painel/pendencias': (req) => paginado(PENDENCIAS, req.busca),
    });
    renderizarApp('/?turma=t1&periodo=1');

    expect(await screen.findByText('2 aulas pendentes.')).toBeInTheDocument();
    const itens = screen.getAllByRole('listitem');
    const primeiro = itens[0] as HTMLElement;
    expect(within(primeiro).getByRole('heading')).toHaveTextContent(
      '4ºB · segunda-feira, 16/03/2026',
    );
    expect(within(primeiro).getByText('Chamada não lançada')).toBeInTheDocument();
    expect(within(primeiro).getByText('Conteúdo pendente')).toBeInTheDocument();
    expect(
      within(primeiro).getByRole('link', { name: 'Fazer a chamada: 4ºB, 16/03/2026' }),
    ).toHaveAttribute('href', '/chamada?turma=t1&periodo=1&data=2026-03-16&aula=1');

    const segundo = itens[1] as HTMLElement;
    expect(within(segundo).getByRole('heading')).toHaveTextContent(
      '7ºA · sexta-feira, 13/03/2026 · 2ª aula · Matemática',
    );
    expect(within(segundo).queryByText('Chamada não lançada')).not.toBeInTheDocument();
    expect(
      within(segundo).queryByRole('link', { name: /Fazer a chamada/ }),
    ).not.toBeInTheDocument();
    expect(
      within(segundo).getByRole('link', {
        name: 'Registrar o conteúdo: 7ºA, 13/03/2026 · 2ª aula · Matemática',
      }),
    ).toBeInTheDocument();
  });

  it('pagina no servidor e avisa quando não há pendências', async () => {
    const muitas = Array.from({ length: 30 }, (_, i) => ({
      ...PENDENCIAS[0],
      data: `2026-03-${String(i + 1).padStart(2, '0')}`,
    }));
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /painel/pendencias': (req) => paginado(muitas, req.busca),
    });
    const u = userEvent.setup();
    renderizarApp('/?turma=t1');
    expect(await screen.findByText('Página 1 de 2')).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Próxima' }));
    expect(await screen.findByText('Página 2 de 2')).toBeInTheDocument();
    expect(s.de('GET', '/painel/pendencias').at(-1)?.busca.get('pagina')).toBe('2');
  });

  it('sem pendências', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /painel/pendencias': paginado([]),
    });
    renderizarApp('/');
    expect(
      await screen.findByText('Nenhuma pendência: chamadas e conteúdos em dia.'),
    ).toBeInTheDocument();
  });
});
