// Tipos do contrato do marco M1 (docs/arquitetura/marcos/m1-estrutura-escolar.md, seção 3).
// Datas no formato AAAA-MM-DD. Referências a usuário aparecem como {id, nome}.

import type {
  CoberturaPeriodo,
  MemoriaNotasPeriodo,
  Modalidade,
  PendenciaNota,
} from './notas';

export type Perfil = 'professor' | 'coordenacao' | 'administrador' | 'instrutor';
export type Turno = 'manha' | 'tarde' | 'integral';
/** ADR-0014: com regente (1º ao 5º ano) ou um professor por disciplina (6º ao 9º ano). */
export type Organizacao = 'unidocente' | 'por_disciplina';
export type CriterioDenominador = 'cadastrados' | 'avaliados';
export type CriterioMediaAnual = 'nota_exata' | 'nota_arredondada';
/** Nível de ensino da série da turma (M8, 10.5). */
export type NivelEnsino = 'fundamental' | 'medio';
/** 1 = segunda-feira ... 6 = sábado. */
export type DiaSemana = 1 | 2 | 3 | 4 | 5 | 6;
/** De 2 a 6 períodos por ano letivo (M8, 10.3); o modelo Brasil sugere 4. */
export type NumeroPeriodo = 1 | 2 | 3 | 4 | 5 | 6;

export interface Referencia {
  id: string;
  nome: string;
}

/** Envelope de listas paginadas no servidor (ADR-0013). A página começa em 1. */
export interface Pagina<T> {
  itens: T[];
  total: number;
  pagina: number;
  tamanhoPagina: number;
}

export interface ConsultaPaginada {
  pagina?: number;
  /** Padrão 25, máximo 100. */
  tamanhoPagina?: number;
}

// ---------- Escola (H-101) ----------

export interface Escola {
  id: string;
  nome: string;
  cnpj: string;
  endereco: string;
  /** D-25: o professor pode criar aula extra (reposição) fora da grade horária. */
  permitirAulaExtra: boolean;
}

export type DadosEscola = Omit<Escola, 'id'>;

// ---------- Disciplinas (H-102) ----------

export interface Disciplina {
  id: string;
  nome: string;
  areaConhecimento: string;
  ordem: number;
  ativa: boolean;
}

export interface NovaDisciplina {
  nome: string;
  areaConhecimento: string;
  ordem: number;
}

export type AlteracaoDisciplina = Partial<NovaDisciplina & { ativa: boolean }>;

// ---------- Usuários (H-103) ----------

export interface UsuarioAdmin {
  id: string;
  nome: string;
  email: string;
  perfil: Perfil;
  ativo: boolean;
  trocarSenha: boolean;
  /** Momento ISO 8601, ou null se nunca acessou. */
  ultimoAcesso: string | null;
}

export interface NovoUsuario {
  nome: string;
  email: string;
  perfil: Perfil;
}

export type AlteracaoUsuario = Partial<NovoUsuario & { ativo: boolean }>;

export interface UsuarioCriado {
  usuario: UsuarioAdmin;
  senhaTemporaria: string;
}

// ---------- Anos letivos (H-104) ----------

export interface Periodo {
  id: string;
  numero: NumeroPeriodo;
  inicio: string;
  fim: string;
  diasPrevistos: number | null;
  /** Peso na média final ponderada (só leitura aqui: o peso se edita no perfil de avaliação). */
  peso?: number;
}

export interface AnoLetivo {
  id: string;
  ano: number;
  periodos: Periodo[];
}

export interface DadosPeriodo {
  numero: NumeroPeriodo;
  inicio: string;
  fim: string;
  diasPrevistos?: number | null;
}

export interface NovoAnoLetivo {
  ano: number;
  /** Código do modelo de perfil (GET /modelos-perfil-avaliacao); padrão "brasil". */
  modelo?: string;
  periodos: DadosPeriodo[];
}

// ---------- Turmas e vínculos (H-105, H-111) ----------

export interface VinculoTurma {
  vinculoId: string;
  disciplinaId: string;
  nome: string;
  ordem: number;
  professor: Referencia | null;
  minha: boolean;
}

