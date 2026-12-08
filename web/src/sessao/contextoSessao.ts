import { createContext } from 'react';
import type { TurmaResumo, Usuario } from '../api/sessao';

export type SituacaoSessao = 'carregando' | 'autenticado' | 'anonimo' | 'indisponivel';

export interface ValorSessao {
  situacao: SituacaoSessao;
  usuario: Usuario | null;
  turmas: TurmaResumo[];
  /** Mensagem quando a verificação inicial falhou por rede ou servidor. */
  erroVerificacao: string | null;
  entrar: (email: string, senha: string) => Promise<Usuario>;
  sair: () => Promise<void>;
  recarregar: () => Promise<void>;
  marcarSenhaTrocada: () => void;
}

export const ContextoSessao = createContext<ValorSessao | null>(null);
