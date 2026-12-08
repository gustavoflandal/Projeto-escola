// Estado do formulário do perfil de avaliação e a conversão de/para o corpo da API.
// Os campos numéricos ficam como texto digitado; na hora de enviar, viram número JSON.
// Nenhuma regra de cálculo mora aqui: só presença, formato e a troca de texto por número.
import type {
  AjusteSerie,
  BaseAprovacao,
  CorpoPerfil,
  CriterioDenominadorPerfil,
  CriterioMediaAnualPerfil,
  FormaConversao,
  FormaExpressao,
  MediaFinal,
  ModoAjusteNotaFinal,
  PerfilAvaliacao,
} from '../../../api/perfilAvaliacao';
import type { Modalidade } from '../../../api/notas';
import type { NivelEnsino } from '../../../api/tipos';
import { lerDecimal, numeroParaCampo } from '../../../util/formato';
import { T } from './textos';

export interface FaixaForm {
  percentualDe: string;
  nota: string;
}

export interface ConceitoForm {
  notaDe: string;
  rotulo: string;
}

/** Item de um ajuste por série: `proprio` falso = "igual ao ano" (vai como `null`). */
export interface Herdavel<V> {
  proprio: boolean;
  valor: V;
}

export interface AjusteForm {
  /** Chave só da tela (a lista muda de ordem e de tamanho); o `id` é o do servidor. */
  chave: string;
  id: string | null;
  nome: string;
  nivel: NivelEnsino;
  anoDe: string;
  anoAte: string;
  aprovacaoNota: Herdavel<string>;
  aprovacaoBase: Herdavel<BaseAprovacao>;
  permiteReprovacao: Herdavel<boolean>;
  expressaoForma: Herdavel<FormaExpressao>;
  /** Próprio com lista vazia é diferente de "igual ao ano" (nulo). */
  conceitos: Herdavel<ConceitoForm[]>;
  ajusteModo: Herdavel<ModoAjusteNotaFinal>;
  ajusteLimite: string;
}

/** Seção Modalidades do perfil (M9a); nula quando o servidor não a envia. */
export interface ModalidadesForm {
  permitidas: Modalidade[];
  padrao: Modalidade;
  pesoObjetivos: string;
  pesoNotas: string;
}

export interface FormPerfil {
  versao: number;
  escalaMinima: string;
  escalaMaxima: string;
  casasDecimais: string;
  conversao: FormaConversao;
  faixas: FaixaForm[];
  criterioDenominador: CriterioDenominadorPerfil;
  criterioMediaAnual: CriterioMediaAnualPerfil;
  mediaFinal: MediaFinal;
  pesos: { numero: number; peso: string }[];
  aprovacaoNota: string;
  aprovacaoBase: BaseAprovacao;
  permiteReprovacao: boolean;
  frequenciaMinima: string;
  faltaJustificadaConta: boolean;
  expressaoForma: FormaExpressao;
  conceitos: ConceitoForm[];
  ajusteModo: ModoAjusteNotaFinal;
  ajusteLimite: string;
  modalidades: ModalidadesForm | null;
  ajustes: AjusteForm[];
}

const num = (v: number | null | undefined) => numeroParaCampo(v);

export function ajusteParaForm(a: AjusteSerie, chave: string): AjusteForm {
  return {
    chave,
    id: a.id ?? null,
    nome: a.nome,
    nivel: a.nivel,
    anoDe: String(a.anoDe),
    anoAte: String(a.anoAte),
    aprovacaoNota: { proprio: a.aprovacao.nota !== null, valor: num(a.aprovacao.nota) },
    aprovacaoBase: { proprio: a.aprovacao.base !== null, valor: a.aprovacao.base ?? 'exibida' },
    permiteReprovacao: {
      proprio: a.aprovacao.permiteReprovacao !== null,
      valor: a.aprovacao.permiteReprovacao ?? true,
    },
    expressaoForma: { proprio: a.expressao.forma !== null, valor: a.expressao.forma ?? 'numero' },
    conceitos: {
      proprio: a.expressao.conceitos !== null,
      valor: (a.expressao.conceitos ?? []).map((c) => ({
        notaDe: num(c.notaDe),
        rotulo: c.rotulo,
      })),
    },
    ajusteModo: {
      proprio: a.ajusteNotaFinal.modo !== null,
      valor: a.ajusteNotaFinal.modo ?? 'desligado',
    },
    ajusteLimite: num(a.ajusteNotaFinal.limite),
  };
}

