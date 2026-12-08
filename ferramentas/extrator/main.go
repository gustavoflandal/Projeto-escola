// Comando extrator — ferramenta de migração da planilha de 2026 para o Alcance.
//
// Uso:
//
//	extrator ler      --planilha <xlsx> --saida carga.json [--relatorio inconsistencias.md] [--escola "Nome"]
//	extrator anonimizar --entrada carga.json --saida carga-anon.json
//	extrator carregar   --entrada carga.json --banco <dsn>   (exige ALCANCE_AUDITORIA_SEGREDO fora do desenvolvimento)
//	extrator conferir   --entrada carga.json --banco <dsn> [--relatorio conferencia.md]
//
// Documentação: docs/arquitetura/marcos/m6-migracao-aceite.md
// Dados de menores: carga.json (real) nunca entra no Git. Use anonimizar primeiro.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"alcance/internal/aplicacao"
	"alcance/internal/config"
	"alcance/internal/repositorio"
)

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("subcomando obrigatório: ler | anonimizar | carregar | conferir")
	}

	switch args[0] {
	case "ler":
		return cmdLer(args[1:])
	case "anonimizar":
		return cmdAnonimizar(args[1:])
	case "carregar":
		return cmdCarregar(args[1:])
	case "conferir":
		return cmdConferir(args[1:])
	default:
		return fmt.Errorf("subcomando desconhecido: %q\nUse: ler | anonimizar | carregar | conferir", args[0])
	}
}

// ─── ler ─────────────────────────────────────────────────────────────────────

func cmdLer(args []string) error {
	fs := flag.NewFlagSet("ler", flag.ContinueOnError)
	planilha := fs.String("planilha", "", "caminho para o arquivo .xlsx (obrigatório)")
	saida := fs.String("saida", "carga.json", "arquivo de saída JSON")
	relatorio := fs.String("relatorio", "inconsistencias.md", "relatório de inconsistências")
	escola := fs.String("escola", "Escola", "nome da escola para o JSON de saída")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *planilha == "" {
		return fmt.Errorf("--planilha é obrigatório")
	}

	// Abrir o arquivo de relatório de inconsistências.
	relFile, err := os.Create(*relatorio)
	if err != nil {
		return fmt.Errorf("criar relatório %s: %w", *relatorio, err)
	}
	defer relFile.Close()

	fmt.Printf("Lendo planilha: %s\n", *planilha)
	carga, incons, err := Ler(*planilha, *escola, os.Stdout)
	if err != nil {
		return fmt.Errorf("ler planilha: %w", err)
	}

	// Escrever JSON de saída.
	if err := escreverJSON(carga, *saida); err != nil {
		return err
	}

	// Escrever relatório de inconsistências.
	escreverRelatorioInconsistencias(relFile, incons, carga)

	// Resumo.
	fmt.Printf("Resultado:\n")
	fmt.Printf("  Alunos:       %d\n", len(carga.Alunos))
	fmt.Printf("  Dias letivos: %d\n", len(carga.DiasLetivos))
	fmt.Printf("  Chamadas:     %d\n", len(carga.Chamadas))
	fmt.Printf("  Disciplinas:  %d blocos\n", len(carga.Disciplinas))
	totalObj := 0
	for _, d := range carga.Disciplinas {
		totalObj += len(d.Objetivos)
	}
	fmt.Printf("  Objetivos:    %d\n", totalObj)
	fmt.Printf("  Conteúdos:    %d\n", len(carga.Conteudos))
	fmt.Printf("  Inconsistências: %d → %s\n", len(incons), *relatorio)
	fmt.Printf("  JSON gerado:  %s\n", *saida)

	return nil
}

// ─── anonimizar ──────────────────────────────────────────────────────────────

func cmdAnonimizar(args []string) error {
	fs := flag.NewFlagSet("anonimizar", flag.ContinueOnError)
	entrada := fs.String("entrada", "carga.json", "carga.json com dados reais")
	saida := fs.String("saida", "carga-anon.json", "saída anonimizada")
	if err := fs.Parse(args); err != nil {
		return err
	}

	carga, err := lerJSON(*entrada)
	if err != nil {
		return err
	}

	anon := Anonimizar(carga)

	if err := escreverJSON(anon, *saida); err != nil {
		return err
	}

	fmt.Printf("Anonimizado: %d alunos → A01…A%02d\n", len(anon.Alunos), len(anon.Alunos))
	fmt.Printf("Saída: %s\n", *saida)
	return nil
}

// ─── carregar ────────────────────────────────────────────────────────────────

func cmdCarregar(args []string) error {
	fs := flag.NewFlagSet("carregar", flag.ContinueOnError)
	entrada := fs.String("entrada", "carga.json", "arquivo de carga gerado por `ler`")
	banco := fs.String("banco", "", "DSN PostgreSQL (obrigatório)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *banco == "" {
		return fmt.Errorf("--banco é obrigatório (ex.: postgres://user:pass@host:5432/db)")
	}

	carga, err := lerJSON(*entrada)
	if err != nil {
		return err
	}

	bruto, err := os.ReadFile(*entrada)
	if err != nil {
		return fmt.Errorf("ler %s: %w", *entrada, err)
	}
	soma := sha256.Sum256(bruto)

	// Mesma regra do servidor: ALCANCE_AMBIENTE e ALCANCE_AUDITORIA_SEGREDO. Fora do
	// desenvolvimento o segredo é obrigatório; o segredo público só vale em desenvolvimento.
	// O .env é lido como no servidor, para o segredo certo valer na máquina do operador.
	if err := config.CarregarArquivoEnv(".env"); err != nil {
		return fmt.Errorf("ler .env: %w", err)
	}
	cfg, err := config.LerAuditoria()
	if err != nil {
		return err
	}
	ctx := context.Background()
	bd, err := repositorio.Conectar(ctx, *banco)
	if err != nil {
		return err
	}
	defer bd.Fechar()
	motor, err := abrirMotorDaCarga(ctx, cfg.AuditoriaSegredo, bd)
	if err != nil {
		return err
	}
	defer func() {
		fim, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		_ = motor.Motor.Encerrar(fim)
	}()
	if cfg.AuditoriaSegredoDev {
		fmt.Fprintln(os.Stderr, "aviso: segredo de desenvolvimento em uso; a trilha desta carga não tem valor de prova")
	}

	fmt.Printf("Carregando %s no banco...\n", *entrada)
	if err := Carregar(ctx, carga, *banco, AuditoriaCarga{Preparador: motor.Motor, SHA256: hex.EncodeToString(soma[:])}); err != nil {
		return fmt.Errorf("carga falhou: %w", err)
	}

	fmt.Println("Carga concluída com sucesso.")
	return nil
}

