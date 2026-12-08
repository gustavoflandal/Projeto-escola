import type { ReactNode } from 'react';
import './MolduraAcesso.css';

/** Moldura das telas de acesso (entrar, trocar, recuperar e redefinir senha). */
export function MolduraAcesso({ children }: { children: ReactNode }) {
  return (
    <main className="moldura-acesso">
      <div className="moldura-acesso__painel">{children}</div>
    </main>
  );
}
