import { listarObjetivos } from '../../api/objetivos';
import { mensagemM3 } from '../../api/erros';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import { usePeriodoId } from '../../componentes/contexto/usePeriodoId';
import { useContextoSelecao } from '../../componentes/contexto/useContextoSelecao';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { useSessao } from '../../sessao/useSessao';
import { ListaObjetivos } from './ListaObjetivos';

/** /objetivos (H-301 a H-306): objetivos de aprendizagem da disciplina. */
export function PaginaObjetivos() {
  const { turmas } = useSessao();
  const { selecao } = useContextoSelecao();
  const turma = turmas.find((t) => t.id === selecao.turma);
  const semTurmas = turmas.length === 0;

  const { periodoId, carregando: carregandoPeriodo } = usePeriodoId(
    turma?.anoLetivo ?? null,
    selecao.periodo,
  );

  const turmaId = selecao.turma ?? '';
  const disciplinaId = selecao.disciplina ?? '';
  const contextoCompleto = !!turmaId && !!disciplinaId && !!periodoId;

  const recurso = useRecurso(
    contextoCompleto ? `objetivos:${turmaId}:${periodoId}:${disciplinaId}` : null,
    () => listarObjetivos(turmaId, periodoId ?? '', disciplinaId),
  );

  const disciplinaNome =
    turma?.disciplinas.find((d) => d.id === disciplinaId)?.nome ?? '';

  return (
    <main className="conteudo">
      <div className="pagina-cabecalho">
        <h1 tabIndex={-1}>
          Objetivos{turma ? ` — ${turma.nome}` : ''}
          {disciplinaNome ? ` · ${disciplinaNome}` : ''}
          {selecao.periodo ? ` · ${selecao.periodo}º bimestre` : ''}
        </h1>
      </div>

      {!turma ? (
        <AvisoSemTurma semTurmas={semTurmas} />
      ) : !selecao.disciplina ? (
        <p className="aviso aviso--info" role="status">
          Selecione uma disciplina no contexto acima para ver os objetivos.
        </p>
      ) : !selecao.periodo ? (
        <p className="aviso aviso--info" role="status">
          Selecione um bimestre no contexto acima para ver os objetivos.
        </p>
      ) : carregandoPeriodo ? (
        <EstadoTela estado="carregando">Carregando…</EstadoTela>
      ) : !periodoId ? (
        <EstadoTela estado="erro" titulo="Bimestre não encontrado">
          O {selecao.periodo}º bimestre não existe no ano letivo desta turma.
        </EstadoTela>
      ) : recurso.erro ? (
        <EstadoTela
          estado="erro"
          titulo="Não foi possível carregar os objetivos"
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              Tentar de novo
            </button>
          }
        >
          {mensagemM3(recurso.erro, 'Turma, disciplina ou bimestre fora do seu alcance.')}
        </EstadoTela>
      ) : recurso.carregando || !recurso.dados ? (
        <EstadoTela estado="carregando">Carregando objetivos…</EstadoTela>
      ) : (
        <ListaObjetivos
          key={`${turmaId}:${periodoId}:${disciplinaId}`}
          turmaId={turmaId}
          periodo={selecao.periodo}
          periodoId={periodoId}
          disciplinaId={disciplinaId}
          dados={recurso.dados}
          onRecarregar={recurso.recarregar}
        />
      )}
    </main>
  );
}
