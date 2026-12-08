import { useState, type FormEvent } from 'react';
import './PaginaAtividades.css';
import { Link } from 'react-router-dom';
import {
  criarAtividade,
  desativarAtividade,
  excluirAtividade,
  listarAtividades,
  reativarAtividade,
} from '../../api/contraturno';
import { mensagemDoErro } from '../../api/erros';
import type { Atividade, CriarAtividadeReq } from '../../api/tipos';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { Tabela } from '../../componentes/dados/Tabela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { Campo } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario } from '../../componentes/formulario/useFormulario';
import { podeVerContraturno } from '../../sessao/permissoes';
import { useSessao } from '../../sessao/useSessao';

const DIAS_SEMANA_ROTULOS = ['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb'];

function rotuloDias(dias: number[]): string {
  return dias.map((d) => DIAS_SEMANA_ROTULOS[d] ?? '?').join(', ');
}

const CAMPOS = {
  nome: 'ativ-nome',
  horaInicio: 'ativ-hora-inicio',
  horaFim: 'ativ-hora-fim',
} as const;

/** /contraturno/atividades: lista de atividades e formulário de cadastro (M3b, H-M3b-01). */
export function PaginaAtividades() {
  const { usuario } = useSessao();
  const recurso = useRecurso('contraturno:atividades', listarAtividades);
  const atividades = recurso.dados?.atividades ?? [];
  const podeGerir = usuario?.perfil === 'administrador' || usuario?.perfil === 'coordenacao';

  if (!podeVerContraturno(usuario)) {
    return (
      <main className="conteudo pilha">
        <h1>Contraturno</h1>
        <EstadoTela estado="vazio" titulo="Acesso não disponível">
          Seu perfil não tem acesso ao contraturno. Fale com a coordenação, se precisar.
        </EstadoTela>
      </main>
    );
  }

  return (
    <main className="conteudo pilha">
      <div className="pagina-cabecalho">
        <div className="pagina-cabecalho__texto">
          <h1>Contraturno — Atividades</h1>
          <p className="pagina-cabecalho__subtitulo">
            Abra uma atividade para registrar a presença dos inscritos.
          </p>
        </div>
      </div>

      {podeGerir && <FormCriarAtividade aoSalvar={() => recurso.recarregar()} />}

      {recurso.erro ? (
        <EstadoTela
          estado="erro"
          titulo="Não foi possível carregar as atividades"
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              Tentar de novo
            </button>
          }
        >
          {mensagemDoErro(recurso.erro)}
        </EstadoTela>
      ) : recurso.carregando && !recurso.dados ? (
        <EstadoTela estado="carregando">Carregando as atividades…</EstadoTela>
      ) : (
        atividades.length === 0 && (
          <EstadoTela estado="vazio" titulo="Nenhuma atividade cadastrada">
            {podeGerir
              ? 'Use o formulário acima para cadastrar a primeira atividade do contraturno.'
              : 'A coordenação ainda não cadastrou atividades do contraturno.'}
          </EstadoTela>
        )
      )}

      {atividades.length > 0 && (
        <Tabela legenda="Atividades do contraturno">
          <thead>
            <tr>
              <th scope="col">Atividade</th>
              <th scope="col">Horário</th>
              <th scope="col">Dias</th>
              <th scope="col">Situação</th>
              {podeGerir && <th scope="col">Ações</th>}
            </tr>
          </thead>
          <tbody>
            {atividades.map((a) => (
              <LinhaAtividade
                key={a.id}
                atividade={a}
                podeGerir={podeGerir}
                aoDesativar={() => recurso.recarregar()}
                aoReativar={() => recurso.recarregar()}
                aoExcluir={() => recurso.recarregar()}
              />
            ))}
          </tbody>
        </Tabela>
      )}
    </main>
  );
}

