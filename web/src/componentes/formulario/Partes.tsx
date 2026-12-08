import { forwardRef, type ReactNode } from 'react';

/** Aviso de erro geral do formulário: recebe o foco quando nenhum campo é o culpado. */
export const AvisoErro = forwardRef<HTMLParagraphElement, { id?: string; children: ReactNode }>(
  function AvisoErro({ id, children }, ref) {
    return (
      <p ref={ref} id={id} className="aviso aviso--erro" role="alert" tabIndex={-1}>
        {children}
      </p>
    );
  },
);

interface PropsEnviar {
  enviando: boolean;
  texto: string;
  textoEnviando: string;
  variante?: 'primario' | 'secundario';
}

/** Botão de envio: nunca usa `disabled`; durante o envio fica com aria-disabled. */
export function BotaoEnviar({
  enviando,
  texto,
  textoEnviando,
  variante = 'primario',
}: PropsEnviar) {
  return (
    <button
      type="submit"
      className={`botao botao--${variante}`}
      aria-disabled={enviando ? true : undefined}
    >
      {enviando ? textoEnviando : texto}
    </button>
  );
}
