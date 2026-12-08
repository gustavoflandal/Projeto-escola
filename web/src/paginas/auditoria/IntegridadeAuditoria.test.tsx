import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { cadeia, verificacao } from '../../testes/dadosAuditoria';
import { USUARIOS, erroApi, eu, renderizarApp, servidorFalso } from '../../testes/servidorFalso';

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

async function abrir(resposta: Parameters<typeof servidorFalso>[0][string]) {
  servidorFalso({ 'GET /eu': eu(USUARIOS.admin), 'GET /auditoria/verificacao': resposta });
  const u = userEvent.setup();
  renderizarApp('/auditoria?aba=integridade');
  await u.click(await screen.findByRole('button', { name: 'Verificar agora' }));
  return u;
}

describe('/auditoria?aba=integridade', () => {
  it('nada é verificado até o clique; durante a execução, avisa e desativa o botão', async () => {
    let liberar: () => void = () => undefined;
    const espera = new Promise<void>((r) => {
      liberar = r;
    });
    const { de } = servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /auditoria/verificacao': async () => {
        await espera;
        return { corpo: verificacao() };
      },
    });
    const u = userEvent.setup();
    renderizarApp('/auditoria?aba=integridade');
    const botao = await screen.findByRole('button', { name: 'Verificar agora' });
    expect(de('GET', '/auditoria/verificacao')).toHaveLength(0);

    await u.click(botao);
    expect(await screen.findByText(/Verificando… pode levar alguns segundos/)).toBeInTheDocument();
    expect(botao).toHaveAttribute('aria-disabled', 'true');
    await u.click(botao);
    liberar();
    await screen.findByText('Registros permanentes');
    expect(de('GET', '/auditoria/verificacao')).toHaveLength(1);
  });

  it('íntegra: texto, contagem e marca atual', async () => {
    await abrir({ corpo: verificacao() });
    const cartao = await screen.findByRole('article', { name: 'Registros permanentes' });
    expect(within(cartao).getByText('Íntegra')).toBeInTheDocument();
    expect(
      within(cartao).getByText(/48\.211 registros verificados \(nº 1 a nº 48\.211\)/),
    ).toBeInTheDocument();
    expect(
      within(cartao).getByText(/Marca atual: nº 48\.211 · 9f2c1ab07d3e44f2/),
    ).toBeInTheDocument();
    expect(within(cartao).getByText(/Anote esta marca periodicamente/)).toBeInTheDocument();
    expect(screen.getByRole('article', { name: 'Registros de acesso' })).toBeInTheDocument();
  });

  it('quebra: ponto de quebra em linguagem de escola, com o link do registro', async () => {
    const quebra = {
      sequencia: 18234,
      registroId: 'r-quebrado',
      ocorridoEm: '2026-11-13T14:02:00-03:00',
      motivo: 'CONTEUDO_ALTERADO' as const,
    };
    await abrir({
      corpo: verificacao({
        cadeias: [
          cadeia({
            situacao: 'quebrada',
            integraAte: 18233,
            quebra,
            ocorrencias: [
              quebra,
              { ...quebra, sequencia: 20000, registroId: 'r-apagado', motivo: 'SEQUENCIA_AUSENTE' },
            ],
            totalOcorrencias: 5,
          }),
        ],
      }),
    });
    const cartao = await screen.findByRole('article', { name: 'Registros permanentes' });
    expect(within(cartao).getByText('Quebra encontrada')).toBeInTheDocument();
    expect(within(cartao).getByText('Íntegra do nº 1 ao nº 18.233.')).toBeInTheDocument();
    expect(
      within(cartao).getByText(/nº 18\.234, de .*foi alterado depois de gravado/),
    ).toBeInTheDocument();
    expect(within(cartao).getByText(/um registro foi apagado/)).toBeInTheDocument();
    expect(within(cartao).getByText('Mais 3 ocorrências não listadas.')).toBeInTheDocument();
    const links = within(cartao).getAllByRole('link', { name: 'Ver o registro' });
    expect(links[0]).toHaveAttribute('href', '/auditoria/r-quebrado');
  });

  it('atenção com a chave de desenvolvimento é explicada', async () => {
    await abrir({
      corpo: verificacao({
        segredoDeDesenvolvimento: true,
        cadeias: [cadeia({ situacao: 'atencao', selagemAtrasada: true, pendentesSelagem: 7 })],
        fila: { pendentes: 0, descartadosDesdePartida: 4 },
      }),
    });
    expect(await screen.findByText(/usa a chave de teste/)).toBeInTheDocument();
    expect(screen.getByText(/a verificação não tem valor de prova/)).toBeInTheDocument();
    expect(screen.getByText('Atenção')).toBeInTheDocument();
    expect(screen.getByText(/A selagem está atrasada: 7 registros aguardam/)).toBeInTheDocument();
    expect(screen.getByText(/4 registros de acesso foram descartados/)).toBeInTheDocument();
  });

  it('mostra os cortes da retenção', async () => {
    await abrir({
      corpo: verificacao({
        cadeias: [
          cadeia({
            cadeia: 'acesso',
            cortes: [
              {
                registroId: 'c1',
                sequencia: 12341,
                faixas: [{ de: 1, ate: 12340, quantidade: 12340 }],
                quantidade: 12340,
              },
            ],
          }),
        ],
      }),
    });
    expect(
      await screen.findByText(/A retenção apagou 12\.340 registros de acesso/),
    ).toBeInTheDocument();
  });

  it('409 mostra que já há uma verificação em andamento', async () => {
    await abrir(erroApi(409, 'VERIFICACAO_EM_ANDAMENTO', 'em andamento'));
    expect(
      await screen.findByText('Uma verificação já está em andamento. Aguarde e tente de novo.'),
    ).toBeInTheDocument();
  });

  it('outro erro mostra a mensagem da API', async () => {
    await abrir(erroApi(500, 'ERRO_INTERNO', 'A verificação falhou.'));
    expect(await screen.findByText('A verificação falhou.')).toBeInTheDocument();
  });
});
