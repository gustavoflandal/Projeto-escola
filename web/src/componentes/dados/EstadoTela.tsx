import type { ReactNode } from 'react';

interface Props {
  /** Qual dos três estados não-sucesso a tela está mostrando. */
  estado: 'carregando' | 'vazio' | 'erro';
  /** Linha de destaque (opcional), ex.: "Nenhum aluno cadastrado". */
  titulo?: string;
  /** Texto explicativo. Em erro, use a `mensagem` do envelope da API. */
  children?: ReactNode;
  /** Ação (botão "Tentar de novo", "Cadastrar aluno"…), dentro de `.acoes`. */
  acao?: ReactNode;
}

/**
 * Bloco padrão de carregando, vazio e erro de uma tela de dados. Erro anuncia com
 * role="alert"; carregando, com role="status". Vazio é texto estático.
 */
export function EstadoTela({ estado, titulo, children, acao }: Props) {
  const papel = estado === 'erro' ? 'alert' : estado === 'carregando' ? 'status' : undefined;
  const classe = estado === 'vazio' ? 'estado-tela' : `estado-tela estado-tela--${estado}`;
  return (
    <div className={classe} role={papel} aria-busy={estado === 'carregando' ? true : undefined}>
      {titulo && <p className="estado-tela__titulo">{titulo}</p>}
      {children && <p className="estado-tela__texto">{children}</p>}
      {acao && <div className="acoes">{acao}</div>}
    </div>
  );
}
