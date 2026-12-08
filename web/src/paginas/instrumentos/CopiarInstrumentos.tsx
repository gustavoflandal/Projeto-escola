import { useMemo, useState } from 'react';
import { mensagemDoErro } from '../../api/erros';
import { copiarInstrumentos, listarInstrumentos } from '../../api/notas';
import type { Periodo } from '../../api/tipos';
import { DialogoModal } from '../../componentes/dados/DialogoModal';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CampoSelecao } from '../../componentes/formulario/Campo';
import { useSessao } from '../../sessao/useSessao';
import { formatarData, formatarNota } from '../../util/formato';
import { ROTULO_POLITICA, ROTULO_TIPO, T_INSTRUMENTOS as T } from './textos';

interface Props {
  turmaId: string;
  disciplinaId: string;
  periodoId: string;
  periodosDoAno: (anoLetivo: number) => Periodo[];
  aoCopiar: (quantidade: number) => void;
  aoCancelar: () => void;
}

/** Cópia de instrumentos de outra turma ou período (RF-NOT-09), com a prévia da lista de origem. */
export function CopiarInstrumentos({
  turmaId,
  disciplinaId,
  periodoId,
  periodosDoAno,
  aoCopiar,
  aoCancelar,
}: Props) {
  const { turmas } = useSessao();
  const [origemTurma, setOrigemTurma] = useState(turmaId);
  const [origemDisciplina, setOrigemDisciplina] = useState(disciplinaId);
  const [origemPeriodo, setOrigemPeriodo] = useState('');
  const [erro, setErro] = useState<string | null>(null);
  const [enviando, setEnviando] = useState(false);

  const turmaOrigem = turmas.find((t) => t.id === origemTurma);
  const periodos = useMemo(
    () => (turmaOrigem ? periodosDoAno(turmaOrigem.anoLetivo) : []),
    [turmaOrigem, periodosDoAno],
  );
  const pronto = origemTurma !== '' && origemDisciplina !== '' && origemPeriodo !== '';
  const mesmoDestino =
    origemTurma === turmaId && origemDisciplina === disciplinaId && origemPeriodo === periodoId;

  const previa = useRecurso(
    pronto ? `previa:${origemTurma}:${origemDisciplina}:${origemPeriodo}` : null,
    () => listarInstrumentos(origemTurma, origemDisciplina, origemPeriodo),
  );
  const lista = previa.dados?.instrumentos.filter((i) => i.ativo) ?? [];

  function trocarTurma(id: string) {
    setOrigemTurma(id);
    setOrigemDisciplina('');
    setOrigemPeriodo('');
  }

  async function copiar() {
    if (enviando) return;
    setEnviando(true);
    setErro(null);
    try {
      const r = await copiarInstrumentos(
        turmaId,
        { turmaId: origemTurma, disciplinaId: origemDisciplina, periodoId: origemPeriodo },
        { disciplinaId, periodoId },
      );
      aoCopiar(r.instrumentos.length);
    } catch (causa) {
      setErro(mensagemDoErro(causa));
    } finally {
      setEnviando(false);
    }
  }

  return (
    <DialogoModal titulo={T.copiaTitulo} descricao={T.copiaApoio} aoFechar={aoCancelar} largo>
      <div className="formulario__grade">
        <CampoSelecao
          id="copia-turma"
          rotulo={T.origemTurma}
          valor={origemTurma}
          aoMudar={trocarTurma}
          opcoes={turmas.map((t) => ({ valor: t.id, rotulo: t.nome }))}
        />
        <CampoSelecao
          id="copia-disciplina"
          rotulo={T.origemDisciplina}
          valor={origemDisciplina}
          aoMudar={(v) => {
            setOrigemDisciplina(v);
            setOrigemPeriodo('');
          }}
          opcaoVazia={T.escolha}
          opcoes={(turmaOrigem?.disciplinas ?? []).map((d) => ({ valor: d.id, rotulo: d.nome }))}
        />
        <CampoSelecao
          id="copia-periodo"
          rotulo={T.origemPeriodo}
          valor={origemPeriodo}
          aoMudar={setOrigemPeriodo}
          opcaoVazia={T.escolha}
          opcoes={periodos.map((p) => ({ valor: p.id, rotulo: T.periodoNome(p.numero) }))}
        />
      </div>

      {pronto && (
        <section aria-label={T.previa} aria-live="polite">
          <h3>{T.previa}</h3>
          {previa.erro ? (
            <p className="aviso aviso--erro" role="alert">
              {mensagemDoErro(previa.erro, T.erro404)}
            </p>
          ) : previa.carregando || !previa.dados ? (
            <p role="status">{T.previaCarregando}</p>
          ) : lista.length === 0 ? (
            <p className="texto-secundario">{T.previaVazia}</p>
          ) : (
            <ul className="instrumentos__previa">
              {lista.map((i) => (
                <li key={i.id}>
                  <strong>{T.nomeInstrumento(i.referencia, i.descricao)}</strong>
                  {' · '}
                  {ROTULO_TIPO[i.tipo]} · {formatarData(i.data)} ·{' '}
                  {T.pesoVale(formatarNota(i.peso, 0), formatarNota(i.valorMaximo, 0))} ·{' '}
                  {ROTULO_POLITICA[i.politicaAusencia]}
                </li>
              ))}
            </ul>
          )}
        </section>
      )}

      {erro && (
        <p className="aviso aviso--erro" role="alert">
          {erro}
        </p>
      )}

      <div className="acoes acoes--fim">
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          {T.cancelar}
        </button>
        <button
          type="button"
          className="botao botao--primario"
          aria-disabled={!pronto || mesmoDestino || lista.length === 0 || enviando ? true : undefined}
          onClick={() => {
            if (!pronto || mesmoDestino || lista.length === 0) return;
            void copiar();
          }}
        >
          {enviando ? T.copiando : T.copiarAgora}
        </button>
      </div>
    </DialogoModal>
  );
}
