import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import {
  gravarPresencas,
  listarEncontros,
  listarParticipantes,
  listarPresencas,
} from '../../api/contraturno';
import { mensagemDoErro } from '../../api/erros';
import type { ItemPresencaReq } from '../../api/tipos';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { Tabela } from '../../componentes/dados/Tabela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { formatarData, hojeIso } from '../../util/formato';

/** /contraturno/atividades/:id/encontros: grade de presença de uma atividade (M3b, H-M3b-02). */
export function PaginaPresencaEncontro() {
  const { id: atividadeId } = useParams<{ id: string }>();
  const [encontroSel, setEncontroSel] = useState<string>('');
  const [salvando, setSalvando] = useState(false);
  const [statusMsg, setStatusMsg] = useState('');
  const [estadosLocais, setEstadosLocais] = useState<Record<string, 'P' | 'F'>>({});

  const hoje = hojeIso();

  const recursoEncontros = useRecurso(atividadeId ? `encontros:${atividadeId}` : null, () =>
    listarEncontros(atividadeId ?? ''),
  );
  const encontros = recursoEncontros.dados?.encontros ?? [];

  const encontroId = encontroSel || (encontros[0]?.id ?? '');
  const encontroAtual = encontros.find((e) => e.id === encontroId) ?? null;

  const recursoPresencas = useRecurso(encontroAtual ? `presencas:${encontroAtual.id}` : null, () =>
    listarPresencas(atividadeId ?? '', encontroAtual?.id ?? ''),
  );
  const presencas = recursoPresencas.dados?.presencas ?? [];

  const recursoParticipantes = useRecurso(atividadeId ? `participantes:${atividadeId}` : null, () =>
    listarParticipantes(atividadeId ?? ''),
  );
  const participantes = recursoParticipantes.dados?.participantes ?? [];

  function estadoDe(alunoId: string): 'P' | 'F' {
    if (estadosLocais[alunoId]) return estadosLocais[alunoId];
    const p = presencas.find((pr) => pr.alunoId === alunoId);
    return p?.estado ?? 'P';
  }

  function alterarEstado(alunoId: string, estado: 'P' | 'F') {
    setEstadosLocais((prev) => ({ ...prev, [alunoId]: estado }));
  }

  async function salvar() {
    if (!encontroAtual || !atividadeId) return;
    setSalvando(true);
    setStatusMsg('');
    try {
      const presencas: ItemPresencaReq[] = participantes.map((p) => ({
        alunoId: p.id,
        estado: estadoDe(p.id),
      }));
      await gravarPresencas(atividadeId, encontroAtual.data, presencas);
      setEstadosLocais({});
      recursoPresencas.recarregar();
      setStatusMsg('Presença salva.');
    } catch (erro) {
      setStatusMsg(mensagemDoErro(erro));
    } finally {
      setSalvando(false);
    }
  }

  if (!atividadeId) return null;

  return (
    <main className="conteudo pilha">
      <div className="pagina-cabecalho">
        <h1 tabIndex={-1}>Presença — Contraturno</h1>
        <Link className="botao botao--secundario" to="/contraturno/atividades">
          ← Voltar
        </Link>
      </div>

      {recursoEncontros.erro ? (
        <EstadoTela
          estado="erro"
          titulo="Não foi possível carregar os encontros"
          acao={
            <button
              type="button"
              className="botao botao--secundario"
              onClick={recursoEncontros.recarregar}
            >
              Tentar de novo
            </button>
          }
        >
          {mensagemDoErro(recursoEncontros.erro)}
        </EstadoTela>
      ) : recursoEncontros.carregando && !recursoEncontros.dados ? (
        <EstadoTela estado="carregando">Carregando os encontros…</EstadoTela>
      ) : (
        encontros.length === 0 && (
          <EstadoTela
            estado="vazio"
            titulo="Nenhum encontro registrado"
            acao={
              <Link className="botao botao--secundario" to="/contraturno/atividades">
                Voltar às atividades
              </Link>
            }
          >
            Esta atividade ainda não tem encontros para registrar presença.
          </EstadoTela>
        )
      )}

      {encontros.length > 0 && (
        <>
          <div className="formulario__grade">
            <div className="campo">
              <label className="campo__rotulo" htmlFor="selecao-encontro">
                Data do encontro
              </label>
              <select
                id="selecao-encontro"
                className="campo__controle"
                value={encontroId}
                onChange={(e) => {
                  setEncontroSel(e.target.value);
                  setEstadosLocais({});
                }}
              >
                {encontros.map((e) => (
                  <option key={e.id} value={e.id}>
                    {formatarData(e.data)}
                    {e.data === hoje ? ' (hoje)' : ''}
                  </option>
                ))}
              </select>
            </div>
          </div>

          {recursoParticipantes.erro ? (
            <EstadoTela
              estado="erro"
              titulo="Não foi possível carregar os inscritos"
              acao={
                <button
                  type="button"
                  className="botao botao--secundario"
                  onClick={recursoParticipantes.recarregar}
                >
                  Tentar de novo
                </button>
              }
            >
              {mensagemDoErro(recursoParticipantes.erro)}
            </EstadoTela>
          ) : recursoParticipantes.carregando && !recursoParticipantes.dados ? (
            <EstadoTela estado="carregando">Carregando os inscritos…</EstadoTela>
          ) : (
            participantes.length === 0 && (
              <EstadoTela estado="vazio" titulo="Nenhum aluno inscrito">
                Inscreva alunos nesta atividade em Matrículas do contraturno.
              </EstadoTela>
            )
          )}

          {participantes.length > 0 && (
            <>
              <p role="status" className="texto-secundario">
                {statusMsg}
              </p>
              <Tabela
                legenda="Grade de presença do contraturno"
                legendaOculta
                className="tabela--zebra"
              >
                <thead>
                  <tr>
                    <th scope="col" className="numero">
                      Nº
                    </th>
                    <th scope="col">Aluno</th>
                    <th scope="col" className="centro">
                      Presente (P)
                    </th>
                    <th scope="col" className="centro">
                      Falta (F)
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {participantes.map((p) => {
                    const estado = estadoDe(p.id);
                    return (
                      <tr key={p.id}>
                        <td className="numero">{p.numero}</td>
                        <th scope="row">{p.nome}</th>
                        <td className="centro">
                          <label className="marcacao">
                            <input
                              id={`pres-${p.id}-P`}
                              type="radio"
                              name={`pres-${p.id}`}
                              value="P"
                              checked={estado === 'P'}
                              onChange={() => alterarEstado(p.id, 'P')}
                              aria-label={`${p.nome} — Presente`}
                            />
                            <span aria-hidden="true">P</span>
                          </label>
                        </td>
                        <td className="centro">
                          <label className="marcacao">
                            <input
                              id={`pres-${p.id}-F`}
                              type="radio"
                              name={`pres-${p.id}`}
                              value="F"
                              checked={estado === 'F'}
                              onChange={() => alterarEstado(p.id, 'F')}
                              aria-label={`${p.nome} — Falta`}
                            />
                            <span aria-hidden="true">F</span>
                          </label>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </Tabela>
              <div className="acoes acoes--fim">
                <button
                  type="button"
                  className="botao botao--primario"
                  onClick={() => void salvar()}
                  aria-disabled={salvando || undefined}
                >
                  {salvando ? 'Salvando…' : 'Salvar presença'}
                </button>
              </div>
            </>
          )}
        </>
      )}
    </main>
  );
}
