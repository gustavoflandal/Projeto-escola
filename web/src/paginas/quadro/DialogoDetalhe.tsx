import type { CelulaDisciplina } from '../../api/tipos';
import { DialogoModal } from '../../componentes/dados/DialogoModal';
import { DetalhePeriodos } from './DetalhePeriodos';
import { T_DETALHE } from './textos';

interface Props {
  alunoNome: string;
  celula: CelulaDisciplina;
  nomePeriodo: (numero: number) => string;
  aoFechar: () => void;
}

/** Detalhe da célula para quem não ajusta a nota (M9a, 10.4): modalidade, cobertura e composição por período. */
export function DialogoDetalhe({ alunoNome, celula, nomePeriodo, aoFechar }: Props) {
  return (
    <DialogoModal titulo={T_DETALHE.tituloDialogo} descricao={`${alunoNome} · ${celula.nome}`} aoFechar={aoFechar}>
      <DetalhePeriodos celula={celula} nomePeriodo={nomePeriodo} />
      <div className="acoes acoes--fim">
        <button type="button" className="botao botao--secundario" onClick={aoFechar}>
          {T_DETALHE.fechar}
        </button>
      </div>
    </DialogoModal>
  );
}
