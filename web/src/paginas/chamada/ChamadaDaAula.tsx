import {
  useEffect,
  useRef,
  useState,
  useSyncExternalStore,
  type FormEvent,
  type KeyboardEvent,
  type PointerEvent,
  type ReactNode,
} from 'react';
import { gravarChamada } from '../../api/chamada';
import type { AlunoChamada, AulaChamada } from '../../api/tipos';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { CampoTextoLongo } from '../../componentes/formulario/Campo';
import { classeDoEstado, nomePorExtenso } from '../../componentes/grade/estados';
import {
  FilaChamada,
  proximoEstadoChamada,
  rotuloMarcacao,
  type InstantaneoFila,
  type Marca,
} from './filaChamada';
import { ROTULO_SITUACAO } from './rotulos';

/** Tempo do toque longo que abre a justificativa. */
export const TOQUE_LONGO_MS = 550;
const JUSTIFICATIVA_MAXIMA = 300;
/** Revisão LGPD: nenhum exemplo de saúde; o motivo não registra informação de saúde. */
export const AJUDA_JUSTIFICATIVA =
  'Motivo da falta (ex.: "declaração apresentada pela família"). Não registre informações de saúde. Até 300 caracteres.';

interface Props {
  turmaId: string;
  data: string;
  alunos: AlunoChamada[];
  aula: AulaChamada;
  /** Título da seção: "segunda-feira, 16/03/2026" ou "2ª aula · Matemática". */
  titulo: string;
  recarregar: () => void;
  /**
   * Ação de excluir a aula extra (D-25). Só aparece enquanto a aula está vazia: sem marcação
   * salva ou na fila e sem conteúdo.
   */
  excluir?: ReactNode;
}

/** Chamada de uma aula: cartões, salvamento automático e rodapé com os totais do servidor. */
export function ChamadaDaAula({ turmaId, data, alunos, aula, titulo, recarregar, excluir }: Props) {
  const [fila] = useState(
    () =>
      new FilaChamada(aula, (marcacoes) => gravarChamada(turmaId, data, aula.ordem, marcacoes), {
        nomeDoAluno: (id) => alunos.find((a) => a.id === id)?.nome ?? 'aluno',
      }),
  );
  const estado = useSyncExternalStore(fila.assinar, fila.instantaneo);
  const [justificando, setJustificando] = useState<string | null>(null);
  const foco = useDevolverFoco('chamada-aula-titulo');
  const lancar = estado.aula.lancar;

  // Sair da tela (ou trocar de data ou aula) envia o que estiver esperando a janela.
  useEffect(() => () => fila.encerrar(), [fila]);

  function alternar(aluno: AlunoChamada) {
    const atual = estado.marcas[aluno.id]?.estado ?? null;
    const novo = proximoEstadoChamada(atual);
    fila.marcar(
      [{ alunoId: aluno.id, marca: { estado: novo, justificativa: null } }],
      rotuloMarcacao(aluno.nome, novo),
    );
  }

  function todosPresentes() {
    const semMarcacao = alunos.filter((a) => !estado.marcas[a.id]);
    if (semMarcacao.length === 0) return;
    fila.marcar(
      semMarcacao.map((a) => ({ alunoId: a.id, marca: { estado: 'P', justificativa: null } })),
      `Todos presentes (${semMarcacao.length} ${semMarcacao.length === 1 ? 'aluno' : 'alunos'})`,
      { imediato: true },
    );
  }

  function abrirJustificativa(alunoId: string, origem: HTMLElement | null) {
    foco.lembrar(origem ?? `chamada-justificar-${alunoId}`);
    setJustificando(alunoId);
  }

  const semMarcacao = alunos.some((a) => !estado.marcas[a.id]);
  const vazia =
    Object.keys(estado.marcas).length === 0 &&
    estado.pendentes.size === 0 &&
    estado.aula.marcacoes.length === 0 &&
    !estado.aula.conteudo;

  return (
    <section className="secao" aria-labelledby="chamada-aula-titulo">
      <div className="secao__cabecalho">
        <h2 id="chamada-aula-titulo" tabIndex={-1}>
          {titulo}
        </h2>
        <span className={estado.aula.situacao === 'completa' ? 'selo selo--ok' : 'selo'}>
          {ROTULO_SITUACAO[estado.aula.situacao]}
        </span>
      </div>
      {excluir && lancar && vazia && <div className="chamada__excluir">{excluir}</div>}

      {lancar ? (
        <>
          <p className="texto-secundario" id="chamada-instrucoes">
            Toque no cartão para alternar entre presença e falta. Para a falta justificada, mantenha
            o dedo no cartão ou use o botão Justificar. Tudo é salvo sozinho.
          </p>
          <div className="chamada__barra">
            <button
              type="button"
              className="botao botao--primario"
              aria-disabled={semMarcacao ? undefined : true}
              aria-describedby="chamada-todos-ajuda"
              onClick={todosPresentes}
            >
              Todos presentes
            </button>
            <span id="chamada-todos-ajuda" className="so-leitor">
              Marca presença só em quem está sem marcação; faltas já lançadas não mudam.
            </span>
            <SituacaoEnvio estado={estado} aoTentar={fila.enviarAgora} />
            {estado.desfazer && (
              <button
                type="button"
                className="botao botao--secundario"
                aria-label={`Desfazer a última marcação: ${estado.desfazer}`}
                onClick={() => fila.desfazer()}
              >
                Desfazer
              </button>
            )}
          </div>
          {estado.erro && estado.status === 'erro' && (
            <div className="aviso aviso--erro secao" role="alert">
              <p>{estado.erro}</p>
              <p>A última alteração foi desfeita.</p>
              <div className="acoes">
                <button type="button" className="botao botao--secundario" onClick={recarregar}>
                  Recarregar a chamada
                </button>
              </div>
            </div>
          )}
          {estado.aviso && (
            <p className="aviso aviso--atencao" role="status">
              {estado.aviso}
            </p>
          )}
        </>
      ) : (
        <p className="aviso aviso--info">
          Somente consulta: quem lança esta chamada é{' '}
          {estado.aula.professor?.nome ?? 'o professor da aula (a definir)'}.
        </p>
      )}

      <Cartoes
        alunos={alunos}
        estado={estado}
        lancar={lancar}
        justificando={justificando}
        aoAlternar={alternar}
        aoJustificar={abrirJustificativa}
        renderJustificativa={(aluno) => (
          <FormJustificativa
            aluno={aluno}
            atual={estado.marcas[aluno.id] ?? null}
            aoCancelar={() => foco.fechar(() => setJustificando(null))}
            aoSalvar={(motivo) => {
              fila.marcar(
                [{ alunoId: aluno.id, marca: { estado: 'FJ', justificativa: motivo } }],
                rotuloMarcacao(aluno.nome, 'FJ'),
              );
              foco.fechar(() => setJustificando(null));
            }}
          />
        )}
      />

      <Rodape
        aula={estado.aula}
        total={alunos.length}
        atualizando={estado.status === 'aguardando' || estado.status === 'salvando'}
        fixo={justificando === null}
      />
    </section>
  );
}

