// Tela de anexos da turma (M4). RF-ANX-02.
import { useParams } from 'react-router-dom';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { GaleriaAnexos } from '../../componentes/galeria/GaleriaAnexos';
import { useSessao } from '../../sessao/useSessao';

/**
 * `/turmas/:turmaId/anexos` — materiais gerais da turma.
 */
export function AnexosTurma() {
  const { turmaId } = useParams<{ turmaId: string }>();
  const { turmas, usuario } = useSessao();

  const turma = turmas.find((t) => t.id === turmaId);

  if (!turmaId) {
    return (
      <main className="conteudo">
        <EstadoTela estado="erro" titulo="Turma não identificada">
          Escolha uma turma no cabeçalho para ver os arquivos.
        </EstadoTela>
      </main>
    );
  }

  const podeModerarTurma =
    usuario?.perfil === 'administrador' || (turma?.regente === true);

  return (
    <main className="conteudo">
      <header className="pagina-cabecalho">
        <div className="pagina-cabecalho__texto">
          <h1 tabIndex={-1}>Arquivos da turma{turma ? ` — ${turma.nome}` : ''}</h1>
          <p className="pagina-cabecalho__subtitulo">Materiais e evidências guardados com segurança.</p>
        </div>
      </header>

      {!turma ? (
        <EstadoTela estado="vazio" titulo="Turma não encontrada">
          Ela não existe ou está fora do seu alcance. Escolha outra turma no cabeçalho.
        </EstadoTela>
      ) : (
        <section className="secao" aria-labelledby="titulo-materiais-gerais">
          <h2 id="titulo-materiais-gerais">Materiais gerais da turma</h2>
          <GaleriaAnexos
            tipoVinculo="turma"
            vinculoId={turmaId}
            somenteLeitura={!podeModerarTurma}
          />
        </section>
      )}
    </main>
  );
}
