/**
 * Mapeia um pathname de rota para o nome do arquivo Markdown de ajuda correspondente.
 * Os arquivos ficam em /ajuda/<nome>.md (servidos de web/public/ajuda/).
 */
export function rotaParaAjuda(pathname: string): string {
  // Normaliza removendo barra final, exceto a raiz
  const caminho = pathname.length > 1 ? pathname.replace(/\/$/, '') : pathname;

  // Correspondências exatas primeiro
  if (caminho === '/') return 'painel.md';
  if (caminho === '/chamada') return 'chamada.md';
  if (caminho === '/chamada/grade') return 'chamada-grade.md';
  if (caminho === '/conteudo') return 'conteudo.md';
  if (caminho === '/objetivos') return 'objetivos.md';
  if (caminho === '/avaliacao') return 'avaliacao.md';
  if (caminho === '/notas') return 'notas.md';
  if (caminho === '/instrumentos') return 'instrumentos.md';
  if (caminho === '/alunos') return 'alunos.md';
  if (caminho === '/calendario') return 'calendario.md';
  if (caminho === '/grade-horaria') return 'grade-horaria.md';
  if (caminho === '/contraturno/atividades') return 'contraturno-atividades.md';
  if (caminho === '/contraturno/matriculas') return 'contraturno-matriculas.md';
  if (caminho === '/admin') return 'admin.md';

  // Padrões com segmentos dinâmicos
  // /turmas/*/quadro
  if (/^\/turmas\/[^/]+\/quadro$/.test(caminho)) return 'quadro.md';

  // /turmas/*/alunos/*/boletim
  if (/^\/turmas\/[^/]+\/alunos\/[^/]+\/boletim$/.test(caminho)) return 'boletim.md';

  // /turmas/*/modalidade
  if (/^\/turmas\/[^/]+\/modalidade$/.test(caminho)) return 'modalidade.md';

  // /turmas/*/anexos
  if (/^\/turmas\/[^/]+\/anexos$/.test(caminho)) return 'anexos.md';

  // /contraturno/atividades/*/encontros
  if (/^\/contraturno\/atividades\/[^/]+\/encontros$/.test(caminho)) return 'contraturno-presenca.md';

  return 'geral.md';
}
