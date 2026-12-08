import { useState } from 'react';
import { mensagemM3 } from '../../api/erros';
import {
  consultarPendenciasFechamento,
  desativarObjetivo,
  fecharPeriodo,
  reabrirPeriodo,
} from '../../api/objetivos';
import { gravarAvaliacoes } from '../../api/avaliacoes';
import type { PendenciaObjetivo } from '../../api/tipos';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { useSessao } from '../../sessao/useSessao';
import { formatarMomento } from '../../util/formato';
import './Objetivos.css';

interface Props {
  turmaId: string;
  periodoId: string;
  disciplinaId: string;
  onFechado: () => void;
  onReopenido: () => void;
}

/** Painel de fechamento de bimestre (RN-05, H-503). */
export function PainelFechamento({
  turmaId,
  periodoId,
  disciplinaId,
  onFechado,
  onReopenido,
}: Props) {
  const { usuario } = useSessao();
  const podeReabrir = usuario?.perfil === 'coordenacao' || usuario?.perfil === 'administrador';

  const recurso = useRecurso(
    `fechamento:${turmaId}:${periodoId}:${disciplinaId}`,
    () => consultarPendenciasFechamento(turmaId, periodoId, disciplinaId),
  );

  const [fechando, setFechando] = useState(false);
  const [reabrindo, setReabrindo] = useState(false);
  const [erroAcao, setErroAcao] = useState<string | null>(null);
  const [tratandoId, setTratandoId] = useState<string | null>(null);

  if (recurso.erro) {
    return (
      <div className="painel-fechamento">
        <EstadoTela
          estado="erro"
          titulo="Não foi possível carregar as pendências"
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              Tentar de novo
            </button>
          }
        >
          {mensagemM3(recurso.erro, 'Não foi possível carregar as pendências.')}
        </EstadoTela>
      </div>
    );
  }

  if (recurso.carregando || !recurso.dados) {
    return (
      <div className="painel-fechamento">
        <EstadoTela estado="carregando">Verificando pendências…</EstadoTela>
      </div>
    );
  }

  const dados = recurso.dados;

  if (dados.situacao === 'fechado') {
    return (
      <div className="painel-fechamento">
        <p className="aviso-encerrado" role="status">
          Bimestre encerrado em {formatarMomento(dados.fechadoEm ?? null)} por{' '}
          {dados.fechadoPor?.nome ?? 'usuário desconhecido'}.
        </p>
        {podeReabrir && dados.id && (
          <div className="painel-fechamento__acoes">
            <button
              type="button"
              className="botao botao--secundario"
              disabled={reabrindo}
              onClick={() => void aoReabrir(dados.id ?? '')}
            >
              {reabrindo ? 'Reabrindo…' : 'Reabrir bimestre'}
            </button>
            {erroAcao && (
              <p className="aviso aviso--erro" role="alert">
                {erroAcao}
              </p>
            )}
          </div>
        )}
      </div>
    );
  }

  const pendencias = dados.pendenciasNAV;
  const temPendencias = pendencias.length > 0;

  async function aoDesativar(objId: string) {
    setTratandoId(objId);
    setErroAcao(null);
    try {
      await desativarObjetivo(objId);
      recurso.recarregar();
    } catch (err) {
      setErroAcao(mensagemM3(err));
    } finally {
      setTratandoId(null);
    }
  }

  async function aoMarcarNA(pendencia: PendenciaObjetivo) {
    setTratandoId(pendencia.objetivoId);
    setErroAcao(null);
    try {
      const alteracoes = pendencia.alunosNAV.map((a) => ({
        objetivoTurmaId: pendencia.objetivoId,
        alunoId: a.id,
        estado: 'NA' as const,
      }));
      await gravarAvaliacoes(turmaId, disciplinaId, periodoId, alteracoes);
      recurso.recarregar();
    } catch (err) {
      setErroAcao(mensagemM3(err));
    } finally {
      setTratandoId(null);
    }
  }

  async function aoFechar() {
    setFechando(true);
    setErroAcao(null);
    try {
      await fecharPeriodo(turmaId, periodoId, disciplinaId);
      onFechado();
    } catch (err) {
      setErroAcao(mensagemM3(err));
    } finally {
      setFechando(false);
    }
  }

  async function aoReabrir(fechamentoId: string) {
    setReabrindo(true);
    setErroAcao(null);
    try {
      await reabrirPeriodo(turmaId, fechamentoId);
      onReopenido();
    } catch (err) {
      setErroAcao(mensagemM3(err));
    } finally {
      setReabrindo(false);
    }
  }

  return (
    <div className="painel-fechamento">
      <h2 className="painel-fechamento__titulo">Encerrar bimestre</h2>

      <dl className="painel-fechamento__resumo">
        <div>
          <dt>Objetivos cadastrados:</dt>
          <dd>
            <span>{dados.totais.cadastrados}</span>
          </dd>
        </div>
        <div>
          <dt>Avaliados:</dt>
          <dd>
            <span>{dados.totais.avaliados}</span>
          </dd>
        </div>
        <div>
          <dt>Com NAV:</dt>
          <dd>
            <span>{dados.totais.comNAV}</span>
          </dd>
        </div>
      </dl>

      {temPendencias ? (
        <>
          <p className="texto-secundario">
            Ainda há {pendencias.length}{' '}
            {pendencias.length === 1 ? 'objetivo com aluno' : 'objetivos com alunos'} não avaliados
            (NAV). Resolva as pendências abaixo antes de encerrar.
          </p>

          <ul className="painel-fechamento__pendencias" aria-label="Pendências NAV">
            {pendencias.map((p) => (
              <li key={p.objetivoId} className="pendencia-item">
                <div className="pendencia-item__cabecalho">
                  <p className="pendencia-item__descricao">{p.descricao}</p>
                </div>

                <ul className="pendencia-item__alunos" aria-label="Alunos com NAV">
                  {p.alunosNAV.map((a) => (
                    <li key={a.id} className="pendencia-item__aluno">
                      <span className="pendencia-item__aluno-num">{a.numero}</span>
                      <span>{a.nome}</span>
                    </li>
                  ))}
                </ul>

                <div className="pendencia-item__acoes">
                  <button
                    type="button"
                    className="botao botao--secundario"
                    disabled={tratandoId === p.objetivoId}
                    onClick={() => void aoDesativar(p.objetivoId)}
                  >
                    {tratandoId === p.objetivoId ? 'Aguarde…' : 'Desativar objetivo'}
                  </button>
                  <button
                    type="button"
                    className="botao botao--secundario"
                    disabled={tratandoId === p.objetivoId}
                    onClick={() => void aoMarcarNA(p)}
                  >
                    {tratandoId === p.objetivoId ? 'Aguarde…' : 'Marcar todos como NA'}
                  </button>
                </div>
              </li>
            ))}
          </ul>
        </>
      ) : (
        <p className="aviso aviso--info" role="status">
          Nenhuma pendência. Todos os objetivos foram avaliados.
        </p>
      )}

      {erroAcao && (
        <p className="aviso aviso--erro" role="alert">
          {erroAcao}
        </p>
      )}

      <div className="painel-fechamento__acoes">
        <button
          type="button"
          className="botao"
          disabled={temPendencias || fechando}
          aria-disabled={temPendencias || fechando ? true : undefined}
          onClick={() => void aoFechar()}
        >
          {fechando ? 'Encerrando…' : 'Confirmar encerramento'}
        </button>
      </div>
    </div>
  );
}
