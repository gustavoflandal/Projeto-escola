import { useId, useState } from 'react';
import {
  ACOES_CONFIGURAVEIS,
  ehConflitoDeConfiguracao,
  gravarConfiguracaoAuditoria,
  obterConfiguracaoAuditoria,
  type AcaoConfiguravel,
  type CelulaConfiguracao,
  type ConfiguracaoAuditoria,
  type TelaConfiguracao,
} from '../../api/auditoria';
import { mensagemDoErro } from '../../api/erros';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { Tabela } from '../../componentes/dados/Tabela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { Campo } from '../../componentes/formulario/Campo';
import { AvisoErro } from '../../componentes/formulario/Partes';
import { ROTULO_ACAO, TEXTOS_AUDITORIA as T } from '../../auditoria/textos';
import '../../auditoria/Auditoria.css';
import { formatarMomento } from '../../util/formato';
import { EstadoDados } from './EstadoDados';
import { StatusAcao } from './StatusAcao';

const chaveCelula = (tela: string, acao: AcaoConfiguravel) => `${tela}|${acao}`;

type Ligados = Record<string, boolean>;

/** Valores atuais de todas as células configuráveis (as obrigatórias não entram). */
function ligadosDe(cfg: ConfiguracaoAuditoria): Ligados {
  const mapa: Ligados = {};
  for (const grupo of cfg.grupos) {
    for (const tela of grupo.telas) {
      for (const c of tela.celulas) {
        if (c.disponivel && !c.obrigatorio) mapa[chaveCelula(tela.codigo, c.acao)] = c.ligado;
      }
    }
  }
  return mapa;
}

/** Administração › Auditoria: matriz tela × ação e retenção dos acessos (contrato M7b, 9.1). */
export function MatrizAuditoria({ somenteLeitura }: { somenteLeitura: boolean }) {
  const recurso = useRecurso('auditoria:configuracao', obterConfiguracaoAuditoria);
  const [salva, setSalva] = useState('');
  const cfg = recurso.dados;

  return (
    <section className="secao" aria-labelledby="titulo-auditoria">
      <h2 id="titulo-auditoria">{T.matrizTitulo}</h2>
      <p className="admin-apoio">{T.matrizIntro}</p>
      <StatusAcao texto={salva} />
      <EstadoDados
        carregando={recurso.carregando}
        erro={recurso.erro ? mensagemDoErro(recurso.erro) : null}
        aoTentarDeNovo={recurso.recarregar}
        vazio={!cfg}
        textoVazio="A configuração da auditoria não está disponível no momento."
      />
      {cfg && (
        <FormularioMatriz
          key={`${cfg.versao}:${cfg.alteradoEm ?? ''}`}
          cfg={cfg}
          somenteLeitura={somenteLeitura}
          aoSalvar={(nova) => {
            recurso.substituir(nova);
            setSalva(T.salva);
          }}
          aoRecarregar={() => {
            setSalva('');
            recurso.recarregar();
          }}
        />
      )}
    </section>
  );
}

