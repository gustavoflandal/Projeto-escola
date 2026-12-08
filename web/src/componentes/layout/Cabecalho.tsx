import { useEffect, useId, useRef, useState, useSyncExternalStore } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { Marca } from './Marca';
import { SeletorContexto } from '../contexto/SeletorContexto';
import { BarraDeContexto, type ItemContexto } from '../contexto/BarraDeContexto';
import { useContextoSelecao } from '../contexto/useContextoSelecao';
import { useQuantidadePeriodos } from '../contexto/useQuantidadePeriodos';
import { CHAVES_URL } from '../contexto/selecao';
import { nomePeriodo, ordinalPeriodo } from '../../util/periodo';
import { AlternadorTema } from '../../tema/AlternadorTema';
import { useSessao } from '../../sessao/useSessao';
import { useAjuda } from '../ajuda/useAjuda';
import {
  destinosNivel1,
  destinosNivel2,
  modulosVisiveis,
  resolverRota,
  type ContextoNav,
  type Destino,
  type Modulo,
} from '../../navegacao/modulos';
import { SeletorDeModulo, type ItemModulo } from '../navegacao/SeletorDeModulo';
import { BarraDeDestinos, type ItemDestino as ItemNivel1 } from '../navegacao/BarraDeDestinos';
import { AbasDoObjeto, type ItemDestino as ItemNivel2 } from '../navegacao/AbasDoObjeto';
import './Cabecalho.css';

type Painel = 'contexto' | 'menu' | null;

const CONSULTA_DESKTOP = '(min-width: 1024px)';

function assinarDesktop(aviso: () => void): () => void {
  if (typeof window.matchMedia !== 'function') return () => undefined;
  const consulta = window.matchMedia(CONSULTA_DESKTOP);
  consulta.addEventListener('change', aviso);
  return () => consulta.removeEventListener('change', aviso);
}

function ehDesktop(): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia(CONSULTA_DESKTOP).matches;
}

/**
 * Largura de desktop (>= 1024 px). Renderizamos só uma versão da navegação e dos
 * controles (barra ou gaveta), para não duplicar landmarks nem botões no DOM.
 */
function useDesktop(): boolean {
  return useSyncExternalStore(assinarDesktop, ehDesktop, () => false);
}

/** Só o contexto (turma, bimestre, disciplina) da busca atual. */
function buscaDoContexto(busca: string): string {
  const atuais = new URLSearchParams(busca);
  const contexto = new URLSearchParams();
  for (const chave of CHAVES_URL) {
    const valor = atuais.get(chave);
    if (valor) contexto.set(chave, valor);
  }
  const texto = contexto.toString();
  return texto ? `?${texto}` : '';
}

/** Primeiro nome, para caber sem truncar. */
function primeiroNome(nome: string): string {
  return nome.trim().split(/\s+/)[0] ?? nome;
}

/** Rótulo da barra de contexto: "Bimestre" (4 períodos) ou "Período" (demais). */
function nomePeriodoAtual(total: number): string {
  return nomePeriodo(total) === 'bimestre' ? 'Bimestre' : 'Período';
}

/** Base da rota de um destino, sem busca, para comparar com `location.pathname`. */
function baseDoDestino(destino: Destino, turmaId: string | null): string {
  return resolverRota(destino, turmaId);
}

function caminhoNoDestino(destino: Destino, turmaId: string | null, caminho: string): boolean {
  const base = baseDoDestino(destino, turmaId);
  if (base === '/') return caminho === '/';
  return caminho === base || caminho.startsWith(`${base}/`);
}

/**
 * Qual dos dois módulos está ativo pelo caminho atual. Regra simples porque hoje
 * só existem dois: quando chegar o terceiro módulo, isto vira uma busca no
 * registro (ver seção "Em aberto" da ADR-0030).
 */
function moduloAtivoPeloCaminho(caminho: string): Modulo['chave'] {
  return caminho.startsWith('/admin') || caminho.startsWith('/auditoria') ? 'administracao' : 'pedagogico';
}

/**
 * Cabeçalho das telas autenticadas (M23, ADR-0030).
 *
 * A navegação vem do registro `navegacao/modulos.ts`, em três níveis: módulo
 * (seletor, nível 0), destinos do módulo (barra, nível 1, nunca quebra nem rola a
 * 1024 px) e abas do objeto em contexto (nível 2, rolam na horizontal).
 *
 * Desktop (>= 1024 px): três linhas — marca/seletor de contexto/controles,
 * seletor de módulo + barra de nível 1, e as abas de nível 2 (só com objeto aberto).
 * Mobile (< 1024 px): uma linha com marca, botão de contexto e botão Menu, que
 * abre a gaveta com a navegação (montada do mesmo registro) e os controles.
 */
