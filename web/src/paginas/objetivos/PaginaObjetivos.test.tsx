import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import {
  PENDENCIAS_COM_NAV,
  PENDENCIAS_SEM_NAV,
  gradeObjetivos,
} from '../../testes/dadosM3';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const URL_OBJETIVOS =
  '/objetivos?turma=t1&periodo=1&disciplina=d-mat';

const TURMA_POR_DISCIPLINA = turmaResumo(false, [{ id: 'd-mat', nome: 'Matemática' }], {
  organizacao: 'por_disciplina',
  gerir: false,
});

const CONTEUDOS = [
  {
    data: '2026-02-10',
    ordem: 1,
    disciplina: { id: 'd-mat', nome: 'Matemática' },
    titulo: 'Equações de 1º grau',
    texto: 'Equações de 1º grau',
    disciplinas: [],
    registradoPor: null,
    atualizadoEm: null,
    objetivoIds: ['obj-1', 'obj-2', 'obj-3'],
    aplicado: false,
  },
  {
    data: '2026-02-11',
    ordem: 2,
    disciplina: { id: 'd-mat', nome: 'Matemática' },
    titulo: 'Funções do 1º grau',
    texto: 'Funções do 1º grau',
    disciplinas: [],
    registradoPor: null,
    atualizadoEm: null,
    objetivoIds: [],
    aplicado: false,
  },
];

function anos2026() {
  return {
    corpo: [
      {
        id: 'al-2026',
        ano: 2026,
        periodos: [
          { id: 'b-1', numero: 1, inicio: '2026-02-01', fim: '2026-04-30', diasPrevistos: 50 },
          { id: 'b-2', numero: 2, inicio: '2026-05-01', fim: '2026-07-31', diasPrevistos: 50 },
        ],
      },
    ],
  };
}

function rotasBase() {
  return {
    'GET /eu': eu(USUARIOS.especialista, [TURMA_POR_DISCIPLINA]),
    'GET /anos-letivos': anos2026(),
    'GET /turmas/t1/objetivos': { corpo: gradeObjetivos() },
    'GET /turmas/t1/conteudos': { corpo: CONTEUDOS },
  };
}

async function selecionarConteudo(u: ReturnType<typeof userEvent.setup>, indice = 0) {
  const select = await screen.findByLabelText('Conteúdo');
  const c = CONTEUDOS[indice]!;
  const valor = `${c.data}:${c.ordem}`;
  await u.selectOptions(select, valor);
}

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe('/objetivos — lista de objetivos', () => {
  it('exibe objetivos do conteúdo selecionado', async () => {
    const u = userEvent.setup();
    servidorFalso(rotasBase());
    renderizarApp(URL_OBJETIVOS);

    await selecionarConteudo(u, 0);

    expect(await screen.findByText('Resolver equações de 1º grau')).toBeInTheDocument();
    expect(screen.getByText('MAT-01')).toBeInTheDocument();
    expect(screen.getByText('Identificar funções do 1º grau')).toBeInTheDocument();
    expect(screen.getByText('Objetivo inativo')).toBeInTheDocument();
    expect(screen.getByText('Objetivos do conteúdo')).toBeInTheDocument();
  });

  it('conteúdo sem objetivos mostra mensagem vazia', async () => {
    const u = userEvent.setup();
    servidorFalso(rotasBase());
    renderizarApp(URL_OBJETIVOS);

    await selecionarConteudo(u, 1);

    expect(await screen.findByText(/nenhum objetivo vinculado/i)).toBeInTheDocument();
  });

  it('mostra aviso quando sem disciplina selecionada', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [TURMA_POR_DISCIPLINA]),
    });
    renderizarApp('/objetivos?turma=t1&periodo=1');

    expect(
      await screen.findByText(/selecione uma disciplina/i),
    ).toBeInTheDocument();
  });

  it('sem conteúdo selecionado mostra orientação', async () => {
    servidorFalso(rotasBase());
    renderizarApp(URL_OBJETIVOS);

    expect(await screen.findByText(/selecione um conteúdo acima/i)).toBeInTheDocument();
    expect(screen.queryByText('Objetivos do conteúdo')).not.toBeInTheDocument();
  });
});

