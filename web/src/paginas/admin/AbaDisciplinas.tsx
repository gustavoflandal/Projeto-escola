import { useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import { alterarDisciplina, criarDisciplina, listarDisciplinas } from '../../api/estrutura';
import { mensagemDoErro } from '../../api/erros';
import type { Disciplina } from '../../api/tipos';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { Tabela } from '../../componentes/dados/Tabela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CaixaMarcacao, Campo } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario, type ErrosCampos } from '../../componentes/formulario/useFormulario';
import { lerInteiro } from '../../util/formato';
import { EstadoDados } from './EstadoDados';
import { StatusAcao } from './StatusAcao';

type Edicao = { modo: 'nova' } | { modo: 'editar'; disciplina: Disciplina } | null;

/** Aba Disciplinas (H-102): catálogo de disciplinas da escola. */
export function AbaDisciplinas({ somenteLeitura }: { somenteLeitura: boolean }) {
  const [incluirInativas, setIncluirInativas] = useState(false);
  const recurso = useRecurso(`disciplinas:${incluirInativas}`, () =>
    listarDisciplinas(incluirInativas),
  );
  const [edicao, setEdicao] = useState<Edicao>(null);
  const [status, setStatus] = useState('');
  const [erroAcao, setErroAcao] = useState<string | null>(null);
  const [reativandoId, setReativandoId] = useState<string | null>(null);
  const refStatus = useRef<HTMLParagraphElement>(null);
  const refErro = useRef<HTMLParagraphElement>(null);
  const foco = useDevolverFoco('titulo-disciplinas');
  const disciplinas = recurso.dados ?? [];

  function anunciar(texto: string) {
    flushSync(() => {
      setStatus(texto);
      setErroAcao(null);
    });
    refStatus.current?.focus();
  }

  async function alternarAtiva(disciplina: Disciplina): Promise<boolean> {
    setReativandoId(disciplina.id);
    try {
      await alterarDisciplina(disciplina.id, { ativa: !disciplina.ativa });
      recurso.recarregar();
      anunciar(
        disciplina.ativa
          ? `Disciplina ${disciplina.nome} desativada.`
          : `Disciplina ${disciplina.nome} reativada.`,
      );
      return true;
    } catch (erro) {
      flushSync(() => setErroAcao(mensagemDoErro(erro)));
      refErro.current?.focus();
      return false;
    } finally {
      setReativandoId(null);
    }
  }

  return (
    <section className="secao" aria-labelledby="titulo-disciplinas">
      <div className="secao__cabecalho">
        <h2 id="titulo-disciplinas" tabIndex={-1}>
          Disciplinas
        </h2>
        {!somenteLeitura && edicao === null && (
          <button
            type="button"
            className="botao botao--primario"
            id="disciplina-nova"
            onClick={(e) => {
              foco.lembrar(e.currentTarget);
              setEdicao({ modo: 'nova' });
            }}
          >
            Nova disciplina
          </button>
        )}
      </div>

      <StatusAcao ref={refStatus} texto={status} />
      {erroAcao && (
        <p ref={refErro} className="aviso aviso--erro" role="alert" tabIndex={-1}>
          {erroAcao}
        </p>
      )}

      {edicao && (
        <FormDisciplina
          key={edicao.modo === 'editar' ? edicao.disciplina.id : 'nova'}
          disciplina={edicao.modo === 'editar' ? edicao.disciplina : null}
          proximaOrdem={Math.max(0, ...disciplinas.map((d) => d.ordem)) + 1}
          aoCancelar={() => foco.fechar(() => setEdicao(null))}
          aoSalvar={(salva) => {
            recurso.recarregar();
            foco.fechar(() => {
              setEdicao(null);
              setStatus(`Disciplina ${salva.nome} salva.`);
              setErroAcao(null);
            });
          }}
        />
      )}

      <CaixaMarcacao
        id="disciplinas-inativas"
        rotulo="Mostrar disciplinas inativas"
        marcado={incluirInativas}
        aoMudar={setIncluirInativas}
      />

      <EstadoDados
        carregando={recurso.carregando}
        erro={recurso.erro ? mensagemDoErro(recurso.erro) : null}
        aoTentarDeNovo={recurso.recarregar}
        vazio={disciplinas.length === 0}
        tituloVazio="Nenhuma disciplina por aqui"
        textoVazio={
          incluirInativas
            ? 'Nenhuma disciplina cadastrada.'
            : 'Nenhuma disciplina ativa cadastrada. Cadastre a primeira para montar as turmas.'
        }
        acaoVazio={
          !somenteLeitura && edicao === null ? (
            <button
              type="button"
              className="botao botao--primario"
              onClick={(e) => {
                foco.lembrar(e.currentTarget);
                setEdicao({ modo: 'nova' });
              }}
            >
              Nova disciplina
            </button>
          ) : undefined
        }
      />
      {disciplinas.length > 0 && (
        <Tabela
          legenda="Disciplinas da escola, na ordem do boletim"
          legendaOculta
          className="tabela--zebra"
        >
          <thead>
            <tr>
              <th scope="col" className="numero">
                Ordem
              </th>
              <th scope="col">Disciplina</th>
              <th scope="col">Área do conhecimento</th>
              <th scope="col">Situação</th>
              {!somenteLeitura && (
                <th scope="col" className="admin-col-acoes">
                  Ações
                </th>
              )}
            </tr>
          </thead>
          <tbody>
            {disciplinas.map((d) => (
              <tr key={d.id} className={d.ativa ? undefined : 'tabela__linha--inativa'}>
                <td className="numero">{d.ordem}</td>
                <th scope="row">{d.nome}</th>
                <td>{d.areaConhecimento || '—'}</td>
                <td>{d.ativa ? 'Ativa' : 'Inativa'}</td>
                {!somenteLeitura && (
                  <td className="tabela__acoes">
                    <div className="acoes acoes--fim">
                      <button
                        type="button"
                        className="botao botao--secundario"
                        id={`disciplina-editar-${d.id}`}
                        aria-label={`Editar ${d.nome}`}
                        onClick={(e) => {
                          foco.lembrar(e.currentTarget);
                          setEdicao({ modo: 'editar', disciplina: d });
                        }}
                      >
                        Editar
                      </button>
                      {d.ativa ? (
                        <Confirmacao
                          rotulo="Desativar"
                          rotuloAcessivel={`Desativar ${d.nome}`}
                          pergunta={`Desativar ${d.nome}? Ela deixa de aparecer para novas turmas; o histórico é mantido.`}
                          textoConfirmar="Desativar"
                          textoConfirmando="Desativando…"
                          variante="perigo"
                          aoConfirmar={() => alternarAtiva(d)}
                        />
                      ) : (
                        <button
                          type="button"
                          className="botao botao--secundario"
                          aria-label={`Reativar ${d.nome}`}
                          aria-disabled={reativandoId === d.id ? true : undefined}
                          onClick={() => {
                            if (reativandoId) return;
                            void alternarAtiva(d);
                          }}
                        >
                          {reativandoId === d.id ? 'Reativando…' : 'Reativar'}
                        </button>
                      )}
                    </div>
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </Tabela>
      )}
    </section>
  );
}

type CampoDisciplina = 'nome' | 'areaConhecimento' | 'ordem';
const CAMPOS: Record<CampoDisciplina, string> = {
  nome: 'disciplina-nome',
  areaConhecimento: 'disciplina-area',
  ordem: 'disciplina-ordem',
};

function FormDisciplina({
  disciplina,
  proximaOrdem,
  aoCancelar,
  aoSalvar,
}: {
  disciplina: Disciplina | null;
  proximaOrdem: number;
  aoCancelar: () => void;
  aoSalvar: (d: Disciplina) => void;
}) {
  const f = useFormulario<CampoDisciplina>(CAMPOS);
  const [nome, setNome] = useState(disciplina?.nome ?? '');
  const [area, setArea] = useState(disciplina?.areaConhecimento ?? '');
  const [ordem, setOrdem] = useState(String(disciplina?.ordem ?? proximaOrdem));
  const titulo = disciplina ? `Editar ${disciplina.nome}` : 'Nova disciplina';

  function validar(): ErrosCampos<CampoDisciplina> {
    const erros: ErrosCampos<CampoDisciplina> = {};
    if (nome.trim() === '') erros.nome = 'Informe o nome da disciplina.';
    else if (nome.trim().length > 60) erros.nome = 'Use até 60 caracteres.';
    if (area.trim().length > 80) erros.areaConhecimento = 'Use até 80 caracteres.';
    if (lerInteiro(ordem) === null) erros.ordem = 'Informe um número inteiro.';
    return erros;
  }

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar,
      porCodigo: { DISCIPLINA_DUPLICADA: 'nome' },
      acao: async () => {
        const dados = {
          nome: nome.trim(),
          areaConhecimento: area.trim(),
          ordem: lerInteiro(ordem) ?? 0,
        };
        const salva = disciplina
          ? await alterarDisciplina(disciplina.id, dados)
          : await criarDisciplina(dados);
        aoSalvar(salva);
      },
    });
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="form-disciplina-titulo"
    >
      <h3 id="form-disciplina-titulo">{titulo}</h3>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="formulario__grade">
        <Campo
          id="disciplina-nome"
          rotulo="Nome"
          tipo="text"
          valor={nome}
          aoMudar={setNome}
          erro={f.erros.nome}
          obrigatorio
          maxLength={60}
          focoInicial
        />
        <Campo
          id="disciplina-area"
          rotulo="Área do conhecimento"
          tipo="text"
          valor={area}
          aoMudar={setArea}
          erro={f.erros.areaConhecimento}
          maxLength={80}
        />
        <Campo
          id="disciplina-ordem"
          rotulo="Ordem no boletim"
          tipo="text"
          modoEntrada="numeric"
          valor={ordem}
          aoMudar={setOrdem}
          erro={f.erros.ordem}
        />
      </div>
      <div className="formulario__rodape acoes--fim">
        <BotaoEnviar enviando={f.enviando} texto="Salvar disciplina" textoEnviando="Salvando…" />
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}
