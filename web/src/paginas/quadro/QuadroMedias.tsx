import { Fragment, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { buscarMedias } from '../../api/medias';
import { mensagemDoErro } from '../../api/erros';
import type {
  CelulaDisciplina,
  LinhaAluno,
  PerfilResumo,
  QuadroTurma,
  SituacaoResultadoAluno,
} from '../../api/tipos';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { Paginacao } from '../../componentes/tabela/Paginacao';
import { DialogoAjusteNota } from './DialogoAjusteNota';
import { DialogoDetalhe } from './DialogoDetalhe';
import { temModalidadeDeNotas } from './temModalidadeDeNotas';
import { MarcaDoAjuste } from '../../componentes/nota/MarcaDoAjuste';
import { ValorDeNota } from '../../componentes/nota/ValorDeNota';
import { textoDoValor, valorExibido } from '../../componentes/nota/formatoDeNota';
import { formatarFrequencia, formatarNota } from '../../util/formato';
import { ROTULO_SITUACAO, T_AJUSTE, T_DETALHE, T_QUADRO } from './textos';
import './QuadroMedias.css';
import './AjusteNota.css';

/** /turmas/:turmaId/quadro — Quadro de médias aluno × disciplina × período (RF-BOL-03, H-502). */
export function QuadroMedias() {
  const { turmaId = '' } = useParams<{ turmaId: string }>();
  const navegar = useNavigate();

  const recurso = useRecurso(turmaId ? `medias:${turmaId}` : null, () => buscarMedias(turmaId));
  const { substituir } = recurso;
  const dados = recurso.dados;

  /** Troca só a célula devolvida pelo servidor (o PUT do ajuste devolve a célula da disciplina). */
  function trocarCelula(alunoId: string, celula: CelulaDisciplina) {
    if (!dados) return;
    substituir({
      ...dados,
      alunos: dados.alunos.map((a) =>
        a.id !== alunoId
          ? a
          : { ...a, disciplinas: a.disciplinas.map((d) => (d.id === celula.id ? celula : d)) },
      ),
    });
  }

  /** O DELETE do ajuste não devolve corpo: busca o quadro de novo e troca os dados sem piscar. */
  async function atualizarQuadro() {
    substituir(await buscarMedias(turmaId));
  }

  return (
    <main className="conteudo">
      <div className="pagina-cabecalho">
        <h1 id="quadro-titulo" tabIndex={-1}>
          {T_QUADRO.titulo}
        </h1>
      </div>

      {recurso.erro ? (
        <EstadoTela
          estado="erro"
          titulo={T_QUADRO.erroTitulo}
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              {T_QUADRO.tentarDeNovo}
            </button>
          }
        >
          {mensagemDoErro(recurso.erro, T_QUADRO.erro404)}
        </EstadoTela>
      ) : recurso.carregando && !dados ? (
        <EstadoTela estado="carregando">{T_QUADRO.carregando}</EstadoTela>
      ) : !dados ? null : dados.alunos.length === 0 ? (
        <EstadoTela estado="vazio" titulo={T_QUADRO.vazioTitulo}>
          {T_QUADRO.vazioTexto}
        </EstadoTela>
      ) : (
        <>
          <p className="texto-secundario">{T_QUADRO.subtitulo(dados.anoLetivo, dados.criterioUsado)}</p>
          <p className="texto-secundario quadro__legenda-frequencia">
            {T_QUADRO.frequenciaDica(formatarNota(String(dados.perfil.frequenciaMinima)))}
          </p>
          <TabelaMedias
            turmaId={turmaId}
            quadro={dados}
            aoVerBoletim={(alunoId) => navegar(`/turmas/${turmaId}/alunos/${alunoId}/boletim`)}
            aoTrocarCelula={trocarCelula}
            aoAtualizar={atualizarQuadro}
          />
        </>
      )}
    </main>
  );
}

// ---- Helpers ----

