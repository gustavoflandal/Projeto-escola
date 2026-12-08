// Fila de gravação da chamada de uma aula (RF-CHA-04, RNF-02; skill componente-grade).
//
// - A marcação aparece na hora (otimista) e entra na fila.
// - A fila agrupa as alterações por até `janela` ms (400 por padrão) e envia SÓ as alteradas
//   num único PUT. Enquanto um envio está em andamento, as novas alterações esperam por ele.
// - Sucesso: a aula devolvida pelo servidor substitui marcações, totais e situação
//   (os totais nunca são calculados na tela).
// - Falha de rede, 401 ou 5xx: a marcação fica na tela, marcada como não salva, até a nova
//   tentativa (a fila persistente offline, RNF-11, é da Fase 3).
// - 400/403/404/422: o lote é desfeito e a mensagem do servidor aparece.
// - Desfazer reverte a última ação (um toque, ou "Todos presentes" inteiro).
//
// Fica fora do React (useSyncExternalStore) para que tempo e envio sejam testáveis.
import { ErroApi } from '../../api/cliente';
import { mensagemM2 } from '../../api/erros';
import type { AulaChamada, EstadoPresenca, MarcacaoEnvio } from '../../api/tipos';
import { NOME_ESTADO } from '../../componentes/grade/estados';

export interface Marca {
  estado: EstadoPresenca;
  justificativa: string | null;
}

/**
 * - `ocioso`: nada mudou desde a abertura;
 * - `aguardando`: há alterações esperando a janela de agrupamento;
 * - `salvando`: envio em andamento;
 * - `salvo`: tudo o que está na tela foi gravado;
 * - `nao-salvo`: falha de rede; as marcações continuam na tela até tentar de novo;
 * - `erro`: o servidor recusou o lote, que foi desfeito.
 */
export type StatusEnvio = 'ocioso' | 'aguardando' | 'salvando' | 'salvo' | 'nao-salvo' | 'erro';

export interface InstantaneoFila {
  /** Marcação exibida por aluno (alterações locais por cima do que foi salvo). */
  marcas: Readonly<Record<string, Marca>>;
  /** Alunos com alteração ainda não confirmada pelo servidor. */
  pendentes: ReadonlySet<string>;
  status: StatusEnvio;
  /** Mensagem do servidor (erro) ou da falha de rede. */
  erro: string | null;
  /** Observação que não é erro (ex.: desfazer impossível). */
  aviso: string | null;
  /** Última aula devolvida pelo servidor: totais e situação. */
  aula: AulaChamada;
  /** Rótulo da última ação, para o botão Desfazer; `null` sem nada a desfazer. */
  desfazer: string | null;
}

interface ItemHistorico {
  alunoId: string;
  anterior: Marca | null;
}

interface Acao {
  rotulo: string;
  itens: ItemHistorico[];
}

export interface Alteracao {
  alunoId: string;
  marca: Marca;
}

export interface OpcoesFila {
  /** Janela de agrupamento em ms (contrato: até 400). */
  janela?: number;
  /** Nome do aluno para as mensagens ("Bruno Lima"). */
  nomeDoAluno?: (alunoId: string) => string;
}

export const JANELA_PADRAO = 400;

function mesmaMarca(a: Marca | null | undefined, b: Marca | null | undefined): boolean {
  if (!a || !b) return !a && !b;
  return a.estado === b.estado && (a.justificativa ?? null) === (b.justificativa ?? null);
}

function marcasDaAula(aula: AulaChamada): Map<string, Marca> {
  return new Map(
    aula.marcacoes.map((m) => [
      m.alunoId,
      { estado: m.estado, justificativa: m.estado === 'FJ' ? (m.justificativa ?? null) : null },
    ]),
  );
}

/** Erros em que a marcação deve continuar na tela para nova tentativa. */
function ehFalhaTransitoria(erro: unknown): boolean {
  if (!(erro instanceof ErroApi)) return false;
  return erro.status === 0 || erro.status === 401 || erro.status >= 500;
}

