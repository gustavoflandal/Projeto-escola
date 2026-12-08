import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  paginado,
  servidorFalso,
  type Requisicao,
} from '../../testes/servidorFalso';

const ESCOLA = {
  id: 'e1',
  nome: 'Escola Municipal Alcance',
  cnpj: '12.345.678/0001-90',
  endereco: 'Rua das Flores, 10',
  permitirAulaExtra: false,
};

const DISCIPLINAS = [
  { id: 'd-lp', nome: 'Língua Portuguesa', areaConhecimento: 'Linguagens', ordem: 1, ativa: true },
  { id: 'd-mat', nome: 'Matemática', areaConhecimento: 'Matemática', ordem: 5, ativa: true },
];

const PROFESSORES = [
  {
    id: 'u-dani',
    nome: 'Danielle Regente',
    email: 'dani@escola.br',
    perfil: 'professor',
    ativo: true,
    trocarSenha: false,
    ultimoAcesso: '2026-10-20T08:15:00-03:00',
  },
  {
    id: 'u-edu',
    nome: 'Eduardo Especialista',
    email: 'edu@escola.br',
    perfil: 'professor',
    ativo: true,
    trocarSenha: true,
    ultimoAcesso: null,
  },
];

const ANO_2026 = {
  id: 'a26',
  ano: 2026,
  periodos: [1, 2, 3, 4].map((n) => ({
    id: `b${n}`,
    numero: n,
    inicio: `2026-0${n * 2}-01`,
    fim: `2026-0${n * 2}-28`,
    diasPrevistos: 50,
  })),
};

