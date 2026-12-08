import { screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { ResumoPainel } from '../../api/painel-performance';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

// Resposta baseada no JSON real de GET /painel/resumo (relatório da Tarefa 2).
function resumo(extras: Partial<ResumoPainel> = {}): ResumoPainel {
  return {
    turma: { id: 't1', nome: '4ºB' },
    periodo: { id: 'p1', numero: 1, aberto: true },
    escala: { minima: '0', maxima: '10', casasDecimais: 1, notaMinima: '6' },
    situacao: { total: 2, emCurso: 2, aprovados: 0, reprovados: 0, semDados: 0 },
    frequencia: { percentual: '75', presencas: 3, dias: 4, faltas: 1, justificadas: 1 },
    objetivos: { atingidos: 3, naoAtingidos: 1, naoAvaliados: 0 },
    disciplinas: [{ id: 'd1', nome: 'Matemática', media: '7.5', parcial: true }],
    evolucao: [
      { periodoNumero: 1, aberto: true, disciplinas: [{ id: 'd1', media: '7.5', parcial: true }] },
      { periodoNumero: 2, aberto: true, disciplinas: [{ id: 'd1', media: null, parcial: true }] },
      { periodoNumero: 3, aberto: true, disciplinas: [{ id: 'd1', media: null, parcial: true }] },
      { periodoNumero: 4, aberto: true, disciplinas: [{ id: 'd1', media: null, parcial: true }] },
    ],
    alunos: [
      {
        id: 'a1',
        numero: 1,
        nome: 'Ana',
        frequencia: '100',
        cobertura: { avaliados: 2, cadastrados: 2 },
        disciplinasAbaixo: 0,
        situacao: 'em_curso',
        reprovadoEm: 0,
        totalDisciplinas: 1,
      },
      {
        id: 'a2',
        numero: 2,
        nome: 'Bruno',
        frequencia: '50',
        cobertura: { avaliados: 2, cadastrados: 2 },
        disciplinasAbaixo: 1,
        situacao: 'em_curso',
        reprovadoEm: 0,
        totalDisciplinas: 1,
      },
    ],
    ...extras,
  };
}

// Ano letivo de 2026 com a quantidade de períodos dada (GET /anos-letivos).
function anosLetivos(quantidade: number) {
  return {
    corpo: [
      {
        id: 'al',
        ano: 2026,
        periodos: Array.from({ length: quantidade }, (_, i) => ({
          id: `p-${i + 1}`,
          numero: i + 1,
          inicio: '2026-02-01',
          fim: '2026-04-30',
          diasPrevistos: 50,
        })),
      },
    ],
  };
}

function servidor(corpo: ResumoPainel, periodosDoAno = 4) {
  return servidorFalso({
    'GET /anos-letivos': anosLetivos(periodosDoAno),
    'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    'GET /painel/periodos': { corpo: { periodos: [{ id: 'p1', numero: 1 }] } },
    'GET /painel/resumo': { corpo },
  });
}

const URL_PAINEL = '/painel-performance?turma=t1&periodo=1';

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe('Painel de performance (M7a)', () => {
  it('pede os períodos do ano da turma e o resumo, e mostra os números como vieram', async () => {
    const s = servidor(resumo());
    renderizarApp(URL_PAINEL);

    await screen.findByText('Frequência da turma');
    expect(s.de('GET', '/painel/periodos')[0]?.busca.get('turmaId')).toBe('t1');
    expect(s.de('GET', '/painel/resumo')[0]?.busca.get('periodoId')).toBe('p1');

    // Frequência pronta: "75" vira "75,0%" (só formato).
    expect(screen.getAllByText('75,0%').length).toBeGreaterThan(0);
    expect(screen.getByText('Presenças')).toBeInTheDocument();
    expect(screen.getByText('Justificadas (entre as faltas)')).toBeInTheDocument();
    // Média da disciplina com vírgula decimal.
    expect(document.querySelector('.painel__barra-valor')?.textContent).toContain('7,5');
    // Frequência por aluno e cobertura.
    expect(screen.getByText('100,0%')).toBeInTheDocument();
    expect(screen.getByText('50,0%')).toBeInTheDocument();
    expect(screen.getAllByText('2 de 2')).toHaveLength(2);
  });

  it('rotula a média como "parcial" em texto quando o período está aberto', async () => {
    servidor(resumo());
    renderizarApp(URL_PAINEL);
    await screen.findByText('Médias por disciplina');
    expect(document.querySelector('.painel__barra-valor')?.textContent).toContain('parcial');
  });

  it('não rotula como parcial quando o período está fechado', async () => {
    servidor(
      resumo({ disciplinas: [{ id: 'd1', nome: 'Matemática', media: '7.5', parcial: false }] }),
    );
    renderizarApp(URL_PAINEL);
    await screen.findByText('Médias por disciplina');
    expect(document.querySelector('.painel__barra-valor')?.textContent).not.toContain('parcial');
  });

  it('mostra "Em curso" no topo e na tabela, sem card de recuperação nem coluna Média', async () => {
    servidor(resumo());
    renderizarApp(URL_PAINEL);
    const topo = await screen.findByRole('region', { name: 'Resumo da situação dos alunos' });
    expect(within(topo).getByText('Em curso')).toBeInTheDocument();
    expect(within(topo).getByText('Aprovados')).toBeInTheDocument();
    expect(within(topo).getByText('Reprovados')).toBeInTheDocument();
    expect(within(topo).getByText('Sem dados')).toBeInTheDocument();
    expect(screen.queryByText(/recupera/i)).not.toBeInTheDocument();

    const tabela = within(screen.getByRole('region', { name: 'Alunos da turma' })).getByRole(
      'table',
    );
    expect(within(tabela).getAllByText('Em curso')).toHaveLength(2);
    const cabecalhos = within(tabela)
      .getAllByRole('columnheader')
      .map((c) => c.textContent);
    expect(cabecalhos).toEqual([
      'Nº',
      'Nome',
      'Frequência',
      'Objetivos avaliados',
      'Disciplinas abaixo do mínimo',
      'Situação',
    ]);
    expect(cabecalhos).not.toContain('Média');
  });

  it('rotula a reprovação com o motivo e o detalhe "em N de M disciplinas"', async () => {
    const base = resumo();
    servidor(
      resumo({
        situacao: { total: 2, emCurso: 0, aprovados: 0, reprovados: 2, semDados: 0 },
        alunos: [
          {
            ...(base.alunos.at(0) as ResumoPainel['alunos'][number]),
            situacao: 'reprovado_nota',
            reprovadoEm: 2,
            totalDisciplinas: 5,
          },
          {
            ...(base.alunos.at(1) as ResumoPainel['alunos'][number]),
            situacao: 'reprovado_frequencia',
            reprovadoEm: 1,
            totalDisciplinas: 5,
          },
        ],
      }),
    );
    renderizarApp(URL_PAINEL);
    expect(await screen.findByText('Reprovado (nota)')).toBeInTheDocument();
    expect(screen.getByText('Reprovado (frequência)')).toBeInTheDocument();
    expect(screen.getByText(/em 2 de 5 disciplinas/)).toBeInTheDocument();
    expect(screen.getByText(/em 1 de 5 disciplinas/)).toBeInTheDocument();
  });

  it('nulo vira "—" e nunca "0"', async () => {
    const base = resumo();
    servidor(
      resumo({
        frequencia: { percentual: null, presencas: 0, dias: 0, faltas: 0, justificadas: 0 },
        disciplinas: [{ id: 'd1', nome: 'Matemática', media: null, parcial: true }],
        alunos: [
          {
            ...(base.alunos.at(0) as ResumoPainel['alunos'][number]),
            frequencia: null,
            situacao: 'sem_dados',
          },
        ],
      }),
    );
    renderizarApp(URL_PAINEL);
    await screen.findByText('Médias por disciplina');
    expect(document.querySelector('.painel__barra-valor')?.textContent).toBe('—');
    const linha = within(
      within(screen.getByRole('region', { name: 'Alunos da turma' })).getByRole('table'),
    )
      .getByText('Ana')
      .closest('tr') as HTMLElement;
    expect(within(linha).getAllByText('—').length).toBeGreaterThan(0);
    expect(within(linha).getByText('Sem dados')).toBeInTheDocument();
  });

  it('mostra o estado vazio quando a turma não tem alunos no período', async () => {
    servidor(
      resumo({
        situacao: { total: 0, emCurso: 0, aprovados: 0, reprovados: 0, semDados: 0 },
        alunos: [],
        disciplinas: [],
      }),
    );
    renderizarApp(URL_PAINEL);
    expect(await screen.findByText('Sem dados nesta turma e período')).toBeInTheDocument();
  });

  it('mostra a mensagem do envelope de erro da API', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /painel/periodos': { corpo: { periodos: [{ id: 'p1', numero: 1 }] } },
      'GET /painel/resumo': erroApi(500, 'ERRO_INTERNO', 'Falha ao montar o painel.'),
    });
    renderizarApp(URL_PAINEL);
    expect(await screen.findByText('Falha ao montar o painel.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument();
  });

  it('tabela para leitor de tela do gráfico de evolução traz "parcial" só onde é parcial', async () => {
    const base = resumo();
    servidor(
      resumo({
        evolucao: [
          {
            periodoNumero: 1,
            aberto: false,
            disciplinas: [{ id: 'd1', media: '7.5', parcial: false }],
          },
          {
            periodoNumero: 2,
            aberto: true,
            disciplinas: [{ id: 'd1', media: '6', parcial: true }],
          },
          {
            periodoNumero: 3,
            aberto: true,
            disciplinas: [{ id: 'd1', media: null, parcial: true }],
          },
        ],
        disciplinas: base.disciplinas,
      }),
      3,
    );
    renderizarApp(URL_PAINEL);
    await screen.findByText('Evolução por período');
    const tabela = document.querySelector('table.so-leitor') as HTMLElement;
    const linhas = within(tabela).getAllByRole('row').slice(1);
    expect(linhas[0]?.textContent).toContain('7,5');
    expect(linhas[0]?.textContent).not.toContain('parcial');
    expect(linhas[1]?.textContent).toContain('6,0 parcial');
    expect(linhas[2]?.textContent).toContain('—');
    expect(linhas[2]?.textContent).not.toContain('parcial');
    expect(screen.getByText('Barra tracejada = média parcial (período em aberto)')).toBeVisible();
    // Eixo: período fechado sem "(parcial)"; aberto com.
    const eixo = within(document.querySelector('svg.painel__evolucao-svg') as unknown as HTMLElement);
    expect(eixo.getByText('1º período')).toBeInTheDocument();
    expect(eixo.getByText('2º período (parcial)')).toBeInTheDocument();
  });

  it('mostra o estado de carregamento enquanto o resumo não chega', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /painel/periodos': { corpo: { periodos: [{ id: 'p1', numero: 1 }] } },
      'GET /painel/resumo': () => new Promise(() => undefined),
    });
    renderizarApp(URL_PAINEL);
    expect(await screen.findByText('Carregando…')).toBeInTheDocument();
    expect(screen.queryByText('Frequência da turma')).not.toBeInTheDocument();
  });
});

