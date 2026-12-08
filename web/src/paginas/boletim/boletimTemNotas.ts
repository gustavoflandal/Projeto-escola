import type { DadosBoletim } from '../../api/tipos';

/** O boletim tem algum período por notas ou misto? (Sem isso, a memória fica como era.) */
export function boletimTemNotas(dados: DadosBoletim): boolean {
  return dados.disciplinas.some(
    (d) => (d.modalidades ?? []).some((m) => m !== 'objetivos') || (d.memoriaNotas ?? []).some((m) => m != null),
  );
}
