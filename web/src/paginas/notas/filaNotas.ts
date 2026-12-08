// Fila de gravação de notas (RF-NOT-03; skill componente-grade), no mesmo padrão da fila de avaliações.
//
// - A alteração aparece na hora (otimista) e entra na fila.
// - A fila agrupa por até `janela` ms (400 por padrão) e envia as alteradas num único PUT /notas.
//   Enquanto há envio em andamento, novas alterações esperam.
// - Sucesso: as médias por aluno e por instrumento devolvidas substituem as exibidas. Nada é calculado aqui.
// - Falha transitória (rede, 401, 5xx): a alteração fica na tela, marcada como não salva.
// - Erro do servidor (400, 403, 404, 422): o lote é desfeito (CT-35), e a célula volta ao valor anterior.
// - Desfazer: grava de novo o valor anterior (mesmo que o lote já tenha sido enviado).
//
// Fica fora do React (useSyncExternalStore) para que tempo e envio sejam testáveis.
import { ErroApi } from '../../api/cliente';
import { mensagemDoErro } from '../../api/erros';
import type {
  AlteracaoNota,
  Lancamento,
  MediaDoAluno,
  MediaDoInstrumento,
  ResultadoGravarNotas,
} from '../../api/notas';

/** O que uma célula guarda; `null` na fila = pendente (sem lançamento). */
export interface Celula {
  /** Texto decimal da API ("8.5"), só com nota. */
  valor: string | null;
  ausente: boolean;
  dispensado: boolean;
}

export type ChaveNota = string;
export const chaveNota = (instrumentoId: string, alunoId: string): ChaveNota =>
  `${instrumentoId}:${alunoId}`;

export type StatusEnvioNotas = 'ocioso' | 'aguardando' | 'salvando' | 'salvo' | 'nao-salvo' | 'erro';

export interface InstantaneoFilaNotas {
  /** Células exibidas (otimistas). Par ausente do mapa = pendente. */
  celulas: ReadonlyMap<ChaveNota, Celula>;
  /** Chaves com alteração ainda não confirmada pelo servidor. */
  pendentes: ReadonlySet<ChaveNota>;
  status: StatusEnvioNotas;
  erro: string | null;
  mediasPorAluno: ReadonlyMap<string, MediaDoAluno>;
  mediaPorInstrumento: ReadonlyMap<string, MediaDoInstrumento>;
  desfazer: string | null;
  /** Texto do servidor por célula recusada (ex.: o limite de NOTA_ACIMA_DO_MAXIMO); some na próxima alteração. */
  errosCelulas: ReadonlyMap<ChaveNota, string>;
}

export interface AlteracaoDaFila {
  instrumentoId: string;
  alunoId: string;
  /** `null` volta a pendente. */
  celula: Celula | null;
}

interface ItemHistorico {
  chave: ChaveNota;
  anterior: Celula | null;
}

function ehFalhaTransitoria(erro: unknown): boolean {
  if (!(erro instanceof ErroApi)) return true;
  return erro.status === 0 || erro.status === 401 || erro.status >= 500;
}

function iguais(a: Celula | null | undefined, b: Celula | null | undefined): boolean {
  const x = a ?? null;
  const y = b ?? null;
  if (x === y) return true;
  if (x === null || y === null) return false;
  return x.valor === y.valor && x.ausente === y.ausente && x.dispensado === y.dispensado;
}

export function celulaDoLancamento(l: Lancamento): Celula {
  return { valor: l.valor, ausente: l.ausente, dispensado: l.dispensado };
}

function paraApi(chave: ChaveNota, celula: Celula | null): AlteracaoNota {
  const [instrumentoId = '', alunoId = ''] = chave.split(':');
  if (celula === null) return { instrumentoId, alunoId, valor: null };
  if (celula.ausente) return { instrumentoId, alunoId, ausente: true };
  if (celula.dispensado) return { instrumentoId, alunoId, dispensado: true };
  return { instrumentoId, alunoId, valor: celula.valor };
}

