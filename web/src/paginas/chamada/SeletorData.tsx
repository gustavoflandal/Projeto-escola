import { useState } from 'react';
import { dataValida, diaDaSemana, formatarData, somarDias } from '../../util/formato';

interface Props {
  data: string;
  hoje: string;
  aoMudar: (data: string) => void;
}

/** Data da chamada: hoje por padrão; datas futuras ficam bloqueadas. */
export function SeletorData(props: Props) {
  // A chave reinicia o campo quando a data muda por fora (botões, URL).
  return <Seletor key={props.data} {...props} />;
}

function Seletor({ data, hoje, aoMudar }: Props) {
  const [valor, setValor] = useState(data);
  const [erro, setErro] = useState<string | null>(null);
  const ehHoje = data >= hoje;

  function aplicar(novo: string) {
    setValor(novo);
    if (!dataValida(novo)) return;
    if (novo > hoje) {
      setErro('Datas futuras ficam bloqueadas: a chamada só pode ser lançada até hoje.');
      return;
    }
    setErro(null);
    if (novo !== data) aoMudar(novo);
  }

  return (
    <div className="chamada__data">
      <div className="campo">
        <label className="campo__rotulo" htmlFor="chamada-data">
          Data
        </label>
        <input
          id="chamada-data"
          type="date"
          value={valor}
          max={hoje}
          onChange={(e) => aplicar(e.target.value)}
          aria-invalid={erro ? true : undefined}
          aria-describedby={erro ? 'chamada-data-erro' : 'chamada-data-dia'}
        />
        {erro ? (
          <span id="chamada-data-erro" className="campo__erro">
            {erro}
          </span>
        ) : (
          <span id="chamada-data-dia" className="campo__ajuda">
            {diaDaSemana(data)}
            {ehHoje ? ' (hoje)' : ''}
          </span>
        )}
      </div>
      <div className="acoes chamada__botoes-navegacao">
        <button
          type="button"
          className="botao botao--secundario"
          aria-label={`Dia anterior (${formatarData(somarDias(data, -1))})`}
          onClick={() => aoMudar(somarDias(data, -1))}
        >
          Dia anterior
        </button>
        <button
          type="button"
          className="botao botao--secundario"
          aria-label={
            ehHoje
              ? 'Próximo dia (indisponível: datas futuras ficam bloqueadas)'
              : `Próximo dia (${formatarData(somarDias(data, 1))})`
          }
          aria-disabled={ehHoje ? true : undefined}
          onClick={() => {
            if (!ehHoje) aoMudar(somarDias(data, 1));
          }}
        >
          Próximo dia
        </button>
        {!ehHoje && (
          <button type="button" className="botao botao--secundario" onClick={() => aoMudar(hoje)}>
            Hoje
          </button>
        )}
      </div>
    </div>
  );
}
