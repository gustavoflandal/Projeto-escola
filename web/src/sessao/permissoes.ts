// O que a interface mostra para cada perfil (contrato M1, seção 1). O servidor
// continua sendo a barreira: estas regras só escondem ações que dariam 403.
import type { TurmaResumo, Usuario } from '../api/sessao';

export const ROTULO_PERFIL: Record<Usuario['perfil'], string> = {
  professor: 'Professor(a)',
  coordenacao: 'Coordenação',
  administrador: 'Administração',
  instrutor: 'Instrutor(a)',
};

export function ehAdministrador(usuario: Usuario | null): boolean {
  return usuario?.perfil === 'administrador';
}

/** Aba Administração: administração escreve; coordenação lê. */
export function podeVerAdministracao(usuario: Usuario | null): boolean {
  return usuario?.perfil === 'administrador' || usuario?.perfil === 'coordenacao';
}

/**
 * Alunos, responsáveis e calendário da turma: o servidor informa em `gerir` (ADR-0014, D-179).
 * Administração e coordenação; o professor apenas visualiza.
 */
export function podeEditarTurma(usuario: Usuario | null, turma: TurmaResumo | undefined): boolean {
  if (!usuario || !turma) return false;
  return turma.gerir;
}

/** Telefone e e-mail de responsáveis: regente, coordenação e administração. */
export function podeVerContatos(usuario: Usuario | null, turma: TurmaResumo | undefined): boolean {
  if (!usuario || !turma) return false;
  return usuario.perfil !== 'professor' || turma.regente;
}

/** Auditoria (consulta, verificação e configuração): administração e coordenação (D-52). */
export function podeVerAuditoria(usuario: Usuario | null): boolean {
  return usuario?.perfil === 'administrador' || usuario?.perfil === 'coordenacao';
}

/** Contraturno: coordenação, administração e instrutor. Professor regular não acessa. */
export function podeVerContraturno(usuario: Usuario | null): boolean {
  return (
    usuario?.perfil === 'administrador' ||
    usuario?.perfil === 'coordenacao' ||
    usuario?.perfil === 'instrutor'
  );
}

/**
 * Indica se o usuário provavelmente lança a aula (contrato M2, seção 2): administração; o
 * regente na turma com regente; o professor da disciplina na turma por disciplina. Serve só
 * para esconder botões: a resposta `lancar` de GET /chamada/{data} é a palavra final.
 */
export function podeLancarAula(
  usuario: Usuario | null,
  turma: TurmaResumo | undefined,
  disciplinaId: string | null,
): boolean {
  if (!usuario || !turma) return false;
  if (usuario.perfil === 'administrador') return true;
  if (usuario.perfil !== 'professor') return false;
  if (turma.organizacao === 'unidocente') return turma.regente;
  return disciplinaId !== null && turma.disciplinas.some((d) => d.id === disciplinaId);
}