describe('/objetivos — edição inline', () => {
  const objSemAvaliacao = {
    id: 'obj-1',
    descricao: 'Resolver equações de 1º grau',
    referencia: 'MAT-01',
    ordem: 1,
    ativo: true,
    totalAvaliacoes: { atingidos: 0, naoAtingidos: 0, naoAvaliados: 0 },
    taxaExito: 0,
    criadoPor: { id: 'u-1', nome: 'Laura Silva' },
    criadoEm: '2026-03-01T10:00:00-03:00',
  };

  function rotasEdicao() {
    return {
      ...rotasBase(),
      'GET /turmas/t1/objetivos': {
        corpo: gradeObjetivos({
          objetivos: [objSemAvaliacao, ...gradeObjetivos().objetivos.slice(1)],
        }),
      },
    };
  }

  it('clique em Editar abre campo inline com a descrição atual', async () => {
    const u = userEvent.setup();
    servidorFalso({
      ...rotasEdicao(),
      'PATCH /objetivos/obj-1': { corpo: { ...objSemAvaliacao, descricao: 'Novo texto' } },
    });
    renderizarApp(URL_OBJETIVOS);

    await selecionarConteudo(u, 0);
    await screen.findByText('Resolver equações de 1º grau');
    const botaoEditar = screen.getByRole('button', { name: /editar:.*resolver/i });
    await u.click(botaoEditar);

    const textarea = document.getElementById('desc-obj-1') as HTMLTextAreaElement;
    expect(textarea).toBeInTheDocument();
    expect(textarea.value).toBe('Resolver equações de 1º grau');
  });

  it('Enter salva a edição e fecha o campo', async () => {
    const u = userEvent.setup();
    const s = servidorFalso({
      ...rotasEdicao(),
      'PATCH /objetivos/obj-1': {
        corpo: { ...objSemAvaliacao, descricao: 'Texto editado' },
      },
    });
    renderizarApp(URL_OBJETIVOS);

    await selecionarConteudo(u, 0);
    await screen.findByText('Resolver equações de 1º grau');
    await u.click(screen.getByRole('button', { name: /editar:.*resolver/i }));

    const textarea = document.getElementById('desc-obj-1') as HTMLTextAreaElement;
    await u.clear(textarea);
    await u.type(textarea, 'Texto editado');
    await u.keyboard('{Enter}');

    await waitFor(() => {
      expect(s.de('PATCH', '/objetivos/obj-1')).toHaveLength(1);
    });
  });

  it('Escape cancela a edição sem chamar a API', async () => {
    const u = userEvent.setup();
    const s = servidorFalso(rotasEdicao());
    renderizarApp(URL_OBJETIVOS);

    await selecionarConteudo(u, 0);
    await screen.findByText('Resolver equações de 1º grau');
    await u.click(screen.getByRole('button', { name: /editar:.*resolver/i }));

    const textarea = document.getElementById('desc-obj-1') as HTMLTextAreaElement;
    await u.type(textarea, ' modificado');
    await u.keyboard('{Escape}');

    expect(document.getElementById('desc-obj-1')).not.toBeInTheDocument();
    expect(s.de('PATCH', '/objetivos/obj-1')).toHaveLength(0);
  });
});

