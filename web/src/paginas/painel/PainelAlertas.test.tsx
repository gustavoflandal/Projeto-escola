import { screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { respostaAlertas, ALERTAS_EXEMPLO } from '../../testes/dadosM5';
import {
  USUARIOS,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const URL_PAINEL = '/?turma=t1';

function servidorPainel(extras: Record<string, unknown> = {}) {
  return servidorFalso({
    'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    'GET /painel/pendencias': { corpo: { itens: [], total: 0, pagina: 1, tamanhoPagina: 25 } },
    ...(extras as Parameters<typeof servidorFalso>[0]),
  });
}

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

afterEach(() => {
  // cleanup automático pelo testing-library
});

describe('PainelAlertas — exibição', () => {
  it('renderiza 3 alertas com severidades corretas', async () => {
    servidorPainel({
      'GET /turmas/t1/alertas': { corpo: respostaAlertas(ALERTAS_EXEMPLO) },
    });
    renderizarApp(URL_PAINEL);

    // Aguarda os alertas aparecerem
    await screen.findByText(/classificação proparoxítona/i);

    // Verifica os 3 alertas
    expect(screen.getByText(/classificação proparoxítona/i)).toBeInTheDocument();
    expect(screen.getByText(/Maria \(nº 3\): frequência acumulada de 72,0%/i)).toBeInTheDocument();
    expect(screen.getByText(/matemática com 45%/i)).toBeInTheDocument();

    // Os 3 alertas estão renderizados na lista
    const itens = screen.getAllByRole('listitem');
    expect(itens.length).toBe(3);
  });

  it('sem alertas → texto "Nenhum alerta no momento"', async () => {
    servidorPainel({
      'GET /turmas/t1/alertas': { corpo: respostaAlertas([]) },
    });
    renderizarApp(URL_PAINEL);

    await screen.findByText('Nenhum alerta no momento.');
  });

  it('severidade alta tem indicador correto', async () => {
    const alertaAlta = ALERTAS_EXEMPLO[0] ?? ALERTAS_EXEMPLO[1];
    servidorPainel({
      'GET /turmas/t1/alertas': { corpo: respostaAlertas(alertaAlta ? [alertaAlta] : []) },
    });
    renderizarApp(URL_PAINEL);

    await screen.findByText(/classificação proparoxítona/i);

    // O item de alta severidade deve ter a classe correspondente
    const item = screen.getByText(/classificação proparoxítona/i).closest('li');
    expect(item).toHaveClass('alertas__item--alta');
  });

  it('severidade media tem indicador correto', async () => {
    const alertaMedia = ALERTAS_EXEMPLO[2] ?? ALERTAS_EXEMPLO[0];
    servidorPainel({
      'GET /turmas/t1/alertas': { corpo: respostaAlertas(alertaMedia ? [alertaMedia] : []) },
    });
    renderizarApp(URL_PAINEL);

    await screen.findByText(/matemática com 45%/i);

    const item = screen.getByText(/matemática com 45%/i).closest('li');
    expect(item).toHaveClass('alertas__item--media');
  });

  it('mensagem muito longa é truncada a 80 chars', async () => {
    const mensagemLonga =
      'Este é um alerta com mensagem muito longa que deve ser truncada para caber no espaço disponível na interface do painel.';
    servidorPainel({
      'GET /turmas/t1/alertas': {
        corpo: respostaAlertas([
          {
            tipo: 'conteudo_nao_aplicado',
            severidade: 'alta',
            descricao: mensagemLonga,
            linkAcao: '/avaliacao',
          },
        ]),
      },
    });
    renderizarApp(URL_PAINEL);

    await screen.findByRole('list', { name: /lista de alertas/i });

    // O texto deve estar truncado (menos de 80 chars visíveis)
    const textos = screen.getAllByText(/este é um alerta/i);
    expect(textos.length).toBeGreaterThan(0);
    const textoVisivel = textos[0]?.textContent ?? '';
    expect(textoVisivel.length).toBeLessThanOrEqual(83); // 80 + "…" = 81; margem para segurança
  });

  it('sem turma selecionada não exibe painel de alertas', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /painel/pendencias': { corpo: { itens: [], total: 0, pagina: 1, tamanhoPagina: 25 } },
    });
    // Renderiza sem turma na URL
    renderizarApp('/');

    // Aguarda a página carregar sem turma
    await screen.findByRole('heading', { name: 'Painel' });

    // Seção de alertas não deve aparecer (sem turma selecionada, PainelAlertas retorna null)
    expect(screen.queryByRole('heading', { name: 'Alertas' })).not.toBeInTheDocument();
  });
});

describe('PainelAlertas — frequência em risco com o nome (D-79 C)', () => {
  const emRisco = (nome: string, numero: number, freq: string) => ({
    tipo: 'frequencia_em_risco' as const,
    severidade: 'alta' as const,
    descricao: `${nome} (nº ${numero}): frequência acumulada de ${freq}%`,
    linkAcao: '/chamada?turma=t1',
    aluno: { id: `a${numero}`, numero, nome },
    frequencia: freq,
  });

  it('monta o texto pelo dicionário, com o nome e a frequência com vírgula', async () => {
    servidorPainel({
      'GET /turmas/t1/alertas': { corpo: respostaAlertas([emRisco('Carla', 3, '59.5')]) },
    });
    renderizarApp(URL_PAINEL);

    await screen.findByText('Carla (nº 3): frequência acumulada de 59,5%');
    expect(screen.queryByText(/e mais/i)).not.toBeInTheDocument();
  });

  it('com 1 aluno de fora, o aviso fica no singular', async () => {
    servidorPainel({
      'GET /turmas/t1/alertas': { corpo: respostaAlertas([emRisco('Carla', 3, '59.5')], 1) },
    });
    renderizarApp(URL_PAINEL);

    await screen.findByText('e mais 1 aluno com frequência em risco');
  });

  it('com vários alunos de fora, o aviso fica no plural', async () => {
    servidorPainel({
      'GET /turmas/t1/alertas': { corpo: respostaAlertas([emRisco('Carla', 3, '59.5')], 4) },
    });
    renderizarApp(URL_PAINEL);

    await screen.findByText('e mais 4 alunos com frequência em risco');
  });

  it('com 0 de fora, não há aviso', async () => {
    servidorPainel({
      'GET /turmas/t1/alertas': { corpo: respostaAlertas(ALERTAS_EXEMPLO, 0) },
    });
    renderizarApp(URL_PAINEL);

    await screen.findByText(/classificação proparoxítona/i);
    expect(screen.queryByText(/e mais/i)).not.toBeInTheDocument();
  });

  it('nome longo não é truncado: o nome e a frequência aparecem inteiros', async () => {
    const nome = 'Maria Eduarda Fernandes de Albuquerque Cavalcanti Bezerra';
    servidorPainel({
      'GET /turmas/t1/alertas': { corpo: respostaAlertas([emRisco(nome, 12, '41.7')]) },
    });
    renderizarApp(URL_PAINEL);

    await screen.findByText(`${nome} (nº 12): frequência acumulada de 41,7%`);
  });
});
