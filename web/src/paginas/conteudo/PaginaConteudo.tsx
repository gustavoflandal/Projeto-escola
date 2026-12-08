import { useCallback, useMemo, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { flushSync } from 'react-dom';
import { useSearchParams } from 'react-router-dom';
import { aplicarConteudo, gravarConteudo, listarConteudos, obterChamadaDoDia } from '../../api/chamada';
import { mensagemM2 } from '../../api/erros';
import { listarAnosLetivos } from '../../api/estrutura';
import { listarObjetivos } from '../../api/objetivos';
import type { AulaChamada, NumeroPeriodo, RegistroConteudo } from '../../api/tipos';
import type { TurmaResumo } from '../../api/sessao';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import type { Periodo } from '../../componentes/contexto/selecao';
import { useContextoSelecao } from '../../componentes/contexto/useContextoSelecao';
import { useQuantidadePeriodos } from '../../componentes/contexto/useQuantidadePeriodos';
import { useTurmaDoContexto } from '../../componentes/contexto/useTurmaDoContexto';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { EstadoLista } from '../../componentes/dados/Tabela';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { useRecurso } from '../../componentes/dados/useRecurso';
import {
  CaixaMarcacao,
  Campo,
  CampoSelecao,
  CampoTextoLongo,
} from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario, type ErrosCampos } from '../../componentes/formulario/useFormulario';
import { useSessao } from '../../sessao/useSessao';
import { ordinalPeriodo } from '../../util/periodo';
import {
  dataValida,
  diaDaSemana,
  formatarData,
  hojeIso,
} from '../../util/formato';
import { GaleriaAnexos } from '../../componentes/galeria/GaleriaAnexos';
import { rotuloAula } from '../chamada/rotulos';
import './Conteudo.css';

const TEXTO_MAXIMO = 5000;
const TITULO_MAXIMO = 120;
const ID_TITULO_LISTA = 'conteudo-lista-titulo';

/** /conteudo (H-207, H-208): conteúdo diário do bimestre do contexto. */
export function PaginaConteudo() {
  const { turma, semTurmas } = useTurmaDoContexto();
  return (
    <main className="conteudo">
      <h1 id="conteudo-titulo" tabIndex={-1}>
        Conteúdo{turma ? ` — ${turma.nome}` : ''}
      </h1>
      {turma ? <Conteudos key={turma.id} turma={turma} /> : <AvisoSemTurma semTurmas={semTurmas} />}
    </main>
  );
}

