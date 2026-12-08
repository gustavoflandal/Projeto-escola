// Cliente tipado das rotas do marco M2 (seção 4 do contrato). Todas autenticadas.
import { requisitar } from './cliente';
import type {
  AulaChamada,
  ChamadaDoDia,
  ConsultaPaginada,
  DadosConteudo,
  DadosGradeHoraria,
  GradeHoraria,
  GradeMensal,
  MarcacaoEnvio,
  NumeroPeriodo,
  Pagina,
  Pendencia,
  RegistroConteudo,
} from './tipos';

const id = (valor: string) => encodeURIComponent(valor);

function consulta(parametros: Record<string, string | number | undefined | null>): string {
  const busca = new URLSearchParams();
  for (const [chave, valor] of Object.entries(parametros)) {
    if (valor !== undefined && valor !== null && valor !== '') busca.set(chave, String(valor));
  }
  const texto = busca.toString();
  return texto ? `?${texto}` : '';
}

// ---------- Chamada do dia ----------

export const obterChamadaDoDia = (turmaId: string, data: string) =>
  requisitar<ChamadaDoDia>('GET', `/turmas/${id(turmaId)}/chamada/${id(data)}`);

/** Grava as marcações alteradas de uma aula (idempotente). Devolve a aula atualizada. */
export const gravarChamada = (
  turmaId: string,
  data: string,
  ordem: number,
  marcacoes: MarcacaoEnvio[],
) =>
  requisitar<AulaChamada>(
    'PUT',
    `/turmas/${id(turmaId)}/chamada/${id(data)}${consulta({ aula: ordem })}`,
    { marcacoes },
  );

// ---------- Aula extra (D-25, seção 8 do contrato) ----------

/** Cria a aula extra da disciplina no dia (201): a aula, com `extra: true` e a próxima ordem. */
export const criarAulaExtra = (turmaId: string, data: string, disciplinaId: string) =>
  requisitar<AulaChamada>('POST', `/turmas/${id(turmaId)}/chamada/${id(data)}/aulas-extras`, {
    disciplinaId,
  });

/** Exclui a aula extra ainda sem chamada e sem conteúdo (204). */
export const excluirAulaExtra = (turmaId: string, data: string, ordem: number) =>
  requisitar<undefined>(
    'DELETE',
    `/turmas/${id(turmaId)}/chamada/${id(data)}/aulas/${id(String(ordem))}`,
  );

// ---------- Grade mensal ----------

export const obterGradeMensal = (turmaId: string, mes: string, disciplinaId?: string | null) =>
  requisitar<GradeMensal>(
    'GET',
    `/turmas/${id(turmaId)}/chamada${consulta({ mes, disciplinaId })}`,
  );

// ---------- Conteúdo ----------

export interface ConsultaConteudos {
  periodo: NumeroPeriodo;
  busca?: string;
  disciplinaId?: string | null;
}

export const listarConteudos = (
  turmaId: string,
  { periodo, busca, disciplinaId }: ConsultaConteudos,
) =>
  requisitar<RegistroConteudo[]>(
    'GET',
    `/turmas/${id(turmaId)}/conteudos${consulta({ periodo, busca: busca?.trim(), disciplinaId })}`,
  );

export const gravarConteudo = (
  turmaId: string,
  data: string,
  ordem: number,
  dados: DadosConteudo,
) =>
  requisitar<RegistroConteudo>(
    'PUT',
    `/turmas/${id(turmaId)}/conteudos/${id(data)}${consulta({ aula: ordem })}`,
    dados,
  );

// ---------- Grade horária ----------

export const obterGradeHoraria = (turmaId: string, data?: string) =>
  requisitar<GradeHoraria>('GET', `/turmas/${id(turmaId)}/grade-horaria${consulta({ data })}`);

export const gravarGradeHoraria = (turmaId: string, dados: DadosGradeHoraria) =>
  requisitar<GradeHoraria>('PUT', `/turmas/${id(turmaId)}/grade-horaria`, dados);

// ---------- Pendências ----------

export const listarPendencias = ({ pagina, tamanhoPagina }: ConsultaPaginada = {}) =>
  requisitar<Pagina<Pendencia>>('GET', `/painel/pendencias${consulta({ pagina, tamanhoPagina })}`);

export const aplicarConteudo = (turmaId: string, data: string, ordem: number): Promise<void> =>
  requisitar<void>('PATCH', `/turmas/${id(turmaId)}/conteudos/${data}/${ordem}/aplicar`);
