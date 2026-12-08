import { useRef, useState, type KeyboardEvent } from 'react';
import { Link } from 'react-router-dom';
import { CelulaEstado, proximoEstadoAvaliacao } from '../../componentes/grade/CelulaEstado';
import {
  nomePorExtenso,
  type EstadoAvaliacao,
  type EstadoCelula,
} from '../../componentes/grade/estados';
import { Marca } from '../../componentes/layout/Marca';
import { AlternadorTema } from '../../tema/AlternadorTema';
import './PaginaAmostraEstados.css';

const LEGENDA: { estado: EstadoCelula; token: string }[] = [
  { estado: 'A', token: 'estado-atingido-texto' },
  { estado: 'NA', token: 'estado-nao-atingido-texto' },
  { estado: 'NAV', token: 'estado-nao-avaliado-texto / surface-300' },
  { estado: 'P', token: 'estado-presente-texto' },
  { estado: 'F', token: 'estado-falta-texto' },
  { estado: 'FJ', token: 'estado-falta-justificada-texto' },
  { estado: null, token: 'estado-nao-avaliado-texto / surface-300, traço diagonal' },
];

const ALUNOS = ['A01', 'A02', 'A03', 'A04', 'A05', 'A06'];

const GRADE_AVALIACAO: { objetivo: string; estados: EstadoAvaliacao[] }[] = [
  {
    objetivo: 'Objetivo 1 — Lê e interpreta textos curtos',
    estados: ['A', 'A', 'NA', 'A', 'NAV', 'A'],
  },
  {
    objetivo: 'Objetivo 2 — Resolve problemas de adição',
    estados: ['NA', 'A', 'A', 'NAV', 'A', 'NA'],
  },
  {
    objetivo: 'Objetivo 3 — Identifica frações simples',
    estados: ['NAV', 'NAV', 'A', 'NA', 'NA', 'A'],
  },
];

const CHAMADA: EstadoCelula[] = ['P', 'F', 'FJ', 'P', null, 'P'];

/** H-009 — conferência visual dos estados nos dois temas. Dados fictícios. */
export function PaginaAmostraEstados() {
  const [linha, setLinha] = useState<EstadoAvaliacao[]>(ALUNOS.map(() => 'NAV'));
  const [focoIndice, setFocoIndice] = useState(0);
  const botoes = useRef<(HTMLButtonElement | null)[]>([]);

  function alternar(indice: number) {
    setLinha((atual) => atual.map((e, i) => (i === indice ? proximoEstadoAvaliacao(e) : e)));
  }

  function moverFoco(evento: KeyboardEvent<HTMLTableRowElement>) {
    const destinos: Record<string, number> = {
      ArrowRight: Math.min(focoIndice + 1, ALUNOS.length - 1),
      ArrowLeft: Math.max(focoIndice - 1, 0),
      Home: 0,
      End: ALUNOS.length - 1,
    };
    const destino = destinos[evento.key];
    if (destino === undefined) return;
    evento.preventDefault();
    setFocoIndice(destino);
    botoes.current[destino]?.focus();
  }

  return (
    <div className="amostra">
      <header className="amostra__cabecalho">
        <Link to="/" className="amostra__marca">
          <Marca largura={144} />
        </Link>
        <AlternadorTema />
      </header>

      <main className="conteudo">
        <header className="pagina-cabecalho">
          <div className="pagina-cabecalho__texto">
            <h1>Amostra dos estados do registro</h1>
            <p className="pagina-cabecalho__subtitulo texto-leitura">
              Página de conferência visual (H-009). Troque o tema para verificar os dois. Os dados
              são fictícios.
            </p>
          </div>
        </header>

        <section aria-labelledby="amostra-legenda">
          <h2 id="amostra-legenda">Legenda</h2>
          <ul className="amostra__legenda">
            {LEGENDA.map(({ estado, token }) => (
              <li key={estado ?? 'vazio'}>
                <CelulaEstado estado={estado} rotulo="Legenda" />
                <span>
                  <strong>{nomePorExtenso(estado)}</strong>
                  <code className="amostra__token">{token}</code>
                </span>
              </li>
            ))}
          </ul>
        </section>

        <section aria-labelledby="amostra-avaliacao">
          <h2 id="amostra-avaliacao">Grade de avaliação (exemplo)</h2>
          <div
            className="amostra__rolagem"
            role="region"
            tabIndex={0}
            aria-label="Grade de avaliação, rolável"
          >
            <table className="amostra__grade">
              <thead>
                <tr>
                  <th scope="col" className="amostra__fixa">
                    Objetivo
                  </th>
                  {ALUNOS.map((aluno) => (
                    <th key={aluno} scope="col">
                      {aluno}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {GRADE_AVALIACAO.map((linhaGrade, l) => (
                  <tr key={linhaGrade.objetivo}>
                    <th scope="row" className="amostra__fixa">
                      {linhaGrade.objetivo}
                    </th>
                    {linhaGrade.estados.map((estado, c) => (
                      <td key={ALUNOS[c]}>
                        <CelulaEstado estado={estado} rotulo={`${ALUNOS[c]}, objetivo ${l + 1}`} />
                      </td>
                    ))}
                  </tr>
                ))}
                <tr onKeyDown={moverFoco} className="amostra__linha-interativa">
                  <th scope="row" className="amostra__fixa">
                    Objetivo 4 — toque para alternar
                  </th>
                  {linha.map((estado, c) => (
                    <td key={ALUNOS[c]}>
                      <CelulaEstado
                        estado={estado}
                        rotulo={`${ALUNOS[c]}, objetivo 4`}
                        aoAlternar={() => {
                          setFocoIndice(c);
                          alternar(c);
                        }}
                        tabIndex={c === focoIndice ? 0 : -1}
                        ref={(el) => {
                          botoes.current[c] = el;
                        }}
                      />
                    </td>
                  ))}
                </tr>
              </tbody>
            </table>
          </div>
          <p className="amostra__nota">
            Ciclo fixo: Não avaliado (NAV) → Atingido (A) → Não atingido (NA) → Não avaliado. No
            teclado: setas movem entre as células da linha, espaço alterna.
          </p>
        </section>

        <section aria-labelledby="amostra-chamada">
          <h2 id="amostra-chamada">Chamada (exemplo)</h2>
          <div
            className="amostra__rolagem"
            role="region"
            tabIndex={0}
            aria-label="Chamada, rolável"
          >
            <table className="amostra__grade">
              <thead>
                <tr>
                  <th scope="col" className="amostra__fixa">
                    Data
                  </th>
                  {ALUNOS.map((aluno) => (
                    <th key={aluno} scope="col">
                      {aluno}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                <tr>
                  <th scope="row" className="amostra__fixa">
                    10/02/2026
                  </th>
                  {CHAMADA.map((estado, c) => (
                    <td key={ALUNOS[c]}>
                      <CelulaEstado estado={estado} rotulo={`${ALUNOS[c]}, 10/02/2026`} />
                    </td>
                  ))}
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </main>
    </div>
  );
}
