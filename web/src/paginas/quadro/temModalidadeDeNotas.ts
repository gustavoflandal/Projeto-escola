import type { CelulaDisciplina } from '../../api/tipos';

/** Algum período da célula é avaliado por notas ou misto (os valores existentes não mudam sem isso). */
export function temModalidadeDeNotas(celula: CelulaDisciplina): boolean {
  return (celula.modalidades ?? []).some((m) => m !== 'objetivos');
}