function Conteudos({ turma }: { turma: TurmaResumo }) {
  const { usuario } = useSessao();
  const { selecao, alterar } = useContextoSelecao();
  const [params, setParams] = useSearchParams();
  const [status, setStatus] = useState('');
  const refStatus = useRef<HTMLParagraphElement>(null);
  const foco = useDevolverFoco(ID_TITULO_LISTA);
  const periodo = selecao.periodo;
  const totalPeriodos = useQuantidadePeriodos();
  const disciplina = turma.disciplinas.find((d) => d.id === selecao.disciplina) ?? null;

  const recurso = useRecurso(
    periodo ? `conteudos:${turma.id}:${periodo}:${disciplina?.id ?? ''}` : null,
    () =>
      listarConteudos(turma.id, {
        periodo: periodo as NumeroPeriodo,
        disciplinaId: disciplina?.id,
      }),
    {},
  );
  const anosLetivos = useRecurso('anos-letivos', listarAnosLetivos);
  const periodoDatas = useMemo(() => {
    if (!periodo || !anosLetivos.dados) return null;
    const ano = anosLetivos.dados.find((a) => a.ano === turma.anoLetivo);
    return ano?.periodos.find((b) => b.numero === periodo) ?? null;
  }, [periodo, anosLetivos.dados, turma.anoLetivo]);

  const editarData = params.get('editar');
  const editarAula = Number(params.get('aula')) || null;
  const editando = editarData !== null && dataValida(editarData);
  const podeRegistrar =
    usuario?.perfil === 'administrador' ||
    (usuario?.perfil === 'professor' &&
      (turma.organizacao === 'unidocente' ? turma.regente : turma.disciplinas.length > 0));

  function abrirEditor(data: string, ordem: number | null) {
    setParams((atuais) => {
      const proximos = new URLSearchParams(atuais);
      proximos.set('editar', data);
      if (ordem) proximos.set('aula', String(ordem));
      else proximos.delete('aula');
      return proximos;
    });
  }

  function fecharEditor() {
    foco.fechar(() =>
      setParams((atuais) => {
        const proximos = new URLSearchParams(atuais);
        proximos.delete('editar');
        proximos.delete('aula');
        return proximos;
      }),
    );
  }

  const itens = recurso.dados ?? [];

  // Selecionar conteúdo no listbox abre o editor
  function selecionarConteudo(valor: string) {
    if (!valor) return;
    const [d = '', o] = valor.split(':');
    if (!d) return;
    abrirEditor(d, Number(o) || null);
  }

  return (
    <>
      <p ref={refStatus} role="status" tabIndex={-1} className="texto-secundario">
        {status}
      </p>

      <section className="secao" aria-labelledby={ID_TITULO_LISTA}>
        <div className="secao__cabecalho">
          <h2 id={ID_TITULO_LISTA} tabIndex={-1}>
            {periodo ? `Conteúdos do ${periodo}º bimestre` : 'Conteúdos do bimestre'}
          </h2>
          {podeRegistrar && !editando && (
            <button
              type="button"
              id="conteudo-registrar"
              className="botao botao--primario"
              onClick={(e) => {
                foco.lembrar(e.currentTarget);
                abrirEditor(hojeIso(), null);
              }}
            >
              Novo conteúdo
            </button>
          )}
        </div>

        {!periodo ? (
          <div className="secao">
            <p className="aviso aviso--info">
              Escolha o bimestre para ver os conteúdos registrados.
            </p>
            <CampoSelecao
              id="conteudo-periodo"
              rotulo="Bimestre"
              valor=""
              aoMudar={(v) => alterar({ periodo: (Number(v) || null) as Periodo | null })}
              opcoes={Array.from({ length: totalPeriodos }, (_, i) => i + 1).map((n) => ({
                valor: String(n),
                rotulo: ordinalPeriodo(n, totalPeriodos),
              }))}
              opcaoVazia="Escolha o bimestre"
            />
          </div>
        ) : (
          <>
            {disciplina && (
              <p className="texto-secundario">
                Mostrando só {disciplina.nome} (disciplina escolhida no seletor de contexto).
              </p>
            )}
            <EstadoLista
              carregando={recurso.carregando}
              erro={recurso.erro ? mensagemM2(recurso.erro) : null}
              vazio={!recurso.dados}
              textoVazio=""
            />
            {recurso.dados && itens.length === 0 && !editando && (
              <EstadoTela estado="vazio" titulo="Nenhum conteúdo registrado">Nenhum conteúdo registrado neste bimestre.</EstadoTela>
            )}
            {itens.length > 0 && !editando && (
              <div className="campo">
                <label htmlFor="conteudo-selecionar" className="campo__rotulo">
                  Selecione um conteúdo para consultar ou editar
                </label>
                <select
                  id="conteudo-selecionar"
                  className="campo__controle"
                  value=""
                  onChange={(e) => selecionarConteudo(e.target.value)}
                >
                  <option value="">Selecione o conteúdo</option>
                  {itens.map((item) => (
                    <option key={`${item.data}:${item.ordem}`} value={`${item.data}:${item.ordem}`}>
                      {formatarData(item.data)} — {item.titulo || item.texto.slice(0, 60)}
                      {item.objetivoIds.length > 0 ? ` (${item.objetivoIds.length} obj.)` : ''}
                    </option>
                  ))}
                </select>
              </div>
            )}
          </>
        )}

        {editando && (
          <EditorConteudo
            turma={turma}
            data={editarData}
            ordem={editarAula}
            periodoMin={periodoDatas?.inicio}
            periodoMax={periodoDatas?.fim}
            periodoId={periodoDatas?.id}
            disciplina={disciplina}
            aoMudar={abrirEditor}
            aoFechar={fecharEditor}
            aoSalvar={(registro) => {
              recurso.recarregar();
              fecharEditor();
              flushSync(() =>
                setStatus(
                  `Conteúdo "${registro.titulo}" salvo.`,
                ),
              );
            }}
          />
        )}
      </section>
    </>
  );
}