export function ajusteNovo(chave: string): AjusteForm {
  return {
    chave,
    id: null,
    nome: '',
    nivel: 'fundamental',
    anoDe: '1',
    anoAte: '1',
    aprovacaoNota: { proprio: false, valor: '' },
    aprovacaoBase: { proprio: false, valor: 'exibida' },
    permiteReprovacao: { proprio: false, valor: true },
    expressaoForma: { proprio: false, valor: 'numero' },
    conceitos: { proprio: false, valor: [] },
    ajusteModo: { proprio: false, valor: 'desligado' },
    ajusteLimite: '',
  };
}

export function perfilParaForm(p: PerfilAvaliacao): FormPerfil {
  return {
    versao: p.versao,
    escalaMinima: num(p.escala.minima),
    escalaMaxima: num(p.escala.maxima),
    casasDecimais: String(p.escala.casasDecimais),
    conversao: p.conversao.forma,
    faixas: p.conversao.faixas.map((f) => ({
      percentualDe: num(f.percentualDe),
      nota: num(f.nota),
    })),
    criterioDenominador: p.criterioDenominador,
    criterioMediaAnual: p.criterioMediaAnual,
    mediaFinal: p.mediaFinal,
    pesos: p.periodos.map((x) => ({ numero: x.numero, peso: num(x.peso) })),
    aprovacaoNota: num(p.aprovacao.nota),
    aprovacaoBase: p.aprovacao.base,
    permiteReprovacao: p.aprovacao.permiteReprovacao,
    frequenciaMinima: num(p.frequencia.minima),
    faltaJustificadaConta: p.frequencia.faltaJustificadaConta,
    expressaoForma: p.expressao.forma,
    conceitos: p.expressao.conceitos.map((c) => ({ notaDe: num(c.notaDe), rotulo: c.rotulo })),
    ajusteModo: p.ajusteNotaFinal.modo,
    ajusteLimite: num(p.ajusteNotaFinal.limite),
    modalidades: p.modalidades
      ? {
          permitidas: p.modalidades.permitidas,
          padrao: p.modalidades.padrao,
          pesoObjetivos: num(p.modalidades.pesosMista.objetivos),
          pesoNotas: num(p.modalidades.pesosMista.notas),
        }
      : null,
    ajustes: p.ajustesSerie.map((a, i) => ajusteParaForm(a, a.id ?? `existente-${i}`)),
  };
}

/** Número digitado → número JSON. Só chamar depois de `validarPresenca` (vazio vira 0 aqui). */
const n = (texto: string) => lerDecimal(texto) ?? 0;

/**
 * Monta o corpo do PUT a partir do formulário. Envia o que a pessoa digitou, convertido para
 * número JSON; faixas só com a conversão em tabela, conceitos só com expressão que os usa, e
 * limite só com o ajuste "limitado".
 */