export class FilaChamada {
  private salvas: Map<string, Marca>;
  private pendentes = new Map<string, Marca>();
  private emVoo = new Map<string, Marca>();
  private historico: Acao[] = [];
  private aula: AulaChamada;
  private status: StatusEnvio = 'ocioso';
  private erro: string | null = null;
  private aviso: string | null = null;
  private jaSalvou = false;
  private temporizador: ReturnType<typeof setTimeout> | null = null;
  private ouvintes = new Set<() => void>();
  private cache: InstantaneoFila;
  private readonly janela: number;
  private readonly nomeDoAluno: (alunoId: string) => string;

  constructor(
    aula: AulaChamada,
    private readonly enviar: (marcacoes: MarcacaoEnvio[]) => Promise<AulaChamada>,
    opcoes: OpcoesFila = {},
  ) {
    this.aula = aula;
    this.salvas = marcasDaAula(aula);
    this.janela = opcoes.janela ?? JANELA_PADRAO;
    this.nomeDoAluno = opcoes.nomeDoAluno ?? ((id) => id);
    this.cache = this.montar();
  }

  // ---------- React (useSyncExternalStore) ----------

  assinar = (ouvinte: () => void): (() => void) => {
    this.ouvintes.add(ouvinte);
    return () => this.ouvintes.delete(ouvinte);
  };

  instantaneo = (): InstantaneoFila => this.cache;

  // ---------- Ações ----------

  /** Marcação exibida agora para o aluno. */
  exibida(alunoId: string): Marca | null {
    return (
      this.pendentes.get(alunoId) ?? this.emVoo.get(alunoId) ?? this.salvas.get(alunoId) ?? null
    );
  }

  /**
   * Aplica alterações (otimista) e agenda o envio. `imediato` envia sem esperar a janela
   * (ex.: "Todos presentes", que é um único envio).
   */
  marcar(alteracoes: Alteracao[], rotulo: string, { imediato = false } = {}): void {
    const itens: ItemHistorico[] = [];
    for (const { alunoId, marca } of alteracoes) {
      const anterior = this.exibida(alunoId);
      if (mesmaMarca(anterior, marca)) continue;
      itens.push({ alunoId, anterior });
      this.pendentes.set(alunoId, marca);
    }
    if (itens.length === 0) return;
    this.historico.push({ rotulo, itens });
    this.erro = null;
    this.aviso = null;
    this.status = 'aguardando';
    this.agendar(imediato);
    this.emitir();
  }

  /** Reverte a última ação. Marcação já gravada não volta a ficar em branco (não há "desmarcar"). */
  desfazer(): void {
    const acao = this.historico.pop();
    if (!acao) return;
    const impossiveis: string[] = [];
    let mudou = false;
    for (const { alunoId, anterior } of acao.itens) {
      if (anterior !== null) {
        if (!mesmaMarca(this.exibida(alunoId), anterior)) {
          this.pendentes.set(alunoId, anterior);
          mudou = true;
        }
      } else if (
        this.pendentes.has(alunoId) &&
        !this.emVoo.has(alunoId) &&
        !this.salvas.has(alunoId)
      ) {
        // Ainda não foi enviada: basta tirá-la da fila.
        this.pendentes.delete(alunoId);
        mudou = true;
      } else {
        impossiveis.push(this.nomeDoAluno(alunoId));
      }
    }
    this.erro = null;
    this.aviso =
      impossiveis.length === 0
        ? null
        : `${impossiveis.length === 1 ? 'A marcação de ' : 'As marcações de '}${impossiveis.join(', ')} já ${
            impossiveis.length === 1 ? 'foi salva' : 'foram salvas'
          } e não pode voltar a ficar em branco. Toque no cartão para corrigir.`;
    if (this.pendentes.size > 0) {
      this.status = 'aguardando';
      if (mudou) this.agendar(false);
    } else if (this.emVoo.size === 0) {
      this.limparTemporizador();
      this.status = this.jaSalvou ? 'salvo' : 'ocioso';
    }
    this.emitir();
  }

