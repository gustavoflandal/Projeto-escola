import { useEffect, useRef } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { obterChamadaDoDia } from '../../api/chamada';
import { mensagemM2 } from '../../api/erros';
import { obterEscola } from '../../api/estrutura';
import type { AulaChamada, ChamadaDoDia } from '../../api/tipos';
import type { TurmaResumo } from '../../api/sessao';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import { useTurmaDoContexto } from '../../componentes/contexto/useTurmaDoContexto';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { podeLancarAula } from '../../sessao/permissoes';
import { useSessao } from '../../sessao/useSessao';
import { dataValida, diaDaSemana, formatarData, hojeIso } from '../../util/formato';
import { CriarAulaExtra, ExcluirAulaExtra } from './AulaExtra';
import { ChamadaDaAula } from './ChamadaDaAula';
import { SeletorData } from './SeletorData';
import { ROTULO_SITUACAO, rotuloAula } from './rotulos';
import './Chamada.css';

/** /chamada (H-201 a H-204): chamada do dia da turma do contexto. */
export function PaginaChamada() {
  const { turma, semTurmas } = useTurmaDoContexto();
  const [params, setParams] = useSearchParams();
  const hoje = hojeIso();
  const lida = params.get('data') ?? '';
  const data = dataValida(lida) ? lida : hoje;
  const futura = data > hoje;

  function irPara(nova: string) {
    setParams((atuais) => {
      const proximos = new URLSearchParams(atuais);
      if (nova === hoje) proximos.delete('data');
      else proximos.set('data', nova);
      proximos.delete('aula');
      return proximos;
    });
  }

  return (
    <main className="conteudo chamada pilha">
      <div className="pagina-cabecalho">
        <h1 id="chamada-titulo" tabIndex={-1}>
          Chamada{turma ? ` — ${turma.nome}` : ''}
        </h1>
        {turma && (
          <Link
            className="botao botao--secundario"
            to={{
              pathname: '/chamada/grade',
              search: comParametro(params, 'mes', data.slice(0, 7), ['data', 'aula']),
            }}
          >
            Grade do mês
          </Link>
        )}
      </div>
      {!turma ? (
        <AvisoSemTurma semTurmas={semTurmas} />
      ) : (
        <>
          <SeletorData data={data} hoje={hoje} aoMudar={irPara} />
          {futura ? (
            <p className="aviso aviso--info" role="status">
              {formatarData(data)} ainda não chegou. A chamada só pode ser lançada até hoje.
            </p>
          ) : (
            <DiaDaTurma key={`${turma.id}:${data}`} turma={turma} data={data} />
          )}
        </>
      )}
    </main>
  );
}

/** Copia os parâmetros atuais, troca um e remove outros. */
function comParametro(
  params: URLSearchParams,
  chave: string,
  valor: string,
  remover: string[] = [],
): string {
  const novos = new URLSearchParams(params);
  novos.set(chave, valor);
  for (const r of remover) novos.delete(r);
  return `?${novos.toString()}`;
}

function DiaDaTurma({ turma, data }: { turma: TurmaResumo; data: string }) {
  const recurso = useRecurso(`chamada:${turma.id}:${data}`, () =>
    obterChamadaDoDia(turma.id, data),
  );

  if (recurso.erro) {
    return (
      <EstadoTela
        estado="erro"
        titulo="Não foi possível abrir a chamada"
        acao={
          <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
            Tentar de novo
          </button>
        }
      >
        {mensagemM2(recurso.erro, 'Turma não encontrada ou fora do seu alcance.')}
      </EstadoTela>
    );
  }
  if (recurso.carregando || !recurso.dados) {
    return <EstadoTela estado="carregando">Carregando a chamada…</EstadoTela>;
  }
  return (
    <Dia
      dia={recurso.dados}
      turma={turma}
      recarregar={recurso.recarregar}
      substituir={recurso.substituir}
    />
  );
}

/**
 * Disciplinas em que o usuário pode criar aula extra (D-25): as que ele lança na turma
 * (administração: todas as da turma, que o /eu já devolve). Vazio se a escola não permite.
 */
