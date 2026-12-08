import { useMemo, useState, type FormEvent } from 'react';
import { gravarGradeHoraria, obterGradeHoraria } from '../../api/chamada';
import { mensagemM2 } from '../../api/erros';
import type { DiaSemana, GradeHoraria } from '../../api/tipos';
import type { TurmaResumo } from '../../api/sessao';
import { AvisoSemTurma } from '../../componentes/contexto/AvisoSemTurma';
import { useTurmaDoContexto } from '../../componentes/contexto/useTurmaDoContexto';
import { EstadoTela } from '../../componentes/dados/EstadoTela';
import { Tabela } from '../../componentes/dados/Tabela';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CaixaMarcacao, Campo, CampoSelecao } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario } from '../../componentes/formulario/useFormulario';
import { dataValida, formatarData, hojeIso } from '../../util/formato';
import './GradeHoraria.css';

const DIAS: readonly { valor: DiaSemana; rotulo: string }[] = [
  { valor: 1, rotulo: 'Segunda' },
  { valor: 2, rotulo: 'Terça' },
  { valor: 3, rotulo: 'Quarta' },
  { valor: 4, rotulo: 'Quinta' },
  { valor: 5, rotulo: 'Sexta' },
  { valor: 6, rotulo: 'Sábado' },
];
const AULAS_MINIMAS = 5;
const AULAS_MAXIMAS = 12;

/** Posição "dia-ordem" → disciplinaId. */
type Posicoes = Record<string, string>;
const posicao = (dia: DiaSemana, ordem: number) => `${dia}-${ordem}`;

/** /grade-horaria (D-24): só nas turmas por disciplina. */
export function PaginaGradeHoraria() {
  const { turma, semTurmas } = useTurmaDoContexto();
  return (
    <main className="conteudo pilha">
      <div className="pagina-cabecalho">
        <div className="pagina-cabecalho__texto">
          <h1 id="grade-titulo" tabIndex={-1}>
            Grade horária{turma ? ` — ${turma.nome}` : ''}
          </h1>
          {turma?.organizacao === 'por_disciplina' && (
            <p className="pagina-cabecalho__subtitulo texto-leitura">
              Quais aulas existem em cada dia. A chamada e as pendências seguem a versão vigente na
              data; mudar a grade não altera as aulas já lançadas.
            </p>
          )}
        </div>
      </div>
      {!turma ? (
        <AvisoSemTurma semTurmas={semTurmas} />
      ) : turma.organizacao !== 'por_disciplina' ? (
        <p className="aviso aviso--info" role="status">
          A turma {turma.nome} tem regente: a chamada é uma por dia e não usa grade horária.
        </p>
      ) : (
        <Grade key={turma.id} turma={turma} />
      )}
    </main>
  );
}

function Grade({ turma }: { turma: TurmaResumo }) {
  const [dataConsulta, setDataConsulta] = useState<string | null>(null);
  const [editando, setEditando] = useState(false);
  const [status, setStatus] = useState('');
  const foco = useDevolverFoco('grade-titulo');
  const recurso = useRecurso(
    `grade-horaria:${turma.id}:${dataConsulta ?? ''}`,
    () => obterGradeHoraria(turma.id, dataConsulta ?? undefined),
    // Mantém a grade à vista ao trocar de versão: o botão que recebe o foco não some.
    { manterAnterior: true },
  );
  const grade = recurso.dados;

  return (
    <div className="pilha">
      <p role="status" className="texto-secundario">
        {status}
      </p>
      {recurso.erro ? (
        <EstadoTela
          estado="erro"
          titulo="Não foi possível abrir a grade horária"
          acao={
            <button type="button" className="botao botao--secundario" onClick={recurso.recarregar}>
              Tentar de novo
            </button>
          }
        >
          {mensagemM2(recurso.erro)}
        </EstadoTela>
      ) : (
        !grade && <EstadoTela estado="carregando">Carregando a grade horária…</EstadoTela>
      )}
      {grade && !editando && (
        <>
          <div className="pagina-cabecalho">
            <p>
              {grade.vigenteDesde ? (
                <>
                  Versão que vale a partir de <strong>{formatarData(grade.vigenteDesde)}</strong>
                  {dataConsulta ? ` (consultada em ${formatarData(dataConsulta)})` : ''}.
                </>
              ) : (
                'A turma ainda não tem grade horária cadastrada.'
              )}
            </p>
            {turma.gerir && (
              <button
                type="button"
                id="grade-editar"
                className="botao botao--primario"
                onClick={(e) => {
                  foco.lembrar(e.currentTarget);
                  setStatus('');
                  setEditando(true);
                }}
              >
                {grade.vigenteDesde ? 'Nova versão da grade' : 'Cadastrar a grade'}
              </button>
            )}
          </div>
          {grade.vigenteDesde ? (
            <TabelaLeitura grade={grade} />
          ) : (
            <EstadoTela estado="vazio" titulo="Nenhuma grade cadastrada">
              {turma.gerir
                ? 'Cadastre a grade para a chamada saber quais aulas existem em cada dia.'
                : 'A coordenação ainda não cadastrou a grade desta turma.'}
            </EstadoTela>
          )}
          <Versoes grade={grade} aoVer={setDataConsulta} />
        </>
      )}
      {grade && editando && (
        <EditorGrade
          turma={turma}
          grade={grade}
          aoCancelar={() => foco.fechar(() => setEditando(false))}
          aoSalvar={(vigenteDesde) => {
            foco.fechar(() => {
              setEditando(false);
              setDataConsulta(vigenteDesde);
              setStatus(`Grade horária salva. Vale a partir de ${formatarData(vigenteDesde)}.`);
            });
            recurso.recarregar();
          }}
        />
      )}
    </div>
  );
}

