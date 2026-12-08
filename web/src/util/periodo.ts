// Nome do período, provisório até o M10/M11 (o nome virá do perfil regional): com 4 períodos
// é "bimestre" (Brasil), nos demais, "período". Convenção herdada da T14 (administração).

/** "bimestre" com 4 períodos, "período" nos demais. */
export function nomePeriodo(total: number): string {
  return total === 4 ? 'bimestre' : 'período';
}

/** "2º bimestre" ou "2º período". */
export function ordinalPeriodo(numero: number, total: number): string {
  return `${numero}º ${nomePeriodo(total)}`;
}