/** Registrar ou editar o conteúdo de uma data e aula. */
function EditorConteudo({
  turma,
  data,
  ordem,
  periodoMin,
  periodoMax,
  periodoId,
  disciplina,
  aoMudar,
  aoFechar,
  aoSalvar,
}: {
  turma: TurmaResumo;
  data: string;
  ordem: number | null;
  periodoMin: string | undefined;
  periodoMax: string | undefined;
  periodoId: string | undefined;
  disciplina: { id: string; nome: string } | null;
  aoMudar: (data: string, ordem: number | null) => void;
  aoFechar: () => void;
  aoSalvar: (registro: RegistroConteudo) => void;
}) {
  const hoje = hojeIso();
  const dataMax = periodoMax && periodoMax < hoje ? periodoMax : hoje;
  const dataErro =
    data > hoje
      ? 'Só é possível registrar até a data de hoje.'
      : periodoMin && data < periodoMin
        ? 'Data anterior ao início do bimestre.'
        : periodoMax && data > periodoMax
          ? 'Data posterior ao fim do bimestre.'
          : undefined;
  const futura = data > dataMax;
  const dia = useRecurso(futura ? null : `dia:${turma.id}:${data}`, () =>
    obterChamadaDoDia(turma.id, data),
  );
  const porDisciplina = turma.organizacao === 'por_disciplina';
  const aulas = dia.dados?.aulas ?? [];
  const aula =
    aulas.find((a) => a.ordem === ordem) ?? aulas.find((a) => a.lancar) ?? aulas[0] ?? null;
  const diaLetivo = dia.dados?.diaLetivo;

  const refTitulo = useCallback((el: HTMLHeadingElement | null) => { el?.focus(); }, []);

  let corpo: ReactNode;
  let precisaFechar = true;
  if (futura) {
    corpo = null;
  } else if (dia.erro) {
    corpo = (
      <EstadoTela estado="erro" titulo="Não foi possível carregar o dia">{mensagemM2(dia.erro)}</EstadoTela>
    );
  } else if (dia.carregando || !dia.dados || !diaLetivo) {
    corpo = (
      <EstadoTela estado="carregando">Carregando o dia…</EstadoTela>
    );
  } else if (!diaLetivo.cadastrado || !diaLetivo.letivo) {
    corpo = (
      <p className="aviso aviso--info" role="status">
        {diaLetivo.cadastrado
          ? `${formatarData(data)} não é dia letivo${
              diaLetivo.motivoNaoLetivo ? `: ${diaLetivo.motivoNaoLetivo}` : ''
            }.`
          : `${formatarData(data)} não está no calendário da turma.`}
      </p>
    );
  } else if (aula === null) {
    corpo = (
      <EstadoTela estado="vazio" titulo="Sem aulas neste dia">Não há aulas na grade horária desta data.</EstadoTela>
    );
  } else {
    precisaFechar = false;
    corpo = (
      <>
        {porDisciplina && (
          <CampoSelecao
            id="conteudo-aula"
            rotulo="Aula"
            valor={String(aula.ordem)}
            aoMudar={(v) => aoMudar(data, Number(v))}
            opcoes={aulas.map((a) => ({
              valor: String(a.ordem),
              rotulo: `${rotuloAula(a)}${a.lancar ? '' : ' (somente consulta)'}`,
            }))}
          />
        )}
        {aula.lancar ? (
          <FormConteudo
            key={`${data}:${aula.ordem}`}
            turma={turma}
            data={data}
            aula={aula}
            periodoId={periodoId}
            disciplina={disciplina}
            aoCancelar={aoFechar}
            aoSalvar={aoSalvar}
          />
        ) : (
          <div className="secao">
            <p className="aviso aviso--info">
              Somente consulta: quem registra esta aula é{' '}
              {aula.professor?.nome ?? 'o professor da aula (a definir)'}.
            </p>
            {aula.conteudo && (
              <>
                <h3>{aula.conteudo.titulo}</h3>
                <p className="conteudo-item__texto">{aula.conteudo.texto}</p>
              </>
            )}
            {!aula.conteudo && <p className="texto-secundario">Nenhum conteúdo registrado.</p>}
            <div className="acoes">
              <button type="button" className="botao botao--secundario" onClick={aoFechar}>
                Fechar
              </button>
            </div>
          </div>
        )}
      </>
    );
  }

  return (
    <section className="cartao secao" aria-labelledby="conteudo-editor-titulo">
      <h2 id="conteudo-editor-titulo" ref={refTitulo} tabIndex={-1}>
        Conteúdo do dia
      </h2>
      <div className="formulario__grade">
        <Campo
          id="conteudo-data"
          rotulo="Data"
          tipo="date"
          valor={data}
          min={periodoMin}
          max={dataMax}
          aoMudar={(v) => {
            if (dataValida(v)) aoMudar(v, null);
          }}
          ajuda={dataValida(data) ? diaDaSemana(data) : undefined}
          erro={dataErro}
        />
      </div>

      {corpo}
      {precisaFechar && (
        <div className="acoes">
          <button type="button" className="botao botao--secundario" onClick={aoFechar}>
            Fechar
          </button>
        </div>
      )}
    </section>
  );
}

