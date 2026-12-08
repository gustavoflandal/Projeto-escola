import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf, ErroApi } from './cliente';
import * as api from './estrutura';
import { erroApi, servidorFalso } from '../testes/servidorFalso';

beforeEach(() => {
  definirCsrf('tok-m1');
});

afterEach(() => {
  vi.unstubAllGlobals();
  definirCsrf(null);
});

describe('cliente das rotas do M1', () => {
  it('leituras usam GET, sem CSRF, com os parâmetros de consulta do contrato', async () => {
    const s = servidorFalso({
      'GET /escola': { corpo: { id: 'e1' } },
      'GET /disciplinas': { corpo: [] },
      'GET /usuarios': { corpo: [] },
      'GET /anos-letivos': { corpo: [] },
      'GET /turmas': { corpo: [] },
      'GET /turmas/t1': { corpo: {} },
      'GET /turmas/t1/alunos': { corpo: [] },
      'GET /alunos/a1/responsaveis': { corpo: [] },
      'GET /turmas/t1/dias-letivos': { corpo: { dias: [], totais: [] } },
    });
    await api.obterEscola();
    await api.listarDisciplinas(true);
    await api.listarUsuarios({ incluirInativos: true });
    await api.listarAnosLetivos();
    await api.listarTurmas({ anoLetivoId: 'ano-2026' });
    await api.obterTurma('t1');
    await api.listarAlunos('t1', true);
    await api.listarResponsaveis('a1');
    await api.listarDiasLetivos('t1', 2);

    expect(s.recebidas.every((r) => r.metodo === 'GET')).toBe(true);
    expect(s.recebidas.every((r) => r.cabecalhos['X-CSRF-Token'] === undefined)).toBe(true);
    expect(s.de('GET', '/disciplinas')[0]?.busca.get('incluirInativas')).toBe('true');
    expect(s.de('GET', '/usuarios')[0]?.busca.get('incluirInativos')).toBe('true');
    expect(s.de('GET', '/turmas')[0]?.busca.get('anoLetivoId')).toBe('ano-2026');
    expect(s.de('GET', '/turmas/t1/alunos')[0]?.busca.get('incluirInativos')).toBe('true');
    expect(s.de('GET', '/turmas/t1/dias-letivos')[0]?.busca.get('periodo')).toBe('2');
  });

  it('sem inativos, a consulta não leva o parâmetro', async () => {
    const s = servidorFalso({ 'GET /turmas/t1/alunos': { corpo: [] } });
    await api.listarAlunos('t1');
    expect(s.recebidas[0]?.busca.toString()).toBe('');
  });

  it('escritas levam X-CSRF-Token, método e corpo do contrato', async () => {
    const s = servidorFalso({
      'PUT /escola': { corpo: {} },
      'POST /disciplinas': { status: 201, corpo: {} },
      'PATCH /disciplinas/d1': { corpo: {} },
      'POST /usuarios': { status: 201, corpo: { usuario: {}, senhaTemporaria: 'x' } },
      'PATCH /usuarios/u1': { corpo: {} },
      'POST /usuarios/u1/senha-temporaria': { corpo: { senhaTemporaria: 'y' } },
      'POST /anos-letivos': { status: 201, corpo: {} },
      'PUT /anos-letivos/a26': { corpo: {} },
      'POST /turmas': { status: 201, corpo: {} },
      'PATCH /turmas/t1': { corpo: {} },
      'PUT /turmas/t1/disciplinas': { corpo: {} },
      'POST /turmas/t1/alunos': { status: 201, corpo: {} },
      'PATCH /alunos/a1': { corpo: {} },
      'POST /turmas/t1/alunos/renumerar': { corpo: [] },
      'DELETE /alunos/a1': { status: 204 },
      'POST /alunos/a1/responsaveis': { status: 201, corpo: {} },
      'PATCH /alunos/a1/responsaveis/r1': { corpo: {} },
      'DELETE /alunos/a1/responsaveis/r1': { status: 204 },
      'POST /turmas/t1/dias-letivos': { corpo: { criados: 1, ignorados: 0 } },
      'PATCH /dias-letivos/dl1': { corpo: {} },
      'DELETE /dias-letivos/dl1': { status: 204 },
    });

    await api.salvarEscola({
      nome: 'Escola',
      cnpj: '',
      endereco: '',
      permitirAulaExtra: false,
    });
    await api.criarDisciplina({ nome: 'Música', areaConhecimento: 'Linguagens', ordem: 9 });
    await api.alterarDisciplina('d1', { ativa: false });
    await api.criarUsuario({ nome: 'Bia', email: 'bia@escola.br', perfil: 'professor' });
    await api.alterarUsuario('u1', { ativo: false });
    await api.gerarSenhaTemporaria('u1');
    await api.criarAnoLetivo({ ano: 2027, periodos: [] });
    await api.alterarPeriodos('a26', []);
    await api.criarTurma({
      anoLetivoId: 'a26',
      nome: '4ºB',
      turno: 'manha',
      organizacao: 'unidocente',
      regenteId: 'u-dani',
    });
    await api.alterarTurma('t1', { turno: 'tarde' });
    await api.salvarVinculos('t1', [{ disciplinaId: 'd-mat', professorId: null }]);
    await api.criarAluno('t1', { nome: 'Lia', dataNascimento: '2017-03-02' });
    await api.alterarAluno('a1', { numero: 7 });
    await api.renumerarAlunos('t1');
    await api.desativarAluno('a1', '2026-06-30');
    await api.criarResponsavel('a1', { nome: 'Rosa', parentesco: 'mãe', principal: true });
    await api.alterarResponsavel('a1', 'r1', { telefone: null });
    await api.removerResponsavel('a1', 'r1');
    await api.incluirDiasLetivos('t1', {
      intervalo: { inicio: '2026-02-02', fim: '2026-02-06', diasSemana: [1, 2, 3, 4, 5] },
    });
    await api.alterarDiaLetivo('dl1', { letivo: false, motivoNaoLetivo: 'Feriado' });
    await api.removerDiaLetivo('dl1');

    expect(s.recebidas).toHaveLength(21);
    for (const r of s.recebidas) {
      expect(r.cabecalhos['X-CSRF-Token'], `${r.metodo} ${r.caminho}`).toBe('tok-m1');
    }
    expect(s.de('PUT', '/turmas/t1/disciplinas')[0]?.corpo).toEqual({
      vinculos: [{ disciplinaId: 'd-mat', professorId: null }],
    });
    expect(s.de('PUT', '/anos-letivos/a26')[0]?.corpo).toEqual({ periodos: [] });
    expect(s.de('DELETE', '/alunos/a1')[0]?.busca.get('dataSaida')).toBe('2026-06-30');
    expect(s.de('POST', '/turmas/t1/dias-letivos')[0]?.corpo).toEqual({
      intervalo: { inicio: '2026-02-02', fim: '2026-02-06', diasSemana: [1, 2, 3, 4, 5] },
    });
    expect(s.de('PATCH', '/alunos/a1/responsaveis/r1')[0]?.corpo).toEqual({ telefone: null });
  });

  it('converte o envelope de 409 em ErroApi com os campos', async () => {
    servidorFalso({
      'POST /turmas/t1/alunos': erroApi(
        409,
        'ALUNO_NUMERO_DUPLICADO',
        'Já existe aluno com o número 7.',
        {
          numero: 'Número já utilizado',
        },
      ),
    });
    const erro = await api
      .criarAluno('t1', { nome: 'Lia', dataNascimento: '2017-03-02', numero: 7 })
      .catch((e: unknown) => e);
    expect(erro).toBeInstanceOf(ErroApi);
    expect(erro).toMatchObject({
      status: 409,
      codigo: 'ALUNO_NUMERO_DUPLICADO',
      mensagem: 'Já existe aluno com o número 7.',
      campos: { numero: 'Número já utilizado' },
    });
  });

  it('GET /usuarios e GET /turmas: envelope paginado e parâmetros de página e busca', async () => {
    const envelope = { itens: [{ id: 'u1' }], total: 137, pagina: 2, tamanhoPagina: 25 };
    const s = servidorFalso({
      'GET /usuarios': { corpo: envelope },
      'GET /turmas': { corpo: { ...envelope, total: 30 } },
    });
    const usuarios = await api.listarUsuarios({ pagina: 2, tamanhoPagina: 25, busca: '  maria ' });
    expect(usuarios).toEqual(envelope);
    const consultaUsuarios = s.de('GET', '/usuarios')[0]?.busca;
    expect(consultaUsuarios?.get('pagina')).toBe('2');
    expect(consultaUsuarios?.get('tamanhoPagina')).toBe('25');
    expect(consultaUsuarios?.get('busca')).toBe('maria');
    expect(consultaUsuarios?.has('incluirInativos')).toBe(false);

    const turmas = await api.listarTurmas({ anoLetivoId: 'a26', pagina: 2, tamanhoPagina: 25 });
    expect(turmas.total).toBe(30);
    expect(s.de('GET', '/turmas')[0]?.busca.toString()).toBe(
      'anoLetivoId=a26&pagina=2&tamanhoPagina=25',
    );
  });

  it('busca vazia não vai para a consulta', async () => {
    const s = servidorFalso({
      'GET /usuarios': { corpo: { itens: [], total: 0, pagina: 1, tamanhoPagina: 25 } },
    });
    await api.listarUsuarios({ busca: '   ' });
    expect(s.recebidas[0]?.busca.has('busca')).toBe(false);
  });

  it('listarProfessoresAtivos pagina com tamanhoPagina=100 até cobrir o total', async () => {
    const pessoas = Array.from({ length: 230 }, (_, i) => ({
      id: `u${i}`,
      nome: `Pessoa ${i}`,
      perfil: i % 10 === 0 ? 'coordenacao' : 'professor',
      ativo: i % 7 !== 0,
    }));
    const s = servidorFalso({
      'GET /usuarios': (req) => {
        const pagina = Number(req.busca.get('pagina'));
        const tamanho = Number(req.busca.get('tamanhoPagina'));
        const itens = pessoas.slice((pagina - 1) * tamanho, pagina * tamanho);
        return { corpo: { itens, total: pessoas.length, pagina, tamanhoPagina: tamanho } };
      },
    });
    const professores = await api.listarProfessoresAtivos();
    const consultas = s.de('GET', '/usuarios');
    expect(consultas.map((r) => r.busca.get('pagina'))).toEqual(['1', '2', '3']);
    expect(consultas.every((r) => r.busca.get('tamanhoPagina') === '100')).toBe(true);
    const esperados = pessoas.filter((p) => p.perfil === 'professor' && p.ativo);
    expect(professores.map((p) => p.id)).toEqual(esperados.map((p) => p.id));
  });

  it('identificadores vão codificados no caminho', async () => {
    const s = servidorFalso({ 'GET /turmas/a%2Fb': { corpo: {} } });
    await api.obterTurma('a/b');
    expect(s.recebidas[0]?.caminho).toBe('/turmas/a%2Fb');
  });
});
