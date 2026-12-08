import { buscarAlertas } from '../../api/medias';
import { mensagemDoErro } from '../../api/erros';
import type { Alerta } from '../../api/tipos';
import { formatarFrequencia } from '../../util/formato';
import { T_ALERTAS } from './textos';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import './PainelAlertas.css';

interface Props {
  turmaId: string | null;
}

/**
 * Painel de alertas — exibe até 5 alertas ativos para a turma (RF-ANA-05, H-505).
 * Integrado no painel principal quando há turma selecionada.
 */
export function PainelAlertas({ turmaId }: Props) {
  const tid = turmaId ?? '';
  const recurso = useRecurso(
    tid ? `alertas:${tid}` : null,
    () => buscarAlertas(tid),
  );

  if (!turmaId) return null;

  if (recurso.erro && !recurso.dados) {
    return (
      <section className="secao" aria-labelledby="alertas-titulo">
        <h2 id="alertas-titulo" tabIndex={-1}>
          Alertas
        </h2>
        <EstadoTela
          estado="erro"
          titulo="Não foi possível carregar os alertas"
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              Tentar de novo
            </button>
          }
        >
          {mensagemDoErro(recurso.erro)}
        </EstadoTela>
      </section>
    );
  }

  if (recurso.carregando && !recurso.dados) {
    return (
      <section className="secao" aria-labelledby="alertas-titulo">
        <h2 id="alertas-titulo" tabIndex={-1}>
          Alertas
        </h2>
        <EstadoTela estado="carregando">Carregando alertas…</EstadoTela>
      </section>
    );
  }

  const alertas = recurso.dados?.alertas ?? [];
  const foraDaLista = recurso.dados?.frequenciaEmRiscoForaDaLista ?? 0;

  return (
    <section className="secao" aria-labelledby="alertas-titulo">
      <h2 id="alertas-titulo" tabIndex={-1}>
        Alertas
      </h2>

      {alertas.length === 0 ? (
        <EstadoTela estado="vazio">Nenhum alerta no momento.</EstadoTela>
      ) : (
        <ul className="lista-regua alertas__lista" aria-label="Lista de alertas">
          {alertas.slice(0, 5).map((alerta, i) => (
            <ItemAlerta key={`${alerta.tipo}-${i}`} alerta={alerta} />
          ))}
        </ul>
      )}
      {foraDaLista > 0 && <p className="alertas__mais">{T_ALERTAS.maisEmRisco(foraDaLista)}</p>}
    </section>
  );
}

function ItemAlerta({ alerta }: { alerta: Alerta }) {
  // Frequência em risco (D-79 C): o texto vem do dicionário, a partir do aluno e da frequência estruturados; a
  // tela só formata (vírgula decimal e "%"), nunca calcula. Sem truncar: o nome e o valor têm que aparecer.
  const texto =
    alerta.tipo === 'frequencia_em_risco' && alerta.aluno && alerta.frequencia != null
      ? T_ALERTAS.frequenciaEmRisco(
          alerta.aluno.nome,
          alerta.aluno.numero,
          formatarFrequencia(alerta.frequencia),
        )
      : alerta.descricao.length > 80
        ? `${alerta.descricao.slice(0, 77)}…`
        : alerta.descricao;

  return (
    <li className={`lista-regua__item alertas__item alertas__item--${alerta.severidade}`}>
      <span className={`selo ${alerta.severidade === 'alta' ? 'selo--atencao' : ''}`}>
        {alerta.severidade === 'alta' ? 'Alta' : 'Média'}
        <span className="so-leitor"> prioridade</span>
      </span>
      <span className="alertas__texto">{texto}</span>
    </li>
  );
}
