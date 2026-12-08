package auditoria

import (
	"sort"

	"alcance/internal/dominio"
)

// Telas reservadas, que não aparecem na matriz de configuração.
const (
	TelaSistema = "sistema"
	TelaLegado  = "legado"
)

// Celula descreve uma célula tela x ação da matriz.
type Celula struct {
	Disponivel  bool
	Obrigatoria bool
	// PadraoLigado vale enquanto a administração não altera a célula (contrato 4.1).
	PadraoLigado bool
}

// Tela é uma entrada do catálogo de telas (contrato 4.1).
type Tela struct {
	Codigo     string
	Rotulo     string
	DadosAluno bool
	Celulas    map[dominio.AcaoAuditoria]Celula
}

// ordemColunas é a ordem das colunas da tabela do contrato 4.1.
var ordemColunas = []dominio.AcaoAuditoria{
	dominio.AcaoAcesso, dominio.AcaoCadastro, dominio.AcaoAlteracao,
	dominio.AcaoExclusao, dominio.AcaoImpressao, dominio.AcaoExportacao,
}

// Catalogo reúne as telas conhecidas. É imutável depois de criado.
type Catalogo struct {
	telas map[string]Tela
}

type linhaTela struct {
	codigo, rotulo string
	dadosAluno     bool
	// celulas: seis letras (acesso, cadastro, alteração, exclusão, impressão, exportação):
	// O obrigatório, L configurável ligado, D configurável desligado, - não se aplica.
	celulas string
}

var linhasCatalogo = []linhaTela{
	{"sessao", "Entrada e senha", false, "L-L---"},
	{"painel", "Painel inicial", true, "L---O-"},
	{"painel.performance", "Performance", true, "L---O-"},
	{"admin.escola", "Administração › Escola", false, "DOO-L-"},
	{"admin.disciplinas", "Administração › Disciplinas", false, "DLL-L-"},
	{"admin.usuarios", "Administração › Usuários", false, "DLL-L-"},
	{"admin.anos_letivos", "Administração › Anos letivos", false, "DOO-L-"},
	{"admin.perfil_avaliacao", texto("rotulo.admin.perfil_avaliacao"), false, "DOOOL-"},
	{"admin.turmas", "Administração › Turmas", false, "DLL-L-"},
	{"admin.email", "Administração › E-mail", false, "D-L-L-"},
	{"admin.auditoria", "Administração › Auditoria", false, "O-O-L-"},
	{"auditoria.consulta", "Auditoria › Registros", true, "O---OO"},
	{"auditoria.verificacao", "Auditoria › Integridade", false, "O---L-"},
	{"alunos", "Alunos e responsáveis", true, "LLLLO-"},
	{"calendario", "Calendário", false, "DLLLL-"},
	{"chamada.dia", "Chamada do dia", true, "LOOOO-"},
	{"chamada.grade", "Chamada › Grade do mês", true, "L---O-"},
	{"conteudo", "Conteúdo diário", false, "DLL-L-"},
	{"grade_horaria", "Grade horária", false, "DLL-L-"},
	{"objetivos", "Objetivos", false, "DOOOL-"},
	{"fechamento", "Fechamento do período", true, "LOO-O-"},
	{"avaliacao.grade", "Avaliação › Grade", true, "L-O-O-"},
	{"turmas.modalidade", texto("rotulo.turmas.modalidade"), false, "DOO-L-"},
	{"instrumentos", texto("rotulo.instrumentos"), false, "DOOOL-"},
	{"notas.grade", texto("rotulo.notas.grade"), true, "LOOOO-"},
	{"notas.exame", texto("rotulo.notas.exame"), true, "LOOO--"},
	{"analise.matriz", "Avaliação › Mapa de calor", true, "L---O-"},
	{"analise.cobertura", "Avaliação › Cobertura", false, "D---L-"},
	{"anexos", "Anexos", true, "LL-LO-"},
	{"quadro_medias", "Quadro de médias", true, "L---O-"},
	{"quadro_medias.ajuste", texto("rotulo.quadro_medias.ajuste"), true, "-OOO--"},
	{"boletim", "Boletim", true, "L---OO"},
	{"contraturno.atividades", "Contraturno › Atividades", true, "LLLLO-"},
	{"contraturno.presenca", "Contraturno › Presença", true, "L-L-O-"},
	{"contraturno.matriculas", "Contraturno › Matrículas", true, "LL-LO-"},
}

// CatalogoPadrao devolve o catálogo do contrato 4.1. O M8 e o M9 acrescentam as suas telas.
func CatalogoPadrao() *Catalogo {
	c := &Catalogo{telas: make(map[string]Tela, len(linhasCatalogo))}
	for _, l := range linhasCatalogo {
		t := Tela{Codigo: l.codigo, Rotulo: l.rotulo, DadosAluno: l.dadosAluno,
			Celulas: map[dominio.AcaoAuditoria]Celula{}}
		for i, a := range ordemColunas {
			switch l.celulas[i] {
			case 'O':
				t.Celulas[a] = Celula{Disponivel: true, Obrigatoria: true, PadraoLigado: true}
			case 'L':
				t.Celulas[a] = Celula{Disponivel: true, PadraoLigado: true}
			case 'D':
				t.Celulas[a] = Celula{Disponivel: true}
			}
		}
		c.telas[l.codigo] = t
	}
	return c
}

// Tela devolve uma cópia da tela pelo código estável.
func (c *Catalogo) Tela(codigo string) (Tela, bool) {
	t, ok := c.telas[codigo]
	if ok {
		cel := make(map[dominio.AcaoAuditoria]Celula, len(t.Celulas))
		for k, v := range t.Celulas {
			cel[k] = v
		}
		t.Celulas = cel // cópia: o catálogo é imutável
	}
	return t, ok
}

// Codigos lista os códigos das telas em ordem alfabética.
func (c *Catalogo) Codigos() []string {
	out := make([]string, 0, len(c.telas))
	for k := range c.telas {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Celula devolve a célula (tela, ação); ok é falso se a tela não existe ou a ação não se aplica.
func (c *Catalogo) Celula(tela string, acao dominio.AcaoAuditoria) (Celula, bool) {
	t, ok := c.telas[tela]
	if !ok {
		return Celula{}, false
	}
	cel, ok := t.Celulas[acao]
	return cel, ok && cel.Disponivel
}

// DadosDeAluno informa se a tela mostra dados individuais de aluno.
func (c *Catalogo) DadosDeAluno(tela string) bool {
	return c.telas[tela].DadosAluno
}
