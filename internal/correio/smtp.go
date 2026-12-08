// Package correio envia e-mails por SMTP genérico (D-17): funciona com o
// e-mail da escola, serviços como SES ou, em desenvolvimento, o Mailpit.
package correio

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// SMTP é a configuração do servidor de saída.
type SMTP struct {
	Host      string
	Porta     int
	Usuario   string
	Senha     string
	Remetente string // ex.: "Alcance <nao-responda@escola.br>"
}

var errSemTLS = errors.New("o servidor SMTP não oferece STARTTLS; envio recusado fora de localhost")

// local informa se o servidor está nesta máquina (Mailpit em desenvolvimento).
func (c SMTP) local() bool {
	if c.Host == "localhost" {
		return true
	}
	ip := net.ParseIP(c.Host)
	return ip != nil && ip.IsLoopback()
}

// Enviar envia uma mensagem de texto simples em UTF-8. Fora de localhost,
// exige STARTTLS: links de redefinição de senha não trafegam em claro.
func (c SMTP) Enviar(ctx context.Context, para, assunto, corpo string) error {
	de, err := mail.ParseAddress(c.Remetente)
	if err != nil {
		return fmt.Errorf("remetente inválido: %w", err)
	}
	destino, err := mail.ParseAddress(para)
	if err != nil {
		return errors.New("destinatário inválido")
	}
	var msg strings.Builder
	msg.WriteString("From: " + de.String() + "\r\n")
	msg.WriteString("To: " + destino.String() + "\r\n")
	msg.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", assunto) + "\r\n")
	msg.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	msg.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	msg.WriteString(strings.ReplaceAll(corpo, "\n", "\r\n"))

	d := net.Dialer{Timeout: 15 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(c.Host, strconv.Itoa(c.Porta)))
	if err != nil {
		return fmt.Errorf("conectar ao SMTP: %w", err)
	}
	cli, err := smtp.NewClient(conn, c.Host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("iniciar SMTP: %w", err)
	}
	defer cli.Close()

	if ok, _ := cli.Extension("STARTTLS"); ok {
		if err := cli.StartTLS(&tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("STARTTLS: %w", err)
		}
	} else if !c.local() {
		return errSemTLS
	}
	if c.Usuario != "" {
		if err := cli.Auth(smtp.PlainAuth("", c.Usuario, c.Senha, c.Host)); err != nil {
			return fmt.Errorf("autenticar no SMTP: %w", err)
		}
	}
	if err := cli.Mail(de.Address); err != nil {
		return fmt.Errorf("MAIL FROM: %w", err)
	}
	if err := cli.Rcpt(destino.Address); err != nil {
		return fmt.Errorf("RCPT TO: %w", err)
	}
	w, err := cli.Data()
	if err != nil {
		return fmt.Errorf("DATA: %w", err)
	}
	if _, err := w.Write([]byte(msg.String())); err != nil {
		return fmt.Errorf("escrever mensagem: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("concluir mensagem: %w", err)
	}
	return cli.Quit()
}

var reEmail = regexp.MustCompile(`[^\s<>"'@]+@[^\s<>"']+`)

// semEnderecos remove endereços de e-mail de uma mensagem de erro antes de
// registrá-la no log (servidores SMTP costumam repetir o destinatário).
func semEnderecos(s string) string {
	return reEmail.ReplaceAllString(s, "<e-mail>")
}
