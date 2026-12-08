package aplicacao

import (
	"context"
	"errors"
	"testing"

	"alcance/internal/dominio"
)

type registradorContador struct{ n int }

func (r *registradorContador) RegistrarAuditoria(context.Context, dominio.RegistroAuditoria) error {
	r.n++
	return nil
}

func TestArmazemSemMotorFalhaFechado(t *testing.T) {
	reg := dominio.RegistroAuditoria{Tela: "chamada.dia", Acao: dominio.AcaoAlteracao, Entidade: "chamada"}

	t.Run("CT-M7b fora do modo de teste, armazém sem motor devolve erro e não grava", func(t *testing.T) {
		antes := emBinarioDeTeste
		emBinarioDeTeste = func() bool { return false }
		t.Cleanup(func() { emBinarioDeTeste = antes })
		d := &registradorContador{}
		err := gravarAuditado(context.Background(), nil, d, reg)
		if !errors.Is(err, ErrMotorNaoConfigurado) {
			t.Fatalf("esperava ErrMotorNaoConfigurado, veio %v", err)
		}
		if d.n != 0 {
			t.Errorf("gravou %d registros com o segredo público", d.n)
		}
	})
	t.Run("CT-M7b em teste, o motor padrão segue valendo", func(t *testing.T) {
		d := &registradorContador{}
		if err := gravarAuditado(context.Background(), nil, d, reg); err != nil {
			t.Fatal(err)
		}
		if d.n != 1 {
			t.Errorf("registros = %d", d.n)
		}
	})
}
