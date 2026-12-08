import { useId } from 'react';
import type { PreferenciaTema } from './tema';
import { useTema } from './useTema';
import './AlternadorTema.css';

const OPCOES: { valor: PreferenciaTema; rotulo: string }[] = [
  { valor: 'claro', rotulo: 'Claro' },
  { valor: 'escuro', rotulo: 'Escuro' },
  { valor: 'sistema', rotulo: 'Sistema' },
];

export function AlternadorTema() {
  const { preferencia, definirPreferencia } = useTema();
  const nome = useId();

  return (
    <fieldset className="alternador-tema">
      <legend className="alternador-tema__legenda">Tema</legend>
      <div className="alternador-tema__opcoes">
        {OPCOES.map((opcao) => (
          <label key={opcao.valor} className="alternador-tema__opcao">
            <input
              type="radio"
              name={nome}
              value={opcao.valor}
              checked={preferencia === opcao.valor}
              onChange={() => definirPreferencia(opcao.valor)}
            />
            <span>{opcao.rotulo}</span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
