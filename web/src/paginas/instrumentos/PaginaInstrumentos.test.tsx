import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { ANOS_M9, instrumentoM9, listaInstrumentos } from '../../testes/dadosM9';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const URL = '/instrumentos?turma=t1&periodo=1&disciplina=d-mat';
const TURMA = turmaResumo(false, [{ id: 'd-mat', nome: 'Matemática' }], { organizacao: 'por_disciplina' });

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});
afterEach(() => vi.unstubAllGlobals());

function servidor(extras: Record<string, Parameters<typeof servidorFalso>[0][string]> = {}) {
  return servidorFalso({
    'GET /eu': eu(USUARIOS.especialista, [TURMA]),
    'GET /anos-letivos': ANOS_M9,
    'GET /turmas/t1/instrumentos': { corpo: listaInstrumentos() },
    ...extras,
  });
}

describe('Instrumentos (M9a, 10.2)', () => {
  it('lista com referência, tipo, data, "peso · vale", política e totais em texto', async () => {
    servidor();
    renderizarApp(URL);
    const lista = await screen.findByRole('list', { name: 'Instrumentos do período' });
    const itens = within(lista).getAllByRole('listitem');
    expect(itens).toHaveLength(2);
    expect(itens[0]).toHaveTextContent('P1');
    expect(itens[0]).toHaveTextContent('Prova · 10/03/2026 · peso 2 · vale 10 · ausência fica fora');
    expect(itens[0]).toHaveTextContent('25 lançadas · 2 ausentes · 1 pendente');
    expect(itens[1]).toHaveTextContent('ausência vale zero');
    expect(itens[1]).toHaveTextContent('ainda sem nota: não entra no cálculo');
  });

  it('período por objetivos: aviso e sem botão de criar', async () => {
    servidor({ 'GET /turmas/t1/instrumentos': { corpo: listaInstrumentos({ modalidade: 'objetivos', instrumentos: [] }) } });
    renderizarApp(URL);
    expect(await screen.findByText(/Este período é avaliado por objetivos/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Novo instrumento' })).not.toBeInTheDocument();
  });

  it('período fechado: leitura, sem editar', async () => {
    servidor({
      'GET /turmas/t1/instrumentos': {
        corpo: listaInstrumentos({ fechado: true, fechamento: { id: 'f', situacao: 'fechado', fechadoPor: { id: 'u-1', nome: 'Coord' }, fechadoEm: '2026-05-02T10:00:00-03:00' } }),
      },
    });
    renderizarApp(URL);
    expect(await screen.findByText(/Fechado em/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Editar o instrumento/ })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Novo instrumento' })).not.toBeInTheDocument();
  });

  it('vazio: texto e as duas ações de cadastro', async () => {
    servidor({ 'GET /turmas/t1/instrumentos': { corpo: listaInstrumentos({ instrumentos: [] }) } });
    renderizarApp(URL);
    expect(await screen.findByText('Nenhum instrumento neste período')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Novo instrumento' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Copiar de outra turma ou período' })).toBeInTheDocument();
  });

  it('cria um instrumento com peso e máximo como texto decimal e a política padrão "fica fora"', async () => {
    let corpo: unknown;
    servidor({
      'GET /turmas/t1/instrumentos': {
        corpo: listaInstrumentos({ perfil: { escala: { minima: 0, maxima: 20, casasDecimais: 1 } } }),
      },
      'POST /turmas/t1/instrumentos': (req) => {
        corpo = req.corpo;
        const { totais, aplicado, ...gravado } = instrumentoM9({ id: 'i-9' });
        void totais;
        void aplicado;
        return { status: 201, corpo: gravado };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: 'Novo instrumento' }));
    const dialogo = await screen.findByRole('dialog');
    expect(within(dialogo).getByRole('radio', { name: /A ausência fica fora da média/ })).toBeChecked();
    // O valor máximo padrão é o da escala do perfil (GET /instrumentos), não o do último instrumento.
    expect(within(dialogo).getByLabelText(/Vale até/)).toHaveValue('20');
    await u.type(within(dialogo).getByLabelText('Descrição'), 'Equações');
    await u.clear(within(dialogo).getByLabelText('Peso'));
    await u.type(within(dialogo).getByLabelText('Peso'), '1,5');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar instrumento' }));
    await waitFor(() => expect(corpo).toBeDefined());
    expect(corpo).toMatchObject({
      disciplinaId: 'd-mat',
      periodoId: 'b-1',
      tipo: 'prova',
      referencia: 'P3',
      descricao: 'Equações',
      peso: '1.5',
      valorMaximo: '20',
      politicaAusencia: 'fora',
    });
    expect(await screen.findByText('Instrumento salvo.')).toBeInTheDocument();
  });

  it('mudar o peso com notas lançadas pede confirmação antes de enviar', async () => {
    let enviado = 0;
    servidor({
      'PATCH /instrumentos/i-1': () => {
        enviado += 1;
        return { corpo: { ...instrumentoM9(), peso: '3', mediasAfetadas: true } };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: /Editar o instrumento P1/ }));
    const dialogo = await screen.findByRole('dialog');
    await u.clear(within(dialogo).getByLabelText('Peso'));
    await u.type(within(dialogo).getByLabelText('Peso'), '3');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar instrumento' }));
    expect(await within(dialogo).findByText(/recalcula as médias do período/)).toBeInTheDocument();
    expect(enviado).toBe(0);
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar e recalcular' }));
    expect(await screen.findByText(/As médias do período foram recalculadas/)).toBeInTheDocument();
    expect(enviado).toBe(1);
  });

  it('erro do servidor no campo (NOTA_ACIMA_DO_MAXIMO) aparece no valor máximo', async () => {
    servidor({
      'PATCH /instrumentos/i-1': erroApi(422, 'NOTA_ACIMA_DO_MAXIMO', 'Há notas acima do novo máximo.', {
        'alunos.a-1': 'Nota 8,5 acima do novo máximo.',
      }),
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: /Editar o instrumento P1/ }));
    const dialogo = await screen.findByRole('dialog');
    await u.clear(within(dialogo).getByLabelText(/Vale até/));
    await u.type(within(dialogo).getByLabelText(/Vale até/), '5');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar instrumento' }));
    await u.click(await within(dialogo).findByRole('button', { name: 'Salvar e recalcular' }));
    expect(await within(dialogo).findByLabelText(/Vale até/)).toHaveAccessibleDescription(/Há notas acima do novo máximo/);
    expect(within(dialogo).getAllByText(/Nota 8,5 acima do novo máximo/).length).toBeGreaterThan(0);
  });

  it('desativa um instrumento', async () => {
    let corpo: unknown;
    servidor({
      'PATCH /instrumentos/i-1': (req) => {
        corpo = req.corpo;
        return { corpo: instrumentoM9({ ativo: false }) };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: /Desativar o instrumento P1/ }));
    await waitFor(() => expect(corpo).toEqual({ ativo: false }));
    expect(await screen.findByText('Instrumento desativado.')).toBeInTheDocument();
  });

  it('copia de outra turma ou período, com a prévia da lista de origem', async () => {
    let corpo: unknown;
    servidor({
      'GET /turmas/t1/instrumentos': (req) =>
        req.busca.get('periodoId') === 'b-2'
          ? { corpo: listaInstrumentos({ instrumentos: [instrumentoM9({ id: 'i-7', referencia: 'S1', descricao: 'Seminário de abril' })] }) }
          : { corpo: listaInstrumentos({ instrumentos: [] }) },
      'POST /turmas/t1/instrumentos/copiar': (req) => {
        corpo = req.corpo;
        return { status: 201, corpo: { instrumentos: [instrumentoM9({ id: 'i-8' })] } };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: 'Copiar de outra turma ou período' }));
    const dialogo = await screen.findByRole('dialog');
    await u.selectOptions(within(dialogo).getByLabelText('Disciplina de origem'), 'd-mat');
    await u.selectOptions(within(dialogo).getByLabelText('Período de origem'), 'b-2');
    expect(await within(dialogo).findByText(/Seminário de abril/)).toBeInTheDocument();
    await u.click(within(dialogo).getByRole('button', { name: 'Copiar' }));
    await waitFor(() => expect(corpo).toBeDefined());
    expect(corpo).toEqual({
      origem: { turmaId: 't1', disciplinaId: 'd-mat', periodoId: 'b-2' },
      destino: { disciplinaId: 'd-mat', periodoId: 'b-1' },
    });
    expect(await screen.findByText('1 instrumento copiado.')).toBeInTheDocument();
  });
});
