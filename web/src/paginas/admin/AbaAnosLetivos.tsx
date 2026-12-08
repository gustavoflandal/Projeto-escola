import { useRef, useState, type FormEvent } from 'react';
import { alterarPeriodos, criarAnoLetivo, listarAnosLetivos } from '../../api/estrutura';
import { mensagemDoErro } from '../../api/erros';
import { listarModelosPerfil } from '../../api/perfilAvaliacao';
import type { AnoLetivo, DadosPeriodo, NumeroPeriodo } from '../../api/tipos';
import { Tabela } from '../../componentes/dados/Tabela';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { Campo, CampoSelecao } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario, type ErrosCampos } from '../../componentes/formulario/useFormulario';
import { dataValida, formatarData, lerInteiro } from '../../util/formato';
import { EstadoDados } from './EstadoDados';
import { StatusAcao } from './StatusAcao';
import { TEXTOS_ANOS } from './textosM8';

type Edicao = { modo: 'novo' } | { modo: 'editar'; ano: AnoLetivo } | null;

/** Até seis períodos por ano (M8, 10.3). */
const NUMEROS: readonly NumeroPeriodo[] = [1, 2, 3, 4, 5, 6];
/** Quantidade sugerida (modelo Brasil). */
const PERIODOS_SUGERIDOS = 4;
const OPCOES_QUANTIDADE = [2, 3, 4, 5, 6].map((n) => ({ valor: String(n), rotulo: String(n) }));

/** Aba Anos letivos (H-104, M8): ano, modelo do perfil e de 2 a 6 períodos, com dias previstos. */
export function AbaAnosLetivos({ somenteLeitura }: { somenteLeitura: boolean }) {
  const recurso = useRecurso('anos-letivos', listarAnosLetivos);
  const [edicao, setEdicao] = useState<Edicao>(null);
  const [status, setStatus] = useState('');
  const refStatus = useRef<HTMLParagraphElement>(null);
  const foco = useDevolverFoco('titulo-anos');
  const anos = recurso.dados ?? [];

  return (
    <section className="secao" aria-labelledby="titulo-anos">
      <div className="secao__cabecalho">
        <h2 id="titulo-anos" tabIndex={-1}>
          Anos letivos
        </h2>
        {!somenteLeitura && edicao === null && (
          <button
            type="button"
            className="botao botao--primario"
            id="ano-letivo-novo"
            onClick={(e) => {
              foco.lembrar(e.currentTarget);
              setEdicao({ modo: 'novo' });
            }}
          >
            Novo ano letivo
          </button>
        )}
      </div>
      <StatusAcao ref={refStatus} texto={status} />

      {edicao && (
        <FormAnoLetivo
          key={edicao.modo === 'editar' ? edicao.ano.id : 'novo'}
          ano={edicao.modo === 'editar' ? edicao.ano : null}
          aoCancelar={() => foco.fechar(() => setEdicao(null))}
          aoSalvar={(salvo) => {
            recurso.recarregar();
            foco.fechar(() => {
              setEdicao(null);
              setStatus(`Ano letivo ${salvo.ano} salvo.`);
            });
          }}
        />
      )}

      <EstadoDados
        carregando={recurso.carregando}
        erro={recurso.erro ? mensagemDoErro(recurso.erro) : null}
        aoTentarDeNovo={recurso.recarregar}
        vazio={anos.length === 0}
        tituloVazio="Nenhum ano letivo"
        textoVazio="Nenhum ano letivo cadastrado. Cadastre o ano com os períodos para poder criar as turmas."
        acaoVazio={
          !somenteLeitura && edicao === null ? (
            <button
              type="button"
              className="botao botao--primario"
              onClick={(e) => {
                foco.lembrar(e.currentTarget);
                setEdicao({ modo: 'novo' });
              }}
            >
              Novo ano letivo
            </button>
          ) : undefined
        }
      />
      {anos.map((ano) => {
        const total = ano.periodos.length;
        return (
          <div key={ano.id} className="admin-ano">
            <Tabela legenda={`Ano letivo ${ano.ano}`} className="tabela--zebra">
              <thead>
                <tr>
                  <th scope="col">{total === PERIODOS_SUGERIDOS ? 'Bimestre' : 'Período'}</th>
                  <th scope="col">Início</th>
                  <th scope="col">Fim</th>
                  <th scope="col" className="numero">
                    Dias letivos previstos
                  </th>
                </tr>
              </thead>
              <tbody>
                {[...ano.periodos]
                  .sort((a, b) => a.numero - b.numero)
                  .map((b) => (
                    <tr key={b.id}>
                      <th scope="row">{TEXTOS_ANOS.ordinal(b.numero, total)}</th>
                      <td>{formatarData(b.inicio)}</td>
                      <td>{formatarData(b.fim)}</td>
                      <td className="numero">{b.diasPrevistos ?? '—'}</td>
                    </tr>
                  ))}
              </tbody>
            </Tabela>
            {!somenteLeitura && edicao === null && (
              <div className="acoes acoes--fim">
                <button
                  type="button"
                  className="botao botao--secundario"
                  id={`ano-letivo-editar-${ano.id}`}
                  onClick={(e) => {
                    foco.lembrar(e.currentTarget);
                    setEdicao({ modo: 'editar', ano });
                  }}
                >
                  Editar {total === PERIODOS_SUGERIDOS ? 'bimestres' : 'períodos'} de {ano.ano}
                </button>
              </div>
            )}
          </div>
        );
      })}
    </section>
  );
}

