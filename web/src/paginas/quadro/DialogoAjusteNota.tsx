import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from 'react';
import { ajustarNotaFinal, retirarAjusteNotaFinal } from '../../api/ajusteNota';
import { ErroApi } from '../../api/cliente';
import { mensagemDoErro } from '../../api/erros';
import type { CelulaDisciplina } from '../../api/tipos';
import { Campo, CampoTextoLongo } from '../../componentes/formulario/Campo';
import { formatarNota } from '../../util/formato';
import { ordinalPeriodo } from '../../util/periodo';
import { DetalhePeriodos } from './DetalhePeriodos';
import './AjusteNota.css';
import {
  CODIGOS_DO_CAMPO_NOTA,
  CODIGOS_QUE_DESATUALIZAM,
  MENSAGENS_AJUSTE,
  T_AJUSTE,
} from './textos';

const LIMITE_JUSTIFICATIVA = 500;

interface Props {
  turmaId: string;
  alunoId: string;
  alunoNome: string;
  celula: CelulaDisciplina;
  /** Casas da escala do perfil, só para completar o texto exibido. */
  casas: number;
  /** Quantidade de períodos do perfil, para nomear cada um no detalhe. */
  totalPeriodos: number;
  /** A célula nova, devolvida pelo servidor depois de salvar. */
  aoSalvar: (celula: CelulaDisciplina) => void;
  /** O ajuste foi retirado (204): quem chama busca a célula de novo. */
  aoRetirar: () => Promise<void>;
  /** Um erro mostrou que a tela está desatualizada (período fechado, ajuste desligado...). */
  aoDesatualizar: () => void;
  /** Fecha o diálogo; quem chama devolve o foco ao botão que abriu. */
  aoFechar: () => void;
}

/** Sem conversão para número: só o separador, para o texto digitado seguir o padrão da API. */
function notaParaEnvio(digitado: string): string {
  return digitado.trim().replace(',', '.');
}

/**
 * Diálogo modal do ajuste da nota final (contrato M8, 11.3; D-43). O intervalo permitido é só
 * informação: quem confere é o servidor (422 AJUSTE_FORA_DO_LIMITE / AJUSTE_FORA_DA_ESCALA), e o
 * erro aparece no campo. A justificativa leva, logo abaixo, a orientação de LGPD (10.9).
 */
