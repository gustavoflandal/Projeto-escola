import type { Modalidade } from '../../api/notas';
import type { CelulaDisciplina } from '../../api/tipos';
import { ROTULO_MODALIDADE } from '../modalidade/textos';
import { T_DETALHE } from './textos';

/**
 * Detalhe por período (M9a, 10.4): a modalidade, a composição reduzida e a cobertura certa para ela,
 * como o servidor mandou. No período por notas, "N de M instrumentos avaliados" e nunca "0 de 0 objetivos".
 */
export function DetalhePeriodos({
  celula,
  nomePeriodo,
}: {
  celula: CelulaDisciplina;
  /** "1º bimestre", "2º bimestre"... */
  nomePeriodo: (numero: number) => string;
}) {
  const modalidades = celula.modalidades ?? [];
  if (modalidades.length === 0) return null;
  return (
    <section aria-label={T_DETALHE.titulo} className="quadro__detalhe">
      <h3>{T_DETALHE.titulo}</h3>
      <ul>
        {modalidades.map((modalidade: Modalidade, i) => {
          const cobertura = celula.cobertura?.[i] ?? null;
          const objetivos = cobertura?.objetivos ?? null;
          const instrumentos = cobertura?.instrumentos ?? null;
          return (
            <li key={i}>
              <strong>{nomePeriodo(i + 1)}:</strong> {ROTULO_MODALIDADE[modalidade]}
              <ul>
                {objetivos && (
                  <li>{T_DETALHE.objetivos(objetivos.avaliados, objetivos.cadastrados)}</li>
                )}
                {instrumentos && (
                  <li>{T_DETALHE.instrumentos(instrumentos.avaliados, instrumentos.aplicados)}</li>
                )}
                {celula.composicaoReduzida?.[i] === true && <li>{T_DETALHE.composicaoReduzida}</li>}
              </ul>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
