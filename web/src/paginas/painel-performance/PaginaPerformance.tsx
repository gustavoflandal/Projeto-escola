import { useState, useCallback, useRef } from 'react';
import { mensagemDoErro } from '../../api/erros';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { useContextoSelecao } from '../../componentes/contexto/useContextoSelecao';
import {
  buscarPeriodosPainel,
  buscarResumoPainel,
  type PeriodoResumido,
  type ResumoPainel,
  type SituacaoAluno,
} from '../../api/painel-performance';
import { formatarDecimal, formatarNota } from '../../util/formato';
import { useQuantidadePeriodos } from '../../componentes/contexto/useQuantidadePeriodos';
import { nomePeriodo, ordinalPeriodo } from '../../util/periodo';
import './PaginaPerformance.css';

// A tela só exibe o que o GET /painel/resumo devolve (M7a, D-47 a D-51).
// Os cálculos (frequência, médias, situação) são da camada de serviço.
// A aritmética que sobra é só geometria de gráfico (posição e tamanho de barras e fatias).

type Escala = ResumoPainel['escala'];

const TEXTO_VAZIO = 'Sem dados nesta turma e período';
const TEXTO_APROVACAO = (nota: string) => `Linha vertical: nota de aprovação (${nota}).`;
const TEXTO_APROVACAO_EIXO = (nota: string) => `Aprovação ${nota}`;

// ---------- Componente: Stat Card ----------

interface CartaoEstatProps {
  rotulo: string;
  valor: number;
  corBorda: string;
}

function CartaoEstat({ rotulo, valor, corBorda }: CartaoEstatProps) {
  return (
    <div
      className="painel__estat metrica"
      style={{ '--estat-cor': corBorda } as React.CSSProperties}
    >
      <span className="metrica__valor">{valor}</span>
      <span className="metrica__rotulo">{rotulo}</span>
    </div>
  );
}

// ---------- Componente: Rosca SVG ----------

interface FatiaRosca {
  rotulo: string;
  valor: number;
  cor: string;
}

interface RoscaSVGProps {
  fatias: FatiaRosca[];
  centroNumero: string;
  centroRotulo: string;
  ariaLabel: string;
}

function RoscaSVG({ fatias, centroNumero, centroRotulo, ariaLabel }: RoscaSVGProps) {
  const total = fatias.reduce((s, f) => s + f.valor, 0);
  const R = 52;
  const ri = R - 20;
  const cx = 70;
  const cy = 70;
  const gap = 0.04;

  function arcPath(inicio: number, fim: number): string {
    const large = fim - inicio > Math.PI ? 1 : 0;
    const x1o = cx + R * Math.cos(inicio);
    const y1o = cy + R * Math.sin(inicio);
    const x2o = cx + R * Math.cos(fim);
    const y2o = cy + R * Math.sin(fim);
    const x1i = cx + ri * Math.cos(fim);
    const y1i = cy + ri * Math.sin(fim);
    const x2i = cx + ri * Math.cos(inicio);
    const y2i = cy + ri * Math.sin(inicio);
    return (
      `M ${x1o} ${y1o} A ${R} ${R} 0 ${large} 1 ${x2o} ${y2o} ` +
      `L ${x1i} ${y1i} A ${ri} ${ri} 0 ${large} 0 ${x2i} ${y2i} Z`
    );
  }

  const segmentos = (() => {
    let angulo = -Math.PI / 2;
    return fatias.map((f) => {
      const inicio = angulo + gap / 2;
      const delta = total > 0 ? (f.valor / total) * 2 * Math.PI : 0;
      const fim = angulo + delta - gap / 2;
      angulo += delta;
      return { ...f, inicio, fim };
    });
  })();

  return (
    <svg viewBox="0 0 140 140" className="painel__rosca-svg" role="img" aria-label={ariaLabel}>
      {total === 0 ? (
        <circle
          cx={cx}
          cy={cy}
          r={(R + ri) / 2}
          fill="none"
          className="painel__rosca-trilha"
          strokeWidth={R - ri}
        />
      ) : (
        segmentos.map((s) => {
          if (s.valor === 0 || s.fim <= s.inicio) return null;
          return <path key={s.rotulo} d={arcPath(s.inicio, s.fim)} style={{ fill: s.cor }} />;
        })
      )}
      <text
        x={cx}
        y={cy - 2}
        textAnchor="middle"
        dominantBaseline="auto"
        className="painel__rosca-numero"
      >
        {centroNumero}
      </text>
      <text
        x={cx}
        y={cy + 16}
        textAnchor="middle"
        dominantBaseline="auto"
        className="painel__rosca-centro-rotulo"
      >
        {centroRotulo}
      </text>
    </svg>
  );
}

