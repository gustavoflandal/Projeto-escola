// Package config lê a configuração das variáveis de ambiente ALCANCE_*
// (ver .env.exemplo e docs/engenharia/ambiente-de-desenvolvimento.md).
package config

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"strconv"
	"strings"
)

// Config é a configuração completa da aplicação.
type Config struct {
	Ambiente          string
	Porta             int
	BancoURL          string
	URLPublica        string
	CookieSeguro      bool
	ProxiesConfiaveis []string
	WebDir            string
	DirAnexos         string
	SMTPHost          string
	SMTPPorta         int
	SMTPUsuario       string
	SMTPSenha         string
	SMTPRemetente     string
	// AuditoriaSegredo assina a trilha de auditoria (ADR-0018, contrato M7b 7.3): base64 de pelo
	// menos 32 bytes. Fora do desenvolvimento é obrigatório. Nunca vai ao log.
	AuditoriaSegredo []byte
	// AuditoriaSegredoDev indica que o segredo público de desenvolvimento está em uso (sem valor
	// de prova).
	AuditoriaSegredoDev bool
}

// SegredoAuditoriaDesenvolvimento é o segredo fixo e PÚBLICO usado só em desenvolvimento, quando
// ALCANCE_AUDITORIA_SEGREDO não está definida. Tem o mesmo valor de auditoria.SegredoDesenvolvimento
// (conferido por teste).
const SegredoAuditoriaDesenvolvimento = "alcance-desenvolvimento-inseguro"

// TamanhoMinimoSegredoAuditoria é o menor segredo aceito, em bytes.
const TamanhoMinimoSegredoAuditoria = 32

// CarregarArquivoEnv lê um arquivo .env (se existir) sem sobrescrever variáveis já definidas.
func CarregarArquivoEnv(caminho string) error {
	f, err := os.Open(caminho)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		linha := strings.TrimSpace(sc.Text())
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		chave, valor, ok := strings.Cut(linha, "=")
		if !ok {
			continue
		}
		chave = strings.TrimSpace(chave)
		if _, existe := os.LookupEnv(chave); !existe {
			_ = os.Setenv(chave, strings.Trim(strings.TrimSpace(valor), `"`))
		}
	}
	return sc.Err()
}

// Ler monta a configuração e valida o que é obrigatório.
func Ler() (Config, error) {
	c := Config{
		Ambiente:      texto("ALCANCE_AMBIENTE", "desenvolvimento"),
		BancoURL:      os.Getenv("ALCANCE_BANCO_URL"),
		URLPublica:    texto("ALCANCE_URL_PUBLICA", "http://localhost:5180"),
		WebDir:        os.Getenv("ALCANCE_WEB_DIR"),
		DirAnexos:     texto("ALCANCE_DIR_ANEXOS", "./dados/anexos"),
		SMTPHost:      texto("ALCANCE_SMTP_HOST", "localhost"),
		SMTPUsuario:   os.Getenv("ALCANCE_SMTP_USUARIO"),
		SMTPSenha:     os.Getenv("ALCANCE_SMTP_SENHA"),
		SMTPRemetente: texto("ALCANCE_SMTP_REMETENTE", "Alcance <nao-responda@alcance.local>"),
	}
	var err error
	if c.Porta, err = inteiro("ALCANCE_PORTA", 8090); err != nil {
		return c, err
	}
	if c.SMTPPorta, err = inteiro("ALCANCE_SMTP_PORTA", 1030); err != nil {
		return c, err
	}
	if c.CookieSeguro, err = booleano("ALCANCE_COOKIE_SEGURO", c.Ambiente != "desenvolvimento"); err != nil {
		return c, err
	}
	for _, cidr := range strings.Split(os.Getenv("ALCANCE_PROXIES_CONFIAVEIS"), ",") {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}
		if _, err := netip.ParsePrefix(cidr); err != nil {
			return c, fmt.Errorf("ALCANCE_PROXIES_CONFIAVEIS: faixa inválida %q (use CIDR, ex.: 172.18.0.0/16)", cidr)
		}
		c.ProxiesConfiaveis = append(c.ProxiesConfiaveis, cidr)
	}
	switch c.Ambiente {
	case "desenvolvimento", "homologacao", "producao":
	default:
		return c, fmt.Errorf("ALCANCE_AMBIENTE desconhecido %q (use desenvolvimento, homologacao ou producao)", c.Ambiente)
	}
	if c.BancoURL == "" {
		return c, fmt.Errorf("ALCANCE_BANCO_URL é obrigatória")
	}
	if err := lerSegredoAuditoria(&c); err != nil {
		return c, err
	}
	if c.Ambiente != "desenvolvimento" {
		if !c.CookieSeguro {
			return c, fmt.Errorf("fora do desenvolvimento ALCANCE_COOKIE_SEGURO precisa ser true (sessão só sobre HTTPS)")
		}
		if !strings.HasPrefix(os.Getenv("ALCANCE_URL_PUBLICA"), "https://") {
			return c, fmt.Errorf("fora do desenvolvimento ALCANCE_URL_PUBLICA precisa ser definida com https:// (vai nos links de redefinição)")
		}
	}
	return c, nil
}

