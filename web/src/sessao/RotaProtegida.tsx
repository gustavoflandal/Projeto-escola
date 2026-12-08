import { Navigate, Outlet, useLocation } from 'react-router-dom';
import { useSessao } from './useSessao';
import { TelaEspera } from '../componentes/layout/TelaEspera';

interface Props {
  /** Permite a rota mesmo com troca de senha pendente (a própria tela de troca). */
  permitirTrocaPendente?: boolean;
}

export function RotaProtegida({ permitirTrocaPendente = false }: Props) {
  const { situacao, usuario, erroVerificacao, recarregar } = useSessao();
  const local = useLocation();

  if (situacao === 'carregando') return <TelaEspera texto="Verificando a sessão…" />;

  if (situacao === 'indisponivel') {
    return (
      <TelaEspera
        texto={erroVerificacao ?? 'Não foi possível verificar a sessão.'}
        acao={{ rotulo: 'Tentar de novo', aoAcionar: () => void recarregar() }}
      />
    );
  }

  if (situacao === 'anonimo' || !usuario) {
    return <Navigate to="/entrar" replace state={{ de: local.pathname + local.search }} />;
  }

  if (usuario.trocarSenha && !permitirTrocaPendente) {
    return <Navigate to="/trocar-senha" replace />;
  }

  return <Outlet />;
}
