import { useState } from 'react';
import { Link, useLocation, useParams } from 'react-router-dom';
import { ErroApi } from '../../api/cliente';
import { mensagemDoErro } from '../../api/erros';
import { listarAnosLetivos } from '../../api/estrutura';
import {
  obterModalidades,
  salvarModalidades,
  type AlteracaoModalidade,
  type Modalidade,
  type ModalidadeDoPeriodo,
  type ModalidadesDaDisciplina,
} from '../../api/notas';
import { obterPerfilAvaliacao } from '../../api/perfilAvaliacao';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import { useContextoSelecao } from '../../componentes/contexto/useContextoSelecao';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { useSessao } from '../../sessao/useSessao';
import { paraTextoDaApi, somaEmTexto } from '../../util/centesimos';
import { formatarNota } from '../../util/formato';
import { idDoObjeto } from '../../util/identidade';
import { ROTULO_MODALIDADE, T_MODALIDADE as T } from './textos';
import './Modalidade.css';

interface Linha {
  modalidade: Modalidade;
  pesoObjetivos: string;
  pesoNotas: string;
}

/** /modalidade (M9a, 10.1): a modalidade de avaliação de cada período da disciplina da turma. */
export function PaginaModalidade() {
  const { turmas, usuario } = useSessao();
  const { selecao } = useContextoSelecao();
  // A turma vem do caminho (/turmas/:turmaId/modalidade); a disciplina, do contexto da URL.
  const { turmaId = '' } = useParams<{ turmaId: string }>();
  const turma = turmas.find((t) => t.id === turmaId);
  const disciplinaDaTurma = turma?.disciplinas.find((d) => d.id === selecao.disciplina);
  const disciplinaId = disciplinaDaTurma?.id ?? '';
  const disciplinaNome = disciplinaDaTurma?.nome ?? '';
  // Provisório D-87: só a coordenação e a administração mudam a modalidade; o professor só vê.
  const podeEditar = usuario?.perfil === 'coordenacao' || usuario?.perfil === 'administrador';

  const [status, setStatus] = useState('');
  const recurso = useRecurso(
    turmaId && disciplinaId ? `modalidades:${turmaId}:${disciplinaId}` : null,
    () => obterModalidades(turmaId, disciplinaId),
  );

  return (
    <main className="conteudo">
      <div className="pagina-cabecalho">
        <h1 tabIndex={-1}>
          {turma && disciplinaNome ? T.tituloDe(turma.nome, disciplinaNome) : T.titulo}
        </h1>
      </div>

      {!turma ? (
        <AvisoSemTurma semTurmas={turmas.length === 0} />
      ) : !disciplinaId ? (
        <p className="aviso aviso--info" role="status">
          {T.selecioneDisciplina}
        </p>
      ) : recurso.erro ? (
        <EstadoTela
          estado="erro"
          titulo={T.erroTitulo}
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              {T.tentarDeNovo}
            </button>
          }
        >
          {mensagemDoErro(recurso.erro, T.erro404)}
        </EstadoTela>
      ) : recurso.carregando || !recurso.dados ? (
        <EstadoTela estado="carregando">{T.carregando}</EstadoTela>
      ) : (
        <FormularioModalidades
          key={idDoObjeto(recurso.dados)}
          dados={recurso.dados}
          podeEditar={podeEditar}
          turmaId={turmaId}
          disciplinaId={disciplinaId}
          anoDaTurma={turma.anoLetivo}
          status={status}
          aoStatus={setStatus}
          aoGravar={recurso.substituir}
        />
      )}
    </main>
  );
}

/** Mantém o contexto da URL e garante a turma do caminho (as outras telas leem `?turma=`). */
function buscaComTurma(search: string, turmaId: string): string {
  const busca = new URLSearchParams(search);
  busca.set('turma', turmaId);
  return `?${busca.toString()}`;
}

function linhaInicial(p: ModalidadeDoPeriodo): Linha {
  return {
    modalidade: p.modalidade,
    pesoObjetivos: p.pesos ? formatarNota(p.pesos.objetivos).replace('—', '') : '',
    pesoNotas: p.pesos ? formatarNota(p.pesos.notas).replace('—', '') : '',
  };
}

