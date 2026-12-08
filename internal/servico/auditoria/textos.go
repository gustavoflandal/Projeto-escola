package auditoria

// Dicionário do servidor para os textos novos da matriz de auditoria do M8 (regra 11; skill textos-e-idioma).
// Só existe o pt-BR; o dicionário "es" e a migração dos rótulos e motivos antigos (literais em telas.go e
// configuracao.go) são do M10.
var textosPtBR = map[string]string{
	"rotulo.admin.perfil_avaliacao": "Administração › Perfil de avaliação",
	"rotulo.quadro_medias.ajuste":   "Quadro de médias › Ajuste da nota final",
	"rotulo.turmas.modalidade":      "Turma › Modalidade de avaliação",
	"rotulo.instrumentos":           "Avaliação › Instrumentos",
	"rotulo.notas.grade":            "Avaliação › Notas",
	"rotulo.notas.exame":            "Avaliação › Exame final",
	"motivo.nota_de_prova":          "A nota de prova é registro oficial: todo lançamento fica registrado (não pode ser desligado).",
	"motivo.criterios_de_nota":      "Os critérios de nota da escola são registro oficial: toda mudança fica registrada (não pode ser desligada).",
	"motivo.dados_da_escola":        "Mudanças nos dados da escola e na permissão de aula extra ficam sempre registradas (não podem ser desligadas).",
	"motivo.ajuste_de_nota":         "O ajuste de nota final pelo professor sempre fica registrado, com a justificativa.",
}

// texto devolve o texto de uma chave; chave desconhecida devolve a própria chave.
func texto(chave string) string {
	if t, ok := textosPtBR[chave]; ok {
		return t
	}
	return chave
}
