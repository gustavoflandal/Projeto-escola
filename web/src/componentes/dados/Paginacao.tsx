import { useEffect, useRef } from 'react';

interface Props {
  /** Complemento do rótulo da navegação: "Paginação de {rotulo}" (ex.: "usuários"). */
  rotulo: string;
  pagina: number;
  totalPaginas: number;
  /** Total de itens, para o texto "· 137 usuários" (opcional). */
  totalItens?: number;
  /** Nome dos itens no plural, usado com `totalItens`. */
  nomeItens?: string;
  aoMudar: (pagina: number) => void;
  /** Id do início da lista (título ou legenda, com tabIndex -1): recebe o foco ao trocar de página. */
  idInicioLista: string;
}

/**
 * Componente único de paginação (ADR-0013): "Página X de Y", Anterior e Próxima.
 * - fica num <nav> rotulado; a página atual é anunciada (aria-live) e marcada com aria-current;
 * - nos limites, o botão fica com aria-disabled (continua na ordem de Tab, sem efeito);
 * - ao trocar de página, o foco vai para o início da lista, depois de a página nova aparecer.
 * Com uma página só, não mostra nada.
 */
export function Paginacao({
  rotulo,
  pagina,
  totalPaginas,
  totalItens,
  nomeItens,
  aoMudar,
  idInicioLista,
}: Props) {
  const focarAoMudar = useRef(false);

  useEffect(() => {
    if (!focarAoMudar.current) return;
    focarAoMudar.current = false;
    document.getElementById(idInicioLista)?.focus();
  }, [pagina, idInicioLista]);

  if (totalPaginas <= 1) return null;

  const primeira = pagina <= 1;
  const ultima = pagina >= totalPaginas;

  function ir(nova: number) {
    if (nova < 1 || nova > totalPaginas || nova === pagina) return;
    focarAoMudar.current = true;
    aoMudar(nova);
  }

  return (
    <nav className="paginacao" aria-label={`Paginação de ${rotulo}`}>
      <button
        type="button"
        className="botao botao--secundario"
        aria-disabled={primeira ? true : undefined}
        onClick={() => ir(pagina - 1)}
      >
        Anterior
      </button>
      <p className="paginacao__situacao" aria-live="polite" aria-atomic="true">
        <span aria-current="page">
          Página {pagina} de {totalPaginas}
        </span>
        {totalItens !== undefined && nomeItens && (
          <span className="texto-secundario">
            {' '}
            · {totalItens} {nomeItens}
          </span>
        )}
      </p>
      <button
        type="button"
        className="botao botao--secundario"
        aria-disabled={ultima ? true : undefined}
        onClick={() => ir(pagina + 1)}
      >
        Próxima
      </button>
    </nav>
  );
}