function LegendaRosca({ itens }: { itens: { rotulo: string; valor: number; cor?: string }[] }) {
  return (
    <div className="painel__rosca-legenda" role="list">
      {itens.map((f) => (
        <div key={f.rotulo} className="painel__rosca-item" role="listitem">
          {f.cor && (
            <span className="painel__rosca-cor" style={{ background: f.cor }} aria-hidden="true" />
          )}
          <span>{f.rotulo}</span>
          <span className="painel__rosca-pct">{f.valor}</span>
        </div>
      ))}
    </div>
  );
}

// ---------- Rosca de Frequência ----------

function RoscaFrequencia({ dados }: { dados: ResumoPainel['frequencia'] }) {
  const pct = dados.percentual === null ? '—' : `${formatarDecimal(dados.percentual, 1)}%`;
  const fatias: FatiaRosca[] = [
    { rotulo: 'Presenças', valor: dados.presencas, cor: 'var(--estado-presente)' },
    { rotulo: 'Faltas', valor: dados.faltas, cor: 'var(--estado-falta)' },
  ];
  return (
    <div className="painel__rosca">
      <RoscaSVG
        fatias={fatias}
        centroNumero={pct}
        centroRotulo="presença"
        ariaLabel={`Frequência da turma: ${pct} de presença`}
      />
      <LegendaRosca
        itens={[...fatias, { rotulo: 'Justificadas (entre as faltas)', valor: dados.justificadas }]}
      />
    </div>
  );
}

// ---------- Rosca de Objetivos ----------

function RoscaObjetivos({ dados }: { dados: ResumoPainel['objetivos'] }) {
  const fatias: FatiaRosca[] = [
    { rotulo: 'Atingidos', valor: dados.atingidos, cor: 'var(--estado-atingido)' },
    { rotulo: 'Não atingidos', valor: dados.naoAtingidos, cor: 'var(--estado-nao-atingido)' },
    { rotulo: 'Não avaliados', valor: dados.naoAvaliados, cor: 'var(--estado-nao-avaliado)' },
  ];
  return (
    <div className="painel__rosca">
      <RoscaSVG
        fatias={fatias}
        centroNumero={String(dados.atingidos)}
        centroRotulo="atingidos"
        ariaLabel={`Objetivos: ${dados.atingidos} atingidos, ${dados.naoAtingidos} não atingidos, ${dados.naoAvaliados} não avaliados`}
      />
      <LegendaRosca itens={fatias} />
    </div>
  );
}

// ---------- Gráfico de barras: média por disciplina ----------

/** Posição relativa (0 a 100) de uma nota na escala informada pela API. Só geometria. */
function posicaoNaEscala(valor: string, escala: Escala): number {
  const min = Number(escala.minima);
  const max = Number(escala.maxima);
  if (max <= min) return 0;
  const v = Math.min(Math.max(Number(valor), min), max);
  return ((v - min) / (max - min)) * 100;
}

function GraficoBarras({ dados, escala }: { dados: ResumoPainel['disciplinas']; escala: Escala }) {
  if (dados.length === 0) {
    return <EstadoTela estado="vazio">{TEXTO_VAZIO}</EstadoTela>;
  }
  return (
    <div className="painel__barras" role="list">
      <p className="painel__barras-legenda">
        {TEXTO_APROVACAO(formatarNota(escala.notaMinima, escala.casasDecimais))}
      </p>
      {dados.map((d) => {
        const texto = formatarNota(d.media, escala.casasDecimais);
        const parcial = d.media !== null && d.parcial;
        const tooltipTexto = parcial ? `${d.nome}: ${texto} (parcial)` : d.nome;
        return (
          <div key={d.id} className="painel__barra-linha" role="listitem">
            <span className="painel__barra-rotulo" title={d.nome}>
              {d.nome}
            </span>
            <div className="painel__barra-trilha" aria-hidden="true" title={tooltipTexto}>
              {d.media !== null && (
                <div
                  className="painel__barra-fill"
                  style={{ width: `${posicaoNaEscala(d.media, escala)}%` }}
                />
              )}
              {/* Linha de referência: a nota de aprovação que o servidor mandou (nunca um 6,0 fixo). */}
              <span
                className="painel__barra-referencia"
                style={{ left: `${posicaoNaEscala(escala.notaMinima, escala)}%` }}
              />
            </div>
            <span className="painel__barra-valor">
              {texto}
              {parcial && <span className="painel__parcial"> parcial</span>}
            </span>
          </div>
        );
      })}
    </div>
  );
}

