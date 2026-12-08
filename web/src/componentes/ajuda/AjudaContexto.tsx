import { useCallback, useMemo, useState, type ReactNode } from 'react';
import { ContextoAjuda } from './contextoAjuda';

export { AjudaProvider };

function AjudaProvider({ children }: { children: ReactNode }) {
  const [aberto, setAberto] = useState(false);

  const alternarAjuda = useCallback(() => {
    setAberto((anterior) => !anterior);
  }, []);

  const fecharAjuda = useCallback(() => {
    setAberto(false);
  }, []);

  const valor = useMemo(
    () => ({ aberto, alternarAjuda, fecharAjuda }),
    [aberto, alternarAjuda, fecharAjuda],
  );

  return <ContextoAjuda.Provider value={valor}>{children}</ContextoAjuda.Provider>;
}
