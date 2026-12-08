/** Explica o que fazer quando a tela depende de uma turma e nenhuma está escolhida. */
export function AvisoSemTurma({ semTurmas }: { semTurmas: boolean }) {
  return (
    <p className="aviso aviso--info">
      {semTurmas
        ? 'Você ainda não tem turma vinculada. Peça à coordenação ou à administração para vincular você a uma turma.'
        : 'Escolha uma turma no seletor de contexto, no alto da página (em telas menores, toque no resumo do contexto, ao lado do botão Menu), para ver esta tela.'}
    </p>
  );
}
