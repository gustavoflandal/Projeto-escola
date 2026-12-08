import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import { configuracao } from '../../testes/dadosAuditoria';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
} from '../../testes/servidorFalso';

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('/admin?aba=auditoria: matriz', () => {
  it('célula obrigatória fica travada, com o texto "Obrigatório" e o motivo ligado por aria-describedby', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /auditoria/configuracao': { corpo: configuracao() },
    });
    renderizarApp('/admin?aba=auditoria');

    const caixa = await screen.findByRole('checkbox', {
      name: /Cadastro em Chamada do dia: obrigatório/,
    });
    expect(caixa).toBeDisabled();
    expect(caixa).toBeChecked();
    const idMotivo = caixa.getAttribute('aria-describedby') ?? '';
    expect(document.getElementById(idMotivo)).toHaveTextContent(/registro oficial/);
    const linha = caixa.closest('tr') as HTMLElement;
    expect(within(linha).getByText('Obrigatório')).toBeInTheDocument();
    expect(within(linha).getByText(/Objetivos criados aqui/)).toBeInTheDocument();

    const livre = screen.getByRole('checkbox', {
      name: 'Registrar acesso em Alunos e responsáveis',
    });
    expect(livre).toBeEnabled();
    expect(screen.getAllByText('Não registrar').length).toBeGreaterThan(0);
    expect(screen.getAllByText('não se aplica').length).toBeGreaterThan(0);
    expect(screen.getAllByRole('columnheader').length).toBeGreaterThanOrEqual(7);
  });

  it('"Por quê?" abre o motivo', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /auditoria/configuracao': { corpo: configuracao() },
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=auditoria');
    const botoes = await screen.findAllByRole('button', { name: 'Por quê?' });
    expect(botoes[0]).toHaveAttribute('aria-expanded', 'false');
    await u.click(botoes[0] as HTMLElement);
    expect(botoes[0]).toHaveAttribute('aria-expanded', 'true');
  });

  it('a coordenação vê tudo desabilitado e sem botão de salvar', async () => {
    const { de } = servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao),
      'GET /auditoria/configuracao': { corpo: configuracao() },
    });
    renderizarApp('/admin?aba=auditoria');
    await screen.findByRole('checkbox', { name: 'Registrar acesso em Alunos e responsáveis' });
    for (const caixa of screen.getAllByRole('checkbox')) expect(caixa).toBeDisabled();
    expect(screen.queryByRole('button', { name: 'Salvar configuração' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Restaurar padrão' })).not.toBeInTheDocument();
    expect(screen.getByText(/guardados por 12 meses/)).toBeInTheDocument();
    expect(de('PUT', '/auditoria/configuracao')).toHaveLength(0);
  });

  it('a administração salva com a versão e vê o resumo na confirmação', async () => {
    const atualizada = configuracao({ versao: 4, retencaoAcessoMeses: 6 });
    const { de } = servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /auditoria/configuracao': { corpo: configuracao() },
      'PUT /auditoria/configuracao': { corpo: atualizada },
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=auditoria');

    const salvar = await screen.findByRole('button', { name: 'Salvar configuração' });
    expect(salvar).toHaveAttribute('aria-disabled', 'true');

    await u.click(
      screen.getByRole('checkbox', { name: 'Registrar alteração em Alunos e responsáveis' }),
    );
    const campo = screen.getByLabelText(/Guardar os registros de acesso/);
    await u.clear(campo);
    await u.type(campo, '6');
    await u.click(screen.getByRole('button', { name: 'Salvar configuração' }));

    expect(screen.getByText(/1 registro ligado/)).toBeInTheDocument();
    expect(screen.getByText(/retenção de 12 para 6 meses/)).toBeInTheDocument();
    expect(screen.getByText(/Acessos com mais de 6 meses serão apagados/)).toBeInTheDocument();

    await u.click(screen.getByRole('button', { name: 'Confirmar' }));
    await screen.findByText('Configuração da auditoria salva.');

    const enviado = de('PUT', '/auditoria/configuracao')[0]?.corpo as {
      versao: number;
      retencaoAcessoMeses: number;
      celulas: { tela: string; acao: string; ligado: boolean }[];
    };
    expect(enviado.versao).toBe(3);
    expect(enviado.retencaoAcessoMeses).toBe(6);
    expect(enviado.celulas).toContainEqual({ tela: 'alunos', acao: 'alteracao', ligado: true });
    expect(
      enviado.celulas.find((c) => c.tela === 'chamada.dia' && c.acao === 'cadastro'),
    ).toBeUndefined();
  });

  it('retenção fora de 1 a 60 é recusada no campo', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /auditoria/configuracao': { corpo: configuracao() },
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=auditoria');
    const campo = await screen.findByLabelText(/Guardar os registros de acesso/);
    await u.clear(campo);
    await u.type(campo, '61');
    expect(screen.getByText('Informe um número inteiro de 1 a 60.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Salvar configuração' })).toHaveAttribute(
      'aria-disabled',
      'true',
    );
  });

  it('409 mostra a mensagem de conflito e "Recarregar" busca a versão atual', async () => {
    let leituras = 0;
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin),
      'GET /auditoria/configuracao': () => {
        leituras += 1;
        return { corpo: configuracao({ versao: leituras === 1 ? 3 : 5 }) };
      },
      'PUT /auditoria/configuracao': erroApi(
        409,
        'CONFIGURACAO_DESATUALIZADA',
        'A configuração mudou.',
      ),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=auditoria');
    await u.click(
      await screen.findByRole('checkbox', { name: 'Registrar alteração em Alunos e responsáveis' }),
    );
    await u.click(screen.getByRole('button', { name: 'Salvar configuração' }));
    await u.click(screen.getByRole('button', { name: 'Confirmar' }));

    expect(await screen.findByText(/Outra pessoa alterou a configuração/)).toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Recarregar' }));
    await waitFor(() => expect(leituras).toBe(2));
    await waitFor(() =>
      expect(screen.queryByText(/Outra pessoa alterou a configuração/)).not.toBeInTheDocument(),
    );
  });

  it('403 na leitura mostra a mensagem da API', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao),
      'GET /auditoria/configuracao': erroApi(403, 'SEM_PERMISSAO', 'Sem permissão para isto.'),
    });
    renderizarApp('/admin?aba=auditoria');
    expect(await screen.findByText('Sem permissão para isto.')).toBeInTheDocument();
  });
});