const TURMA = {
  id: 't1',
  nome: '4ºB',
  turno: 'manha',
  ativa: true,
  anoLetivo: { id: 'a26', ano: 2026 },
  regente: { id: 'u-dani', nome: 'Danielle Regente' },
  organizacao: 'unidocente',
  souRegente: false,
  gerir: true,
  disciplinas: [
    {
      vinculoId: 'v1',
      disciplinaId: 'd-mat',
      nome: 'Matemática',
      ordem: 5,
      professor: { id: 'u-dani', nome: 'Danielle Regente' },
      minha: false,
    },
  ],
};

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('/admin — acesso', () => {
  it('professor não vê a área nem o link de Administração', async () => {
    servidorFalso({ 'GET /eu': eu(USUARIOS.regente) });
    renderizarApp('/admin');
    expect(await screen.findByText(/Esta área é da coordenação/)).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Administração' })).not.toBeInTheDocument();
  });

  it('coordenação vê as abas em leitura, sem botões de escrita', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao),
      'GET /escola': { corpo: ESCOLA },
      'GET /disciplinas': { corpo: DISCIPLINAS },
      'GET /usuarios': (req: Requisicao) => paginado(PROFESSORES, req.busca),
    });
    const u = userEvent.setup();
    renderizarApp('/admin');

    expect(await screen.findByText('Escola Municipal Alcance')).toBeInTheDocument();
    expect(screen.getByText(/modo de leitura/)).toBeInTheDocument();
    // Os parâmetros de cálculo saíram da escola (M8): moram no perfil de avaliação do ano.
    expect(screen.queryByText('Média mínima para aprovação')).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Ir para Perfil de avaliação' })).toBeInTheDocument();
    expect(screen.getByRole('tab', { name: 'Perfil de avaliação' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Salvar' })).not.toBeInTheDocument();
    expect(screen.getByText('Aula extra fora da grade horária')).toBeInTheDocument();
    expect(screen.getByText('Não permitida')).toBeInTheDocument();
    expect(screen.getByText(/a coordenação ajusta a grade/)).toBeInTheDocument();
    expect(screen.queryByRole('checkbox')).not.toBeInTheDocument();

    await u.click(screen.getByRole('tab', { name: 'Disciplinas' }));
    expect(await screen.findByRole('rowheader', { name: 'Matemática' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Nova disciplina' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Editar/ })).not.toBeInTheDocument();

    await u.click(screen.getByRole('tab', { name: 'Usuários' }));
    expect(
      await screen.findByRole('rowheader', { name: 'Eduardo Especialista' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Novo usuário' })).not.toBeInTheDocument();
    expect(screen.getByText('Precisa trocar a senha')).toBeInTheDocument();
  });

  it('as abas respondem às setas do teclado', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao),
      'GET /escola': { corpo: ESCOLA },
      'GET /disciplinas': { corpo: DISCIPLINAS },
    });
    const u = userEvent.setup();
    renderizarApp('/admin');
    const escola = await screen.findByRole('tab', { name: 'Escola' });
    expect(escola).toHaveAttribute('aria-selected', 'true');
    escola.focus();
    await u.keyboard('{ArrowRight}');
    const disciplinas = screen.getByRole('tab', { name: 'Disciplinas' });
    expect(disciplinas).toHaveFocus();
    expect(disciplinas).toHaveAttribute('aria-selected', 'true');
  });
});

describe('/admin — Escola', () => {
  it('a escola não mostra os parâmetros de cálculo e o PUT não os envia (400 evitado)', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /escola': { corpo: ESCOLA },
      'PUT /escola': (req: Requisicao) => ({
        corpo: { id: 'e1', ...(req.corpo as object) },
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=escola');

    const nome = await screen.findByLabelText('Nome da escola');
    expect(screen.queryByLabelText('Média mínima para aprovação')).not.toBeInTheDocument();
    expect(screen.queryByLabelText('Frequência mínima (%)')).not.toBeInTheDocument();
    expect(screen.queryByLabelText('Casas decimais da nota')).not.toBeInTheDocument();
    expect(screen.queryByRole('radio', { name: /objetivos/ })).not.toBeInTheDocument();
    await u.clear(nome);
    await u.type(nome, 'Escola Nova');
    await u.click(screen.getByRole('button', { name: 'Salvar' }));

    expect(await screen.findByText('Dados da escola salvos.')).toBeInTheDocument();
    expect(s.de('PUT', '/escola')[0]?.corpo).toEqual({
      nome: 'Escola Nova',
      cnpj: '12.345.678/0001-90',
      endereco: 'Rua das Flores, 10',
      permitirAulaExtra: false,
    });
  });

  it('aula extra (D-25): a opção explica os dois comportamentos e vai no PUT inteiro', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /escola': { corpo: ESCOLA },
      'PUT /escola': (req: Requisicao) => ({
        corpo: { id: 'e1', ...(req.corpo as object) },
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=escola');

    const opcao = await screen.findByRole('checkbox', {
      name: 'Permitir aula extra fora da grade horária',
    });
    expect(opcao).not.toBeChecked();
    expect(opcao).toHaveAccessibleDescription(/Marcado: O professor pode criar/);
    expect(opcao).toHaveAccessibleDescription(/Desmarcado: A chamada mostra só as aulas da grade/);
    await u.click(opcao);
    await u.click(screen.getByRole('button', { name: 'Salvar' }));

    expect(await screen.findByText('Dados da escola salvos.')).toBeInTheDocument();
    // O PUT leva o objeto inteiro (sem o id), inclusive o campo novo.
    const esperado: Record<string, unknown> = { ...ESCOLA, permitirAulaExtra: true };
    delete esperado.id;
    expect(s.de('PUT', '/escola')[0]?.corpo).toEqual(esperado);
    expect(opcao).toBeChecked();
  });

  it('erro 400 do servidor aparece no campo e recebe o foco', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /escola': { corpo: ESCOLA },
      'PUT /escola': erroApi(400, 'CORPO_INVALIDO', 'Há campos inválidos.', {
        endereco: 'Use até 200 caracteres.',
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin');
    await u.click(await screen.findByRole('button', { name: 'Salvar' }));
    const endereco = await screen.findByLabelText('Endereço');
    await waitFor(() => expect(endereco).toHaveFocus());
    expect(endereco).toHaveAttribute('aria-invalid', 'true');
    expect(endereco).toHaveAccessibleDescription(/Use até 200 caracteres/);
  });
});

describe('/admin — Disciplinas', () => {
  it('lista, cria com sucesso e mostra 409 no campo nome', async () => {
    let tentativas = 0;
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /disciplinas': { corpo: DISCIPLINAS },
      'POST /disciplinas': (req: Requisicao) => {
        tentativas += 1;
        if (tentativas === 1) {
          return erroApi(409, 'DISCIPLINA_DUPLICADA', 'Já existe uma disciplina com este nome.');
        }
        return { status: 201, corpo: { id: 'd-mus', ativa: true, ...(req.corpo as object) } };
      },
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=disciplinas');

    expect(await screen.findByRole('rowheader', { name: 'Língua Portuguesa' })).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Nova disciplina' }));
    const nome = screen.getByLabelText('Nome');
    expect(nome).toHaveFocus();
    expect(screen.getByLabelText('Ordem no boletim')).toHaveValue('6');
    await u.type(nome, 'Matemática');
    await u.click(screen.getByRole('button', { name: 'Salvar disciplina' }));

    await waitFor(() => expect(nome).toHaveFocus());
    expect(nome).toHaveAttribute('aria-invalid', 'true');
    expect(nome).toHaveAccessibleDescription('Já existe uma disciplina com este nome.');

    await u.clear(nome);
    await u.type(nome, 'Música');
    await u.click(screen.getByRole('button', { name: 'Salvar disciplina' }));
    expect(await screen.findByText('Disciplina Música salva.')).toBeInTheDocument();
    expect(s.de('POST', '/disciplinas')[1]?.corpo).toEqual({
      nome: 'Música',
      areaConhecimento: '',
      ordem: 6,
    });
  });
});

describe('/admin — Usuários', () => {
  it('a senha temporária aparece uma única vez, com botão de copiar', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /usuarios': (req: Requisicao) => paginado(PROFESSORES, req.busca),
      'POST /usuarios': (req: Requisicao) => ({
        status: 201,
        corpo: {
          usuario: {
            id: 'u-bia',
            ativo: true,
            trocarSenha: true,
            ultimoAcesso: null,
            ...(req.corpo as object),
          },
          senhaTemporaria: 'Kx7-pQ2m-Wz9a',
        },
      }),
    });
    const u = userEvent.setup();
    // O user-event instala uma área de transferência falsa; observamos a dele.
    const escrever = vi.spyOn(navigator.clipboard, 'writeText');
    renderizarApp('/admin?aba=usuarios');

    await u.click(await screen.findByRole('button', { name: 'Novo usuário' }));
    await u.type(screen.getByLabelText('Nome'), 'Beatriz Souza');
    await u.type(screen.getByLabelText('E-mail'), 'bia@escola.br');
    await u.selectOptions(screen.getByLabelText('Perfil'), 'professor');
    await u.click(screen.getByRole('button', { name: 'Criar usuário' }));

    const titulo = await screen.findByRole('heading', {
      name: 'Senha temporária de Beatriz Souza',
    });
    expect(titulo).toHaveFocus();
    expect(screen.getByTestId('senha-temporaria')).toHaveTextContent('Kx7-pQ2m-Wz9a');
    expect(screen.getByText(/não será mostrada de novo/)).toBeInTheDocument();
    expect(s.de('POST', '/usuarios')[0]?.corpo).toEqual({
      nome: 'Beatriz Souza',
      email: 'bia@escola.br',
      perfil: 'professor',
    });

    await u.click(screen.getByRole('button', { name: 'Copiar senha' }));
    expect(escrever).toHaveBeenCalledWith('Kx7-pQ2m-Wz9a');
    expect(await screen.findByText('Senha copiada.')).toBeInTheDocument();

    await u.click(screen.getByRole('button', { name: 'Já anotei, fechar' }));
    expect(screen.queryByText('Kx7-pQ2m-Wz9a')).not.toBeInTheDocument();
    expect(screen.queryByTestId('senha-temporaria')).not.toBeInTheDocument();
    // O foco volta a quem abriu: o botão "Novo usuário" (recriado depois do fechamento).
    expect(screen.getByRole('button', { name: 'Novo usuário' })).toHaveFocus();
  });

  it('devolve o foco ao Cancelar e depois de salvar a edição', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /usuarios': (req: Requisicao) => paginado(PROFESSORES, req.busca),
      'PATCH /usuarios/u-edu': (req: Requisicao) => ({
        corpo: { ...PROFESSORES[1], ...(req.corpo as object) },
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=usuarios');

    await u.click(await screen.findByRole('button', { name: 'Novo usuário' }));
    expect(screen.getByLabelText('Nome')).toHaveFocus();
    await u.click(screen.getByRole('button', { name: 'Cancelar' }));
    expect(screen.getByRole('button', { name: 'Novo usuário' })).toHaveFocus();

    await u.click(screen.getByRole('button', { name: 'Editar Eduardo Especialista' }));
    await u.clear(screen.getByLabelText('Nome'));
    await u.type(screen.getByLabelText('Nome'), 'Eduardo Souza');
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    expect(await screen.findByText('Dados de Eduardo Souza salvos.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Editar Eduardo Especialista' })).toHaveFocus();
  });

  it('Esc na confirmação de nova senha cancela e devolve o foco', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /usuarios': (req: Requisicao) => paginado(PROFESSORES, req.busca),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=usuarios');
    await u.click(
      await screen.findByRole('button', {
        name: 'Gerar nova senha temporária para Eduardo Especialista',
      }),
    );
    expect(screen.getByRole('button', { name: 'Cancelar' })).toHaveFocus();
    await u.keyboard('{Escape}');
    expect(screen.queryByRole('button', { name: 'Gerar senha' })).not.toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: 'Gerar nova senha temporária para Eduardo Especialista' }),
    ).toHaveFocus();
  });

  it('e-mail em uso (409) aparece no campo de e-mail', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /usuarios': (req: Requisicao) => paginado(PROFESSORES, req.busca),
      'POST /usuarios': erroApi(409, 'EMAIL_EM_USO', 'Este e-mail já está em uso.', {
        email: 'Este e-mail já está em uso.',
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=usuarios');
    await u.click(await screen.findByRole('button', { name: 'Novo usuário' }));
    await u.type(screen.getByLabelText('Nome'), 'Outra Dani');
    await u.type(screen.getByLabelText('E-mail'), 'dani@escola.br');
    await u.selectOptions(screen.getByLabelText('Perfil'), 'professor');
    await u.click(screen.getByRole('button', { name: 'Criar usuário' }));
    const email = screen.getByLabelText('E-mail');
    await waitFor(() => expect(email).toHaveFocus());
    expect(email).toHaveAccessibleDescription('Este e-mail já está em uso.');
    expect(screen.queryByTestId('senha-temporaria')).not.toBeInTheDocument();
  });
});

