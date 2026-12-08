import { screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { quadroTurma } from '../../testes/dadosM5';
import { USUARIOS, eu, renderizarApp, servidorFalso, turmaResumo } from '../../testes/servidorFalso';

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

describe('Quadro de médias: coluna Frequência (M8b, 10.1)', () => {
  it('mostra a frequência total com vírgula, "—" quando nula, e a dica com o mínimo do perfil', async () => {
    const base = quadroTurma();
    const quadro = {
      ...base,
      alunos: base.alunos.map((a, i) => (i === 0 ? { ...a, frequenciaTotal: '87.5' } : a)),
    };
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/medias': { corpo: quadro },
    });
    renderizarApp('/turmas/t1/quadro');
    await screen.findByText('Ana Lima');

    expect(screen.getByRole('columnheader', { name: 'Frequência' })).toBeInTheDocument();
    const ana = screen.getByLabelText('Frequência total de Ana Lima: 87,5%');
    expect(ana).toHaveTextContent('87,5%');
    const bruno = screen.getByLabelText('Frequência total de Bruno Costa: sem dados');
    expect(within(bruno).getByText('—')).toBeInTheDocument();
    expect(bruno).not.toHaveTextContent('0%');
    expect(
      screen.getByText(new RegExp(`mínimo de ${quadro.perfil.frequenciaMinima}%`)),
    ).toBeInTheDocument();
  });
});
