import { useEffect, useRef, useState } from 'react';
import { useLocation } from 'react-router-dom';
import { useAjuda } from './useAjuda';
import { rotaParaAjuda } from './rotaParaAjuda';
import './PainelAjuda.css';

type EstadoCarregamento = 'ocioso' | 'carregando' | 'pronto' | 'erro';

interface Conteudo {
  texto: string;
  estado: EstadoCarregamento;
}

/**
 * Renderiza Markdown simples como nós React sem biblioteca externa.
 * Suporte: # H1, ## H2, ### H3, **negrito**, `código`, - lista, parágrafos.
 */
function renderizarMarkdown(markdown: string): React.ReactNode[] {
  const linhas = markdown.split('\n');
  const nos: React.ReactNode[] = [];
  let chave = 0;
  let listaAtual: React.ReactNode[] = [];

  function fecharLista() {
    if (listaAtual.length > 0) {
      nos.push(<ul key={`ul-${chave++}`}>{listaAtual}</ul>);
      listaAtual = [];
    }
  }

  function renderizarInline(texto: string): React.ReactNode[] {
    const partes: React.ReactNode[] = [];
    // Divide por **negrito** e `código`
    const regex = /(\*\*[^*]+\*\*|`[^`]+`)/g;
    let ultimo = 0;
    let match: RegExpExecArray | null;

    while ((match = regex.exec(texto)) !== null) {
      if (match.index > ultimo) {
        partes.push(texto.slice(ultimo, match.index));
      }
      const trecho = match[0];
      if (trecho.startsWith('**')) {
        partes.push(<strong key={`s-${match.index}`}>{trecho.slice(2, -2)}</strong>);
      } else {
        partes.push(<code key={`c-${match.index}`}>{trecho.slice(1, -1)}</code>);
      }
      ultimo = match.index + trecho.length;
    }
    if (ultimo < texto.length) {
      partes.push(texto.slice(ultimo));
    }
    return partes;
  }

  for (const linha of linhas) {
    if (linha.startsWith('### ')) {
      fecharLista();
      nos.push(<h3 key={chave++}>{renderizarInline(linha.slice(4))}</h3>);
    } else if (linha.startsWith('## ')) {
      fecharLista();
      nos.push(<h2 key={chave++}>{renderizarInline(linha.slice(3))}</h2>);
    } else if (linha.startsWith('# ')) {
      fecharLista();
      nos.push(<h1 key={chave++}>{renderizarInline(linha.slice(2))}</h1>);
    } else if (linha.startsWith('- ')) {
      listaAtual.push(<li key={`li-${chave++}`}>{renderizarInline(linha.slice(2))}</li>);
    } else if (linha.trim() === '') {
      fecharLista();
    } else {
      fecharLista();
      nos.push(<p key={chave++}>{renderizarInline(linha)}</p>);
    }
  }
  fecharLista();
  return nos;
}

export function PainelAjuda() {
  const { aberto, fecharAjuda } = useAjuda();
  const local = useLocation();
  const [conteudo, setConteudo] = useState<Conteudo>({ texto: '', estado: 'ocioso' });
  const refPainel = useRef<HTMLElement>(null);
  const refFechar = useRef<HTMLButtonElement>(null);
  const refArquivoAnterior = useRef<string>('');

  const arquivo = rotaParaAjuda(local.pathname);

  // Carrega o conteúdo quando o painel é aberto ou a rota muda com painel aberto
  useEffect(() => {
    if (!aberto) return;
    if (arquivo === refArquivoAnterior.current && conteudo.estado === 'pronto') return;

    refArquivoAnterior.current = arquivo;
    setConteudo({ texto: '', estado: 'carregando' });

    let cancelado = false;
    fetch(`/ajuda/${arquivo}`)
      .then((r) => {
        if (!r.ok) throw new Error(`HTTP ${r.status}`);
        return r.text();
      })
      .then((texto) => {
        if (!cancelado) setConteudo({ texto, estado: 'pronto' });
      })
      .catch(() => {
        if (!cancelado) setConteudo({ texto: '', estado: 'erro' });
      });

    return () => {
      cancelado = true;
    };
  }, [aberto, arquivo]); // eslint-disable-line react-hooks/exhaustive-deps

  // Foco no botão fechar ao abrir
  useEffect(() => {
    if (aberto) {
      refFechar.current?.focus();
    }
  }, [aberto]);

  // Fecha com Escape
  useEffect(() => {
    if (!aberto) return undefined;
    const aoTeclar = (e: KeyboardEvent) => {
      if (e.key === 'Escape') fecharAjuda();
    };
    document.addEventListener('keydown', aoTeclar);
    return () => document.removeEventListener('keydown', aoTeclar);
  }, [aberto, fecharAjuda]);

  return (
    <>
      {/* Backdrop */}
      <div
        className={`ajuda-backdrop${aberto ? ' ajuda-backdrop--visivel' : ''}`}
        aria-hidden="true"
        onClick={fecharAjuda}
      />

      {/* Painel */}
      <aside
        ref={refPainel}
        role="complementary"
        aria-label="Ajuda"
        aria-hidden={!aberto}
        data-testid="painel-ajuda"
        className={`ajuda-painel${aberto ? ' ajuda-painel--aberto' : ''}`}
      >
        <div className="ajuda-painel__cabecalho">
          <span className="ajuda-painel__titulo">Ajuda</span>
          <button
            ref={refFechar}
            type="button"
            className="botao botao--secundario ajuda-painel__fechar"
            aria-label="Fechar ajuda"
            onClick={fecharAjuda}
          >
            &#x2715;
          </button>
        </div>

        <div className="ajuda-painel__corpo">
          {conteudo.estado === 'carregando' && (
            <p className="ajuda-painel__aviso">Carregando…</p>
          )}
          {conteudo.estado === 'erro' && (
            <p className="ajuda-painel__aviso ajuda-painel__aviso--erro">
              Não foi possível carregar o conteúdo de ajuda.
            </p>
          )}
          {conteudo.estado === 'pronto' && (
            <div className="ajuda-painel__conteudo">
              {renderizarMarkdown(conteudo.texto)}
            </div>
          )}
        </div>
      </aside>
    </>
  );
}
