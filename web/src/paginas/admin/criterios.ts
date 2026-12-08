import type { CriterioDenominador, CriterioMediaAnual, Organizacao } from '../../api/tipos';
import type { Opcao } from '../../componentes/formulario/GrupoOpcoes';

// Explicação dos critérios em linguagem de professora (ADR-0009). Os exemplos são
// texto fixo de ajuda: nenhuma nota é calculada aqui.
export const OPCOES_DENOMINADOR: readonly Opcao<CriterioDenominador>[] = [
  {
    valor: 'cadastrados',
    titulo: 'Dividir pelos objetivos cadastrados (como a planilha)',
    descricao:
      'A nota leva em conta todos os objetivos do bimestre, inclusive os que ainda não foram avaliados. Exemplo: 6 atingidos de 10 objetivos cadastrados dão 6,0, mesmo que só 7 tenham sido avaliados. É o padrão.',
  },
  {
    valor: 'avaliados',
    titulo: 'Dividir só pelos objetivos já avaliados',
    descricao:
      'Objetivos ainda não avaliados (NAV) ficam fora da conta. Exemplo: 6 atingidos de 7 objetivos avaliados dão 8,6, mesmo havendo 10 cadastrados.',
  },
];

export const OPCOES_MEDIA_ANUAL: readonly Opcao<CriterioMediaAnual>[] = [
  {
    valor: 'nota_exata',
    titulo: 'Média anual pela nota exata',
    descricao:
      'A média do ano usa a nota de cada bimestre sem arredondar; só o resultado final é arredondado. É o padrão.',
  },
  {
    valor: 'nota_arredondada',
    titulo: 'Média anual pela nota arredondada',
    descricao:
      'A média do ano usa a nota de cada bimestre já arredondada, como aparece no boletim.',
  },
];

// Organização da turma (ADR-0014), explicada em linguagem simples.
export const OPCOES_ORGANIZACAO: readonly Opcao<Organizacao>[] = [
  {
    valor: 'unidocente',
    titulo: 'Com professor regente',
    descricao:
      'O regente aplica as matérias, faz a chamada diária e cuida da turma (1º ao 5º ano).',
  },
  {
    valor: 'por_disciplina',
    titulo: 'Um professor por disciplina',
    descricao:
      'Cada professor faz a chamada da sua aula; a coordenação cuida dos alunos e do calendário (6º ao 9º ano).',
  },
];
