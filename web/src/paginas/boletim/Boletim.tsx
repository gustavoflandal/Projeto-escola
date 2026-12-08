import { useNavigate, useParams } from 'react-router-dom';
import { buscarBoletim, baixarBoletimHtml } from '../../api/medias';
import { mensagemDoErro } from '../../api/erros';
import type { DadosBoletim, SituacaoResultadoAluno } from '../../api/tipos';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { MarcaDoAjuste } from '../../componentes/nota/MarcaDoAjuste';
import { ValorDeNota } from '../../componentes/nota/ValorDeNota';
import { textoDoValor, valorExibido } from '../../componentes/nota/formatoDeNota';
import { formatarFrequencia, formatarMomento } from '../../util/formato';
import { ordinalPeriodo } from '../../util/periodo';
import { MemoriaDeCalculo } from './MemoriaDeCalculo';
import { ROTULO_SITUACAO_BOLETIM, T_BOLETIM } from './textos';
import './Boletim.css';

/** /turmas/:turmaId/alunos/:alunoId/boletim — Boletim individual (RF-BOL-04, H-504). */
export function Boletim() {
  const { turmaId = '', alunoId = '' } = useParams<{ turmaId: string; alunoId: string }>();
  const navegar = useNavigate();

  const recurso = useRecurso(
    turmaId && alunoId ? `boletim:${turmaId}:${alunoId}` : null,
    () => buscarBoletim(turmaId, alunoId),
  );

  const dados = recurso.dados;

  return (
    <main className="conteudo boletim-pagina">
      <div className="secao__cabecalho boletim-cabecalho-nav">
        <button
          type="button"
          className="botao botao--secundario"
          onClick={() => navegar(`/turmas/${turmaId}/quadro`)}
          aria-label={T_BOLETIM.voltarAria}
        >
          {T_BOLETIM.voltar}
        </button>

        {dados && (
          <button
            type="button"
            className="botao botao--primario"
            onClick={() => baixarBoletimHtml(turmaId, alunoId)}
            aria-label={T_BOLETIM.imprimirAria}
          >
            {T_BOLETIM.imprimir}
          </button>
        )}
      </div>

      {recurso.erro ? (
        <EstadoTela
          estado="erro"
          titulo={T_BOLETIM.erroTitulo}
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              {T_BOLETIM.tentarDeNovo}
            </button>
          }
        >
          {mensagemDoErro(recurso.erro, T_BOLETIM.erro404)}
        </EstadoTela>
      ) : recurso.carregando || !dados ? (
        <EstadoTela estado="carregando">{T_BOLETIM.carregando}</EstadoTela>
      ) : (
        <ConteudoBoletim dados={dados} />
      )}
    </main>
  );
}

// ---- Helpers ----

function classeBadge(situacao: SituacaoResultadoAluno): string {
  switch (situacao) {
    case 'aprovado':
    case 'promovido':
      return 'boletim__badge boletim__badge--aprovado';
    case 'reprovado_nota':
    case 'reprovado_frequencia':
      return 'boletim__badge boletim__badge--reprovado';
    case 'em_curso':
      return 'boletim__badge boletim__badge--em-curso';
    case 'sem_dados':
      return 'boletim__badge boletim__badge--sem-dados';
  }
}

/** Formata faltas: "7 (2 just.)" ou "7". */
function formatarFaltas(total: number, justificadas: number): string {
  if (justificadas > 0) return `${total} (${justificadas} ${T_BOLETIM.justificadas})`;
  return String(total);
}

/** As marcas do "promovido" (D-60), em texto. */
function marcasDoPromovido(d: { abaixoNota?: boolean; abaixoFrequencia?: boolean }): string[] {
  const marcas: string[] = [];
  if (d.abaixoNota) marcas.push(T_BOLETIM.abaixoNota);
  if (d.abaixoFrequencia) marcas.push(T_BOLETIM.abaixoFrequencia);
  return marcas;
}

interface ConteudoBoletimProps {
  dados: DadosBoletim;
}

