import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import {
  USUARIOS,
  erroApi,
  eu,
  paginado,
  renderizarApp,
  servidorFalso,
  type Requisicao,
} from '../../testes/servidorFalso';

const MODELOS = [{ codigo: 'brasil', nome: 'Brasil', aConfirmar: false }];

const periodos = (quantidade: number) =>
  Array.from({ length: quantidade }, (_, i) => ({
    id: `p${i + 1}`,
    numero: i + 1,
    inicio: `2027-0${i + 2}-01`,
    fim: `2027-0${i + 2}-20`,
    diasPrevistos: 30,
    peso: 1,
  }));

const ANO_2027 = { id: 'a27', ano: 2027, periodos: periodos(4) };

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('/admin — Anos letivos (M8)', () => {
  it('novo ano: modelo da API, 4 períodos sugeridos, de 2 a 6; o POST leva modelo e períodos sem peso', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /anos-letivos': { corpo: [] },
      'GET /modelos-perfil-avaliacao': { corpo: MODELOS },
      'POST /anos-letivos': (req: Requisicao) => ({
        status: 201,
        corpo: { id: 'a28', ano: 2028, periodos: periodos(5), ...(req.corpo as object) },
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=anos-letivos');
    await u.click(await screen.findByRole('button', { name: 'Novo ano letivo' }));

    const modelo = await screen.findByLabelText('Modelo de perfil de avaliação');
    await waitFor(() => expect(modelo).toHaveDisplayValue('Brasil'));
    const quantidade = screen.getByLabelText('Quantidade de períodos');
    expect(quantidade).toHaveValue('4');
    expect(Array.from((quantidade as HTMLSelectElement).options).map((o) => o.text)).toEqual([
      '2',
      '3',
      '4',
      '5',
      '6',
    ]);
    expect(screen.getByLabelText('Início do 4º bimestre')).toBeInTheDocument();

    await u.selectOptions(quantidade, '5');
    expect(screen.getByLabelText('Início do 5º período')).toBeInTheDocument();
    expect(screen.queryByLabelText('Início do 6º período')).not.toBeInTheDocument();

    await u.type(screen.getByLabelText('Ano'), '2028');
    const datas = [
      ['2028-02-01', '2028-03-31'],
      ['2028-04-01', '2028-05-31'],
      ['2028-06-01', '2028-07-31'],
      ['2028-08-01', '2028-09-30'],
      ['2028-10-01', '2028-12-15'],
    ] as const;
    datas.forEach(([inicio, fim], i) => {
      fireEvent.change(screen.getByLabelText(`Início do ${i + 1}º período`), {
        target: { value: inicio },
      });
      fireEvent.change(screen.getByLabelText(`Fim do ${i + 1}º período`), {
        target: { value: fim },
      });
    });
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    expect(await screen.findByText('Ano letivo 2028 salvo.')).toBeInTheDocument();

    const corpo = s.de('POST', '/anos-letivos')[0]?.corpo as {
      modelo: string;
      periodos: Record<string, unknown>[];
    };
    expect(corpo.modelo).toBe('brasil');
    expect(corpo.periodos).toHaveLength(5);
    expect(corpo.periodos.map((p) => p.numero)).toEqual([1, 2, 3, 4, 5]);
    expect(corpo.periodos.every((p) => !('peso' in p))).toBe(true);
  });

  it('o PUT dos períodos não reenvia o peso que o GET trouxe', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /anos-letivos': { corpo: [ANO_2027] },
      'PUT /anos-letivos/a27': { corpo: ANO_2027 },
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=anos-letivos');
    await u.click(await screen.findByRole('button', { name: 'Editar bimestres de 2027' }));
    // Não pede modelo na edição: o modelo é do ano já criado.
    expect(screen.queryByLabelText('Modelo de perfil de avaliação')).not.toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    expect(await screen.findByText('Ano letivo 2027 salvo.')).toBeInTheDocument();
    const corpo = s.de('PUT', '/anos-letivos/a27')[0]?.corpo as {
      periodos: Record<string, unknown>[];
    };
    expect(corpo.periodos).toHaveLength(4);
    for (const p of corpo.periodos) {
      expect(Object.keys(p).sort()).toEqual(['diasPrevistos', 'fim', 'inicio', 'numero']);
    }
    expect(s.de('GET', '/modelos-perfil-avaliacao')).toHaveLength(0);
  });

  it('PERFIL_TRAVADO e PERIODO_EM_USO aparecem no campo da quantidade de períodos', async () => {
    let chamada = 0;
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /anos-letivos': { corpo: [ANO_2027] },
      'PUT /anos-letivos/a27': () => {
        chamada += 1;
        return chamada === 1
          ? erroApi(422, 'PERFIL_TRAVADO', 'Não pode mudar depois da primeira avaliação do ano.')
          : erroApi(422, 'PERIODO_EM_USO', 'O 4º período tem objetivos e não pode ser removido.');
      },
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=anos-letivos');
    await u.click(await screen.findByRole('button', { name: 'Editar bimestres de 2027' }));
    await u.selectOptions(screen.getByLabelText('Quantidade de períodos'), '3');
    expect(screen.queryByLabelText('Início do 4º período')).not.toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Salvar' }));

    const quantidade = screen.getByLabelText('Quantidade de períodos');
    await waitFor(() => expect(quantidade).toHaveFocus());
    expect(quantidade).toHaveAttribute('aria-invalid', 'true');
    expect(quantidade).toHaveAccessibleDescription(/Não pode mudar depois da primeira avaliação/);

    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    await waitFor(() => expect(quantidade).toHaveAccessibleDescription(/não pode ser removido/));
  });

  it('a lista chama de "período" o ano que não tem 4 períodos', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /anos-letivos': { corpo: [{ id: 'a27', ano: 2027, periodos: periodos(3) }] },
    });
    renderizarApp('/admin?aba=anos-letivos');
    const tabela = await screen.findByRole('table', { name: 'Ano letivo 2027' });
    expect(within(tabela).getByRole('columnheader', { name: 'Período' })).toBeInTheDocument();
    expect(within(tabela).getByRole('rowheader', { name: '3º período' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Editar períodos de 2027' })).toBeInTheDocument();
  });
});

