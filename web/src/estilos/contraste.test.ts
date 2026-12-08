// Garante WCAG 2.1 AA (RNF-12, ADR-0011): a letra de cada estado precisa ter
// contraste >= 4,5:1 sobre o fundo da célula, nos dois temas.
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

type Cor = { claro: string; escuro: string };
const tokens = JSON.parse(
  readFileSync(resolve(__dirname, '../../../docs/design/tokens.json'), 'utf8'),
) as { cor: Record<string, Cor>; 'estado-opacidade-fundo': number };

function rgb(hex: string): number[] {
  const h = hex.replace('#', '');
  return [0, 2, 4].map((i) => parseInt(h.slice(i, i + 2), 16));
}

function luminancia(c: number[]): number {
  const [r = 0, g = 0, b = 0] = c.map((v) => {
    const x = v / 255;
    return x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contraste(a: number[], b: number[]): number {
  const [l1 = 0, l2 = 0] = [luminancia(a), luminancia(b)].sort((x, y) => y - x);
  return (l1 + 0.05) / (l2 + 0.05);
}

function cor(nome: string, tema: 'claro' | 'escuro'): number[] {
  const valor = tokens.cor[nome];
  if (!valor) throw new Error(`token de cor ausente: ${nome}`);
  return rgb(valor[tema]);
}

function misturarBase(c: number[], base: number[], p: number): number[] {
  return c.map((v, i) => v * p + (base[i] ?? 0) * (1 - p));
}

const opacidade = tokens['estado-opacidade-fundo'];
const estadosComFundo = ['atingido', 'nao-atingido', 'presente', 'falta', 'falta-justificada'];
const temas = ['claro', 'escuro'] as const;

describe('contraste das células de estado', () => {
  for (const tema of temas) {
    // A grade pode estar sobre a página (surface-100) ou sobre um cartão (surface-200).
    const superficies = ['surface-100', 'surface-200'].map((s) => cor(s, tema));

    for (const estado of estadosComFundo) {
      it(`${estado} (${tema}) >= 4,5:1`, () => {
        const texto = cor(`estado-${estado}-texto`, tema);
        const fundoCor = cor(`estado-${estado}`, tema);
        for (const sup of superficies) {
          const fundo = misturarBase(fundoCor, sup, opacidade);
          expect(contraste(texto, fundo)).toBeGreaterThanOrEqual(4.5);
        }
      });
    }

    it(`nao-avaliado (${tema}) >= 4,5:1 sobre surface-300`, () => {
      const texto = cor('estado-nao-avaliado-texto', tema);
      expect(contraste(texto, cor('surface-300', tema))).toBeGreaterThanOrEqual(4.5);
    });
  }
});

// WCAG 1.4.11 (ADR-0012): a borda de campo, select e botão secundário precisa de
// contraste >= 3:1 contra as superfícies onde os controles aparecem.
describe('contraste da borda de controle', () => {
  for (const tema of temas) {
    for (const superficie of ['surface-100', 'surface-200', 'surface-300']) {
      it(`border-controle sobre ${superficie} (${tema}) >= 3:1`, () => {
        expect(
          contraste(cor('border-controle', tema), cor(superficie, tema)),
        ).toBeGreaterThanOrEqual(3);
      });
    }
  }
});
