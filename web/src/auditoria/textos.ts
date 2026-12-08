// Textos das telas da auditoria (pt-BR). O dicionário geral e a versão em espanhol são do M10;
// concentrar aqui facilita a extração. Funções recebem os valores, sem montar frases na tela.
import type { AcaoRegistro, MotivoQuebra, SituacaoCadeia } from '../api/auditoria';

export const ROTULO_ACAO: Record<AcaoRegistro, string> = {
  acesso: 'Acesso',
  cadastro: 'Cadastro',
  alteracao: 'Alteração',
  exclusao: 'Exclusão',
  impressao: 'Impressão',
  exportacao: 'Exportação',
  genese: 'Marca inicial da trilha',
  corte: 'Corte por retenção',
  descarte: 'Descarte da fila',
};

export const ROTULO_CADEIA: Record<'permanente' | 'acesso', string> = {
  permanente: 'Registros permanentes',
  acesso: 'Registros de acesso',
};

/** Rótulos das entidades conhecidas; o valor técnico serve de reserva. */
const ROTULO_ENTIDADE: Record<string, string> = {
  chamada: 'Chamada',
  aula: 'Aula',
  avaliacao: 'Avaliação',
  objetivo_turma: 'Objetivo da turma',
  objetivo: 'Objetivo',
  fechamento: 'Fechamento do período',
  escola: 'Escola',
  aluno: 'Aluno',
  turma: 'Turma',
  usuario: 'Usuário',
  disciplina: 'Disciplina',
  ano_letivo: 'Ano letivo',
  conteudo: 'Conteúdo diário',
  responsavel: 'Responsável',
  anexo: 'Anexo',
  contraturno_atividade: 'Atividade do contraturno',
  contraturno_encontro: 'Encontro do contraturno',
  contraturno_matricula: 'Matrícula no contraturno',
  carga_planilha: 'Carga da planilha',
  auditoria_configuracao: 'Configuração da auditoria',
  auditoria_parametros: 'Parâmetros da auditoria',
  configuracao_auditoria: 'Configuração da auditoria',
};

export function rotuloEntidade(entidade: string | null): string {
  if (!entidade) return '—';
  return ROTULO_ENTIDADE[entidade] ?? entidade.replace(/_/g, ' ');
}

export const ROTULO_CADEIA_REGISTRO: Record<'permanente' | 'acesso', string> = {
  permanente: 'Registros permanentes',
  acesso: 'Registros de acesso',
};

export const ROTULO_SITUACAO: Record<SituacaoCadeia, string> = {
  integra: 'Íntegra',
  atencao: 'Atenção',
  quebrada: 'Quebra encontrada',
};

/** O que cada motivo de quebra significa, em linguagem de escola. */
export const FRASE_MOTIVO: Record<MotivoQuebra, string> = {
  SEQUENCIA_DUPLICADA: 'dois registros ocupam o mesmo lugar na trilha',
  SEQUENCIA_AUSENTE: 'um registro foi apagado',
  CONTEUDO_ALTERADO: 'foi alterado depois de gravado',
  ORIGEM_AUSENTE: 'não foi gravado pelo sistema (foi inserido por fora)',
  ELO_QUEBRADO: 'a ligação com o registro anterior não confere',
  CABECA_DIVERGENTE:
    'os registros mais recentes não conferem com a marca guardada (algo foi apagado do fim)',
  LEGADO_DIVERGENTE:
    'os registros antigos, de antes do motor de auditoria, não conferem com o que foi guardado na migração',
  GENESE_INVALIDA: 'a marca inicial da trilha está inválida',
};

