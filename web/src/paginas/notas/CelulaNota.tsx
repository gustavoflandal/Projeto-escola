import { memo, useRef, useState, type KeyboardEvent } from 'react';
import { formatarNota } from '../../util/formato';
import type { Celula, FilaNotas } from './filaNotas';
import { interpretarNota } from './interpretar';
import { T_NOTAS as T } from './textos';

export interface PropsCelulaNota {
  fila: FilaNotas;
  instrumentoId: string;
  alunoId: string;
  alunoNome: string;
  /** Referência curta do instrumento ("P1"), para o nome acessível. */
  rotuloInstrumento: string;
  /** Valor máximo do instrumento (texto decimal da API). */
  maximo: string;
  celula: Celula | undefined;
  /** Alteração ainda não confirmada pelo servidor. */
  naoConfirmada: boolean;
  somenteLeitura: boolean;
  /** Texto do campo que o servidor recusou nesta célula (o limite do máximo vem aqui). */
  erroServidor?: string;
  lin: number;
  col: number;
  /** `quebra`: no fim da coluna, segue para o topo da próxima (Enter). */
  aoNavegar: (lin: number, col: number, quebra?: boolean) => void;
}

/** O texto que a célula mostra para o estado salvo (nunca só cor: número, "Aus." ou "Disp."). */
function textoDaCelula(celula: Celula | undefined): string {
  if (!celula) return '';
  if (celula.ausente) return T.ausCurto;
  if (celula.dispensado) return T.dispCurto;
  return celula.valor === null ? '' : formatarNota(celula.valor);
}

function estadoAcessivel(celula: Celula | undefined): string {
  if (!celula) return T.estadoPendente;
  if (celula.ausente) return T.estadoAusente;
  if (celula.dispensado) return T.estadoDispensado;
  return celula.valor === null ? T.estadoPendente : T.estadoNota(formatarNota(celula.valor));
}

/**
 * Célula da grade de notas: campo numérico de no mínimo 44 × 44 px (`inputmode="decimal"`), com o estado em
 * texto ("Aus.", "Disp.", número ou vazio = pendente). Memoizada: só renderiza de novo quando muda a
 * própria célula. A conta da nota não existe aqui; a conferência do máximo usa centésimos inteiros.
 */
