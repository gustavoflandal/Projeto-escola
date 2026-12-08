import { describe, expect, it } from 'vitest';
import type { Usuario } from '../api/sessao';
import { podeVerAuditoria } from './permissoes';

const com = (perfil: Usuario['perfil']): Usuario => ({
  id: 'u',
  nome: 'Teste',
  email: 't@escola.br',
  perfil,
  trocarSenha: false,
});

describe('podeVerAuditoria', () => {
  it('só administração e coordenação', () => {
    expect(podeVerAuditoria(com('administrador'))).toBe(true);
    expect(podeVerAuditoria(com('coordenacao'))).toBe(true);
    expect(podeVerAuditoria(com('professor'))).toBe(false);
    expect(podeVerAuditoria(com('instrutor'))).toBe(false);
    expect(podeVerAuditoria(null)).toBe(false);
  });
});
