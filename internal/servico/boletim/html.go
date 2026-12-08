package boletim

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"strings"

	"alcance/internal/servico/calculo"
)

//go:embed template_boletim.html
var templateBoletimHTML string

var tmplBoletim = template.Must(
	template.New("boletim").
		Funcs(template.FuncMap{
			"faltasTexto":   faltasTexto,
			"situacaoTexto": situacaoTexto,
			"conceitoEm":    conceitoEm,
			"conceitoTexto": conceitoTexto,
			"texto":         func(chave string) string { return texto(chave) },
		}).
		Parse(templateBoletimHTML),
)

// conceitoTexto acompanha a nota com o conceito entre parênteses; vazio sem conceito (expressão em número).
func conceitoTexto(c string) string {
	if c == "" {
		return ""
	}
	return " (" + c + ")"
}

// conceitoEm é o conceito do período de posição i, no mesmo formato.
func conceitoEm(conceitos []string, i int) string {
	if i < 0 || i >= len(conceitos) {
		return ""
	}
	return conceitoTexto(conceitos[i])
}

// faltasTexto formata as faltas de todos os períodos como "7 (2 just.)" ou "7".
// Soma faltas de todos os períodos e exibe o total.
func faltasTexto(faltas []calculo.ResultadoFaltas) string {
	var total, just int
	for _, f := range faltas {
		total += f.Total
		just += f.Justificadas
	}
	if total == 0 {
		return "0"
	}
	if just == 0 {
		return fmt.Sprintf("%d", total)
	}
	return fmt.Sprintf("%d (%d just.)", total, just)
}

// situacaoTexto traduz a situação para português.
func situacaoTexto(s calculo.SituacaoResultado) string {
	switch s {
	case calculo.SituacaoAprovado:
		return "Aprovado(a)"
	case calculo.SituacaoReprovadoNota:
		return "Reprovado(a) — nota"
	case calculo.SituacaoReprovadoFrequencia:
		return "Reprovado(a) — frequência"
	case calculo.SituacaoEmCurso:
		return "Em curso"
	case calculo.SituacaoSemDados:
		return "Sem dados"
	case calculo.SituacaoPromovido:
		return "Promovido(a)"
	default:
		return string(s)
	}
}

// GerarHTML renderiza o template do boletim em HTML.
// Nenhum dado financeiro é incluído (regra inegociável 13).
func GerarHTML(dados DadosBoletim, w io.Writer) error {
	if err := tmplBoletim.Execute(w, dados); err != nil {
		return fmt.Errorf("renderizar boletim: %w", err)
	}
	return nil
}

// NomeArquivoBoletim gera o nome do arquivo HTML para download.
func NomeArquivoBoletim(nomeAluno string, anoLetivo int) string {
	// Remove caracteres que não são seguros em nomes de arquivo.
	safe := strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		if r == ' ' {
			return '-'
		}
		return -1
	}, nomeAluno)
	return fmt.Sprintf("boletim-%s-%d.html", safe, anoLetivo)
}