function LinhaAtividade({
  atividade,
  podeGerir,
  aoDesativar,
  aoReativar,
  aoExcluir,
}: {
  atividade: Atividade;
  podeGerir: boolean;
  aoDesativar: () => void;
  aoReativar: () => void;
  aoExcluir: () => void;
}) {
  const [erroReativar, setErroReativar] = useState<string | null>(null);
  const [reativando, setReativando] = useState(false);

  async function desativar(): Promise<boolean> {
    try {
      await desativarAtividade(atividade.id);
      aoDesativar();
      return true;
    } catch {
      return false;
    }
  }

  async function reativar(): Promise<void> {
    setErroReativar(null);
    setReativando(true);
    try {
      await reativarAtividade(atividade.id);
      aoReativar();
    } catch (erro) {
      setErroReativar(erro instanceof Error ? erro.message : 'Erro ao ativar a atividade.');
    } finally {
      setReativando(false);
    }
  }

  async function excluir(): Promise<boolean> {
    try {
      await excluirAtividade(atividade.id);
      aoExcluir();
      return true;
    } catch {
      return false;
    }
  }

  return (
    <tr className={atividade.ativa ? undefined : 'tabela__linha--inativa'}>
      <th scope="row">
        <Link to={`/contraturno/atividades/${atividade.id}/encontros`}>{atividade.nome}</Link>
        {atividade.descricao && (
          <span className="texto-secundario texto-pequeno"> — {atividade.descricao}</span>
        )}
        {erroReativar && (
          <span className="campo__erro" role="alert">
            {' '}
            {erroReativar}
          </span>
        )}
      </th>
      <td>
        {atividade.horaInicio} – {atividade.horaFim}
      </td>
      <td>{rotuloDias(atividade.diasSemana)}</td>
      <td>
        <span className={atividade.ativa ? 'selo selo--ok' : 'selo'}>
          {atividade.ativa ? 'Ativa' : 'Inativa'}
        </span>
      </td>
      {podeGerir && (
        <td className="tabela__acoes">
          <div className="acoes">
            {atividade.ativa ? (
              <Confirmacao
                rotulo="Desativar"
                rotuloAcessivel={`Desativar ${atividade.nome}`}
                pergunta={`Desativar a atividade "${atividade.nome}"?`}
                textoConfirmar="Desativar"
                textoConfirmando="Desativando…"
                variante="perigo"
                aoConfirmar={desativar}
              />
            ) : (
              <>
                <button
                  type="button"
                  className="botao botao--secundario"
                  onClick={() => void reativar()}
                  disabled={reativando}
                  aria-disabled={reativando}
                >
                  {reativando ? 'Ativando…' : 'Ativar'}
                </button>
                <Confirmacao
                  rotulo="Excluir"
                  rotuloAcessivel={`Excluir ${atividade.nome}`}
                  pergunta={`Excluir permanentemente "${atividade.nome}"? Essa ação não pode ser desfeita.`}
                  textoConfirmar="Excluir"
                  textoConfirmando="Excluindo…"
                  variante="perigo"
                  aoConfirmar={excluir}
                />
              </>
            )}
          </div>
        </td>
      )}
    </tr>
  );
}

type CampoForm = 'nome' | 'horaInicio' | 'horaFim';

function FormCriarAtividade({ aoSalvar }: { aoSalvar: () => void }) {
  const { usuario } = useSessao();
  const f = useFormulario<CampoForm>(CAMPOS);
  const [nome, setNome] = useState('');
  const [horaInicio, setHoraInicio] = useState('');
  const [horaFim, setHoraFim] = useState('');

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar: () => {
        const erros: Partial<Record<CampoForm, string>> = {};
        if (!nome.trim()) erros.nome = 'Informe o nome da atividade.';
        else if (nome.trim().length > 120) erros.nome = 'Use até 120 caracteres.';
        if (!horaInicio) erros.horaInicio = 'Informe o horário de início.';
        if (!horaFim) erros.horaFim = 'Informe o horário de término.';
        else if (horaInicio && horaFim <= horaInicio)
          erros.horaFim = 'O término deve vir depois do início.';
        return erros;
      },
      acao: async () => {
        const dados: CriarAtividadeReq = {
          nome: nome.trim(),
          responsavelId: usuario?.id ?? '',
          diasSemana: [1, 2, 3, 4, 5],
          horaInicio,
          horaFim,
        };
        await criarAtividade(dados);
        setNome('');
        setHoraInicio('');
        setHoraFim('');
        aoSalvar();
      },
    });
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="form-atividade-titulo"
    >
      <h2 id="form-atividade-titulo">Nova atividade</h2>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="atividade-form__linha">
        <Campo
          id={CAMPOS.nome}
          rotulo="Nome"
          tipo="text"
          valor={nome}
          aoMudar={setNome}
          erro={f.erros.nome}
          maxLength={120}
          obrigatorio
          className="atividade-form__nome"
        />
        <div className="campo atividade-form__hora">
          <label className="campo__rotulo" htmlFor={CAMPOS.horaInicio}>
            Início{' '}
            <span className="campo__obrigatorio" aria-hidden="true">
              *
            </span>
          </label>
          <input
            id={CAMPOS.horaInicio}
            type="time"
            className="campo__controle"
            value={horaInicio}
            onChange={(e) => setHoraInicio(e.target.value)}
            aria-required="true"
            aria-invalid={Boolean(f.erros.horaInicio)}
          />
          {f.erros.horaInicio && <span className="campo__erro">{f.erros.horaInicio}</span>}
        </div>
        <div className="campo atividade-form__hora">
          <label className="campo__rotulo" htmlFor={CAMPOS.horaFim}>
            Término{' '}
            <span className="campo__obrigatorio" aria-hidden="true">
              *
            </span>
          </label>
          <input
            id={CAMPOS.horaFim}
            type="time"
            className="campo__controle"
            value={horaFim}
            onChange={(e) => setHoraFim(e.target.value)}
            aria-required="true"
            aria-invalid={Boolean(f.erros.horaFim)}
          />
          {f.erros.horaFim && <span className="campo__erro">{f.erros.horaFim}</span>}
        </div>
        <div className="atividade-form__acao acoes">
          <BotaoEnviar enviando={f.enviando} texto="Cadastrar" textoEnviando="Cadastrando…" />
        </div>
      </div>
    </form>
  );
}
