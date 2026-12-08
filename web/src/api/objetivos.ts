// Cliente tipado das rotas de objetivos do marco M3
// (docs/arquitetura/marcos/m3-objetivos-e-avaliacao.md, seção 5).
import { requisitar } from './cliente';
import type {
  GradeObjetivos,
  ObjetivoTurma,
  PendenciasFechamento,
  ResultadoFechamento,
} from './tipos';

const id = (valor: string) => encodeURIComponent(valor);

function consulta(parametros: Record<string, string | undefined>): string {
  const busca = new URLSearchParams();
  for (const [chave, valor] of Object.entries(parametros)) {
    if (valor !== undefined && valor !== '') busca.set(chave, valor);
  }
  const texto = busca.toString();
  return texto ? `?${texto}` : '';
}

// ---------- Objetivos (H-301 a H-306) ----------

/** Lista os objetivos da combinação turma × disciplina × bimestre, ordenados. */
export const listarObjetivos = (
  turmaId: string,
  periodoId: string,
  disciplinaId: string,
): Promise<GradeObjetivos> =>
  requisitar<GradeObjetivos>(
    'GET',
    `/turmas/${id(turmaId)}/objetivos${consulta({ periodoId, disciplinaId })}`,
  );

export interface CriarObjetivoItem {
  descricao: string;
  referencia?: string;
}

/** Conteúdo diário (data + aula) ao qual o objetivo nasce vinculado. */
export interface ConteudoRef {
  data: string;
  ordem: number;
}

/**
 * Cria um ou vários objetivos (RF-OBJ-06). Com `conteudo`, eles nascem vinculados
 * a esse conteúdo diário, na mesma transação. Retorna 201 com a lista criada.
 */
export const criarObjetivos = (
  turmaId: string,
  periodoId: string,
  disciplinaId: string,
  objetivos: CriarObjetivoItem[],
  conteudo?: ConteudoRef,
): Promise<ObjetivoTurma[]> =>
  requisitar<ObjetivoTurma[]>('POST', `/turmas/${id(turmaId)}/objetivos`, {
    periodoId,
    disciplinaId,
    objetivos,
    ...(conteudo ? { conteudo } : {}),
  });

export interface EditarObjetivoReq {
  descricao?: string;
  referencia?: string;
  ordem?: number;
}

/** Edita descrição, referência ou ordem de um objetivo (RF-OBJ-03, RF-OBJ-04). */
export const editarObjetivo = (
  objetivoId: string,
  dados: EditarObjetivoReq,
): Promise<ObjetivoTurma> =>
  requisitar<ObjetivoTurma>('PATCH', `/objetivos/${id(objetivoId)}`, dados);

/** Desativa o objetivo (RF-OBJ-05). Retorna 204. */
export const desativarObjetivo = (objetivoId: string): Promise<undefined> =>
  requisitar<undefined>('DELETE', `/objetivos/${id(objetivoId)}`);

/** Reativa o objetivo desativado (RF-OBJ-05 — reabertura). */
export const reativarObjetivo = (objetivoId: string): Promise<ObjetivoTurma> =>
  requisitar<ObjetivoTurma>('PATCH', `/objetivos/${id(objetivoId)}`, { ativo: true });

// ---------- Fechamento (RN-05, H-503) ----------

/** Consulta o estado do fechamento e lista as pendências NAV. */
export const consultarPendenciasFechamento = (
  turmaId: string,
  periodoId: string,
  disciplinaId: string,
): Promise<PendenciasFechamento> =>
  requisitar<PendenciasFechamento>(
    'GET',
    `/turmas/${id(turmaId)}/fechamento${consulta({ periodoId, disciplinaId })}`,
  );

/** Executa o fechamento. Só aceito quando pendenciasNAV está vazio. Retorna 201. */
export const fecharPeriodo = (
  turmaId: string,
  periodoId: string,
  disciplinaId: string,
): Promise<ResultadoFechamento> =>
  requisitar<ResultadoFechamento>('POST', `/turmas/${id(turmaId)}/fechamento`, {
    periodoId,
    disciplinaId,
  });

/** Reabre o bimestre — exige perfil coordenação ou administrador (RN-05, item 5). Retorna 204. */
export const reabrirPeriodo = (turmaId: string, fechamentoId: string): Promise<undefined> =>
  requisitar<undefined>('DELETE', `/turmas/${id(turmaId)}/fechamento/${id(fechamentoId)}`);
