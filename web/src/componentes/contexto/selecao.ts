// Seleção de contexto (turma, período, disciplina) — H-010.
// A URL é a fonte da verdade; o localStorage lembra a última escolha para as
// telas que forem abertas sem parâmetros.
import type { TurmaResumo } from '../../api/sessao';

/** Número do período no ano letivo: de 1 a 6 (o ano tem de 2 a 6 períodos, M8). */
export type Periodo = 1 | 2 | 3 | 4 | 5 | 6;

export interface Selecao {
  turma: string | null;
  periodo: Periodo | null;
  disciplina: string | null;
}

export const SELECAO_VAZIA: Selecao = { turma: null, periodo: null, disciplina: null };
export const PERIODOS: readonly Periodo[] = [1, 2, 3, 4, 5, 6];
export const CHAVES_URL = ['turma', 'periodo', 'disciplina'] as const;
const CHAVE_ARMAZENAMENTO = 'alcance.contexto';

function lerPeriodo(valor: unknown): Periodo | null {
  const numero = typeof valor === 'string' ? Number(valor) : valor;
  return numero === 1 || numero === 2 || numero === 3 || numero === 4 || numero === 5 || numero === 6
    ? numero
    : null;
}

function lerTexto(valor: unknown): string | null {
  return typeof valor === 'string' && valor.trim() !== '' ? valor : null;
}

export function urlTemSelecao(params: URLSearchParams): boolean {
  return CHAVES_URL.some((chave) => params.has(chave));
}

export function lerDaUrl(params: URLSearchParams): Selecao {
  return {
    turma: lerTexto(params.get('turma')),
    periodo: lerPeriodo(params.get('periodo')),
    disciplina: lerTexto(params.get('disciplina')),
  };
}

export function lerArmazenada(): Selecao {
  try {
    const bruto = window.localStorage.getItem(CHAVE_ARMAZENAMENTO);
    if (!bruto) return SELECAO_VAZIA;
    const dados = JSON.parse(bruto) as Record<string, unknown>;
    return {
      turma: lerTexto(dados.turma),
      periodo: lerPeriodo(dados.periodo),
      disciplina: lerTexto(dados.disciplina),
    };
  } catch {
    return SELECAO_VAZIA;
  }
}

export function salvarArmazenada(selecao: Selecao): void {
  try {
    window.localStorage.setItem(CHAVE_ARMAZENAMENTO, JSON.stringify(selecao));
  } catch {
    // Sem armazenamento local: a escolha continua valendo pela URL.
  }
}

/** Descarta o que não pertence às turmas do usuário. Sem turma, nada mais vale. */
export function validar(selecao: Selecao, turmas: readonly TurmaResumo[]): Selecao {
  const turma = turmas.find((t) => t.id === selecao.turma);
  if (!turma) return SELECAO_VAZIA;
  const disciplinas = turma.disciplinas ?? [];
  const disciplina = disciplinas.some((d) => d.id === selecao.disciplina)
    ? selecao.disciplina
    : null;
  return { turma: turma.id, periodo: selecao.periodo, disciplina };
}

export function mesmaSelecao(a: Selecao, b: Selecao): boolean {
  return a.turma === b.turma && a.periodo === b.periodo && a.disciplina === b.disciplina;
}

/** Devolve novos parâmetros com a seleção aplicada, preservando os demais. */
export function aplicarNaUrl(params: URLSearchParams, selecao: Selecao): URLSearchParams {
  const novos = new URLSearchParams(params);
  for (const chave of CHAVES_URL) {
    const valor = selecao[chave];
    if (valor === null) novos.delete(chave);
    else novos.set(chave, String(valor));
  }
  return novos;
}
