import { useState } from 'react';
import { Link } from 'react-router-dom';
import {
  verificarIntegridade,
  type PontoDeQuebra,
  type Verificacao,
  type VerificacaoCadeia,
} from '../../api/auditoria';
import { ErroApi } from '../../api/cliente';
import { mensagemDoErro } from '../../api/erros';
import { AvisoErro } from '../../componentes/formulario/Partes';
import {
  FRASE_MOTIVO,
  ROTULO_CADEIA,
  ROTULO_SITUACAO,
  TEXTOS_AUDITORIA as T,
} from '../../auditoria/textos';
import '../../auditoria/Auditoria.css';
import { formatarMomento } from '../../util/formato';
import { BotaoCopiar } from './BotaoCopiar';

type Estado =
  | { fase: 'parado' }
  | { fase: 'verificando' }
  | { fase: 'pronto'; resultado: Verificacao }
  | { fase: 'erro'; mensagem: string };

/** Auditoria › Integridade: botão "Verificar agora" e um cartão por cadeia (contrato M7b, 9.4). */
export function IntegridadeAuditoria() {
  const [estado, setEstado] = useState<Estado>({ fase: 'parado' });

  async function verificar() {
    if (estado.fase === 'verificando') return;
    setEstado({ fase: 'verificando' });
    try {
      setEstado({ fase: 'pronto', resultado: await verificarIntegridade() });
    } catch (causa) {
      const conflito = causa instanceof ErroApi && causa.status === 409;
      setEstado({
        fase: 'erro',
        mensagem: conflito ? T.conflitoVerificacao : mensagemDoErro(causa),
      });
    }
  }

  const ocupado = estado.fase === 'verificando';
  return (
    <section className="secao" aria-labelledby="titulo-integridade">
      <h2 id="titulo-integridade">{T.abaIntegridade}</h2>
      <p className="admin-apoio">{T.integridadeIntro}</p>
      <div className="acoes">
        <button
          type="button"
          className="botao botao--primario"
          aria-disabled={ocupado ? true : undefined}
          onClick={() => void verificar()}
        >
          {T.verificarAgora}
        </button>
      </div>
      <div aria-live="polite">
        {ocupado && <p className="aviso aviso--info">{T.verificando}</p>}
      </div>
      {estado.fase === 'erro' && <AvisoErro>{estado.mensagem}</AvisoErro>}
      {estado.fase === 'pronto' && <Resultado resultado={estado.resultado} />}
    </section>
  );
}

function Resultado({ resultado }: { resultado: Verificacao }) {
  const atencaoGeral: string[] = [];
  if (resultado.segredoDeDesenvolvimento) atencaoGeral.push(T.atencaoSegredoDev);
  if (resultado.fila.descartadosDesdePartida > 0) {
    atencaoGeral.push(T.atencaoFila(resultado.fila.descartadosDesdePartida));
  }

  return (
    <div className="secao" role="region" aria-label="Resultado da verificação">
      <p className="texto-secundario">
        {T.verificadaEm(formatarMomento(resultado.verificadaEm), resultado.duracaoMs)}
      </p>
      {atencaoGeral.length > 0 && (
        <div className="aviso aviso--atencao">
          <p>
            <strong>{T.atencaoTitulo}</strong>
          </p>
          <ul>
            {atencaoGeral.map((texto) => (
              <li key={texto}>{texto}</li>
            ))}
          </ul>
        </div>
      )}
      <div className="auditoria-cadeias">
        {resultado.cadeias.map((c) => (
          <CartaoCadeia key={c.cadeia} cadeia={c} />
        ))}
      </div>
    </div>
  );
}

