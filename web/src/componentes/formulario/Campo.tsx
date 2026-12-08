import { forwardRef, useState, type ReactNode } from 'react';

interface PropsBase {
  id: string;
  rotulo: string;
  erro?: string | undefined;
  ajuda?: ReactNode;
  /** Id de um aviso externo (ex.: erro do servidor) que também descreve o campo. */
  descritoPor?: string | undefined;
  /** Marca o campo como inválido mesmo sem mensagem própria (o aviso externo explica). */
  invalido?: boolean;
  /** Campo de preenchimento obrigatório (aria-required). */
  obrigatorio?: boolean;
  /** Desabilitado (ex.: item travado do perfil); o motivo deve constar em `ajuda`, em texto. */
  desabilitado?: boolean;
}

interface Props extends PropsBase {
  tipo: 'email' | 'password' | 'text' | 'date' | 'tel';
  valor: string;
  aoMudar: (valor: string) => void;
  autoComplete?: string;
  /** Teclado do tablet para números: "numeric" (inteiros) ou "decimal". */
  modoEntrada?: 'numeric' | 'decimal';
  maxLength?: number;
  /** Valor mínimo (input[type=date]: ISO "AAAA-MM-DD"). */
  min?: string;
  /** Valor máximo (input[type=date]: ISO "AAAA-MM-DD"). */
  max?: string;
  className?: string;
  /** Recebe o foco ao aparecer (formulário recém-aberto). */
  focoInicial?: boolean;
  /** Exibe botão de olho para alternar visibilidade (só funciona com tipo="password"). */
  comToggleSenha?: boolean;
}

function descricaoDe(id: string, erro?: string, ajuda?: ReactNode, descritoPor?: string) {
  const idAjuda = ajuda ? `${id}-ajuda` : undefined;
  const idErro = erro ? `${id}-erro` : undefined;
  return {
    idAjuda,
    idErro,
    descricao: [idErro, descritoPor, idAjuda].filter(Boolean).join(' ') || undefined,
  };
}

function Mensagens({ id, erro, ajuda }: { id: string; erro?: string; ajuda?: ReactNode }) {
  return (
    <>
      {erro && (
        <span id={`${id}-erro`} className="campo__erro">
          {erro}
        </span>
      )}
      {ajuda && (
        <span id={`${id}-ajuda`} className="campo__ajuda">
          {ajuda}
        </span>
      )}
    </>
  );
}

/**
 * Campo com rótulo, ajuda e erro associados (aria-describedby / aria-invalid).
 * Encaminha a ref para o <input>, para que a tela possa levar o foco ao primeiro erro.
 */
function IconeOlho({ visivel }: { visivel: boolean }) {
  return visivel ? (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width="20"
      height="20"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M2 12s3-7 10-7 10 7 10 7-3 7-10 7-10-7-10-7Z" />
      <circle cx="12" cy="12" r="3" />
    </svg>
  ) : (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width="20"
      height="20"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M9.88 9.88a3 3 0 1 0 4.24 4.24" />
      <path d="M10.73 5.08A10.43 10.43 0 0 1 12 5c7 0 10 7 10 7a13.16 13.16 0 0 1-1.67 2.68" />
      <path d="M6.61 6.61A13.526 13.526 0 0 0 2 12s3 7 10 7a9.74 9.74 0 0 0 5.39-1.61" />
      <line x1="2" x2="22" y1="2" y2="22" />
    </svg>
  );
}

export const Campo = forwardRef<HTMLInputElement, Props>(function Campo(
  {
    id,
    rotulo,
    tipo,
    valor,
    aoMudar,
    autoComplete,
    erro,
    ajuda,
    descritoPor,
    invalido,
    obrigatorio,
    desabilitado,
    modoEntrada,
    maxLength,
    min,
    max,
    className,
    focoInicial,
    comToggleSenha,
  },
  ref,
) {
  const [senhaVisivel, setSenhaVisivel] = useState(false);
  const { descricao } = descricaoDe(id, erro, ajuda, descritoPor);
  const ehEmail = tipo === 'email';
  const tipoEfetivo = tipo === 'password' && senhaVisivel ? 'text' : tipo;
  const comToggle = tipo === 'password' && comToggleSenha;

  return (
    <div className={['campo', className].filter(Boolean).join(' ')}>
      <label className="campo__rotulo" htmlFor={id}>
        {rotulo}
      </label>
      <div className={comToggle ? 'campo__entrada-senha' : undefined}>
        <input
          ref={ref}
          id={id}
          type={tipoEfetivo}
          autoComplete={autoComplete}
          inputMode={modoEntrada ?? (ehEmail ? 'email' : undefined)}
          autoCapitalize={ehEmail ? 'none' : undefined}
          spellCheck={ehEmail ? false : undefined}
          maxLength={maxLength}
          min={min}
          max={max}
          autoFocus={focoInicial}
          disabled={desabilitado}
          value={valor}
          onChange={(e) => aoMudar(e.target.value)}
          aria-invalid={erro || invalido ? true : undefined}
          aria-required={obrigatorio || undefined}
          aria-describedby={descricao}
        />
        {comToggle && (
          <button
            type="button"
            className="campo__toggle-senha"
            aria-label={senhaVisivel ? 'Ocultar senha' : 'Mostrar senha'}
            aria-pressed={senhaVisivel}
            tabIndex={-1}
            onClick={() => setSenhaVisivel((v) => !v)}
          >
            <IconeOlho visivel={senhaVisivel} />
          </button>
        )}
      </div>
      <Mensagens id={id} erro={erro} ajuda={ajuda} />
    </div>
  );
});

