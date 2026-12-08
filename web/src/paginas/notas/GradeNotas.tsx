import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react';
import { gravarNotas, type GradeNotas as DadosGrade, type MediaDoAluno } from '../../api/notas';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { ValorDeNota } from '../../componentes/nota/ValorDeNota';
import '../../componentes/nota/Nota.css';
import { formatarData, formatarMomento, formatarNota } from '../../util/formato';
import { ordinalPeriodo } from '../../util/periodo';
import { ROTULO_TIPO } from '../instrumentos/textos';
import { CelulaNota } from './CelulaNota';
import { FilaNotas, chaveNota, type InstantaneoFilaNotas } from './filaNotas';
import { MemoriaNotas } from './MemoriaNotas';
import { T_NOTAS as T } from './textos';
import './Notas.css';

interface Props {
  dados: DadosGrade;
  turmaId: string;
  periodoId: string;
  disciplinaId: string;
}

/** Grade aluno × instrumento (M9a, 10.3): alunos nas linhas, instrumentos nas colunas. */
export function GradeNotas({ dados, turmaId, periodoId, disciplinaId }: Props) {
  const fechado = dados.fechamento?.situacao === 'fechado';
  const [fila] = useState(
    () =>
      new FilaNotas(dados.lancamentos, dados.mediasPorAluno, dados.mediaPorInstrumento, (alteracoes) =>
        gravarNotas(turmaId, disciplinaId, periodoId, alteracoes),
      ),
  );
  const estado = useSyncExternalStore(fila.assinar, fila.instantaneo);
  const refTabela = useRef<HTMLTableElement>(null);
  const [memoriaDe, setMemoriaDe] = useState<string | null>(null);
  const foco = useDevolverFoco('notas-titulo');

  // Ao sair, envia o que estiver pendente.
  useEffect(() => () => fila.encerrar(), [fila]);

  const alunos = useMemo(() => dados.alunos.filter((a) => a.ativo), [dados.alunos]);
  const casas = dados.perfil.escala.casasDecimais;
  const periodoNome = ordinalPeriodo(dados.periodo.numero, dados.perfil.quantidadePeriodos);

  // Quem tem célula não confirmada: a média dessa linha/coluna mostra "…" (o React não calcula).
  const { alunosPendentes, instrumentosPendentes } = useMemo(() => {
    const a = new Set<string>();
    const i = new Set<string>();
    for (const k of estado.pendentes) {
      const [inst = '', aluno = ''] = k.split(':');
      i.add(inst);
      a.add(aluno);
    }
    return { alunosPendentes: a, instrumentosPendentes: i };
  }, [estado.pendentes]);

  const aoNavegar = useCallback((lin: number, col: number, quebra = false) => {
    const tabela = refTabela.current;
    if (!tabela) return;
    const buscar = (l: number, c: number) =>
      tabela.querySelector<HTMLInputElement>(`input[data-lin="${l}"][data-col="${c}"]`);
    (buscar(lin, col) ?? (quebra ? buscar(0, col + 1) : null))?.focus();
  }, []);

  const mediaAberta = memoriaDe ? estado.mediasPorAluno.get(memoriaDe) : undefined;
  const alunoAberto = memoriaDe ? alunos.find((a) => a.id === memoriaDe) : undefined;

  return (
    <div className="grade-notas">
      {fechado && (
        <p className="aviso-encerrado" role="status">
          {dados.fechamento?.fechadoEm
            ? T.fechadoPor(
                formatarMomento(dados.fechamento.fechadoEm),
                dados.fechamento.fechadoPor?.nome ?? '—',
              )
            : T.fechadoSemDados}
        </p>
      )}

      <div className="grade-notas__barra">
        <IndicadorEnvio fila={fila} estado={estado} />
        {estado.desfazer && !fechado && (
          <button type="button" className="botao botao--secundario" onClick={() => fila.desfazer()}>
            {T.desfazer(estado.desfazer)}
          </button>
        )}
      </div>

      {!fechado && <p className="texto-secundario">{T.dica}</p>}

      <div className="grade-notas__wrapper" role="region" aria-label={T.regiao} tabIndex={0}>
        <table
          ref={refTabela}
          className="grade-notas__tabela"
          aria-label={T.gradeAria(dados.disciplina.nome, periodoNome)}
        >
          <thead>
            <tr>
              <th scope="col" className="grade-notas__canto">
                {T.canto}
              </th>
              {dados.instrumentos.map((inst) => {
                const aplicado = estado.mediaPorInstrumento.get(inst.id)?.aplicado ?? false;
                return (
                  <th key={inst.id} scope="col" className="grade-notas__cab-instrumento">
                    <span className="grade-notas__ref">{inst.referencia || ROTULO_TIPO[inst.tipo]}</span>
                    <span>
                      {ROTULO_TIPO[inst.tipo]} · {formatarData(inst.data)}
                    </span>
                    <span>{T.pesoVale(formatarNota(inst.peso), formatarNota(inst.valorMaximo))}</span>
                    <span>{T.legendaPolitica[inst.politicaAusencia]}</span>
                    {!aplicado && <span className="grade-notas__etiqueta">{T.semNotaNaoEntra}</span>}
                  </th>
                );
              })}
              <th scope="col" className="grade-notas__cab-media">
                {T.mediaColuna}
              </th>
            </tr>
          </thead>
          <tbody>
            {alunos.map((aluno, lin) => (
              <tr key={aluno.id}>
                <th scope="row" className="grade-notas__cab-aluno">
                  <span className="grade-notas__num-aluno">{aluno.numero}</span>
                  <span>{aluno.nome}</span>
                </th>
                {dados.instrumentos.map((inst, col) => {
                  const k = chaveNota(inst.id, aluno.id);
                  return (
                    <td key={inst.id} className="grade-notas__celula">
                      <CelulaNota
                        fila={fila}
                        instrumentoId={inst.id}
                        alunoId={aluno.id}
                        alunoNome={aluno.nome}
                        rotuloInstrumento={inst.referencia || ROTULO_TIPO[inst.tipo]}
                        maximo={inst.valorMaximo}
                        celula={estado.celulas.get(k)}
                        naoConfirmada={estado.pendentes.has(k)}
                        somenteLeitura={fechado}
                        erroServidor={estado.errosCelulas.get(k)}
                        lin={lin}
                        col={col}
                        aoNavegar={aoNavegar}
                      />
                    </td>
                  );
                })}
                <td className={`grade-notas__media${fechado ? ' grade-notas__media--congelada' : ''}`}>
                  <MediaDoAlunoCelula
                    media={estado.mediasPorAluno.get(aluno.id)}
                    calculando={alunosPendentes.has(aluno.id)}
                    perfil={dados.perfil}
                    casas={casas}
                    modalidade={dados.composicao.modalidade}
                    congelada={fechado}
                    aoAbrir={(botao) => {
                      foco.lembrar(botao);
                      setMemoriaDe(aluno.id);
                    }}
                    alunoNome={aluno.nome}
                  />
                </td>
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr>
              <th scope="row" className="grade-notas__cab-aluno">
                {T.linhaMedia}
              </th>
              {dados.instrumentos.map((inst) => {
                const m = estado.mediaPorInstrumento.get(inst.id);
                return (
                  <td key={inst.id} className="grade-notas__rodape">
                    {instrumentosPendentes.has(inst.id) || !m
                      ? T.calculando
                      : T.mediaInstrumento(formatarNota(m.media, casas), m.ausentes, m.pendentes)}
                  </td>
                );
              })}
              <td />
            </tr>
          </tfoot>
        </table>
      </div>

      {memoriaDe && mediaAberta && alunoAberto && (
        <MemoriaNotas
          aluno={alunoAberto}
          media={mediaAberta}
          dados={dados}
          celulas={estado.celulas}
          casas={casas}
          aoFechar={() => foco.fechar(() => setMemoriaDe(null))}
        />
      )}
    </div>
  );
}

function IndicadorEnvio({ fila, estado }: { fila: FilaNotas; estado: InstantaneoFilaNotas }) {
  const { status, erro } = estado;
  if (status === 'nao-salvo') {
    return (
      <p className="grade-notas__envio grade-notas__envio--nao-salvo" role="status" aria-live="polite">
        <button type="button" className="botao botao--secundario" onClick={fila.enviarAgora}>
          {T.naoSalvo}
        </button>
        {erro && <span>{T.naoSalvoDetalhe(erro)}</span>}
      </p>
    );
  }
  if (status === 'erro') {
    return (
      <p className="grade-notas__envio grade-notas__envio--erro" role="alert">
        {T.erroEnvio(erro ?? '')}
      </p>
    );
  }
  const rotulo =
    status === 'aguardando' || status === 'salvando' ? T.salvando : status === 'salvo' ? T.salvo : '';
  return (
    <p
      className={`grade-notas__envio grade-notas__envio--${status}`}
      role="status"
      aria-live="polite"
    >
      {rotulo}
    </p>
  );
}

interface MediaProps {
  media: MediaDoAluno | undefined;
  calculando: boolean;
  perfil: DadosGrade['perfil'];
  casas: number;
  modalidade: DadosGrade['composicao']['modalidade'];
  congelada: boolean;
  aoAbrir: (botao: HTMLElement) => void;
  alunoNome: string;
}

function MediaDoAlunoCelula({
  media,
  calculando,
  perfil,
  casas,
  modalidade,
  congelada,
  aoAbrir,
  alunoNome,
}: MediaProps) {
  if (!media) return <span>{T.calculando}</span>;
  const objetivos = media.parcelaObjetivos;
  const notas = media.parcelaNotas;
  return (
    <div className="grade-notas__media-corpo">
      <button
        type="button"
        className="grade-notas__media-botao"
        aria-label={T.verMemoriaAria(alunoNome)}
        onClick={(e) => aoAbrir(e.currentTarget)}
      >
        {calculando ? (
          <span aria-label={T.calculando}>{T.calculando}</span>
        ) : (
          <ValorDeNota nota={media.nota} conceito={media.conceito} expressao={perfil.expressao} casas={casas} />
        )}
      </button>
      {!calculando && (
        <>
          <span className="grade-notas__media-detalhe">
            {T.instrumentosDe(media.instrumentosAvaliados, media.instrumentosAplicados)}
          </span>
          {modalidade === 'mista' && objetivos && notas && (
            <span className="grade-notas__media-detalhe">
              {T.parcelas(formatarNota(objetivos.nota, casas), formatarNota(notas.nota, casas))}
            </span>
          )}
          {media.composicaoReduzida && (
            <span className="grade-notas__media-detalhe">
              {objetivos && objetivos.nota === null
                ? T.composicaoReduzidaSoNotas
                : T.composicaoReduzidaSoObjetivos}
            </span>
          )}
        </>
      )}
      {congelada && <span className="grade-notas__congelada">{T.congelada}</span>}
    </div>
  );
}