export function DialogoAjusteNota({
  turmaId,
  alunoId,
  alunoNome,
  celula,
  casas,
  totalPeriodos,
  aoSalvar,
  aoRetirar,
  aoDesatualizar,
  aoFechar,
}: Props) {
  const ref = useRef<HTMLDialogElement>(null);
  const refNota = useRef<HTMLInputElement>(null);
  const refJustificativa = useRef<HTMLTextAreaElement>(null);

  const ajusteAtual = celula.ajuste;
  const [nota, setNota] = useState(ajusteAtual ? ajusteAtual.nota.replace('.', ',') : '');
  const [justificativa, setJustificativa] = useState(ajusteAtual?.justificativa ?? '');
  const [erroNota, setErroNota] = useState<string | undefined>();
  const [erroJustificativa, setErroJustificativa] = useState<string | undefined>();
  const [erroGeral, setErroGeral] = useState<string | undefined>();
  const [ocupado, setOcupado] = useState<'salvando' | 'retirando' | null>(null);
  const ocupadoRef = useRef(false);

  // Abre como modal: o navegador prende o foco e torna o resto da página inerte. Onde não há
  // showModal (testes), o atributo `open` mostra o diálogo e a armadilha de Tab abaixo cuida do foco.
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    if (typeof el.showModal === 'function') {
      if (!el.open) el.showModal();
    } else {
      el.setAttribute('open', '');
    }
    refNota.current?.focus();
    return () => {
      if (typeof el.close === 'function' && el.open) el.close();
    };
  }, []);

  function aoTeclar(evento: KeyboardEvent<HTMLDialogElement>) {
    if (evento.key === 'Escape') {
      evento.preventDefault();
      evento.stopPropagation();
      if (!ocupadoRef.current) aoFechar();
      return;
    }
    if (evento.key !== 'Tab') return;
    const el = ref.current;
    if (!el) return;
    const focaveis = Array.from(
      el.querySelectorAll<HTMLElement>('input, textarea, button, [href], select'),
    ).filter((e) => !e.hasAttribute('disabled'));
    const primeiro = focaveis[0];
    const ultimo = focaveis[focaveis.length - 1];
    if (!primeiro || !ultimo) return;
    if (evento.shiftKey && document.activeElement === primeiro) {
      evento.preventDefault();
      ultimo.focus();
    } else if (!evento.shiftKey && document.activeElement === ultimo) {
      evento.preventDefault();
      primeiro.focus();
    }
  }

  function tratarErro(erro: unknown) {
    if (erro instanceof ErroApi) {
      const mensagem = erro.mensagem || MENSAGENS_AJUSTE[erro.codigo] || mensagemDoErro(erro);
      const doCampoNota = erro.campos?.nota;
      const daJustificativa = erro.campos?.justificativa;
      if (doCampoNota || daJustificativa) {
        setErroNota(doCampoNota);
        setErroJustificativa(daJustificativa);
        (doCampoNota ? refNota : refJustificativa).current?.focus();
        return;
      }
      if (CODIGOS_DO_CAMPO_NOTA.includes(erro.codigo)) {
        setErroNota(mensagem);
        refNota.current?.focus();
        return;
      }
      setErroGeral(mensagem);
      if (CODIGOS_QUE_DESATUALIZAM.includes(erro.codigo)) aoDesatualizar();
      return;
    }
    setErroGeral(mensagemDoErro(erro));
  }

  async function salvar(evento: FormEvent) {
    evento.preventDefault();
    if (ocupadoRef.current) return;
    setErroNota(undefined);
    setErroJustificativa(undefined);
    setErroGeral(undefined);

    // Só presença: campo vazio não vai ao servidor. Intervalo e casas são do servidor.
    const semNota = nota.trim() === '';
    const semJustificativa = justificativa.trim() === '';
    if (semNota || semJustificativa) {
      setErroNota(semNota ? T_AJUSTE.notaVazia : undefined);
      setErroJustificativa(semJustificativa ? T_AJUSTE.justificativaVazia : undefined);
      (semNota ? refNota : refJustificativa).current?.focus();
      return;
    }

    ocupadoRef.current = true;
    setOcupado('salvando');
    try {
      const nova = await ajustarNotaFinal(turmaId, alunoId, celula.id, {
        nota: notaParaEnvio(nota),
        justificativa: justificativa.trim(),
      });
      aoSalvar(nova);
    } catch (erro) {
      tratarErro(erro);
    } finally {
      ocupadoRef.current = false;
      setOcupado(null);
    }
  }

  async function retirar() {
    if (ocupadoRef.current) return;
    setErroNota(undefined);
    setErroJustificativa(undefined);
    setErroGeral(undefined);
    ocupadoRef.current = true;
    setOcupado('retirando');
    try {
      await retirarAjusteNotaFinal(turmaId, alunoId, celula.id);
      await aoRetirar();
    } catch (erro) {
      tratarErro(erro);
    } finally {
      ocupadoRef.current = false;
      setOcupado(null);
    }
  }

  const intervalo = celula.podeAjustar;
  const idTitulo = 'ajuste-titulo';

  return (
    <dialog
      ref={ref}
      className="ajuste-dialogo"
      aria-labelledby={idTitulo}
      onKeyDown={aoTeclar}
      onCancel={(e) => {
        e.preventDefault();
        if (!ocupadoRef.current) aoFechar();
      }}
    >
      <form className="ajuste-dialogo__corpo" onSubmit={(e) => void salvar(e)} noValidate>
        <h2 id={idTitulo} className="ajuste-dialogo__titulo">
          {T_AJUSTE.titulo}
        </h2>
        <p className="texto-secundario">{T_AJUSTE.contexto(alunoNome, celula.nome)}</p>

        <DetalhePeriodos celula={celula} nomePeriodo={(n) => ordinalPeriodo(n, totalPeriodos)} />

        <dl className="ajuste-dialogo__dados">
          <div>
            <dt>{T_AJUSTE.notaCalculada}</dt>
            <dd>{formatarNota(celula.mediaCalculada, casas)}</dd>
          </div>
          {intervalo && (
            <div>
              <dt>{T_AJUSTE.intervalo}</dt>
              <dd>
                {T_AJUSTE.intervaloAte(
                  formatarNota(intervalo.minimo, casas),
                  formatarNota(intervalo.maximo, casas),
                )}
              </dd>
            </div>
          )}
        </dl>
        <p className="campo__ajuda">{T_AJUSTE.intervaloAjuda}</p>

        <Campo
          ref={refNota}
          id="ajuste-nota"
          tipo="text"
          modoEntrada="decimal"
          rotulo={T_AJUSTE.campoNota}
          valor={nota}
          aoMudar={setNota}
          erro={erroNota}
          ajuda={T_AJUSTE.campoNotaAjuda}
          obrigatorio
          maxLength={12}
        />

        <CampoTextoLongo
          ref={refJustificativa}
          id="ajuste-justificativa"
          rotulo={T_AJUSTE.campoJustificativa}
          valor={justificativa}
          aoMudar={setJustificativa}
          maxLength={LIMITE_JUSTIFICATIVA}
          linhas={4}
          erro={erroJustificativa}
          ajuda={
            <>
              {/* Orientação de LGPD do contrato M8, 10.9: logo abaixo do campo. */}
              <span className="ajuste-dialogo__lgpd">{T_AJUSTE.lgpd}</span>
              <span className="ajuste-dialogo__contador">
                {T_AJUSTE.contador(justificativa.length, LIMITE_JUSTIFICATIVA)}
              </span>
            </>
          }
        />
        <p className="campo__ajuda">{T_AJUSTE.visivel}</p>

        {erroGeral && (
          <p className="aviso aviso--erro" role="alert">
            {erroGeral}
          </p>
        )}

        <div className="acoes acoes--fim ajuste-dialogo__acoes">
          {ajusteAtual && (
            <button
              type="button"
              className="botao botao--secundario"
              aria-disabled={ocupado ? true : undefined}
              onClick={() => void retirar()}
            >
              {ocupado === 'retirando' ? T_AJUSTE.retirando : T_AJUSTE.retirar}
            </button>
          )}
          <button
            type="button"
            className="botao botao--secundario"
            onClick={() => {
              if (!ocupadoRef.current) aoFechar();
            }}
          >
            {T_AJUSTE.cancelar}
          </button>
          <button
            type="submit"
            className="botao botao--primario"
            aria-disabled={ocupado ? true : undefined}
          >
            {ocupado === 'salvando' ? T_AJUSTE.salvando : T_AJUSTE.salvar}
          </button>
        </div>
      </form>
    </dialog>
  );
}
