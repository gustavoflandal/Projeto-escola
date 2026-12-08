import { useId, useRef, useState, type ReactNode } from 'react';
import { flushSync } from 'react-dom';

interface Props {
  /** Texto do botão que abre a confirmação. */
  rotulo: string;
  /** Nome acessível do botão, quando o rótulo visível precisa de contexto (ex.: o aluno). */
  rotuloAcessivel?: string;
  pergunta: ReactNode;
  textoConfirmar: string;
  textoConfirmando?: string;
  /** Executa a ação. Devolve false para manter a confirmação aberta (ex.: erro exibido). */
  aoConfirmar: () => Promise<boolean>;
  /** Conteúdo extra dentro da confirmação (ex.: campo de data de saída). */
  children?: ReactNode;
  /** "perigo": o botão de confirmar fica com a cor de alerta (o de abrir é sempre secundário). */
  variante?: 'secundario' | 'perigo';
  /** Id estável do botão que abre (para devolver o foco a ele depois). */
  idBotao?: string;
}

/**
 * Confirmação em linha, sem janela modal: o botão vira uma pergunta com
 * "Confirmar" e "Cancelar". O foco vai para "Cancelar" (a opção segura) e volta
 * ao botão de origem ao cancelar (botão Cancelar ou tecla Esc).
 */
export function Confirmacao({
  rotulo,
  rotuloAcessivel,
  pergunta,
  textoConfirmar,
  textoConfirmando,
  aoConfirmar,
  children,
  variante = 'secundario',
  idBotao,
}: Props) {
  const [aberta, setAberta] = useState(false);
  const [executando, setExecutando] = useState(false);
  const executandoRef = useRef(false);
  const refAbrir = useRef<HTMLButtonElement>(null);
  const refCancelar = useRef<HTMLButtonElement>(null);
  const idPergunta = useId();

  function abrir() {
    flushSync(() => setAberta(true));
    refCancelar.current?.focus();
  }

  function cancelar() {
    flushSync(() => setAberta(false));
    refAbrir.current?.focus();
  }

  async function confirmar() {
    if (executandoRef.current) return;
    executandoRef.current = true;
    setExecutando(true);
    try {
      const resultado = await aoConfirmar();
      if (resultado !== false) setAberta(false);
    } finally {
      executandoRef.current = false;
      setExecutando(false);
    }
  }

  if (!aberta) {
    return (
      <button
        ref={refAbrir}
        id={idBotao}
        type="button"
        className="botao botao--secundario"
        aria-label={rotuloAcessivel}
        onClick={abrir}
      >
        {rotulo}
      </button>
    );
  }

  return (
    <div
      className="confirmacao"
      role="group"
      aria-labelledby={idPergunta}
      onKeyDown={(evento) => {
        if (evento.key !== 'Escape') return;
        evento.preventDefault();
        evento.stopPropagation();
        cancelar();
      }}
    >
      <p id={idPergunta} className="confirmacao__pergunta">
        {pergunta}
      </p>
      {children}
      <div className="acoes">
        <button
          type="button"
          className={`botao botao--${variante === 'perigo' ? 'perigo' : 'primario'}`}
          aria-disabled={executando ? true : undefined}
          onClick={() => void confirmar()}
        >
          {executando ? (textoConfirmando ?? textoConfirmar) : textoConfirmar}
        </button>
        <button
          ref={refCancelar}
          type="button"
          className="botao botao--secundario"
          onClick={cancelar}
        >
          Cancelar
        </button>
      </div>
    </div>
  );
}