function CelulaNotaBase({
  fila,
  instrumentoId,
  alunoId,
  alunoNome,
  rotuloInstrumento,
  maximo,
  celula,
  naoConfirmada,
  somenteLeitura,
  erroServidor,
  lin,
  col,
  aoNavegar,
}: PropsCelulaNota) {
  const [rascunho, setRascunho] = useState<string | null>(null);
  const [erro, setErro] = useState<string | null>(null);
  const [menu, setMenu] = useState(false);
  const refInput = useRef<HTMLInputElement>(null);
  const exibido = textoDaCelula(celula);

  if (somenteLeitura) {
    return (
      <span
        className={`nota-celula nota-celula--leitura${celula?.ausente || celula?.dispensado ? ' nota-celula--especial' : ''}`}
      >
        {exibido === '' ? T.pendCurto : exibido}
      </span>
    );
  }

  function aplicar(nova: Celula | null, descricao: string) {
    fila.marcar(
      [{ instrumentoId, alunoId, celula: nova }],
      T.rotuloAlteracao(alunoNome, rotuloInstrumento, descricao),
    );
  }

  /** Confere o texto e, se estiver certo, entra na fila. Devolve false se há erro a corrigir. */
  function confirmar(): boolean {
    if (rascunho === null) return true;
    const r = interpretarNota({
      texto: rascunho,
      exibido,
      valorAtual: celula?.valor ?? null,
      maximo,
    });
    if (r.tipo === 'erro') {
      setErro(r.mensagem);
      return false;
    }
    if (r.tipo === 'valor') {
      aplicar({ valor: r.valor, ausente: false, dispensado: false }, formatarNota(r.valor));
    } else if (r.tipo === 'limpar') {
      aplicar(null, T.estadoPendente);
    }
    setRascunho(null);
    setErro(null);
    return true;
  }

  function marcarAusente() {
    aplicar({ valor: null, ausente: true, dispensado: false }, T.estadoAusente);
    setRascunho(null);
    setErro(null);
    setMenu(false);
    refInput.current?.focus();
  }

  function aoTeclar(e: KeyboardEvent<HTMLInputElement>) {
    const campo = e.currentTarget;
    switch (e.key) {
      case 'Enter':
        e.preventDefault();
        if (confirmar()) aoNavegar(lin + 1, col, true);
        break;
      case 'ArrowDown':
        if (e.altKey) {
          e.preventDefault();
          setMenu(true);
        } else {
          e.preventDefault();
          if (confirmar()) aoNavegar(lin + 1, col);
        }
        break;
      case 'ContextMenu':
        e.preventDefault();
        setMenu(true);
        break;
      case 'ArrowUp':
        e.preventDefault();
        if (confirmar()) aoNavegar(lin - 1, col);
        break;
      case 'ArrowLeft':
        if (campo.selectionStart === 0 && campo.selectionEnd === 0) {
          e.preventDefault();
          if (confirmar()) aoNavegar(lin, col - 1);
        }
        break;
      case 'ArrowRight':
        if (campo.selectionStart === campo.value.length && campo.selectionEnd === campo.value.length) {
          e.preventDefault();
          if (confirmar()) aoNavegar(lin, col + 1);
        }
        break;
      case 'Escape':
        if (menu) {
          setMenu(false);
        } else {
          setRascunho(null);
          setErro(null);
        }
        break;
      case 'a':
      case 'A':
        // A tecla A num campo vazio marca ausente (a dispensa não tem atalho, para não ser marcada por engano).
        if (!e.ctrlKey && !e.metaKey && !e.altKey && campo.value === '') {
          e.preventDefault();
          marcarAusente();
        }
        break;
    }
  }

  const erroVisivel = erro ?? erroServidor ?? null;
  const valorDoCampo = rascunho ?? exibido;
  const idErro = `${instrumentoId}-${alunoId}-erro`;
  const classes = [
    'nota-celula',
    naoConfirmada ? 'nota-celula--nao-confirmada' : '',
    erroVisivel ? 'nota-celula--erro' : '',
    celula?.ausente || celula?.dispensado ? 'nota-celula--especial' : '',
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <div className={classes}>
      <div className="nota-celula__linha">
        <input
          ref={refInput}
          type="text"
          inputMode="decimal"
          autoComplete="off"
          className="nota-celula__campo"
          data-lin={lin}
          data-col={col}
          value={valorDoCampo}
          aria-label={`${T.celulaAria(alunoNome, rotuloInstrumento, estadoAcessivel(celula))}${naoConfirmada ? `, ${T.celulaSalvando}` : ''}`}
          aria-invalid={erroVisivel ? true : undefined}
          aria-describedby={erroVisivel ? idErro : undefined}
          onChange={(e) => {
            setRascunho(e.target.value);
            setErro(null);
          }}
          onFocus={(e) => e.currentTarget.select()}
          onBlur={() => {
            confirmar();
          }}
          onKeyDown={aoTeclar}
        />
        <button
          type="button"
          className="nota-celula__menu-botao"
          tabIndex={-1}
          aria-haspopup="menu"
          aria-expanded={menu}
          aria-label={T.menuAria(alunoNome, rotuloInstrumento)}
          title={T.menu}
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => setMenu((a) => !a)}
        >
          <span aria-hidden="true">⋯</span>
        </button>
      </div>
      {erroVisivel && (
        <span id={idErro} className="nota-celula__erro" role="alert">
          {erroVisivel}
        </span>
      )}
      {menu && (
        <div
          className="nota-celula__menu"
          role="menu"
          aria-label={T.menuAria(alunoNome, rotuloInstrumento)}
          onKeyDown={(e) => {
            if (e.key === 'Escape') {
              e.preventDefault();
              setMenu(false);
              refInput.current?.focus();
            }
          }}
        >
          <button type="button" role="menuitem" className="botao botao--secundario" onClick={marcarAusente}>
            {T.menuAusente}
          </button>
          <button
            type="button"
            role="menuitem"
            className="botao botao--secundario"
            onClick={() => {
              aplicar({ valor: null, ausente: false, dispensado: true }, T.estadoDispensado);
              setRascunho(null);
              setErro(null);
              setMenu(false);
              refInput.current?.focus();
            }}
          >
            {T.menuDispensar}
          </button>
          <button
            type="button"
            role="menuitem"
            className="botao botao--secundario"
            onClick={() => {
              aplicar(null, T.estadoPendente);
              setRascunho(null);
              setErro(null);
              setMenu(false);
              refInput.current?.focus();
            }}
          >
            {T.menuLimpar}
          </button>
          <span className="texto-secundario nota-celula__menu-legenda">{T.menuLegenda}</span>
        </div>
      )}
    </div>
  );
}

export const CelulaNota = memo(CelulaNotaBase);
