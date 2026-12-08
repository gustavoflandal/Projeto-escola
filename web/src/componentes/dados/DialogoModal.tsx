import { useEffect, useId, useRef, type KeyboardEvent, type ReactNode } from 'react';
import './DialogoModal.css';

interface Props {
  titulo: string;
  /** Texto curto sob o título (opcional). */
  descricao?: string;
  aoFechar: () => void;
  /** Largura máxima do diálogo (padrão: formulário). */
  largo?: boolean;
  children: ReactNode;
}

/**
 * Diálogo modal nativo (`<dialog>`): o navegador prende o foco e torna o resto inerte; Esc fecha.
 * Onde não há `showModal` (testes), o atributo `open` mostra o diálogo e a armadilha de Tab cuida do foco.
 * Quem chama devolve o foco ao botão que abriu (hook `useDevolverFoco`).
 */
export function DialogoModal({ titulo, descricao, aoFechar, largo, children }: Props) {
  const ref = useRef<HTMLDialogElement>(null);
  const idTitulo = useId();

  useEffect(() => {
    const el = ref.current;
    if (!el) return undefined;
    if (typeof el.showModal === 'function') {
      if (!el.open) el.showModal();
    } else {
      el.setAttribute('open', '');
    }
    const primeiro = el.querySelector<HTMLElement>('[data-foco-inicial], input, select, textarea, button');
    primeiro?.focus();
    return () => {
      if (typeof el.close === 'function' && el.open) el.close();
    };
  }, []);

  function aoTeclar(evento: KeyboardEvent<HTMLDialogElement>) {
    if (evento.key === 'Escape') {
      evento.preventDefault();
      evento.stopPropagation();
      aoFechar();
      return;
    }
    if (evento.key !== 'Tab') return;
    const el = ref.current;
    if (!el) return;
    const focaveis = Array.from(
      el.querySelectorAll<HTMLElement>('input, textarea, button, [href], select'),
    ).filter((e) => !e.hasAttribute('disabled') && e.tabIndex >= 0);
    const primeiro = focaveis[0];
    const ultimo = focaveis[focaveis.length - 1];
    if (!primeiro || !ultimo) return;
    if (evento.shiftKey && document.activeElement === primeiro) {
      evento.preventDefault();
      ultimo.focus();
    } else if (!evento.shiftKey && document.activeElement === ultimo) {
      evento.preventDefault();
      primeiro.focus();
    }
  }

  return (
    <dialog
      ref={ref}
      className={`dialogo-modal${largo ? ' dialogo-modal--largo' : ''}`}
      aria-labelledby={idTitulo}
      onKeyDown={aoTeclar}
      onCancel={(e) => {
        e.preventDefault();
        aoFechar();
      }}
    >
      <div className="dialogo-modal__corpo">
        <h2 id={idTitulo} className="dialogo-modal__titulo">
          {titulo}
        </h2>
        {descricao && <p className="texto-secundario">{descricao}</p>}
        {children}
      </div>
    </dialog>
  );
}
