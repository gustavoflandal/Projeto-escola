import { useState, type FormEvent } from 'react';
import {
  criarInscricao,
  criarMatricula,
  encerrarMatricula,
  listarAtividades,
  listarMatriculas,
} from '../../api/contraturno';
import { mensagemDoErro } from '../../api/erros';
import type {
  Atividade,
  CriarInscricaoReq,
  CriarMatriculaReq,
  MatriculaContraturno,
} from '../../api/tipos';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { Tabela } from '../../componentes/dados/Tabela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { Campo } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario } from '../../componentes/formulario/useFormulario';
import { useSessao } from '../../sessao/useSessao';
import { formatarData } from '../../util/formato';

/** /contraturno/matriculas: matrículas e inscrições no contraturno (M3b, H-M3b-03). Coord/admin. */
export function PaginaMatriculas() {
  const { usuario } = useSessao();
  const podeGerir = usuario?.perfil === 'administrador' || usuario?.perfil === 'coordenacao';

  const recursoMatriculas = useRecurso('contraturno:matriculas', listarMatriculas);
  const recursoAtividades = useRecurso('contraturno:atividades', listarAtividades);
  const matriculas = recursoMatriculas.dados?.matriculas ?? [];
  const atividades = recursoAtividades.dados?.atividades ?? [];

  if (!podeGerir) {
    return (
      <main className="conteudo pilha">
        <h1>Matrículas — Contraturno</h1>
        <EstadoTela estado="vazio" titulo="Acesso restrito">
          Somente a coordenação e a administração gerenciam as matrículas do contraturno.
        </EstadoTela>
      </main>
    );
  }

  return (
    <main className="conteudo pilha">
      <div className="pagina-cabecalho">
        <h1>Matrículas — Contraturno</h1>
      </div>

      <div className="formulario__grade">
        <FormCriarMatricula aoSalvar={() => recursoMatriculas.recarregar()} />
        <FormCriarInscricao
          matriculas={matriculas}
          atividades={atividades}
          aoSalvar={() => recursoMatriculas.recarregar()}
        />
      </div>

      {recursoMatriculas.erro ? (
        <EstadoTela
          estado="erro"
          titulo="Não foi possível carregar as matrículas"
          acao={
            <button
              type="button"
              className="botao botao--secundario"
              onClick={recursoMatriculas.recarregar}
            >
              Tentar de novo
            </button>
          }
        >
          {mensagemDoErro(recursoMatriculas.erro)}
        </EstadoTela>
      ) : recursoMatriculas.carregando && !recursoMatriculas.dados ? (
        <EstadoTela estado="carregando">Carregando as matrículas…</EstadoTela>
      ) : (
        matriculas.length === 0 && (
          <EstadoTela estado="vazio" titulo="Nenhuma matrícula cadastrada">
            Matricule um aluno no formulário acima para depois inscrevê-lo em uma atividade.
          </EstadoTela>
        )
      )}

      {matriculas.length > 0 && (
        <Tabela legenda="Matrículas no programa de contraturno">
          <thead>
            <tr>
              <th scope="col">ID do aluno</th>
              <th scope="col">Início</th>
              <th scope="col">Fim</th>
              <th scope="col">Ações</th>
            </tr>
          </thead>
          <tbody>
            {matriculas.map((m) => (
              <LinhaMatricula
                key={m.id}
                matricula={m}
                aoEncerrar={() => recursoMatriculas.recarregar()}
              />
            ))}
          </tbody>
        </Tabela>
      )}
    </main>
  );
}

function LinhaMatricula({
  matricula,
  aoEncerrar,
}: {
  matricula: MatriculaContraturno;
  aoEncerrar: () => void;
}) {
  async function encerrar(): Promise<boolean> {
    try {
      await encerrarMatricula(matricula.id);
      aoEncerrar();
      return true;
    } catch {
      return false;
    }
  }

  return (
    <tr className={matricula.fim ? 'tabela__linha--inativa' : undefined}>
      <th scope="row" className="identificador">
        {matricula.alunoId}
      </th>
      <td>{formatarData(matricula.inicio)}</td>
      <td>{matricula.fim ? formatarData(matricula.fim) : '—'}</td>
      <td className="tabela__acoes">
        {!matricula.fim && (
          <Confirmacao
            rotulo="Encerrar"
            rotuloAcessivel="Encerrar matrícula"
            pergunta="Encerrar esta matrícula do contraturno?"
            textoConfirmar="Encerrar"
            textoConfirmando="Encerrando…"
            variante="perigo"
            aoConfirmar={encerrar}
          />
        )}
      </td>
    </tr>
  );
}