interface PropsSelecao extends PropsBase {
  valor: string;
  aoMudar: (valor: string) => void;
  opcoes: readonly { valor: string; rotulo: string }[];
  /** Texto da opção vazia (ex.: "Selecione"). Sem ele, não há opção vazia. */
  opcaoVazia?: string;
  className?: string;
}

export const CampoSelecao = forwardRef<HTMLSelectElement, PropsSelecao>(function CampoSelecao(
  {
    id,
    rotulo,
    valor,
    aoMudar,
    opcoes,
    opcaoVazia,
    erro,
    ajuda,
    descritoPor,
    invalido,
    obrigatorio,
    desabilitado,
    className,
  },
  ref,
) {
  const { descricao } = descricaoDe(id, erro, ajuda, descritoPor);
  return (
    <div className={['campo', className].filter(Boolean).join(' ')}>
      <label className="campo__rotulo" htmlFor={id}>
        {rotulo}
      </label>
      <select
        ref={ref}
        id={id}
        disabled={desabilitado}
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
        aria-invalid={erro || invalido ? true : undefined}
        aria-required={obrigatorio || undefined}
        aria-describedby={descricao}
      >
        {opcaoVazia !== undefined && <option value="">{opcaoVazia}</option>}
        {opcoes.map((opcao) => (
          <option key={opcao.valor} value={opcao.valor}>
            {opcao.rotulo}
          </option>
        ))}
      </select>
      <Mensagens id={id} erro={erro} ajuda={ajuda} />
    </div>
  );
});

interface PropsTextoLongo extends PropsBase {
  valor: string;
  aoMudar: (valor: string) => void;
  maxLength?: number;
  linhas?: number;
  className?: string;
}

export const CampoTextoLongo = forwardRef<HTMLTextAreaElement, PropsTextoLongo>(
  function CampoTextoLongo(
    {
      id,
      rotulo,
      valor,
      aoMudar,
      erro,
      ajuda,
      descritoPor,
      invalido,
      maxLength,
      linhas = 3,
      className,
    },
    ref,
  ) {
    const { descricao } = descricaoDe(id, erro, ajuda, descritoPor);
    return (
      <div className={['campo', className].filter(Boolean).join(' ')}>
        <label className="campo__rotulo" htmlFor={id}>
          {rotulo}
        </label>
        <textarea
          ref={ref}
          id={id}
          rows={linhas}
          maxLength={maxLength}
          value={valor}
          onChange={(e) => aoMudar(e.target.value)}
          aria-invalid={erro || invalido ? true : undefined}
          aria-describedby={descricao}
        />
        <Mensagens id={id} erro={erro} ajuda={ajuda} />
      </div>
    );
  },
);

interface PropsMarcacao {
  id: string;
  rotulo: ReactNode;
  marcado: boolean;
  aoMudar: (marcado: boolean) => void;
  erro?: string | undefined;
  ajuda?: ReactNode;
  className?: string;
  /** Inválida por um erro do grupo (ex.: "marque ao menos um dia"), descrito em `descritoPor`. */
  invalido?: boolean;
  descritoPor?: string | undefined;
  desabilitado?: boolean;
}

/** Caixa de marcação com área de toque de 44 px (o rótulo inteiro é clicável). */
export const CaixaMarcacao = forwardRef<HTMLInputElement, PropsMarcacao>(function CaixaMarcacao(
  { id, rotulo, marcado, aoMudar, erro, ajuda, className, invalido, descritoPor, desabilitado },
  ref,
) {
  const { descricao } = descricaoDe(id, erro, ajuda, descritoPor);
  return (
    <div className={['campo campo--marcacao', className].filter(Boolean).join(' ')}>
      <label className="marcacao" htmlFor={id}>
        <input
          ref={ref}
          id={id}
          type="checkbox"
          disabled={desabilitado}
          checked={marcado}
          onChange={(e) => aoMudar(e.target.checked)}
          aria-invalid={erro || invalido ? true : undefined}
          aria-describedby={descricao}
        />
        <span>{rotulo}</span>
      </label>
      <Mensagens id={id} erro={erro} ajuda={ajuda} />
    </div>
  );
});
