// Cliente tipado das rotas do marco M1 (seção 3 do contrato). Todas autenticadas:
// o cliente envia X-CSRF-Token nas escritas e converte o envelope de erro em ErroApi.
import { requisitar } from './cliente';
import type {
  AlteracaoAluno,
  AlteracaoDia,
  AlteracaoDisciplina,
  AlteracaoResponsavel,
  AlteracaoTurma,
  AlteracaoUsuario,
  Aluno,
  AnoLetivo,
  ConsultaPaginada,
  Calendario,
  DadosPeriodo,
  DadosEscola,
  DadosVinculo,
  DiaLetivo,
  Disciplina,
  Escola,
  InclusaoDias,
  NovaDisciplina,
  NovaTurma,
  NovoAluno,
  NovoAnoLetivo,
  NovoResponsavel,
  NovoUsuario,
  NumeroPeriodo,
  Pagina,
  Responsavel,
  ResultadoInclusao,
  Turma,
  UsuarioAdmin,
  UsuarioCriado,
} from './tipos';

const id = (valor: string) => encodeURIComponent(valor);

function consulta(parametros: Record<string, string | number | boolean | undefined>): string {
  const busca = new URLSearchParams();
  for (const [chave, valor] of Object.entries(parametros)) {
    if (valor !== undefined && valor !== false) busca.set(chave, String(valor));
  }
  const texto = busca.toString();
  return texto ? `?${texto}` : '';
}

// ---------- Escola ----------

export const obterEscola = () => requisitar<Escola>('GET', '/escola');
export const salvarEscola = (dados: DadosEscola) => requisitar<Escola>('PUT', '/escola', dados);

// ---------- Disciplinas ----------

export const listarDisciplinas = (incluirInativas = false) =>
  requisitar<Disciplina[]>('GET', `/disciplinas${consulta({ incluirInativas })}`);
export const criarDisciplina = (dados: NovaDisciplina) =>
  requisitar<Disciplina>('POST', '/disciplinas', dados);
export const alterarDisciplina = (disciplinaId: string, dados: AlteracaoDisciplina) =>
  requisitar<Disciplina>('PATCH', `/disciplinas/${id(disciplinaId)}`, dados);

// ---------- Usuários ----------

export interface ConsultaUsuarios extends ConsultaPaginada {
  /** Nome ou e-mail, sem distinguir maiúsculas nem acentos. */
  busca?: string;
  incluirInativos?: boolean;
}

/** GET /usuarios, paginado no servidor (ADR-0013). */
export const listarUsuarios = ({ busca, ...resto }: ConsultaUsuarios = {}) =>
  requisitar<Pagina<UsuarioAdmin>>(
    'GET',
    `/usuarios${consulta({ ...resto, busca: busca?.trim() || undefined })}`,
  );

/** Tamanho máximo de página aceito pelo servidor. */
export const TAMANHO_PAGINA_MAXIMO = 100;

/**
 * Todos os professores ativos, para os selects de regente e de professor do vínculo.
 * Pagina pela API com tamanhoPagina=100 até cobrir o total.
 */
export async function listarProfessoresAtivos(): Promise<UsuarioAdmin[]> {
  const todos: UsuarioAdmin[] = [];
  for (let pagina = 1; ; pagina += 1) {
    const resposta = await listarUsuarios({ pagina, tamanhoPagina: TAMANHO_PAGINA_MAXIMO });
    todos.push(...resposta.itens);
    const acabou = resposta.itens.length === 0 || pagina * resposta.tamanhoPagina >= resposta.total;
    if (acabou) break;
  }
  return todos.filter((u) => u.perfil === 'professor' && u.ativo);
}
export const criarUsuario = (dados: NovoUsuario) =>
  requisitar<UsuarioCriado>('POST', '/usuarios', dados);
export const alterarUsuario = (usuarioId: string, dados: AlteracaoUsuario) =>
  requisitar<UsuarioAdmin>('PATCH', `/usuarios/${id(usuarioId)}`, dados);
export const gerarSenhaTemporaria = (usuarioId: string) =>
  requisitar<{ senhaTemporaria: string }>(
    'POST',
    `/usuarios/${id(usuarioId)}/senha-temporaria`,
    {},
  );

// ---------- Anos letivos ----------

export const listarAnosLetivos = () => requisitar<AnoLetivo[]>('GET', '/anos-letivos');
export const criarAnoLetivo = (dados: NovoAnoLetivo) =>
  requisitar<AnoLetivo>('POST', '/anos-letivos', dados);
