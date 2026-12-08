import { readFileSync } from 'node:fs';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { GradeNotas } from '../../api/notas';
import type { PendenciasFechamento } from '../../api/tipos';
import { ANOS_M9, gradeNotas } from '../../testes/dadosM9';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
  type Requisicao,
} from '../../testes/servidorFalso';

const URL = '/notas?turma=t1&periodo=1&disciplina=d-mat';
const TURMA = turmaResumo(false, [{ id: 'd-mat', nome: 'Matemática' }], { organizacao: 'por_disciplina' });

const SEM_PENDENCIA: PendenciasFechamento = {
  situacao: 'aberto',
  pendenciasNAV: [],
  totais: { cadastrados: 0, avaliados: 0, comNAV: 0, notasPendentes: 0 },
  modalidade: 'notas',
  pendenciasNotas: [],
  instrumentosSemNota: [],
};

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});
afterEach(() => vi.unstubAllGlobals());

function servidor(grade: GradeNotas = gradeNotas(), extras: Record<string, Parameters<typeof servidorFalso>[0][string]> = {}) {
  return servidorFalso({
    'GET /eu': eu(USUARIOS.especialista, [TURMA]),
    'GET /anos-letivos': ANOS_M9,
    'GET /turmas/t1/notas': { corpo: grade },
    'GET /turmas/t1/fechamento': { corpo: SEM_PENDENCIA },
    'PUT /notas': { corpo: { mediasPorAluno: [], mediaPorInstrumento: [] } },
    ...extras,
  });
}

const campo = (nome: RegExp | string) => screen.findByRole('textbox', { name: nome });