export const TEXTOS_AUDITORIA = {
  fechar: 'Fechar',
  tentarDeNovo: 'Tentar de novo',
  carregando: 'Carregando…',
  naoEncontrado: 'Registro não encontrado',
  impressaoNaoRegistrada:
    'Esta impressão não foi registrada na auditoria porque o servidor não respondeu. Avise a administração da escola se a impressão contiver dados de alunos.',

  impressaoLimite:
    'Esta impressão não foi registrada: o limite de avisos por minuto foi atingido. Aguarde um instante antes de imprimir de novo.',

  // Matriz
  matrizTitulo: 'Auditoria',
  matrizIntro:
    'Escolha o que fica registrado em cada tela. Os itens com cadeado fazem parte do mínimo obrigatório e não podem ser desligados.',
  matrizLegenda: 'O que é registrado, por tela e por ação',
  colunaTela: 'Tela',
  registrar: 'Registrar',
  naoRegistrar: 'Não registrar',
  obrigatorio: 'Obrigatório',
  naoSeAplica: 'não se aplica',
  porQue: 'Por quê?',
  retencaoRotulo: 'Guardar os registros de acesso por (meses)',
  retencaoAjuda:
    'De 1 a 60 meses. Os acessos mais antigos são apagados em blocos de um mês. Alterações, impressões e exportações não são apagadas.',
  retencaoLeitura: (meses: number) =>
    `Os registros de acesso são guardados por ${meses} ${meses === 1 ? 'mês' : 'meses'}. Alterações, impressões e exportações não são apagadas.`,
  retencaoInvalida: 'Informe um número inteiro de 1 a 60.',
  salvar: 'Salvar configuração',
  salvando: 'Salvando…',
  semMudanca: 'Nenhuma mudança para salvar.',
  restaurarPadrao: 'Restaurar padrão',
  confirmarSalvar: 'Confirmar',
  cancelar: 'Cancelar',
  salva: 'Configuração da auditoria salva.',
  conflito:
    'Outra pessoa alterou a configuração enquanto você editava. Recarregue para ver a versão atual.',
  recarregar: 'Recarregar',
  leituraNota: 'A coordenação consulta esta matriz; só a administração a altera.',
  alteradaPor: (nome: string, quando: string) => `Alterada por ${nome} em ${quando}.`,
  nuncaAlterada: 'Ainda sem alterações: valem os padrões do sistema.',
  rotuloCelula: (acao: string, tela: string) => `Registrar ${acao.toLowerCase()} em ${tela}`,
  rotuloCelulaObrigatoria: (acao: string, tela: string) =>
    `${acao} em ${tela}: obrigatório, não pode ser desligado`,
  resumoMudanca: (ligadas: number, desligadas: number, retencao: string | null) => {
    const partes: string[] = [];
    if (ligadas > 0)
      partes.push(`${ligadas} ${ligadas === 1 ? 'registro ligado' : 'registros ligados'}`);
    if (desligadas > 0)
      partes.push(`${desligadas} ${desligadas === 1 ? 'desligado' : 'desligados'}`);
    if (retencao) partes.push(retencao);
    return partes.join(', ');
  },
  resumoRetencao: (de: number, para: number) => `retenção de ${de} para ${para} meses`,
  avisoReducao: (meses: number) =>
    `Acessos com mais de ${meses} meses serão apagados na próxima rotina diária.`,

  // Consulta
  consultaTitulo: 'Auditoria',
  consultaSubtitulo: 'Quem fez o quê, quando e de onde.',
  abasRotulo: 'Áreas da auditoria',
  abaRegistros: 'Registros',
  abaIntegridade: 'Integridade',
  avisoDispositivo:
    'O dispositivo é reconhecido por um cookie do navegador: serve para distinguir aparelhos, não identifica a pessoa e pode ser apagado pelo usuário.',
  filtroDe: 'De',
  filtroAte: 'Até',
  filtroPeriodoAjuda: 'Sem datas, a lista mostra os últimos 7 dias.',
  filtroUsuario: 'Usuário',
  filtroTela: 'Tela',
  filtroAcao: 'Ação',
  filtroObjeto: 'Tipo de objeto',
  filtroObjetoAjuda: 'Letras minúsculas e sublinhado, por exemplo: avaliacao.',
  filtroObjetoInvalido: 'Use apenas letras minúsculas e sublinhado.',
  filtroTurma: 'Turma (para escolher o aluno)',
  filtroAluno: 'Aluno',
  filtroDispositivo: 'Dispositivo',
  todos: 'Todos',
  todas: 'Todas',
  filtrar: 'Filtrar',
  limpar: 'Limpar',
  limparFiltros: 'Limpar filtros',
  telasSistema: 'Registros do sistema',
  telaSistema: 'Sistema (motor de auditoria)',
  telaLegado: 'Anteriores ao motor de auditoria',
  listaLegenda: 'Registros da auditoria',
  colData: 'Data e hora',
  colUsuario: 'Usuário',
  colTela: 'Tela',
  colAcao: 'Ação',
  colObjeto: 'Objeto',
  colDispositivo: 'Dispositivo',
  colSelagem: 'Selagem',
  semUsuario: 'Sistema',
  usuarioInativo: ' (inativo)',
  seloAguardando: 'Aguardando selagem',
  selado: (n: number) => `Selado nº ${n.toLocaleString('pt-BR')}`,
  verDetalhe: (quando: string) => `Ver o registro de ${quando}`,
  carregandoRegistros: 'Carregando registros…',
  vazio: 'Nenhum registro neste período com estes filtros.',
  erroTitulo: 'Não foi possível carregar',
  registrosRotulo: 'registros',
  exportar: 'Exportar planilha (CSV)',
  exportando: 'Preparando a planilha…',
  exportarAviso: 'A planilha contém referências a alunos e fica registrada na auditoria.',
  exportarConfirmar: 'Exportar',
  exportada: 'Planilha gerada. O download começou.',
  alunosNoRegistro: (n: number) => (n === 1 ? '1 aluno' : `${n} alunos`),

  // Detalhe
  voltar: 'Voltar para a lista',
  detalheTitulo: 'Registro da auditoria',
  detalheCabecalho: 'O que aconteceu',
  detalheOrigem: 'De onde veio',
  detalheIntegridade: 'Integridade',
  detalheAlunos: 'Alunos',
  alunoNaoEncontrado: 'aluno não encontrado',
  rotuloData: 'Data e hora',
  rotuloUsuario: 'Usuário',
  rotuloTela: 'Tela',
  rotuloAcao: 'Ação',
  rotuloObjeto: 'Objeto',
  rotuloDispositivo: 'Dispositivo',
  rotuloIp: 'Endereço IP',
  rotuloNavegador: 'Navegador',
  rotuloCadeia: 'Cadeia',
  rotuloSequencia: 'Número na trilha',
  rotuloChave: 'Chave de integridade',
  rotuloSelagem: 'Selada em',
  naoInformado: 'não informado',
  copiar: 'Copiar',
  copiado: 'Copiado',
  antes: 'Antes',
  depois: 'Depois',
  campoAlterado: 'alterado',
  naoHavia: '(não havia)',
  removido: '(removido)',
  semEstados: 'Sem estados registrados.',
  estadosLegenda: 'Estado antes e depois, por campo',
  colCampo: 'Campo',
  parametrosGravados: 'Parâmetros gravados',

  // Integridade
  integridadeIntro:
    'A verificação confere, registro a registro, se a trilha foi alterada, apagada ou reordenada desde que foi gravada.',
  verificarAgora: 'Verificar agora',
  verificando: 'Verificando… pode levar alguns segundos',
  verificadaEm: (quando: string, ms: number) =>
    `Verificada em ${quando} (levou ${ms.toLocaleString('pt-BR')} ms).`,
  conflitoVerificacao: 'Uma verificação já está em andamento. Aguarde e tente de novo.',
  integraResumo: (n: number, de: number | null, ate: number | null) =>
    de !== null && ate !== null
      ? `${n.toLocaleString('pt-BR')} registros verificados (nº ${de.toLocaleString('pt-BR')} a nº ${ate.toLocaleString('pt-BR')}).`
      : `${n.toLocaleString('pt-BR')} registros verificados.`,
  integraAte: (ate: number | null) =>
    ate === null
      ? 'Nenhum registro estava íntegro.'
      : `Íntegra do nº 1 ao nº ${ate.toLocaleString('pt-BR')}.`,
  quebraEm: (seq: number, quando: string, frase: string) =>
    `O registro nº ${seq.toLocaleString('pt-BR')}, de ${quando}: ${frase}.`,
  verRegistro: 'Ver o registro',
  outrasOcorrencias: 'Outras ocorrências',
  ocorrenciasOmitidas: (n: number) => `Mais ${n} ocorrências não listadas.`,
  corteTexto: (quantidade: number, de: number, ate: number) =>
    `A retenção apagou ${quantidade.toLocaleString('pt-BR')} registros de acesso (nº ${de.toLocaleString('pt-BR')} a nº ${ate.toLocaleString('pt-BR')}), conforme a configuração.`,
  atencaoTitulo: 'Pontos de atenção',
  atencaoSegredoDev:
    'Esta instalação usa a chave de teste (modo de desenvolvimento): a verificação não tem valor de prova. Em produção, configure a chave secreta da escola.',
  atencaoSelagem: (n: number) =>
    `A selagem está atrasada: ${n.toLocaleString('pt-BR')} registros aguardam. Se persistir, avise o suporte.`,
  atencaoParticao: (n: number) =>
    `${n.toLocaleString('pt-BR')} registros caíram na área de reserva por falha na rotina mensal. Avise o suporte.`,
  atencaoSegredoDiferente:
    'A chave secreta atual não é a que selou esta trilha. Restaure a chave correta.',
  atencaoFila: (n: number) =>
    `${n.toLocaleString('pt-BR')} registros de acesso foram descartados desde que o servidor iniciou, por excesso de movimento.`,
  pendentes: (n: number) => `${n.toLocaleString('pt-BR')} registros aguardando selagem.`,
  cabeca: (seq: number, resumo: string) =>
    `Marca atual: nº ${seq.toLocaleString('pt-BR')} · ${resumo}`,
  cabecaApoio:
    'Anote esta marca periodicamente; ela permite provar que registros recentes não foram apagados.',
  cadeiaVazia: 'Ainda não há registros nesta trilha.',
} as const;
