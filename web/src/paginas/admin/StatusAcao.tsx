import { forwardRef } from 'react';
import './Admin.css';

/**
 * Faixa de resultado da última ação ("Disciplina X salva."). É uma região de status que
 * recebe o foco (leitor de tela); sem texto, não ocupa espaço. Com texto, vira aviso de sucesso.
 */
export const StatusAcao = forwardRef<HTMLParagraphElement, { texto: string }>(function StatusAcao(
  { texto },
  ref,
) {
  return (
    <p
      ref={ref}
      role="status"
      tabIndex={-1}
      className={texto ? 'aviso aviso--sucesso' : 'admin-status'}
    >
      {texto}
    </p>
  );
});
