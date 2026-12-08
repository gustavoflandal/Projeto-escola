import { useEffect, useRef, useState } from 'react';

interface Props {
  nome: string;
  senha: string;
  aoFechar: () => void;
}

/**
 * Mostra a senha temporária uma única vez (H-103). Ela só existe no estado desta
 * tela: ao fechar, ninguém consegue vê-la de novo.
 */
export function SenhaTemporaria({ nome, senha, aoFechar }: Props) {
  const refTitulo = useRef<HTMLHeadingElement>(null);
  const [copia, setCopia] = useState('');

  useEffect(() => {
    refTitulo.current?.focus();
  }, []);

  async function copiar() {
    try {
      if (!navigator.clipboard) throw new Error('sem área de transferência');
      await navigator.clipboard.writeText(senha);
      setCopia('Senha copiada.');
    } catch {
      setCopia('Não foi possível copiar. Selecione a senha e copie manualmente.');
    }
  }

  return (
    <section className="cartao cartao--destaque" aria-labelledby="senha-temporaria-titulo">
      <h3 id="senha-temporaria-titulo" ref={refTitulo} tabIndex={-1}>
        Senha temporária de {nome}
      </h3>
      <p>
        <strong>Anote ou copie agora: esta senha não será mostrada de novo.</strong> Entregue-a
        pessoalmente. No primeiro acesso, será preciso criar uma senha nova.
      </p>
      <p>
        <span className="so-leitor">Senha: </span>
        <code className="senha-temporaria" data-testid="senha-temporaria">
          {senha}
        </code>
      </p>
      <div className="acoes">
        <button type="button" className="botao botao--primario" onClick={() => void copiar()}>
          Copiar senha
        </button>
        <button type="button" className="botao botao--secundario" onClick={aoFechar}>
          Já anotei, fechar
        </button>
        <span role="status" className="texto-secundario">
          {copia}
        </span>
      </div>
    </section>
  );
}
