// Teste estrutural (M23, T6): a faixa de nível 1 nunca quebra nem rola a 1024 px
// (regra 5 da ADR-0030). Aproximamos a largura de cada rótulo por caractere — não
// medimos fonte real em jsdom — e comparamos contra o espaço disponível depois de
// reservar a marca, o seletor de módulo e os controles da pessoa. A aproximação é
// grosseira de propósito: o objetivo é travar um crescimento óbvio (destino novo
// esquecido de agrupar), não substituir a revisão visual das capturas.
import { describe, expect, it } from 'vitest';
import type { TurmaResumo, Usuario } from '../api/sessao';
import { destinosNivel1, modulosVisiveis, type ContextoNav } from './modulos';

const LARGURA_TELA = 1024;
const RESERVADO_MARCA_E_CONTROLES = 420; // marca + seletor de módulo + tema + ajuda + usuário + sair
const LARGURA_DISPONIVEL = LARGURA_TELA - RESERVADO_MARCA_E_CONTROLES;
const PADDING_ITEM = 24; // var(--space-3) de cada lado, aproximado
const GAP_ITEM = 8; // var(--space-2)
const PX_POR_CARACTERE = 8.5; // aproximação para a fonte de corpo em peso forte

function largura(rotulos: string[]): number {
  const itens = rotulos.reduce((soma, r) => soma + PADDING_ITEM + r.length * PX_POR_CARACTERE, 0);
  const gaps = Math.max(0, rotulos.length - 1) * GAP_ITEM;
  return itens + gaps;
}

function usuario(perfil: Usuario['perfil']): Usuario {
  return { id: 'u1', nome: 'Fulana', email: 'f@escola.br', perfil, trocarSenha: false };
}

const TURMA: TurmaResumo = {
  id: 't1',
  nome: '4ºB',
  anoLetivo: 2026,
  organizacao: 'unidocente',
  regente: true,
  gerir: true,
  disciplinas: [],
};

const CENARIOS: Array<{ nome: string; contexto: ContextoNav }> = [
  {
    nome: 'professor, com turma',
    contexto: { usuario: usuario('professor'), turmas: [TURMA], turmaId: 't1', organizacao: 'unidocente' },
  },
  {
    nome: 'coordenação, com turma',
    contexto: { usuario: usuario('coordenacao'), turmas: [TURMA], turmaId: 't1', organizacao: 'unidocente' },
  },
  {
    nome: 'administrador, com turma',
    contexto: { usuario: usuario('administrador'), turmas: [TURMA], turmaId: 't1', organizacao: 'unidocente' },
  },
  {
    nome: 'instrutor',
    contexto: { usuario: usuario('instrutor'), turmas: [], turmaId: null, organizacao: null },
  },
];

describe('navegação · largura do nível 1 a 1024 px', () => {
  it.each(CENARIOS)('$nome: cabe na faixa sem quebrar nem rolar', ({ contexto }) => {
    for (const modulo of modulosVisiveis(contexto)) {
      const rotulos = destinosNivel1(modulo, contexto).map((d) => d.rotulo);
      expect(largura(rotulos)).toBeLessThanOrEqual(LARGURA_DISPONIVEL);
    }
  });

  it('administrador e coordenação não passam de 4 itens no nível 1 do pedagógico', () => {
    for (const perfil of ['administrador', 'coordenacao'] as const) {
      const contexto: ContextoNav = {
        usuario: usuario(perfil),
        turmas: [TURMA],
        turmaId: 't1',
        organizacao: 'unidocente',
      };
      const pedagogico = modulosVisiveis(contexto).find((m) => m.chave === 'pedagogico');
      expect(pedagogico).toBeDefined();
      if (!pedagogico) continue;
      expect(destinosNivel1(pedagogico, contexto).length).toBeLessThanOrEqual(4);
    }
  });
});