export function formParaCorpo(f: FormPerfil): CorpoPerfil {
  const usaConceitos = f.expressaoForma !== 'numero';
  return {
    versao: f.versao,
    escala: {
      minima: n(f.escalaMinima),
      maxima: n(f.escalaMaxima),
      casasDecimais: n(f.casasDecimais),
    },
    conversao: {
      forma: f.conversao,
      faixas:
        f.conversao === 'tabela'
          ? f.faixas.map((x) => ({ percentualDe: n(x.percentualDe), nota: n(x.nota) }))
          : [],
    },
    criterioDenominador: f.criterioDenominador,
    criterioMediaAnual: f.criterioMediaAnual,
    mediaFinal: f.mediaFinal,
    periodos: f.pesos.map((x) => ({ numero: x.numero, peso: n(x.peso) })),
    aprovacao: {
      nota: n(f.aprovacaoNota),
      base: f.aprovacaoBase,
      permiteReprovacao: f.permiteReprovacao,
    },
    frequencia: { minima: n(f.frequenciaMinima), faltaJustificadaConta: f.faltaJustificadaConta },
    expressao: {
      forma: f.expressaoForma,
      conceitos: usaConceitos
        ? f.conceitos.map((c) => ({ notaDe: n(c.notaDe), rotulo: c.rotulo.trim() }))
        : [],
    },
    ajusteNotaFinal: {
      modo: f.ajusteModo,
      limite: f.ajusteModo === 'limitado' ? n(f.ajusteLimite) : null,
    },
    ...(f.modalidades
      ? {
          modalidades: {
            permitidas: f.modalidades.permitidas,
            padrao: f.modalidades.padrao,
            pesosMista: {
              objetivos: n(f.modalidades.pesoObjetivos),
              notas: n(f.modalidades.pesoNotas),
            },
          },
        }
      : {}),
    ajustesSerie: f.ajustes.map(ajusteParaCorpo),
  };
}

function ajusteParaCorpo(a: AjusteForm): AjusteSerie {
  const modoProprio = a.ajusteModo.proprio;
  return {
    ...(a.id ? { id: a.id } : {}),
    nome: a.nome.trim(),
    nivel: a.nivel,
    anoDe: n(a.anoDe),
    anoAte: n(a.anoAte),
    aprovacao: {
      nota: a.aprovacaoNota.proprio ? n(a.aprovacaoNota.valor) : null,
      base: a.aprovacaoBase.proprio ? a.aprovacaoBase.valor : null,
      permiteReprovacao: a.permiteReprovacao.proprio ? a.permiteReprovacao.valor : null,
    },
    expressao: {
      forma: a.expressaoForma.proprio ? a.expressaoForma.valor : null,
      // null herda; lista (mesmo vazia) substitui a do ano.
      conceitos: a.conceitos.proprio
        ? a.conceitos.valor.map((c) => ({ notaDe: n(c.notaDe), rotulo: c.rotulo.trim() }))
        : null,
    },
    ajusteNotaFinal: {
      modo: modoProprio ? a.ajusteModo.valor : null,
      limite: modoProprio && a.ajusteModo.valor === 'limitado' ? n(a.ajusteLimite) : null,
    },
  };
}

/** Caminho do campo na API (`conversao.faixas.2.nota`) → id do elemento. */
export const idDoCampo = (caminho: string) => `perfil-${caminho.replace(/\./g, '-')}`;

/** Campos numéricos que o formulário não pode mandar vazios (400 CORPO_INVALIDO sem `campos`). */
function vazioOuInvalido(texto: string) {
  return lerDecimal(texto) === null;
}

/**
 * Validação de presença: campo numérico vazio ou que não é número recebe a mensagem no próprio
 * campo (o servidor responderia 400 CORPO_INVALIDO sem `campos`, que não destaca nada). Não há
 * regra de cálculo aqui; os limites e as casas são do servidor (400/422 com `campos`).
 */
