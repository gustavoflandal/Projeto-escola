// Textos da tela de instrumentos de avaliação (contrato M9, seção 10.2), em pt-BR.
// Módulo próprio, pronto para a extração do dicionário do M10 (skill textos-e-idioma).
import type { PoliticaAusencia, TipoInstrumento } from '../../api/notas';

export const ROTULO_TIPO: Record<TipoInstrumento, string> = {
  prova: 'Prova',
  trabalho: 'Trabalho',
  seminario: 'Seminário',
  participacao: 'Participação',
  projeto: 'Projeto',
  outro: 'Outro',
};

export const ROTULO_POLITICA: Record<PoliticaAusencia, string> = {
  fora: 'ausência fica fora',
  zero: 'ausência vale zero',
};

export const T_INSTRUMENTOS = {
  titulo: 'Instrumentos de avaliação',
  tituloDe: (turma: string, disciplina: string, periodo: string) =>
    `Instrumentos — ${turma} · ${disciplina} · ${periodo}`,
  selecioneDisciplina: 'Selecione uma disciplina no contexto acima para ver os instrumentos.',
  selecionePeriodo: (nome: string) => `Selecione um ${nome} no contexto acima para ver os instrumentos.`,
  carregando: 'Carregando os instrumentos…',
  erroTitulo: 'Não foi possível carregar os instrumentos',
  erro404: 'Turma, disciplina ou período fora do seu alcance.',
  tentarDeNovo: 'Tentar de novo',
  vazioTitulo: 'Nenhum instrumento neste período',
  vazioTexto: 'Cadastre uma prova ou um trabalho, ou copie de outra turma ou período.',
  vazioDesativados: 'Todos os instrumentos deste período estão desativados.',
  mostrarDesativados: 'Mostrar instrumentos desativados',
  novo: 'Novo instrumento',
  copiar: 'Copiar de outra turma ou período',
  linkModalidade: 'Modalidade de avaliação',
  linkNotas: 'Ir para as notas',

  periodoPorObjetivos:
    'Este período é avaliado por objetivos: não há instrumentos para cadastrar. A modalidade se escolhe em Modalidade de avaliação.',
  periodoFechado: (quando: string) => `Fechado em ${quando}. Os instrumentos estão em leitura.`,
  naoEntra: 'não entra no cálculo: o período é avaliado por objetivos',
  inativo: 'desativado',
  semNotaNaoEntra: 'ainda sem nota: não entra no cálculo',

  lista: 'Instrumentos do período',
  pesoVale: (peso: string, max: string) => `peso ${peso} · vale ${max}`,
  totais: (l: number, a: number, p: number) =>
    `${l} ${l === 1 ? 'lançada' : 'lançadas'} · ${a} ${a === 1 ? 'ausente' : 'ausentes'} · ${p} ${p === 1 ? 'pendente' : 'pendentes'}`,
  editar: 'Editar',
  editarAria: (nome: string) => `Editar o instrumento ${nome}`,
  desativar: 'Desativar',
  desativarAria: (nome: string) => `Desativar o instrumento ${nome}`,
  reativar: 'Reativar',
  reativarAria: (nome: string) => `Reativar o instrumento ${nome}`,
  nomeInstrumento: (ref: string | null | undefined, descricao: string) =>
    ref ? `${ref} — ${descricao}` : descricao,

  // Formulário
  formNovo: 'Novo instrumento',
  formEditar: 'Editar instrumento',
  tipo: 'Tipo',
  referencia: 'Referência (coluna da grade)',
  referenciaAjuda: 'De 1 a 20 caracteres. Opcional.',
  descricao: 'Descrição',
  descricaoAjuda: 'O conteúdo cobrado e os critérios (até 500 caracteres).',
  data: 'Data',
  dataAjuda: (inicio: string, fim: string) => `Entre ${inicio} e ${fim}.`,
  peso: 'Peso',
  pesoAjuda: 'De 0,1 a 10,0.',
  valorMaximo: 'Vale até (valor máximo)',
  valorMaximoAjuda: 'Maior que 0 e até 1000.',
  politica: 'Se o aluno faltar',
  politicaFora: 'A ausência fica fora da média',
  politicaForaDescricao: 'O aluno ausente não entra na média desta prova.',
  politicaZero: 'A ausência vale zero',
  politicaZeroDescricao: 'O aluno ausente entra na média com nota zero.',
  salvar: 'Salvar instrumento',
  salvando: 'Salvando…',
  cancelar: 'Cancelar',
  informe: 'Preencha este campo.',
  salvo: 'Instrumento salvo.',
  desativado: 'Instrumento desativado.',
  reativado: 'Instrumento reativado.',
  recalculo: 'As médias do período serão recalculadas.',
  confirmarRecalculo: 'Mudar peso, valor máximo ou política recalcula as médias do período. Salvar mesmo assim?',
  confirmarSalvar: 'Salvar e recalcular',
  mediasRecalculadas: 'Instrumento salvo. As médias do período foram recalculadas.',
  fechar: 'Fechar',

  // Cópia
  copiaTitulo: 'Copiar instrumentos',
  copiaApoio:
    'Copia tipo, referência, descrição, peso, valor máximo e política. As notas não são copiadas. A data acompanha a distância do início do período de origem.',
  origemTurma: 'Turma de origem',
  origemDisciplina: 'Disciplina de origem',
  origemPeriodo: 'Período de origem',
  escolha: 'Escolha',
  previa: 'Instrumentos que serão copiados',
  previaVazia: 'A origem não tem instrumentos ativos para copiar.',
  previaCarregando: 'Carregando a lista da origem…',
  copiarAgora: 'Copiar',
  copiando: 'Copiando…',
  copiados: (n: number) => `${n} ${n === 1 ? 'instrumento copiado' : 'instrumentos copiados'}.`,
  periodoNome: (n: number) => `Período ${n}`,
} as const;