function useDisciplinasAulaExtra(turma: TurmaResumo, dia: ChamadaDoDia) {
  const { usuario } = useSessao();
  const porDisciplina = turma.organizacao === 'por_disciplina';
  const letivo = dia.diaLetivo.cadastrado && dia.diaLetivo.letivo;
  // Erro ao ler a escola só esconde o botão: a chamada continua utilizável.
  const escola = useRecurso(porDisciplina && letivo ? 'escola' : null, obterEscola);
  if (!porDisciplina || !letivo || escola.dados?.permitirAulaExtra !== true) return [];
  return turma.disciplinas.filter((d) => podeLancarAula(usuario, turma, d.id));
}

function Dia({
  dia,
  turma,
  recarregar,
  substituir,
}: {
  dia: ChamadaDoDia;
  turma: TurmaResumo;
  recarregar: () => void;
  substituir: (dia: ChamadaDoDia) => void;
}) {
  const [params, setParams] = useSearchParams();
  const { diaLetivo } = dia;
  const disciplinasExtra = useDisciplinasAulaExtra(turma, dia);
  // Aula extra criada ou excluída: espera a lista e a URL refletirem a mudança (a aula
  // selecionada é remontada) e só então leva o foco ao título da aula selecionada.
  const focoPendente = useRef<{ criada: boolean; ordem: number } | null>(null);
  useEffect(() => {
    const alvo = focoPendente.current;
    if (!alvo) return;
    const naLista = dia.aulas.some((a) => a.ordem === alvo.ordem);
    const pedida = params.get('aula');
    const pronto = alvo.criada
      ? naLista && pedida === String(alvo.ordem)
      : !naLista && pedida === null;
    if (!pronto) return;
    focoPendente.current = null;
    (
      document.getElementById('chamada-aula-titulo') ?? document.getElementById('chamada-titulo')
    )?.focus();
  });

  function escolher(ordem: number) {
    setParams(
      (atuais) => {
        const proximos = new URLSearchParams(atuais);
        proximos.set('aula', String(ordem));
        return proximos;
      },
      { replace: true },
    );
  }

  function aoCriarExtra(nova: AulaChamada) {
    focoPendente.current = { criada: true, ordem: nova.ordem };
    substituir({
      ...dia,
      aulas: [...dia.aulas.filter((a) => a.ordem !== nova.ordem), nova].sort(
        (a, b) => a.ordem - b.ordem,
      ),
    });
    escolher(nova.ordem);
  }

  function aoExcluirExtra(ordem: number) {
    focoPendente.current = { criada: false, ordem };
    substituir({ ...dia, aulas: dia.aulas.filter((a) => a.ordem !== ordem) });
    setParams(
      (atuais) => {
        const proximos = new URLSearchParams(atuais);
        proximos.delete('aula');
        return proximos;
      },
      { replace: true },
    );
  }

  const botaoExtra =
    disciplinasExtra.length > 0 && dia.alunos.length > 0 ? (
      <div className="chamada__extra">
        <CriarAulaExtra
          turmaId={turma.id}
          data={dia.data}
          disciplinas={disciplinasExtra}
          aoCriar={aoCriarExtra}
        />
      </div>
    ) : null;

  if (!diaLetivo.cadastrado || !diaLetivo.letivo) {
    return <AvisoDiaNaoLetivo dia={dia} turma={turma} />;
  }
  if (dia.aulas.length === 0) {
    return (
      <>
        <div className="aviso aviso--info pilha pilha--p" role="status">
          <p>
            Não há aulas na grade horária de {diaDaSemana(dia.data)}, {formatarData(dia.data)}.
            {turma.organizacao === 'por_disciplina' &&
              ' A turma ainda não tem grade horária vigente nesta data, ou o dia está vazio na grade.'}
          </p>
          {turma.organizacao === 'por_disciplina' && (
            <p>
              <Link to={{ pathname: '/grade-horaria', search: limparParams(params) }}>
                {turma.gerir ? 'Cadastrar a grade horária' : 'Ver a grade horária'}
              </Link>
            </p>
          )}
        </div>
        {botaoExtra}
      </>
    );
  }
  if (dia.alunos.length === 0) {
    return (
      <EstadoTela estado="vazio" titulo="Nenhum aluno nesta data">
        A turma não tem alunos matriculados em {formatarData(dia.data)}.
      </EstadoTela>
    );
  }

  const porDisciplina = turma.organizacao === 'por_disciplina';
  const pedida = Number(params.get('aula'));
  const aula =
    dia.aulas.find((a) => a.ordem === pedida) ??
    dia.aulas.find((a) => a.lancar) ??
    (dia.aulas[0] as AulaChamada);

  return (
    <>
      {porDisciplina && (
        <EscolhaAula aulas={dia.aulas} escolhida={aula.ordem} aoEscolher={escolher} />
      )}
      {botaoExtra}
      <ChamadaDaAula
        key={`${dia.data}:${aula.ordem}`}
        turmaId={turma.id}
        data={dia.data}
        alunos={dia.alunos}
        aula={aula}
        titulo={
          porDisciplina ? rotuloAula(aula) : `${diaDaSemana(dia.data)}, ${formatarData(dia.data)}`
        }
        recarregar={recarregar}
        excluir={
          aula.extra === true && aula.lancar ? (
            <ExcluirAulaExtra
              turmaId={turma.id}
              data={dia.data}
              aula={aula}
              aoExcluir={aoExcluirExtra}
            />
          ) : undefined
        }
      />
    </>
  );
}

