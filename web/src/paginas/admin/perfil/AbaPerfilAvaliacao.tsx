import { useLayoutEffect, useMemo, useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import { Link, useSearchParams } from 'react-router-dom';
import { ErroApi } from '../../../api/cliente';
import { mensagemDoErro } from '../../../api/erros';
import { listarAnosLetivos } from '../../../api/estrutura';
import {
  obterPerfilAvaliacao,
  salvarPerfilAvaliacao,
  type BaseAprovacao,
  type FormaExpressao,
  type ModoAjusteNotaFinal,
  type PerfilAvaliacao,
} from '../../../api/perfilAvaliacao';
import { useRecurso } from '../../../componentes/dados/useRecurso';
import { CaixaMarcacao, Campo, CampoSelecao } from '../../../componentes/formulario/Campo';
import { GrupoOpcoes } from '../../../componentes/formulario/GrupoOpcoes';
import { AvisoErro } from '../../../componentes/formulario/Partes';
import { useFormulario } from '../../../componentes/formulario/useFormulario';
import { formatarData } from '../../../util/formato';
import { OPCOES_DENOMINADOR, OPCOES_MEDIA_ANUAL } from '../criterios';
import { EstadoDados } from '../EstadoDados';
import { StatusAcao } from '../StatusAcao';
import { TEXTOS_ANOS } from '../textosM8';
import { EditorAjustesSerie } from './EditorAjustesSerie';
import {
  caminhosDosCampos,
  formParaCorpo,
  idDoCampo,
  perfilParaForm,
  validarPresenca,
  type FormPerfil,
} from './formulario';
import { ajudaDoCampo } from './ajudaDoCampo';
import { ErroDeItem, ListaConceitos, MarcaTravado } from './Partes';
import { SecaoModalidades } from './SecaoModalidades';
import { CLASSE_TRAVADA as C, T } from './textos';
import './PerfilAvaliacao.css';

/** Aba Perfil de avaliação (M8, 11.1): administração edita; coordenação vê em leitura. */
export function AbaPerfilAvaliacao({ somenteLeitura }: { somenteLeitura: boolean }) {
  const [params, setParams] = useSearchParams();
  const anos = useRecurso('anos-letivos', listarAnosLetivos);
  const lista = useMemo(() => [...(anos.dados ?? [])].sort((a, b) => b.ano - a.ano), [anos.dados]);
  const pedido = params.get('ano');
  const anoId = lista.find((a) => a.id === pedido)?.id ?? lista[0]?.id ?? null;
  const perfil = useRecurso(anoId === null ? null : `perfil:${anoId}`, () =>
    obterPerfilAvaliacao(anoId ?? ''),
  );
  const [status, setStatus] = useState('');

  function escolherAno(id: string) {
    setStatus('');
    setParams(
      (atuais) => {
        const novos = new URLSearchParams(atuais);
        novos.set('aba', 'perfil-avaliacao');
        novos.set('ano', id);
        return novos;
      },
      { replace: true },
    );
  }

  return (
    <section className="secao" aria-labelledby="titulo-perfil">
      <h2 id="titulo-perfil">{T.titulo}</h2>
      <p className="admin-apoio">{T.apoio}</p>
      <EstadoDados
        carregando={anos.carregando}
        erro={anos.erro ? mensagemDoErro(anos.erro) : null}
        aoTentarDeNovo={anos.recarregar}
        vazio={lista.length === 0}
        tituloVazio={T.semAnos}
        textoVazio={T.semAnosTexto}
        acaoVazio={
          <Link className="botao botao--secundario" to="?aba=anos-letivos">
            {T.irParaAnos}
          </Link>
        }
      />
      {lista.length > 0 && (
        <div className="formulario__grade">
          <CampoSelecao
            id="perfil-ano"
            rotulo={T.anoLetivo}
            valor={anoId ?? ''}
            aoMudar={escolherAno}
            opcoes={lista.map((a) => ({ valor: a.id, rotulo: String(a.ano) }))}
          />
        </div>
      )}
      <StatusAcao texto={status} />
      {anoId !== null && (
        <EstadoDados
          carregando={perfil.carregando}
          erro={perfil.erro ? mensagemDoErro(perfil.erro, T.erroCarregar) : null}
          aoTentarDeNovo={perfil.recarregar}
          vazio={!perfil.dados}
          textoVazio={T.carregando}
        />
      )}
      {perfil.dados && (
        <FormularioPerfil
          key={`${perfil.dados.anoLetivo.id}:${perfil.dados.versao}`}
          perfil={perfil.dados}
          somenteLeitura={somenteLeitura}
          aoGravar={(novo) => {
            perfil.substituir(novo);
            setStatus(T.gravado);
          }}
          aoRecarregar={() => {
            setStatus('');
            perfil.recarregar();
          }}
        />
      )}
    </section>
  );
}

const ROTULOS_CONCEITO: Record<FormaExpressao, string> = {
  numero: T.expressaoNumero,
  conceito: T.expressaoConceito,
  numero_e_conceito: T.expressaoAmbos,
};
const ROTULOS_MODO: Record<ModoAjusteNotaFinal, string> = {
  desligado: T.ajusteDesligado,
  limitado: T.ajusteLimitado,
  livre: T.ajusteLivre,
};
const DESCRICAO_MODO: Record<ModoAjusteNotaFinal, string> = {
  desligado: T.ajusteDesligadoDescricao,
  limitado: T.ajusteLimitadoDescricao,
  livre: T.ajusteLivreDescricao,
};
const OPCOES_FORMA_EXPRESSAO = (Object.keys(ROTULOS_CONCEITO) as FormaExpressao[]).map((v) => ({
  valor: v,
  rotulo: ROTULOS_CONCEITO[v],
}));
const OPCOES_BASE: { valor: BaseAprovacao; titulo: string; descricao: string }[] = [
  { valor: 'exibida', titulo: T.baseExibida, descricao: T.baseExibidaDescricao },
  { valor: 'exata', titulo: T.baseExata, descricao: T.baseExataDescricao },
];
const OPCOES_CONVERSAO = [
  {
    valor: 'proporcional' as const,
    titulo: T.conversaoProporcional,
    descricao: T.conversaoProporcionalDescricao,
  },
  { valor: 'tabela' as const, titulo: T.conversaoTabela, descricao: T.conversaoTabelaDescricao },
];
const OPCOES_MEDIA_FINAL = [
  { valor: 'simples' as const, titulo: T.mediaSimples, descricao: T.mediaSimplesDescricao },
  { valor: 'ponderada' as const, titulo: T.mediaPonderada, descricao: T.mediaPonderadaDescricao },
];
const OPCOES_MODO = (Object.keys(ROTULOS_MODO) as ModoAjusteNotaFinal[]).map((v) => ({
  valor: v,
  titulo: ROTULOS_MODO[v],
  descricao: DESCRICAO_MODO[v],
}));

function FormularioPerfil({
  perfil,
  somenteLeitura,
  aoGravar,
  aoRecarregar,
}: {
  perfil: PerfilAvaliacao;
  somenteLeitura: boolean;
  aoGravar: (novo: PerfilAvaliacao) => void;
  aoRecarregar: () => void;
}) {
  const [f, setF] = useState<FormPerfil>(() => perfilParaForm(perfil));
  const [desatualizado, setDesatualizado] = useState(false);
  const [confirmando, setConfirmando] = useState(false);
  const campos = Object.fromEntries(caminhosDosCampos(f).map((c) => [c, idDoCampo(c)]));
  const fm = useFormulario<string>(campos);
  const refDialogo = useRef<HTMLDialogElement>(null);
  const refCancelar = useRef<HTMLButtonElement>(null);

  const travado = (classe: string) => perfil.camposTravados.includes(classe);
  const estruturaTravada = perfil.travadoEm !== null;
  const mudar = (parcial: Partial<FormPerfil>) => setF((atual) => ({ ...atual, ...parcial }));
  const erros: Record<string, string | undefined> = fm.erros;

  // Diálogo nativo: abre e fecha em layout effect, para que o foco do erro (que vem logo
  // depois de a pessoa fechar o diálogo) não caia numa página ainda inerte.
  useLayoutEffect(() => {
    const el = refDialogo.current;
    if (!el) return;
    if (confirmando) {
      if (typeof el.showModal === 'function') el.showModal();
      else el.setAttribute('open', '');
      refCancelar.current?.focus();
    } else if (el.hasAttribute('open')) {
      if (typeof el.close === 'function') el.close();
      else el.removeAttribute('open');
    }
  }, [confirmando]);

  async function aoEnviar(evento: FormEvent) {
    await fm.enviar(evento, {
      // Presença: campo numérico vazio daria 400 sem `campos` (10.9); aqui o aviso vai ao campo.
      validar: () => validarPresenca(f),
      acao: async () => {
        setConfirmando(true);
      },
    });
  }

  async function aoConfirmar() {
    const resultado: { perfil: PerfilAvaliacao | null } = { perfil: null };
    await fm.enviar(null, {
      porCodigo: {
        FAIXAS_DE_SERIE_SOBREPOSTAS: 'ajustesSerie',
        TURMAS_SEM_SERIE: 'ajustesSerie',
      },
      acao: async () => {
        try {
          resultado.perfil = await salvarPerfilAvaliacao(perfil.anoLetivo.id, formParaCorpo(f));
        } catch (causa) {
          flushSync(() => setConfirmando(false));
          if (causa instanceof ErroApi && causa.codigo === 'PERFIL_DESATUALIZADO') {
            setDesatualizado(true);
            return;
          }
          throw causa;
        }
      },
    });
    if (resultado.perfil) aoGravar(resultado.perfil);
  }

  const id = (caminho: string) => idDoCampo(caminho);

  return (
    <form
      className="formulario"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-label={T.titulo}
    >
      <div className="perfil-estado">
        {estruturaTravada ? (
          <p className="aviso aviso--atencao">
            <MarcaTravado motivo="" />{' '}
            {T.estruturaTravada(formatarData(perfil.travadoEm?.slice(0, 10)))}
          </p>
        ) : (
          <p className="aviso aviso--info">{T.estruturaLivre}</p>
        )}
        <p className="perfil-meta">
          <span>{T.versao(perfil.versao)}</span>
          <span>{T.modelo(perfil.modeloOrigem)}</span>
        </p>
      </div>

      {desatualizado && (
        <p className="aviso aviso--erro" role="alert">
          {T.desatualizado}{' '}
          <button type="button" className="botao botao--secundario" onClick={aoRecarregar}>
            {T.recarregar}
          </button>
        </p>
      )}
      {fm.geral && <AvisoErro id={fm.idGeral}>{fm.geral}</AvisoErro>}

      <fieldset className="perfil-corpo" disabled={somenteLeitura}>
        <legend className="so-leitor">{T.titulo}</legend>

        <section className="cartao" aria-labelledby="perfil-sec-escala">
          <h3 id="perfil-sec-escala">{T.secEscala}</h3>
          <div className="formulario__grade">
            <Campo
              id={id('escala.minima')}
              rotulo={T.escalaMinima}
              tipo="text"
              modoEntrada="decimal"
              valor={f.escalaMinima}
              aoMudar={(v) => mudar({ escalaMinima: v })}
              erro={erros['escala.minima']}
              desabilitado={travado(C.escalaMinima)}
              ajuda={ajudaDoCampo(travado(C.escalaMinima))}
              obrigatorio
            />
            <Campo
              id={id('escala.maxima')}
              rotulo={T.escalaMaxima}
              tipo="text"
              modoEntrada="decimal"
              valor={f.escalaMaxima}
              aoMudar={(v) => mudar({ escalaMaxima: v })}
              erro={erros['escala.maxima']}
              desabilitado={travado(C.escalaMaxima)}
              ajuda={ajudaDoCampo(travado(C.escalaMaxima))}
              obrigatorio
            />
            <Campo
              id={id('escala.casasDecimais')}
              rotulo={T.casasDecimais}
              tipo="text"
              modoEntrada="numeric"
              valor={f.casasDecimais}
              aoMudar={(v) => mudar({ casasDecimais: v })}
              erro={erros['escala.casasDecimais']}
              desabilitado={travado(C.casasDecimais)}
              ajuda={ajudaDoCampo(travado(C.casasDecimais), T.casasAjuda)}
              obrigatorio
            />
          </div>
          <GrupoOpcoes
            id={id('conversao.forma')}
            legenda={T.conversao}
            nome="perfil-conversao"
            valor={f.conversao}
            opcoes={OPCOES_CONVERSAO}
            aoMudar={(forma) =>
              mudar({
                conversao: forma,
                faixas:
                  forma === 'tabela' && f.faixas.length === 0
                    ? [{ percentualDe: '0', nota: '' }]
                    : f.faixas,
              })
            }
            erro={erros['conversao.forma']}
            desabilitado={travado(C.conversaoForma)}
            nota={travado(C.conversaoForma) ? <MarcaTravado /> : undefined}
          />
          {f.conversao === 'tabela' && (
            <div className="pilha" role="group" aria-label={T.faixas}>
              <p className="admin-apoio">
                {travado(C.conversaoFaixas) && <MarcaTravado />} {T.faixasAjuda}
              </p>
              <ErroDeItem caminho="conversao.faixas" erro={erros['conversao.faixas']} />
              {f.faixas.map((fx, i) => (
                <div key={i} className="perfil-linha">
                  <Campo
                    id={id(`conversao.faixas.${i}.percentualDe`)}
                    rotulo={T.faixaPercentual(i + 1)}
                    tipo="text"
                    modoEntrada="decimal"
                    valor={fx.percentualDe}
                    aoMudar={(v) =>
                      mudar({
                        faixas: f.faixas.map((x, j) => (j === i ? { ...x, percentualDe: v } : x)),
                      })
                    }
                    erro={erros[`conversao.faixas.${i}.percentualDe`]}
                    desabilitado={travado(C.conversaoFaixas)}
                  />
                  <Campo
                    id={id(`conversao.faixas.${i}.nota`)}
                    rotulo={T.faixaNota(i + 1)}
                    tipo="text"
                    modoEntrada="decimal"
                    valor={fx.nota}
                    aoMudar={(v) =>
                      mudar({ faixas: f.faixas.map((x, j) => (j === i ? { ...x, nota: v } : x)) })
                    }
                    erro={erros[`conversao.faixas.${i}.nota`]}
                    desabilitado={travado(C.conversaoFaixas)}
                  />
                  <button
                    type="button"
                    className="botao botao--secundario"
                    disabled={travado(C.conversaoFaixas)}
                    onClick={() => mudar({ faixas: f.faixas.filter((_, j) => j !== i) })}
                  >
                    {T.faixaRemover(i + 1)}
                  </button>
                </div>
              ))}
              <div className="acoes">
                <button
                  type="button"
                  className="botao botao--secundario"
                  disabled={travado(C.conversaoFaixas)}
                  onClick={() => mudar({ faixas: [...f.faixas, { percentualDe: '', nota: '' }] })}
                >
                  {T.faixaAdicionar}
                </button>
              </div>
            </div>
          )}
        </section>

        <section className="cartao" aria-labelledby="perfil-sec-periodos">
          <h3 id="perfil-sec-periodos">{T.secPeriodos}</h3>
          <p className="admin-apoio">
            {T.periodosEmAnos} <Link to="?aba=anos-letivos">{T.irParaAnosLetivos}</Link>
          </p>
          <GrupoOpcoes
            id={id('mediaFinal')}
            legenda={T.mediaFinal}
            nome="perfil-media-final"
            valor={f.mediaFinal}
            opcoes={OPCOES_MEDIA_FINAL}
            aoMudar={(mediaFinal) =>
              // Na média simples os pesos não aparecem: voltam aos do servidor, sem edição escondida.
              mudar(
                mediaFinal === 'simples'
                  ? { mediaFinal, pesos: perfilParaForm(perfil).pesos }
                  : { mediaFinal },
              )
            }
            erro={erros['mediaFinal']}
            desabilitado={travado(C.mediaFinal)}
            nota={travado(C.mediaFinal) ? <MarcaTravado /> : undefined}
          />
          {f.mediaFinal === 'ponderada' && (
            <div className="formulario__grade">
              {f.pesos.map((p, i) => (
                <Campo
                  key={p.numero}
                  id={id(`periodos.${i}.peso`)}
                  rotulo={T.pesoPeriodo(TEXTOS_ANOS.ordinal(p.numero, f.pesos.length))}
                  tipo="text"
                  modoEntrada="decimal"
                  valor={p.peso}
                  aoMudar={(v) =>
                    mudar({ pesos: f.pesos.map((x, j) => (j === i ? { ...x, peso: v } : x)) })
                  }
                  erro={erros[`periodos.${i}.peso`]}
                  desabilitado={travado(C.periodosPeso)}
                  ajuda={ajudaDoCampo(travado(C.periodosPeso), T.pesoAjuda)}
                  obrigatorio
                />
              ))}
            </div>
          )}
          <GrupoOpcoes
            id={id('criterioMediaAnual')}
            legenda={T.criterioMediaAnual}
            nome="perfil-media-anual"
            valor={f.criterioMediaAnual}
            opcoes={OPCOES_MEDIA_ANUAL}
            aoMudar={(criterioMediaAnual) => mudar({ criterioMediaAnual })}
            erro={erros['criterioMediaAnual']}
          />
        </section>

        <section className="cartao" aria-labelledby="perfil-sec-aprovacao">
          <h3 id="perfil-sec-aprovacao">{T.secAprovacao}</h3>
          <div className="formulario__grade">
            <Campo
              id={id('aprovacao.nota')}
              rotulo={T.notaAprovacao}
              tipo="text"
              modoEntrada="decimal"
              valor={f.aprovacaoNota}
              aoMudar={(v) => mudar({ aprovacaoNota: v })}
              erro={erros['aprovacao.nota']}
              obrigatorio
            />
            <CaixaMarcacao
              id={id('aprovacao.permiteReprovacao')}
              rotulo={T.permiteReprovacao}
              marcado={f.permiteReprovacao}
              aoMudar={(v) => mudar({ permiteReprovacao: v })}
              erro={erros['aprovacao.permiteReprovacao']}
              ajuda={T.permiteReprovacaoAjuda}
            />
          </div>
          <GrupoOpcoes
            id={id('aprovacao.base')}
            legenda={T.baseAprovacao}
            nome="perfil-base-aprovacao"
            valor={f.aprovacaoBase}
            opcoes={OPCOES_BASE}
            aoMudar={(aprovacaoBase) => mudar({ aprovacaoBase })}
            erro={erros['aprovacao.base']}
          />
        </section>

        <section className="cartao" aria-labelledby="perfil-sec-frequencia">
          <h3 id="perfil-sec-frequencia">{T.secFrequencia}</h3>
          <div className="formulario__grade">
            <Campo
              id={id('frequencia.minima')}
              rotulo={T.frequenciaMinima}
              tipo="text"
              modoEntrada="decimal"
              valor={f.frequenciaMinima}
              aoMudar={(v) => mudar({ frequenciaMinima: v })}
              erro={erros['frequencia.minima']}
              ajuda={T.frequenciaAjuda}
              obrigatorio
            />
            <CaixaMarcacao
              id={id('frequencia.faltaJustificadaConta')}
              rotulo={T.faltaJustificadaConta}
              marcado={f.faltaJustificadaConta}
              aoMudar={(v) => mudar({ faltaJustificadaConta: v })}
              erro={erros['frequencia.faltaJustificadaConta']}
              desabilitado={travado(C.faltaJustificada)}
              ajuda={ajudaDoCampo(travado(C.faltaJustificada), T.faltaJustificadaContaAjuda)}
            />
          </div>
        </section>

        <section className="cartao" aria-labelledby="perfil-sec-denominador">
          <h3 id="perfil-sec-denominador">{T.secDenominador}</h3>
          <GrupoOpcoes
            id={id('criterioDenominador')}
            legenda={T.secDenominador}
            nome="perfil-denominador"
            valor={f.criterioDenominador}
            opcoes={OPCOES_DENOMINADOR}
            aoMudar={(criterioDenominador) => mudar({ criterioDenominador })}
            erro={erros['criterioDenominador']}
          />
        </section>

        <section className="cartao" aria-labelledby="perfil-sec-expressao">
          <h3 id="perfil-sec-expressao">{T.secExpressao}</h3>
          <CampoSelecao
            id={id('expressao.forma')}
            rotulo={T.expressaoForma}
            valor={f.expressaoForma}
            aoMudar={(v) => mudar({ expressaoForma: v as FormaExpressao })}
            opcoes={OPCOES_FORMA_EXPRESSAO}
            erro={erros['expressao.forma']}
            desabilitado={travado(C.expressaoForma)}
            ajuda={ajudaDoCampo(travado(C.expressaoForma))}
          />
          {f.expressaoForma !== 'numero' && (
            <div className="pilha" role="group" aria-label={T.conceitos}>
              <p className="admin-apoio">
                {travado(C.expressaoConceitos) ? T.conceitosTravados : T.conceitosAjuda}
              </p>
              <ErroDeItem caminho="expressao.conceitos" erro={erros['expressao.conceitos']} />
              <ListaConceitos
                caminho="expressao.conceitos"
                conceitos={f.conceitos}
                aoMudar={(conceitos) => mudar({ conceitos })}
                erros={erros}
                estruturaTravada={travado(C.expressaoConceitos)}
                primeiraNota={f.escalaMinima}
              />
            </div>
          )}
        </section>

        <section className="cartao" aria-labelledby="perfil-sec-ajuste">
          <h3 id="perfil-sec-ajuste">{T.secAjusteNota}</h3>
          <GrupoOpcoes
            id={id('ajusteNotaFinal.modo')}
            legenda={T.ajusteModo}
            nome="perfil-ajuste-modo"
            valor={f.ajusteModo}
            opcoes={OPCOES_MODO}
            aoMudar={(ajusteModo) => mudar({ ajusteModo })}
            erro={erros['ajusteNotaFinal.modo']}
          />
          {f.ajusteModo === 'limitado' && (
            <div className="formulario__grade">
              <Campo
                id={id('ajusteNotaFinal.limite')}
                rotulo={T.ajusteLimite}
                tipo="text"
                modoEntrada="decimal"
                valor={f.ajusteLimite}
                aoMudar={(v) => mudar({ ajusteLimite: v })}
                erro={erros['ajusteNotaFinal.limite']}
                obrigatorio
              />
            </div>
          )}
        </section>

        {f.modalidades && (
          <SecaoModalidades
            valor={f.modalidades}
            aoMudar={(modalidades) => mudar({ modalidades })}
            erros={erros}
            padraoTravado={travado(C.modalidadePadrao)}
          />
        )}

        <section className="cartao" aria-labelledby="perfil-sec-series">
          <h3 id="perfil-sec-series">{T.secAjustesSerie}</h3>
          <EditorAjustesSerie
            ano={f}
            ajustes={f.ajustes}
            aoMudar={(ajustes) => mudar({ ajustes })}
            erros={erros}
            turmasSemSerie={perfil.alcance.turmasSemSerie}
          />
        </section>
      </fieldset>

      {!somenteLeitura && (
        <div className="formulario__rodape acoes--fim">
          <button
            type="submit"
            className="botao botao--primario"
            aria-disabled={fm.enviando ? true : undefined}
          >
            {fm.enviando ? T.gravando : T.gravar}
          </button>
        </div>
      )}

      <dialog
        ref={refDialogo}
        className="perfil-dialogo"
        aria-labelledby="perfil-dialogo-titulo"
        onCancel={(e) => {
          e.preventDefault();
          setConfirmando(false);
        }}
      >
        {confirmando && (
          <div className="perfil-dialogo__corpo">
            <h3 id="perfil-dialogo-titulo">{T.confirmarTitulo}</h3>
            <p>
              {T.confirmarAlcance(
                perfil.alcance.disciplinasComPeriodoAberto,
                perfil.alcance.alunosAtivos,
              )}
            </p>
            <p>{estruturaTravada ? T.confirmarTravado : T.confirmarLivre}</p>
            <div className="acoes acoes--fim">
              <button
                ref={refCancelar}
                type="button"
                className="botao botao--secundario"
                onClick={() => setConfirmando(false)}
              >
                {T.cancelar}
              </button>
              <button
                type="button"
                className="botao botao--primario"
                aria-disabled={fm.enviando ? true : undefined}
                onClick={() => void aoConfirmar()}
              >
                {fm.enviando ? T.gravando : T.confirmar}
              </button>
            </div>
          </div>
        )}
      </dialog>
    </form>
  );
}