/** Estado do salvamento por escrito (RNF-02): "Salvando…", "Salvo", "Não salvo — tentar de novo". */
function SituacaoEnvio({ estado, aoTentar }: { estado: InstantaneoFila; aoTentar: () => void }) {
  if (estado.status === 'nao-salvo') {
    return (
      <span className="chamada__envio chamada__envio--nao-salvo" role="status">
        <span>{estado.erro ?? 'Não foi possível salvar.'}</span>
        <button type="button" className="botao botao--secundario" onClick={aoTentar}>
          Não salvo — tentar de novo
        </button>
      </span>
    );
  }
  const texto: Record<Exclude<InstantaneoFila['status'], 'nao-salvo'>, string> = {
    ocioso: '',
    aguardando: 'Salvando…',
    salvando: 'Salvando…',
    salvo: 'Salvo',
    erro: 'Não salvo',
  };
  return (
    <span className="chamada__envio" role="status">
      {texto[estado.status]}
    </span>
  );
}

interface PropsCartoes {
  alunos: AlunoChamada[];
  estado: InstantaneoFila;
  lancar: boolean;
  justificando: string | null;
  aoAlternar: (aluno: AlunoChamada) => void;
  aoJustificar: (alunoId: string, origem: HTMLElement | null) => void;
  renderJustificativa: (aluno: AlunoChamada) => ReactNode;
}