function FormularioMatriz({
  cfg,
  somenteLeitura,
  aoSalvar,
  aoRecarregar,
}: {
  cfg: ConfiguracaoAuditoria;
  somenteLeitura: boolean;
  aoSalvar: (nova: ConfiguracaoAuditoria) => void;
  aoRecarregar: () => void;
}) {
  const original = ligadosDe(cfg);
  const [ligados, setLigados] = useState<Ligados>(original);
  const [retencao, setRetencao] = useState(String(cfg.retencaoAcessoMeses));
  const [erro, setErro] = useState('');
  const [conflito, setConflito] = useState(false);
  const idRetencao = useId();
  const idErroGeral = useId();

  const meses = /^\d+$/.test(retencao.trim()) ? Number(retencao.trim()) : NaN;
  const retencaoValida = Number.isInteger(meses) && meses >= 1 && meses <= 60;
  const erroRetencao = retencaoValida ? undefined : T.retencaoInvalida;

  const ligadasAgora = Object.keys(original).filter((k) => ligados[k] && !original[k]).length;
  const desligadasAgora = Object.keys(original).filter((k) => !ligados[k] && original[k]).length;
  const mudouRetencao = retencaoValida && meses !== cfg.retencaoAcessoMeses;
  const mudou = ligadasAgora + desligadasAgora > 0 || mudouRetencao;
  const reduziu = mudouRetencao && meses < cfg.retencaoAcessoMeses;

  function alternar(tela: string, acao: AcaoConfiguravel, valor: boolean) {
    setLigados((atuais) => ({ ...atuais, [chaveCelula(tela, acao)]: valor }));
  }

  function restaurarPadrao() {
    const padroes: Ligados = {};
    for (const grupo of cfg.grupos) {
      for (const tela of grupo.telas) {
        for (const c of tela.celulas) {
          if (c.disponivel && !c.obrigatorio) padroes[chaveCelula(tela.codigo, c.acao)] = c.padrao;
        }
      }
    }
    setLigados(padroes);
  }

  async function salvar(): Promise<boolean> {
    setErro('');
    if (!retencaoValida) {
      setErro(T.retencaoInvalida);
      return true;
    }
    try {
      const nova = await gravarConfiguracaoAuditoria({
        versao: cfg.versao,
        retencaoAcessoMeses: meses,
        celulas: Object.entries(ligados).map(([chave, ligado]) => {
          const [tela = '', acao = ''] = chave.split('|');
          return { tela, acao: acao as AcaoConfiguravel, ligado };
        }),
      });
      aoSalvar(nova);
      return true;
    } catch (causa) {
      if (ehConflitoDeConfiguracao(causa)) setConflito(true);
      else setErro(mensagemDoErro(causa));
      return true;
    }
  }

  const resumo = T.resumoMudanca(
    ligadasAgora,
    desligadasAgora,
    mudouRetencao ? T.resumoRetencao(cfg.retencaoAcessoMeses, meses) : null,
  );

  return (
    <div className="auditoria-matriz-area">
      {conflito && (
        <div className="aviso aviso--atencao auditoria-conflito" role="alert">
          <p>{T.conflito}</p>
          <button type="button" className="botao botao--secundario" onClick={aoRecarregar}>
            {T.recarregar}
          </button>
        </div>
      )}
      {erro && <AvisoErro id={idErroGeral}>{erro}</AvisoErro>}

      <Tabela
        legenda={T.matrizLegenda}
        legendaOculta
        className="tabela--cabecalho-fixo auditoria-matriz"
      >
        <thead>
          <tr>
            <th scope="col">{T.colunaTela}</th>
            {ACOES_CONFIGURAVEIS.map((acao) => (
              <th key={acao} scope="col" className="centro">
                {ROTULO_ACAO[acao]}
              </th>
            ))}
          </tr>
        </thead>
        {cfg.grupos.map((grupo) => (
          <tbody key={grupo.rotulo}>
            <tr className="auditoria-matriz__grupo">
              <th scope="rowgroup" colSpan={ACOES_CONFIGURAVEIS.length + 1}>
                {grupo.rotulo}
              </th>
            </tr>
            {grupo.telas.map((tela) => (
              <LinhaTela
                key={tela.codigo}
                tela={tela}
                ligados={ligados}
                somenteLeitura={somenteLeitura}
                aoAlternar={alternar}
              />
            ))}
          </tbody>
        ))}
      </Tabela>

      <div className="auditoria-retencao">
        {somenteLeitura ? (
          <p>{T.retencaoLeitura(cfg.retencaoAcessoMeses)}</p>
        ) : (
          <Campo
            id={idRetencao}
            rotulo={T.retencaoRotulo}
            tipo="text"
            modoEntrada="numeric"
            maxLength={2}
            valor={retencao}
            aoMudar={setRetencao}
            erro={erroRetencao}
            ajuda={T.retencaoAjuda}
            className="auditoria-retencao__campo"
          />
        )}
      </div>

      <p className="texto-secundario" role="status">
        {cfg.alteradoPor && cfg.alteradoEm
          ? T.alteradaPor(cfg.alteradoPor.nome, formatarMomento(cfg.alteradoEm))
          : T.nuncaAlterada}
      </p>

      {somenteLeitura ? (
        <p className="aviso aviso--info">{T.leituraNota}</p>
      ) : (
        <div className="acoes">
          {mudou && retencaoValida ? (
            <Confirmacao
              rotulo={T.salvar}
              pergunta={
                <>
                  {resumo}.{reduziu && <> {T.avisoReducao(meses)}</>}
                </>
              }
              textoConfirmar={T.confirmarSalvar}
              textoConfirmando={T.salvando}
              aoConfirmar={salvar}
              idBotao="auditoria-salvar"
            />
          ) : (
            <button
              type="button"
              id="auditoria-salvar"
              className="botao botao--secundario"
              aria-disabled="true"
              aria-describedby="auditoria-sem-mudanca"
            >
              {T.salvar}
            </button>
          )}
          <button type="button" className="botao botao--secundario" onClick={restaurarPadrao}>
            {T.restaurarPadrao}
          </button>
          {!mudou && (
            <span id="auditoria-sem-mudanca" className="texto-secundario">
              {T.semMudanca}
            </span>
          )}
        </div>
      )}
    </div>
  );
}

