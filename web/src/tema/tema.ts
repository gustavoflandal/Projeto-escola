export type PreferenciaTema = 'claro' | 'escuro' | 'sistema';
export type TemaEfetivo = 'claro' | 'escuro';

export const CHAVE_TEMA = 'alcance.tema';

export function lerPreferenciaTema(): PreferenciaTema {
  try {
    const valor = window.localStorage.getItem(CHAVE_TEMA);
    return valor === 'claro' || valor === 'escuro' ? valor : 'sistema';
  } catch {
    return 'sistema';
  }
}

export function salvarPreferenciaTema(preferencia: PreferenciaTema): void {
  try {
    if (preferencia === 'sistema') window.localStorage.removeItem(CHAVE_TEMA);
    else window.localStorage.setItem(CHAVE_TEMA, preferencia);
  } catch {
    // Armazenamento indisponível (modo privado, cota): o tema vale só para esta visita.
  }
}

export function sistemaPrefereEscuro(): boolean {
  return typeof window.matchMedia === 'function'
    ? window.matchMedia('(prefers-color-scheme: dark)').matches
    : false;
}

export function aplicarPreferenciaTema(preferencia: PreferenciaTema): void {
  const raiz = document.documentElement;
  if (preferencia === 'sistema') raiz.removeAttribute('data-tema');
  else raiz.setAttribute('data-tema', preferencia);
}
