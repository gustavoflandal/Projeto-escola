// Tradução de erros da API para a tela: mensagem geral e mensagens por campo.
import { ErroApi, MENSAGEM_ERRO_INESPERADO } from './cliente';

export const MENSAGEM_SEM_PERMISSAO =
  'Você não tem permissão para esta ação. Fale com a coordenação ou a administração.';
export const MENSAGEM_NAO_ENCONTRADO =
  'Não encontramos este registro, ou ele não está ao seu alcance. Atualize a página e tente de novo.';

/**
 * Mensagem pronta para exibir. Usa a `mensagem` do envelope; para 403 SEM_PERMISSAO
 * e 404, cai num texto claro quando o envelope não traz mensagem.
 */
export function mensagemDoErro(erro: unknown, para404?: string): string {
  if (!(erro instanceof ErroApi)) return MENSAGEM_ERRO_INESPERADO;
  if (erro.status === 404) return para404 ?? (erro.mensagem || MENSAGEM_NAO_ENCONTRADO);
  if (erro.status === 403 && erro.codigo === 'SEM_PERMISSAO') {
    return erro.mensagem || MENSAGEM_SEM_PERMISSAO;
  }
  return erro.mensagem || MENSAGEM_ERRO_INESPERADO;
}

export interface ErrosDistribuidos<C extends string> {
  campos: Partial<Record<C, string>>;
  /** Mensagem geral: quando nenhum campo conhecido recebeu o erro, ou campos extras. */
  geral?: string;
}

/**
 * Distribui o erro entre os campos do formulário.
 * - `campos` do envelope (400, 409, 422) vão para os campos conhecidos; `apelidos` traduz
 *   chaves do servidor para campos da tela (ex.: { 'periodos.3.diasPrevistos': 'b3Dias' });
 * - sem `campos`, `porCodigo` liga um código (ex.: ALUNO_NUMERO_DUPLICADO) a um campo;
 * - o que sobra vira mensagem geral.
 */
export function distribuirErro<C extends string>(
  erro: unknown,
  conhecidos: readonly C[],
  porCodigo: Partial<Record<string, C>> = {},
  apelidos: Partial<Record<string, C>> = {},
): ErrosDistribuidos<C> {
  const resultado: ErrosDistribuidos<C> = { campos: {} };
  if (!(erro instanceof ErroApi)) {
    resultado.geral = mensagemDoErro(erro);
    return resultado;
  }

  const sobras: string[] = [];
  for (const [chaveServidor, texto] of Object.entries(erro.campos ?? {})) {
    const chave = apelidos[chaveServidor] ?? chaveServidor;
    if ((conhecidos as readonly string[]).includes(chave)) {
      resultado.campos[chave as C] = texto;
    } else {
      sobras.push(texto);
    }
  }

  const campoDoCodigo = porCodigo[erro.codigo];
  if (Object.keys(resultado.campos).length === 0 && campoDoCodigo) {
    resultado.campos[campoDoCodigo] = erro.mensagem;
  } else if (Object.keys(resultado.campos).length === 0) {
    resultado.geral = mensagemDoErro(erro);
  }
  if (sobras.length > 0) {
    resultado.geral = [resultado.geral ?? erro.mensagem, ...sobras].join(' ');
  }
  return resultado;
}

/**
 * Textos de reserva dos códigos do M2, para quando o envelope vier sem `mensagem`.
 * A `mensagem` do servidor, quando existe, tem precedência.
 */
export const MENSAGENS_M2: Readonly<Record<string, string>> = {
  DIA_NAO_LETIVO: 'Esta data está no calendário como dia não letivo, por isso não recebe chamada.',
  DIA_NAO_CADASTRADO: 'Esta data não está no calendário da turma, por isso não recebe chamada.',
  DATA_FUTURA: 'Só é possível lançar até a data de hoje.',
  AULA_INEXISTENTE: 'Esta aula não existe na grade horária do dia. Atualize a página.',
  ALUNO_FORA_DA_CHAMADA:
    'Um dos alunos não faz parte da chamada desta data (saiu da turma ou não é dela). Atualize a página.',
  TURMA_COM_REGENTE: 'A turma com regente não usa grade horária.',
  DISCIPLINA_FORA_DA_TURMA: 'Uma das disciplinas escolhidas não está vinculada a esta turma.',
  TURMA_INATIVA: 'A turma está desativada: os registros ficam só para consulta.',
  SEM_PERMISSAO: 'Você pode consultar esta aula, mas não lançar nela.',
  // Aula extra (D-25)
  AULA_EXTRA_DESATIVADA:
    'A escola não permite aula extra fora da grade horária. Se a aula aconteceu, peça à coordenação para ajustar a grade.',
  LIMITE_DE_AULAS: 'Este dia já tem 12 aulas, o máximo permitido. Não é possível criar outra.',
  AULA_DA_GRADE:
    'Esta aula faz parte da grade horária e não pode ser excluída. Só a aula extra pode ser excluída.',
  AULA_COM_REGISTRO:
    'Esta aula extra já tem chamada ou conteúdo registrado, por isso não pode mais ser excluída.',
};

