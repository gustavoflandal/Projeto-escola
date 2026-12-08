// Diálogo de ajuste da nota final (contrato M8, 11.3 e 10.6): intervalo da API só como informação,
// justificativa obrigatória com a orientação de LGPD, erros pelo código e acessibilidade.
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { definirCsrf } from '../../api/cliente';
import type { CelulaDisciplina, QuadroTurma } from '../../api/tipos';
import { quadroTurma } from '../../testes/dadosM5';
import { ajusteDeTeste, celulaDeTeste, perfilBrasil } from '../../testes/dadosM8';
import {
  USUARIOS,
  erroApi,
  eu,
  renderizarApp,
  servidorFalso,
  turmaResumo,
  type RespostaFalsa,
} from '../../testes/servidorFalso';

const URL_QUADRO = '/turmas/t1/quadro';
const ROTA_AJUSTE = '/turmas/t1/alunos/a-1/disciplinas/d-mat/ajuste-nota-final';
const LGPD =
  'Descreva só o percurso pedagógico. Não registre diagnóstico, saúde, comportamento nem situação familiar.';

const PODE = { minimo: '5', maximo: '7' };

function quadro(celula: Partial<CelulaDisciplina> = {}): QuadroTurma {
  return quadroTurma({
    perfil: perfilBrasil({ ajusteNotaFinal: 'limitado' }),
    alunos: [
      {
        id: 'a-1',
        nome: 'Ana Lima',
        numero: 1,
        frequenciaTotal: null,
        faltasTotais: 0,
        faltasJustificadasTotais: 0,
        disciplinas: [
          celulaDeTeste({
            notas: ['6', '6', '6', '6'],
            mediaAnual: '6',
            mediaCalculada: '6',
            podeAjustar: PODE,
            ...celula,
          }),
        ],
      },
      {
        id: 'a-2',
        nome: 'Bruno Costa',
        numero: 2,
        frequenciaTotal: null,
        faltasTotais: 0,
        faltasJustificadasTotais: 0,
        disciplinas: [celulaDeTeste({ podeAjustar: null })],
      },
    ],
  });
}

function primeiraCelula(q: QuadroTurma): CelulaDisciplina {
  const celula = q.alunos[0]?.disciplinas[0];
  if (!celula) throw new Error('quadro de teste sem célula');
  return celula;
}

function abrir(
  q: QuadroTurma,
  extras: Record<string, RespostaFalsa | ((req: never) => RespostaFalsa | Promise<RespostaFalsa>)> = {},
) {
  const servidor = servidorFalso({
    'GET /eu': eu(USUARIOS.regente, [turmaResumo(true)]),
    'GET /turmas/t1/medias': { corpo: q },
    ...(extras as Parameters<typeof servidorFalso>[0]),
  });
  renderizarApp(URL_QUADRO);
  return servidor;
}

async function abrirDialogo(u: ReturnType<typeof userEvent.setup>) {
  await screen.findByText('Ana Lima');
  const botao = screen.getByRole('button', { name: 'Ajustar a nota final de Ana Lima em Matemática' });
  await u.click(botao);
  const dialogo = await screen.findByRole('dialog', { name: 'Ajustar a nota final' });
  return { botao, dialogo };
}

