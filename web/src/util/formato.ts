// Formatação para exibição em pt-BR. Datas da API chegam como AAAA-MM-DD e são
// tratadas como texto, sem fuso horário (uma data nunca "volta um dia").

const DIAS_SEMANA = [
  'domingo',
  'segunda-feira',
  'terça-feira',
  'quarta-feira',
  'quinta-feira',
  'sexta-feira',
  'sábado',
];

const DIAS_SEMANA_CURTOS = ['dom', 'seg', 'ter', 'qua', 'qui', 'sex', 'sáb'];

function partes(data: string): [number, number, number] | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(data);
  if (!m) return null;
  return [Number(m[1]), Number(m[2]), Number(m[3])];
}

/** "2026-02-10" → "10/02/2026". Valor vazio ou inválido → "—". */
export function formatarData(data: string | null | undefined): string {
  if (!data) return '—';
  const p = partes(data);
  if (!p) return data;
  const [a, m, d] = p;
  return `${String(d).padStart(2, '0')}/${String(m).padStart(2, '0')}/${a}`;
}

/** Índice do dia da semana (0 = domingo) de uma data AAAA-MM-DD. */
export function indiceDiaSemana(data: string): number | null {
  const p = partes(data);
  if (!p) return null;
  return new Date(Date.UTC(p[0], p[1] - 1, p[2])).getUTCDay();
}

export function diaDaSemana(data: string, curto = false): string {
  const i = indiceDiaSemana(data);
  if (i === null) return '';
  return (curto ? DIAS_SEMANA_CURTOS : DIAS_SEMANA)[i] ?? '';
}

/** Data de hoje (fuso local) em AAAA-MM-DD. */
export function hojeIso(agora = new Date()): string {
  const a = agora.getFullYear();
  const m = String(agora.getMonth() + 1).padStart(2, '0');
  const d = String(agora.getDate()).padStart(2, '0');
  return `${a}-${m}-${d}`;
}

export function dataValida(data: string): boolean {
  const p = partes(data);
  if (!p) return false;
  const [a, m, d] = p;
  const objeto = new Date(Date.UTC(a, m - 1, d));
  return (
    objeto.getUTCFullYear() === a && objeto.getUTCMonth() === m - 1 && objeto.getUTCDate() === d
  );
}

/** Momento ISO 8601 → "10/02/2026 08:15". Nulo → "Nunca". */
export function formatarMomento(momento: string | null): string {
  if (!momento) return 'Nunca';
  const data = new Date(momento);
  if (Number.isNaN(data.getTime())) return momento;
  return data.toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' });
}

/** Número para exibição com vírgula decimal ("6,0"). */
export function formatarNumero(valor: number | null | undefined, casas = 0): string {
  if (valor === null || valor === undefined) return '—';
  return valor.toLocaleString('pt-BR', {
    minimumFractionDigits: casas,
    maximumFractionDigits: casas,
  });
}

/** Número para campo de edição, com vírgula ("6,5"). */
export function numeroParaCampo(valor: number | null | undefined): string {
  if (valor === null || valor === undefined) return '';
  return String(valor).replace('.', ',');
}

/** Lê "6,5" ou "6.5"; vazio ou inválido → null. */
export function lerDecimal(texto: string): number | null {
  const limpo = texto.trim().replace(',', '.');
  if (limpo === '' || !/^-?\d+(\.\d+)?$/.test(limpo)) return null;
  return Number(limpo);
}

/** Lê um inteiro; vazio ou inválido → null. */
export function lerInteiro(texto: string): number | null {
  const limpo = texto.trim();
  if (!/^\d+$/.test(limpo)) return null;
  return Number(limpo);
}

/** Ordenação e comparação de nomes em pt-BR, ignorando acentos e caixa. */
export const comparadorNomes = new Intl.Collator('pt-BR', { sensitivity: 'base' }).compare;

/** Soma dias a uma data AAAA-MM-DD, sem fuso horário. */
export function somarDias(data: string, dias: number): string {
  const p = partes(data);
  if (!p) return data;
  const objeto = new Date(Date.UTC(p[0], p[1] - 1, p[2] + dias));
  return objeto.toISOString().slice(0, 10);
}

const MESES = [
  'janeiro',
  'fevereiro',
  'março',
  'abril',
  'maio',
  'junho',
  'julho',
  'agosto',
  'setembro',
  'outubro',
  'novembro',
  'dezembro',
];

/** "2026-03" → "março de 2026". */
export function formatarMes(mes: string): string {
  const m = /^(\d{4})-(\d{2})$/.exec(mes);
  if (!m) return mes;
  return `${MESES[Number(m[2]) - 1] ?? m[2]} de ${m[1]}`;
}

/** Mês válido no formato AAAA-MM. */
export function mesValido(mes: string): boolean {
  const m = /^(\d{4})-(\d{2})$/.exec(mes);
  return m !== null && Number(m[2]) >= 1 && Number(m[2]) <= 12;
}

/** Decimal que a API devolve como texto ("7.5") → "7,5". Nulo → "—". Só formata, não calcula. */
export function formatarDecimal(texto: string | null | undefined, casas = 1): string {
  if (texto === null || texto === undefined || texto === '') return '—';
  const n = Number(texto);
  return Number.isNaN(n) ? '—' : formatarNumero(n, casas);
}

/**
 * Nota que a API devolve como texto decimal ("7.5") → "7,5", no local pt-BR. Só troca o separador e,
 * se faltar, completa com zeros até as casas do perfil ("6" com 1 casa → "6,0"). Nunca converte em
 * número e nunca arredonda: o servidor já manda a nota com as casas do perfil (contrato M8, 10.9).
 * Nulo, vazio ou texto que não é decimal → "—" (nota nula nunca aparece como zero).
 */
/** Frequência com vírgula e "%" ("87,5%"); sem valor, "—" (nunca "0%"). O valor vem pronto do servidor. */
export function formatarFrequencia(texto: string | null | undefined): string {
  return texto === null || texto === undefined ? '—' : `${formatarNota(texto, 1)}%`;
}

export function formatarNota(texto: string | null | undefined, casas = 0): string {
  if (texto === null || texto === undefined) return '—';
  const m = /^(-?\d+)(?:\.(\d+))?$/.exec(texto.trim());
  if (!m) return '—';
  const inteira = m[1] ?? '';
  let fracao = m[2] ?? '';
  while (fracao.length < casas) fracao += '0';
  return fracao === '' ? inteira : `${inteira},${fracao}`;
}
