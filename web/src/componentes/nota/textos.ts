// Textos compartilhados pelo quadro de médias e pelo boletim para a nota e o ajuste (M8, 11.3 e 11.4), em pt-BR.
// Módulo próprio, pronto para a extração do dicionário do M10 (skill textos-e-idioma).

/** Marcas do ajuste da nota final, em texto (a cor nunca carrega sozinha o significado). */
export const T_MARCA_AJUSTE = {
  ajustada: 'ajustada',
  revisar: 'ajuste a revisar',
  calculada: (nota: string) => `Calculada: ${nota}`,
  porQuem: (nome: string, quando: string) => `Ajustada por ${nome} em ${quando}`,
  justificativa: (texto: string) => `Justificativa: ${texto}`,
  revisarExplicacao:
    'Este ajuste ficou fora da regra do perfil. A coordenação precisa revisá-lo antes do fechamento.',
} as const;
