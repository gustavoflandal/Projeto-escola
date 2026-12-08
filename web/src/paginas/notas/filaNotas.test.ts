import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ErroApi } from '../../api/cliente';
import type { AlteracaoNota, ResultadoGravarNotas } from '../../api/notas';
import { gradeNotas } from '../../testes/dadosM9';
import { FilaNotas, chaveNota } from './filaNotas';

const grade = gradeNotas();
const K = chaveNota('i-1', 'a-1');

type Enviar = (a: AlteracaoNota[]) => Promise<ResultadoGravarNotas>;

function fila(enviar: Enviar) {
  return new FilaNotas(grade.lancamentos, grade.mediasPorAluno, grade.mediaPorInstrumento, enviar);
}
const primeira = grade.mediasPorAluno[0];
if (!primeira) throw new Error('dados de teste sem média');
const ok = (): Promise<ResultadoGravarNotas> =>
  Promise.resolve({ mediasPorAluno: [{ ...primeira, nota: '9.1' }], mediaPorInstrumento: [] });

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

describe('FilaNotas', () => {
  it('um lote em voo por vez: a mesma célula nunca tem dois envios simultâneos', async () => {
    let liberar: (r: ResultadoGravarNotas) => void = () => undefined;
    const enviar = vi
      .fn<Enviar>()
      .mockImplementationOnce(() => new Promise<ResultadoGravarNotas>((res) => (liberar = res)))
      .mockImplementation(() => ok());
    const f = fila(enviar);
    const cel = (valor: string) => ({ valor, ausente: false, dispensado: false });
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-1', celula: cel('9') }], 'um');
    await vi.advanceTimersByTimeAsync(400);
    expect(enviar).toHaveBeenCalledTimes(1);
    // Nova alteração da mesma célula enquanto o primeiro lote não voltou: acumula, mesmo com envio imediato.
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-1', celula: cel('7') }], 'dois', { imediato: true });
    f.enviarAgora();
    await vi.advanceTimersByTimeAsync(1000);
    expect(enviar).toHaveBeenCalledTimes(1);
    liberar({ mediasPorAluno: [], mediaPorInstrumento: [] });
    await vi.advanceTimersByTimeAsync(400);
    expect(enviar).toHaveBeenCalledTimes(2);
    expect(enviar.mock.calls[1]?.[0]).toEqual([{ instrumentoId: 'i-1', alunoId: 'a-1', valor: '7' }]);
  });

  it('recusa com campos alteracoes.N.valor: o texto vai para a célula do lote, não para a mensagem', async () => {
    const enviar = vi.fn<Enviar>(() =>
      Promise.reject(
        new ErroApi(422, 'NOTA_ACIMA_DO_MAXIMO', 'A nota está acima do valor máximo do instrumento.', {
          'alteracoes.1.valor': 'O máximo deste instrumento é 10,0.',
        }),
      ),
    );
    const f = fila(enviar);
    const cel = (valor: string) => ({ valor, ausente: false, dispensado: false });
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-1', celula: cel('9') }], 'um');
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-2', celula: cel('11') }], 'dois');
    await vi.advanceTimersByTimeAsync(400);
    expect(f.instantaneo().errosCelulas.get(chaveNota('i-1', 'a-2'))).toBe('O máximo deste instrumento é 10,0.');
    expect(f.instantaneo().errosCelulas.has(K)).toBe(false);
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-1', celula: cel('8') }], 'tres');
    expect(f.instantaneo().errosCelulas.size).toBe(0);
  });

  it('mostra o valor na hora e agrupa várias células num único PUT depois da janela', async () => {
    const enviar = vi.fn<Enviar>(ok);
    const f = fila(enviar);
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-1', celula: { valor: '9', ausente: false, dispensado: false } }], 'um');
    f.marcar([{ instrumentoId: 'i-2', alunoId: 'a-2', celula: { valor: null, ausente: true, dispensado: false } }], 'dois');
    expect(f.instantaneo().celulas.get(K)?.valor).toBe('9');
    expect(f.instantaneo().pendentes.has(K)).toBe(true);
    expect(enviar).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(400);
    expect(enviar).toHaveBeenCalledTimes(1);
    expect(enviar.mock.calls[0]?.[0]).toEqual([
      { instrumentoId: 'i-1', alunoId: 'a-1', valor: '9' },
      { instrumentoId: 'i-2', alunoId: 'a-2', ausente: true },
    ]);
    expect(f.instantaneo().status).toBe('salvo');
    // A média exibida é a do servidor.
    expect(f.instantaneo().mediasPorAluno.get('a-1')?.nota).toBe('9.1');
  });

  it('limpar a nota envia valor nulo e a célula volta a pendente', async () => {
    const enviar = vi.fn<Enviar>(ok);
    const f = fila(enviar);
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-1', celula: null }], 'limpa');
    expect(f.instantaneo().celulas.has(K)).toBe(false);
    await vi.advanceTimersByTimeAsync(400);
    expect(enviar.mock.calls[0]?.[0]).toEqual([{ instrumentoId: 'i-1', alunoId: 'a-1', valor: null }]);
  });

  it('erro de rede: mantém a célula como não salva e reenvia com enviarAgora', async () => {
    const enviar = vi
      .fn<Enviar>()
      .mockRejectedValueOnce(new ErroApi(0, 'SEM_CONEXAO', 'Sem conexão.'))
      .mockImplementation(() => ok());
    const f = fila(enviar);
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-1', celula: { valor: '9', ausente: false, dispensado: false } }], 'um');
    await vi.advanceTimersByTimeAsync(400);
    expect(f.instantaneo().status).toBe('nao-salvo');
    expect(f.instantaneo().celulas.get(K)?.valor).toBe('9');
    expect(f.instantaneo().pendentes.has(K)).toBe(true);
    f.enviarAgora();
    await vi.advanceTimersByTimeAsync(0);
    expect(f.instantaneo().status).toBe('salvo');
    expect(enviar).toHaveBeenCalledTimes(2);
  });

  it('422 do servidor: volta ao valor anterior e guarda a mensagem', async () => {
    const enviar = vi.fn<Enviar>(() =>
      Promise.reject(new ErroApi(422, 'NOTA_ACIMA_DO_MAXIMO', 'O máximo deste instrumento é 10,0')),
    );
    const f = fila(enviar);
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-1', celula: { valor: '9', ausente: false, dispensado: false } }], 'um');
    await vi.advanceTimersByTimeAsync(400);
    const s = f.instantaneo();
    expect(s.status).toBe('erro');
    expect(s.erro).toBe('O máximo deste instrumento é 10,0');
    expect(s.celulas.get(K)?.valor).toBe('8.5');
  });

  it('desfazer grava de novo o valor anterior, mesmo depois de enviado', async () => {
    const enviar = vi.fn<Enviar>(ok);
    const f = fila(enviar);
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-1', celula: { valor: '9', ausente: false, dispensado: false } }], 'um');
    await vi.advanceTimersByTimeAsync(400);
    f.desfazer();
    expect(f.instantaneo().celulas.get(K)?.valor).toBe('8.5');
    await vi.advanceTimersByTimeAsync(400);
    expect(enviar).toHaveBeenCalledTimes(2);
    expect(enviar.mock.calls[1]?.[0]).toEqual([{ instrumentoId: 'i-1', alunoId: 'a-1', valor: '8.5' }]);
  });

  it('o mesmo valor não gera envio (idempotência na tela)', async () => {
    const enviar = vi.fn<Enviar>(ok);
    const f = fila(enviar);
    f.marcar([{ instrumentoId: 'i-1', alunoId: 'a-1', celula: { valor: '8.5', ausente: false, dispensado: false } }], 'igual');
    await vi.advanceTimersByTimeAsync(400);
    expect(enviar).not.toHaveBeenCalled();
  });
});