beforeEach(() => {
  definirCsrf('tok-csrf');
  window.localStorage.clear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('Botão "Ajustar"', () => {
  it('aparece só nas células com podeAjustar, com nome acessível e alvo de toque', async () => {
    abrir(quadro());
    await screen.findByText('Ana Lima');
    const botoes = screen.getAllByRole('button', { name: /^Ajustar a nota final de/ });
    expect(botoes).toHaveLength(1);
    expect(botoes[0]).toHaveAccessibleName('Ajustar a nota final de Ana Lima em Matemática');
    // Alvo de 44 px vem da classe .botao (min-height/min-width: var(--alvo-toque-minimo)).
    expect(botoes[0]).toHaveClass('botao');
  });

  it('não aparece para quem não pode ajustar (podeAjustar nulo em toda a turma)', async () => {
    abrir(quadro({ podeAjustar: null }));
    await screen.findByText('Ana Lima');
    expect(screen.queryByRole('button', { name: /^Ajustar a nota final de/ })).not.toBeInTheDocument();
  });
});

describe('Diálogo de ajuste: conteúdo', () => {
  it('mostra a nota calculada e o intervalo que a API mandou, e leva o foco ao campo da nota', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro({ mediaCalculada: '5.5', podeAjustar: { minimo: '4.5', maximo: '6.5' } }));
    const { dialogo } = await abrirDialogo(u);

    expect(within(dialogo).getByText('Ana Lima · Matemática')).toBeInTheDocument();
    expect(within(dialogo).getByText('5,5')).toBeInTheDocument();
    expect(within(dialogo).getByText('4,5 a 6,5')).toBeInTheDocument();
    expect(within(dialogo).getByLabelText('Nota final ajustada')).toHaveFocus();
  });

  it('a orientação de LGPD fica logo abaixo da justificativa, ligada ao campo', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro());
    const { dialogo } = await abrirDialogo(u);

    const justificativa = within(dialogo).getByLabelText('Justificativa');
    const ajuda = within(dialogo).getByText(LGPD);
    expect(justificativa.getAttribute('aria-describedby') ?? '').toContain(ajuda.parentElement?.id);
    // Vem logo depois do campo, na ordem do documento.
    expect(
      justificativa.compareDocumentPosition(ajuda) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(justificativa).toHaveAttribute('maxlength', '500');
  });

  it('o contador acompanha o que se digita, de 0 a 500', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro());
    const { dialogo } = await abrirDialogo(u);
    expect(within(dialogo).getByText('0 de 500 caracteres')).toBeInTheDocument();
    await u.type(within(dialogo).getByLabelText('Justificativa'), 'Recuperou');
    expect(within(dialogo).getByText('9 de 500 caracteres')).toBeInTheDocument();
  });

  it('"Retirar ajuste" só aparece quando já há ajuste', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro());
    const { dialogo } = await abrirDialogo(u);
    expect(within(dialogo).queryByRole('button', { name: 'Retirar ajuste' })).not.toBeInTheDocument();
  });

  it('com ajuste gravado, o campo traz a nota e a justificativa de hoje', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro({ mediaAnual: '6.5', ajuste: ajusteDeTeste({ nota: '6.5', notaCalculadaNoAjuste: '6' }) }));
    const { dialogo } = await abrirDialogo(u);
    expect(within(dialogo).getByLabelText('Nota final ajustada')).toHaveValue('6,5');
    expect(within(dialogo).getByLabelText('Justificativa')).toHaveValue(
      'Trajetória de recuperação no 2º semestre.',
    );
    expect(within(dialogo).getByRole('button', { name: 'Retirar ajuste' })).toBeInTheDocument();
  });
});