describe('/admin — Anos letivos', () => {
  it('lista os bimestres e recusa ano duplicado no campo ano', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /anos-letivos': { corpo: [ANO_2026] },
      'POST /anos-letivos': erroApi(409, 'ANO_LETIVO_DUPLICADO', 'O ano letivo 2026 já existe.'),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=anos-letivos');
    const tabela = await screen.findByRole('table', { name: 'Ano letivo 2026' });
    expect(within(tabela).getAllByRole('row')).toHaveLength(5);

    await u.click(screen.getByRole('button', { name: 'Novo ano letivo' }));
    await u.type(screen.getByLabelText('Ano'), '2026');
    const datas: [string, string][] = [
      ['2026-02-02', '2026-04-17'],
      ['2026-04-20', '2026-07-03'],
      ['2026-07-20', '2026-09-30'],
      ['2026-10-01', '2026-12-18'],
    ];
    datas.forEach(([inicio, fim], i) => {
      fireEvent.change(screen.getByLabelText(`Início do ${i + 1}º bimestre`), {
        target: { value: inicio },
      });
      fireEvent.change(screen.getByLabelText(`Fim do ${i + 1}º bimestre`), {
        target: { value: fim },
      });
    });
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    const ano = screen.getByLabelText('Ano');
    await waitFor(() => expect(ano).toHaveFocus());
    expect(ano).toHaveAccessibleDescription('O ano letivo 2026 já existe.');
  });

  it('valida localmente bimestres fora de ordem', async () => {
    servidorFalso({ 'GET /eu': eu(USUARIOS.admin), 'GET /anos-letivos': { corpo: [] } });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=anos-letivos');
    await u.click(await screen.findByRole('button', { name: 'Novo ano letivo' }));
    await u.type(screen.getByLabelText('Ano'), '2027');
    fireEvent.change(screen.getByLabelText('Início do 1º bimestre'), {
      target: { value: '2027-02-01' },
    });
    fireEvent.change(screen.getByLabelText('Fim do 1º bimestre'), {
      target: { value: '2027-04-30' },
    });
    fireEvent.change(screen.getByLabelText('Início do 2º bimestre'), {
      target: { value: '2027-04-10' },
    });
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    const inicio2 = screen.getByLabelText('Início do 2º bimestre');
    expect(inicio2).toHaveFocus();
    expect(inicio2).toHaveAccessibleDescription(/começar depois do fim do anterior/);
  });
});

