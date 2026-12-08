import { useCallback, useEffect, useRef, useState } from 'react';

interface Resultado<T> {
  chave: string;
  versao: number;
  dados?: T;
  erro?: unknown;
}

/**
 * Carrega um recurso da API para a chave informada (ex.: id da turma).
 * - `carregando` é derivado: verdadeiro enquanto o resultado não é da chave e versão atuais;
 * - dados de outra chave nunca aparecem (trocar de turma não mostra os alunos da anterior);
 * - `recarregar()` busca de novo mantendo os dados atuais à vista;
 * - `substituir()` troca os dados localmente (ex.: lista devolvida por uma ação).
 * Com `chave` nula, nada é carregado.
 *
 * `manterAnterior`: enquanto a nova chave carrega, continua mostrando os dados da anterior
 * (ex.: trocar de página numa lista paginada sem a tabela sumir e voltar).
 */
export function useRecurso<T>(
  chave: string | null,
  carregar: () => Promise<T>,
  { manterAnterior = false }: { manterAnterior?: boolean } = {},
) {
  const [versao, setVersao] = useState(0);
  const [resultado, setResultado] = useState<Resultado<T> | null>(null);
  const refCarregar = useRef(carregar);

  useEffect(() => {
    refCarregar.current = carregar;
  });

  useEffect(() => {
    if (chave === null) return undefined;
    let ativo = true;
    refCarregar.current().then(
      (dados) => {
        if (ativo) setResultado({ chave, versao, dados });
      },
      (erro: unknown) => {
        if (ativo) setResultado({ chave, versao, erro });
      },
    );
    return () => {
      ativo = false;
    };
  }, [chave, versao]);

  const recarregar = useCallback(() => setVersao((v) => v + 1), []);

  const substituir = useCallback(
    (dados: T) => {
      if (chave !== null) setResultado({ chave, versao, dados });
    },
    [chave, versao],
  );

  const daChave = resultado !== null && resultado.chave === chave;
  return {
    dados: daChave || manterAnterior ? resultado?.dados : undefined,
    erro: daChave && resultado.versao === versao ? resultado.erro : undefined,
    carregando: chave !== null && (!daChave || resultado.versao !== versao),
    recarregar,
    substituir,
  };
}
