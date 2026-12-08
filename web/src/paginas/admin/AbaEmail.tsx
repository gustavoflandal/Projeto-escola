import { useState, type FormEvent } from 'react';
import { obterConfiguracaoSMTP, salvarConfiguracaoSMTP } from '../../api/estrutura';
import { mensagemDoErro } from '../../api/erros';
import type { ConfiguracaoSMTP } from '../../api/tipos';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { Campo } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario } from '../../componentes/formulario/useFormulario';
import { EstadoDados } from './EstadoDados';

type CampoSMTP = 'host' | 'porta' | 'usuario' | 'senha' | 'nomeRemetente' | 'emailRemetente';

const CAMPOS: Record<CampoSMTP, string> = {
  host: 'smtp-host',
  porta: 'smtp-porta',
  usuario: 'smtp-usuario',
  senha: 'smtp-senha',
  nomeRemetente: 'smtp-nome-remetente',
  emailRemetente: 'smtp-email-remetente',
};

/** Aba Email — configuração de envio SMTP (conta, servidor, remetente). */
export function AbaEmail({ somenteLeitura }: { somenteLeitura: boolean }) {
  const recurso = useRecurso('configuracao:smtp', obterConfiguracaoSMTP);
  const cfg = recurso.dados;

  return (
    <section className="secao" aria-labelledby="titulo-email">
      <h2 id="titulo-email">Configuração de e-mail</h2>
      <p className="admin-apoio">
        Servidor usado para enviar os e-mails do sistema, como a redefinição de senha.
      </p>
      <EstadoDados
        carregando={recurso.carregando}
        erro={recurso.erro ? mensagemDoErro(recurso.erro) : null}
        aoTentarDeNovo={recurso.recarregar}
        vazio={!cfg}
        textoVazio="A configuração de e-mail não está disponível no momento."
      />
      {cfg && (
        <FormSMTP cfg={cfg} somenteLeitura={somenteLeitura} aoSalvar={() => recurso.recarregar()} />
      )}
    </section>
  );
}

function FormSMTP({
  cfg,
  somenteLeitura,
  aoSalvar,
}: {
  cfg: ConfiguracaoSMTP;
  somenteLeitura: boolean;
  aoSalvar: () => void;
}) {
  const f = useFormulario<CampoSMTP>(CAMPOS);
  const [habilitado, setHabilitado] = useState(cfg.habilitado);
  const [host, setHost] = useState(cfg.host);
  const [porta, setPorta] = useState(String(cfg.porta));
  const [usuario, setUsuario] = useState(cfg.usuario);
  const [senha, setSenha] = useState(cfg.senha);
  const [nomeRemetente, setNomeRemetente] = useState(cfg.nomeRemetente);
  const [emailRemetente, setEmailRemetente] = useState(cfg.emailRemetente);
  const [sucesso, setSucesso] = useState(false);

  async function aoEnviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar: () => {
        const erros: Partial<Record<CampoSMTP, string>> = {};
        if (!host.trim()) erros.host = 'Informe o endereço do servidor SMTP.';
        const portaNum = parseInt(porta, 10);
        if (!porta || isNaN(portaNum) || portaNum < 1 || portaNum > 65535)
          erros.porta = 'Porta inválida (1–65535).';
        if (!nomeRemetente.trim()) erros.nomeRemetente = 'Informe o nome do remetente.';
        if (!emailRemetente.trim())
          erros.emailRemetente = 'Informe o endereço de e-mail do remetente.';
        return erros;
      },
      acao: async () => {
        await salvarConfiguracaoSMTP({
          habilitado,
          host: host.trim(),
          porta: parseInt(porta, 10),
          usuario: usuario.trim(),
          senha,
          nomeRemetente: nomeRemetente.trim(),
          emailRemetente: emailRemetente.trim(),
        });
        setSucesso(true);
        aoSalvar();
        setTimeout(() => setSucesso(false), 4000);
      },
    });
  }

  return (
    <form
      className="formulario cartao"
      onSubmit={(e) => void aoEnviar(e)}
      noValidate
      aria-labelledby="form-smtp-titulo"
    >
      <h3 id="form-smtp-titulo">Servidor SMTP</h3>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      {sucesso && (
        <p className="aviso aviso--sucesso" role="status">
          Configuração salva com sucesso.
        </p>
      )}

      <label className="marcacao">
        <input
          type="checkbox"
          checked={habilitado}
          onChange={(e) => setHabilitado(e.target.checked)}
          disabled={somenteLeitura}
        />
        <span>Habilitar envio de e-mails pelo sistema</span>
      </label>

      <div className="formulario__grade">
        <Campo
          id={CAMPOS.host}
          rotulo="Servidor SMTP"
          tipo="text"
          valor={host}
          aoMudar={setHost}
          erro={f.erros.host}
          obrigatorio
          className="formulario__largo"
        />

        <Campo
          id={CAMPOS.porta}
          rotulo="Porta"
          tipo="text"
          valor={porta}
          aoMudar={setPorta}
          erro={f.erros.porta}
          obrigatorio
        />

        <Campo
          id={CAMPOS.usuario}
          rotulo="Usuário"
          tipo="text"
          valor={usuario}
          aoMudar={setUsuario}
          erro={f.erros.usuario}
          ajuda="Deixe em branco se o servidor não exigir autenticação."
        />

        <Campo
          id={CAMPOS.senha}
          rotulo="Senha"
          tipo="password"
          valor={senha}
          aoMudar={setSenha}
          erro={f.erros.senha}
          autoComplete="new-password"
          comToggleSenha
        />

        <Campo
          id={CAMPOS.nomeRemetente}
          rotulo="Nome do remetente"
          tipo="text"
          valor={nomeRemetente}
          aoMudar={setNomeRemetente}
          erro={f.erros.nomeRemetente}
          obrigatorio
        />

        <Campo
          id={CAMPOS.emailRemetente}
          rotulo="E-mail do remetente"
          tipo="email"
          valor={emailRemetente}
          aoMudar={setEmailRemetente}
          erro={f.erros.emailRemetente}
          obrigatorio
        />
      </div>

      {!somenteLeitura && (
        <div className="formulario__rodape acoes--fim">
          <BotaoEnviar
            enviando={f.enviando}
            texto="Salvar configuração"
            textoEnviando="Salvando…"
          />
        </div>
      )}
    </form>
  );
}
