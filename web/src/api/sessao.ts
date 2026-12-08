// Endpoints de sessão e senha (H-005 a H-008) e o resumo de turmas de GET /eu (M1).
import { definirCsrf, requisitar } from './cliente';
import type { Organizacao, Perfil } from './tipos';

export type { Perfil } from './tipos';

export interface Usuario {
  id: string;
  nome: string;
  email: string;
  perfil: Perfil;
  trocarSenha: boolean;
}

export interface DisciplinaResumo {
  id: string;
  nome: string;
}

/**
 * Turma no formato resumo de GET /eu (contrato M1, seção 3), usado pelo seletor de contexto.
 * `regente`: o usuário é o regente da turma (sempre falso nas turmas por disciplina).
 * `gerir`: o usuário pode gerir alunos, responsáveis e calendário (ADR-0014): administração;
 * o regente, se `unidocente`; a coordenação, se `por_disciplina`.
 * `disciplinas`: aquelas em que o usuário atua
 * (as suas, se professor; todas, se coordenação ou administração); `id` é o disciplinaId.
 */
export interface TurmaResumo {
  id: string;
  nome: string;
  anoLetivo: number;
  organizacao: Organizacao;
  regente: boolean;
  gerir: boolean;
  disciplinas: DisciplinaResumo[];
}

interface RespostaSessao {
  usuario: Usuario;
  csrf: string;
}

export interface RespostaEu extends RespostaSessao {
  turmas: TurmaResumo[];
}

export async function entrar(email: string, senha: string): Promise<Usuario> {
  const resposta = await requisitar<RespostaSessao>(
    'POST',
    '/sessao',
    { email, senha },
    { publica: true },
  );
  definirCsrf(resposta.csrf);
  return resposta.usuario;
}

export async function sair(): Promise<void> {
  try {
    await requisitar<undefined>('DELETE', '/sessao', undefined, { silenciar401: true });
  } finally {
    definirCsrf(null);
  }
}

export async function obterEu(opcoes: { silenciar401?: boolean } = {}): Promise<RespostaEu> {
  const resposta = await requisitar<RespostaEu>('GET', '/eu', undefined, opcoes);
  definirCsrf(resposta.csrf);
  const turmas = Array.isArray(resposta.turmas) ? resposta.turmas : [];
  return {
    ...resposta,
    turmas: turmas.map((t) => ({
      ...t,
      regente: t.regente === true,
      gerir: t.gerir === true,
      organizacao: t.organizacao === 'por_disciplina' ? 'por_disciplina' : 'unidocente',
      disciplinas: Array.isArray(t.disciplinas) ? t.disciplinas : [],
    })),
  };
}

export function trocarSenha(senhaAtual: string, novaSenha: string): Promise<void> {
  return requisitar<undefined>('POST', '/senha/troca', { senhaAtual, novaSenha });
}

export function solicitarRecuperacao(email: string): Promise<void> {
  return requisitar<undefined>('POST', '/senha/recuperacao', { email }, { publica: true });
}

export function redefinirSenha(token: string, novaSenha: string): Promise<void> {
  return requisitar<undefined>(
    'POST',
    '/senha/redefinicao',
    { token, novaSenha },
    { publica: true },
  );
}

/** Política de senha exibida nas telas (validada de fato no servidor). */
export const SENHA_TAMANHO_MINIMO = 10;
export const TEXTO_POLITICA_SENHA =
  'A senha precisa ter pelo menos 10 caracteres e não pode ser uma senha comum.';
