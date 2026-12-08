import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
  type Requisicao,
} from '../../testes/servidorFalso';
import { hojeIso } from '../../util/formato';

const ALUNOS = [
  {
    id: 'a1',
    numero: 1,
    nome: 'Arthur Lima',
    dataNascimento: '2016-05-10',
    ativo: true,
    dataSaida: null,
    observacoes: null,
  },
  {
    id: 'a2',
    numero: 2,
    nome: 'Beatriz Souza',
    dataNascimento: '2016-08-21',
    ativo: true,
    dataSaida: null,
    observacoes: null,
  },
];

const INATIVO = {
  id: 'a9',
  numero: 9,
  nome: 'Caio Mendes',
  dataNascimento: '2016-01-02',
  ativo: false,
  dataSaida: '2026-04-30',
  observacoes: null,
};

const RESPONSAVEIS_COMPLETOS = [
  {
    id: 'r1',
    nome: 'Rosa Lima',
    parentesco: 'Mãe',
    telefone: '(11) 99999-0000',
    email: 'rosa@exemplo.br',
    principal: true,
  },
];

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('/alunos', () => {
  it('sem turma no contexto, explica o que fazer', async () => {
    servidorFalso({ 'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]) });
    renderizarApp('/alunos');
    expect(await screen.findByText(/Escolha uma turma no seletor de contexto/)).toBeInTheDocument();
  });

  it('sem nenhuma turma vinculada, orienta a falar com a coordenação', async () => {
    servidorFalso({ 'GET /eu': eu(USUARIOS.regente, []) });
    renderizarApp('/alunos');
    expect(await screen.findByText(/ainda não tem turma vinculada/)).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Alunos' })).not.toBeInTheDocument();
  });

  it('regente: lista, inclui com sucesso e mostra 409 no campo número', async () => {
    let tentativas = 0;
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
      'GET /turmas/t1/alunos': { corpo: ALUNOS },
      'POST /turmas/t1/alunos': (req: Requisicao) => {
        tentativas += 1;
        if (tentativas === 1) {
          return erroApi(
            409,
            'ALUNO_NUMERO_DUPLICADO',
            'Já existe aluno com o número 2 nesta turma.',
            {
              numero: 'Número já utilizado',
            },
          );
        }
        return {
          status: 201,
          corpo: {
            id: 'a3',
            ativo: true,
            dataSaida: null,
            observacoes: null,
            numero: 3,
            ...(req.corpo as object),
          },
        };
      },
    });
    const u = userEvent.setup();
    renderizarApp('/alunos?turma=t1');

    expect(await screen.findByRole('heading', { name: 'Alunos — 4ºB' })).toBeInTheDocument();
    expect(await screen.findByRole('rowheader', { name: 'Arthur Lima' })).toBeInTheDocument();
    expect(screen.getByText('10/05/2016')).toBeInTheDocument();

    await u.click(screen.getByRole('button', { name: 'Incluir aluno' }));
    expect(screen.getByLabelText('Nome completo')).toHaveFocus();
    expect(screen.getByLabelText('Observações')).toHaveAccessibleDescription(
      /Não anote dados de saúde, diagnósticos nem comportamento/,
    );
    await u.type(screen.getByLabelText('Nome completo'), 'Davi Rocha');
    const nascimento = screen.getByLabelText('Data de nascimento');
    await u.type(nascimento, '2016-11-03');
    await u.type(screen.getByLabelText('Número na chamada'), '2');
    await u.click(screen.getByRole('button', { name: 'Incluir aluno' }));

    const numero = screen.getByLabelText('Número na chamada');
    await waitFor(() => expect(numero).toHaveFocus());
    expect(numero).toHaveAttribute('aria-invalid', 'true');
    expect(numero).toHaveAccessibleDescription(/Número já utilizado/);

    await u.clear(numero);
    await u.click(screen.getByRole('button', { name: 'Incluir aluno' }));
    expect(await screen.findByText('Davi Rocha incluído(a) com o número 3.')).toBeInTheDocument();
    // Sem número: o servidor dá o próximo livre.
    expect(s.de('POST', '/turmas/t1/alunos')[1]?.corpo).toEqual({
      nome: 'Davi Rocha',
      dataNascimento: '2016-11-03',
    });
  });

  it('desativa com data de saída (padrão hoje) e renumera com confirmação', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
      'GET /turmas/t1/alunos': { corpo: ALUNOS },
      'DELETE /alunos/a2': { status: 204 },
      'POST /turmas/t1/alunos/renumerar': { corpo: ALUNOS },
    });
    const u = userEvent.setup();
    renderizarApp('/alunos?turma=t1');

    await u.click(await screen.findByRole('button', { name: 'Desativar Beatriz Souza' }));
    expect(screen.getByRole('button', { name: 'Cancelar' })).toHaveFocus();
    expect(screen.getByLabelText('Data de saída')).toHaveValue(hojeIso());
    await u.click(screen.getByRole('button', { name: 'Desativar' }));
    expect(await screen.findByText(/Beatriz Souza desativado\(a\)/)).toBeInTheDocument();
    expect(s.de('DELETE', '/alunos/a2')[0]?.busca.get('dataSaida')).toBe(hojeIso());

    await u.click(screen.getByRole('button', { name: 'Renumerar em ordem alfabética' }));
    expect(screen.getByText(/Renumerar os 2 alunos ativos de 1 a 2/)).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Renumerar' }));
    expect(await screen.findByText('Alunos renumerados em ordem alfabética.')).toBeInTheDocument();
    expect(s.de('POST', '/turmas/t1/alunos/renumerar')).toHaveLength(1);
  });

  it('inativos ficam ocultos até pedir para mostrar', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/alunos': (req: Requisicao) => ({
        corpo: req.busca.get('incluirInativos') === 'true' ? [...ALUNOS, INATIVO] : ALUNOS,
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/alunos?turma=t1');
    await screen.findByRole('rowheader', { name: 'Arthur Lima' });
    expect(screen.queryByText('Caio Mendes')).not.toBeInTheDocument();
    await u.click(screen.getByLabelText('Mostrar alunos que saíram da turma'));
    expect(await screen.findByText('Saiu em 30/04/2026')).toBeInTheDocument();
    expect(s.de('GET', '/turmas/t1/alunos').at(-1)?.busca.get('incluirInativos')).toBe('true');
  });

  it('professor sem regência: só leitura, sem telefone nem e-mail dos responsáveis', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turmaResumo(false)]),
      'GET /turmas/t1/alunos': { corpo: ALUNOS },
      'GET /alunos/a1/responsaveis': {
        corpo: [{ ...RESPONSAVEIS_COMPLETOS[0], telefone: null, email: null }],
      },
    });
    const u = userEvent.setup();
    renderizarApp('/alunos?turma=t1');
    await screen.findByRole('rowheader', { name: 'Arthur Lima' });
    expect(screen.queryByRole('button', { name: 'Incluir aluno' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Renumerar/ })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Editar/ })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Desativar/ })).not.toBeInTheDocument();

    await u.click(screen.getByRole('button', { name: 'Responsáveis: Arthur Lima' }));
    const painel = await screen.findByRole('region', { name: 'Responsáveis de Arthur Lima' });
    expect(await within(painel).findByRole('rowheader', { name: 'Rosa Lima' })).toBeInTheDocument();
    expect(
      within(painel).queryByRole('columnheader', { name: 'Telefone' }),
    ).not.toBeInTheDocument();
    expect(within(painel).queryByRole('columnheader', { name: 'E-mail' })).not.toBeInTheDocument();
    expect(
      within(painel).queryByRole('button', { name: 'Incluir responsável' }),
    ).not.toBeInTheDocument();
  });

  it('regente: vê contatos e inclui responsável principal', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
      'GET /turmas/t1/alunos': { corpo: ALUNOS },
      'GET /alunos/a1/responsaveis': { corpo: RESPONSAVEIS_COMPLETOS },
      'POST /alunos/a1/responsaveis': (req: Requisicao) => ({
        status: 201,
        corpo: { id: 'r2', telefone: null, email: null, ...(req.corpo as object) },
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/alunos?turma=t1');
    await u.click(await screen.findByRole('button', { name: 'Responsáveis: Arthur Lima' }));
    const painel = await screen.findByRole('region', { name: 'Responsáveis de Arthur Lima' });
    expect(await within(painel).findByText('(11) 99999-0000')).toBeInTheDocument();
    expect(within(painel).getByText('rosa@exemplo.br')).toBeInTheDocument();

    await u.click(within(painel).getByRole('button', { name: 'Incluir responsável' }));
    await u.type(within(painel).getByLabelText('Nome'), 'Paulo Lima');
    await u.type(within(painel).getByLabelText('Parentesco'), 'Pai');
    await u.click(within(painel).getByLabelText('Responsável principal'));
    await u.click(within(painel).getByRole('button', { name: 'Salvar responsável' }));
    expect(await within(painel).findByText('Responsável Paulo Lima salvo(a).')).toBeInTheDocument();
    expect(s.de('POST', '/alunos/a1/responsaveis')[0]?.corpo).toEqual({
      nome: 'Paulo Lima',
      parentesco: 'Pai',
      principal: true,
    });
  });

  describe('devolução de foco (WCAG 2.4.3)', () => {
    it('Cancelar a edição devolve o foco ao botão Editar do aluno', async () => {
      servidorFalso({
        'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
        'GET /turmas/t1/alunos': { corpo: ALUNOS },
      });
      const u = userEvent.setup();
      renderizarApp('/alunos?turma=t1');
      const editar = await screen.findByRole('button', { name: 'Editar Beatriz Souza' });
      await u.click(editar);
      expect(screen.getByLabelText('Nome completo')).toHaveFocus();
      await u.click(screen.getByRole('button', { name: 'Cancelar' }));
      expect(screen.queryByLabelText('Nome completo')).not.toBeInTheDocument();
      expect(screen.getByRole('button', { name: 'Editar Beatriz Souza' })).toHaveFocus();
    });

    it('depois de incluir com sucesso, o foco volta ao botão Incluir aluno (recriado)', async () => {
      servidorFalso({
        'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
        'GET /turmas/t1/alunos': { corpo: ALUNOS },
        'POST /turmas/t1/alunos': (req: Requisicao) => ({
          status: 201,
          corpo: {
            id: 'a3',
            numero: 3,
            ativo: true,
            dataSaida: null,
            observacoes: null,
            ...(req.corpo as object),
          },
        }),
      });
      const u = userEvent.setup();
      renderizarApp('/alunos?turma=t1');
      await u.click(await screen.findByRole('button', { name: 'Incluir aluno' }));
      await u.type(screen.getByLabelText('Nome completo'), 'Davi Rocha');
      await u.type(screen.getByLabelText('Data de nascimento'), '2016-11-03');
      // Com o formulário aberto, o único "Incluir aluno" é o de envio (o de cima some).
      await u.click(screen.getByRole('button', { name: 'Incluir aluno' }));
      expect(await screen.findByText('Davi Rocha incluído(a) com o número 3.')).toBeInTheDocument();
      expect(screen.getByRole('button', { name: 'Incluir aluno' })).toHaveFocus();
    });

    it('painel de responsáveis: abre com foco no título, mostra "(aberto)" e Fechar devolve o foco', async () => {
      servidorFalso({
        'GET /eu': eu(USUARIOS.regente, [turmaResumo(true, undefined, { gerir: true })]),
        'GET /turmas/t1/alunos': { corpo: ALUNOS },
        'GET /alunos/a1/responsaveis': { corpo: RESPONSAVEIS_COMPLETOS },
      });
      const u = userEvent.setup();
      renderizarApp('/alunos?turma=t1');
      await u.click(await screen.findByRole('button', { name: 'Responsáveis: Arthur Lima' }));

      expect(screen.getByRole('heading', { name: 'Responsáveis de Arthur Lima' })).toHaveFocus();
      const aberto = screen.getByRole('button', { name: 'Responsáveis (aberto): Arthur Lima' });
      expect(aberto).toHaveAttribute('aria-pressed', 'true');
      expect(aberto.closest('tr')).toHaveClass('tabela__linha--selecionada');

      const painel = screen.getByRole('region', { name: 'Responsáveis de Arthur Lima' });
      await within(painel).findByRole('rowheader', { name: 'Rosa Lima' });

      // Formulário do painel: Cancelar volta para "Incluir responsável".
      await u.click(within(painel).getByRole('button', { name: 'Incluir responsável' }));
      expect(within(painel).getByLabelText('Nome')).toHaveFocus();
      await u.click(within(painel).getByRole('button', { name: 'Cancelar' }));
      expect(within(painel).getByRole('button', { name: 'Incluir responsável' })).toHaveFocus();

      // Editar e Cancelar volta para o Editar do responsável.
      await u.click(within(painel).getByRole('button', { name: 'Editar Rosa Lima' }));
      await u.click(within(painel).getByRole('button', { name: 'Cancelar' }));
      expect(within(painel).getByRole('button', { name: 'Editar Rosa Lima' })).toHaveFocus();

      await u.click(within(painel).getByRole('button', { name: 'Fechar' }));
      expect(
        screen.queryByRole('region', { name: 'Responsáveis de Arthur Lima' }),
      ).not.toBeInTheDocument();
      const fechado = screen.getByRole('button', { name: 'Responsáveis: Arthur Lima' });
      expect(fechado).toHaveFocus();
      expect(fechado).toHaveAttribute('aria-pressed', 'false');
    });
  });
});

