import { useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import { useNavigate } from 'react-router-dom';
import { ErroApi, MENSAGEM_ERRO_INESPERADO } from '../../api/cliente';
import { TEXTO_POLITICA_SENHA, trocarSenha } from '../../api/sessao';
import { Campo } from '../../componentes/formulario/Campo';
import { Marca } from '../../componentes/layout/Marca';
import { MolduraAcesso } from '../../componentes/layout/MolduraAcesso';
import { useSessao } from '../../sessao/useSessao';
import { validarNovaSenha } from './validacao';

interface Erros {
  senhaAtual?: string | undefined;
  novaSenha?: string | undefined;
  confirmacao?: string | undefined;
  geral?: string | undefined;
}

const ORDEM_CAMPOS = ['senhaAtual', 'novaSenha', 'confirmacao'] as const;
const ID_ERRO_GERAL = 'troca-erro-geral';

/** H-008 — troca de senha (obrigatória no primeiro acesso). */
export function PaginaTrocarSenha() {
  const { usuario, marcarSenhaTrocada, sair } = useSessao();
  const navegar = useNavigate();
  const obrigatoria = usuario?.trocarSenha ?? false;

  const [senhaAtual, setSenhaAtual] = useState('');
  const [novaSenha, setNovaSenha] = useState('');
  const [confirmacao, setConfirmacao] = useState('');
  const [erros, setErros] = useState<Erros>({});
  const [enviando, setEnviando] = useState(false);
  const enviandoRef = useRef(false);
  const refAtual = useRef<HTMLInputElement>(null);
  const refNova = useRef<HTMLInputElement>(null);
  const refConfirmacao = useRef<HTMLInputElement>(null);

  /** Mostra os erros e leva o foco ao primeiro campo com erro (WCAG 2.4.3 e 3.3.1). */
  function exibirErros(novos: Erros) {
    flushSync(() => setErros(novos));
    const primeiro = ORDEM_CAMPOS.find((campo) => novos[campo]) ?? 'senhaAtual';
    const alvo = { senhaAtual: refAtual, novaSenha: refNova, confirmacao: refConfirmacao }[
      primeiro
    ];
    alvo.current?.focus();
  }

  async function aoEnviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault();
    if (enviandoRef.current) return; // bloqueia o duplo envio

    const locais: Erros = {};
    if (senhaAtual === '') locais.senhaAtual = 'Informe a senha atual.';
    Object.assign(locais, validarNovaSenha(novaSenha, confirmacao));
    if (ORDEM_CAMPOS.some((campo) => locais[campo])) {
      exibirErros(locais);
      return;
    }

    setErros({});
    enviandoRef.current = true;
    setEnviando(true);
    try {
      await trocarSenha(senhaAtual, novaSenha);
      marcarSenhaTrocada();
      navegar('/', { replace: true });
    } catch (causa) {
      enviandoRef.current = false;
      setEnviando(false);
      if (!(causa instanceof ErroApi)) {
        exibirErros({ geral: MENSAGEM_ERRO_INESPERADO });
      } else if (causa.codigo === 'SENHA_ATUAL_INCORRETA') {
        exibirErros({ senhaAtual: causa.mensagem });
      } else if (causa.codigo === 'SENHA_FRACA') {
        exibirErros({ novaSenha: causa.campos?.novaSenha ?? causa.mensagem });
      } else {
        exibirErros({ geral: causa.mensagem });
      }
    }
  }

  return (
    <MolduraAcesso>
      <Marca largura={220} className="moldura-acesso__marca" />
      <h1>Trocar senha</h1>
      {obrigatoria && (
        <p className="aviso aviso--info">
          Este é o seu primeiro acesso. Defina uma nova senha para continuar.
        </p>
      )}
      {erros.geral && (
        <p id={ID_ERRO_GERAL} className="aviso aviso--erro" role="alert">
          {erros.geral}
        </p>
      )}

      <form className="moldura-acesso__formulario" onSubmit={(e) => void aoEnviar(e)} noValidate>
        <Campo
          ref={refAtual}
          id="troca-atual"
          rotulo="Senha atual"
          tipo="password"
          valor={senhaAtual}
          aoMudar={setSenhaAtual}
          autoComplete="current-password"
          erro={erros.senhaAtual}
          descritoPor={erros.geral ? ID_ERRO_GERAL : undefined}
          comToggleSenha
        />
        <Campo
          ref={refNova}
          id="troca-nova"
          rotulo="Nova senha"
          tipo="password"
          valor={novaSenha}
          aoMudar={setNovaSenha}
          autoComplete="new-password"
          ajuda={TEXTO_POLITICA_SENHA}
          erro={erros.novaSenha}
          comToggleSenha
        />
        <Campo
          ref={refConfirmacao}
          id="troca-confirmacao"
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

      {obrigatoria ? (
        <button
          type="button"
          className="botao botao--secundario botao--bloco"
          onClick={() => void sair().then(() => navegar('/entrar', { replace: true }))}
        >
          Sair
        </button>
      ) : (
        <button type="button" className="botao botao--secundario botao--bloco" onClick={() => navegar(-1)}>
          Cancelar
        </button>
      )}
    </MolduraAcesso>
  );
}
