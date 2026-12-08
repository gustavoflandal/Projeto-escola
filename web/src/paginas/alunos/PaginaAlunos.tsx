import { useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import {
  alterarAluno,
  criarAluno,
  desativarAluno,
  listarAlunos,
  reativarAluno,
  renumerarAlunos,
} from '../../api/estrutura';
import { mensagemDoErro } from '../../api/erros';
import type { Aluno } from '../../api/tipos';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import { useTurmaDoContexto } from '../../componentes/contexto/useTurmaDoContexto';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { Tabela } from '../../componentes/dados/Tabela';
import { Paginacao } from '../../componentes/dados/Paginacao';
import {
  TAMANHO_PAGINA,
  fatiar,
  totalDePaginas,
  usePaginaNaUrl,
} from '../../componentes/dados/usePaginaNaUrl';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CaixaMarcacao, Campo, CampoTextoLongo } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario, type ErrosCampos } from '../../componentes/formulario/useFormulario';
import { dataValida, formatarData, hojeIso, lerInteiro } from '../../util/formato';
import { EstadoDados } from '../admin/EstadoDados';
import { StatusAcao } from '../admin/StatusAcao';
import { PainelResponsaveis } from './PainelResponsaveis';

type Edicao = { modo: 'novo' } | { modo: 'editar'; aluno: Aluno } | null;

const AJUDA_OBSERVACOES =
  'Somente registro pedagógico. Não anote dados de saúde, diagnósticos nem comportamento (LGPD).';

/** /alunos (H-106 a H-108, H-112): alunos e responsáveis da turma do contexto. */
export function PaginaAlunos() {
  const { turma, podeEditar, podeVerContatos, semTurmas } = useTurmaDoContexto();

  return (
    <main className="conteudo">
      <div className="pagina-cabecalho">
        <div className="pagina-cabecalho__texto">
          <h1 id="titulo-alunos" tabIndex={-1}>
            Alunos{turma ? ` — ${turma.nome}` : ''}
          </h1>
          {turma && (
            <p className="pagina-cabecalho__subtitulo">
              Cadastro dos alunos da turma e dos responsáveis de cada um.
            </p>
          )}
        </div>
      </div>
      {turma ? (
        <ListaAlunos
          key={turma.id}
          turmaId={turma.id}
          turmaNome={turma.nome}
          podeEditar={podeEditar}
          podeVerContatos={podeVerContatos}
        />
      ) : (
        <AvisoSemTurma semTurmas={semTurmas} />
      )}
    </main>
  );
}

