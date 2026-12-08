import { SENHA_TAMANHO_MINIMO } from '../../api/sessao';

export interface ErrosNovaSenha {
  novaSenha?: string;
  confirmacao?: string;
}

/** Validação local (tamanho e igualdade). A política completa é verificada no servidor. */
export function validarNovaSenha(novaSenha: string, confirmacao: string): ErrosNovaSenha {
  const erros: ErrosNovaSenha = {};
  if (novaSenha.length < SENHA_TAMANHO_MINIMO) {
    erros.novaSenha = `A nova senha precisa ter pelo menos ${SENHA_TAMANHO_MINIMO} caracteres.`;
  }
  if (confirmacao !== novaSenha) {
    erros.confirmacao = 'A confirmação não é igual à nova senha.';
  }
  return erros;
}

export function temErros(erros: object): boolean {
  return Object.values(erros).some(Boolean);
}
