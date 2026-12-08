// Cliente tipado das rotas da auditoria (marco M7b, ADR-0018). Todas autenticadas.
// Consulta, verificação e configuração: administração e coordenação. Gravar a configuração:
// só a administração (a coordenação recebe 403 SEM_PERMISSAO).
import { BASE_API, ErroApi, MENSAGEM_ERRO_INESPERADO, MENSAGEM_SEM_CONEXAO, requisitar } from './cliente';

export type AcaoConfiguravel =
  | 'acesso'
  | 'cadastro'
  | 'alteracao'
  | 'exclusao'
  | 'impressao'
  | 'exportacao';

/** Ordem fixa das seis colunas da matriz. */
export const ACOES_CONFIGURAVEIS: readonly AcaoConfiguravel[] = [
  'acesso',
  'cadastro',
  'alteracao',
  'exclusao',
  'impressao',
  'exportacao',
];

export type AcaoRegistro = AcaoConfiguravel | 'genese' | 'corte' | 'descarte';

export const ACOES_REGISTRO: readonly AcaoRegistro[] = [
  ...ACOES_CONFIGURAVEIS,
  'genese',
  'corte',
  'descarte',
];

// ---------- Consulta ----------

/** Filtros de GET /auditoria e /auditoria/exportacao (todos opcionais). */
export interface FiltrosAuditoria {
  /** AAAA-MM-DD, no fuso da escola. Sem datas, o servidor usa os últimos 7 dias. */
  de?: string;
  ate?: string;
  usuarioId?: string;
  tela?: string;
  acao?: string;
  /** Tipo de objeto: letras minúsculas e sublinhado (até 60). */
  entidade?: string;
  entidadeId?: string;
  alunoId?: string;
  dispositivo?: string;
  pagina?: number;
  tamanhoPagina?: number;
}

export interface UsuarioDoRegistro {
  id: string;
  nome: string;
  ativo: boolean;
}

export interface SelagemResumo {
  selado: boolean;
  cadeia: 'permanente' | 'acesso';
  sequencia: number | null;
}

export interface RegistroAuditoria {
  id: string;
  ocorridoEm: string;
  usuario: UsuarioDoRegistro | null;
  tela: { codigo: string; rotulo: string };
  acao: AcaoRegistro;
  entidade: string | null;
  entidadeId: string | null;
  quantidadeAlunos: number;
  dispositivo: string | null;
  ip: string | null;
  navegadorResumo: string | null;
  temEstados: boolean;
  selagem: SelagemResumo;
}

export interface PaginaRegistros {
  itens: RegistroAuditoria[];
  total: number;
  pagina: number;
  tamanhoPagina: number;
}

export interface DetalheRegistro extends Omit<RegistroAuditoria, 'selagem' | 'navegadorResumo'> {
  navegador: string | null;
  alunos: { id: string; nome: string | null }[];
  valorAnterior: unknown;
  valorNovo: unknown;
  selagem: SelagemResumo & { chave?: string; seladaEm?: string };
}

// ---------- Verificação ----------

export type SituacaoCadeia = 'integra' | 'atencao' | 'quebrada';

export type MotivoQuebra =
  | 'SEQUENCIA_DUPLICADA'
  | 'SEQUENCIA_AUSENTE'
  | 'CONTEUDO_ALTERADO'
  | 'ORIGEM_AUSENTE'
  | 'ELO_QUEBRADO'
  | 'CABECA_DIVERGENTE'
  | 'LEGADO_DIVERGENTE'
  | 'GENESE_INVALIDA';

export interface PontoDeQuebra {
  sequencia: number;
  registroId: string;
  ocorridoEm: string;
  motivo: MotivoQuebra;
}

export interface CorteRetencao {
  registroId: string;
  sequencia: number;
  faixas: { de: number; ate: number; quantidade: number }[];
  quantidade: number;
}

export interface VerificacaoCadeia {
  cadeia: 'permanente' | 'acesso';
  situacao: SituacaoCadeia;
  verificados: number;
  primeiraSequencia: number | null;
  ultimaSequencia: number | null;
  integraAte: number | null;
  quebra: PontoDeQuebra | null;
  ocorrencias: PontoDeQuebra[];
  totalOcorrencias: number;
  cortes: CorteRetencao[];
  cabeca: { sequencia: number; chaveResumo: string } | null;
  pendentesSelagem: number;
  pendenteMaisAntigo: string | null;
  selagemAtrasada: boolean;
  registrosNaParticaoPadrao: number;
  segredoDiferente: boolean;
}

export interface Verificacao {
  verificadaEm: string;
  duracaoMs: number;
  segredoDeDesenvolvimento: boolean;
  cadeias: VerificacaoCadeia[];
  fila: { pendentes: number; descartadosDesdePartida: number };
}