/** Série da turma (M8, 10.5): nível e ano de 1 a 9. */
export interface SerieTurma {
  nivel: NivelEnsino;
  ano: number;
}

export interface Turma {
  id: string;
  nome: string;
  turno: Turno;
  ativa: boolean;
  anoLetivo: { id: string; ano: number };
  organizacao: Organizacao;
  /** Nula nas turmas ainda sem série. */
  serie?: SerieTurma | null;
  /** Nulo nas turmas por disciplina. */
  regente: Referencia | null;
  souRegente: boolean;
  /** O usuário pode gerir a turma (alunos, responsáveis, calendário, nome e turno). */
  gerir: boolean;
  disciplinas: VinculoTurma[];
}

export interface NovaTurma {
  anoLetivoId: string;
  nome: string;
  turno: Turno;
  organizacao: Organizacao;
  /** Obrigatório em `unidocente`; omitido em `por_disciplina`. */
  regenteId?: string;
  /** Só a administração define; omitida = sem série. */
  serie?: SerieTurma | null;
}

export type AlteracaoTurma = Partial<{
  nome: string;
  turno: Turno;
  organizacao: Organizacao;
  regenteId: string;
  ativa: boolean;
  /** Ausente não muda; `null` limpa. */
  serie: SerieTurma | null;
}>;

export interface DadosVinculo {
  disciplinaId: string;
  professorId: string | null;
  cargaHoraria?: number;
}

// ---------- Alunos (H-106 a H-108) ----------

export interface Aluno {
  id: string;
  numero: number;
  nome: string;
  dataNascimento: string;
  ativo: boolean;
  dataSaida: string | null;
  observacoes: string | null;
}

export interface NovoAluno {
  nome: string;
  dataNascimento: string;
  numero?: number;
  observacoes?: string;
}

export type AlteracaoAluno = Partial<{
  nome: string;
  dataNascimento: string;
  numero: number;
  observacoes: string;
}>;

// ---------- Responsáveis (H-112) ----------

export interface Responsavel {
  id: string;
  nome: string;
  parentesco: string;
  /** null para quem não é regente da turma nem administrador/coordenação. */
  telefone: string | null;
  email: string | null;
  principal: boolean;
}

export interface NovoResponsavel {
  nome: string;
  parentesco: string;
  telefone?: string;
  email?: string;
  principal: boolean;
}

export type AlteracaoResponsavel = Partial<{
  nome: string;
  parentesco: string;
  telefone: string | null;
  email: string | null;
  principal: boolean;
}>;

// ---------- Calendário (H-109, H-110) ----------

export interface DiaLetivo {
  id: string;
  data: string;
  periodoNumero: NumeroPeriodo;
  letivo: boolean;
  motivoNaoLetivo: string | null;
  /** Extensão do backend (fora do contrato M1): o bimestre foi corrigido à mão (RF-CAL-03). */
  periodoCorrigido?: boolean;
}

export interface TotalPeriodo {
  periodoNumero: NumeroPeriodo;
  letivos: number;
  previstos: number | null;
}

export interface Calendario {
  dias: DiaLetivo[];
  totais: TotalPeriodo[];
}

export type InclusaoDias =
  { datas: string[] } | { intervalo: { inicio: string; fim: string; diasSemana: DiaSemana[] } };

export interface ResultadoInclusao {
  criados: number;
  ignorados: number;
}

export type AlteracaoDia = Partial<{
  letivo: boolean;
  motivoNaoLetivo: string | null;
  periodoNumero: NumeroPeriodo;
}>;

// ---------- Chamada e conteúdo (M2, docs/arquitetura/marcos/m2-chamada-e-conteudo.md) ----------

/** Estado de uma marcação de chamada. Sem marcação é `null`. */
export type EstadoPresenca = 'P' | 'F' | 'FJ';
/** Completa: todo aluno da chamada tem marcação; parcial: alguns; pendente: nenhum. */
export type SituacaoChamada = 'pendente' | 'parcial' | 'completa';

export interface SituacaoDiaLetivo {
  /** A data está no calendário da turma. */
  cadastrado: boolean;
  letivo: boolean;
  motivoNaoLetivo: string | null;
}

export interface AlunoChamada {
  id: string;
  numero: number;
  nome: string;
}

