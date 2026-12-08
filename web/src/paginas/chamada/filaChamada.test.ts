import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ErroApi } from '../../api/cliente';
import type { AulaChamada, MarcacaoEnvio } from '../../api/tipos';
import { aula, totaisDe } from '../../testes/dadosChamada';
import { FilaChamada, proximoEstadoChamada, type Marca } from './filaChamada';

const P: Marca = { estado: 'P', justificativa: null };
const F: Marca = { estado: 'F', justificativa: null };

function respostaCom(marcacoes: MarcacaoEnvio[], base: AulaChamada): AulaChamada {
  const todas = [...base.marcacoes.filter((m) => !marcacoes.some((n) => n.alunoId === m.alunoId))];
  for (const m of marcacoes) {
    todas.push({ alunoId: m.alunoId, estado: m.estado, justificativa: m.justificativa ?? null });
  }
  return { ...base, marcacoes: todas, totais: totaisDe(todas) };
}

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('proximoEstadoChamada (ciclo do toque)', () => {
  it('sem marcação vira P; P vira F; F ou FJ vira P (D-101)', () => {
    expect(proximoEstadoChamada(null)).toBe('P');
    expect(proximoEstadoChamada('P')).toBe('F');
    expect(proximoEstadoChamada('F')).toBe('P');
    expect(proximoEstadoChamada('FJ')).toBe('P');
  });
});

