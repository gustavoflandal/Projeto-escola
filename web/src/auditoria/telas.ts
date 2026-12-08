// Mapa rota do frontend -> código de tela do catálogo da auditoria (contrato M7b, seção 4.4).
// Usado só pelo aviso de impressão. O teste do backend confere que os códigos existem.
import mapa from './telas.json';

const TELAS: Readonly<Record<string, string>> = mapa;

export interface TelaDaRota {
  tela: string;
  /** Parâmetros da rota (turmaId, alunoId, id). */
  params: Record<string, string>;
}

function casar(padrao: string, caminho: string): Record<string, string> | null {
  const a = padrao.split('/');
  const b = (caminho.length > 1 ? caminho.replace(/\/+$/, '') : caminho).split('/');
  if (a.length !== b.length) return null;
  const params: Record<string, string> = {};
  for (let i = 0; i < a.length; i += 1) {
    const parte = a[i] ?? '';
    const valor = b[i] ?? '';
    if (parte.startsWith(':')) {
      if (valor === '') return null;
      params[parte.slice(1)] = decodeURIComponent(valor);
    } else if (parte !== valor) {
      return null;
    }
  }
  return params;
}

/**
 * Tela do catálogo para a rota atual. Chaves com consulta (`/admin?aba=auditoria`) valem
 * quando todos os parâmetros dela estão na busca; a chave sem consulta é o padrão da rota.
 */
export function telaDaRota(caminho: string, busca: string): TelaDaRota | null {
  const params = new URLSearchParams(busca);
  let padrao: TelaDaRota | null = null;
  for (const [chave, tela] of Object.entries(TELAS)) {
    const [rota = '', consulta] = chave.split('?');
    const achados = casar(rota, caminho);
    if (!achados) continue;
    if (consulta === undefined) {
      padrao ??= { tela, params: achados };
      continue;
    }
    const exigidos = new URLSearchParams(consulta);
    const confere = [...exigidos].every(([k, v]) => params.get(k) === v);
    if (confere) return { tela, params: achados };
  }
  return padrao;
}
