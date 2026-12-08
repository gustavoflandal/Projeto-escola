import type { LinhaMemoriaNotas, Modalidade } from '../../api/notas';
import type { DadosBoletim } from '../../api/tipos';
import { formatarData, formatarNota } from '../../util/formato';
import { ordinalPeriodo } from '../../util/periodo';
import { ROTULO_MODALIDADE } from '../modalidade/textos';
import { T_MEMORIA_NOTAS_BOLETIM as T } from './textos';

/** O rótulo da situação: a ausência diz a política do instrumento, que vem do servidor. */
function rotuloSituacao(i: LinhaMemoriaNotas): string {
  if (i.situacao === 'ausente') return i.politicaAusencia === 'zero' ? T.situacoes.ausenteZero : T.situacoes.ausenteFora;
  if (i.situacao === 'nota') return T.situacoes.nota;
  return T.situacoes[i.situacao];
}

/**
 * A modalidade de cada período e a tabela de instrumentos dos períodos por notas ou mistos, como o
 * servidor montou (`memoriaNotas`). A tela só mostra: percentuais e situações não são recalculados.
 */
export function MemoriaDeNotas({ dados }: { dados: DadosBoletim }) {
  const total = dados.perfil.quantidadePeriodos;
  const casas = dados.memoriaCalculo.escala.casasDecimais;
  const porModalidade = dados.disciplinas
    .map((d) => ({ disciplina: d.nome, modalidades: d.modalidades ?? [] }))
    .filter((d) => d.modalidades.some((m) => m !== 'objetivos'));
  const blocos = dados.disciplinas.flatMap((d) =>
    (d.memoriaNotas ?? [])
      .filter((m) => m != null)
      .map((m) => ({ disciplina: d.nome, memoria: m })),
  );

  return (
    <>
      {porModalidade.length > 0 && (
        <>
          <h3 className="boletim__memoria-subtitulo">{T.modalidadesTitulo}</h3>
          {porModalidade.map(({ disciplina, modalidades }) => (
            <ul key={disciplina} className="boletim__memoria-lista" aria-label={disciplina}>
              {modalidades.map((m: Modalidade, i) => (
                <li key={i}>
                  {T.modalidade(disciplina, ordinalPeriodo(i + 1, total), ROTULO_MODALIDADE[m])}
                </li>
              ))}
            </ul>
          ))}
        </>
      )}
      {blocos.length > 0 && <h3 className="boletim__memoria-subtitulo">{T.notasTitulo}</h3>}
      {blocos.map(({ disciplina, memoria }) => {
        const nomePeriodo = ordinalPeriodo(memoria.periodoNumero, total);
        return (
          <div key={`${disciplina}-${memoria.periodoNumero}`}>
            <h4 className="boletim__memoria-subtitulo">
              {T.periodoDisciplina(
                disciplina,
                nomePeriodo,
                ROTULO_MODALIDADE[memoria.modalidade],
              )}
            </h4>
            <div className="boletim__memoria-rolagem" role="region" aria-label={T.tabela(disciplina, nomePeriodo)} tabIndex={0}>
              <table className="boletim__memoria-tabela">
                <caption className="so-leitor">{T.tabela(disciplina, nomePeriodo)}</caption>
                <thead>
                  <tr>
                    <th scope="col">{T.instrumento}</th>
                    <th scope="col">{T.nota}</th>
                    <th scope="col">{T.percentual}</th>
                    <th scope="col">{T.peso}</th>
                    <th scope="col">{T.situacao}</th>
                  </tr>
                </thead>
                <tbody>
                  {memoria.instrumentos.map((i, idx) => (
                    <tr key={idx}>
                      <th scope="row">
                        {i.referencia ? `${i.referencia} — ${i.descricao}` : i.descricao}
                        <span className="boletim__memoria-data"> · {formatarData(i.data)}</span>
                      </th>
                      <td>
                        {i.valor === null
                          ? '—'
                          : `${formatarNota(i.valor)} / ${formatarNota(i.valorMaximo)}`}
                      </td>
                      <td>{i.percentual === null ? '—' : `${formatarNota(i.percentual, 1)}%`}</td>
                      <td>{formatarNota(i.peso)}</td>
                      <td>{rotuloSituacao(i)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <ul className="boletim__memoria-lista">
              <li>
                {T.percentualNotas(
                  memoria.percentualNotas === null ? '—' : `${formatarNota(memoria.percentualNotas, 1)}%`,
                )}
              </li>
              {memoria.parcelaObjetivos && (
                <li>{T.parcelaObjetivos(formatarNota(memoria.parcelaObjetivos, casas))}</li>
              )}
              {memoria.pesos && (
                <li>{T.pesos(formatarNota(memoria.pesos.objetivos), formatarNota(memoria.pesos.notas))}</li>
              )}
              {memoria.composicaoReduzida && <li>{T.composicaoReduzida}</li>}
            </ul>
          </div>
        );
      })}
    </>
  );
}
