package ajustenota

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/apuracao"
)

// DadosFechamento é o que a conferência do fechamento precisa do banco. O serviço de avaliação os
// tem, e a passa a ConferirFechamento.
type DadosFechamento interface {
	apuracao.Dados
	PeriodosDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.Periodo, error)
	Alunos(ctx context.Context, turmaID uuid.UUID, incluirInativos bool) ([]dominio.Aluno, error)
	TravarTurmaDisciplina(ctx context.Context, turmaDisciplinaID uuid.UUID) error
}

// ConferirFechamento recusa o fechamento do último período de uma disciplina enquanto houver ajuste da
// nota final fora da regra atual (D-61; contrato do M8, seção 7): 422 AJUSTE_FORA_DA_REGRA, com os
// alunos em campos ("alunos.<id>"). Para os outros períodos, não faz nada. A mesma linha de
// turma_disciplina fica travada até o fim da transação, para que um ajuste concorrente espere.
//
// Só os alunos ativos contam: o fechamento congela as notas deles, e o ajuste de um aluno desativado não
// pode travar a turma. A decisão de o ajuste caber ou não é do cálculo (calculo.ComporNotaFinal).
func ConferirFechamento(ctx context.Context, d DadosFechamento, turmaID, tdID, periodoID uuid.UUID) error {
	periodos, err := d.PeriodosDaTurma(ctx, turmaID)
	if err != nil {
		return fmt.Errorf("listar períodos: %w", err)
	}
	if len(periodos) == 0 || periodos[len(periodos)-1].ID != periodoID {
		return nil
	}
	if err := d.TravarTurmaDisciplina(ctx, tdID); err != nil {
		return err
	}
	t, err := apuracao.Carregar(ctx, d, turmaID)
	if err != nil {
		return err
	}
	alunos, err := d.Alunos(ctx, turmaID, false)
	if err != nil {
		return fmt.Errorf("listar alunos: %w", err)
	}
	e := regra("AJUSTE_FORA_DA_REGRA")
	fora := false
	for _, al := range alunos {
		c := t.Celula(al.ID, tdID, apuracao.OpcoesCelula{})
		if c.Ajuste != nil && c.Linha.NotaFinal.AjusteForaDaRegra {
			e, fora = e.ComCampo("alunos."+al.ID.String(), msg("AJUSTE_FORA_DA_REGRA.item")), true
		}
	}
	if fora {
		return e
	}
	return nil
}
