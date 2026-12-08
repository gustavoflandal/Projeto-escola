import { useEffect, useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import {
  alterarUsuario,
  criarUsuario,
  gerarSenhaTemporaria,
  listarUsuarios,
} from '../../api/estrutura';
import { mensagemDoErro } from '../../api/erros';
import type { Perfil, UsuarioAdmin } from '../../api/tipos';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { Tabela } from '../../componentes/dados/Tabela';
import { Paginacao } from '../../componentes/dados/Paginacao';
import {
  TAMANHO_PAGINA,
  totalDePaginas,
  usePaginaNaUrl,
} from '../../componentes/dados/usePaginaNaUrl';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CaixaMarcacao, Campo, CampoSelecao } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario, type ErrosCampos } from '../../componentes/formulario/useFormulario';
import { ROTULO_PERFIL } from '../../sessao/permissoes';
import { useSessao } from '../../sessao/useSessao';
import { formatarMomento } from '../../util/formato';
import { EstadoDados } from './EstadoDados';
import { SenhaTemporaria } from './SenhaTemporaria';
import { StatusAcao } from './StatusAcao';

type Edicao = { modo: 'novo' } | { modo: 'editar'; usuario: UsuarioAdmin } | null;

const OPCOES_PERFIL = (Object.keys(ROTULO_PERFIL) as Perfil[]).map((perfil) => ({
  valor: perfil,
  rotulo: ROTULO_PERFIL[perfil],
}));

