import { Link, useSearchParams } from 'react-router-dom';
import { listarPendencias } from '../../api/chamada';
import { mensagemM2 } from '../../api/erros';
import type { Pendencia } from '../../api/tipos';
import { Paginacao } from '../../componentes/dados/Paginacao';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { totalDePaginas, usePaginaNaUrl } from '../../componentes/dados/usePaginaNaUrl';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { useContextoSelecao } from '../../componentes/contexto/useContextoSelecao';
import { useSessao } from '../../sessao/useSessao';
import { diaDaSemana, formatarData } from '../../util/formato';
import { rotuloAula } from '../chamada/rotulos';
import { PainelAlertas } from './PainelAlertas';
import './Painel.css';
import './PainelAlertas.css';

const ID_TITULO = 'pendencias-titulo';

/** Painel inicial (H-209): aulas sem chamada ou sem conteúdo, com atalhos. */
export function PaginaPainel() {
  const { usuario, turmas } = useSessao();
  const { selecao } = useContextoSelecao();
  return (
    <main className="conteudo">
      <header className="pagina-cabecalho">
        <div className="pagina-cabecalho__texto">
          <h1>Painel</h1>
          {usuario && <p className="pagina-cabecalho__subtitulo">Olá, {usuario.nome}.</p>}
        </div>
      </header>
      <PainelAlertas turmaId={selecao.turma ?? null} />
      {turmas.length > 0 ? (
        <Pendencias />
      ) : (
        <EstadoTela estado="vazio" titulo="Você ainda não tem turma vinculada">
          Peça à coordenação ou à administração para vincular você a uma turma.
        </EstadoTela>
      )}
    </main>
  );
}

function Pendencias() {
  const [pagina, definirPagina] = usePaginaNaUrl();
  const recurso = useRecurso(`pendencias:${pagina}`, () => listarPendencias({ pagina }), {
    manterAnterior: true,
  });
  const dados = recurso.dados;
  const total = dados?.total ?? 0;

  return (
    <section className="secao" aria-labelledby={ID_TITULO}>
      <h2 id={ID_TITULO} tabIndex={-1}>
        Pendências
      </h2>
      <p className="texto-secundario texto-leitura">
        Aulas até hoje sem chamada lançada ou sem conteúdo aplicado, da mais recente para a mais
        antiga.
      </p>
      {recurso.erro && !dados ? (
        <EstadoTela
          estado="erro"
          titulo="Não foi possível carregar as pendências"
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              Tentar de novo
            </button>
          }
        >
          {mensagemM2(recurso.erro)}
        </EstadoTela>
      ) : recurso.carregando && !dados ? (
        <EstadoTela estado="carregando">Carregando pendências…</EstadoTela>
      ) : null}
      {dados && total === 0 && (
        <EstadoTela estado="vazio" titulo="Tudo em dia">
          Nenhuma pendência: chamadas e conteúdos em dia.
        </EstadoTela>
      )}
      {dados && total > 0 && (
        <p className="texto-secundario" aria-live="polite">
          {total === 1 ? '1 aula pendente.' : `${total} aulas pendentes.`}
        </p>
      )}
      <ul className="lista-regua pendencias">
        {(dados?.itens ?? []).map((p) => (
          <ItemPendencia
            key={`${p.turma.id}-${p.data}-${p.ordem}`}
            pendencia={p}
          />
        ))}
      </ul>
      {dados && (
        <Paginacao
          rotulo="pendências"
          pagina={pagina}
          totalPaginas={totalDePaginas(total, dados.tamanhoPagina || undefined)}
          totalItens={total}
          nomeItens="aulas"
          aoMudar={definirPagina}
          idInicioLista={ID_TITULO}
        />
      )}
    </section>
  );
}

function ItemPendencia({ pendencia: p }: { pendencia: Pendencia }) {
  const [params] = useSearchParams();
  const quando = `${diaDaSemana(p.data)}, ${formatarData(p.data)}`;
  const aula = p.disciplina ? ` · ${rotuloAula(p)}` : '';
  const descricao = `${p.turma.nome}, ${formatarData(p.data)}${aula}`;

  function busca(extras: Record<string, string>): string {
    const novos = new URLSearchParams(params);
    novos.delete('pagina');
    novos.set('turma', p.turma.id);
    for (const [chave, valor] of Object.entries(extras)) novos.set(chave, valor);
    return `?${novos.toString()}`;
  }

  return (
    <li className="lista-regua__item pendencia">
      <h3 className="pendencia__titulo">
        {p.turma.nome} · {quando}
        {aula}
      </h3>
      <p className="agrupar">
        {p.semChamada && <span className="selo selo--atencao">Chamada não lançada</span>}
        {p.semConteudo && p.temConteudoProgramado && <span className="selo selo--atencao">Conteúdo pendente</span>}
      </p>
      <p className="acoes">
        {p.semChamada && (
          <Link
            className="botao botao--primario"
            aria-label={`Fazer a chamada: ${descricao}`}
            to={{
              pathname: '/chamada',
              search: busca({ data: p.data, aula: String(p.ordem) }),
            }}
          >
            Fazer a chamada
          </Link>
        )}
        {p.semConteudo && (
          <Link
            className={p.semChamada ? 'botao botao--secundario' : 'botao botao--primario'}
            aria-label={`Registrar o conteúdo: ${descricao}`}
            to={{ pathname: '/aplicar', search: busca({ data: p.data }) }}
          >
            Registrar o conteúdo
          </Link>
        )}
      </p>
    </li>
  );
}