/** PUT: só `numero`, datas e dias. O `peso` não vai: o backend recusa; ele se edita no perfil. */
export const alterarPeriodos =(anoLetivoId: string, periodos: DadosPeriodo[]) =>
  requisitar<AnoLetivo>('PUT', `/anos-letivos/${id(anoLetivoId)}`, { periodos });

// ---------- Turmas e vínculos ----------

export interface ConsultaTurmas extends ConsultaPaginada {
  anoLetivoId?: string;
}

/** GET /turmas, paginado no servidor (ADR-0013). */
export const listarTurmas = (filtros: ConsultaTurmas = {}) =>
  requisitar<Pagina<Turma>>('GET', `/turmas${consulta({ ...filtros })}`);
export const obterTurma = (turmaId: string) => requisitar<Turma>('GET', `/turmas/${id(turmaId)}`);
export const criarTurma = (dados: NovaTurma) => requisitar<Turma>('POST', '/turmas', dados);
export const alterarTurma = (turmaId: string, dados: AlteracaoTurma) =>
  requisitar<Turma>('PATCH', `/turmas/${id(turmaId)}`, dados);
export const salvarVinculos = (turmaId: string, vinculos: DadosVinculo[]) =>
  requisitar<Turma>('PUT', `/turmas/${id(turmaId)}/disciplinas`, { vinculos });

// ---------- Alunos ----------

export const listarAlunos = (turmaId: string, incluirInativos = false) =>
  requisitar<Aluno[]>('GET', `/turmas/${id(turmaId)}/alunos${consulta({ incluirInativos })}`);
export const criarAluno = (turmaId: string, dados: NovoAluno) =>
  requisitar<Aluno>('POST', `/turmas/${id(turmaId)}/alunos`, dados);
export const alterarAluno = (alunoId: string, dados: AlteracaoAluno) =>
  requisitar<Aluno>('PATCH', `/alunos/${id(alunoId)}`, dados);
export const renumerarAlunos = (turmaId: string) =>
  requisitar<Aluno[]>('POST', `/turmas/${id(turmaId)}/alunos/renumerar`, {});
export const desativarAluno = (alunoId: string, dataSaida?: string) =>
  requisitar<undefined>('DELETE', `/alunos/${id(alunoId)}${consulta({ dataSaida })}`);

export const reativarAluno = (alunoId: string) =>
  requisitar<Aluno>('POST', `/alunos/${id(alunoId)}/reativar`, {});

// ---------- Responsáveis ----------

export const listarResponsaveis = (alunoId: string) =>
  requisitar<Responsavel[]>('GET', `/alunos/${id(alunoId)}/responsaveis`);
export const criarResponsavel = (alunoId: string, dados: NovoResponsavel) =>
  requisitar<Responsavel>('POST', `/alunos/${id(alunoId)}/responsaveis`, dados);
export const alterarResponsavel = (
  alunoId: string,
  responsavelId: string,
  dados: AlteracaoResponsavel,
) =>
  requisitar<Responsavel>(
    'PATCH',
    `/alunos/${id(alunoId)}/responsaveis/${id(responsavelId)}`,
    dados,
  );
export const removerResponsavel = (alunoId: string, responsavelId: string) =>
  requisitar<undefined>('DELETE', `/alunos/${id(alunoId)}/responsaveis/${id(responsavelId)}`);

// ---------- Calendário ----------

export const listarDiasLetivos = (turmaId: string, periodo?: NumeroPeriodo) =>
  requisitar<Calendario>('GET', `/turmas/${id(turmaId)}/dias-letivos${consulta({ periodo })}`);
export const incluirDiasLetivos = (turmaId: string, dados: InclusaoDias) =>
  requisitar<ResultadoInclusao>('POST', `/turmas/${id(turmaId)}/dias-letivos`, dados);
export const alterarDiaLetivo = (diaId: string, dados: AlteracaoDia) =>
  requisitar<DiaLetivo>('PATCH', `/dias-letivos/${id(diaId)}`, dados);
export const removerDiaLetivo = (diaId: string) =>
  requisitar<undefined>('DELETE', `/dias-letivos/${id(diaId)}`);

// ---------- Configuração SMTP ----------

export const obterConfiguracaoSMTP = () =>
  requisitar<import('./tipos').ConfiguracaoSMTP>('GET', '/configuracao/smtp');
export const salvarConfiguracaoSMTP = (dados: import('./tipos').ConfiguracaoSMTP) =>
  requisitar<import('./tipos').ConfiguracaoSMTP>('PUT', '/configuracao/smtp', dados);
