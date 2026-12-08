import { describe, expect, it } from 'vitest';
import { interpretarNota } from './interpretar';

const base = { exibido: '', valorAtual: null, maximo: '10' };

describe('interpretarNota', () => {
  it('recusa 10,5 com máximo 10, em centésimos inteiros e sem chamar a API', () => {
    expect(interpretarNota({ ...base, texto: '10,5' })).toEqual({
      tipo: 'erro',
      mensagem: 'Máximo 10,0',
    });
  });

  it('aceita o próprio máximo e recusa 10,01', () => {
    expect(interpretarNota({ ...base, texto: '10' })).toEqual({ tipo: 'valor', valor: '10' });
    expect(interpretarNota({ ...base, texto: '10,01' }).tipo).toBe('erro');
  });

  it('recusa casas demais e texto que não é número', () => {
    expect(interpretarNota({ ...base, texto: '8,555' })).toEqual({
      tipo: 'erro',
      mensagem: 'Use no máximo 2 casas decimais.',
    });
    expect(interpretarNota({ ...base, texto: 'oito' }).tipo).toBe('erro');
    expect(interpretarNota({ ...base, texto: '-1' }).tipo).toBe('erro');
  });

  it('troca a vírgula pelo ponto no valor enviado', () => {
    expect(interpretarNota({ ...base, texto: '8,5' })).toEqual({ tipo: 'valor', valor: '8.5' });
  });

  it('campo apagado limpa a nota; texto igual ao exibido não muda nada', () => {
    expect(interpretarNota({ texto: '', exibido: '8,5', valorAtual: '8.5', maximo: '10' })).toEqual({
      tipo: 'limpar',
    });
    expect(interpretarNota({ texto: '8,5', exibido: '8,5', valorAtual: '8.5', maximo: '10' })).toEqual({
      tipo: 'sem-mudanca',
    });
    expect(interpretarNota({ texto: '8,50', exibido: '8,5', valorAtual: '8.5', maximo: '10' })).toEqual({
      tipo: 'sem-mudanca',
    });
  });

  it('o máximo de 100 mostra "Máximo 100,0"', () => {
    expect(interpretarNota({ ...base, maximo: '100', texto: '101' })).toEqual({
      tipo: 'erro',
      mensagem: 'Máximo 100,0',
    });
  });
});
