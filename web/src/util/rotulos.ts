import type { Organizacao, Turno } from '../api/tipos';

export const ROTULO_TURNO: Record<Turno, string> = {
  manha: 'Manhã',
  tarde: 'Tarde',
  integral: 'Integral',
};

/** Rótulo curto da organização da turma (ADR-0014), para tabelas. */
export const ROTULO_ORGANIZACAO: Record<Organizacao, string> = {
  unidocente: 'Com regente',
  por_disciplina: 'Por disciplina',
};
