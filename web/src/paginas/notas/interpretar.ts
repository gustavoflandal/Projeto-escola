// Interpretação do texto digitado numa célula da grade de notas (RF-NOT-06).
// Só confere a entrada em centésimos inteiros, sem ponto flutuante; o servidor é a autoridade.
// Nenhuma nota é calculada aqui.
import { emCentesimos, paraTextoDaApi, temCasasDemais } from '../../util/centesimos';
import { formatarNota } from '../../util/formato';
import { T_NOTAS as T } from './textos';

export type Interpretacao =
  | { tipo: 'sem-mudanca' }
  | { tipo: 'valor'; valor: string }
  | { tipo: 'limpar' }
  | { tipo: 'erro'; mensagem: string };

interface Entrada {
  texto: string;
  /** O que a célula mostra agora (para saber se algo mudou). */
  exibido: string;
  /** Valor salvo da célula (texto decimal da API) ou null. */
  valorAtual: string | null;
  /** Valor máximo do instrumento (texto decimal da API). */
  maximo: string;
}

export function interpretarNota({ texto, exibido, valorAtual, maximo }: Entrada): Interpretacao {
  const digitado = texto.trim();
  if (digitado === exibido.trim()) return { tipo: 'sem-mudanca' };
  if (digitado === '') return { tipo: 'limpar' };
  const cent = emCentesimos(digitado);
  if (cent === null) {
    return { tipo: 'erro', mensagem: temCasasDemais(digitado) ? T.casasDemais : T.naoNumero };
  }
  const maxCent = emCentesimos(maximo);
  if (maxCent !== null && cent > maxCent) {
    return { tipo: 'erro', mensagem: T.maximo(formatarNota(maximo, 1)) };
  }
  if (valorAtual !== null && emCentesimos(valorAtual) === cent) return { tipo: 'sem-mudanca' };
  return { tipo: 'valor', valor: paraTextoDaApi(digitado) };
}
