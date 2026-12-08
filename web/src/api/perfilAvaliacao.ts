// Cliente tipado das rotas do perfil de avaliação do M8 (contrato, seções 10.1 e 10.2).
// Na rota do perfil, os valores de configuração (escala, aprovação, frequência, pesos, limites)
// são número JSON; as notas de aluno (quadro, boletim, ajuste) é que são texto decimal.
import { requisitar } from './cliente';
import type { Modalidade } from './notas';
import type { NivelEnsino } from './tipos';

export type FormaConversao = 'proporcional' | 'tabela';
export type MediaFinal = 'simples' | 'ponderada';
export type BaseAprovacao = 'exibida' | 'exata';
export type FormaExpressao = 'numero' | 'conceito' | 'numero_e_conceito';
export type ModoAjusteNotaFinal = 'desligado' | 'limitado' | 'livre';
export type CriterioDenominadorPerfil = 'cadastrados' | 'avaliados';
export type CriterioMediaAnualPerfil = 'nota_exata' | 'nota_arredondada';

export interface ModeloPerfil {
  codigo: string;
  nome: string;
  aConfirmar: boolean;
}

export interface EscalaPerfil {
  minima: number;
  maxima: number;
  casasDecimais: number;
}

export interface FaixaConversao {
  /** Em pontos percentuais, de 0 a 100. */
  percentualDe: number;
  nota: number;
}

export interface ConceitoPerfil {
  notaDe: number;
  rotulo: string;
}

export interface PesoPeriodo {
  numero: number;
  peso: number;
}

/** No ajuste por série, `null` herda o valor do ano. */
export interface AprovacaoAjuste {
  nota: number | null;
  base: BaseAprovacao | null;
  permiteReprovacao: boolean | null;
}

/** `forma` nula herda; `conceitos` nulo herda e a lista vazia substitui a do ano por nenhuma. */
export interface ExpressaoAjuste {
  forma: FormaExpressao | null;
  conceitos: ConceitoPerfil[] | null;
}

export interface AjusteNotaFinalAjuste {
  modo: ModoAjusteNotaFinal | null;
  limite: number | null;
}

export interface AjusteSerie {
  /** Sem id, o ajuste é novo; um id ausente da lista é removido. */
  id?: string | null;
  nome: string;
  nivel: NivelEnsino;
  anoDe: number;
  anoAte: number;
  aprovacao: AprovacaoAjuste;
  expressao: ExpressaoAjuste;
  ajusteNotaFinal: AjusteNotaFinalAjuste;
}

/** M9a (9.2): modalidades permitidas, a padrão e os pesos padrão da mista (número JSON, como a configuração). */
export interface ModalidadesPerfil {
  permitidas: Modalidade[];
  padrao: Modalidade;
  pesosMista: { objetivos: number; notas: number };
}

/** O corpo do PUT: a parte editável do perfil, com a versão que o cliente leu. */
export interface CorpoPerfil {
  versao: number;
  escala: EscalaPerfil;
  conversao: { forma: FormaConversao; faixas: FaixaConversao[] };
  criterioDenominador: CriterioDenominadorPerfil;
  criterioMediaAnual: CriterioMediaAnualPerfil;
  mediaFinal: MediaFinal;
  periodos: PesoPeriodo[];
  aprovacao: { nota: number; base: BaseAprovacao; permiteReprovacao: boolean };
  frequencia: { minima: number; faltaJustificadaConta: boolean };
  expressao: { forma: FormaExpressao; conceitos: ConceitoPerfil[] };
  ajusteNotaFinal: { modo: ModoAjusteNotaFinal; limite: number | null };
  /** M9a. Opcional no tipo só para tolerar respostas de um servidor anterior ao M9a. */
  modalidades?: ModalidadesPerfil;
  ajustesSerie: AjusteSerie[];
}

export interface AlcancePerfil {
  disciplinasComPeriodoAberto: number;
  alunosAtivos: number;
  turmasSemSerie: number;
}

export interface PerfilAvaliacao extends CorpoPerfil {
  anoLetivo: { id: string; ano: number };
  modeloOrigem: string;
  /** Momento ISO 8601 da primeira avaliação do ano; nulo = estrutura livre. */
  travadoEm: string | null;
  /** Classes de itens estruturais que não podem mudar (6.2); vazio com o perfil livre. */
  camposTravados: string[];
  alcance: AlcancePerfil;
}

const id = (valor: string) => encodeURIComponent(valor);

/** GET /modelos-perfil-avaliacao: só administração. */
export const listarModelosPerfil = () =>
  requisitar<ModeloPerfil[]>('GET', '/modelos-perfil-avaliacao');

/** GET /anos-letivos/{id}/perfil-avaliacao: administração e coordenação. */
export const obterPerfilAvaliacao = (anoLetivoId: string) =>
  requisitar<PerfilAvaliacao>('GET', `/anos-letivos/${id(anoLetivoId)}/perfil-avaliacao`);

/** PUT /anos-letivos/{id}/perfil-avaliacao: só administração; responde com o perfil novo. */
export const salvarPerfilAvaliacao = (anoLetivoId: string, corpo: CorpoPerfil) =>
  requisitar<PerfilAvaliacao>('PUT', `/anos-letivos/${id(anoLetivoId)}/perfil-avaliacao`, corpo);