describe('Grade de notas (M9a, 10.3)', () => {
  it('mostra o que o servidor devolve: a média "6,6" não sai de nenhuma conta local', async () => {
    servidor();
    renderizarApp(URL);
    const tabela = await screen.findByRole('table', { name: /Grade de notas — Matemática/ });
    // A conta local (8,5 de 10 e 77 de 100, com pesos 2 e 1) não daria 6,6: a tela mostra o que o servidor mandou.
    expect(within(tabela).getByRole('button', { name: /Ver como a média de Alice Prado foi calculada/ })).toHaveTextContent('6,6');
    // Nota nula é "—", nunca "0".
    expect(within(tabela).getByRole('button', { name: /média de Bruno Lima/ })).toHaveTextContent('—');
    expect(within(tabela).getByRole('button', { name: /média de Bruno Lima/ })).not.toHaveTextContent('0');
    expect(within(tabela).getByText('2 de 2 instrumentos', { selector: 'span' })).toBeInTheDocument();
    // Rodapé: média por instrumento do servidor.
    expect(within(tabela).getByText('6,8 · 1 aus. · 0 pend.')).toBeInTheDocument();
  });

  it('"3 de 4": o total vem de instrumentosAplicados do aluno, sem contar na tela', async () => {
    const g = gradeNotas();
    const alice = g.mediasPorAluno[0];
    if (!alice) throw new Error('sem dados');
    alice.instrumentosAvaliados = 3;
    alice.instrumentosAplicados = 4;
    servidor(g);
    renderizarApp(URL);
    expect(await screen.findByText('3 de 4 instrumentos', { selector: 'span' })).toBeInTheDocument();
  });

  it('"Aus.", "Disp." e "pendente" têm texto e nome acessível; o valor vem em vírgula', async () => {
    servidor();
    renderizarApp(URL);
    const alice = await campo(/Alice Prado, P1: nota 8,5/);
    expect(alice).toHaveValue('8,5');
    const bruno = await campo(/Bruno Lima, P1: ausente/);
    expect(bruno).toHaveValue('Aus.');
    const carla = await campo(/Carla Melo, P1: dispensado: não estava na turma/);
    expect(carla).toHaveValue('Disp.');
    const pendente = await campo(/Bruno Lima, T1: pendente/);
    expect(pendente).toHaveValue('');
  });

  it('a célula tem alvo de toque de 44 px (tokens, sem número solto)', () => {
    const css = readFileSync('src/paginas/notas/Notas.css', 'utf8');
    const bloco = /\.nota-celula__campo \{[^}]*\}/.exec(css)?.[0] ?? '';
    expect(bloco).toContain('min-height: var(--alvo-toque-minimo)');
    expect(bloco).toContain('min-width: var(--alvo-toque-minimo)');
    expect(css).toMatch(/\.nota-celula__menu-botao \{[^}]*min-height: var\(--alvo-toque-minimo\)/);
  });

  it('recusa 10,5 com máximo 10 sem chamar a API, com a mensagem "Máximo 10,0"', async () => {
    const s = servidor();
    const u = userEvent.setup();
    renderizarApp(URL);
    const pend = await campo(/Bruno Lima, T1: pendente/);
    // T1 vale 100; o P1 vale 10: usa a célula da Alice em P1 (8,5) e digita 10,5.
    const alice = await campo(/Alice Prado, P1: nota 8,5/);
    await u.clear(alice);
    await u.type(alice, '10,5');
    await u.keyboard('{Enter}');
    expect(await screen.findByText('Máximo 10,0')).toBeInTheDocument();
    expect(alice).toHaveAttribute('aria-invalid', 'true');
    expect(alice).toHaveAccessibleDescription('Máximo 10,0');
    await act(() => new Promise((r) => setTimeout(r, 600)));
    expect(s.de('PUT', '/notas')).toHaveLength(0);
    expect(pend).toBeInTheDocument();
  });

  it('Enter desce para o próximo aluno e Tab vai para o próximo instrumento', async () => {
    servidor();
    const u = userEvent.setup();
    renderizarApp(URL);
    const alice = await campo(/Alice Prado, P1/);
    await u.click(alice);
    await u.keyboard('{Enter}');
    expect(await campo(/Bruno Lima, P1/)).toHaveFocus();
    await u.tab();
    expect(await campo(/Bruno Lima, T1/)).toHaveFocus();
  });

  it('agrupa as alterações num único PUT /notas (valor com ponto, ausência pela tecla A)', async () => {
    let corpo: Requisicao['corpo'];
    const s = servidor(gradeNotas(), {
      'PUT /notas': (req) => {
        corpo = req.corpo;
        return { corpo: { mediasPorAluno: [{ ...gradeNotas().mediasPorAluno[0], nota: '9.0' }], mediaPorInstrumento: [] } };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    const alice = await campo(/Alice Prado, P1/);
    await u.clear(alice);
    await u.type(alice, '9,25');
    await u.keyboard('{Enter}');
    const bruno = await campo(/Bruno Lima, T1: pendente/);
    await u.click(bruno);
    await u.keyboard('a');
    await waitFor(() => expect(s.de('PUT', '/notas')).toHaveLength(1), { timeout: 3000 });
    expect(corpo).toEqual({
      turmaId: 't1',
      disciplinaId: 'd-mat',
      periodoId: 'b-1',
      alteracoes: [
        { instrumentoId: 'i-1', alunoId: 'a-1', valor: '9.25' },
        { instrumentoId: 'i-2', alunoId: 'a-2', ausente: true },
      ],
    });
    expect(await screen.findByText('Salvo')).toBeInTheDocument();
    // A média da Alice passa a ser a devolvida pelo servidor.
    expect(screen.getByRole('button', { name: /média de Alice Prado/ })).toHaveTextContent('9,0');
  });

  it('dispensa pelo menu da célula, sem atalho de teclado', async () => {
    let corpo: { alteracoes?: unknown } = {};
    servidor(gradeNotas(), {
      'PUT /notas': (req) => {
        corpo = req.corpo as typeof corpo;
        return { corpo: { mediasPorAluno: [], mediaPorInstrumento: [] } };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: /Mais opções de Bruno Lima em T1/ }));
    await u.click(await screen.findByRole('menuitem', { name: 'Dispensar (não estava na turma)' }));
    await waitFor(() => expect(corpo.alteracoes).toBeDefined(), { timeout: 3000 });
    expect(corpo.alteracoes).toEqual([{ instrumentoId: 'i-2', alunoId: 'a-2', dispensado: true }]);
    expect(await campo(/Bruno Lima, T1: dispensado/)).toHaveValue('Disp.');
  });

  it('erro de rede: "Não salvo — tentar de novo" e o valor continua na tela; tentar de novo reenvia', async () => {
    let chamadas = 0;
    servidor(gradeNotas(), {
      'PUT /notas': () => {
        chamadas += 1;
        if (chamadas === 1) throw new Error('rede caiu');
        return { corpo: { mediasPorAluno: [], mediaPorInstrumento: [] } };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    const alice = await campo(/Alice Prado, P1/);
    await u.clear(alice);
    await u.type(alice, '7');
    await u.keyboard('{Enter}');
    const botao = await screen.findByRole('button', { name: 'Não salvo — tentar de novo' }, { timeout: 3000 });
    expect(await campo(/Alice Prado, P1: nota 7/)).toHaveValue('7');
    await u.click(botao);
    expect(await screen.findByText('Salvo')).toBeInTheDocument();
    expect(chamadas).toBe(2);
  });

  it('NOTA_ACIMA_DO_MAXIMO (T8): a célula volta ao anterior e o limite do campo aparece nela', async () => {
    // Formato real: a `mensagem` do envelope é genérica; o limite vem em campos.alteracoes.N.valor.
    servidor(gradeNotas(), {
      'PUT /notas': erroApi(422, 'NOTA_ACIMA_DO_MAXIMO', 'A nota está acima do valor máximo do instrumento.', {
        'alteracoes.0.valor': 'O máximo deste instrumento é 10,0.',
      }),
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    const alice = await campo(/Alice Prado, P1/);
    await u.clear(alice);
    await u.type(alice, '9');
    await u.keyboard('{Enter}');
    expect(await screen.findByText('O máximo deste instrumento é 10,0.', {}, { timeout: 3000 })).toBeInTheDocument();
    const voltou = await campo(/Alice Prado, P1: nota 8,5/);
    expect(voltou).toHaveValue('8,5');
    expect(voltou).toHaveAccessibleDescription('O máximo deste instrumento é 10,0.');
    expect(voltou).toHaveAttribute('aria-invalid', 'true');
  });

  it('o instrumento sem nota avisa "ainda sem nota: não entra no cálculo"', async () => {
    const g = gradeNotas();
    g.mediaPorInstrumento = [
      ...g.mediaPorInstrumento.slice(0, 1),
      { instrumentoId: 'i-2', media: null, lancados: 0, ausentes: 0, dispensados: 0, pendentes: 3, aplicado: false },
    ];
    servidor(g);
    renderizarApp(URL);
    expect(await screen.findByText('ainda sem nota: não entra no cálculo')).toBeInTheDocument();
  });
});

describe('Memória de cálculo (RF-NOT-08)', () => {
  it('mostra a tabela instrumento a instrumento do servidor', async () => {
    servidor();
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: /média de Alice Prado/ }));
    const dialogo = await screen.findByRole('dialog');
    const tabela = within(dialogo).getByRole('table', { name: 'Instrumentos do período' });
    const linhas = within(tabela).getAllByRole('row');
    expect(linhas).toHaveLength(3);
    expect(linhas[1]).toHaveTextContent('P1 — Frações e decimais');
    expect(linhas[1]).toHaveTextContent('8,5 / 10');
    expect(linhas[1]).toHaveTextContent('85,0%');
    expect(linhas[1]).toHaveTextContent('sim');
    expect(linhas[2]).toHaveTextContent('77 / 100');
    expect(within(dialogo).getByText('66,3%')).toBeInTheDocument();
  });

  it('a linha da ausência diz por que fica fora', async () => {
    servidor();
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: /média de Bruno Lima/ }));
    const dialogo = await screen.findByRole('dialog');
    expect(within(dialogo).getByText('ausente: fica fora')).toBeInTheDocument();
    expect(within(dialogo).getByText(/Sem nota: nenhum instrumento entrou na média/)).toBeInTheDocument();
  });

  it('na mista, mostra as duas parcelas, os pesos e a composição reduzida', async () => {
    const g = gradeNotas({ composicao: { modalidade: 'mista', pesos: { objetivos: '0.4', notas: '0.6' } } });
    const alice = g.mediasPorAluno[0];
    if (!alice) throw new Error('sem dados');
    alice.nota = '7.3';
    alice.parcelaObjetivos = { nota: null, atingidos: 0, avaliados: 0, cadastrados: 5 };
    alice.composicaoReduzida = true;
    servidor(g);
    const u = userEvent.setup();
    renderizarApp(URL);
    expect(await screen.findByText('composição reduzida: só notas')).toBeInTheDocument();
    await u.click(await screen.findByRole('button', { name: /média de Alice Prado/ }));
    const dialogo = await screen.findByRole('dialog');
    expect(within(dialogo).getByText('Parcela dos objetivos')).toBeInTheDocument();
    expect(within(dialogo).getByText('Parcela das notas')).toBeInTheDocument();
    expect(within(dialogo).getByText('Pesos: objetivos 0,4 · notas 0,6')).toBeInTheDocument();
    expect(within(dialogo).getByText(/Composição reduzida/)).toBeInTheDocument();
  });

  it('com conversão por tabela, mostra a faixa usada', async () => {
    const g = gradeNotas();
    const alice = g.mediasPorAluno[0];
    if (!alice) throw new Error('sem dados');
    alice.faixaUsada = 2;
    g.perfil = { ...g.perfil, conversao: 'tabela' };
    servidor(g);
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: /média de Alice Prado/ }));
    expect(await screen.findByText('Faixa 3 da tabela de conversão do perfil.')).toBeInTheDocument();
  });

  it('com conversão proporcional, diz "proporcional" e não inventa faixa', async () => {
    servidor();
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: /média de Alice Prado/ }));
    expect(await screen.findByText(/Conversão proporcional/)).toBeInTheDocument();
    expect(screen.queryByText(/Faixa \d/)).not.toBeInTheDocument();
  });
});

