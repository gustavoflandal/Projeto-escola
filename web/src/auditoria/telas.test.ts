import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import mapa from './telas.json';
import { telaDaRota } from './telas';

const RAIZ = resolve(__dirname, '..');

/** Rotas declaradas em App.tsx (atributo path de <Route>). */
function rotasDoApp(): string[] {
  const fonte = readFileSync(resolve(RAIZ, 'App.tsx'), 'utf8');
  return [...fonte.matchAll(/<Route[^>]*\spath="([^"]+)"/g)].map((m) => m[1] as string);
}

// /amostra-estados não usa a API (fora do catálogo, contrato M7b 4.1); "*" é a página 404.
const FORA_DO_CATALOGO = new Set(['/amostra-estados', '*']);

describe('telas.json', () => {
  it('cobre todas as rotas do App.tsx', () => {
    const chaves = Object.keys(mapa).map((k) => k.split('?')[0]);
    const faltando = rotasDoApp()
      .filter((rota) => !FORA_DO_CATALOGO.has(rota))
      .filter((rota) => !chaves.includes(rota));
    expect(faltando).toEqual([]);
    expect(rotasDoApp().length).toBeGreaterThan(20);
  });

  it('não cita rota que não existe no App.tsx', () => {
    const rotas = new Set(rotasDoApp());
    const sobrando = Object.keys(mapa)
      .map((k) => k.split('?')[0] as string)
      .filter((r) => r !== '/' && !rotas.has(r));
    expect(sobrando).toEqual([]);
  });

  it('resolve a tela e os parâmetros da rota', () => {
    expect(telaDaRota('/', '')).toEqual({ tela: 'painel', params: {} });
    expect(telaDaRota('/admin', '?aba=usuarios')?.tela).toBe('admin.usuarios');
    expect(telaDaRota('/admin', '')?.tela).toBe('admin.escola');
    expect(telaDaRota('/auditoria', '?aba=integridade')?.tela).toBe('auditoria.verificacao');
    expect(telaDaRota('/auditoria', '')?.tela).toBe('auditoria.consulta');
    expect(telaDaRota('/auditoria/abc', '')).toEqual({
      tela: 'auditoria.consulta',
      params: { id: 'abc' },
    });
    expect(telaDaRota('/turmas/t1/quadro', '')?.params).toEqual({ turmaId: 't1' });
    expect(telaDaRota('/inexistente', '')).toBeNull();
  });
});