function classeBadge(situacao: SituacaoResultadoAluno): string {
  switch (situacao) {
    case 'aprovado':
    case 'promovido':
      return 'quadro__badge quadro__badge--aprovado';
    case 'reprovado_nota':
    case 'reprovado_frequencia':
      return 'quadro__badge quadro__badge--reprovado';
    case 'em_curso':
      return 'quadro__badge quadro__badge--em-curso';
    case 'sem_dados':
      return 'quadro__badge quadro__badge--sem-dados';
  }
}

const ORDEM_SITUACAO: Record<SituacaoResultadoAluno, number> = {
  reprovado_nota: 0,
  reprovado_frequencia: 0,
  sem_dados: 1,
  em_curso: 2,
  promovido: 3,
  aprovado: 3,
};

/** Retorna a situação de maior prioridade (mais crítica) da lista. */
function piorSituacao(situacoes: SituacaoResultadoAluno[]): SituacaoResultadoAluno {
  if (situacoes.length === 0) return 'sem_dados';
  return situacoes.reduce((pior, atual) =>
    ORDEM_SITUACAO[atual] <= ORDEM_SITUACAO[pior] ? atual : pior,
  );
}

/** As marcas do "promovido" (D-60), em texto, vindas das disciplinas promovidas do aluno. */
function marcasDoPromovido(disciplinas: CelulaDisciplina[]): string[] {
  const promovidas = disciplinas.filter((d) => d.resultado === 'promovido');
  const marcas: string[] = [];
  if (promovidas.some((d) => d.abaixoNota)) marcas.push(T_QUADRO.abaixoNota);
  if (promovidas.some((d) => d.abaixoFrequencia)) marcas.push(T_QUADRO.abaixoFrequencia);
  return marcas;
}

interface TabelaMediasProps {
  turmaId: string;
  quadro: QuadroTurma;
  aoVerBoletim: (alunoId: string) => void;
  aoTrocarCelula: (alunoId: string, celula: CelulaDisciplina) => void;
  aoAtualizar: () => Promise<void>;
}

interface AjusteAberto {
  alunoId: string;
  disciplinaId: string;
}

