import { describe, expect, it } from 'vitest';
import type { PerfilAvaliacao } from '../../../api/perfilAvaliacao';
import { ajusteNovo, formParaCorpo, perfilParaForm, validarPresenca } from './formulario';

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

describe('formulário do perfil: de e para o corpo da API', () => {
  it('ida e volta mantém os números como número JSON, sem aritmética', () => {
    const corpo = formParaCorpo(perfilParaForm(PERFIL));
    expect(corpo.escala).toEqual({ minima: 0, maxima: 10, casasDecimais: 1 });
    expect(corpo.aprovacao.nota).toBe(6);
    expect(corpo.frequencia.minima).toBe(75);
    expect(corpo.versao).toBe(3);
    expect(corpo.periodos).toEqual(PERFIL.periodos);
    expect(corpo.conversao).toEqual({ forma: 'proporcional', faixas: [] });
    expect(corpo.ajusteNotaFinal).toEqual({ modo: 'desligado', limite: null });
  });

  it('vírgula do campo vira ponto decimal no número enviado', () => {
    const f = perfilParaForm(PERFIL);
    f.aprovacaoNota = '6,5';
    f.frequenciaMinima = '72,5';
    const corpo = formParaCorpo(f);
    expect(corpo.aprovacao.nota).toBe(6.5);
    expect(corpo.frequencia.minima).toBe(72.5);
  });

  it('faixas só vão com a conversão em tabela; limite só com o ajuste limitado', () => {
    const f = perfilParaForm(PERFIL);
    f.faixas = [{ percentualDe: '0', nota: '1' }];
    f.ajusteLimite = '2';
    expect(formParaCorpo(f).conversao.faixas).toEqual([]);
    expect(formParaCorpo(f).ajusteNotaFinal.limite).toBeNull();
    f.conversao = 'tabela';
    f.ajusteModo = 'limitado';
    expect(formParaCorpo(f).conversao.faixas).toEqual([{ percentualDe: 0, nota: 1 }]);
    expect(formParaCorpo(f).ajusteNotaFinal).toEqual({ modo: 'limitado', limite: 2 });
  });

  it('ajuste por série: "igual ao ano" vai como null; lista de conceitos vazia é diferente de null', () => {
    const f = perfilParaForm(PERFIL);
    const igual = ajusteNovo('x');
    igual.nome = '  1º ciclo ';
    const proprioVazio = {
      ...ajusteNovo('y'),
      nome: 'Médio',
      conceitos: { proprio: true, valor: [] },
    };
    f.ajustes = [igual, proprioVazio];
    const [a, b] = formParaCorpo(f).ajustesSerie;
    expect(a).toMatchObject({
      nome: '1º ciclo',
      aprovacao: { nota: null, base: null, permiteReprovacao: null },
      expressao: { forma: null, conceitos: null },
      ajusteNotaFinal: { modo: null, limite: null },
    });
    expect(a).not.toHaveProperty('id');
    expect(b?.expressao.conceitos).toEqual([]);
  });

  it('ajuste existente leva o id e o valor próprio; item nulo do servidor volta a "igual ao ano"', () => {
    const f = perfilParaForm({
      ...PERFIL,
      ajustesSerie: [
        {
          id: 'aj1',
          nome: '1º ciclo',
          nivel: 'fundamental',
          anoDe: 1,
          anoAte: 3,
          aprovacao: { nota: 5, base: null, permiteReprovacao: null },
          expressao: { forma: 'conceito', conceitos: [{ notaDe: 1, rotulo: 'No alcanzó' }] },
          ajusteNotaFinal: { modo: null, limite: null },
        },
      ],
    });
    const aj = f.ajustes[0];
    expect(aj?.aprovacaoNota).toEqual({ proprio: true, valor: '5' });
    expect(aj?.aprovacaoBase.proprio).toBe(false);
    expect(aj?.conceitos.proprio).toBe(true);
    const corpo = formParaCorpo(f).ajustesSerie[0];
    expect(corpo).toMatchObject({ id: 'aj1', aprovacao: { nota: 5, base: null } });
    expect(corpo?.expressao.conceitos).toEqual([{ notaDe: 1, rotulo: 'No alcanzó' }]);
  });
});

describe('validação de presença (o servidor recusaria "" sem campos)', () => {
  it('campo numérico vazio ou que não é número recebe mensagem no próprio campo', () => {
    const f = perfilParaForm(PERFIL);
    f.escalaMaxima = '';
    f.aprovacaoNota = 'abc';
    f.frequenciaMinima = '  ';
    const erros = validarPresenca(f);
    expect(Object.keys(erros).sort()).toEqual([
      'aprovacao.nota',
      'escala.maxima',
      'frequencia.minima',
    ]);
  });

  it('perfil completo não tem erro; faixas e conceitos só contam quando a forma os usa', () => {
    const f = perfilParaForm(PERFIL);
    f.faixas = [{ percentualDe: '', nota: '' }];
    f.conceitos = [{ notaDe: '', rotulo: '' }];
    expect(validarPresenca(f)).toEqual({});
    f.conversao = 'tabela';
    f.expressaoForma = 'conceito';
    expect(Object.keys(validarPresenca(f)).sort()).toEqual([
      'conversao.faixas.0.nota',
      'conversao.faixas.0.percentualDe',
      'expressao.conceitos.0.notaDe',
    ]);
  });

  it('ajuste com valor próprio vazio é recusado no campo do ajuste, com o índice', () => {
    const f = perfilParaForm(PERFIL);
    const a = ajusteNovo('x');
    a.aprovacaoNota = { proprio: true, valor: '' };
    f.ajustes = [a];
    expect(Object.keys(validarPresenca(f))).toEqual(['ajustesSerie.0.aprovacao.nota']);
  });
});
