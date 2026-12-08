// Cliente tipado das rotas do painel de performance pedagógica (M7a).
// Todos os números já chegam calculados e arredondados; os decimais vêm como string JSON.
import { requisitar } from './cliente';

export interface PeriodoResumido {
  id: string;
  numero: number;
}

export type SituacaoAluno =
  'em_curso' | 'aprovado' | 'reprovado_nota' | 'reprovado_frequencia' | 'sem_dados';

export interface ResumoPainel {
  turma: { id: string; nome: string };
  periodo: { id: string; numero: number; aberto: boolean };
  /** Escala do perfil efetivo; `notaMinima` é a nota de aprovação (o nome fica por compatibilidade). */
  escala: { minima: string; maxima: string; casasDecimais: number; notaMinima: string };
  situacao: {
    total: number;
    emCurso: number;
    aprovados: number;
    reprovados: number;
    semDados: number;
  };
  frequencia: {
    percentual: string | null;
    presencas: number;
    dias: number;
    faltas: number;
    justificadas: number;
  };
  objetivos: { atingidos: number; naoAtingidos: number; naoAvaliados: number };
  disciplinas: { id: string; nome: string; media: string | null; parcial: boolean }[];
  evolucao: {
    periodoNumero: number;
    aberto: boolean;
    disciplinas: { id: string; media: string | null; parcial: boolean }[];
  }[];
  alunos: {
    id: string;
    numero: number;
    nome: string;
    frequencia: string | null;
    cobertura: { avaliados: number; cadastrados: number };
    disciplinasAbaixo: number;
    situacao: SituacaoAluno;
    reprovadoEm: number;
    totalDisciplinas: number;
  }[];
}

/** Períodos do ano da turma escolhida. */
export const buscarPeriodosPainel = (turmaId: string): Promise<{ periodos: PeriodoResumido[] }> =>
  requisitar('GET', `/painel/periodos?${new URLSearchParams({ turmaId }).toString()}`);

export const buscarResumoPainel = (turmaId: string, periodoId: string): Promise<ResumoPainel> =>
  requisitar('GET', `/painel/resumo?${new URLSearchParams({ turmaId, periodoId }).toString()}`);