// ---------- Gráfico de evolução (barras agrupadas) ----------

const CORES_EVOLUCAO = [
  'var(--brand-100)',
  'var(--estado-atingido)',
  'var(--estado-nao-atingido)',
  'var(--estado-nao-avaliado)',
  'var(--dado-referencia)',
  'var(--alerta-atencao)',
  'var(--alerta-critico)',
  'var(--dado-neutro)',
] as const;

interface TooltipEvolucao {
  conteudo: string;
  x: number;
  y: number;
}

function GraficoEvolucao({
  evolucao,
  disciplinas,
  escala,
  totalPeriodos,
}: {
  totalPeriodos: number;
  evolucao: ResumoPainel['evolucao'];
  disciplinas: ResumoPainel['disciplinas'];
  escala: Escala;
}) {
  const [tooltip, setTooltip] = useState<TooltipEvolucao | null>(null);
  const refWrapper = useRef<HTMLDivElement>(null);

  const temNota = evolucao.some((p) => p.disciplinas.some((d) => d.media !== null));
  if (evolucao.length === 0 || disciplinas.length === 0 || !temNota) {
    return <EstadoTela estado="vazio">{TEXTO_VAZIO}</EstadoTela>;
  }

  const W = 600;
  const H = 200;
  const pLeft = 28;
  const pRight = 8;
  const pTop = 8;
  const pBottom = 28;
  const innerW = W - pLeft - pRight;
  const innerH = H - pTop - pBottom;

  const grupW = innerW / evolucao.length;
  const nDisc = disciplinas.length;
  const barGap = 1;
  const grupPad = 6;
  const barW = Math.max(2, (grupW - grupPad * 2 - barGap * (nDisc - 1)) / nDisc);

  const xGrup = (bIdx: number) => pLeft + bIdx * grupW + grupPad;
  const xBar = (bIdx: number, dIdx: number) => xGrup(bIdx) + dIdx * (barW + barGap);
  // y em pixels a partir da posição relativa (0 a 100) na escala da API.
  const yRel = (valor: string) => pTop + innerH - (posicaoNaEscala(valor, escala) / 100) * innerH;

  // Marcas do eixo: da mínima à máxima, todas derivadas da escala da API.
  const minimo = Number(escala.minima);
  const maximo = Number(escala.maxima);
  const passos = 5;
  const casasEixo = Number.isInteger((maximo - minimo) / passos) ? 0 : 1;
  const gradeY = Array.from({ length: passos + 1 }, (_, i) =>
    String(minimo + ((maximo - minimo) * i) / passos),
  );

  function handleEnter(e: React.MouseEvent<SVGRectElement>, conteudo: string): void {
    if (!refWrapper.current) return;
    const rect = refWrapper.current.getBoundingClientRect();
    setTooltip({ conteudo, x: e.clientX - rect.left, y: e.clientY - rect.top });
  }

  const nomeDe = new Map(disciplinas.map((d) => [d.id, d.nome]));

  return (
    <div className="painel__grafico-wrapper" ref={refWrapper}>
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="painel__evolucao-svg"
        role="img"
        aria-label={`Evolução por ${nomePeriodo(totalPeriodos)} das médias por disciplina`}
      >
        {gradeY.map((v) => (
          <g key={v}>
            <line
              x1={pLeft}
              y1={yRel(v)}
              x2={W - pRight}
              y2={yRel(v)}
              className="painel__evolucao-grade"
            />
            <text
              x={pLeft - 4}
              y={yRel(v)}
              textAnchor="end"
              dominantBaseline="middle"
              className="painel__evolucao-eixo"
            >
              {formatarDecimal(v, casasEixo)}
            </text>
          </g>
        ))}
        {/* Linha de referência: a nota de aprovação que o servidor mandou, com o valor em texto. */}
        <line
          x1={pLeft}
          y1={yRel(escala.notaMinima)}
          x2={W - pRight}
          y2={yRel(escala.notaMinima)}
          className="painel__evolucao-referencia"
        />
        <text
          x={W - pRight}
          y={yRel(escala.notaMinima) - 3}
          textAnchor="end"
          className="painel__evolucao-eixo"
        >
          {TEXTO_APROVACAO_EIXO(formatarNota(escala.notaMinima, escala.casasDecimais))}
        </text>
        {evolucao.map((periodo, bIdx) => (
          <g key={periodo.periodoNumero}>
            {disciplinas.map((disc, dIdx) => {
              const ponto = periodo.disciplinas.find((d) => d.id === disc.id);
              if (!ponto || ponto.media === null) return null;
              const by = yRel(ponto.media);
              const cor = CORES_EVOLUCAO[dIdx % CORES_EVOLUCAO.length];
              const texto = formatarNota(ponto.media, escala.casasDecimais);
              const sufixo = ponto.parcial ? ' (parcial)' : '';
              return (
                <rect
                  key={disc.id}
                  x={xBar(bIdx, dIdx)}
                  y={by}
                  width={barW}
                  height={pTop + innerH - by}
                  rx={2}
                  style={{ fill: cor }}
                  className={`painel__evolucao-barra${ponto.parcial ? ' painel__evolucao-barra--parcial' : ''}`}
                  onMouseEnter={(e) =>
                    handleEnter(
                      e,
                      `${nomeDe.get(disc.id) ?? ''} — ${ordinalPeriodo(periodo.periodoNumero, totalPeriodos)}: ${texto}${sufixo}`,
                    )
                  }
                  onMouseLeave={() => setTooltip(null)}
                  aria-label={`${nomeDe.get(disc.id) ?? ''}, ${ordinalPeriodo(periodo.periodoNumero, totalPeriodos)}: ${texto}${sufixo}`}
                />
              );
            })}
            <text
              x={xGrup(bIdx) + (nDisc * barW + (nDisc - 1) * barGap) / 2}
              y={H - 8}
              textAnchor="middle"
              className="painel__evolucao-eixo"
            >
              {ordinalPeriodo(periodo.periodoNumero, totalPeriodos)}
              {periodo.aberto ? ' (parcial)' : ''}
            </text>
          </g>
        ))}
      </svg>
      {tooltip && (
        <div
          className="painel__tooltip"
          style={{ left: tooltip.x + 12, top: tooltip.y - 32 }}
          role="tooltip"
        >
          {tooltip.conteudo}
        </div>
      )}
      <p className="painel__evolucao-nota">Barra tracejada = média parcial (período em aberto)</p>
      <table className="so-leitor">
        <caption>{`Evolução por ${nomePeriodo(totalPeriodos)} das médias por disciplina`}</caption>
        <thead>
          <tr>
            <th scope="col">Período</th>
            <th scope="col">Disciplina</th>
            <th scope="col">Média</th>
          </tr>
        </thead>
        <tbody>
          {evolucao.flatMap((periodo) =>
            disciplinas.map((disc) => {
              const ponto = periodo.disciplinas.find((d) => d.id === disc.id);
              const media = ponto?.media ?? null;
              return (
                <tr key={`${periodo.periodoNumero}-${disc.id}`}>
                  <td>{ordinalPeriodo(periodo.periodoNumero, totalPeriodos)}</td>
                  <td>{disc.nome}</td>
                  <td>
                    {formatarNota(media, escala.casasDecimais)}
                    {media !== null && ponto?.parcial ? ' parcial' : ''}
                  </td>
                </tr>
              );
            }),
          )}
        </tbody>
      </table>
      <div className="painel__evolucao-legenda">
        {disciplinas.map((d, di) => (
          <span key={d.id} className="painel__evolucao-legenda-item">
            <span
              className="painel__evolucao-legenda-cor"
              style={{ background: CORES_EVOLUCAO[di % CORES_EVOLUCAO.length] }}
              aria-hidden="true"
            />
            {d.nome}
          </span>
        ))}
      </div>
    </div>
  );
}

