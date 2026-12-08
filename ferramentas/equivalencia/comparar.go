package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Diferenca é um campo da linha de base cujo valor não se repete na captura nova.
type Diferenca struct {
	Arquivo string
	Caminho string // caminho JSON ($.alunos[0].nome) ou "linha N" nos arquivos de texto
	Antigo  string
	Novo    string
}

func (d Diferenca) String() string {
	return fmt.Sprintf("%s  %s\n    antigo: %s\n    novo:   %s", d.Arquivo, d.Caminho, d.Antigo, d.Novo)
}

const textoAusente = "(ausente)"

// compararConjuntos aplica a regra do contrato (M8, 12.3): cada campo da linha de base
// precisa ter o mesmo valor na captura nova. Arquivo ou campo que só existe na captura
// nova é ignorado; o que falta ou mudou é diferença. As chaves são os caminhos
// relativos dos arquivos; o resultado sai em ordem estável.
func compararConjuntos(base, nova map[string][]byte) []Diferenca {
	nomes := make([]string, 0, len(base))
	for n := range base {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)

	var difs []Diferenca
	for _, nome := range nomes {
		novo, ok := nova[nome]
		if !ok {
			difs = append(difs, Diferenca{Arquivo: nome, Caminho: "(arquivo)", Antigo: "presente", Novo: "(arquivo ausente)"})
			continue
		}
		if strings.HasSuffix(nome, ".json") {
			vb, err := decodificar(base[nome])
			if err != nil {
				difs = append(difs, Diferenca{Arquivo: nome, Caminho: "(arquivo)", Antigo: "JSON inválido na linha de base: " + err.Error()})
				continue
			}
			vn, err := decodificar(novo)
			if err != nil {
				difs = append(difs, Diferenca{Arquivo: nome, Caminho: "(arquivo)", Antigo: "JSON válido", Novo: "JSON inválido: " + err.Error()})
				continue
			}
			difs = append(difs, compararValores(nome, "$", vb, vn)...)
			continue
		}
		difs = append(difs, compararTexto(nome, string(base[nome]), string(novo))...)
	}
	return difs
}

// compararValores compara dois valores JSON decodificados (com json.Number).
func compararValores(arquivo, caminho string, base, nova any) []Diferenca {
	switch b := base.(type) {
	case map[string]any:
		n, ok := nova.(map[string]any)
		if !ok {
			return []Diferenca{{arquivo, caminho, "objeto", descrever(nova)}}
		}
		chaves := make([]string, 0, len(b))
		for k := range b {
			chaves = append(chaves, k)
		}
		sort.Strings(chaves)
		var difs []Diferenca
		for _, k := range chaves {
			vn, ok := n[k]
			if !ok {
				difs = append(difs, Diferenca{arquivo, caminho + "." + k, descrever(b[k]), textoAusente})
				continue
			}
			difs = append(difs, compararValores(arquivo, caminho+"."+k, b[k], vn)...)
		}
		return difs // chaves só da captura nova são ignoradas
	case []any:
		n, ok := nova.([]any)
		if !ok {
			return []Diferenca{{arquivo, caminho, "lista", descrever(nova)}}
		}
		// Elementos de lista não são "campos": uma lista com outro tamanho é outro conjunto
		// de dados (aluno, disciplina ou período a mais ou a menos) e conta como diferença.
		if len(b) != len(n) {
			return []Diferenca{{arquivo, caminho, fmt.Sprintf("tamanho %d", len(b)), fmt.Sprintf("tamanho %d", len(n))}}
		}
		var difs []Diferenca
		for i := range b {
			difs = append(difs, compararValores(arquivo, fmt.Sprintf("%s[%d]", caminho, i), b[i], n[i])...)
		}
		return difs
	default:
		if _, ok := nova.(map[string]any); ok {
			return []Diferenca{{arquivo, caminho, descrever(base), "objeto"}}
		}
		if _, ok := nova.([]any); ok {
			return []Diferenca{{arquivo, caminho, descrever(base), "lista"}}
		}
		// Escalares: nulo, booleano, texto e número (json.Number compara pelo texto exato).
		if descrever(base) != descrever(nova) {
			return []Diferenca{{arquivo, caminho, descrever(base), descrever(nova)}}
		}
		return nil
	}
}

// descrever mostra um valor para a saída: escalares em JSON, estruturas só pelo tipo.
func descrever(v any) string {
	switch v.(type) {
	case map[string]any:
		return "objeto"
	case []any:
		return "lista"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(b)
}

// compararTexto compara dois textos (boletim.html já normalizado) linha a linha e
// aponta a primeira linha que difere, mais um aviso se o tamanho mudou.
func compararTexto(arquivo, base, nova string) []Diferenca {
	lb, ln := strings.Split(base, "\n"), strings.Split(nova, "\n")
	for i := range lb {
		if i >= len(ln) {
			return []Diferenca{{arquivo, fmt.Sprintf("linha %d", i+1), lb[i], textoAusente}}
		}
		if lb[i] != ln[i] {
			return []Diferenca{{arquivo, fmt.Sprintf("linha %d", i+1), lb[i], ln[i]}}
		}
	}
	if len(ln) > len(lb) {
		return []Diferenca{{arquivo, fmt.Sprintf("linha %d", len(lb)+1), textoAusente, ln[len(lb)]}}
	}
	return nil
}
