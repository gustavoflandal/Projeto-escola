import { describe, expect, it } from 'vitest';
import { emCentesimos, paraTextoDaApi, somaEmTexto, temCasasDemais } from './centesimos';

describe('emCentesimos', () => {
  it.each([
    ['8,5', 850],
    ['8.50', 850],
    ['10', 1000],
    ['0', 0],
    ['0,05', 5],
    [' 7,25 ', 725],
  ])('lê %s como %s', (texto, esperado) => {
    expect(emCentesimos(texto)).toBe(esperado);
  });

  it.each(['', 'abc', '-1', '8,555', '8,', ',5', '1e3'])('recusa %j', (texto) => {
    expect(emCentesimos(texto)).toBeNull();
  });

  it('compara em inteiros: 10,01 passa de 10 sem ponto flutuante', () => {
    expect((emCentesimos('10,01') ?? 0) > (emCentesimos('10') ?? 0)).toBe(true);
    expect(emCentesimos('0,1') !== null && (emCentesimos('0,1') ?? 0) + (emCentesimos('0,2') ?? 0)).toBe(30);
  });
});

describe('outros', () => {
  it('detecta casas demais', () => {
    expect(temCasasDemais('8,555')).toBe(true);
    expect(temCasasDemais('8,55')).toBe(false);
    expect(temCasasDemais('abc')).toBe(false);
  });
  it('troca a vírgula pelo ponto', () => {
    expect(paraTextoDaApi(' 8,5 ')).toBe('8.5');
  });
  it('soma os pesos em texto', () => {
    expect(somaEmTexto('0,3', '0,7')).toBe('1,00');
    expect(somaEmTexto('0,3', '0,6')).toBe('0,90');
    expect(somaEmTexto('x', '0,6')).toBeNull();
  });
});
