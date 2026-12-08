import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import {
  alterarTurma,
  criarTurma,
  listarAnosLetivos,
  listarDisciplinas,
  listarProfessoresAtivos,
  listarTurmas,
  obterTurma,
  salvarVinculos,
} from '../../api/estrutura';
import { mensagemDoErro } from '../../api/erros';
import type {
  AnoLetivo,
  NivelEnsino,
  Organizacao,
  SerieTurma,
  Turma,
  Turno,
  UsuarioAdmin,
} from '../../api/tipos';
import { Tabela } from '../../componentes/dados/Tabela';
import { Paginacao } from '../../componentes/dados/Paginacao';
import {
  TAMANHO_PAGINA,
  totalDePaginas,
  usePaginaNaUrl,
} from '../../componentes/dados/usePaginaNaUrl';
import { GrupoOpcoes } from '../../componentes/formulario/GrupoOpcoes';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CaixaMarcacao, Campo, CampoSelecao } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario, type ErrosCampos } from '../../componentes/formulario/useFormulario';
import { useSessao } from '../../sessao/useSessao';
import { comparadorNomes } from '../../util/formato';
import { ROTULO_ORGANIZACAO, ROTULO_TURNO } from '../../util/rotulos';
import { OPCOES_ORGANIZACAO } from './criterios';
import { EstadoDados } from './EstadoDados';
import { T_LINK_MODALIDADE } from '../modalidade/textos';
import { StatusAcao } from './StatusAcao';
import { TEXTOS_SERIE } from './textosM8';

const OPCOES_NIVEL = (['fundamental', 'medio'] as const).map((n) => ({
  valor: n,
  rotulo: TEXTOS_SERIE[n],
}));
const OPCOES_ANO_SERIE = Array.from({ length: 9 }, (_, i) => ({
  valor: String(i + 1),
  rotulo: `${i + 1}º`,
}));

const OPCOES_TURNO = (Object.keys(ROTULO_TURNO) as Turno[]).map((t) => ({
  valor: t,
  rotulo: ROTULO_TURNO[t],
}));

type Edicao =
  { modo: 'nova' } | { modo: 'editar'; turma: Turma } | { modo: 'vinculos'; turma: Turma } | null;

