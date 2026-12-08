import type { ReactNode } from 'react';
import { Campo } from '../../../componentes/formulario/Campo';
import type { ConceitoForm } from './formulario';
import { idDoCampo } from './formulario';
import { T } from './textos';
import './PerfilAvaliacao.css';

/** Cadeado (decorativo): o significado está no texto "travado" ao lado. */
function IconeCadeado() {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      focusable="false"
    >
      <rect x="4" y="11" width="16" height="10" rx="2" />
      <path d="M8 11V7a4 4 0 0 1 8 0v4" />
    </svg>
  );
}

/** Marca de item travado: ícone de cadeado e o texto "travado", com o motivo. */
export function MarcaTravado({ motivo = T.travadoMotivo }: { motivo?: string }) {
  return (
    <span className="perfil-travado">
      <IconeCadeado />
      <span>{T.travado}</span>
      {motivo && <span className="perfil-travado__motivo">{motivo}</span>}
    </span>
  );
}

/** Mensagem de erro de um item que não é um campo único (lista, ajuste); recebe foco por id. */
export function ErroDeItem({ caminho, erro }: { caminho: string; erro: string | undefined }) {
  if (!erro) return null;
  return (
    <p id={idDoCampo(caminho)} className="campo__erro" role="alert" tabIndex={-1}>
      {erro}
    </p>
  );
}

interface PropsConceitos {
  /** Caminho da lista na API: `expressao.conceitos` ou `ajustesSerie.0.expressao.conceitos`. */
  caminho: string;
  conceitos: ConceitoForm[];
  aoMudar: (lista: ConceitoForm[]) => void;
  erros: Record<string, string | undefined>;
  /** A quantidade e as notas de corte estão travadas; o nome (rótulo) continua editável. */
  estruturaTravada?: boolean;
  /** Texto que preenche a nota do primeiro conceito novo (a nota mínima da escala, como digitada). */
  primeiraNota: string;
}

/** Lista de conceitos: nota de corte e nome. Quantidade e limites são estruturais (6.2). */
export function ListaConceitos({
  caminho,
  conceitos,
  aoMudar,
  erros,
  estruturaTravada = false,
  primeiraNota,
}: PropsConceitos) {
  function mudar(i: number, parcial: Partial<ConceitoForm>) {
    aoMudar(conceitos.map((c, j) => (j === i ? { ...c, ...parcial } : c)));
  }
  return (
    <div className="pilha">
      {conceitos.map((c, i) => {
        const base = `${caminho}.${i}`;
        return (
          <div key={i} className="perfil-linha">
            <Campo
              id={idDoCampo(`${base}.notaDe`)}
              rotulo={T.conceitoNotaDe(i + 1)}
              tipo="text"
              modoEntrada="decimal"
              valor={c.notaDe}
              aoMudar={(v) => mudar(i, { notaDe: v })}
              erro={erros[`${base}.notaDe`]}
              desabilitado={estruturaTravada}
              ajuda={estruturaTravada ? <MarcaTravado /> : undefined}
            />
            <Campo
              id={idDoCampo(`${base}.rotulo`)}
              rotulo={T.conceitoRotulo(i + 1)}
              tipo="text"
              maxLength={40}
              valor={c.rotulo}
              aoMudar={(v) => mudar(i, { rotulo: v })}
              erro={erros[`${base}.rotulo`]}
            />
            <button
              type="button"
              className="botao botao--secundario"
              disabled={estruturaTravada}
              onClick={() => aoMudar(conceitos.filter((_, j) => j !== i))}
            >
              {T.conceitoRemover(i + 1)}
            </button>
          </div>
        );
      })}
      <div className="acoes">
        <button
          type="button"
          className="botao botao--secundario"
          disabled={estruturaTravada}
          onClick={() =>
            aoMudar([
              ...conceitos,
              { notaDe: conceitos.length === 0 ? primeiraNota : '', rotulo: '' },
            ])
          }
        >
          {T.conceitoAdicionar}
        </button>
      </div>
    </div>
  );
}

interface PropsHerdavel {
  /** Prefixo único dos ids do item (também o `name` dos botões de opção). */
  id: string;
  legenda: string;
  proprio: boolean;
  aoMudar: (proprio: boolean) => void;
  /** Como o valor do ano aparece no "Igual ao ano (…)". */
  valorDoAno?: string;
  children: ReactNode;
}

/**
 * Um item de ajuste por série: "igual ao ano" (o item fica `null` e herda) ou valor próprio.
 * O campo do valor próprio só aparece na segunda escolha.
 */
export function ItemHerdavel({
  id,
  legenda,
  proprio,
  aoMudar,
  valorDoAno,
  children,
}: PropsHerdavel) {
  return (
    <fieldset className="perfil-herda">
      <legend className="perfil-herda__legenda">{legenda}</legend>
      <div className="perfil-herda__opcoes">
        <label className="marcacao" htmlFor={`${id}-igual`}>
          <input
            id={`${id}-igual`}
            type="radio"
            name={id}
            checked={!proprio}
            onChange={() => aoMudar(false)}
          />
          <span>{valorDoAno ? T.igualAoAnoValor(valorDoAno) : T.igualAoAnoSemValor}</span>
        </label>
        <label className="marcacao" htmlFor={`${id}-proprio`}>
          <input
            id={`${id}-proprio`}
            type="radio"
            name={id}
            checked={proprio}
            onChange={() => aoMudar(true)}
          />
          <span>{T.valorProprio}</span>
        </label>
      </div>
      {proprio && children}
    </fieldset>
  );
}
