// Textos do painel de alertas (RF-ANA-05, D-79 C), em pt-BR. Módulo próprio, pronto para a extração do dicionário
// do M10 (skill textos-e-idioma). A frequência chega já formatada (vírgula e "%"): a tela não calcula nada.

export const T_ALERTAS = {
  /** "Maria (nº 3): frequência acumulada de 59,5%" */
  frequenciaEmRisco: (nome: string, numero: number, frequencia: string) =>
    `${nome} (nº ${numero}): frequência acumulada de ${frequencia}`,
  /** Aviso de quem o corte em 5 escondeu; singular com 1, plural com 2 ou mais. */
  maisEmRisco: (n: number) =>
    n === 1
      ? 'e mais 1 aluno com frequência em risco'
      : `e mais ${n} alunos com frequência em risco`,
};
