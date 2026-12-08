package notas

import (
	"strings"

	"github.com/shopspring/decimal"
)

// Mensagens ao usuário, por código de erro (regra 11; skill textos-e-idioma; contrato do M9, 9.9).
//
// O servidor ainda não tem dicionário por idioma (o dicionário "es" chega com o M10): por ora só existe o
// pt-BR. Quando o dicionário existir, este mapa vira chaves do dicionário com o mesmo índice (o código do
// erro), sem mudar os chamadores. Os textos com número (limites) são montados em funções, abaixo.
var mensagensPtBR = map[string]string{
	"DADOS_INVALIDOS":              "Confira os campos destacados.",
	"TURMA_INATIVA":                "Esta turma está desativada e pode apenas ser consultada.",
	"PERIODO_FECHADO":              "O período está fechado. Para alterar, a coordenação precisa reabri-lo.",
	"MODALIDADE_INCOMPATIVEL":      "Este período não é avaliado desta forma. Confira a modalidade da disciplina no período.",
	"MODALIDADE_NAO_PERMITIDA":     "A modalidade escolhida não está entre as permitidas pelo perfil de avaliação do ano.",
	"MODALIDADE_COM_LANCAMENTO":    "O período já tem lançamento: a modalidade não muda.",
	"NOTA_ACIMA_DO_MAXIMO":         "A nota está acima do valor máximo do instrumento.",
	"ALUNO_FORA_DA_TURMA":          "O aluno não é da turma informada.",
	"INSTRUMENTO_FORA_DO_CONTEXTO": "O instrumento não pertence a esta disciplina e a este período, ou está desativado.",
	"DATA_FORA_DO_PERIODO":         "A data precisa estar dentro do período.",
	"TIPO_COM_NOTAS":               "O instrumento já tem lançamento: o tipo não muda.",
	"INSTRUMENTO_NAO_ENCONTRADO":   "Instrumento não encontrado.",
	"DISCIPLINA_NAO_ENCONTRADA":    "Disciplina não encontrada nesta turma.",
	"PERIODO_NAO_ENCONTRADO":       "Período não encontrado.",

	// M9b: recuperação e exame (contrato do M9, 9.7 e 9.9).
	"RECUPERACAO_DESLIGADA":     "A recuperação está desligada no perfil de avaliação.",
	"RECUPERACAO_NAO_APLICAVEL": "Este aluno não pode fazer a recuperação: a nota dele no período está acima da aprovação.",
	"EXAME_DESLIGADO":           "O exame final está desligado no perfil de avaliação.",
	"PERIODOS_ABERTOS":          "O exame só vale com todos os períodos da disciplina fechados.",
	"EXAME_NAO_APLICAVEL":       "Este aluno não faz o exame nesta oportunidade.",
	"OPORTUNIDADE_INVALIDA":     "A oportunidade está acima do máximo do perfil de avaliação.",
	"EXAME_NAO_ENCONTRADO":      "Exame não encontrado.",

	// Motivos de campo (400).
	"campo.obrigatorio":           "Campo obrigatório.",
	"campo.invalido":              "Valor não reconhecido.",
	"campo.casas":                 "Há casas decimais demais para este campo.",
	"campo.negativo":              "A nota não pode ser negativa.",
	"campo.numero":                "Informe um número.",
	"campo.intervalo":             "Valor fora do intervalo permitido.",
	"campo.tamanho":               "Tamanho do texto fora do permitido.",
	"campo.repetido":              "Este par aparece mais de uma vez na lista.",
	"campo.uma_situacao":          "Informe só uma situação: nota, ausência ou dispensa.",
	"campo.pesos_ausentes":        "Informe os dois pesos da modalidade mista.",
	"campo.pesos_fora_mista":      "Os pesos só valem na modalidade mista.",
	"campo.pesos_intervalo":       "Cada peso vai de 0,01 a 0,99, com duas casas.",
	"campo.pesos_soma":            "Os dois pesos precisam somar 1.",
	"campo.lista_vazia":           "Envie pelo menos uma alteração.",
	"campo.lista_grande":          "Envie no máximo 2.000 alterações por vez.",
	"campo.nada_para_alterar":     "Informe ao menos um campo para alterar.",
	"campo.so_fora":               "Na recuperação e no exame a ausência fica sempre fora do cálculo.",
	"campo.sem_dispensa":          "A recuperação e o exame não têm dispensa: quem não faz simplesmente fica sem nota.",
	"campo.sem_peso":              "O exame não tem peso.",
	"campo.sem_periodo":           "O exame não tem período.",
	"campo.oportunidade_repetida": "Já existe um exame ativo nesta oportunidade.",
	"campo.data_exame":            "A data do exame precisa ser depois do fim do último período.",
	"campo.data_recuperacao":      "A data da recuperação não pode ser antes do início do período.",
	"campo.tipo_exame":            "O instrumento não troca de tipo de ou para exame.",
}

// mensagem devolve o texto de um código; código sem texto devolve o próprio código.
func mensagem(codigo string) string {
	if m, ok := mensagensPtBR[codigo]; ok {
		return m
	}
	return codigo
}

// textoMaximo é a mensagem "O máximo deste instrumento é 10,0" (RF-NOT-06): vírgula decimal e, no mínimo,
// uma casa. Só formata o limite que o usuário vê; não é cálculo.
func textoMaximo(maximo decimal.Decimal) string {
	casas := int32(1)
	if !maximo.Equal(maximo.Round(1)) {
		casas = 2
	}
	return "O máximo deste instrumento é " + strings.Replace(maximo.StringFixed(casas), ".", ",", 1) + "."
}
