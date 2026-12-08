// Dados de teste do M9a, nos formatos da seção 9 do contrato (docs/arquitetura/marcos/m9-avaliacao-por-prova.md).
// As médias e percentuais são valores que nenhuma conta local reproduziria: o React só mostra o que vem.
import type {
  GradeNotas,
  Instrumento,
  ListaInstrumentos,
  ModalidadesDaDisciplina,
} from '../api/notas';
import { perfilBrasil } from './dadosM8';

export const ANOS_M9 = {
  corpo: [
    {
      id: 'al-2026',
      ano: 2026,
      periodos: [
        { id: 'b-1', numero: 1, inicio: '2026-02-01', fim: '2026-04-30', diasPrevistos: 50 },
        { id: 'b-2', numero: 2, inicio: '2026-05-01', fim: '2026-07-15', diasPrevistos: 50 },
      ],
    },
  ],
};

export function modalidadesM9(extras: Partial<ModalidadesDaDisciplina> = {}): ModalidadesDaDisciplina {
  return {
    disciplina: { id: 'd-mat', nome: 'Matemática' },
    permitidas: ['objetivos', 'notas', 'mista'],
    padrao: 'objetivos',
    periodos: [
      {
        periodoId: 'b-1',
        numero: 1,
        modalidade: 'notas',
        pesos: null,
        origem: 'definida',
        fechado: false,
        temLancamento: true,
        podeAlterarModalidade: false,
        podeAlterarPesos: false,
      },
      {
        periodoId: 'b-2',
        numero: 2,
        modalidade: 'objetivos',
        pesos: null,
        origem: 'padrao',
        fechado: false,
        temLancamento: false,
        podeAlterarModalidade: true,
        // O servidor só libera os pesos de um período que já é mista (contrato 9.1).
        podeAlterarPesos: false,
      },
    ],
    ...extras,
  };
}

export function instrumentoM9(extras: Partial<Instrumento> = {}): Instrumento {
  return {
    id: 'i-1',
    tipo: 'prova',
    referencia: 'P1',
    descricao: 'Frações e decimais',
    data: '2026-03-10',
    peso: '2',
    valorMaximo: '10',
    politicaAusencia: 'fora',
    ativo: true,
    totais: { lancados: 25, ausentes: 2, dispensados: 0, pendentes: 1 },
    aplicado: true,
    ...extras,
  };
}

export function listaInstrumentos(extras: Partial<ListaInstrumentos> = {}): ListaInstrumentos {
  return {
    modalidade: 'notas',
    fechado: false,
    fechamento: null,
    perfil: { escala: { minima: 0, maxima: 10, casasDecimais: 1 } },
    instrumentos: [
      instrumentoM9(),
      instrumentoM9({
        id: 'i-2',
        tipo: 'trabalho',
        referencia: 'T1',
        descricao: 'Maquete da cidade',
        data: '2026-04-02',
        peso: '1',
        valorMaximo: '100',
        politicaAusencia: 'zero',
        totais: { lancados: 0, ausentes: 0, dispensados: 0, pendentes: 3 },
        aplicado: false,
      }),
    ],
    ...extras,
  };
}

/** Grade de notas: 3 alunos × 2 instrumentos (P1 vale 10, P2 vale 100 com ausência valendo zero). */
export function gradeNotas(extras: Partial<GradeNotas> = {}): GradeNotas {
  return {
    disciplina: { id: 'd-mat', nome: 'Matemática' },
    periodo: { id: 'b-1', numero: 1 },
    composicao: { modalidade: 'notas', pesos: null },
    fechamento: null,
    perfil: { ...perfilBrasil(), conversao: 'proporcional' },
    instrumentos: [
      {
        id: 'i-1',
        tipo: 'prova',
        referencia: 'P1',
        descricao: 'Frações e decimais',
        data: '2026-03-10',
        peso: '2',
        valorMaximo: '10',
        politicaAusencia: 'fora',
      },
      {
        id: 'i-2',
        tipo: 'trabalho',
        referencia: 'T1',
        descricao: 'Maquete da cidade',
        data: '2026-04-02',
        peso: '1',
        valorMaximo: '100',
        politicaAusencia: 'zero',
      },
    ],
    alunos: [
      { id: 'a-1', numero: 1, nome: 'Alice Prado', ativo: true },
      { id: 'a-2', numero: 2, nome: 'Bruno Lima', ativo: true },
      { id: 'a-3', numero: 3, nome: 'Carla Melo', ativo: true },
    ],
    lancamentos: [
      { instrumentoId: 'i-1', alunoId: 'a-1', valor: '8.5', ausente: false, dispensado: false },
      { instrumentoId: 'i-1', alunoId: 'a-2', valor: null, ausente: true, dispensado: false },
      { instrumentoId: 'i-1', alunoId: 'a-3', valor: null, ausente: false, dispensado: true },
      { instrumentoId: 'i-2', alunoId: 'a-1', valor: '77', ausente: false, dispensado: false },
    ],
    mediasPorAluno: [
      {
        alunoId: 'a-1',
        // Valor que nenhuma conta local reproduz: o React exibe o que o servidor mandou.
        nota: '6.6',
        percentual: '66.3',
        instrumentosAvaliados: 2,
        instrumentosAplicados: 2,
        instrumentosPendentes: 0,
        ausencias: 0,
        dispensas: 0,
        composicaoReduzida: false,
        faixaUsada: null,
        parcelaObjetivos: null,
        parcelaNotas: { nota: '6.6', percentual: '66.3' },
        memoria: [
          { instrumentoId: 'i-1', situacao: 'avaliado', percentual: '85.0', peso: '2', entra: true },
          { instrumentoId: 'i-2', situacao: 'avaliado', percentual: '77.0', peso: '1', entra: true },
        ],
      },
      {
        alunoId: 'a-2',
        nota: null,
        percentual: null,
        instrumentosAvaliados: 0,
        instrumentosAplicados: 2,
        instrumentosPendentes: 1,
        ausencias: 1,
        dispensas: 0,
        composicaoReduzida: false,
        faixaUsada: null,
        parcelaObjetivos: null,
        parcelaNotas: { nota: null, percentual: null },
        memoria: [
          { instrumentoId: 'i-1', situacao: 'ausente_fora', percentual: null, peso: '2', entra: false },
          { instrumentoId: 'i-2', situacao: 'pendente', percentual: null, peso: '1', entra: false },
        ],
      },
      {
        alunoId: 'a-3',
        nota: null,
        percentual: null,
        instrumentosAvaliados: 0,
        instrumentosAplicados: 2,
        instrumentosPendentes: 1,
        ausencias: 0,
        dispensas: 1,
        composicaoReduzida: false,
        faixaUsada: null,
        parcelaObjetivos: null,
        parcelaNotas: { nota: null, percentual: null },
        memoria: [
          { instrumentoId: 'i-1', situacao: 'dispensado', percentual: null, peso: '2', entra: false },
          { instrumentoId: 'i-2', situacao: 'pendente', percentual: null, peso: '1', entra: false },
        ],
      },
    ],
    mediaPorInstrumento: [
      { instrumentoId: 'i-1', media: '6.8', lancados: 1, ausentes: 1, dispensados: 1, pendentes: 0, aplicado: true },
      { instrumentoId: 'i-2', media: '77.0', lancados: 1, ausentes: 0, dispensados: 0, pendentes: 2, aplicado: true },
    ],
    ...extras,
  };
}