export function Cabecalho() {
  const { usuario, turmas, sair } = useSessao();
  const { selecao } = useContextoSelecao();
  const { aberto: ajudaAberta, alternarAjuda } = useAjuda();
  const [aberto, setAberto] = useState<Painel>(null);
  const [saindo, setSaindo] = useState(false);
  const idGaveta = useId();
  const idContexto = useId();
  const refMenu = useRef<HTMLButtonElement>(null);
  const refResumo = useRef<HTMLButtonElement>(null);
  const local = useLocation();
  const desktop = useDesktop();

  const [caminhoAnterior, setCaminhoAnterior] = useState(local.pathname);
  if (caminhoAnterior !== local.pathname) {
    setCaminhoAnterior(local.pathname);
    setAberto(null);
  }

  useEffect(() => {
    if (aberto === null) return undefined;
    const aoTeclar = (evento: KeyboardEvent) => {
      if (evento.key !== 'Escape') return;
      setAberto(null);
      (aberto === 'menu' ? refMenu : refResumo).current?.focus();
    };
    document.addEventListener('keydown', aoTeclar);
    return () => document.removeEventListener('keydown', aoTeclar);
  }, [aberto]);

  function alternar(painel: Exclude<Painel, null>) {
    setAberto((atual) => (atual === painel ? null : painel));
  }

  async function aoSair() {
    if (saindo) return;
    setSaindo(true);
    await sair();
  }

  const turma = turmas.find((t) => t.id === selecao.turma);
  const navegar = buscaDoContexto(local.search);
  const disciplina = turma?.disciplinas?.find((d) => d.id === selecao.disciplina);
  const totalPeriodos = useQuantidadePeriodos();

  // Barra de contexto (M23, T7): rótulo + valor no lugar dos três `select` nativos.
  const itensContexto: ItemContexto[] =
    turmas.length === 0
      ? [{ rotulo: 'Turma', valor: 'Nenhuma turma vinculada' }]
      : [
          { rotulo: 'Turma', valor: turma ? turma.nome : 'Selecione' },
          {
            rotulo: nomePeriodoAtual(totalPeriodos),
            valor: turma && selecao.periodo ? ordinalPeriodo(selecao.periodo, totalPeriodos) : 'Selecione',
          },
          {
            rotulo: 'Disciplina',
            valor: disciplina ? disciplina.nome : turma?.disciplinas?.length ? 'Selecione' : '—',
          },
        ];

  const contextoNav: ContextoNav = {
    usuario,
    turmas,
    turmaId: selecao.turma,
    organizacao: turma?.organizacao ?? null,
  };

  const modulos = modulosVisiveis(contextoNav);
  const chaveModuloAtivo = moduloAtivoPeloCaminho(local.pathname);
  const moduloAtivo = modulos.find((m) => m.chave === chaveModuloAtivo) ?? modulos[0];

  function paginaInicial(modulo: Modulo): string {
    const [primeiro] = destinosNivel1(modulo, contextoNav);
    return primeiro ? baseDoDestino(primeiro, contextoNav.turmaId) : '/';
  }

  const itensModulo: ItemModulo[] = modulos.map((m) => ({
    chave: m.chave,
    rotulo: m.rotulo,
    para: paginaInicial(m),
    atual: m.chave === moduloAtivo?.chave,
  }));

  const destino1Ativo = moduloAtivo
    ? destinosNivel1(moduloAtivo, contextoNav).find(
        (d1) =>
          caminhoNoDestino(d1, contextoNav.turmaId, local.pathname) ||
          destinosNivel2(moduloAtivo, d1.chave, contextoNav).some((d2) =>
            caminhoNoDestino(d2, contextoNav.turmaId, local.pathname),
          ),
      )
    : undefined;

  const itensNivel1: ItemNivel1[] = moduloAtivo
    ? destinosNivel1(moduloAtivo, contextoNav).map((d) => ({
        chave: d.chave,
        rotulo: d.rotulo,
        to: { pathname: baseDoDestino(d, contextoNav.turmaId), search: d.comBusca ? navegar : undefined },
        fim: baseDoDestino(d, contextoNav.turmaId) === '/',
      }))
    : [];

  const itensNivel2: ItemNivel2[] = moduloAtivo && destino1Ativo
    ? destinosNivel2(moduloAtivo, destino1Ativo.chave, contextoNav).map((d) => {
        const caminho = baseDoDestino(d, contextoNav.turmaId);
        return {
          chave: d.chave,
          rotulo: d.rotulo,
          to: { pathname: caminho, search: d.comBusca ? navegar : undefined },
          atual: caminhoNoDestino(d, contextoNav.turmaId, local.pathname),
        };
      })
    : [];

  // Links de navegação compartilhados entre desktop (barras) e mobile (gaveta).
  const linksNav = (
    <>
      <div className="cabecalho__nivel1">
        <SeletorDeModulo itens={itensModulo} />
        <BarraDeDestinos rotulo="Principal" itens={itensNivel1} />
      </div>
      <AbasDoObjeto rotulo={destino1Ativo?.rotulo ?? 'Seções'} itens={itensNivel2} />
    </>
  );

  // Controles do usuário (AlternadorTema, ajuda, nome, Sair).
  const controlesUsuario = (
    <>
      <AlternadorTema />
      <button
        type="button"
        className="botao botao--secundario cabecalho__ajuda"
        aria-label={ajudaAberta ? 'Fechar ajuda' : 'Abrir ajuda'}
        aria-pressed={ajudaAberta}
        onClick={alternarAjuda}
      >
        ?
      </button>
      {usuario && <span className="cabecalho__usuario">{primeiroNome(usuario.nome)}</span>}
      <button
        type="button"
        className="botao botao--secundario"
        onClick={() => void aoSair()}
        aria-disabled={saindo ? true : undefined}
      >
        {saindo ? 'Saindo…' : 'Sair'}
      </button>
    </>
  );

  return (
    <header className="cabecalho">
      {/* Linha 1: marca | contexto | controles do usuário */}
      <div className="cabecalho__linha cabecalho__linha--topo">
        <Link to={{ pathname: '/', search: navegar }} className="cabecalho__marca">
          <Marca largura={216} className="cabecalho__marca-horizontal" />
          <Marca variante="simbolo" largura={48} className="cabecalho__marca-simbolo" />
        </Link>

        {/* Barra de contexto (M23, T7): sempre visível, em qualquer largura; o botão Trocar
            abre o painel com o SeletorContexto (mesmo painel usado antes só no compacto). */}
        <BarraDeContexto
          itens={itensContexto}
          semTrocar={turmas.length === 0}
          expandido={aberto === 'contexto'}
          idPainel={idContexto}
          refBotao={refResumo}
          aoAlternar={() => alternar('contexto')}
        />

        {/* Compacto: botão para abrir a gaveta */}
        {!desktop && (
          <button
            ref={refMenu}
            type="button"
            className="botao botao--secundario cabecalho__alternar-gaveta"
            aria-expanded={aberto === 'menu'}
            aria-controls={idGaveta}
            onClick={() => alternar('menu')}
          >
            Menu
          </button>
        )}

        {/* Seletor de contexto: desktop = inline; compacto = painel expansível (depois do Menu na ordem de Tab).
            Fica antes de .cabecalho__controles no DOM (tabulação: Trocar → campos do painel → controles), mas
            visualmente cai sozinho na linha de baixo quando aberto (ver "order" em Cabecalho.css). */}
        <div
          id={idContexto}
          className={`cabecalho__contexto${aberto === 'contexto' ? ' cabecalho__painel--aberto' : ''}`}
        >
          <SeletorContexto />
        </div>

        {/* Desktop: controles do usuário na linha superior */}
        {desktop && <div className="cabecalho__controles">{controlesUsuario}</div>}
      </div>

      {/* Desktop: seletor de módulo + nível 1 + nível 2 */}
      {desktop && <div className="cabecalho__navegacao">{linksNav}</div>}

      {/* Compacto: gaveta com navegação e controles do usuário */}
      {!desktop && (
        <div
          id={idGaveta}
          className={`cabecalho__gaveta${aberto === 'menu' ? ' cabecalho__painel--aberto' : ''}`}
        >
          {linksNav}
          <div className="cabecalho__controles-gaveta">{controlesUsuario}</div>
        </div>
      )}
    </header>
  );
}