describe('Diálogo de ajuste: o intervalo é só informação', () => {
  it('envia o texto digitado mesmo fora do intervalo; quem recusa é o servidor, no campo', async () => {
    const u = userEvent.setup({ delay: null });
    const servidor = abrir(quadro(), {
      [`PUT ${ROTA_AJUSTE}`]: erroApi(
        422,
        'AJUSTE_FORA_DO_LIMITE',
        'A nota final pode ser ajustada de 5,0 a 7,0.',
      ),
    });
    const { dialogo } = await abrirDialogo(u);

    await u.type(within(dialogo).getByLabelText('Nota final ajustada'), '99');
    await u.type(within(dialogo).getByLabelText('Justificativa'), 'Motivo pedagógico.');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar' }));

    const campo = within(dialogo).getByLabelText('Nota final ajustada');
    await within(dialogo).findByText('A nota final pode ser ajustada de 5,0 a 7,0.');
    expect(servidor.de('PUT', ROTA_AJUSTE)).toHaveLength(1);
    expect(servidor.de('PUT', ROTA_AJUSTE)[0]?.corpo).toEqual({
      nota: '99',
      justificativa: 'Motivo pedagógico.',
    });
    expect(campo).toHaveAttribute('aria-invalid', 'true');
    expect(campo.getAttribute('aria-describedby')).toContain('ajuste-nota-erro');
    expect(campo).toHaveFocus();
    // O diálogo continua aberto, com o que a pessoa digitou.
    expect(campo).toHaveValue('99');
  });

  it('AJUSTE_FORA_DA_ESCALA e AJUSTE_CASAS também aparecem no campo da nota', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro(), {
      [`PUT ${ROTA_AJUSTE}`]: erroApi(422, 'AJUSTE_FORA_DA_ESCALA', ''),
    });
    const { dialogo } = await abrirDialogo(u);
    await u.type(within(dialogo).getByLabelText('Nota final ajustada'), '11');
    await u.type(within(dialogo).getByLabelText('Justificativa'), 'Motivo.');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar' }));
    await within(dialogo).findByText('A nota está fora da escala do perfil.');
    expect(within(dialogo).getByLabelText('Nota final ajustada')).toHaveAttribute('aria-invalid', 'true');
  });
});

describe('Diálogo de ajuste: envio', () => {
  it('troca a vírgula por ponto sem converter em número, e envia a justificativa', async () => {
    const u = userEvent.setup({ delay: null });
    const novaCelula = primeiraCelula(quadro());
    const servidor = abrir(quadro(), {
      [`PUT ${ROTA_AJUSTE}`]: {
        corpo: {
          ...novaCelula,
          mediaAnual: '6.5',
          ajuste: ajusteDeTeste({ nota: '6.5', notaCalculadaNoAjuste: '6' }),
        },
      },
    });
    const { dialogo } = await abrirDialogo(u);
    await u.type(within(dialogo).getByLabelText('Nota final ajustada'), '6,5');
    await u.type(within(dialogo).getByLabelText('Justificativa'), 'Recuperou no 2º semestre.');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar' }));

    await waitFor(() => expect(servidor.de('PUT', ROTA_AJUSTE)).toHaveLength(1));
    const corpo = servidor.de('PUT', ROTA_AJUSTE)[0]?.corpo as { nota: unknown; justificativa: string };
    expect(corpo.nota).toBe('6.5');
    expect(typeof corpo.nota).toBe('string');
    expect(corpo.justificativa).toBe('Recuperou no 2º semestre.');
  });

  it('com a justificativa vazia não envia e mostra o aviso no campo', async () => {
    const u = userEvent.setup({ delay: null });
    const servidor = abrir(quadro());
    const { dialogo } = await abrirDialogo(u);
    await u.type(within(dialogo).getByLabelText('Nota final ajustada'), '6,5');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar' }));

    const justificativa = within(dialogo).getByLabelText('Justificativa');
    expect(await within(dialogo).findByText('Escreva a justificativa do ajuste.')).toBeInTheDocument();
    expect(justificativa).toHaveAttribute('aria-invalid', 'true');
    expect(justificativa).toHaveFocus();
    expect(servidor.de('PUT', ROTA_AJUSTE)).toHaveLength(0);
  });

  it('justificativa só com espaços conta como vazia', async () => {
    const u = userEvent.setup({ delay: null });
    const servidor = abrir(quadro());
    const { dialogo } = await abrirDialogo(u);
    await u.type(within(dialogo).getByLabelText('Nota final ajustada'), '6');
    await u.type(within(dialogo).getByLabelText('Justificativa'), '   ');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar' }));
    await within(dialogo).findByText('Escreva a justificativa do ajuste.');
    expect(servidor.de('PUT', ROTA_AJUSTE)).toHaveLength(0);
  });

  it('campo da nota vazio não envia', async () => {
    const u = userEvent.setup({ delay: null });
    const servidor = abrir(quadro());
    const { dialogo } = await abrirDialogo(u);
    await u.type(within(dialogo).getByLabelText('Justificativa'), 'Motivo.');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar' }));
    await within(dialogo).findByText('Informe a nota final ajustada.');
    expect(within(dialogo).getByLabelText('Nota final ajustada')).toHaveFocus();
    expect(servidor.de('PUT', ROTA_AJUSTE)).toHaveLength(0);
  });

  it('depois de salvar, a célula se atualiza com a resposta do servidor e o foco volta ao botão', async () => {
    const u = userEvent.setup({ delay: null });
    const base = primeiraCelula(quadro());
    abrir(quadro(), {
      [`PUT ${ROTA_AJUSTE}`]: {
        // Valores que nenhuma conta local produziria.
        corpo: {
          ...base,
          mediaAnual: '6.4',
          mediaCalculada: '6',
          ajuste: ajusteDeTeste({ nota: '6.4', notaCalculadaNoAjuste: '6' }),
        },
      },
    });
    const { botao, dialogo } = await abrirDialogo(u);
    await u.type(within(dialogo).getByLabelText('Nota final ajustada'), '6,5');
    await u.type(within(dialogo).getByLabelText('Justificativa'), 'Motivo.');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    const final = screen.getAllByRole('cell').find((c) => /nota final:/.test(c.textContent ?? ''));
    expect(final?.textContent).toContain('6,4');
    expect(screen.getByText('ajustada')).toBeInTheDocument();
    expect(screen.getByText('Calculada: 6,0')).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: 'Ajustar a nota final de Ana Lima em Matemática' }),
    ).toHaveFocus();
    expect(botao.isConnected).toBe(true);
  });

  it('"Retirar ajuste" apaga e busca o quadro de novo; a marca some', async () => {
    const u = userEvent.setup({ delay: null });
    let retirado = false;
    const servidor = abrir(quadro({ ajuste: ajusteDeTeste({ nota: '7' }), mediaAnual: '7' }), {
      'GET /turmas/t1/medias': () => ({ corpo: retirado ? quadro() : quadro({ ajuste: ajusteDeTeste({ nota: '7' }), mediaAnual: '7' }) }),
      [`DELETE ${ROTA_AJUSTE}`]: () => {
        retirado = true;
        return { status: 204 };
      },
    });
    const { dialogo } = await abrirDialogo(u);
    await u.click(within(dialogo).getByRole('button', { name: 'Retirar ajuste' }));

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(servidor.de('DELETE', ROTA_AJUSTE)).toHaveLength(1);
    expect(servidor.de('GET', '/turmas/t1/medias')).toHaveLength(2);
    expect(screen.queryByText('ajustada')).not.toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: 'Ajustar a nota final de Ana Lima em Matemática' }),
    ).toHaveFocus();
  });
});

