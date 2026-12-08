import { Link } from 'react-router-dom';
import type {
  BaseAprovacao,
  FormaExpressao,
  ModoAjusteNotaFinal,
} from '../../../api/perfilAvaliacao';
import type { NivelEnsino } from '../../../api/tipos';
import { Campo, CampoSelecao } from '../../../componentes/formulario/Campo';
import { ajusteNovo, idDoCampo, type AjusteForm, type FormPerfil } from './formulario';
import { ErroDeItem, ItemHerdavel, ListaConceitos } from './Partes';
import { T } from './textos';

/** Máximo de ajustes por série que o servidor aceita (10.2). */
const MAXIMO_AJUSTES = 10;

const OPCOES_NIVEL: readonly { valor: NivelEnsino; rotulo: string }[] = [
  { valor: 'fundamental', rotulo: T.nivelFundamental },
  { valor: 'medio', rotulo: T.nivelMedio },
];
const OPCOES_ANO = Array.from({ length: 9 }, (_, i) => ({
  valor: String(i + 1),
  rotulo: `${i + 1}º`,
}));
const ROTULO_BASE: Record<BaseAprovacao, string> = {
  exibida: T.baseExibida,
  exata: T.baseExata,
};
const ROTULO_FORMA: Record<FormaExpressao, string> = {
  numero: T.expressaoNumero,
  conceito: T.expressaoConceito,
  numero_e_conceito: T.expressaoAmbos,
};
const ROTULO_MODO: Record<ModoAjusteNotaFinal, string> = {
  desligado: T.ajusteDesligado,
  limitado: T.ajusteLimitado,
  livre: T.ajusteLivre,
};
const OPCOES_BASE = (Object.keys(ROTULO_BASE) as BaseAprovacao[]).map((v) => ({
  valor: v,
  rotulo: ROTULO_BASE[v],
}));
const OPCOES_FORMA = (Object.keys(ROTULO_FORMA) as FormaExpressao[]).map((v) => ({
  valor: v,
  rotulo: ROTULO_FORMA[v],
}));
const OPCOES_MODO = (Object.keys(ROTULO_MODO) as ModoAjusteNotaFinal[]).map((v) => ({
  valor: v,
  rotulo: ROTULO_MODO[v],
}));
const OPCOES_SIM_NAO = [
  { valor: 'sim', rotulo: T.sim },
  { valor: 'nao', rotulo: T.nao },
];

interface Props {
  ano: FormPerfil;
  ajustes: AjusteForm[];
  aoMudar: (ajustes: AjusteForm[]) => void;
  erros: Record<string, string | undefined>;
  turmasSemSerie: number;
}

let contador = 0;

/** Editor dos ajustes por série (contrato M8, 11.1, item 8). */
export function EditorAjustesSerie({ ano, ajustes, aoMudar, erros, turmasSemSerie }: Props) {
  function mudar(i: number, parcial: Partial<AjusteForm>) {
    aoMudar(ajustes.map((a, j) => (j === i ? { ...a, ...parcial } : a)));
  }
  return (
    <div className="pilha">
      <p className="admin-apoio">{T.ajustesApoio}</p>
      {turmasSemSerie > 0 && (
        <p className="aviso aviso--atencao">
          {T.turmasSemSerie(turmasSemSerie)} <Link to="?aba=turmas">{T.irParaTurmas}</Link>
        </p>
      )}
      <ErroDeItem caminho="ajustesSerie" erro={erros['ajustesSerie']} />
      {ajustes.length === 0 && <p className="texto-secundario">{T.ajustesVazio}</p>}
      {ajustes.map((a, i) => (
        <CartaoAjuste
          key={a.chave}
          a={a}
          i={i}
          ano={ano}
          erros={erros}
          aoMudar={(parcial) => mudar(i, parcial)}
          aoRemover={() => aoMudar(ajustes.filter((_, j) => j !== i))}
        />
      ))}
      <div className="acoes">
        <button
          type="button"
          className="botao botao--secundario"
          disabled={ajustes.length >= MAXIMO_AJUSTES}
          onClick={() => {
            contador += 1;
            aoMudar([...ajustes, ajusteNovo(`novo-${contador}`)]);
          }}
        >
          {T.ajusteAdicionar}
        </button>
      </div>
    </div>
  );
}

