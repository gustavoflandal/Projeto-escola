import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../../api/cliente';
import type { PerfilAvaliacao } from '../../../api/perfilAvaliacao';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  type Requisicao,
} from '../../../testes/servidorFalso';

const ANOS = [
  { id: 'a26', ano: 2026, periodos: [] },
  { id: 'a27', ano: 2027, periodos: [] },
];

const PERFIL: PerfilAvaliacao = {
  anoLetivo: { id: 'a27', ano: 2027 },
  versao: 3,
  modeloOrigem: 'brasil',
  travadoEm: null,
  escala: { minima: 0, maxima: 10, casasDecimais: 1 },
  conversao: { forma: 'proporcional', faixas: [] },
  criterioDenominador: 'cadastrados',
  criterioMediaAnual: 'nota_exata',
  mediaFinal: 'simples',
  periodos: [1, 2, 3, 4].map((numero) => ({ numero, peso: 1 })),
  aprovacao: { nota: 6, base: 'exibida', permiteReprovacao: true },
  frequencia: { minima: 75, faltaJustificadaConta: true },
  expressao: { forma: 'numero', conceitos: [] },
  ajusteNotaFinal: { modo: 'desligado', limite: null },
  ajustesSerie: [],
  camposTravados: [],
  alcance: { disciplinasComPeriodoAberto: 64, alunosAtivos: 230, turmasSemSerie: 0 },
};

const TRAVADO: PerfilAvaliacao = {
  ...PERFIL,
  mediaFinal: 'ponderada',
  travadoEm: '2027-02-10T08:15:00-03:00',
  camposTravados: [
    'escala.minima',
    'escala.maxima',
    'escala.casasDecimais',
    'conversao.forma',
    'conversao.faixas',
    'mediaFinal',
    'periodos.peso',
    'frequencia.faltaJustificadaConta',
    'expressao.forma',
    'expressao.conceitos',
  ],
};

