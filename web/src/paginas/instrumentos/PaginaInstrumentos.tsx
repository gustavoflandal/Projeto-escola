import { useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { mensagemDoErro } from '../../api/erros';
import {
  editarInstrumento,
  listarInstrumentos,
  type Instrumento,
  type ListaInstrumentos,
} from '../../api/notas';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import { useContextoSelecao } from '../../componentes/contexto/useContextoSelecao';
import { usePeriodoDoContexto } from '../../componentes/contexto/usePeriodoDoContexto';
import { useQuantidadePeriodos } from '../../componentes/contexto/useQuantidadePeriodos';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CaixaMarcacao } from '../../componentes/formulario/Campo';
import { useSessao } from '../../sessao/useSessao';
import { formatarData, formatarMomento, formatarNota, hojeIso } from '../../util/formato';
import { nomePeriodo, ordinalPeriodo } from '../../util/periodo';
import { CopiarInstrumentos } from './CopiarInstrumentos';
import { FormularioInstrumento } from './FormularioInstrumento';
import { ROTULO_POLITICA, ROTULO_TIPO, T_INSTRUMENTOS as T } from './textos';
import './Instrumentos.css';

type Dialogo = { tipo: 'novo' } | { tipo: 'editar'; instrumento: Instrumento } | { tipo: 'copiar' };

