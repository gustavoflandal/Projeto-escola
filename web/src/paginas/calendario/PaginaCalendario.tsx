import { Fragment, useMemo, useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import { ErroApi } from '../../api/cliente';
import {
  alterarDiaLetivo,
  incluirDiasLetivos,
  listarDiasLetivos,
  removerDiaLetivo,
} from '../../api/estrutura';
import { mensagemDoErro } from '../../api/erros';
import type {
  DiaLetivo,
  DiaSemana,
  InclusaoDias,
  NumeroPeriodo,
  ResultadoInclusao,
  TotalPeriodo,
} from '../../api/tipos';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import { useTurmaDoContexto } from '../../componentes/contexto/useTurmaDoContexto';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { Tabela } from '../../componentes/dados/Tabela';
import { Paginacao } from '../../componentes/dados/Paginacao';
import { fatiar, totalDePaginas, usePaginaNaUrl } from '../../componentes/dados/usePaginaNaUrl';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CaixaMarcacao, Campo, CampoSelecao } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario, type ErrosCampos } from '../../componentes/formulario/useFormulario';
import { dataValida, diaDaSemana, formatarData } from '../../util/formato';

const DIAS_SEMANA: readonly { valor: DiaSemana; rotulo: string }[] = [
  { valor: 1, rotulo: 'Segunda' },
  { valor: 2, rotulo: 'Terça' },
  { valor: 3, rotulo: 'Quarta' },
  { valor: 4, rotulo: 'Quinta' },
  { valor: 5, rotulo: 'Sexta' },
  { valor: 6, rotulo: 'Sábado' },
];

/** "3 dias criados, 1 já existia." */
function textoResultado({ criados, ignorados }: ResultadoInclusao): string {
  const parteCriados = criados === 1 ? '1 dia criado' : `${criados} dias criados`;
  const parteIgnorados = ignorados === 1 ? '1 já existia' : `${ignorados} já existiam`;
  return `${parteCriados}, ${parteIgnorados}.`;
}

/** Conferência dos dias letivos contra o previsto, sempre por texto. */
function conferencia(total: TotalPeriodo): { texto: string; diverge: boolean } {
  if (total.previstos === null || total.previstos === undefined) {
    return { texto: 'Sem previsão cadastrada', diverge: false };
  }
  const diferenca = total.letivos - total.previstos;
  if (diferenca === 0) return { texto: 'Confere com o previsto', diverge: false };
  const dias = Math.abs(diferenca) === 1 ? '1 dia' : `${Math.abs(diferenca)} dias`;
  return {
    texto: diferenca < 0 ? `Diverge: faltam ${dias}` : `Diverge: ${dias} a mais`,
    diverge: true,
  };
}

/** Acrescenta à mensagem as datas recusadas por DATA_FORA_DOS_PERIODOS. */
function detalharDatasFora(erro: unknown): unknown {
  if (!(erro instanceof ErroApi) || erro.codigo !== 'DATA_FORA_DOS_PERIODOS') return erro;
  const detalhes = Object.entries(erro.campos ?? {}).map(([chave, texto]) =>
    dataValida(chave) ? `${formatarData(chave)}: ${texto}` : texto,
  );
  const mensagem = detalhes.length ? `${erro.mensagem} ${detalhes.join('; ')}.` : erro.mensagem;
  return new ErroApi(erro.status, erro.codigo, mensagem);
}

/** /calendario (H-109, H-110): dias letivos da turma do contexto. */
export function PaginaCalendario() {
  const { turma, podeEditar, semTurmas } = useTurmaDoContexto();
  return (
    <main className="conteudo pilha">
      <div className="pagina-cabecalho">
        <h1>Calendário{turma ? ` — ${turma.nome}` : ''}</h1>
      </div>
      {turma ? (
        <Calendario key={turma.id} turmaId={turma.id} podeEditar={podeEditar} />
      ) : (
        <AvisoSemTurma semTurmas={semTurmas} />
      )}
    </main>
  );
}

