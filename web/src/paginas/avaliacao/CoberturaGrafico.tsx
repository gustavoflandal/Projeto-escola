import { buscarCobertura } from '../../api/medias';
import { mensagemDoErro } from '../../api/erros';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import './CoberturaGrafico.css';

interface Props {
  turmaId: string;
  periodoId: string;
  periodoNumero?: number;
}

/**
 * G6 — Cobertura do bimestre por disciplina (RF-ANA-01 parcial, H-507).
 * Barras horizontais proporcional à taxa de cobertura de objetivos avaliados.
 * Sem biblioteca de gráficos: usa div com width CSS.
 */
export function CoberturaGrafico({ turmaId, periodoId, periodoNumero }: Props) {
  const recurso = useRecurso(
    turmaId && periodoId ? `cobertura:${turmaId}:${periodoId}` : null,
    () => buscarCobertura(turmaId, periodoId),
  );

  const dados = recurso.dados;

  return (
    <div className="cobertura">
      <h2 className="cobertura__titulo">
        Cobertura por disciplina
        {periodoNumero ? ` — ${periodoNumero}º bimestre` : ''}
      </h2>

      {recurso.erro ? (
        <EstadoTela
          estado="erro"
          titulo="Não foi possível carregar a cobertura"
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              Tentar de novo
            </button>
          }
        >
          {mensagemDoErro(recurso.erro)}
        </EstadoTela>
      ) : recurso.carregando || !dados ? (
        <EstadoTela estado="carregando">Carregando cobertura…</EstadoTela>
      ) : dados.coberturas.length === 0 ? (
        <EstadoTela estado="vazio" titulo="Nenhuma disciplina com objetivos">Nenhuma disciplina com objetivos cadastrados.</EstadoTela>
      ) : (
        <ul className="cobertura__lista" aria-label="Cobertura de objetivos por disciplina">
          {dados.coberturas.map((item) => {
            const pct = item.cobertura !== null ? item.cobertura * 100 : null;
            const pctLabel = pct !== null ? `${Math.round(pct)}%` : 'sem dados';
            const classeBar = pct === null
              ? 'cobertura__barra--nula'
              : pct < 50
              ? 'cobertura__barra--baixa'
              : pct < 75
              ? 'cobertura__barra--media'
              : 'cobertura__barra--alta';

            return (
              <li key={item.disciplinaId} className="cobertura__item">
                <div className="cobertura__rotulo">
                  <span className="cobertura__nome">{item.disciplinaNome}</span>
                  <span className="cobertura__percentual" aria-hidden="true">
                    {pctLabel}
                  </span>
                </div>
                <div
                  className="cobertura__trilha"
                  role="progressbar"
                  aria-valuenow={pct !== null ? Math.round(pct) : undefined}
                  aria-valuemin={0}
                  aria-valuemax={100}
                  aria-label={`${item.disciplinaNome}: ${item.avaliados} de ${item.cadastrados} objetivos avaliados (${pctLabel})`}
                >
                  <div
                    className={`cobertura__barra ${classeBar}`}
                    style={{ width: `${pct ?? 0}%` }}
                  />
                </div>
                <p className="cobertura__detalhe">
                  {item.avaliados} de {item.cadastrados} objetivos avaliados ({pctLabel})
                </p>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
