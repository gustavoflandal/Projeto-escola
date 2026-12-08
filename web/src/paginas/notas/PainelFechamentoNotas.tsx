import { useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { mensagemM3 } from '../../api/erros';
import { gravarNotas, type PendenciaNota } from '../../api/notas';
import { consultarPendenciasFechamento, fecharPeriodo, reabrirPeriodo } from '../../api/objetivos';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { useSessao } from '../../sessao/useSessao';
import { formatarMomento } from '../../util/formato';
import '../objetivos/Objetivos.css';
import { T_FECHAMENTO_NOTAS as T } from './textos';

interface Props {
  turmaId: string;
  periodoId: string;
  disciplinaId: string;
  /** O fechamento ou uma ação mudou os dados: a grade deve ser carregada de novo. */
  aoAlterar: () => void;
}

const nomeDoInstrumento = (p: PendenciaNota) => p.referencia || p.descricao;

/**
 * Fechamento por notas (RN-05, contrato M9 3.8 e 10.3): a lista de pendências de nota por instrumento,
 * com os atalhos "Marcar ausente" e "Dispensar" por aluno. Fechar exige nota, ausência ou dispensa
 * (provisório D-88); numa prova com política "zero", marcar ausente pede confirmação.
 */
export function PainelFechamentoNotas({ turmaId, periodoId, disciplinaId, aoAlterar }: Props) {
  const { usuario } = useSessao();
  const { search } = useLocation();
  const podeReabrir = usuario?.perfil === 'coordenacao' || usuario?.perfil === 'administrador';
  const recurso = useRecurso(`fechamento-notas:${turmaId}:${periodoId}:${disciplinaId}`, () =>
    consultarPendenciasFechamento(turmaId, periodoId, disciplinaId),
  );
  const [ocupado, setOcupado] = useState<'fechando' | 'reabrindo' | null>(null);
  const [erroAcao, setErroAcao] = useState<string | null>(null);

  if (recurso.erro) {
    return (
      <div className="painel-fechamento">
        <EstadoTela
          estado="erro"
          titulo={T.erroTitulo}
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              {T.tentarDeNovo}
            </button>
          }
        >
          {mensagemM3(recurso.erro, T.erroTitulo)}
        </EstadoTela>
      </div>
    );
  }
  if (recurso.carregando || !recurso.dados) {
    return (
      <div className="painel-fechamento">
        <EstadoTela estado="carregando">{T.carregando}</EstadoTela>
      </div>
    );
  }
  const dados = recurso.dados;

  async function reabrir(fechamentoId: string) {
    setOcupado('reabrindo');
    setErroAcao(null);
    try {
      await reabrirPeriodo(turmaId, fechamentoId);
      aoAlterar();
      recurso.recarregar();
    } catch (causa) {
      setErroAcao(mensagemM3(causa));
    } finally {
      setOcupado(null);
    }
  }

  if (dados.situacao === 'fechado') {
    return (
      <div className="painel-fechamento">
        <p className="aviso-encerrado" role="status">
          {T.fechado(formatarMomento(dados.fechadoEm ?? null), dados.fechadoPor?.nome ?? '—')}
        </p>
        {podeReabrir && dados.id && (
          <div className="painel-fechamento__acoes">
            <button
              type="button"
              className="botao botao--secundario"
              aria-disabled={ocupado ? true : undefined}
              onClick={() => void reabrir(dados.id ?? '')}
            >
              {ocupado === 'reabrindo' ? T.reabrindo : T.reabrir}
            </button>
          </div>
        )}
        {erroAcao && (
          <p className="aviso aviso--erro" role="alert">
            {erroAcao}
          </p>
        )}
      </div>
    );
  }

  const pendencias = dados.pendenciasNotas ?? [];
  const totalPendentes = pendencias.reduce((soma, p) => soma + p.alunos.length, 0);
  const comNAV = dados.pendenciasNAV.length > 0;
  const semNota = dados.instrumentosSemNota ?? [];
  const bloqueado = pendencias.length > 0 || comNAV;

  async function lancar(p: PendenciaNota, alunoId: string, tipo: 'ausente' | 'dispensado') {
    setErroAcao(null);
    try {
      await gravarNotas(
        turmaId,
        disciplinaId,
        periodoId,
        [
          tipo === 'ausente'
            ? { instrumentoId: p.instrumentoId, alunoId, ausente: true }
            : { instrumentoId: p.instrumentoId, alunoId, dispensado: true },
        ],
      );
      aoAlterar();
      recurso.recarregar();
      return true;
    } catch (causa) {
      setErroAcao(mensagemM3(causa));
      return false;
    }
  }

  async function fechar() {
    setOcupado('fechando');
    setErroAcao(null);
    try {
      await fecharPeriodo(turmaId, periodoId, disciplinaId);
      aoAlterar();
      recurso.recarregar();
    } catch (causa) {
      setErroAcao(mensagemM3(causa));
      recurso.recarregar();
    } finally {
      setOcupado(null);
    }
  }

  return (
    <div className="painel-fechamento">
      <h2 className="painel-fechamento__titulo">{T.titulo}</h2>

      {pendencias.length > 0 ? (
        <>
          <p className="texto-secundario">
            {T.resumo(totalPendentes)}. {T.intro}
          </p>
          <ul className="painel-fechamento__pendencias" aria-label={T.listaAria}>
            {pendencias.map((p) => {
              const nome = nomeDoInstrumento(p);
              return (
                <li key={p.instrumentoId} className="pendencia-item">
                  <div className="pendencia-item__cabecalho">
                    <p className="pendencia-item__descricao">
                      {p.referencia ? `${p.referencia} — ${p.descricao}` : p.descricao}
                    </p>
                  </div>
                  <ul className="pendencia-item__alunos" aria-label={T.alunosAria(nome)}>
                    {p.alunos.map((a) => (
                      <li key={a.id} className="pendencia-item__aluno pendencia-nota__aluno">
                        <span className="pendencia-item__aluno-num">{a.numero}</span>
                        <span>{a.nome}</span>
                        <span className="pendencia-nota__acoes">
                          {p.politicaAusencia === 'zero' ? (
                            <Confirmacao
                              rotulo={T.marcarAusente}
                              rotuloAcessivel={T.marcarAusenteAria(a.nome, nome)}
                              pergunta={T.confirmaAusenciaZero(a.nome)}
                              textoConfirmar={T.confirmar}
                              textoConfirmando={T.confirmando}
                              aoConfirmar={() => lancar(p, a.id, 'ausente')}
                            />
                          ) : (
                            <button
                              type="button"
                              className="botao botao--secundario"
                              aria-label={T.marcarAusenteAria(a.nome, nome)}
                              onClick={() => void lancar(p, a.id, 'ausente')}
                            >
                              {T.marcarAusente}
                            </button>
                          )}
                          <button
                            type="button"
                            className="botao botao--secundario"
                            aria-label={T.dispensarAria(a.nome, nome)}
                            onClick={() => void lancar(p, a.id, 'dispensado')}
                          >
                            {T.dispensar}
                          </button>
                        </span>
                      </li>
                    ))}
                  </ul>
                </li>
              );
            })}
          </ul>
        </>
      ) : (
        <p className="aviso aviso--info" role="status">
          {T.nenhuma}
        </p>
      )}

      {comNAV && (
        <p className="aviso aviso--atencao" role="status">
          {T.comNAV}{' '}
          <Link to={{ pathname: '/avaliacao', search }}>{T.irParaObjetivos}</Link>
        </p>
      )}
      {semNota.length > 0 && <p className="texto-secundario">{T.semNota(semNota.length)}</p>}

      {erroAcao && (
        <p className="aviso aviso--erro" role="alert">
          {erroAcao}
        </p>
      )}

      <div className="painel-fechamento__acoes">
        <button
          type="button"
          className="botao"
          aria-disabled={bloqueado || ocupado ? true : undefined}
          onClick={() => {
            if (!bloqueado && !ocupado) void fechar();
          }}
        >
          {ocupado === 'fechando' ? T.encerrando : T.encerrar}
        </button>
      </div>
    </div>
  );
}
