package ajustenota

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// Dicionário do servidor para as mensagens do ajuste da nota final (regra 11; skill textos-e-idioma).
// A tela traduz pelo código do erro; a mensagem do servidor serve de reserva e de log. Hoje só existe
// o pt-BR: o dicionário "es" e o mecanismo comum de idiomas do servidor são do M10, e este mapa vira
// chaves dele sem mudar os chamadores.
var mensagensPtBR = map[string]string{
	"AJUSTE_DESLIGADO":          "O ajuste da nota final não está habilitado no perfil de avaliação desta turma.",
	"SEM_NOTA_CALCULADA":        "Este aluno ainda não tem nota calculada nesta disciplina: não há o que ajustar.",
	"AJUSTE_FORA_DO_LIMITE":     "A nota ajustada precisa ficar de %s a %s.",
	"PERIODO_FINAL_FECHADO":     "O último período desta disciplina está fechado. Peça à coordenação para reabri-lo.",
	"ALUNO_INATIVO":             "O aluno está desativado e não recebe ajuste de nota.",
	"AJUSTE_NAO_ENCONTRADO":     "Não há ajuste da nota final para este aluno nesta disciplina.",
	"AJUSTE_FORA_DA_REGRA":      "Há ajustes da nota final que não cabem mais na regra do perfil. Revise ou retire os ajustes antes de fechar o último período.",
	"AJUSTE_FORA_DA_REGRA.item": "O ajuste não cabe mais na regra do perfil: revise ou retire.",
	"DISCIPLINA_NAO_ENCONTRADA": "Disciplina não encontrada nesta turma.",
	"ALUNO_NAO_ENCONTRADO":      "Aluno não encontrado.",
	"campo.obrigatorio":         "Campo obrigatório.",
	"campo.nota_invalida":       "Informe a nota como número, por exemplo 6.5.",
	"campo.justificativa":       "Informe a justificativa, de 1 a %d caracteres.",
	"campo.casas":               "Use no máximo %d casa(s) decimal(is).",
	"DADOS_INVALIDOS":           "Confira os campos destacados.",
}

// msg devolve a mensagem de uma chave, com os argumentos. Chave desconhecida devolve a própria chave.
func msg(chave string, args ...any) string {
	t, ok := mensagensPtBR[chave]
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