type CampoConteudo = 'titulo' | 'texto';

function FormConteudo({
  turma,
  data,
  aula,
  periodoId,
  disciplina,
  aoCancelar,
  aoSalvar,
}: {
  turma: TurmaResumo;
  data: string;
  aula: AulaChamada;
  periodoId: string | undefined;
  disciplina: { id: string; nome: string } | null;
  aoCancelar: () => void;
  aoSalvar: (registro: RegistroConteudo) => void;
}) {
  const campos = useMemo<Record<CampoConteudo, string>>(
    () => ({ titulo: 'conteudo-titulo-campo', texto: 'conteudo-texto' }),
    [],
  );
  const f = useFormulario<CampoConteudo>(campos);
  const [titulo, setTitulo] = useState(aula.conteudo?.titulo ?? '');
  const [texto, setTexto] = useState(aula.conteudo?.texto ?? '');
  const [objetivosSelecionados, setObjetivosSelecionados] = useState<string[]>(
    aula.conteudo?.objetivoIds ?? [],
  );
  const comRegente = turma.organizacao === 'unidocente';

  const disciplinaIdParaObjetivos = comRegente ? disciplina?.id : aula.disciplina?.id;

  const chaveObjetivos =
    disciplinaIdParaObjetivos && periodoId
      ? `objetivos:${turma.id}:${disciplinaIdParaObjetivos}:${periodoId}`
      : null;
  const objetivosRecurso = useRecurso(chaveObjetivos, () =>
    listarObjetivos(turma.id, periodoId ?? '', disciplinaIdParaObjetivos ?? ''),
  );

  const objetivoIdsVinculados = new Set(aula.conteudo?.objetivoIds ?? []);
  const objetivosDoConteudo = (objetivosRecurso.dados?.objetivos ?? [])
    .filter((o) => o.ativo && objetivoIdsVinculados.has(o.id));

  function toggleObjetivo(id: string) {
    setObjetivosSelecionados((atual) =>
      atual.includes(id) ? atual.filter((x) => x !== id) : [...atual, id],
    );
  }

  function validar(): ErrosCampos<CampoConteudo> {
    const tituloLimpo = titulo.trim();
    if (tituloLimpo === '') return { titulo: 'Dê um título ao conteúdo.' };
    if (tituloLimpo.length > TITULO_MAXIMO) return { titulo: `Use até ${TITULO_MAXIMO} caracteres.` };

    const textoLimpo = texto.trim();
    if (textoLimpo === '') return { texto: 'Escreva o conteúdo trabalhado na aula.' };
    if (textoLimpo.length > TEXTO_MAXIMO) return { texto: `Use até ${TEXTO_MAXIMO} caracteres.` };
    return {};
  }

  async function enviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar,
      acao: async () => {
        const disciplinaIds = comRegente && disciplina ? [disciplina.id] : [];
        const registro = await gravarConteudo(turma.id, data, aula.ordem, {
          titulo: titulo.trim(),
          texto: texto.trim(),
          ...(comRegente ? { disciplinaIds } : {}),
          objetivoIds: objetivosSelecionados,
        });
        aoSalvar(registro);
      },
    });
  }

  const aplicado = aula.conteudo?.aplicado === true;

  if (aplicado) {
    return (
      <div className="secao" aria-label="Conteúdo da aula">
        <p className="aviso aviso--info" role="status">
          Este conteúdo já foi aplicado e não pode ser editado.
        </p>
        <h3>{aula.conteudo!.titulo}</h3>
        <p className="conteudo-item__texto">{aula.conteudo!.texto}</p>

        {objetivosDoConteudo.length > 0 && (
          <fieldset className="campo">
            <legend className="campo__rotulo">Objetivos vinculados</legend>
            <ul className="conteudo-objetivos">
              {objetivosDoConteudo.map((obj) => (
                <li key={obj.id}>
                  {obj.referencia ? `${obj.referencia} — ${obj.descricao}` : obj.descricao}
                </li>
              ))}
            </ul>
          </fieldset>
        )}

        <GaleriaAnexos
          tipoVinculo="conteudo_aula"
          vinculoId={`${turma.id}:${data}:${aula.ordem}`}
          somenteLeitura
        />
        <div className="acoes">
          <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
            Fechar
          </button>
        </div>
      </div>
    );
  }

  return (
    <form
      className="formulario"
      onSubmit={(e) => void enviar(e)}
      noValidate
      aria-label="Conteúdo da aula"
    >
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      {comRegente && (
        <p className="texto-secundario">
          Disciplina:{' '}
          <strong>{disciplina ? disciplina.nome : 'todas'}</strong>
        </p>
      )}
      <Campo
        id="conteudo-titulo-campo"
        rotulo="Título"
        tipo="text"
        valor={titulo}
        aoMudar={setTitulo}
        erro={f.erros.titulo}
        ajuda={`Aparece no listbox de conteúdos. Até ${TITULO_MAXIMO} caracteres.`}
      />
      <CampoTextoLongo
        id="conteudo-texto"
        rotulo="Conteúdo trabalhado"
        valor={texto}
        aoMudar={setTexto}
        erro={f.erros.texto}
        maxLength={TEXTO_MAXIMO}
        linhas={5}
        ajuda={`Até ${TEXTO_MAXIMO} caracteres.`}
      />

      {objetivosDoConteudo.length > 0 && (
        <fieldset className="campo">
          <legend className="campo__rotulo">Objetivos vinculados</legend>
          <div className="conteudo-objetivos">
            {objetivosDoConteudo.map((obj) => (
              <CaixaMarcacao
                key={obj.id}
                id={`obj-${obj.id}`}
                rotulo={obj.referencia ? `${obj.referencia} — ${obj.descricao}` : obj.descricao}
                marcado={objetivosSelecionados.includes(obj.id)}
                aoMudar={() => toggleObjetivo(obj.id)}
              />
            ))}
          </div>
        </fieldset>
      )}

      <GaleriaAnexos
        tipoVinculo="conteudo_aula"
        vinculoId={`${turma.id}:${data}:${aula.ordem}`}
        somenteLeitura={false}
      />
      <div className="acoes">
        <BotaoEnviar enviando={f.enviando} texto="Salvar conteúdo" textoEnviando="Salvando…" />
        {aula.conteudo && !aula.conteudo.aplicado && (
          <BotaoAplicar turmaId={turma.id} data={data} ordem={aula.ordem} aoAplicar={aoSalvar} />
        )}
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}

