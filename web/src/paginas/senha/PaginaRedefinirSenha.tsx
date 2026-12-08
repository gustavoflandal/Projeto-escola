import { useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { ErroApi, MENSAGEM_ERRO_INESPERADO } from '../../api/cliente';
import { redefinirSenha, TEXTO_POLITICA_SENHA } from '../../api/sessao';
import { Campo } from '../../componentes/formulario/Campo';
import { Marca } from '../../componentes/layout/Marca';
import { MolduraAcesso } from '../../componentes/layout/MolduraAcesso';
import { temErros, validarNovaSenha, type ErrosNovaSenha } from './validacao';

interface Erros extends ErrosNovaSenha {
  geral?: string | undefined;
  tokenInvalido?: boolean;
}

const ID_ERRO_GERAL = 'redefinir-erro-geral';

/** H-007 — redefinição com o token recebido por e-mail (válido por 30 min, uso único). */
export function PaginaRedefinirSenha() {
  const [params] = useSearchParams();
  const token = params.get('token') ?? '';
  const navegar = useNavigate();

  const [novaSenha, setNovaSenha] = useState('');
  const [confirmacao, setConfirmacao] = useState('');
  const [erros, setErros] = useState<Erros>({});
  const [enviando, setEnviando] = useState(false);
  const enviandoRef = useRef(false);
  const refNova = useRef<HTMLInputElement>(null);
  const refConfirmacao = useRef<HTMLInputElement>(null);
  const refNovoLink = useRef<HTMLAnchorElement>(null);

  /** Mostra os erros e leva o foco ao primeiro ponto a corrigir (WCAG 2.4.3 e 3.3.1). */
  function exibirErros(novos: Erros) {
    flushSync(() => setErros(novos));
    if (novos.tokenInvalido) refNovoLink.current?.focus();
    else if (novos.confirmacao && !novos.novaSenha) refConfirmacao.current?.focus();
    else refNova.current?.focus();
  }

  async function aoEnviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    if (enviandoRef.current) return; // bloqueia o duplo envio

    const locais = validarNovaSenha(novaSenha, confirmacao);
    if (temErros(locais)) {
      exibirErros(locais);
      return;
    }

    setErros({});
    enviandoRef.current = true;
    setEnviando(true);
    try {
      await redefinirSenha(token, novaSenha);
      navegar('/entrar', {
        replace: true,
        state: { aviso: 'Senha redefinida. Entre com a nova senha.' },
      });
    } catch (causa) {
      enviandoRef.current = false;
      setEnviando(false);
      if (!(causa instanceof ErroApi)) {
        exibirErros({ geral: MENSAGEM_ERRO_INESPERADO });
      } else if (causa.codigo === 'SENHA_FRACA') {
        exibirErros({ novaSenha: causa.campos?.novaSenha ?? causa.mensagem });
      } else if (causa.codigo === 'TOKEN_INVALIDO') {
        exibirErros({ geral: causa.mensagem, tokenInvalido: true });
      } else {
        exibirErros({ geral: causa.mensagem });
      }
    }
  }

  const semToken = token === '';

  return (
    <MolduraAcesso>
      <Marca largura={220} className="moldura-acesso__marca" />
      <h1>Criar nova senha</h1>

      {semToken ? (
        <p className="aviso aviso--erro" role="alert">
          O link de recuperação está incompleto. Peça um novo link.
        </p>
      ) : (
        <>
          {erros.geral && (
            <p id={ID_ERRO_GERAL} className="aviso aviso--erro" role="alert">
              {erros.geral}
            </p>
          )}
          <form
            className="moldura-acesso__formulario"
            onSubmit={(e) => void aoEnviar(e)}
            noValidate
          >
            <Campo
              ref={refNova}
              id="redefinir-nova"
              rotulo="Nova senha"
              tipo="password"
              valor={novaSenha}
              aoMudar={setNovaSenha}
              autoComplete="new-password"
              ajuda={TEXTO_POLITICA_SENHA}
              erro={erros.novaSenha}
              descritoPor={erros.geral ? ID_ERRO_GERAL : undefined}
              comToggleSenha
            />
            <Campo
              ref={refConfirmacao}
              id="redefinir-confirmacao"
              rotulo="Confirme a nova senha"
              tipo="password"
              valor={confirmacao}
              aoMudar={setConfirmacao}
              autoComplete="new-password"
              erro={erros.confirmacao}
              comToggleSenha
            />
            <button
              type="submit"
              className="botao botao--primario botao--bloco"
              aria-disabled={enviando ? true : undefined}
            >
              {enviando ? 'Salvando…' : 'Salvar nova senha'}
            </button>
          </form>
        </>
      )}

      {(semToken || erros.tokenInvalido) && (
        <Link ref={refNovoLink} to="/recuperar-senha" className="moldura-acesso__link">
          Pedir um novo link
        </Link>
      )}
      <Link to="/entrar" className="moldura-acesso__link">
        Voltar para a entrada
      </Link>
    </MolduraAcesso>
  );
}
