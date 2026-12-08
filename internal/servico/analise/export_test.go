package analise

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"alcance/internal/servico/apuracao"
)

// NumerosEmRisco expõe, só para os testes de integração, os números de chamada dos alunos em risco na ordem em que
// o alerta os usa antes do corte (D-74 A). Cobre a fiação do número no desempate.
func (s *Servico) NumerosEmRisco(ctx context.Context, turmaID uuid.UUID) ([]int, error) {
	d := s.armazem.Dados()
	t, err := apuracao.Carregar(ctx, d, turmaID)
	if err != nil {
		return nil, fmt.Errorf("carregar: %w", err)
	}
	lista, err := s.alunosEmRisco(ctx, d, t, turmaID)
	if err != nil {
		return nil, fmt.Errorf("alunos em risco: %w", err)
	}
	var out []int
	for _, a := range lista {
		out = append(out, a.numero)
	}
	return out, nil
}