const CAMPOS_MATRICULA = { alunoId: 'matr-aluno-id' } as const;

function FormCriarMatricula({ aoSalvar }: { aoSalvar: () => void }) {
  const f = useFormulario<'alunoId'>(CAMPOS_MATRICULA);
  const [alunoId, setAlunoId] = useState('');

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar: () => (alunoId.trim() ? {} : { alunoId: 'Informe o ID do aluno.' }),
      acao: async () => {
        const dados: CriarMatriculaReq = { alunoId: alunoId.trim() };
        await criarMatricula(dados);
        setAlunoId('');
        aoSalvar();
      },
    });
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="matr-titulo"
    >
      <h2 id="matr-titulo">Matricular aluno</h2>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <Campo
        id={CAMPOS_MATRICULA.alunoId}
        rotulo="ID do aluno"
        tipo="text"
        valor={alunoId}
        aoMudar={setAlunoId}
        erro={f.erros.alunoId}
        obrigatorio
      />
      <div className="acoes">
        <BotaoEnviar enviando={f.enviando} texto="Matricular" textoEnviando="Matriculando…" />
      </div>
    </form>
  );
}

const CAMPOS_INSCRICAO = {
  matriculaId: 'insc-matricula-id',
  atividadeId: 'insc-atividade-id',
} as const;

function FormCriarInscricao({
  matriculas,
  atividades,
  aoSalvar,
}: {
  matriculas: MatriculaContraturno[];
  atividades: Atividade[];
  aoSalvar: () => void;
}) {
  const f = useFormulario<'matriculaId' | 'atividadeId'>(CAMPOS_INSCRICAO);
  const [matriculaId, setMatriculaId] = useState('');
  const [atividadeId, setAtividadeId] = useState('');

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar: () => {
        const erros: Partial<Record<'matriculaId' | 'atividadeId', string>> = {};
        if (!matriculaId) erros.matriculaId = 'Escolha a matrícula.';
        if (!atividadeId) erros.atividadeId = 'Escolha a atividade.';
        return erros;
      },
      acao: async () => {
        const dados: CriarInscricaoReq = { matriculaId, atividadeId };
        await criarInscricao(dados);
        setMatriculaId('');
        setAtividadeId('');
        aoSalvar();
      },
    });
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="insc-titulo"
    >
      <h2 id="insc-titulo">Inscrever em atividade</h2>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="formulario__grade">
        <div className="campo">
          <label className="campo__rotulo" htmlFor={CAMPOS_INSCRICAO.matriculaId}>
            Matrícula{' '}
            <span className="campo__obrigatorio" aria-hidden="true">
              *
            </span>
          </label>
          <select
            id={CAMPOS_INSCRICAO.matriculaId}
            className="campo__controle"
            value={matriculaId}
            onChange={(e) => setMatriculaId(e.target.value)}
            aria-required="true"
            aria-invalid={Boolean(f.erros.matriculaId)}
          >
            <option value="">Escolha…</option>
            {matriculas
              .filter((m) => !m.fim)
              .map((m) => (
                <option key={m.id} value={m.id}>
                  {m.alunoId} (desde {formatarData(m.inicio)})
                </option>
              ))}
          </select>
          {f.erros.matriculaId && <span className="campo__erro">{f.erros.matriculaId}</span>}
        </div>
        <div className="campo">
          <label className="campo__rotulo" htmlFor={CAMPOS_INSCRICAO.atividadeId}>
            Atividade{' '}
            <span className="campo__obrigatorio" aria-hidden="true">
              *
            </span>
          </label>
          <select
            id={CAMPOS_INSCRICAO.atividadeId}
            className="campo__controle"
            value={atividadeId}
            onChange={(e) => setAtividadeId(e.target.value)}
            aria-required="true"
            aria-invalid={Boolean(f.erros.atividadeId)}
          >
            <option value="">Escolha…</option>
            {atividades
              .filter((a) => a.ativa)
              .map((a) => (
                <option key={a.id} value={a.id}>
                  {a.nome}
                </option>
              ))}
          </select>
          {f.erros.atividadeId && <span className="campo__erro">{f.erros.atividadeId}</span>}
        </div>
      </div>
      <div className="acoes">
        <BotaoEnviar enviando={f.enviando} texto="Inscrever" textoEnviando="Inscrevendo…" />
      </div>
    </form>
  );
}