describe('/admin — Turmas: série (M8)', () => {
  const TURMA = {
    id: 't1',
    nome: '4ºB',
    turno: 'manha',
    ativa: true,
    anoLetivo: { id: 'a27', ano: 2027 },
    organizacao: 'unidocente',
    regente: { id: 'u-dani', nome: 'Danielle Regente' },
    serie: { nivel: 'fundamental', ano: 4 },
    souRegente: false,
    gerir: true,
    disciplinas: [],
  };
  const SEM_SERIE = { ...TURMA, id: 't2', nome: '5ºA', serie: null };
  const PROFESSORES = [
    {
      id: 'u-dani',
      nome: 'Danielle Regente',
      email: 'dani@escola.br',
      perfil: 'professor',
      ativo: true,
      trocarSenha: false,
      ultimoAcesso: null,
    },
  ];

  function servidor(extras: Record<string, Parameters<typeof servidorFalso>[0][string]> = {}) {
    return servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /anos-letivos': { corpo: [ANO_2027] },
      'GET /turmas': (req: Requisicao) => paginado([TURMA, SEM_SERIE], req.busca),
      'GET /usuarios': (req: Requisicao) => paginado(PROFESSORES, req.busca),
      ...extras,
    });
  }

  it('a lista tem a coluna Série, com "Sem série" em texto quando falta', async () => {
    servidor();
    renderizarApp('/admin?aba=turmas');
    const linha = (await screen.findByRole('rowheader', { name: '4ºB' })).closest(
      'tr',
    ) as HTMLElement;
    expect(screen.getByRole('columnheader', { name: 'Série' })).toBeInTheDocument();
    expect(linha).toHaveTextContent('4º ano, ensino fundamental');
    const outra = screen.getByRole('rowheader', { name: '5ºA' }).closest('tr') as HTMLElement;
    expect(outra).toHaveTextContent('Sem série');
  });

  it('nova turma com nível e ano: o POST leva serie; nível sem ano é recusado no campo', async () => {
    const s = servidor({
      'POST /turmas': (req: Requisicao) => ({
        status: 201,
        corpo: { ...TURMA, ...(req.corpo as object) },
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=turmas');
    await u.click(await screen.findByRole('button', { name: 'Nova turma' }));
    await u.type(screen.getByLabelText('Nome da turma'), '3ºA');
    await u.selectOptions(screen.getByLabelText('Turno'), 'manha');
    await u.selectOptions(screen.getByLabelText('Professor(a) regente'), 'u-dani');

    await u.selectOptions(screen.getByLabelText('Nível'), 'fundamental');
    await u.click(screen.getByRole('button', { name: 'Criar turma' }));
    const ano = screen.getByLabelText('Ano');
    expect(ano).toHaveFocus();
    expect(ano).toHaveAccessibleDescription(/Escolha o ano da série/);
    expect(s.de('POST', '/turmas')).toHaveLength(0);

    await u.selectOptions(ano, '3');
    await u.click(screen.getByRole('button', { name: 'Criar turma' }));
    expect(await screen.findByText('Turma 3ºA salva.')).toBeInTheDocument();
    expect(s.de('POST', '/turmas')[0]?.corpo).toMatchObject({
      nome: '3ºA',
      serie: { nivel: 'fundamental', ano: 3 },
    });
  });

  it('sem série na criação, o POST não leva o campo; SERIE_OBRIGATORIA aparece no campo Nível', async () => {
    const s = servidor({
      'POST /turmas': erroApi(
        422,
        'SERIE_OBRIGATORIA',
        'O perfil do ano tem ajustes por série: informe a série.',
      ),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=turmas');
    await u.click(await screen.findByRole('button', { name: 'Nova turma' }));
    await u.type(screen.getByLabelText('Nome da turma'), '3ºA');
    await u.selectOptions(screen.getByLabelText('Turno'), 'manha');
    await u.selectOptions(screen.getByLabelText('Professor(a) regente'), 'u-dani');
    await u.click(screen.getByRole('button', { name: 'Criar turma' }));
    const nivel = screen.getByLabelText('Nível');
    await waitFor(() => expect(nivel).toHaveFocus());
    expect(nivel).toHaveAccessibleDescription(/informe a série/);
    expect(s.de('POST', '/turmas')[0]?.corpo).not.toHaveProperty('serie');
  });

  it('editar: série igual não é reenviada; trocar manda o novo valor; "Sem série" manda null; SERIE_TRAVADA no campo', async () => {
    const s = servidor({
      'PATCH /turmas/t1': erroApi(422, 'SERIE_TRAVADA', 'A troca muda o ajuste aplicável.', {
        'serie.ano': 'A troca muda o ajuste aplicável.',
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=turmas');
    await u.click(await screen.findByRole('button', { name: 'Editar turma 4ºB' }));
    expect(screen.getByLabelText('Nível')).toHaveValue('fundamental');
    expect(screen.getByLabelText('Ano')).toHaveValue('4');

    await u.selectOptions(screen.getByLabelText('Ano'), '6');
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    const ano = screen.getByLabelText('Ano');
    await waitFor(() => expect(ano).toHaveFocus());
    expect(ano).toHaveAccessibleDescription(/muda o ajuste aplicável/);
    expect(s.de('PATCH', '/turmas/t1')[0]?.corpo).toMatchObject({
      serie: { nivel: 'fundamental', ano: 6 },
    });

    await u.selectOptions(screen.getByLabelText('Nível'), '');
    await u.selectOptions(screen.getByLabelText('Ano'), '');
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    await waitFor(() => expect(s.de('PATCH', '/turmas/t1')).toHaveLength(2));
    expect(s.de('PATCH', '/turmas/t1')[1]?.corpo).toMatchObject({ serie: null });
  });

  it('editar sem mexer na série não envia o campo serie', async () => {
    const s = servidor({ 'PATCH /turmas/t1': { corpo: TURMA } });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=turmas');
    await u.click(await screen.findByRole('button', { name: 'Editar turma 4ºB' }));
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    expect(await screen.findByText('Turma 4ºB salva.')).toBeInTheDocument();
    expect(s.de('PATCH', '/turmas/t1')[0]?.corpo).not.toHaveProperty('serie');
  });
});
