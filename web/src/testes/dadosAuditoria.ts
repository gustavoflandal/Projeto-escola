// Dados de apoio dos testes da auditoria (M7b), no formato final da API (relatório da Tarefa 6).
import type {
  ConfiguracaoAuditoria,
  DetalheRegistro,
  RegistroAuditoria,
  Verificacao,
  VerificacaoCadeia,
} from '../api/auditoria';

const MOTIVO_CHAMADA =
  'A chamada é registro oficial: toda mudança fica registrada (regra da escola, não pode ser desligada).';

export function configuracao(extras: Partial<ConfiguracaoAuditoria> = {}): ConfiguracaoAuditoria {
  return {
    versao: 3,
    retencaoAcessoMeses: 12,
    alteradoPor: { id: 'u-admin', nome: 'Ana Administradora' },
    alteradoEm: '2026-11-10T12:00:00.000000Z',
    grupos: [
      {
        rotulo: 'Cadastro escolar',
        telas: [
          {
            codigo: 'alunos',
            rotulo: 'Alunos e responsáveis',
            dadosDeAluno: true,
            nota: null,
            celulas: [
              { acao: 'acesso', disponivel: true, ligado: true, obrigatorio: false, padrao: true },
              { acao: 'cadastro', disponivel: true, ligado: true, obrigatorio: false, padrao: true },
              { acao: 'alteracao', disponivel: true, ligado: false, obrigatorio: false, padrao: true },
              { acao: 'exclusao', disponivel: true, ligado: true, obrigatorio: false, padrao: true },
              {
                acao: 'impressao',
                disponivel: true,
                ligado: true,
                obrigatorio: true,
                padrao: true,
                motivo: 'Imprimir ou exportar dados de aluno sempre fica registrado (LGPD).',
              },
              { acao: 'exportacao', disponivel: false },
            ],
          },
        ],
      },
      {
        rotulo: 'Diário',
        telas: [
          {
            codigo: 'chamada.dia',
            rotulo: 'Chamada do dia',
            dadosDeAluno: true,
            nota: 'Objetivos criados aqui são sempre registrados.',
            celulas: [
              { acao: 'acesso', disponivel: true, ligado: true, obrigatorio: false, padrao: true },
              {
                acao: 'cadastro',
                disponivel: true,
                ligado: true,
                obrigatorio: true,
                padrao: true,
                motivo: MOTIVO_CHAMADA,
              },
              { acao: 'alteracao', disponivel: false },
              { acao: 'exclusao', disponivel: false },
              { acao: 'impressao', disponivel: false },
              { acao: 'exportacao', disponivel: false },
            ],
          },
        ],
      },
    ],
    ...extras,
  };
}

export function registro(extras: Partial<RegistroAuditoria> = {}): RegistroAuditoria {
  return {
    id: '0190a1b2-0000-7000-8000-000000000001',
    ocorridoEm: '2026-11-13T14:02:00-03:00',
    usuario: { id: 'u-dani', nome: 'Danielle Regente', ativo: true },
    tela: { codigo: 'chamada.dia', rotulo: 'Chamada do dia' },
    acao: 'alteracao',
    entidade: 'chamada',
    entidadeId: 'c1',
    quantidadeAlunos: 2,
    dispositivo: 'a1b2c3d4-0000-4000-8000-000000000009',
    ip: '10.0.0.5',
    navegadorResumo: 'Chrome 120, Windows',
    temEstados: true,
    selagem: { selado: true, cadeia: 'permanente', sequencia: 18234 },
    ...extras,
  };
}

export function detalhe(extras: Partial<DetalheRegistro> = {}): DetalheRegistro {
  const base = registro();
  const { navegadorResumo: _ignorado, ...resto } = base;
  void _ignorado;
  return {
    ...resto,
    navegador: 'Mozilla/5.0 (Windows NT 10.0) Chrome/120',
    alunos: [
      { id: 'a1', nome: 'Beatriz Souza' },
      { id: 'a2', nome: null },
    ],
    valorAnterior: { situacao: 'F', observacao: 'atraso' },
    valorNovo: { situacao: 'P', observacao: 'atraso' },
    selagem: {
      selado: true,
      cadeia: 'permanente',
      sequencia: 18234,
      chave: '9f2c1ab07d3e44f2aa11',
      seladaEm: '2026-11-13T14:03:00-03:00',
    },
    ...extras,
  };
}

export function cadeia(extras: Partial<VerificacaoCadeia> = {}): VerificacaoCadeia {
  return {
    cadeia: 'permanente',
    situacao: 'integra',
    verificados: 48211,
    primeiraSequencia: 1,
    ultimaSequencia: 48211,
    integraAte: 48211,
    quebra: null,
    ocorrencias: [],
    totalOcorrencias: 0,
    cortes: [],
    cabeca: { sequencia: 48211, chaveResumo: '9f2c1ab07d3e44f2' },
    pendentesSelagem: 0,
    pendenteMaisAntigo: null,
    selagemAtrasada: false,
    registrosNaParticaoPadrao: 0,
    segredoDiferente: false,
    ...extras,
  };
}

export function verificacao(extras: Partial<Verificacao> = {}): Verificacao {
  return {
    verificadaEm: '2026-11-14T09:00:00-03:00',
    duracaoMs: 420,
    segredoDeDesenvolvimento: false,
    cadeias: [cadeia(), cadeia({ cadeia: 'acesso', verificados: 120, ultimaSequencia: 120, integraAte: 120 })],
    fila: { pendentes: 0, descartadosDesdePartida: 0 },
    ...extras,
  };
}
