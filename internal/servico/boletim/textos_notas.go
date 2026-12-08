package boletim

// Texto novo do boletim para a avaliação por notas (M9a; regra 11). Entra no mesmo dicionário do servidor de
// textos.go; o dicionário "es" é do M10.
func init() {
	for chave, t := range map[string]string{
		"boletim.memoria.notas.titulo":            "Memória de cálculo das notas",
		"boletim.memoria.notas.periodo":           "%s, %dº período, avaliação %s:",
		"boletim.memoria.modalidade.objetivos":    "por objetivos",
		"boletim.memoria.modalidade.notas":        "por notas",
		"boletim.memoria.modalidade.mista":        "mista (objetivos e notas)",
		"boletim.memoria.notas.item.nota":         "%s: %s de %s (peso %s)",
		"boletim.memoria.notas.item.ausente_zero": "%s: ausente, vale zero (peso %s)",
		"boletim.memoria.notas.item.ausente_fora": "%s: ausente, fora do cálculo",
		"boletim.memoria.notas.item.dispensado":   "%s: dispensado, fora do cálculo",
		"boletim.memoria.notas.item.pendente":     "%s: sem nota lançada, fora do cálculo",
		"boletim.memoria.notas.item.nao_aplicado": "%s: não aplicado a nenhum aluno, fora do cálculo",
		"boletim.memoria.notas.percentual":        "Percentual das notas: %s%% (%d de %d instrumentos avaliados).",
		"boletim.memoria.notas.sem_percentual":    "Nenhum instrumento avaliado: sem nota nas avaliações.",
		"boletim.memoria.notas.mista":             "Mista: objetivos com nota %s (peso %s) e notas (peso %s).",
		"boletim.memoria.notas.reduzida":          "Composição reduzida: só uma das partes tinha avaliação.",

		// M9b: a recuperação do período e o exame final (contrato do M9, 9.6).
		"boletim.memoria.recuperacao.linha":             "%dº período: %s → %s (%s).",
		"boletim.memoria.recuperacao.substitutiva":      "recuperação substitutiva",
		"boletim.memoria.recuperacao.substitutiva_teto": "recuperação substitutiva, limitada a %s",
		"boletim.memoria.recuperacao.media":             "recuperação: média aritmética",
		"boletim.memoria.recuperacao.media_teto":        "recuperação: média com teto %s",
		"boletim.memoria.recuperacao.ponderada":         "recuperação: média com pesos %d e %d",
		"boletim.memoria.exame.notas":                   "%s, exame final: %s",
		"boletim.memoria.exame.com_exame":               " · média com o exame: %s",
		"boletim.memoria.exame.limitada":                " · nota final limitada à aprovação: %s",
		"boletim.memoria.exame.aprovado":                " (aprovado na %dª oportunidade)",
		"boletim.memoria.exame.nao_aprovado":            " (não aprovado)",
	} {
		textosPtBR[chave] = t
	}
}
