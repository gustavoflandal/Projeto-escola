package perfil

import (
	"errors"
	"testing"

	"alcance/internal/servico/calculo"
)

func TestCodificarInstantaneoErroDeCodificacao(t *testing.T) {
	original := marshal
	defer func() { marshal = original }()
	marshal = func(any) ([]byte, error) { return nil, errors.New("falha") }
	if _, err := CodificarInstantaneo(calculo.PerfilEfetivo{}); err == nil {
		t.Error("CT-M8 devia propagar o erro de codificação")
	}
}