function TabelaMedias({
  turmaId,
  quadro,
  aoVerBoletim,
  aoTrocarCelula,
  aoAtualizar,
}: TabelaMediasProps) {
  const { alunos, perfil } = quadro;
  const [porPagina, setPorPagina] = useState(10);
  const [pagina, setPagina] = useState(0);
  const [ajuste, setAjuste] = useState<AjusteAberto | null>(null);
  const [detalhe, setDetalhe] = useState<AjusteAberto | null>(null);
  const foco = useDevolverFoco('quadro-titulo');

  const alunosPagina =
    porPagina === 0 ? alunos : alunos.slice(pagina * porPagina, (pagina + 1) * porPagina);

  const disciplinas = alunos[0]?.disciplinas ?? [];
  const total = perfil.quantidadePeriodos;
  const periodos = Array.from({ length: total }, (_, i) => i);
  const casas = perfil.escala.casasDecimais;
  const colunasPorDisciplina = total + 1;

  // Sempre a linha mais recente do aluno: a célula muda depois de salvar.
  const alunoAtual = ajuste ? alunos.find((a) => a.id === ajuste.alunoId) : undefined;
  const celulaAtual = alunoAtual?.disciplinas.find((d) => d.id === ajuste?.disciplinaId);

  function abrirAjuste(alunoId: string, disciplinaId: string, botao: HTMLElement) {
    foco.lembrar(botao);
    setAjuste({ alunoId, disciplinaId });
  }

  function fechar() {
    foco.fechar(() => setAjuste(null));
  }

  function abrirDetalhe(alunoId: string, disciplinaId: string, botao: HTMLElement) {
    foco.lembrar(botao);
    setDetalhe({ alunoId, disciplinaId });
  }

  const alunoDetalhe = detalhe ? alunos.find((a) => a.id === detalhe.alunoId) : undefined;
  const celulaDetalhe = alunoDetalhe?.disciplinas.find((d) => d.id === detalhe?.disciplinaId);

  return (
    <div className="quadro__wrapper" role="region" aria-label={T_QUADRO.regiao} tabIndex={0}>
      <table className="quadro__tabela">
        <caption className="so-leitor">{T_QUADRO.legenda(T_QUADRO.nomePeriodo(total))}</caption>
        <thead>
          {/* Linha 1: disciplinas agrupadas */}
          <tr>
            <th scope="col" rowSpan={2} className="quadro__th-aluno">
              {T_QUADRO.aluno}
            </th>
            {disciplinas.map((d) => (
              <th
                key={d.id}
                scope="colgroup"
                colSpan={colunasPorDisciplina}
                className="quadro__th-disciplina"
              >
                {d.nome}
              </th>
            ))}
            <th scope="col" rowSpan={2} className="quadro__th-frequencia">
              {T_QUADRO.frequencia}
            </th>
            <th scope="col" rowSpan={2} className="quadro__th-resultado">
              {T_QUADRO.resultado}
            </th>
            <th scope="col" rowSpan={2} className="quadro__th-acoes">
              <span className="so-leitor">{T_QUADRO.acoes}</span>
            </th>
          </tr>
          {/* Linha 2: um cabeçalho por período + a nota final de cada disciplina */}
          <tr>
            {disciplinas.map((d) => (
              <Fragment key={d.id}>
                {periodos.map((i) => (
                  <th
                    key={i}
                    scope="col"
                    className={
                      i === 0 ? 'quadro__th-periodo quadro__th-periodo--inicio' : 'quadro__th-periodo'
                    }
                    aria-label={T_QUADRO.periodoAria(d.nome, i + 1, total)}
                  >
                    {T_QUADRO.periodoCurto(i + 1)}
                  </th>
                ))}
                <th scope="col" className="quadro__th-media" aria-label={T_QUADRO.finalAria(d.nome)}>
                  {T_QUADRO.final}
                </th>
              </Fragment>
            ))}
          </tr>
        </thead>
        <tbody>
          {alunosPagina.map((linha) => (
            <LinhaDoAluno
              key={linha.id}
              linha={linha}
              perfil={perfil}
              periodos={periodos}
              total={total}
              casas={casas}
              aoVerBoletim={aoVerBoletim}
              aoAjustar={abrirAjuste}
              aoDetalhar={abrirDetalhe}
            />
          ))}
        </tbody>
      </table>
      <div className="quadro__paginacao">
        <Paginacao
          total={alunos.length}
          porPagina={porPagina}
          pagina={pagina}
          aoMudarPorPagina={setPorPagina}
          aoMudarPagina={setPagina}
        />
      </div>

      {detalhe && alunoDetalhe && celulaDetalhe && (
        <DialogoDetalhe
          alunoNome={alunoDetalhe.nome}
          celula={celulaDetalhe}
          nomePeriodo={(n) => T_QUADRO.ordinal(n, total)}
          aoFechar={() => foco.fechar(() => setDetalhe(null))}
        />
      )}

      {ajuste && alunoAtual && celulaAtual && (
        <DialogoAjusteNota
          turmaId={turmaId}
          alunoId={alunoAtual.id}
          alunoNome={alunoAtual.nome}
          celula={celulaAtual}
          casas={casas}
          totalPeriodos={total}
          aoSalvar={(nova) => {
            aoTrocarCelula(alunoAtual.id, nova);
            fechar();
          }}
          aoRetirar={async () => {
            await aoAtualizar();
            fechar();
          }}
          aoDesatualizar={() => void aoAtualizar().catch(() => undefined)}
          aoFechar={fechar}
        />
      )}
    </div>
  );
}

interface LinhaDoAlunoProps {
  linha: LinhaAluno;
  perfil: PerfilResumo;
  periodos: number[];
  total: number;
  casas: number;
  aoVerBoletim: (alunoId: string) => void;
  aoAjustar: (alunoId: string, disciplinaId: string, botao: HTMLElement) => void;
  aoDetalhar: (alunoId: string, disciplinaId: string, botao: HTMLElement) => void;
}

