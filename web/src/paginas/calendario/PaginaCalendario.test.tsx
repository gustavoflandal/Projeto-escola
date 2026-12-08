import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const CALENDARIO = {
  dias: [
    { id: 'dl1', data: '2026-02-02', periodoNumero: 1, letivo: true, motivoNaoLetivo: null },
    { id: 'dl2', data: '2026-02-03', periodoNumero: 1, letivo: true, motivoNaoLetivo: null },
    {
      id: 'dl3',
      data: '2026-02-16',
      periodoNumero: 1,
      letivo: false,
      motivoNaoLetivo: 'Carnaval',
    },
    { id: 'dl4', data: '2026-04-20', periodoNumero: 2, letivo: true, motivoNaoLetivo: null },
  ],
  totais: [
    { periodoNumero: 1, letivos: 2, previstos: 2 },
    { periodoNumero: 2, letivos: 1, previstos: 50 },
    { periodoNumero: 3, letivos: 0, previstos: null },
  ],
};

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('/calendario', () => {
  it('agrupa os dias por bimestre e compara os totais com o previsto por texto', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turmaResumo(false)]),
      'GET /turmas/t1/dias-letivos': { corpo: CALENDARIO },
    });
    renderizarApp('/calendario?turma=t1');

    const totais = await screen.findByRole('table', {
      name: 'Dias letivos por bimestre, comparados com o previsto',
    });
    const linhas = within(totais).getAllByRole('row');
    expect(linhas[1]).toHaveTextContent('Confere com o previsto');
    expect(linhas[2]).toHaveTextContent('Diverge: faltam 49 dias');
    expect(linhas[3]).toHaveTextContent('Sem previsão cadastrada');

    expect(screen.getByRole('heading', { name: '1º bimestre' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: '2º bimestre' })).toBeInTheDocument();
    const dias1 = screen.getByRole('table', { name: 'Dias do 1º bimestre' });
    expect(within(dias1).getByText('terça-feira')).toBeInTheDocument();
    expect(within(dias1).getByText('Não letivo: Carnaval')).toBeInTheDocument();

    // Professor sem regência: só leitura.
    expect(screen.queryByRole('button', { name: 'Incluir período' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Alterar/ })).not.toBeInTheDocument();
  });

  it('inclusão em lote envia o intervalo com segunda a sexta e mostra o resultado', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
      'GET /turmas/t1/dias-letivos': { corpo: { dias: [], totais: [] } },
      'POST /turmas/t1/dias-letivos': { corpo: { criados: 18, ignorados: 2 } },
    });
    const u = userEvent.setup();
    renderizarApp('/calendario?turma=t1');

    const de = await screen.findByLabelText('De');
    for (const dia of ['Segunda', 'Terça', 'Quarta', 'Quinta', 'Sexta']) {
      expect(screen.getByLabelText(dia)).toBeChecked();
    }
    expect(screen.getByLabelText('Sábado')).not.toBeChecked();

    fireEvent.change(de, { target: { value: '2026-02-02' } });
    fireEvent.change(screen.getByLabelText('Até'), { target: { value: '2026-02-27' } });
    await u.click(screen.getByRole('button', { name: 'Incluir período' }));

    expect(await screen.findByText('18 dias criados, 2 já existiam.')).toBeInTheDocument();
    expect(s.de('POST', '/turmas/t1/dias-letivos')[0]?.corpo).toEqual({
      intervalo: { inicio: '2026-02-02', fim: '2026-02-27', diasSemana: [1, 2, 3, 4, 5] },
    });
    expect(s.de('POST', '/turmas/t1/dias-letivos')[0]?.cabecalhos['X-CSRF-Token']).toBe('tok-csrf');
    // O calendário é recarregado depois da inclusão.
    expect(s.de('GET', '/turmas/t1/dias-letivos').length).toBeGreaterThan(1);
  });

  it('lote: valida localmente e mostra as datas fora dos bimestres (422)', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
      'GET /turmas/t1/dias-letivos': { corpo: { dias: [], totais: [] } },
      'POST /turmas/t1/dias-letivos': erroApi(
        422,
        'DATA_FORA_DOS_PERIODOS',
        'Há datas fora dos bimestres do ano letivo.',
        { '2026-12-28': 'fora dos bimestres' },
      ),
    });
    const u = userEvent.setup();
    renderizarApp('/calendario?turma=t1');

    await u.click(await screen.findByRole('button', { name: 'Incluir período' }));
    expect(screen.getByLabelText('De')).toHaveFocus();
    expect(screen.getByLabelText('De')).toHaveAccessibleDescription('Informe a data inicial.');

    fireEvent.change(screen.getByLabelText('De'), { target: { value: '2026-12-28' } });
    fireEvent.change(screen.getByLabelText('Até'), { target: { value: '2026-12-30' } });
    await u.click(screen.getByLabelText('Segunda'));
    await u.click(screen.getByLabelText('Sábado'));
    await u.click(screen.getByRole('button', { name: 'Incluir período' }));
    const alerta = await screen.findByText(/Há datas fora dos bimestres/);
    expect(alerta).toHaveTextContent('28/12/2026: fora dos bimestres');
    await waitFor(() => expect(alerta).toHaveFocus());
  });

  it('inclusão avulsa e marcação de dia não letivo com motivo', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.admin, [turmaResumo(false, undefined, { gerir: true })]),
      'GET /turmas/t1/dias-letivos': { corpo: CALENDARIO },
      'POST /turmas/t1/dias-letivos': { corpo: { criados: 0, ignorados: 1 } },
      'PATCH /dias-letivos/dl2': { corpo: {} },
    });
    const u = userEvent.setup();
    renderizarApp('/calendario?turma=t1');

    fireEvent.change(await screen.findByLabelText('Data'), { target: { value: '2026-02-03' } });
    await u.click(screen.getByRole('button', { name: 'Incluir dia' }));
    expect(await screen.findByText('0 dias criados, 1 já existia.')).toBeInTheDocument();
    expect(s.de('POST', '/turmas/t1/dias-letivos')[0]?.corpo).toEqual({ datas: ['2026-02-03'] });

    await u.click(screen.getByRole('button', { name: 'Alterar 03/02/2026' }));
    await u.click(screen.getByLabelText('Dia letivo'));
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    const motivo = screen.getByLabelText('Motivo de não ser letivo');
    expect(motivo).toHaveFocus();
    expect(motivo).toHaveAccessibleDescription(/Informe o motivo/);
    await u.type(motivo, 'Conselho de classe');
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    expect(await screen.findByText('Dia 03/02/2026 atualizado.')).toBeInTheDocument();
    expect(s.de('PATCH', '/dias-letivos/dl2')[0]?.corpo).toEqual({
      letivo: false,
      motivoNaoLetivo: 'Conselho de classe',
    });
  });

  it('"Remover dia" tem nome acessível que contém o texto visível, e Cancelar devolve o foco', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
      'GET /turmas/t1/dias-letivos': { corpo: CALENDARIO },
    });
    const u = userEvent.setup();
    renderizarApp('/calendario?turma=t1');
    const alterar = await screen.findByRole('button', { name: 'Alterar 03/02/2026' });
    await u.click(alterar);
    expect(alterar).toHaveAttribute('aria-expanded', 'true');
    const remover = screen.getByRole('button', { name: 'Remover dia 03/02/2026' });
    expect(remover).toHaveTextContent('Remover dia');

    await u.click(screen.getByRole('button', { name: 'Cancelar' }));
    expect(
      screen.queryByRole('button', { name: 'Remover dia 03/02/2026' }),
    ).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Alterar 03/02/2026' })).toHaveFocus();
  });

  it('sem nenhum dia da semana: todas as caixas ficam inválidas e descritas pelo erro', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
      'GET /turmas/t1/dias-letivos': { corpo: { dias: [], totais: [] } },
    });
    const u = userEvent.setup();
    renderizarApp('/calendario?turma=t1');
    fireEvent.change(await screen.findByLabelText('De'), { target: { value: '2026-02-02' } });
    fireEvent.change(screen.getByLabelText('Até'), { target: { value: '2026-02-27' } });
    for (const dia of ['Segunda', 'Terça', 'Quarta', 'Quinta', 'Sexta']) {
      await u.click(screen.getByLabelText(dia));
    }
    await u.click(screen.getByRole('button', { name: 'Incluir período' }));
    expect(screen.getByLabelText('Segunda')).toHaveFocus();
    for (const dia of ['Segunda', 'Terça', 'Quarta', 'Quinta', 'Sexta', 'Sábado']) {
      const caixa = screen.getByLabelText(dia);
      expect(caixa).toHaveAttribute('aria-invalid', 'true');
      expect(caixa).toHaveAccessibleDescription('Marque ao menos um dia da semana.');
    }
  });

  it('erro do servidor em intervalo.diasSemana vai para as caixas de dia da semana', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
      'GET /turmas/t1/dias-letivos': { corpo: { dias: [], totais: [] } },
      'POST /turmas/t1/dias-letivos': erroApi(400, 'CORPO_INVALIDO', 'Há campos inválidos.', {
        'intervalo.diasSemana': 'Use dias de 1 (segunda) a 6 (sábado).',
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/calendario?turma=t1');
    fireEvent.change(await screen.findByLabelText('De'), { target: { value: '2026-02-02' } });
    fireEvent.change(screen.getByLabelText('Até'), { target: { value: '2026-02-27' } });
    await u.click(screen.getByRole('button', { name: 'Incluir período' }));
    const segunda = screen.getByLabelText('Segunda');
    await waitFor(() => expect(segunda).toHaveFocus());
    expect(segunda).toHaveAttribute('aria-invalid', 'true');
    expect(segunda).toHaveAccessibleDescription('Use dias de 1 (segunda) a 6 (sábado).');
  });
});