function LinhaTela({
  tela,
  ligados,
  somenteLeitura,
  aoAlternar,
}: {
  tela: TelaConfiguracao;
  ligados: Ligados;
  somenteLeitura: boolean;
  aoAlternar: (tela: string, acao: AcaoConfiguravel, valor: boolean) => void;
}) {
  return (
    <tr>
      <th scope="row" className="auditoria-matriz__tela">
        {tela.rotulo}
        {tela.nota && <span className="auditoria-matriz__nota">{tela.nota}</span>}
      </th>
      {tela.celulas.map((celula) => (
        <td key={celula.acao} className="centro">
          <Celula
            tela={tela}
            celula={celula}
            ligado={ligados[chaveCelula(tela.codigo, celula.acao)] ?? false}
            somenteLeitura={somenteLeitura}
            aoAlternar={(valor) => aoAlternar(tela.codigo, celula.acao, valor)}
          />
        </td>
      ))}
    </tr>
  );
}

function Celula({
  tela,
  celula,
  ligado,
  somenteLeitura,
  aoAlternar,
}: {
  tela: TelaConfiguracao;
  celula: CelulaConfiguracao;
  ligado: boolean;
  somenteLeitura: boolean;
  aoAlternar: (valor: boolean) => void;
}) {
  const idMotivo = useId();
  const [aberto, setAberto] = useState(false);
  const acao = ROTULO_ACAO[celula.acao];

  if (!celula.disponivel) {
    return (
      <>
        <span aria-hidden="true">—</span>
        <span className="so-leitor">{T.naoSeAplica}</span>
      </>
    );
  }

  if (celula.obrigatorio) {
    return (
      <div className="auditoria-celula auditoria-celula--obrigatoria">
        <span className="auditoria-celula__estado">
          <input
            type="checkbox"
            checked
            disabled
            aria-label={T.rotuloCelulaObrigatoria(acao, tela.rotulo)}
            aria-describedby={idMotivo}
          />
          <svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" className="auditoria-cadeado">
            <rect x="3" y="7" width="10" height="7" rx="1" fill="currentColor" />
            <path d="M5 7V5a3 3 0 0 1 6 0v2" fill="none" stroke="currentColor" strokeWidth="1.5" />
          </svg>
          <span>{T.obrigatorio}</span>
        </span>
        <button
          type="button"
          className="botao botao--link auditoria-celula__porque"
          aria-expanded={aberto}
          onClick={() => setAberto((v) => !v)}
        >
          {T.porQue}
        </button>
        <span id={idMotivo} className={aberto ? 'auditoria-motivo' : 'so-leitor'}>
          {celula.motivo ?? T.matrizIntro}
        </span>
      </div>
    );
  }

  return (
    <label className="marcacao auditoria-celula">
      <input
        type="checkbox"
        checked={ligado}
        disabled={somenteLeitura}
        aria-label={T.rotuloCelula(acao, tela.rotulo)}
        onChange={(e) => aoAlternar(e.target.checked)}
      />
      <span>{ligado ? T.registrar : T.naoRegistrar}</span>
    </label>
  );
}