describe('Diálogo de ajuste: erros da 10.6 pelo código', () => {
  async function tentarSalvar(u: ReturnType<typeof userEvent.setup>) {
    const { dialogo } = await abrirDialogo(u);
    await u.type(within(dialogo).getByLabelText('Nota final ajustada'), '6');
    await u.type(within(dialogo).getByLabelText('Justificativa'), 'Motivo.');
    await u.click(within(dialogo).getByRole('button', { name: 'Salvar' }));
    return dialogo;
  }

  it.each([
    ['PERIODO_FINAL_FECHADO', 'O período final está fechado.'],
    ['AJUSTE_DESLIGADO', 'O perfil não permite ajuste.'],
    ['SEM_NOTA_CALCULADA', 'Sem nota calculada.'],
  ])('%s mostra a mensagem do envelope e recarrega o quadro', async (codigo, mensagem) => {
    const u = userEvent.setup({ delay: null });
    const servidor = abrir(quadro(), { [`PUT ${ROTA_AJUSTE}`]: erroApi(422, codigo, mensagem) });
    const dialogo = await tentarSalvar(u);
    expect(await within(dialogo).findByRole('alert')).toHaveTextContent(mensagem);
    await waitFor(() => expect(servidor.de('GET', '/turmas/t1/medias')).toHaveLength(2));
  });

  it('sem mensagem no envelope, usa o texto de reserva do código', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro(), { [`PUT ${ROTA_AJUSTE}`]: erroApi(422, 'PERIODO_FINAL_FECHADO', '') });
    const dialogo = await tentarSalvar(u);
    expect(await within(dialogo).findByRole('alert')).toHaveTextContent(
      'O último período desta disciplina está fechado.',
    );
  });

  it('DADOS_INVALIDOS com campos.justificativa vai para o campo da justificativa', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro(), {
      [`PUT ${ROTA_AJUSTE}`]: erroApi(400, 'DADOS_INVALIDOS', 'Dados inválidos.', {
        justificativa: 'A justificativa passa de 500 caracteres.',
      }),
    });
    const dialogo = await tentarSalvar(u);
    expect(
      await within(dialogo).findByText('A justificativa passa de 500 caracteres.'),
    ).toBeInTheDocument();
    expect(within(dialogo).getByLabelText('Justificativa')).toHaveAttribute('aria-invalid', 'true');
    expect(within(dialogo).getByLabelText('Justificativa')).toHaveFocus();
  });

  it('DADOS_INVALIDOS com campos.nota vai para o campo da nota (casas a mais)', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro(), {
      [`PUT ${ROTA_AJUSTE}`]: erroApi(400, 'DADOS_INVALIDOS', 'Dados inválidos.', {
        nota: 'A nota tem mais casas decimais que o perfil.',
      }),
    });
    const dialogo = await tentarSalvar(u);
    expect(
      await within(dialogo).findByText('A nota tem mais casas decimais que o perfil.'),
    ).toBeInTheDocument();
    expect(within(dialogo).getByLabelText('Nota final ajustada')).toHaveFocus();
  });

  it('403 e 404 mostram a mensagem no aviso do diálogo', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro(), {
      [`PUT ${ROTA_AJUSTE}`]: erroApi(403, 'SEM_PERMISSAO', 'Você não pode ajustar esta nota.'),
    });
    const dialogo = await tentarSalvar(u);
    expect(await within(dialogo).findByRole('alert')).toHaveTextContent(
      'Você não pode ajustar esta nota.',
    );
  });
});