describe('Painel de performance: nome do período pela quantidade do ano (M8)', () => {
  it('ano de 4 períodos com evolução só até o 2º continua "bimestre"', async () => {
    servidor(
      resumo({
        evolucao: [
          { periodoNumero: 1, aberto: false, disciplinas: [{ id: 'd1', media: '7.5', parcial: false }] },
          { periodoNumero: 2, aberto: true, disciplinas: [{ id: 'd1', media: '6', parcial: true }] },
        ],
      }),
      4,
    );
    renderizarApp(URL_PAINEL);
    expect(await screen.findByText('Evolução por bimestre')).toBeInTheDocument();
    const eixo = within(document.querySelector('svg.painel__evolucao-svg') as unknown as HTMLElement);
    expect(eixo.getByText('1º bimestre')).toBeInTheDocument();
  });

  it('ano de 6 períodos mostra "período", mesmo com a evolução de 4 entradas', async () => {
    servidor(resumo(), 6);
    renderizarApp(URL_PAINEL);
    expect(await screen.findByText('Evolução por período')).toBeInTheDocument();
  });
});

describe('Painel de performance: escala e nota de aprovação do perfil (M8)', () => {
  const ESCALA_1_10 = { minima: '1', maxima: '10', casasDecimais: 2, notaMinima: '7' };

  it('as casas das médias seguem a escala do servidor', async () => {
    servidor(
      resumo({
        escala: ESCALA_1_10,
        disciplinas: [{ id: 'd1', nome: 'Matemática', media: '7.5', parcial: false }],
      }),
    );
    renderizarApp(URL_PAINEL);
    await screen.findByText('Frequência da turma');
    expect(document.querySelector('.painel__barra-valor')?.textContent).toContain('7,50');
  });

  it('a linha de referência das barras usa a nota de aprovação que o servidor mandou', async () => {
    servidor(resumo({ escala: ESCALA_1_10 }));
    renderizarApp(URL_PAINEL);
    await screen.findByText('Frequência da turma');
    // Texto da referência: 7,00, nunca um 6,0 fixo.
    expect(screen.getByText('Linha vertical: nota de aprovação (7,00).')).toBeInTheDocument();
    const referencia = document.querySelector('.painel__barra-referencia') as HTMLElement;
    // (7 - 1) / (10 - 1) = 66,67% da trilha: só geometria, a partir da escala da API.
    expect(parseFloat(referencia.style.left)).toBeCloseTo(66.67, 1);
  });

  it('o gráfico de evolução traz a linha e o texto da aprovação do perfil', async () => {
    servidor(resumo({ escala: ESCALA_1_10 }));
    renderizarApp(URL_PAINEL);
    await screen.findByText('Frequência da turma');
    const svg = document.querySelector('svg.painel__evolucao-svg') as unknown as HTMLElement;
    expect(within(svg).getByText('Aprovação 7,00')).toBeInTheDocument();
    expect(svg.querySelector('.painel__evolucao-referencia')).not.toBeNull();
  });
});
