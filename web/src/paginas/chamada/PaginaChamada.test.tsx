import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { Marcacao } from '../../api/tipos';
import {
  ALUNOS_CHAMADA,
  MATEMATICA,
  PORTUGUES,
  aula,
  diaDaChamada,
  servidorDeChamada,
  turma7A,
} from '../../testes/dadosChamada';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';
import { TOQUE_LONGO_MS } from './ChamadaDaAula';

const URL_4B = '/chamada?turma=t1&data=2026-03-16';
const CAMINHO_PUT = '/turmas/t1/chamada/2026-03-16';

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

function cartao(nome: RegExp) {
  return screen.getByRole('button', { name: nome });
}

/** Regente do 4ºB com as marcações iniciais; devolve o servidor falso e o "banco". */
function regente4B(iniciais: Marcacao[] = [], extrasPut: Record<string, unknown> = {}) {
  const banco = [...iniciais];
  const s = servidorFalso({
    'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    'GET /turmas/t1/chamada/2026-03-16': {
      corpo: diaDaChamada({ aulas: [aula({ marcacoes: [...iniciais] })] }),
    },
    [`PUT ${CAMINHO_PUT}`]: (req) => servidorDeChamada(banco)(req.corpo),
    ...extrasPut,
  });
  return { s, banco };
}