describe('/admin — Anos letivos: erros por bimestre do servidor', () => {
  it('mapeia bimestres.3.diasPrevistos para o campo do 3º bimestre', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /anos-letivos': { corpo: [ANO_2026] },
      'PUT /anos-letivos/a26': erroApi(422, 'PERIODOS_INVALIDOS', 'Há bimestres inválidos.', {
        'periodos.3.diasPrevistos': 'Os dias previstos não cabem no período do bimestre.',
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=anos-letivos');
    await u.click(await screen.findByRole('button', { name: 'Editar bimestres de 2026' }));
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    const dias3 = screen.getByLabelText('Dias previstos no 3º bimestre');
    await waitFor(() => expect(dias3).toHaveFocus());
    expect(dias3).toHaveAttribute('aria-invalid', 'true');
    expect(dias3).toHaveAccessibleDescription(
      'Os dias previstos não cabem no período do bimestre.',
    );
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();

    // Cancelar devolve o foco ao botão de edição do ano (recriado).
    await u.click(screen.getByRole('button', { name: 'Cancelar' }));
    expect(screen.getByRole('button', { name: 'Editar bimestres de 2026' })).toHaveFocus();
  });

  it('valida no cliente dias previstos de 0 a 200', async () => {
    servidorFalso({ 'GET /eu': eu(USUARIOS.admin), 'GET /anos-letivos': { corpo: [ANO_2026] } });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=anos-letivos');
    await u.click(await screen.findByRole('button', { name: 'Editar bimestres de 2026' }));
    const dias2 = screen.getByLabelText('Dias previstos no 2º bimestre');
    await u.clear(dias2);
    await u.type(dias2, '250');
    await u.click(screen.getByRole('button', { name: 'Salvar' }));
    expect(dias2).toHaveFocus();
    expect(dias2).toHaveAccessibleDescription(/de 0 a 200/);
  });
});

describe('/admin — Turmas', () => {
  it('cria turma com regente entre os professores ativos e edita os vínculos', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /anos-letivos': { corpo: [ANO_2026] },
      'GET /turmas': (req: Requisicao) => paginado([TURMA], req.busca),
      'GET /usuarios': (req: Requisicao) =>
        paginado(
          [...PROFESSORES, { ...PROFESSORES[0], id: 'u-x', nome: 'Inativo', ativo: false }],
          req.busca,
        ),
      'POST /turmas': erroApi(409, 'TURMA_DUPLICADA', 'Já existe a turma 4ºB em 2026.'),
      'GET /turmas/t1': { corpo: TURMA },
      'GET /disciplinas': { corpo: DISCIPLINAS },
      'PUT /turmas/t1/disciplinas': { corpo: TURMA },
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=turmas');

    expect(await screen.findByRole('rowheader', { name: '4ºB' })).toBeInTheDocument();
    expect(s.de('GET', '/turmas')[0]?.busca.get('anoLetivoId')).toBe('a26');

    await u.click(screen.getByRole('button', { name: 'Nova turma' }));
    await u.type(screen.getByLabelText('Nome da turma'), '4ºB');
    await u.selectOptions(screen.getByLabelText('Turno'), 'manha');
    const regente = screen.getByLabelText('Professor(a) regente');
    const nomes = Array.from((regente as HTMLSelectElement).options).map((o) => o.text);
    expect(nomes).toEqual(['Selecione', 'Danielle Regente', 'Eduardo Especialista']);
    await u.selectOptions(regente, 'u-dani');
    await u.click(screen.getByRole('button', { name: 'Criar turma' }));
    const nome = screen.getByLabelText('Nome da turma');
    await waitFor(() => expect(nome).toHaveFocus());
    expect(nome).toHaveAccessibleDescription('Já existe a turma 4ºB em 2026.');
    expect(s.de('POST', '/turmas')[0]?.corpo).toEqual({
      anoLetivoId: 'a26',
      nome: '4ºB',
      turno: 'manha',
      organizacao: 'unidocente',
      regenteId: 'u-dani',
    });
    await u.click(screen.getByRole('button', { name: 'Cancelar' }));

    await u.click(screen.getByRole('button', { name: 'Editar disciplinas da turma 4ºB' }));
    // O editor abre acima da tabela: o foco vai para o título dele, que o anuncia.
    expect(screen.getByRole('heading', { name: 'Disciplinas da turma 4ºB' })).toHaveFocus();
    const oferecerLp = await screen.findByLabelText('Oferecer Língua Portuguesa nesta turma');
    expect(oferecerLp).not.toBeChecked();
    expect(screen.getByLabelText('Oferecer Matemática nesta turma')).toBeChecked();
    await u.click(oferecerLp);
    // Língua Portuguesa fica "A definir"; Matemática segue com a regente.
    expect(screen.getByLabelText('Professor(a) de Língua Portuguesa')).toHaveDisplayValue(
      'A definir',
    );
    await u.click(screen.getByRole('button', { name: 'Salvar disciplinas' }));
    expect(await screen.findByText('Disciplinas da turma 4ºB salvas.')).toBeInTheDocument();
    expect(s.de('PUT', '/turmas/t1/disciplinas')[0]?.corpo).toEqual({
      vinculos: [
        { disciplinaId: 'd-lp', professorId: null },
        { disciplinaId: 'd-mat', professorId: 'u-dani' },
      ],
    });
    // A sessão é recarregada para o seletor de contexto refletir a mudança.
    expect(s.de('GET', '/eu').length).toBeGreaterThan(1);
  });
});

