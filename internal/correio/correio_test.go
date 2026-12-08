package correio

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

// servidorFalso é um SMTP mínimo, sem STARTTLS, que guarda o que recebeu.
func servidorFalso(t *testing.T) (endereco string, recebido chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	recebido = make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		escrever := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		escrever("220 falso")
		var dados strings.Builder
		emDados := false
		for {
			linha, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if emDados {
				if linha == ".\r\n" {
					emDados = false
					recebido <- dados.String()
					escrever("250 ok")
					continue
				}
				dados.WriteString(linha)
				continue
			}
			switch cmd := strings.ToUpper(strings.TrimSpace(linha)); {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				escrever("250 falso")
			case cmd == "DATA":
				emDados = true
				escrever("354 envie")
			case cmd == "QUIT":
				escrever("221 tchau")
				return
			default:
				escrever("250 ok")
			}
		}
	}()
	return ln.Addr().String(), recebido
}

func TestEnviarLocalSemTLS(t *testing.T) {
	end, recebido := servidorFalso(t)
	host, porta, _ := net.SplitHostPort(end)
	n := 0
	for _, c := range porta {
		n = n*10 + int(c-'0')
	}
	c := SMTP{Host: host, Porta: n, Remetente: "Alcance <nao-responda@alcance.local>"}
	if err := c.Enviar(context.Background(), "prof@escola.br", "Redefinição de senha", "linha 1\nlinha 2"); err != nil {
		t.Fatal(err)
	}
	select {
	case msg := <-recebido:
		for _, esperado := range []string{"To: <prof@escola.br>", "Subject: =?utf-8?q?Redefini=C3=A7=C3=A3o_de_senha?=", "linha 1\r\nlinha 2", "charset=utf-8"} {
			if !strings.Contains(msg, esperado) {
				t.Errorf("mensagem sem %q:\n%s", esperado, msg)
			}
		}
	case <-time.After(5 * time.Second):
		t.Fatal("o servidor falso não recebeu a mensagem")
	}
}

func TestRemotoExigeTLS(t *testing.T) {
	if (SMTP{Host: "smtp.escola.br"}).local() {
		t.Fatal("host remoto não é local")
	}
	if !(SMTP{Host: "127.0.0.1"}).local() || !(SMTP{Host: "localhost"}).local() || !(SMTP{Host: "::1"}).local() {
		t.Fatal("loopback deveria ser local")
	}
}

func TestEnderecosInvalidos(t *testing.T) {
	c := SMTP{Host: "127.0.0.1", Porta: 1, Remetente: "sem formato"}
	if err := c.Enviar(context.Background(), "a@b.c", "x", "y"); err == nil {
		t.Error("remetente inválido deveria falhar")
	}
	c.Remetente = "Alcance <a@b.c>"
	if err := c.Enviar(context.Background(), "não é e-mail", "x", "y"); err == nil || strings.Contains(err.Error(), "não é") {
		t.Errorf("destinatário inválido deveria falhar sem repetir o valor: %v", err)
	}
}

func TestSemEnderecos(t *testing.T) {
	got := semEnderecos("550 5.1.1 <prof.ana@escola.br>: Recipient address rejected")
	if strings.Contains(got, "escola.br") || !strings.Contains(got, "<e-mail>") {
		t.Fatalf("endereço não removido: %s", got)
	}
}
