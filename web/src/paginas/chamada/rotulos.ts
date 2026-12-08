import type { Referencia, SituacaoChamada } from '../../api/tipos';

export const ROTULO_SITUACAO: Readonly<Record<SituacaoChamada, string>> = {
  pendente: 'Chamada não lançada',
  parcial: 'Chamada parcial',
  completa: 'Chamada completa',
};

/**
 * "2ª aula · Matemática" (turma por disciplina); a aula extra (D-25) leva a marca por escrito:
 * "6ª aula extra · Matemática".
 */
export function rotuloAula(aula: {
  ordem: number;
  disciplina: Referencia | null;
  extra?: boolean | undefined;
}): string {
  const base = `${aula.ordem}ª aula${aula.extra === true ? ' extra' : ''}`;
  return aula.disciplina ? `${base} · ${aula.disciplina.nome}` : base;
}
