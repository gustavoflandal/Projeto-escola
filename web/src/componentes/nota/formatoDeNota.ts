import type { NotaTexto, PerfilResumo } from '../../api/tipos';
import { formatarNota } from '../../util/formato';

export interface ValorExibido {
  /** O que vai em destaque: o número ou, com a expressão "conceito", o conceito. */
  principal: string;
  /** O conceito ao lado do número (expressão "numero_e_conceito"); vazio nos demais casos. */
  secundario: string;
}

/**
 * Escolhe o que mostrar de uma nota conforme a expressão do perfil: número, conceito ou os dois.
 * Só formata o texto que o servidor mandou; nota nula vira "—", nunca "0".
 */
export function valorExibido(
  nota: NotaTexto | null,
  conceito: string | undefined,
  expressao: PerfilResumo['expressao'],
  casas: number,
): ValorExibido {
  const numero = formatarNota(nota, casas);
  const rotulo = conceito ?? '';
  if (expressao === 'conceito') return { principal: rotulo === '' ? '—' : rotulo, secundario: '' };
  if (expressao === 'numero_e_conceito') return { principal: numero, secundario: rotulo };
  return { principal: numero, secundario: '' };
}

/** O mesmo valor numa linha só, para nomes acessíveis ("7,5 (Bom)"). */
export function textoDoValor(valor: ValorExibido): string {
  return valor.secundario === '' ? valor.principal : `${valor.principal} (${valor.secundario})`;
}