function FormularioModalidades({
  dados,
  podeEditar,
  turmaId,
  disciplinaId,
  anoDaTurma,
  status,
  aoStatus,
  aoGravar,
}: {
  dados: ModalidadesDaDisciplina;
  podeEditar: boolean;
  turmaId: string;
  disciplinaId: string;
  anoDaTurma: number;
  /** O aviso de gravação vive na página: gravar troca os dados, e o formulário recomeça do zero. */
  status: string;
  aoStatus: (texto: string) => void;
  aoGravar: (novos: ModalidadesDaDisciplina) => void;
}) {
  const [linhas, setLinhas] = useState<Record<string, Linha>>(() =>
    Object.fromEntries(dados.periodos.map((p) => [p.periodoId, linhaInicial(p)])),
  );
  const [erros, setErros] = useState<Record<string, string>>({});
  const [geral, setGeral] = useState<string | null>(null);
  const [enviando, setEnviando] = useState(false);
  const { search } = useLocation();

  // Pesos padrão do perfil do ano: só a coordenação e a administração leem o perfil. Nenhum peso
  // fica fixo no código (regra 3): sem perfil, os campos de peso começam vazios.
  const pesosDoPerfil = useRecurso(podeEditar ? `pesos-padrao:${anoDaTurma}` : null, async () => {
    const anos = await listarAnosLetivos();
    const ano = anos.find((a) => a.ano === anoDaTurma);
    if (!ano) return null;
    const perfil = await obterPerfilAvaliacao(ano.id);
    return perfil.modalidades?.pesosMista ?? null;
  });
  const pesosPadrao = pesosDoPerfil.dados ?? null;

  function mudar(periodoId: string, parcial: Partial<Linha>) {
    aoStatus('');
    setLinhas((atual) => {
      const antes = atual[periodoId];
      if (!antes) return atual;
      const nova = { ...antes, ...parcial };
      // Ao escolher a mista num período sem pesos, sugere os pesos padrão do perfil.
      if (
        parcial.modalidade === 'mista' &&
        nova.pesoObjetivos === '' &&
        nova.pesoNotas === '' &&
        pesosPadrao
      ) {
        nova.pesoObjetivos = formatarNota(String(pesosPadrao.objetivos));
        nova.pesoNotas = formatarNota(String(pesosPadrao.notas));
      }
      return { ...atual, [periodoId]: nova };
    });
  }

  async function aoEnviar(e: React.FormEvent) {
    e.preventDefault();
    if (enviando) return;
    const alteracoes: AlteracaoModalidade[] = [];
    const novosErros: Record<string, string> = {};
    for (const p of dados.periodos) {
      const l = linhas[p.periodoId];
      if (!l) continue;
      const original = linhaInicial(p);
      const mudou =
        l.modalidade !== original.modalidade ||
        (l.modalidade === 'mista' &&
          (l.pesoObjetivos !== original.pesoObjetivos || l.pesoNotas !== original.pesoNotas));
      if (!mudou) continue;
      if (l.modalidade === 'mista') {
        if (l.pesoObjetivos.trim() === '' || l.pesoNotas.trim() === '') {
          novosErros[p.periodoId] = T.informePeso;
          continue;
        }
        alteracoes.push({
          periodoId: p.periodoId,
          modalidade: 'mista',
          pesos: {
            objetivos: paraTextoDaApi(l.pesoObjetivos),
            notas: paraTextoDaApi(l.pesoNotas),
          },
        });
      } else {
        alteracoes.push({ periodoId: p.periodoId, modalidade: l.modalidade });
      }
    }
    setErros(novosErros);
    setGeral(null);
    if (Object.keys(novosErros).length > 0) return;
    if (alteracoes.length === 0) {
      aoStatus(T.nadaAlterado);
      return;
    }
    setEnviando(true);
    try {
      const novo = await salvarModalidades(turmaId, disciplinaId, alteracoes);
      aoStatus(T.gravado);
      aoGravar(novo);
    } catch (causa) {
      const porPeriodo: Record<string, string> = {};
      let sobra = mensagemDoErro(causa);
      if (causa instanceof ErroApi && causa.campos) {
        for (const [caminho, texto] of Object.entries(causa.campos)) {
          const m = /^periodos\.(\d+)\./.exec(caminho);
          const alvo = m ? alteracoes[Number(m[1])] : undefined;
          if (alvo) {
            porPeriodo[alvo.periodoId] = texto;
            sobra = '';
          }
        }
      }
      setErros(porPeriodo);
      setGeral(sobra || null);
    } finally {
      setEnviando(false);
    }
  }

  return (
    <form className="formulario" onSubmit={(e) => void aoEnviar(e)} noValidate aria-label={T.titulo}>
      <p className="texto-secundario">{T.apoio}</p>
      <p className="texto-secundario">{T.padraoDoPerfil(ROTULO_MODALIDADE[dados.padrao])}</p>
      {!podeEditar && (
        <p className="aviso aviso--info" role="status">
          {T.somenteLeitura}
        </p>
      )}
      {podeEditar && <p className="texto-secundario">{T.aviso}</p>}
      {geral && (
        <p className="aviso aviso--erro" role="alert">
          {geral}
        </p>
      )}

      <div className="modalidade__wrapper" role="region" aria-label={T.titulo} tabIndex={0}>
        <table className="modalidade__tabela">
          <thead>
            <tr>
              <th scope="col">{T.periodo}</th>
              <th scope="col">{T.modalidade}</th>
              <th scope="col">{T.pesos}</th>
              <th scope="col">{T.estado}</th>
            </tr>
          </thead>
          <tbody>
            {dados.periodos.map((p) => {
              const l = linhas[p.periodoId] ?? linhaInicial(p);
              const editavelModalidade = podeEditar && p.podeAlterarModalidade;
              // Período livre que acaba de virar mista na tela: o servidor ainda diz "não" (a modalidade gravada
              // não é mista), mas os pesos fazem parte do mesmo pedido e precisam ser editáveis.
              const editavelPesos =
                podeEditar &&
                !p.fechado &&
                (p.podeAlterarPesos || (p.podeAlterarModalidade && l.modalidade === 'mista'));
              const idSel = `mod-${p.periodoId}`;
              const idErro = `${idSel}-erro`;
              const motivo = p.fechado
                ? T.travadoFechado
                : p.temLancamento
                  ? T.travadoComLancamento
                  : null;
              return (
                <tr key={p.periodoId}>
                  <th scope="row">{T.periodoNome(p.numero)}</th>
                  <td>
                    <label className="so-leitor" htmlFor={idSel}>
                      {T.seletorAria(p.numero)}
                    </label>
                    <select
                      id={idSel}
                      value={l.modalidade}
                      disabled={!editavelModalidade}
                      aria-describedby={[`${idSel}-estado`, erros[p.periodoId] ? idErro : null]
                        .filter(Boolean)
                        .join(' ')}
                      aria-invalid={erros[p.periodoId] ? true : undefined}
                      onChange={(e) => mudar(p.periodoId, { modalidade: e.target.value as Modalidade })}
                    >
                      {dados.permitidas.map((m) => (
                        <option key={m} value={m}>
                          {ROTULO_MODALIDADE[m]}
                        </option>
                      ))}
                      {!dados.permitidas.includes(l.modalidade) && (
                        <option value={l.modalidade}>{ROTULO_MODALIDADE[l.modalidade]}</option>
                      )}
                    </select>
                  </td>
                  <td>
                    {l.modalidade === 'mista' ? (
                      <div className="modalidade__pesos">
                        <label className="so-leitor" htmlFor={`${idSel}-po`}>
                          {T.pesoAria(p.numero, T.pesoObjetivos)}
                        </label>
                        <input
                          id={`${idSel}-po`}
                          type="text"
                          inputMode="decimal"
                          value={l.pesoObjetivos}
                          disabled={!editavelPesos}
                          placeholder={T.pesoObjetivos}
                          onChange={(e) => mudar(p.periodoId, { pesoObjetivos: e.target.value })}
                        />
                        <label className="so-leitor" htmlFor={`${idSel}-pn`}>
                          {T.pesoAria(p.numero, T.pesoNotas)}
                        </label>
                        <input
                          id={`${idSel}-pn`}
                          type="text"
                          inputMode="decimal"
                          value={l.pesoNotas}
                          disabled={!editavelPesos}
                          placeholder={T.pesoNotas}
                          onChange={(e) => mudar(p.periodoId, { pesoNotas: e.target.value })}
                        />
                        <span className="texto-secundario">
                          {(() => {
                            const soma = somaEmTexto(l.pesoObjetivos, l.pesoNotas);
                            return soma === null ? T.pesoAjuda : T.soma(soma);
                          })()}
                        </span>
                      </div>
                    ) : (
                      <span className="texto-secundario">—</span>
                    )}
                  </td>
                  <td>
                    <span id={`${idSel}-estado`}>
                      {motivo ?? T.livre}
                      {' · '}
                      {p.origem === 'padrao' ? T.origemPadrao : T.origemDefinida}
                    </span>
                    {erros[p.periodoId] && (
                      <span id={idErro} className="campo__erro" role="alert">
                        {erros[p.periodoId]}
                      </span>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      <div className="acoes">
        {podeEditar && (
          <button
            type="submit"
            className="botao botao--primario"
            aria-disabled={enviando ? true : undefined}
          >
            {enviando ? T.gravando : T.gravar}
          </button>
        )}
        <Link className="botao botao--secundario" to={{ pathname: '/instrumentos', search: buscaComTurma(search, turmaId) }}>
          {T.linkInstrumentos}
        </Link>
        <Link className="botao botao--secundario" to={{ pathname: '/notas', search: buscaComTurma(search, turmaId) }}>
          {T.linkNotas}
        </Link>
      </div>
      <p role="status" aria-live="polite" className="texto-secundario">
        {status}
      </p>
    </form>
  );
}
