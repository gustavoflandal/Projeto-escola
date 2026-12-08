import { useCallback, useEffect, useMemo, type ReactNode } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useSessao } from '../../sessao/useSessao';
import {
  aplicarNaUrl,
  lerArmazenada,
  lerDaUrl,
  mesmaSelecao,
  salvarArmazenada,
  urlTemSelecao,
  validar,
  type Selecao,
} from './selecao';
import { ContextoSelecao } from './contextoSelecao';

export function ProvedorContexto({ children }: { children: ReactNode }) {
  const { turmas } = useSessao();
  const [params, setParams] = useSearchParams();

  const selecao = useMemo(() => {
    const bruta = urlTemSelecao(params) ? lerDaUrl(params) : lerArmazenada();
    return validar(bruta, turmas);
  }, [params, turmas]);

  // Mantém a URL e a memória local alinhadas com a seleção válida. Assim, trocar de
  // tela por um link sem parâmetros não reinicia a escolha.
  useEffect(() => {
    salvarArmazenada(selecao);
    if (!mesmaSelecao(lerDaUrl(params), selecao) || (urlTemSelecao(params) && !temValor(selecao))) {
      setParams((atuais) => aplicarNaUrl(atuais, selecao), { replace: true });
    }
  }, [selecao, params, setParams]);

  const alterar = useCallback(
    (parcial: Partial<Selecao>) => {
      const proxima = validar({ ...selecao, ...parcial }, turmas);
      salvarArmazenada(proxima);
      setParams((atuais) => aplicarNaUrl(atuais, proxima), { replace: true });
    },
    [selecao, turmas, setParams],
  );

  const valor = useMemo(() => ({ selecao, alterar }), [selecao, alterar]);
  return <ContextoSelecao.Provider value={valor}>{children}</ContextoSelecao.Provider>;
}

function temValor(selecao: Selecao): boolean {
  return selecao.turma !== null || selecao.periodo !== null || selecao.disciplina !== null;
}
