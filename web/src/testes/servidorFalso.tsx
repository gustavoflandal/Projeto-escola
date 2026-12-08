// Apoio de testes: um "servidor" falso que responde ao fetch por método e caminho,
// e um renderizador da aplicação inteira (rotas, sessão, tema) numa URL.
import { render } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { vi } from 'vitest';
import { Rotas } from '../App';
import { ProvedorSessao } from '../sessao/ProvedorSessao';
import { ProvedorTema } from '../tema/ProvedorTema';

export interface Requisicao {
  metodo: string;
  /** Caminho sem /api/v1 e sem a consulta, ex.: "/turmas/t1/alunos". */
  caminho: string;
  busca: URLSearchParams;
  corpo: unknown;
  cabecalhos: Record<string, string>;
}

export interface RespostaFalsa {
  status?: number;
  corpo?: unknown;
}

type Manipulador = (req: Requisicao) => RespostaFalsa | Promise<RespostaFalsa>;

/** Resposta de erro no envelope do Alcance. */
export function erroApi(
  status: number,
  codigo: string,
  mensagem: string,
  campos?: Record<string, string>,
): RespostaFalsa {
  return { status, corpo: { erro: { codigo, mensagem, ...(campos ? { campos } : {}) } } };
}

/**
 * Instala um fetch falso. `rotas` usa chaves "MÉTODO /caminho" (sem /api/v1 e sem a
 * consulta); o valor é a resposta fixa ou uma função. Rotas não previstas respondem 404.
 * Devolve a lista de requisições recebidas, para as verificações.
 */
export function servidorFalso(rotas: Record<string, RespostaFalsa | Manipulador>) {
  const recebidas: Requisicao[] = [];
  const fetchFalso = vi.fn(async (entrada: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(entrada), 'http://localhost');
    const req: Requisicao = {
      metodo: init?.method ?? 'GET',
      caminho: url.pathname.replace(/^\/api\/v1/, ''),
      busca: url.searchParams,
      corpo: typeof init?.body === 'string' ? (JSON.parse(init.body) as unknown) : undefined,
      cabecalhos: (init?.headers ?? {}) as Record<string, string>,
    };
    recebidas.push(req);
    const rota = rotas[`${req.metodo} ${req.caminho}`];
    const resposta: RespostaFalsa =
      rota === undefined
        ? erroApi(404, 'NAO_ENCONTRADO', `Rota não prevista no teste: ${req.metodo} ${req.caminho}`)
        : typeof rota === 'function'
          ? await rota(req)
          : rota;
    const status = resposta.status ?? 200;
    const semCorpo = status === 204 || resposta.corpo === undefined;
    return new Response(semCorpo ? null : JSON.stringify(resposta.corpo), {
      status,
      headers: { 'Content-Type': 'application/json' },
    });
  });
  vi.stubGlobal('fetch', fetchFalso);
  return {
    recebidas,
    /** Requisições de um método e caminho. */
    de: (metodo: string, caminho: string) =>
      recebidas.filter((r) => r.metodo === metodo && r.caminho === caminho),
  };
}

export const USUARIOS = {
  admin: {
    id: 'u-admin',
    nome: 'Ana Administradora',
    email: 'ana@escola.br',
    perfil: 'administrador',
    trocarSenha: false,
  },
  coordenacao: {
    id: 'u-coord',
    nome: 'Carla Coordenadora',
    email: 'carla@escola.br',
    perfil: 'coordenacao',
    trocarSenha: false,
  },
  regente: {
    id: 'u-dani',
    nome: 'Danielle Regente',
    email: 'dani@escola.br',
    perfil: 'professor',
    trocarSenha: false,
  },
  especialista: {
    id: 'u-edu',
    nome: 'Eduardo Especialista',
    email: 'edu@escola.br',
    perfil: 'professor',
    trocarSenha: false,
  },
} as const;

/**
 * Turma no formato resumo de GET /eu. Por padrão `gerir` é `false` (D-179:
 * professor não gere, mesmo sendo regente); passe `gerir: true` nos extras
 * quando o teste precisa de um perfil de administração ou coordenação.
 */
export function turmaResumo(
  regente: boolean,
  disciplinas = [{ id: 'd-mat', nome: 'Matemática' }],
  extras: Partial<{ organizacao: 'unidocente' | 'por_disciplina'; gerir: boolean }> = {},
) {
  return {
    id: 't1',
    nome: '4ºB',
    anoLetivo: 2026,
    organizacao: 'unidocente',
    regente,
    gerir: false,
    disciplinas,
    ...extras,
  };
}

/** Envelope paginado (ADR-0013) a partir de uma lista inteira, respeitando a consulta. */
export function paginado<T>(itens: readonly T[], busca?: URLSearchParams) {
  const pagina = Number(busca?.get('pagina') ?? 1) || 1;
  const tamanhoPagina = Number(busca?.get('tamanhoPagina') ?? 25) || 25;
  const inicio = (pagina - 1) * tamanhoPagina;
  return {
    corpo: {
      itens: itens.slice(inicio, inicio + tamanhoPagina),
      total: itens.length,
      pagina,
      tamanhoPagina,
    },
  };
}

/** Resposta de GET /eu. */
export function eu(usuario: (typeof USUARIOS)[keyof typeof USUARIOS], turmas: unknown[] = []) {
  return { corpo: { usuario, csrf: 'tok-csrf', turmas } };
}

/** Renderiza a aplicação inteira na URL informada. */
export function renderizarApp(caminho: string) {
  return render(
    <MemoryRouter initialEntries={[caminho]}>
      <ProvedorTema>
        <ProvedorSessao>
          <Rotas />
        </ProvedorSessao>
      </ProvedorTema>
    </MemoryRouter>,
  );
}
