// Testes do M9a no quadro de médias (contrato 12.5): o detalhe mostra a cobertura certa para a modalidade.
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { CelulaDisciplina, QuadroTurma } from '../../api/tipos';
import { quadroTurma } from '../../testes/dadosM5';
import { celulaDeTeste, perfilBrasil } from '../../testes/dadosM8';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

function quadroUmaCelula(celula: Partial<CelulaDisciplina>): QuadroTurma {
  return quadroTurma({
    perfil: perfilBrasil(),
    alunos: [
      {
        id: 'a-1',
        nome: 'Ana Lima',
        numero: 1,
        frequenciaTotal: null,
        faltasTotais: 0,
        faltasJustificadasTotais: 0,
        disciplinas: [celulaDeTeste(celula)],
      },
    ],
  });
}

function abrir(quadro: QuadroTurma) {
  servidorFalso({
    'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    'GET /turmas/t1/medias': { corpo: quadro },
  });
  return renderizarApp('/turmas/t1/quadro');
}

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});
afterEach(() => vi.unstubAllGlobals());

describe('Quadro de médias: detalhe por modalidade (M9a, 10.4)', () => {
  it('período por notas mostra "3 de 4 instrumentos avaliados" e nunca "0 de 0 objetivos"', async () => {
    const u = userEvent.setup();
    abrir(
      quadroUmaCelula({
        modalidades: ['notas', 'objetivos', 'objetivos', 'objetivos'],
        composicaoReduzida: [false, false, false, false],
        cobertura: [
          {
            // No período por notas o servidor manda a parte que não se aplica como null (não como zeros).
            objetivos: null,
            instrumentos: { avaliados: 3, aplicados: 4 },
          },
          { objetivos: { avaliados: 5, cadastrados: 6 }, instrumentos: null },
          null,
          null,
        ],
      }),
    );
    await u.click(await screen.findByRole('button', { name: /Ver o detalhe de Ana Lima em Matemática/ }));
    const dialogo = await screen.findByRole('dialog');
    expect(within(dialogo).getByText('3 de 4 instrumentos avaliados')).toBeInTheDocument();
    expect(within(dialogo).queryByText(/0 de 0 objetivos/)).not.toBeInTheDocument();
    // O período por objetivos segue como hoje.
    expect(within(dialogo).getByText('5 de 6 objetivos avaliados')).toBeInTheDocument();
    expect(within(dialogo).getByText(/1º bimestre:/).closest('li')).toHaveTextContent('Por notas');
  });

  it('na mista, mostra as duas linhas e a composição reduzida', async () => {
    const u = userEvent.setup();
    abrir(
      quadroUmaCelula({
        modalidades: ['mista', 'objetivos', 'objetivos', 'objetivos'],
        composicaoReduzida: [true, false, false, false],
        cobertura: [
          { objetivos: { avaliados: 0, cadastrados: 8 }, instrumentos: { avaliados: 2, aplicados: 2 } },
          null,
          null,
          null,
        ],
      }),
    );
    await u.click(await screen.findByRole('button', { name: /Ver o detalhe/ }));
    const dialogo = await screen.findByRole('dialog');
    expect(within(dialogo).getByText('0 de 8 objetivos avaliados')).toBeInTheDocument();
    expect(within(dialogo).getByText('2 de 2 instrumentos avaliados')).toBeInTheDocument();
    expect(within(dialogo).getByText(/composição reduzida/)).toBeInTheDocument();
  });

  it('turma sem período por notas: nenhum botão novo, o quadro fica como era', async () => {
    abrir(quadroUmaCelula({}));
    await screen.findByRole('table');
    expect(screen.queryByRole('button', { name: /Ver o detalhe/ })).not.toBeInTheDocument();
  });
});
