import { useId } from 'react';
import { useSessao } from '../../sessao/useSessao';
import { nomePeriodo, ordinalPeriodo } from '../../util/periodo';
import { PERIODOS, type Periodo } from './selecao';
import { useContextoSelecao } from './useContextoSelecao';
import { useQuantidadePeriodos } from './useQuantidadePeriodos';
import './SeletorContexto.css';

/** Turma, período (de 1 a 6, conforme o ano letivo da turma) e disciplina — sempre visível, persistente entre telas e refletido na URL (H-010). */
export function SeletorContexto() {
  const { turmas } = useSessao();
  const { selecao, alterar } = useContextoSelecao();
  const id = useId();
  const total = useQuantidadePeriodos();
  const periodos = PERIODOS.filter((n) => n <= total);
  const nome = nomePeriodo(total);

  const semTurmas = turmas.length === 0;
  const turmaAtual = turmas.find((t) => t.id === selecao.turma);
  const disciplinas = turmaAtual?.disciplinas ?? [];
  const semTurmaEscolhida = !turmaAtual;

  return (
    <div className="seletor-contexto" role="group" aria-label="Contexto de trabalho">
      <div className="seletor-contexto__campo">
        <label htmlFor={`${id}-turma`}>Turma</label>
        <select
          id={`${id}-turma`}
          value={selecao.turma ?? ''}
          disabled={semTurmas}
          onChange={(e) => alterar({ turma: e.target.value || null })}
        >
          {semTurmas ? (
            <option value="">Nenhuma turma vinculada</option>
          ) : (
            <>
              <option value="">Selecione</option>
              {turmas.map((turma) => (
                <option key={turma.id} value={turma.id}>
                  {turma.nome} ({turma.anoLetivo})
                </option>
              ))}
            </>
          )}
        </select>
      </div>

      <div className="seletor-contexto__campo">
        <label htmlFor={`${id}-periodo`}>{nome === 'bimestre' ? 'Bimestre' : 'Período'}</label>
        <select
          id={`${id}-periodo`}
          value={selecao.periodo !== null && selecao.periodo <= total ? selecao.periodo : ''}
          disabled={semTurmaEscolhida}
          onChange={(e) =>
            alterar({ periodo: e.target.value ? (Number(e.target.value) as Periodo) : null })
          }
        >
          <option value="">Selecione</option>
          {periodos.map((b) => (
            <option key={b} value={b}>
              {ordinalPeriodo(b, total)}
            </option>
          ))}
        </select>
      </div>

      <div className="seletor-contexto__campo">
        <label htmlFor={`${id}-disciplina`}>Disciplina</label>
        <select
          id={`${id}-disciplina`}
          value={selecao.disciplina ?? ''}
          disabled={semTurmaEscolhida || disciplinas.length === 0}
          onChange={(e) => alterar({ disciplina: e.target.value || null })}
        >
          <option value="">Selecione</option>
          {disciplinas.map((d) => (
            <option key={d.id} value={d.id}>
              {d.nome}
            </option>
          ))}
        </select>
      </div>

      {semTurmas && (
        <p className="seletor-contexto__aviso">
          Nenhuma turma vinculada. Peça à coordenação para vincular você a uma turma.
        </p>
      )}
    </div>
  );
}
