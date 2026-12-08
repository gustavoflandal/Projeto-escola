import { Link, useSearchParams } from 'react-router-dom';
import { obterGradeMensal } from '../../api/chamada';
import { mensagemM2 } from '../../api/erros';
import type { GradeMensal, SituacaoChamada } from '../../api/tipos';
import type { TurmaResumo } from '../../api/sessao';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import { useContextoSelecao } from '../../componentes/contexto/useContextoSelecao';
import { useTurmaDoContexto } from '../../componentes/contexto/useTurmaDoContexto';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { Tabela } from '../../componentes/dados/Tabela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CampoSelecao } from '../../componentes/formulario/Campo';
import { CelulaEstado } from '../../componentes/grade/CelulaEstado';
import { diaDaSemana, formatarMes, hojeIso, mesValido } from '../../util/formato';
import './Chamada.css';

const SITUACAO_CURTA: Readonly<Record<SituacaoChamada, string>> = {
  completa: '',
  parcial: 'parcial',
  pendente: 'sem chamada',
};

function mesesDoAno(ano: number): string[] {
  return Array.from({ length: 12 }, (_, i) => `${ano}-${String(i + 1).padStart(2, '0')}`);
}

/** /chamada/grade (H-205): grade aluno × aula do mês, com contagens do servidor. */
export function PaginaGradeMensal() {
  const { turma, semTurmas } = useTurmaDoContexto();
  const [params, setParams] = useSearchParams();
  const lido = params.get('mes') ?? '';
  const mes = mesValido(lido) ? lido : hojeIso().slice(0, 7);

  function irPara(novo: string) {
    setParams((atuais) => {
      const proximos = new URLSearchParams(atuais);
      proximos.set('mes', novo);
      return proximos;
    });
  }

  const voltar = new URLSearchParams(params);
  voltar.delete('mes');

  return (
    <main className="conteudo grade-mensal pilha">
      <div className="pagina-cabecalho">
        <h1>Grade do mês{turma ? ` — ${turma.nome}` : ''}</h1>
        {turma && (
          <Link
            className="botao botao--secundario"
            to={{ pathname: '/chamada', search: `?${voltar}` }}
          >
            Chamada do dia
          </Link>
        )}
      </div>
      {!turma ? (
        <AvisoSemTurma semTurmas={semTurmas} />
      ) : (
        <ConteudoGrade key={turma.id} turma={turma} mes={mes} aoMudarMes={irPara} />
      )}
    </main>
  );
}

function ConteudoGrade({
  turma,
  mes,
  aoMudarMes,
}: {
  turma: TurmaResumo;
  mes: string;
  aoMudarMes: (mes: string) => void;
}) {
  const { selecao, alterar } = useContextoSelecao();
  const porDisciplina = turma.organizacao === 'por_disciplina';
  const disciplinaId = porDisciplina ? selecao.disciplina : null;
  const disciplina = turma.disciplinas.find((d) => d.id === disciplinaId);
  const pronta = !porDisciplina || disciplinaId !== null;
  const recurso = useRecurso(pronta ? `grade:${turma.id}:${mes}:${disciplinaId ?? ''}` : null, () =>
    obterGradeMensal(turma.id, mes, disciplinaId),
  );

  const meses = mesesDoAno(turma.anoLetivo);
  const opcoesMes = meses.includes(mes) ? meses : [mes, ...meses];
  const i = opcoesMes.indexOf(mes);

  return (
    <>
      <div className="grade-mensal__filtros">
        <CampoSelecao
          id="grade-mes"
          rotulo="Mês"
          valor={mes}
          aoMudar={aoMudarMes}
          opcoes={opcoesMes.map((m) => ({ valor: m, rotulo: formatarMes(m) }))}
        />
        <div className="acoes">
          <button
            type="button"
            className="botao botao--secundario"
            aria-disabled={i <= 0 ? true : undefined}
            onClick={() => {
              const anterior = opcoesMes[i - 1];
              if (anterior) aoMudarMes(anterior);
            }}
          >
            Mês anterior
          </button>
          <button
            type="button"
            className="botao botao--secundario"
            aria-disabled={i >= opcoesMes.length - 1 ? true : undefined}
            onClick={() => {
              const proximo = opcoesMes[i + 1];
              if (proximo) aoMudarMes(proximo);
            }}
          >
            Próximo mês
          </button>
        </div>
        {porDisciplina && (
          <CampoSelecao
            id="grade-disciplina"
            rotulo="Disciplina da grade"
            valor={disciplinaId ?? ''}
            aoMudar={(valor) => alterar({ disciplina: valor || null })}
            opcoes={turma.disciplinas.map((d) => ({ valor: d.id, rotulo: d.nome }))}
            opcaoVazia="Escolha a disciplina"
            ajuda="A mesma do seletor de contexto."
          />
        )}
      </div>

      {!pronta ? (
        <p className="aviso aviso--info" role="status">
          Na turma por disciplina, a chamada é de cada aula. Escolha a disciplina para ver a grade
          do mês.
        </p>
      ) : (
        <>
          {recurso.erro ? (
            <EstadoTela
              estado="erro"
              titulo="Não foi possível abrir a grade do mês"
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
              {mensagemM2(recurso.erro)}
            </EstadoTela>
          ) : (
            recurso.carregando &&
            !recurso.dados && <EstadoTela estado="carregando">Carregando a grade…</EstadoTela>
          )}
          {recurso.dados && (
            <TabelaMes
              grade={recurso.dados}
              legenda={`Chamada de ${formatarMes(mes)}${disciplina ? ` — ${disciplina.nome}` : ''}`}
            />
          )}
        </>
      )}
    </>
  );
}

