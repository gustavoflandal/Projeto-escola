import { useMemo, useState, type FormEvent } from 'react';
import {
  TIPOS_INSTRUMENTO,
  criarInstrumento,
  editarInstrumento,
  type CorpoInstrumento,
  type EdicaoInstrumento,
  type Instrumento,
  type PoliticaAusencia,
  type TipoInstrumento,
} from '../../api/notas';
import { distribuirErro } from '../../api/erros';
import { DialogoModal } from '../../componentes/dados/DialogoModal';
import { Campo, CampoSelecao, CampoTextoLongo } from '../../componentes/formulario/Campo';
import { GrupoOpcoes } from '../../componentes/formulario/GrupoOpcoes';
import { AvisoErro } from '../../componentes/formulario/Partes';
import { formatarData, formatarNota } from '../../util/formato';
import { paraTextoDaApi } from '../../util/centesimos';
import { ROTULO_TIPO, T_INSTRUMENTOS as T } from './textos';

interface Contexto {
  turmaId: string;
  disciplinaId: string;
  periodoId: string;
  inicio: string;
  fim: string;
  /** Valor máximo sugerido (a máxima da escala do perfil, vinda de `perfil.escala` da lista). */
  maximoSugerido: string;
  /** Referência sugerida ("P3"), segundo a posição do novo instrumento. */
  referenciaSugerida: string;
  /** Data sugerida, já dentro do período. */
  dataSugerida: string;
}

interface Form {
  tipo: TipoInstrumento;
  referencia: string;
  descricao: string;
  data: string;
  peso: string;
  valorMaximo: string;
  politicaAusencia: PoliticaAusencia;
}

const CAMPOS = ['tipo', 'referencia', 'descricao', 'data', 'peso', 'valorMaximo', 'politicaAusencia'] as const;
type CampoForm = (typeof CAMPOS)[number];

function valorInicial(i: Instrumento | null, c: Contexto): Form {
  if (i) {
    return {
      tipo: i.tipo,
      referencia: i.referencia ?? '',
      descricao: i.descricao,
      data: i.data,
      peso: formatarNota(i.peso).replace('—', ''),
      valorMaximo: formatarNota(i.valorMaximo).replace('—', ''),
      politicaAusencia: i.politicaAusencia,
    };
  }
  return {
    tipo: 'prova',
    referencia: c.referenciaSugerida,
    descricao: '',
    data: c.dataSugerida,
    peso: '1',
    valorMaximo: formatarNota(c.maximoSugerido).replace('—', ''),
    // Provisório D-81: a ausência fica fora da média por padrão.
    politicaAusencia: 'fora',
  };
}

interface Props {
  contexto: Contexto;
  /** Instrumento em edição; nulo = novo. */
  instrumento: Instrumento | null;
  aoSalvar: (mediasAfetadas: boolean) => void;
  aoCancelar: () => void;
}

