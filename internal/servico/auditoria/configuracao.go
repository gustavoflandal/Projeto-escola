package auditoria

import "alcance/internal/dominio"

// Grupos da matriz de configuração, na ordem do contrato M7b (8.4).
var gruposDaMatriz = []string{
	"Entrada", "Administração", "Auditoria", "Cadastro escolar", "Diário",
	"Objetivos e avaliação", "Resultados", "Anexos", "Contraturno",
}

var grupoDaTela = map[string]string{
	"sessao":                 "Entrada",
	"admin.escola":           "Administração",
	"admin.disciplinas":      "Administração",
	"admin.usuarios":         "Administração",
	"admin.anos_letivos":     "Administração",
	"admin.perfil_avaliacao": "Administração",
	"admin.turmas":           "Administração",
	"admin.email":            "Administração",
	"admin.auditoria":        "Auditoria", "auditoria.consulta": "Auditoria", "auditoria.verificacao": "Auditoria",
	"alunos": "Cadastro escolar", "calendario": "Cadastro escolar",
	"chamada.dia": "Diário", "chamada.grade": "Diário", "conteudo": "Diário", "grade_horaria": "Diário",
	"objetivos": "Objetivos e avaliação", "fechamento": "Objetivos e avaliação", "avaliacao.grade": "Objetivos e avaliação",
	"turmas.modalidade": "Objetivos e avaliação", "instrumentos": "Objetivos e avaliação", "notas.grade": "Objetivos e avaliação", "notas.exame": "Objetivos e avaliação",
	"painel": "Resultados", "painel.performance": "Resultados", "analise.matriz": "Resultados",
	"analise.cobertura": "Resultados", "quadro_medias": "Resultados", "quadro_medias.ajuste": "Resultados", "boletim": "Resultados",
	"anexos":                 "Anexos",
	"contraturno.atividades": "Contraturno", "contraturno.presenca": "Contraturno", "contraturno.matriculas": "Contraturno",
}

// motivoObrigatorio é o texto, em linguagem de escola, de uma célula travada (contrato 4.3).
func motivoObrigatorio(cat *Catalogo, tela string, acao dominio.AcaoAuditoria) string {
	switch {
	case tela == "admin.auditoria" || tela == "auditoria.consulta" || tela == "auditoria.verificacao":
		if acao == dominio.AcaoImpressao || acao == dominio.AcaoExportacao {
			return "Imprimir ou exportar dados de aluno sempre fica registrado (LGPD)."
		}
		return "Quem abre ou muda a auditoria fica sempre registrado."
	case acao == dominio.AcaoImpressao || acao == dominio.AcaoExportacao:
		return "Imprimir ou exportar dados de aluno sempre fica registrado (LGPD)."
	case tela == "admin.perfil_avaliacao" || tela == "admin.anos_letivos":
		return texto("motivo.criterios_de_nota")
	case tela == "quadro_medias.ajuste":
		return texto("motivo.ajuste_de_nota")
	case tela == "admin.escola":
		return texto("motivo.dados_da_escola")
	case tela == "turmas.modalidade", tela == "instrumentos", tela == "notas.grade", tela == "notas.exame":
		return texto("motivo.nota_de_prova")
	case tela == "avaliacao.grade", tela == "objetivos", tela == "fechamento":
		return "Avaliações, objetivos e fechamentos são registro oficial: toda mudança fica registrada (regra da escola, não pode ser desligada)."
	}
	return "A chamada é registro oficial: toda mudança fica registrada (regra da escola, não pode ser desligada)."
}

// notaDaTela é o aviso de uma tela que mistura entidades obrigatórias e configuráveis.
func notaDaTela(tela string) string {
	if tela == "conteudo" {
		return "Objetivos criados aqui são sempre registrados."
	}
	return ""
}

// telasDoGrupo devolve os códigos do grupo na ordem do catálogo (linhasCatalogo).
func telasDoGrupo(grupo string) []string {
	var out []string
	for _, l := range linhasCatalogo {
		if grupoDaTela[l.codigo] == grupo {
			out = append(out, l.codigo)
		}
	}
	return out
}
