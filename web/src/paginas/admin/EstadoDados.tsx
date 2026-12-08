import type { ReactNode } from 'react';
import { EstadoTela } from '../../componentes/dados/EstadoTela';

interface Props {
  carregando: boolean;
  /** Mensagem do envelope de erro da API (já em português). */
  erro?: string | null;
  vazio: boolean;
  /** Título do estado vazio, ex.: "Nenhuma disciplina". */
  tituloVazio?: string;
  textoVazio: string;
  /** Ação do estado vazio, ex.: botão "Nova disciplina". */
  acaoVazio?: ReactNode;
  /** Quando informado, o erro ganha o botão "Tentar de novo". */
  aoTentarDeNovo?: () => void;
}

/** Carregando, vazio e erro de uma lista da administração/alunos, com ação em cada estado. */
export function EstadoDados({
  carregando,
  erro,
  vazio,
  tituloVazio,
  textoVazio,
  acaoVazio,
  aoTentarDeNovo,
}: Props) {
  if (erro) {
    return (
      <EstadoTela
        estado="erro"
        titulo="Não foi possível carregar"
        acao={
          aoTentarDeNovo && (
            <button type="button" className="botao botao--secundario" onClick={aoTentarDeNovo}>
              Tentar de novo
            </button>
          )
        }
      >
        {erro}
      </EstadoTela>
    );
  }
  if (carregando && vazio) return <EstadoTela estado="carregando">Carregando…</EstadoTela>;
  if (vazio) {
    return (
      <EstadoTela estado="vazio" {...(tituloVazio ? { titulo: tituloVazio } : {})} acao={acaoVazio}>
        {textoVazio}
      </EstadoTela>
    );
  }
  return null;
}
