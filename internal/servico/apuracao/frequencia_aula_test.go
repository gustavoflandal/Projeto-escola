package apuracao_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

// turmaAulas é um apuracao.Dados em memória com um aluno, uma disciplina e um período já fechado, com nota 8,0
// (acima da aprovação), 20 aulas dadas (10 dias × 2 aulas, D-71) e as faltas dadas: só a frequência decide o resultado.
type turmaAulas struct {
	falso
	aluno, td, per uuid.UUID
	injustif, just int
}

func (d turmaAulas) TurmaDisciplinasDaTurma(context.Context, uuid.UUID) ([]repositorio.TurmaDisciplinaInfo, error) {
	return []repositorio.TurmaDisciplinaInfo{{ID: d.td, DisciplinaNome: "Matemática"}}, nil
}

func (d turmaAulas) PeriodosResumo(context.Context, uuid.UUID) ([]repositorio.PeriodoInfo, error) {
	return []repositorio.PeriodoInfo{{ID: d.per, Numero: 1, Peso: decimal.NewFromInt(1)}}, nil
}

func (d turmaAulas) FechamentosDaTurma(context.Context, uuid.UUID) ([]repositorio.FechamentoInfo2, error) {
	bruto, err := perfil.CodificarInstantaneo(perfil.Efetivo(perfil.ModeloBrasil(), nil))
	if err != nil {
		return nil, err
	}
	v := 1
	return []repositorio.FechamentoInfo2{{TurmaDisciplinaID: d.td, PeriodoID: d.per, FechadoEm: time.Date(2026, 4, 24, 12, 0, 0, 0, time.UTC), PerfilVersao: &v, PerfilEfetivo: bruto}}, nil
}

func (d turmaAulas) NotasFechadasDaTurma(context.Context, uuid.UUID) ([]repositorio.NotaFechadaQuadro, error) {
	nota := decimal.NewFromInt(8)
	return []repositorio.NotaFechadaQuadro{{AlunoID: d.aluno, TurmaDisciplinaID: d.td, PeriodoID: d.per, Nota: &nota, Atingidos: 8, Avaliados: 10, Cadastrados: 10}}, nil
}

// FrequenciasFechadasDaTurma: o vínculo fechou o período, e o fechamento congelou as 20 aulas dele.
func (d turmaAulas) FrequenciasFechadasDaTurma(context.Context, uuid.UUID) ([]repositorio.FrequenciaFechadaDaTurma, error) {
	return []repositorio.FrequenciaFechadaDaTurma{{TurmaDisciplinaID: d.td, PeriodoID: d.per,
		FrequenciaFechada: dominio.FrequenciaFechada{AlunoID: d.aluno, Escopo: dominio.EscopoDisciplina, Aulas: 20,
			FaltasInjustificadas: d.injustif, FaltasJustificadas: d.just}}}, nil
}

// TestCTM8_17_QuadroPorAula (CT-M8-17, D-71 A): o caminho do quadro, Celula(TotalNoResultado) → CalcLinhaAnual →
// CalcResultado, usa as aulas dadas. Na borda de 75% do modelo Brasil, 10 dias × 2 aulas: 5 faltas dão 75,0% e o
// aluno é aprovado na frequência; 6 faltas dão 70,0% e ele é reprovado por frequência. Sem a frequência (o
// boletim por disciplina, contrato do M8, 4.7), o resultado ignora as faltas.
func TestCTM8_17_QuadroPorAula(t *testing.T) {
	casos := []struct {
		nome         string
		injustif     int
		justificadas int
		freq         string
		situacao     calculo.SituacaoResultado
	}{
		{"CT-M8-17 5 faltas em 20 aulas: 75,0% está na borda e aprova", 5, 0, "75", calculo.SituacaoAprovado},
		{"CT-M8-17 6 faltas em 20 aulas: 70,0% reprova por frequência", 6, 0, "70", calculo.SituacaoReprovadoFrequencia},
		{"CT-M8-17 4 faltas e 2 justificadas em 20 aulas: a justificada conta (modelo Brasil) e reprova", 4, 2, "70", calculo.SituacaoReprovadoFrequencia},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			d := turmaAulas{falso: falso{}, aluno: uuid.New(), td: uuid.New(), per: uuid.New(), injustif: k.injustif, just: k.justificadas}
			tm, err := apuracao.Carregar(context.Background(), d, uuid.New())
			if err != nil {
				t.Fatal(err)
			}
			c := tm.Celula(d.aluno, d.td, apuracao.OpcoesCelula{TotalNoResultado: true})
			if c.Linha.Frequencia == nil || c.Linha.Frequencia.String() != k.freq {
				t.Errorf("frequência da linha = %v, esperava %s", c.Linha.Frequencia, k.freq)
			}
			if c.Linha.Resultado.Situacao != k.situacao {
				t.Errorf("situação = %v, esperava %v", c.Linha.Resultado.Situacao, k.situacao)
			}
			if got := tm.FrequenciaTotalAnual(d.aluno); got == nil || got.String() != k.freq {
				t.Errorf("frequência anual do boletim = %v, esperava %s", got, k.freq)
			}
			// Sem a frequência na linha (boletim por disciplina) o resultado da disciplina ignora as faltas.
			sem := tm.Celula(d.aluno, d.td, apuracao.OpcoesCelula{})
			if sem.Linha.Resultado.Situacao != calculo.SituacaoAprovado {
				t.Errorf("sem frequência, situação = %v, esperava aprovado", sem.Linha.Resultado.Situacao)
			}
		})
	}
}