function ConteudoBoletim({ dados }: ConteudoBoletimProps) {
  const geradoEm = formatarMomento(new Date().toISOString());
  const { perfil } = dados;
  const total = perfil.quantidadePeriodos;
  const periodos = Array.from({ length: total }, (_, i) => i);
  const casas = perfil.escala.casasDecimais;

  return (
    <article className="boletim" aria-label={T_BOLETIM.boletimDe(dados.aluno.nome)}>
      {/* Cabeçalho */}
      <header className="boletim__cabecalho">
        <div className="boletim__escola">
          <p className="boletim__nome-escola">{dados.escola.nome}</p>
          <p className="boletim__endereco-escola">{dados.escola.endereco}</p>
        </div>
        <h1 className="boletim__titulo">{T_BOLETIM.titulo(dados.anoLetivo)}</h1>
        <dl className="boletim__info-aluno">
          <div className="boletim__info-item">
            <dt>{T_BOLETIM.turma}</dt>
            <dd>{dados.turma}</dd>
          </div>
          <div className="boletim__info-item">
            <dt>{T_BOLETIM.aluno}</dt>
            <dd>{dados.aluno.nome}</dd>
          </div>
          <div className="boletim__info-item">
            <dt>{T_BOLETIM.numero}</dt>
            <dd>{dados.aluno.numero}</dd>
          </div>
          <div className="boletim__info-item">
            <dt>{T_BOLETIM.responsavel}</dt>
            <dd>{dados.responsavelPrincipal}</dd>
          </div>
        </dl>
      </header>

      {/* Tabela de notas */}
      <section className="boletim__secao-notas" aria-label={T_BOLETIM.secaoNotas}>
        <div className="boletim__wrapper-tabela" role="region" aria-label={T_BOLETIM.tabelaNotas} tabIndex={0}>
          <table className="boletim__tabela">
            <thead>
              <tr>
                <th scope="col" className="boletim__th-disciplina">
                  {T_BOLETIM.disciplina}
                </th>
                {periodos.map((i) => (
                  <th key={i} scope="col" className="boletim__th-periodo">
                    {T_BOLETIM.periodo(i + 1, total)}
                  </th>
                ))}
                <th scope="col" className="boletim__th-media">
                  {T_BOLETIM.final}
                </th>
                <th scope="col" className="boletim__th-faltas">
                  {T_BOLETIM.faltas}
                </th>
                {dados.frequenciaPorDisciplina && (
                  <th scope="col" className="boletim__th-frequencia">
                    {T_BOLETIM.frequenciaColuna}
                  </th>
                )}
                <th scope="col" className="boletim__th-resultado">
                  {T_BOLETIM.resultado}
                </th>
              </tr>
            </thead>
            <tbody>
              {dados.disciplinas.map((d) => {
                const textoFaltas = formatarFaltas(d.faltasAnuais, d.faltasJustificadasAnuais);
                const marcas = d.resultado === 'promovido' ? marcasDoPromovido(d) : [];
                return (
                  <tr key={d.id} className="boletim__linha">
                    <th scope="row" className="boletim__nome-disciplina">
                      {d.nome}
                    </th>
                    {periodos.map((i) => {
                      const nota = d.notas[i] ?? null;
                      const v = valorExibido(nota, d.conceitos?.[i], perfil.expressao, casas);
                      return (
                        <td
                          key={i}
                          className="boletim__celula-nota"
                          aria-label={T_BOLETIM.periodoAria(
                            d.nome,
                            ordinalPeriodo(i + 1, total),
                            nota === null && v.principal === '—' ? T_BOLETIM.semDados : textoDoValor(v),
                          )}
                        >
                          <ValorDeNota
                            nota={nota}
                            conceito={d.conceitos?.[i]}
                            expressao={perfil.expressao}
                            casas={casas}
                          />
                        </td>
                      );
                    })}
                    <td className="boletim__celula-media">
                      <span className="so-leitor">{T_BOLETIM.notaFinalLeitor(d.nome)}</span>
                      <ValorDeNota
                        nota={d.mediaAnual}
                        conceito={d.conceitoFinal}
                        expressao={perfil.expressao}
                        casas={casas}
                      />
                      {d.ajuste && <MarcaDoAjuste ajuste={d.ajuste} casas={casas} />}
                    </td>
                    <td
                      className="boletim__celula-faltas"
                      aria-label={T_BOLETIM.faltasAria(d.nome, textoFaltas)}
                    >
                      {textoFaltas}
                    </td>
                    {dados.frequenciaPorDisciplina && (
                      <td
                        className="boletim__celula-frequencia"
                        aria-label={T_BOLETIM.frequenciaDisciplinaAria(
                          d.nome,
                          d.frequenciaAnual === null
                            ? T_BOLETIM.semAula
                            : formatarFrequencia(d.frequenciaAnual),
                        )}
                      >
                        {formatarFrequencia(d.frequenciaAnual)}
                      </td>
                    )}
                    <td className="boletim__celula-resultado">
                      <span
                        className={classeBadge(d.resultado)}
                        aria-label={T_BOLETIM.resultadoAria(d.nome, ROTULO_SITUACAO_BOLETIM[d.resultado])}
                      >
                        {ROTULO_SITUACAO_BOLETIM[d.resultado]}
                      </span>
                      {marcas.map((m) => (
                        <span key={m} className="boletim__marca-resultado">
                          {m}
                        </span>
                      ))}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </section>

      <MemoriaDeCalculo dados={dados} />

      {/* Rodapé */}
      <footer className="boletim__rodape">
        <dl className="boletim__info-final">
          <div className="boletim__info-item">
            <dt>{T_BOLETIM.frequenciaAnual}</dt>
            <dd>
              {formatarFrequencia(dados.frequenciaAnual)}{' '}
              {T_BOLETIM.frequenciaDetalhe(dados.faltasAnuais, dados.faltasJustificadasAnuais)}
            </dd>
          </div>
          <div className="boletim__info-item">
            <dt>{T_BOLETIM.resultadoFinal}</dt>
            <dd>
              <span className={classeBadge(dados.resultado)}>
                {ROTULO_SITUACAO_BOLETIM[dados.resultado]}
              </span>
              {dados.resultado === 'promovido' &&
                marcasDoPromovido(dados).map((m) => (
                  <span key={m} className="boletim__marca-resultado">
                    {m}
                  </span>
                ))}
            </dd>
          </div>
        </dl>

        {dados.frequenciaPorDisciplina && (
          <div className="boletim__nota-frequencia">
            <p>{T_BOLETIM.frequenciaFrase}</p>
            <p>{T_BOLETIM.frequenciaLegenda}</p>
          </div>
        )}

        <div className="boletim__assinatura" aria-label={T_BOLETIM.assinaturaAria}>
          <p>{T_BOLETIM.assinaturaData}</p>
          <p>{T_BOLETIM.assinatura}</p>
        </div>

        <p className="boletim__confidencial" role="note" aria-label={T_BOLETIM.confidencialAria}>
          {T_BOLETIM.confidencial(geradoEm)}
        </p>
      </footer>
    </article>
  );
}
