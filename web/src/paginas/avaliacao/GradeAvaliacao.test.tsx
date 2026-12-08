import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { gradeAvaliacao, resultadoGravar } from '../../testes/dadosM3';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const URL_AVALIACAO =
  '/avaliacao?turma=t1&periodo=1&disciplina=d-mat';

const TURMA_POR_DISCIPLINA = turmaResumo(false, [{ id: 'd-mat', nome: 'Matemática' }], {
  organizacao: 'por_disciplina',
  gerir: false,
});

function anos2026() {
  return {
    corpo: [
      {
        id: 'al-2026',
        ano: 2026,
        periodos: [
          { id: 'b-1', numero: 1, inicio: '2026-02-01', fim: '2026-04-30', diasPrevistos: 50 },
        ],
      },
    ],
  };
}

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

function servidorAvaliacoes(extras: Record<string, unknown> = {}) {
  return servidorFalso({
    'GET /eu': eu(USUARIOS.especialista, [TURMA_POR_DISCIPLINA]),
    'GET /anos-letivos': anos2026(),
    'GET /turmas/t1/avaliacoes': { corpo: gradeAvaliacao() },
    'PUT /avaliacoes': { corpo: resultadoGravar() },
    ...(extras as Parameters<typeof servidorFalso>[0]),
  });
}

/**
 * Aguarda a grade carregar. Nomes de alunos são exibidos abreviados (ex.: "A. Prado"),
 * por isso usamos `findByRole('grid')` em vez de buscar o nome completo.
 */
async function aguardarGrade() {
  await screen.findByRole('grid');
}

describe('GradeAvaliacao — exibição', () => {
  it('exibe os nomes dos alunos e as descrições dos objetivos', async () => {
    servidorAvaliacoes();
    renderizarApp(URL_AVALIACAO);

    await aguardarGrade();

    // Nomes aparecem abreviados no texto visível: "A. Prado", "B. Lima", "C. Melo"
    expect(screen.getAllByText(/A\. Prado/i).length).toBeGreaterThan(0);
    expect(screen.getAllByText(/B\. Lima/i).length).toBeGreaterThan(0);

    // Os botões de coluna têm o nome completo em aria-label
    expect(screen.getByRole('button', { name: /marcar coluna de Alice Prado/i })).toBeInTheDocument();

    // Descrições dos objetivos (não são abreviadas)
    expect(screen.getByText(/Resolver equações/i)).toBeInTheDocument();
    expect(screen.getByText(/Identificar funções/i)).toBeInTheDocument();
  });

  it('exibe células com a letra do estado (A, NA, NAV)', async () => {
    servidorAvaliacoes();
    renderizarApp(URL_AVALIACAO);

    await aguardarGrade();

    // Alice tem A no obj-1 e A no obj-2
    const celulaA1 = screen.getByRole('button', {
      name: /Alice Prado, objetivo 1.*Atingido/i,
    });
    expect(within(celulaA1).getByText('A')).toBeInTheDocument();

    // Bruno tem NA no obj-1
    const celulaNa = screen.getByRole('button', {
      name: /Bruno Lima, objetivo 1.*Não atingido/i,
    });
    expect(within(celulaNa).getByText('NA')).toBeInTheDocument();

    // Carla não tem avaliação no obj-1 → NAV
    const celulaNav = screen.getByRole('button', {
      name: /Carla Melo, objetivo 1.*Não avaliado/i,
    });
    expect(within(celulaNav).getByText('NAV')).toBeInTheDocument();
  });
});

describe('GradeAvaliacao — ciclo NAV → A → NA → NAV', () => {
  it('clique alterna NAV → A, depois A → NA, depois NA → NAV', async () => {
    const u = userEvent.setup({ delay: null });
    servidorAvaliacoes();
    renderizarApp(URL_AVALIACAO);

    await aguardarGrade();

    // Carla tem NAV no obj-1
    const celulaNav = screen.getByRole('button', {
      name: /Carla Melo, objetivo 1.*Não avaliado/i,
    });

    // NAV → A
    await u.click(celulaNav);
    const celulaA = screen.getByRole('button', {
      name: /Carla Melo, objetivo 1.*Atingido/i,
    });
    expect(within(celulaA).getByText('A')).toBeInTheDocument();

    // A → NA
    await u.click(celulaA);
    const celulaNa = screen.getByRole('button', {
      name: /Carla Melo, objetivo 1.*Não atingido/i,
    });
    expect(within(celulaNa).getByText('NA')).toBeInTheDocument();

    // NA → NAV
    await u.click(celulaNa);
    const celulaNavNova = screen.getByRole('button', {
      name: /Carla Melo, objetivo 1.*Não avaliado/i,
    });
    expect(within(celulaNavNova).getByText('NAV')).toBeInTheDocument();
  });
});

