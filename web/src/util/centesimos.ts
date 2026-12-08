// Leitura de valores digitados em centésimos inteiros (sem ponto flutuante; regra 4 do CLAUDE.md).
// Serve só para conferir a entrada no campo (RF-NOT-06): o servidor é a autoridade (contrato M9, 3.3).
// Nenhuma nota é calculada aqui.

/** "8,5" ou "8.50" → 850. Mais de 2 casas, negativo ou texto que não é número → null. */
export function emCentesimos(texto: string): number | null {
  const m = /^(\d{1,9})(?:[.,](\d{1,2}))?$/.exec(texto.trim());
  if (!m) return null;
  const inteira = m[1] ?? '0';
  const fracao = (m[2] ?? '').padEnd(2, '0');
  return Number(inteira) * 100 + Number(fracao);
}

/** O texto tem mais de 2 casas decimais, mas é um número (para a mensagem certa). */
export function temCasasDemais(texto: string): boolean {
  return /^\d{1,9}[.,]\d{3,}$/.test(texto.trim());
}

/** Texto digitado → texto decimal da API ("8,5" → "8.5"); só troca o separador. */
export function paraTextoDaApi(texto: string): string {
  return texto.trim().replace(',', '.');
}

/** Soma de dois pesos em centésimos, só para o texto "soma 1,00" do formulário de modalidade. */
export function somaEmTexto(a: string, b: string): string | null {
  const x = emCentesimos(a);
  const y = emCentesimos(b);
  if (x === null || y === null) return null;
  const total = x + y;
  return `${Math.floor(total / 100)},${String(total % 100).padStart(2, '0')}`;
}
