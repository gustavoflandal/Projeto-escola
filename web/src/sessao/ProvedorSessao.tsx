import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react';
import { definirAoNaoAutenticado, definirAoTrocaSenhaObrigatoria, ErroApi } from '../api/cliente';
import * as api from '../api/sessao';
import type { TurmaResumo, Usuario } from '../api/sessao';
import { ContextoSessao, type SituacaoSessao, type ValorSessao } from './contextoSessao';

interface Estado {
  situacao: SituacaoSessao;
  usuario: Usuario | null;
  turmas: TurmaResumo[];
  erroVerificacao: string | null;
}

const ANONIMO: Estado = { situacao: 'anonimo', usuario: null, turmas: [], erroVerificacao: null };

export function ProvedorSessao({ children }: { children: ReactNode }) {
  const [estado, setEstado] = useState<Estado>({ ...ANONIMO, situacao: 'carregando' });

  const recarregar = useCallback(async () => {
    setEstado(await verificarSessao());
  }, []);

  useEffect(() => {
    let ativo = true;
    void verificarSessao().then((resultado) => {
      if (ativo) setEstado(resultado);
    });
    return () => {
      ativo = false;
    };
  }, []);

  useEffect(() => {
    // Sessão expirada em qualquer chamada autenticada: volta ao estado anônimo,
    // e as rotas protegidas redirecionam para /entrar.
    definirAoNaoAutenticado(() => setEstado(ANONIMO));
    definirAoTrocaSenhaObrigatoria(() =>
      setEstado((atual) =>
        atual.usuario ? { ...atual, usuario: { ...atual.usuario, trocarSenha: true } } : atual,
      ),
    );
    return () => {
      definirAoNaoAutenticado(null);
      definirAoTrocaSenhaObrigatoria(null);
    };
  }, []);

  const entrar = useCallback(async (email: string, senha: string) => {
    const usuario = await api.entrar(email, senha);
    let turmas: TurmaResumo[] = [];
    try {
      const eu = await api.obterEu({ silenciar401: true });
      turmas = eu.turmas;
    } catch {
      // A lista de turmas é recarregada depois; o login em si já valeu.
    }
    setEstado({ situacao: 'autenticado', usuario, turmas, erroVerificacao: null });
    return usuario;
  }, []);

  const sair = useCallback(async () => {
    try {
      await api.sair();
    } catch {
      // Mesmo com falha no servidor, a tela volta para a entrada.
    }
    setEstado(ANONIMO);
  }, []);

  const marcarSenhaTrocada = useCallback(() => {
    setEstado((atual) =>
      atual.usuario ? { ...atual, usuario: { ...atual.usuario, trocarSenha: false } } : atual,
    );
  }, []);

  const valor = useMemo<ValorSessao>(
    () => ({ ...estado, entrar, sair, recarregar, marcarSenhaTrocada }),
    [estado, entrar, sair, recarregar, marcarSenhaTrocada],
  );

  return <ContextoSessao.Provider value={valor}>{children}</ContextoSessao.Provider>;
}

async function verificarSessao(): Promise<Estado> {
  try {
    const eu = await api.obterEu({ silenciar401: true });
    return {
      situacao: 'autenticado',
      usuario: eu.usuario,
      turmas: eu.turmas,
      erroVerificacao: null,
    };
  } catch (erro) {
    if (erro instanceof ErroApi && erro.status === 401) return ANONIMO;
    return {
      ...ANONIMO,
      situacao: 'indisponivel',
      erroVerificacao: erro instanceof ErroApi ? erro.mensagem : String(erro),
    };
  }
}
