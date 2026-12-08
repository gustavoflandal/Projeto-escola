// M9a (9.5): a grade de objetivos de um período por notas fica em leitura, com o aviso e o caminho para as notas.
import { screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { gradeAvaliacao } from '../../testes/dadosM3';
import { ANOS_M9 } from '../../testes/dadosM9';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});
afterEach(() => vi.unstubAllGlobals());

describe('Grade de objetivos num período por notas', () => {
  it('mostra o aviso, o link para /notas e não deixa alternar as células', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [
        turmaResumo(false, [{ id: 'd-mat', nome: 'Matemática' }], { organizacao: 'por_disciplina' }),
      ]),
      'GET /anos-letivos': ANOS_M9,
      'GET /turmas/t1/avaliacoes': { corpo: { ...gradeAvaliacao(), modalidade: 'notas' } },
    });
    renderizarApp('/avaliacao?turma=t1&periodo=1&disciplina=d-mat');
    expect(await screen.findByText(/Este período é avaliado por notas/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Ir para a grade de notas' })).toHaveAttribute(
      'href',
      expect.stringContaining('/notas'),
    );
    await screen.findByRole('grid');
    expect(screen.queryByRole('button', { name: /Marcar coluna de/ })).not.toBeInTheDocument();
  });

  function abrirCom(extras: Parameters<typeof gradeAvaliacao>[0]) {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [
        turmaResumo(false, [{ id: 'd-mat', nome: 'Matemática' }], { organizacao: 'por_disciplina' }),
      ]),
      'GET /anos-letivos': ANOS_M9,
      'GET /turmas/t1/avaliacoes': { corpo: gradeAvaliacao(extras) },
    });
    renderizarApp('/avaliacao?turma=t1&periodo=1&disciplina=d-mat');
  }

  it('por notas: o rodapé é a nota do período do servidor, sem a cobertura "a/b" dos objetivos', async () => {
    const base = gradeAvaliacao();
    abrirCom({
      modalidade: 'notas',
      notasPorAluno: base.notasPorAluno.map((n) => ({ ...n, nota: '6.6', atingidos: 0, avaliados: 0 })),
    });
    const grade = await screen.findByRole('grid');
    expect(within(grade).getByText('Nota do período')).toBeInTheDocument();
    expect(within(grade).getAllByText('6,6').length).toBeGreaterThan(0);
    expect(within(grade).queryByText('0/0')).not.toBeInTheDocument();
  });

  it('mista: explica que a nota é a do período e mostra a parcela dos objetivos do servidor', async () => {
    const base = gradeAvaliacao();
    abrirCom({
      modalidade: 'mista',
      notasPorAluno: base.notasPorAluno.map((n, i) => ({
        ...n,
        nota: '7.3',
        ...(i === 0 ? { parcelaObjetivos: '8.1' } : {}),
      })),
    });
    const grade = await screen.findByRole('grid');
    expect(screen.getByRole('note')).toHaveTextContent(/nota de cada aluno é a do período/);
    expect(within(grade).getByText('Parcela dos objetivos')).toBeInTheDocument();
    expect(within(grade).getByLabelText('Nota só dos objetivos')).toHaveTextContent('8,1');
    expect(within(grade).getAllByText('7,3').length).toBeGreaterThan(0);
    // Na mista a grade de objetivos segue editável.
    expect(screen.queryByText(/Este período é avaliado por notas/)).not.toBeInTheDocument();
  });
});
