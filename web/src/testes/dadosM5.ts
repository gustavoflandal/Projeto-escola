// Dados de teste para o M5 (médias, boletim e alertas), no formato do servidor com o M8:
// notas como texto decimal, `perfil` e memória de cálculo.
import type { QuadroTurma, DadosBoletim, Alerta, RespostaAlertas } from '../api/tipos';
import { celulaDeTeste, memoriaBrasil, perfilBrasil } from './dadosM8';

// ---- Quadro de médias ----

export function quadroTurma(extras: Partial<QuadroTurma> = {}): QuadroTurma {
  return {
    turmaId: 't1',
    anoLetivo: 2026,
    criterioUsado: 'cadastrados',
    perfil: perfilBrasil(),
    alunos: [
      {
        id: 'a-1',
        nome: 'Ana Lima',
        numero: 1,
        frequenciaTotal: '96',
        faltasTotais: 3,
        faltasJustificadasTotais: 0,
        disciplinas: [
          celulaDeTeste({
            id: 'd-mat',
            nome: 'Matemática',
            notas: ['7.4', '8.2', null, null],
            mediaAnual: '7.8',
            mediaCalculada: '7.8',
            faltasAnuais: 2,
            frequenciaAnual: '95',
          }),
          celulaDeTeste({
            id: 'd-por',
            nome: 'Português',
            notas: ['6', '7.5', null, null],
            mediaAnual: '6.8',
            mediaCalculada: '6.8',
            faltasAnuais: 1,
            frequenciaAnual: '97',
          }),
        ],
      },
      {
        id: 'a-2',
        nome: 'Bruno Costa',
        numero: 2,
        frequenciaTotal: null,
        faltasTotais: 0,
        faltasJustificadasTotais: 0,
        disciplinas: [
          celulaDeTeste({
            id: 'd-mat',
            nome: 'Matemática',
            notas: [null, null, null, null],
            mediaAnual: null,
            mediaCalculada: null,
            frequenciaAnual: null,
            resultado: 'sem_dados',
          }),
          celulaDeTeste({
            id: 'd-por',
            nome: 'Português',
            notas: ['8', '9', null, null],
            mediaAnual: '8.5',
            mediaCalculada: '8.5',
            resultado: 'aprovado',
          }),
        ],
      },
    ],
    ...extras,
  };
}

// ---- Boletim individual ----

const SEM_FALTAS = { total: 0, justificadas: 0 };

export function boletimAluno(extras: Partial<DadosBoletim> = {}): DadosBoletim {
  return {
    escola: { nome: 'Escola Municipal Alcance', endereco: 'Rua das Flores, 123' },
    anoLetivo: 2026,
    turma: '4º B',
    aluno: {
      id: 'a-1',
      numero: 7,
      nome: 'Maria Souza',
      dataNascimento: '2016-03-12',
    },
    responsavelPrincipal: 'João Souza',
    disciplinas: [
      {
        id: 'd-mat',
        nome: 'Matemática',
        area: 'Ciências Exatas',
        ordem: 1,
        notas: ['7.4', '8.2', null, null],
        mediaAnual: '7.8',
        mediaCalculada: '7.8',
        conceitoFinal: '',
        abaixoNota: false,
        abaixoFrequencia: false,
        ajuste: null,
        faltas: [
          { total: 2, justificadas: 0 },
          { total: 1, justificadas: 1 },
          SEM_FALTAS,
          SEM_FALTAS,
        ],
        faltasAnuais: 3,
        faltasJustificadasAnuais: 1,
        frequenciaAnual: '92.5',
        resultado: 'em_curso',
      },
      {
        id: 'd-por',
        nome: 'Português',
        area: 'Linguagens',
        ordem: 2,
        notas: [null, null, null, null],
        mediaAnual: null,
        mediaCalculada: null,
        conceitoFinal: '',
        abaixoNota: false,
        abaixoFrequencia: false,
        ajuste: null,
        faltas: [SEM_FALTAS, SEM_FALTAS, SEM_FALTAS, SEM_FALTAS],
        faltasAnuais: 0,
        faltasJustificadasAnuais: 0,
        frequenciaAnual: null,
        resultado: 'sem_dados',
      },
    ],
    faltasAnuais: 5,
    faltasJustificadasAnuais: 2,
    frequenciaAnual: '87.5',
    frequenciaPorDisciplina: false,
    resultado: 'em_curso',
    criterioUsado: 'cadastrados',
    perfil: perfilBrasil(),
    memoriaCalculo: memoriaBrasil(),
    ...extras,
  };
}

// ---- Alertas ----

export const ALERTAS_EXEMPLO: Alerta[] = [
  {
    tipo: 'conteudo_nao_aplicado',
    severidade: 'alta',
    descricao: "Conteúdo 'Classificação proparoxítona' não aplicado",
    linkAcao: '/conteudo?turma=t1&data=2026-03-16',
  },
  {
    tipo: 'frequencia_em_risco',
    severidade: 'alta',
    descricao: 'Maria (nº 3): frequência acumulada de 72.0%',
    linkAcao: '/chamada?turma=t1',
    aluno: { id: 'a3', numero: 3, nome: 'Maria' },
    frequencia: '72.0',
  },
  {
    tipo: 'cobertura_baixa',
    severidade: 'media',
    descricao: 'Matemática com 45% de objetivos avaliados a 14 dias do fim do bimestre',
    linkAcao: '/avaliacao?turma=t1&disciplina=d-mat',
  },
];

export function respostaAlertas(
  alertas: Alerta[] = ALERTAS_EXEMPLO,
  frequenciaEmRiscoForaDaLista = 0,
): RespostaAlertas {
  return { alertas, frequenciaEmRiscoForaDaLista };
}