function Calendario({ turmaId, podeEditar }: { turmaId: string; podeEditar: boolean }) {
  const recurso = useRecurso(`dias:${turmaId}`, () => listarDiasLetivos(turmaId));
  const [status, setStatus] = useState('');
  const refStatus = useRef<HTMLParagraphElement>(null);
  const dias = recurso.dados?.dias ?? [];
  const totais = [...(recurso.dados?.totais ?? [])].sort(
    (a, b) => a.periodoNumero - b.periodoNumero,
  );
  const periodos = [...new Set(dias.map((d) => d.periodoNumero))].sort();

  /** Mostra o resultado; com `focar`, leva o foco à mensagem (quando a linha de origem some). */
  function anunciar(texto: string, focar = true) {
    flushSync(() => setStatus(texto));
    if (focar) refStatus.current?.focus();
  }

  return (
    <div className="pilha">
      <p ref={refStatus} role="status" tabIndex={-1} className="texto-secundario">
        {status}
      </p>

      {podeEditar && (
        <div className="formulario__grade formulario__grade--esticar">
          <FormLote
            turmaId={turmaId}
            aoIncluir={(r) => {
              recurso.recarregar();
              anunciar(textoResultado(r));
            }}
          />
          <FormAvulsa
            turmaId={turmaId}
            aoIncluir={(r) => {
              recurso.recarregar();
              anunciar(textoResultado(r));
            }}
          />
        </div>
      )}

      {recurso.erro ? (
        <EstadoTela
          estado="erro"
          titulo="Não foi possível abrir o calendário"
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              Tentar de novo
            </button>
          }
        >
          {mensagemDoErro(recurso.erro, 'Turma não encontrada ou fora do seu alcance.')}
        </EstadoTela>
      ) : (
        !recurso.dados && <EstadoTela estado="carregando">Carregando o calendário…</EstadoTela>
      )}

      {totais.length > 0 && (
        <Tabela legenda="Dias letivos por bimestre, comparados com o previsto">
          <thead>
            <tr>
              <th scope="col">Bimestre</th>
              <th scope="col" className="numero">
                Dias letivos
              </th>
              <th scope="col" className="numero">
                Previstos
              </th>
              <th scope="col">Conferência</th>
            </tr>
          </thead>
          <tbody>
            {totais.map((t) => {
              const c = conferencia(t);
              return (
                <tr key={t.periodoNumero}>
                  <th scope="row">{t.periodoNumero}º bimestre</th>
                  <td className="numero">{t.letivos}</td>
                  <td className="numero">{t.previstos ?? '—'}</td>
                  <td>
                    <span className={c.diverge ? 'selo selo--atencao' : 'selo'}>{c.texto}</span>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </Tabela>
      )}

      {recurso.dados && dias.length === 0 && (
        <EstadoTela estado="vazio" titulo="Nenhum dia letivo cadastrado">
          {podeEditar
            ? 'Use a inclusão por período, acima, para montar o calendário.'
            : 'A coordenação ainda não montou o calendário desta turma.'}
        </EstadoTela>
      )}

      {periodos.map((numero) => (
        <section
          key={numero}
          className="pilha pilha--p"
          aria-labelledby={`periodo-${numero}-titulo`}
        >
          <h2 id={`periodo-${numero}-titulo`} tabIndex={-1}>
            {numero}º bimestre
          </h2>
          <TabelaDias
            numero={numero}
            dias={dias.filter((d) => d.periodoNumero === numero)}
            podeEditar={podeEditar}
            aoAlterar={(texto, linhaSai) => {
              recurso.recarregar();
              anunciar(texto, linhaSai);
            }}
          />
        </section>
      ))}
    </div>
  );
}

function TabelaDias({
  numero,
  dias,
  podeEditar,
  aoAlterar,
}: {
  numero: NumeroPeriodo;
  dias: DiaLetivo[];
  podeEditar: boolean;
  /** `linhaSai`: o dia foi removido ou mudou de bimestre, então o botão de origem some. */
  aoAlterar: (texto: string, linhaSai: boolean) => void;
}) {
  const [editando, setEditando] = useState<string | null>(null);
  const foco = useDevolverFoco(`periodo-${numero}-titulo`);
  const ordenados = [...dias].sort((a, b) => a.data.localeCompare(b.data));
  const colunas = podeEditar ? 4 : 3;
  // Paginação na tela acima de 25 dias (ADR-0013), uma página por bimestre na URL.
  // Os totais por bimestre (acima) continuam sobre a lista inteira.
  const [paginaUrl, definirPagina] = usePaginaNaUrl(`paginaB${numero}`);
  const totalPaginas = totalDePaginas(ordenados.length);
  const pagina = Math.min(paginaUrl, totalPaginas);
  const visiveis = fatiar(ordenados, pagina);

  return (
    <>
      <Tabela legenda={`Dias do ${numero}º bimestre`} legendaOculta>
        <thead>
          <tr>
            <th scope="col">Data</th>
            <th scope="col">Dia da semana</th>
            <th scope="col">Situação</th>
            {podeEditar && <th scope="col">Ações</th>}
          </tr>
        </thead>
        <tbody>
          {visiveis.map((d) => (
            <Fragment key={d.id}>
              <tr className={d.letivo ? undefined : 'tabela__linha--inativa'}>
                <th scope="row">{formatarData(d.data)}</th>
                <td>{diaDaSemana(d.data)}</td>
                <td>
                  {d.letivo ? (
                    'Letivo'
                  ) : (
                    <span className="selo">Não letivo: {d.motivoNaoLetivo || 'sem motivo'}</span>
                  )}
                  {d.periodoCorrigido && (
                    <span className="texto-secundario texto-pequeno"> (bimestre corrigido)</span>
                  )}
                </td>
                {podeEditar && (
                  <td className="tabela__acoes">
                    <button
                      type="button"
                      className="botao botao--secundario"
                      id={`dia-alterar-${d.id}`}
                      aria-label={`Alterar ${formatarData(d.data)}`}
                      aria-expanded={editando === d.id}
                      onClick={(e) => {
                        foco.lembrar(e.currentTarget);
                        setEditando((atual) => (atual === d.id ? null : d.id));
                      }}
                    >
                      Alterar
                    </button>
                  </td>
                )}
              </tr>
              {editando === d.id && (
                <tr>
                  <td colSpan={colunas}>
                    <EditorDia
                      dia={d}
                      aoCancelar={() => foco.fechar(() => setEditando(null))}
                      aoConcluir={(texto, linhaSai) => {
                        if (linhaSai) setEditando(null);
                        else foco.fechar(() => setEditando(null));
                        aoAlterar(texto, linhaSai);
                      }}
                    />
                  </td>
                </tr>
              )}
            </Fragment>
          ))}
        </tbody>
      </Tabela>
      <Paginacao
        rotulo={`dias do ${numero}º bimestre`}
        pagina={pagina}
        totalPaginas={totalPaginas}
        totalItens={ordenados.length}
        nomeItens="dias"
        aoMudar={definirPagina}
        idInicioLista={`periodo-${numero}-titulo`}
      />
    </>
  );
}

type CampoDia = 'letivo' | 'motivoNaoLetivo' | 'periodoNumero';

/** Dia não letivo com motivo (RF-CAL-05), correção do bimestre (RF-CAL-03) e remoção. */
function EditorDia({
  dia,
  aoCancelar,
  aoConcluir,
}: {
  dia: DiaLetivo;
  aoCancelar: () => void;
  aoConcluir: (texto: string, linhaSai: boolean) => void;
}) {
  const camposDia = useMemo<Record<CampoDia, string>>(
    () => ({
      letivo: `dia-${dia.id}-letivo`,
      motivoNaoLetivo: `dia-${dia.id}-motivo`,
      periodoNumero: `dia-${dia.id}-periodo`,
    }),
    [dia.id],
  );
  const f = useFormulario<CampoDia>(camposDia);
  const [letivo, setLetivo] = useState(dia.letivo);
  const [motivo, setMotivo] = useState(dia.motivoNaoLetivo ?? '');
  const [periodo, setPeriodo] = useState(String(dia.periodoNumero));
  const [erroRemover, setErroRemover] = useState<string | null>(null);
  const data = formatarData(dia.data);
  // O bimestre corrigido precisa ser vizinho do derivado da data; o servidor confere.
  const vizinhos = ([1, 2, 3, 4] as NumeroPeriodo[]).filter(
    (n) => Math.abs(n - dia.periodoNumero) <= 1,
  );

  function validar(): ErrosCampos<CampoDia> {
    const erros: ErrosCampos<CampoDia> = {};
    if (!letivo && motivo.trim() === '') {
      erros.motivoNaoLetivo = 'Informe o motivo, por exemplo feriado ou conselho de classe.';
    } else if (motivo.trim().length > 100) {
      erros.motivoNaoLetivo = 'Use até 100 caracteres.';
    }
    return erros;
  }

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar,
      acao: async () => {
        const numero = Number(periodo) as NumeroPeriodo;
        await alterarDiaLetivo(dia.id, {
          letivo,
          motivoNaoLetivo: letivo ? null : motivo.trim(),
          ...(numero !== dia.periodoNumero ? { periodoNumero: numero } : {}),
        });
        aoConcluir(`Dia ${data} atualizado.`, numero !== dia.periodoNumero);
      },
    });
  }

  async function remover(): Promise<boolean> {
    try {
      await removerDiaLetivo(dia.id);
      aoConcluir(`Dia ${data} removido do calendário.`, true);
      return true;
    } catch (erro) {
      setErroRemover(mensagemDoErro(erro));
      return false;
    }
  }

  return (
    <div className="pilha pilha--p">
      <form
        className="formulario"
        onSubmit={(e) => void aoEnviar(e)}
        noValidate
        aria-label={`Alterar o dia ${data}`}
      >
        {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
        <div className="formulario__grade">
          <CaixaMarcacao
            id={`dia-${dia.id}-letivo`}
            rotulo="Dia letivo"
            marcado={letivo}
            aoMudar={setLetivo}
            erro={f.erros.letivo}
          />
          {!letivo && (
            <Campo
              id={`dia-${dia.id}-motivo`}
              rotulo="Motivo de não ser letivo"
              tipo="text"
              valor={motivo}
              aoMudar={setMotivo}
              erro={f.erros.motivoNaoLetivo}
              maxLength={100}
              obrigatorio
            />
          )}
          <CampoSelecao
            id={`dia-${dia.id}-periodo`}
            rotulo="Bimestre"
            valor={periodo}
            aoMudar={setPeriodo}
            opcoes={vizinhos.map((n) => ({ valor: String(n), rotulo: `${n}º bimestre` }))}
            erro={f.erros.periodoNumero}
            ajuda="Corrija só se a data foi atribuída ao bimestre errado."
          />
        </div>
        <div className="acoes">
          <BotaoEnviar enviando={f.enviando} texto="Salvar" textoEnviando="Salvando…" />
          <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
            Cancelar
          </button>
          <Confirmacao
            rotulo="Remover dia"
            rotuloAcessivel={`Remover dia ${data}`}
            pergunta={`Remover ${data} do calendário da turma?`}
            textoConfirmar="Remover"
            textoConfirmando="Removendo…"
            variante="perigo"
            aoConfirmar={remover}
          />
        </div>
      </form>
      {erroRemover && (
        <p className="aviso aviso--erro" role="alert">
          {erroRemover}
        </p>
      )}
    </div>
  );
}

type CampoLote = 'inicio' | 'fim' | 'diasSemana';
const CAMPOS_LOTE: Record<CampoLote, string> = {
  inicio: 'lote-inicio',
  fim: 'lote-fim',
  diasSemana: 'lote-dia-1',
};
const CAMPOS_AVULSA = { data: 'avulsa-data' } as const;

/** Inclusão em lote por período e dias da semana (padrão: segunda a sexta). */
function FormLote({
  turmaId,
  aoIncluir,
}: {
  turmaId: string;
  aoIncluir: (r: ResultadoInclusao) => void;
}) {
  const f = useFormulario<CampoLote>(CAMPOS_LOTE);
  const [inicio, setInicio] = useState('');
  const [fim, setFim] = useState('');
  const [semana, setSemana] = useState<DiaSemana[]>([1, 2, 3, 4, 5]);

  function alternarDia(dia: DiaSemana, marcado: boolean) {
    setSemana((atual) =>
      marcado ? [...new Set([...atual, dia])].sort() : atual.filter((d) => d !== dia),
    );
  }

  function validar(): ErrosCampos<CampoLote> {
    const erros: ErrosCampos<CampoLote> = {};
    if (!dataValida(inicio)) erros.inicio = 'Informe a data inicial.';
    if (!dataValida(fim)) erros.fim = 'Informe a data final.';
    else if (dataValida(inicio) && fim < inicio) erros.fim = 'A data final vem antes da inicial.';
    if (semana.length === 0) erros.diasSemana = 'Marque ao menos um dia da semana.';
    return erros;
  }

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar,
      apelidos: {
        'intervalo.inicio': 'inicio',
        'intervalo.fim': 'fim',
        'intervalo.diasSemana': 'diasSemana',
      },
      acao: async () => {
        const dados: InclusaoDias = { intervalo: { inicio, fim, diasSemana: semana } };
        try {
          aoIncluir(await incluirDiasLetivos(turmaId, dados));
        } catch (erro) {
          throw detalharDatasFora(erro);
        }
      },
    });
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="lote-titulo"
    >
      <h2 id="lote-titulo">Incluir dias por período</h2>
      <p className="texto-secundario">
        Datas já cadastradas são ignoradas; o bimestre de cada dia vem da data.
      </p>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="formulario__grade">
        <Campo
          id="lote-inicio"
          rotulo="De"
          tipo="date"
          valor={inicio}
          aoMudar={setInicio}
          erro={f.erros.inicio}
          obrigatorio
        />
        <Campo
          id="lote-fim"
          rotulo="Até"
          tipo="date"
          valor={fim}
          aoMudar={setFim}
          erro={f.erros.fim}
          obrigatorio
        />
      </div>
      <fieldset className="grupo-opcoes">
        <legend className="grupo-opcoes__legenda">Dias da semana</legend>
        <div className="acoes">
          {DIAS_SEMANA.map((d) => (
            <CaixaMarcacao
              key={d.valor}
              id={`lote-dia-${d.valor}`}
              rotulo={d.rotulo}
              marcado={semana.includes(d.valor)}
              aoMudar={(marcado) => alternarDia(d.valor, marcado)}
              invalido={Boolean(f.erros.diasSemana)}
              descritoPor={f.erros.diasSemana ? 'lote-semana-erro' : undefined}
            />
          ))}
        </div>
        {f.erros.diasSemana && (
          <span id="lote-semana-erro" className="campo__erro">
            {f.erros.diasSemana}
          </span>
        )}
      </fieldset>
      <div className="acoes">
        <BotaoEnviar enviando={f.enviando} texto="Incluir período" textoEnviando="Incluindo…" />
      </div>
    </form>
  );
}