function ListaAlunos({
  turmaId,
  turmaNome,
  podeEditar,
  podeVerContatos,
}: {
  turmaId: string;
  turmaNome: string;
  podeEditar: boolean;
  podeVerContatos: boolean;
}) {
  const [incluirInativos, setIncluirInativos] = useState(false);
  const recurso = useRecurso(`alunos:${turmaId}:${incluirInativos}`, () =>
    listarAlunos(turmaId, incluirInativos),
  );
  const [edicao, setEdicao] = useState<Edicao>(null);
  const [responsaveisDe, setResponsaveisDe] = useState<Aluno | null>(null);
  const [status, setStatus] = useState('');
  const [erroAcao, setErroAcao] = useState<string | null>(null);
  const refStatus = useRef<HTMLParagraphElement>(null);
  const refErro = useRef<HTMLParagraphElement>(null);
  const foco = useDevolverFoco('titulo-alunos');
  const alunos = recurso.dados ?? [];
  const ativos = alunos.filter((a) => a.ativo);
  // Paginação na tela acima de 25 alunos (ADR-0013); a lista chega inteira.
  const [paginaUrl, definirPagina] = usePaginaNaUrl('pagina');
  const totalPaginas = totalDePaginas(alunos.length);
  const pagina = Math.min(paginaUrl, totalPaginas);
  const visiveis = fatiar(alunos, pagina);
  const primeiro = (pagina - 1) * TAMANHO_PAGINA + 1;
  const ultimo = primeiro + visiveis.length - 1;

  function anunciar(texto: string) {
    flushSync(() => {
      setStatus(texto);
      setErroAcao(null);
    });
    refStatus.current?.focus();
  }

  function falhar(erro: unknown) {
    flushSync(() => setErroAcao(mensagemDoErro(erro)));
    refErro.current?.focus();
  }

  async function renumerar(): Promise<boolean> {
    try {
      const lista = await renumerarAlunos(turmaId);
      if (incluirInativos) recurso.recarregar();
      else recurso.substituir(lista);
      anunciar('Alunos renumerados em ordem alfabética.');
      return true;
    } catch (erro) {
      falhar(erro);
      return false;
    }
  }

  async function desativar(aluno: Aluno, dataSaida: string): Promise<boolean> {
    try {
      await desativarAluno(aluno.id, dataSaida);
      if (responsaveisDe?.id === aluno.id) setResponsaveisDe(null);
      recurso.recarregar();
      anunciar(`${aluno.nome} desativado(a) com saída em ${formatarData(dataSaida)}.`);
      return true;
    } catch (erro) {
      falhar(erro);
      return false;
    }
  }

  async function reativar(aluno: Aluno): Promise<void> {
    try {
      await reativarAluno(aluno.id);
      recurso.recarregar();
      anunciar(`${aluno.nome} reativado(a).`);
    } catch (erro) {
      falhar(erro);
    }
  }

  return (
    <>
      <section className="secao" aria-labelledby="titulo-lista-alunos">
        <div className="secao__cabecalho">
          <h2 id="titulo-lista-alunos" className="so-leitor">
            Lista de alunos
          </h2>
          {podeEditar && edicao === null && (
            <div className="acoes">
              <button
                type="button"
                className="botao botao--primario"
                id="aluno-incluir"
                onClick={(e) => {
                  foco.lembrar(e.currentTarget);
                  setEdicao({ modo: 'novo' });
                }}
              >
                Incluir aluno
              </button>
              {ativos.length > 1 && (
                <Confirmacao
                  rotulo="Renumerar em ordem alfabética"
                  pergunta={`Renumerar os ${ativos.length} alunos ativos de 1 a ${ativos.length}, em ordem alfabética? Os números mudam, mas o histórico de cada aluno é mantido.`}
                  textoConfirmar="Renumerar"
                  textoConfirmando="Renumerando…"
                  aoConfirmar={renumerar}
                />
              )}
            </div>
          )}
        </div>

        <StatusAcao ref={refStatus} texto={status} />
        {erroAcao && (
          <p ref={refErro} className="aviso aviso--erro" role="alert" tabIndex={-1}>
            {erroAcao}
          </p>
        )}

        {edicao && (
          <FormAluno
            key={edicao.modo === 'editar' ? edicao.aluno.id : 'novo'}
            turmaId={turmaId}
            aluno={edicao.modo === 'editar' ? edicao.aluno : null}
            aoCancelar={() => foco.fechar(() => setEdicao(null))}
            aoSalvar={(salvo, novo) => {
              recurso.recarregar();
              foco.fechar(() => {
                setEdicao(null);
                setErroAcao(null);
                setStatus(
                  novo
                    ? `${salvo.nome} incluído(a) com o número ${salvo.numero}.`
                    : `Dados de ${salvo.nome} salvos.`,
                );
              });
            }}
          />
        )}

        <CaixaMarcacao
          id="alunos-inativos"
          rotulo="Mostrar alunos que saíram da turma"
          marcado={incluirInativos}
          aoMudar={(marcado) => {
            setIncluirInativos(marcado);
            definirPagina(1, { substituir: true });
          }}
        />

        <EstadoDados
          carregando={recurso.carregando}
          aoTentarDeNovo={recurso.recarregar}
          erro={
            recurso.erro
              ? mensagemDoErro(recurso.erro, 'Turma não encontrada ou fora do seu alcance.')
              : null
          }
          vazio={alunos.length === 0}
          tituloVazio="Nenhum aluno nesta turma"
          textoVazio={
            incluirInativos
              ? 'Nenhum aluno cadastrado nesta turma.'
              : 'Nenhum aluno ativo nesta turma. Inclua o primeiro para começar a chamada.'
          }
          acaoVazio={
            podeEditar && edicao === null ? (
              <button
                type="button"
                className="botao botao--primario"
                onClick={(e) => {
                  foco.lembrar(e.currentTarget);
                  setEdicao({ modo: 'novo' });
                }}
              >
                Incluir aluno
              </button>
            ) : undefined
          }
        />
        {/* Início da lista: recebe o foco ao trocar de página. Fica fora da tabela para não
            ser cortado pela rolagem horizontal da região em telas estreitas. */}
        {totalPaginas > 1 && (
          <p id="alunos-inicio-lista" tabIndex={-1} className="texto-secundario texto-pequeno">
            Mostrando {primeiro} a {ultimo} de {alunos.length} alunos.
          </p>
        )}
        {alunos.length > 0 && (
          <Tabela
            className="tabela--zebra"
            legenda={
              totalPaginas > 1
                ? `Alunos da turma ${turmaNome}: ${primeiro} a ${ultimo} de ${alunos.length}`
                : `Alunos da turma ${turmaNome}`
            }
            legendaOculta
          >
            <thead>
              <tr>
                <th scope="col" className="numero">
                  Nº
                </th>
                <th scope="col">Nome</th>
                <th scope="col">Nascimento</th>
                <th scope="col">Situação</th>
                <th scope="col" className="admin-col-acoes">
                  Ações
                </th>
              </tr>
            </thead>
            <tbody>
              {visiveis.map((a) => (
                <tr
                  key={a.id}
                  className={
                    [
                      a.ativo ? '' : 'tabela__linha--inativa',
                      responsaveisDe?.id === a.id ? 'tabela__linha--selecionada' : '',
                    ]
                      .filter(Boolean)
                      .join(' ') || undefined
                  }
                >
                  <td className="numero">{a.ativo ? a.numero : '—'}</td>
                  <th scope="row">{a.nome}</th>
                  <td>{formatarData(a.dataNascimento)}</td>
                  <td>{a.ativo ? 'Ativo(a)' : `Saiu em ${formatarData(a.dataSaida)}`}</td>
                  <td className="tabela__acoes">
                    <div className="acoes acoes--fim">
                      <button
                        type="button"
                        id={`aluno-responsaveis-${a.id}`}
                        className="botao botao--secundario"
                        aria-pressed={responsaveisDe?.id === a.id}
                        onClick={(e) => {
                          foco.lembrar(e.currentTarget);
                          setResponsaveisDe((atual) => (atual?.id === a.id ? null : a));
                        }}
                      >
                        Responsáveis
                        {responsaveisDe?.id === a.id ? ' (aberto)' : ''}
                        <span className="so-leitor">: {a.nome}</span>
                      </button>
                      {podeEditar && (
                        <>
                          {a.ativo ? (
                            <>
                              <button
                                type="button"
                                className="botao botao--secundario"
                                id={`aluno-editar-${a.id}`}
                                aria-label={`Editar ${a.nome}`}
                                onClick={(e) => {
                                  foco.lembrar(e.currentTarget);
                                  setEdicao({ modo: 'editar', aluno: a });
                                }}
                              >
                                Editar
                              </button>
                              <DesativarAluno aluno={a} aoDesativar={desativar} />
                            </>
                          ) : (
                            <button
                              type="button"
                              className="botao botao--secundario"
                              aria-label={`Reativar ${a.nome}`}
                              onClick={() => void reativar(a)}
                            >
                              Reativar
                            </button>
                          )}
                        </>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </Tabela>
        )}
        <Paginacao
          rotulo="alunos"
          pagina={pagina}
          totalPaginas={totalPaginas}
          totalItens={alunos.length}
          nomeItens="alunos"
          aoMudar={definirPagina}
          idInicioLista="alunos-inicio-lista"
        />
      </section>

      {responsaveisDe && (
        <PainelResponsaveis
          key={responsaveisDe.id}
          aluno={responsaveisDe}
          podeEditar={podeEditar && responsaveisDe.ativo}
          podeVerContatos={podeVerContatos}
          aoFechar={() => foco.fechar(() => setResponsaveisDe(null))}
        />
      )}
    </>
  );
}

/** Desativação com data de saída (padrão: hoje). Libera o número e mantém o histórico. */
function DesativarAluno({
  aluno,
  aoDesativar,
}: {
  aluno: Aluno;
  aoDesativar: (aluno: Aluno, dataSaida: string) => Promise<boolean>;
}) {
  const [dataSaida, setDataSaida] = useState(hojeIso);
  const [erro, setErro] = useState<string | undefined>(undefined);
  const refData = useRef<HTMLInputElement>(null);

  async function confirmar(): Promise<boolean> {
    if (!dataValida(dataSaida)) {
      flushSync(() => setErro('Informe a data de saída.'));
      refData.current?.focus();
      return false;
    }
    setErro(undefined);
    return aoDesativar(aluno, dataSaida);
  }

  return (
    <Confirmacao
      rotulo="Desativar"
      rotuloAcessivel={`Desativar ${aluno.nome}`}
      pergunta={`Desativar ${aluno.nome}? O número ${aluno.numero} fica livre e o histórico é mantido.`}
      textoConfirmar="Desativar"
      textoConfirmando="Desativando…"
      variante="perigo"
      aoConfirmar={confirmar}
    >
      <Campo
        ref={refData}
        id={`saida-${aluno.id}`}
        rotulo="Data de saída"
        tipo="date"
        valor={dataSaida}
        aoMudar={setDataSaida}
        erro={erro}
        obrigatorio
      />
    </Confirmacao>
  );
}

type CampoAluno = 'nome' | 'dataNascimento' | 'numero' | 'observacoes';
const CAMPOS: Record<CampoAluno, string> = {
  nome: 'aluno-nome',
  dataNascimento: 'aluno-nascimento',
  numero: 'aluno-numero',
  observacoes: 'aluno-observacoes',
};

function FormAluno({
  turmaId,
  aluno,
  aoCancelar,
  aoSalvar,
}: {
  turmaId: string;
  aluno: Aluno | null;
  aoCancelar: () => void;
  aoSalvar: (a: Aluno, novo: boolean) => void;
}) {
  const f = useFormulario<CampoAluno>(CAMPOS);
  const [nome, setNome] = useState(aluno?.nome ?? '');
  const [nascimento, setNascimento] = useState(aluno?.dataNascimento ?? '');
  const [numero, setNumero] = useState(aluno ? String(aluno.numero) : '');
  const [observacoes, setObservacoes] = useState(aluno?.observacoes ?? '');

  function validar(): ErrosCampos<CampoAluno> {
    const erros: ErrosCampos<CampoAluno> = {};
    if (nome.trim() === '') erros.nome = 'Informe o nome do aluno.';
    else if (nome.trim().length > 120) erros.nome = 'Use até 120 caracteres.';
    if (!dataValida(nascimento)) erros.dataNascimento = 'Informe a data de nascimento.';
    else if (nascimento > hojeIso()) erros.dataNascimento = 'A data não pode estar no futuro.';
    const n = lerInteiro(numero);
    if (numero.trim() === '') {
      if (aluno) erros.numero = 'Informe o número.';
    } else if (n === null || n < 1 || n > 9999) {
      erros.numero = 'Use um número de 1 a 9999.';
    }
    return erros;
  }

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar,
      porCodigo: { ALUNO_NUMERO_DUPLICADO: 'numero' },
      acao: async () => {
        const n = lerInteiro(numero);
        if (aluno) {
          const salvo = await alterarAluno(aluno.id, {
            nome: nome.trim(),
            dataNascimento: nascimento,
            numero: n ?? aluno.numero,
            observacoes: observacoes.trim(),
          });
          aoSalvar(salvo, false);
        } else {
          const salvo = await criarAluno(turmaId, {
            nome: nome.trim(),
            dataNascimento: nascimento,
            ...(n === null ? {} : { numero: n }),
            ...(observacoes.trim() === '' ? {} : { observacoes: observacoes.trim() }),
          });
          aoSalvar(salvo, true);
        }
      },
    });
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="form-aluno-titulo"
    >
      <h3 id="form-aluno-titulo">{aluno ? `Editar ${aluno.nome}` : 'Incluir aluno'}</h3>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="formulario__grade">
        <Campo
          id="aluno-nome"
          rotulo="Nome completo"
          tipo="text"
          valor={nome}
          aoMudar={setNome}
          erro={f.erros.nome}
          maxLength={120}
          obrigatorio
          focoInicial
          className="formulario__largo"
        />
        <Campo
          id="aluno-nascimento"
          rotulo="Data de nascimento"
          tipo="date"
          valor={nascimento}
          aoMudar={setNascimento}
          erro={f.erros.dataNascimento}
          obrigatorio
        />
        <Campo
          id="aluno-numero"
          rotulo="Número na chamada"
          tipo="text"
          modoEntrada="numeric"
          valor={numero}
          aoMudar={setNumero}
          erro={f.erros.numero}
          ajuda={aluno ? undefined : 'Deixe em branco para usar o próximo número livre.'}
          obrigatorio={Boolean(aluno)}
        />
        <CampoTextoLongo
          id="aluno-observacoes"
          rotulo="Observações"
          valor={observacoes}
          aoMudar={setObservacoes}
          erro={f.erros.observacoes}
          ajuda={AJUDA_OBSERVACOES}
          className="formulario__largo"
        />
      </div>
      <div className="formulario__rodape acoes--fim">
        <BotaoEnviar
          enviando={f.enviando}
          texto={aluno ? 'Salvar' : 'Incluir aluno'}
          textoEnviando="Salvando…"
        />
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}
