import { useEffect, useRef, useState } from 'react';
import { useLocation } from 'react-router-dom';
import { useContextoSelecao } from '../componentes/contexto/useContextoSelecao';
import { avisarImpressao } from './registrarImpressao';
import { TEXTOS_AUDITORIA as T } from './textos';

/**
 * Escuta `beforeprint` e avisa a auditoria. Se o aviso falhar, mostra uma faixa visível
 * dizendo que a impressão não foi registrada (o navegador não permite impedir a impressão).
 * Deve ficar dentro do ProvedorContexto.
 */
export function AvisoImpressao() {
  const local = useLocation();
  const { selecao } = useContextoSelecao();
  const [falhou, setFalhou] = useState<'falhou' | 'limite' | null>(null);
  const atual = useRef({ caminho: local.pathname, busca: local.search, turma: selecao.turma });

  useEffect(() => {
    atual.current = { caminho: local.pathname, busca: local.search, turma: selecao.turma };
  });

  useEffect(() => {
    const aoImprimir = () => {
      const { caminho, busca, turma } = atual.current;
      void avisarImpressao({ caminho, busca, turmaDoContexto: turma }).then((resultado) => {
        if (resultado === 'falhou' || resultado === 'limite') setFalhou(resultado);
        else if (resultado === 'registrado') setFalhou(null);
      });
    };
    window.addEventListener('beforeprint', aoImprimir);
    return () => window.removeEventListener('beforeprint', aoImprimir);
  }, []);

  if (!falhou) return null;
  return (
    <p className="aviso aviso--atencao aviso-impressao" role="alert">
      <span>{falhou === 'limite' ? T.impressaoLimite : T.impressaoNaoRegistrada}</span>
      <button type="button" className="botao botao--secundario" onClick={() => setFalhou(null)}>
        {T.fechar}
      </button>
    </p>
  );
}
