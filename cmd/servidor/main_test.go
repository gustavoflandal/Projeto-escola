package main

import (
	"errors"
	"io"
	"log/slog"
	"testing"

	"alcance/internal/aplicacao"
	"alcance/internal/config"
	"alcance/internal/servico/auditoria"
)

// A trava do motor continua valendo: sem motor, fora do desenvolvimento, não há partida.
func TestExigirMotorForaDoDesenvolvimento(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	for _, amb := range []string{"producao", "homologacao"} {
		if err := aplicacao.ExigirMotor(amb, nil, log); !errors.Is(err, aplicacao.ErrMotorNaoConfigurado) {
			t.Errorf("%s: esperava motor de auditoria não configurado, veio %v", amb, err)
		}
	}
	if err := aplicacao.ExigirMotor("desenvolvimento", nil, log); err != nil {
		t.Errorf("desenvolvimento só avisa: %v", err)
	}
}

// CT-M7b: servir sem segredo da auditoria (ou curto) falha antes de tocar o banco.
func TestServirSemSegredoFalhaNaPartida(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	for _, amb := range []string{"producao", "homologacao", "desenvolvimento"} {
		for _, segredo := range [][]byte{nil, []byte("curto")} {
			err := servir(config.Config{Ambiente: amb, AuditoriaSegredo: segredo}, log)
			if !errors.Is(err, auditoria.ErrSegredoCurto) {
				t.Errorf("%s/%d bytes: esperava segredo curto, veio %v", amb, len(segredo), err)
			}
		}
	}
}

// O segredo de desenvolvimento da configuração é o mesmo do motor.
func TestSegredoDeDesenvolvimentoConfereComOMotor(t *testing.T) {
	if config.SegredoAuditoriaDesenvolvimento != auditoria.SegredoDesenvolvimento {
		t.Error("config.SegredoAuditoriaDesenvolvimento diverge de auditoria.SegredoDesenvolvimento")
	}
}
