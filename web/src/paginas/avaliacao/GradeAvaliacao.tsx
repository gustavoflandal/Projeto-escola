import {
  useCallback,
  useEffect,
  useRef,
  useState,
  useSyncExternalStore,
  type KeyboardEvent,
} from 'react';
import { gravarAvaliacoes } from '../../api/avaliacoes';
import type {
  AlunoGrade,
  EstadoAvaliacao,
  GradeAvaliacaoM3,
  NotaAluno,
  ObjetivoTurma,
  PerfilResumo,
  TaxaObjetivo,
} from '../../api/tipos';
import { CelulaEstado, proximoEstadoAvaliacao } from '../../componentes/grade/CelulaEstado';
import { NOME_ESTADO } from '../../componentes/grade/estados';
import { valorExibido } from '../../componentes/nota/formatoDeNota';
import '../../componentes/nota/Nota.css';
import { formatarMomento, formatarNota } from '../../util/formato';
import { ordinalPeriodo } from '../../util/periodo';
import { FilaAvaliacao, chaveDe, type InstantaneoFilaAvaliacao } from './filaAvaliacao';
import { T_AVALIACAO_M9 as TM } from './textosM9';
import './Avaliacao.css';

interface MenuMassa {
  tipo: 'linha' | 'coluna';
  index: number;
  x: number;
  y: number;
}

interface Props {
  dados: GradeAvaliacaoM3;
  turmaId: string;
  periodoId: string;
  disciplinaId: string;
}

