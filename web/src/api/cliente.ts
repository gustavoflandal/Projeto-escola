// Cliente HTTP do Alcance. Convenções em docs/arquitetura/api.md.
// - JSON nos dois sentidos, cookie de sessão (HttpOnly) enviado pelo navegador.
// - X-CSRF-Token em POST/PUT/PATCH/DELETE, exceto nas rotas públicas (login, recuperação).
// - Envelope de erro { erro: { codigo, mensagem, campos? } } vira ErroApi.
// - 401 em rota autenticada aciona o tratador de sessão expirada (padrão: ir para /entrar).

export const BASE_API = '/api/v1';

export type MetodoHttp = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

export class ErroApi extends Error {
  readonly status: number;
  readonly codigo: string;
  readonly mensagem: string;
  readonly campos: Readonly<Record<string, string>> | undefined;

  constructor(status: number, codigo: string, mensagem: string, campos?: Record<string, string>) {
    super(mensagem);
    this.name = 'ErroApi';
    this.status = status;
    this.codigo = codigo;
    this.mensagem = mensagem;
    this.campos = campos;
  }
}

export const MENSAGEM_SEM_CONEXAO =
  'Não foi possível falar com o servidor. Verifique a conexão e tente de novo.';
export const MENSAGEM_ERRO_INESPERADO =
  'Ocorreu um erro inesperado no servidor. Tente de novo em instantes.';

let tokenCsrf: string | null = null;

export function definirCsrf(token: string | null): void {
  tokenCsrf = token;
}

export function obterCsrf(): string | null {
  return tokenCsrf;
}

function irParaEntrar(): void {
  if (typeof window !== 'undefined' && window.location.pathname !== '/entrar') {
    window.location.assign('/entrar');
  }
}

let aoNaoAutenticado: () => void = irParaEntrar;
let aoTrocaSenhaObrigatoria: () => void = () => undefined;

/** Registra o que fazer quando uma chamada autenticada recebe 401. */
export function definirAoNaoAutenticado(tratador: (() => void) | null): void {
  aoNaoAutenticado = tratador ?? irParaEntrar;
}

/** Registra o que fazer quando a API exige a troca de senha (403 TROCA_SENHA_OBRIGATORIA). */
export function definirAoTrocaSenhaObrigatoria(tratador: (() => void) | null): void {
  aoTrocaSenhaObrigatoria = tratador ?? (() => undefined);
}

export interface OpcoesRequisicao {
  /** Rota pública (login, recuperação): não envia CSRF e não trata 401 como sessão expirada. */
  publica?: boolean;
  /** Não aciona o redirecionamento em 401 (usado na verificação inicial de sessão). */
  silenciar401?: boolean;
  sinal?: AbortSignal;
}

const METODOS_DE_ESCRITA: ReadonlySet<MetodoHttp> = new Set(['POST', 'PUT', 'PATCH', 'DELETE']);

interface EnvelopeErro {
  erro: { codigo: string; mensagem: string; campos?: Record<string, string> };
}

function ehEnvelopeErro(valor: unknown): valor is EnvelopeErro {
  if (typeof valor !== 'object' || valor === null || !('erro' in valor)) return false;
  const erro = (valor as { erro: unknown }).erro;
  return (
    typeof erro === 'object' &&
    erro !== null &&
    typeof (erro as { codigo?: unknown }).codigo === 'string' &&
    typeof (erro as { mensagem?: unknown }).mensagem === 'string'
  );
}

async function lerJson(resposta: Response): Promise<unknown> {
  const texto = await resposta.text();
  if (texto === '') return undefined;
  try {
    return JSON.parse(texto) as unknown;
  } catch {
    return undefined;
  }
}

export async function requisitar<T>(
  metodo: MetodoHttp,
  caminho: string,
  corpo?: unknown,
  opcoes: OpcoesRequisicao = {},
): Promise<T> {
  const cabecalhos: Record<string, string> = { Accept: 'application/json' };
  if (corpo !== undefined) cabecalhos['Content-Type'] = 'application/json';
  if (METODOS_DE_ESCRITA.has(metodo) && !opcoes.publica && tokenCsrf) {
    cabecalhos['X-CSRF-Token'] = tokenCsrf;
  }

  let resposta: Response;
  try {
    resposta = await fetch(`${BASE_API}${caminho}`, {
      method: metodo,
      credentials: 'same-origin',
      headers: cabecalhos,
      body: corpo === undefined ? undefined : JSON.stringify(corpo),
      signal: opcoes.sinal,
    });
  } catch (causa) {
    if (causa instanceof DOMException && causa.name === 'AbortError') throw causa;
    throw new ErroApi(0, 'SEM_CONEXAO', MENSAGEM_SEM_CONEXAO);
  }

  const dados = await lerJson(resposta);

  if (resposta.ok) return dados as T;

  const erro = ehEnvelopeErro(dados)
    ? new ErroApi(resposta.status, dados.erro.codigo, dados.erro.mensagem, dados.erro.campos)
    : new ErroApi(resposta.status, 'ERRO_INESPERADO', MENSAGEM_ERRO_INESPERADO);

  if (resposta.status === 401 && !opcoes.publica) {
    tokenCsrf = null;
    if (!opcoes.silenciar401) aoNaoAutenticado();
  }
  if (resposta.status === 403 && erro.codigo === 'TROCA_SENHA_OBRIGATORIA') {
    aoTrocaSenhaObrigatoria();
  }

  throw erro;
}