describe('Estados da tela e período fechado', () => {
  it('período fechado: leitura, aviso com data e autor e a média "congelada" em texto', async () => {
    const g = gradeNotas({
      fechamento: {
        id: 'f-1',
        situacao: 'fechado',
        fechadoEm: '2026-05-02T10:00:00-03:00',
        fechadoPor: { id: 'u', nome: 'Carla Coordenadora' },
      },
    });
    servidor(g, { 'GET /turmas/t1/fechamento': { corpo: { ...SEM_PENDENCIA, situacao: 'fechado', id: 'f-1' } } });
    renderizarApp(URL);
    expect(await screen.findByText(/Fechado em .* por Carla Coordenadora\. Grade em leitura\./)).toBeInTheDocument();
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
    expect(screen.getAllByText('congelada').length).toBeGreaterThan(0);
    expect(screen.getByText('Aus.')).toBeInTheDocument();
    expect(screen.getByText('Disp.')).toBeInTheDocument();
  });

  it('período por objetivos (422 MODALIDADE_INCOMPATIVEL): leva à grade de objetivos', async () => {
    servidor(gradeNotas(), {
      'GET /turmas/t1/notas': erroApi(422, 'MODALIDADE_INCOMPATIVEL', 'Período por objetivos.'),
    });
    renderizarApp(URL);
    expect(await screen.findByText('Este período é avaliado por objetivos')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Ir para a avaliação por objetivos' })).toHaveAttribute(
      'href',
      expect.stringContaining('/avaliacao'),
    );
  });

  it('sem instrumentos: estado vazio com o caminho para cadastrar', async () => {
    servidor(gradeNotas({ instrumentos: [], lancamentos: [], mediaPorInstrumento: [] }));
    renderizarApp(URL);
    expect(await screen.findByText('Nenhum instrumento neste período')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Ir para os instrumentos' })).toBeInTheDocument();
  });

  it('erro ao carregar: mostra a mensagem do envelope', async () => {
    servidor(gradeNotas(), { 'GET /turmas/t1/notas': erroApi(500, 'ERRO_INTERNO', 'Falha no servidor de teste.') });
    renderizarApp(URL);
    expect(await screen.findByText('Falha no servidor de teste.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument();
  });
});

describe('Fechamento com NOTA_PENDENTE (RN-05, D-88)', () => {
  const COM_PENDENCIA: PendenciasFechamento = {
    ...SEM_PENDENCIA,
    totais: { cadastrados: 0, avaliados: 0, comNAV: 0, notasPendentes: 3 },
    pendenciasNotas: [
      {
        instrumentoId: 'i-1',
        referencia: 'P1',
        descricao: 'Frações e decimais',
        politicaAusencia: 'fora',
        alunos: [{ id: 'a-2', numero: 2, nome: 'Bruno Lima' }],
      },
      {
        instrumentoId: 'i-2',
        referencia: 'T1',
        descricao: 'Maquete da cidade',
        politicaAusencia: 'zero',
        alunos: [{ id: 'a-3', numero: 3, nome: 'Carla Melo' }],
      },
    ],
  };

  it('lista as pendências por instrumento e bloqueia o encerramento', async () => {
    servidor(gradeNotas(), { 'GET /turmas/t1/fechamento': { corpo: COM_PENDENCIA } });
    renderizarApp(URL);
    const lista = await screen.findByRole('list', { name: 'Pendências de nota' });
    expect(within(lista).getByText('Bruno Lima')).toBeInTheDocument();
    expect(within(lista).getByText('Carla Melo')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Confirmar encerramento' })).toHaveAttribute('aria-disabled', 'true');
  });

  it('"Marcar ausente" numa prova com política zero pede confirmação com o aviso', async () => {
    let corpo: { alteracoes?: unknown } = {};
    const s = servidor(gradeNotas(), {
      'GET /turmas/t1/fechamento': { corpo: COM_PENDENCIA },
      'PUT /notas': (req) => {
        corpo = req.corpo as typeof corpo;
        return { corpo: { mediasPorAluno: [], mediaPorInstrumento: [] } };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: /Marcar Carla Melo como ausente em T1/ }));
    expect(await screen.findByText(/Nesta prova a ausência vale zero/)).toBeInTheDocument();
    expect(s.de('PUT', '/notas')).toHaveLength(0);
    await u.click(screen.getByRole('button', { name: 'Marcar ausente' }));
    await waitFor(() => expect(corpo.alteracoes).toBeDefined());
    expect(corpo.alteracoes).toEqual([{ instrumentoId: 'i-2', alunoId: 'a-3', ausente: true }]);
  });

  it('"Marcar ausente" com política "fora" grava direto, sem confirmação; "Dispensar" também', async () => {
    const corpos: unknown[] = [];
    servidor(gradeNotas(), {
      'GET /turmas/t1/fechamento': { corpo: COM_PENDENCIA },
      'PUT /notas': (req) => {
        corpos.push((req.corpo as { alteracoes: unknown }).alteracoes);
        return { corpo: { mediasPorAluno: [], mediaPorInstrumento: [] } };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: /Marcar Bruno Lima como ausente em P1/ }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toEqual([{ instrumentoId: 'i-1', alunoId: 'a-2', ausente: true }]);
    expect(screen.queryByText(/Nesta prova a ausência vale zero/)).not.toBeInTheDocument();
    await u.click(await screen.findByRole('button', { name: /Dispensar Carla Melo em T1/ }));
    await waitFor(() => expect(corpos).toHaveLength(2));
    expect(corpos[1]).toEqual([{ instrumentoId: 'i-2', alunoId: 'a-3', dispensado: true }]);
  });

  it('sem pendências, encerra o período', async () => {
    let fechou = false;
    servidor(gradeNotas(), {
      'POST /turmas/t1/fechamento': () => {
        fechou = true;
        return { status: 201, corpo: { id: 'f', situacao: 'fechado', fechadoPor: { id: 'u', nome: 'E' }, fechadoEm: '2026-05-02T10:00:00-03:00', notasFechadas: [] } };
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: 'Confirmar encerramento' }));
    await waitFor(() => expect(fechou).toBe(true));
  });

  it('NOTA_PENDENTE do servidor aparece como erro, com a mensagem do envelope', async () => {
    servidor(gradeNotas(), {
      'POST /turmas/t1/fechamento': erroApi(422, 'NOTA_PENDENTE', 'Há 1 aluno sem nota, ausência ou dispensa.'),
    });
    const u = userEvent.setup();
    renderizarApp(URL);
    await u.click(await screen.findByRole('button', { name: 'Confirmar encerramento' }));
    expect(await screen.findByText('Há 1 aluno sem nota, ausência ou dispensa.')).toBeInTheDocument();
  });
});