export interface Marcacao {
  alunoId: string;
  estado: EstadoPresenca;
  justificativa: string | null;
}

/** Contagens devolvidas pelo servidor (nunca calculadas na tela). */
export interface TotaisChamada {
  presentes: number;
  faltas: number;
  justificadas: number;
  semMarcacao: number;
}

export interface ConteudoDaAula {
  titulo: string;
  texto: string;
  /** Só na turma com regente (RF-CON-03). */
  disciplinas: Referencia[];
  registradoPor: Referencia | null;
  atualizadoEm: string | null;
  objetivoIds: string[];
  aplicado: boolean;
}

/** Aula do dia (ADR-0015). Na turma com regente, uma só, com `ordem = 1` e sem disciplina. */
export interface AulaChamada {
  ordem: number;
  disciplina: Referencia | null;
  /** Regente, ou professor do vínculo; `null` = "a definir". */
  professor: Referencia | null;
  /** O usuário pode gravar esta aula. */
  lancar: boolean;
  situacao: SituacaoChamada;
  marcacoes: Marcacao[];
  totais: TotaisChamada;
  conteudo: ConteudoDaAula | null;
  /** D-25: aula extra, criada no dia fora da grade horária (`false` nas aulas da grade). */
  extra: boolean;
}

export interface ChamadaDoDia {
  data: string;
  periodo: NumeroPeriodo | null;
  diaLetivo: SituacaoDiaLetivo;
  alunos: AlunoChamada[];
  /** Vazio em dia não letivo, fora do calendário ou sem grade horária vigente. */
  aulas: AulaChamada[];
}

export interface MarcacaoEnvio {
  alunoId: string;
  estado: EstadoPresenca;
  /** Obrigatória (1 a 300 caracteres) em `FJ`; descartada pelo servidor em `P` e `F`. */
  justificativa?: string;
}

// ---------- Grade mensal (H-205) ----------

export interface TotaisContagem {
  presentes: number;
  faltas: number;
  justificadas: number;
}

export interface AulaDoMes {
  data: string;
  ordem: number;
  situacao: SituacaoChamada;
}

export interface LinhaGradeMensal {
  id: string;
  numero: number;
  nome: string;
  ativo: boolean;
  /** `estados[i]` corresponde a `aulas[i]`; `null` = sem marcação. */
  estados: (EstadoPresenca | null)[];
  totais: TotaisContagem;
}

export interface GradeMensal {
  mes: string;
  aulas: AulaDoMes[];
  alunos: LinhaGradeMensal[];
  totaisPorAula: TotaisContagem[];
}

// ---------- Conteúdo (H-207, H-208) ----------

export interface RegistroConteudo {
  data: string;
  ordem: number;
  disciplina: Referencia | null;
  titulo: string;
  texto: string;
  disciplinas: Referencia[];
  registradoPor: Referencia | null;
  atualizadoEm: string | null;
  objetivoIds: string[];
  aplicado: boolean;
}

export interface NovoObjetivoInline {
  descricao: string;
  referencia?: string;
}

export interface DadosConteudo {
  titulo: string;
  texto: string;
  /** Só na turma com regente. */
  disciplinaIds?: string[];
  /** UUIDs dos objetivos já existentes vinculados a esta aula. */
  objetivoIds?: string[];
  /** Objetivos novos a criar e vincular ao conteúdo na mesma transação (D-177). */
  novosObjetivos?: NovoObjetivoInline[];
  /** Disciplina dos novos objetivos (obrigatório na turma com regente quando há novosObjetivos). */
  disciplinaObjetivos?: string;
}

// ---------- Grade horária (D-24) ----------

export interface ItemGradeHoraria {
  diaSemana: DiaSemana;
  ordem: number;
  disciplina: Referencia;
  professor: Referencia | null;
}

export interface GradeHoraria {
  /** `null` quando a turma não tem grade vigente na data. */
  vigenteDesde: string | null;
  itens: ItemGradeHoraria[];
  versoes: { vigenteDesde: string }[];
}

export interface DadosGradeHoraria {
  vigenteDesde: string;
  itens: { diaSemana: DiaSemana; ordem: number; disciplinaId: string }[];
}

