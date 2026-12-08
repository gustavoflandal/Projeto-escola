import type { TurmaResumo } from '../../api/sessao';
import { podeEditarTurma, podeVerContatos } from '../../sessao/permissoes';
import { useSessao } from '../../sessao/useSessao';
import { useContextoSelecao } from './useContextoSelecao';

export interface TurmaDoContexto {
  turma: TurmaResumo | undefined;
  /** Pode gerir a turma (campo `gerir` de GET /eu, ADR-0014): inclui, altera e remove. */
  podeEditar: boolean;
  /** Telefone e e-mail de responsáveis. */
  podeVerContatos: boolean;
  /** O usuário não tem nenhuma turma em GET /eu. */
  semTurmas: boolean;
}

export function useTurmaDoContexto(): TurmaDoContexto {
  const { usuario, turmas } = useSessao();
  const { selecao } = useContextoSelecao();
  const turma = turmas.find((t) => t.id === selecao.turma);
  return {
    turma,
    podeEditar: podeEditarTurma(usuario, turma),
    podeVerContatos: podeVerContatos(usuario, turma),
    semTurmas: turmas.length === 0,
  };
}