// lerSegredoAuditoria lê ALCANCE_AUDITORIA_SEGREDO (base64 padrão, pelo menos 32 bytes). Fora do
// desenvolvimento, ausente ou inválida é erro; em desenvolvimento, ausente usa o segredo público.
// O valor lido nunca aparece na mensagem de erro.
func lerSegredoAuditoria(c *Config) error {
	bruto := strings.TrimSpace(os.Getenv("ALCANCE_AUDITORIA_SEGREDO"))
	if bruto == "" {
		if c.Ambiente != "desenvolvimento" {
			return fmt.Errorf("ALCANCE_AUDITORIA_SEGREDO é obrigatória fora do desenvolvimento (base64 de pelo menos 32 bytes)")
		}
		c.AuditoriaSegredo = []byte(SegredoAuditoriaDesenvolvimento)
		c.AuditoriaSegredoDev = true
		return nil
	}
	segredo, err := base64.StdEncoding.DecodeString(bruto)
	if err != nil || len(segredo) < TamanhoMinimoSegredoAuditoria {
		return fmt.Errorf("ALCANCE_AUDITORIA_SEGREDO inválida: use base64 de pelo menos 32 bytes (ex.: openssl rand -base64 32)")
	}
	// O segredo público de desenvolvimento, mesmo informado de propósito, não vale fora do desenvolvimento.
	if string(segredo) == SegredoAuditoriaDesenvolvimento {
		if c.Ambiente != "desenvolvimento" {
			return fmt.Errorf("ALCANCE_AUDITORIA_SEGREDO é o segredo público de desenvolvimento e não vale fora do desenvolvimento; gere um segredo próprio")
		}
		c.AuditoriaSegredoDev = true
	}
	c.AuditoriaSegredo = segredo
	return nil
}

// LerAuditoria lê só o ambiente e o segredo da auditoria, pela mesma regra de Ler. É usada por
// ferramentas de linha de comando (extrator) que não precisam do resto da configuração.
func LerAuditoria() (Config, error) {
	c := Config{Ambiente: texto("ALCANCE_AMBIENTE", "desenvolvimento")}
	switch c.Ambiente {
	case "desenvolvimento", "homologacao", "producao":
	default:
		return c, fmt.Errorf("ALCANCE_AMBIENTE desconhecido %q (use desenvolvimento, homologacao ou producao)", c.Ambiente)
	}
	err := lerSegredoAuditoria(&c)
	return c, err
}

// LogValue impede que segredos apareçam quando a configuração é registrada (slog.LogValuer).
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("ambiente", c.Ambiente), slog.Int("porta", c.Porta),
		slog.String("auditoria_segredo", "[oculto]"), slog.String("smtp_senha", "[oculta]"),
	)
}

// String e GoString também escondem os segredos em %v e %+v.
func (c Config) String() string {
	return fmt.Sprintf("config.Config{ambiente=%s porta=%d}", c.Ambiente, c.Porta)
}
func (c Config) GoString() string { return c.String() }

func texto(chave, padrao string) string {
	if v := os.Getenv(chave); v != "" {
		return v
	}
	return padrao
}

func inteiro(chave string, padrao int) (int, error) {
	v := os.Getenv(chave)
	if v == "" {
		return padrao, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s deve ser número: %w", chave, err)
	}
	return n, nil
}

func booleano(chave string, padrao bool) (bool, error) {
	v := os.Getenv(chave)
	if v == "" {
		return padrao, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s deve ser true ou false: %w", chave, err)
	}
	return b, nil
}
