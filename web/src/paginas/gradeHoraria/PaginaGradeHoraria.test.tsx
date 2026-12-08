import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { GradeHoraria } from '../../api/tipos';
import { MATEMATICA, PORTUGUES, turma7A } from '../../testes/dadosChamada';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';
import { hojeIso } from '../../util/formato';

const LAURA = { id: 'u-laura', nome: 'Laura Mendes' };

const GRADE: GradeHoraria = {
  vigenteDesde: '2026-02-09',
  itens: [
    { diaSemana: 1, ordem: 1, disciplina: MATEMATICA, professor: LAURA },
    { diaSemana: 1, ordem: 2, disciplina: MATEMATICA, professor: LAURA },
    { diaSemana: 2, ordem: 1, disciplina: PORTUGUES, professor: null },
  ],
  versoes: [{ vigenteDesde: '2026-02-09' }, { vigenteDesde: '2026-01-02' }],
};

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('/grade-horaria', () => {
  it('professor lê a grade (seg–sex, sábado sob pedido), sem edição, e vê versões anteriores', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /turmas/t7/grade-horaria': (req) => ({
        corpo:
          req.busca.get('data') === '2026-01-02'
            ? { ...GRADE, vigenteDesde: '2026-01-02', itens: [] }
            : GRADE,
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/grade-horaria?turma=t7');

    const tabela = await screen.findByRole('table', { name: 'Aulas da semana' });
    const cabecalhos = within(tabela)
      .getAllByRole('columnheader')
      .map((c) => c.textContent);
    expect(cabecalhos).toEqual(['Aula', 'Segunda', 'Terça', 'Quarta', 'Quinta', 'Sexta']);
    const linhas = within(tabela).getAllByRole('row');
    expect(linhas).toHaveLength(6); // cabeçalho + 5 aulas
    expect(within(linhas[1] as HTMLElement).getByText('Matemática')).toBeInTheDocument();
    expect(within(linhas[1] as HTMLElement).getByText('professor a definir')).toBeInTheDocument();
    expect(screen.getByText('09/02/2026')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Nova versão/ })).not.toBeInTheDocument();

    await u.click(screen.getByLabelText('Mostrar o sábado'));
    expect(
      within(tabela)
        .getAllByRole('columnheader')
        .map((c) => c.textContent),
    ).toContain('Sábado');

    await u.click(screen.getByRole('button', { name: 'Ver a versão de 02/01/2026' }));
    expect(await screen.findByText(/consultada em 02\/01\/2026/)).toBeInTheDocument();
    expect(s.de('GET', '/turmas/t7/grade-horaria').at(-1)?.busca.get('data')).toBe('2026-01-02');
  });

  it('coordenação cadastra uma nova versão com a disciplina de cada posição', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao, [turma7A([MATEMATICA, PORTUGUES], { gerir: true })]),
      'GET /turmas/t7/grade-horaria': { corpo: GRADE },
      'PUT /turmas/t7/grade-horaria': { corpo: GRADE },
    });
    const u = userEvent.setup();
    renderizarApp('/grade-horaria?turma=t7');

    await u.click(await screen.findByRole('button', { name: 'Nova versão da grade' }));
    const vigencia = screen.getByLabelText('Vale a partir de');
    expect(vigencia).toHaveValue(hojeIso());
    await u.clear(vigencia);
    await u.type(vigencia, '2026-03-02');
    expect(screen.getByLabelText('Segunda, 1ª aula')).toHaveValue('d-mat');
    await u.selectOptions(screen.getByLabelText('Segunda, 2ª aula'), '');
    await u.selectOptions(screen.getByLabelText('Quarta, 3ª aula'), 'd-por');
    await u.click(screen.getByRole('button', { name: 'Salvar a grade' }));

    expect(
      await screen.findByText('Grade horária salva. Vale a partir de 02/03/2026.'),
    ).toBeInTheDocument();
    expect(s.de('PUT', '/turmas/t7/grade-horaria')[0]?.corpo).toEqual({
      vigenteDesde: '2026-03-02',
      itens: [
        { diaSemana: 1, ordem: 1, disciplinaId: 'd-mat' },
        { diaSemana: 2, ordem: 1, disciplinaId: 'd-por' },
        { diaSemana: 3, ordem: 3, disciplinaId: 'd-por' },
      ],
    });
    expect(screen.getByRole('button', { name: 'Nova versão da grade' })).toHaveFocus();
  });

  it('erro por campo do servidor vai para "Vale a partir de"', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao, [turma7A([MATEMATICA], { gerir: true })]),
      'GET /turmas/t7/grade-horaria': {
        corpo: { vigenteDesde: null, itens: [], versoes: [] },
      },
      'PUT /turmas/t7/grade-horaria': erroApi(400, 'DADOS_INVALIDOS', 'Dados inválidos.', {
        vigenteDesde: 'A data está fora do ano letivo da turma.',
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/grade-horaria?turma=t7');
    expect(
      await screen.findByText('A turma ainda não tem grade horária cadastrada.'),
    ).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Cadastrar a grade' }));
    await u.click(screen.getByRole('button', { name: 'Salvar a grade' }));
    const vigencia = screen.getByLabelText('Vale a partir de');
    expect(vigencia).toHaveAccessibleDescription('A data está fora do ano letivo da turma.');
    expect(vigencia).toHaveFocus();
  });

  it('turma com regente não usa grade horária', async () => {
    servidorFalso({ 'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]) });
    renderizarApp('/grade-horaria?turma=t1');
    expect(await screen.findByText(/tem regente: a chamada é uma por dia/)).toBeInTheDocument();
  });
});
