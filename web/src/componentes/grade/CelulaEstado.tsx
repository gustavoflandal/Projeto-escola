import { forwardRef } from 'react';
import { classeDoEstado, nomePorExtenso, type EstadoCelula } from './estados';
import './CelulaEstado.css';

// Reexportado por conveniência: a célula e o ciclo andam juntos.
// eslint-disable-next-line react-refresh/only-export-components
export { proximoEstadoAvaliacao } from './estados';
export type { EstadoAvaliacao, EstadoCelula, EstadoChamada } from './estados';

interface Props {
  estado: EstadoCelula;
  /** Contexto da célula para o leitor de tela, ex.: "A01, objetivo 3". */
  rotulo: string;
  /** Se informado, a célula vira um botão que alterna o estado. */
  aoAlternar?: () => void;
  /** Para navegação por teclado em grade (tabindex itinerante). */
  tabIndex?: number;
  className?: string;
}

/**
 * Célula única dos estados do registro. Mostra sempre a letra; a cor nunca carrega
 * sozinha o significado. Área de toque mínima de 44 × 44 px.
 */
export const CelulaEstado = forwardRef<HTMLButtonElement, Props>(function CelulaEstado(
  { estado, rotulo, aoAlternar, tabIndex, className },
  ref,
) {
  const classes = ['celula-estado', classeDoEstado(estado), className].filter(Boolean).join(' ');
  // O nome acessível contém a letra visível (WCAG 2.5.3): "A01, objetivo 3: Atingido (A)".
  // Sem lançamento mostra só "—", que não é palavra; o nome fica por extenso.
  const extenso = nomePorExtenso(estado);
  const rotuloAcessivel =
    estado === null ? `${rotulo}: ${extenso}` : `${rotulo}: ${extenso} (${estado})`;
  const desenho = (
    <span className="celula-estado__desenho" aria-hidden="true">
      {estado ?? '—'}
    </span>
  );

  if (aoAlternar) {
    return (
      <button
        ref={ref}
        type="button"
        className={classes}
        aria-label={rotuloAcessivel}
        data-estado={estado ?? 'vazio'}
        onClick={aoAlternar}
        tabIndex={tabIndex}
      >
        {desenho}
      </button>
    );
  }

  return (
    <span
      role="img"
      className={classes}
      aria-label={rotuloAcessivel}
      data-estado={estado ?? 'vazio'}
    >
      {desenho}
    </span>
  );
});