function limparParams(params: URLSearchParams): string {
  const novos = new URLSearchParams(params);
  novos.delete('data');
  novos.delete('aula');
  const texto = novos.toString();
  return texto ? `?${texto}` : '';
}

/** H-204: dia fora do calendário ou não letivo, com atalho ao calendário para quem gere. */
function AvisoDiaNaoLetivo({ dia, turma }: { dia: ChamadaDoDia; turma: TurmaResumo }) {
  const [params] = useSearchParams();
  const quando = `${diaDaSemana(dia.data)}, ${formatarData(dia.data)}`;
  const motivo = dia.diaLetivo.motivoNaoLetivo;
  return (
    <div className="aviso aviso--info pilha pilha--p" role="status">
      <p className="chamada__aviso-titulo">
        {dia.diaLetivo.cadastrado
          ? `${quando} não é dia letivo${motivo ? `: ${motivo}` : ''}.`
          : `${quando} não está no calendário da turma.`}
      </p>
      <p>Não há chamada nem conteúdo neste dia.</p>
      {turma.gerir ? (
        <p>
          <Link to={{ pathname: '/calendario', search: limparParams(params) }}>
            Abrir o calendário da turma
          </Link>
          {dia.diaLetivo.cadastrado
            ? ' para marcar o dia como letivo, se for o caso.'
            : ' para incluir a data, se ela for letiva.'}
        </p>
      ) : (
        <p className="texto-secundario">
          Se a data deveria ser letiva, fale com quem cuida do calendário da turma.
        </p>
      )}
    </div>
  );
}

/** Turma por disciplina: escolha da aula do dia, com a do próprio professor pré-selecionada. */
function EscolhaAula({
  aulas,
  escolhida,
  aoEscolher,
}: {
  aulas: AulaChamada[];
  escolhida: number;
  aoEscolher: (ordem: number) => void;
}) {
  return (
    <fieldset className="grupo-opcoes chamada__aulas">
      <legend className="grupo-opcoes__legenda">Aula do dia</legend>
      {aulas.map((a) => (
        <label key={a.ordem} className="opcao">
          <input
            type="radio"
            name="aula-do-dia"
            value={a.ordem}
            checked={a.ordem === escolhida}
            onChange={() => aoEscolher(a.ordem)}
          />
          <span className="opcao__titulo">
            {rotuloAula(a)} · {a.professor?.nome ?? 'professor a definir'}
          </span>
          <span className="opcao__descricao">
            {a.extra === true && 'Aula extra, fora da grade horária · '}
            {ROTULO_SITUACAO[a.situacao]}
            {a.lancar ? ' · você lança esta aula' : ' · somente consulta'}
          </span>
        </label>
      ))}
    </fieldset>
  );
}
