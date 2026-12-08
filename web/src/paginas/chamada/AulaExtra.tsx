// Aula extra fora da grade horária (D-25, seção 8 do contrato M2): criar e excluir.
import { useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import { criarAulaExtra, excluirAulaExtra } from '../../api/chamada';
import { mensagemM2 } from '../../api/erros';
import type { AulaChamada } from '../../api/tipos';
import type { DisciplinaResumo } from '../../api/sessao';
import { Confirmacao } from '../../componentes/dados/Confirmacao';
import { useDevolverFoco } from '../../componentes/dados/useDevolverFoco';
import { GrupoOpcoes } from '../../componentes/formulario/GrupoOpcoes';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { rotuloAula } from './rotulos';

const ID_BOTAO = 'chamada-aula-extra';
const ID_GRUPO = 'aula-extra-disciplina';

interface PropsCriar {
  turmaId: string;
  data: string;
  /** Disciplinas que o usuário lança na turma (administração: todas as da turma). */
  disciplinas: DisciplinaResumo[];
  /** Recebe a aula criada (201), já com `extra: true`. */
  aoCriar: (aula: AulaChamada) => void;
}

/**
 * Botão "Aula extra": abre, em linha, a escolha da disciplina e cria a aula no dia.
 * O foco vai para a escolha ao abrir e volta ao botão ao cancelar (Cancelar ou Esc).
 */
export function CriarAulaExtra({ turmaId, data, disciplinas, aoCriar }: PropsCriar) {
  const [aberto, setAberto] = useState(false);
  const unica = disciplinas.length === 1 ? (disciplinas[0]?.id ?? '') : '';
  const [disciplinaId, setDisciplinaId] = useState(unica);
  const [erroCampo, setErroCampo] = useState<string | undefined>(undefined);
  const [erroGeral, setErroGeral] = useState<string | null>(null);
  const [enviando, setEnviando] = useState(false);
  const refForm = useRef<HTMLFormElement>(null);
  const refErro = useRef<HTMLParagraphElement>(null);
  const foco = useDevolverFoco('chamada-titulo');

  function abrir() {
    foco.lembrar(ID_BOTAO);
    flushSync(() => {
      setAberto(true);
      setDisciplinaId(unica);
      setErroCampo(undefined);
      setErroGeral(null);
    });
    focarEscolha();
  }

  function focarEscolha() {
    const marcada = refForm.current?.querySelector<HTMLInputElement>('input[type="radio"]:checked');
    const primeira = refForm.current?.querySelector<HTMLInputElement>('input[type="radio"]');
    (marcada ?? primeira)?.focus();
  }

  function cancelar() {
    foco.fechar(() => setAberto(false));
  }

  async function aoEnviar(evento: FormEvent) {
    evento.preventDefault();
    if (enviando) return;
    if (!disciplinas.some((d) => d.id === disciplinaId)) {
      flushSync(() => setErroCampo('Escolha a disciplina da aula extra.'));
      focarEscolha();
      return;
    }
    setErroCampo(undefined);
    setErroGeral(null);
    setEnviando(true);
    try {
      const aula = await criarAulaExtra(turmaId, data, disciplinaId);
      setEnviando(false);
      setAberto(false);
      aoCriar({ ...aula, extra: true });
    } catch (erro) {
      setEnviando(false);
      flushSync(() =>
        setErroGeral(mensagemM2(erro, 'Turma não encontrada ou fora do seu alcance.')),
      );
      refErro.current?.focus();
    }
  }

  if (!aberto) {
    return (
      <div className="acoes">
        <button
          id={ID_BOTAO}
          type="button"
          className="botao botao--secundario"
          aria-describedby="chamada-aula-extra-ajuda"
          onClick={abrir}
        >
          Aula extra
        </button>
        <span id="chamada-aula-extra-ajuda" className="texto-secundario">
          Para uma reposição ou troca de aula que não está na grade horária.
        </span>
      </div>
    );
  }

  return (
    <form
      ref={refForm}
      className="formulario cartao chamada__aula-extra"
      aria-labelledby="chamada-aula-extra-titulo"
      noValidate
      onSubmit={(e) => void aoEnviar(e)}
      onKeyDown={(evento) => {
        if (evento.key !== 'Escape') return;
        evento.preventDefault();
        evento.stopPropagation();
        cancelar();
      }}
    >
      <h2 id="chamada-aula-extra-titulo">Nova aula extra</h2>
      <p className="texto-secundario">
        A aula extra entra depois das aulas do dia e recebe chamada e conteúdo como as outras.
        Enquanto estiver vazia, você pode excluí-la.
      </p>
      {erroGeral && <AvisoErro ref={refErro}>{erroGeral}</AvisoErro>}
      <GrupoOpcoes
        id={ID_GRUPO}
        legenda="Disciplina da aula extra"
        nome="aula-extra-disciplina"
        valor={disciplinaId}
        opcoes={disciplinas.map((d) => ({ valor: d.id, titulo: d.nome }))}
        aoMudar={(valor) => {
          setDisciplinaId(valor);
          setErroCampo(undefined);
        }}
        erro={erroCampo}
      />
      <div className="acoes">
        <BotaoEnviar enviando={enviando} texto="Criar aula extra" textoEnviando="Criando…" />
        <button type="button" className="botao botao--secundario" onClick={cancelar}>
          Cancelar
        </button>
      </div>
    </form>
  );
}

interface PropsExcluir {
  turmaId: string;
  data: string;
  aula: AulaChamada;
  /** Chamado depois do 204, com a ordem da aula excluída. */
  aoExcluir: (ordem: number) => void;
}

/** "Excluir aula extra", com confirmação em linha (foco em Cancelar). */
export function ExcluirAulaExtra({ turmaId, data, aula, aoExcluir }: PropsExcluir) {
  const [erro, setErro] = useState<string | null>(null);

  async function confirmar(): Promise<boolean> {
    setErro(null);
    try {
      await excluirAulaExtra(turmaId, data, aula.ordem);
      aoExcluir(aula.ordem);
      return true;
    } catch (e) {
      setErro(
        mensagemM2(e, 'Esta aula não existe mais ou não está ao seu alcance. Atualize a página.'),
      );
      return false;
    }
  }

  return (
    <>
      <Confirmacao
        idBotao="chamada-excluir-extra"
        rotulo="Excluir aula extra"
        pergunta={`Excluir a ${rotuloAula(aula)}? Ela ainda não tem chamada nem conteúdo.`}
        textoConfirmar="Excluir"
        textoConfirmando="Excluindo…"
        variante="perigo"
        aoConfirmar={confirmar}
      />
      {erro && (
        <p className="aviso aviso--erro" role="alert">
          {erro}
        </p>
      )}
    </>
  );
}
