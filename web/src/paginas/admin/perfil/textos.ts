// Textos da aba "Perfil de avaliação" (contrato M8, seção 11.1), em pt-BR.
// Módulo próprio, pronto para a extração do dicionário do M10 (skill textos-e-idioma).
// Os exemplos são texto fixo de ajuda: nenhuma nota é calculada no cliente.

export const T = {
  titulo: 'Perfil de avaliação',
  apoio:
    'Aqui ficam a escala, a conversão do percentual em nota, a aprovação e a frequência de cada ano letivo. As notas de todas as telas seguem este perfil.',
  anoLetivo: 'Ano letivo',
  semAnos: 'Falta o ano letivo',
  semAnosTexto: 'Cadastre um ano letivo para configurar o perfil de avaliação.',
  irParaAnos: 'Ir para Anos letivos',
  carregando: 'Carregando o perfil…',
  versao: (n: number) => `Versão ${n} do perfil`,
  modelo: (nome: string) => `Modelo de origem: ${nome}`,

  // Faixa de estado
  estruturaLivre: 'Estrutura livre até a primeira avaliação do ano.',
  estruturaTravada: (data: string) =>
    `Estrutura travada desde ${data} (primeira avaliação). Os itens de política continuam editáveis.`,
  travado: 'travado',
  travadoMotivo: 'Não pode mudar depois da primeira avaliação do ano.',

  // Seção 1
  secEscala: 'Escala e conversão',
  escalaMinima: 'Nota mínima da escala',
  escalaMaxima: 'Nota máxima da escala',
  casasDecimais: 'Casas decimais da nota',
  casasAjuda: 'De 0 a 2.',
  conversao: 'Como o percentual de êxito vira nota',
  conversaoProporcional: 'Proporcional',
  conversaoProporcionalDescricao:
    'O percentual vira nota na mesma proporção da escala. É o comportamento da planilha.',
  conversaoTabela: 'Tabela de faixas',
  conversaoTabelaDescricao:
    'Cada faixa de percentual vale uma nota fixa. Exemplo: a partir de 60% a nota é 2.',
  faixas: 'Faixas de conversão',
  faixaPercentual: (n: number) => `Faixa ${n}: a partir de (%)`,
  faixaNota: (n: number) => `Faixa ${n}: nota`,
  faixaAdicionar: 'Acrescentar faixa',
  faixaRemover: (n: number) => `Remover faixa ${n}`,
  faixasAjuda: 'A primeira faixa começa em 0%. As faixas seguem em ordem crescente.',

  // Seção 2
  secPeriodos: 'Períodos e média final',
  mediaFinal: 'Como calcular a média final',
  mediaSimples: 'Média simples',
  mediaSimplesDescricao: 'Todos os períodos têm o mesmo peso.',
  mediaPonderada: 'Média ponderada',
  mediaPonderadaDescricao: 'Cada período tem o seu peso, que você define abaixo.',
  pesoPeriodo: (rotulo: string) => `Peso do ${rotulo}`,
  pesoAjuda: 'De 0,01 a 10.',
  periodosEmAnos: 'A quantidade de períodos e as datas ficam em Anos letivos.',
  irParaAnosLetivos: 'Ir para Anos letivos',
  criterioMediaAnual: 'Como calcular a média anual',

  // Seção 3
  secAprovacao: 'Aprovação',
  notaAprovacao: 'Nota mínima para aprovação',
  baseAprovacao: 'Nota usada na comparação',
  baseExibida: 'Nota exibida (arredondada)',
  baseExibidaDescricao:
    'Exemplo: 6,95 aparece como 7,0. Com "nota exibida", o aluno está aprovado.',
  baseExata: 'Nota exata',
  baseExataDescricao: 'Exemplo: 6,95 é comparado como 6,95, e o aluno não atinge 7,0.',
  permiteReprovacao: 'Permitir reprovação',
  permiteReprovacaoAjuda: 'Desmarcado: o aluno abaixo da nota é só sinalizado, sem reprovação.',

  // Seção 4
  secFrequencia: 'Frequência',
  frequenciaMinima: 'Frequência mínima (%)',
  frequenciaAjuda: 'De 0 a 100.',
  faltaJustificadaConta: 'A falta justificada conta como falta',
  faltaJustificadaContaAjuda: 'Desmarcado: a falta justificada não entra na conta da frequência.',

  // Seção 5
  secDenominador: 'Cálculo da nota do período',

  // Seção 6
  secExpressao: 'Expressão do resultado',
  expressaoForma: 'Como mostrar a nota',
  expressaoNumero: 'Número',
  expressaoConceito: 'Conceito',
  expressaoAmbos: 'Número e conceito',
  conceitos: 'Conceitos',
  conceitoNotaDe: (n: number) => `Conceito ${n}: a partir da nota`,
  conceitoRotulo: (n: number) => `Conceito ${n}: nome`,
  conceitoAdicionar: 'Acrescentar conceito',
  conceitoRemover: (n: number) => `Remover conceito ${n}`,
  conceitosAjuda:
    'De 2 a 10 conceitos. O primeiro começa na nota mínima da escala, e as notas seguem em ordem crescente.',
  conceitosTravados:
    'O nome do conceito pode mudar; a quantidade e as notas de corte ficam travadas.',

  // Seção 7
  secAjusteNota: 'Ajuste da nota final pelo professor',
  ajusteModo: 'Ajuste da nota final',
  ajusteDesligado: 'Desligado',
  ajusteDesligadoDescricao: 'O professor não ajusta a nota final.',
  ajusteLimitado: 'Limitado',
  ajusteLimitadoDescricao: 'O professor ajusta dentro de um limite em torno da nota calculada.',
  ajusteLivre: 'Livre',
  ajusteLivreDescricao: 'O professor ajusta para qualquer nota da escala, com justificativa.',
  ajusteLimite: 'Limite do ajuste (pontos de nota)',

  // Seção 8
  secAjustesSerie: 'Ajustes por série',
  ajustesApoio:
    'Uma série pode usar a nota de aprovação, a expressão ou o ajuste da nota final diferentes do ano. Cada item fica "igual ao ano" ou tem valor próprio.',
  ajustesVazio: 'Nenhum ajuste por série. Todas as séries seguem o perfil do ano.',
  ajusteAdicionar: 'Acrescentar ajuste por série',
  ajusteRemover: (nome: string) => `Remover ajuste ${nome}`,
  ajusteSemNome: 'novo ajuste',
  ajusteResumo: (nome: string, nivel: string, de: string, ate: string) =>
    `${nome}: ${nivel}, ${de}º a ${ate}º ano`,
  ajusteNome: 'Nome do ajuste',
  ajusteNivel: 'Nível',
  ajusteAnoDe: 'Do ano',
  ajusteAnoAte: 'Até o ano',
  nivelFundamental: 'Ensino fundamental',
  nivelMedio: 'Ensino médio',
  igualAoAno: 'Igual ao ano',
  valorProprio: 'Valor próprio',
  igualAoAnoValor: (valor: string) => `Igual ao ano (${valor})`,
  igualAoAnoSemValor: 'Igual ao ano',
  conceitosProprios: 'Conceitos próprios',
  conceitosProprioVazio: 'Lista vazia: este ajuste não usa conceitos, mesmo que o ano use.',
  turmasSemSerie: (n: number) =>
    n === 1
      ? 'Há 1 turma ativa sem série. Defina a série dela em Turmas antes de gravar ajustes por série.'
      : `Há ${n} turmas ativas sem série. Defina a série delas em Turmas antes de gravar ajustes por série.`,
  irParaTurmas: 'Ir para Turmas',
  itemAprovacaoNota: 'Nota de aprovação',
  itemAprovacaoBase: 'Nota usada na comparação',
  itemPermiteReprovacao: 'Permitir reprovação',
  itemExpressaoForma: 'Como mostrar a nota',
  itemConceitos: 'Conceitos',
  itemAjusteModo: 'Ajuste da nota final',
  sim: 'Sim',
  nao: 'Não',

  // Validação local (só presença e formato; as regras vêm do servidor)
  informeNumero: 'Informe um número, por exemplo 6 ou 6,5.',

  // Gravar
  gravar: 'Gravar perfil',
  gravando: 'Gravando…',
  gravado: 'Perfil gravado.',
  desatualizado:
    'Outra pessoa alterou este perfil depois que você o abriu. Recarregue para ver a versão atual; o que você digitou aqui será descartado.',
  recarregar: 'Recarregar o perfil',
  confirmarTitulo: 'Gravar o perfil de avaliação?',
  confirmarAlcance: (disciplinas: number, alunos: number) =>
    `Vale para ${disciplinas} ${disciplinas === 1 ? 'disciplina' : 'disciplinas'} com período aberto e ${alunos} ${alunos === 1 ? 'aluno' : 'alunos'}.`,
  confirmarTravado:
    'A estrutura está travada: só mudam os itens de política (nota de aprovação, frequência mínima, critérios, nomes dos conceitos e ajuste da nota final).',
  confirmarLivre: 'As notas já calculadas passam a seguir o perfil novo.',
  confirmar: 'Gravar',
  cancelar: 'Cancelar',

  erroCarregar: 'Não foi possível carregar o perfil.',
} as const;

/** Nomes das classes de itens travados (`camposTravados` do GET) para os campos da tela. */
export const CLASSE_TRAVADA = {
  escalaMinima: 'escala.minima',
  escalaMaxima: 'escala.maxima',
  casasDecimais: 'escala.casasDecimais',
  conversaoForma: 'conversao.forma',
  conversaoFaixas: 'conversao.faixas',
  mediaFinal: 'mediaFinal',
  periodosPeso: 'periodos.peso',
  faltaJustificada: 'frequencia.faltaJustificadaConta',
  expressaoForma: 'expressao.forma',
  expressaoConceitos: 'expressao.conceitos',
  modalidadePadrao: 'modalidades.padrao',
} as const;
