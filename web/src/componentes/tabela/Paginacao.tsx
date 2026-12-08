interface PaginacaoProps {
  total: number;
  porPagina: number;
  pagina: number;
  aoMudarPorPagina: (n: number) => void;
  aoMudarPagina: (p: number) => void;
  opcoes?: number[];
}

const OPCOES_PADRAO = [5, 10, 15];

/** Controle de paginação: seletor de linhas/página + navegação de páginas. */
export function Paginacao({
  total,
  porPagina,
  pagina,
  aoMudarPorPagina,
  aoMudarPagina,
  opcoes = OPCOES_PADRAO,
}: PaginacaoProps) {
  const totalPaginas = porPagina === 0 ? 1 : Math.ceil(total / porPagina);
  const inicio = porPagina === 0 ? 1 : pagina * porPagina + 1;
  const fim = porPagina === 0 ? total : Math.min((pagina + 1) * porPagina, total);

  return (
    <div className="paginacao">
      <div className="paginacao__linhas">
        <label htmlFor="pag-por-pagina" className="paginacao__rotulo">
          Exibir:
        </label>
        <select
          id="pag-por-pagina"
          className="paginacao__select"
          value={porPagina === 0 ? 'tudo' : porPagina}
          onChange={(e) => {
            const v = e.target.value;
            aoMudarPorPagina(v === 'tudo' ? 0 : Number(v));
            aoMudarPagina(0);
          }}
        >
          {opcoes.map((n) => (
            <option key={n} value={n}>
              {n}
            </option>
          ))}
          <option value="tudo">Tudo</option>
        </select>
      </div>

      <span className="paginacao__info">
        {total === 0 ? 'Nenhum registro' : `${inicio}–${fim} de ${total}`}
      </span>

      {totalPaginas > 1 && (
        <div className="paginacao__nav" role="navigation" aria-label="Navegação de páginas">
          <button
            type="button"
            className="botao botao--secundario paginacao__btn"
            disabled={pagina === 0}
            aria-label="Página anterior"
            onClick={() => aoMudarPagina(pagina - 1)}
          >
            ‹
          </button>
          <span className="paginacao__pagina">
            {pagina + 1} / {totalPaginas}
          </span>
          <button
            type="button"
            className="botao botao--secundario paginacao__btn"
            disabled={pagina >= totalPaginas - 1}
            aria-label="Próxima página"
            onClick={() => aoMudarPagina(pagina + 1)}
          >
            ›
          </button>
        </div>
      )}
    </div>
  );
}
