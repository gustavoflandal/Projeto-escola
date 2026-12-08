// Testes do M8 no quadro de médias (contrato 13.6): N períodos, conceito, "promovido", marca do
// ajuste e "nenhuma aritmética de nota no React".
import { screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { CelulaDisciplina, QuadroTurma } from '../../api/tipos';
import { quadroTurma } from '../../testes/dadosM5';
import { ajusteDeTeste, celulaDeTeste, perfilBrasil } from '../../testes/dadosM8';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const URL_QUADRO = '/turmas/t1/quadro';

/** Quadro com um aluno e uma disciplina, para conferir o que a célula mostra. */
function quadroUmaCelula(
  celula: Partial<CelulaDisciplina>,
  perfil: Partial<QuadroTurma['perfil']> = {},
): QuadroTurma {
  return quadroTurma({
    perfil: perfilBrasil(perfil),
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

function abrirQuadro(quadro: QuadroTurma) {
  servidorFalso({
    'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    'GET /turmas/t1/medias': { corpo: quadro },
  });
  return renderizarApp(URL_QUADRO);
}

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('Quadro de médias: colunas seguem a quantidade de períodos', () => {
  it.each([3, 6])('desenha %i colunas de período por disciplina, mais a nota final', async (n) => {
    const notas = Array.from({ length: n }, (_, i) => (i === 0 ? '7.5' : null));
    abrirQuadro(
      quadroUmaCelula(
        { notas, mediaAnual: '7.5', mediaCalculada: '7.5' },
        { quantidadePeriodos: n },
      ),
    );
    await screen.findByText('Ana Lima');

    const periodos = screen
      .getAllByRole('columnheader')
      .filter((th) =>
        /^Matemática, \d+º (bimestre|período)$/.test(th.getAttribute('aria-label') ?? ''),
      );
    expect(periodos).toHaveLength(n);
    expect(screen.getAllByRole('columnheader', { name: 'Matemática, nota final' })).toHaveLength(1);
    // O grupo da disciplina ocupa os períodos e a nota final.
    expect(screen.getByRole('columnheader', { name: 'Matemática' })).toHaveAttribute(
      'colspan',
      String(n + 1),
    );
    // Fora de 4 períodos, o nome é "período" (provisório até o M10/M11).
    expect(periodos[0]).toHaveAttribute('aria-label', 'Matemática, 1º período');
  });

  it('com 4 períodos o nome continua "bimestre"', async () => {
    abrirQuadro(quadroUmaCelula({}, { quantidadePeriodos: 4 }));
    await screen.findByText('Ana Lima');
    expect(
      screen.getByRole('columnheader', { name: 'Matemática, 4º bimestre' }),
    ).toBeInTheDocument();
  });
});

describe('Quadro de médias: nenhuma aritmética de nota no React', () => {
  it('exibe o que veio, mesmo com valores que nenhuma conta local reproduziria', async () => {
    // A média das notas seria 9,0; o servidor diz que a calculada é 3,3 e a final, 4,7.
    abrirQuadro(
      quadroUmaCelula({
        notas: ['9', '9', '9', '9'],
        mediaCalculada: '3.3',
        mediaAnual: '4.7',
        ajuste: ajusteDeTeste({ nota: '4.7', notaCalculadaNoAjuste: '3.3' }),
      }),
    );
    await screen.findByText('Ana Lima');

    const celulas = screen.getAllByRole('cell');
    const textos = celulas.map((c) => c.textContent ?? '');
    expect(textos.filter((t) => t === '9,0')).toHaveLength(4);
    const final = celulas.find((c) => /nota final:/.test(c.textContent ?? ''));
    expect(final?.textContent).toContain('4,7');
    expect(final?.textContent).not.toContain('9,0');
    // A calculada vai no detalhe do ajuste, como veio.
    expect(screen.getByText('Calculada: 3,3')).toBeInTheDocument();
  });

  it('não arredonda nem corta o texto do servidor, e completa as casas do perfil', async () => {
    abrirQuadro(
      quadroUmaCelula({
        notas: ['6.95', '6', '7.4', null],
        mediaAnual: '6.9',
        mediaCalculada: '6.9',
      }),
    );
    await screen.findByText('Ana Lima');
    const textos = screen.getAllByRole('cell').map((c) => c.textContent ?? '');
    expect(textos).toContain('6,95');
    expect(textos).toContain('6,0');
    expect(textos).toContain('7,4');
  });

  it('nota nula aparece como "—", nunca "0"', async () => {
    abrirQuadro(
      quadroUmaCelula({ notas: [null, null, null, null], mediaAnual: null, mediaCalculada: null }),
    );
    await screen.findByText('Ana Lima');
    const celulas = screen.getAllByRole('cell').slice(0, 5);
    for (const celula of celulas) {
      expect(celula.textContent).toContain('—');
      expect(celula.textContent).not.toMatch(/\d/);
    }
  });

  it('a cor não depende do valor: nenhuma célula é marcada por um corte fixo de nota', async () => {
    abrirQuadro(
      quadroUmaCelula({
        notas: ['2', '5.9', null, null],
        mediaAnual: '3.9',
        mediaCalculada: '3.9',
      }),
    );
    await screen.findByText('Ana Lima');
    expect(document.querySelector('.quadro__nota--abaixo, .quadro__nota--acima')).toBeNull();
  });
});

describe('Quadro de médias: "houve ajuste" vem de ajuste e valido, não de comparar notas', () => {
  it('ajuste válido com a média final igual à calculada ainda mostra "ajustada"', async () => {
    abrirQuadro(
      quadroUmaCelula({
        mediaAnual: '7',
        mediaCalculada: '7',
        ajuste: ajusteDeTeste({ nota: '7', notaCalculadaNoAjuste: '7' }),
      }),
    );
    await screen.findByText('Ana Lima');
    expect(screen.getByText('ajustada')).toBeInTheDocument();
    expect(screen.queryByText('ajuste a revisar')).not.toBeInTheDocument();
  });

  it('sem ajuste, média final diferente da calculada não mostra a marca', async () => {
    abrirQuadro(quadroUmaCelula({ mediaAnual: '8', mediaCalculada: '5', ajuste: null }));
    await screen.findByText('Ana Lima');
    expect(screen.queryByText('ajustada')).not.toBeInTheDocument();
    expect(screen.queryByText('ajuste a revisar')).not.toBeInTheDocument();
  });

  it('ajuste fora da regra (valido = false) mostra "ajuste a revisar", em texto', async () => {
    abrirQuadro(quadroUmaCelula({ ajuste: ajusteDeTeste({ valido: false }) }));
    await screen.findByText('Ana Lima');
    expect(screen.getByText('ajuste a revisar')).toBeInTheDocument();
    expect(screen.queryByText('ajustada')).not.toBeInTheDocument();
  });

  it('com justificativa null (D-65 B), mostra "ajustada" e a calculada, sem a justificativa nem rótulo vazio', async () => {
    abrirQuadro(quadroUmaCelula({ ajuste: ajusteDeTeste({ justificativa: null }) }));
    await screen.findByText('Ana Lima');
    expect(screen.getByText('ajustada')).toBeInTheDocument();
    expect(screen.getByText('Calculada: 6,0')).toBeInTheDocument();
    expect(screen.getByText(/Ajustada por Laura Silva/)).toBeInTheDocument();
    expect(screen.queryByText(/Justificativa/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/Trajetória de recuperação/)).not.toBeInTheDocument();
  });

  it('o detalhe traz a nota calculada, a justificativa e quem ajustou (D-65 B: quando o servidor a envia)', async () => {
    abrirQuadro(quadroUmaCelula({ ajuste: ajusteDeTeste() }));
    await screen.findByText('Ana Lima');
    expect(screen.getByText('Calculada: 6,0')).toBeInTheDocument();
    expect(screen.getByText(/Trajetória de recuperação no 2º semestre\./)).toBeInTheDocument();
    expect(screen.getByText(/Ajustada por Laura Silva/)).toBeInTheDocument();
  });
});

describe('Quadro de médias: resultado "promovido" e conceito', () => {
  it('"Promovido" com as marcas de nota e de frequência em texto', async () => {
    abrirQuadro(
      quadroUmaCelula({ resultado: 'promovido', abaixoNota: true, abaixoFrequencia: true }),
    );
    await screen.findByText('Ana Lima');
    expect(screen.getByText('Promovido')).toBeInTheDocument();
    expect(screen.getByText('nota abaixo da aprovação')).toBeInTheDocument();
    expect(screen.getByText('frequência abaixo do mínimo')).toBeInTheDocument();
  });

  it('só a marca que vale aparece', async () => {
    abrirQuadro(quadroUmaCelula({ resultado: 'promovido', abaixoNota: true }));
    await screen.findByText('Ana Lima');
    expect(screen.getByText('nota abaixo da aprovação')).toBeInTheDocument();
    expect(screen.queryByText('frequência abaixo do mínimo')).not.toBeInTheDocument();
  });

  it('expressão "conceito": o conceito toma o lugar do número', async () => {
    abrirQuadro(
      quadroUmaCelula(
        {
          notas: ['9.5', null, null, null],
          conceitos: ['Ótimo', '', '', ''],
          mediaAnual: '9.5',
          mediaCalculada: '9.5',
          conceitoFinal: 'Ótimo',
        },
        { expressao: 'conceito' },
      ),
    );
    await screen.findByText('Ana Lima');
    const textos = screen.getAllByRole('cell').map((c) => c.textContent ?? '');
    expect(textos).toContain('Ótimo');
    expect(textos.some((t) => t.includes('9,5'))).toBe(false);
  });

  it('expressão "numero_e_conceito": o conceito fica ao lado do número', async () => {
    abrirQuadro(
      quadroUmaCelula(
        {
          notas: ['7.5', null, null, null],
          conceitos: ['Bom', '', '', ''],
          mediaAnual: '7.5',
          mediaCalculada: '7.5',
          conceitoFinal: 'Bom',
        },
        { expressao: 'numero_e_conceito' },
      ),
    );
    await screen.findByText('Ana Lima');
    const final = screen.getAllByRole('cell').find((c) => /nota final:/.test(c.textContent ?? ''));
    expect(final?.textContent).toContain('7,5');
    expect(final?.textContent).toContain('Bom');
    const celula = screen.getByRole('cell', { name: /1º bimestre: 7,5 \(Bom\)/ });
    expect(within(celula).getByText('Bom')).toBeInTheDocument();
  });
});
