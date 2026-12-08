// Dados de apoio dos testes do M2 (chamada, conteúdo, grade horária), no formato do contrato.
import type {
  AlunoChamada,
  AulaChamada,
  ChamadaDoDia,
  EstadoPresenca,
  Marcacao,
} from '../api/tipos';
import { turmaResumo } from './servidorFalso';

export const ALUNOS_CHAMADA: AlunoChamada[] = [
  { id: 'a1', numero: 1, nome: 'Alice Prado' },
  { id: 'a2', numero: 2, nome: 'Bruno Lima' },
  { id: 'a3', numero: 3, nome: 'Carla Dias' },
];

export const REGENTE_REF = { id: 'u-dani', nome: 'Danielle Regente' };

/** Contagens a partir das marcações, só para montar respostas falsas do servidor. */
export function totaisDe(marcacoes: Marcacao[], alunos = ALUNOS_CHAMADA.length) {
  const conta = (e: EstadoPresenca) => marcacoes.filter((m) => m.estado === e).length;
  return {
    presentes: conta('P'),
    faltas: conta('F'),
    justificadas: conta('FJ'),
    semMarcacao: alunos - marcacoes.length,
  };
}

export function aula(extras: Partial<AulaChamada> = {}): AulaChamada {
  const marcacoes = extras.marcacoes ?? [];
  return {
    ordem: 1,
    disciplina: null,
    professor: REGENTE_REF,
    lancar: true,
    situacao: marcacoes.length === 0 ? 'pendente' : 'parcial',
    marcacoes,
    totais: totaisDe(marcacoes),
    conteudo: null,
    extra: false,
    ...extras,
  };
}

export function diaDaChamada(extras: Partial<ChamadaDoDia> = {}): ChamadaDoDia {
  return {
    data: '2026-03-16',
    periodo: 1,
    diaLetivo: { cadastrado: true, letivo: true, motivoNaoLetivo: null },
    alunos: ALUNOS_CHAMADA,
    aulas: [aula()],
    ...extras,
  };
}

export const MATEMATICA = { id: 'd-mat', nome: 'Matemática' };
export const PORTUGUES = { id: 'd-por', nome: 'Língua Portuguesa' };

/** Turma por disciplina (7ºA) no resumo de GET /eu. */
export function turma7A(disciplinas = [MATEMATICA], extras: Partial<{ gerir: boolean }> = {}) {
  return {
    ...turmaResumo(false, disciplinas, { organizacao: 'por_disciplina', gerir: false, ...extras }),
    id: 't7',
    nome: '7ºA',
  };
}

/**
 * Simula o PUT da chamada: aplica as marcações recebidas sobre `atuais` e devolve a aula
 * com as contagens, como o servidor faria. Atualiza `atuais` (o "banco").
 */
export function servidorDeChamada(atuais: Marcacao[], base: Partial<AulaChamada> = {}) {
  return (corpo: unknown) => {
    const { marcacoes } = corpo as {
      marcacoes: { alunoId: string; estado: EstadoPresenca; justificativa?: string }[];
    };
    for (const m of marcacoes) {
      const i = atuais.findIndex((x) => x.alunoId === m.alunoId);
      const nova = {
        alunoId: m.alunoId,
        estado: m.estado,
        justificativa: m.estado === 'FJ' ? (m.justificativa ?? null) : null,
      };
      if (i >= 0) atuais[i] = nova;
      else atuais.push(nova);
    }
    return {
      corpo: aula({
        ...base,
        marcacoes: [...atuais],
        situacao: atuais.length === ALUNOS_CHAMADA.length ? 'completa' : 'parcial',
      }),
    };
  };
}
