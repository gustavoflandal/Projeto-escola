// Testes do M8 no boletim (contrato 13.6): N períodos, nota final e conceito, memória de cálculo
// (perfil, conversão, faixa usada, ajuste com justificativa) e nenhuma aritmética de nota.
import { screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { DadosBoletim, LinhaBoletim } from '../../api/tipos';
import { boletimAluno } from '../../testes/dadosM5';
import { ajusteDeTeste, memoriaBrasil, perfilBrasil } from '../../testes/dadosM8';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const URL_BOLETIM = '/turmas/t1/alunos/a-1/boletim';

function disciplina(extras: Partial<LinhaBoletim> = {}): LinhaBoletim {
  const base = boletimAluno().disciplinas[0];
  if (!base) throw new Error('boletim de teste sem disciplina');
  return { ...base, ...extras };
}

function abrir(dados: DadosBoletim) {
  servidorFalso({
    'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    'GET /turmas/t1/alunos/a-1/boletim': { corpo: dados },
  });
  renderizarApp(URL_BOLETIM);
}

const SEM_FALTAS = { total: 0, justificadas: 0 };

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('Boletim: períodos, nota final e conceito', () => {
  it('desenha uma coluna por período do perfil (6) e a nota final', async () => {
    abrir(
      boletimAluno({
        perfil: perfilBrasil({ quantidadePeriodos: 6 }),
        disciplinas: [
          disciplina({
            notas: ['7', '8', '9', null, null, null],
            faltas: Array.from({ length: 6 }, () => SEM_FALTAS),
          }),
        ],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    const cabecalhos = screen.getAllByRole('columnheader').map((c) => c.textContent);
    expect(cabecalhos).toEqual([
      'Disciplina',
      '1º Per.',
      '2º Per.',
      '3º Per.',
      '4º Per.',
      '5º Per.',
      '6º Per.',
      'Nota final',
      'Faltas',
      'Resultado',
    ]);
  });

  it('com 4 períodos, os cabeçalhos seguem "Bim."', async () => {
    abrir(boletimAluno());
    await screen.findByText('Escola Municipal Alcance');
    expect(screen.getByRole('columnheader', { name: '1º Bim.' })).toBeInTheDocument();
    expect(screen.getByRole('columnheader', { name: '4º Bim.' })).toBeInTheDocument();
  });

  it('a coluna final traz a nota final e o conceito, conforme a expressão', async () => {
    abrir(
      boletimAluno({
        perfil: perfilBrasil({ expressao: 'numero_e_conceito' }),
        disciplinas: [
          disciplina({
            mediaAnual: '7.5',
            mediaCalculada: '7.5',
            conceitoFinal: 'Bom',
            conceitos: ['Bom', '', '', ''],
            notas: ['7.5', null, null, null],
          }),
        ],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    const final = screen.getAllByRole('cell').find((c) => /nota final:/.test(c.textContent ?? ''));
    expect(final?.textContent).toContain('7,5');
    expect(final?.textContent).toContain('Bom');
  });

  it('expressão "conceito": só o conceito aparece no lugar do número', async () => {
    abrir(
      boletimAluno({
        perfil: perfilBrasil({ expressao: 'conceito' }),
        disciplinas: [
          disciplina({
            mediaAnual: '9',
            mediaCalculada: '9',
            conceitoFinal: 'Ótimo',
            conceitos: ['', '', '', ''],
            notas: [null, null, null, null],
          }),
        ],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    const final = screen.getAllByRole('cell').find((c) => /nota final:/.test(c.textContent ?? ''));
    expect(final?.textContent).toContain('Ótimo');
    expect(final?.textContent).not.toContain('9,0');
  });

  it('"Promovido" com a marca de frequência, em texto', async () => {
    abrir(
      boletimAluno({
        resultado: 'promovido',
        abaixoFrequencia: true,
        disciplinas: [disciplina({ resultado: 'promovido', abaixoFrequencia: true })],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    expect(screen.getAllByText('Promovido').length).toBeGreaterThan(0);
    expect(screen.getAllByText('frequência abaixo do mínimo').length).toBeGreaterThan(0);
  });
});

describe('Boletim: nenhuma aritmética de nota no React', () => {
  it('exibe o que veio, mesmo com valores que nenhuma conta local reproduziria', async () => {
    abrir(
      boletimAluno({
        disciplinas: [
          disciplina({
            notas: ['9', '9', '9', '9'],
            mediaCalculada: '3.3',
            mediaAnual: '4.7',
            ajuste: ajusteDeTeste({ nota: '4.7', notaCalculadaNoAjuste: '3.3' }),
          }),
        ],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    const celulas = screen.getAllByRole('cell').map((c) => c.textContent ?? '');
    expect(celulas.filter((t) => t === '9,0')).toHaveLength(4);
    const final = screen.getAllByRole('cell').find((c) => /nota final:/.test(c.textContent ?? ''));
    expect(final?.textContent).toContain('4,7');
    expect(final?.textContent).not.toContain('9,0');
    // A memória repete o que o servidor mandou: calculada 3,3, ajustada 4,7.
    expect(
      screen.getByText(/nota calculada 3,3; ajustada pelo professor para 4,7; justificativa:/),
    ).toBeInTheDocument();
  });

  it('não arredonda o texto do servidor', async () => {
    abrir(
      boletimAluno({
        disciplinas: [
          disciplina({
            notas: ['6.95', null, null, null],
            mediaAnual: '6.95',
            mediaCalculada: '6.95',
          }),
        ],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    expect(screen.getAllByRole('cell').map((c) => c.textContent)).toContain('6,95');
  });
});

describe('Boletim: memória de cálculo', () => {
  it('mostra o perfil, a escala, a conversão, os critérios e a aprovação', async () => {
    abrir(boletimAluno());
    await screen.findByText('Escola Municipal Alcance');
    const memoria = screen.getByRole('region', { name: 'Memória de cálculo' });
    expect(within(memoria).getByText('Perfil de avaliação, versão 1.')).toBeInTheDocument();
    expect(
      within(memoria).getByText('Escala de 0,0 a 10,0, com 1 casa(s) decimal(is).'),
    ).toBeInTheDocument();
    expect(
      within(memoria).getByText(/Conversão do percentual de êxito em nota: proporcional\./),
    ).toBeInTheDocument();
    expect(
      within(memoria).getByText('Percentual de êxito sobre os objetivos cadastrados.'),
    ).toBeInTheDocument();
    expect(
      within(memoria).getByText('Média anual a partir da nota exata de cada período.'),
    ).toBeInTheDocument();
    expect(within(memoria).getByText('Média final simples dos períodos.')).toBeInTheDocument();
    expect(
      within(memoria).getByText('Aprovação com nota mínima 6,0, comparada com a nota exibida.'),
    ).toBeInTheDocument();
  });

  it('com ajuste, traz a nota calculada, a ajustada e a justificativa', async () => {
    abrir(
      boletimAluno({
        disciplinas: [
          disciplina({
            mediaAnual: '7',
            mediaCalculada: '6',
            ajuste: ajusteDeTeste({ nota: '7', notaCalculadaNoAjuste: '6' }),
          }),
        ],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    const memoria = screen.getByRole('region', { name: 'Memória de cálculo' });
    expect(
      within(memoria).getByText(
        'Matemática: nota calculada 6,0; ajustada pelo professor para 7,0; justificativa: Trajetória de recuperação no 2º semestre.',
      ),
    ).toBeInTheDocument();
    // Na linha da disciplina, a marca em texto.
    expect(screen.getByText('ajustada')).toBeInTheDocument();
  });

  it('D-68 B: ajuste com justificativa null mostra a memória sem o texto e sem rótulo vazio', async () => {
    abrir(
      boletimAluno({
        disciplinas: [
          disciplina({
            mediaAnual: '7',
            mediaCalculada: '6',
            ajuste: ajusteDeTeste({ nota: '7', notaCalculadaNoAjuste: '6', justificativa: null }),
          }),
          disciplina({
            id: 'disc-2',
            nome: 'História',
            mediaAnual: '6',
            mediaCalculada: '6',
            ajuste: ajusteDeTeste({ nota: '9', valido: false, justificativa: null }),
          }),
        ],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    const memoria = screen.getByRole('region', { name: 'Memória de cálculo' });
    expect(
      within(memoria).getByText(
        'Matemática: nota calculada 6,0; ajustada pelo professor para 7,0.',
      ),
    ).toBeInTheDocument();
    expect(
      within(memoria).getByText(
        /História: ajuste do professor para 9,0 fora da regra atual, não considerado; nota calculada [\d,]+\.$/,
      ),
    ).toBeInTheDocument();
    expect(within(memoria).queryByText(/justificativa/i)).not.toBeInTheDocument();
    expect(screen.getByText('ajustada')).toBeInTheDocument();
  });

  it('ajuste fora da regra: a memória diz que não foi considerado e a marca é "ajuste a revisar"', async () => {
    abrir(
      boletimAluno({
        disciplinas: [
          disciplina({
            mediaAnual: '6',
            mediaCalculada: '6',
            ajuste: ajusteDeTeste({ nota: '9', valido: false }),
          }),
        ],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    const memoria = screen.getByRole('region', { name: 'Memória de cálculo' });
    expect(within(memoria).getByText(/fora da regra atual, não considerado/)).toBeInTheDocument();
    expect(screen.getByText('ajuste a revisar')).toBeInTheDocument();
  });

  it('sem ajuste, não há o bloco do ajuste', async () => {
    abrir(boletimAluno());
    await screen.findByText('Escola Municipal Alcance');
    expect(screen.queryByText('Ajuste da nota final pelo professor')).not.toBeInTheDocument();
  });

  it('conversão por tabela: lista as faixas e a faixa usada em cada período', async () => {
    abrir(
      boletimAluno({
        memoriaCalculo: memoriaBrasil({
          escala: { minima: '1', maxima: '10', casasDecimais: 0 },
          conversao: {
            forma: 'tabela',
            faixas: [
              { percentualDe: '0', nota: '1' },
              { percentualDe: '60', nota: '6' },
              { percentualDe: '90', nota: '10' },
            ],
          },
        }),
        disciplinas: [
          disciplina({ notas: ['6', '10', null, null], faixasUsadas: [1, 2, null, null] }),
        ],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    const memoria = screen.getByRole('region', { name: 'Memória de cálculo' });
    expect(within(memoria).getByText('Faixa 2: a partir de 60%, nota 6.')).toBeInTheDocument();
    expect(within(memoria).getByText('Faixa 3: a partir de 90%, nota 10.')).toBeInTheDocument();
    expect(within(memoria).getByText('Matemática, 1º bimestre: faixa 2.')).toBeInTheDocument();
    expect(within(memoria).getByText('Matemática, 2º bimestre: faixa 3.')).toBeInTheDocument();
    expect(within(memoria).queryByText(/3º bimestre: faixa/)).not.toBeInTheDocument();
  });

  it('disciplina com perfil diferente do topo ganha a própria memória', async () => {
    abrir(
      boletimAluno({
        disciplinas: [
          disciplina({
            memoriaCalculo: memoriaBrasil({
              perfilVersao: 3,
              notaAprovacao: '7',
              baseAprovacao: 'exata',
            }),
          }),
        ],
      }),
    );
    await screen.findByText('Escola Municipal Alcance');
    const memoria = screen.getByRole('region', { name: 'Memória de cálculo' });
    expect(within(memoria).getByText('Matemática:')).toBeInTheDocument();
    expect(within(memoria).getByText('Perfil de avaliação, versão 3.')).toBeInTheDocument();
    expect(
      within(memoria).getByText('Aprovação com nota mínima 7,0, comparada com a nota exata.'),
    ).toBeInTheDocument();
  });
});