/** Aba Turmas (H-105, H-111, ADR-0014): turmas do ano letivo, organização e vínculos. */
export function AbaTurmas({ somenteLeitura }: { somenteLeitura: boolean }) {
  const { recarregar: recarregarSessao } = useSessao();
  const anos = useRecurso('anos-letivos', listarAnosLetivos);
  const [anoEscolhido, setAnoEscolhido] = useState<string | null>(null);
  const anoId = anoEscolhido ?? anos.dados?.[0]?.id ?? null;
  const [pagina, definirPagina] = usePaginaNaUrl('paginaTurmas');
  const turmas = useRecurso(
    anoId === null ? null : `turmas:${anoId}:${pagina}`,
    () => listarTurmas({ anoLetivoId: anoId ?? undefined, pagina, tamanhoPagina: TAMANHO_PAGINA }),
    { manterAnterior: true },
  );
  // Todos os professores ativos (paginando pela API): só a administração precisa,
  // para o regente e para o professor de cada vínculo.
  const professores = useRecurso(somenteLeitura ? null : 'professores', listarProfessoresAtivos);
  const [edicao, setEdicao] = useState<Edicao>(null);
  const [status, setStatus] = useState('');
  const foco = useDevolverFoco('titulo-turmas');
  const lista = turmas.dados?.itens ?? [];
  const totalTurmas = turmas.dados?.total ?? 0;
  const totalPaginas = totalDePaginas(totalTurmas, turmas.dados?.tamanhoPagina || TAMANHO_PAGINA);

  function aoMudarEstrutura(texto: string) {
    turmas.recarregar();
    // As turmas do seletor de contexto vêm de GET /eu.
    void recarregarSessao();
    foco.fechar(() => {
      setEdicao(null);
      setStatus(texto);
    });
  }

  function fechar() {
    foco.fechar(() => setEdicao(null));
  }

  return (
    <section className="secao" aria-labelledby="titulo-turmas">
      <div className="secao__cabecalho">
        <h2 id="titulo-turmas" tabIndex={-1}>
          Turmas
        </h2>
        {!somenteLeitura && edicao === null && (anos.dados?.length ?? 0) > 0 && (
          <button
            type="button"
            className="botao botao--primario"
            id="turma-nova"
            onClick={(e) => {
              foco.lembrar(e.currentTarget);
              setEdicao({ modo: 'nova' });
            }}
          >
            Nova turma
          </button>
        )}
      </div>
      <StatusAcao texto={status} />

      <EstadoDados
        carregando={anos.carregando}
        erro={anos.erro ? mensagemDoErro(anos.erro) : null}
        aoTentarDeNovo={anos.recarregar}
        vazio={(anos.dados?.length ?? 0) === 0}
        tituloVazio="Falta o ano letivo"
        textoVazio="Cadastre um ano letivo antes de criar turmas."
        acaoVazio={
          <Link className="botao botao--secundario" to="?aba=anos-letivos">
            Ir para Anos letivos
          </Link>
        }
      />

      {anos.dados && anos.dados.length > 0 && (
        <div className="formulario__grade">
          <CampoSelecao
            id="turmas-ano"
            rotulo="Ano letivo"
            valor={anoId ?? ''}
            aoMudar={(v) => {
              setAnoEscolhido(v);
              definirPagina(1, { substituir: true });
            }}
            opcoes={anos.dados.map((a) => ({ valor: a.id, rotulo: String(a.ano) }))}
          />
        </div>
      )}

      {edicao?.modo === 'nova' || edicao?.modo === 'editar' ? (
        <FormTurma
          key={edicao.modo === 'editar' ? edicao.turma.id : 'nova'}
          turma={edicao.modo === 'editar' ? edicao.turma : null}
          anos={anos.dados ?? []}
          anoPadrao={anoId ?? ''}
          professores={professores.dados ?? []}
          aoCancelar={fechar}
          aoSalvar={(t) => aoMudarEstrutura(`Turma ${t.nome} salva.`)}
        />
      ) : null}

      {edicao?.modo === 'vinculos' && (
        <EditorVinculos
          key={edicao.turma.id}
          turmaId={edicao.turma.id}
          turmaNome={edicao.turma.nome}
          somenteLeitura={somenteLeitura}
          professores={professores.dados ?? []}
          aoFechar={fechar}
          aoSalvar={(t) => aoMudarEstrutura(`Disciplinas da turma ${t.nome} salvas.`)}
        />
      )}

      {anoId !== null && (
        <EstadoDados
          carregando={turmas.carregando}
          erro={turmas.erro ? mensagemDoErro(turmas.erro) : null}
          aoTentarDeNovo={turmas.recarregar}
          vazio={lista.length === 0}
          tituloVazio="Nenhuma turma neste ano"
          textoVazio="Nenhuma turma neste ano letivo."
        />
      )}
      {lista.length > 0 && (
        <Tabela legenda="Turmas do ano letivo" legendaOculta className="tabela--zebra">
          <thead>
            <tr>
              <th scope="col">Turma</th>
              <th scope="col">Turno</th>
              <th scope="col">Organização</th>
              <th scope="col">{TEXTOS_SERIE.coluna}</th>
              <th scope="col">Regente</th>
              <th scope="col">Disciplinas</th>
              <th scope="col">Situação</th>
              <th scope="col" className="admin-col-acoes">
                Ações
              </th>
            </tr>
          </thead>
          <tbody>
            {lista.map((t) => {
              const aDefinir = t.disciplinas.filter((d) => d.professor === null).length;
              return (
                <tr key={t.id} className={t.ativa ? undefined : 'tabela__linha--inativa'}>
                  <th scope="row">{t.nome}</th>
                  <td>{ROTULO_TURNO[t.turno] ?? t.turno}</td>
                  <td>{ROTULO_ORGANIZACAO[t.organizacao] ?? t.organizacao}</td>
                  <td>
                    {t.serie ? (
                      TEXTOS_SERIE.descrever(t.serie.nivel, t.serie.ano)
                    ) : (
                      <span className="texto-secundario">{TEXTOS_SERIE.semSerie}</span>
                    )}
                  </td>
                  <td>
                    {t.regente ? (
                      t.regente.nome
                    ) : (
                      <>
                        <span aria-hidden="true">—</span>
                        <span className="so-leitor">Sem regente</span>
                      </>
                    )}
                  </td>
                  <td>
                    {t.disciplinas.length}
                    {aDefinir > 0 && (
                      <span className="texto-secundario">
                        {' '}
                        ({aDefinir} com professor a definir)
                      </span>
                    )}
                  </td>
                  <td>{t.ativa ? 'Ativa' : 'Inativa'}</td>
                  <td className="tabela__acoes">
                    <div className="acoes acoes--fim">
                      {!somenteLeitura && (
                        <button
                          type="button"
                          className="botao botao--secundario"
                          id={`turma-editar-${t.id}`}
                          aria-label={`Editar turma ${t.nome}`}
                          onClick={(e) => {
                            foco.lembrar(e.currentTarget);
                            setEdicao({ modo: 'editar', turma: t });
                          }}
                        >
                          Editar
                        </button>
                      )}
                      <button
                        type="button"
                        className="botao botao--secundario"
                        aria-label={`${somenteLeitura ? 'Ver' : 'Editar'} disciplinas da turma ${t.nome}`}
                        id={`turma-vinculos-${t.id}`}
                        onClick={(e) => {
                          foco.lembrar(e.currentTarget);
                          setEdicao({ modo: 'vinculos', turma: t });
                        }}
                      >
                        {somenteLeitura ? 'Ver disciplinas' : 'Disciplinas'}
                      </button>
                      {t.ativa && t.disciplinas[0] && (
                        <Link
                          className="botao botao--secundario"
                          aria-label={T_LINK_MODALIDADE.aria(t.nome)}
                          to={`/turmas/${t.id}/modalidade?turma=${t.id}&disciplina=${t.disciplinas[0].disciplinaId}`}
                        >
                          {T_LINK_MODALIDADE.rotulo}
                        </Link>
                      )}
                    </div>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </Tabela>
      )}
      <Paginacao
        rotulo="turmas"
        pagina={Math.min(pagina, totalPaginas)}
        totalPaginas={totalPaginas}
        totalItens={totalTurmas}
        nomeItens={totalTurmas === 1 ? 'turma' : 'turmas'}
        aoMudar={definirPagina}
        idInicioLista="titulo-turmas"
      />
    </section>
  );
}

type CampoTurma =
  'anoLetivoId' | 'nome' | 'turno' | 'serieNivel' | 'serieAno' | 'organizacao' | 'regenteId';
const CAMPOS_TURMA: Record<CampoTurma, string> = {
  anoLetivoId: 'turma-ano',
  nome: 'turma-nome',
  turno: 'turma-turno',
  serieNivel: 'turma-serie-nivel',
  serieAno: 'turma-serie-ano',
  organizacao: 'turma-organizacao-unidocente',
  regenteId: 'turma-regente',
};
// Chaves de `campos` do servidor (400 `serie.nivel`, `serie.ano`) e códigos 422 da série (M8, 5.3).
const APELIDOS_TURMA: Partial<Record<string, CampoTurma>> = {
  serie: 'serieNivel',
  'serie.nivel': 'serieNivel',
  'serie.ano': 'serieAno',
};
const CODIGOS_TURMA: Partial<Record<string, CampoTurma>> = {
  TURMA_DUPLICADA: 'nome',
  REGENTE_INVALIDO: 'regenteId',
  SERIE_OBRIGATORIA: 'serieNivel',
  SERIE_TRAVADA: 'serieNivel',
};
const CAMPOS_VINCULOS = { vinculos: 'vinculos-erro' } as const;

function opcoesProfessores(
  professores: readonly UsuarioAdmin[],
  atual?: { id: string; nome: string } | null,
) {
  const opcoes = [...professores]
    .sort((a, b) => comparadorNomes(a.nome, b.nome))
    .map((p) => ({ valor: p.id, rotulo: p.nome }));
  // Mantém o professor atual na lista, mesmo que já não esteja ativo.
  if (atual && !opcoes.some((o) => o.valor === atual.id)) {
    opcoes.unshift({ valor: atual.id, rotulo: `${atual.nome} (inativo)` });
  }
  return opcoes;
}

function FormTurma({
  turma,
  anos,
  anoPadrao,
  professores,
  aoCancelar,
  aoSalvar,
}: {
  turma: Turma | null;
  anos: readonly AnoLetivo[];
  anoPadrao: string;
  professores: readonly UsuarioAdmin[];
  aoCancelar: () => void;
  aoSalvar: (t: Turma) => void;
}) {
  const f = useFormulario<CampoTurma>(CAMPOS_TURMA);
  const [anoLetivoId, setAnoLetivoId] = useState(turma?.anoLetivo.id ?? anoPadrao);
  const [nome, setNome] = useState(turma?.nome ?? '');
  const [turno, setTurno] = useState<Turno | ''>(turma?.turno ?? '');
  const [organizacao, setOrganizacao] = useState<Organizacao>(turma?.organizacao ?? 'unidocente');
  const [serieNivel, setSerieNivel] = useState<NivelEnsino | ''>(turma?.serie?.nivel ?? '');
  const [serieAno, setSerieAno] = useState(turma?.serie ? String(turma.serie.ano) : '');
  const [regenteId, setRegenteId] = useState(turma?.regente?.id ?? '');
  const comRegente = organizacao === 'unidocente';
  const [ativa, setAtiva] = useState(turma?.ativa ?? true);

  function validar(): ErrosCampos<CampoTurma> {
    const erros: ErrosCampos<CampoTurma> = {};
    if (!turma && anoLetivoId === '') erros.anoLetivoId = 'Escolha o ano letivo.';
    if (nome.trim() === '') erros.nome = 'Informe o nome da turma, por exemplo 4ºB.';
    else if (nome.trim().length > 40) erros.nome = 'Use até 40 caracteres.';
    if (turno === '') erros.turno = 'Escolha o turno.';
    if (serieNivel !== '' && serieAno === '') erros.serieAno = TEXTOS_SERIE.anoObrigatorio;
    if (serieNivel === '' && serieAno !== '') erros.serieNivel = TEXTOS_SERIE.nivelObrigatorio;
    // O regente só existe (e só é obrigatório) nas turmas com regente (ADR-0014).
    if (comRegente && regenteId === '') erros.regenteId = 'Escolha o professor regente.';
    return erros;
  }

  /** Série a enviar: `undefined` = não mexe (omitida); `null` = limpa; objeto = define. */
  function serieDoEnvio(): SerieTurma | null | undefined {
    const nova: SerieTurma | null =
      serieNivel === '' ? null : { nivel: serieNivel, ano: Number(serieAno) };
    const antiga = turma?.serie ?? null;
    if (nova?.nivel === antiga?.nivel && nova?.ano === antiga?.ano) return undefined;
    return nova;
  }

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar,
      porCodigo: CODIGOS_TURMA,
      apelidos: APELIDOS_TURMA,
      acao: async () => {
        const serie = serieDoEnvio();
        const comSerie = serie === undefined ? {} : { serie };
        // Por disciplina: regenteId é omitido (o servidor remove o regente ao mudar a organização).
        const regente = comRegente ? { regenteId } : {};
        const salva = turma
          ? await alterarTurma(turma.id, {
              nome: nome.trim(),
              turno: turno as Turno,
              organizacao,
              ...regente,
              ...comSerie,
              ativa,
            })
          : await criarTurma({
              anoLetivoId,
              nome: nome.trim(),
              turno: turno as Turno,
              organizacao,
              ...regente,
              ...comSerie,
            });
        aoSalvar(salva);
      },
    });
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="form-turma-titulo"
    >
      <h3 id="form-turma-titulo">{turma ? `Editar turma ${turma.nome}` : 'Nova turma'}</h3>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="formulario__grade">
        {!turma && (
          <CampoSelecao
            id="turma-ano"
            rotulo="Ano letivo"
            valor={anoLetivoId}
            aoMudar={setAnoLetivoId}
            opcoes={anos.map((a) => ({ valor: a.id, rotulo: String(a.ano) }))}
            opcaoVazia="Selecione"
            erro={f.erros.anoLetivoId}
            obrigatorio
          />
        )}
        <Campo
          id="turma-nome"
          rotulo="Nome da turma"
          tipo="text"
          valor={nome}
          aoMudar={setNome}
          erro={f.erros.nome}
          maxLength={40}
          obrigatorio
          focoInicial
        />
        <CampoSelecao
          id="turma-turno"
          rotulo="Turno"
          valor={turno}
          aoMudar={(v) => setTurno(v as Turno | '')}
          opcoes={OPCOES_TURNO}
          opcaoVazia="Selecione"
          erro={f.erros.turno}
          obrigatorio
        />
      </div>
      <fieldset className="grupo-opcoes">
        <legend className="grupo-opcoes__legenda">{TEXTOS_SERIE.coluna}</legend>
        <p className="campo__ajuda">{TEXTOS_SERIE.ajudaSerie}</p>
        <div className="formulario__grade">
          <CampoSelecao
            id="turma-serie-nivel"
            rotulo={TEXTOS_SERIE.nivel}
            valor={serieNivel}
            aoMudar={(v) => setSerieNivel(v as NivelEnsino | '')}
            opcoes={OPCOES_NIVEL}
            opcaoVazia={TEXTOS_SERIE.semSerie}
            erro={f.erros.serieNivel}
          />
          <CampoSelecao
            id="turma-serie-ano"
            rotulo={TEXTOS_SERIE.ano}
            valor={serieAno}
            aoMudar={setSerieAno}
            opcoes={OPCOES_ANO_SERIE}
            opcaoVazia={TEXTOS_SERIE.selecione}
            erro={f.erros.serieAno}
          />
        </div>
      </fieldset>
      <GrupoOpcoes
        id="turma-organizacao"
        legenda="Organização da turma"
        nome="turma-organizacao"
        valor={organizacao}
        opcoes={OPCOES_ORGANIZACAO}
        aoMudar={setOrganizacao}
        erro={f.erros.organizacao}
      />
      <div className="formulario__grade">
        {comRegente && (
          <CampoSelecao
            id="turma-regente"
            rotulo="Professor(a) regente"
            valor={regenteId}
            aoMudar={setRegenteId}
            opcoes={opcoesProfessores(professores, turma?.regente)}
            opcaoVazia="Selecione"
            erro={f.erros.regenteId}
            ajuda="Somente professores com conta ativa."
            obrigatorio
          />
        )}
        {turma && (
          <CaixaMarcacao
            id="turma-ativa"
            rotulo="Turma ativa"
            marcado={ativa}
            aoMudar={setAtiva}
            ajuda="Uma turma inativa sai das listas; o histórico é mantido."
          />
        )}
      </div>
      <div className="formulario__rodape acoes--fim">
        <BotaoEnviar
          enviando={f.enviando}
          texto={turma ? 'Salvar' : 'Criar turma'}
          textoEnviando="Salvando…"
        />
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}

interface LinhaVinculo {
  disciplinaId: string;
  nome: string;
  oferecida: boolean;
  professorId: string;
}

/** Editor de vínculos turma × disciplina (H-111): disciplina oferecida e professor ou "a definir". */
function EditorVinculos({
  turmaId,
  turmaNome,
  somenteLeitura,
  professores,
  aoFechar,
  aoSalvar,
}: {
  turmaId: string;
  turmaNome: string;
  somenteLeitura: boolean;
  professores: readonly UsuarioAdmin[];
  aoFechar: () => void;
  aoSalvar: (t: Turma) => void;
}) {
  const dados = useRecurso(`vinculos:${turmaId}`, async () => {
    const [turma, disciplinas] = await Promise.all([
      obterTurma(turmaId),
      somenteLeitura ? Promise.resolve([]) : listarDisciplinas(),
    ]);
    return { turma, disciplinas };
  });
  const refTitulo = useRef<HTMLHeadingElement>(null);

  // O editor abre acima da tabela: o foco vai para o título, que o anuncia (WCAG 2.4.3).
  useEffect(() => {
    refTitulo.current?.focus();
  }, []);

  return (
    <section className="cartao" aria-labelledby="vinculos-titulo">
      <h3 id="vinculos-titulo" ref={refTitulo} tabIndex={-1}>
        Disciplinas da turma {turmaNome}
      </h3>
      <EstadoDados
        carregando={dados.carregando}
        erro={dados.erro ? mensagemDoErro(dados.erro, 'Turma não encontrada.') : null}
        aoTentarDeNovo={dados.recarregar}
        vazio={!dados.dados}
        textoVazio=""
      />
      {dados.dados &&
        (somenteLeitura ? (
          <LeituraVinculos turma={dados.dados.turma} />
        ) : (
          <FormVinculos
            turma={dados.dados.turma}
            linhasIniciais={montarLinhas(dados.dados.turma, dados.dados.disciplinas)}
            professores={professores}
            aoCancelar={aoFechar}
            aoSalvar={aoSalvar}
          />
        ))}
      {somenteLeitura && (
        <div className="acoes acoes--fim">
          <button type="button" className="botao botao--secundario" onClick={aoFechar}>
            Fechar
          </button>
        </div>
      )}
    </section>
  );
}

function montarLinhas(
  turma: Turma,
  disciplinas: readonly { id: string; nome: string; ordem: number }[],
): LinhaVinculo[] {
  const linhas = [...disciplinas]
    .sort((a, b) => a.ordem - b.ordem)
    .map((d) => {
      const vinculo = turma.disciplinas.find((v) => v.disciplinaId === d.id);
      return {
        disciplinaId: d.id,
        nome: d.nome,
        oferecida: Boolean(vinculo),
        professorId: vinculo?.professor?.id ?? '',
      };
    });
  // Vínculos com disciplina que saiu do catálogo ativo continuam visíveis.
  for (const v of turma.disciplinas) {
    if (!linhas.some((l) => l.disciplinaId === v.disciplinaId)) {
      linhas.push({
        disciplinaId: v.disciplinaId,
        nome: v.nome,
        oferecida: true,
        professorId: v.professor?.id ?? '',
      });
    }
  }
  return linhas;
}

function LeituraVinculos({ turma }: { turma: Turma }) {
  if (turma.disciplinas.length === 0) {
    return <p className="texto-secundario">Nenhuma disciplina vinculada a esta turma.</p>;
  }
  return (
    <Tabela legenda={`Disciplinas e professores da turma ${turma.nome}`} legendaOculta>
      <thead>
        <tr>
          <th scope="col">Disciplina</th>
          <th scope="col">Professor(a)</th>
        </tr>
      </thead>
      <tbody>
        {[...turma.disciplinas]
          .sort((a, b) => a.ordem - b.ordem)
          .map((v) => (
            <tr key={v.vinculoId}>
              <th scope="row">{v.nome}</th>
              <td>{v.professor?.nome ?? 'A definir'}</td>
            </tr>
          ))}
      </tbody>
    </Tabela>
  );
}

function FormVinculos({
  turma,
  linhasIniciais,
  professores,
  aoCancelar,
  aoSalvar,
}: {
  turma: Turma;
  linhasIniciais: LinhaVinculo[];
  professores: readonly UsuarioAdmin[];
  aoCancelar: () => void;
  aoSalvar: (t: Turma) => void;
}) {
  const f = useFormulario<'vinculos'>(CAMPOS_VINCULOS);
  const [linhas, setLinhas] = useState(linhasIniciais);

  function mudar(indice: number, parcial: Partial<LinhaVinculo>) {
    setLinhas((atuais) => atuais.map((l, i) => (i === indice ? { ...l, ...parcial } : l)));
  }

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      porCodigo: { PROFESSOR_INVALIDO: 'vinculos' },
      acao: async () => {
        const salva = await salvarVinculos(
          turma.id,
          linhas
            .filter((l) => l.oferecida)
            .map((l) => ({ disciplinaId: l.disciplinaId, professorId: l.professorId || null })),
        );
        aoSalvar(salva);
      },
    });
  }

  return (
    <form className="formulario" onSubmit={(e) => void aoEnviar(e)} noValidate>
      <p className="admin-apoio">
        Marque as disciplinas oferecidas e escolha quem leciona cada uma. Disciplinas desmarcadas
        ficam inativas na turma; o histórico é mantido.
      </p>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      {f.erros.vinculos && (
        <p id={CAMPOS_VINCULOS.vinculos} className="aviso aviso--erro" role="alert" tabIndex={-1}>
          {f.erros.vinculos}
        </p>
      )}
      <Tabela legenda={`Disciplinas e professores da turma ${turma.nome}`} legendaOculta>
        <thead>
          <tr>
            <th scope="col">Disciplina</th>
            <th scope="col">Oferecida</th>
            <th scope="col">Professor(a)</th>
          </tr>
        </thead>
        <tbody>
          {linhas.map((l, i) => (
            <tr key={l.disciplinaId}>
              <th scope="row">{l.nome}</th>
              <td>
                <CaixaMarcacao
                  id={`vinculo-${l.disciplinaId}-oferecida`}
                  rotulo={<span className="so-leitor">Oferecer {l.nome} nesta turma</span>}
                  marcado={l.oferecida}
                  aoMudar={(marcado) => mudar(i, { oferecida: marcado })}
                />
              </td>
              <td>
                {l.oferecida ? (
                  <CampoSelecao
                    id={`vinculo-${l.disciplinaId}-professor`}
                    rotulo={`Professor(a) de ${l.nome}`}
                    className="campo--rotulo-oculto"
                    valor={l.professorId}
                    aoMudar={(v) => mudar(i, { professorId: v })}
                    opcoes={opcoesProfessores(
                      professores,
                      turma.disciplinas.find((v) => v.disciplinaId === l.disciplinaId)?.professor,
                    )}
                    opcaoVazia="A definir"
                  />
                ) : (
                  <span className="texto-secundario">Não oferecida</span>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </Tabela>
      <div className="formulario__rodape acoes--fim">
        <BotaoEnviar enviando={f.enviando} texto="Salvar disciplinas" textoEnviando="Salvando…" />
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}