/**
 * O servidor aponta a célula recusada em `campos` (`alteracoes.N.valor`, N = posição no lote). O limite do
 * NOTA_ACIMA_DO_MAXIMO vem nesse texto, e não na `mensagem` do envelope (T8, divergência 3).
 */
function textosPorCelula(erro: unknown, chaves: ChaveNota[]): Map<ChaveNota, string> {
  const mapa = new Map<ChaveNota, string>();
  if (!(erro instanceof ErroApi)) return mapa;
  for (const [campo, texto] of Object.entries(erro.campos ?? {})) {
    const m = /^alteracoes\.(\d+)\.valor$/.exec(campo);
    const chave = m?.[1] === undefined ? undefined : chaves[Number(m[1])];
    if (chave !== undefined) mapa.set(chave, texto);
  }
  return mapa;
}

export const JANELA_NOTAS = 400;

export class FilaNotas {
  private salvas: Map<ChaveNota, Celula>;
  private pendentes = new Map<ChaveNota, Celula | null>();
  private emVoo = new Map<ChaveNota, Celula | null>();
  private historico: { rotulo: string; itens: ItemHistorico[] }[] = [];
  private medias: Map<string, MediaDoAluno>;
  private mediasInstrumento: Map<string, MediaDoInstrumento>;
  private status: StatusEnvioNotas = 'ocioso';
  private erro: string | null = null;
  private errosCelulas = new Map<ChaveNota, string>();
  private temporizador: ReturnType<typeof setTimeout> | null = null;
  private ouvintes = new Set<() => void>();
  private cache: InstantaneoFilaNotas;
  private readonly janela: number;

  constructor(
    lancamentos: Lancamento[],
    mediasPorAluno: MediaDoAluno[],
    mediaPorInstrumento: MediaDoInstrumento[],
    private readonly enviar: (alteracoes: AlteracaoNota[]) => Promise<ResultadoGravarNotas>,
    opcoes: { janela?: number } = {},
  ) {
    this.salvas = new Map(
      lancamentos.map((l) => [chaveNota(l.instrumentoId, l.alunoId), celulaDoLancamento(l)]),
    );
    this.medias = new Map(mediasPorAluno.map((m) => [m.alunoId, m]));
    this.mediasInstrumento = new Map(mediaPorInstrumento.map((m) => [m.instrumentoId, m]));
    this.janela = opcoes.janela ?? JANELA_NOTAS;
    this.cache = this.montar();
  }

  // ---------- React (useSyncExternalStore) ----------

  assinar = (ouvinte: () => void): (() => void) => {
    this.ouvintes.add(ouvinte);
    return () => this.ouvintes.delete(ouvinte);
  };

  instantaneo = (): InstantaneoFilaNotas => this.cache;

  // ---------- Leitura ----------

  private atual(k: ChaveNota): Celula | null {
    if (this.pendentes.has(k)) return this.pendentes.get(k) ?? null;
    if (this.emVoo.has(k)) return this.emVoo.get(k) ?? null;
    return this.salvas.get(k) ?? null;
  }

  // ---------- Ações ----------

  /** Aplica alterações (otimista) e agenda o envio. `imediato` envia sem esperar a janela. */
  marcar(alteracoes: AlteracaoDaFila[], rotulo: string, opcoes: { imediato?: boolean } = {}): void {
    const itens: ItemHistorico[] = [];
    for (const { instrumentoId, alunoId, celula } of alteracoes) {
      const k = chaveNota(instrumentoId, alunoId);
      const anterior = this.atual(k);
      if (iguais(anterior, celula)) continue;
      itens.push({ chave: k, anterior });
      this.pendentes.set(k, celula);
    }
    if (itens.length === 0) return;
    this.historico.push({ rotulo, itens });
    this.erro = null;
    this.errosCelulas = new Map();
    this.status = 'aguardando';
    this.agendar(opcoes.imediato ?? false);
    this.emitir();
  }

