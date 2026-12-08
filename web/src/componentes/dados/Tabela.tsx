import { useId, type ReactNode } from 'react';
import { EstadoTela } from './EstadoTela';

interface Props {
  /** Legenda visível da tabela (caption); também nomeia a região rolável. */
  legenda: ReactNode;
  /** Esconde a legenda visualmente (continua para o leitor de tela). */
  legendaOculta?: boolean;
  /** Id da legenda, que passa a aceitar foco (tabIndex -1): início da lista na paginação. */
  idLegenda?: string;
  children: ReactNode;
  className?: string;
}

/**
 * Tabela acessível dentro de uma região rolável: tabelas largas rolam dentro da
 * região (role="region", rotulada pela legenda), nunca a página inteira.
 */
export function Tabela({ legenda, legendaOculta = false, idLegenda, children, className }: Props) {
  const idGerado = useId();
  const id = idLegenda ?? idGerado;
  return (
    <div className="regiao-tabela" role="region" aria-labelledby={id} tabIndex={0}>
      <table className={['tabela', className].filter(Boolean).join(' ')}>
        <caption
          id={id}
          className={legendaOculta ? 'so-leitor' : 'tabela__legenda'}
          tabIndex={idLegenda ? -1 : undefined}
        >
          {legenda}
        </caption>
        {children}
      </table>
    </div>
  );
}

/** Mensagem de carregamento, vazio ou erro de uma lista. */
export function EstadoLista({
  carregando,
  erro,
  vazio,
  textoVazio,
}: {
  carregando: boolean;
  erro?: string | null;
  vazio: boolean;
  textoVazio: string;
}) {
  if (erro) return <EstadoTela estado="erro">{erro}</EstadoTela>;
  if (carregando && vazio) return <EstadoTela estado="carregando">Carregando…</EstadoTela>;
  if (vazio) return <EstadoTela estado="vazio">{textoVazio}</EstadoTela>;
  return null;
}