/** Aba Usuários (H-103): contas, perfis e senha temporária. */
export function AbaUsuarios({ somenteLeitura }: { somenteLeitura: boolean }) {
  const { usuario: eu } = useSessao();
  const [incluirInativos, setIncluirInativos] = useState(false);
  const [pagina, definirPagina] = usePaginaNaUrl('paginaUsuarios');
  // `busca` é o termo aplicado (enviado ao servidor); `textoBusca`, o que está sendo digitado.
  const [busca, setBusca] = useState('');
  const [textoBusca, setTextoBusca] = useState('');
  const recurso = useRecurso(
    `usuarios:${incluirInativos}:${busca}:${pagina}`,
    () => listarUsuarios({ pagina, tamanhoPagina: TAMANHO_PAGINA, busca, incluirInativos }),
    { manterAnterior: true },
  );
  const [edicao, setEdicao] = useState<Edicao>(null);
  const [senha, setSenha] = useState<{ nome: string; senha: string } | null>(null);
  const [status, setStatus] = useState('');
  const [erroAcao, setErroAcao] = useState<string | null>(null);
  const [reativandoId, setReativandoId] = useState<string | null>(null);
  const refStatus = useRef<HTMLParagraphElement>(null);
  const refErro = useRef<HTMLParagraphElement>(null);
  const foco = useDevolverFoco('titulo-usuarios');
  const usuarios = recurso.dados?.itens ?? [];
  const total = recurso.dados?.total ?? 0;
  const totalPaginas = totalDePaginas(total, recurso.dados?.tamanhoPagina || TAMANHO_PAGINA);

  // Página além do fim (ex.: a lista encolheu): vai para a última que existe.
  useEffect(() => {
    if (!recurso.carregando && total > 0 && usuarios.length === 0 && pagina > totalPaginas) {
      definirPagina(totalPaginas, { substituir: true });
    }
  }, [recurso.carregando, total, usuarios.length, pagina, totalPaginas, definirPagina]);

  function buscar(evento: FormEvent) {
    evento.preventDefault();
    setBusca(textoBusca.trim());
    definirPagina(1, { substituir: true });
  }

  function limparBusca() {
    setTextoBusca('');
    setBusca('');
    definirPagina(1, { substituir: true });
    document.getElementById('usuarios-busca')?.focus();
  }

  function anunciar(texto: string) {
    flushSync(() => {
      setStatus(texto);
      setErroAcao(null);
    });
    refStatus.current?.focus();
  }

  function falhar(erro: unknown) {
    flushSync(() => setErroAcao(mensagemDoErro(erro)));
    refErro.current?.focus();
  }

  async function alternarAtivo(u: UsuarioAdmin): Promise<boolean> {
    setReativandoId(u.id);
    try {
      await alterarUsuario(u.id, { ativo: !u.ativo });
      recurso.recarregar();
      anunciar(u.ativo ? `Conta de ${u.nome} desativada.` : `Conta de ${u.nome} reativada.`);
      return true;
    } catch (erro) {
      falhar(erro);
      return false;
    } finally {
      setReativandoId(null);
    }
  }

  async function novaSenha(u: UsuarioAdmin): Promise<boolean> {
    try {
      const resposta = await gerarSenhaTemporaria(u.id);
      // Ao fechar a senha, o foco volta ao botão "Nova senha" deste usuário.
      foco.lembrar(`usuario-senha-${u.id}`);
      setErroAcao(null);
      setSenha({ nome: u.nome, senha: resposta.senhaTemporaria });
      recurso.recarregar();
      return true;
    } catch (erro) {
      falhar(erro);
      return false;
    }
  }

  return (
    <section className="secao" aria-labelledby="titulo-usuarios">
      <div className="secao__cabecalho">
        <h2 id="titulo-usuarios" tabIndex={-1}>
          Usuários
        </h2>
        {!somenteLeitura && edicao === null && (
          <button
            type="button"
            className="botao botao--primario"
            id="usuario-novo"
            onClick={(e) => {
              foco.lembrar(e.currentTarget);
              setSenha(null);
              setEdicao({ modo: 'novo' });
            }}
          >
            Novo usuário
          </button>
        )}
      </div>

      <StatusAcao ref={refStatus} texto={status} />
      {erroAcao && (
        <p ref={refErro} className="aviso aviso--erro" role="alert" tabIndex={-1}>
          {erroAcao}
        </p>
      )}

      {senha && (
        <SenhaTemporaria
          nome={senha.nome}
          senha={senha.senha}
          aoFechar={() =>
            foco.fechar(() => {
              setSenha(null);
              setStatus('Senha temporária fechada. Ela não será mostrada de novo.');
              setErroAcao(null);
            })
          }
        />
      )}

      {edicao && (
        <FormUsuario
          key={edicao.modo === 'editar' ? edicao.usuario.id : 'novo'}
          usuario={edicao.modo === 'editar' ? edicao.usuario : null}
          aoCancelar={() => foco.fechar(() => setEdicao(null))}
          aoCriar={(criado, senhaTemporaria) => {
            setEdicao(null);
            recurso.recarregar();
            setSenha({ nome: criado.nome, senha: senhaTemporaria });
          }}
          aoSalvar={(salvo) => {
            recurso.recarregar();
            foco.fechar(() => {
              setEdicao(null);
              setStatus(`Dados de ${salvo.nome} salvos.`);
              setErroAcao(null);
            });
          }}
        />
      )}

      <form role="search" className="busca" onSubmit={buscar} aria-label="Buscar usuários">
        <Campo
          id="usuarios-busca"
          rotulo="Buscar por nome ou e-mail"
          tipo="text"
          valor={textoBusca}
          aoMudar={setTextoBusca}
        />
        <button type="submit" className="botao botao--secundario">
          Buscar
        </button>
        {busca && (
          <button type="button" className="botao botao--link" onClick={limparBusca}>
            Limpar busca
          </button>
        )}
      </form>
      <p role="status" className="texto-secundario">
        {busca && recurso.dados && !recurso.carregando
          ? `${total} ${total === 1 ? 'conta encontrada' : 'contas encontradas'} para "${busca}".`
          : ''}
      </p>

      <CaixaMarcacao
        id="usuarios-inativos"
        rotulo="Mostrar contas inativas"
        marcado={incluirInativos}
        aoMudar={(marcado) => {
          setIncluirInativos(marcado);
          definirPagina(1, { substituir: true });
        }}
      />

      <EstadoDados
        carregando={recurso.carregando}
        erro={recurso.erro ? mensagemDoErro(recurso.erro) : null}
        aoTentarDeNovo={recurso.recarregar}
        vazio={usuarios.length === 0}
        tituloVazio={busca ? 'Nenhum resultado' : 'Nenhuma conta por aqui'}
        textoVazio={
          busca
            ? `Nenhuma conta encontrada para "${busca}".`
            : 'Nenhum usuário encontrado. Use "Novo usuário" para criar a primeira conta.'
        }
      />
      {usuarios.length > 0 && (
        <Tabela legenda="Contas de acesso" legendaOculta className="tabela--zebra">
          <thead>
            <tr>
              <th scope="col">Nome</th>
              <th scope="col">E-mail</th>
              <th scope="col">Perfil</th>
              <th scope="col">Situação</th>
              <th scope="col">Último acesso</th>
              {!somenteLeitura && (
                <th scope="col" className="admin-col-acoes">
                  Ações
                </th>
              )}
            </tr>
          </thead>
          <tbody>
            {usuarios.map((u) => (
              <tr key={u.id} className={u.ativo ? undefined : 'tabela__linha--inativa'}>
                <th scope="row">{u.nome}</th>
                <td className="quebra">{u.email}</td>
                <td>{ROTULO_PERFIL[u.perfil] ?? u.perfil}</td>
                <td>
                  {u.ativo ? 'Ativa' : 'Inativa'}
                  {u.ativo && u.trocarSenha && (
                    <>
                      <br />
                      <span className="texto-secundario texto-pequeno">Precisa trocar a senha</span>
                    </>
                  )}
                </td>
                <td>{formatarMomento(u.ultimoAcesso)}</td>
                {!somenteLeitura && (
                  <td className="tabela__acoes">
                    <div className="acoes acoes--fim">
                      <button
                        type="button"
                        className="botao botao--secundario"
                        id={`usuario-editar-${u.id}`}
                        aria-label={`Editar ${u.nome}`}
                        onClick={(e) => {
                          foco.lembrar(e.currentTarget);
                          setEdicao({ modo: 'editar', usuario: u });
                        }}
                      >
                        Editar
                      </button>
                      {u.ativo && (
                        <Confirmacao
                          rotulo="Nova senha"
                          idBotao={`usuario-senha-${u.id}`}
                          rotuloAcessivel={`Gerar nova senha temporária para ${u.nome}`}
                          pergunta={`Gerar uma nova senha temporária para ${u.nome}? A senha atual deixa de valer e as sessões abertas são encerradas.`}
                          textoConfirmar="Gerar senha"
                          textoConfirmando="Gerando…"
                          aoConfirmar={() => novaSenha(u)}
                        />
                      )}
                      {u.id !== eu?.id &&
                        (u.ativo ? (
                          <Confirmacao
                            rotulo="Desativar"
                            rotuloAcessivel={`Desativar ${u.nome}`}
                            pergunta={`Desativar a conta de ${u.nome}? As sessões abertas são encerradas e o histórico é mantido.`}
                            textoConfirmar="Desativar"
                            textoConfirmando="Desativando…"
                            variante="perigo"
                            aoConfirmar={() => alternarAtivo(u)}
                          />
                        ) : (
                          <button
                            type="button"
                            className="botao botao--secundario"
                            aria-label={`Reativar ${u.nome}`}
                            aria-disabled={reativandoId === u.id ? true : undefined}
                            onClick={() => {
                              if (reativandoId) return;
                              void alternarAtivo(u);
                            }}
                          >
                            {reativandoId === u.id ? 'Reativando…' : 'Reativar'}
                          </button>
                        ))}
                    </div>
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </Tabela>
      )}
      <Paginacao
        rotulo="usuários"
        pagina={Math.min(pagina, totalPaginas)}
        totalPaginas={totalPaginas}
        totalItens={total}
        nomeItens={total === 1 ? 'conta' : 'contas'}
        aoMudar={definirPagina}
        idInicioLista="titulo-usuarios"
      />
    </section>
  );
}

type CampoUsuario = 'nome' | 'email' | 'perfil';
const CAMPOS: Record<CampoUsuario, string> = {
  nome: 'usuario-nome',
  email: 'usuario-email',
  perfil: 'usuario-perfil',
};

function FormUsuario({
  usuario,
  aoCancelar,
  aoCriar,
  aoSalvar,
}: {
  usuario: UsuarioAdmin | null;
  aoCancelar: () => void;
  aoCriar: (u: UsuarioAdmin, senhaTemporaria: string) => void;
  aoSalvar: (u: UsuarioAdmin) => void;
}) {
  const f = useFormulario<CampoUsuario>(CAMPOS);
  const [nome, setNome] = useState(usuario?.nome ?? '');
  const [email, setEmail] = useState(usuario?.email ?? '');
  const [perfil, setPerfil] = useState<Perfil | ''>(usuario?.perfil ?? '');

  function validar(): ErrosCampos<CampoUsuario> {
    const erros: ErrosCampos<CampoUsuario> = {};
    if (nome.trim() === '') erros.nome = 'Informe o nome.';
    if (email.trim() === '') erros.email = 'Informe o e-mail.';
    else if (!email.includes('@')) erros.email = 'Informe um e-mail válido.';
    if (perfil === '') erros.perfil = 'Escolha o perfil.';
    return erros;
  }

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar,
      porCodigo: { EMAIL_EM_USO: 'email' },
      acao: async () => {
        const dados = { nome: nome.trim(), email: email.trim(), perfil: perfil as Perfil };
        if (usuario) {
          aoSalvar(await alterarUsuario(usuario.id, dados));
        } else {
          const criado = await criarUsuario(dados);
          aoCriar(criado.usuario, criado.senhaTemporaria);
        }
      },
    });
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="form-usuario-titulo"
    >
      <h3 id="form-usuario-titulo">{usuario ? `Editar ${usuario.nome}` : 'Novo usuário'}</h3>
      {!usuario && (
        <p className="texto-secundario">
          A conta recebe uma senha temporária, mostrada uma única vez depois de salvar.
        </p>
      )}
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="formulario__grade">
        <Campo
          id="usuario-nome"
          rotulo="Nome"
          tipo="text"
          valor={nome}
          aoMudar={setNome}
          erro={f.erros.nome}
          obrigatorio
          focoInicial
        />
        <Campo
          id="usuario-email"
          rotulo="E-mail"
          tipo="email"
          autoComplete="off"
          valor={email}
          aoMudar={setEmail}
          erro={f.erros.email}
          obrigatorio
        />
        <CampoSelecao
          id="usuario-perfil"
          rotulo="Perfil"
          valor={perfil}
          aoMudar={(v) => setPerfil(v as Perfil | '')}
          opcoes={OPCOES_PERFIL}
          opcaoVazia="Selecione"
          erro={f.erros.perfil}
          obrigatorio
        />
      </div>
      <div className="formulario__rodape acoes--fim">
        <BotaoEnviar
          enviando={f.enviando}
          texto={usuario ? 'Salvar' : 'Criar usuário'}
          textoEnviando="Salvando…"
        />
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}
