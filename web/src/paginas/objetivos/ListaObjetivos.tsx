import { useEffect, useRef, useState } from 'react';
import { listarConteudos } from '../../api/chamada';
import { mensagemM3 } from '../../api/erros';
import {
  criarObjetivos,
  desativarObjetivo,
  editarObjetivo,
  reativarObjetivo,
} from '../../api/objetivos';
import type { GradeObjetivos, NumeroPeriodo, ObjetivoTurma, RegistroConteudo } from '../../api/tipos';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { diaDaSemana, formatarData, formatarMomento } from '../../util/formato';
import { PainelFechamento } from './PainelFechamento';
import './Objetivos.css';

interface Props {
  turmaId: string;
  periodo: NumeroPeriodo;
  periodoId: string;
  disciplinaId: string;
  dados: GradeObjetivos;
  onRecarregar: () => void;
}

/** Lista de objetivos com CRUD inline (H-301 a H-306). */
export function ListaObjetivos({ turmaId, periodo, periodoId, disciplinaId, dados, onRecarregar }: Props) {
  const fechado = dados.fechamento?.situacao === 'fechado';
  const [painelFechamentoAberto, setPainelFechamentoAberto] = useState(false);
  const [conteudoSelecionado, setConteudoSelecionado] = useState('');

  const conteudos = useRecurso(`conteudos-obj:${turmaId}:${periodo}:${disciplinaId}`, () =>
    listarConteudos(turmaId, { periodo, disciplinaId }),
  );

  function conteudoAtual(): RegistroConteudo | null {
    if (!conteudos.dados || !conteudoSelecionado) return null;
    const [data, ordemStr] = conteudoSelecionado.split(':');
    return conteudos.dados.find((c) => c.data === data && c.ordem === Number(ordemStr)) ?? null;
  }

  const conteudo = conteudoAtual();
  const objetivosFiltrados = conteudo
    ? dados.objetivos.filter((obj) => conteudo.objetivoIds.includes(obj.id))
    : [];

  function aoRecarregar() {
    conteudos.recarregar();
    onRecarregar();
  }

  return (
    <div className="secao">
      {fechado && (
        <p className="aviso-encerrado" role="status">
          Bimestre encerrado em {formatarMomento(dados.fechamento?.fechadoEm ?? null)} por{' '}
          {dados.fechamento?.fechadoPor?.nome ?? 'usuário desconhecido'}. Lista em leitura.
        </p>
      )}

      <div className="secao__cabecalho">
        <div className="objetivos__totais">
          <div>
            Objetivos ativos: <span>{dados.totais.ativos}</span>
          </div>
          <div>
            Total: <span>{dados.totais.cadastrados}</span>
          </div>
        </div>
        {!fechado && (
          <button
            type="button"
            className="botao botao--secundario"
            aria-expanded={painelFechamentoAberto}
            onClick={() => setPainelFechamentoAberto((a) => !a)}
          >
            {painelFechamentoAberto ? 'Fechar painel' : 'Encerrar bimestre'}
          </button>
        )}
      </div>

      {painelFechamentoAberto && !fechado && (
        <PainelFechamento
          turmaId={turmaId}
          periodoId={periodoId}
          disciplinaId={disciplinaId}
          onFechado={() => {
            setPainelFechamentoAberto(false);
            onRecarregar();
          }}
          onReopenido={onRecarregar}
        />
      )}

      <div className="campo">
        <label htmlFor="obj-conteudo" className="campo__rotulo">Conteúdo</label>
        {conteudos.erro ? (
          <p className="aviso aviso--erro" role="alert">
            Não foi possível carregar os conteúdos.{' '}
            <button type="button" className="botao botao--link" onClick={conteudos.recarregar}>
              Tentar de novo
            </button>
          </p>
        ) : conteudos.carregando || !conteudos.dados ? (
          <p className="texto-secundario">Carregando conteúdos…</p>
        ) : conteudos.dados.length === 0 ? (
          <p className="texto-secundario">
            Nenhum conteúdo registrado neste bimestre. Registre o conteúdo das aulas primeiro.
          </p>
        ) : (
          <select
            id="obj-conteudo"
            className="campo__controle"
            value={conteudoSelecionado}
            onChange={(e) => setConteudoSelecionado(e.target.value)}
          >
            <option value="">Selecione o conteúdo</option>
            {conteudos.dados.map((c) => {
              const rotulo = c.titulo
                ? `${formatarData(c.data)} ${diaDaSemana(c.data, true)} — ${c.titulo.length > 60 ? c.titulo.slice(0, 60) + '…' : c.titulo}`
                : `${formatarData(c.data)} ${diaDaSemana(c.data, true)} — ${c.texto.length > 60 ? c.texto.slice(0, 60) + '…' : c.texto}`;
              return (
                <option key={`${c.data}:${c.ordem}`} value={`${c.data}:${c.ordem}`}>
                  {rotulo}
                </option>
              );
            })}
          </select>
        )}
      </div>

      {!fechado && conteudo && (
        <PainelNovoObjetivo
          turmaId={turmaId}
          periodoId={periodoId}
          disciplinaId={disciplinaId}
          conteudo={conteudo}
          onCriado={aoRecarregar}
        />
      )}

      {conteudo ? (
        <>
          <h2 className="objetivos__subtitulo">Objetivos do conteúdo</h2>
          {objetivosFiltrados.length === 0 ? (
            <p className="texto-secundario">Nenhum objetivo vinculado a este conteúdo.</p>
          ) : (
            <div className="regiao-tabela" tabIndex={0} role="region" aria-label="Objetivos de aprendizagem">
              <table className="tabela">
                <thead>
                  <tr>
                    <th scope="col" className="numero">#</th>
                    <th scope="col">Referência</th>
                    <th scope="col">Descrição</th>
                    <th scope="col" className="numero">Êxito</th>
                    {!fechado && <th scope="col"><span className="so-leitor">Ações</span></th>}
                  </tr>
                </thead>
                <tbody>
                  {objetivosFiltrados.map((obj) => (
                    <ItemObjetivo
                      key={obj.id}
                      obj={obj}
                      fechado={fechado}
                      onAtualizado={aoRecarregar}
                    />
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </>
      ) : conteudos.dados && conteudos.dados.length > 0 ? (
        <p className="texto-secundario">Selecione um conteúdo acima para ver seus objetivos.</p>
      ) : null}
    </div>
  );
}

// ---------- Painel para criar objetivo vinculado a um conteúdo ----------

function PainelNovoObjetivo({
  turmaId,
  periodoId,
  disciplinaId,
  conteudo,
  onCriado,
}: {
  turmaId: string;
  periodoId: string;
  disciplinaId: string;
  conteudo: RegistroConteudo;
  onCriado: () => void;
}) {
  const [incluindo, setIncluindo] = useState(false);
  const [descricao, setDescricao] = useState('');
  const [referencia, setReferencia] = useState('');
  const [salvando, setSalvando] = useState(false);
  const [erro, setErro] = useState<string | null>(null);
  const refDescricao = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    if (incluindo) refDescricao.current?.focus();
  }, [incluindo]);

  function iniciarInclusao() {
    setDescricao('');
    setReferencia('');
    setErro(null);
    setIncluindo(true);
  }

  async function salvar(e: React.FormEvent) {
    e.preventDefault();
    const texto = descricao.trim();
    if (!texto) {
      setErro('A descrição não pode ficar em branco.');
      return;
    }
    setSalvando(true);
    setErro(null);
    try {
      await criarObjetivos(
        turmaId,
        periodoId,
        disciplinaId,
        [{ descricao: texto, referencia: referencia.trim() || undefined }],
        { data: conteudo.data, ordem: conteudo.ordem },
      );
      setIncluindo(false);
      setDescricao('');
      setReferencia('');
      onCriado();
    } catch (err) {
      setErro(mensagemM3(err));
    } finally {
      setSalvando(false);
    }
  }

  return (
    <section className="secao objetivos__novo-painel" aria-label="Incluir objetivo">
      <h2 className="objetivos__subtitulo">Novo objetivo</h2>

      {!incluindo ? (
        <button
          type="button"
          className="botao botao--primario"
          onClick={iniciarInclusao}
        >
          + Incluir objetivo
        </button>
      ) : (
        <form onSubmit={(e) => void salvar(e)} className="formulario objetivos__form-novo">
          <div className="campo">
            <label htmlFor="novo-obj-desc" className="campo__rotulo">Descrição</label>
            <textarea
              id="novo-obj-desc"
              ref={refDescricao}
              className="campo__controle"
              value={descricao}
              rows={3}
              maxLength={500}
              required
              placeholder="Descreva o objetivo de aprendizagem"
              onChange={(e) => setDescricao(e.target.value)}
            />
          </div>
          <div className="campo">
            <label htmlFor="novo-obj-ref" className="campo__rotulo">Referência (opcional)</label>
            <input
              id="novo-obj-ref"
              type="text"
              className="campo__controle"
              value={referencia}
              maxLength={30}
              placeholder="Ex.: EF04LP01"
              onChange={(e) => setReferencia(e.target.value)}
            />
          </div>
          {erro && (
            <p className="aviso aviso--erro" role="alert">
              {erro}
            </p>
          )}
          <div className="acoes">
            <button type="submit" className="botao botao--primario" disabled={salvando}>
              {salvando ? 'Salvando…' : 'Salvar objetivo'}
            </button>
            <button
              type="button"
              className="botao botao--secundario"
              onClick={() => setIncluindo(false)}
            >
              Cancelar
            </button>
          </div>
        </form>
      )}
    </section>
  );
}

// ---------- Item de objetivo (linha da tabela) ----------

function ItemObjetivo({
  obj,
  fechado,
  onAtualizado,
}: {
  obj: ObjetivoTurma;
  fechado: boolean;
  onAtualizado: () => void;
}) {
  const [editando, setEditando] = useState(false);
  const [descricaoEdit, setDescricaoEdit] = useState(obj.descricao);
  const [referenciaEdit, setReferenciaEdit] = useState(obj.referencia ?? '');
  const [salvando, setSalvando] = useState(false);
  const [erro, setErro] = useState<string | null>(null);
  const [confirmarDesativar, setConfirmarDesativar] = useState(false);
  const refDescricao = useRef<HTMLTextAreaElement>(null);
  const refDialogo = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    if (editando) refDescricao.current?.focus();
  }, [editando]);

  useEffect(() => {
    const el = refDialogo.current;
    if (!el) return;
    if (confirmarDesativar) {
      if (typeof el.showModal === 'function') el.showModal();
      else el.setAttribute('open', '');
    } else {
      if (typeof el.close === 'function') el.close();
      else el.removeAttribute('open');
    }
  }, [confirmarDesativar]);

  const totalAvaliados = obj.totalAvaliacoes.atingidos + obj.totalAvaliacoes.naoAtingidos;
  const avaliado = totalAvaliados > 0;
  const podeExcluir = totalAvaliados === 0;
  const taxaStr =
    obj.taxaExito !== null
      ? `${Math.round(obj.taxaExito * 100)}%`
      : totalAvaliados > 0
        ? `${obj.totalAvaliacoes.atingidos}/${totalAvaliados}`
        : '—';

  function iniciarEdicao() {
    setDescricaoEdit(obj.descricao);
    setReferenciaEdit(obj.referencia ?? '');
    setErro(null);
    setEditando(true);
  }

  async function salvarEdicao() {
    const descricao = descricaoEdit.trim();
    if (!descricao) {
      setErro('A descrição não pode ficar em branco.');
      return;
    }
    setSalvando(true);
    setErro(null);
    try {
      await editarObjetivo(obj.id, {
        descricao,
        referencia: referenciaEdit.trim() || undefined,
      });
      setEditando(false);
      onAtualizado();
    } catch (err) {
      setErro(mensagemM3(err));
    } finally {
      setSalvando(false);
    }
  }

  function cancelarEdicao() {
    setEditando(false);
    setErro(null);
  }

  async function aoDesativar() {
    setSalvando(true);
    setErro(null);
    try {
      await desativarObjetivo(obj.id);
      setConfirmarDesativar(false);
      onAtualizado();
    } catch (err) {
      setErro(mensagemM3(err));
    } finally {
      setSalvando(false);
    }
  }

  async function aoReativar() {
    setSalvando(true);
    setErro(null);
    try {
      await reativarObjetivo(obj.id);
      onAtualizado();
    } catch (err) {
      setErro(mensagemM3(err));
    } finally {
      setSalvando(false);
    }
  }

  if (editando) {
    return (
      <tr className={obj.ativo ? undefined : 'objetivo-item--inativo'}>
        <td className="numero">{obj.ordem}</td>
        <td>
          <input
            id={`ref-${obj.id}`}
            type="text"
            className="campo__controle"
            placeholder="Ex.: MAT-01"
            value={referenciaEdit}
            maxLength={30}
            onChange={(e) => setReferenciaEdit(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') void salvarEdicao();
              else if (e.key === 'Escape') cancelarEdicao();
            }}
          />
        </td>
        <td>
          <textarea
            id={`desc-${obj.id}`}
            ref={refDescricao}
            className="campo__controle"
            value={descricaoEdit}
            rows={2}
            maxLength={500}
            onChange={(e) => setDescricaoEdit(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && !e.shiftKey) {
                e.preventDefault();
                void salvarEdicao();
              } else if (e.key === 'Escape') {
                cancelarEdicao();
              }
            }}
          />
          {erro && (
            <p className="aviso aviso--erro" role="alert">{erro}</p>
          )}
        </td>
        <td className="numero">{taxaStr}</td>
        <td>
          <div className="objetivo-item__acoes">
            <button
              type="button"
              className="botao botao--compacto"
              disabled={salvando}
              onClick={() => void salvarEdicao()}
            >
              {salvando ? 'Salvando…' : 'Salvar'}
            </button>
            <button
              type="button"
              className="botao botao--secundario botao--compacto"
              onClick={cancelarEdicao}
            >
              Cancelar
            </button>
          </div>
        </td>
      </tr>
    );
  }

  return (
    <>
      <tr className={obj.ativo ? undefined : 'objetivo-item--inativo'}>
        <td className="numero">{obj.ordem}</td>
        <td>{obj.referencia ?? '—'}</td>
        <td className={obj.ativo ? undefined : 'objetivo-item__descricao--riscado'}>
          {obj.descricao}
          {erro && (
            <p className="aviso aviso--erro" role="alert">{erro}</p>
          )}
        </td>
        <td className="numero">{taxaStr}</td>
        {!fechado && (
          <td>
            <div className="objetivo-item__acoes">
              {obj.ativo && !avaliado ? (
                <>
                  <button
                    type="button"
                    className="botao botao--secundario botao--compacto"
                    aria-label={`Editar: ${obj.descricao}`}
                    onClick={iniciarEdicao}
                  >
                    Editar
                  </button>
                  <button
                    type="button"
                    className="botao botao--perigo botao--compacto"
                    aria-label={`Excluir: ${obj.descricao}`}
                    disabled={salvando}
                    onClick={() => setConfirmarDesativar(true)}
                  >
                    Excluir
                  </button>
                </>
              ) : obj.ativo ? null : (
                <button
                  type="button"
                  className="botao botao--secundario botao--compacto"
                  aria-label={`Reativar: ${obj.descricao}`}
                  disabled={salvando}
                  onClick={() => void aoReativar()}
                >
                  {salvando ? 'Reativando…' : 'Reativar'}
                </button>
              )}
            </div>
          </td>
        )}
      </tr>

      <dialog ref={refDialogo} aria-labelledby={`dialog-titulo-${obj.id}`}>
        {confirmarDesativar && (
          <>
            <h2 id={`dialog-titulo-${obj.id}`}>
              {podeExcluir ? 'Excluir objetivo' : 'Desativar objetivo'}
            </h2>
            <p>
              {podeExcluir
                ? 'Este objetivo ainda não foi aplicado em avaliações. Deseja excluí-lo?'
                : `Este objetivo tem ${totalAvaliados} ${totalAvaliados === 1 ? 'avaliação registrada' : 'avaliações registradas'}. Desativá-lo vai removê-lo do cálculo de notas. Essa ação pode ser revertida.`}
            </p>
            <p>
              <strong>{obj.descricao}</strong>
            </p>
            {erro && (
              <p className="aviso aviso--erro" role="alert">
                {erro}
              </p>
            )}
            <div className="acoes">
              <button
                type="button"
                className="botao botao--secundario"
                disabled={salvando}
                onClick={() => void aoDesativar()}
              >
                {salvando
                  ? (podeExcluir ? 'Excluindo…' : 'Desativando…')
                  : (podeExcluir ? 'Confirmar exclusão' : 'Confirmar desativação')}
              </button>
              <button
                type="button"
                className="botao botao--secundario"
                onClick={() => setConfirmarDesativar(false)}
              >
                Cancelar
              </button>
            </div>
          </>
        )}
      </dialog>
    </>
  );
}