// abrirMotorDaCarga confere o segredo contra a cabeça da cadeia e só então cria o motor. Diferente
// do servidor, recusa a diferença em qualquer ambiente: uma carga assinada com o segredo errado
// ficaria como CONTEUDO_ALTERADO para sempre (contrato M7b, 7.3).
func abrirMotorDaCarga(ctx context.Context, segredo []byte, bd *repositorio.Banco) (*aplicacao.MotorReal, error) {
	if err := aplicacao.ConferirSegredo(ctx, "producao", segredo, bd.Repos(), nil); err != nil {
		return nil, fmt.Errorf("carga recusada: %w", err)
	}
	return aplicacao.NovoMotorReal(segredo, bd, nil)
}

// ─── conferir ────────────────────────────────────────────────────────────────

func cmdConferir(args []string) error {
	fs := flag.NewFlagSet("conferir", flag.ContinueOnError)
	entrada := fs.String("entrada", "carga.json", "arquivo de carga gerado por `ler`")
	banco := fs.String("banco", "", "DSN PostgreSQL (obrigatório)")
	relatorio := fs.String("relatorio", "conferencia.md", "relatório de conferência")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *banco == "" {
		return fmt.Errorf("--banco é obrigatório")
	}

	carga, err := lerJSON(*entrada)
	if err != nil {
		return err
	}

	relFile, err := os.Create(*relatorio)
	if err != nil {
		return fmt.Errorf("criar relatório %s: %w", *relatorio, err)
	}
	defer relFile.Close()

	ctx := context.Background()
	// Escrever relatório no arquivo e também no stdout para acompanhamento.
	w := io.MultiWriter(os.Stdout, relFile)

	res, err := Conferir(ctx, carga, *banco, w)
	if err != nil {
		return fmt.Errorf("conferência falhou: %w", err)
	}

	fmt.Printf("\nResumo:\n")
	fmt.Printf("  Iguais:       %d (esperado: 119)\n", len(res.Iguais))
	fmt.Printf("  — esperado:   %d (esperado: 25)\n", len(res.DashEsperado))
	fmt.Printf("  Divergências: %d (esperado: 0)\n", len(res.Divergencias))

	if len(res.Divergencias) > 0 {
		return fmt.Errorf("conferência REPROVADA: %d divergência(s) não prevista(s) — carga bloqueada", len(res.Divergencias))
	}
	fmt.Println("Conferência aprovada.")
	return nil
}

// ─── Utilitários ─────────────────────────────────────────────────────────────

func lerJSON(caminho string) (CargaJSON, error) {
	data, err := os.ReadFile(caminho)
	if err != nil {
		return CargaJSON{}, fmt.Errorf("ler %s: %w", caminho, err)
	}
	var carga CargaJSON
	if err := json.Unmarshal(data, &carga); err != nil {
		return CargaJSON{}, fmt.Errorf("parsear JSON %s: %w", caminho, err)
	}
	return carga, nil
}

func escreverJSON(v any, caminho string) error {
	f, err := os.Create(caminho)
	if err != nil {
		return fmt.Errorf("criar %s: %w", caminho, err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("escrever JSON em %s: %w", caminho, err)
	}
	return nil
}

func escreverRelatorioInconsistencias(w io.Writer, incons []Inconsistencia, carga CargaJSON) {
	fmt.Fprintf(w, "# Relatório de Inconsistências — %s %d\n\n", carga.Turma.Nome, carga.Escola.AnoLetivo)
	fmt.Fprintf(w, "Total: %d inconsistência(s)\n\n", len(incons))

	if len(incons) == 0 {
		fmt.Fprintln(w, "_Nenhuma inconsistência encontrada._")
		return
	}

	// Agrupar por tipo.
	grupos := map[string][]Inconsistencia{}
	var ordem []string
	for _, inc := range incons {
		if _, ok := grupos[inc.Tipo]; !ok {
			ordem = append(ordem, inc.Tipo)
		}
		grupos[inc.Tipo] = append(grupos[inc.Tipo], inc)
	}

	for _, tipo := range ordem {
		grupo := grupos[tipo]
		fmt.Fprintf(w, "## %s (%d)\n\n", strings.Title(strings.ReplaceAll(tipo, "_", " ")), len(grupo))
		fmt.Fprintln(w, "| Planilha | Célula | Detalhe | Valor |")
		fmt.Fprintln(w, "|---|---|---|---|")
		for _, inc := range grupo {
			fmt.Fprintf(w, "| %s | %s | %s | %s |\n", inc.Planilha, inc.Celula, inc.Detalhe, inc.Valor)
		}
		fmt.Fprintln(w)
	}
}