type CampoPeriodo = `b${NumeroPeriodo}${'Inicio' | 'Fim' | 'Dias'}`;
type CampoAno = 'ano' | 'modelo' | 'quantidade' | CampoPeriodo;
const CAMPOS = Object.fromEntries([
  ['ano', 'ano-letivo-ano'],
  ['modelo', 'ano-letivo-modelo'],
  ['quantidade', 'periodos-quantidade'],
  ...NUMEROS.flatMap((n) => [
    [`b${n}Inicio`, `periodo-${n}-inicio`],
    [`b${n}Fim`, `periodo-${n}-fim`],
    [`b${n}Dias`, `periodo-${n}-dias`],
  ]),
]) as Record<CampoAno, string>;

// Chaves de `campos` do 422 PERIODOS_INVALIDOS (contrato M1): periodos.N.inicio|fim|diasPrevistos.
const APELIDOS_SERVIDOR = Object.fromEntries([
  ['modelo', 'modelo'],
  ['periodos', 'quantidade'],
  ['periodos.quantidade', 'quantidade'],
  ...NUMEROS.flatMap((n) => [
    [`periodos.${n}.inicio`, `b${n}Inicio`],
    [`periodos.${n}.fim`, `b${n}Fim`],
    [`periodos.${n}.diasPrevistos`, `b${n}Dias`],
  ]),
]) as Record<string, CampoAno>;

// Mudar a quantidade com o perfil travado (PERFIL_TRAVADO) ou remover período em uso
// (PERIODO_EM_USO) são 422 sem `campos`: o aviso vai para o campo da quantidade (M8, 10.3).
const CODIGOS_SERVIDOR: Partial<Record<string, CampoAno>> = {
  ANO_LETIVO_DUPLICADO: 'ano',
  MODELO_INVALIDO: 'modelo',
  PERFIL_TRAVADO: 'quantidade',
  PERIODO_EM_USO: 'quantidade',
};

interface LinhaPeriodo {
  inicio: string;
  fim: string;
  dias: string;
}

const linhaVazia = (): LinhaPeriodo => ({ inicio: '', fim: '', dias: '' });