describe('/alunos — gerir (ADR-0014) e paginação na tela (ADR-0013)', () => {
  it('coordenação numa turma por disciplina vê as ações de escrita quando gerir é verdadeiro', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao, [
        turmaResumo(false, undefined, { organizacao: 'por_disciplina', gerir: true }),
      ]),
      'GET /turmas/t1/alunos': { corpo: ALUNOS },
    });
    renderizarApp('/alunos?turma=t1');
    await screen.findByRole('rowheader', { name: 'Arthur Lima' });
    expect(screen.getByRole('button', { name: 'Incluir aluno' })).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: 'Renumerar em ordem alfabética' }),
    ).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Editar Arthur Lima' })).toBeInTheDocument();
  });

  it('coordenação numa turma com regente (gerir falso) fica só em leitura', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao, [turmaResumo(false)]),
      'GET /turmas/t1/alunos': { corpo: ALUNOS },
    });
    renderizarApp('/alunos?turma=t1');
    await screen.findByRole('rowheader', { name: 'Arthur Lima' });
    expect(screen.queryByRole('button', { name: 'Incluir aluno' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Editar/ })).not.toBeInTheDocument();
  });

  it('acima de 25 alunos, pagina na tela com a página na URL e foco na legenda', async () => {
    const trinta = Array.from({ length: 30 }, (_, i) => ({
      ...ALUNOS[0],
      id: `a${i + 1}`,
      numero: i + 1,
      nome: `Aluno ${String(i + 1).padStart(2, '0')}`,
    }));
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/alunos': { corpo: trinta },
    });
    const u = userEvent.setup();
    renderizarApp('/alunos?turma=t1');

    const tabela = await screen.findByRole('table', { name: 'Alunos da turma 4ºB: 1 a 25 de 30' });
    expect(within(tabela).getAllByRole('rowheader')).toHaveLength(25);
    const nav = screen.getByRole('navigation', { name: 'Paginação de alunos' });
    expect(nav).toHaveTextContent('Página 1 de 2');

    await u.click(within(nav).getByRole('button', { name: 'Próxima' }));
    const pagina2 = screen.getByRole('table', { name: 'Alunos da turma 4ºB: 26 a 30 de 30' });
    expect(
      within(pagina2)
        .getAllByRole('rowheader')
        .map((c) => c.textContent),
    ).toEqual(['Aluno 26', 'Aluno 27', 'Aluno 28', 'Aluno 29', 'Aluno 30']);
    expect(screen.getByText('Mostrando 26 a 30 de 30 alunos.')).toHaveFocus();
    expect(screen.getByText('Página 2 de 2')).toBeInTheDocument();
  });

  it('com 25 alunos ou menos, não há paginação', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/alunos': { corpo: ALUNOS },
    });
    renderizarApp('/alunos?turma=t1');
    await screen.findByRole('rowheader', { name: 'Arthur Lima' });
    expect(
      screen.queryByRole('navigation', { name: 'Paginação de alunos' }),
    ).not.toBeInTheDocument();
  });
});
