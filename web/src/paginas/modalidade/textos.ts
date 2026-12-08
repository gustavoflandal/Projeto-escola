// Textos da modalidade de avaliação (contrato M9, seção 10.1) e das seções do perfil, em pt-BR.
// Módulo próprio, pronto para a extração do dicionário do M10 (skill textos-e-idioma).
import type { Modalidade } from '../../api/notas';

export const ROTULO_MODALIDADE: Record<Modalidade, string> = {
  objetivos: 'Por objetivos',
  notas: 'Por notas',
  mista: 'Mista (objetivos e notas)',
};

export const DESCRICAO_MODALIDADE: Record<Modalidade, string> = {
  objetivos: 'A nota vem dos objetivos atingidos (A, NA, NAV).',
  notas: 'A nota vem das provas e dos trabalhos (instrumentos) lançados.',
  mista: 'A nota combina os objetivos e as notas, com pesos.',
};

export const T_MODALIDADE = {
  titulo: 'Modalidade de avaliação',
  tituloDe: (turma: string, disciplina: string) =>
    `Modalidade de avaliação — ${turma} · ${disciplina}`,
  apoio:
    'Escolha como cada período desta disciplina é avaliado. A escolha vale por turma, disciplina e período.',
  selecioneDisciplina: 'Selecione uma turma e uma disciplina no contexto acima.',
  carregando: 'Carregando a modalidade de cada período…',
  erroTitulo: 'Não foi possível carregar a modalidade',
  erro404: 'Turma ou disciplina fora do seu alcance.',
  tentarDeNovo: 'Tentar de novo',
  padraoDoPerfil: (rotulo: string) => `Padrão do perfil do ano: ${rotulo}.`,
  somenteLeitura: 'Só a coordenação e a administração mudam a modalidade. Você pode consultá-la.',
  periodo: 'Período',
  modalidade: 'Modalidade',
  pesos: 'Pesos da mista',
  estado: 'Situação',
  periodoNome: (n: number) => `Período ${n}`,
  origemPadrao: 'padrão do perfil',
  origemDefinida: 'definida para o período',
  aviso: 'A modalidade só muda enquanto o período não tem nenhum lançamento.',
  travadoComLancamento: 'Já tem lançamento: a modalidade não muda',
  travadoFechado: 'Fechado',
  livre: 'Pode mudar',
  pesoObjetivos: 'Peso dos objetivos',
  pesoNotas: 'Peso das notas',
  pesoAjuda: 'De 0,01 a 0,99; os dois somam 1.',
  pesoAria: (periodo: number, qual: string) => `${qual}, período ${periodo}`,
  soma: (texto: string) => `soma ${texto}`,
  gravar: 'Gravar modalidades',
  gravando: 'Gravando…',
  gravado: 'Modalidades gravadas.',
  nadaAlterado: 'Nenhuma modalidade foi alterada.',
  informePeso: 'Informe os dois pesos da mista.',
  seletorAria: (periodo: number) => `Modalidade do período ${periodo}`,
  linkInstrumentos: 'Instrumentos',
  linkNotas: 'Notas',
} as const;

/** Seção "Modalidades" do perfil de avaliação (contrato M9, seção 10.5). */
export const T_PERFIL_MODALIDADES = {
  secao: 'Modalidades de avaliação',
  permitidas: 'Modalidades permitidas neste ano',
  permitidasAjuda: 'Marque ao menos uma. Retirar uma que já está em uso é recusado.',
  padrao: 'Modalidade padrão',
  padraoAjuda:
    'Vale para os períodos que ninguém configurou. Não muda depois da primeira avaliação do ano.',
  pesosMista: 'Pesos padrão da mista',
  pesoObjetivos: 'Peso dos objetivos',
  pesoNotas: 'Peso das notas',
  pesosAjuda:
    'De 0,01 a 0,99 cada um; os dois somam 1. Valem como sugestão e nos períodos sem escolha própria.',
  informePesos: 'Informe os dois pesos da mista.',
} as const;

/** Link da lista de turmas da administração para a modalidade por período (D-87). */
export const T_LINK_MODALIDADE = {
  rotulo: 'Modalidade',
  aria: (turma: string) => `Modalidade de avaliação por período da turma ${turma}`,
} as const;
