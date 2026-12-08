import { useId, useMemo, useState, type FormEvent } from 'react';
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom';
import {
  ACOES_REGISTRO,
  exportarRegistros,
  listarRegistros,
  obterConfiguracaoAuditoria,
  type FiltrosAuditoria,
  type RegistroAuditoria,
} from '../../api/auditoria';
import { ErroApi } from '../../api/cliente';
import type { Turma } from '../../api/tipos';
import { mensagemDoErro } from '../../api/erros';
import { listarAlunos, listarTurmas, listarUsuarios } from '../../api/estrutura';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { Paginacao } from '../../componentes/dados/Paginacao';
import { Tabela } from '../../componentes/dados/Tabela';
import { totalDePaginas, usePaginaNaUrl } from '../../componentes/dados/usePaginaNaUrl';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { Campo, CampoSelecao } from '../../componentes/formulario/Campo';
import { AvisoErro } from '../../componentes/formulario/Partes';
import { ROTULO_ACAO, TEXTOS_AUDITORIA as T, rotuloEntidade } from '../../auditoria/textos';
import '../../auditoria/Auditoria.css';
import { formatarMomento } from '../../util/formato';

const TAMANHO = 25;
const CHAVES_FILTRO = [
  'de',
  'ate',
  'usuario',
  'tela',
  'acao',
  'objeto',
  'aluno',
  'dispositivo',
] as const;
type ChaveFiltro = (typeof CHAVES_FILTRO)[number];
type Filtros = Record<ChaveFiltro, string>;

const PADRAO_OBJETO = /^[a-z_]{1,60}$/;

function filtrosDaUrl(params: URLSearchParams): Filtros {
  const f = {} as Filtros;
  for (const chave of CHAVES_FILTRO) f[chave] = params.get(chave) ?? '';
  return f;
}

function paraApi(f: Filtros, pagina: number): FiltrosAuditoria {
  const api: FiltrosAuditoria = { pagina, tamanhoPagina: TAMANHO };
  if (f.de) api.de = f.de;
  if (f.ate) api.ate = f.ate;
  if (f.usuario) api.usuarioId = f.usuario;
  if (f.tela) api.tela = f.tela;
  if (f.acao) api.acao = f.acao;
  if (f.objeto) api.entidade = f.objeto;
  if (f.aluno) api.alunoId = f.aluno;
  if (f.dispositivo) api.dispositivo = f.dispositivo;
  return api;
}

