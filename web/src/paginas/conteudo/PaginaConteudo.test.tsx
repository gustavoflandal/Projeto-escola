import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { RegistroConteudo } from '../../api/tipos';
import { MATEMATICA, aula, diaDaChamada, turma7A } from '../../testes/dadosChamada';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
} from '../../testes/servidorFalso';

const HELENA = { id: 'u-dani', nome: 'Danielle Regente' };

function registro(data: string, texto: string, extras: Partial<RegistroConteudo> = {}): RegistroConteudo {
  return {
    data,
    ordem: 1,
    disciplina: null,
    titulo: texto,
    texto,
    disciplinas: [],
    registradoPor: HELENA,
    atualizadoEm: '2026-03-13T14:00:00Z',
    objetivoIds: [],
    aplicado: false,
    ...extras,
  };
}


beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('/conteudo', () => {
  it('lista o bimestre do contexto com select de conteúdos', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/conteudos': {
        corpo: [
          registro('2026-03-12', 'Leitura compartilhada', {
            disciplinas: [{ id: 'd-por', nome: 'Língua Portuguesa' }],
          }),
          registro('2026-03-13', 'Frações equivalentes'),
        ],
      },
    });
    renderizarApp('/conteudo?turma=t1&periodo=1');

    const selecionar = await screen.findByLabelText('Selecione um conteúdo para consultar ou editar');
    expect(selecionar).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Conteúdos do 1º bimestre' })).toBeInTheDocument();
    expect(s.de('GET', '/turmas/t1/conteudos')[0]?.busca.get('periodo')).toBe('1');

    const opcoes = within(selecionar).getAllByRole('option');
    expect(opcoes.length).toBe(3); // placeholder + 2 conteúdos
  });

  it('sem bimestre no contexto: pede o bimestre', async () => {
    const s = servidorFalso({ 'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]) });
    renderizarApp('/conteudo?turma=t1');
    expect(
      await screen.findByText('Escolha o bimestre para ver os conteúdos registrados.'),
    ).toBeInTheDocument();
    expect(s.de('GET', '/turmas/t1/conteudos')).toHaveLength(0);
  });

  it('listbox mostra todos os conteúdos do bimestre', async () => {
    const muitos = Array.from({ length: 30 }, (_, i) =>
      registro(`2026-03-${String(i + 1).padStart(2, '0')}`, `Conteúdo ${i + 1}`),
    );
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/conteudos': { corpo: muitos },
    });
    renderizarApp('/conteudo?turma=t1&periodo=1');

    const selecionar = await screen.findByLabelText('Selecione um conteúdo para consultar ou editar');
    const opcoes = within(selecionar).getAllByRole('option');
    // 30 conteúdos + placeholder
    expect(opcoes.length).toBe(31);
  });

  it('regente edita o conteúdo com título e texto', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/conteudos': { corpo: [registro('2026-03-13', 'Frações')] },
      'GET /turmas/t1/chamada/2026-03-13': {
        corpo: diaDaChamada({
          data: '2026-03-13',
          aulas: [
            aula({
              conteudo: {
                titulo: 'Frações',
                texto: 'Frações',
                disciplinas: [{ id: 'd-mat', nome: 'Matemática' }],
                registradoPor: HELENA,
                atualizadoEm: null,
                objetivoIds: [],
                aplicado: false,
              },
            }),
          ],
        }),
      },
      'GET /turmas/t1/conteudos/2026-03-13/aulas/1/anexos': { corpo: { anexos: [] } },
      'PUT /turmas/t1/conteudos/2026-03-13': (req) => {
        const corpo = req.corpo as { titulo: string; texto: string };
        return { corpo: registro('2026-03-13', corpo.texto, { titulo: corpo.titulo }) };
      },
    });
    const u = userEvent.setup();
    renderizarApp('/conteudo?turma=t1&periodo=1&editar=2026-03-13');

    expect(await screen.findByRole('heading', { name: 'Conteúdo do dia' })).toHaveFocus();
    const titulo = await screen.findByLabelText('Título');
    const texto = screen.getByLabelText('Conteúdo trabalhado');
    expect(titulo).toHaveValue('Frações');
    expect(texto).toHaveValue('Frações');
    // A disciplina é exibida como texto (não como caixa de marcação)
    expect(screen.getByText('todas')).toBeInTheDocument();

    // Validação: título vazio → erro
    await u.clear(titulo);
    await u.click(screen.getByRole('button', { name: 'Salvar conteúdo' }));
    expect(titulo).toHaveAccessibleDescription(/título/i);

    // Validação: texto vazio → erro
    await u.type(titulo, 'Frações equivalentes');
    await u.clear(texto);
    await u.click(screen.getByRole('button', { name: 'Salvar conteúdo' }));
    expect(texto).toHaveAccessibleDescription(/Escreva o conteúdo/);

    await u.type(texto, 'Frações equivalentes detalhadas');
    await u.click(screen.getByRole('button', { name: 'Salvar conteúdo' }));
    expect(await screen.findByText('Conteúdo "Frações equivalentes" salvo.')).toBeInTheDocument();
    const put = s.de('PUT', '/turmas/t1/conteudos/2026-03-13')[0];
    expect(put?.busca.get('aula')).toBe('1');
    expect(put?.corpo).toMatchObject({
      titulo: 'Frações equivalentes',
      texto: 'Frações equivalentes detalhadas',
      objetivoIds: [],
    });
  });

  it('erro DISCIPLINA_FORA_DA_TURMA aparece como erro geral do formulário', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
      'GET /turmas/t1/conteudos': { corpo: [] },
      'GET /turmas/t1/chamada/2026-03-13': { corpo: diaDaChamada({ data: '2026-03-13' }) },
      'GET /turmas/t1/conteudos/2026-03-13/aulas/1/anexos': { corpo: { anexos: [] } },
      'PUT /turmas/t1/conteudos/2026-03-13': erroApi(
        422,
        'DISCIPLINA_FORA_DA_TURMA',
        'A disciplina não está vinculada à turma.',
      ),
    });
    const u = userEvent.setup();
    renderizarApp('/conteudo?turma=t1&periodo=1&editar=2026-03-13');
    await u.type(await screen.findByLabelText('Título'), 'Algum título');
    await u.type(screen.getByLabelText('Conteúdo trabalhado'), 'Texto');
    await u.click(screen.getByRole('button', { name: 'Salvar conteúdo' }));
    expect(await screen.findByText('A disciplina não está vinculada à turma.')).toBeInTheDocument();
  });

  it('turma por disciplina: escolhe a aula, sem disciplinas marcáveis, via atalho do painel', async () => {
    const s = servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turma7A()]),
      'GET /turmas/t7/conteudos': { corpo: [] },
      'GET /turmas/t7/chamada/2026-03-16': {
        corpo: diaDaChamada({
          aulas: [
            aula({ ordem: 1, disciplina: MATEMATICA, lancar: true }),
            aula({ ordem: 2, disciplina: MATEMATICA, lancar: true }),
          ],
        }),
      },
      'PUT /turmas/t7/conteudos/2026-03-16': {
        corpo: registro('2026-03-16', 'Equações', { ordem: 2, disciplina: MATEMATICA }),
      },
    });
    const u = userEvent.setup();
    renderizarApp('/conteudo?turma=t7&periodo=1&editar=2026-03-16&aula=2');

    const aulaSel = await screen.findByLabelText('Aula');
    expect(aulaSel).toHaveValue('2');
    expect(
      screen.queryByRole('group', { name: /Disciplinas trabalhadas/ }),
    ).not.toBeInTheDocument();
    await u.type(screen.getByLabelText('Título'), 'Equações');
    await u.type(screen.getByLabelText('Conteúdo trabalhado'), 'Equações');
    await u.click(screen.getByRole('button', { name: 'Salvar conteúdo' }));
    expect(
      await screen.findByText('Conteúdo "Equações" salvo.'),
    ).toBeInTheDocument();
    const put = s.de('PUT', '/turmas/t7/conteudos/2026-03-16')[0];
    expect(put?.busca.get('aula')).toBe('2');
    expect(put?.corpo).toMatchObject({ titulo: 'Equações', texto: 'Equações', objetivoIds: [] });
  });

  it('sem lançar a aula: mostra o conteúdo só para consulta', async () => {
    servidorFalso({
      'GET /eu': eu(USUARIOS.especialista, [turmaResumo(false)]),
      'GET /turmas/t1/conteudos': { corpo: [] },
      'GET /turmas/t1/chamada/2026-03-13': {
        corpo: diaDaChamada({
          data: '2026-03-13',
          aulas: [
            aula({
              lancar: false,
              conteudo: {
                titulo: 'Frações',
                texto: 'Detalhes sobre frações',
                disciplinas: [],
                registradoPor: HELENA,
                atualizadoEm: null,
                objetivoIds: [],
                aplicado: false,
              },
            }),
          ],
        }),
      },
    });
    renderizarApp('/conteudo?turma=t1&periodo=1&editar=2026-03-13');
    expect(
      await screen.findByText(/Somente consulta: quem registra esta aula é/),
    ).toBeInTheDocument();
    const editor = screen.getByRole('region', { name: 'Conteúdo do dia' });
    expect(within(editor).getByRole('heading', { level: 3, name: 'Frações' })).toBeInTheDocument();
    expect(within(editor).getByText('Detalhes sobre frações')).toBeInTheDocument();
    expect(screen.queryByLabelText('Conteúdo trabalhado')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Novo conteúdo' })).not.toBeInTheDocument();
  });
});