function TabelaMes({ grade, legenda }: { grade: GradeMensal; legenda: string }) {
  if (grade.aulas.length === 0) {
    return (
      <EstadoTela estado="vazio" titulo="Mês sem aulas">
        Nenhuma aula neste mês até hoje.
      </EstadoTela>
    );
  }
  // Mais de uma aula na mesma data (ex.: 1ª e 2ª de Matemática): o cabeçalho mostra a ordem.
  const repetidas = new Set(
    grade.aulas.map((a) => a.data).filter((d, i, todas) => todas.indexOf(d) !== i),
  );
  const rotuloAula = (i: number) => {
    const a = grade.aulas[i];
    if (!a) return '';
    const [, m, d] = a.data.split('-');
    return `${d}/${m}${repetidas.has(a.data) ? `, ${a.ordem}ª aula` : ''}`;
  };

  return (
    <Tabela legenda={legenda}>
      <thead>
        <tr>
          <th scope="col" className="grade-mensal__aluno">
            Aluno
          </th>
          {grade.aulas.map((a, i) => (
            <th scope="col" key={`${a.data}-${a.ordem}`}>
              <span className="grade-mensal__cabecalho-aula">
                <span className="grade-mensal__dia">{a.data.slice(8, 10)}</span>
                <span>{diaDaSemana(a.data, true)}</span>
                {repetidas.has(a.data) && <span>{a.ordem}ª</span>}
                {SITUACAO_CURTA[a.situacao] && <span>{SITUACAO_CURTA[a.situacao]}</span>}
                <span className="so-leitor">{rotuloAula(i)}</span>
              </span>
            </th>
          ))}
          <th scope="col" className="grade-mensal__total">
            <abbr title="Presenças">P</abbr>
          </th>
          <th scope="col" className="grade-mensal__total">
            <abbr title="Faltas">F</abbr>
          </th>
          <th scope="col" className="grade-mensal__total">
            <abbr title="Faltas justificadas">FJ</abbr>
          </th>
        </tr>
      </thead>
      <tbody>
        {grade.alunos.map((aluno) => (
          <tr key={aluno.id}>
            <th scope="row" className="grade-mensal__aluno">
              {aluno.numero} {aluno.nome}
              {!aluno.ativo && <span className="grade-mensal__inativo"> (saiu da turma)</span>}
            </th>
            {grade.aulas.map((a, i) => (
              <td key={`${a.data}-${a.ordem}`}>
                <CelulaEstado
                  estado={aluno.estados[i] ?? null}
                  rotulo={`${aluno.nome}, ${rotuloAula(i)}`}
                />
              </td>
            ))}
            <td className="grade-mensal__total">{aluno.totais.presentes}</td>
            <td className="grade-mensal__total">{aluno.totais.faltas}</td>
            <td className="grade-mensal__total">{aluno.totais.justificadas}</td>
          </tr>
        ))}
      </tbody>
      <tfoot>
        {(
          [
            ['presentes', 'Presenças'],
            ['faltas', 'Faltas'],
            ['justificadas', 'Faltas justificadas'],
          ] as const
        ).map(([chave, rotulo]) => (
          <tr key={chave}>
            <th scope="row" className="grade-mensal__aluno">
              {rotulo}
            </th>
            {grade.aulas.map((a, i) => (
              <td key={`${a.data}-${a.ordem}`}>{grade.totaisPorAula[i]?.[chave] ?? '—'}</td>
            ))}
            <td className="grade-mensal__total" />
            <td className="grade-mensal__total" />
            <td className="grade-mensal__total" />
          </tr>
        ))}
      </tfoot>
    </Tabela>
  );
}