describe('/chamada — turma com regente', () => {
  it('mostra os cartões com letra e alvo de botão; rodapé com totais', async () => {
    regente4B([{ alunoId: 'a2', estado: 'F', justificativa: null }]);
    renderizarApp(URL_4B);

    expect(await screen.findByRole('heading', { name: 'segunda-feira, 16/03/2026' })).toBeVisible();
    expect(screen.queryByText(/aula/i, { selector: 'h2' })).not.toBeInTheDocument();
    const bruno = cartao(/^2, Bruno Lima: Falta \(F\)$/);
    expect(within(bruno).getByText('F')).toBeInTheDocument();
    expect(cartao(/^1, Alice Prado: Sem lançamento$/)).toBeInTheDocument();

    const rodape = screen.getByRole('group', { name: 'Totais da chamada' });
    expect(within(rodape).getByText('Faltas').nextSibling).toHaveTextContent('1');
    expect(within(rodape).getByText('Sem marcação').nextSibling).toHaveTextContent('2');
    expect(within(rodape).getByText('Total').nextSibling).toHaveTextContent('3');
  });

  it('toque alterna (sem → P; P → F; F → P) e envia só as alteradas num único PUT agrupado', async () => {
    const { s } = regente4B([
      { alunoId: 'a2', estado: 'F', justificativa: null },
      { alunoId: 'a3', estado: 'P', justificativa: null },
    ]);
    const u = userEvent.setup();
    renderizarApp(URL_4B);

    await u.click(await screen.findByRole('button', { name: /^1, Alice Prado/ }));
    await u.click(cartao(/^2, Bruno Lima/));
    await u.click(cartao(/^3, Carla Dias/));
    // Otimista: a tela muda na hora. Alice estava sem marcação: o primeiro toque
    // confirma presença (D-101), nunca falta direto.
    expect(cartao(/^1, Alice Prado: Presente \(P\)$/)).toBeInTheDocument();
    expect(cartao(/^2, Bruno Lima: Presente \(P\)$/)).toBeInTheDocument();
    expect(cartao(/^3, Carla Dias: Falta \(F\)$/)).toBeInTheDocument();
    expect(screen.getByText('Salvando…')).toBeInTheDocument();

    expect(await screen.findByText('Salvo')).toBeInTheDocument();
    const puts = s.de('PUT', CAMINHO_PUT);
    expect(puts).toHaveLength(1);
    expect(puts[0]?.busca.get('aula')).toBe('1');
    expect(puts[0]?.cabecalhos['X-CSRF-Token']).toBe('tok-csrf');
    expect(puts[0]?.corpo).toEqual({
      marcacoes: [
        { alunoId: 'a1', estado: 'P' },
        { alunoId: 'a2', estado: 'P' },
        { alunoId: 'a3', estado: 'F' },
      ],
    });
    // Os totais exibidos são os da resposta.
    const rodape = screen.getByRole('group', { name: 'Totais da chamada' });
    expect(within(rodape).getByText('Faltas').nextSibling).toHaveTextContent('1');
    expect(within(rodape).getByText('Presentes').nextSibling).toHaveTextContent('2');
    expect(screen.getByText('Chamada completa')).toBeInTheDocument();
  });

  it('Todos presentes marca só quem está sem marcação, num único envio', async () => {
    const { s } = regente4B([{ alunoId: 'a2', estado: 'F', justificativa: null }]);
    const u = userEvent.setup();
    renderizarApp(URL_4B);

    await u.click(await screen.findByRole('button', { name: 'Todos presentes' }));
    expect(cartao(/^1, Alice Prado: Presente \(P\)$/)).toBeInTheDocument();
    expect(cartao(/^2, Bruno Lima: Falta \(F\)$/)).toBeInTheDocument();
    expect(cartao(/^3, Carla Dias: Presente \(P\)$/)).toBeInTheDocument();
    await screen.findByText('Salvo');
    expect(s.de('PUT', CAMINHO_PUT)).toHaveLength(1);
    expect(s.de('PUT', CAMINHO_PUT)[0]?.corpo).toEqual({
      marcacoes: [
        { alunoId: 'a1', estado: 'P' },
        { alunoId: 'a3', estado: 'P' },
      ],
    });
    expect(
      screen.getByRole('button', {
        name: /Desfazer a última marcação: Todos presentes \(2 alunos\)/,
      }),
    ).toBeInTheDocument();
  });

  it('Justificar (teclado): motivo obrigatório e envio de FJ com a justificativa', async () => {
    const { s } = regente4B([{ alunoId: 'a2', estado: 'F', justificativa: null }]);
    const u = userEvent.setup();
    renderizarApp(URL_4B);

    const botao = await screen.findByRole('button', { name: 'Justificar a falta de Bruno Lima' });
    await u.click(botao);
    const motivo = screen.getByLabelText('Motivo (obrigatório)');
    expect(motivo).toHaveFocus();
    await u.click(screen.getByRole('button', { name: 'Salvar justificativa' }));
    expect(motivo).toHaveAccessibleDescription(/Informe o motivo da falta/);
    expect(motivo).toHaveAccessibleDescription(/Não registre informações de saúde/);
    expect(motivo).not.toHaveAccessibleDescription(/médic|atestado/i);
    expect(motivo).toHaveFocus();
    expect(s.de('PUT', CAMINHO_PUT)).toHaveLength(0);

    await u.type(motivo, 'Declaração apresentada pela família');
    await u.click(screen.getByRole('button', { name: 'Salvar justificativa' }));
    expect(cartao(/^2, Bruno Lima: Falta justificada \(FJ\)$/)).toBeInTheDocument();
    expect(screen.getByText('Motivo: Declaração apresentada pela família')).toBeInTheDocument();
    // O foco volta ao botão que abriu.
    expect(
      screen.getByRole('button', { name: 'Justificar: alterar o motivo da falta de Bruno Lima' }),
    ).toHaveFocus();
    await screen.findByText('Salvo');
    expect(s.de('PUT', CAMINHO_PUT)[0]?.corpo).toEqual({
      marcacoes: [
        { alunoId: 'a2', estado: 'FJ', justificativa: 'Declaração apresentada pela família' },
      ],
    });

    // Tocar num FJ volta para P.
    await u.click(cartao(/^2, Bruno Lima/));
    expect(cartao(/^2, Bruno Lima: Presente \(P\)$/)).toBeInTheDocument();
  });

  it('toque longo abre a justificativa sem alternar o estado', async () => {
    regente4B();
    renderizarApp(URL_4B);
    const alice = await screen.findByRole('button', { name: /^1, Alice Prado/ });

    vi.useFakeTimers();
    fireEvent.pointerDown(alice, { button: 0, pointerType: 'touch' });
    act(() => {
      vi.advanceTimersByTime(TOQUE_LONGO_MS);
    });
    fireEvent.pointerUp(alice);
    fireEvent.click(alice);
    vi.useRealTimers();

    expect(
      screen.getByRole('form', { name: 'Falta justificada de Alice Prado' }),
    ).toBeInTheDocument();
    expect(cartao(/^1, Alice Prado: Sem lançamento$/)).toBeInTheDocument();
  });

  it('Desfazer reverte a última marcação', async () => {
    const { s } = regente4B([{ alunoId: 'a1', estado: 'P', justificativa: null }]);
    const u = userEvent.setup();
    renderizarApp(URL_4B);

    await u.click(await screen.findByRole('button', { name: /^1, Alice Prado/ }));
    await screen.findByText('Salvo');
    await u.click(
      screen.getByRole('button', { name: 'Desfazer a última marcação: Alice Prado — Falta' }),
    );
    expect(cartao(/^1, Alice Prado: Presente \(P\)$/)).toBeInTheDocument();
    await waitFor(() => expect(s.de('PUT', CAMINHO_PUT)).toHaveLength(2));
    expect(s.de('PUT', CAMINHO_PUT)[1]?.corpo).toEqual({
      marcacoes: [{ alunoId: 'a1', estado: 'P' }],
    });
  });

  it('erro 422 desfaz a célula e mostra a mensagem do servidor', async () => {
    regente4B([], {
      [`PUT ${CAMINHO_PUT}`]: erroApi(
        422,
        'ALUNO_FORA_DA_CHAMADA',
        'Bruno Lima já tinha saído da turma nesta data.',
      ),
    });
    const u = userEvent.setup();
    renderizarApp(URL_4B);

    await u.click(await screen.findByRole('button', { name: /^2, Bruno Lima/ }));
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Bruno Lima já tinha saído da turma nesta data.',
    );
    expect(cartao(/^2, Bruno Lima: Sem lançamento$/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Recarregar a chamada' })).toBeInTheDocument();
  });

  it('sem rede: mantém a marcação como não salva e tenta de novo pelo botão', async () => {
    let falhar = true;
    const banco: Marcacao[] = [];
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/chamada/2026-03-16': { corpo: diaDaChamada() },
      [`PUT ${CAMINHO_PUT}`]: (req) => {
        if (falhar) throw new TypeError('Failed to fetch');
        return servidorDeChamada(banco)(req.corpo);
      },
    });
    const u = userEvent.setup();
    renderizarApp(URL_4B);

    await u.click(await screen.findByRole('button', { name: /^1, Alice Prado/ }));
    const tentar = await screen.findByRole('button', { name: 'Não salvo — tentar de novo' });
    expect(cartao(/^1, Alice Prado: Presente \(P\)$/)).toBeInTheDocument();
    expect(screen.getByText('Não salvo')).toBeInTheDocument();

    falhar = false;
    await u.click(tentar);
    expect(await screen.findByText('Salvo')).toBeInTheDocument();
    expect(s.de('PUT', CAMINHO_PUT)).toHaveLength(2);
    expect(screen.queryByText('Não salvo')).not.toBeInTheDocument();
  });

  it('setas movem o foco entre os cartões; espaço alterna', async () => {
    regente4B();
    const u = userEvent.setup();
    renderizarApp(URL_4B);
    const alice = await screen.findByRole('button', { name: /^1, Alice Prado/ });
    alice.focus();
    await u.keyboard('{ArrowDown}');
    expect(cartao(/^2, Bruno Lima/)).toHaveFocus();
    await u.keyboard('{End}');
    expect(cartao(/^3, Carla Dias/)).toHaveFocus();
    await u.keyboard(' ');
    expect(cartao(/^3, Carla Dias: Presente \(P\)$/)).toHaveFocus();
    await u.keyboard('{Home}');
    expect(alice).toHaveFocus();
  });

  it('dia não letivo: explica o motivo e oferece o calendário a quem gere a turma', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
      'GET /turmas/t1/chamada/2026-02-16': {
        corpo: diaDaChamada({
          data: '2026-02-16',
          diaLetivo: { cadastrado: true, letivo: false, motivoNaoLetivo: 'Carnaval' },
          aulas: [],
        }),
      },
    });
    renderizarApp('/chamada?turma=t1&data=2026-02-16');
    expect(
      await screen.findByText('segunda-feira, 16/02/2026 não é dia letivo: Carnaval.'),
    ).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Abrir o calendário da turma' })).toHaveAttribute(
      'href',
      '/calendario?turma=t1',
    );
    expect(screen.queryByRole('button', { name: 'Todos presentes' })).not.toBeInTheDocument();
  });

  it('data fora do calendário, para quem não gere: sem atalho', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turmaResumo(false)]),
      'GET /turmas/t1/chamada/2026-03-14': {
        corpo: diaDaChamada({
          data: '2026-03-14',
          diaLetivo: { cadastrado: false, letivo: false, motivoNaoLetivo: null },
          aulas: [],
        }),
      },
    });
    renderizarApp('/chamada?turma=t1&data=2026-03-14');
    expect(
      await screen.findByText('sábado, 14/03/2026 não está no calendário da turma.'),
    ).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /calendário/ })).not.toBeInTheDocument();
  });

  it('sem permissão de lançar: cartões em leitura, sem botões', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turmaResumo(false)]),
      'GET /turmas/t1/chamada/2026-03-16': {
        corpo: diaDaChamada({
          aulas: [
            aula({
              lancar: false,
              marcacoes: [{ alunoId: 'a2', estado: 'F', justificativa: null }],
            }),
          ],
        }),
      },
    });
    renderizarApp(URL_4B);
    expect(
      await screen.findByText(/Somente consulta: quem lança esta chamada é Danielle Regente/),
    ).toBeInTheDocument();
    const lista = screen.getByRole('list', { name: 'Alunos da chamada' });
    expect(within(lista).queryAllByRole('button')).toHaveLength(0);
    expect(within(lista).getByLabelText(/Falta \(F\)$/)).toBeInTheDocument();
    expect(within(lista).getByText('F')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Todos presentes' })).not.toBeInTheDocument();
  });

  it('FJ com justificativa nula (quem não lança): mostra só "FJ · Falta justificada"', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turmaResumo(false)]),
      'GET /turmas/t1/chamada/2026-03-16': {
        corpo: diaDaChamada({
          aulas: [
            aula({
              lancar: false,
              marcacoes: [{ alunoId: 'a3', estado: 'FJ', justificativa: null }],
            }),
          ],
        }),
      },
    });
    renderizarApp(URL_4B);
    const lista = await screen.findByRole('list', { name: 'Alunos da chamada' });
    const carla = within(lista).getAllByRole('listitem')[2] as HTMLElement;
    expect(within(carla).getByText('FJ')).toBeInTheDocument();
    expect(within(carla).getByLabelText(/Falta justificada \(FJ\)$/)).toBeInTheDocument();
    expect(within(carla).queryByText(/Motivo/)).not.toBeInTheDocument();
  });

  it('Todos presentes sem ninguém em branco não envia lote vazio', async () => {
    const { s } = regente4B(
      ALUNOS_CHAMADA.map((a) => ({ alunoId: a.id, estado: 'P' as const, justificativa: null })),
    );
    const u = userEvent.setup();
    renderizarApp(URL_4B);
    const botao = await screen.findByRole('button', { name: 'Todos presentes' });
    expect(botao).toHaveAttribute('aria-disabled', 'true');
    await u.click(botao);
    await new Promise((ok) => setTimeout(ok, 500));
    expect(s.de('PUT', CAMINHO_PUT)).toHaveLength(0);
  });

  it('data futura fica bloqueada, sem consultar o servidor', async () => {
    const s = servidorFalso({ 'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]) });
    renderizarApp('/chamada?turma=t1&data=2099-01-05');
    expect(await screen.findByText(/05\/01\/2099 ainda não chegou/)).toBeInTheDocument();
    expect(s.recebidas.filter((r) => r.caminho.includes('/chamada/'))).toHaveLength(0);
  });
});

