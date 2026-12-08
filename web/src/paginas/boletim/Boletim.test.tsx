import { screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { boletimAluno } from '../../testes/dadosM5';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const URL_BOLETIM = '/turmas/t1/alunos/a-1/boletim';

function servidorBoletim(extras: Record<string, unknown> = {}) {
  return servidorFalso({
    'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    'GET /turmas/t1/alunos/a-1/boletim': { corpo: boletimAluno() },
    ...(extras as Parameters<typeof servidorFalso>[0]),
  });
}

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe('Boletim — exibição', () => {
  it('renderiza o nome do aluno e da escola', async () => {
    servidorBoletim();
    renderizarApp(URL_BOLETIM);

    await screen.findByText('Escola Municipal Alcance');
    expect(screen.getByText('Maria Souza')).toBeInTheDocument();
    expect(screen.getByText('João Souza')).toBeInTheDocument();
    expect(screen.getByText('4º B')).toBeInTheDocument();
  });

  it('nota null exibe "—" (não "0")', async () => {
    servidorBoletim();
    renderizarApp(URL_BOLETIM);

    await screen.findByText('Escola Municipal Alcance');

    // Português tem notas [null, null, null, null] → deve exibir "—"
    const linhas = screen.getAllByRole('row');
    const linhaPortugues = linhas.find((l) => l.textContent?.includes('Português'));
    expect(linhaPortugues).toBeDefined();
    if (linhaPortugues) {
      expect(linhaPortugues.textContent).toContain('—');
      expect(linhaPortugues.textContent).not.toMatch(/\b0,0\b/);
    }
  });

  it('faltas "5 (2 just.)" quando faltasTotais=5 e faltasJustificadasAnuais=2', async () => {
    // O boletim padrão tem faltasAnuais=5 e faltasJustificadasAnuais=2
    servidorBoletim();
    renderizarApp(URL_BOLETIM);

    await screen.findByText('Escola Municipal Alcance');

    // Frequência anual deve mostrar as faltas no formato correto
    expect(screen.getByText(/faltas: 5, sendo 2 justificadas/i)).toBeInTheDocument();
  });

  it('botão "Imprimir" está presente', async () => {
    servidorBoletim();
    renderizarApp(URL_BOLETIM);

    await screen.findByText('Escola Municipal Alcance');

    const botaoImprimir = screen.getByRole('button', { name: /imprimir.*pdf/i });
    expect(botaoImprimir).toBeInTheDocument();
  });

  it('sem dados financeiros na tela', async () => {
    servidorBoletim();
    renderizarApp(URL_BOLETIM);

    await screen.findByText('Escola Municipal Alcance');

    const conteudo = document.body.textContent ?? '';
    // Nenhuma referência a dinheiro, mensalidade, parcela ou saldo
    expect(conteudo).not.toMatch(/mensalidade/i);
    expect(conteudo).not.toMatch(/parcela/i);
    expect(conteudo).not.toMatch(/saldo/i);
    expect(conteudo).not.toMatch(/inadimplência/i);
    expect(conteudo).not.toMatch(/financeiro/i);
    expect(conteudo).not.toMatch(/cobrança/i);
  });

  it('exibe a marca de confidencialidade', async () => {
    servidorBoletim();
    renderizarApp(URL_BOLETIM);

    await screen.findByText('Escola Municipal Alcance');

    expect(screen.getByText(/documento confidencial/i)).toBeInTheDocument();
  });

  it('botão "Voltar ao quadro" está presente', async () => {
    servidorBoletim();
    renderizarApp(URL_BOLETIM);

    await screen.findByText('Escola Municipal Alcance');

    expect(screen.getByRole('button', { name: /voltar ao quadro/i })).toBeInTheDocument();
  });
});

describe('Boletim — faltas formatadas', () => {
  it('disciplina com faltas parcialmente justificadas: "3 (1 just.)"', async () => {
    const dados = boletimAluno();
    // Matemática: total=3, justificadas=1 (1 bimestre com FJ)
    const mat = dados.disciplinas[0];
    if (mat) {
      mat.faltas = [
        { total: 2, justificadas: 0 },
        { total: 1, justificadas: 1 },
        { total: 0, justificadas: 0 },
        { total: 0, justificadas: 0 },
      ];
      mat.faltasAnuais = 3;
      mat.faltasJustificadasAnuais = 1;
    }

    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/alunos/a-1/boletim': { corpo: dados },
    });
    renderizarApp(URL_BOLETIM);

    await screen.findByText('Escola Municipal Alcance');

    // Matemática: faltasAnuais = 3, faltasJustificadasAnuais = 1 (do servidor) = 3, justificadas = 0+1 = 1 → "3 (1 just.)"
    const linhas = screen.getAllByRole('row');
    const linhaMatematica = linhas.find((l) => l.textContent?.includes('Matemática'));
    expect(linhaMatematica).toBeDefined();
    if (linhaMatematica) {
      expect(linhaMatematica.textContent).toContain('3 (1 just.)');
    }
  });

  it('disciplina sem faltas justificadas: só o número', async () => {
    const dados = boletimAluno();
    const mat2 = dados.disciplinas[0];
    if (mat2) {
      mat2.faltas = [
        { total: 3, justificadas: 0 },
        { total: 0, justificadas: 0 },
        { total: 0, justificadas: 0 },
        { total: 0, justificadas: 0 },
      ];
      mat2.faltasAnuais = 3;
      mat2.faltasJustificadasAnuais = 0;
    }

    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/alunos/a-1/boletim': { corpo: dados },
    });
    renderizarApp(URL_BOLETIM);

    await screen.findByText('Escola Municipal Alcance');

    // Matemática: total=3, justificadas=0 → faltas devem ser "3" (sem parênteses)
    // Verificamos pelo aria-label da célula de faltas
    const celulaFaltas = document.querySelector('[aria-label="Matemática, faltas: 3"]');
    expect(celulaFaltas).not.toBeNull();
    expect(celulaFaltas?.textContent).toBe('3');
    expect(celulaFaltas?.textContent).not.toContain('just');
  });
});