describe('/calendario — paginação dos dias por bimestre', () => {
  it('acima de 25 dias pagina na tela; os totais continuam sobre a lista inteira', async () => {
    const dias = Array.from({ length: 30 }, (_, i) => {
      const data = new Date(Date.UTC(2026, 1, 2 + i)).toISOString().slice(0, 10);
      return { id: `d${i}`, data, periodoNumero: 1, letivo: true, motivoNaoLetivo: null };
    });
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turmaResumo(false)]),
      'GET /turmas/t1/dias-letivos': {
        corpo: { dias, totais: [{ periodoNumero: 1, letivos: 30, previstos: 30 }] },
      },
    });
    const u = userEvent.setup();
    renderizarApp('/calendario?turma=t1');

    const totais = await screen.findByRole('table', {
      name: 'Dias letivos por bimestre, comparados com o previsto',
    });
    expect(within(totais).getAllByRole('row')[1]).toHaveTextContent('30');
    expect(within(totais).getAllByRole('row')[1]).toHaveTextContent('Confere com o previsto');

    const tabela = screen.getByRole('table', { name: 'Dias do 1º bimestre' });
    expect(within(tabela).getAllByRole('rowheader')).toHaveLength(25);
    const nav = screen.getByRole('navigation', { name: 'Paginação de dias do 1º bimestre' });
    await u.click(within(nav).getByRole('button', { name: 'Próxima' }));
    expect(
      within(screen.getByRole('table', { name: 'Dias do 1º bimestre' })).getAllByRole('rowheader'),
    ).toHaveLength(5);
    expect(screen.getByRole('heading', { name: '1º bimestre' })).toHaveFocus();
  });
});
