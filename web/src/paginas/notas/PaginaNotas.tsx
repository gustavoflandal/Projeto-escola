import { Link, useLocation } from 'react-router-dom';
import { ErroApi } from '../../api/cliente';
import { mensagemDoErro } from '../../api/erros';
import { obterGradeNotas } from '../../api/notas';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import { useContextoSelecao } from '../../componentes/contexto/useContextoSelecao';
import { usePeriodoDoContexto } from '../../componentes/contexto/usePeriodoDoContexto';
import { useQuantidadePeriodos } from '../../componentes/contexto/useQuantidadePeriodos';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { useSessao } from '../../sessao/useSessao';
import { idDoObjeto } from '../../util/identidade';
import { nomePeriodo, ordinalPeriodo } from '../../util/periodo';
import { GradeNotas } from './GradeNotas';
import { PainelFechamentoNotas } from './PainelFechamentoNotas';
import { T_NOTAS as T } from './textos';
import './Notas.css';

/** /notas (M9a, 10.3): grade de notas aluno × instrumento, memória de cálculo e fechamento. */
export function PaginaNotas() {
  const { turmas } = useSessao();
  const { selecao } = useContextoSelecao();
  const { search } = useLocation();
  const totalPeriodos = useQuantidadePeriodos();
  const turma = turmas.find((t) => t.id === selecao.turma);
  const turmaId = selecao.turma ?? '';
  const disciplinaId = selecao.disciplina ?? '';
  const disciplinaNome = turma?.disciplinas.find((d) => d.id === disciplinaId)?.nome ?? '';
  const { periodo, carregando: carregandoPeriodo } = usePeriodoDoContexto(
    turma?.anoLetivo ?? null,
    selecao.periodo,
  );
  const periodoId = periodo?.id ?? '';
  const nomeDoPeriodo = selecao.periodo ? ordinalPeriodo(selecao.periodo, totalPeriodos) : '';

  const recurso = useRecurso(
    turmaId && disciplinaId && periodoId ? `notas:${turmaId}:${disciplinaId}:${periodoId}` : null,
    () => obterGradeNotas(turmaId, disciplinaId, periodoId),
  );
  const dados = recurso.dados;

  return (
    <main className="conteudo">
      <div className="pagina-cabecalho">
        <h1 id="notas-titulo" tabIndex={-1}>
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
      ) : carregandoPeriodo ? (
        <EstadoTela estado="carregando">{T.carregando}</EstadoTela>
      ) : !periodo ? (
        <EstadoTela estado="erro" titulo={T.periodoNaoEncontrado}>
          {T.periodoNaoEncontradoTexto}
        </EstadoTela>
      ) : recurso.erro ? (
        recurso.erro instanceof ErroApi && recurso.erro.codigo === 'MODALIDADE_INCOMPATIVEL' ? (
          <EstadoTela
            estado="vazio"
            titulo={T.porObjetivosTitulo}
            acao={
              <Link className="botao botao--secundario" to={{ pathname: '/avaliacao', search }}>
                {T.irParaObjetivos}
              </Link>
            }
          >
            {T.porObjetivosTexto}
          </EstadoTela>
        ) : (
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
        )
      ) : recurso.carregando && !dados ? (
        <EstadoTela estado="carregando">{T.carregando}</EstadoTela>
      ) : !dados ? null : (
        <>
          <div className="acoes">
            <Link className="botao botao--secundario" to={{ pathname: '/instrumentos', search }}>
              {T.linkInstrumentos}
            </Link>
            <Link className="botao botao--secundario" to={{ pathname: `/turmas/${turmaId}/modalidade`, search }}>
              {T.linkModalidade}
            </Link>
          </div>
          {dados.composicao.modalidade === 'mista' && (
            <p className="aviso aviso--info" role="status">
              {T.modalidadeMista}
            </p>
          )}
          {dados.alunos.filter((a) => a.ativo).length === 0 ? (
            <EstadoTela estado="vazio" titulo={T.semAlunosTitulo}>
              {T.semAlunosTexto}
            </EstadoTela>
          ) : dados.instrumentos.length === 0 ? (
            <EstadoTela
              estado="vazio"
              titulo={T.semInstrumentosTitulo}
              acao={
                <Link className="botao botao--secundario" to={{ pathname: '/instrumentos', search }}>
                  {T.irParaInstrumentos}
                </Link>
              }
            >
              {T.semInstrumentosTexto}
            </EstadoTela>
          ) : (
            <GradeNotas
              key={idDoObjeto(dados)}
              dados={dados}
              turmaId={turmaId}
              periodoId={periodoId}
              disciplinaId={disciplinaId}
            />
          )}
          <PainelFechamentoNotas
            turmaId={turmaId}
            periodoId={periodoId}
            disciplinaId={disciplinaId}
            aoAlterar={recurso.recarregar}
          />
        </>
      )}
    </main>
  );
}