/** Auditoria › Registros: filtros na URL, lista paginada e exportação (contrato M7b, 9.2). */
export function ConsultaAuditoria() {
  const [params, setParams] = useSearchParams();
  const local = useLocation();
  const navegar = useNavigate();
  const [pagina, definirPagina] = usePaginaNaUrl('pagina');
  const aplicados = useMemo(() => filtrosDaUrl(params), [params]);
  const [rascunho, setRascunho] = useState<Filtros>(aplicados);
  const [turmaDoAluno, setTurmaDoAluno] = useState('');
  const [erroObjeto, setErroObjeto] = useState('');
  const [erroExportar, setErroExportar] = useState('');
  const [exportada, setExportada] = useState(false);
  const idLista = useId();
  const idDe = useId();

  const chave = `auditoria:${params.toString()}`;
  const registros = useRecurso(chave, () => listarRegistros(paraApi(aplicados, pagina)), {
    manterAnterior: true,
  });
  const telas = useRecurso('auditoria:telas', obterConfiguracaoAuditoria);
  const usuarios = useRecurso('auditoria:usuarios', () =>
    listarUsuarios({ tamanhoPagina: 100, incluirInativos: true }),
  );
  // Administração e coordenação veem a escola toda: as turmas vêm da API, não de /eu.
  const turmasEscola = useRecurso('auditoria:turmas', async () => {
    const todas: Turma[] = [];
    for (let pagina = 1; ; pagina += 1) {
      const lote = await listarTurmas({ pagina, tamanhoPagina: 100 });
      todas.push(...lote.itens);
      if (lote.itens.length === 0 || todas.length >= lote.total) return todas;
    }
  });
  const turmas = turmasEscola.dados ?? [];
  const alunos = useRecurso(turmaDoAluno ? `auditoria:alunos:${turmaDoAluno}` : null, () =>
    listarAlunos(turmaDoAluno, true),
  );

  const opcoesTela = useMemo(() => {
    const lista =
      telas.dados?.grupos.flatMap((g) =>
        g.telas.map((t) => ({ valor: t.codigo, rotulo: `${g.rotulo} › ${t.rotulo}` })),
      ) ?? [];
    return [
      ...lista,
      { valor: 'sistema', rotulo: T.telaSistema },
      { valor: 'legado', rotulo: T.telaLegado },
    ];
  }, [telas.dados]);

  function atualizar(chaveF: ChaveFiltro, valor: string) {
    setRascunho((r) => ({ ...r, [chaveF]: valor }));
  }

  function aplicar(novos: Filtros) {
    setParams(
      (atuais) => {
        const proximos = new URLSearchParams(atuais);
        for (const k of CHAVES_FILTRO) {
          const v = novos[k].trim();
          if (v) proximos.set(k, v);
          else proximos.delete(k);
        }
        proximos.delete('pagina');
        return proximos;
      },
      { replace: false },
    );
  }

  function filtrar(evento: FormEvent) {
    evento.preventDefault();
    if (rascunho.objeto.trim() && !PADRAO_OBJETO.test(rascunho.objeto.trim())) {
      setErroObjeto(T.filtroObjetoInvalido);
      return;
    }
    setErroObjeto('');
    aplicar(rascunho);
  }

  function limpar() {
    const vazio = {} as Filtros;
    for (const k of CHAVES_FILTRO) vazio[k] = '';
    setRascunho(vazio);
    setTurmaDoAluno('');
    setErroObjeto('');
    aplicar(vazio);
  }

  function filtrarPorDispositivo(dispositivo: string) {
    const novos = { ...rascunho, dispositivo };
    setRascunho(novos);
    aplicar(novos);
  }

  async function exportar(): Promise<boolean> {
    setErroExportar('');
    setExportada(false);
    try {
      const arquivo = await exportarRegistros(paraApi(aplicados, 1));
      const url = URL.createObjectURL(arquivo.blob);
      const ancora = document.createElement('a');
      ancora.href = url;
      ancora.download = arquivo.nome;
      document.body.append(ancora);
      ancora.click();
      ancora.remove();
      URL.revokeObjectURL(url);
      setExportada(true);
    } catch (causa) {
      setErroExportar(mensagemDoErro(causa));
    }
    return true;
  }

  const erroDeIntervalo =
    registros.erro instanceof ErroApi && registros.erro.codigo === 'INTERVALO_INVALIDO'
      ? registros.erro.mensagem
      : undefined;
  const erroGeral = registros.erro && !erroDeIntervalo ? mensagemDoErro(registros.erro) : null;
  const dados = registros.dados;
  const temFiltro = CHAVES_FILTRO.some((k) => aplicados[k] !== '');

  return (
    <section className="secao" aria-labelledby="titulo-registros">
      <h2 id="titulo-registros">{T.abaRegistros}</h2>
      <p className="aviso aviso--info">{T.avisoDispositivo}</p>

      <form
        className="formulario cartao"
        onSubmit={filtrar}
        noValidate
        aria-label="Filtros dos registros"
      >
        <div className="auditoria-filtros">
          <Campo
            id={idDe}
            rotulo={T.filtroDe}
            tipo="date"
            valor={rascunho.de}
            aoMudar={(v) => atualizar('de', v)}
            ajuda={T.filtroPeriodoAjuda}
          />
          <Campo
            id={`${idDe}-ate`}
            rotulo={T.filtroAte}
            tipo="date"
            valor={rascunho.ate}
            aoMudar={(v) => atualizar('ate', v)}
            erro={erroDeIntervalo}
          />
          <CampoSelecao
            id={`${idDe}-usuario`}
            rotulo={T.filtroUsuario}
            valor={rascunho.usuario}
            aoMudar={(v) => atualizar('usuario', v)}
            opcaoVazia={T.todos}
            opcoes={(usuarios.dados?.itens ?? []).map((u) => ({ valor: u.id, rotulo: u.nome }))}
          />
          <CampoSelecao
            id={`${idDe}-tela`}
            rotulo={T.filtroTela}
            valor={rascunho.tela}
            aoMudar={(v) => atualizar('tela', v)}
            opcaoVazia={T.todas}
            opcoes={opcoesTela}
          />
          <CampoSelecao
            id={`${idDe}-acao`}
            rotulo={T.filtroAcao}
            valor={rascunho.acao}
            aoMudar={(v) => atualizar('acao', v)}
            opcaoVazia={T.todas}
            opcoes={ACOES_REGISTRO.map((a) => ({ valor: a, rotulo: ROTULO_ACAO[a] }))}
          />
          <Campo
            id={`${idDe}-objeto`}
            rotulo={T.filtroObjeto}
            tipo="text"
            valor={rascunho.objeto}
            aoMudar={(v) => atualizar('objeto', v)}
            erro={erroObjeto || undefined}
            ajuda={T.filtroObjetoAjuda}
          />
          <CampoSelecao
            id={`${idDe}-turma`}
            rotulo={T.filtroTurma}
            valor={turmaDoAluno}
            aoMudar={(v) => {
              setTurmaDoAluno(v);
              atualizar('aluno', '');
            }}
            opcaoVazia={T.todas}
            opcoes={turmas.map((t) => ({ valor: t.id, rotulo: t.nome }))}
          />
          <CampoSelecao
            id={`${idDe}-aluno`}
            rotulo={T.filtroAluno}
            valor={rascunho.aluno}
            aoMudar={(v) => atualizar('aluno', v)}
            opcaoVazia={T.todos}
            opcoes={
              alunos.dados?.map((a) => ({ valor: a.id, rotulo: a.nome })) ??
              (rascunho.aluno ? [{ valor: rascunho.aluno, rotulo: T.filtroAluno }] : [])
            }
          />
          <Campo
            id={`${idDe}-dispositivo`}
            rotulo={T.filtroDispositivo}
            tipo="text"
            valor={rascunho.dispositivo}
            aoMudar={(v) => atualizar('dispositivo', v)}
          />
          <div className="acoes auditoria-filtros__acoes">
            <button type="submit" className="botao botao--primario">
              {T.filtrar}
            </button>
            <button type="button" className="botao botao--secundario" onClick={limpar}>
              {T.limpar}
            </button>
          </div>
        </div>
      </form>

      <div className="acoes">
        <Confirmacao
          rotulo={T.exportar}
          pergunta={T.exportarAviso}
          textoConfirmar={T.exportarConfirmar}
          textoConfirmando={T.exportando}
          aoConfirmar={exportar}
        />
      </div>
      {erroExportar && <AvisoErro>{erroExportar}</AvisoErro>}
      {exportada && (
        <p className="aviso aviso--sucesso" role="status">
          {T.exportada}
        </p>
      )}

      {erroGeral && (
        <EstadoTela
          estado="erro"
          titulo={T.erroTitulo}
          acao={
            <button
              type="button"
              className="botao botao--secundario"
              onClick={registros.recarregar}
            >
              {T.tentarDeNovo}
            </button>
          }
        >
          {erroGeral}
        </EstadoTela>
      )}
      {!erroGeral && !dados && registros.carregando && (
        <EstadoTela estado="carregando">{T.carregandoRegistros}</EstadoTela>
      )}
      {!erroGeral && dados && dados.itens.length === 0 && (
        <EstadoTela
          estado="vazio"
          acao={
            temFiltro ? (
              <button type="button" className="botao botao--secundario" onClick={limpar}>
                {T.limparFiltros}
              </button>
            ) : undefined
          }
        >
          {T.vazio}
        </EstadoTela>
      )}
      {!erroGeral && dados && dados.itens.length > 0 && (
        <>
          <Tabela
            legenda={T.listaLegenda}
            legendaOculta
            idLegenda={idLista}
            className="auditoria-lista"
          >
            <thead>
              <tr>
                <th scope="col">{T.colData}</th>
                <th scope="col">{T.colUsuario}</th>
                <th scope="col">{T.colTela}</th>
                <th scope="col">{T.colAcao}</th>
                <th scope="col">{T.colObjeto}</th>
                <th scope="col">{T.colDispositivo}</th>
                <th scope="col">{T.colSelagem}</th>
              </tr>
            </thead>
            <tbody>
              {dados.itens.map((r) => (
                <LinhaRegistro
                  key={r.id}
                  registro={r}
                  aoAbrir={() => navegar(`/auditoria/${r.id}`, { state: { busca: local.search } })}
                  busca={local.search}
                  aoFiltrarDispositivo={filtrarPorDispositivo}
                />
              ))}
            </tbody>
          </Tabela>
          <Paginacao
            rotulo={T.registrosRotulo}
            pagina={dados.pagina}
            totalPaginas={totalDePaginas(dados.total, dados.tamanhoPagina)}
            totalItens={dados.total}
            nomeItens={T.registrosRotulo}
            aoMudar={(p) => definirPagina(p)}
            idInicioLista={idLista}
          />
        </>
      )}
    </section>
  );
}

