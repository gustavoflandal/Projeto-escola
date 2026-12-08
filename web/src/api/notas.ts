// Cliente tipado das rotas do M9a: modalidade por período, instrumentos e grade de notas
// (docs/arquitetura/marcos/m9-avaliacao-por-prova.md, seção 9).
// Convenção da seção 9: notas, valores, pesos, máximos e médias de aluno são TEXTO decimal ("8.5");
// a tela só formata e nunca converte em número para calcular (regra 2 do CLAUDE.md).
import { requisitar } from './cliente';
import type { FechamentoInfo, PerfilResumo, Referencia } from './tipos';

const id = (valor: string) => encodeURIComponent(valor);

function consulta(parametros: Record<string, string | undefined>): string {
  const busca = new URLSearchParams();
  for (const [chave, valor] of Object.entries(parametros)) {
    if (valor !== undefined && valor !== '') busca.set(chave, valor);
  }
  const texto = busca.toString();
  return texto ? `?${texto}` : '';
}

// ---------- Modalidade por período (9.1) ----------

export type Modalidade = 'objetivos' | 'notas' | 'mista';

/** Pesos da mista de um vínculo × período: texto decimal ("0.3"). */
export interface PesosMista {
  objetivos: string;
  notas: string;
}

export interface ModalidadeDoPeriodo {
  periodoId: string;
  numero: number;
  modalidade: Modalidade;
  pesos: PesosMista | null;
  /** "padrao" = sem linha (vale o padrão do perfil); "definida" = escolhida para o período. */
  origem: 'padrao' | 'definida';
  fechado: boolean;
  temLancamento: boolean;
  podeAlterarModalidade: boolean;
  podeAlterarPesos: boolean;
}

export interface ModalidadesDaDisciplina {
  disciplina: Referencia;
  permitidas: Modalidade[];
  padrao: Modalidade;
  periodos: ModalidadeDoPeriodo[];
}

export interface AlteracaoModalidade {
  periodoId: string;
  modalidade: Modalidade;
  /** Obrigatório na mista; ausente nas outras. */
  pesos?: PesosMista;
}

export const obterModalidades = (turmaId: string, disciplinaId: string) =>
  requisitar<ModalidadesDaDisciplina>(
    'GET',
    `/turmas/${id(turmaId)}/modalidades${consulta({ disciplinaId })}`,
  );

export const salvarModalidades = (
  turmaId: string,
  disciplinaId: string,
  periodos: AlteracaoModalidade[],
) =>
  requisitar<ModalidadesDaDisciplina>(
    'PUT',
    `/turmas/${id(turmaId)}/disciplinas/${id(disciplinaId)}/modalidades`,
    { periodos },
  );

// ---------- Instrumentos (9.3) ----------

export type TipoInstrumento =
  | 'prova'
  | 'trabalho'
  | 'seminario'
  | 'participacao'
  | 'projeto'
  | 'outro';
export type PoliticaAusencia = 'zero' | 'fora';

export const TIPOS_INSTRUMENTO: readonly TipoInstrumento[] = [
  'prova',
  'trabalho',
  'seminario',
  'participacao',
  'projeto',
  'outro',
];

export interface TotaisInstrumento {
  lancados: number;
  ausentes: number;
  dispensados: number;
  pendentes: number;
}

export interface Instrumento {
  id: string;
  tipo: TipoInstrumento;
  referencia?: string | null;
  descricao: string;
  /** AAAA-MM-DD. */
  data: string;
  peso: string;
  valorMaximo: string;
  politicaAusencia: PoliticaAusencia;
  ativo: boolean;
  totais: TotaisInstrumento;
  /** Tem nota de ao menos um aluno; senão não entra no cálculo (3.3). */
  aplicado: boolean;
}

export interface ListaInstrumentos {
  modalidade: Modalidade;
  fechado: boolean;
  /** `null` com o período aberto. */
  fechamento: { id: string; situacao: string; fechadoPor: Referencia; fechadoEm: string } | null;
  /** A escala do perfil do período: a máxima é o valor máximo padrão do formulário. */
  perfil: { escala: { minima: number; maxima: number; casasDecimais: number } };
  instrumentos: Instrumento[];
}