function LinhaDoAluno({
  linha,
  perfil,
  periodos,
  total,
  casas,
  aoVerBoletim,
  aoAjustar,
  aoDetalhar,
}: LinhaDoAlunoProps) {
  const { id: alunoId, nome: alunoNome, numero: alunoNumero, disciplinas } = linha;
  const situacaoGeral = piorSituacao(disciplinas.map((d) => d.resultado));
  const marcas = situacaoGeral === 'promovido' ? marcasDoPromovido(disciplinas) : [];

  return (
    <tr className="quadro__linha">
      <th scope="row" className="quadro__nome-aluno">
        <span className="quadro__numero-aluno">{alunoNumero}</span>
        {alunoNome}
      </th>
      {disciplinas.map((d) => (
        <Fragment key={d.id}>
          {periodos.map((i) => {
            const nota = d.notas[i] ?? null;
            const v = valorExibido(nota, d.conceitos?.[i], perfil.expressao, casas);
            return (
              <td
                key={i}
                className={`numero quadro__celula-nota${i === 0 ? ' quadro__celula-nota--inicio' : ''}${nota === null ? ' quadro__nota--nula' : ''}`}
                aria-label={T_QUADRO.celulaAria(
                  d.nome,
                  T_QUADRO.ordinal(i + 1, total),
                  nota === null && v.principal === '—' ? T_QUADRO.semDados : textoDoValor(v),
                )}
              >
                <ValorDeNota nota={nota} conceito={d.conceitos?.[i]} expressao={perfil.expressao} casas={casas} />
              </td>
            );
          })}
          <td
            className={`numero quadro__celula-nota quadro__celula-media${d.mediaAnual === null ? ' quadro__nota--nula' : ''}`}
          >
            <span className="so-leitor">{T_QUADRO.notaFinalLeitor(d.nome)}</span>
            <ValorDeNota
              nota={d.mediaAnual}
              conceito={d.conceitoFinal}
              expressao={perfil.expressao}
              casas={casas}
            />
            {d.ajuste && <MarcaDoAjuste ajuste={d.ajuste} casas={casas} />}
            {temModalidadeDeNotas(d) && (
              <button
                type="button"
                id={`detalhe-${alunoId}-${d.id}`}
                className="botao botao--secundario quadro__botao-ajustar"
                aria-label={T_DETALHE.abrirAria(alunoNome, d.nome)}
                onClick={(e) => aoDetalhar(alunoId, d.id, e.currentTarget)}
              >
                {T_DETALHE.abrir}
              </button>
            )}
            {d.podeAjustar && (
              <button
                type="button"
                id={`ajustar-${alunoId}-${d.id}`}
                className="botao botao--secundario quadro__botao-ajustar"
                aria-label={T_AJUSTE.abrirAria(alunoNome, d.nome)}
                onClick={(e) => aoAjustar(alunoId, d.id, e.currentTarget)}
              >
                {T_AJUSTE.abrir}
              </button>
            )}
          </td>
        </Fragment>
      ))}
      <td
        className={`numero quadro__celula-frequencia${linha.frequenciaTotal === null ? ' quadro__nota--nula' : ''}`}
        aria-label={T_QUADRO.frequenciaAria(
          alunoNome,
          linha.frequenciaTotal === null ? T_QUADRO.semDados : formatarFrequencia(linha.frequenciaTotal),
        )}
      >
        {situacaoGeral === 'reprovado_frequencia' ? (
          <span className="tabela__alerta">
            <span aria-hidden="true">⚠</span>
            {formatarFrequencia(linha.frequenciaTotal)}
          </span>
        ) : (
          formatarFrequencia(linha.frequenciaTotal)
        )}
      </td>
      <td className="quadro__celula-resultado">
        <span
          className={classeBadge(situacaoGeral)}
          aria-label={T_QUADRO.resultadoAria(ROTULO_SITUACAO[situacaoGeral])}
        >
          {ROTULO_SITUACAO[situacaoGeral]}
        </span>
        {marcas.map((m) => (
          <span key={m} className="quadro__marcas-resultado">
            {m}
          </span>
        ))}
      </td>
      <td className="quadro__celula-acoes">
        <button
          type="button"
          className="acao-linha quadro__botao-boletim"
          onClick={() => aoVerBoletim(alunoId)}
          aria-label={T_QUADRO.boletimDe(alunoNome)}
        >
          <span aria-hidden="true">›</span>
        </button>
      </td>
    </tr>
  );
}