function FormAnoLetivo({
  ano,
  aoCancelar,
  aoSalvar,
}: {
  ano: AnoLetivo | null;
  aoCancelar: () => void;
  aoSalvar: (a: AnoLetivo) => void;
}) {
  const f = useFormulario<CampoAno>(CAMPOS);
  const [numeroAno, setNumeroAno] = useState(ano ? String(ano.ano) : '');
  // Os modelos só importam na criação: o modelo de um ano existente não se troca aqui.
  const modelos = useRecurso(ano ? null : 'modelos-perfil', listarModelosPerfil);
  const [modeloEscolhido, setModeloEscolhido] = useState('');
  const modelo = modeloEscolhido || modelos.dados?.[0]?.codigo || '';
  const [linhas, setLinhas] = useState<LinhaPeriodo[]>(() => {
    if (!ano) return Array.from({ length: PERIODOS_SUGERIDOS }, linhaVazia);
    return [...ano.periodos]
      .sort((a, b) => a.numero - b.numero)
      .map((b) => ({
        inicio: b.inicio,
        fim: b.fim,
        dias: b.diasPrevistos === null ? '' : String(b.diasPrevistos),
      }));
  });
  const total = linhas.length;
  const nomePeriodo = TEXTOS_ANOS.nomePeriodo(total);

  function mudar(indice: number, campo: keyof LinhaPeriodo, valor: string) {
    setLinhas((atuais) => atuais.map((l, i) => (i === indice ? { ...l, [campo]: valor } : l)));
  }

  function mudarQuantidade(valor: string) {
    const nova = Number(valor);
    setLinhas((atuais) => Array.from({ length: nova }, (_, i) => atuais[i] ?? linhaVazia()));
  }

  function validar(): ErrosCampos<CampoAno> {
    const erros: ErrosCampos<CampoAno> = {};
    const valorAno = lerInteiro(numeroAno);
    if (!ano && (valorAno === null || valorAno < 2000 || valorAno > 2100)) {
      erros.ano = 'Informe o ano com quatro dígitos, por exemplo 2027.';
    }
    const anoReferencia = ano?.ano ?? valorAno;
    let fimAnterior = '';
    linhas.forEach((l, i) => {
      const n = NUMEROS[i] as NumeroPeriodo;
      if (!dataValida(l.inicio)) erros[`b${n}Inicio`] = 'Informe a data de início.';
      else if (anoReferencia && !l.inicio.startsWith(`${anoReferencia}-`)) {
        erros[`b${n}Inicio`] = `A data precisa ser de ${anoReferencia}.`;
      } else if (fimAnterior && l.inicio <= fimAnterior) {
        erros[`b${n}Inicio`] = `O ${nomePeriodo} precisa começar depois do fim do anterior.`;
      }
      if (!dataValida(l.fim)) erros[`b${n}Fim`] = 'Informe a data de fim.';
      else if (anoReferencia && !l.fim.startsWith(`${anoReferencia}-`)) {
        erros[`b${n}Fim`] = `A data precisa ser de ${anoReferencia}.`;
      } else if (dataValida(l.inicio) && l.fim < l.inicio) {
        erros[`b${n}Fim`] = 'O fim não pode ser antes do início.';
      }
      if (l.dias.trim() !== '') {
        const dias = lerInteiro(l.dias);
        if (dias === null || dias > 200) {
          erros[`b${n}Dias`] = 'Informe um número inteiro de 0 a 200, ou deixe em branco.';
        }
      }
      fimAnterior = l.fim;
    });
    return erros;
  }

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar,
      porCodigo: CODIGOS_SERVIDOR,
      apelidos: APELIDOS_SERVIDOR,
      acao: async () => {
        // Sem `peso`: o backend recusa o campo no PUT de anos letivos (o peso é do perfil).
        const periodos: DadosPeriodo[] = linhas.map((l, i) => ({
          numero: NUMEROS[i] as NumeroPeriodo,
          inicio: l.inicio,
          fim: l.fim,
          diasPrevistos: l.dias.trim() === '' ? null : lerInteiro(l.dias),
        }));
        const salvo = ano
          ? await alterarPeriodos(ano.id, periodos)
          : await criarAnoLetivo({
              ano: lerInteiro(numeroAno) ?? 0,
              ...(modelo ? { modelo } : {}),
              periodos,
            });
        aoSalvar(salvo);
      },
    });
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="form-ano-titulo"
    >
      <h3 id="form-ano-titulo">
        {ano
          ? `${total === PERIODOS_SUGERIDOS ? 'Bimestres' : 'Períodos'} de ${ano.ano}`
          : 'Novo ano letivo'}
      </h3>
      <p className="admin-apoio">
        Os períodos precisam estar em ordem, sem sobreposição e dentro do ano. Os dias previstos
        servem para conferir o calendário de cada turma. {TEXTOS_ANOS.pesoNoPerfil}
      </p>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="formulario__grade">
        {!ano && (
          <Campo
            id="ano-letivo-ano"
            rotulo="Ano"
            tipo="text"
            modoEntrada="numeric"
            maxLength={4}
            valor={numeroAno}
            aoMudar={setNumeroAno}
            erro={f.erros.ano}
            obrigatorio
            focoInicial
          />
        )}
        {!ano && (
          <CampoSelecao
            id="ano-letivo-modelo"
            rotulo={TEXTOS_ANOS.modelo}
            valor={modelo}
            aoMudar={setModeloEscolhido}
            opcoes={(modelos.dados ?? []).map((m) => ({
              valor: m.codigo,
              rotulo: m.aConfirmar ? `${m.nome} (${TEXTOS_ANOS.modeloAConfirmar})` : m.nome,
            }))}
            erro={f.erros.modelo}
            ajuda={modelos.erro ? TEXTOS_ANOS.modeloIndisponivel : TEXTOS_ANOS.modeloAjuda}
          />
        )}
        <CampoSelecao
          id="periodos-quantidade"
          rotulo={TEXTOS_ANOS.quantidade}
          valor={String(total)}
          aoMudar={mudarQuantidade}
          opcoes={OPCOES_QUANTIDADE}
          erro={f.erros.quantidade}
          ajuda={TEXTOS_ANOS.quantidadeAjuda}
          obrigatorio
        />
      </div>
      {linhas.map((l, i) => {
        const n = NUMEROS[i] as NumeroPeriodo;
        const ordinal = TEXTOS_ANOS.ordinal(n, total);
        return (
          <fieldset key={n} className="grupo-opcoes">
            <legend className="grupo-opcoes__legenda">{ordinal}</legend>
            <div className="formulario__grade">
              <Campo
                id={`periodo-${n}-inicio`}
                rotulo={`Início do ${ordinal}`}
                tipo="date"
                valor={l.inicio}
                aoMudar={(v) => mudar(i, 'inicio', v)}
                erro={f.erros[`b${n}Inicio`]}
                obrigatorio
                focoInicial={Boolean(ano) && i === 0}
              />
              <Campo
                id={`periodo-${n}-fim`}
                rotulo={`Fim do ${ordinal}`}
                tipo="date"
                valor={l.fim}
                aoMudar={(v) => mudar(i, 'fim', v)}
                erro={f.erros[`b${n}Fim`]}
                obrigatorio
              />
              <Campo
                id={`periodo-${n}-dias`}
                rotulo={`Dias previstos no ${ordinal}`}
                tipo="text"
                modoEntrada="numeric"
                valor={l.dias}
                aoMudar={(v) => mudar(i, 'dias', v)}
                erro={f.erros[`b${n}Dias`]}
              />
            </div>
          </fieldset>
        );
      })}
      <div className="formulario__rodape acoes--fim">
        <BotaoEnviar enviando={f.enviando} texto="Salvar" textoEnviando="Salvando…" />
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}
