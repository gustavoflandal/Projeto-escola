import type { AlunoDaGrade, GradeNotas, MediaDoAluno } from '../../api/notas';
import { DialogoModal } from '../../componentes/dados/DialogoModal';
import { ValorDeNota } from '../../componentes/nota/ValorDeNota';
import { formatarNota } from '../../util/formato';
import { ROTULO_TIPO } from '../instrumentos/textos';
import type { Celula } from './filaNotas';
import { chaveNota } from './filaNotas';
import { ROTULO_SITUACAO, T_MEMORIA_NOTAS as TM } from './textos';

interface Props {
  aluno: AlunoDaGrade;
  media: MediaDoAluno;
  dados: GradeNotas;
  celulas: ReadonlyMap<string, Celula>;
  casas: number;
  aoFechar: () => void;
}

/**
 * Memória de cálculo instrumento a instrumento (RF-NOT-08): a tabela que o servidor montou. A tela só
 * mostra: percentual, peso, "entra ou não" e a faixa vêm da API, e nenhuma conta é refeita aqui.
 */
export function MemoriaNotas({ aluno, media, dados, celulas, casas, aoFechar }: Props) {
  const porId = new Map(dados.instrumentos.map((i) => [i.id, i]));
  const mista = dados.composicao.modalidade === 'mista';
  const objetivos = media.parcelaObjetivos;
  const notas = media.parcelaNotas;
  const pesos = dados.composicao.pesos;

  return (
    <DialogoModal titulo={TM.titulo(aluno.nome)} descricao={TM.apoio} aoFechar={aoFechar} largo>
      <p className="texto-secundario">{TM.modalidade(dados.composicao.modalidade)}</p>
      {media.memoria.length === 0 ? (
        <p className="aviso aviso--info">{TM.semInstrumentos}</p>
      ) : (
        <div className="grade-notas__memoria-rolagem" role="region" aria-label={TM.tabela} tabIndex={0}>
          <table className="grade-notas__memoria">
            <caption className="so-leitor">{TM.tabela}</caption>
            <thead>
              <tr>
                <th scope="col">{TM.instrumento}</th>
                <th scope="col">{TM.nota}</th>
                <th scope="col">{TM.percentual}</th>
                <th scope="col">{TM.peso}</th>
                <th scope="col">{TM.entra}</th>
              </tr>
            </thead>
            <tbody>
              {media.memoria.map((linha) => {
                const inst = porId.get(linha.instrumentoId);
                const celula = celulas.get(chaveNota(linha.instrumentoId, aluno.id));
                const nomeInst = inst
                  ? `${inst.referencia || ROTULO_TIPO[inst.tipo]} — ${inst.descricao}`
                  : linha.instrumentoId;
                return (
                  <tr key={linha.instrumentoId}>
                    <th scope="row">{nomeInst}</th>
                    <td>
                      {linha.situacao === 'avaliado' && celula?.valor != null && inst
                        ? `${formatarNota(celula.valor)} / ${formatarNota(inst.valorMaximo)}`
                        : ROTULO_SITUACAO[linha.situacao]}
                    </td>
                    <td>
                      {linha.percentual === null ? '—' : `${formatarNota(linha.percentual, 1)}%`}
                    </td>
                    <td>{formatarNota(linha.peso)}</td>
                    <td>{linha.entra ? TM.sim : TM.nao}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      <section aria-label={TM.resumo}>
        <h3>{TM.resumo}</h3>
        <dl className="grade-notas__resumo">
          {(notas || !mista) && (
            <div>
              <dt>{mista ? TM.parcelaNotas : TM.percentualPeriodo}</dt>
              <dd>
                {mista
                  ? `${formatarNota(notas?.nota, casas)}${notas?.percentual ? ` (${formatarNota(notas.percentual, 1)}%)` : ''}`
                  : media.percentual === null
                    ? '—'
                    : `${formatarNota(media.percentual, 1)}%`}
              </dd>
            </div>
          )}
          {mista && objetivos && (
            <div>
              <dt>{TM.parcelaObjetivos}</dt>
              <dd>
                {TM.parcelaObjetivosDetalhe(
                  formatarNota(objetivos.nota, casas),
                  objetivos.atingidos,
                  objetivos.avaliados,
                  objetivos.cadastrados,
                )}
              </dd>
            </div>
          )}
          {mista && pesos && (
            <div>
              <dt>{TM.peso}</dt>
              <dd>{TM.pesos(formatarNota(pesos.objetivos), formatarNota(pesos.notas))}</dd>
            </div>
          )}
          <div>
            <dt>{TM.nota_}</dt>
            <dd>
              <ValorDeNota
                nota={media.nota}
                conceito={media.conceito}
                expressao={dados.perfil.expressao}
                casas={casas}
              />
              {media.nota === null && <span> · {TM.notaNula}</span>}
            </dd>
          </div>
        </dl>
        {dados.perfil.conversao === 'proporcional' && (
          <p className="texto-secundario">{TM.conversaoProporcional}</p>
        )}
        {dados.perfil.conversao === 'tabela' && media.faixaUsada !== null && (
          <p className="texto-secundario">{TM.faixa(media.faixaUsada + 1)}</p>
        )}
        {media.composicaoReduzida && <p className="aviso aviso--atencao">{TM.composicaoReduzida}</p>}
      </section>

      <div className="acoes acoes--fim">
        <button type="button" className="botao botao--secundario" onClick={aoFechar}>
          {TM.fechar}
        </button>
      </div>
    </DialogoModal>
  );
}
