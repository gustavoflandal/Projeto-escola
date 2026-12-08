package boletim

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// Dicionário do servidor para o texto novo do boletim (regra 11; skill textos-e-idioma). Hoje só existe
// o pt-BR; o dicionário "es" e a migração dos textos antigos do template são do M10. Toda chave nova
// passa por aqui: nenhum texto de memória de cálculo fica solto no código nem no template.
var textosPtBR = map[string]string{
	"boletim.memoria.titulo":                  "Memória de cálculo",
	"boletim.memoria.disciplina":              "%s:",
	"boletim.memoria.perfil":                  "Perfil de avaliação, versão %d.",
	"boletim.memoria.escala":                  "Escala de %s a %s, com %d casa(s) decimal(is).",
	"boletim.memoria.conversao.proporcional":  "Conversão do percentual de êxito em nota: proporcional.",
	"boletim.memoria.conversao.tabela":        "Conversão do percentual de êxito em nota: por tabela de faixas.",
	"boletim.memoria.denominador.cadastrados": "Percentual de êxito sobre os objetivos cadastrados.",
	"boletim.memoria.denominador.avaliados":   "Percentual de êxito sobre os objetivos avaliados.",
	"boletim.memoria.media.nota_exata":        "Média anual a partir da nota exata de cada período.",
	"boletim.memoria.media.nota_arredondada":  "Média anual a partir da nota arredondada de cada período.",
	"boletim.memoria.mediaFinal.simples":      "Média final simples dos períodos.",
	"boletim.memoria.mediaFinal.ponderada":    "Média final ponderada pelo peso dos períodos.",
	"boletim.memoria.base.exibida":            "Aprovação com nota mínima %s, comparada com a nota exibida.",
	"boletim.memoria.base.exata":              "Aprovação com nota mínima %s, comparada com a nota exata.",
	"boletim.memoria.ajuste.valido":           "%s: nota calculada %s; ajustada pelo professor para %s; justificativa: %s",
	"boletim.frequencia.coluna":               "Frequência",
	"boletim.frequencia.frase":                "A reprovação por frequência considera a frequência anual em todas as disciplinas, e não a de cada uma.",
	"boletim.frequencia.legenda":              "—: sem aula registrada na disciplina.",
	"boletim.memoria.ajuste.invalido":         "%s: ajuste do professor para %s fora da regra atual, não considerado; nota calculada %s; justificativa: %s",
}

// texto devolve o texto de uma chave, com os argumentos. Chave desconhecida devolve a própria chave:
// o teste do dicionário a pega.
func texto(chave string, args ...any) string {
	t, ok := textosPtBR[chave]
	if !ok {
		return chave
	}
	if len(args) == 0 {
		return t
	}
	return fmt.Sprintf(t, args...)
}

// numeroTexto formata uma nota com as casas do perfil, com vírgula decimal (pt-BR).
func numeroTexto(d decimal.Decimal, casas int32) string {
	return strings.Replace(d.StringFixed(casas), ".", ",", 1)
}
