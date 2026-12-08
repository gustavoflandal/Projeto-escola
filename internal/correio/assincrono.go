package correio

import (
	"context"
	"log/slog"
	"time"
)

// Remetente é qualquer implementação que envia e-mail.
type Remetente interface {
	Enviar(ctx context.Context, para, assunto, corpo string) error
}

// Assincrono envia em segundo plano e responde na hora. Assim o tempo de
// resposta de "esqueci minha senha" não revela se o e-mail está cadastrado.
type Assincrono struct {
	Base Remetente
	Log  *slog.Logger
}

// Enviar agenda o envio e devolve nil; falhas vão para o log.
func (a Assincrono) Enviar(_ context.Context, para, assunto, corpo string) error {
	go func() {
		ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelar()
		if err := a.Base.Enviar(ctx, para, assunto, corpo); err != nil {
			a.Log.Error("falha ao enviar e-mail", "assunto", assunto, "erro", semEnderecos(err.Error()))
		}
	}()
	return nil
}
