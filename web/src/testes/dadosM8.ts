// Dados de teste do M8: o bloco `perfil` e os campos novos das notas (contrato M8, 10.7).
// As notas de aluno são texto decimal, como o servidor as manda.
import type {
  AjusteNotaFinal,
  CelulaDisciplina,
  MemoriaCalculo,
  PerfilResumo,
} from '../api/tipos';

export function perfilBrasil(extras: Partial<PerfilResumo> = {}): PerfilResumo {
  return {
    versao: 1,
    escala: { minima: 0, maxima: 10, casasDecimais: 1 },
    notaAprovacao: 6,
    baseAprovacao: 'exibida',
    frequenciaMinima: 75,
    expressao: 'numero',
    conceitos: [],
    mediaFinal: 'simples',
    ajusteNotaFinal: 'desligado',
    quantidadePeriodos: 4,
    ...extras,
  };
}

export function memoriaBrasil(extras: Partial<MemoriaCalculo> = {}): MemoriaCalculo {
  return {
    perfilVersao: 1,
    escala: { minima: '0', maxima: '10', casasDecimais: 1 },
    conversao: { forma: 'proporcional', faixas: [] },
    criterioDenominador: 'cadastrados',
    criterioMediaAnual: 'nota_exata',
    mediaFinal: 'simples',
    baseAprovacao: 'exibida',
    notaAprovacao: '6',
    ...extras,
  };
}

export function ajusteDeTeste(extras: Partial<AjusteNotaFinal> = {}): AjusteNotaFinal {
  return {
    nota: '7',
    notaCalculadaNoAjuste: '6',
    justificativa: 'Trajetória de recuperação no 2º semestre.',
    ajustadoPor: { id: 'u-prof', nome: 'Laura Silva' },
    ajustadoEm: '2027-03-09T10:00:00-03:00',
    valido: true,
    ...extras,
  };
}

/** Célula de disciplina do quadro com os campos novos nos valores neutros (sem ajuste). */
export function celulaDeTeste(extras: Partial<CelulaDisciplina> = {}): CelulaDisciplina {
  return {
    id: 'd-mat',
    nome: 'Matemática',
    notas: ['7.4', '8.2', null, null],
    mediaAnual: '7.8',
    mediaCalculada: '7.8',
    conceitoFinal: '',
    abaixoNota: false,
    abaixoFrequencia: false,
    ajuste: null,
    podeAjustar: null,
    faltasAnuais: 0,
    faltasJustificadasAnuais: 0,
    frequenciaAnual: '100',
    resultado: 'em_curso',
    ...extras,
  };
}
