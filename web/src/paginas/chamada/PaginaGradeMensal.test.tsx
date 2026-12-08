import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { GradeMensal } from '../../api/tipos';
import { MATEMATICA, PORTUGUES, turma7A } from '../../testes/dadosChamada';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const GRADE: GradeMensal = {
  mes: '2026-03',
  aulas: [
    { data: '2026-03-02', ordem: 1, situacao: 'completa' },
    { data: '2026-03-03', ordem: 1, situacao: 'parcial' },
  ],
  alunos: [
    {
      id: 'a1',
      numero: 1,
      nome: 'Alice Prado',
      ativo: true,
      estados: ['P', 'F'],
      totais: { presentes: 1, faltas: 1, justificadas: 0 },
    },
    {
      id: 'a2',
      numero: 2,
      nome: 'Bruno Lima',
      ativo: false,
      estados: ['FJ', null],
      totais: { presentes: 0, faltas: 0, justificadas: 1 },
    },
  ],
  totaisPorAula: [
    { presentes: 1, faltas: 0, justificadas: 1 },
    { presentes: 0, faltas: 1, justificadas: 0 },
  ],
};

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('/chamada/grade', () => {
  it('mostra a letra de cada célula e os totais por linha e por coluna do servidor', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/chamada': { corpo: GRADE },
    });
    renderizarApp('/chamada/grade?turma=t1&mes=2026-03');

    const tabela = await screen.findByRole('table', { name: 'Chamada de março de 2026' });
    expect(s.de('GET', '/turmas/t1/chamada')[0]?.busca.get('mes')).toBe('2026-03');
    expect(s.de('GET', '/turmas/t1/chamada')[0]?.busca.has('disciplinaId')).toBe(false);

    const linhas = within(tabela).getAllByRole('row');
    // Cabeçalho, 2 alunos, 3 linhas de totais.
    expect(linhas).toHaveLength(6);
    const alice = linhas[1] as HTMLElement;
    expect(
      within(alice).getByRole('img', { name: 'Alice Prado, 02/03: Presente (P)' }),
    ).toHaveTextContent('P');
    expect(
      within(alice).getByRole('img', { name: 'Alice Prado, 03/03: Falta (F)' }),
    ).toHaveTextContent('F');
    expect(
      within(alice)
        .getAllByRole('cell')
        .map((c) => c.textContent)
        .slice(-3),
    ).toEqual(['1', '1', '0']);

    const bruno = linhas[2] as HTMLElement;
    expect(within(bruno).getByText('(saiu da turma)')).toBeInTheDocument();
    expect(
      within(bruno).getByRole('img', { name: 'Bruno Lima, 02/03: Falta justificada (FJ)' }),
    ).toBeInTheDocument();
    expect(
      within(bruno).getByRole('img', { name: 'Bruno Lima, 03/03: Sem lançamento' }),
    ).toBeInTheDocument();

    const faltas = linhas[4] as HTMLElement;
    expect(within(faltas).getByRole('rowheader')).toHaveTextContent('Faltas');
    expect(
      within(faltas)
        .getAllByRole('cell')
        .map((c) => c.textContent)
        .slice(0, 2),
    ).toEqual(['0', '1']);
    // Situação da aula por escrito no cabeçalho.
    expect(within(linhas[0] as HTMLElement).getByText('parcial')).toBeInTheDocument();
  });

  it('troca de mês pela URL', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/chamada': (req) => ({
        corpo: { ...GRADE, mes: req.busca.get('mes'), aulas: [], alunos: [], totaisPorAula: [] },
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/chamada/grade?turma=t1&mes=2026-03');
    await screen.findByText('Nenhuma aula neste mês até hoje.');
    await u.click(screen.getByRole('button', { name: 'Mês anterior' }));
    await screen.findByText('Nenhuma aula neste mês até hoje.');
    expect(s.de('GET', '/turmas/t1/chamada').map((r) => r.busca.get('mes'))).toContain('2026-02');
    expect(screen.getByLabelText('Mês')).toHaveValue('2026-02');
  });

  it('turma por disciplina: pede a disciplina e usa a do seletor de contexto', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao, [turma7A([MATEMATICA, PORTUGUES])]),
      'GET /turmas/t7/chamada': { corpo: GRADE },
    });
    const u = userEvent.setup();
    renderizarApp('/chamada/grade?turma=t7&mes=2026-03');

    expect(await screen.findByText(/Escolha a disciplina para ver a grade/)).toBeInTheDocument();
    expect(s.de('GET', '/turmas/t7/chamada')).toHaveLength(0);

    await u.selectOptions(screen.getByLabelText('Disciplina da grade'), 'd-mat');
    expect(
      await screen.findByRole('table', { name: 'Chamada de março de 2026 — Matemática' }),
    ).toBeInTheDocument();
    expect(s.de('GET', '/turmas/t7/chamada')[0]?.busca.get('disciplinaId')).toBe('d-mat');
  });
});
