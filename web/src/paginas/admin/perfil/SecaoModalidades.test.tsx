import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../../api/cliente';
import type { PerfilAvaliacao } from '../../../api/perfilAvaliacao';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  type Requisicao,
} from '../../../testes/servidorFalso';

const PERFIL: PerfilAvaliacao = {
  anoLetivo: { id: 'a27', ano: 2027 },
  versao: 3,
  modeloOrigem: 'brasil',
  travadoEm: null,
  escala: { minima: 0, maxima: 10, casasDecimais: 1 },
  conversao: { forma: 'proporcional', faixas: [] },
  criterioDenominador: 'cadastrados',
  criterioMediaAnual: 'nota_exata',
  mediaFinal: 'simples',
  periodos: [1, 2, 3, 4].map((numero) => ({ numero, peso: 1 })),
  aprovacao: { nota: 6, base: 'exibida', permiteReprovacao: true },
  frequencia: { minima: 75, faltaJustificadaConta: true },
  expressao: { forma: 'numero', conceitos: [] },
  ajusteNotaFinal: { modo: 'desligado', limite: null },
  modalidades: {
    permitidas: ['objetivos', 'notas', 'mista'],
    padrao: 'objetivos',
    pesosMista: { objetivos: 0.5, notas: 0.5 },
  },
  ajustesSerie: [],
  camposTravados: [],
  alcance: { disciplinasComPeriodoAberto: 64, alunosAtivos: 230, turmasSemSerie: 0 },
};

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});
afterEach(() => vi.unstubAllGlobals());

function servidor(perfil: PerfilAvaliacao, extras: Record<string, Parameters<typeof servidorFalso>[0][string]> = {}) {
  return servidorFalso({
    'GET /eu': eu(USUARIOS.admin),
    'GET /anos-letivos': { corpo: [{ id: 'a27', ano: 2027, periodos: [] }] },
    'GET /anos-letivos/a27/perfil-avaliacao': { corpo: perfil },
    ...extras,
  });
}

describe('Perfil › Modalidades (M9a)', () => {
  it('mostra as permitidas, a padrão e os pesos padrão da mista', async () => {
    servidor(PERFIL);
    renderizarApp('/admin?aba=perfil-avaliacao');
    const secao = await screen.findByRole('region', { name: 'Modalidades de avaliação' });
    expect(within(secao).getByLabelText('Por notas')).toBeChecked();
    expect(within(secao).getByRole('radio', { name: /Por objetivos/ })).toBeChecked();
    expect(within(secao).getByLabelText('Peso dos objetivos')).toHaveValue('0,5');
    expect(within(secao).getByLabelText('Peso das notas')).toHaveValue('0,5');
  });

  it('padrão travado: botão desabilitado com o texto "travado"', async () => {
    servidor({ ...PERFIL, travadoEm: '2027-02-10T08:15:00-03:00', camposTravados: ['modalidades.padrao'] });
    renderizarApp('/admin?aba=perfil-avaliacao');
    const secao = await screen.findByRole('region', { name: 'Modalidades de avaliação' });
    expect(within(secao).getByRole('radio', { name: /Por notas/ })).toBeDisabled();
    expect(within(secao).getByText('travado')).toBeInTheDocument();
    // Permitidas e pesos (política) continuam editáveis.
    expect(within(secao).getByLabelText('Peso das notas')).toBeEnabled();
  });

  it('envia as modalidades no PUT, com os pesos em número', async () => {
    let corpo: Requisicao['corpo'];
    servidor(PERFIL, {
      'PUT /anos-letivos/a27/perfil-avaliacao': (req) => {
        corpo = req.corpo;
        return { corpo: PERFIL };
      },
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    const pesoNotas = await screen.findByLabelText('Peso das notas');
    await u.clear(pesoNotas);
    await u.type(pesoNotas, '0,7');
    const pesoObj = screen.getByLabelText('Peso dos objetivos');
    await u.clear(pesoObj);
    await u.type(pesoObj, '0,3');
    await u.click(screen.getByRole('button', { name: 'Gravar perfil' }));
    await u.click(await screen.findByRole('button', { name: 'Gravar' }));
    await screen.findByText('Perfil gravado.');
    expect((corpo as { modalidades: unknown }).modalidades).toEqual({
      permitidas: ['objetivos', 'notas', 'mista'],
      padrao: 'objetivos',
      pesosMista: { objetivos: 0.3, notas: 0.7 },
    });
  });

  it('MODALIDADE_EM_USO (422) aparece junto das permitidas', async () => {
    servidor(PERFIL, {
      'PUT /anos-letivos/a27/perfil-avaliacao': erroApi(422, 'MODALIDADE_EM_USO', 'A modalidade "Por notas" está em uso.', {
        'modalidades.permitidas': 'A modalidade "Por notas" está em uso em períodos deste ano.',
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    await u.click(await screen.findByLabelText('Por notas'));
    await u.click(screen.getByRole('button', { name: 'Gravar perfil' }));
    await u.click(await screen.findByRole('button', { name: 'Gravar' }));
    expect(await screen.findByText(/em uso em períodos deste ano/)).toBeInTheDocument();
  });
});