  /** Envia agora o que estiver na fila (botão "tentar de novo" e saída da tela). */
  enviarAgora = (): void => {
    this.limparTemporizador();
    if (this.emVoo.size > 0 || this.pendentes.size === 0) return;
    const lote = new Map(this.pendentes);
    this.pendentes.clear();
    this.emVoo = lote;
    this.status = 'salvando';
    this.erro = null;
    this.emitir();

    const ordem = [...lote.keys()];
    const corpo: MarcacaoEnvio[] = ordem.map((alunoId) => {
      const marca = lote.get(alunoId) as Marca;
      return marca.estado === 'FJ'
        ? { alunoId, estado: 'FJ', justificativa: marca.justificativa ?? '' }
        : { alunoId, estado: marca.estado };
    });

    this.enviar(corpo).then(
      (aula) => {
        this.aula = aula;
        this.salvas = marcasDaAula(aula);
        this.emVoo = new Map();
        this.jaSalvou = true;
        this.status = this.pendentes.size > 0 ? 'aguardando' : 'salvo';
        this.emitir();
        if (this.pendentes.size > 0) this.agendar(false);
      },
      (erro: unknown) => {
        if (ehFalhaTransitoria(erro)) {
          // Mantém na tela: volta para a fila, sem passar por cima de alteração mais nova.
          for (const [alunoId, marca] of lote) {
            if (!this.pendentes.has(alunoId)) this.pendentes.set(alunoId, marca);
          }
          this.emVoo = new Map();
          this.status = 'nao-salvo';
          this.erro = mensagemM2(erro);
        } else {
          // Recusado pelo servidor: o lote inteiro é desfeito (CT-35, transacional).
          this.emVoo = new Map();
          this.historico = [];
          this.status = 'erro';
          this.erro = this.mensagemRecusa(erro, ordem);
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

  /** Erros por campo (`marcacoes.N.justificativa`) ganham o nome do aluno. */
  private mensagemRecusa(erro: unknown, ordem: string[]): string {
    if (erro instanceof ErroApi && erro.campos) {
      const detalhes = Object.entries(erro.campos).map(([chave, texto]) => {
        const m = /^marcacoes\.(\d+)\./.exec(chave);
        const alunoId = m ? ordem[Number(m[1])] : undefined;
        return alunoId ? `${this.nomeDoAluno(alunoId)}: ${texto}` : texto;
      });
      if (detalhes.length > 0) return `${mensagemM2(erro)} ${detalhes.join(' ')}`.trim();
    }
    return mensagemM2(erro);
  }

  private montar(): InstantaneoFila {
    const marcas: Record<string, Marca> = {};
    for (const mapa of [this.salvas, this.emVoo, this.pendentes]) {
      for (const [alunoId, marca] of mapa) marcas[alunoId] = marca;
    }
    const ultima = this.historico[this.historico.length - 1];
    return {
      marcas,
      pendentes: new Set([...this.pendentes.keys(), ...this.emVoo.keys()]),
      status: this.status,
      erro: this.erro,
      aviso: this.aviso,
      aula: this.aula,
      desfazer: ultima ? ultima.rotulo : null,
    };
  }

  private emitir(): void {
    this.cache = this.montar();
    for (const ouvinte of this.ouvintes) ouvinte();
  }
}

/** Rótulo de uma ação de um aluno para o Desfazer: "Bruno Lima — Falta". */
export function rotuloMarcacao(nome: string, estado: EstadoPresenca): string {
  return `${nome} — ${NOME_ESTADO[estado]}`;
}

/**
 * Ciclo do toque (contrato M2, seção 5, revisto em D-101): sem marcação → P;
 * P → F; F ou FJ → P. O primeiro toque sempre confirma presença — nunca falta
 * direto —, mesmo vindo de "Todos presentes" seguido de uma correção manual.
 */
export function proximoEstadoChamada(atual: EstadoPresenca | null): EstadoPresenca {
  if (atual === null) return 'P';
  return atual === 'P' ? 'F' : 'P';
}
