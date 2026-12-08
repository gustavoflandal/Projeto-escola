import { useSearchParams } from 'react-router-dom';
import { Abas, type Aba } from '../../componentes/dados/Abas';
import { podeVerAuditoria } from '../../sessao/permissoes';
import { useSessao } from '../../sessao/useSessao';
import { TEXTOS_AUDITORIA as T } from '../../auditoria/textos';
import { PaginaNaoEncontrada } from '../PaginaNaoEncontrada';
import { ConsultaAuditoria } from './ConsultaAuditoria';
import { DetalheAuditoria } from './DetalheAuditoria';
import { IntegridadeAuditoria } from './IntegridadeAuditoria';

type ChaveAba = 'registros' | 'integridade';

const ABAS: readonly Aba<ChaveAba>[] = [
  { chave: 'registros', rotulo: T.abaRegistros },
  { chave: 'integridade', rotulo: T.abaIntegridade },
];

/** /auditoria: administração e coordenação; os demais perfis veem "não encontrada" (404). */
export function PaginaAuditoria() {
  const { usuario } = useSessao();
  const [params, setParams] = useSearchParams();
  if (!podeVerAuditoria(usuario)) return <PaginaNaoEncontrada />;

  const ativa: ChaveAba = params.get('aba') === 'integridade' ? 'integridade' : 'registros';

  function trocar(chave: ChaveAba) {
    setParams(chave === 'integridade' ? { aba: 'integridade' } : {}, { replace: true });
  }

  return (
    <main className="conteudo">
      <div className="pagina-cabecalho">
        <div className="pagina-cabecalho__texto">
          <h1>{T.consultaTitulo}</h1>
          <p className="pagina-cabecalho__subtitulo">{T.consultaSubtitulo}</p>
        </div>
      </div>
      <Abas rotulo={T.abasRotulo} abas={ABAS} ativa={ativa} aoTrocar={trocar}>
        {ativa === 'registros' ? <ConsultaAuditoria /> : <IntegridadeAuditoria />}
      </Abas>
    </main>
  );
}

/** /auditoria/:id */
export function PaginaDetalheAuditoria() {
  const { usuario } = useSessao();
  if (!podeVerAuditoria(usuario)) return <PaginaNaoEncontrada />;
  return <DetalheAuditoria />;
}
