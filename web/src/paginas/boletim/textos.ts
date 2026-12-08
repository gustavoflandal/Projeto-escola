// Textos do boletim e da memória de cálculo (contrato M8, 11.4; RF-BOL-08), em pt-BR.
// As frases da memória seguem o dicionário do servidor (`boletim/textos.go`), para a tela e o
// boletim impresso dizerem a mesma coisa. Módulo próprio, pronto para a extração do M10.

import type { MemoriaCalculo, SituacaoResultadoAluno } from '../../api/tipos';

export const T_BOLETIM = {
  voltar: '← Voltar ao quadro',
  voltarAria: 'Voltar ao quadro de médias',
  imprimir: 'Imprimir / Baixar PDF',
  imprimirAria: 'Imprimir ou baixar boletim em PDF',
  erroTitulo: 'Não foi possível carregar o boletim',
  erro404: 'Aluno fora do seu alcance ou não encontrado.',
  tentarDeNovo: 'Tentar de novo',
  carregando: 'Carregando o boletim…',
  boletimDe: (nome: string) => `Boletim de ${nome}`,
  titulo: (ano: string | number) => `Boletim Escolar — Ano Letivo ${ano}`,
  turma: 'Turma',
  aluno: 'Aluno',
  numero: 'Número',
  responsavel: 'Responsável',
  secaoNotas: 'Notas por disciplina',
  tabelaNotas: 'Tabela de notas',
  disciplina: 'Disciplina',
  periodo: (n: number, total: number) => `${n}º ${total === 4 ? 'Bim.' : 'Per.'}`,
  periodoAria: (disciplina: string, rotulo: string, valor: string) =>
    `${disciplina}, ${rotulo}: ${valor}`,
  final: 'Nota final',
  notaFinalLeitor: (disciplina: string) => `${disciplina}, nota final: `,
  faltas: 'Faltas',
  faltasAria: (disciplina: string, valor: string) => `${disciplina}, faltas: ${valor}`,
  // Coluna "Frequência" por disciplina, só na turma por disciplina (M8b, D-78 A: ponto único de troca).
  frequenciaColuna: 'Frequência',
  frequenciaDisciplinaAria: (disciplina: string, valor: string) =>
    `${disciplina}, frequência: ${valor}`,
  semAula: 'sem aula registrada',
  frequenciaFrase:
    'A reprovação por frequência considera a frequência anual em todas as disciplinas, e não a de cada uma.',
  frequenciaLegenda: '—: sem aula registrada na disciplina.',
  resultado: 'Resultado',
  resultadoAria: (disciplina: string, rotulo: string) => `${disciplina}, resultado: ${rotulo}`,
  semDados: 'sem dados',
  justificadas: 'just.',
  frequenciaAnual: 'Frequência anual',
  frequenciaDetalhe: (faltas: number, justificadas: number) =>
    `(Faltas: ${faltas}, sendo ${justificadas} justificadas)`,
  resultadoFinal: 'Resultado final',
  assinaturaAria: 'Espaço para assinatura do responsável',
  assinaturaData: 'Data: ___ / ___ / _______',
  assinatura: 'Assinatura do responsável: ________________________________________',
  confidencialAria: 'Marcação de confidencialidade',
  confidencial: (quando: string) =>
    `DOCUMENTO CONFIDENCIAL — USO RESTRITO À FAMÍLIA E À ESCOLA — Emitido em ${quando}`,
  abaixoNota: 'nota abaixo da aprovação',
  abaixoFrequencia: 'frequência abaixo do mínimo',
} as const;

export const ROTULO_SITUACAO_BOLETIM: Record<SituacaoResultadoAluno, string> = {
  aprovado: 'Aprovado',
  reprovado_nota: 'Reprovado — nota insuficiente',
  reprovado_frequencia: 'Reprovado — frequência abaixo do mínimo',
  promovido: 'Promovido',
  em_curso: 'Em curso',
  sem_dados: 'Sem dados suficientes',
};

