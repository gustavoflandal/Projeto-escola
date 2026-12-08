package apuracao_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestNenhumConsumidorMontaNotaAMao (ponto 3 da T10): toda calculo.Nota que os consumidores usam
// vem de NotaNaEscala, de NotaDoPeriodo ou da linha anual, nunca de um literal. Uma Nota sem Exata
// entraria na média pela exibida, sem aviso, e quebraria o D-63. O teste lê o código-fonte de
// todos os serviços (menos o pacote calculo, que é quem monta a Nota) e do transporte.
func TestNenhumConsumidorMontaNotaAMao(t *testing.T) {
	raizes := []string{"..", "../../transporte", "../../aplicacao", "../../repositorio", "../../dominio", "../../../ferramentas"}
	var lidos int
	for _, raiz := range raizes {
		err := filepath.WalkDir(raiz, func(caminho string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			slash := filepath.ToSlash(caminho)
			if d.IsDir() && (d.Name() == "node_modules" || strings.HasSuffix(slash, "servico/calculo")) {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(caminho, ".go") || strings.HasSuffix(caminho, "_test.go") {
				return nil
			}
			arvore, err := parser.ParseFile(token.NewFileSet(), caminho, nil, 0)
			if err != nil {
				return err
			}
			lidos++
			// O nome local do pacote calculo neste arquivo (pode ter apelido de importação).
			nomes := map[string]bool{}
			for _, im := range arvore.Imports {
				if strings.Trim(im.Path.Value, `"`) == "alcance/internal/servico/calculo" {
					nome := "calculo"
					if im.Name != nil {
						nome = im.Name.Name
					}
					nomes[nome] = true
				}
			}
			ehNota := func(e ast.Expr) bool {
				sel, ok := e.(*ast.SelectorExpr)
				if !ok {
					return false
				}
				pkg, ok := sel.X.(*ast.Ident)
				return ok && nomes[pkg.Name] && sel.Sel.Name == "Nota"
			}
			ast.Inspect(arvore, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CompositeLit: // calculo.Nota{...} e &calculo.Nota{...}
					if x.Type != nil && ehNota(x.Type) {
						t.Errorf("%s monta calculo.Nota à mão; use NotaNaEscala, NotaDoPeriodo ou a linha anual", caminho)
					}
				case *ast.CallExpr: // new(calculo.Nota)
					if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "new" && len(x.Args) == 1 && ehNota(x.Args[0]) {
						t.Errorf("%s faz new(calculo.Nota); use NotaNaEscala, NotaDoPeriodo ou a linha anual", caminho)
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if lidos < 30 {
		t.Errorf("o teste leu só %d arquivos: os caminhos estão certos?", lidos)
	}
}