describe('Boletim: frequência por disciplina (M8b, D-78 A)', () => {
  it('turma por disciplina: coluna, "—" sem aula, vírgula e frase com legenda no rodapé', async () => {
    servidorBoletim({
      'GET /turmas/t1/alunos/a-1/boletim': { corpo: boletimAluno({ frequenciaPorDisciplina: true }) },
    });
    renderizarApp(URL_BOLETIM);
    await screen.findByText('Escola Municipal Alcance');

    expect(screen.getByRole('columnheader', { name: 'Frequência' })).toBeInTheDocument();
    expect(screen.getByLabelText('Matemática, frequência: 92,5%')).toHaveTextContent('92,5%');
    expect(screen.getByLabelText('Português, frequência: sem aula registrada')).toHaveTextContent('—');
    expect(screen.getByText(/considera a frequência anual em todas as disciplinas/)).toBeInTheDocument();
    expect(screen.getByText(/^—: sem aula registrada na disciplina/)).toBeInTheDocument();
    expect(screen.getByText(/87,5%/)).toBeInTheDocument();
  });

  it('turma com regente: sem a coluna, sem a frase e sem a legenda', async () => {
    servidorBoletim();
    renderizarApp(URL_BOLETIM);
    await screen.findByText('Escola Municipal Alcance');

    expect(screen.queryByRole('columnheader', { name: 'Frequência' })).toBeNull();
    expect(screen.queryByText(/considera a frequência anual em todas as disciplinas/)).toBeNull();
    expect(screen.queryByText(/^—: sem aula registrada na disciplina/)).toBeNull();
  });

  it('as faltas da disciplina vêm de faltasAnuais, sem soma no cliente', async () => {
    const dados = boletimAluno();
    dados.disciplinas = dados.disciplinas.map((d, i) =>
      i === 0 ? { ...d, faltasAnuais: 9, faltasJustificadasAnuais: 4 } : d,
    );
    servidorBoletim({ 'GET /turmas/t1/alunos/a-1/boletim': { corpo: dados } });
    renderizarApp(URL_BOLETIM);
    await screen.findByText('Escola Municipal Alcance');
    expect(screen.getByLabelText('Matemática, faltas: 9 (4 just.)')).toBeInTheDocument();
  });
});