// turmaAulasAoVivo é a mesma turma com o período aberto: nada congelado, e a chamada vem ao vivo (20 aulas do vínculo).
type turmaAulasAoVivo struct{ turmaAulas }

func (d turmaAulasAoVivo) FechamentosDaTurma(context.Context, uuid.UUID) ([]repositorio.FechamentoInfo2, error) {
	return nil, nil
}

func (d turmaAulasAoVivo) NotasFechadasDaTurma(context.Context, uuid.UUID) ([]repositorio.NotaFechadaQuadro, error) {
	return nil, nil
}

func (d turmaAulasAoVivo) FrequenciasFechadasDaTurma(context.Context, uuid.UUID) ([]repositorio.FrequenciaFechadaDaTurma, error) {
	return nil, nil
}

func (d turmaAulasAoVivo) ChamadaDaTurma(context.Context, uuid.UUID) ([]repositorio.ChamadaDoAluno, error) {
	td := d.td
	return []repositorio.ChamadaDoAluno{{AlunoID: d.aluno, PeriodoID: d.per, TurmaDisciplinaID: &td, Aulas: 20,
		Injustificadas: d.injustif, Justificadas: d.just}}, nil
}

// TestCTM8_17_QuadroPorAulaAoVivo (M-6 da revisão do bloco 2): o mesmo caminho do CT-M8-17 com o período aberto,
// lendo a chamada ao vivo, e não a congelada. A frequência e as aulas são as mesmas, e o resultado fica em curso.
func TestCTM8_17_QuadroPorAulaAoVivo(t *testing.T) {
	casos := []struct {
		nome         string
		injustif     int
		justificadas int
		freq         string
	}{
		{"CT-M8-17 ao vivo: 5 faltas em 20 aulas: 75,0%", 5, 0, "75"},
		{"CT-M8-17 ao vivo: 6 faltas em 20 aulas: 70,0%", 6, 0, "70"},
		{"CT-M8-17 ao vivo: 4 faltas e 2 justificadas em 20 aulas: 70,0%", 4, 2, "70"},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			d := turmaAulasAoVivo{turmaAulas{falso: falso{}, aluno: uuid.New(), td: uuid.New(), per: uuid.New(), injustif: k.injustif, just: k.justificadas}}
			tm, err := apuracao.Carregar(context.Background(), d, uuid.New())
			if err != nil {
				t.Fatal(err)
			}
			c := tm.Celula(d.aluno, d.td, apuracao.OpcoesCelula{TotalNoResultado: true})
			if c.Linha.Frequencia == nil || c.Linha.Frequencia.String() != k.freq {
				t.Errorf("frequência da linha = %v, esperava %s", c.Linha.Frequencia, k.freq)
			}
			if got := tm.ChamadaDaLinhaAnual(d.aluno, d.td); got.Aulas != 20 {
				t.Errorf("aulas da linha = %d, esperava 20", got.Aulas)
			}
			if c.Linha.Resultado.Situacao != calculo.SituacaoEmCurso {
				t.Errorf("situação = %v, esperava em curso (período aberto)", c.Linha.Resultado.Situacao)
			}
			if got := tm.FrequenciaTotalAnual(d.aluno); got == nil || got.String() != k.freq {
				t.Errorf("frequência total = %v, esperava %s", got, k.freq)
			}
		})
	}
}