function BotaoAplicar({
  turmaId,
  data,
  ordem,
  aoAplicar,
}: {
  turmaId: string;
  data: string;
  ordem: number;
  aoAplicar: (registro: RegistroConteudo) => void;
}) {
  const [aplicando, setAplicando] = useState(false);

  async function marcarAplicado() {
    setAplicando(true);
    try {
      await aplicarConteudo(turmaId, data, ordem);
      const dia = await obterChamadaDoDia(turmaId, data);
      const aulaAtual = dia.aulas.find((a) => a.ordem === ordem);
      if (aulaAtual?.conteudo) {
        const reg: RegistroConteudo = {
          data,
          ordem,
          disciplina: aulaAtual.disciplina,
          titulo: aulaAtual.conteudo.titulo,
          texto: aulaAtual.conteudo.texto,
          disciplinas: aulaAtual.conteudo.disciplinas,
          registradoPor: aulaAtual.conteudo.registradoPor,
          atualizadoEm: aulaAtual.conteudo.atualizadoEm,
          objetivoIds: aulaAtual.conteudo.objetivoIds,
          aplicado: true,
        };
        aoAplicar(reg);
      }
    } finally {
      setAplicando(false);
    }
  }

  return (
    <button
      type="button"
      className="botao botao--primario"
      disabled={aplicando}
      onClick={() => void marcarAplicado()}
    >
      {aplicando ? 'Aplicando…' : 'Aplicar conteúdo'}
    </button>
  );
}