export function validarPresenca(f: FormPerfil): Record<string, string> {
  const erros: Record<string, string> = {};
  const exigir = (caminho: string, texto: string) => {
    if (vazioOuInvalido(texto)) erros[caminho] = T.informeNumero;
  };
  exigir('escala.minima', f.escalaMinima);
  exigir('escala.maxima', f.escalaMaxima);
  exigir('escala.casasDecimais', f.casasDecimais);
  if (f.conversao === 'tabela') {
    f.faixas.forEach((x, i) => {
      exigir(`conversao.faixas.${i}.percentualDe`, x.percentualDe);
      exigir(`conversao.faixas.${i}.nota`, x.nota);
    });
  }
  f.pesos.forEach((x, i) => exigir(`periodos.${i}.peso`, x.peso));
  exigir('aprovacao.nota', f.aprovacaoNota);
  exigir('frequencia.minima', f.frequenciaMinima);
  if (f.expressaoForma !== 'numero') {
    f.conceitos.forEach((c, i) => exigir(`expressao.conceitos.${i}.notaDe`, c.notaDe));
  }
  if (f.ajusteModo === 'limitado') exigir('ajusteNotaFinal.limite', f.ajusteLimite);
  if (f.modalidades) {
    if (vazioOuInvalido(f.modalidades.pesoObjetivos) || vazioOuInvalido(f.modalidades.pesoNotas)) {
      erros['modalidades.pesosMista'] = T.informeNumero;
    }
  }
  f.ajustes.forEach((a, i) => {
    const p = `ajustesSerie.${i}`;
    exigir(`${p}.anoDe`, a.anoDe);
    exigir(`${p}.anoAte`, a.anoAte);
    if (a.aprovacaoNota.proprio) exigir(`${p}.aprovacao.nota`, a.aprovacaoNota.valor);
    if (a.conceitos.proprio) {
      a.conceitos.valor.forEach((c, j) => exigir(`${p}.expressao.conceitos.${j}.notaDe`, c.notaDe));
    }
    if (a.ajusteModo.proprio && a.ajusteModo.valor === 'limitado') {
      exigir(`${p}.ajusteNotaFinal.limite`, a.ajusteLimite);
    }
  });
  return erros;
}

/** Caminhos dos campos na ordem da tela, para o foco no primeiro erro (`useFormulario`). */
export function caminhosDosCampos(f: FormPerfil): string[] {
  const c: string[] = [
    'escala.minima',
    'escala.maxima',
    'escala.casasDecimais',
    'conversao.forma',
    'conversao.faixas',
  ];
  f.faixas.forEach((_, i) =>
    c.push(`conversao.faixas.${i}.percentualDe`, `conversao.faixas.${i}.nota`),
  );
  c.push('mediaFinal');
  f.pesos.forEach((_, i) => c.push(`periodos.${i}.peso`));
  c.push(
    'criterioMediaAnual',
    'aprovacao.nota',
    'aprovacao.base',
    'aprovacao.permiteReprovacao',
    'frequencia.minima',
    'frequencia.faltaJustificadaConta',
    'criterioDenominador',
    'expressao.forma',
    'expressao.conceitos',
  );
  f.conceitos.forEach((_, i) =>
    c.push(`expressao.conceitos.${i}.notaDe`, `expressao.conceitos.${i}.rotulo`),
  );
  c.push(
    'ajusteNotaFinal.modo',
    'ajusteNotaFinal.limite',
    'modalidades.permitidas',
    'modalidades.padrao',
    'modalidades.pesosMista',
    'ajustesSerie',
  );
  f.ajustes.forEach((a, i) => {
    const p = `ajustesSerie.${i}`;
    c.push(
      p,
      `${p}.nome`,
      `${p}.nivel`,
      `${p}.anoDe`,
      `${p}.anoAte`,
      `${p}.aprovacao.nota`,
      `${p}.aprovacao.base`,
      `${p}.aprovacao.permiteReprovacao`,
      `${p}.expressao.forma`,
      `${p}.expressao.conceitos`,
    );
    a.conceitos.valor.forEach((_, j) =>
      c.push(`${p}.expressao.conceitos.${j}.notaDe`, `${p}.expressao.conceitos.${j}.rotulo`),
    );
    c.push(`${p}.ajusteNotaFinal.modo`, `${p}.ajusteNotaFinal.limite`);
  });
  return c;
}
