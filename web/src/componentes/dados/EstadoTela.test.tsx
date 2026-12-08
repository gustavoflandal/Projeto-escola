import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { EstadoTela } from './EstadoTela';

describe('EstadoTela', () => {
  it('erro anuncia como alerta e mostra a mensagem', () => {
    render(<EstadoTela estado="erro">Não foi possível carregar.</EstadoTela>);
    expect(screen.getByRole('alert')).toHaveTextContent('Não foi possível carregar.');
  });

  it('carregando usa status e marca ocupado', () => {
    render(<EstadoTela estado="carregando">Carregando…</EstadoTela>);
    const bloco = screen.getByRole('status');
    expect(bloco).toHaveAttribute('aria-busy', 'true');
  });

  it('vazio não tem papel de aviso e exibe título e ação', () => {
    render(
      <EstadoTela estado="vazio" titulo="Nenhum aluno" acao={<button type="button">Cadastrar</button>}>
        Cadastre o primeiro aluno.
      </EstadoTela>,
    );
    expect(screen.queryByRole('alert')).toBeNull();
    expect(screen.queryByRole('status')).toBeNull();
    expect(screen.getByText('Nenhum aluno')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Cadastrar' })).toBeInTheDocument();
  });
});
