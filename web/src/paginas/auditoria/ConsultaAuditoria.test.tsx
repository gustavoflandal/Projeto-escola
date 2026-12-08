import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { configuracao, registro } from '../../testes/dadosAuditoria';
import {
  USUARIOS,
  erroApi,
  eu,
  paginado,
  renderizarApp,
  servidorFalso,
  turmaResumo,
  type Requisicao,
} from '../../testes/servidorFalso';

function pagina(itens: ReturnType<typeof registro>[], req: Requisicao, total = itens.length) {
  return {
    corpo: {
      itens,
      total,
      pagina: Number(req.busca.get('pagina') ?? 1),
      tamanhoPagina: Number(req.busca.get('tamanhoPagina') ?? 25),
    },
  };
}

const TURMA_ESCOLA = { id: 't1', nome: '4ºB', turno: 'manha', ativa: true };

const USUARIOS_LISTA = {
  corpo: {
    itens: [
      {
        id: 'u-dani',
        nome: 'Danielle Regente',
        email: 'dani@escola.br',
        perfil: 'professor',
        ativo: true,
        trocarSenha: false,
        ultimoAcesso: null,
      },
    ],
    total: 1,
    pagina: 1,
    tamanhoPagina: 100,
  },
};

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

function base(extra: Record<string, never> | Record<string, unknown> = {}) {
  return {
    'GET /eu': eu(USUARIOS.coordenacao, [turmaResumo(false)]),
    'GET /auditoria/configuracao': { corpo: configuracao() },
    'GET /usuarios': USUARIOS_LISTA,
    'GET /turmas': (req: Requisicao) => paginado([TURMA_ESCOLA], req.busca),
    'GET /turmas/t1/alunos': {
      corpo: [
        {
          id: 'a1',
          numero: 1,
          nome: 'Beatriz Souza',
          dataNascimento: '2016-01-01',
          ativo: true,
          dataSaida: null,
          observacoes: null,
        },
      ],
    },
    ...extra,
  };
}

