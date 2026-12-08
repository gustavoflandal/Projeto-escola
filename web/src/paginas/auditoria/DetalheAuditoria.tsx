import { Link, useLocation, useParams } from 'react-router-dom';
import { obterRegistro, type DetalheRegistro } from '../../api/auditoria';
import { ErroApi } from '../../api/cliente';
import { mensagemDoErro } from '../../api/erros';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { Tabela } from '../../componentes/dados/Tabela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import {
  ROTULO_ACAO,
  ROTULO_CADEIA_REGISTRO,
  TEXTOS_AUDITORIA as T,
  rotuloEntidade,
} from '../../auditoria/textos';
import '../../auditoria/Auditoria.css';
import { formatarMomento } from '../../util/formato';
import { BotaoCopiar } from './BotaoCopiar';
import { compararEstados } from './compararEstados';

/** /auditoria/:id: um registro, com o estado antes e depois (contrato M7b, 9.3). */
export function DetalheAuditoria() {
  const { id = '' } = useParams();
  const local = useLocation();
  const estado = local.state as { busca?: string } | null;
  const voltarPara = `/auditoria${estado?.busca ?? ''}`;
  const recurso = useRecurso(`auditoria:registro:${id}`, () => obterRegistro(id));
  const r = recurso.dados;
  const naoEncontrado = recurso.erro instanceof ErroApi && recurso.erro.status === 404;

  return (
    <main className="conteudo">
      <div className="pagina-cabecalho">
        <div className="pagina-cabecalho__texto">
          <h1>{T.detalheTitulo}</h1>
        </div>
        <Link to={voltarPara} className="botao botao--secundario">
          {T.voltar}
        </Link>
      </div>
      {recurso.erro !== undefined && (
        <EstadoTela
          estado="erro"
          titulo={naoEncontrado ? T.naoEncontrado : T.erroTitulo}
          acao={
            naoEncontrado ? undefined : (
              <button
                type="button"
                className="botao botao--secundario"
                onClick={recurso.recarregar}
              >
                {T.tentarDeNovo}
              </button>
            )
          }
        >
          {naoEncontrado ? undefined : mensagemDoErro(recurso.erro)}
        </EstadoTela>
      )}
      {recurso.erro === undefined && !r && (
        <EstadoTela estado="carregando">{T.carregando}</EstadoTela>
      )}
      {r && <ConteudoDetalhe r={r} />}
    </main>
  );
}

function nomeDoUsuario(r: DetalheRegistro): string {
  if (!r.usuario) return T.semUsuario;
  return `${r.usuario.nome}${r.usuario.ativo ? '' : T.usuarioInativo}`;
}

function ConteudoDetalhe({ r }: { r: DetalheRegistro }) {
  const objeto = rotuloEntidade(r.entidade);
  const comparados = compararEstados(r.valorAnterior, r.valorNovo);
  const mostraAntes = comparados.modo === 'comparacao' || comparados.modo === 'exclusao';
  const mostraDepois = comparados.modo === 'comparacao' || comparados.modo === 'cadastro';
  const soParametros =
    comparados.modo === 'cadastro' && ['acesso', 'impressao', 'exportacao'].includes(r.acao);

  return (
    <>
      <section className="secao cartao" aria-labelledby="det-cab">
        <h2 id="det-cab">{T.detalheCabecalho}</h2>
        <dl className="auditoria-detalhe-grade">
          <dt>{T.rotuloData}</dt>
          <dd>{formatarMomento(r.ocorridoEm)}</dd>
          <dt>{T.rotuloUsuario}</dt>
          <dd>{nomeDoUsuario(r)}</dd>
          <dt>{T.rotuloTela}</dt>
          <dd>{r.tela.rotulo}</dd>
          <dt>{T.rotuloAcao}</dt>
          <dd>{ROTULO_ACAO[r.acao]}</dd>
          <dt>{T.rotuloObjeto}</dt>
          <dd>{objeto}</dd>
          {r.alunos.length > 0 && (
            <>
              <dt>{T.detalheAlunos}</dt>
              <dd>{r.alunos.map((a) => a.nome ?? T.alunoNaoEncontrado).join(', ')}</dd>
            </>
          )}
        </dl>
      </section>

      <section className="secao cartao" aria-labelledby="det-origem">
        <h2 id="det-origem">{T.detalheOrigem}</h2>
        <dl className="auditoria-detalhe-grade">
          <dt>{T.rotuloDispositivo}</dt>
          <dd className="auditoria-codigo">{r.dispositivo ?? T.naoInformado}</dd>
          <dt>{T.rotuloIp}</dt>
          <dd>{r.ip ?? T.naoInformado}</dd>
          <dt>{T.rotuloNavegador}</dt>
          <dd>{r.navegador ?? T.naoInformado}</dd>
        </dl>
      </section>

      <section className="secao" aria-labelledby="det-estados">
        <h2 id="det-estados">{soParametros ? T.parametrosGravados : `${T.antes} / ${T.depois}`}</h2>
        {comparados.modo === 'nenhum' ? (
          <p>{T.semEstados}</p>
        ) : (
          <Tabela legenda={T.estadosLegenda} legendaOculta className="auditoria-estados">
            <thead>
              <tr>
                <th scope="col">{T.colCampo}</th>
                {mostraAntes && <th scope="col">{T.antes}</th>}
                {mostraDepois && (
                  <th scope="col">{soParametros ? T.parametrosGravados : T.depois}</th>
                )}
              </tr>
            </thead>
            <tbody>
              {comparados.linhas.map((l) => (
                <tr key={l.campo} className={l.alterado ? 'auditoria-campo--alterado' : undefined}>
                  <th scope="row">
                    {l.campo}
                    {l.alterado && (
                      <span className="auditoria-marca-alterado">{T.campoAlterado}</span>
                    )}
                  </th>
                  {mostraAntes && (
                    <td className="auditoria-valor">
                      {l.antes ?? (comparados.modo === 'comparacao' ? T.naoHavia : '—')}
                    </td>
                  )}
                  {mostraDepois && (
                    <td className="auditoria-valor">
                      {l.depois ?? (comparados.modo === 'comparacao' ? T.removido : '—')}
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </Tabela>
        )}
      </section>

      <section className="secao cartao" aria-labelledby="det-integridade">
        <h2 id="det-integridade">{T.detalheIntegridade}</h2>
        <dl className="auditoria-detalhe-grade">
          <dt>{T.rotuloCadeia}</dt>
          <dd>{ROTULO_CADEIA_REGISTRO[r.selagem.cadeia]}</dd>
          <dt>{T.rotuloSequencia}</dt>
          <dd>
            {r.selagem.selado && r.selagem.sequencia !== null
              ? T.selado(r.selagem.sequencia)
              : T.seloAguardando}
          </dd>
          {r.selagem.selado && r.selagem.chave && (
            <>
              <dt>{T.rotuloChave}</dt>
              <dd>
                <span className="auditoria-codigo">{r.selagem.chave}</span>{' '}
                <BotaoCopiar texto={r.selagem.chave} rotulo={T.rotuloChave} />
              </dd>
            </>
          )}
          {r.selagem.seladaEm && (
            <>
              <dt>{T.rotuloSelagem}</dt>
              <dd>{formatarMomento(r.selagem.seladaEm)}</dd>
            </>
          )}
        </dl>
      </section>
    </>
  );
}