export const T_MEMORIA = {
  titulo: 'Memória de cálculo',
  apoio: 'Com que critérios as notas deste boletim foram decididas.',
  disciplina: (nome: string) => `${nome}:`,
  perfil: (versao: number) => `Perfil de avaliação, versão ${versao}.`,
  escala: (min: string, max: string, casas: number) =>
    `Escala de ${min} a ${max}, com ${casas} casa(s) decimal(is).`,
  conversao: {
    proporcional: 'Conversão do percentual de êxito em nota: proporcional.',
    tabela: 'Conversão do percentual de êxito em nota: por tabela de faixas.',
  } satisfies Record<MemoriaCalculo['conversao']['forma'], string>,
  faixa: (n: number, de: string, nota: string) => `Faixa ${n}: a partir de ${de}%, nota ${nota}.`,
  denominador: {
    cadastrados: 'Percentual de êxito sobre os objetivos cadastrados.',
    avaliados: 'Percentual de êxito sobre os objetivos avaliados.',
  } satisfies Record<MemoriaCalculo['criterioDenominador'], string>,
  mediaAnual: {
    nota_exata: 'Média anual a partir da nota exata de cada período.',
    nota_arredondada: 'Média anual a partir da nota arredondada de cada período.',
  } satisfies Record<MemoriaCalculo['criterioMediaAnual'], string>,
  mediaFinal: {
    simples: 'Média final simples dos períodos.',
    ponderada: 'Média final ponderada pelo peso dos períodos.',
  } satisfies Record<MemoriaCalculo['mediaFinal'], string>,
  base: {
    exibida: (nota: string) => `Aprovação com nota mínima ${nota}, comparada com a nota exibida.`,
    exata: (nota: string) => `Aprovação com nota mínima ${nota}, comparada com a nota exata.`,
  },
  faixaUsada: (disciplina: string, periodo: string, n: number) =>
    `${disciplina}, ${periodo}: faixa ${n}.`,
  faixasUsadasTitulo: 'Faixa usada em cada período',
  ajusteTitulo: 'Ajuste da nota final pelo professor',
  ajusteValido: (disciplina: string, calculada: string, ajustada: string, justificativa: string) =>
    `${disciplina}: nota calculada ${calculada}; ajustada pelo professor para ${ajustada}; justificativa: ${justificativa}`,
  ajusteValidoSemJustificativa: (disciplina: string, calculada: string, ajustada: string) =>
    `${disciplina}: nota calculada ${calculada}; ajustada pelo professor para ${ajustada}.`,
  ajusteInvalido: (disciplina: string, ajustada: string, calculada: string, justificativa: string) =>
    `${disciplina}: ajuste do professor para ${ajustada} fora da regra atual, não considerado; nota calculada ${calculada}; justificativa: ${justificativa}`,
  ajusteInvalidoSemJustificativa: (disciplina: string, ajustada: string, calculada: string) =>
    `${disciplina}: ajuste do professor para ${ajustada} fora da regra atual, não considerado; nota calculada ${calculada}.`,
} as const;

/** Memória de cálculo dos períodos por notas ou mistos (M9a, 10.4; RF-NOT-08). */
export const T_MEMORIA_NOTAS_BOLETIM = {
  modalidadesTitulo: 'Modalidade de cada período',
  modalidade: (disciplina: string, periodo: string, rotulo: string) =>
    `${disciplina}, ${periodo}: ${rotulo}.`,
  notasTitulo: 'Instrumentos dos períodos por notas',
  periodoDisciplina: (disciplina: string, periodo: string, modalidade: string) =>
    `${disciplina}, ${periodo} (${modalidade})`,
  tabela: (disciplina: string, periodo: string) => `Instrumentos de ${disciplina}, ${periodo}`,
  instrumento: 'Instrumento',
  nota: 'Nota',
  percentual: 'Percentual',
  peso: 'Peso',
  situacao: 'Situação',
  situacoes: {
    nota: 'avaliado',
    ausenteZero: 'ausente: vale zero',
    ausenteFora: 'ausente: fica fora',
    dispensado: 'dispensado: não estava na turma',
    pendente: 'pendente',
    nao_aplicado: 'não aplicado: nenhuma nota na turma',
  },
  percentualNotas: (valor: string) => `Percentual das notas: ${valor}.`,
  parcelaObjetivos: (valor: string) => `Parcela dos objetivos: nota ${valor}.`,
  pesos: (objetivos: string, notas: string) => `Pesos: objetivos ${objetivos}, notas ${notas}.`,
  composicaoReduzida: 'Composição reduzida: só uma das parcelas tem nota, e ela responde sozinha.',
} as const;
