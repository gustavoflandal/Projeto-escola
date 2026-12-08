import type { CSSProperties } from 'react';
import { buscarMatrizCalor } from '../../api/medias';
import { mensagemDoErro } from '../../api/erros';
import type { EstadoAvaliacao } from '../../api/tipos';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import './MapaCalor.css';

interface Props {
  turmaId: string;
  disciplinaId: string;
  periodoId: string;
  disciplinaNome?: string;
  periodoNumero?: number;
}

/**
 * G3 — Mapa de calor objetivo × aluno (RF-ANA-01 parcial, H-506).
 * Integrado como aba na tela de avaliação.
 */
export function MapaCalor({ turmaId, disciplinaId, periodoId, disciplinaNome, periodoNumero }: Props) {
  const recurso = useRecurso(
    turmaId && disciplinaId && periodoId
      ? `matriz:${turmaId}:${disciplinaId}:${periodoId}`
      : null,
    () => buscarMatrizCalor(turmaId, disciplinaId, periodoId),
  );

  const dados = recurso.dados;

  return (
    <div className="mapa-calor">
      <div className="mapa-calor__cabecalho">
        <h2 className="mapa-calor__titulo">
          Mapa de calor
          {disciplinaNome ? ` — ${disciplinaNome}` : ''}
          {periodoNumero ? ` · ${periodoNumero}º bimestre` : ''}
        </h2>
        <p className="texto-secundario mapa-calor__legenda">
          Cor proporcional à taxa de êxito do objetivo. A letra do estado sempre acompanha a cor.
        </p>
      </div>

      {recurso.erro ? (
        <EstadoTela
          estado="erro"
          titulo="Não foi possível carregar o mapa de calor"
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              Tentar de novo
            </button>
          }
        >
          {mensagemDoErro(recurso.erro, 'Disciplina ou bimestre fora do seu alcance.')}
        </EstadoTela>
      ) : recurso.carregando || !dados ? (
        <EstadoTela estado="carregando">Carregando mapa de calor…</EstadoTela>
      ) : dados.objetivos.length === 0 ? (
        <EstadoTela estado="vazio" titulo="Nenhum objetivo cadastrado">Nenhum objetivo cadastrado para este bimestre.</EstadoTela>
      ) : (
        <div
          className="mapa-calor__wrapper"
          role="region"
          aria-label="Mapa de calor — objetivos por aluno"
        >
          <table
            className="mapa-calor__tabela"
            role="grid"
            aria-label={`Mapa de calor — ${dados.disciplina}, ${dados.periodoNumero}º bimestre`}
          >
            <caption className="so-leitor">
              Mapa de calor objetivo × aluno com taxa de êxito por cor
            </caption>
            <thead>
              <tr>
                <th scope="col" className="mapa-calor__th-objetivo">
                  Objetivo
                </th>
                {dados.alunos.map((a) => (
                  <th
                    key={a.id}
                    scope="col"
                    className="mapa-calor__th-aluno"
                    aria-label={a.nome}
                    data-tooltip={a.nome}
                  >
                    {abreviarNome(a.nome)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {dados.objetivos.map((obj) => (
                <tr key={obj.id}>
                  <th scope="row" className="mapa-calor__th-objetivo-linha" title={obj.descricao}>
                    {obj.referencia && (
                      <span className="mapa-calor__ref">{obj.referencia}</span>
                    )}
                    <span className="mapa-calor__desc">{obj.descricao}</span>
                  </th>
                  {dados.alunos.map((a) => {
                    const celula = dados.celulas.find(
                      (c) => c.objetivoTurmaId === obj.id && c.alunoId === a.id,
                    );
                    return (
                      <td
                        key={a.id}
                        className="mapa-calor__celula"
                        style={estiloCelula(celula?.taxaExito ?? null)}
                        aria-label={`${a.nome}, ${obj.descricao}: ${celula ? rotuloEstado(celula.estado) : 'não avaliado'}`}
                      >
                        {celula ? (
                          <>
                            <span className="mapa-calor__letra">{celula.estado}</span>
                            {celula.taxaExito !== null && (
                              <span className="mapa-calor__taxa">
                                {Math.round(celula.taxaExito * 100)}%
                              </span>
                            )}
                          </>
                        ) : (
                          <span className="mapa-calor__letra mapa-calor__letra--nav">NAV</span>
                        )}
                      </td>
                    );
                  })}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

// ---- helpers ----

function rotuloEstado(estado: EstadoAvaliacao): string {
  switch (estado) {
    case 'A':
      return 'Atingido';
    case 'NA':
      return 'Não atingido';
    case 'NAV':
      return 'Não avaliado';
  }
}

/**
 * Cor de fundo proporcional à taxa de êxito.
 * 0–49%: perigo (falta), 50–74%: aviso (âmbar), 75–100%: êxito (verde).
 * null: sem estilo.
 */
function estiloCelula(taxaExito: number | null): CSSProperties {
  if (taxaExito === null) return {};
  const pct = taxaExito * 100;
  if (pct < 50) {
    const opacidade = Math.round((0.08 + (0.5 - taxaExito) * 0.28) * 100);
    return {
      backgroundColor: `color-mix(in srgb, var(--estado-falta) ${opacidade}%, transparent)`,
    };
  }
  if (pct < 75) {
    const opacidade = Math.round((0.08 + ((pct - 50) / 25) * 0.20) * 100);
    return {
      backgroundColor: `color-mix(in srgb, var(--estado-nao-atingido) ${opacidade}%, transparent)`,
    };
  }
  const opacidade = Math.round((0.10 + ((pct - 75) / 25) * 0.24) * 100);
  return {
    backgroundColor: `color-mix(in srgb, var(--estado-atingido) ${opacidade}%, transparent)`,
  };
}

function abreviarNome(nome: string): string {
  const partes = nome.trim().split(/\s+/);
  if (partes.length <= 1) return nome;
  return partes.map((p, i) => (i === 0 && p.length > 4 ? `${p[0]}.` : p)).join(' ');
}
