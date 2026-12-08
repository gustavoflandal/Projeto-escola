// Fila de gravação de avaliações (RF-AVA-03; skill componente-grade).
//
// - A alteração aparece na hora (otimista) e entra na fila.
// - A fila agrupa por até `janela` ms (400 por padrão) e envia apenas as alteradas num único PUT.
//   Enquanto há envio em andamento, novas alterações esperam.
// - Sucesso: notasPorAluno e taxaPorObjetivo retornados pelo servidor substituem os exibidos.
// - Falha transitória (rede, 401, 5xx): a alteração fica na tela marcada como não salva.
// - Erro do servidor (400, 403, 404, 422): o lote é desfeito (CT-35).
// - Desfazer: reverte a última ação (um toque, ou lote de marcação em massa).
//
// Fica fora do React (useSyncExternalStore) para que tempo e envio sejam testáveis.
import { ErroApi } from '../../api/cliente';
import { mensagemM3 } from '../../api/erros';
import type {
  AvaliacaoGravada,
  EstadoAvaliacao,
  NotaAluno,
  ResultadoGravarAvaliacoes,
  TaxaObjetivo,
} from '../../api/tipos';

/** Chave única de uma avaliação: "objetivoId:alunoId". */
export type ChaveAvaliacao = string;

/**
 * - `ocioso`: nada mudou desde a abertura;
 * - `aguardando`: há alterações esperando a janela de agrupamento;
 * - `salvando`: envio em andamento;
 * - `salvo`: tudo confirmado pelo servidor;
 * - `nao-salvo`: falha de rede; as marcações ficam na tela até tentar de novo;
 * - `erro`: o servidor recusou o lote, que foi desfeito.
 */
export type StatusEnvio = 'ocioso' | 'aguardando' | 'salvando' | 'salvo' | 'nao-salvo' | 'erro';

export interface InstantaneoFilaAvaliacao {
  /** Avaliações exibidas (otimistas): salvas sobrescritas por pendentes/em-voo. */
  avaliacoes: ReadonlyMap<ChaveAvaliacao, EstadoAvaliacao>;
  /** Chaves com alteração ainda não confirmada pelo servidor. */
  pendentes: ReadonlySet<ChaveAvaliacao>;
  status: StatusEnvio;
  erro: string | null;
  aviso: string | null;
  notasPorAluno: NotaAluno[];
  taxaPorObjetivo: TaxaObjetivo[];
  /** Rótulo da última ação para o botão Desfazer; null sem nada a desfazer. */
  desfazer: string | null;
}

interface HistoricoItem {
  chave: ChaveAvaliacao;
  anterior: EstadoAvaliacao; // 'NAV' é o estado inicial implícito
}

interface AcaoHistorico {
  rotulo: string;
  itens: HistoricoItem[];
}

export interface AlteracaoAvaliacao {
  objetivoTurmaId: string;
  alunoId: string;
  estado: EstadoAvaliacao;
}

function ehFalhaTransitoria(erro: unknown): boolean {
  if (!(erro instanceof ErroApi)) return true; // sem conexão
  return erro.status === 0 || erro.status === 401 || erro.status >= 500;
}

function chave(objId: string, alunoId: string): ChaveAvaliacao {
  return `${objId}:${alunoId}`;
}

export function chaveDe(objetivoTurmaId: string, alunoId: string): ChaveAvaliacao {
  return chave(objetivoTurmaId, alunoId);
}

export const JANELA_PADRAO = 400;

export class FilaAvaliacao {
  private salvas: Map<ChaveAvaliacao, EstadoAvaliacao>;
  private pendentes = new Map<ChaveAvaliacao, EstadoAvaliacao>();
  private emVoo = new Map<ChaveAvaliacao, EstadoAvaliacao>();
  private historico: AcaoHistorico[] = [];
  private notasPorAluno: NotaAluno[];
  private taxaPorObjetivo: TaxaObjetivo[];
  private status: StatusEnvio = 'ocioso';
  private erro: string | null = null;
  private aviso: string | null = null;
  private jaSalvou = false;
  private temporizador: ReturnType<typeof setTimeout> | null = null;
  private ouvintes = new Set<() => void>();
  private cache: InstantaneoFilaAvaliacao;
  private readonly janela: number;

  constructor(
    avaliacoes: AvaliacaoGravada[],
    notasPorAluno: NotaAluno[],
    taxaPorObjetivo: TaxaObjetivo[],
    private readonly enviar: (
      alteracoes: AlteracaoAvaliacao[],
    ) => Promise<ResultadoGravarAvaliacoes>,
    opcoes: { janela?: number } = {},
  ) {
    this.salvas = new Map(
      avaliacoes.map((a) => [chave(a.objetivoTurmaId, a.alunoId), a.estado]),
    );
    this.notasPorAluno = notasPorAluno;
    this.taxaPorObjetivo = taxaPorObjetivo;
    this.janela = opcoes.janela ?? JANELA_PADRAO;
    this.cache = this.montar();
  }

  // ---------- React (useSyncExternalStore) ----------

  assinar = (ouvinte: () => void): (() => void) => {
    this.ouvintes.add(ouvinte);
    return () => this.ouvintes.delete(ouvinte);
  };

  instantaneo = (): InstantaneoFilaAvaliacao => this.cache;

  // ---------- Leitura ----------

