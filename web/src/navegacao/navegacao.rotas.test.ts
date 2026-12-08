// Teste estrutural (M23, T6): o registro de módulos é a única fonte da navegação.
// Falha se existir rota de tela sem entrada no registro (e não listada como rota
// secundária, alcançada de dentro de uma tela — não da navegação), ou se uma
// entrada do registro apontar para uma rota que não existe no roteador.
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { MODULOS } from './modulos';

// process.cwd() é a raiz de web/ (de onde `npm test` roda); import.meta.url, sob o
// transformador do Vitest neste projeto, não é sempre uma URL file:// válida.
const CAMINHO_APP = resolve(process.cwd(), 'src/App.tsx');

/**
 * Rotas de tela que existem no roteador mas não são destino de navegação: são
 * alcançadas por um link ou botão de dentro de outra tela (detalhe, sub-rota de
 * um fluxo), não pelo cabeçalho. Cada uma precisa de uma razão.
 */
const ROTAS_SECUNDARIAS = new Set<string>([
  '/entrar',
  '/recuperar-senha',
  '/redefinir-senha',
  '/amostra-estados', // página de desenvolvimento, fora do produto
  '/trocar-senha',
  '/chamada/grade', // aberta a partir da Chamada (grade mensal)
  '/turmas/:turmaId/modalidade', // aberta a partir de Notas/Instrumentos
  '/turmas/:turmaId/alunos/:alunoId/boletim', // aberta a partir do Quadro de médias
  '/contraturno/atividades/:id/encontros', // aberta a partir da lista de atividades
  '/contraturno/matriculas', // aberta a partir da lista de atividades
  '/auditoria/:id', // detalhe de um registro de auditoria
  '/aplicar', // aberta a partir do painel de pendências (D-178)
]);

function rotasDoRoteador(): string[] {
  const fonte = readFileSync(CAMINHO_APP, 'utf-8');
  const rotas: string[] = [];
  for (const m of fonte.matchAll(/<Route\s+path="([^"]+)"/g)) {
    if (m[1]) rotas.push(m[1]);
  }
  return rotas;
}

function rotasDoRegistro(): Set<string> {
  const rotas = new Set<string>();
  for (const modulo of MODULOS) {
    for (const destino of modulo.destinos) {
      rotas.add(destino.para.replace(':turmaId', ':turmaId'));
    }
  }
  // O destino "hoje" aponta para "/", que no roteador é a rota índice (sem path).
  rotas.add('/');
  return rotas;
}

describe('navegação · registro é a única fonte', () => {
  it('toda rota de tela está no registro ou na lista de rotas secundárias', () => {
    const doRegistro = rotasDoRegistro();
    const semEntrada = rotasDoRoteador().filter(
      (rota) => rota !== '*' && !doRegistro.has(rota) && !ROTAS_SECUNDARIAS.has(rota),
    );
    expect(semEntrada).toEqual([]);
  });

  it('toda entrada do registro aponta para uma rota que existe no roteador', () => {
    const doRoteador = new Set(rotasDoRoteador());
    doRoteador.add(''); // rota índice ("/") não carrega path no <Route>
    const semRota = MODULOS.flatMap((modulo) =>
      modulo.destinos
        .map((d) => d.para)
        .filter((para) => para !== '/' && !doRoteador.has(para)),
    );
    expect(semRota).toEqual([]);
  });

  it('cobre os 16 destinos do mapa do contrato (seção 2.2 do M23)', () => {
    const chaves = MODULOS.flatMap((m) => m.destinos.map((d) => d.chave));
    expect(chaves).toEqual([
      'hoje',
      'turma',
      'chamada',
      'conteudo',
      'objetivos',
      'avaliacao',
      'notas',
      'instrumentos',
      'grade-horaria',
      'alunos',
      'calendario',
      'arquivos',
      'relatorios',
      'quadro',
      'performance',
      'contraturno',
      'administracao-painel',
      'auditoria',
    ]);
  });
});