/** Setas, Home e End movem o foco entre os cartões (espaço e Enter alternam, por serem botões). */
function aoTeclarLista(evento: KeyboardEvent<HTMLUListElement>) {
  const teclas = ['ArrowDown', 'ArrowRight', 'ArrowUp', 'ArrowLeft', 'Home', 'End'];
  if (!teclas.includes(evento.key)) return;
  const alvo = evento.target as HTMLElement;
  if (!alvo.matches('[data-cartao]')) return;
  const botoes = [...evento.currentTarget.querySelectorAll<HTMLElement>('[data-cartao]')];
  const i = botoes.indexOf(alvo);
  const destino =
    evento.key === 'Home'
      ? 0
      : evento.key === 'End'
        ? botoes.length - 1
        : evento.key === 'ArrowDown' || evento.key === 'ArrowRight'
          ? Math.min(i + 1, botoes.length - 1)
          : Math.max(i - 1, 0);
  evento.preventDefault();
  botoes[destino]?.focus();
}

function Cartoes({
  alunos,
  estado,
  lancar,
  justificando,
  aoAlternar,
  aoJustificar,
  renderJustificativa,
}: PropsCartoes) {
  return (
    <ul
      className="lista-regua chamada__linhas"
      aria-label="Alunos da chamada"
      onKeyDown={lancar ? aoTeclarLista : undefined}
    >
      {alunos.map((aluno) => {
        const marca = estado.marcas[aluno.id] ?? null;
        const precisaJustificar = marca?.estado === 'F' || marca?.estado === 'FJ';
        const naoSalvo = estado.status === 'nao-salvo' && estado.pendentes.has(aluno.id);
        return (
          <li key={aluno.id} className="lista-regua__item cartao-aluno">
            {lancar ? (
              <CartaoInterativo
                aluno={aluno}
                marca={marca}
                aoAlternar={() => aoAlternar(aluno)}
                aoToqueLongo={(origem) => aoJustificar(aluno.id, origem)}
              />
            ) : (
              <div className="cartao-aluno__principal">
                <ConteudoCartao aluno={aluno} marca={marca} />
              </div>
            )}
            {marca?.estado === 'FJ' && marca.justificativa && (
              <p className="cartao-aluno__motivo">Motivo: {marca.justificativa}</p>
            )}
            {naoSalvo && <p className="cartao-aluno__nao-salvo">Não salvo</p>}
            {/* T10: "Justificar" só na linha que precisa (falta ou falta justificada) —
                não em toda linha, já que presença e "sem marcação" não têm o que justificar. */}
            {lancar && precisaJustificar && justificando !== aluno.id && (
              <button
                type="button"
                id={`chamada-justificar-${aluno.id}`}
                className="botao botao--secundario cartao-aluno__justificar"
                aria-label={
                  marca?.estado === 'FJ'
                    ? `Justificar: alterar o motivo da falta de ${aluno.nome}`
                    : `Justificar a falta de ${aluno.nome}`
                }
                onClick={(e) => aoJustificar(aluno.id, e.currentTarget)}
              >
                Justificar
              </button>
            )}
            {justificando === aluno.id && renderJustificativa(aluno)}
          </li>
        );
      })}
    </ul>
  );
}

function ConteudoCartao({ aluno, marca }: { aluno: AlunoChamada; marca: Marca | null }) {
  const estado = marca?.estado ?? null;
  // T9: a célula de estado é o elemento assinatura — a letra já diz o estado por extenso no
  // nome acessível (CelulaEstado monta isso); o rótulo em texto ("Presente", "Falta") ao lado
  // do nome saiu daqui por ser redundante.
  return (
    <>
      <span className="cartao-aluno__numero">{aluno.numero}</span>
      <span className="cartao-aluno__texto">
        <span className="cartao-aluno__nome">{aluno.nome}</span>
      </span>
      <span
        className={`celula-estado ${classeDoEstado(estado)}`}
        aria-label={`${aluno.numero}, ${aluno.nome}: ${nomePorExtenso(estado)}${estado ? ` (${estado})` : ''}`}
      >
        <span className="celula-estado__desenho" aria-hidden="true">
          {estado ?? '—'}
        </span>
      </span>
    </>
  );
}

/**
 * Cartão que alterna ao toque. O toque longo abre a justificativa; o clique que vem logo
 * depois do toque longo é ignorado. O nome acessível traz número, nome, estado e letra.
 */
