import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Confirmacao } from './Confirmacao';

function renderizar(aoConfirmar = vi.fn().mockResolvedValue(true)) {
  render(
    <Confirmacao
      rotulo="Desativar"
      rotuloAcessivel="Desativar Arthur Lima"
      pergunta="Desativar Arthur Lima?"
      textoConfirmar="Confirmar desativação"
      variante="perigo"
      idBotao="desativar-a1"
      aoConfirmar={aoConfirmar}
    />,
  );
  return aoConfirmar;
}

describe('Confirmacao', () => {
  it('abre com o foco em Cancelar (a opção segura)', async () => {
    const u = userEvent.setup();
    renderizar();
    await u.click(screen.getByRole('button', { name: 'Desativar Arthur Lima' }));
    expect(screen.getByRole('group', { name: 'Desativar Arthur Lima?' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Cancelar' })).toHaveFocus();
  });

  it('Esc cancela e devolve o foco ao botão de origem', async () => {
    const u = userEvent.setup();
    const aoConfirmar = renderizar();
    await u.click(screen.getByRole('button', { name: 'Desativar Arthur Lima' }));
    await u.keyboard('{Escape}');
    expect(screen.queryByRole('group')).not.toBeInTheDocument();
    const origem = screen.getByRole('button', { name: 'Desativar Arthur Lima' });
    expect(origem).toHaveFocus();
    expect(origem).toHaveAttribute('id', 'desativar-a1');
    expect(aoConfirmar).not.toHaveBeenCalled();
  });

  it('Esc também funciona com o foco no botão de confirmar', async () => {
    const u = userEvent.setup();
    renderizar();
    await u.click(screen.getByRole('button', { name: 'Desativar Arthur Lima' }));
    screen.getByRole('button', { name: 'Confirmar desativação' }).focus();
    await u.keyboard('{Escape}');
    expect(screen.getByRole('button', { name: 'Desativar Arthur Lima' })).toHaveFocus();
  });

  it('confirmar executa a ação uma vez e fecha', async () => {
    const u = userEvent.setup();
    const aoConfirmar = renderizar();
    await u.click(screen.getByRole('button', { name: 'Desativar Arthur Lima' }));
    await u.click(screen.getByRole('button', { name: 'Confirmar desativação' }));
    expect(aoConfirmar).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('group')).not.toBeInTheDocument();
  });
});