/** Inclusão de uma data avulsa. */
function FormAvulsa({
  turmaId,
  aoIncluir,
}: {
  turmaId: string;
  aoIncluir: (r: ResultadoInclusao) => void;
}) {
  const f = useFormulario<'data'>(CAMPOS_AVULSA);
  const [data, setData] = useState('');

  async function aoEnviar(evento: FormEvent) {
    const ok = await f.enviar(evento, {
      validar: () => (dataValida(data) ? {} : { data: 'Informe a data.' }),
      apelidos: { datas: 'data' },
      acao: async () => {
        try {
          aoIncluir(await incluirDiasLetivos(turmaId, { datas: [data] }));
        } catch (erro) {
          throw detalharDatasFora(erro);
        }
      },
    });
    if (ok) setData('');
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="avulsa-titulo"
    >
      <h2 id="avulsa-titulo">Incluir um dia avulso</h2>
      <p className="texto-secundario">Por exemplo, um sábado letivo.</p>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <Campo
        id="avulsa-data"
        rotulo="Data"
        tipo="date"
        valor={data}
        aoMudar={setData}
        erro={f.erros.data}
        obrigatorio
      />
      <div className="acoes">
        <BotaoEnviar enviando={f.enviando} texto="Incluir dia" textoEnviando="Incluindo…" />
      </div>
    </form>
  );
}
