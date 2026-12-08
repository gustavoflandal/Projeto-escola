// Nível 0 (M23, ADR-0030): troca de módulo. Abre só por clique — nunca por hover,
// porque o produto é usado em tablet, onde hover não existe. Não renderiza nada
// quando há um módulo só (ex.: o professor, hoje, só vê o Pedagógico).
import { useEffect, useId, useRef, useState, type FocusEvent } from 'react';
import { Link } from 'react-router-dom';

export interface ItemModulo {
  chave: string;
  rotulo: string;
  para: string;
  atual: boolean;
}

interface Props {
  itens: ItemModulo[];
}

export function SeletorDeModulo({ itens }: Props) {
  const [aberto, setAberto] = useState(false);
  const idMenu = useId();
  const refBotao = useRef<HTMLButtonElement>(null);
  const refsItens = useRef<Array<HTMLAnchorElement | null>>([]);

  useEffect(() => {
    if (!aberto) return undefined;
    const aoTeclar = (evento: KeyboardEvent) => {
      if (evento.key === 'Escape') {
        setAberto(false);
        refBotao.current?.focus();
        return;
      }
      const indiceAtual = refsItens.current.findIndex((el) => el === document.activeElement);
      if (evento.key === 'ArrowDown') {
        evento.preventDefault();
        const proximo = indiceAtual < 0 ? 0 : (indiceAtual + 1) % itens.length;
        refsItens.current[proximo]?.focus();
      } else if (evento.key === 'ArrowUp') {
        evento.preventDefault();
        const proximo = indiceAtual < 0 ? itens.length - 1 : (indiceAtual - 1 + itens.length) % itens.length;
        refsItens.current[proximo]?.focus();
      } else if (evento.key === 'Home') {
        evento.preventDefault();
        refsItens.current[0]?.focus();
      } else if (evento.key === 'End') {
        evento.preventDefault();
        refsItens.current[itens.length - 1]?.focus();
      }
    };
    document.addEventListener('keydown', aoTeclar);
    return () => document.removeEventListener('keydown', aoTeclar);
  }, [aberto, itens.length]);

  useEffect(() => {
    if (aberto) refsItens.current[0]?.focus();
  }, [aberto]);

  if (itens.length <= 1) return null;

  // itens.length >= 2 aqui (o retorno acima cobre o caso de um módulo só).
  const [primeiroItem] = itens;
  const atual = itens.find((i) => i.atual) ?? primeiroItem;

  function aoPerderFoco(evento: FocusEvent<HTMLDivElement>) {
    const proximoFoco = evento.relatedTarget as Node | null;
    if (!proximoFoco || !evento.currentTarget.contains(proximoFoco)) setAberto(false);
  }

  return (
    <div className="seletor-modulo" onBlur={aoPerderFoco}>
      <button
        ref={refBotao}
        type="button"
        className="botao botao--secundario seletor-modulo__botao"
        aria-expanded={aberto}
        aria-haspopup="menu"
        aria-controls={idMenu}
        onClick={() => setAberto((v) => !v)}
      >
        {atual?.rotulo}
        <span aria-hidden="true" className="seletor-modulo__seta">
          ▾
        </span>
      </button>
      {aberto && (
        <ul id={idMenu} role="menu" className="seletor-modulo__menu" aria-label="Módulos">
          {itens.map((item, indice) => (
            <li key={item.chave} role="none">
              <Link
                ref={(el) => {
                  refsItens.current[indice] = el;
                }}
                role="menuitem"
                to={item.para}
                className="seletor-modulo__item"
                aria-current={item.atual ? 'true' : undefined}
                onClick={() => setAberto(false)}
              >
                {item.rotulo}
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