/** /instrumentos (M9a, 10.2): provas e trabalhos de uma disciplina e período avaliados por notas. */
export function PaginaInstrumentos() {
  const { turmas, usuario } = useSessao();
  const { selecao } = useContextoSelecao();
  const { search } = useLocation();
  const totalPeriodos = useQuantidadePeriodos();
  const turma = turmas.find((t) => t.id === selecao.turma);
  const turmaId = selecao.turma ?? '';
  const disciplinaId = selecao.disciplina ?? '';
  const disciplinaNome = turma?.disciplinas.find((d) => d.id === disciplinaId)?.nome ?? '';
  const { periodo, periodosDoAno, carregando: carregandoPeriodo } = usePeriodoDoContexto(
    turma?.anoLetivo ?? null,
    selecao.periodo,
  );
  const periodoId = periodo?.id ?? '';
  const [incluirInativos, setIncluirInativos] = useState(false);
  const [dialogo, setDialogo] = useState<Dialogo | null>(null);
  const [aviso, setAviso] = useState('');
  const [erroAcao, setErroAcao] = useState<string | null>(null);
  const foco = useDevolverFoco('instrumentos-titulo');

  const recurso = useRecurso(
    turmaId && disciplinaId && periodoId
      ? `instrumentos:${turmaId}:${disciplinaId}:${periodoId}:${incluirInativos}`
      : null,
    () => listarInstrumentos(turmaId, disciplinaId, periodoId, incluirInativos),
    { manterAnterior: true },
  );
  const dados = recurso.dados;
  const nomeDoPeriodo = selecao.periodo ? ordinalPeriodo(selecao.periodo, totalPeriodos) : '';
  // O professor lança na própria disciplina; a administração, como nos objetivos; a coordenação só vê.
  const podeEditar = usuario?.perfil !== 'coordenacao' && usuario?.perfil !== 'instrutor';

  function abrir(d: Dialogo, botao: HTMLElement) {
    foco.lembrar(botao);
    setAviso('');
    setErroAcao(null);
    setDialogo(d);
  }
  function fechar() {
    foco.fechar(() => setDialogo(null));
  }

  async function alternarAtivo(i: Instrumento) {
    setErroAcao(null);
    try {
      await editarInstrumento(i.id, { ativo: !i.ativo });
      setAviso(i.ativo ? T.desativado : T.reativado);
      recurso.recarregar();
    } catch (causa) {
      setErroAcao(mensagemDoErro(causa));
    }
  }

  return (
    <main className="conteudo">
      <div className="pagina-cabecalho">
        <h1 id="instrumentos-titulo" tabIndex={-1}>
          {turma && disciplinaNome && nomeDoPeriodo
            ? T.tituloDe(turma.nome, disciplinaNome, nomeDoPeriodo)
            : T.titulo}
        </h1>
      </div>

      {!turma ? (
        <AvisoSemTurma semTurmas={turmas.length === 0} />
      ) : !disciplinaId ? (
        <p className="aviso aviso--info" role="status">
          {T.selecioneDisciplina}
        </p>
      ) : !selecao.periodo ? (
        <p className="aviso aviso--info" role="status">
          {T.selecionePeriodo(nomePeriodo(totalPeriodos))}
        </p>
      ) : carregandoPeriodo || (periodo !== null && recurso.carregando && !dados) ? (
        <EstadoTela estado="carregando">{T.carregando}</EstadoTela>
      ) : !periodo ? (
        <EstadoTela estado="erro" titulo={T.erroTitulo}>
          {T.erro404}
        </EstadoTela>
      ) : recurso.erro ? (
        <EstadoTela
          estado="erro"
          titulo={T.erroTitulo}
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              {T.tentarDeNovo}
            </button>
          }
        >
          {mensagemDoErro(recurso.erro, T.erro404)}
        </EstadoTela>
      ) : !dados ? (
        <EstadoTela estado="carregando">{T.carregando}</EstadoTela>
      ) : (
        <>
          <Barra
            dados={dados}
            podeEditar={podeEditar}
            incluirInativos={incluirInativos}
            aoAlternarInativos={setIncluirInativos}
            aoNovo={(b) => abrir({ tipo: 'novo' }, b)}
            aoCopiar={(b) => abrir({ tipo: 'copiar' }, b)}
            search={search}
            turmaId={turmaId}
          />
          {aviso && (
            <p className="aviso aviso--sucesso" role="status">
              {aviso}
            </p>
          )}
          {erroAcao && (
            <p className="aviso aviso--erro" role="alert">
              {erroAcao}
            </p>
          )}
          <Corpo
            dados={dados}
            podeEditar={podeEditar}
            aoEditar={(i, b) => abrir({ tipo: 'editar', instrumento: i }, b)}
            aoAlternarAtivo={(i) => void alternarAtivo(i)}
          />
        </>
      )}

      {dialogo && dialogo.tipo !== 'copiar' && periodo && (
        <FormularioInstrumento
          contexto={{
            turmaId,
            disciplinaId,
            periodoId,
            inicio: periodo.inicio,
            fim: periodo.fim,
            // O máximo da escala do perfil, como o servidor mandou (não do último instrumento).
            maximoSugerido: dados ? String(dados.perfil.escala.maxima) : '',
            referenciaSugerida: `P${(dados?.instrumentos.length ?? 0) + 1}`,
            dataSugerida:
              hojeIso() < periodo.inicio
                ? periodo.inicio
                : hojeIso() > periodo.fim
                  ? periodo.fim
                  : hojeIso(),
          }}
          instrumento={dialogo.tipo === 'editar' ? dialogo.instrumento : null}
          aoSalvar={(mediasAfetadas) => {
            fechar();
            setAviso(mediasAfetadas ? T.mediasRecalculadas : T.salvo);
            recurso.recarregar();
          }}
          aoCancelar={fechar}
        />
      )}
      {dialogo?.tipo === 'copiar' && (
        <CopiarInstrumentos
          turmaId={turmaId}
          disciplinaId={disciplinaId}
          periodoId={periodoId}
          periodosDoAno={periodosDoAno}
          aoCopiar={(n) => {
            fechar();
            setAviso(T.copiados(n));
            recurso.recarregar();
          }}
          aoCancelar={fechar}
        />
      )}
    </main>
  );
}