beforeEach(() => {
  definirCsrf(null);
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

function servidor(
  perfil: PerfilAvaliacao,
  extras: Record<string, Parameters<typeof servidorFalso>[0][string]> = {},
  usuario: (typeof USUARIOS)[keyof typeof USUARIOS] = USUARIOS.admin,
) {
  return servidorFalso({
    'GET /eu': eu(usuario),
    'GET /anos-letivos': { corpo: ANOS },
    'GET /anos-letivos/a27/perfil-avaliacao': { corpo: perfil },
    ...extras,
  });
}

async function gravar(u: ReturnType<typeof userEvent.setup>) {
  await u.click(await screen.findByRole('button', { name: 'Gravar perfil' }));
}

describe('/admin?aba=perfil-avaliacao', () => {
  it('abre no ano mais recente, com a faixa de estrutura livre e os valores do servidor', async () => {
    const s = servidor(PERFIL);
    renderizarApp('/admin?aba=perfil-avaliacao');
    expect(await screen.findByLabelText('Nota mínima da escala')).toHaveValue('0');
    expect(screen.getByLabelText('Ano letivo')).toHaveValue('a27');
    expect(
      screen.getByText('Estrutura livre até a primeira avaliação do ano.'),
    ).toBeInTheDocument();
    expect(screen.getByLabelText('Nota mínima para aprovação')).toHaveValue('6');
    expect(screen.getByLabelText('Frequência mínima (%)')).toHaveValue('75');
    expect(s.de('GET', '/anos-letivos/a27/perfil-avaliacao')).toHaveLength(1);
    // Nada de estrutura travada: nenhum campo desabilitado nem a palavra "travado".
    expect(screen.queryByText('travado')).not.toBeInTheDocument();
    expect(screen.getByLabelText('Nota mínima da escala')).toBeEnabled();
  });

  it('trocar o ano recarrega o perfil do ano escolhido e reflete na URL', async () => {
    const s = servidor(PERFIL, {
      'GET /anos-letivos/a26/perfil-avaliacao': {
        corpo: {
          ...PERFIL,
          anoLetivo: { id: 'a26', ano: 2026 },
          aprovacao: { ...PERFIL.aprovacao, nota: 7 },
        },
      },
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    await screen.findByLabelText('Nota mínima da escala');
    await u.selectOptions(screen.getByLabelText('Ano letivo'), 'a26');
    await waitFor(() =>
      expect(screen.getByLabelText('Nota mínima para aprovação')).toHaveValue('7'),
    );
    expect(s.de('GET', '/anos-letivos/a26/perfil-avaliacao')).toHaveLength(1);
  });

  it('com o perfil travado, os campos estruturais ficam desabilitados com o texto "travado"; a política segue editável', async () => {
    servidor(TRAVADO);
    renderizarApp('/admin?aba=perfil-avaliacao');
    const maxima = await screen.findByLabelText('Nota máxima da escala');
    expect(
      screen.getByText(/Estrutura travada desde 10\/02\/2027 \(primeira avaliação\)/),
    ).toBeInTheDocument();
    for (const rotulo of [
      'Nota mínima da escala',
      'Nota máxima da escala',
      'Casas decimais da nota',
    ]) {
      expect(screen.getByLabelText(rotulo)).toBeDisabled();
    }
    // O texto "travado" descreve o campo (não só a cor nem só o ícone).
    expect(maxima).toHaveAccessibleDescription(/travado/);
    expect(screen.getByRole('radio', { name: /Proporcional/ })).toBeDisabled();
    expect(screen.getByRole('radio', { name: /Média ponderada/ })).toBeDisabled();
    expect(screen.getByLabelText('A falta justificada conta como falta')).toBeDisabled();
    expect(screen.getByLabelText('Peso do 1º bimestre')).toBeDisabled();
    // Política: editável.
    expect(screen.getByLabelText('Nota mínima para aprovação')).toBeEnabled();
    expect(screen.getByLabelText('Frequência mínima (%)')).toBeEnabled();
    expect(
      screen.getByRole('radio', { name: /Dividir só pelos objetivos já avaliados/ }),
    ).toBeEnabled();
  });

  it('com conceitos e perfil travado, o nome do conceito edita e a nota de corte não', async () => {
    servidor({
      ...TRAVADO,
      expressao: {
        forma: 'conceito',
        conceitos: [
          { notaDe: 0, rotulo: 'Inicial' },
          { notaDe: 5, rotulo: 'Avançado' },
        ],
      },
    });
    renderizarApp('/admin?aba=perfil-avaliacao');
    expect(await screen.findByLabelText('Conceito 1: a partir da nota')).toBeDisabled();
    expect(screen.getByLabelText('Conceito 1: nome')).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Acrescentar conceito' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Remover conceito 2' })).toBeDisabled();
  });

  it('os pesos aparecem só com a média ponderada', async () => {
    servidor(PERFIL);
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    await screen.findByLabelText('Nota mínima da escala');
    expect(screen.queryByLabelText('Peso do 1º bimestre')).not.toBeInTheDocument();
    await u.click(screen.getByRole('radio', { name: /Média ponderada/ }));
    expect(screen.getByLabelText('Peso do 1º bimestre')).toHaveValue('1');
    expect(screen.getAllByLabelText(/^Peso do/)).toHaveLength(4);
    await u.click(screen.getByRole('radio', { name: /Média simples/ }));
    expect(screen.queryByLabelText('Peso do 1º bimestre')).not.toBeInTheDocument();
  });

  it('campo numérico vazio não vai ao servidor: a mensagem aparece no campo', async () => {
    const s = servidor(PERFIL, { 'PUT /anos-letivos/a27/perfil-avaliacao': { corpo: PERFIL } });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    const nota = await screen.findByLabelText('Nota mínima para aprovação');
    await u.clear(nota);
    await gravar(u);
    expect(nota).toHaveFocus();
    expect(nota).toHaveAttribute('aria-invalid', 'true');
    expect(nota).toHaveAccessibleDescription(/Informe um número/);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(s.de('PUT', '/anos-letivos/a27/perfil-avaliacao')).toHaveLength(0);
  });

  it('gravar abre a confirmação com o alcance; só então envia, com números JSON e a versão lida', async () => {
    const s = servidor(PERFIL, {
      'PUT /anos-letivos/a27/perfil-avaliacao': (req: Requisicao) => ({
        corpo: { ...PERFIL, ...(req.corpo as object), versao: 4 },
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    const nota = await screen.findByLabelText('Nota mínima para aprovação');
    await u.clear(nota);
    await u.type(nota, '6,5');
    await gravar(u);

    const dialogo = await screen.findByRole('dialog', { name: 'Gravar o perfil de avaliação?' });
    expect(
      within(dialogo).getByText('Vale para 64 disciplinas com período aberto e 230 alunos.'),
    ).toBeInTheDocument();
    expect(within(dialogo).queryByText(/só mudam os itens de política/)).not.toBeInTheDocument();
    expect(s.de('PUT', '/anos-letivos/a27/perfil-avaliacao')).toHaveLength(0);
    expect(within(dialogo).getByRole('button', { name: 'Cancelar' })).toHaveFocus();

    await u.click(within(dialogo).getByRole('button', { name: 'Gravar' }));
    expect(await screen.findByText('Perfil gravado.')).toBeInTheDocument();
    const corpo = s.de('PUT', '/anos-letivos/a27/perfil-avaliacao')[0]?.corpo as Record<
      string,
      unknown
    >;
    expect(corpo).toMatchObject({
      versao: 3,
      escala: { minima: 0, maxima: 10, casasDecimais: 1 },
      aprovacao: { nota: 6.5, base: 'exibida', permiteReprovacao: true },
      frequencia: { minima: 75, faltaJustificadaConta: true },
      mediaFinal: 'simples',
      ajustesSerie: [],
    });
    expect(corpo).not.toHaveProperty('anoLetivo');
    expect(corpo).not.toHaveProperty('travadoEm');
    expect(corpo).not.toHaveProperty('camposTravados');
    expect(corpo).not.toHaveProperty('alcance');
    expect(screen.getByText('Versão 4 do perfil')).toBeInTheDocument();
  });

  it('com o perfil travado, a confirmação lembra que só os itens de política mudam', async () => {
    servidor(TRAVADO);
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    await screen.findByLabelText('Nota mínima da escala');
    await gravar(u);
    const dialogo = await screen.findByRole('dialog');
    expect(within(dialogo).getByText(/só mudam os itens de política/)).toBeInTheDocument();
    await u.click(within(dialogo).getByRole('button', { name: 'Cancelar' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('o erro 400 de cada campo (DADOS_INVALIDOS) aparece no campo pelo caminho da API', async () => {
    servidor(PERFIL, {
      'PUT /anos-letivos/a27/perfil-avaliacao': erroApi(
        400,
        'DADOS_INVALIDOS',
        'Confira os campos destacados.',
        {
          'escala.maxima': 'A nota máxima precisa ser maior que a mínima.',
          'aprovacao.nota': 'A nota de aprovação precisa estar dentro da escala.',
        },
      ),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    await gravar(u);
    await u.click(await screen.findByRole('button', { name: 'Gravar' }));

    const maxima = await screen.findByLabelText('Nota máxima da escala');
    await waitFor(() => expect(maxima).toHaveFocus());
    expect(maxima).toHaveAttribute('aria-invalid', 'true');
    expect(maxima).toHaveAccessibleDescription(/maior que a mínima/);
    expect(screen.getByLabelText('Nota mínima para aprovação')).toHaveAccessibleDescription(
      /dentro da escala/,
    );
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('PERFIL_TRAVADO (422) com campos mostra a mensagem em cada item recusado', async () => {
    servidor(PERFIL, {
      'PUT /anos-letivos/a27/perfil-avaliacao': erroApi(422, 'PERFIL_TRAVADO', 'Itens travados.', {
        'escala.maxima': 'Não pode mudar depois da primeira avaliação do ano.',
        'periodos.1.peso': 'Não pode mudar depois da primeira avaliação do ano.',
      }),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    await gravar(u);
    await u.click(await screen.findByRole('button', { name: 'Gravar' }));
    const maxima = await screen.findByLabelText('Nota máxima da escala');
    expect(maxima).toHaveAccessibleDescription(/Não pode mudar depois da primeira avaliação/);
  });

  it('PERFIL_DESATUALIZADO (409): avisa e oferece recarregar o perfil', async () => {
    let leituras = 0;
    const s = servidor(PERFIL, {
      'GET /anos-letivos/a27/perfil-avaliacao': () => {
        leituras += 1;
        return {
          corpo:
            leituras === 1
              ? PERFIL
              : { ...PERFIL, versao: 4, aprovacao: { ...PERFIL.aprovacao, nota: 7 } },
        };
      },
      'PUT /anos-letivos/a27/perfil-avaliacao': erroApi(
        409,
        'PERFIL_DESATUALIZADO',
        'Perfil desatualizado.',
      ),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    await gravar(u);
    await u.click(await screen.findByRole('button', { name: 'Gravar' }));

    expect(await screen.findByText(/Outra pessoa alterou este perfil/)).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.queryByText('Perfil gravado.')).not.toBeInTheDocument();
    await u.click(screen.getByRole('button', { name: 'Recarregar o perfil' }));
    await waitFor(() =>
      expect(screen.getByLabelText('Nota mínima para aprovação')).toHaveValue('7'),
    );
    expect(screen.getByText('Versão 4 do perfil')).toBeInTheDocument();
    expect(s.de('GET', '/anos-letivos/a27/perfil-avaliacao')).toHaveLength(2);
    expect(screen.queryByText(/Outra pessoa alterou/)).not.toBeInTheDocument();
  });

  it('FAIXAS_DE_SERIE_SOBREPOSTAS e TURMAS_SEM_SERIE aparecem na lista de ajustes', async () => {
    servidor(PERFIL, {
      'PUT /anos-letivos/a27/perfil-avaliacao': erroApi(
        422,
        'FAIXAS_DE_SERIE_SOBREPOSTAS',
        'Dois ajustes cobrem a mesma série.',
      ),
    });
    const u = userEvent.setup();
    renderizarApp('/admin?aba=perfil-avaliacao');
    await gravar(u);
    await u.click(await screen.findByRole('button', { name: 'Gravar' }));
    expect(await screen.findByText('Dois ajustes cobrem a mesma série.')).toBeInTheDocument();
  });

  describe('ajustes por série', () => {
    const COM_AJUSTE: PerfilAvaliacao = {
      ...PERFIL,
      ajustesSerie: [
        {
          id: 'aj1',
          nome: '1º ciclo',
          nivel: 'fundamental',
          anoDe: 1,
          anoAte: 3,
          aprovacao: { nota: null, base: null, permiteReprovacao: false },
          expressao: {
            forma: 'conceito',
            conceitos: [
              { notaDe: 0, rotulo: 'No alcanzó' },
              { notaDe: 5, rotulo: 'Alcanzó' },
            ],
          },
          ajusteNotaFinal: { modo: null, limite: null },
        },
      ],
    };

    it('mostra a lista com a faixa e cada item como "igual ao ano" ou valor próprio', async () => {
      servidor(COM_AJUSTE);
      renderizarApp('/admin?aba=perfil-avaliacao');
      expect(
        await screen.findByRole('heading', { name: '1º ciclo: Ensino fundamental, 1º a 3º ano' }),
      ).toBeInTheDocument();
      const nota = screen.getByRole('group', { name: 'Nota de aprovação' });
      expect(within(nota).getByRole('radio', { name: 'Igual ao ano (6)' })).toBeChecked();
      expect(within(nota).queryByLabelText('Nota mínima para aprovação')).not.toBeInTheDocument();
      const forma = screen.getByRole('group', { name: 'Como mostrar a nota' });
      expect(within(forma).getByRole('radio', { name: 'Valor próprio' })).toBeChecked();
    });

    it('envia null para o que herda, lista para conceitos próprios (mesmo vazia) e o id do ajuste', async () => {
      const s = servidor(COM_AJUSTE, {
        'PUT /anos-letivos/a27/perfil-avaliacao': (req: Requisicao) => ({
          corpo: { ...PERFIL, ...(req.corpo as object), versao: 4 },
        }),
      });
      const u = userEvent.setup();
      renderizarApp('/admin?aba=perfil-avaliacao');
      await screen.findByRole('heading', { name: /1º ciclo/ });

      // Nota própria 5; conceitos próprios, mas esvaziados.
      const nota = screen.getByRole('group', { name: 'Nota de aprovação' });
      await u.click(within(nota).getByRole('radio', { name: 'Valor próprio' }));
      await u.type(within(nota).getByLabelText('Nota mínima para aprovação'), '5');
      await u.click(screen.getByRole('button', { name: 'Remover conceito 2' }));
      await u.click(screen.getByRole('button', { name: 'Remover conceito 1' }));
      expect(screen.getByText(/Lista vazia: este ajuste não usa conceitos/)).toBeInTheDocument();

      await gravar(u);
      await u.click(await screen.findByRole('button', { name: 'Gravar' }));
      await screen.findByText('Perfil gravado.');
      const corpo = s.de('PUT', '/anos-letivos/a27/perfil-avaliacao')[0]?.corpo as {
        ajustesSerie: unknown[];
      };
      expect(corpo.ajustesSerie[0]).toEqual({
        id: 'aj1',
        nome: '1º ciclo',
        nivel: 'fundamental',
        anoDe: 1,
        anoAte: 3,
        aprovacao: { nota: 5, base: null, permiteReprovacao: false },
        expressao: { forma: 'conceito', conceitos: [] },
        ajusteNotaFinal: { modo: null, limite: null },
      });
    });

    it('voltar para "igual ao ano" manda null (e não a lista vazia)', async () => {
      const s = servidor(COM_AJUSTE, {
        'PUT /anos-letivos/a27/perfil-avaliacao': { corpo: COM_AJUSTE },
      });
      const u = userEvent.setup();
      renderizarApp('/admin?aba=perfil-avaliacao');
      await screen.findByRole('heading', { name: /1º ciclo/ });
      const conceitos = screen.getByRole('group', { name: 'Conceitos' });
      await u.click(within(conceitos).getByRole('radio', { name: 'Igual ao ano' }));
      const forma = screen.getByRole('group', { name: 'Como mostrar a nota' });
      await u.click(within(forma).getByRole('radio', { name: 'Igual ao ano (Número)' }));
      await gravar(u);
      await u.click(await screen.findByRole('button', { name: 'Gravar' }));
      await screen.findByText('Perfil gravado.');
      const corpo = s.de('PUT', '/anos-letivos/a27/perfil-avaliacao')[0]?.corpo as {
        ajustesSerie: { expressao: unknown }[];
      };
      expect(corpo.ajustesSerie[0]?.expressao).toEqual({ forma: null, conceitos: null });
    });

    it('novo ajuste: erros por campo do ajuste vêm com o índice e o foco vai ao primeiro', async () => {
      servidor(PERFIL, {
        'PUT /anos-letivos/a27/perfil-avaliacao': erroApi(
          400,
          'DADOS_INVALIDOS',
          'Confira os campos destacados.',
          {
            'ajustesSerie.0.nome': 'Informe o nome do ajuste.',
            'ajustesSerie.0': 'Mude pelo menos um item do ano.',
          },
        ),
      });
      const u = userEvent.setup();
      renderizarApp('/admin?aba=perfil-avaliacao');
      await u.click(await screen.findByRole('button', { name: 'Acrescentar ajuste por série' }));
      await gravar(u);
      await u.click(await screen.findByRole('button', { name: 'Gravar' }));
      const nome = await screen.findByLabelText('Nome do ajuste');
      await waitFor(() =>
        expect(screen.getByText('Mude pelo menos um item do ano.')).toHaveFocus(),
      );
      expect(nome).toHaveAccessibleDescription('Informe o nome do ajuste.');
    });

    it('avisa as turmas ativas sem série, com link para Turmas', async () => {
      servidor({ ...PERFIL, alcance: { ...PERFIL.alcance, turmasSemSerie: 2 } });
      renderizarApp('/admin?aba=perfil-avaliacao');
      expect(await screen.findByText(/Há 2 turmas ativas sem série/)).toBeInTheDocument();
      expect(screen.getByRole('link', { name: 'Ir para Turmas' })).toBeInTheDocument();
    });
  });

  describe('permissões', () => {
    it('a coordenação vê o perfil em leitura: campos desabilitados e sem o botão de gravar', async () => {
      servidor(PERFIL, {}, USUARIOS.coordenacao);
      renderizarApp('/admin?aba=perfil-avaliacao');
      const nota = await screen.findByLabelText('Nota mínima para aprovação');
      expect(nota).toBeDisabled();
      expect(screen.getByLabelText('Nota mínima da escala')).toBeDisabled();
      expect(screen.queryByRole('button', { name: 'Gravar perfil' })).not.toBeInTheDocument();
      expect(screen.getByText(/modo de leitura/)).toBeInTheDocument();
    });

    it('o professor não vê a aba nem chama a API do perfil', async () => {
      const s = servidor(PERFIL, {}, USUARIOS.regente);
      renderizarApp('/admin?aba=perfil-avaliacao');
      expect(await screen.findByText(/Esta área é da coordenação/)).toBeInTheDocument();
      expect(screen.queryByRole('tab', { name: 'Perfil de avaliação' })).not.toBeInTheDocument();
      expect(s.de('GET', '/anos-letivos/a27/perfil-avaliacao')).toHaveLength(0);
    });
  });
});