describe('/admin — Usuários: busca e paginação no servidor', () => {
  const MUITOS = Array.from({ length: 30 }, (_, i) => ({
    ...PROFESSORES[1],
    id: `u${i + 1}`,
    nome: `Professor ${String(i + 1).padStart(2, '0')}`,
    email: `p${i + 1}@escola.br`,
  }));

  function servidorComBusca() {
    return servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /usuarios': (req: Requisicao) => {
        const termo = (req.busca.get('busca') ?? '').toLowerCase();
        const filtrados = MUITOS.filter(
          (u) => u.nome.toLowerCase().includes(termo) || u.email.includes(termo),
        );
        return paginado(filtrados, req.busca);
      },
    });
  }

  it('pagina pelo servidor, com a página na URL e o foco no título da lista', async () => {
    const s = servidorComBusca();
    const u = userEvent.setup();
    renderizarApp('/admin?aba=usuarios');
    expect(await screen.findByRole('rowheader', { name: 'Professor 01' })).toBeInTheDocument();
    const nav = screen.getByRole('navigation', { name: 'Paginação de usuários' });
    expect(nav).toHaveTextContent('Página 1 de 2');
    expect(nav).toHaveTextContent('30 contas');
    expect(s.de('GET', '/usuarios')[0]?.busca.get('tamanhoPagina')).toBe('25');

    await u.click(within(nav).getByRole('button', { name: 'Próxima' }));
    expect(await screen.findByRole('rowheader', { name: 'Professor 26' })).toBeInTheDocument();
    expect(s.de('GET', '/usuarios').at(-1)?.busca.get('pagina')).toBe('2');
    expect(screen.getByText('Página 2 de 2')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Usuários' })).toHaveFocus();
  });

  it('busca por nome ou e-mail com Enter, volta à página 1 e informa o resultado', async () => {
    const s = servidorComBusca();
    const u = userEvent.setup();
    renderizarApp('/admin?aba=usuarios&paginaUsuarios=2');
    await screen.findByRole('rowheader', { name: 'Professor 26' });

    const campo = screen.getByLabelText('Buscar por nome ou e-mail');
    expect(screen.getByRole('search', { name: 'Buscar usuários' })).toContainElement(campo);
    await u.type(campo, 'Professor 1{Enter}');
    expect(
      await screen.findByText('10 contas encontradas para "Professor 1".'),
    ).toBeInTheDocument();
    const ultima = s.de('GET', '/usuarios').at(-1)?.busca;
    expect(ultima?.get('busca')).toBe('Professor 1');
    expect(ultima?.get('pagina')).toBe('1');
    expect(
      screen.queryByRole('navigation', { name: 'Paginação de usuários' }),
    ).not.toBeInTheDocument();

    await u.clear(campo);
    await u.type(campo, 'ninguém');
    await u.click(screen.getByRole('button', { name: 'Buscar' }));
    expect(await screen.findByText('Nenhuma conta encontrada para "ninguém".')).toBeInTheDocument();

    await u.click(screen.getByRole('button', { name: 'Limpar busca' }));
    expect(campo).toHaveFocus();
    expect(await screen.findByRole('rowheader', { name: 'Professor 01' })).toBeInTheDocument();
  });
});