export interface CorpoInstrumento {
  tipo: TipoInstrumento;
  referencia: string;
  descricao: string;
  peso: string;
  valorMaximo: string;
  data: string;
  politicaAusencia: PoliticaAusencia;
}

export type EdicaoInstrumento = Partial<CorpoInstrumento> & { ativo?: boolean };

/** O que POST, PATCH e a cópia devolvem: o instrumento sem os totais da lista. */
export type InstrumentoGravado = Omit<Instrumento, 'totais' | 'aplicado'>;

export interface InstrumentoEditado extends InstrumentoGravado {
  /** Peso, máximo ou política mudaram: as médias do período aberto mudaram. */
  mediasAfetadas?: boolean;
}

export const listarInstrumentos = (
  turmaId: string,
  disciplinaId: string,
  periodoId: string,
  incluirInativos = false,
) =>
  requisitar<ListaInstrumentos>(
    'GET',
    `/turmas/${id(turmaId)}/instrumentos${consulta({
      disciplinaId,
      periodoId,
      incluirInativos: incluirInativos ? 'true' : undefined,
    })}`,
  );

export const criarInstrumento = (
  turmaId: string,
  disciplinaId: string,
  periodoId: string,
  corpo: CorpoInstrumento,
) =>
  requisitar<InstrumentoGravado>('POST', `/turmas/${id(turmaId)}/instrumentos`, {
    disciplinaId,
    periodoId,
    ...corpo,
  });

export const editarInstrumento = (instrumentoId: string, corpo: EdicaoInstrumento) =>
  requisitar<InstrumentoEditado>('PATCH', `/instrumentos/${id(instrumentoId)}`, corpo);

export interface OrigemCopia {
  turmaId: string;
  disciplinaId: string;
  periodoId: string;
}

export const copiarInstrumentos = (
  turmaId: string,
  origem: OrigemCopia,
  destino: { disciplinaId: string; periodoId: string },
) =>
  requisitar<{ instrumentos: InstrumentoGravado[] }>(
    'POST',
    `/turmas/${id(turmaId)}/instrumentos/copiar`,
    { origem, destino },
  );

// ---------- Grade de notas (9.4) ----------

export interface InstrumentoDaGrade {
  id: string;
  tipo: TipoInstrumento;
  referencia?: string | null;
  descricao: string;
  data: string;
  peso: string;
  valorMaximo: string;
  politicaAusencia: PoliticaAusencia;
}

export interface AlunoDaGrade {
  id: string;
  numero: number;
  nome: string;
  ativo: boolean;
}

/** Par com nota, ausência ou dispensa; par ausente da lista é pendente. */
export interface Lancamento {
  instrumentoId: string;
  alunoId: string;
  valor: string | null;
  ausente: boolean;
  dispensado: boolean;
}

export type SituacaoMemoria =
  | 'avaliado'
  | 'ausente_zero'
  | 'ausente_fora'
  | 'dispensado'
  | 'pendente'
  | 'nao_aplicado';

export interface LinhaMemoria {
  instrumentoId: string;
  situacao: SituacaoMemoria;
  percentual: string | null;
  peso: string;
  entra: boolean;
}

export interface MediaDoAluno {
  alunoId: string;
  /** Nota do período (composta, na mista); null = "—". */
  nota: string | null;
  percentual: string | null;
  conceito?: string;
  /** Só na mista. */
  parcelaObjetivos?: {
    nota: string | null;
    atingidos: number;
    avaliados: number;
    cadastrados: number;
  } | null;
  /** Na notas e na mista. */
  parcelaNotas?: { nota: string | null; percentual: string | null } | null;
  instrumentosAvaliados: number;
  /** Instrumentos aplicados do período (o "4" de "3 de 4"): vem pronto, a tela não conta. */
  instrumentosAplicados: number;
  instrumentosPendentes: number;
  ausencias: number;
  dispensas: number;
  composicaoReduzida: boolean;
  memoria: LinhaMemoria[];
  /** Índice da faixa da tabela do perfil; null sem tabela ou sem nota. */
  faixaUsada: number | null;
}

