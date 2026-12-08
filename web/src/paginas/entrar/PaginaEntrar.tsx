import { useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import { Link, Navigate, useLocation, useNavigate } from 'react-router-dom';
import { ErroApi, MENSAGEM_ERRO_INESPERADO } from '../../api/cliente';
import { Campo } from '../../componentes/formulario/Campo';
import { Marca } from '../../componentes/layout/Marca';
import { MolduraAcesso } from '../../componentes/layout/MolduraAcesso';
import { useSessao } from '../../sessao/useSessao';

interface EstadoNavegacao {
  de?: string;
  aviso?: string;
}

interface Erros {
  email?: string | undefined;
  senha?: string | undefined;
  /** Mensagem do servidor (envelope de erro). */
  servidor?: string | undefined;
}

const ID_ERRO_SERVIDOR = 'entrar-erro-servidor';

/** H-005 — entrada com e-mail e senha. Nada entre o login e o trabalho. */
export function PaginaEntrar() {
  const { entrar, situacao, usuario } = useSessao();
  const navegar = useNavigate();
  const local = useLocation();
  const estadoNav = (local.state ?? {}) as EstadoNavegacao;

  const [email, setEmail] = useState('');
  const [senha, setSenha] = useState('');
  const [erros, setErros] = useState<Erros>({});
  const [enviando, setEnviando] = useState(false);
  const enviandoRef = useRef(false);
  const refEmail = useRef<HTMLInputElement>(null);
  const refSenha = useRef<HTMLInputElement>(null);

  // Já autenticado (ex.: voltou para /entrar): segue direto.
  if (situacao === 'autenticado' && usuario && !enviando) {
    return <Navigate to={usuario.trocarSenha ? '/trocar-senha' : (estadoNav.de ?? '/')} replace />;
  }

  async function aoEnviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    if (enviandoRef.current) return; // bloqueia o duplo envio

    const locais: Erros = {};
    const emailLimpo = email.trim();
    if (emailLimpo === '') locais.email = 'Informe o e-mail.';
    else if (!emailLimpo.includes('@')) locais.email = 'Informe um e-mail válido.';
    if (senha === '') locais.senha = 'Informe a senha.';
    if (locais.email || locais.senha) {
      // Renderiza os erros antes de mover o foco, para o leitor anunciar a mensagem do campo.
      flushSync(() => setErros(locais));
      (locais.email ? refEmail : refSenha).current?.focus();
      return;
    }

    setErros({});
    enviandoRef.current = true;
    setEnviando(true);
    try {
      const u = await entrar(emailLimpo, senha);
      navegar(u.trocarSenha ? '/trocar-senha' : (estadoNav.de ?? '/'), { replace: true });
    } catch (causa) {
      enviandoRef.current = false;
      flushSync(() => {
        setErros({
          servidor: causa instanceof ErroApi ? causa.mensagem : MENSAGEM_ERRO_INESPERADO,
        });
        setSenha('');
        setEnviando(false);
      });
      // O campo inválido após recusa do servidor é a senha (limpa para nova tentativa).
      refSenha.current?.focus();
    }
  }

  return (
    <MolduraAcesso>
      <Marca largura={220} className="moldura-acesso__marca" />
      <h1>Entrar</h1>

      {estadoNav.aviso && !erros.servidor && (
        <p className="aviso aviso--info" role="status">
          {estadoNav.aviso}
        </p>
      )}
      {erros.servidor && (
        <p id={ID_ERRO_SERVIDOR} className="aviso aviso--erro" role="alert">
          {erros.servidor}
        </p>
      )}

      <form className="moldura-acesso__formulario" onSubmit={(e) => void aoEnviar(e)} noValidate>
        <Campo
          ref={refEmail}
          id="entrar-email"
          rotulo="E-mail"
          tipo="email"
          autoComplete="username"
          valor={email}
          aoMudar={setEmail}
          erro={erros.email}
        />
        <Campo
          ref={refSenha}
          id="entrar-senha"
          rotulo="Senha"
          tipo="password"
          autoComplete="current-password"
          valor={senha}
          aoMudar={setSenha}
          erro={erros.senha}
          invalido={Boolean(erros.servidor)}
          descritoPor={erros.servidor ? ID_ERRO_SERVIDOR : undefined}
          comToggleSenha
        />
        <button
          type="submit"
          className="botao botao--primario botao--bloco"
          aria-disabled={enviando ? true : undefined}
        >
          {enviando ? 'Entrando…' : 'Entrar'}
        </button>
      </form>

      <Link to="/recuperar-senha" className="moldura-acesso__link">
        Esqueci minha senha
      </Link>
    </MolduraAcesso>
  );
}
