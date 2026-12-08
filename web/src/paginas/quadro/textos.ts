// Textos do quadro de médias e do diálogo de ajuste da nota final (contrato M8, 11.3), em pt-BR.
// Módulo próprio, pronto para a extração do dicionário do M10 (skill textos-e-idioma).
// Nenhum texto aqui contém nota: as notas vêm do servidor e só são formatadas na tela.

import type { SituacaoResultadoAluno } from '../../api/tipos';
import { nomePeriodo, ordinalPeriodo } from '../../util/periodo';

export const T_QUADRO = {
  titulo: 'Quadro de médias',
  carregando: 'Carregando o quadro de médias…',
  erroTitulo: 'Não foi possível carregar o quadro',
  erro404: 'Turma fora do seu alcance ou não encontrada.',
  tentarDeNovo: 'Tentar de novo',
  vazioTitulo: 'Nenhum aluno na turma',
  vazioTexto: 'Nenhum aluno cadastrado nesta turma.',
  subtitulo: (ano: string | number, criterio: string) => `Ano letivo ${ano} · Critério: ${criterio}`,
  regiao: 'Quadro de médias',
  legenda: (periodo: string) => `Quadro de médias: notas por ${periodo} e disciplina`,
  aluno: 'Aluno',
  final: 'Final',
  resultado: 'Resultado',
  frequencia: 'Frequência',
  frequenciaAria: (aluno: string, valor: string) => `Frequência total de ${aluno}: ${valor}`,
  frequenciaDica: (minima: string) =>
    `Frequência: todas as aulas do ano. É ela que decide a reprovação por frequência (mínimo de ${minima}%).`,
  acoes: 'Ações',
  periodoCurto: (n: number) => `${n}º`,
  periodoAria: (disciplina: string, n: number, total: number) =>
    `${disciplina}, ${ordinalPeriodo(n, total)}`,
  finalAria: (disciplina: string) => `${disciplina}, nota final`,
  semDados: 'sem dados',
  celulaAria: (disciplina: string, periodo: string, valor: string) =>
    `${disciplina}, ${periodo}: ${valor}`,
  notaFinalLeitor: (disciplina: string) => `${disciplina}, nota final: `,
  boletim: 'Boletim',
  boletimDe: (nome: string) => `Ver boletim de ${nome}`,
  resultadoAria: (rotulo: string) => `Resultado: ${rotulo}`,
  abaixoNota: 'nota abaixo da aprovação',
  abaixoFrequencia: 'frequência abaixo do mínimo',
  nomePeriodo,
  ordinal: ordinalPeriodo,
} as const;

export const ROTULO_SITUACAO: Record<SituacaoResultadoAluno, string> = {
  aprovado: 'Aprovado',
  reprovado_nota: 'Reprovado: nota',
  reprovado_frequencia: 'Reprovado: freq.',
  promovido: 'Promovido',
  em_curso: 'Em curso',
  sem_dados: 'Sem dados',
};

export const T_AJUSTE = {
  abrir: 'Ajustar',
  abrirAria: (aluno: string, disciplina: string) =>
    `Ajustar a nota final de ${aluno} em ${disciplina}`,
  titulo: 'Ajustar a nota final',
  contexto: (aluno: string, disciplina: string) => `${aluno} · ${disciplina}`,
  notaCalculada: 'Nota calculada',
  intervalo: 'Pode ajustar de',
  intervaloAte: (min: string, max: string) => `${min} a ${max}`,
  intervaloAjuda: 'O servidor confere o limite ao salvar.',
  campoNota: 'Nota final ajustada',
  campoNotaAjuda: 'Use vírgula ou ponto. A nota calculada continua guardada.',
  notaVazia: 'Informe a nota final ajustada.',
  campoJustificativa: 'Justificativa',
  justificativaVazia: 'Escreva a justificativa do ajuste.',
  contador: (n: number, max: number) => `${n} de ${max} caracteres`,
  lgpd: 'Descreva só o percurso pedagógico. Não registre diagnóstico, saúde, comportamento nem situação familiar.',
  visivel: 'A justificativa aparece no quadro e no boletim impresso.',
  salvar: 'Salvar',
  salvando: 'Salvando…',
  retirar: 'Retirar ajuste',
  retirando: 'Retirando…',
  cancelar: 'Cancelar',
  fechar: 'Fechar',
  ajusteAtual: (nota: string) => `Ajuste atual: ${nota}`,
  salvo: 'Ajuste salvo.',
  retirado: 'Ajuste retirado.',
} as const;

