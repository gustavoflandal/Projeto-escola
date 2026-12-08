// Textos da grade de notas, da memória de cálculo e do fechamento por notas (contrato M9, seção 10.3), em pt-BR.
// Módulo próprio, pronto para a extração do dicionário do M10 (skill textos-e-idioma).
import type { Modalidade, SituacaoMemoria } from '../../api/notas';

export const T_NOTAS = {
  titulo: 'Notas',
  tituloDe: (turma: string, disciplina: string, periodo: string) =>
    `Notas — ${turma} · ${disciplina} · ${periodo}`,
  selecioneDisciplina: 'Selecione uma disciplina no contexto acima para ver a grade de notas.',
  selecionePeriodo: (nome: string) => `Selecione um ${nome} no contexto acima para ver a grade de notas.`,
  carregando: 'Carregando a grade de notas…',
  erroTitulo: 'Não foi possível carregar a grade de notas',
  erro404: 'Turma, disciplina ou período fora do seu alcance.',
  tentarDeNovo: 'Tentar de novo',
  periodoNaoEncontrado: 'Período não encontrado',
  periodoNaoEncontradoTexto: 'Este período não existe no ano letivo da turma.',
  porObjetivosTitulo: 'Este período é avaliado por objetivos',
  porObjetivosTexto: 'A grade de notas não se aplica a ele. Use a grade de objetivos.',
  irParaObjetivos: 'Ir para a avaliação por objetivos',
  semAlunosTitulo: 'Nenhum aluno na turma',
  semAlunosTexto: 'Esta turma não tem alunos cadastrados.',
  semInstrumentosTitulo: 'Nenhum instrumento neste período',
  semInstrumentosTexto: 'Cadastre uma prova ou um trabalho para lançar notas.',
  irParaInstrumentos: 'Ir para os instrumentos',
  linkInstrumentos: 'Instrumentos',
  linkModalidade: 'Modalidade de avaliação',
  modalidadeMista: 'Período misto: a nota combina os objetivos e as notas. Os objetivos se avaliam na grade de objetivos.',
  fechadoPor: (quando: string, nome: string) => `Fechado em ${quando} por ${nome}. Grade em leitura.`,
  fechadoSemDados: 'Período fechado. Grade em leitura.',

  // Grade
  regiao: 'Grade de notas',
  gradeAria: (disciplina: string, periodo: string) => `Grade de notas — ${disciplina}, ${periodo}`,
  canto: 'Aluno / Instrumento',
  mediaColuna: 'Média do período',
  linhaMedia: 'Média da turma',
  pesoVale: (peso: string, max: string) => `peso ${peso} · vale ${max}`,
  semNotaNaoEntra: 'ainda sem nota: não entra no cálculo',
  legendaPolitica: { fora: 'ausência fica fora', zero: 'ausência vale zero' },
  dica:
    'Digite a nota e tecle Enter para descer. A tecla A, num campo vazio, marca ausente. Alt + seta para baixo abre o menu de ausência e dispensa.',

  // Células
  ausCurto: 'Aus.',
  dispCurto: 'Disp.',
  pendCurto: 'pend.',
  estadoNota: (valor: string) => `nota ${valor}`,
  estadoAusente: 'ausente',
  estadoDispensado: 'dispensado: não estava na turma',
  estadoPendente: 'pendente',
  celulaAria: (aluno: string, instrumento: string, estado: string) =>
    `${aluno}, ${instrumento}: ${estado}`,
  celulaSalvando: 'alteração ainda não confirmada',
  maximo: (max: string) => `Máximo ${max}`,
  casasDemais: 'Use no máximo 2 casas decimais.',
  naoNumero: 'Digite um número, por exemplo 8,5.',
  menu: 'Mais opções',
  menuAria: (aluno: string, instrumento: string) => `Mais opções de ${aluno} em ${instrumento}`,
  menuAusente: 'Ausente',
  menuDispensar: 'Dispensar (não estava na turma)',
  menuLimpar: 'Limpar (voltar a pendente)',
  menuLegenda: 'Dispensado: o aluno não estava na turma na data do instrumento; fica fora da média.',

  // Envio
  salvando: 'Salvando…',
  salvo: 'Salvo',
  naoSalvo: 'Não salvo — tentar de novo',
  naoSalvoDetalhe: (msg: string) => `Não salvo — ${msg}`,
  erroEnvio: (msg: string) => `Não foi possível salvar: ${msg} A célula voltou ao valor anterior.`,
  desfazer: (rotulo: string) => `Desfazer: ${rotulo}`,
  rotuloAlteracao: (aluno: string, instrumento: string, estado: string) =>
    `${aluno} · ${instrumento} — ${estado}`,

  // Média do aluno
  calculando: '…',
  instrumentosDe: (avaliados: number, aplicados: number) =>
    `${avaliados} de ${aplicados} ${aplicados === 1 ? 'instrumento' : 'instrumentos'}`,
  parcelas: (objetivos: string, notas: string) => `objetivos ${objetivos} · notas ${notas}`,
  composicaoReduzidaSoNotas: 'composição reduzida: só notas',
  composicaoReduzidaSoObjetivos: 'composição reduzida: só objetivos',
  congelada: 'congelada',
  verMemoria: 'Ver como foi calculada',
  verMemoriaAria: (aluno: string) => `Ver como a média de ${aluno} foi calculada`,
  mediaInstrumento: (media: string, ausentes: number, pendentes: number) =>
    `${media} · ${ausentes} aus. · ${pendentes} pend.`,
} as const;

