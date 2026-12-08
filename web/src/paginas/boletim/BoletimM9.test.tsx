// Testes do M9a no boletim da tela (contrato 12.5 e 10.4): modalidade de cada período e a memória dos instrumentos.
import { screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { DadosBoletim } from '../../api/tipos';
import { boletimAluno } from '../../testes/dadosM5';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

function abrir(dados: DadosBoletim) {
  servidorFalso({
    'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    'GET /turmas/t1/alunos/a-1/boletim': { corpo: dados },
  });
  renderizarApp('/turmas/t1/alunos/a-1/boletim');
}

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});
afterEach(() => vi.unstubAllGlobals());

describe('Boletim: memória dos períodos por notas (M9a)', () => {
  it('mostra a modalidade de cada período e a tabela de instrumentos do servidor', async () => {
    const base = boletimAluno();
    const mat = base.disciplinas[0];
    if (!mat) throw new Error('sem disciplina');
    abrir({
      ...base,
      disciplinas: [
        {
          ...mat,
          modalidades: ['notas', 'objetivos', 'objetivos', 'objetivos'],
          // Alinhado a notas[]: null nos períodos por objetivos (formato real do servidor, T8).
          memoriaNotas: [
            {
              periodoNumero: 1,
              modalidade: 'notas',
              instrumentos: [
                { referencia: 'P1', descricao: 'Frações', tipo: 'prova', data: '2026-03-10', peso: '2', valorMaximo: '10', valor: '8.5', situacao: 'nota', percentual: '85.0', entra: true, politicaAusencia: 'fora' },
                { referencia: 'T1', descricao: 'Maquete', tipo: 'trabalho', data: '2026-04-02', peso: '1', valorMaximo: '100', valor: null, situacao: 'ausente', percentual: null, entra: false, politicaAusencia: 'fora' },
                { referencia: 'T2', descricao: 'Cartaz', tipo: 'trabalho', data: '2026-04-09', peso: '1', valorMaximo: '10', valor: null, situacao: 'ausente', percentual: '0.0', entra: true, politicaAusencia: 'zero' },
              ],
              percentualNotas: '85.0',
              instrumentosAvaliados: 2,
              instrumentosAplicados: 3,
              parcelaObjetivos: null,
              pesos: null,
              composicaoReduzida: false,
            },
            null,
            null,
            null,
          ],
        },
        ...base.disciplinas.slice(1),
      ],
    });
    const titulo = await screen.findByRole('heading', { name: 'Memória de cálculo' });
    const secao = titulo.closest('section');
    if (!secao) throw new Error('sem a seção da memória');
    expect(within(secao).getByText('Matemática, 1º bimestre: Por notas.')).toBeInTheDocument();
    const tabela = within(secao).getByRole('table', { name: /Instrumentos de Matemática, 1º bimestre/ });
    const linhas = within(tabela).getAllByRole('row');
    expect(linhas[1]).toHaveTextContent('P1 — Frações');
    expect(linhas[1]).toHaveTextContent('8,5 / 10');
    expect(linhas[1]).toHaveTextContent('85,0%');
    expect(linhas[2]).toHaveTextContent('ausente: fica fora');
    expect(linhas[3]).toHaveTextContent('ausente: vale zero');
    expect(within(secao).getByText('Percentual das notas: 85,0%.')).toBeInTheDocument();
  });

  it('sem período por notas, a memória não ganha nada', async () => {
    abrir(boletimAluno());
    await screen.findByRole('heading', { name: 'Memória de cálculo' });
    expect(screen.queryByText('Modalidade de cada período')).not.toBeInTheDocument();
    expect(screen.queryByText('Instrumentos dos períodos por notas')).not.toBeInTheDocument();
  });
});
