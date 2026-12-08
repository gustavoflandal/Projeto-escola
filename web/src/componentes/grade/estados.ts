// Vocabulário dos estados do registro (docs/design/README.md, "Estados do registro").

export type EstadoAvaliacao = 'A' | 'NA' | 'NAV';
export type EstadoChamada = 'P' | 'F' | 'FJ';
/** `null` = chamada sem lançamento. */
export type EstadoCelula = EstadoAvaliacao | EstadoChamada | null;

export const NOME_ESTADO: Readonly<Record<EstadoAvaliacao | EstadoChamada, string>> = {
  A: 'Atingido',
  NA: 'Não atingido',
  NAV: 'Não avaliado',
  P: 'Presente',
  F: 'Falta',
  FJ: 'Falta justificada',
};

export const NOME_SEM_LANCAMENTO = 'Sem lançamento';

export function nomePorExtenso(estado: EstadoCelula): string {
  return estado === null ? NOME_SEM_LANCAMENTO : NOME_ESTADO[estado];
}

/** Ciclo fixo da avaliação: NAV → A → NA → NAV. */
export function proximoEstadoAvaliacao(estado: EstadoAvaliacao): EstadoAvaliacao {
  switch (estado) {
    case 'NAV':
      return 'A';
    case 'A':
      return 'NA';
    case 'NA':
      return 'NAV';
  }
}

const MODIFICADOR: Readonly<Record<EstadoAvaliacao | EstadoChamada, string>> = {
  A: 'atingido',
  NA: 'nao-atingido',
  NAV: 'nao-avaliado',
  P: 'presente',
  F: 'falta',
  FJ: 'falta-justificada',
};

/** Classe CSS do estado na célula (`celula-estado--falta`, `celula-estado--sem-lancamento`…). */
export function classeDoEstado(estado: EstadoCelula): string {
  return `celula-estado--${estado === null ? 'sem-lancamento' : MODIFICADOR[estado]}`;
}