describe('FilaChamada', () => {
  it('agrupa as alterações em 400 ms num único envio, só com as alteradas', async () => {
    const base = aula({ marcacoes: [{ alunoId: 'a3', estado: 'P', justificativa: null }] });
    const enviar = vi.fn(async (m: MarcacaoEnvio[]) => respostaCom(m, base));
    const fila = new FilaChamada(base, enviar);

    fila.marcar([{ alunoId: 'a1', marca: F }], 'Alice — Falta');
    fila.marcar([{ alunoId: 'a2', marca: P }], 'Bruno — Presente');
    // Reenviar a mesma marcação não entra na fila.
    fila.marcar([{ alunoId: 'a3', marca: P }], 'Carla — Presente');
    expect(fila.instantaneo().marcas.a1).toEqual(F);
    expect(fila.instantaneo().status).toBe('aguardando');

    await vi.advanceTimersByTimeAsync(399);
    expect(enviar).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(1);
    expect(enviar).toHaveBeenCalledTimes(1);
    expect(enviar).toHaveBeenCalledWith([
      { alunoId: 'a1', estado: 'F' },
      { alunoId: 'a2', estado: 'P' },
    ]);
    await vi.runAllTimersAsync();
    expect(fila.instantaneo().status).toBe('salvo');
    // Totais vêm da resposta do servidor.
    expect(fila.instantaneo().aula.totais).toEqual({
      presentes: 2,
      faltas: 1,
      justificadas: 0,
      semMarcacao: 0,
    });
  });

  it('alterações feitas durante um envio esperam por ele e saem no envio seguinte', async () => {
    const base = aula();
    let liberar: (a: AulaChamada) => void = () => undefined;
    const enviar = vi
      .fn<(m: MarcacaoEnvio[]) => Promise<AulaChamada>>()
      .mockImplementationOnce(() => new Promise((ok) => (liberar = ok)))
      .mockImplementation(async (m) => respostaCom(m, base));
    const fila = new FilaChamada(base, enviar);

    fila.marcar([{ alunoId: 'a1', marca: F }], 'x');
    await vi.advanceTimersByTimeAsync(400);
    fila.marcar([{ alunoId: 'a2', marca: F }], 'y');
    await vi.advanceTimersByTimeAsync(400);
    expect(enviar).toHaveBeenCalledTimes(1);

    liberar(respostaCom([{ alunoId: 'a1', estado: 'F' }], base));
    await vi.runAllTimersAsync();
    expect(enviar).toHaveBeenCalledTimes(2);
    expect(enviar.mock.calls[1]?.[0]).toEqual([{ alunoId: 'a2', estado: 'F' }]);
  });

  it('erro 422 desfaz o lote e mostra a mensagem do servidor', async () => {
    const base = aula({ marcacoes: [{ alunoId: 'a1', estado: 'P', justificativa: null }] });
    const enviar = vi.fn(async () => {
      throw new ErroApi(422, 'DIA_NAO_LETIVO', 'O dia 16/03/2026 não é letivo.');
    });
    const fila = new FilaChamada(base, enviar);

    fila.marcar([{ alunoId: 'a1', marca: F }], 'x');
    await vi.runAllTimersAsync();
    const estado = fila.instantaneo();
    expect(estado.status).toBe('erro');
    expect(estado.erro).toBe('O dia 16/03/2026 não é letivo.');
    expect(estado.marcas.a1).toEqual(P);
    expect(estado.desfazer).toBeNull();
  });

  it('erro 400 por campo cita o aluno da posição do lote', async () => {
    const base = aula();
    const enviar = vi.fn(async () => {
      throw new ErroApi(400, 'DADOS_INVALIDOS', 'Dados inválidos.', {
        'marcacoes.1.justificativa': 'Informe a justificativa.',
      });
    });
    const fila = new FilaChamada(base, enviar, {
      nomeDoAluno: (id) => ({ a1: 'Alice', a2: 'Bruno' })[id] ?? id,
    });
    fila.marcar(
      [
        { alunoId: 'a1', marca: P },
        { alunoId: 'a2', marca: { estado: 'FJ', justificativa: 'x' } },
      ],
      'x',
    );
    await vi.runAllTimersAsync();
    expect(fila.instantaneo().erro).toBe('Dados inválidos. Bruno: Informe a justificativa.');
  });

  it('falha de rede mantém a marcação na tela como não salva até tentar de novo', async () => {
    const base = aula();
    const enviar = vi
      .fn<(m: MarcacaoEnvio[]) => Promise<AulaChamada>>()
      .mockRejectedValueOnce(new ErroApi(0, 'SEM_CONEXAO', 'Sem conexão.'))
      .mockImplementation(async (m) => respostaCom(m, base));
    const fila = new FilaChamada(base, enviar);

    fila.marcar([{ alunoId: 'a1', marca: F }], 'x');
    await vi.runAllTimersAsync();
    expect(fila.instantaneo().status).toBe('nao-salvo');
    expect(fila.instantaneo().marcas.a1).toEqual(F);
    expect(fila.instantaneo().pendentes.has('a1')).toBe(true);
    // Sem nova tentativa automática.
    expect(enviar).toHaveBeenCalledTimes(1);

    fila.enviarAgora();
    await vi.runAllTimersAsync();
    expect(enviar).toHaveBeenCalledTimes(2);
    expect(fila.instantaneo().status).toBe('salvo');
    expect(fila.instantaneo().pendentes.size).toBe(0);
  });

  it('desfazer antes do envio tira a marcação da fila, sem enviar nada', async () => {
    const enviar = vi.fn(async (m: MarcacaoEnvio[]) => respostaCom(m, aula()));
    const fila = new FilaChamada(aula(), enviar);
    fila.marcar([{ alunoId: 'a1', marca: F }], 'Alice — Falta');
    expect(fila.instantaneo().desfazer).toBe('Alice — Falta');
    fila.desfazer();
    await vi.runAllTimersAsync();
    expect(enviar).not.toHaveBeenCalled();
    expect(fila.instantaneo().marcas.a1).toBeUndefined();
    expect(fila.instantaneo().status).toBe('ocioso');
  });

  it('desfazer depois de salvo envia o estado anterior', async () => {
    const base = aula({ marcacoes: [{ alunoId: 'a1', estado: 'P', justificativa: null }] });
    let atual = base;
    const enviar = vi.fn(async (m: MarcacaoEnvio[]) => (atual = respostaCom(m, atual)));
    const fila = new FilaChamada(base, enviar);
    fila.marcar([{ alunoId: 'a1', marca: F }], 'x');
    await vi.runAllTimersAsync();
    fila.desfazer();
    await vi.runAllTimersAsync();
    expect(enviar).toHaveBeenLastCalledWith([{ alunoId: 'a1', estado: 'P' }]);
    expect(fila.instantaneo().marcas.a1).toEqual(P);
  });

  it('marcação já salva não volta a ficar em branco: avisa em vez de desfazer', async () => {
    let atual = aula();
    const enviar = vi.fn(async (m: MarcacaoEnvio[]) => (atual = respostaCom(m, atual)));
    const fila = new FilaChamada(atual, enviar, { nomeDoAluno: () => 'Alice Prado' });
    fila.marcar([{ alunoId: 'a1', marca: F }], 'x');
    await vi.runAllTimersAsync();
    fila.desfazer();
    expect(fila.instantaneo().aviso).toMatch(/A marcação de Alice Prado já foi salva/);
    expect(fila.instantaneo().marcas.a1).toEqual(F);
  });

  it('justificativa vai no corpo só em FJ', async () => {
    const enviar = vi.fn(async (m: MarcacaoEnvio[]) => respostaCom(m, aula()));
    const fila = new FilaChamada(aula(), enviar);
    fila.marcar(
      [
        {
          alunoId: 'a1',
          marca: { estado: 'FJ', justificativa: 'Declaração apresentada pela família' },
        },
        { alunoId: 'a2', marca: F },
      ],
      'x',
      { imediato: true },
    );
    expect(enviar).toHaveBeenCalledWith([
      { alunoId: 'a1', estado: 'FJ', justificativa: 'Declaração apresentada pela família' },
      { alunoId: 'a2', estado: 'F' },
    ]);
    await vi.runAllTimersAsync();
  });
});