function Barra({
  dados,
  podeEditar,
  incluirInativos,
  aoAlternarInativos,
  aoNovo,
  aoCopiar,
  search,
  turmaId,
}: {
  dados: ListaInstrumentos;
  podeEditar: boolean;
  incluirInativos: boolean;
  aoAlternarInativos: (v: boolean) => void;
  aoNovo: (botao: HTMLElement) => void;
  aoCopiar: (botao: HTMLElement) => void;
  search: string;
  turmaId: string;
}) {
  const aberto = !dados.fechado && dados.modalidade !== 'objetivos';
  return (
    <>
      {dados.fechado && dados.fechamento && (
        <p className="aviso-encerrado" role="status">
          {T.periodoFechado(formatarMomento(dados.fechamento.fechadoEm))}
        </p>
      )}
      {dados.modalidade === 'objetivos' && (
        <p className="aviso aviso--info" role="status">
          {T.periodoPorObjetivos}
        </p>
      )}
      <div className="acoes instrumentos__barra">
        {podeEditar && aberto && (
          <>
            <button
              type="button"
              id="instrumentos-novo"
              className="botao botao--primario"
              onClick={(e) => aoNovo(e.currentTarget)}
            >
              {T.novo}
            </button>
            <button
              type="button"
              id="instrumentos-copiar"
              className="botao botao--secundario"
              onClick={(e) => aoCopiar(e.currentTarget)}
            >
              {T.copiar}
            </button>
          </>
        )}
        <Link className="botao botao--secundario" to={{ pathname: `/turmas/${turmaId}/modalidade`, search }}>
          {T.linkModalidade}
        </Link>
        <Link className="botao botao--secundario" to={{ pathname: '/notas', search }}>
          {T.linkNotas}
        </Link>
      </div>
      <CaixaMarcacao
        id="instrumentos-inativos"
        rotulo={T.mostrarDesativados}
        marcado={incluirInativos}
        aoMudar={aoAlternarInativos}
      />
    </>
  );
}

function Corpo({
  dados,
  podeEditar,
  aoEditar,
  aoAlternarAtivo,
}: {
  dados: ListaInstrumentos;
  podeEditar: boolean;
  aoEditar: (i: Instrumento, botao: HTMLElement) => void;
  aoAlternarAtivo: (i: Instrumento) => void;
}) {
  if (dados.instrumentos.length === 0) {
    return (
      <EstadoTela estado="vazio" titulo={T.vazioTitulo}>
        {T.vazioTexto}
      </EstadoTela>
    );
  }
  const editavel = podeEditar && !dados.fechado && dados.modalidade !== 'objetivos';
  return (
    <ul className="instrumentos__lista" aria-label={T.lista}>
      {dados.instrumentos.map((i) => {
        const nome = T.nomeInstrumento(i.referencia, i.descricao);
        return (
          <li key={i.id} className={`cartao instrumentos__item${i.ativo ? '' : ' instrumentos__item--inativo'}`}>
            <div className="instrumentos__cabecalho">
              <p className="instrumentos__nome">
                {i.referencia && <span className="instrumentos__ref">{i.referencia}</span>}
                <span>{i.descricao}</span>
              </p>
              <p className="texto-secundario">
                {ROTULO_TIPO[i.tipo]} · {formatarData(i.data)} ·{' '}
                {T.pesoVale(formatarNota(i.peso, 0), formatarNota(i.valorMaximo, 0))} ·{' '}
                {ROTULO_POLITICA[i.politicaAusencia]}
              </p>
              <p className="texto-secundario">
                {T.totais(i.totais.lancados, i.totais.ausentes, i.totais.pendentes)}
              </p>
              {!i.ativo && <p className="instrumentos__etiqueta">{T.inativo}</p>}
              {i.ativo && !i.aplicado && dados.modalidade !== 'objetivos' && (
                <p className="instrumentos__etiqueta">{T.semNotaNaoEntra}</p>
              )}
              {dados.modalidade === 'objetivos' && <p className="instrumentos__etiqueta">{T.naoEntra}</p>}
            </div>
            {editavel && (
              <div className="acoes">
                <button
                  type="button"
                  id={`editar-${i.id}`}
                  className="botao botao--secundario"
                  aria-label={T.editarAria(nome)}
                  onClick={(e) => aoEditar(i, e.currentTarget)}
                >
                  {T.editar}
                </button>
                <button
                  type="button"
                  className="botao botao--secundario"
                  aria-label={i.ativo ? T.desativarAria(nome) : T.reativarAria(nome)}
                  onClick={() => aoAlternarAtivo(i)}
                >
                  {i.ativo ? T.desativar : T.reativar}
                </button>
              </div>
            )}
          </li>
        );
      })}
    </ul>
  );
}
