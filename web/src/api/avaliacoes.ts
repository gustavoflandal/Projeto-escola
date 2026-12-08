// Cliente tipado das rotas de avaliações do marco M3
// (docs/arquitetura/marcos/m3-objetivos-e-avaliacao.md, seção 5).
import { requisitar } from './cliente';
import type { AvaliacaoGravada, GradeAvaliacaoM3, ResultadoGravarAvaliacoes } from './tipos';

const id = (valor: string) => encodeURIComponent(valor);

function consulta(parametros: Record<string, string | undefined>): string {
  const busca = new URLSearchParams();
  for (const [chave, valor] of Object.entries(parametros)) {
    if (valor !== undefined && valor !== '') busca.set(chave, valor);
  }
  const texto = busca.toString();
  return texto ? `?${texto}` : '';
}

// ---------- Avaliações (H-307 a H-311) ----------

/** Retorna a grade completa objetivo × aluno (RF-AVA-02). */
export const listarAvaliacoes = (
  turmaId: string,
  periodoId: string,
  disciplinaId: string,
): Promise<GradeAvaliacaoM3> =>
  requisitar<GradeAvaliacaoM3>(
    'GET',
    `/turmas/${id(turmaId)}/avaliacoes${consulta({ periodoId, disciplinaId })}`,
  );

/** Grava avaliações em lote (RF-AVA-03, H-308 e H-309). Idempotente. Retorna 200. */
export const gravarAvaliacoes = (
  turmaId: string,
  disciplinaId: string,
  periodoId: string,
  alteracoes: AvaliacaoGravada[],
): Promise<ResultadoGravarAvaliacoes> =>
  requisitar<ResultadoGravarAvaliacoes>('PUT', '/avaliacoes', {
    turmaId,
    disciplinaId,
    periodoId,
    alteracoes,
  });