describe('/auditoria: consulta', () => {
  it('lista os registros com a ação em texto, o usuário e a selagem', async () => {
    servidorFalso(
      base({
        'GET /auditoria': (req: Requisicao) =>
          pagina(
            [
              registro(),
              registro({
                id: 'r2',
                acao: 'acesso',
                selagem: { selado: false, cadeia: 'acesso', sequencia: null },
              }),
            ],
            req,
          ),
      }),
    );
    renderizarApp('/auditoria');

    expect(await screen.findByRole('cell', { name: 'Alteração' })).toBeInTheDocument();
    expect(screen.getByRole('cell', { name: 'Acesso' })).toBeInTheDocument();
    expect(screen.getAllByRole('cell', { name: 'Danielle Regente' })).toHaveLength(2);
    expect(screen.getByText('Selado nº 18.234')).toBeInTheDocument();
    expect(screen.getByText('Aguardando selagem')).toBeInTheDocument();
    expect(
      screen.getAllByRole('columnheader').every((c) => c.getAttribute('scope') === 'col'),
    ).toBe(true);
    expect(screen.getByText(/cookie do navegador/)).toBeInTheDocument();
    expect(screen.getAllByRole('link', { name: /Ver o registro de/ })).toHaveLength(2);
  });

  it('os filtros vão para a URL e para os parâmetros da API', async () => {
    const { de } = servidorFalso(
      base({ 'GET /auditoria': (req: Requisicao) => pagina([registro()], req) }),
    );
    const u = userEvent.setup();
    renderizarApp('/auditoria');
    await screen.findByRole('cell', { name: 'Alteração' });

    await u.type(screen.getByLabelText('De'), '2026-11-01');
    await u.type(screen.getByLabelText('Até'), '2026-11-13');
    await u.selectOptions(screen.getByLabelText('Usuário'), 'u-dani');
    await u.selectOptions(screen.getByLabelText('Tela'), 'chamada.dia');
    await u.selectOptions(screen.getByLabelText('Ação'), 'alteracao');
    await u.type(screen.getByLabelText('Tipo de objeto'), 'chamada');
    await u.selectOptions(screen.getByLabelText('Turma (para escolher o aluno)'), 't1');
    await u.selectOptions(
      await screen
        .findByRole('option', { name: 'Beatriz Souza' })
        .then((o) => o.parentElement as HTMLSelectElement),
      'a1',
    );
    await u.click(screen.getByRole('button', { name: 'Filtrar' }));

    await waitFor(() => {
      const ultima = de('GET', '/auditoria').at(-1);
      expect(Object.fromEntries(ultima?.busca ?? [])).toMatchObject({
        de: '2026-11-01',
        ate: '2026-11-13',
        usuarioId: 'u-dani',
        tela: 'chamada.dia',
        acao: 'alteracao',
        entidade: 'chamada',
        alunoId: 'a1',
        tamanhoPagina: '25',
      });
    });
  });

  it('a administração escolhe turma e aluno mesmo com sessão sem turmas (escola toda)', async () => {
    const { de } = servidorFalso(
      base({
        'GET /eu': eu(USUARIOS.admin, []),
        'GET /auditoria': (req: Requisicao) => pagina([registro()], req),
      }),
    );
    const u = userEvent.setup();
    renderizarApp('/auditoria');
    await screen.findByRole('cell', { name: 'Alteração' });
    await u.selectOptions(
      await screen
        .findByRole('option', { name: '4ºB' })
        .then((o) => o.parentElement as HTMLSelectElement),
      't1',
    );
    const aluno = await screen.findByRole('option', { name: 'Beatriz Souza' });
    await u.selectOptions(aluno.parentElement as HTMLSelectElement, 'a1');
    await u.click(screen.getByRole('button', { name: 'Filtrar' }));
    await waitFor(() => expect(de('GET', '/auditoria').at(-1)?.busca.get('alunoId')).toBe('a1'));
    expect(de('GET', '/turmas').length).toBeGreaterThan(0);
  });

  it('tipo de objeto inválido é recusado no campo, sem chamar a API', async () => {
    const { de } = servidorFalso(
      base({ 'GET /auditoria': (req: Requisicao) => pagina([registro()], req) }),
    );
    const u = userEvent.setup();
    renderizarApp('/auditoria');
    await screen.findByRole('cell', { name: 'Alteração' });
    const antes = de('GET', '/auditoria').length;
    await u.type(screen.getByLabelText('Tipo de objeto'), 'Chamada 1');
    await u.click(screen.getByRole('button', { name: 'Filtrar' }));
    expect(screen.getByText('Use apenas letras minúsculas e sublinhado.')).toBeInTheDocument();
    expect(de('GET', '/auditoria')).toHaveLength(antes);
  });

  it('lê os filtros e a página da URL e pagina', async () => {
    const todos = Array.from({ length: 30 }, (_, i) => registro({ id: `r${i}` }));
    const { de } = servidorFalso(
      base({
        'GET /auditoria': (req: Requisicao) => {
          const p = Number(req.busca.get('pagina') ?? 1);
          return pagina(todos.slice((p - 1) * 25, p * 25), req, 30);
        },
      }),
    );
    const u = userEvent.setup();
    renderizarApp('/auditoria?acao=alteracao&de=2026-11-01');
    await screen.findByText(/Página 1 de 2/);
    expect(de('GET', '/auditoria')[0]?.busca.get('acao')).toBe('alteracao');
    expect(screen.getByLabelText('De')).toHaveValue('2026-11-01');

    await u.click(screen.getByRole('button', { name: 'Próxima' }));
    await screen.findByText(/Página 2 de 2/);
    const ultima = de('GET', '/auditoria').at(-1);
    expect(ultima?.busca.get('pagina')).toBe('2');
    expect(ultima?.busca.get('acao')).toBe('alteracao');
  });

  it('vazio mostra a mensagem e "Limpar filtros"', async () => {
    servidorFalso(base({ 'GET /auditoria': (req: Requisicao) => pagina([], req) }));
    renderizarApp('/auditoria?acao=exclusao');
    expect(
      await screen.findByText('Nenhum registro neste período com estes filtros.'),
    ).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Limpar filtros' })).toBeInTheDocument();
  });

  it('erro mostra a mensagem da API e "Tentar de novo"', async () => {
    servidorFalso(
      base({ 'GET /auditoria': erroApi(500, 'ERRO_INTERNO', 'Falha ao consultar a trilha.') }),
    );
    renderizarApp('/auditoria');
    expect(await screen.findByText('Falha ao consultar a trilha.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeInTheDocument();
  });

  it('intervalo inválido (400) vai para junto do campo de data', async () => {
    servidorFalso(
      base({
        'GET /auditoria': erroApi(400, 'INTERVALO_INVALIDO', 'A data final vem antes da inicial.'),
      }),
    );
    renderizarApp('/auditoria?de=2026-11-10&ate=2026-11-01');
    const campo = await screen.findByLabelText('Até');
    await waitFor(() =>
      expect(campo).toHaveAccessibleDescription(/A data final vem antes da inicial/),
    );
  });

  it('exporta com os filtros atuais, depois do aviso, e baixa o arquivo', async () => {
    const criar = vi.fn(() => 'blob:x');
    URL.createObjectURL = criar;
    URL.revokeObjectURL = vi.fn();
    const clique = vi
      .spyOn(HTMLAnchorElement.prototype, 'click')
      .mockImplementation(() => undefined);
    const { de } = servidorFalso(
      base({
        'GET /auditoria': (req: Requisicao) => pagina([registro()], req),
        'GET /auditoria/exportacao': () => ({ corpo: 'a;b' }),
      }),
    );
    const u = userEvent.setup();
    renderizarApp('/auditoria?acao=alteracao');
    await screen.findByRole('cell', { name: 'Alteração' });
    await u.click(screen.getByRole('button', { name: 'Exportar planilha (CSV)' }));
    expect(screen.getByText(/referências a alunos e fica registrada/)).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Exportar' }));
    await screen.findByText(/O download começou/);
    expect(criar).toHaveBeenCalled();
    expect(clique).toHaveBeenCalled();
    clique.mockRestore();
    const req = de('GET', '/auditoria/exportacao')[0];
    expect(req?.busca.get('acao')).toBe('alteracao');
    expect(req?.busca.has('pagina')).toBe(false);
  });

  it('422 na exportação mostra a mensagem da API', async () => {
    servidorFalso(
      base({
        'GET /auditoria': (req: Requisicao) => pagina([registro()], req),
        'GET /auditoria/exportacao': erroApi(
          422,
          'EXPORTACAO_GRANDE',
          'Há registros demais. Reduza o período.',
        ),
      }),
    );
    const u = userEvent.setup();
    renderizarApp('/auditoria');
    await screen.findByRole('cell', { name: 'Alteração' });
    await u.click(screen.getByRole('button', { name: 'Exportar planilha (CSV)' }));
    await u.click(screen.getByRole('button', { name: 'Exportar' }));
    expect(await screen.findByText('Há registros demais. Reduza o período.')).toBeInTheDocument();
  });

  it('professor vê "Página não encontrada" e não chama a API', async () => {
    const { de } = servidorFalso({ 'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]) });
    renderizarApp('/auditoria');
    expect(
      await screen.findByRole('heading', { name: 'Página não encontrada' }),
    ).toBeInTheDocument();
    expect(de('GET', '/auditoria')).toHaveLength(0);
    expect(screen.queryByRole('link', { name: 'Auditoria' })).not.toBeInTheDocument();
  });

  it('o menu "Auditoria" aparece para a coordenação', async () => {
    servidorFalso(base({ 'GET /auditoria': (req: Requisicao) => pagina([], req) }));
    renderizarApp('/auditoria');
    await screen.findByText('Nenhum registro neste período com estes filtros.');
    expect(screen.getAllByRole('link', { name: 'Auditoria' }).length).toBeGreaterThan(0);
  });
});