// ---------- Objetivos e avaliação (M3, docs/arquitetura/marcos/m3-objetivos-e-avaliacao.md) ----------

export type EstadoAvaliacao = 'A' | 'NA' | 'NAV';

export interface ObjetivoTurma {
  id: string;
  descricao: string;
  referencia?: string;
  ordem: number;
  ativo: boolean;
  totalAvaliacoes: { atingidos: number; naoAtingidos: number; naoAvaliados: number };
  /** atingidos/avaliados, null quando avaliados = 0 (nenhuma avaliação definida). */
  taxaExito: number | null;
  criadoPor: Referencia;
  criadoEm: string;
}

export interface FechamentoInfo {
  id: string;
  situacao: 'aberto' | 'fechado' | 'reaberto';
  fechadoPor?: Referencia;
  fechadoEm?: string;
}

export interface GradeObjetivos {
  disciplina: Referencia;
  periodo: { id: string; numero: number };
  fechamento: FechamentoInfo | null;
  objetivos: ObjetivoTurma[];
  totais: { ativos: number; cadastrados: number };
}

export interface AlunoGrade {
  id: string;
  numero: number;
  nome: string;
  ativo: boolean;
}

export interface AvaliacaoGravada {
  objetivoTurmaId: string;
  alunoId: string;
  estado: EstadoAvaliacao;
}

export interface NotaAluno {
  alunoId: string;
  /** Texto decimal do servidor ("7.5"); null quando avaliados = 0 (nunca 0 — ADR-0002). */
  nota: string | null;
  /** Rótulo do conceito pelo perfil; ausente ou vazio com a expressão numérica ou sem nota. */
  conceito?: string;
  atingidos: number;
  avaliados: number;
  cadastrados: number;
  /**
   * M9a (6.4): na mista, `nota` é a do período composto e esta é a nota só dos objetivos (texto decimal).
   * Omitido fora da mista e sem objetivo avaliado.
   */
  parcelaObjetivos?: string;
}

export interface TaxaObjetivo {
  objetivoTurmaId: string;
  atingidos: number;
  avaliados: number;
  cadastrados: number;
}

export interface GradeAvaliacaoM3 {
  /** M9a (9.5): modalidade do período; "notas" deixa a grade de objetivos em leitura. */
  modalidade?: Modalidade;
  disciplina: Referencia;
  periodo: { id: string; numero: number };
  fechamento: FechamentoInfo | null;
  criterio: CriterioDenominador;
  objetivos: ObjetivoTurma[];
  alunos: AlunoGrade[];
  avaliacoes: AvaliacaoGravada[];
  notasPorAluno: NotaAluno[];
  taxaPorObjetivo: TaxaObjetivo[];
  /** Perfil que calcula as notas do período (M8, 10.7): escala, casas, conceitos e expressão. */
  perfil: PerfilResumo;
}

export interface PendenciaObjetivo {
  objetivoId: string;
  descricao: string;
  alunosNAV: Array<{ id: string; numero: number; nome: string }>;
}

export interface PendenciasFechamento {
  /** UUID do fechamento ativo (presente quando situacao = 'fechado'). */
  id?: string;
  situacao: 'aberto' | 'fechado' | 'reaberto';
  pendenciasNAV: PendenciaObjetivo[];
  totais: { cadastrados: number; avaliados: number; comNAV: number; notasPendentes?: number };
  /** M9a (9.5): modalidade do período e pendências de nota (instrumentos aplicados). */
  modalidade?: Modalidade;
  pendenciasNotas?: PendenciaNota[];
  instrumentosSemNota?: { instrumentoId: string; referencia?: string | null }[];
  fechadoEm?: string;
  fechadoPor?: Referencia;
}

export interface ResultadoGravarAvaliacoes {
  notasPorAluno: NotaAluno[];
  taxaPorObjetivo: TaxaObjetivo[];
}

export interface ResultadoFechamento {
  id: string;
  situacao: 'fechado';
  fechadoPor: Referencia;
  fechadoEm: string;
  notasFechadas: Array<{
    alunoId: string;
    nota: number | null;
    atingidos: number;
    avaliados: number;
    cadastrados: number;
    criterio: CriterioDenominador;
    modalidade?: Modalidade;
    percentual?: string | null;
    instrumentosAvaliados?: number;
  }>;
}

