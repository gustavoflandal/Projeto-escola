// Cliente do ajuste da nota final pelo professor (M8, contrato 10.6; D-43).
import { requisitar } from './cliente';
import type { CelulaDisciplina, CorpoAjusteNota } from './tipos';

const id = (valor: string) => encodeURIComponent(valor);

const caminho = (turmaId: string, alunoId: string, disciplinaId: string) =>
  `/turmas/${id(turmaId)}/alunos/${id(alunoId)}/disciplinas/${id(disciplinaId)}/ajuste-nota-final`;

/**
 * Lança ou altera o ajuste. O texto da nota vai como foi digitado (com ponto decimal): o servidor
 * confere as casas, o intervalo e a escala. Devolve a célula da disciplina, no formato do quadro.
 */
export const ajustarNotaFinal = (
  turmaId: string,
  alunoId: string,
  disciplinaId: string,
  corpo: CorpoAjusteNota,
): Promise<CelulaDisciplina> =>
  requisitar<CelulaDisciplina>('PUT', caminho(turmaId, alunoId, disciplinaId), corpo);

/** Retira o ajuste (204). A nota calculada volta a valer. */
export const retirarAjusteNotaFinal = (
  turmaId: string,
  alunoId: string,
  disciplinaId: string,
): Promise<undefined> =>
  requisitar<undefined>('DELETE', caminho(turmaId, alunoId, disciplinaId));
