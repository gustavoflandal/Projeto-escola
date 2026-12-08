import { useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import { Link } from 'react-router-dom';
import { ErroApi, MENSAGEM_ERRO_INESPERADO } from '../../api/cliente';
import { solicitarRecuperacao } from '../../api/sessao';
import { Campo } from '../../componentes/formulario/Campo';
import { Marca } from '../../componentes/layout/Marca';
import { MolduraAcesso } from '../../componentes/layout/MolduraAcesso';

const ID_ERRO_SERVIDOR = 'recuperar-erro-servidor';

/** H-007 — pedido do link de recuperação. A resposta é sempre a mesma (não revela contas). */
export function PaginaRecuperarSenha() {
  const [email, setEmail] = useState('');
  const [enviado, setEnviado] = useState(false);
  const [enviando, setEnviando] = useState(false);
  const [erroCampo, setErroCampo] = useState<string | undefined>(undefined);
  const [erroServidor, setErroServidor] = useState<string | null>(null);
  const enviandoRef = useRef(false);
  const refEmail = useRef<HTMLInputElement>(null);

  async function aoEnviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    if (enviandoRef.current) return; // bloqueia o duplo envio

    const emailLimpo = email.trim();
    const local =
      emailLimpo === ''
        ? 'Informe o e-mail.'
        : !emailLimpo.includes('@')
          ? 'Informe um e-mail válido.'
          : undefined;
    if (local) {
      flushSync(() => {
        setErroCampo(local);
        setErroServidor(null);
      });
      refEmail.current?.focus();
      return;
    }

    setErroCampo(undefined);
    setErroServidor(null);
    enviandoRef.current = true;
    setEnviando(true);
    try {
      await solicitarRecuperacao(emailLimpo);
      setEnviado(true);
    } catch (causa) {
      flushSync(() =>
        setErroServidor(causa instanceof ErroApi ? causa.mensagem : MENSAGEM_ERRO_INESPERADO),
      );
      refEmail.current?.focus();
    } finally {
      enviandoRef.current = false;
      setEnviando(false);
    }
  }

  return (
    <MolduraAcesso>
      <Marca largura={220} className="moldura-acesso__marca" />
      <h1>Recuperar senha</h1>

      {enviado ? (
        <p className="aviso aviso--info" role="status">
          Se o e-mail estiver cadastrado, você receberá um link para criar uma nova senha. O link
          vale por 30 minutos e só pode ser usado uma vez.
        </p>
      ) : (
        <>
          <p className="moldura-acesso__texto">
            Informe o e-mail da sua conta. Enviaremos um link para criar uma nova senha.
          </p>
          {erroServidor && (
            <p id={ID_ERRO_SERVIDOR} className="aviso aviso--erro" role="alert">
              {erroServidor}
            </p>
          )}
          <form
            className="moldura-acesso__formulario"
            onSubmit={(e) => void aoEnviar(e)}
            noValidate
          >
            <Campo
              ref={refEmail}
              id="recuperar-email"
              rotulo="E-mail"
              tipo="email"
              autoComplete="username"
              valor={email}
              aoMudar={setEmail}
              erro={erroCampo}
              descritoPor={erroServidor ? ID_ERRO_SERVIDOR : undefined}
            />
            <button
              type="submit"
              className="botao botao--primario botao--bloco"
              aria-disabled={enviando ? true : undefined}
            >
              {enviando ? 'Enviando…' : 'Enviar link'}
            </button>
          </form>
        </>
      )}

      <Link to="/entrar" className="moldura-acesso__link">
        Voltar para a entrada
      </Link>
    </MolduraAcesso>
  );
}