  /** Estado exibido para uma célula específica. */
  exibida(objId: string, alunoId: string): EstadoAvaliacao {
    const k = chave(objId, alunoId);
    return this.pendentes.get(k) ?? this.emVoo.get(k) ?? this.salvas.get(k) ?? 'NAV';
  }

  // ---------- Ações ----------

  /**
   * Aplica alterações (otimista) e agenda o envio. `imediato` envia sem esperar a janela
   * (ex.: marcação em massa de linha ou coluna inteira — H-309).
   */
  marcar(
    alteracoes: AlteracaoAvaliacao[],
    rotulo: string,
    opcoes: { imediato?: boolean } = {},
  ): void {
    const itens: HistoricoItem[] = [];
    for (const { objetivoTurmaId, alunoId, estado } of alteracoes) {
      const k = chave(objetivoTurmaId, alunoId);
      const anterior = this.exibida(objetivoTurmaId, alunoId);
      if (anterior === estado) continue;
      itens.push({ chave: k, anterior });
      this.pendentes.set(k, estado);
    }
    if (itens.length === 0) return;
    this.historico.push({ rotulo, itens });
    this.erro = null;
    this.aviso = null;
    this.status = 'aguardando';
    this.agendar(opcoes.imediato ?? false);
    this.emitir();
  }

  /** Reverte a última ação. */
  desfazer(): void {
    const acao = this.historico.pop();
    if (!acao) return;
    const impossiveis: ChaveAvaliacao[] = [];
    let mudou = false;
    for (const { chave: k, anterior } of acao.itens) {
      const atual = this.pendentes.get(k) ?? this.emVoo.get(k) ?? this.salvas.get(k) ?? 'NAV';
      if (atual === anterior) continue;
      if (this.pendentes.has(k)) {
        if (anterior === 'NAV' && !this.salvas.has(k) && !this.emVoo.has(k)) {
          this.pendentes.delete(k);
        } else {
          this.pendentes.set(k, anterior);
        }
        mudou = true;
      } else {
        impossiveis.push(k);
      }
    }
    this.erro = null;
    this.aviso =
      impossiveis.length === 0
        ? null
        : 'Parte da ação já foi enviada ao servidor e não pode ser desfeita. Clique nas células para corrigir.';
    if (this.pendentes.size > 0) {
      this.status = 'aguardando';
      if (mudou) this.agendar(false);
    } else if (this.emVoo.size === 0) {
      this.limparTemporizador();
      this.status = this.jaSalvou ? 'salvo' : 'ocioso';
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

    const alteracoes: AlteracaoAvaliacao[] = [];
    for (const [k, estado] of lote) {
      const [objId, alunoId] = k.split(':');
      if (objId && alunoId) alteracoes.push({ objetivoTurmaId: objId, alunoId, estado });
    }

    this.enviar(alteracoes).then(
      (resultado) => {
        this.salvas = new Map([...this.salvas, ...lote]);
        this.emVoo = new Map();
        this.jaSalvou = true;
        // Atualiza notas e taxas com os totais recalculados do servidor.
        this.notasPorAluno = this.mesclarNotas(resultado.notasPorAluno);
        this.taxaPorObjetivo = this.mesclarTaxas(resultado.taxaPorObjetivo);
        this.status = this.pendentes.size > 0 ? 'aguardando' : 'salvo';
        this.emitir();
        if (this.pendentes.size > 0) this.agendar(false);
      },
      (erro: unknown) => {
        if (ehFalhaTransitoria(erro)) {
          for (const [k, estado] of lote) {
            if (!this.pendentes.has(k)) this.pendentes.set(k, estado);
          }
          this.emVoo = new Map();
          this.status = 'nao-salvo';
          this.erro = mensagemM3(erro);
        } else {
          // Servidor recusou: desfaz o lote inteiro (CT-35, transacional).
          this.emVoo = new Map();
          this.historico = [];
          this.status = 'erro';
          this.erro = mensagemM3(erro);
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

  private mesclarNotas(novas: NotaAluno[]): NotaAluno[] {
    const mapa = new Map(this.notasPorAluno.map((n) => [n.alunoId, n]));
    for (const nota of novas) mapa.set(nota.alunoId, nota);
    return [...mapa.values()];
  }

  private mesclarTaxas(novas: TaxaObjetivo[]): TaxaObjetivo[] {
    const mapa = new Map(this.taxaPorObjetivo.map((t) => [t.objetivoTurmaId, t]));
    for (const taxa of novas) mapa.set(taxa.objetivoTurmaId, taxa);
    return [...mapa.values()];
  }

  private montar(): InstantaneoFilaAvaliacao {
    const avaliacoes = new Map<ChaveAvaliacao, EstadoAvaliacao>([
      ...this.salvas,
      ...this.emVoo,
      ...this.pendentes,
    ]);
    const ultima = this.historico[this.historico.length - 1];
    return {
      avaliacoes,
      pendentes: new Set([...this.pendentes.keys(), ...this.emVoo.keys()]),
      status: this.status,
      erro: this.erro,
      aviso: this.aviso,
      notasPorAluno: this.notasPorAluno,
      taxaPorObjetivo: this.taxaPorObjetivo,
      desfazer: ultima ? ultima.rotulo : null,
    };
  }

  private emitir(): void {
    this.cache = this.montar();
    for (const ouvinte of this.ouvintes) ouvinte();
  }
}
