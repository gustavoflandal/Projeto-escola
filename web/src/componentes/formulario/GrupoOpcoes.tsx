import type { ReactNode } from 'react';

export interface Opcao<V extends string> {
  valor: V;
  titulo: string;
  descricao?: ReactNode;
}

interface Props<V extends string> {
  /** Prefixo dos ids: cada opção recebe `${id}-${valor}` (alvo do foco em caso de erro). */
  id: string;
  legenda: string;
  nome: string;
  valor: V;
  opcoes: readonly Opcao<V>[];
  aoMudar: (valor: V) => void;
  erro?: string | undefined;
  /** Desabilitado (ex.: item travado); o motivo deve constar em `nota`, em texto. */
  desabilitado?: boolean;
  /** Texto sob a legenda, ligado ao grupo por aria-describedby (ex.: "travado"). */
  nota?: ReactNode;
}

/** Grupo de opções exclusivas (rádio) em cartões grandes, com título e explicação. */
export function GrupoOpcoes<V extends string>({
  id,
  legenda,
  nome,
  valor,
  opcoes,
  aoMudar,
  erro,
  desabilitado,
  nota,
}: Props<V>) {
  const descricao = [erro ? `${id}-erro` : null, nota ? `${id}-nota` : null]
    .filter(Boolean)
    .join(' ');
  return (
    <fieldset
      id={id}
      tabIndex={-1}
      className="grupo-opcoes"
      aria-describedby={descricao || undefined}
      aria-invalid={erro ? true : undefined}
    >
      <legend className="grupo-opcoes__legenda">{legenda}</legend>
      {nota && (
        <p id={`${id}-nota`} className="campo__ajuda">
          {nota}
        </p>
      )}
      {opcoes.map((opcao) => {
        const idOpcao = `${id}-${opcao.valor}`;
        return (
          <label key={opcao.valor} className="opcao" htmlFor={idOpcao}>
            <input
              id={idOpcao}
              type="radio"
              name={nome}
              value={opcao.valor}
              disabled={desabilitado}
              checked={valor === opcao.valor}
              onChange={() => aoMudar(opcao.valor)}
              aria-describedby={opcao.descricao ? `${idOpcao}-descricao` : undefined}
            />
            <span className="opcao__titulo">{opcao.titulo}</span>
            {opcao.descricao && (
              <span id={`${idOpcao}-descricao`} className="opcao__descricao">
                {opcao.descricao}
              </span>
            )}
          </label>
        );
      })}
      {erro && (
        <span id={`${id}-erro`} className="campo__erro">
          {erro}
        </span>
      )}
    </fieldset>
  );
}