/**
 * Textos de reserva dos códigos da 10.6, para quando o envelope vier sem `mensagem`.
 * A `mensagem` do servidor, quando existe, tem precedência.
 */
export const MENSAGENS_AJUSTE: Readonly<Record<string, string>> = {
  PERIODO_FINAL_FECHADO: 'O último período desta disciplina está fechado. Não é mais possível ajustar a nota.',
  AJUSTE_DESLIGADO: 'O perfil de avaliação desta turma não permite ajustar a nota final.',
  SEM_NOTA_CALCULADA: 'Este aluno ainda não tem nota calculada nesta disciplina.',
  AJUSTE_FORA_DO_LIMITE: 'A nota está fora do intervalo permitido.',
  AJUSTE_FORA_DA_ESCALA: 'A nota está fora da escala do perfil.',
  AJUSTE_CASAS: 'A nota tem mais casas decimais do que o perfil permite.',
  ALUNO_INATIVO: 'O aluno está desativado.',
  DADOS_INVALIDOS: 'Confira os campos do ajuste.',
  SEM_PERMISSAO: 'Você não pode ajustar a nota desta disciplina.',
  AJUSTE_NAO_ENCONTRADO: 'Este aluno não tem ajuste gravado nesta disciplina.',
  TURMA_NAO_ENCONTRADA: 'Turma fora do seu alcance ou não encontrada.',
  BOLETIM_ALUNO_NAO_ENCONTRADO: 'Aluno fora do seu alcance ou não encontrado.',
  DISCIPLINA_NAO_ENCONTRADA: 'Disciplina fora do seu alcance ou não encontrada.',
};

/** Erros que mostram a nota da tela como desatualizada: ela é recarregada depois do aviso. */
export const CODIGOS_QUE_DESATUALIZAM: readonly string[] = [
  'PERIODO_FINAL_FECHADO',
  'AJUSTE_DESLIGADO',
  'SEM_NOTA_CALCULADA',
  'ALUNO_INATIVO',
  'AJUSTE_NAO_ENCONTRADO',
];

/** Erros que pertencem ao campo da nota. */
export const CODIGOS_DO_CAMPO_NOTA: readonly string[] = [
  'AJUSTE_FORA_DO_LIMITE',
  'AJUSTE_FORA_DA_ESCALA',
  'AJUSTE_CASAS',
];

/** Detalhe da célula do quadro por período (M9a, 10.4). */
export const T_DETALHE = {
  titulo: 'Como cada período foi avaliado',
  abrir: 'Detalhe',
  abrirAria: (aluno: string, disciplina: string) => `Ver o detalhe de ${aluno} em ${disciplina}`,
  tituloDialogo: 'Detalhe da avaliação',
  fechar: 'Fechar',
  objetivos: (avaliados: number, cadastrados: number) =>
    `${avaliados} de ${cadastrados} ${cadastrados === 1 ? 'objetivo avaliado' : 'objetivos avaliados'}`,
  instrumentos: (avaliados: number, aplicados: number) =>
    `${avaliados} de ${aplicados} ${aplicados === 1 ? 'instrumento avaliado' : 'instrumentos avaliados'}`,
  composicaoReduzida: 'composição reduzida: só uma das parcelas tem nota',
} as const;
