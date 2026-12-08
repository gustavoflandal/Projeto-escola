import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { ANOS_M9, modalidadesM9 } from '../../testes/dadosM9';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const URL = '/turmas/t1/modalidade?turma=t1&periodo=1&disciplina=d-mat';
const TURMA = turmaResumo(false, [{ id: 'd-mat', nome: 'Matemática' }], { organizacao: 'por_disciplina' });

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});
afterEach(() => vi.unstubAllGlobals());

function servidor(usuario: (typeof USUARIOS)[keyof typeof USUARIOS], extras: Record<string, Parameters<typeof servidorFalso>[0][string]> = {}) {
  return servidorFalso({
    'GET /eu': eu(usuario, [TURMA]),
    'GET /anos-letivos': ANOS_M9,
    'GET /turmas/t1/modalidades': { corpo: modalidadesM9() },
    'GET /anos-letivos/al-2026/perfil-avaliacao': {
      corpo: { modalidades: { permitidas: ['objetivos', 'notas', 'mista'], padrao: 'objetivos', pesosMista: { objetivos: 0.4, notas: 0.6 } } },
    },
    ...extras,
  });
}

describe('Modalidade por período (M9a, 10.1)', () => {
  it('período com lançamento: seletor desabilitado com o texto do motivo (nunca só o cadeado)', async () => {
    servidor(USUARIOS.coordenacao);
    renderizarApp(URL);
    const sel1 = await screen.findByLabelText('Modalidade do período 1');
    expect(sel1).toBeDisabled();
    expect(sel1).toHaveAccessibleDescription(/Já tem lançamento: a modalidade não muda/);
    expect(screen.getByLabelText('Modalidade do período 2')).toBeEnabled();
    expect(screen.getByText('A modalidade só muda enquanto o período não tem nenhum lançamento.')).toBeInTheDocument();
  });

  it('pesos só aparecem na mista, com "soma 1,00" em texto, e vão ao servidor como texto decimal', async () => {
    let corpo: unknown;
    servidor(USUARIOS.coordenacao, {
      'PUT /turmas/t1/disciplinas/d-mat/modalidades': (req) => {
        corpo = req.corpo;
        return { corpo: modalidadesM9() };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    const sel2 = await screen.findByLabelText('Modalidade do período 2');
    expect(screen.queryByLabelText('Peso dos objetivos, período 2')).not.toBeInTheDocument();
    await u.selectOptions(sel2, 'mista');
    // Os pesos padrão do perfil preenchem a tela (nenhum peso fixo no código).
    await waitFor(() => expect(screen.getByLabelText('Peso dos objetivos, período 2')).toHaveValue('0,4'));
    expect(screen.getByLabelText('Peso das notas, período 2')).toHaveValue('0,6');
    expect(screen.getByText('soma 1,00')).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Gravar modalidades' }));
    await waitFor(() => expect(corpo).toBeDefined());
    expect(corpo).toEqual({
      periodos: [{ periodoId: 'b-2', modalidade: 'mista', pesos: { objetivos: '0.4', notas: '0.6' } }],
    });
    expect(await screen.findByText('Modalidades gravadas.')).toBeInTheDocument();
  });

  it('ao escolher a mista num período livre, os pesos sugeridos podem ser editados antes de gravar', async () => {
    let corpo: unknown;
    servidor(USUARIOS.coordenacao, {
      'PUT /turmas/t1/disciplinas/d-mat/modalidades': (req) => {
        corpo = req.corpo;
        return { corpo: modalidadesM9() };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.selectOptions(await screen.findByLabelText('Modalidade do período 2'), 'mista');
    const objetivos = await screen.findByLabelText('Peso dos objetivos, período 2');
    const notas = screen.getByLabelText('Peso das notas, período 2');
    expect(objetivos).toBeEnabled();
    expect(notas).toBeEnabled();
    await u.clear(objetivos);
    await u.type(objetivos, '0,3');
    await u.clear(notas);
    await u.type(notas, '0,7');
    expect(screen.getByText('soma 1,00')).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Gravar modalidades' }));
    await waitFor(() => expect(corpo).toBeDefined());
    expect(corpo).toEqual({
      periodos: [{ periodoId: 'b-2', modalidade: 'mista', pesos: { objetivos: '0.3', notas: '0.7' } }],
    });
  });

  it('professor só vê: seletor desabilitado, sem botão de gravar e sem ler o perfil', async () => {
    const s = servidor(USUARIOS.especialista);
    renderizarApp(URL);
    expect(await screen.findByLabelText('Modalidade do período 2')).toBeDisabled();
    expect(screen.getByText(/Só a coordenação e a administração mudam a modalidade/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Gravar modalidades' })).not.toBeInTheDocument();
    expect(s.de('GET', '/anos-letivos/al-2026/perfil-avaliacao')).toHaveLength(0);
  });

  it('MODALIDADE_COM_LANCAMENTO (422) aparece na linha do período com a mensagem do servidor', async () => {
    servidor(USUARIOS.coordenacao, {
      'PUT /turmas/t1/disciplinas/d-mat/modalidades': erroApi(
        422,
        'MODALIDADE_COM_LANCAMENTO',
        'O período já tem lançamento.',
        { 'periodos.0.modalidade': 'O período já tem lançamento: a modalidade não muda.' },
      ),
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.selectOptions(await screen.findByLabelText('Modalidade do período 2'), 'notas');
    await u.click(screen.getByRole('button', { name: 'Gravar modalidades' }));
    const linha = (await screen.findByRole('row', { name: /Período 2/ }));
    expect(await within(linha).findByRole('alert')).toHaveTextContent('já tem lançamento');
  });

  it('erro ao carregar: mensagem do envelope e botão de tentar de novo', async () => {
    servidor(USUARIOS.coordenacao, {
      'GET /turmas/t1/modalidades': erroApi(500, 'ERRO_INTERNO', 'Falha no servidor de teste.'),
    });
    renderizarApp(URL);
    expect(await screen.findByText('Falha no servidor de teste.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument();
  });
});