describe('/objetivos — conteúdos e inclusão de objetivo', () => {
  it('lista os conteúdos do bimestre no seletor', async () => {
    servidorFalso(rotasBase());
    renderizarApp(URL_OBJETIVOS);

    const select = await screen.findByLabelText('Conteúdo');
    expect(select).toBeInTheDocument();
    const opcoes = select.querySelectorAll('option');
    expect(opcoes.length).toBe(3); // vazio + 2 conteúdos
  });

  it('Incluir objetivo abre o cadastro e envia o objetivo vinculado ao conteúdo', async () => {
    const u = userEvent.setup();
    const s = servidorFalso({
      ...rotasBase(),
      'POST /turmas/t1/objetivos': { status: 201, corpo: [] },
    });
    renderizarApp(URL_OBJETIVOS);

    await selecionarConteudo(u, 1);
    const botaoIncluir = await screen.findByRole('button', { name: /incluir objetivo/i });
    await u.click(botaoIncluir);

    await u.type(screen.getByLabelText('Descrição'), 'Reconhecer uma função');
    await u.type(screen.getByLabelText(/referência/i), 'MAT-09');
    await u.click(screen.getByRole('button', { name: /salvar objetivo/i }));

    await waitFor(() => {
      const req = s.de('POST', '/turmas/t1/objetivos');
      expect(req).toHaveLength(1);
      expect(req[0]?.corpo).toMatchObject({
        disciplinaId: 'd-mat',
        conteudo: { data: '2026-02-11', ordem: 2 },
        objetivos: [{ descricao: 'Reconhecer uma função', referencia: 'MAT-09' }],
      });
    });
  });

  it('bimestre fechado: não oferece painel de novo objetivo', async () => {
    const u = userEvent.setup();
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [TURMA_POR_DISCIPLINA]),
      'GET /anos-letivos': anos2026(),
      'GET /turmas/t1/objetivos': {
        corpo: gradeObjetivos({
          fechamento: { id: 'fech-1', situacao: 'fechado', fechadoEm: '2026-06-30T17:00:00-03:00' },
        }),
      },
      'GET /turmas/t1/conteudos': { corpo: CONTEUDOS },
    });
    renderizarApp(URL_OBJETIVOS);

    await selecionarConteudo(u, 0);
    await screen.findByText('Resolver equações de 1º grau');
    expect(screen.queryByRole('button', { name: /incluir objetivo/i })).not.toBeInTheDocument();
  });
});

describe('/objetivos — painel de fechamento', () => {
  it('botão Encerrar bimestre abre painel com pendências', async () => {
    const u = userEvent.setup();
    servidorFalso({
      ...rotasBase(),
      'GET /turmas/t1/fechamento': { corpo: PENDENCIAS_COM_NAV },
    });
    renderizarApp(URL_OBJETIVOS);

    await screen.findByLabelText('Conteúdo');
    await u.click(screen.getByRole('button', { name: /encerrar bimestre/i }));

    expect(await screen.findByText('Carla Melo')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /confirmar encerramento/i })).toBeDisabled();
  });

  it('botão Confirmar encerramento habilitado quando sem pendências', async () => {
    const u = userEvent.setup();
    servidorFalso({
      ...rotasBase(),
      'GET /turmas/t1/fechamento': { corpo: PENDENCIAS_SEM_NAV },
    });
    renderizarApp(URL_OBJETIVOS);

    await screen.findByLabelText('Conteúdo');
    await u.click(screen.getByRole('button', { name: /encerrar bimestre/i }));

    const botaoConfirmar = await screen.findByRole('button', {
      name: /confirmar encerramento/i,
    });
    expect(botaoConfirmar).not.toBeDisabled();
  });

  it('bimestre fechado: lista em leitura sem botões de edição', async () => {
    const u = userEvent.setup();
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [TURMA_POR_DISCIPLINA]),
      'GET /anos-letivos': anos2026(),
      'GET /turmas/t1/objetivos': {
        corpo: gradeObjetivos({
          fechamento: {
            id: 'fech-1',
            situacao: 'fechado',
            fechadoPor: { id: 'u-1', nome: 'Laura Silva' },
            fechadoEm: '2026-06-30T17:00:00-03:00',
          },
        }),
      },
      'GET /turmas/t1/conteudos': { corpo: CONTEUDOS },
    });
    renderizarApp(URL_OBJETIVOS);

    await selecionarConteudo(u, 0);
    await screen.findByText('Resolver equações de 1º grau');
    expect(screen.queryByRole('button', { name: /editar:/i })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /desativar:/i })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /incluir objetivo/i })).not.toBeInTheDocument();
    expect(screen.getByText(/bimestre encerrado/i)).toBeInTheDocument();
  });
});