function IconeSituacao({ situacao }: { situacao: VerificacaoCadeia['situacao'] }) {
  // O ícone reforça o texto; nunca o substitui.
  const desenho =
    situacao === 'integra' ? (
      <path d="M3 8.5l3.2 3.2L13 5" fill="none" stroke="currentColor" strokeWidth="2" />
    ) : situacao === 'atencao' ? (
      <path
        d="M8 2l6.5 11.5h-13zM8 6.5v3M8 11v.5"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.6"
      />
    ) : (
      <path d="M4 4l8 8M12 4l-8 8" fill="none" stroke="currentColor" strokeWidth="2" />
    );
  return (
    <svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16">
      {desenho}
    </svg>
  );
}

function ItemOcorrencia({ ponto }: { ponto: PontoDeQuebra }) {
  return (
    <li>
      {T.quebraEm(ponto.sequencia, formatarMomento(ponto.ocorridoEm), FRASE_MOTIVO[ponto.motivo])}{' '}
      <Link to={`/auditoria/${ponto.registroId}`}>{T.verRegistro}</Link>
    </li>
  );
}

function CartaoCadeia({ cadeia: c }: { cadeia: VerificacaoCadeia }) {
  const atencao: string[] = [];
  if (c.selagemAtrasada) atencao.push(T.atencaoSelagem(c.pendentesSelagem));
  if (c.registrosNaParticaoPadrao > 0) {
    atencao.push(T.atencaoParticao(c.registrosNaParticaoPadrao));
  }
  if (c.segredoDiferente) atencao.push(T.atencaoSegredoDiferente);
  const outras = c.ocorrencias.filter((o) => o.registroId !== c.quebra?.registroId);
  const omitidas = c.totalOcorrencias - c.ocorrencias.length;

  return (
    <article
      className={`cartao auditoria-cadeia auditoria-cadeia--${c.situacao}`}
      aria-label={ROTULO_CADEIA[c.cadeia]}
    >
      <h3>{ROTULO_CADEIA[c.cadeia]}</h3>
      <p className="auditoria-situacao">
        <IconeSituacao situacao={c.situacao} />
        <span>{ROTULO_SITUACAO[c.situacao]}</span>
      </p>

      {c.verificados === 0 && !c.quebra ? (
        <p>{T.cadeiaVazia}</p>
      ) : (
        <p>{T.integraResumo(c.verificados, c.primeiraSequencia, c.ultimaSequencia)}</p>
      )}

      {c.quebra && (
        <div>
          <p>{T.integraAte(c.integraAte)}</p>
          <ul>
            <ItemOcorrencia ponto={c.quebra} />
          </ul>
        </div>
      )}
      {outras.length > 0 && (
        <div>
          <p>
            <strong>{T.outrasOcorrencias}</strong>
          </p>
          <ul>
            {outras.map((o) => (
              <ItemOcorrencia key={`${o.registroId}-${o.motivo}`} ponto={o} />
            ))}
          </ul>
          {omitidas > 0 && <p className="texto-secundario">{T.ocorrenciasOmitidas(omitidas)}</p>}
        </div>
      )}

      {c.cortes.map((corte) => {
        const de = Math.min(...corte.faixas.map((f) => f.de));
        const ate = Math.max(...corte.faixas.map((f) => f.ate));
        return <p key={corte.registroId}>{T.corteTexto(corte.quantidade, de, ate)}</p>;
      })}

      {atencao.length > 0 && (
        <div className="aviso aviso--atencao">
          <ul>
            {atencao.map((t) => (
              <li key={t}>{t}</li>
            ))}
          </ul>
        </div>
      )}
      {c.pendentesSelagem > 0 && !c.selagemAtrasada && (
        <p className="texto-secundario">{T.pendentes(c.pendentesSelagem)}</p>
      )}

      {c.cabeca && (
        <div>
          <p className="auditoria-codigo">{T.cabeca(c.cabeca.sequencia, c.cabeca.chaveResumo)}</p>
          <div className="acoes">
            <BotaoCopiar texto={c.cabeca.chaveResumo} rotulo={ROTULO_CADEIA[c.cadeia]} />
          </div>
          <p className="texto-secundario">{T.cabecaApoio}</p>
        </div>
      )}
    </article>
  );
}
