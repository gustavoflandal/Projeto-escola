import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Rotas } from '../../App';
import { definirCsrf } from '../../api/cliente';
import { ProvedorSessao } from '../../sessao/ProvedorSessao';
import { ProvedorTema } from '../../tema/ProvedorTema';
import {
  USUARIOS,
  eu,
  paginado,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const EU = {
  usuario: {
    id: 'u1',
    nome: 'Maria Aparecida Souza',
    email: 'maria@escola.br',
    perfil: 'professor',
    trocarSenha: false,
  },
  csrf: 'tok',
  turmas: [],
};

beforeEach(() => {
  vi.stubGlobal(
    'fetch',
    vi.fn().mockResolvedValueOnce(
      new Response(JSON.stringify(EU), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    ),
  );
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

function renderizar() {
  return render(
    <MemoryRouter initialEntries={['/']}>
      <ProvedorTema>
        <ProvedorSessao>
          <Rotas />
        </ProvedorSessao>
      </ProvedorTema>
    </MemoryRouter>,
  );
}

describe('Cabecalho', () => {
  it('mostra só o primeiro nome do usuário', async () => {
    renderizar();
    expect(await screen.findByText('Maria')).toBeInTheDocument();
    expect(screen.queryByText('Maria Aparecida Souza')).not.toBeInTheDocument();
  });

  it('Esc fecha a gaveta e devolve o foco ao botão Menu', async () => {
    const u = userEvent.setup();
    renderizar();
    const menu = await screen.findByRole('button', { name: 'Menu' });
    await u.click(menu);
    expect(menu).toHaveAttribute('aria-expanded', 'true');
    screen.getByRole('button', { name: 'Sair' }).focus();
    await u.keyboard('{Escape}');
    expect(menu).toHaveAttribute('aria-expanded', 'false');
    expect(menu).toHaveFocus();
  });

  it('a ordem do DOM é marca, barra de contexto, Menu, seletor e gaveta', async () => {
    renderizar();
    const menu = await screen.findByRole('button', { name: 'Menu' });
    const resumo = screen.getByText('Nenhuma turma vinculada', { selector: '.barra-contexto__valor' });
    const turma = screen.getByLabelText('Turma');
    const sair = screen.getByRole('button', { name: 'Sair' });
    const segue = (a: Element, b: Element) =>
      Boolean(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING);
    expect(segue(resumo, menu)).toBe(true);
    expect(segue(menu, turma)).toBe(true);
    expect(segue(turma, sair)).toBe(true);
  });

  it('em tela larga mostra a barra e os controles uma só vez, sem Menu nem gaveta', async () => {
    vi.stubGlobal('matchMedia', (consulta: string) => ({
      matches: consulta.includes('min-width: 1024px'),
      media: consulta,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
    renderizar();
    expect(await screen.findByText('Maria')).toBeInTheDocument();
    expect(screen.getAllByRole('navigation', { name: 'Principal' })).toHaveLength(1);
    expect(screen.getAllByRole('button', { name: 'Sair' })).toHaveLength(1);
    expect(screen.queryByRole('button', { name: 'Menu' })).not.toBeInTheDocument();
  });

  // Desde o M23 (ADR-0030), o cabeçalho monta a navegação a partir do registro
  // (navegacao/modulos.ts), em três níveis. Na rota "/" só o nível 1 (barra
  // "Principal") aparece: "Hoje" não tem abas de nível 2. "Painel" virou "Hoje"
  // (seção 2.2 do contrato do M23); Auditoria e Administração saem da barra e
  // passam a viver dentro do módulo Administração (seletor de nível 0).
  it.each([
    ['administrador', USUARIOS.admin, [], ['Hoje', 'Relatórios', 'Contraturno']],
    [
      'coordenação',
      USUARIOS.coordenacao,
      [turmaResumo(false)],
      ['Hoje', 'Turma', 'Relatórios', 'Contraturno'],
    ],
    [
      'coordenação na turma por disciplina',
      USUARIOS.coordenacao,
      [turmaResumo(false, undefined, { organizacao: 'por_disciplina', gerir: true })],
      ['Hoje', 'Turma', 'Relatórios', 'Contraturno'],
    ],
    ['professor com turma', USUARIOS.regente, [turmaResumo(true)], ['Hoje', 'Turma', 'Relatórios']],
    ['professor sem turma', USUARIOS.especialista, [], ['Hoje', 'Relatórios']],
  ] as const)('navegação por perfil: %s', async (_nome, usuario, turmas, esperados) => {
    servidorFalso({
      'GET /eu': eu(usuario, [...turmas]),
      'GET /painel/pendencias': paginado([]),
    });
    renderizarApp('/?turma=t1');
    const nav = await screen.findByRole('navigation', { name: 'Principal' });
    const links = within(nav)
      .getAllByRole('link')
      .map((l) => l.textContent);
    expect(links).toEqual(esperados);
    expect(within(nav).getByRole('link', { name: 'Hoje' })).toHaveAttribute('aria-current', 'page');
  });

  it('nunca passa de 4 itens no nível 1, mesmo no pior caso (coordenação, com turma)', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.coordenacao, [turmaResumo(false)]),
      'GET /painel/pendencias': paginado([]),
    });
    renderizarApp('/?turma=t1');
    const nav = await screen.findByRole('navigation', { name: 'Principal' });
    expect(within(nav).getAllByRole('link').length).toBeLessThanOrEqual(4);
  });

  it('o seletor de módulo some quando há um módulo só (professor)', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /painel/pendencias': paginado([]),
    });
    renderizarApp('/?turma=t1');
    await screen.findByRole('navigation', { name: 'Principal' });
    expect(screen.queryByRole('button', { name: /Pedagógico/ })).not.toBeInTheDocument();
  });

  it('o seletor de módulo aparece para a administração, com Administração no menu', async () => {
    const u = userEvent.setup();
    servidorFalso({
      'GET /eu': eu(USUARIOS.admin, []),
      'GET /painel/pendencias': paginado([]),
    });
    renderizarApp('/?turma=t1');
    const botao = await screen.findByRole('button', { name: /Pedagógico/ });
    expect(botao).toHaveAttribute('aria-expanded', 'false');
    await u.click(botao);
    expect(botao).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByRole('menuitem', { name: 'Administração' })).toBeInTheDocument();
  });

  it('abre as abas de nível 2 ao entrar numa tela da turma, sem perder o nível 1', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    });
    renderizarApp('/chamada?turma=t1');
    const nivel1 = await screen.findByRole('navigation', { name: 'Principal' });
    expect(within(nivel1).getByRole('link', { name: 'Turma' })).toBeInTheDocument();
    const nivel2 = await screen.findByRole('navigation', { name: 'Turma' });
    expect(within(nivel2).getByRole('link', { name: 'Chamada' })).toHaveAttribute(
      'aria-current',
      'page',
    );
  });
});
