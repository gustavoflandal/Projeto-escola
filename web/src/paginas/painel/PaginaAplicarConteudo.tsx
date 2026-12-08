import { useCallback, useEffect, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { aplicarConteudo, obterChamadaDoDia } from '../../api/chamada';
import { mensagemDoErro } from '../../api/erros';
import type { AulaChamada } from '../../api/tipos';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { diaDaSemana, formatarData } from '../../util/formato';
import { rotuloAula } from '../chamada/rotulos';
import './Painel.css';

/**
 * /aplicar?turma=…&data=… — tela de aplicação de conteúdo (D-178).
 * Lista todos os conteúdos programados para a data e permite marcar cada um como aplicado.
 */
export function PaginaAplicarConteudo() {
  const [params] = useSearchParams();
  const turmaId = params.get('turma') ?? '';
  const data = params.get('data') ?? '';

  const [aulas, setAulas] = useState<AulaChamada[]>([]);
  const [carregando, setCarregando] = useState(true);
  const [erro, setErro] = useState<string | null>(null);

  const carregar = useCallback(async () => {
    if (!turmaId || !data) return;
    setCarregando(true);
    setErro(null);
    try {
      const dia = await obterChamadaDoDia(turmaId, data);
      setAulas(dia.aulas);
    } catch (e) {
      setErro(mensagemDoErro(e));
    } finally {
      setCarregando(false);
    }
  }, [turmaId, data]);

  useEffect(() => {
    void carregar();
  }, [carregar]);

  const comConteudo = aulas.filter((a) => a.conteudo != null);

  return (
    <main className="conteudo">
      <header className="pagina-cabecalho">
        <div className="pagina-cabecalho__texto">
          <h1 tabIndex={-1}>Aplicar conteúdo</h1>
          {data && (
            <p className="pagina-cabecalho__subtitulo">
              {diaDaSemana(data)}, {formatarData(data)}
            </p>
          )}
        </div>
        <Link className="botao botao--secundario" to={`/?turma=${turmaId}`}>
          Voltar ao painel
        </Link>
      </header>

      {carregando && <EstadoTela estado="carregando">Carregando conteúdos…</EstadoTela>}

      {erro && (
        <EstadoTela
          estado="erro"
          titulo="Não foi possível carregar"
          acao={
            <button type="button" className="botao botao--secundario" onClick={carregar}>
              Tentar de novo
            </button>
          }
        >
          {erro}
        </EstadoTela>
      )}

      {!carregando && !erro && comConteudo.length === 0 && (
        <EstadoTela estado="vazio" titulo="Nenhum conteúdo programado">
          Não há conteúdo registrado para esta data.
        </EstadoTela>
      )}

      {!carregando && !erro && comConteudo.length > 0 && (
        <ul className="lista-regua aplicar-conteudo__lista">
          {comConteudo.map((aula) => (
            <ItemConteudo
              key={aula.ordem}
              turmaId={turmaId}
              data={data}
              aula={aula}
              aoAplicar={(aulaAtualizada) => {
                setAulas((prev) =>
                  prev.map((a) => (a.ordem === aulaAtualizada.ordem ? aulaAtualizada : a)),
                );
              }}
            />
          ))}
        </ul>
      )}
    </main>
  );
}

function ItemConteudo({
  turmaId,
  data,
  aula,
  aoAplicar,
}: {
  turmaId: string;
  data: string;
  aula: AulaChamada;
  aoAplicar: (aula: AulaChamada) => void;
}) {
  const conteudo = aula.conteudo!;
  const [aplicando, setAplicando] = useState(false);
  const [erro, setErro] = useState<string | null>(null);

  async function marcar() {
    setAplicando(true);
    setErro(null);
    try {
      await aplicarConteudo(turmaId, data, aula.ordem);
      aoAplicar({ ...aula, conteudo: { ...conteudo, aplicado: true } });
    } catch (e) {
      setErro(mensagemDoErro(e));
    } finally {
      setAplicando(false);
    }
  }

  const descricaoAula = aula.disciplina
    ? rotuloAula({ ordem: aula.ordem, disciplina: aula.disciplina })
    : `Aula ${aula.ordem}`;

  return (
    <li className="lista-regua__item aplicar-conteudo__item">
      <div className="aplicar-conteudo__cabecalho">
        <h2 className="aplicar-conteudo__titulo-aula">{descricaoAula}</h2>
      </div>
      <h3 className="aplicar-conteudo__titulo-conteudo">{conteudo.titulo}</h3>
      {conteudo.texto && (
        <p className="aplicar-conteudo__texto texto-secundario">{conteudo.texto}</p>
      )}
      <div className="aplicar-conteudo__acao">
        <label className="aplicar-conteudo__checkbox">
          <input
            type="checkbox"
            checked={conteudo.aplicado}
            disabled={conteudo.aplicado || aplicando}
            onChange={() => void marcar()}
          />
          {conteudo.aplicado ? 'Aplicado' : aplicando ? 'Aplicando…' : 'Marcar como aplicado'}
        </label>
        {erro && (
          <p className="aviso aviso--erro" role="alert">
            {erro}
          </p>
        )}
      </div>
    </li>
  );
}