// ---------- Anexos (M4, docs/arquitetura/marcos/m4-anexos.md) ----------

export type CategoriaAnexo = 'evidencia' | 'calendario' | 'cronograma' | 'geral';
export type TipoVinculoAnexo = 'objetivo_turma' | 'turma' | 'conteudo_aula';

export interface Anexo {
  id: string;
  nomeOriginal: string;
  mimeType: string;
  tamanhoBytes: number;
  categoria: CategoriaAnexo;
  temMiniatura: boolean;
  criadoPor: Referencia;
  criadoEm: string;
}

export interface ListaAnexos {
  anexos: Anexo[];
}

// ---------- Pendências (H-209) ----------

export interface Pendencia {
  turma: Referencia;
  data: string;
  ordem: number;
  disciplina: Referencia | null;
  /** A aula não tem nenhuma marcação (chamada parcial não é pendência). */
  semChamada: boolean;
  semConteudo: boolean;
  /** Existe conteúdo programado (registrado) para esta aula, mesmo que não aplicado. */
  temConteudoProgramado: boolean;
}

// ---------- M5 — Médias, boletim e análise mínima (docs/arquitetura/marcos/m5-medias-boletim.md) ----------

/** Situação final do aluno na turma/disciplina. `promovido` é o resultado sem reprovação (D-60). */
export type SituacaoResultadoAluno =
  'aprovado' | 'reprovado_nota' | 'reprovado_frequencia' | 'promovido' | 'em_curso' | 'sem_dados';

/**
 * Nota de aluno: texto decimal do servidor ("7.5"). O cliente só formata, nunca converte em número
 * para comparar ou calcular (regras 1 a 3 do CLAUDE.md; contrato M8, 10.9).
 */
export type NotaTexto = string;

/** Bloco `perfil` das respostas de quadro, boletim, grade e painel (M8, 10.7): configuração, número JSON. */
export interface PerfilResumo {
  versao: number;
  escala: { minima: number; maxima: number; casasDecimais: number };
  notaAprovacao: number;
  baseAprovacao: 'exibida' | 'exata';
  frequenciaMinima: number;
  expressao: 'numero' | 'conceito' | 'numero_e_conceito';
  conceitos: { notaDe: number; rotulo: string }[];
  mediaFinal: 'simples' | 'ponderada';
  ajusteNotaFinal: 'desligado' | 'limitado' | 'livre';
  quantidadePeriodos: number;
}

/**
 * Ajuste da nota final gravado (M8, 10.7). `valido` falso: o ajuste saiu da regra (D-61).
 * `justificativa` é `null`, no quadro e na tela do boletim, para quem não é o professor da
 * disciplina nem a coordenação ou a administração (D-65 B, D-68 B): o servidor decide, a tela só mostra o
 * que vem. O boletim impresso traz sempre o texto.
 */
export interface AjusteNotaFinal {
  nota: NotaTexto;
  notaCalculadaNoAjuste: NotaTexto;
  justificativa: string | null;
  ajustadoPor: { id: string; nome: string };
  ajustadoEm: string;
  valido: boolean;
}

/** Intervalo em que o usuário pode ajustar a nota agora; vem pronto da API. */
export interface IntervaloAjuste {
  minimo: NotaTexto;
  maximo: NotaTexto;
}

/** Campos de nota comuns à célula do quadro e à disciplina do boletim (M8, 10.7). */
export interface CamposDeNotaFinal {
  /** Uma posição por período; null = sem dados. */
  notas: (NotaTexto | null)[];
  /** Conceito por período, só quando a expressão não é só número. */
  conceitos?: string[];
  /** A nota final (com o ajuste, se houver). */
  mediaAnual: NotaTexto | null;
  /** A média antes de qualquer ajuste. */
  mediaCalculada: NotaTexto | null;
  conceitoFinal: string;
  /** Só valem com o resultado `promovido`. */
  abaixoNota: boolean;
  abaixoFrequencia: boolean;
  ajuste: AjusteNotaFinal | null;
  resultado: SituacaoResultadoAluno;
}