/** Grade objetivo × aluno (H-307 a H-311). Objetivos nas linhas, alunos nas colunas. */
export function GradeAvaliacao({ dados, turmaId, periodoId, disciplinaId }: Props) {
  const fechado = dados.fechamento?.situacao === 'fechado';
  // M9a (9.5): num período por notas a grade de objetivos fica em leitura (o PUT recusaria).
  const leitura = fechado || dados.modalidade === 'notas';
  // Na mista e em notas, a nota do servidor é a do período (composta), não a dos objetivos.
  const mista = dados.modalidade === 'mista';
  const compostaPorNotas = dados.modalidade === 'notas' || mista;

  const [fila] = useState(
    () =>
      new FilaAvaliacao(
        dados.avaliacoes,
        dados.notasPorAluno,
        dados.taxaPorObjetivo,
        (alteracoes) => gravarAvaliacoes(turmaId, disciplinaId, periodoId, alteracoes),
      ),
  );
  const estado = useSyncExternalStore(fila.assinar, fila.instantaneo);

  const [focoLinha, setFocoLinha] = useState(0);
  const [focoColuna, setFocoColuna] = useState(0);
  const [menuMassa, setMenuMassa] = useState<MenuMassa | null>(null);

  const refTabela = useRef<HTMLTableElement>(null);

  // Ao sair, envia o que estiver pendente.
  useEffect(() => () => fila.encerrar(), [fila]);

  // Fecha o menu de massa ao clicar fora.
  useEffect(() => {
    if (!menuMassa) return undefined;
    const ao = (e: MouseEvent) => {
      const alvo = e.target as Element;
      if (!alvo.closest('.grade-avaliacao__menu-massa')) setMenuMassa(null);
    };
    document.addEventListener('mousedown', ao);
    return () => document.removeEventListener('mousedown', ao);
  }, [menuMassa]);

  const objetivosAtivos = dados.objetivos.filter((o) => o.ativo);
  const alunosAtivos = dados.alunos.filter((a) => a.ativo);

  function obterEstado(objId: string, alunoId: string): EstadoAvaliacao {
    return estado.avaliacoes.get(chaveDe(objId, alunoId)) ?? 'NAV';
  }

  function alternar(obj: ObjetivoTurma, aluno: AlunoGrade) {
    if (leitura) return;
    const atual = obterEstado(obj.id, aluno.id);
    const novo = proximoEstadoAvaliacao(atual);
    fila.marcar(
      [{ objetivoTurmaId: obj.id, alunoId: aluno.id, estado: novo }],
      `${aluno.nome} · ${obj.descricao} — ${NOME_ESTADO[novo]}`,
    );
  }

  function marcarLinha(linhaIdx: number, estadoAlvo: EstadoAvaliacao) {
    const obj = objetivosAtivos[linhaIdx];
    if (!obj) return;
    const alteracoes = alunosAtivos.map((a) => ({
      objetivoTurmaId: obj.id,
      alunoId: a.id,
      estado: estadoAlvo,
    }));
    fila.marcar(
      alteracoes,
      `Linha: ${obj.descricao} — ${NOME_ESTADO[estadoAlvo]} para todos`,
      { imediato: true },
    );
    setMenuMassa(null);
  }

  function marcarColuna(colunaIdx: number, estadoAlvo: EstadoAvaliacao) {
    const aluno = alunosAtivos[colunaIdx];
    if (!aluno) return;
    const alteracoes = objetivosAtivos.map((o) => ({
      objetivoTurmaId: o.id,
      alunoId: aluno.id,
      estado: estadoAlvo,
    }));
    fila.marcar(
      alteracoes,
      `Coluna: ${aluno.nome} — ${NOME_ESTADO[estadoAlvo]} para todos`,
      { imediato: true },
    );
    setMenuMassa(null);
  }

  function moverFoco(linhaIdx: number, colunaIdx: number) {
    const lin = Math.max(0, Math.min(objetivosAtivos.length - 1, linhaIdx));
    const col = Math.max(0, Math.min(alunosAtivos.length - 1, colunaIdx));
    setFocoLinha(lin);
    setFocoColuna(col);
    const td = refTabela.current?.querySelector<HTMLElement>(
      `[data-linha="${lin}"][data-coluna="${col}"]`,
    );
    const btn = td?.querySelector<HTMLElement>('button') ?? td;
    btn?.focus();
  }

  const aoTeclarCelula = useCallback(
    (e: KeyboardEvent<HTMLElement>, lin: number, col: number) => {
      switch (e.key) {
        case 'ArrowRight':
          e.preventDefault();
          moverFoco(lin, col + 1);
          break;
        case 'ArrowLeft':
          e.preventDefault();
          moverFoco(lin, col - 1);
          break;
        case 'ArrowDown':
          e.preventDefault();
          moverFoco(lin + 1, col);
          break;
        case 'ArrowUp':
          e.preventDefault();
          moverFoco(lin - 1, col);
          break;
        // Espaço é tratado pelo botão (CelulaEstado), Tab pelo navegador.
      }
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [objetivosAtivos.length, alunosAtivos.length],
  );

  return (
    <div className="grade-avaliacao">
      {fechado && (
        <p className="aviso-encerrado" role="status">
          Fechado em {formatarMomento(dados.fechamento?.fechadoEm ?? null)} por{' '}
          {dados.fechamento?.fechadoPor?.nome ?? 'usuário desconhecido'}. Grade em leitura.
        </p>
      )}

      <div className="grade-avaliacao__barra">
        <IndicadorEnvio estado={estado} />
        {estado.desfazer && !leitura && (
          <button
            type="button"
            className="botao botao--secundario"
            onClick={() => fila.desfazer()}
          >
            Desfazer: {estado.desfazer}
          </button>
        )}
      </div>

      {estado.aviso && (
        <p className="aviso aviso--atencao" role="status">
          {estado.aviso}
        </p>
      )}

      {mista && (
        <p className="texto-secundario" role="note">
          {TM.periodoMista}
        </p>
      )}

      <div className="grade-avaliacao__wrapper" role="region" aria-label="Grade de avaliação">
        <table
          ref={refTabela}
          className="grade-avaliacao__tabela"
          role="grid"
          aria-label={`Grade de avaliação — ${dados.disciplina.nome}, ${ordinalPeriodo(dados.periodo.numero, dados.perfil.quantidadePeriodos)}`}
        >
          <thead>
            <tr>
              <th scope="col" className="grade-avaliacao__canto" aria-label="Objetivos e alunos">
                Obj. / Aluno
              </th>
              {alunosAtivos.map((aluno, colunaIdx) => (
                <th
                  key={aluno.id}
                  scope="col"
                  className="grade-avaliacao__cabecalho-aluno grade-avaliacao__th-aluno"
                  data-tooltip={aluno.nome}
                >
                  {leitura ? (
                    <div className="grade-avaliacao__botao-aluno" style={{ cursor: 'default' }}>
                      <span className="grade-avaliacao__num-aluno">{aluno.numero}</span>
                      <span className="grade-avaliacao__nome-aluno">{abreviarNome(aluno.nome)}</span>
                    </div>
                  ) : (
                    <button
                      type="button"
                      className="grade-avaliacao__botao-aluno"
                      aria-label={`Marcar coluna de ${aluno.nome}`}
                      onClick={(e) => {
                        const rect = (e.currentTarget as HTMLElement)
                          .closest('th')
                          ?.getBoundingClientRect();
                        setMenuMassa({
                          tipo: 'coluna',
                          index: colunaIdx,
                          x: rect?.left ?? e.clientX,
                          y: (rect?.bottom ?? e.clientY) + window.scrollY,
                        });
                      }}
                    >
                      <span className="grade-avaliacao__num-aluno">{aluno.numero}</span>
                      <span className="grade-avaliacao__nome-aluno">{abreviarNome(aluno.nome)}</span>
                    </button>
                  )}
                  {menuMassa?.tipo === 'coluna' && menuMassa.index === colunaIdx && (
                    <MenuMassaPopup
                      rotulo={`Aluno: ${aluno.nome}`}
                      aoEscolher={(e) => marcarColuna(colunaIdx, e)}
                      aoFechar={() => setMenuMassa(null)}
                    />
                  )}
                </th>
              ))}
              <th scope="col" className="grade-avaliacao__col-taxa">
                Êxito
              </th>
            </tr>
          </thead>
          <tbody>
            {objetivosAtivos.map((obj, linhaIdx) => (
              <tr key={obj.id}>
                <th
                  scope="row"
                  className="grade-avaliacao__cabecalho-objetivo"
                  style={{ position: 'relative' }}
                >
                  {leitura ? (
                    <div className="grade-avaliacao__botao-objetivo" style={{ cursor: 'default' }}>
                      {obj.referencia && (
                        <span className="grade-avaliacao__ref-obj">{obj.referencia}</span>
                      )}
                      <span className="grade-avaliacao__desc-obj" title={obj.descricao}>
                        {obj.descricao}
                      </span>
                    </div>
                  ) : (
                    <button
                      type="button"
                      className="grade-avaliacao__botao-objetivo"
                      aria-label={`Marcar linha: ${obj.descricao}`}
                      onClick={(e) => {
                        e.stopPropagation();
                        setMenuMassa({
                          tipo: 'linha',
                          index: linhaIdx,
                          x: 0,
                          y: 0,
                        });
                      }}
                    >
                      {obj.referencia && (
                        <span className="grade-avaliacao__ref-obj">{obj.referencia}</span>
                      )}
                      <span className="grade-avaliacao__desc-obj" title={obj.descricao}>
                        {obj.descricao}
                      </span>
                    </button>
                  )}
                  {menuMassa?.tipo === 'linha' && menuMassa.index === linhaIdx && (
                    <MenuMassaPopup
                      rotulo={obj.descricao}
                      aoEscolher={(e) => marcarLinha(linhaIdx, e)}
                      aoFechar={() => setMenuMassa(null)}
                    />
                  )}
                </th>

                {alunosAtivos.map((aluno, colunaIdx) => {
                  const estadoAtual = obterEstado(obj.id, aluno.id);
                  const chave = chaveDe(obj.id, aluno.id);
                  const pendente = estado.pendentes.has(chave);
                  const eFoco = focoLinha === linhaIdx && focoColuna === colunaIdx;
                  return (
                    <td
                      key={aluno.id}
                      className={`grade-avaliacao__celula${pendente ? ' grade-avaliacao__celula--pendente' : ''}`}
                      data-linha={String(linhaIdx)}
                      data-coluna={String(colunaIdx)}
                      onKeyDown={(e) => aoTeclarCelula(e, linhaIdx, colunaIdx)}
                    >
                      <CelulaEstado
                        estado={estadoAtual}
                        rotulo={`${aluno.nome}, objetivo ${obj.ordem}`}
                        aoAlternar={leitura ? undefined : () => alternar(obj, aluno)}
                        tabIndex={eFoco ? 0 : -1}
                      />
                    </td>
                  );
                })}

                <td
                  className={`grade-avaliacao__celula-taxa${taxaVazia(obj.id, estado.taxaPorObjetivo) ? ' grade-avaliacao__celula-taxa--vazia' : ''}`}
                >
                  {formatarTaxa(obj.id, estado.taxaPorObjetivo)}
                </td>
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr>
              <th scope="row" className={fechado ? 'grade-avaliacao__nota--congelada' : ''}>
                {compostaPorNotas ? TM.notaDoPeriodo : fechado ? 'Nota final' : 'Nota'}
              </th>
              {alunosAtivos.map((aluno) => (
                <td
                  key={aluno.id}
                  className={fechado ? 'grade-avaliacao__nota--congelada' : ''}
                >
                  <NotaCell
                    nota={estado.notasPorAluno.find((n) => n.alunoId === aluno.id)}
                    perfil={dados.perfil}
                    mostrarCobertura={!compostaPorNotas}
                  />
                </td>
              ))}
              <td />
            </tr>
            {mista && (
              <tr>
                <th scope="row">{TM.parcelaObjetivos}</th>
                {alunosAtivos.map((aluno) => {
                  const n = estado.notasPorAluno.find((x) => x.alunoId === aluno.id);
                  return (
                    <td key={aluno.id}>
                      {n?.parcelaObjetivos === undefined ? (
                        <span className="grade-avaliacao__nota-nula" aria-label="Nota indisponível">
                          —
                        </span>
                      ) : (
                        <>
                          <span className="grade-avaliacao__nota-valor" aria-label={TM.parcelaObjetivosAria}>
                            {formatarNota(n.parcelaObjetivos, dados.perfil.escala.casasDecimais)}
                          </span>
                          <br />
                          <span className="grade-avaliacao__nota-cobertura">
                            {n.atingidos}/{n.avaliados}
                          </span>
                        </>
                      )}
                    </td>
                  );
                })}
                <td />
              </tr>
            )}
          </tfoot>
        </table>
      </div>
    </div>
  );
}

// ---------- Componentes auxiliares ----------

function IndicadorEnvio({ estado }: { estado: InstantaneoFilaAvaliacao }) {
  const { status, erro } = estado;
  const rotulo =
    status === 'aguardando' || status === 'salvando'
      ? 'Salvando…'
      : status === 'salvo'
        ? 'Salvo'
        : status === 'nao-salvo'
          ? `Não salvo — ${erro ?? 'verifique a conexão'}`
          : status === 'erro'
            ? `Erro: ${erro ?? 'não foi possível salvar'}`
            : '';

  if (!rotulo) return null;

  return (
    <p
      className={`grade-avaliacao__envio grade-avaliacao__envio--${status}`}
      role="status"
      aria-live="polite"
    >
      {rotulo}
    </p>
  );
}

interface MenuMassaPopupProps {
  rotulo: string;
  aoEscolher: (estado: EstadoAvaliacao) => void;
  aoFechar: () => void;
}

function MenuMassaPopup({ rotulo, aoEscolher, aoFechar }: MenuMassaPopupProps) {
  return (
    <div
      className="grade-avaliacao__menu-massa"
      role="menu"
      aria-label={`Marcar: ${rotulo}`}
      onKeyDown={(e) => {
        if (e.key === 'Escape') aoFechar();
      }}
    >
      {(['A', 'NA', 'NAV'] as EstadoAvaliacao[]).map((e) => (
        <button
          key={e}
          type="button"
          role="menuitem"
          onClick={() => aoEscolher(e)}
        >
          {NOME_ESTADO[e]} ({e})
        </button>
      ))}
    </div>
  );
}

/** Nota ao vivo do aluno: o número, o conceito ou os dois, como o perfil manda (M8, 11.3). */
function NotaCell({
  nota,
  perfil,
  mostrarCobertura,
}: {
  nota: NotaAluno | undefined;
  perfil: PerfilResumo;
  mostrarCobertura: boolean;
}) {
  if (!nota || nota.nota === null) {
    return (
      <span className="grade-avaliacao__nota-nula" aria-label="Nota indisponível">
        —
      </span>
    );
  }
  const v = valorExibido(nota.nota, nota.conceito, perfil.expressao, perfil.escala.casasDecimais);
  return (
    <>
      <span className="grade-avaliacao__nota-valor">{v.principal}</span>
      {v.secundario !== '' && <span className="nota__conceito">{v.secundario}</span>}
      {mostrarCobertura && (
        <>
          <br />
          <span className="grade-avaliacao__nota-cobertura">
            {nota.atingidos}/{nota.avaliados}
          </span>
        </>
      )}
    </>
  );
}

function formatarTaxa(objId: string, taxas: TaxaObjetivo[]): string {
  const taxa = taxas.find((t) => t.objetivoTurmaId === objId);
  if (!taxa || taxa.avaliados === 0) return '—';
  return `${Math.round((taxa.atingidos / taxa.avaliados) * 100)}%`;
}

function taxaVazia(objId: string, taxas: TaxaObjetivo[]): boolean {
  const taxa = taxas.find((t) => t.objetivoTurmaId === objId);
  return !taxa || taxa.avaliados === 0;
}

/** Abrevia o nome para caber no cabeçalho vertical: "Nome Sobrenome" → "N. Sobrenome". */
function abreviarNome(nome: string): string {
  const partes = nome.trim().split(/\s+/);
  if (partes.length <= 1) return nome;
  return partes
    .map((p, i) => (i === 0 && p.length > 4 ? `${p[0]}.` : p))
    .join(' ');
}
