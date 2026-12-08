// Dados de teste para o M3 (objetivos e avaliação).
import { perfilBrasil } from './dadosM8';
import type {
  AlunoGrade,
  AvaliacaoGravada,
  FechamentoInfo,
  GradeAvaliacaoM3,
  GradeObjetivos,
  NotaAluno,
  ObjetivoTurma,
  PendenciasFechamento,
  Referencia,
  ResultadoGravarAvaliacoes,
  TaxaObjetivo,
} from '../api/tipos';

export const DISCIPLINA_MAT: Referencia = { id: 'd-mat', nome: 'Matemática' };
export const PERIODO_1 = { id: 'b-1', numero: 1 };
export const ANO_LETIVO_2026 = { id: 'al-2026', ano: 2026 };

export const OBJETIVOS: ObjetivoTurma[] = [
  {
    id: 'obj-1',
    descricao: 'Resolver equações de 1º grau',
    referencia: 'MAT-01',
    ordem: 1,
    ativo: true,
    totalAvaliacoes: { atingidos: 10, naoAtingidos: 2, naoAvaliados: 0 },
    taxaExito: 10 / 12,
    criadoPor: { id: 'u-1', nome: 'Laura Silva' },
    criadoEm: '2026-03-01T10:00:00-03:00',
  },
  {
    id: 'obj-2',
    descricao: 'Identificar funções do 1º grau',
    referencia: 'MAT-02',
    ordem: 2,
    ativo: true,
    totalAvaliacoes: { atingidos: 8, naoAtingidos: 4, naoAvaliados: 0 },
    taxaExito: 8 / 12,
    criadoPor: { id: 'u-1', nome: 'Laura Silva' },
    criadoEm: '2026-03-01T10:00:00-03:00',
  },
  {
    id: 'obj-3',
    descricao: 'Objetivo inativo',
    ordem: 3,
    ativo: false,
    totalAvaliacoes: { atingidos: 0, naoAtingidos: 0, naoAvaliados: 12 },
    taxaExito: null,
    criadoPor: { id: 'u-1', nome: 'Laura Silva' },
    criadoEm: '2026-03-01T10:00:00-03:00',
  },
];

export const ALUNOS_GRADE: AlunoGrade[] = [
  { id: 'a-1', numero: 1, nome: 'Alice Prado', ativo: true },
  { id: 'a-2', numero: 2, nome: 'Bruno Lima', ativo: true },
  { id: 'a-3', numero: 3, nome: 'Carla Melo', ativo: true },
];

export const AVALIACOES_INICIAIS: AvaliacaoGravada[] = [
  { objetivoTurmaId: 'obj-1', alunoId: 'a-1', estado: 'A' },
  { objetivoTurmaId: 'obj-1', alunoId: 'a-2', estado: 'NA' },
  { objetivoTurmaId: 'obj-2', alunoId: 'a-1', estado: 'A' },
];

export const NOTAS_POR_ALUNO: NotaAluno[] = [
  { alunoId: 'a-1', nota: '10', atingidos: 2, avaliados: 2, cadastrados: 2 },
  { alunoId: 'a-2', nota: '0', atingidos: 0, avaliados: 1, cadastrados: 2 },
  { alunoId: 'a-3', nota: null, atingidos: 0, avaliados: 0, cadastrados: 2 },
];

export const TAXAS_POR_OBJETIVO: TaxaObjetivo[] = [
  { objetivoTurmaId: 'obj-1', atingidos: 1, avaliados: 2, cadastrados: 3 },
  { objetivoTurmaId: 'obj-2', atingidos: 1, avaliados: 1, cadastrados: 3 },
];

export const FECHAMENTO_ABERTO: FechamentoInfo = {
  id: 'fech-1',
  situacao: 'aberto',
};

export const FECHAMENTO_FECHADO: FechamentoInfo = {
  id: 'fech-1',
  situacao: 'fechado',
  fechadoPor: { id: 'u-1', nome: 'Laura Silva' },
  fechadoEm: '2026-06-30T17:00:00-03:00',
};

export function gradeObjetivos(extras: Partial<GradeObjetivos> = {}): GradeObjetivos {
  return {
    disciplina: DISCIPLINA_MAT,
    periodo: PERIODO_1,
    fechamento: null,
    objetivos: OBJETIVOS,
    totais: { ativos: 2, cadastrados: 3 },
    ...extras,
  };
}

export function gradeAvaliacao(extras: Partial<GradeAvaliacaoM3> = {}): GradeAvaliacaoM3 {
  return {
    disciplina: DISCIPLINA_MAT,
    periodo: PERIODO_1,
    fechamento: null,
    criterio: 'cadastrados',
    objetivos: OBJETIVOS.filter((o) => o.ativo),
    alunos: ALUNOS_GRADE,
    avaliacoes: AVALIACOES_INICIAIS,
    notasPorAluno: NOTAS_POR_ALUNO,
    taxaPorObjetivo: TAXAS_POR_OBJETIVO,
    perfil: perfilBrasil(),
    ...extras,
  };
}

export function resultadoGravar(): ResultadoGravarAvaliacoes {
  return {
    notasPorAluno: NOTAS_POR_ALUNO,
    taxaPorObjetivo: TAXAS_POR_OBJETIVO,
  };
}

export const PENDENCIAS_COM_NAV: PendenciasFechamento = {
  situacao: 'aberto',
  pendenciasNAV: [
    {
      objetivoId: 'obj-1',
      descricao: 'Resolver equações de 1º grau',
      alunosNAV: [{ id: 'a-3', numero: 3, nome: 'Carla Melo' }],
    },
  ],
  totais: { cadastrados: 2, avaliados: 1, comNAV: 1 },
};

export const PENDENCIAS_SEM_NAV: PendenciasFechamento = {
  situacao: 'aberto',
  pendenciasNAV: [],
  totais: { cadastrados: 2, avaliados: 2, comNAV: 0 },
};
