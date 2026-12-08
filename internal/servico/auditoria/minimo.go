package auditoria

import (
	"sort"

	"alcance/internal/dominio"
)

// entidadesObrigatorias é o mínimo por entidade (contrato 4.3, camada 1). Cadastro, alteração e
// exclusão dessas entidades são registrados qualquer que seja a tela e a configuração. Uma
// linha no banco não altera esta lista: ela vive no código.
var entidadesObrigatorias = map[string]struct{}{
	"chamada":                {},
	"aula":                   {},
	"avaliacao":              {},
	"objetivo_turma":         {},
	"fechamento":             {},
	"escola":                 {},
	"perfil_avaliacao":       {},
	"perfil_avaliacao_serie": {},
	"nota_final_ajuste":      {},
	// M9a (ADR-0020): a nota de prova, o instrumento e a modalidade do período são registro oficial.
	"instrumento":            {},
	"nota_lancada":           {},
	"modalidade_periodo":     {},
	"auditoria_configuracao": {},
	"auditoria_parametros":   {},
}

// EntidadesObrigatorias devolve a lista fixa do mínimo, ordenada (para teste e documentação).
func EntidadesObrigatorias() []string {
	out := make([]string, 0, len(entidadesObrigatorias))
	for k := range entidadesObrigatorias {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

var telasDeAuditoria = map[string]struct{}{
	"admin.auditoria":       {},
	"auditoria.consulta":    {},
	"auditoria.verificacao": {},
}

// obrigatorio aplica o mínimo do contrato 4.3 a um registro.
func obrigatorio(cat *Catalogo, reg dominio.RegistroAuditoria) bool {
	switch reg.Acao {
	case dominio.AcaoGenese, dominio.AcaoCorte, dominio.AcaoDescarte:
		return true
	case dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao:
		_, ok := entidadesObrigatorias[reg.Entidade]
		return ok
	case dominio.AcaoExportacao, dominio.AcaoImpressao:
		return len(reg.AlunosIDs) > 0 || cat.DadosDeAluno(reg.Tela)
	case dominio.AcaoAcesso:
		_, ok := telasDeAuditoria[reg.Tela]
		return ok
	}
	return false
}