function LinhaRegistro({
  registro: r,
  aoAbrir,
  busca,
  aoFiltrarDispositivo,
}: {
  registro: RegistroAuditoria;
  aoAbrir: () => void;
  busca: string;
  aoFiltrarDispositivo: (dispositivo: string) => void;
}) {
  const quando = formatarMomento(r.ocorridoEm);
  const objeto = rotuloEntidade(r.entidade);
  return (
    <tr
      className="auditoria-linha"
      onClick={(e) => {
        if (!(e.target as HTMLElement).closest('a,button')) aoAbrir();
      }}
    >
      <td data-rotulo={T.colData}>
        <Link
          className="auditoria-link-linha"
          to={`/auditoria/${r.id}`}
          state={{ busca }}
          aria-label={T.verDetalhe(quando)}
        >
          {quando}
        </Link>
      </td>
      <td data-rotulo={T.colUsuario}>
        {r.usuario ? `${r.usuario.nome}${r.usuario.ativo ? '' : T.usuarioInativo}` : T.semUsuario}
      </td>
      <td data-rotulo={T.colTela}>{r.tela.rotulo}</td>
      <td data-rotulo={T.colAcao}>{ROTULO_ACAO[r.acao]}</td>
      <td data-rotulo={T.colObjeto}>
        {objeto}
        {r.quantidadeAlunos > 0 && <> · {T.alunosNoRegistro(r.quantidadeAlunos)}</>}
      </td>
      <td data-rotulo={T.colDispositivo}>
        {r.dispositivo ? (
          <button
            type="button"
            className="botao botao--link auditoria-codigo"
            aria-label={`Filtrar pelo dispositivo ${r.dispositivo}`}
            onClick={() => aoFiltrarDispositivo(r.dispositivo ?? '')}
          >
            {r.dispositivo.slice(0, 8)}
          </button>
        ) : (
          '—'
        )}
      </td>
      <td data-rotulo={T.colSelagem}>
        <span className="auditoria-selo">
          {r.selagem.selado && r.selagem.sequencia !== null
            ? T.selado(r.selagem.sequencia)
            : T.seloAguardando}
        </span>
      </td>
    </tr>
  );
}
