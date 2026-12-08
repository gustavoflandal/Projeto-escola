package config

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// segredoValido é o base64 de 32 bytes (CT do contrato M7b 7.3).
var segredoValido = base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))

func limparAmbiente(t *testing.T) {
	for _, k := range []string{"ALCANCE_AMBIENTE", "ALCANCE_BANCO_URL", "ALCANCE_PORTA", "ALCANCE_COOKIE_SEGURO",
		"ALCANCE_PROXIES_CONFIAVEIS", "ALCANCE_AUDITORIA_SEGREDO", "ALCANCE_URL_PUBLICA", "ALCANCE_SMTP_PORTA", "ALCANCE_TESTE_ENV"} {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}
}

func TestLer(t *testing.T) {
	casos := []struct {
		nome  string
		env   map[string]string
		falha bool
	}{
		{"banco obrigatório", map[string]string{}, true},
		{"padrões de desenvolvimento", map[string]string{"ALCANCE_BANCO_URL": "postgres://x"}, false},
		{"produção sem cookie seguro é recusada", map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_AMBIENTE": "producao", "ALCANCE_COOKIE_SEGURO": "false", "ALCANCE_URL_PUBLICA": "https://a.b"}, true},
		{"produção liga cookie seguro por padrão", map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_AMBIENTE": "producao", "ALCANCE_URL_PUBLICA": "https://a.b", "ALCANCE_AUDITORIA_SEGREDO": segredoValido}, false},
		{"produção exige URL pública https", map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_AMBIENTE": "producao", "ALCANCE_URL_PUBLICA": "http://a.b"}, true},
		{"produção sem URL pública", map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_AMBIENTE": "producao"}, true},
		{"ambiente desconhecido", map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_AMBIENTE": "prod"}, true},
		{"faixa de proxy inválida", map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_PROXIES_CONFIAVEIS": "10.0.0.1"}, true},
		{"faixas de proxy válidas", map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_PROXIES_CONFIAVEIS": "172.18.0.0/16, fd00::/8"}, false},
		{"porta inválida", map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_PORTA": "abc"}, true},
		{"booleano inválido", map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_COOKIE_SEGURO": "talvez"}, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			limparAmbiente(t)
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			cfg, err := Ler()
			if c.falha != (err != nil) {
				t.Fatalf("falha esperada=%v, erro=%v", c.falha, err)
			}
			if err == nil && cfg.Ambiente == "producao" && !cfg.CookieSeguro {
				t.Error("produção deveria ter cookie seguro")
			}
			if err == nil && cfg.Ambiente == "desenvolvimento" && (cfg.Porta != 8090 || cfg.CookieSeguro) {
				t.Errorf("padrões inesperados: %+v", cfg)
			}
		})
	}
}

func TestCarregarArquivoEnv(t *testing.T) {
	limparAmbiente(t)
	t.Setenv("ALCANCE_PORTA", "9999")
	arq := filepath.Join(t.TempDir(), ".env")
	_ = os.WriteFile(arq, []byte("# comentário\nALCANCE_PORTA=1234\nALCANCE_TESTE_ENV=\"valor\"\nlinha-sem-igual\n"), 0o600)
	if err := CarregarArquivoEnv(arq); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("ALCANCE_PORTA") != "9999" {
		t.Error("variável já definida não pode ser sobrescrita pelo .env")
	}
	if os.Getenv("ALCANCE_TESTE_ENV") != "valor" {
		t.Error("variável do .env não foi carregada (ou aspas não removidas)")
	}
	if err := CarregarArquivoEnv(filepath.Join(t.TempDir(), "nao-existe")); err != nil {
		t.Error("arquivo ausente não é erro")
	}
}

func TestSegredoDaAuditoria(t *testing.T) {
	base := map[string]string{"ALCANCE_BANCO_URL": "postgres://x"}
	producao := map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_AMBIENTE": "producao", "ALCANCE_URL_PUBLICA": "https://a.b"}
	curto := base64.StdEncoding.EncodeToString([]byte("curto"))
	casos := []struct {
		nome    string
		env     map[string]string
		segredo string
		falha   bool
		dev     bool
	}{
		{"CT-M7b desenvolvimento sem variável usa o segredo público", base, "", false, true},
		{"CT-M7b produção sem variável falha na partida", producao, "", true, false},
		{"CT-M7b homologação sem variável falha na partida", map[string]string{"ALCANCE_BANCO_URL": "postgres://x", "ALCANCE_AMBIENTE": "homologacao", "ALCANCE_URL_PUBLICA": "https://a.b"}, "", true, false},
		{"CT-M7b produção com segredo curto falha", producao, curto, true, false},
		{"CT-M7b produção com base64 inválido falha", producao, "isto não é base64!", true, false},
		{"CT-M7b desenvolvimento com segredo curto falha", base, curto, true, false},
		{"CT-M7b produção com 32 bytes passa", producao, segredoValido, false, false},
		{"CT-M7b desenvolvimento com segredo próprio não é o de desenvolvimento", base, segredoValido, false, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			limparAmbiente(t)
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			if c.segredo != "" {
				t.Setenv("ALCANCE_AUDITORIA_SEGREDO", c.segredo)
			}
			cfg, err := Ler()
			if c.falha != (err != nil) {
				t.Fatalf("falha esperada=%v, erro=%v", c.falha, err)
			}
			if err != nil {
				if !strings.Contains(err.Error(), "ALCANCE_AUDITORIA_SEGREDO") {
					t.Errorf("a mensagem deve nomear a variável: %v", err)
				}
				if c.segredo != "" && strings.Contains(err.Error(), c.segredo) {
					t.Error("o valor do segredo não pode aparecer na mensagem")
				}
				return
			}
			if cfg.AuditoriaSegredoDev != c.dev {
				t.Errorf("AuditoriaSegredoDev = %v, esperado %v", cfg.AuditoriaSegredoDev, c.dev)
			}
			if len(cfg.AuditoriaSegredo) < TamanhoMinimoSegredoAuditoria {
				t.Errorf("segredo com %d bytes", len(cfg.AuditoriaSegredo))
			}
		})
	}
}

func TestSegredoPublicoNaoVale_ForaDoDesenvolvimento(t *testing.T) {
	publico := base64.StdEncoding.EncodeToString([]byte(SegredoAuditoriaDesenvolvimento))
	for _, amb := range []string{"producao", "homologacao"} {
		t.Run("CT-M7b "+amb+" com o base64 do segredo de desenvolvimento falha na partida", func(t *testing.T) {
			limparAmbiente(t)
			t.Setenv("ALCANCE_BANCO_URL", "postgres://x")
			t.Setenv("ALCANCE_AMBIENTE", amb)
			t.Setenv("ALCANCE_URL_PUBLICA", "https://a.b")
			t.Setenv("ALCANCE_AUDITORIA_SEGREDO", publico)
			if _, err := Ler(); err == nil || !strings.Contains(err.Error(), "segredo público de desenvolvimento") {
				t.Fatalf("esperava recusa do segredo público, veio %v", err)
			}
		})
	}
	t.Run("CT-M7b em desenvolvimento o mesmo valor vale e conta como segredo de desenvolvimento", func(t *testing.T) {
		limparAmbiente(t)
		t.Setenv("ALCANCE_BANCO_URL", "postgres://x")
		t.Setenv("ALCANCE_AUDITORIA_SEGREDO", publico)
		cfg, err := Ler()
		if err != nil || !cfg.AuditoriaSegredoDev {
			t.Fatalf("err=%v dev=%v", err, cfg.AuditoriaSegredoDev)
		}
	})
}

func TestLerAuditoria(t *testing.T) {
	limparAmbiente(t)
	if c, err := LerAuditoria(); err != nil || !c.AuditoriaSegredoDev || c.Ambiente != "desenvolvimento" {
		t.Fatalf("desenvolvimento sem variável: %+v %v", c, err)
	}
	t.Setenv("ALCANCE_AMBIENTE", "producao")
	if _, err := LerAuditoria(); err == nil {
		t.Error("produção sem segredo deve falhar")
	}
	t.Setenv("ALCANCE_AUDITORIA_SEGREDO", segredoValido)
	if c, err := LerAuditoria(); err != nil || c.AuditoriaSegredoDev || len(c.AuditoriaSegredo) != 32 {
		t.Fatalf("produção com segredo: %+v %v", c, err)
	}
	t.Setenv("ALCANCE_AMBIENTE", "prod")
	if _, err := LerAuditoria(); err == nil {
		t.Error("ambiente desconhecido deve falhar")
	}
}

func TestConfigNaoRevelaSegredos(t *testing.T) {
	c := Config{Ambiente: "producao", AuditoriaSegredo: []byte("SEGREDO-QUE-NAO-PODE-VAZAR-0123456"), SMTPSenha: "senha-smtp-secreta"}
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("config", "cfg", c)
	saida := buf.String() + fmt.Sprintf("%v|%+v|%#v", c, c, c)
	for _, proibido := range []string{"SEGREDO-QUE-NAO-PODE", "senha-smtp-secreta", "U0VHUkVETw"} {
		if strings.Contains(saida, proibido) {
			t.Errorf("a configuração vazou %q: %s", proibido, saida)
		}
	}
}
