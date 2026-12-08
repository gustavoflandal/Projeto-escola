// Comando equivalencia: prova que o cálculo do Alcance não mudou (M8, contrato 12.3).
//
// Fala só com a API HTTP, então a mesma ferramenta serve antes e depois de uma
// refatoração. Dois modos:
//
//	equivalencia gravar   -url URL -dir DIR
//	    entra como administrador, percorre todas as turmas e grava, em JSON canônico,
//	    o quadro de médias, os boletins (JSON e HTML), o resumo do painel e os alertas.
//
//	equivalencia comparar -base DIR (-nova DIR | -url URL)
//	    compara uma linha de base com outra gravada (-nova) ou com a captura ao vivo
//	    (-url). Cada campo da linha de base precisa ter o mesmo valor; campos que só
//	    existem na captura nova são ignorados. Saída 0 sem diferença, 1 com diferença.
//
// Credenciais: -email e -senha (padrão: a conta administradora do banco de demonstração).
// A ferramenta só deve rodar sobre bancos de demonstração, com dados fictícios.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const (
	emailPadrao = "admin@demo.alcance"
	senhaPadrao = "Demonstracao-2026" // senha de todas as contas do ferramentas/demo
)

func main() {
	os.Exit(executar(os.Args[1:], os.Stdout, os.Stderr))
}

func executar(args []string, saida, erro io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(erro, "uso: equivalencia gravar|comparar [opções]")
		return 2
	}
	var codigo int
	var err error
	switch args[0] {
	case "gravar":
		err = cmdGravar(args[1:], saida)
	case "comparar":
		codigo, err = cmdComparar(args[1:], saida)
	default:
		fmt.Fprintf(erro, "comando desconhecido %q (use gravar ou comparar)\n", args[0])
		return 2
	}
	if err != nil {
		fmt.Fprintln(erro, "erro:", err)
		return 2
	}
	return codigo
}

type opcoesAPI struct {
	url, email, senha string
}

func (o *opcoesAPI) registrar(fs *flag.FlagSet, urlPadrao string) {
	fs.StringVar(&o.url, "url", urlPadrao, "endereço base da API (ex.: http://localhost:8091)")
	fs.StringVar(&o.email, "email", emailPadrao, "e-mail do administrador")
	fs.StringVar(&o.senha, "senha", senhaPadrao, "senha do administrador")
}

func (o opcoesAPI) capturar(saida io.Writer) (map[string][]byte, error) {
	ctx, cancela := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancela()
	c, err := novoCliente(o.url)
	if err != nil {
		return nil, err
	}
	if err := c.entrar(ctx, o.email, o.senha); err != nil {
		return nil, err
	}
	return c.capturar(ctx, func(f string, a ...any) { fmt.Fprintf(saida, f+"\n", a...) })
}

func cmdGravar(args []string, saida io.Writer) error {
	fs := flag.NewFlagSet("gravar", flag.ContinueOnError)
	var api opcoesAPI
	api.registrar(fs, "http://localhost:8091")
	dir := fs.String("dir", "", "diretório da linha de base (obrigatório)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dir == "" {
		return fmt.Errorf("informe -dir")
	}
	arquivos, err := api.capturar(saida)
	if err != nil {
		return err
	}
	if err := gravarLinhaDeBase(*dir, arquivos); err != nil {
		return err
	}
	fmt.Fprintf(saida, "%d arquivos gravados em %s\n", len(arquivos), *dir)
	return nil
}

func cmdComparar(args []string, saida io.Writer) (int, error) {
	fs := flag.NewFlagSet("comparar", flag.ContinueOnError)
	var api opcoesAPI
	api.registrar(fs, "")
	baseDir := fs.String("base", "", "diretório da linha de base (obrigatório)")
	novaDir := fs.String("nova", "", "diretório de uma segunda gravação")
	if err := fs.Parse(args); err != nil {
		return 0, err
	}
	if *baseDir == "" || (*novaDir == "") == (api.url == "") {
		return 0, fmt.Errorf("informe -base e exatamente um entre -nova e -url")
	}
	base, err := lerLinhaDeBase(*baseDir)
	if err != nil {
		return 0, err
	}
	var nova map[string][]byte
	if *novaDir != "" {
		nova, err = lerLinhaDeBase(*novaDir)
	} else {
		nova, err = api.capturar(saida)
	}
	if err != nil {
		return 0, err
	}
	difs := compararConjuntos(base, nova)
	if len(difs) == 0 {
		fmt.Fprintf(saida, "Sem diferenças: %d arquivos da linha de base conferidos.\n", len(base))
		return 0, nil
	}
	for _, d := range difs {
		fmt.Fprintln(saida, d)
	}
	fmt.Fprintf(saida, "\n%d diferença(s) em %d arquivos da linha de base.\n", len(difs), len(base))
	return 1, nil
}
