import { describe, expect, it } from 'vitest';
import { formatarNota } from './formato';
import { nomePeriodo, ordinalPeriodo } from './periodo';

describe('formatarNota (texto decimal do servidor)', () => {
  it('troca o ponto pela vírgula e completa as casas do perfil', () => {
    expect(formatarNota('7.5', 1)).toBe('7,5');
    expect(formatarNota('6', 1)).toBe('6,0');
    expect(formatarNota('10', 2)).toBe('10,00');
    expect(formatarNota('0', 1)).toBe('0,0');
  });

  it('nunca arredonda nem corta o que o servidor mandou', () => {
    expect(formatarNota('6.95', 1)).toBe('6,95');
    expect(formatarNota('7.45', 1)).toBe('7,45');
    expect(formatarNota('3.3', 0)).toBe('3,3');
  });

  it('nota nula, vazia ou que não é decimal vira "—", nunca zero', () => {
    expect(formatarNota(null, 1)).toBe('—');
    expect(formatarNota(undefined, 1)).toBe('—');
    expect(formatarNota('', 1)).toBe('—');
    expect(formatarNota('abc', 1)).toBe('—');
    expect(formatarNota('1e3', 1)).toBe('—');
  });
});

describe('nome do período (provisório até o M10/M11)', () => {
  it('"bimestre" com 4 períodos e "período" nos demais', () => {
    expect(nomePeriodo(4)).toBe('bimestre');
    expect(nomePeriodo(3)).toBe('período');
    expect(nomePeriodo(6)).toBe('período');
    expect(ordinalPeriodo(2, 4)).toBe('2º bimestre');
    expect(ordinalPeriodo(5, 6)).toBe('5º período');
  });
});