// ---------- Tabela de alunos (D-49) ----------

const SITUACAO_BADGE: Record<SituacaoAluno, { rotulo: string; classe: string }> = {
  aprovado: { rotulo: 'Aprovado', classe: 'painel__badge--aprovado' },
  reprovado_nota: { rotulo: 'Reprovado (nota)', classe: 'painel__badge--reprovado' },
  reprovado_frequencia: { rotulo: 'Reprovado (frequência)', classe: 'painel__badge--reprovado' },
  em_curso: { rotulo: 'Em curso', classe: 'painel__badge--em-curso' },
  sem_dados: { rotulo: 'Sem dados', classe: 'painel__badge--sem-dados' },
};

function TabelaAlunos({ alunos }: { alunos: ResumoPainel['alunos'] }) {
  if (alunos.length === 0) {
    return <EstadoTela estado="vazio">{TEXTO_VAZIO}</EstadoTela>;
  }
  return (
    <div className="regiao-tabela" tabIndex={0} role="region" aria-label="Alunos da turma">
      <table className="tabela tabela--zebra">
        <thead>
          <tr>
            <th scope="col" className="numero">
              Nº
            </th>
            <th scope="col">Nome</th>
            <th scope="col" className="numero">
              Frequência
            </th>
            <th scope="col" className="numero">
              Objetivos avaliados
            </th>
            <th scope="col" className="numero">
              Disciplinas abaixo do mínimo
            </th>
            <th scope="col">Situação</th>
          </tr>
        </thead>
        <tbody>
          {alunos.map((a) => {
            const badge = SITUACAO_BADGE[a.situacao];
            const reprovado =
              a.situacao === 'reprovado_nota' || a.situacao === 'reprovado_frequencia';
            return (
              <tr key={a.id}>
                <td className="numero painel__tabela-num">{a.numero}</td>
                <th scope="row">{a.nome}</th>
                <td className="numero">
                  {a.frequencia !== null ? `${formatarDecimal(a.frequencia, 1)}%` : '—'}
                </td>
                <td className="numero">
                  {a.cobertura.cadastrados > 0
                    ? `${a.cobertura.avaliados} de ${a.cobertura.cadastrados}`
                    : '—'}
                </td>
                <td className="numero">{a.disciplinasAbaixo}</td>
                <td>
                  <span className={`painel__badge ${badge.classe}`}>{badge.rotulo}</span>
                  {reprovado && (
                    <span className="painel__detalhe">
                      {' '}
                      em {a.reprovadoEm} de {a.totalDisciplinas} disciplinas
                    </span>
                  )}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

// ---------- Blocos auxiliares ----------

function BlocoCarregando() {
  return <EstadoTela estado="carregando">Carregando…</EstadoTela>;
}

function BlocoSelecionePeriodo() {
  return (
    <EstadoTela estado="vazio">Escolha um bimestre no cabeçalho para ver estes dados.</EstadoTela>
  );
}

function BlocoErro({ erro, aoTentar }: { erro: unknown; aoTentar: () => void }) {
  return (
    <EstadoTela
      estado="erro"
      titulo="Não foi possível carregar"
      acao={
        <button type="button" className="botao botao--secundario" onClick={aoTentar}>
          Tentar de novo
        </button>
      }
    >
      {mensagemDoErro(erro)}
    </EstadoTela>
  );
}

// ---------- Página principal ----------

const ID_TITULO = 'painel-titulo';

/** Painel de performance pedagógica: exibe o resumo calculado pela API (GET /painel/resumo). */
export function PaginaPerformance() {
  const { selecao } = useContextoSelecao();
  const turmaId = selecao.turma ?? '';
  const periodoNumero = selecao.periodo ?? null;
  // A quantidade de períodos é a do ano letivo, e não o tamanho da evolução (que pode vir menor).
  const totalPeriodos = useQuantidadePeriodos();

  const buscarPeriodosCb = useCallback(() => buscarPeriodosPainel(turmaId), [turmaId]);
  const { dados: dadosPeriodos, carregando: loadPeriodos } = useRecurso<{
    periodos: PeriodoResumido[];
  }>(turmaId ? `periodos|${turmaId}` : null, buscarPeriodosCb);

  const periodos: PeriodoResumido[] = dadosPeriodos?.periodos ?? [];
  const periodoId =
    periodoNumero !== null ? (periodos.find((b) => b.numero === periodoNumero)?.id ?? '') : '';

  const semPeriodo = periodoNumero === null;
  const aguardandoPeriodoId = periodoNumero !== null && periodoId === '';

  const chave = turmaId && periodoId ? `resumo|${turmaId}|${periodoId}` : null;
  const buscarCb = useCallback(() => buscarResumoPainel(turmaId, periodoId), [turmaId, periodoId]);
  const { dados, carregando, erro, recarregar } = useRecurso<ResumoPainel>(chave, buscarCb);

  function conteudo() {
    if (semPeriodo) return <BlocoSelecionePeriodo />;
    if (aguardandoPeriodoId) return loadPeriodos ? <BlocoCarregando /> : <BlocoSelecionePeriodo />;
    if (erro) return <BlocoErro erro={erro} aoTentar={recarregar} />;
    if (carregando || !dados) return <BlocoCarregando />;
    if (dados.situacao.total === 0) {
      return <EstadoTela estado="vazio">{TEXTO_VAZIO}</EstadoTela>;
    }
    return (
      <>
        <section className="painel__estats" aria-label="Resumo da situação dos alunos">
          <CartaoEstat
            rotulo="Em curso"
            valor={dados.situacao.emCurso}
            corBorda="var(--estado-nao-atingido)"
          />
          <CartaoEstat
            rotulo="Aprovados"
            valor={dados.situacao.aprovados}
            corBorda="var(--estado-atingido)"
          />
          <CartaoEstat
            rotulo="Reprovados"
            valor={dados.situacao.reprovados}
            corBorda="var(--alerta-critico)"
          />
          <CartaoEstat
            rotulo="Sem dados"
            valor={dados.situacao.semDados}
            corBorda="var(--dado-neutro)"
          />
        </section>

        <div className="painel__linha-graficos">
          <section className="painel__bloco painel__bloco--barras" aria-labelledby="titulo-medias">
            <h2 id="titulo-medias" className="painel__bloco-titulo">
              Médias por disciplina
            </h2>
            <GraficoBarras dados={dados.disciplinas} escala={dados.escala} />
          </section>

          <section className="painel__bloco painel__bloco--rosca" aria-labelledby="titulo-freq">
            <h2 id="titulo-freq" className="painel__bloco-titulo">
              Frequência da turma
            </h2>
            <RoscaFrequencia dados={dados.frequencia} />
          </section>

          <section className="painel__bloco painel__bloco--rosca" aria-labelledby="titulo-obj">
            <h2 id="titulo-obj" className="painel__bloco-titulo">
              Objetivos
            </h2>
            <RoscaObjetivos dados={dados.objetivos} />
          </section>
        </div>

        <section className="painel__bloco" aria-labelledby="titulo-evolucao">
          <h2 id="titulo-evolucao" className="painel__bloco-titulo">
            {`Evolução por ${nomePeriodo(totalPeriodos)}`}
          </h2>
          <GraficoEvolucao
            totalPeriodos={totalPeriodos}
            evolucao={dados.evolucao}
            disciplinas={dados.disciplinas}
            escala={dados.escala}
          />
        </section>

        <section className="painel__bloco" aria-labelledby="titulo-alunos">
          <h2 id="titulo-alunos" className="painel__bloco-titulo">
            Alunos
          </h2>
          <TabelaAlunos alunos={dados.alunos} />
        </section>
      </>
    );
  }

  return (
    <main className="painel" aria-labelledby={ID_TITULO}>
      <header className="pagina-cabecalho">
        <div className="pagina-cabecalho__texto">
          <h1 id={ID_TITULO}>Painel de performance</h1>
          <p className="pagina-cabecalho__subtitulo">
            Médias, frequência e objetivos da turma, por período.
          </p>
        </div>
      </header>

      {!turmaId ? (
        <EstadoTela estado="vazio" titulo="Nenhuma turma escolhida">
          Escolha uma turma no cabeçalho para ver os dados.
        </EstadoTela>
      ) : (
        conteudo()
      )}
    </main>
  );
}
