// Cliente tipado das rotas do marco M5 — médias, boletim e análise mínima.
// (docs/arquitetura/marcos/m5-medias-boletim.md, seção 5)
import { requisitar } from './cliente';
import type {
  QuadroTurma,
  DadosBoletim,
  RespostaAlertas,
  RespostaMatrizCalor,
  RespostaCobertura,
} from './tipos';

const id = (valor: string) => encodeURIComponent(valor);

function consulta(parametros: Record<string, string | undefined>): string {
  const busca = new URLSearchParams();
  for (const [chave, valor] of Object.entries(parametros)) {
    if (valor !== undefined && valor !== '') busca.set(chave, valor);
  }
  const texto = busca.toString();
  return texto ? `?${texto}` : '';
}

// ---------- Quadro de médias (H-502) ----------

/**
 * Retorna o quadro aluno × disciplina × bimestre para a turma indicada (RF-BOL-03).
 * Auth: qualquer perfil com vínculo na turma; sem vínculo → 404 (ADR-0004).
 */
export const buscarMedias = (turmaId: string): Promise<QuadroTurma> =>
  requisitar<QuadroTurma>('GET', `/turmas/${id(turmaId)}/medias`);

// ---------- Boletim individual (H-504) ----------

/**
 * Retorna o boletim individual do aluno em JSON (RF-BOL-04).
 * Auth: professor com vínculo + regente + coord + admin; sem vínculo → 404 (ADR-0004).
 */
export const buscarBoletim = (turmaId: string, alunoId: string): Promise<DadosBoletim> =>
  requisitar<DadosBoletim>('GET', `/turmas/${id(turmaId)}/alunos/${id(alunoId)}/boletim`);

/**
 * Navega para o download do boletim em HTML (para impressão/PDF).
 * O download é auditado pelo servidor (regra inegociável 12, RNF-15).
 */
export function baixarBoletimHtml(turmaId: string, alunoId: string): void {
  window.location.assign(
    `/api/v1/turmas/${id(turmaId)}/alunos/${id(alunoId)}/boletim.html`,
  );
}

// ---------- Alertas (H-505) ----------

/**
 * Retorna até 5 alertas ativos para a turma (RF-ANA-05).
 * Auth: qualquer perfil com vínculo na turma.
 */
export const buscarAlertas = (turmaId: string): Promise<RespostaAlertas> =>
  requisitar<RespostaAlertas>('GET', `/turmas/${id(turmaId)}/alertas`);

// ---------- G3 — Mapa de calor (H-506) ----------

/**
 * Retorna a matriz objetivo × aluno com taxa de êxito (RF-ANA-01 parcial).
 * Auth: professor com vínculo na disciplina + coord + admin.
 */
export const buscarMatrizCalor = (
  turmaId: string,
  disciplinaId: string,
  periodoId: string,
): Promise<RespostaMatrizCalor> =>
  requisitar<RespostaMatrizCalor>(
    'GET',
    `/analise/matriz${consulta({ turmaId, disciplinaId, periodoId })}`,
  );

// ---------- G6 — Cobertura por disciplina (H-507) ----------

/**
 * Retorna a cobertura do bimestre por disciplina (RF-ANA-01 parcial).
 * Auth: qualquer perfil com vínculo na turma.
 */
export const buscarCobertura = (
  turmaId: string,
  periodoId: string,
): Promise<RespostaCobertura> =>
  requisitar<RespostaCobertura>(
    'GET',
    `/analise/cobertura${consulta({ turmaId, periodoId })}`,
  );
