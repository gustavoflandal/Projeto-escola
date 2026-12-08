// Comparação de apresentação entre o estado anterior e o novo de um registro (contrato M7b,
// 9.3). Não há regra de negócio aqui: só alinha os campos do JSON gravado, por chave.

export interface LinhaEstado {
  campo: string;
  antes: string | undefined;
  depois: string | undefined;
  /** O campo existe nos dois lados com valores diferentes, ou só em um deles. */
  alterado: boolean;
}

export type ModoEstados = 'nenhum' | 'cadastro' | 'exclusao' | 'comparacao';

export interface EstadosComparados {
  modo: ModoEstados;
  linhas: LinhaEstado[];
}

function textoDe(valor: unknown): string {
  if (valor === null) return 'vazio';
  if (typeof valor === 'string') return valor;
  return JSON.stringify(valor);
}

function achatar(valor: unknown): Map<string, string> {
  const mapa = new Map<string, string>();
  if (typeof valor === 'object' && valor !== null && !Array.isArray(valor)) {
    for (const [chave, v] of Object.entries(valor as Record<string, unknown>)) {
      mapa.set(chave, textoDe(v));
    }
  } else {
    mapa.set('valor', textoDe(valor));
  }
  return mapa;
}

export function compararEstados(anterior: unknown, novo: unknown): EstadosComparados {
  const temAntes = anterior !== null && anterior !== undefined;
  const temDepois = novo !== null && novo !== undefined;
  if (!temAntes && !temDepois) return { modo: 'nenhum', linhas: [] };

  const a = temAntes ? achatar(anterior) : new Map<string, string>();
  const d = temDepois ? achatar(novo) : new Map<string, string>();
  const campos = [...new Set([...a.keys(), ...d.keys()])];
  const linhas = campos.map((campo): LinhaEstado => {
    const antes = a.get(campo);
    const depois = d.get(campo);
    return { campo, antes, depois, alterado: temAntes && temDepois && antes !== depois };
  });
  const modo: ModoEstados =
    temAntes && temDepois ? 'comparacao' : temDepois ? 'cadastro' : 'exclusao';
  return { modo, linhas };
}