/** Célula de disciplina numa linha do quadro de médias (RF-BOL-03). `id` é o da disciplina. */
export interface CelulaDisciplina extends CamposDeNotaFinal {
  id: string;
  nome: string;
  /** Faltas e frequência do aluno NA disciplina (M8b, 9.1); `null` sem aula dada. */
  faltasAnuais: number;
  faltasJustificadasAnuais: number;
  frequenciaAnual: NotaTexto | null;
  /** Só para quem pode ajustar agora; senão null. */
  podeAjustar: IntervaloAjuste | null;
  /** M9a (9.6): por período, a modalidade, a composição reduzida e a cobertura certa para ela. */
  modalidades?: Modalidade[];
  composicaoReduzida?: boolean[];
  cobertura?: (CoberturaPeriodo | null)[];
}

/** Uma linha do quadro de médias: aluno + suas disciplinas. */
export interface LinhaAluno {
  id: string;
  nome: string;
  numero: number;
  disciplinas: CelulaDisciplina[];
  /** Frequência total anual (todas as aulas da turma); decide a reprovação por frequência (D-75). */
  frequenciaTotal: NotaTexto | null;
  faltasTotais: number;
  faltasJustificadasTotais: number;
}

/** Resposta de GET /turmas/:id/medias (H-502). */
export interface QuadroTurma {
  turmaId: string;
  anoLetivo: number | string;
  criterioUsado: string;
  alunos: LinhaAluno[];
  perfil: PerfilResumo;
}

/** Corpo do PUT do ajuste: o texto digitado vai como está (o servidor valida casas e limites). */
export interface CorpoAjusteNota {
  nota: string;
  justificativa: string;
}

/** Faltas de um período no boletim. */
export interface FaltasPeriodo {
  total: number;
  justificadas: number;
}

/** Uma linha de disciplina no boletim individual (H-504). */
export interface LinhaBoletim extends CamposDeNotaFinal {
  id: string;
  nome: string;
  area: string;
  ordem: number;
  /** Faltas da disciplina por período (M8b, 9.2). */
  faltas: FaltasPeriodo[];
  /** Totais da disciplina, prontos do servidor: o cliente não soma. `frequenciaAnual` é `null` sem aula. */
  faltasAnuais: number;
  faltasJustificadasAnuais: number;
  frequenciaAnual: NotaTexto | null;
  /** Por período, o índice da faixa da tabela de conversão que valeu; null sem tabela ou sem nota. */
  faixasUsadas?: (number | null)[];
  /** Só vem quando o perfil desta disciplina difere do da memória do topo. */
  memoriaCalculo?: MemoriaCalculo;
  /** M9a (9.6): a modalidade de cada período, na ordem de `notas[]`. */
  modalidades?: Modalidade[];
  /** M9a (9.6): memória dos instrumentos por período (`null` nos por objetivos); ausente sem período por notas. */
  memoriaNotas?: (MemoriaNotasPeriodo | null)[];
}

/** Memória de cálculo do boletim (RF-BOL-08): com que critérios as notas foram decididas. */
export interface MemoriaCalculo {
  perfilVersao: number;
  escala: { minima: NotaTexto; maxima: NotaTexto; casasDecimais: number };
  conversao: {
    forma: 'proporcional' | 'tabela';
    faixas: { percentualDe: NotaTexto; nota: NotaTexto }[];
  };
  criterioDenominador: 'cadastrados' | 'avaliados';
  criterioMediaAnual: 'nota_exata' | 'nota_arredondada';
  mediaFinal: 'simples' | 'ponderada';
  baseAprovacao: 'exibida' | 'exata';
  notaAprovacao: NotaTexto;
}

/** Resposta de GET /turmas/:id/alunos/:id/boletim (H-504). */
export interface DadosBoletim {
  escola: { nome: string; endereco: string };
  anoLetivo: number | string;
  /** Nome da turma (ex.: "4º B"). */
  turma: string;
  aluno: { id: string; numero: number; nome: string; dataNascimento: string };
  responsavelPrincipal: string;
  disciplinas: LinhaBoletim[];
  faltasAnuais: number;
  faltasJustificadasAnuais: number;
  frequenciaAnual: NotaTexto | null;
  /** Turma por disciplina: a tela mostra a coluna "Frequência" por disciplina (D-78 A). */
  frequenciaPorDisciplina: boolean;
  resultado: SituacaoResultadoAluno;
  criterioUsado: string;
  perfil: PerfilResumo;
  /** Memória de cálculo do perfil que decidiu as notas (RF-BOL-08). */
  memoriaCalculo: MemoriaCalculo;
  /** Marcas do resultado `promovido`. */
  abaixoNota?: boolean;
  abaixoFrequencia?: boolean;
}

