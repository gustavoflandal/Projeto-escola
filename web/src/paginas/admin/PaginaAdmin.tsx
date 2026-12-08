import { useSearchParams } from 'react-router-dom';
import { Abas, type Aba } from '../../componentes/dados/Abas';
import { ehAdministrador, podeVerAdministracao } from '../../sessao/permissoes';
import { useSessao } from '../../sessao/useSessao';
import { AbaAnosLetivos } from './AbaAnosLetivos';
import { AbaDisciplinas } from './AbaDisciplinas';
import { AbaEmail } from './AbaEmail';
import { AbaEscola } from './AbaEscola';
import { AbaPerfilAvaliacao } from './perfil/AbaPerfilAvaliacao';
import { AbaTurmas } from './AbaTurmas';
import { AbaUsuarios } from './AbaUsuarios';
import { MatrizAuditoria } from './MatrizAuditoria';

type ChaveAba =
  | 'escola'
  | 'disciplinas'
  | 'usuarios'
  | 'anos-letivos'
  | 'perfil-avaliacao'
  | 'turmas'
  | 'email'
  | 'auditoria';

const ABAS: readonly Aba<ChaveAba>[] = [
  { chave: 'escola', rotulo: 'Escola' },
  { chave: 'disciplinas', rotulo: 'Disciplinas' },
  { chave: 'usuarios', rotulo: 'Usuários' },
  { chave: 'anos-letivos', rotulo: 'Anos letivos' },
  { chave: 'perfil-avaliacao', rotulo: 'Perfil de avaliação' },
  { chave: 'turmas', rotulo: 'Turmas' },
  { chave: 'email', rotulo: 'E-mail' },
  { chave: 'auditoria', rotulo: 'Auditoria' },
];

function ehAba(valor: string | null): valor is ChaveAba {
  return ABAS.some((aba) => aba.chave === valor);
}

/** /admin — administração escreve; coordenação vê tudo em leitura (contrato M1, seção 4). */
export function PaginaAdmin() {
  const { usuario } = useSessao();
  const [params, setParams] = useSearchParams();
  const ativa: ChaveAba = ehAba(params.get('aba')) ? (params.get('aba') as ChaveAba) : 'escola';

  if (!podeVerAdministracao(usuario)) {
    return (
      <main className="conteudo">
        <h1>Administração</h1>
        <p className="aviso aviso--atencao">
          Esta área é da coordenação e da administração da escola.
        </p>
      </main>
    );
  }

  const somenteLeitura = !ehAdministrador(usuario);

  function trocar(chave: ChaveAba) {
    setParams(
      (atuais) => {
        const novos = new URLSearchParams(atuais);
        novos.set('aba', chave);
        return novos;
      },
      { replace: true },
    );
  }

  return (
    <main className="conteudo">
      <div className="pagina-cabecalho">
        <div className="pagina-cabecalho__texto">
          <h1>Administração</h1>
          <p className="pagina-cabecalho__subtitulo">
            Dados da escola, disciplinas, contas de acesso, anos letivos, perfil de avaliação,
            turmas, envio de e-mail e auditoria.
          </p>
        </div>
      </div>
      {somenteLeitura && (
        <p className="aviso aviso--info">
          Você vê estes dados em modo de leitura. As alterações são feitas pela administração da
          escola.
        </p>
      )}
      <Abas rotulo="Áreas da administração" abas={ABAS} ativa={ativa} aoTrocar={trocar}>
        {ativa === 'escola' && <AbaEscola somenteLeitura={somenteLeitura} />}
        {ativa === 'disciplinas' && <AbaDisciplinas somenteLeitura={somenteLeitura} />}
        {ativa === 'usuarios' && <AbaUsuarios somenteLeitura={somenteLeitura} />}
        {ativa === 'anos-letivos' && <AbaAnosLetivos somenteLeitura={somenteLeitura} />}
        {ativa === 'perfil-avaliacao' && <AbaPerfilAvaliacao somenteLeitura={somenteLeitura} />}
        {ativa === 'turmas' && <AbaTurmas somenteLeitura={somenteLeitura} />}
        {ativa === 'email' && <AbaEmail somenteLeitura={somenteLeitura} />}
        {ativa === 'auditoria' && <MatrizAuditoria somenteLeitura={somenteLeitura} />}
      </Abas>
    </main>
  );
}