export interface MediaDoInstrumento {
  instrumentoId: string;
  media: string | null;
  lancados: number;
  ausentes: number;
  dispensados: number;
  pendentes: number;
  aplicado: boolean;
}

/** O bloco `perfil` do M8 mais a forma da conversão (`tabela`, e não `faixas`). */
export type PerfilDaGrade = PerfilResumo & { conversao: 'proporcional' | 'tabela' };

export interface GradeNotas {
  disciplina: Referencia;
  periodo: { id: string; numero: number };
  composicao: { modalidade: Modalidade; pesos: PesosMista | null };
  fechamento: (FechamentoInfo & { fechadoEm?: string }) | null;
  perfil: PerfilDaGrade;
  instrumentos: InstrumentoDaGrade[];
  alunos: AlunoDaGrade[];
  lancamentos: Lancamento[];
  mediasPorAluno: MediaDoAluno[];
  mediaPorInstrumento: MediaDoInstrumento[];
}

/** Um item do lote: `valor`, `ausente: true`, `dispensado: true` ou `valor: null` (limpa). */
export type AlteracaoNota =
  | { instrumentoId: string; alunoId: string; valor: string | null }
  | { instrumentoId: string; alunoId: string; ausente: true }
  | { instrumentoId: string; alunoId: string; dispensado: true };

export interface ResultadoGravarNotas {
  mediasPorAluno: MediaDoAluno[];
  mediaPorInstrumento: MediaDoInstrumento[];
}

export const obterGradeNotas = (turmaId: string, disciplinaId: string, periodoId: string) =>
  requisitar<GradeNotas>(
    'GET',
    `/turmas/${id(turmaId)}/notas${consulta({ disciplinaId, periodoId })}`,
  );

export const gravarNotas = (
  turmaId: string,
  disciplinaId: string,
  periodoId: string,
  alteracoes: AlteracaoNota[],
) =>
  requisitar<ResultadoGravarNotas>('PUT', '/notas', {
    turmaId,
    disciplinaId,
    periodoId,
    alteracoes,
  });

// ---------- Fechamento (9.5) ----------

export interface PendenciaNota {
  instrumentoId: string;
  referencia?: string | null;
  descricao: string;
  politicaAusencia: PoliticaAusencia;
  alunos: { id: string; numero: number; nome: string }[];
}

// ---------- Quadro e boletim (9.6) ----------

export interface CoberturaPeriodo {
  objetivos: { avaliados: number; cadastrados: number } | null;
  instrumentos: { avaliados: number; aplicados: number } | null;
}

/** Situação de um instrumento na memória do boletim (calculo.SituacaoNota); a política vem em `politicaAusencia`. */
export type SituacaoMemoriaBoletim = 'nota' | 'ausente' | 'dispensado' | 'pendente' | 'nao_aplicado';

export interface LinhaMemoriaNotas {
  referencia?: string | null;
  descricao: string;
  tipo: TipoInstrumento;
  data: string;
  peso: string;
  valorMaximo: string;
  valor: string | null;
  situacao: SituacaoMemoriaBoletim;
  percentual: string | null;
  entra: boolean;
  politicaAusencia: PoliticaAusencia;
}

/**
 * `disciplinas[].memoriaNotas[]` do boletim (RF-NOT-08): uma posição por período, alinhada a `notas[]`.
 * `null` no período por objetivos; o campo some quando nenhum período é por notas ou mista.
 */
export interface MemoriaNotasPeriodo {
  periodoNumero: number;
  modalidade: Modalidade;
  instrumentos: LinhaMemoriaNotas[];
  percentualNotas: string | null;
  instrumentosAvaliados: number;
  instrumentosAplicados: number;
  /** Só na mista: a nota da parcela de objetivos (texto); null sem objetivo avaliado. */
  parcelaObjetivos: string | null;
  pesos: PesosMista | null;
  composicaoReduzida: boolean;
}