/** Formulário de instrumento (novo ou edição), em diálogo (M9a, 10.2). */
export function FormularioInstrumento({ contexto, instrumento, aoSalvar, aoCancelar }: Props) {
  const inicial = useMemo(() => valorInicial(instrumento, contexto), [instrumento, contexto]);
  const [f, setF] = useState<Form>(inicial);
  const [erros, setErros] = useState<Partial<Record<CampoForm, string>>>({});
  const [geral, setGeral] = useState<string | null>(null);
  const [enviando, setEnviando] = useState(false);
  const [confirmando, setConfirmando] = useState(false);
  const mudar = (parcial: Partial<Form>) => {
    setConfirmando(false);
    setF((a) => ({ ...a, ...parcial }));
  };

  const recalculaMedias =
    instrumento !== null &&
    (f.peso !== inicial.peso ||
      f.valorMaximo !== inicial.valorMaximo ||
      f.politicaAusencia !== inicial.politicaAusencia) &&
    instrumento.totais.lancados + instrumento.totais.ausentes + instrumento.totais.dispensados > 0;

  async function enviar(e: FormEvent) {
    e.preventDefault();
    if (enviando) return;
    // Presença: o servidor confere limites e casas (400 com `campos`).
    const locais: Partial<Record<CampoForm, string>> = {};
    if (f.descricao.trim() === '') locais.descricao = T.informe;
    if (f.data === '') locais.data = T.informe;
    if (f.peso.trim() === '') locais.peso = T.informe;
    if (f.valorMaximo.trim() === '') locais.valorMaximo = T.informe;
    setErros(locais);
    setGeral(null);
    if (Object.keys(locais).length > 0) {
      const primeiro = CAMPOS.find((c) => locais[c]);
      if (primeiro) document.getElementById(`instrumento-${primeiro}`)?.focus();
      return;
    }
    if (recalculaMedias && !confirmando) {
      setConfirmando(true);
      return;
    }
    setEnviando(true);
    try {
      const corpo: CorpoInstrumento = {
        tipo: f.tipo,
        referencia: f.referencia.trim(),
        descricao: f.descricao.trim(),
        peso: paraTextoDaApi(f.peso),
        valorMaximo: paraTextoDaApi(f.valorMaximo),
        data: f.data,
        politicaAusencia: f.politicaAusencia,
      };
      if (instrumento) {
        const alteracao: EdicaoInstrumento = {};
        if (f.tipo !== inicial.tipo) alteracao.tipo = corpo.tipo;
        if (f.referencia !== inicial.referencia) alteracao.referencia = corpo.referencia;
        if (f.descricao !== inicial.descricao) alteracao.descricao = corpo.descricao;
        if (f.data !== inicial.data) alteracao.data = corpo.data;
        if (f.peso !== inicial.peso) alteracao.peso = corpo.peso;
        if (f.valorMaximo !== inicial.valorMaximo) alteracao.valorMaximo = corpo.valorMaximo;
        if (f.politicaAusencia !== inicial.politicaAusencia) {
          alteracao.politicaAusencia = corpo.politicaAusencia;
        }
        const r = await editarInstrumento(instrumento.id, alteracao);
        aoSalvar(r.mediasAfetadas === true);
      } else {
        await criarInstrumento(contexto.turmaId, contexto.disciplinaId, contexto.periodoId, corpo);
        aoSalvar(false);
      }
    } catch (causa) {
      const d = distribuirErro<CampoForm>(causa, CAMPOS, {
        NOTA_ACIMA_DO_MAXIMO: 'valorMaximo',
        DATA_FORA_DO_PERIODO: 'data',
        TIPO_COM_NOTAS: 'tipo',
      });
      setErros(d.campos);
      setGeral(d.geral ?? null);
      setConfirmando(false);
    } finally {
      setEnviando(false);
    }
  }

  return (
    <DialogoModal titulo={instrumento ? T.formEditar : T.formNovo} aoFechar={aoCancelar}>
      <form className="formulario" onSubmit={(e) => void enviar(e)} noValidate>
        {geral && <AvisoErro id="instrumento-erro-geral">{geral}</AvisoErro>}
        <div className="formulario__grade">
          <CampoSelecao
            id="instrumento-tipo"
            rotulo={T.tipo}
            valor={f.tipo}
            aoMudar={(v) => mudar({ tipo: v as TipoInstrumento })}
            opcoes={TIPOS_INSTRUMENTO.map((t) => ({ valor: t, rotulo: ROTULO_TIPO[t] }))}
            erro={erros.tipo}
          />
          <Campo
            id="instrumento-referencia"
            rotulo={T.referencia}
            tipo="text"
            valor={f.referencia}
            aoMudar={(v) => mudar({ referencia: v })}
            maxLength={20}
            ajuda={T.referenciaAjuda}
            erro={erros.referencia}
          />
        </div>
        <CampoTextoLongo
          id="instrumento-descricao"
          rotulo={T.descricao}
          valor={f.descricao}
          aoMudar={(v) => mudar({ descricao: v })}
          maxLength={500}
          ajuda={T.descricaoAjuda}
          erro={erros.descricao}
        />
        <div className="formulario__grade">
          <Campo
            id="instrumento-data"
            rotulo={T.data}
            tipo="date"
            valor={f.data}
            aoMudar={(v) => mudar({ data: v })}
            min={contexto.inicio}
            max={contexto.fim}
            ajuda={T.dataAjuda(formatarData(contexto.inicio), formatarData(contexto.fim))}
            erro={erros.data}
            obrigatorio
          />
          <Campo
            id="instrumento-peso"
            rotulo={T.peso}
            tipo="text"
            modoEntrada="decimal"
            valor={f.peso}
            aoMudar={(v) => mudar({ peso: v })}
            ajuda={T.pesoAjuda}
            erro={erros.peso}
            obrigatorio
          />
          <Campo
            id="instrumento-valorMaximo"
            rotulo={T.valorMaximo}
            tipo="text"
            modoEntrada="decimal"
            valor={f.valorMaximo}
            aoMudar={(v) => mudar({ valorMaximo: v })}
            ajuda={T.valorMaximoAjuda}
            erro={erros.valorMaximo}
            obrigatorio
          />
        </div>
        <GrupoOpcoes
          id="instrumento-politicaAusencia"
          legenda={T.politica}
          nome="instrumento-politica"
          valor={f.politicaAusencia}
          opcoes={[
            { valor: 'fora', titulo: T.politicaFora, descricao: T.politicaForaDescricao },
            { valor: 'zero', titulo: T.politicaZero, descricao: T.politicaZeroDescricao },
          ]}
          aoMudar={(v) => mudar({ politicaAusencia: v })}
          erro={erros.politicaAusencia}
        />
        {confirmando && (
          <p className="aviso aviso--atencao" role="alert">
            {T.confirmarRecalculo}
          </p>
        )}
        <div className="acoes acoes--fim">
          <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
            {T.cancelar}
          </button>
          <button
            type="submit"
            className="botao botao--primario"
            aria-disabled={enviando ? true : undefined}
          >
            {enviando ? T.salvando : confirmando ? T.confirmarSalvar : T.salvar}
          </button>
        </div>
      </form>
    </DialogoModal>
  );
}

export type { Contexto as ContextoFormularioInstrumento };