describe('/admin — Turmas: organização (ADR-0014)', () => {
  const POR_DISCIPLINA = {
    ...TURMA,
    id: 't9',
    nome: '7ºA',
    organizacao: 'por_disciplina',
    regente: null,
    disciplinas: [],
  };

  it('cria turma por disciplina sem regente e mostra "—" na coluna de regente', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /anos-letivos': { corpo: [ANO_2026] },
      'GET /turmas': (req: Requisicao) => paginado([TURMA, POR_DISCIPLINA], req.busca),
      'GET /usuarios': (req: Requisicao) => paginado(PROFESSORES, req.busca),
      'POST /turmas': (req: Requisicao) => ({
        status: 201,
        corpo: { ...POR_DISCIPLINA, ...(req.corpo as object), id: 't10' },
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=turmas');

    const linha = (await screen.findByRole('rowheader', { name: '7ºA' })).closest('tr');
    expect(linha).toHaveTextContent('Por disciplina');
    expect(within(linha as HTMLElement).getByText('—')).toBeInTheDocument();
    expect(within(linha as HTMLElement).getByText('Sem regente')).toHaveClass('so-leitor');
    const linhaRegente = screen.getByRole('rowheader', { name: '4ºB' }).closest('tr');
    expect(linhaRegente).toHaveTextContent('Com regente');
    expect(linhaRegente).toHaveTextContent('Danielle Regente');

    await u.click(screen.getByRole('button', { name: 'Nova turma' }));
    // Padrão: com regente, e o campo de regente é obrigatório.
    expect(screen.getByRole('radio', { name: /Com professor regente/ })).toBeChecked();
    expect(screen.getByLabelText('Professor(a) regente')).toBeInTheDocument();
    expect(
      screen.getByText(/O regente aplica as matérias, faz a chamada diária e cuida da turma/),
    ).toBeInTheDocument();

    await u.click(screen.getByRole('radio', { name: /Um professor por disciplina/ }));
    expect(screen.queryByLabelText('Professor(a) regente')).not.toBeInTheDocument();
    expect(
      screen.getByText(/a coordenação cuida dos alunos e do calendário \(6º ao 9º ano\)/),
    ).toBeInTheDocument();

    await u.type(screen.getByLabelText('Nome da turma'), '7ºB');
    await u.selectOptions(screen.getByLabelText('Turno'), 'tarde');
    await u.click(screen.getByRole('button', { name: 'Criar turma' }));
    expect(await screen.findByText('Turma 7ºB salva.')).toBeInTheDocument();
    expect(s.de('POST', '/turmas')[0]?.corpo).toEqual({
      anoLetivoId: 'a26',
      nome: '7ºB',
      turno: 'tarde',
      organizacao: 'por_disciplina',
    });
  });

  it('com regente: sem escolher o regente, o erro aparece no campo', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /anos-letivos': { corpo: [ANO_2026] },
      'GET /turmas': (req: Requisicao) => paginado([], req.busca),
      'GET /usuarios': (req: Requisicao) => paginado(PROFESSORES, req.busca),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=turmas');
    await u.click(await screen.findByRole('button', { name: 'Nova turma' }));
    await u.type(screen.getByLabelText('Nome da turma'), '3ºA');
    await u.selectOptions(screen.getByLabelText('Turno'), 'manha');
    await u.click(screen.getByRole('button', { name: 'Criar turma' }));
    const regente = screen.getByLabelText('Professor(a) regente');
    expect(regente).toHaveFocus();
    expect(regente).toHaveAccessibleDescription(/Escolha o professor regente/);
  });

  it.each([
    ['administração', USUARIOS.admin],
    ['coordenação', USUARIOS.coordenacao],
  ])('a lista de turmas leva a %s à modalidade por período (D-87)', async (_nome, usuario) => {
    servidorFalso({
      'GET /eu': eu(usuario),
      'GET /anos-letivos': { corpo: [ANO_2026] },
      'GET /turmas': (req: Requisicao) => paginado([TURMA], req.busca),
      'GET /usuarios': (req: Requisicao) => paginado(PROFESSORES, req.busca),
    });
    renderizarApp('/admin?aba=turmas');
    const link = await screen.findByRole('link', { name: 'Modalidade de avaliação por período da turma 4ºB' });
    expect(link).toHaveAttribute('href', '/turmas/t1/modalidade?turma=t1&disciplina=d-mat');
  });
});
