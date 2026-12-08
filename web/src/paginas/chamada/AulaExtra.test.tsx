import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { Marcacao } from '../../api/tipos';
import {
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

const LAURA = { id: 'u-laura', nome: 'Laura Mendes' };
const CAMINHO_DIA = '/turmas/t7/chamada/2026-03-16';
const URL_7A = '/chamada?turma=t7&data=2026-03-16';

function escola(permitirAulaExtra: boolean) {
  return {
    corpo: {
      id: 'e1',
      nome: 'Escola',
      cnpj: '',
      endereco: '',
      mediaMinima: 6,
      frequenciaMinima: 75,
      casasDecimaisNota: 1,
      criterioDenominador: 'cadastrados',
      criterioMediaAnual: 'nota_exata',
      permitirAulaExtra,
    },
  };
}

const AULAS_GRADE = [
  aula({
    ordem: 1,
    disciplina: PORTUGUES,
    professor: { id: 'u-x', nome: 'Paulo Reis' },
    lancar: false,
  }),
  aula({ ordem: 2, disciplina: MATEMATICA, professor: LAURA, lancar: true }),
];
const EXTRA = aula({
  ordem: 3,
  disciplina: MATEMATICA,
  professor: LAURA,
  lancar: true,
  extra: true,
});

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

/** Espera a página assentar (GET /escola respondido) antes de afirmar uma ausência. */
async function assentar() {
  expect(await screen.findByRole('heading', { level: 2 })).toBeInTheDocument();
  await new Promise((ok) => setTimeout(ok, 20));
}

describe('/chamada — aula extra (D-25)', () => {
  it('cria a aula extra da disciplina do professor, que fica selecionada e marcada como extra', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: AULAS_GRADE }) },
      [`POST ${CAMINHO_DIA}/aulas-extras`]: { status: 201, corpo: EXTRA },
    });
    const u = userEvent.setup();
    renderizarApp(URL_7A);

    await u.click(await screen.findByRole('button', { name: 'Aula extra' }));
    // Uma só disciplina: já vem escolhida e recebe o foco.
    const mat = screen.getByRole('radio', { name: 'Matemática' });
    expect(mat).toBeChecked();
    expect(mat).toHaveFocus();
    await u.click(screen.getByRole('button', { name: 'Criar aula extra' }));

    const titulo = await screen.findByRole('heading', { name: '3ª aula extra · Matemática' });
    await waitFor(() => expect(titulo).toHaveFocus());
    const posts = s.de('POST', `${CAMINHO_DIA}/aulas-extras`);
    expect(posts).toHaveLength(1);
    expect(posts[0]?.corpo).toEqual({ disciplinaId: 'd-mat' });
    expect(posts[0]?.cabecalhos['X-CSRF-Token']).toBe('tok-csrf');

    const grupo = screen.getByRole('group', { name: 'Aula do dia' });
    expect(within(grupo).getByRole('radio', { name: /3ª aula extra · Matemática/ })).toBeChecked();
    expect(within(grupo).getByText(/Aula extra, fora da grade horária/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Excluir aula extra' })).toBeInTheDocument();

    // A aula da grade não tem a marca nem o botão de excluir.
    await u.click(within(grupo).getByRole('radio', { name: /2ª aula · Matemática/ }));
    expect(screen.getByRole('heading', { name: '2ª aula · Matemática' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Excluir aula extra' })).not.toBeInTheDocument();
  });

  it('com várias disciplinas, pede a escolha; Esc cancela e devolve o foco ao botão', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A([MATEMATICA, PORTUGUES])]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: AULAS_GRADE }) },
      [`POST ${CAMINHO_DIA}/aulas-extras`]: { status: 201, corpo: EXTRA },
    });
    const u = userEvent.setup();
    renderizarApp(URL_7A);

    await u.click(await screen.findByRole('button', { name: 'Aula extra' }));
    expect(screen.getByRole('radio', { name: 'Matemática' })).not.toBeChecked();
    expect(screen.getByRole('radio', { name: 'Língua Portuguesa' })).not.toBeChecked();
    await u.click(screen.getByRole('button', { name: 'Criar aula extra' }));
    expect(screen.getByText('Escolha a disciplina da aula extra.')).toBeInTheDocument();
    expect(screen.getByRole('radio', { name: 'Matemática' })).toHaveFocus();
    expect(s.de('POST', `${CAMINHO_DIA}/aulas-extras`)).toHaveLength(0);

    await u.keyboard('{Escape}');
    expect(screen.getByRole('button', { name: 'Aula extra' })).toHaveFocus();
  });

  it('Cancelar fecha a escolha e devolve o foco ao botão', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: AULAS_GRADE }) },
    });
    const u = userEvent.setup();
    renderizarApp(URL_7A);
    await u.click(await screen.findByRole('button', { name: 'Aula extra' }));
    await u.click(screen.getByRole('button', { name: 'Cancelar' }));
    expect(screen.queryByRole('radio', { name: 'Matemática' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Aula extra' })).toHaveFocus();
  });

  it.each([
    ['LIMITE_DE_AULAS', /já tem 12 aulas/],
    ['AULA_EXTRA_DESATIVADA', /não permite aula extra/],
  ])('criar: 422 %s sem mensagem do servidor mostra o texto de reserva', async (codigo, texto) => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: AULAS_GRADE }) },
      [`POST ${CAMINHO_DIA}/aulas-extras`]: erroApi(422, codigo, ''),
    });
    const u = userEvent.setup();
    renderizarApp(URL_7A);
    await u.click(await screen.findByRole('button', { name: 'Aula extra' }));
    await u.click(screen.getByRole('button', { name: 'Criar aula extra' }));
    const alerta = await screen.findByRole('alert');
    expect(alerta).toHaveTextContent(texto);
    await waitFor(() => expect(alerta).toHaveFocus());
  });

  it('criar: a mensagem do servidor tem precedência', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: AULAS_GRADE }) },
      [`POST ${CAMINHO_DIA}/aulas-extras`]: erroApi(
        422,
        'LIMITE_DE_AULAS',
        'O dia 16/03/2026 já tem 12 aulas.',
      ),
    });
    const u = userEvent.setup();
    renderizarApp(URL_7A);
    await u.click(await screen.findByRole('button', { name: 'Aula extra' }));
    await u.click(screen.getByRole('button', { name: 'Criar aula extra' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('O dia 16/03/2026 já tem 12 aulas.');
  });

  it('exclui a aula extra vazia com confirmação (foco em Cancelar) e volta à aula da grade', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: [...AULAS_GRADE, EXTRA] }) },
      [`DELETE ${CAMINHO_DIA}/aulas/3`]: { status: 204 },
    });
    const u = userEvent.setup();
    renderizarApp(`${URL_7A}&aula=3`);

    expect(
      await screen.findByRole('heading', { name: '3ª aula extra · Matemática' }),
    ).toBeVisible();
    await u.click(screen.getByRole('button', { name: 'Excluir aula extra' }));
    expect(screen.getByRole('button', { name: 'Cancelar' })).toHaveFocus();
    expect(screen.getByText(/Excluir a 3ª aula extra · Matemática\?/)).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Excluir' }));

    const titulo = await screen.findByRole('heading', { name: '2ª aula · Matemática' });
    await waitFor(() => expect(titulo).toHaveFocus());
    expect(s.de('DELETE', `${CAMINHO_DIA}/aulas/3`)).toHaveLength(1);
    expect(s.de('DELETE', `${CAMINHO_DIA}/aulas/3`)[0]?.cabecalhos['X-CSRF-Token']).toBe(
      'tok-csrf',
    );
    expect(screen.queryByRole('radio', { name: /aula extra/ })).not.toBeInTheDocument();
  });

  it.each([
    ['AULA_COM_REGISTRO', /já tem chamada ou conteúdo registrado/],
    ['AULA_DA_GRADE', /faz parte da grade horária/],
  ])('excluir: 422 %s mantém a aula e explica o motivo', async (codigo, texto) => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: [...AULAS_GRADE, EXTRA] }) },
      [`DELETE ${CAMINHO_DIA}/aulas/3`]: erroApi(422, codigo, ''),
    });
    const u = userEvent.setup();
    renderizarApp(`${URL_7A}&aula=3`);
    await u.click(await screen.findByRole('button', { name: 'Excluir aula extra' }));
    await u.click(screen.getByRole('button', { name: 'Excluir' }));
    expect(await screen.findByRole('alert')).toHaveTextContent(texto);
    expect(screen.getByRole('heading', { name: '3ª aula extra · Matemática' })).toBeInTheDocument();
  });

  it('a aula extra com marcação deixa de oferecer a exclusão', async () => {
    const banco: Marcacao[] = [];
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: [...AULAS_GRADE, EXTRA] }) },
      [`PUT ${CAMINHO_DIA}`]: (req) =>
        servidorDeChamada(banco, { ordem: 3, disciplina: MATEMATICA, extra: true })(req.corpo),
    });
    const u = userEvent.setup();
    renderizarApp(`${URL_7A}&aula=3`);
    expect(await screen.findByRole('button', { name: 'Excluir aula extra' })).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: /^1, Alice Prado/ }));
    expect(screen.queryByRole('button', { name: 'Excluir aula extra' })).not.toBeInTheDocument();
    await screen.findByText('Salvo');
    expect(screen.queryByRole('button', { name: 'Excluir aula extra' })).not.toBeInTheDocument();
  });

  it('a aula extra com conteúdo não oferece a exclusão', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: {
        corpo: diaDaChamada({
          aulas: [
            ...AULAS_GRADE,
            {
              ...EXTRA,
              conteudo: {
                titulo: 'Frações',
                texto: 'Frações',
                disciplinas: [],
                registradoPor: LAURA,
                atualizadoEm: null,
                objetivoIds: [],
                aplicado: false,
              },
            },
          ],
        }),
      },
    });
    renderizarApp(`${URL_7A}&aula=3`);
    expect(
      await screen.findByRole('heading', { name: '3ª aula extra · Matemática' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Excluir aula extra' })).not.toBeInTheDocument();
  });

  it('administração escolhe entre todas as disciplinas da turma, mesmo sem aulas na grade', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin, [turma7A([MATEMATICA, PORTUGUES], { gerir: true })]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: [] }) },
    });
    const u = userEvent.setup();
    renderizarApp(URL_7A);
    await u.click(await screen.findByRole('button', { name: 'Aula extra' }));
    expect(screen.getByRole('radio', { name: 'Matemática' })).toBeInTheDocument();
    expect(screen.getByRole('radio', { name: 'Língua Portuguesa' })).toBeInTheDocument();
  });

  it('parâmetro desligado: sem o botão Aula extra', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /escola': escola(false),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: AULAS_GRADE }) },
    });
    renderizarApp(URL_7A);
    await assentar();
    expect(screen.queryByRole('button', { name: 'Aula extra' })).not.toBeInTheDocument();
  });

  it('coordenação (não lança): sem o botão Aula extra', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao, [turma7A([MATEMATICA], { gerir: true })]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: { corpo: diaDaChamada({ aulas: AULAS_GRADE }) },
    });
    renderizarApp(URL_7A);
    await assentar();
    expect(screen.queryByRole('button', { name: 'Aula extra' })).not.toBeInTheDocument();
  });

  it('dia não letivo: sem o botão Aula extra e sem consultar o parâmetro', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /escola': escola(true),
      [`GET ${CAMINHO_DIA}`]: {
        corpo: diaDaChamada({
          aulas: [],
          diaLetivo: { cadastrado: true, letivo: false, motivoNaoLetivo: 'Feriado' },
        }),
      },
    });
    renderizarApp(URL_7A);
    expect(await screen.findByText(/não é dia letivo: Feriado/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Aula extra' })).not.toBeInTheDocument();
    expect(s.de('GET', '/escola')).toHaveLength(0);
  });

  it('turma com regente: não consulta o parâmetro nem mostra o botão', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /escola': escola(true),
      'GET /turmas/t1/chamada/2026-03-16': { corpo: diaDaChamada() },
    });
    renderizarApp('/chamada?turma=t1&data=2026-03-16');
    await assentar();
    expect(screen.queryByRole('button', { name: 'Aula extra' })).not.toBeInTheDocument();
    expect(s.de('GET', '/escola')).toHaveLength(0);
  });
});
