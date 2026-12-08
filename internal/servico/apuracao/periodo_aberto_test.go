package apuracao_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/repositorio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

// turmaComArteDesativada: LP e Matemática ativas, Arte desativada. Arte e LP fecharam o 1º período; Matemática foi
// reaberta pela coordenação (RN-05) e está ao vivo.
type turmaComArteDesativada struct {
	falso
	aluno, lp, mat, arte, per uuid.UUID
}

func (d turmaComArteDesativada) TurmaDisciplinasDaTurma(context.Context, uuid.UUID) ([]repositorio.TurmaDisciplinaInfo, error) {
	return []repositorio.TurmaDisciplinaInfo{{ID: d.lp, DisciplinaNome: "Língua Portuguesa"}, {ID: d.mat, DisciplinaNome: "Matemática"}}, nil
}

func (d turmaComArteDesativada) PeriodosResumo(context.Context, uuid.UUID) ([]repositorio.PeriodoInfo, error) {
	return []repositorio.PeriodoInfo{{ID: d.per, Numero: 1, Peso: decimal.NewFromInt(1)}}, nil
}

func (d turmaComArteDesativada) FechamentosDaTurma(context.Context, uuid.UUID) ([]repositorio.FechamentoInfo2, error) {
	bruto, err := perfil.CodificarInstantaneo(perfil.Efetivo(perfil.ModeloBrasil(), nil))
	if err != nil {
		return nil, err
	}
	v := 1
	em := time.Date(2026, 4, 24, 12, 0, 0, 0, time.UTC)
	return []repositorio.FechamentoInfo2{
		{TurmaDisciplinaID: d.lp, PeriodoID: d.per, FechadoEm: em, PerfilVersao: &v, PerfilEfetivo: bruto},
		{TurmaDisciplinaID: d.arte, PeriodoID: d.per, FechadoEm: em, PerfilVersao: &v, PerfilEfetivo: bruto},
	}, nil
}

func (d turmaComArteDesativada) NotasFechadasDaTurma(context.Context, uuid.UUID) ([]repositorio.NotaFechadaQuadro, error) {
	nota := decimal.NewFromInt(8)
	return []repositorio.NotaFechadaQuadro{{AlunoID: d.aluno, TurmaDisciplinaID: d.lp, PeriodoID: d.per, Nota: &nota, Atingidos: 8, Avaliados: 10, Cadastrados: 10}}, nil
}

// TestPeriodoAbertoIgnoraVinculoDesativado (I-1 do parecer da T12, D-76): o fechamento de um vínculo desativado não
// fecha o período para a turma. Com Matemática reaberta, o período segue aberto e o resultado de LP fica em curso.
func TestPeriodoAbertoIgnoraVinculoDesativado(t *testing.T) {
	d := turmaComArteDesativada{aluno: uuid.New(), lp: uuid.New(), mat: uuid.New(), arte: uuid.New(), per: uuid.New()}
	tm, err := apuracao.Carregar(context.Background(), d, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if tm.PeriodosAbertos != 1 {
		t.Errorf("PeriodosAbertos = %d, esperava 1 (Matemática, ativa, não fechou)", tm.PeriodosAbertos)
	}
	c := tm.Celula(d.aluno, d.lp, apuracao.OpcoesCelula{TotalNoResultado: true})
	if c.Linha.Resultado.Situacao != calculo.SituacaoEmCurso {
		t.Errorf("situação de LP = %v, esperava em curso", c.Linha.Resultado.Situacao)
	}
}