/** Mensagem pronta para os erros das telas do M2 (chamada, conteúdo, grade horária). */
export function mensagemM2(erro: unknown, para404?: string): string {
  if (erro instanceof ErroApi && !erro.mensagem && MENSAGENS_M2[erro.codigo]) {
    return MENSAGENS_M2[erro.codigo] ?? '';
  }
  return mensagemDoErro(erro, para404);
}

/**
 * Textos de reserva dos códigos do M3, para quando o envelope vier sem `mensagem`.
 * A `mensagem` do servidor, quando existe, tem precedência.
 */
export const MENSAGENS_M3: Readonly<Record<string, string>> = {
  OBJETIVO_NAO_ENCONTRADO:
    'Objetivo não encontrado ou fora do seu alcance. Atualize a página e tente de novo.',
  OBJETIVO_FORA_DA_TURMA:
    'Um dos objetivos não pertence a esta turma. Atualize a página e tente de novo.',
  ALUNO_FORA_DA_TURMA:
    'Um dos alunos não faz parte desta turma. Atualize a página e tente de novo.',
  PERIODO_FECHADO:
    'O bimestre está encerrado. As avaliações ficam em leitura até a reabertura pela coordenação.',
  PERIODO_JA_FECHADO: 'O bimestre já foi encerrado anteriormente.',
  NAV_PENDENTE:
    'Ainda há objetivos com alunos não avaliados (NAV). Resolva as pendências antes de encerrar.',
  FECHAMENTO_NAO_ENCONTRADO:
    'Fechamento não encontrado ou fora do seu alcance. Atualize a página e tente de novo.',
};

/** Mensagem pronta para os erros das telas do M3 (objetivos, avaliação, fechamento). */
export function mensagemM3(erro: unknown, para404?: string): string {
  if (erro instanceof ErroApi && !erro.mensagem && MENSAGENS_M3[erro.codigo]) {
    return MENSAGENS_M3[erro.codigo] ?? '';
  }
  return mensagemDoErro(erro, para404);
}

/**
 * Textos de reserva dos códigos do M4, para quando o envelope vier sem `mensagem`.
 * A `mensagem` do servidor, quando existe, tem precedência.
 */
export const MENSAGENS_M4: Readonly<Record<string, string>> = {
  TIPO_NAO_PERMITIDO:
    'Tipo de arquivo não permitido. São aceitos: JPEG, PNG, WebP, GIF, PDF e DOCX.',
  TAMANHO_EXCEDIDO:
    'Arquivo muito grande. Imagens: máx. 10 MB; documentos: máx. 20 MB.',
  ANEXO_NAO_ENCONTRADO:
    'Anexo não encontrado ou fora do seu alcance. Atualize a página e tente de novo.',
  SEM_PERMISSAO_EXCLUIR:
    'Você não pode excluir este anexo. Somente o autor ou a coordenação pode excluí-lo.',
  MINIATURA_NAO_DISPONIVEL:
    'Miniatura não disponível para este tipo de arquivo.',
};

/** Mensagem pronta para os erros das telas do M4 (galeria de anexos). */
export function mensagemM4(erro: unknown, para404?: string): string {
  if (erro instanceof ErroApi && !erro.mensagem && MENSAGENS_M4[erro.codigo]) {
    return MENSAGENS_M4[erro.codigo] ?? '';
  }
  if (erro instanceof ErroApi && MENSAGENS_M4[erro.codigo]) {
    return erro.mensagem || (MENSAGENS_M4[erro.codigo] ?? '');
  }
  return mensagemDoErro(erro, para404);
}
