import { useCallback, useId, useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import { distribuirErro } from '../../api/erros';

export type ErrosCampos<C extends string> = Partial<Record<C, string>>;

export interface OpcoesEnvio<C extends string> {
  /** Validação local; devolve as mensagens por campo (vazio = válido). */
  validar?: () => ErrosCampos<C>;
  /** A chamada à API. Exceções viram erros de campo ou mensagem geral. */
  acao: () => Promise<void>;
  /** Liga códigos de erro sem `campos` a um campo (ex.: { ALUNO_NUMERO_DUPLICADO: 'numero' }). */
  porCodigo?: Partial<Record<string, C>>;
  /** Traduz chaves de `campos` do servidor para campos da tela. */
  apelidos?: Partial<Record<string, C>>;
}

function focar(id: string | undefined) {
  if (id) document.getElementById(id)?.focus();
}

/**
 * Padrão de formulário do Alcance (docs/engenharia/frontend.md, item 8):
 * - validação no envio, com mensagem por campo e aria-invalid;
 * - foco no primeiro campo inválido ou no aviso geral (`idGeral`);
 * - aria-disabled durante o envio, com bloqueio de duplo envio.
 *
 * `campos` liga cada campo ao id do elemento que recebe o foco, na ordem da tela.
 * O foco é levado pelo id (e não por ref) para que o hook não exponha refs à renderização.
 */
export function useFormulario<C extends string>(campos: Readonly<Record<C, string>>) {
  const [erros, setErros] = useState<ErrosCampos<C>>({});
  const [geral, setGeral] = useState<string | null>(null);
  const [enviando, setEnviando] = useState(false);
  const enviandoRef = useRef(false);
  const idGeral = `${useId()}-erro-geral`;

  const exibir = useCallback(
    (novos: ErrosCampos<C>, mensagemGeral: string | null) => {
      flushSync(() => {
        setErros(novos);
        setGeral(mensagemGeral);
      });
      const primeiro = (Object.keys(campos) as C[]).find((campo) => novos[campo]);
      if (primeiro) focar(campos[primeiro]);
      else if (mensagemGeral) focar(idGeral);
    },
    [campos, idGeral],
  );

  const limpar = useCallback(() => {
    setErros({});
    setGeral(null);
  }, []);

  /** Trata o envio; devolve true quando a ação terminou sem erro. */
  const enviar = useCallback(
    async (evento: FormEvent | null, opcoes: OpcoesEnvio<C>): Promise<boolean> => {
      evento?.preventDefault();
      if (enviandoRef.current) return false;

      const locais = opcoes.validar?.() ?? {};
      if (Object.values(locais).some(Boolean)) {
        exibir(locais, null);
        return false;
      }

      setErros({});
      setGeral(null);
      enviandoRef.current = true;
      setEnviando(true);
      try {
        await opcoes.acao();
        return true;
      } catch (causa) {
        const distribuido = distribuirErro(
          causa,
          Object.keys(campos) as C[],
          opcoes.porCodigo,
          opcoes.apelidos,
        );
        enviandoRef.current = false;
        setEnviando(false);
        exibir(distribuido.campos, distribuido.geral ?? null);
        return false;
      } finally {
        enviandoRef.current = false;
        setEnviando(false);
      }
    },
    [campos, exibir],
  );

  return { erros, geral, enviando, idGeral, enviar, limpar };
}