/** Dias exibidos: segunda a sexta, e o sábado se houver aula nele (ou se pedido). */
function diasVisiveis(mostrarSabado: boolean): typeof DIAS {
  return mostrarSabado ? DIAS : DIAS.filter((d) => d.valor !== 6);
}

function totalAulas(grade: GradeHoraria): number {
  return Math.max(AULAS_MINIMAS, ...grade.itens.map((i) => i.ordem));
}

function TabelaLeitura({ grade }: { grade: GradeHoraria }) {
  const temSabado = grade.itens.some((i) => i.diaSemana === 6);
  const [sabado, setSabado] = useState(temSabado);
  const dias = diasVisiveis(sabado || temSabado);
  const ordens = Array.from({ length: totalAulas(grade) }, (_, i) => i + 1);
  const item = (dia: DiaSemana, ordem: number) =>
    grade.itens.find((i) => i.diaSemana === dia && i.ordem === ordem);

  return (
    <div className="pilha pilha--p">
      {!temSabado && (
        <CaixaMarcacao
          id="grade-sabado"
          rotulo="Mostrar o sábado"
          marcado={sabado}
          aoMudar={setSabado}
        />
      )}
      <Tabela legenda="Aulas da semana" className="grade-horaria tabela--zebra">
        <thead>
          <tr>
            <th scope="col">Aula</th>
            {dias.map((d) => (
              <th scope="col" key={d.valor}>
                {d.rotulo}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {ordens.map((ordem) => (
            <tr key={ordem}>
              <th scope="row">{ordem}ª aula</th>
              {dias.map((d) => {
                const i = item(d.valor, ordem);
                return (
                  <td key={d.valor}>
                    {i ? (
                      <span className="grade-horaria__celula">
                        <span className="grade-horaria__disciplina">{i.disciplina.nome}</span>
                        <span className="texto-secundario texto-pequeno">
                          {i.professor?.nome ?? 'professor a definir'}
                        </span>
                      </span>
                    ) : (
                      <span className="texto-secundario">
                        <span aria-hidden="true">—</span>
                        <span className="so-leitor">sem aula</span>
                      </span>
                    )}
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </Tabela>
    </div>
  );
}

function Versoes({ grade, aoVer }: { grade: GradeHoraria; aoVer: (data: string) => void }) {
  const outras = grade.versoes.filter((v) => v.vigenteDesde !== grade.vigenteDesde);
  if (grade.versoes.length === 0) return null;
  const ordenadas = [...grade.versoes].sort((a, b) => b.vigenteDesde.localeCompare(a.vigenteDesde));
  return (
    <section className="pilha pilha--p" aria-labelledby="grade-versoes-titulo">
      <h2 id="grade-versoes-titulo">Versões da grade</h2>
      {outras.length === 0 && <p className="texto-secundario">Só existe esta versão.</p>}
      <ul className="grade-horaria__versoes">
        {ordenadas.map((v) => (
          <li key={v.vigenteDesde}>
            {v.vigenteDesde === grade.vigenteDesde ? (
              <span>
                A partir de {formatarData(v.vigenteDesde)} <span className="selo">em exibição</span>
              </span>
            ) : (
              <button
                type="button"
                className="botao botao--secundario"
                onClick={() => aoVer(v.vigenteDesde)}
              >
                Ver a versão de {formatarData(v.vigenteDesde)}
              </button>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}

function EditorGrade({
  turma,
  grade,
  aoCancelar,
  aoSalvar,
}: {
  turma: TurmaResumo;
  grade: GradeHoraria;
  aoCancelar: () => void;
  aoSalvar: (vigenteDesde: string) => void;
}) {
  const campos = useMemo(() => ({ vigenteDesde: 'grade-vigente-desde' }), []);
  const f = useFormulario<'vigenteDesde'>(campos);
  const [vigenteDesde, setVigenteDesde] = useState(hojeIso());
  const [posicoes, setPosicoes] = useState<Posicoes>(() =>
    Object.fromEntries(grade.itens.map((i) => [posicao(i.diaSemana, i.ordem), i.disciplina.id])),
  );
  const temSabado = grade.itens.some((i) => i.diaSemana === 6);
  const [sabado, setSabado] = useState(temSabado);
  const [quantas, setQuantas] = useState(totalAulas(grade));
  const dias = diasVisiveis(sabado);
  const ordens = Array.from({ length: quantas }, (_, i) => i + 1);
  const opcoes = turma.disciplinas.map((d) => ({ valor: d.id, rotulo: d.nome }));
  const ultimaVazia = DIAS.every((d) => !posicoes[posicao(d.valor, quantas)]);
  const sabadoVazio = ordens.every((o) => !posicoes[posicao(6, o)]);

  async function enviar(evento: FormEvent) {
    await f.enviar(evento, {
      validar: () =>
        dataValida(vigenteDesde)
          ? {}
          : { vigenteDesde: 'Informe a partir de quando a grade vale.' },
      acao: async () => {
        const itens = Object.entries(posicoes)
          .filter(([chave, disciplinaId]) => {
            const [dia, ordem] = chave.split('-').map(Number);
            return disciplinaId !== '' && (dia !== 6 || sabado) && (ordem ?? 0) <= quantas;
          })
          .map(([chave, disciplinaId]) => {
            const [dia, ordem] = chave.split('-').map(Number);
            return { diaSemana: dia as DiaSemana, ordem: ordem as number, disciplinaId };
          })
          .sort((a, b) => a.diaSemana - b.diaSemana || a.ordem - b.ordem);
        await gravarGradeHoraria(turma.id, { vigenteDesde, itens });
        aoSalvar(vigenteDesde);
      },
    });
  }

  return (
    <form
      className="formulario cartao pilha"
      onSubmit={(e) => void enviar(e)}
      noValidate
      aria-labelledby="grade-editor-titulo"
    >
      <h2 id="grade-editor-titulo" tabIndex={-1}>
        {grade.vigenteDesde ? 'Nova versão da grade horária' : 'Cadastrar a grade horária'}
      </h2>
      <p className="texto-secundario">
        Escolha a disciplina de cada aula. Uma versão com a mesma data substitui a anterior; com
        outra data, a anterior continua valendo até a véspera.
      </p>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="formulario__grade">
        <Campo
          id="grade-vigente-desde"
          rotulo="Vale a partir de"
          tipo="date"
          valor={vigenteDesde}
          aoMudar={setVigenteDesde}
          erro={f.erros.vigenteDesde}
          obrigatorio
          focoInicial
        />
        <CaixaMarcacao
          id="grade-editor-sabado"
          rotulo="Mostrar o sábado"
          marcado={sabado}
          aoMudar={(marcado) => {
            if (marcado || sabadoVazio) setSabado(marcado);
          }}
          ajuda={!sabadoVazio && sabado ? 'Esvazie as aulas de sábado para escondê-lo.' : undefined}
        />
      </div>
      <Tabela legenda="Disciplina de cada aula da semana" className="grade-horaria">
        <thead>
          <tr>
            <th scope="col">Aula</th>
            {dias.map((d) => (
              <th scope="col" key={d.valor}>
                {d.rotulo}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {ordens.map((ordem) => (
            <tr key={ordem}>
              <th scope="row">{ordem}ª aula</th>
              {dias.map((d) => {
                const chave = posicao(d.valor, ordem);
                return (
                  <td key={d.valor}>
                    <CampoSelecao
                      id={`grade-${chave}`}
                      rotulo={`${d.rotulo}, ${ordem}ª aula`}
                      className="campo--rotulo-oculto grade-horaria__campo"
                      valor={posicoes[chave] ?? ''}
                      aoMudar={(valor) => setPosicoes((atual) => ({ ...atual, [chave]: valor }))}
                      opcoes={opcoes}
                      opcaoVazia="— sem aula"
                    />
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </Tabela>
      <div className="acoes">
        <button
          type="button"
          className="botao botao--secundario"
          aria-disabled={quantas >= AULAS_MAXIMAS ? true : undefined}
          onClick={() => setQuantas((q) => Math.min(AULAS_MAXIMAS, q + 1))}
        >
          Acrescentar uma aula por dia
        </button>
        {quantas > 1 && ultimaVazia && (
          <button
            type="button"
            className="botao botao--secundario"
            onClick={() => setQuantas((q) => Math.max(1, q - 1))}
          >
            Tirar a {quantas}ª aula
          </button>
        )}
      </div>
      <div className="formulario__rodape">
        <BotaoEnviar enviando={f.enviando} texto="Salvar a grade" textoEnviando="Salvando…" />
        <button type="button" className="botao botao--secundario" onClick={aoCancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}
