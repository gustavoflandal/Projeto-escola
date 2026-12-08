import { useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { listarAvaliacoes } from '../../api/avaliacoes';
import { mensagemM3 } from '../../api/erros';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import { usePeriodoId } from '../../componentes/contexto/usePeriodoId';
import { useQuantidadePeriodos } from '../../componentes/contexto/useQuantidadePeriodos';
import { useContextoSelecao } from '../../componentes/contexto/useContextoSelecao';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { useSessao } from '../../sessao/useSessao';
import { nomePeriodo, ordinalPeriodo } from '../../util/periodo';
import { GradeAvaliacao } from './GradeAvaliacao';
import { MapaCalor } from './MapaCalor';
import { CoberturaGrafico } from './CoberturaGrafico';
import { T_AVALIACAO_M9 } from './textosM9';
import './Avaliacao.css';

type AbaAvaliacao = 'grade' | 'mapa-calor' | 'cobertura';

/** /avaliacao (H-307 a H-311): grade de avaliação objetivo × aluno. */
export function PaginaAvaliacao() {
  const { turmas } = useSessao();
  const { selecao } = useContextoSelecao();
  const { search } = useLocation();
  const [aba, setAba] = useState<AbaAvaliacao>('grade');
  const totalPeriodos = useQuantidadePeriodos();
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
    contextoCompleto ? `avaliacoes:${turmaId}:${periodoId}:${disciplinaId}` : null,
    () => listarAvaliacoes(turmaId, periodoId ?? '', disciplinaId),
  );

  const disciplinaNome =
    turma?.disciplinas.find((d) => d.id === disciplinaId)?.nome ?? '';

  return (
    <main className="conteudo">
      <div className="pagina-cabecalho">
        <h1 tabIndex={-1}>
          Avaliação{turma ? ` — ${turma.nome}` : ''}
          {disciplinaNome ? ` · ${disciplinaNome}` : ''}
          {selecao.periodo ? ` · ${ordinalPeriodo(selecao.periodo, totalPeriodos)}` : ''}
        </h1>
      </div>

      {!turma ? (
        <AvisoSemTurma semTurmas={semTurmas} />
      ) : !selecao.disciplina ? (
        <p className="aviso aviso--info" role="status">
          Selecione uma disciplina no contexto acima para ver a grade de avaliação.
        </p>
      ) : !selecao.periodo ? (
        <p className="aviso aviso--info" role="status">
          Selecione um {nomePeriodo(totalPeriodos)} no contexto acima para ver a grade de avaliação.
        </p>
      ) : (
        <>
          {/* Abas */}
          <div className="avaliacao__abas" role="tablist" aria-label="Visualizações da avaliação">
            <button
              role="tab"
              type="button"
              aria-selected={aba === 'grade'}
              className={`avaliacao__aba${aba === 'grade' ? ' avaliacao__aba--ativa' : ''}`}
              onClick={() => setAba('grade')}
            >
              Grade de avaliação
            </button>
            {periodoId && (
              <button
                role="tab"
                type="button"
                aria-selected={aba === 'mapa-calor'}
                className={`avaliacao__aba${aba === 'mapa-calor' ? ' avaliacao__aba--ativa' : ''}`}
                onClick={() => setAba('mapa-calor')}
              >
                Mapa de calor
              </button>
            )}
            {periodoId && (
              <button
                role="tab"
                type="button"
                aria-selected={aba === 'cobertura'}
                className={`avaliacao__aba${aba === 'cobertura' ? ' avaliacao__aba--ativa' : ''}`}
                onClick={() => setAba('cobertura')}
              >
                Cobertura
              </button>
            )}
          </div>

          {/* Conteúdo da aba grade */}
          {aba === 'grade' && (
            <div role="tabpanel" aria-label="Grade de avaliação">
              {carregandoPeriodo ? (
                <EstadoTela estado="carregando">Carregando…</EstadoTela>
              ) : !periodoId ? (
                <EstadoTela estado="erro" titulo={`${nomePeriodo(totalPeriodos) === 'bimestre' ? 'Bimestre' : 'Período'} não encontrado`}>
                  O {selecao.periodo ? ordinalPeriodo(selecao.periodo, totalPeriodos) : ''} não existe no ano letivo desta turma.
                </EstadoTela>
              ) : recurso.erro ? (
                <EstadoTela
                  estado="erro"
                  titulo="Não foi possível carregar a grade"
                  acao={
                    <button
                      type="button"
                      className="botao botao--secundario"
                      onClick={recurso.recarregar}
                    >
                      Tentar de novo
                    </button>
                  }
                >
                  {mensagemM3(recurso.erro, 'Turma, disciplina ou bimestre fora do seu alcance.')}
                </EstadoTela>
              ) : recurso.carregando || !recurso.dados ? (
                <EstadoTela estado="carregando">Carregando a grade de avaliação…</EstadoTela>
              ) : recurso.dados.modalidade === 'notas' ? (
                <>
                  <p className="aviso aviso--info" role="status">
                    {T_AVALIACAO_M9.periodoPorNotas}{' '}
                    <Link to={{ pathname: '/notas', search }}>{T_AVALIACAO_M9.irParaNotas}</Link>
                  </p>
                  <GradeAvaliacao
                    key={`${turmaId}:${periodoId}:${disciplinaId}`}
                    dados={recurso.dados}
                    turmaId={turmaId}
                    periodoId={periodoId}
                    disciplinaId={disciplinaId}
                  />
                </>
              ) : recurso.dados.alunos.length === 0 ? (
                <EstadoTela estado="vazio" titulo="Nenhum aluno na turma">Esta turma não tem alunos cadastrados.</EstadoTela>
              ) : recurso.dados.objetivos.length === 0 ? (
                <EstadoTela
                  estado="vazio"
                  titulo="Nenhum objetivo cadastrado"
                  acao={
                    <a
                      className="botao botao--secundario"
                      href={`/objetivos?turma=${turmaId}&periodo=${selecao.periodo}&disciplina=${disciplinaId}`}
                    >
                      Ir para Objetivos
                    </a>
                  }
                >
                  Cadastre os objetivos desta disciplina e bimestre para começar a avaliar.
                </EstadoTela>
              ) : (
                <GradeAvaliacao
                  key={`${turmaId}:${periodoId}:${disciplinaId}`}
                  dados={recurso.dados}
                  turmaId={turmaId}
                  periodoId={periodoId}
                  disciplinaId={disciplinaId}
                />
              )}
            </div>
          )}

          {/* Conteúdo da aba mapa de calor */}
          {aba === 'mapa-calor' && periodoId && (
            <div role="tabpanel" aria-label="Mapa de calor">
              <MapaCalor
                turmaId={turmaId}
                disciplinaId={disciplinaId}
                periodoId={periodoId}
                disciplinaNome={disciplinaNome}
                periodoNumero={selecao.periodo ?? undefined}
              />
            </div>
          )}

          {/* Conteúdo da aba cobertura */}
          {aba === 'cobertura' && periodoId && (
            <div role="tabpanel" aria-label="Cobertura por disciplina">
              <CoberturaGrafico
                turmaId={turmaId}
                periodoId={periodoId}
                periodoNumero={selecao.periodo ?? undefined}
              />
            </div>
          )}
        </>
      )}
    </main>
  );
}

