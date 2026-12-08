// Registro declarativo de navegação (M23, ADR-0030): o cabeçalho MONTA a navegação
// a partir daqui, em vez de ter cada NavLink escrito à mão. Três níveis: módulo
// (nível 0), destinos do módulo (nível 1, de 3 a 6, nunca quebram nem rolam a
// 1024 px) e abas do objeto aberto (nível 2, rolam na horizontal quando preciso).
//
// `rotulo` é texto solto em pt-BR por ora: a infraestrutura de dicionário do M10
// (web/src/idioma/pt-BR.ts e es.ts, prevista na skill textos-e-idioma) não existe
// neste branch — só existe numa branch irmã (feat/m13-email) ainda não reconciliada
// com main. Quando essa infraestrutura chegar aqui, troque `rotulo` por uma chave.
import type { Organizacao, Perfil } from '../api/tipos';
import type { TurmaResumo, Usuario } from '../api/sessao';
import { podeVerAdministracao, podeVerAuditoria, podeVerContraturno } from '../sessao/permissoes';

/** O que o registro precisa saber para decidir o que mostrar. */
export interface ContextoNav {
  usuario: Usuario | null;
  turmas: TurmaResumo[];
  turmaId: string | null;
  organizacao: Organizacao | null;
}

export interface Destino {
  /** Única no sistema; usada pelos testes estruturais (navegacao.rotas.test.ts). */
  chave: string;
  rotulo: string;
  /** Rota. Pode conter o placeholder `:turmaId`, substituído pelo contexto atual. */
  para: string;
  nivel: 1 | 2;
  /** Chave do destino de nível 1 que é o pai, quando `nivel === 2`. */
  pai?: string;
  /** Anexa turma/período/disciplina como busca (`?turma=...`), como o contexto hoje já faz. */
  comBusca?: boolean;
  /** Condição além da permissão do módulo (ex.: só em turma por disciplina, ou só com turma escolhida). */
  visivel?: (c: ContextoNav) => boolean;
}

export interface Modulo {
  chave: 'pedagogico' | 'administracao' | 'comunica' | 'financeiro' | 'pessoal' | 'ponto';
  rotulo: string;
  /**
   * O interruptor por escola (ADR-0026/0027 e as propostas 0028/0029). Os dois módulos
   * de hoje não têm configuração de escola ainda — chega com o primeiro módulo novo.
   */
  ligado: (c: ContextoNav) => boolean;
  /** Reaproveita sessao/permissoes.ts; nunca reimplementa a regra de perfil aqui. */
  permissao: (c: ContextoNav) => boolean;
  destinos: Destino[];
}

const SEMPRE = () => true;

function naoEhInstrutor(c: ContextoNav): boolean {
  return c.usuario?.perfil !== 'instrutor';
}