describe('/chamada — turma por disciplina', () => {
  const LAURA = { id: 'u-laura', nome: 'Laura Mendes' };
  const dia7A = diaDaChamada({
    aulas: [
      aula({
        ordem: 1,
        disciplina: PORTUGUES,
        professor: { id: 'u-x', nome: 'Paulo Reis' },
        lancar: false,
      }),
      aula({ ordem: 2, disciplina: MATEMATICA, professor: LAURA, lancar: true }),
      aula({ ordem: 3, disciplina: MATEMATICA, professor: LAURA, lancar: true }),
    ],
  });

  it('pré-seleciona a aula do professor, troca de aula e grava com ?aula=N', async () => {
    const banco: Marcacao[] = [];
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /turmas/t7/chamada/2026-03-16': { corpo: dia7A },
      'PUT /turmas/t7/chamada/2026-03-16': (req) =>
        servidorDeChamada(banco, { ordem: Number(req.busca.get('aula')), disciplina: MATEMATICA })(
          req.corpo,
        ),
    });
    const u = userEvent.setup();
    renderizarApp('/chamada?turma=t7&data=2026-03-16');

    const grupo = await screen.findByRole('group', { name: 'Aula do dia' });
    const segunda = within(grupo).getByRole('radio', {
      name: /2ª aula · Matemática · Laura Mendes/,
    });
    expect(segunda).toBeChecked();
    expect(within(grupo).getByText(/somente consulta/)).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: '2ª aula · Matemática' })).toBeInTheDocument();

    await u.click(within(grupo).getByRole('radio', { name: /3ª aula/ }));
    expect(screen.getByRole('heading', { name: '3ª aula · Matemática' })).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: /^1, Alice Prado/ }));
    await screen.findByText('Salvo');
    expect(s.de('PUT', '/turmas/t7/chamada/2026-03-16')[0]?.busca.get('aula')).toBe('3');

    // A aula de outro professor fica em leitura.
    await u.click(within(grupo).getByRole('radio', { name: /1ª aula/ }));
    expect(screen.getByText(/quem lança esta chamada é Paulo Reis/)).toBeInTheDocument();
    expect(
      ALUNOS_CHAMADA.every((a) => !screen.queryByRole('button', { name: new RegExp(a.nome) })),
    ).toBe(true);
  });

  it('sem grade horária vigente: orienta e leva à grade horária', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao, [turma7A([MATEMATICA], { gerir: true })]),
      'GET /turmas/t7/chamada/2026-03-16': { corpo: diaDaChamada({ aulas: [] }) },
    });
    renderizarApp('/chamada?turma=t7&data=2026-03-16');
    expect(await screen.findByRole('link', { name: 'Cadastrar a grade horária' })).toHaveAttribute(
      'href',
      '/grade-horaria?turma=t7',
    );
  });
});
