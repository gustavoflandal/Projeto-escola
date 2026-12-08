import { useEffect, useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import {
  alterarResponsavel,
  criarResponsavel,
  listarResponsaveis,
  removerResponsavel,
} from '../../api/estrutura';
import { mensagemDoErro } from '../../api/erros';
import type { Aluno, Responsavel } from '../../api/tipos';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { Tabela } from '../../componentes/dados/Tabela';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CaixaMarcacao, Campo } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario, type ErrosCampos } from '../../componentes/formulario/useFormulario';
import { EstadoDados } from '../admin/EstadoDados';
import { StatusAcao } from '../admin/StatusAcao';

type Edicao = { modo: 'novo' } | { modo: 'editar'; responsavel: Responsavel } | null;

/**
 * Responsáveis de um aluno (H-112, D-07). Telefone e e-mail só aparecem para quem
 * pode vê-los (regente, coordenação e administração); para os demais a API manda null.
 */
export function PainelResponsaveis({
  aluno,
  podeEditar,
  podeVerContatos,
  aoFechar,
}: {
  aluno: Aluno;
  podeEditar: boolean;
  podeVerContatos: boolean;
  aoFechar: () => void;
}) {
  const recurso = useRecurso(`responsaveis:${aluno.id}`, () => listarResponsaveis(aluno.id));
  const [edicao, setEdicao] = useState<Edicao>(null);
  const [status, setStatus] = useState('');
  const [erroAcao, setErroAcao] = useState<string | null>(null);
  const refTitulo = useRef<HTMLHeadingElement>(null);
  const refStatus = useRef<HTMLParagraphElement>(null);
  const foco = useDevolverFoco('responsaveis-titulo');
  const responsaveis = recurso.dados ?? [];
  const mostrarContatos = podeVerContatos;

  useEffect(() => {
    refTitulo.current?.focus();
  }, []);

  function anunciar(texto: string) {
    flushSync(() => {
      setStatus(texto);
      setErroAcao(null);
    });
    refStatus.current?.focus();
  }

  async function remover(r: Responsavel): Promise<boolean> {
    try {
      await removerResponsavel(aluno.id, r.id);
      recurso.recarregar();
      anunciar(`${r.nome} não é mais responsável por ${aluno.nome}.`);
      return true;
    } catch (erro) {
      setErroAcao(mensagemDoErro(erro));
      return false;
    }
  }

  return (
    <section className="cartao" aria-labelledby="responsaveis-titulo">
      <div className="secao__cabecalho">
        <h2 id="responsaveis-titulo" ref={refTitulo} tabIndex={-1}>
          Responsáveis de {aluno.nome}
        </h2>
        <div className="acoes acoes--fim">
          {podeEditar && edicao === null && (
            <button
              type="button"
              className="botao botao--primario"
              id="responsavel-incluir"
              onClick={(e) => {
                foco.lembrar(e.currentTarget);
                setEdicao({ modo: 'novo' });
              }}
            >
              Incluir responsável
            </button>
          )}
          <button type="button" className="botao botao--secundario" onClick={aoFechar}>
            Fechar
          </button>
        </div>
      </div>

      <StatusAcao ref={refStatus} texto={status} />
      {erroAcao && (
        <p className="aviso aviso--erro" role="alert">
          {erroAcao}
        </p>
      )}

      {edicao && (
        <FormResponsavel
          key={edicao.modo === 'editar' ? edicao.responsavel.id : 'novo'}
          aluno={aluno}
          responsavel={edicao.modo === 'editar' ? edicao.responsavel : null}
          aoCancelar={() => foco.fechar(() => setEdicao(null))}
          aoSalvar={(r) => {
            recurso.recarregar();
            foco.fechar(() => {
              setEdicao(null);
              setErroAcao(null);
              setStatus(`Responsável ${r.nome} salvo(a).`);
            });
          }}
        />
      )}

      <EstadoDados
        carregando={recurso.carregando}
        erro={recurso.erro ? mensagemDoErro(recurso.erro) : null}
        aoTentarDeNovo={recurso.recarregar}
        vazio={responsaveis.length === 0}
        tituloVazio="Nenhum responsável cadastrado"
        textoVazio={
          podeEditar
            ? 'Inclua pelo menos um responsável para a escola poder entrar em contato.'
            : 'Nenhum responsável cadastrado para este aluno.'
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
              Incluir responsável
            </button>
          ) : undefined
        }
      />
      {responsaveis.length > 0 && (
        <Tabela
          legenda={`Lista de responsáveis de ${aluno.nome}`}
          legendaOculta
          className="tabela--zebra"
        >
          <thead>
            <tr>
              <th scope="col">Nome</th>
              <th scope="col">Parentesco</th>
              {mostrarContatos && <th scope="col">Telefone</th>}
              {mostrarContatos && <th scope="col">E-mail</th>}
              <th scope="col">Principal</th>
              {podeEditar && (
                <th scope="col" className="admin-col-acoes">
                  Ações
                </th>
              )}
            </tr>
          </thead>
          <tbody>
            {responsaveis.map((r) => (
              <tr key={r.id}>
                <th scope="row">{r.nome}</th>
                <td>{r.parentesco || '—'}</td>
                {mostrarContatos && <td>{r.telefone || '—'}</td>}
                {mostrarContatos && <td className="quebra">{r.email || '—'}</td>}
                <td>{r.principal ? 'Sim' : 'Não'}</td>
                {podeEditar && (
                  <td className="tabela__acoes">
                    <div className="acoes acoes--fim">
                      <button
                        type="button"
                        className="botao botao--secundario"
                        id={`responsavel-editar-${r.id}`}
                        aria-label={`Editar ${r.nome}`}
                        onClick={(e) => {
                          foco.lembrar(e.currentTarget);
                          setEdicao({ modo: 'editar', responsavel: r });
                        }}
                      >
                        Editar
                      </button>
                      <Confirmacao
                        rotulo="Remover"
                        rotuloAcessivel={`Remover ${r.nome}`}
                        pergunta={`Remover ${r.nome} dos responsáveis de ${aluno.nome}? Se não for responsável por outro aluno, o cadastro fica inativo.`}
                        textoConfirmar="Remover"
                        textoConfirmando="Removendo…"
                        variante="perigo"
                        aoConfirmar={() => remover(r)}
                      />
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

type CampoResponsavel = 'nome' | 'parentesco' | 'telefone' | 'email' | 'principal';
const CAMPOS: Record<CampoResponsavel, string> = {
  nome: 'responsavel-nome',
  parentesco: 'responsavel-parentesco',
  telefone: 'responsavel-telefone',
  email: 'responsavel-email',
  principal: 'responsavel-principal',
};

function FormResponsavel({
  aluno,
  responsavel,
  aoCancelar,
  aoSalvar,
}: {
  aluno: Aluno;
  responsavel: Responsavel | null;
  aoCancelar: () => void;
  aoSalvar: (r: Responsavel) => void;
}) {
  const f = useFormulario<CampoResponsavel>(CAMPOS);
  const [nome, setNome] = useState(responsavel?.nome ?? '');
  const [parentesco, setParentesco] = useState(responsavel?.parentesco ?? '');
  const [telefone, setTelefone] = useState(responsavel?.telefone ?? '');
  const [email, setEmail] = useState(responsavel?.email ?? '');
  const [principal, setPrincipal] = useState(responsavel?.principal ?? false);

  function validar(): ErrosCampos<CampoResponsavel> {
    const erros: ErrosCampos<CampoResponsavel> = {};
    if (nome.trim() === '') erros.nome = 'Informe o nome do responsável.';
    else if (nome.trim().length > 120) erros.nome = 'Use até 120 caracteres.';
    if (parentesco.trim() === '') erros.parentesco = 'Informe o parentesco, por exemplo mãe.';
    else if (parentesco.trim().length > 40) erros.parentesco = 'Use até 40 caracteres.';
    if (telefone.trim().length > 20) erros.telefone = 'Use até 20 caracteres.';
    if (email.trim() !== '' && !email.includes('@')) erros.email = 'Informe um e-mail válido.';
    return erros;
  }

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar,
      porCodigo: { EMAIL_RESPONSAVEL_EM_USO: 'email' },
      acao: async () => {
        const tel = telefone.trim();
        const mail = email.trim();
        const salvo = responsavel
          ? await alterarResponsavel(aluno.id, responsavel.id, {
              nome: nome.trim(),
              parentesco: parentesco.trim(),
              telefone: tel === '' ? null : tel,
              email: mail === '' ? null : mail,
              principal,
            })
          : await criarResponsavel(aluno.id, {
              nome: nome.trim(),
              parentesco: parentesco.trim(),
              ...(tel === '' ? {} : { telefone: tel }),
              ...(mail === '' ? {} : { email: mail }),
              principal,
            });
        aoSalvar(salvo);
      },
    });
  }

  return (
    <form
      className="formulario cartao cartao--sutil"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="form-responsavel-titulo"
    >
      <h3 id="form-responsavel-titulo">
        {responsavel ? `Editar ${responsavel.nome}` : 'Incluir responsável'}
      </h3>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="formulario__grade">
        <Campo
          id="responsavel-nome"
          rotulo="Nome"
          tipo="text"
          valor={nome}
          aoMudar={setNome}
          erro={f.erros.nome}
          maxLength={120}
          obrigatorio
          focoInicial
        />
        <Campo
          id="responsavel-parentesco"
          rotulo="Parentesco"
          tipo="text"
          valor={parentesco}
          aoMudar={setParentesco}
          erro={f.erros.parentesco}
          maxLength={40}
          obrigatorio
        />
        <Campo
          id="responsavel-telefone"
          rotulo="Telefone"
          tipo="tel"
          autoComplete="off"
          valor={telefone}
          aoMudar={setTelefone}
          erro={f.erros.telefone}
          maxLength={20}
        />
        <Campo
          id="responsavel-email"
          rotulo="E-mail"
          tipo="email"
          autoComplete="off"
          valor={email}
          aoMudar={setEmail}
          erro={f.erros.email}
          ajuda={
            responsavel
              ? undefined
              : 'Se o e-mail já for de um responsável cadastrado (por exemplo, de um irmão), o cadastro existente é reaproveitado.'
          }
        />
        <CaixaMarcacao
          id="responsavel-principal"
          rotulo="Responsável principal"
          marcado={principal}
          aoMudar={setPrincipal}
          erro={f.erros.principal}
          ajuda="Só um responsável é o principal; marcar este desmarca o anterior."
        />
      </div>
      <div className="formulario__rodape acoes--fim">
        <BotaoEnviar enviando={f.enviando} texto="Salvar responsável" textoEnviando="Salvando…" />
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}
