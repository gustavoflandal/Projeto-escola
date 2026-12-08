// Aviso de impressão (contrato M7b, seção 5.7). O navegador imprime sem passar pelo servidor;
// o frontend avisa o POST /auditoria/impressao no `beforeprint`. O navegador não deixa bloquear
// a impressão: se o aviso falhar, a tela mostra que a impressão NÃO foi registrada.
import { avisarImpressaoApi } from '../api/auditoria';
import { ErroApi } from '../api/cliente';
import { telaDaRota } from './telas';

/** Mesma janela do servidor: avisos repetidos da mesma página são agrupados. */
export const JANELA_AGRUPAMENTO_MS = 10_000;

export interface ContextoImpressao {
  caminho: string;
  busca: string;
  /** Turma do seletor de contexto (usada quando a rota não traz `turmaId`). */
  turmaDoContexto: string | null;
}

export type ResultadoAviso =
  'registrado' | 'agrupado' | 'sem_tela' | 'limite' | 'recusado' | 'falhou';

const ultimos = new Map<string, number>();

/** Zera o agrupamento (testes). */
export function reiniciarAvisosDeImpressao(): void {
  ultimos.clear();
}

export async function avisarImpressao(
  contexto: ContextoImpressao,
  agora: () => number = Date.now,
): Promise<ResultadoAviso> {
  const achada = telaDaRota(contexto.caminho, contexto.busca);
  if (!achada) return 'sem_tela';

  // O servidor ignora o objeto que não se aplica à tela; mandamos o que a página tem.
  const turmaId = achada.params['turmaId'] ?? contexto.turmaDoContexto ?? undefined;
  const alunoId = achada.params['alunoId'];
  const atividadeId = achada.tela === 'contraturno.presenca' ? achada.params['id'] : undefined;
  const corpo = {
    tela: achada.tela,
    ...(turmaId ? { turmaId } : {}),
    ...(alunoId ? { alunoId } : {}),
    ...(atividadeId ? { atividadeId } : {}),
  };

  const chave = JSON.stringify(corpo);
  const anterior = ultimos.get(chave);
  if (anterior !== undefined && agora() - anterior < JANELA_AGRUPAMENTO_MS) return 'agrupado';

  try {
    await avisarImpressaoApi(corpo);
    ultimos.set(chave, agora());
    return 'registrado';
  } catch (erro) {
    if (erro instanceof ErroApi) {
      if (erro.status === 429) return 'limite';
      // Só o 404 (fora do alcance, p.ex. professor em tela de administração) é esperado.
      if (erro.status === 404) return 'recusado';
      // 400 indica telas.json divergente do catálogo; 401 e 403 são falha real de registro.
      if (erro.status === 400) {
        console.error(
          'Aviso de impressão recusado (400): confira web/src/auditoria/telas.json',
          corpo,
        );
      }
    }
    return 'falhou';
  }
}