// ---------- Configuração ----------

export type CelulaConfiguracao =
  | { acao: AcaoConfiguravel; disponivel: false }
  | {
      acao: AcaoConfiguravel;
      disponivel: true;
      ligado: boolean;
      obrigatorio: boolean;
      padrao: boolean;
      /** Só nas células obrigatórias. */
      motivo?: string;
    };

export interface TelaConfiguracao {
  codigo: string;
  rotulo: string;
  dadosDeAluno: boolean;
  nota: string | null;
  celulas: CelulaConfiguracao[];
}

export interface GrupoConfiguracao {
  rotulo: string;
  telas: TelaConfiguracao[];
}

export interface ConfiguracaoAuditoria {
  versao: number;
  retencaoAcessoMeses: number;
  alteradoPor: { id: string; nome: string } | null;
  alteradoEm: string | null;
  grupos: GrupoConfiguracao[];
}

export interface GravarConfiguracaoReq {
  versao: number;
  retencaoAcessoMeses: number;
  celulas: { tela: string; acao: AcaoConfiguravel; ligado: boolean }[];
}

// ---------- Impressão ----------

export interface AvisoImpressaoReq {
  tela: string;
  turmaId?: string;
  alunoId?: string;
  atividadeId?: string;
}

// ---------- Chamadas ----------

function consulta(filtros: FiltrosAuditoria): string {
  const params = new URLSearchParams();
  for (const [chave, valor] of Object.entries(filtros)) {
    if (valor === undefined || valor === null || valor === '') continue;
    params.set(chave, String(valor));
  }
  const texto = params.toString();
  return texto ? `?${texto}` : '';
}

export const listarRegistros = (filtros: FiltrosAuditoria = {}) =>
  requisitar<PaginaRegistros>('GET', `/auditoria${consulta(filtros)}`);

export const obterRegistro = (id: string) =>
  requisitar<DetalheRegistro>('GET', `/auditoria/${encodeURIComponent(id)}`);

export const verificarIntegridade = () => requisitar<Verificacao>('GET', '/auditoria/verificacao');

export const obterConfiguracaoAuditoria = () =>
  requisitar<ConfiguracaoAuditoria>('GET', '/auditoria/configuracao');

/** 409 CONFIGURACAO_DESATUALIZADA: outra pessoa gravou antes (use `ehConflitoDeConfiguracao`). */
export const gravarConfiguracaoAuditoria = (dados: GravarConfiguracaoReq) =>
  requisitar<ConfiguracaoAuditoria>('PUT', '/auditoria/configuracao', dados);

export function ehConflitoDeConfiguracao(erro: unknown): boolean {
  return erro instanceof ErroApi && erro.status === 409;
}

/** POST /auditoria/impressao: 204 sem corpo. */
export const avisarImpressaoApi = (dados: AvisoImpressaoReq) =>
  requisitar<undefined>('POST', '/auditoria/impressao', dados);

export interface ArquivoBaixado {
  blob: Blob;
  nome: string;
}

function nomeDoArquivo(disposicao: string | null): string {
  const achado = /filename="?([^";]+)"?/i.exec(disposicao ?? '');
  return achado?.[1] ?? 'auditoria.csv';
}

/**
 * GET /auditoria/exportacao com os mesmos filtros da lista (sem paginação). Devolve o CSV
 * para o chamador oferecer o download. 422 EXPORTACAO_GRANDE e demais erros viram ErroApi.
 */
export async function exportarRegistros(filtros: FiltrosAuditoria = {}): Promise<ArquivoBaixado> {
  const semPaginacao: FiltrosAuditoria = { ...filtros };
  delete semPaginacao.pagina;
  delete semPaginacao.tamanhoPagina;
  let resposta: Response;
  try {
    resposta = await fetch(`${BASE_API}/auditoria/exportacao${consulta(semPaginacao)}`, {
      method: 'GET',
      credentials: 'same-origin',
      headers: { Accept: 'text/csv' },
    });
  } catch {
    throw new ErroApi(0, 'SEM_CONEXAO', MENSAGEM_SEM_CONEXAO);
  }
  if (resposta.ok) {
    return {
      blob: await resposta.blob(),
      nome: nomeDoArquivo(resposta.headers.get('Content-Disposition')),
    };
  }
  let codigo = 'ERRO_INESPERADO';
  let mensagem = MENSAGEM_ERRO_INESPERADO;
  try {
    const corpo = (await resposta.json()) as { erro?: { codigo?: string; mensagem?: string } };
    if (corpo.erro?.codigo) codigo = corpo.erro.codigo;
    if (corpo.erro?.mensagem) mensagem = corpo.erro.mensagem;
  } catch {
    // sem envelope: mantém a mensagem padrão
  }
  throw new ErroApi(resposta.status, codigo, mensagem);
}
