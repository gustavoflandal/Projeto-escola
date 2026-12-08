package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// decodificar lê um JSON preservando os números exatamente como o texto veio
// (json.Number): "7.40" e "7.4" continuam diferentes, e nada passa por float64.
func decodificar(dados []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("há conteúdo depois do primeiro valor JSON")
	}
	return v, nil
}

// canonicalizar devolve o JSON em forma canônica: chaves de objeto em ordem
// alfabética (o encoder do Go ordena as chaves dos mapas), recuo de dois espaços,
// sem escape de HTML e com quebra de linha final. A ordem dos elementos das listas é
// mantida: ela é comportamento da API, e não pode ser normalizada.
func canonicalizar(dados []byte) ([]byte, error) {
	v, err := decodificar(dados)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// carimboHTML substitui a data e a hora de emissão do boletim.
const carimboHTML = "<CARIMBO>"

// Campos voláteis (mudam entre duas execuções sobre o mesmo banco, sem mudança de
// dado). Esta é a lista completa de normalizações da ferramenta; qualquer item novo
// entra aqui e em docs/engenharia/ferramenta-equivalencia.md.
//
//  1. boletim.html: "Exportação registrada em DD/MM/AAAA às HH:MM." (GeradoEm do boletim,
//     gerado com a hora do pedido).
//  2. boletim.html: quebras de linha CRLF viram LF (só higiene de arquivo).
//
// O JSON da API não tem campo volátil. Datas de nascimento, notas e demais dados
// pedagógicos nunca são normalizados.
var reCarimboEmissao = regexp.MustCompile(`(Exportação registrada em )\d{2}/\d{2}/\d{4} às \d{2}:\d{2}`)

// normalizarHTML remove do texto do boletim o que varia sem mudança de dado.
func normalizarHTML(html string) string {
	html = strings.ReplaceAll(html, "\r\n", "\n")
	return reCarimboEmissao.ReplaceAllString(html, "${1}"+carimboHTML)
}
