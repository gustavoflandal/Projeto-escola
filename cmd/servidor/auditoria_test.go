package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"alcance/internal/aplicacao"
	"alcance/internal/config"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/auditoria"
	"alcance/internal/testebanco"
)

var segredoA = []byte("segredo-A-de-teste-0123456789abcdef")
var segredoB = []byte("segredo-B-de-teste-0123456789abcdef")

func logDescartado() *slog.Logger { return slog.New(slog.NewJSONHandler(io.Discard, nil)) }

// selarUmRegistro grava um registro obrigatório com o segredo dado e roda uma passada do selador.
func selarUmRegistro(t *testing.T, b *repositorio.Banco, segredo []byte) {
	t.Helper()
	cfg := config.Config{AuditoriaSegredo: segredo}
	motor, selador, _, _, err := motorDeAuditoria(cfg, b, logDescartado())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = motor.Encerrar(context.Background()) }()
	reg := dominio.RegistroAuditoria{Tela: "chamada.dia", Acao: dominio.AcaoAlteracao, Entidade: "chamada",
		ValorNovo: map[string]any{"presenca": "P"}}
	if err := motor.GravarSincrono(context.Background(), reg); err != nil {
		t.Fatal(err)
	}
	if err := selador.Passada(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestConferirSegredoDaCadeia(t *testing.T) {
	b := testebanco.Novo(t)
	ctx := context.Background()
	var saida bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&saida, nil))

	t.Run("CT-M7b cadeia ainda não selada aceita qualquer segredo", func(t *testing.T) {
		if err := aplicacao.ConferirSegredo(ctx, "producao", segredoB, b.Repos(), log); err != nil {
			t.Fatalf("sem cabeça não há o que comparar: %v", err)
		}
	})
	selarUmRegistro(t, b, segredoA)
	t.Run("CT-M7b o mesmo segredo passa", func(t *testing.T) {
		if err := aplicacao.ConferirSegredo(ctx, "producao", segredoA, b.Repos(), log); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("CT-M7b um segredo diferente do que selou impede a partida fora do desenvolvimento", func(t *testing.T) {
		for _, amb := range []string{"producao", "homologacao"} {
			err := aplicacao.ConferirSegredo(ctx, amb, segredoB, b.Repos(), log)
			if !errors.Is(err, aplicacao.ErrSegredoDiferente) {
				t.Errorf("%s: esperava aplicacao.ErrSegredoDiferente, veio %v", amb, err)
			}
		}
		if !strings.Contains(aplicacao.ErrSegredoDiferente.Error(), "o segredo da auditoria não é o mesmo que selou a trilha; restaure o segredo correto") {
			t.Errorf("mensagem do contrato 7.3 alterada: %v", aplicacao.ErrSegredoDiferente)
		}
	})
	t.Run("CT-M7b em desenvolvimento só avisa", func(t *testing.T) {
		saida.Reset()
		if err := aplicacao.ConferirSegredo(ctx, "desenvolvimento", segredoB, b.Repos(), log); err != nil {
			t.Fatalf("desenvolvimento não recusa: %v", err)
		}
		if !strings.Contains(saida.String(), "não é o que selou a trilha") {
			t.Errorf("faltou o aviso: %s", saida.String())
		}
		if strings.Contains(saida.String(), string(segredoB)) {
			t.Error("o segredo não pode ir ao log")
		}
	})
}

// A parada ordenada esvazia a fila e sela tudo antes de terminar (P5 do contrato).
func TestParadaOrdenadaGravaAFila(t *testing.T) {
	b := testebanco.Novo(t)
	ctx := context.Background()
	log := logDescartado()
	cfg := config.Config{AuditoriaSegredo: segredoA}
	motor, selador, _, _, err := motorDeAuditoria(cfg, b, log)
	if err != nil {
		t.Fatal(err)
	}
	selCtx, pararSelador := context.WithCancel(context.Background())
	selFeito := make(chan struct{})
	go func() {
		defer close(selFeito)
		selador.Executar(selCtx)
	}()
	retFeito := make(chan struct{})
	close(retFeito)

	const n = 321
	for i := 0; i < n; i++ {
		motor.Enfileirar(dominio.RegistroAuditoria{Tela: "alunos", Acao: dominio.AcaoAcesso, Entidade: "turma",
			Navegador: "teste"})
	}
	inicio := time.Now()
	if err := pararOrdenado(log, &http.Server{}, motor, selador, func() {}, retFeito, pararSelador, selFeito); err != nil {
		t.Fatalf("parada: %v", err)
	}
	if d := time.Since(inicio); d > prazoDesligamento {
		t.Errorf("a parada levou %v, mais que os %v do contrato", d, prazoDesligamento)
	}
	var total, selados int
	if err := b.Pool.QueryRow(ctx, `SELECT count(*), count(selada_em) FROM auditoria WHERE tela = 'alunos' AND acao = 'acesso'`).Scan(&total, &selados); err != nil {
		t.Fatal(err)
	}
	if total != n || selados != n {
		t.Fatalf("gravados %d e selados %d de %d enfileirados", total, selados, n)
	}
	select {
	case <-selFeito:
	default:
		t.Error("o laço do selador deveria ter terminado")
	}
}

func TestPrazosDaParadaCabemEmVinteECincoSegundos(t *testing.T) {
	// HTTP + fila (prazo e a folga de 5 s que Encerrar pode passar) + selador.
	if pior := prazoHTTP + prazoFila + 5*time.Second + prazoSelador; pior > prazoDesligamento {
		t.Errorf("pior caso %v passa de %v", pior, prazoDesligamento)
	}
}

func TestSubcomandoDeVerificacao(t *testing.T) {
	b := testebanco.Novo(t)
	ctx := context.Background()
	selarUmRegistro(t, b, segredoA)
	todas := []dominio.Cadeia{dominio.CadeiaPermanente, dominio.CadeiaAcesso}

	t.Run("CT-M7b trilha íntegra: saída 0 e as duas cadeias no texto", func(t *testing.T) {
		var out bytes.Buffer
		codigo, err := verificarCadeias(ctx, &out, segredoA, false, b.Repos(), todas, false)
		if err != nil || codigo != saidaIntegra {
			t.Fatalf("código %d, erro %v\n%s", codigo, err, out.String())
		}
		for _, quer := range []string{"Cadeia permanente: ÍNTEGRA", "Cadeia acesso: ÍNTEGRA", "marca atual"} {
			if !strings.Contains(out.String(), quer) {
				t.Errorf("faltou %q em:\n%s", quer, out.String())
			}
		}
		if strings.Index(out.String(), "permanente") > strings.Index(out.String(), "Cadeia acesso") {
			t.Error("a cadeia permanente vem primeiro")
		}
	})
	t.Run("CT-M7b com o segredo de desenvolvimento avisa que não tem valor de prova", func(t *testing.T) {
		var out bytes.Buffer
		if _, err := verificarCadeias(ctx, &out, segredoA, true, b.Repos(), todas, false); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "não tem valor de prova") || !strings.Contains(out.String(), "ATENÇÃO") {
			t.Errorf("faltou o aviso:\n%s", out.String())
		}
	})
	t.Run("CT-M7b --cadeia verifica só a pedida e --json imprime o objeto", func(t *testing.T) {
		var out bytes.Buffer
		codigo, err := verificarCadeias(ctx, &out, segredoA, false, b.Repos(), []dominio.Cadeia{dominio.CadeiaAcesso}, true)
		if err != nil || codigo != saidaIntegra {
			t.Fatalf("código %d, erro %v", codigo, err)
		}
		var v auditoria.Verificacao
		if err := json.Unmarshal(out.Bytes(), &v); err != nil {
			t.Fatalf("JSON inválido: %v\n%s", err, out.String())
		}
		if len(v.Cadeias) != 1 || v.Cadeias[0].Cadeia != "acesso" || v.Cadeias[0].Situacao != "integra" {
			t.Errorf("resultado: %+v", v.Cadeias)
		}
	})
	t.Run("CT-M7b segredo errado: a trilha aparece quebrada, saída 1", func(t *testing.T) {
		var out bytes.Buffer
		codigo, err := verificarCadeias(ctx, &out, segredoB, false, b.Repos(), todas, true)
		if err != nil || codigo != saidaQuebrada {
			t.Fatalf("código %d, erro %v\n%s", codigo, err, out.String())
		}
	})
	t.Run("CT-M7b adulteração: saída 1, com a quebra no texto", func(t *testing.T) {
		tx, err := b.Pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		for _, sql := range []string{
			`ALTER TABLE auditoria DISABLE TRIGGER USER`,
			`UPDATE auditoria SET valor_novo = '{"presenca": "F"}' WHERE entidade = 'chamada'`,
			`ALTER TABLE auditoria ENABLE TRIGGER USER`,
		} {
			if _, err := tx.Exec(ctx, sql); err != nil {
				t.Fatalf("%s: %v", sql, err)
			}
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		codigo, err := verificarCadeias(ctx, &out, segredoA, false, b.Repos(), todas, false)
		if err != nil || codigo != saidaQuebrada {
			t.Fatalf("código %d, erro %v\n%s", codigo, err, out.String())
		}
		if !strings.Contains(out.String(), "QUEBRA ENCONTRADA") || !strings.Contains(out.String(), "CONTEUDO_ALTERADO") {
			t.Errorf("faltou a quebra:\n%s", out.String())
		}
	})
}

func TestAuditoriaVerificarRecusaCadeiaDesconhecida(t *testing.T) {
	err := auditoriaVerificar(config.Config{}, logDescartado(), []string{"--cadeia", "outra"})
	var es *erroSaida
	if !errors.As(err, &es) || es.codigo != saidaErro {
		t.Fatalf("esperava saída 2, veio %v", err)
	}
}

// M1: criar-admin confere o segredo antes de criar o motor e de gravar qualquer coisa.
func TestCriarAdminConfereOSegredo(t *testing.T) {
	b, url := testebanco.NovoComURL(t)
	selarUmRegistro(t, b, segredoA)
	cfg := config.Config{Ambiente: "producao", BancoURL: url, AuditoriaSegredo: segredoB}
	if err := criarAdmin(cfg, logDescartado(), "Fulana", "fulana@escola.br"); !errors.Is(err, aplicacao.ErrSegredoDiferente) {
		t.Fatalf("esperava aplicacao.ErrSegredoDiferente, veio %v", err)
	}
	var n int
	if err := b.Pool.QueryRow(context.Background(), `SELECT count(*) FROM usuario WHERE email = 'fulana@escola.br'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("o administrador não pode ser criado (n=%d, err=%v)", n, err)
	}
}

// M9: pedir ajuda não é erro.
func TestAuditoriaVerificarAjudaSaiComZero(t *testing.T) {
	if err := auditoriaVerificar(config.Config{}, logDescartado(), []string{"-h"}); err != nil {
		t.Fatalf("-h deve sair com 0, veio %v", err)
	}
}

// M-3: erro de configuração em auditoria-verificar sai com 2 (erro), não com 1 (quebrada).
func TestAuditoriaVerificarErroDeConfiguracaoSaiComDois(t *testing.T) {
	t.Setenv("ALCANCE_BANCO_URL", "postgres://x")
	t.Setenv("ALCANCE_AMBIENTE", "inexistente")
	err := executar([]string{"auditoria-verificar"}, logDescartado())
	var es *erroSaida
	if !errors.As(err, &es) || es.codigo != saidaErro {
		t.Fatalf("CT-M7b esperava saída 2, veio %v", err)
	}
	// Outros comandos mantêm o código 1.
	err = executar([]string{"servir"}, logDescartado())
	if err == nil || errors.As(err, &es) {
		t.Fatalf("servir com configuração inválida deve devolver erro comum, veio %v", err)
	}
}
