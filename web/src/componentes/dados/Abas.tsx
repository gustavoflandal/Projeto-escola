import { useId, useRef, type KeyboardEvent, type ReactNode } from 'react';

export interface Aba<K extends string> {
  chave: K;
  rotulo: string;
}

interface Props<K extends string> {
  rotulo: string;
  abas: readonly Aba<K>[];
  ativa: K;
  aoTrocar: (chave: K) => void;
  children: ReactNode;
}

/**
 * Abas no padrão WAI-ARIA (tablist/tab/tabpanel), com ativação automática:
 * setas, Home e End movem o foco e já ativam a aba. Só o painel ativo é renderizado,
 * por isso só a aba selecionada tem aria-controls (as demais apontariam para ids inexistentes).
 */
export function Abas<K extends string>({ rotulo, abas, ativa, aoTrocar, children }: Props<K>) {
  const base = useId();
  const refs = useRef(new Map<K, HTMLButtonElement>());

  function aoTeclar(evento: KeyboardEvent<HTMLDivElement>) {
    const indice = abas.findIndex((aba) => aba.chave === ativa);
    const destinos: Record<string, number> = {
      ArrowRight: (indice + 1) % abas.length,
      ArrowLeft: (indice - 1 + abas.length) % abas.length,
      Home: 0,
      End: abas.length - 1,
    };
    const destino = destinos[evento.key];
    const aba = destino === undefined ? undefined : abas[destino];
    if (!aba) return;
    evento.preventDefault();
    aoTrocar(aba.chave);
    refs.current.get(aba.chave)?.focus();
  }

  return (
    <div className="abas">
      <div className="abas__lista" role="tablist" aria-label={rotulo} onKeyDown={aoTeclar}>
        {abas.map((aba) => {
          const selecionada = aba.chave === ativa;
          return (
            <button
              key={aba.chave}
              ref={(el) => {
                if (el) refs.current.set(aba.chave, el);
                else refs.current.delete(aba.chave);
              }}
              type="button"
              role="tab"
              id={`${base}-aba-${aba.chave}`}
              aria-selected={selecionada}
              aria-controls={selecionada ? `${base}-painel-${aba.chave}` : undefined}
              tabIndex={selecionada ? 0 : -1}
              className="abas__aba"
              onClick={() => aoTrocar(aba.chave)}
            >
              {aba.rotulo}
            </button>
          );
        })}
      </div>
      <div
        className="abas__painel"
        role="tabpanel"
        id={`${base}-painel-${ativa}`}
        aria-labelledby={`${base}-aba-${ativa}`}
        tabIndex={0}
      >
        {children}
      </div>
    </div>
  );
}