/** Um alerta pedagógico (RF-ANA-05). */
export interface Alerta {
  tipo: 'conteudo_nao_aplicado' | 'frequencia_em_risco' | 'cobertura_baixa' | 'registro_em_atraso';
  severidade: 'alta' | 'media';
  descricao: string;
  linkAcao: string;
  /** Só em `frequencia_em_risco` (D-79 C); nos outros tipos vem `null`. */
  aluno?: AlunoDoAlerta | null;
  /** Frequência total do aluno, texto decimal da API ("59.5"); só em `frequencia_em_risco`. */
  frequencia?: string | null;
}

/** Quem é o aluno de um alerta de frequência em risco (D-79 C). */
export interface AlunoDoAlerta {
  id: string;
  numero: number;
  nome: string;
}

/** Resposta de GET /turmas/:id/alertas (H-505). */
export interface RespostaAlertas {
  alertas: Alerta[];
  /** Quantos alunos com frequência em risco o corte em 5 deixou de fora (D-79 C); 0 quando ninguém. */
  frequenciaEmRiscoForaDaLista?: number;
}

/** Célula do mapa de calor objetivo × aluno (G3). */
export interface CelulaCalor {
  objetivoTurmaId: string;
  alunoId: string;
  estado: EstadoAvaliacao;
  taxaExito: number | null;
}

/** Resposta de GET /analise/matriz (H-506). */
export interface RespostaMatrizCalor {
  disciplina: string;
  periodoNumero: number;
  objetivos: { id: string; descricao: string; referencia?: string }[];
  alunos: { id: string; nome: string }[];
  celulas: CelulaCalor[];
}

/** Um item de cobertura por disciplina (G6). */
export interface ItemCobertura {
  disciplinaId: string;
  disciplinaNome: string;
  cobertura: number | null;
  avaliados: number;
  cadastrados: number;
}

/** Resposta de GET /analise/cobertura (H-507). */
export interface RespostaCobertura {
  coberturas: ItemCobertura[];
}

// ---------- Contraturno (M3b) ----------

export interface Atividade {
  id: string;
  nome: string;
  descricao: string;
  responsavelId: string;
  diasSemana: number[];
  horaInicio: string;
  horaFim: string;
  ativa: boolean;
  criadoEm: string;
}

export interface MatriculaContraturno {
  id: string;
  alunoId: string;
  inicio: string;
  fim: string | null;
  criadoEm: string;
}

export interface InscricaoContraturno {
  id: string;
  matriculaId: string;
  atividadeId: string;
  inicio: string;
  fim: string | null;
  criadoEm: string;
}

export interface EncontroContraturno {
  id: string;
  atividadeId: string;
  data: string;
}

export interface PresencaContraturno {
  id: string;
  encontroId: string;
  alunoId: string;
  alunoNome: string;
  alunoNumero: number;
  estado: 'P' | 'F';
  observacao: string;
  lancadoPor: string;
  lancadoEm: string;
}

export interface ParticipanteContraturno {
  id: string;
  numero: number;
  nome: string;
}

export interface CriarAtividadeReq {
  nome: string;
  descricao?: string;
  responsavelId: string;
  diasSemana: number[];
  horaInicio: string;
  horaFim: string;
}

export interface CriarMatriculaReq {
  alunoId: string;
}

export interface CriarInscricaoReq {
  matriculaId: string;
  atividadeId: string;
}

export interface ItemPresencaReq {
  alunoId: string;
  estado: 'P' | 'F';
  observacao?: string;
}

export interface ConfiguracaoSMTP {
  habilitado: boolean;
  host: string;
  porta: number;
  usuario: string;
  senha: string;
  nomeRemetente: string;
  emailRemetente: string;
}
