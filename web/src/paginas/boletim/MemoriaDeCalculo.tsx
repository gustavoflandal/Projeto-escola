import type { DadosBoletim, LinhaBoletim, MemoriaCalculo } from '../../api/tipos';
import { formatarNota } from '../../util/formato';
import { ordinalPeriodo } from '../../util/periodo';
import { boletimTemNotas } from './boletimTemNotas';
import { MemoriaDeNotas } from './MemoriaDeNotas';
import { T_MEMORIA } from './textos';

/** As linhas da memória de um perfil: versão, escala, conversão, critérios e aprovação. */
function LinhasDaMemoria({ memoria }: { memoria: MemoriaCalculo }) {
  const casas = memoria.escala.casasDecimais;
  return (
    <ul className="boletim__memoria-lista">
      <li>{T_MEMORIA.perfil(memoria.perfilVersao)}</li>
      <li>
        {T_MEMORIA.escala(
          formatarNota(memoria.escala.minima, casas),
          formatarNota(memoria.escala.maxima, casas),
          casas,
        )}
      </li>
      <li>
        {T_MEMORIA.conversao[memoria.conversao.forma]}
        {memoria.conversao.forma === 'tabela' && memoria.conversao.faixas.length > 0 && (
          <ul>
            {memoria.conversao.faixas.map((f, i) => (
              <li key={i}>
                {T_MEMORIA.faixa(i + 1, formatarNota(f.percentualDe), formatarNota(f.nota, casas))}
              </li>
            ))}
          </ul>
        )}
      </li>
      <li>{T_MEMORIA.denominador[memoria.criterioDenominador]}</li>
      <li>{T_MEMORIA.mediaAnual[memoria.criterioMediaAnual]}</li>
      <li>{T_MEMORIA.mediaFinal[memoria.mediaFinal]}</li>
      <li>{T_MEMORIA.base[memoria.baseAprovacao](formatarNota(memoria.notaAprovacao, casas))}</li>
    </ul>
  );
}

/** A faixa usada em cada período, por disciplina (só com a conversão por tabela de faixas). */
function FaixasUsadas({
  disciplinas,
  topo,
  total,
}: {
  disciplinas: LinhaBoletim[];
  topo: MemoriaCalculo;
  total: number;
}) {
  const linhas: string[] = [];
  for (const d of disciplinas) {
    const memoria = d.memoriaCalculo ?? topo;
    if (memoria.conversao.forma !== 'tabela') continue;
    (d.faixasUsadas ?? []).forEach((indice, i) => {
      if (indice === null || indice === undefined) return;
      linhas.push(T_MEMORIA.faixaUsada(d.nome, ordinalPeriodo(i + 1, total), indice + 1));
    });
  }
  if (linhas.length === 0) return null;
  return (
    <>
      <h3 className="boletim__memoria-subtitulo">{T_MEMORIA.faixasUsadasTitulo}</h3>
      <ul className="boletim__memoria-lista">
        {linhas.map((l) => (
          <li key={l}>{l}</li>
        ))}
      </ul>
    </>
  );
}

/**
 * Memória de cálculo do boletim (RF-BOL-08; contrato M8, 11.4): perfil, conversão, faixa usada em
 * cada período e, havendo ajuste, a nota calculada, a nota ajustada e a justificativa. Só exibe o
 * que o servidor mandou.
 */
export function MemoriaDeCalculo({ dados }: { dados: DadosBoletim }) {
  const topo = dados.memoriaCalculo;
  const total = dados.perfil.quantidadePeriodos;
  const casas = topo.escala.casasDecimais;
  const comAjuste = dados.disciplinas.filter((d) => d.ajuste !== null);
  const proprias = dados.disciplinas.filter((d) => d.memoriaCalculo !== undefined);

  return (
    <section className="boletim__memoria" aria-labelledby="boletim-memoria-titulo">
      <h2 id="boletim-memoria-titulo" className="boletim__memoria-titulo">
        {T_MEMORIA.titulo}
      </h2>
      <p className="texto-secundario">{T_MEMORIA.apoio}</p>
      <LinhasDaMemoria memoria={topo} />

      {proprias.map((d) =>
        d.memoriaCalculo ? (
          <div key={d.id}>
            <h3 className="boletim__memoria-subtitulo">{T_MEMORIA.disciplina(d.nome)}</h3>
            <LinhasDaMemoria memoria={d.memoriaCalculo} />
          </div>
        ) : null,
      )}

      <FaixasUsadas disciplinas={dados.disciplinas} topo={topo} total={total} />

      {boletimTemNotas(dados) && <MemoriaDeNotas dados={dados} />}

      {comAjuste.length > 0 && (
        <>
          <h3 className="boletim__memoria-subtitulo">{T_MEMORIA.ajusteTitulo}</h3>
          <ul className="boletim__memoria-lista">
            {comAjuste.map((d) => {
              const a = d.ajuste;
              if (!a) return null;
              const c = d.memoriaCalculo?.escala.casasDecimais ?? casas;
              const calculada = formatarNota(a.notaCalculadaNoAjuste, c);
              const ajustada = formatarNota(a.nota, c);
              // D-68 B: o servidor envia `justificativa: null` a quem não a vê no quadro; a tela só mostra o
              // que vem, sem rótulo vazio. O boletim impresso (HTML do servidor) não passa por aqui.
              const texto = a.valido
                ? a.justificativa !== null
                  ? T_MEMORIA.ajusteValido(d.nome, calculada, ajustada, a.justificativa)
                  : T_MEMORIA.ajusteValidoSemJustificativa(d.nome, calculada, ajustada)
                : a.justificativa !== null
                  ? T_MEMORIA.ajusteInvalido(d.nome, ajustada, calculada, a.justificativa)
                  : T_MEMORIA.ajusteInvalidoSemJustificativa(d.nome, ajustada, calculada);
              return <li key={d.id}>{texto}</li>;
            })}
          </ul>
        </>
      )}
    </section>
  );
}