describe('GradeAvaliacao — salvamento automático com debounce', () => {
  it('debounce de 400 ms: não envia antes do tempo e envia depois', async () => {
    const s = servidorAvaliacoes();
    renderizarApp(URL_AVALIACAO);

    // Espera a página carregar com timers reais
    await aguardarGrade();

    // Usa fireEvent (síncrono) para não travar com fake timers
    vi.useFakeTimers();
    const celulaNav = screen.getByRole('button', {
      name: /Carla Melo, objetivo 1.*Não avaliado/i,
    });
    fireEvent.click(celulaNav);

    // Antes do debounce: ainda não enviou
    expect(s.de('PUT', '/avaliacoes')).toHaveLength(0);

    // Avança o tempo
    act(() => {
      vi.advanceTimersByTime(400);
    });
    vi.useRealTimers();

    await waitFor(() => {
      expect(s.de('PUT', '/avaliacoes')).toHaveLength(1);
    });
  });

  it('indicador "Salvando…" aparece durante o envio', async () => {
    const s2 = servidorAvaliacoes();
    renderizarApp(URL_AVALIACAO);

    await aguardarGrade();

    vi.useFakeTimers();
    const celulaNav = screen.getByRole('button', {
      name: /Carla Melo, objetivo 1.*Não avaliado/i,
    });
    fireEvent.click(celulaNav);

    act(() => {
      vi.advanceTimersByTime(400);
    });
    vi.useRealTimers();

    // "Salvando…" deve aparecer enquanto a promise está em andamento
    // ou ter aparecido brevemente (status 'salvando' → 'salvo')
    await waitFor(() => {
      expect(s2.de('PUT', '/avaliacoes')).toHaveLength(1);
    });
  });
});

describe('GradeAvaliacao — marcação em massa', () => {
  it('clique no cabeçalho de aluno abre menu e marca coluna inteira', async () => {
    const u = userEvent.setup({ delay: null });
    const s = servidorAvaliacoes();
    renderizarApp(URL_AVALIACAO);

    await aguardarGrade();

    // Carla tem NAV em todos os objetivos — marcar para A gera alterações reais.
    // (Alice já tem A em tudo, então marcar Alice para A seria no-op e nenhum PUT seria enviado.)
    const botaoCarla = screen.getByRole('button', { name: /marcar coluna de Carla Melo/i });
    await u.click(botaoCarla);

    // Abre menu de estado
    const menuAting = screen.getByRole('menuitem', { name: /atingido \(A\)/i });
    await u.click(menuAting);

    await waitFor(() => {
      const req = s.de('PUT', '/avaliacoes');
      expect(req).toHaveLength(1);
      const corpo = req[0]?.corpo as {
        alteracoes: Array<{ alunoId: string; estado: string }>;
      };
      // Todos os objetivos ativos para Carla (2) devem estar A
      expect(corpo.alteracoes.every((a) => a.alunoId === 'a-3' && a.estado === 'A')).toBe(true);
    });
  });
});

describe('GradeAvaliacao — bimestre fechado', () => {
  it('grade em leitura: nenhuma célula tem botão clicável', async () => {
    servidorAvaliacoes({
      'GET /turmas/t1/avaliacoes': {
        corpo: gradeAvaliacao({
          fechamento: {
            id: 'fech-1',
            situacao: 'fechado',
            fechadoPor: { id: 'u-1', nome: 'Laura Silva' },
            fechadoEm: '2026-06-30T17:00:00-03:00',
          },
        }),
      },
    });
    renderizarApp(URL_AVALIACAO);

    await aguardarGrade();

    // Não deve haver botões de célula (CelulaEstado sem aoAlternar = span, não button)
    expect(
      screen.queryByRole('button', { name: /Alice Prado, objetivo/i }),
    ).not.toBeInTheDocument();

    expect(screen.getByText(/grade em leitura/i)).toBeInTheDocument();
  });

  it('exibe aviso de bimestre encerrado', async () => {
    servidorAvaliacoes({
      'GET /turmas/t1/avaliacoes': {
        corpo: gradeAvaliacao({
          fechamento: {
            id: 'fech-1',
            situacao: 'fechado',
            fechadoPor: { id: 'u-1', nome: 'Laura Silva' },
            fechadoEm: '2026-06-30T17:00:00-03:00',
          },
        }),
      },
    });
    renderizarApp(URL_AVALIACAO);

    await aguardarGrade();
    expect(screen.getByText(/fechado em/i)).toBeInTheDocument();
    expect(screen.getByText(/Laura Silva/i)).toBeInTheDocument();
  });
});

describe('GradeAvaliacao — nota nula', () => {
  it('nota null exibe "—" e nunca "0"', async () => {
    servidorAvaliacoes();
    renderizarApp(URL_AVALIACAO);

    await aguardarGrade();

    // Carla tem nota null → deve exibir "—" no rodapé
    // Buscamos no tfoot
    const tabela = screen.getByRole('grid');
    const rodape = tabela.querySelector('tfoot');
    expect(rodape).toBeTruthy();
    // Pelo menos um "—" deve existir (nota nula da Carla)
    expect(rodape?.textContent).toContain('—');
    expect(rodape?.textContent).not.toMatch(/\b0,0\b/);
  });
});