  /** Volta ao valor anterior da última ação, gravando-o de novo (vale também depois de enviada). */
  desfazer(): void {
    const acao = this.historico.pop();
    if (!acao) return;
    let mudou = false;
    for (const { chave, anterior } of acao.itens) {
      if (iguais(this.atual(chave), anterior)) continue;
      this.pendentes.set(chave, anterior);
      mudou = true;
    }
    this.erro = null;
    if (mudou) {
      this.status = 'aguardando';
      this.agendar(false);
    }
    this.emitir();
  }

  /** Reenvia o que estiver na fila (botão "tentar de novo" e saída da tela). */
  enviarAgora = (): void => {
    this.limparTemporizador();
    if (this.emVoo.size > 0 || this.pendentes.size === 0) return;
    const lote = new Map(this.pendentes);
    this.pendentes.clear();
    this.emVoo = lote;
    this.status = 'salvando';
    this.erro = null;
    this.emitir();

    const alteracoes = [...lote].map(([k, c]) => paraApi(k, c));

    this.enviar(alteracoes).then(
      (resultado) => {
        for (const [k, c] of lote) {
          if (c === null) this.salvas.delete(k);
          else this.salvas.set(k, c);
        }
        this.emVoo = new Map();
        for (const m of resultado.mediasPorAluno) this.medias.set(m.alunoId, m);
        for (const m of resultado.mediaPorInstrumento) this.mediasInstrumento.set(m.instrumentoId, m);
        this.status = this.pendentes.size > 0 ? 'aguardando' : 'salvo';
        this.emitir();
        if (this.pendentes.size > 0) this.agendar(false);
      },
      (erro: unknown) => {
        if (ehFalhaTransitoria(erro)) {
          for (const [k, c] of lote) {
            if (!this.pendentes.has(k)) this.pendentes.set(k, c);
          }
          this.emVoo = new Map();
          this.status = 'nao-salvo';
          this.erro = mensagemDoErro(erro);
        } else {
          // O servidor recusou: o lote inteiro é desfeito (CT-35, transacional).
          this.emVoo = new Map();
          this.historico = [];
          this.errosCelulas = textosPorCelula(erro, [...lote.keys()]);
          this.status = 'erro';
          this.erro = mensagemDoErro(erro);
          if (this.pendentes.size > 0) this.agendar(false);
        }
        this.emitir();
      },
    );
  };

  /** Ao sair da tela: nada fica esperando a janela. */
  encerrar(): void {
    if (this.pendentes.size > 0 && this.status !== 'nao-salvo') this.enviarAgora();
    this.limparTemporizador();
  }

  /** A fila ainda guarda o que não foi confirmado? (aviso ao sair). */
  temPendencias(): boolean {
    return this.pendentes.size > 0 || this.emVoo.size > 0;
  }

  // ---------- Internos ----------

  private agendar(imediato: boolean): void {
    if (imediato) {
      this.enviarAgora();
      return;
    }
    if (this.temporizador === null) {
      this.temporizador = setTimeout(() => {
        this.temporizador = null;
        this.enviarAgora();
      }, this.janela);
    }
  }

  private limparTemporizador(): void {
    if (this.temporizador !== null) clearTimeout(this.temporizador);
    this.temporizador = null;
  }

  private montar(): InstantaneoFilaNotas {
    const celulas = new Map<ChaveNota, Celula>(this.salvas);
    for (const camada of [this.emVoo, this.pendentes]) {
      for (const [k, c] of camada) {
        if (c === null) celulas.delete(k);
        else celulas.set(k, c);
      }
    }
    const ultima = this.historico[this.historico.length - 1];
    return {
      celulas,
      pendentes: new Set([...this.pendentes.keys(), ...this.emVoo.keys()]),
      status: this.status,
      erro: this.erro,
      mediasPorAluno: new Map(this.medias),
      mediaPorInstrumento: new Map(this.mediasInstrumento),
      desfazer: ultima ? ultima.rotulo : null,
      errosCelulas: new Map(this.errosCelulas),
    };
  }

  private emitir(): void {
    this.cache = this.montar();
    for (const ouvinte of this.ouvintes) ouvinte();
  }
}