export const T_MEMORIA_NOTAS = {
  titulo: (aluno: string) => `Memória de cálculo — ${aluno}`,
  apoio: 'Instrumento a instrumento, como a nota do período foi decidida.',
  tabela: 'Instrumentos do período',
  instrumento: 'Instrumento',
  nota: 'Nota',
  percentual: 'Percentual',
  peso: 'Peso',
  entra: 'Entra na média',
  sim: 'sim',
  nao: 'não',
  semInstrumentos: 'Nenhum instrumento aplicado neste período.',
  resumo: 'Resultado do período',
  percentualPeriodo: 'Percentual do período',
  nota_: 'Nota do período',
  faixa: (n: number) => `Faixa ${n} da tabela de conversão do perfil.`,
  conversaoProporcional: 'Conversão proporcional: o percentual vira nota na escala do perfil.',
  notaNula: 'Sem nota: nenhum instrumento entrou na média.',
  parcelaObjetivos: 'Parcela dos objetivos',
  parcelaNotas: 'Parcela das notas',
  parcelaObjetivosDetalhe: (nota: string, atingidos: number, avaliados: number, cadastrados: number) =>
    `${nota} (${atingidos} atingidos, ${avaliados} avaliados de ${cadastrados} cadastrados)`,
  pesos: (objetivos: string, notas: string) => `Pesos: objetivos ${objetivos} · notas ${notas}`,
  composicaoReduzida: 'Composição reduzida: só uma das parcelas tem nota, e ela responde sozinha.',
  fechar: 'Fechar',
  modalidade: (m: Modalidade) =>
    m === 'mista' ? 'Período misto' : m === 'notas' ? 'Período por notas' : 'Período por objetivos',
} as const;

export const ROTULO_SITUACAO: Record<SituacaoMemoria, string> = {
  avaliado: 'avaliado',
  ausente_zero: 'ausente: vale zero',
  ausente_fora: 'ausente: fica fora',
  dispensado: 'dispensado: não estava na turma',
  pendente: 'pendente',
  nao_aplicado: 'não aplicado: nenhuma nota na turma',
};

export const T_FECHAMENTO_NOTAS = {
  titulo: 'Encerrar período',
  carregando: 'Verificando pendências…',
  erroTitulo: 'Não foi possível carregar as pendências',
  tentarDeNovo: 'Tentar de novo',
  fechado: (quando: string, nome: string) => `Período encerrado em ${quando} por ${nome}.`,
  reabrir: 'Reabrir período',
  reabrindo: 'Reabrindo…',
  nenhuma: 'Nenhuma pendência de nota. Todos os instrumentos aplicados têm nota, ausência ou dispensa.',
  resumo: (n: number) => `${n} ${n === 1 ? 'pendência de nota' : 'pendências de nota'}`,
  intro:
    'Cada aluno precisa de nota, ausência ou dispensa em todo instrumento aplicado. Resolva as pendências abaixo ou volte à grade.',
  listaAria: 'Pendências de nota',
  alunosAria: (inst: string) => `Alunos sem nota em ${inst}`,
  marcarAusente: 'Marcar ausente',
  marcarAusenteAria: (aluno: string, inst: string) => `Marcar ${aluno} como ausente em ${inst}`,
  dispensar: 'Dispensar (não estava na turma)',
  dispensarAria: (aluno: string, inst: string) =>
    `Dispensar ${aluno} em ${inst}: não estava na turma`,
  confirmaAusenciaZero: (aluno: string) =>
    `Nesta prova a ausência vale zero. Marcar ${aluno} como ausente?`,
  confirmar: 'Marcar ausente',
  confirmando: 'Marcando…',
  semNota: (n: number) =>
    `${n} ${n === 1 ? 'instrumento sem nenhuma nota não entra' : 'instrumentos sem nenhuma nota não entram'} no cálculo.`,
  comNAV: 'Há objetivos com alunos não avaliados (NAV). Resolva-os na grade de objetivos antes de encerrar.',
  irParaObjetivos: 'Ir para a avaliação por objetivos',
  encerrar: 'Confirmar encerramento',
  encerrando: 'Encerrando…',
} as const;