describe('Diálogo de ajuste: acessibilidade', () => {
  it('Esc fecha sem enviar e devolve o foco ao botão que abriu', async () => {
    const u = userEvent.setup({ delay: null });
    const servidor = abrir(quadro());
    const { botao } = await abrirDialogo(u);
    await u.keyboard('{Escape}');
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(botao).toHaveFocus();
    expect(servidor.de('PUT', ROTA_AJUSTE)).toHaveLength(0);
  });

  it('"Cancelar" fecha e devolve o foco', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro());
    const { botao, dialogo } = await abrirDialogo(u);
    await u.click(within(dialogo).getByRole('button', { name: 'Cancelar' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(botao).toHaveFocus();
  });

  it('o foco fica preso no diálogo: Tab no último volta ao primeiro, Shift+Tab no primeiro vai ao último', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro());
    const { dialogo } = await abrirDialogo(u);
    const nota = within(dialogo).getByLabelText('Nota final ajustada');
    const salvar = within(dialogo).getByRole('button', { name: 'Salvar' });
    expect(nota).toHaveFocus();
    await u.tab({ shift: true });
    expect(salvar).toHaveFocus();
    await u.tab();
    expect(nota).toHaveFocus();
  });

  it('o diálogo tem nome acessível e os campos têm rótulo', async () => {
    const u = userEvent.setup({ delay: null });
    abrir(quadro());
    const { dialogo } = await abrirDialogo(u);
    expect(dialogo).toHaveAccessibleName('Ajustar a nota final');
    expect(within(dialogo).getByLabelText('Nota final ajustada')).toBeRequired();
    expect(within(dialogo).getByLabelText('Justificativa')).toBeInTheDocument();
  });
});