function CartaoAjuste({
  a,
  i,
  ano,
  erros,
  aoMudar,
  aoRemover,
}: {
  a: AjusteForm;
  i: number;
  ano: FormPerfil;
  erros: Record<string, string | undefined>;
  aoMudar: (parcial: Partial<AjusteForm>) => void;
  aoRemover: () => void;
}) {
  const p = `ajustesSerie.${i}`;
  const base = idDoCampo(p);
  const nome = a.nome.trim() || T.ajusteSemNome;
  const nivel = OPCOES_NIVEL.find((n) => n.valor === a.nivel)?.rotulo ?? a.nivel;
  const e = (caminho: string) => erros[`${p}.${caminho}`];
  return (
    <section className="cartao perfil-ajuste" aria-labelledby={`${base}-titulo`}>
      <div className="perfil-ajuste__cabecalho">
        <h4 id={`${base}-titulo`}>{T.ajusteResumo(nome, nivel, a.anoDe, a.anoAte)}</h4>
        <button type="button" className="botao botao--secundario" onClick={aoRemover}>
          {T.ajusteRemover(nome)}
        </button>
      </div>
      <ErroDeItem caminho={p} erro={erros[p]} />
      <div className="formulario__grade">
        <Campo
          id={idDoCampo(`${p}.nome`)}
          rotulo={T.ajusteNome}
          tipo="text"
          maxLength={60}
          valor={a.nome}
          aoMudar={(v) => aoMudar({ nome: v })}
          erro={e('nome')}
          obrigatorio
        />
        <CampoSelecao
          id={idDoCampo(`${p}.nivel`)}
          rotulo={T.ajusteNivel}
          valor={a.nivel}
          aoMudar={(v) => aoMudar({ nivel: v as NivelEnsino })}
          opcoes={OPCOES_NIVEL}
          erro={e('nivel')}
        />
        <CampoSelecao
          id={idDoCampo(`${p}.anoDe`)}
          rotulo={T.ajusteAnoDe}
          valor={a.anoDe}
          aoMudar={(v) => aoMudar({ anoDe: v })}
          opcoes={OPCOES_ANO}
          erro={e('anoDe')}
        />
        <CampoSelecao
          id={idDoCampo(`${p}.anoAte`)}
          rotulo={T.ajusteAnoAte}
          valor={a.anoAte}
          aoMudar={(v) => aoMudar({ anoAte: v })}
          opcoes={OPCOES_ANO}
          erro={e('anoAte')}
        />
      </div>

      <div className="perfil-ajuste__itens">
        <ItemHerdavel
          id={`${base}-herda-nota`}
          legenda={T.itemAprovacaoNota}
          proprio={a.aprovacaoNota.proprio}
          aoMudar={(proprio) => aoMudar({ aprovacaoNota: { ...a.aprovacaoNota, proprio } })}
          valorDoAno={ano.aprovacaoNota}
        >
          <Campo
            id={idDoCampo(`${p}.aprovacao.nota`)}
            rotulo={T.notaAprovacao}
            tipo="text"
            modoEntrada="decimal"
            valor={a.aprovacaoNota.valor}
            aoMudar={(valor) => aoMudar({ aprovacaoNota: { ...a.aprovacaoNota, valor } })}
            erro={e('aprovacao.nota')}
          />
        </ItemHerdavel>

        <ItemHerdavel
          id={`${base}-herda-base`}
          legenda={T.itemAprovacaoBase}
          proprio={a.aprovacaoBase.proprio}
          aoMudar={(proprio) => aoMudar({ aprovacaoBase: { ...a.aprovacaoBase, proprio } })}
          valorDoAno={ROTULO_BASE[ano.aprovacaoBase]}
        >
          <CampoSelecao
            id={idDoCampo(`${p}.aprovacao.base`)}
            rotulo={T.baseAprovacao}
            valor={a.aprovacaoBase.valor}
            aoMudar={(v) =>
              aoMudar({ aprovacaoBase: { ...a.aprovacaoBase, valor: v as BaseAprovacao } })
            }
            opcoes={OPCOES_BASE}
            erro={e('aprovacao.base')}
          />
        </ItemHerdavel>

        <ItemHerdavel
          id={`${base}-herda-reprova`}
          legenda={T.itemPermiteReprovacao}
          proprio={a.permiteReprovacao.proprio}
          aoMudar={(proprio) => aoMudar({ permiteReprovacao: { ...a.permiteReprovacao, proprio } })}
          valorDoAno={ano.permiteReprovacao ? T.sim : T.nao}
        >
          <CampoSelecao
            id={idDoCampo(`${p}.aprovacao.permiteReprovacao`)}
            rotulo={T.permiteReprovacao}
            valor={a.permiteReprovacao.valor ? 'sim' : 'nao'}
            aoMudar={(v) =>
              aoMudar({ permiteReprovacao: { ...a.permiteReprovacao, valor: v === 'sim' } })
            }
            opcoes={OPCOES_SIM_NAO}
            erro={e('aprovacao.permiteReprovacao')}
          />
        </ItemHerdavel>

        <ItemHerdavel
          id={`${base}-herda-forma`}
          legenda={T.itemExpressaoForma}
          proprio={a.expressaoForma.proprio}
          aoMudar={(proprio) => aoMudar({ expressaoForma: { ...a.expressaoForma, proprio } })}
          valorDoAno={ROTULO_FORMA[ano.expressaoForma]}
        >
          <CampoSelecao
            id={idDoCampo(`${p}.expressao.forma`)}
            rotulo={T.expressaoForma}
            valor={a.expressaoForma.valor}
            aoMudar={(v) =>
              aoMudar({ expressaoForma: { ...a.expressaoForma, valor: v as FormaExpressao } })
            }
            opcoes={OPCOES_FORMA}
            erro={e('expressao.forma')}
          />
        </ItemHerdavel>

        <ItemHerdavel
          id={`${base}-herda-conceitos`}
          legenda={T.itemConceitos}
          proprio={a.conceitos.proprio}
          aoMudar={(proprio) => aoMudar({ conceitos: { ...a.conceitos, proprio } })}
        >
          <ErroDeItem caminho={`${p}.expressao.conceitos`} erro={e('expressao.conceitos')} />
          {a.conceitos.valor.length === 0 && (
            <p className="texto-secundario">{T.conceitosProprioVazio}</p>
          )}
          <ListaConceitos
            caminho={`${p}.expressao.conceitos`}
            conceitos={a.conceitos.valor}
            aoMudar={(valor) => aoMudar({ conceitos: { ...a.conceitos, valor } })}
            erros={erros}
            primeiraNota={ano.escalaMinima}
          />
        </ItemHerdavel>

        <ItemHerdavel
          id={`${base}-herda-modo`}
          legenda={T.itemAjusteModo}
          proprio={a.ajusteModo.proprio}
          aoMudar={(proprio) => aoMudar({ ajusteModo: { ...a.ajusteModo, proprio } })}
          valorDoAno={ROTULO_MODO[ano.ajusteModo]}
        >
          <CampoSelecao
            id={idDoCampo(`${p}.ajusteNotaFinal.modo`)}
            rotulo={T.ajusteModo}
            valor={a.ajusteModo.valor}
            aoMudar={(v) =>
              aoMudar({ ajusteModo: { ...a.ajusteModo, valor: v as ModoAjusteNotaFinal } })
            }
            opcoes={OPCOES_MODO}
            erro={e('ajusteNotaFinal.modo')}
          />
          {a.ajusteModo.valor === 'limitado' && (
            <Campo
              id={idDoCampo(`${p}.ajusteNotaFinal.limite`)}
              rotulo={T.ajusteLimite}
              tipo="text"
              modoEntrada="decimal"
              valor={a.ajusteLimite}
              aoMudar={(v) => aoMudar({ ajusteLimite: v })}
              erro={e('ajusteNotaFinal.limite')}
            />
          )}
        </ItemHerdavel>
      </div>
    </section>
  );
}
