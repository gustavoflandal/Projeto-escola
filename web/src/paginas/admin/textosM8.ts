// Textos das telas de administração alteradas pelo M8 (escola, anos letivos, turmas).
// Ficam num módulo próprio, prontos para a extração do dicionário do M10 (contrato M8, seção 11).
import { nomePeriodo as nomePeriodoComum, ordinalPeriodo } from '../../util/periodo';

export const TEXTOS_ESCOLA = {
  paramsMoramNoPerfil:
    'A nota de aprovação, a frequência mínima, a escala e os critérios de cálculo ficam no perfil de avaliação de cada ano letivo.',
  irParaPerfil: 'Ir para Perfil de avaliação',
} as const;

export const TEXTOS_SERIE = {
  nivel: 'Nível',
  ano: 'Ano',
  semSerie: 'Sem série',
  selecione: 'Selecione',
  fundamental: 'Ensino fundamental',
  medio: 'Ensino médio',
  coluna: 'Série',
  nivelObrigatorio: 'Escolha o nível, ou deixe a série em branco.',
  anoObrigatorio: 'Escolha o ano da série.',
  ajudaSerie:
    'Só a administração define a série. Com ajustes por série no perfil do ano, ela é obrigatória.',
  /** "4º ano do ensino fundamental". */
  descrever: (nivel: 'fundamental' | 'medio', ano: number) =>
    `${ano}º ano, ${nivel === 'fundamental' ? 'ensino fundamental' : 'ensino médio'}`,
} as const;

export const TEXTOS_ANOS = {
  modelo: 'Modelo de perfil de avaliação',
  modeloAjuda:
    'O modelo define os valores iniciais do perfil. Você os ajusta depois, na aba Perfil de avaliação.',
  modeloAConfirmar: 'a confirmar',
  modeloIndisponivel:
    'Não foi possível carregar os modelos. O ano será criado com o modelo Brasil.',
  quantidade: 'Quantidade de períodos',
  quantidadeAjuda: 'De 2 a 6. O modelo Brasil sugere 4.',
  pesoNoPerfil: 'O peso de cada período se edita no perfil de avaliação.',
  /** Provisório até o M10/M11: o nome do período virá do perfil. Com 4, é "bimestre" (Brasil). */
  nomePeriodo: (total: number) => nomePeriodoComum(total),
  ordinal: (n: number, total: number) => ordinalPeriodo(n, total),
} as const;
