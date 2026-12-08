// Grade de avaliação: a nota ao vivo segue o perfil (escala, casas e conceito) que o servidor manda (M8, T15).
import { screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { NotaAluno } from '../../api/tipos';
import { gradeAvaliacao, resultadoGravar } from '../../testes/dadosM3';
import { perfilBrasil } from '../../testes/dadosM8';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const URL_AVALIACAO = '/avaliacao?turma=t1&periodo=1&disciplina=d-mat';

function abrir(notas: NotaAluno[], perfil = perfilBrasil()) {
  servidorFalso({
    'GET /eu': eu(USUARIOS.especialista, [
      turmaResumo(false, [{ id: 'd-mat', nome: 'Matemática' }], {
        organizacao: 'por_disciplina',
        gerir: false,
      }),
    ]),
    'GET /anos-letivos': {
      corpo: [
        {
          id: 'al',
          ano: 2026,
          periodos: [{ id: 'b-1', numero: 1, inicio: '2026-02-01', fim: '2026-04-30', diasPrevistos: 50 }],
        },
      ],
    },
    'GET /turmas/t1/avaliacoes': { corpo: gradeAvaliacao({ notasPorAluno: notas, perfil }) },
    'PUT /avaliacoes': { corpo: resultadoGravar() },
  });
  renderizarApp(URL_AVALIACAO);
}

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('Grade de avaliação com o perfil do servidor', () => {
  it('formata a nota com as casas do perfil, sem arredondar', async () => {
    abrir(
      [
        { alunoId: 'a-1', nota: '7.5', atingidos: 3, avaliados: 4, cadastrados: 4 },
        { alunoId: 'a-2', nota: '6.666', atingidos: 2, avaliados: 3, cadastrados: 4 },
        { alunoId: 'a-3', nota: null, atingidos: 0, avaliados: 0, cadastrados: 4 },
      ],
      perfilBrasil({ escala: { minima: 1, maxima: 10, casasDecimais: 2 } }),
    );
    await screen.findByRole('grid');
    expect(screen.getByText('7,50')).toBeInTheDocument();
    expect(screen.getByText('6,666')).toBeInTheDocument();
    // Sem nota: "—", nunca zero.
    expect(screen.getByLabelText('Nota indisponível')).toHaveTextContent('—');
  });

  it('mostra o conceito ao lado do número quando o perfil pede os dois', async () => {
    abrir(
      [{ alunoId: 'a-1', nota: '9', conceito: 'Ótimo', atingidos: 4, avaliados: 4, cadastrados: 4 }],
      perfilBrasil({ expressao: 'numero_e_conceito' }),
    );
    await screen.findByRole('grid');
    expect(screen.getByText('9,0')).toBeInTheDocument();
    expect(screen.getByText('Ótimo')).toBeInTheDocument();
  });

  it('mostra só o conceito quando o perfil é de conceito', async () => {
    abrir(
      [{ alunoId: 'a-1', nota: '9', conceito: 'Ótimo', atingidos: 4, avaliados: 4, cadastrados: 4 }],
      perfilBrasil({ expressao: 'conceito' }),
    );
    await screen.findByRole('grid');
    expect(screen.getByText('Ótimo')).toBeInTheDocument();
    expect(screen.queryByText('9,0')).not.toBeInTheDocument();
  });
});
