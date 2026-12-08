import { describe, expect, it } from 'vitest';
import { rotaParaAjuda } from './rotaParaAjuda';

describe('rotaParaAjuda', () => {
  it.each([
    ['/', 'painel.md'],
    ['/chamada', 'chamada.md'],
    ['/chamada/grade', 'chamada-grade.md'],
    ['/conteudo', 'conteudo.md'],
    ['/objetivos', 'objetivos.md'],
    ['/avaliacao', 'avaliacao.md'],
    ['/notas', 'notas.md'],
    ['/instrumentos', 'instrumentos.md'],
    ['/alunos', 'alunos.md'],
    ['/calendario', 'calendario.md'],
    ['/grade-horaria', 'grade-horaria.md'],
    ['/contraturno/atividades', 'contraturno-atividades.md'],
    ['/contraturno/matriculas', 'contraturno-matriculas.md'],
    ['/admin', 'admin.md'],
  ])('rota exata %s → %s', (rota, arquivo) => {
    expect(rotaParaAjuda(rota)).toBe(arquivo);
  });

  it.each([
    ['/turmas/abc123/quadro', 'quadro.md'],
    ['/turmas/t1/quadro', 'quadro.md'],
    ['/turmas/uuid-longo-aqui/quadro', 'quadro.md'],
    ['/turmas/t1/modalidade', 'modalidade.md'],
  ])('padrão turma/quadro: %s → %s', (rota, arquivo) => {
    expect(rotaParaAjuda(rota)).toBe(arquivo);
  });

  it.each([
    ['/turmas/abc123/alunos/xyz456/boletim', 'boletim.md'],
    ['/turmas/t1/alunos/a1/boletim', 'boletim.md'],
  ])('padrão turma/alunos/boletim: %s → %s', (rota, arquivo) => {
    expect(rotaParaAjuda(rota)).toBe(arquivo);
  });

  it.each([
    ['/turmas/t1/anexos', 'anexos.md'],
    ['/turmas/abc/anexos', 'anexos.md'],
  ])('padrão turma/anexos: %s → %s', (rota, arquivo) => {
    expect(rotaParaAjuda(rota)).toBe(arquivo);
  });

  it.each([
    ['/contraturno/atividades/123/encontros', 'contraturno-presenca.md'],
    ['/contraturno/atividades/abc-def/encontros', 'contraturno-presenca.md'],
  ])('padrão contraturno/encontros: %s → %s', (rota, arquivo) => {
    expect(rotaParaAjuda(rota)).toBe(arquivo);
  });

  it.each([
    ['/rota-desconhecida', 'geral.md'],
    ['/outra/rota', 'geral.md'],
    ['/turmas', 'geral.md'],
    ['/contraturno', 'geral.md'],
  ])('rota desconhecida %s → geral.md', (rota, arquivo) => {
    expect(rotaParaAjuda(rota)).toBe(arquivo);
  });

  it('ignora barra final', () => {
    expect(rotaParaAjuda('/chamada/')).toBe('chamada.md');
    expect(rotaParaAjuda('/objetivos/')).toBe('objetivos.md');
  });
});