function CartaoInterativo({
  aluno,
  marca,
  aoAlternar,
  aoToqueLongo,
}: {
  aluno: AlunoChamada;
  marca: Marca | null;
  aoAlternar: () => void;
  aoToqueLongo: (origem: HTMLElement | null) => void;
}) {
  const temporizador = useRef<ReturnType<typeof setTimeout> | null>(null);
  const disparou = useRef(false);
  const estado = marca?.estado ?? null;
  const rotulo = `${aluno.numero}, ${aluno.nome}: ${nomePorExtenso(estado)}${estado ? ` (${estado})` : ''}`;

  function cancelar() {
    if (temporizador.current !== null) clearTimeout(temporizador.current);
    temporizador.current = null;
  }

  function aoPressionar(evento: PointerEvent<HTMLButtonElement>) {
    if (evento.button !== 0) return;
    disparou.current = false;
    cancelar();
    const origem = evento.currentTarget;
    temporizador.current = setTimeout(() => {
      temporizador.current = null;
      disparou.current = true;
      aoToqueLongo(origem);
    }, TOQUE_LONGO_MS);
  }

  return (
    <button
      type="button"
      data-cartao=""
      className="cartao-aluno__principal cartao-aluno__alternar"
      aria-label={rotulo}
      aria-describedby="chamada-instrucoes"
      onPointerDown={aoPressionar}
      onPointerUp={cancelar}
      onPointerLeave={cancelar}
      onPointerCancel={cancelar}
      onContextMenu={(e) => e.preventDefault()}
      onClick={() => {
        if (disparou.current) {
          disparou.current = false;
          return;
        }
        aoAlternar();
      }}
    >
      <ConteudoCartao aluno={aluno} marca={marca} />
    </button>
  );
}

/** Motivo obrigatório da falta justificada (1 a 300 caracteres). */
function FormJustificativa({
  aluno,
  atual,
  aoCancelar,
  aoSalvar,
}: {
  aluno: AlunoChamada;
  atual: Marca | null;
  aoCancelar: () => void;
  aoSalvar: (motivo: string) => void;
}) {
  const [motivo, setMotivo] = useState(atual?.estado === 'FJ' ? (atual.justificativa ?? '') : '');
  const [erro, setErro] = useState<string | null>(null);
  const id = `chamada-motivo-${aluno.id}`;
  const idTitulo = `${id}-titulo`;

  useEffect(() => {
    document.getElementById(id)?.focus();
  }, [id]);

  function enviar(evento: FormEvent) {
    evento.preventDefault();
    const limpo = motivo.trim();
    if (limpo === '') {
      setErro('Informe o motivo da falta.');
      document.getElementById(id)?.focus();
      return;
    }
    if (limpo.length > JUSTIFICATIVA_MAXIMA) {
      setErro(`Use até ${JUSTIFICATIVA_MAXIMA} caracteres.`);
      document.getElementById(id)?.focus();
      return;
    }
    aoSalvar(limpo);
  }

  return (
    <form
      className="formulario cartao-aluno__justificativa"
      onSubmit={enviar}
      noValidate
      aria-labelledby={idTitulo}
      onKeyDown={(e) => {
        if (e.key === 'Escape') {
          e.stopPropagation();
          aoCancelar();
        }
      }}
    >
      <h3 id={idTitulo}>Falta justificada de {aluno.nome}</h3>
      <CampoTextoLongo
        id={id}
        rotulo="Motivo (obrigatório)"
        valor={motivo}
        aoMudar={setMotivo}
        maxLength={JUSTIFICATIVA_MAXIMA}
        erro={erro ?? undefined}
        ajuda={AJUDA_JUSTIFICATIVA}
        linhas={2}
      />
      <div className="acoes">
        <button type="submit" className="botao botao--primario">
          Salvar justificativa
        </button>
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}

/** Rodapé fixo com as contagens devolvidas pelo servidor (nunca calculadas na tela). */
function Rodape({
  aula,
  total,
  atualizando,
  fixo,
}: {
  aula: AulaChamada;
  total: number;
  atualizando: boolean;
  fixo: boolean;
}) {
  const { totais } = aula;
  return (
    <div
      className={fixo ? 'chamada__rodape' : 'chamada__rodape chamada__rodape--solto'}
      aria-label="Totais da chamada"
      role="group"
    >
      {atualizando && <p className="texto-secundario texto-pequeno">Atualizando os totais…</p>}
      <dl className="chamada__totais">
        <div>
          <dt>Presentes</dt>
          <dd>{totais.presentes}</dd>
        </div>
        <div>
          <dt>Faltas</dt>
          <dd>{totais.faltas}</dd>
        </div>
        <div>
          <dt>Justificadas</dt>
          <dd>{totais.justificadas}</dd>
        </div>
        <div>
          <dt>Sem marcação</dt>
          <dd>{totais.semMarcacao}</dd>
        </div>
        <div>
          <dt>Total</dt>
          <dd>{total}</dd>
        </div>
      </dl>
    </div>
  );
}
