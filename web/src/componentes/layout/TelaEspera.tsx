import './TelaEspera.css';

interface Props {
  texto: string;
  acao?: { rotulo: string; aoAcionar: () => void };
}

export function TelaEspera({ texto, acao }: Props) {
  return (
    <main className="tela-espera">
      <p role="status" className="tela-espera__texto">
        {texto}
      </p>
      {acao && (
        <button type="button" className="botao botao--secundario" onClick={acao.aoAcionar}>
          {acao.rotulo}
        </button>
      )}
    </main>
  );
}