const pedagogico: Modulo = {
  chave: 'pedagogico',
  rotulo: 'Pedagógico',
  ligado: SEMPRE,
  permissao: SEMPRE,
  destinos: [
    { chave: 'hoje', rotulo: 'Hoje', para: '/', nivel: 1, comBusca: true, visivel: naoEhInstrutor },

    // Nível 1 "Turma": agrupa as telas que só fazem sentido com uma turma escolhida.
    // Leva ao destino mais usado (Chamada); os nível 2 abaixo são as demais.
    {
      chave: 'turma',
      rotulo: 'Turma',
      para: '/chamada',
      nivel: 1,
      comBusca: true,
      visivel: (c) => c.turmas.length > 0 && naoEhInstrutor(c),
    },
    { chave: 'chamada', rotulo: 'Chamada', para: '/chamada', nivel: 2, pai: 'turma', comBusca: true },
    { chave: 'conteudo', rotulo: 'Conteúdo', para: '/conteudo', nivel: 2, pai: 'turma', comBusca: true },
    { chave: 'objetivos', rotulo: 'Objetivos', para: '/objetivos', nivel: 2, pai: 'turma', comBusca: true },
    { chave: 'avaliacao', rotulo: 'Avaliação', para: '/avaliacao', nivel: 2, pai: 'turma', comBusca: true },
    { chave: 'notas', rotulo: 'Notas', para: '/notas', nivel: 2, pai: 'turma', comBusca: true },
    {
      chave: 'instrumentos',
      rotulo: 'Instrumentos',
      para: '/instrumentos',
      nivel: 2,
      pai: 'turma',
      comBusca: true,
    },
    {
      chave: 'grade-horaria',
      rotulo: 'Grade horária',
      para: '/grade-horaria',
      nivel: 2,
      pai: 'turma',
      comBusca: true,
      visivel: (c) => c.organizacao === 'por_disciplina',
    },
    { chave: 'alunos', rotulo: 'Alunos', para: '/alunos', nivel: 2, pai: 'turma', comBusca: true },
    {
      chave: 'calendario',
      rotulo: 'Calendário',
      para: '/calendario',
      nivel: 2,
      pai: 'turma',
      comBusca: true,
    },
    {
      chave: 'arquivos',
      rotulo: 'Arquivos',
      para: '/turmas/:turmaId/anexos',
      nivel: 2,
      pai: 'turma',
      visivel: (c) => c.turmaId !== null,
    },

    // Nível 1 "Relatórios": quadro de médias e o painel de performance.
    {
      chave: 'relatorios',
      rotulo: 'Relatórios',
      para: '/painel-performance',
      nivel: 1,
      visivel: naoEhInstrutor,
    },
    {
      chave: 'quadro',
      rotulo: 'Quadro de médias',
      para: '/turmas/:turmaId/quadro',
      nivel: 2,
      pai: 'relatorios',
      visivel: (c) => c.turmaId !== null,
    },
    { chave: 'performance', rotulo: 'Performance', para: '/painel-performance', nivel: 2, pai: 'relatorios' },

    {
      chave: 'contraturno',
      rotulo: 'Contraturno',
      para: '/contraturno/atividades',
      nivel: 1,
      visivel: (c) => podeVerContraturno(c.usuario),
    },
  ],
};

const administracao: Modulo = {
  chave: 'administracao',
  rotulo: 'Administração',
  ligado: SEMPRE,
  permissao: (c) => podeVerAdministracao(c.usuario),
  destinos: [
    { chave: 'administracao-painel', rotulo: 'Administração', para: '/admin', nivel: 1, comBusca: true },
    {
      chave: 'auditoria',
      rotulo: 'Auditoria',
      para: '/auditoria',
      nivel: 1,
      visivel: (c) => podeVerAuditoria(c.usuario),
    },
  ],
};

/**
 * Os módulos de hoje. `comunica`, `financeiro`, `pessoal` e `ponto` ficam no tipo
 * `Modulo['chave']` para os módulos futuros reaproveitarem a mesma forma, mas não
 * têm entrada aqui: nenhum dos quatro existe no código ainda.
 */
export const MODULOS: Modulo[] = [pedagogico, administracao];

/** Substitui `:turmaId` pela turma do contexto. Sem turma, devolve a rota como veio. */
export function resolverRota(destino: Destino, turmaId: string | null): string {
  return turmaId ? destino.para.replace(':turmaId', turmaId) : destino.para;
}

/** Módulos visíveis ao usuário atual (ligado na escola e dentro do seu perfil). */
export function modulosVisiveis(c: ContextoNav): Modulo[] {
  return MODULOS.filter((m) => m.ligado(c) && m.permissao(c));
}

/** Destinos de nível 1 de um módulo, visíveis ao usuário atual. */
export function destinosNivel1(modulo: Modulo, c: ContextoNav): Destino[] {
  return modulo.destinos.filter((d) => d.nivel === 1 && (!d.visivel || d.visivel(c)));
}

/** Filhos de nível 2 de um destino de nível 1, visíveis ao usuário atual. */
export function destinosNivel2(modulo: Modulo, pai: string, c: ContextoNav): Destino[] {
  return modulo.destinos.filter((d) => d.nivel === 2 && d.pai === pai && (!d.visivel || d.visivel(c)));
}

/** Perfis usados pelos testes estruturais e pela composição de navegação. */
export const PERFIS_CONHECIDOS: readonly Perfil[] = [
  'professor',
  'coordenacao',
  'administrador',
  'instrutor',
];
