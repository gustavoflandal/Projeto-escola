import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { CelulaEstado, proximoEstadoAvaliacao, type EstadoAvaliacao } from './CelulaEstado';
import type { EstadoCelula } from './estados';

// O nome acessível traz o estado por extenso e a letra visível (WCAG 2.5.3).
function nome(rotulo: string, extenso: string, estado: EstadoCelula): string {
  return estado === null ? rotulo + ': ' + extenso : rotulo + ': ' + extenso + ' (' + estado + ')';
}

const CASOS: { estado: EstadoCelula; letra: string; extenso: string }[] = [
  { estado: 'A', letra: 'A', extenso: 'Atingido' },
  { estado: 'NA', letra: 'NA', extenso: 'Não atingido' },
  { estado: 'NAV', letra: 'NAV', extenso: 'Não avaliado' },
  { estado: 'P', letra: 'P', extenso: 'Presente' },
  { estado: 'F', letra: 'F', extenso: 'Falta' },
  { estado: 'FJ', letra: 'FJ', extenso: 'Falta justificada' },
  { estado: null, letra: '—', extenso: 'Sem lançamento' },
];

describe('CelulaEstado', () => {
  it.each(CASOS)('mostra a letra "$letra" e anuncia "$extenso"', ({ estado, letra, extenso }) => {
    render(<CelulaEstado estado={estado} rotulo="A01, objetivo 3" />);
    const celula = screen.getByRole('img', { name: nome('A01, objetivo 3', extenso, estado) });
    expect(celula).toHaveTextContent(letra);
    expect(celula.textContent).toBe(letra);
  });

  it.each(CASOS)('como botão, também mostra a letra "$letra"', ({ estado, letra, extenso }) => {
    render(<CelulaEstado estado={estado} rotulo="A02, objetivo 1" aoAlternar={() => undefined} />);
    const botao = screen.getByRole('button', { name: nome('A02, objetivo 1', extenso, estado) });
    expect(botao.tagName).toBe('BUTTON');
    expect(botao).toHaveTextContent(letra);
  });

  it('o nome acessível contém a letra visível', () => {
    render(<CelulaEstado estado="NA" rotulo="A04, objetivo 2" />);
    const celula = screen.getByRole('img');
    expect(celula.getAttribute('aria-label')).toContain(celula.textContent ?? '');
    expect(celula).toHaveAccessibleName('A04, objetivo 2: Não atingido (NA)');
  });

  it('null renderiza "—" com o modificador de sem lançamento', () => {
    render(<CelulaEstado estado={null} rotulo="A03, 10/02" />);
    const celula = screen.getByRole('img', { name: 'A03, 10/02: Sem lançamento' });
    expect(celula).toHaveTextContent('—');
    expect(celula).toHaveClass('celula-estado--sem-lancamento');
  });

  it('sem aoAlternar não é botão', () => {
    render(<CelulaEstado estado="A" rotulo="A01, objetivo 1" />);
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it('chama aoAlternar no clique e na barra de espaço', async () => {
    const usuario = userEvent.setup();
    const aoAlternar = vi.fn();
    render(<CelulaEstado estado="NAV" rotulo="A01, objetivo 1" aoAlternar={aoAlternar} />);
    const botao = screen.getByRole('button');
    await usuario.click(botao);
    botao.focus();
    await usuario.keyboard(' ');
    expect(aoAlternar).toHaveBeenCalledTimes(2);
  });

  it('percorre o ciclo NAV → A → NA → NAV ao tocar', async () => {
    const usuario = userEvent.setup();
    function Demo() {
      const [estado, setEstado] = useState<EstadoAvaliacao>('NAV');
      return (
        <CelulaEstado
          estado={estado}
          rotulo="A01, objetivo 1"
          aoAlternar={() => setEstado(proximoEstadoAvaliacao)}
        />
      );
    }
    render(<Demo />);
    const botao = screen.getByRole('button');
    expect(botao).toHaveAccessibleName('A01, objetivo 1: Não avaliado (NAV)');
    await usuario.click(botao);
    expect(botao).toHaveAccessibleName('A01, objetivo 1: Atingido (A)');
    expect(botao).toHaveTextContent('A');
    await usuario.click(botao);
    expect(botao).toHaveAccessibleName('A01, objetivo 1: Não atingido (NA)');
    expect(botao).toHaveTextContent('NA');
    await usuario.click(botao);
    expect(botao).toHaveAccessibleName('A01, objetivo 1: Não avaliado (NAV)');
    expect(botao).toHaveTextContent('NAV');
  });
});

describe('proximoEstadoAvaliacao', () => {
  it('segue o ciclo fixo NAV → A → NA → NAV', () => {
    expect(proximoEstadoAvaliacao('NAV')).toBe('A');
    expect(proximoEstadoAvaliacao('A')).toBe('NA');
    expect(proximoEstadoAvaliacao('NA')).toBe('NAV');
  });
});
