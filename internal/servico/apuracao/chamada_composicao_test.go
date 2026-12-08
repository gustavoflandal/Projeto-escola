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

// composicao é um apuracao.Dados em memória para a composição da chamada (contrato do M8b, 5.2): uma turma
// com as disciplinas dadas, um período, a chamada ao vivo, as linhas congeladas e os fechamentos.
type composicao struct {
	falso
	per        uuid.UUID
	tds        []uuid.UUID // disciplinas ATIVAS, na ordem do quadro
	fechou     map[uuid.UUID]time.Time
	viva       []repositorio.ChamadaDoAluno
	congeladas []repositorio.FrequenciaFechadaDaTurma
}

func (d composicao) TurmaDisciplinasDaTurma(context.Context, uuid.UUID) ([]repositorio.TurmaDisciplinaInfo, error) {
	var out []repositorio.TurmaDisciplinaInfo
	for _, td := range d.tds {
		out = append(out, repositorio.TurmaDisciplinaInfo{ID: td, DisciplinaNome: td.String()})
	}
	return out, nil
}

func (d composicao) PeriodosResumo(context.Context, uuid.UUID) ([]repositorio.PeriodoInfo, error) {
	return []repositorio.PeriodoInfo{{ID: d.per, Numero: 1, Peso: decimal.NewFromInt(1)}}, nil
}

func (d composicao) FechamentosDaTurma(context.Context, uuid.UUID) ([]repositorio.FechamentoInfo2, error) {
	bruto, err := perfil.CodificarInstantaneo(perfil.Efetivo(perfil.ModeloBrasil(), nil))
	if err != nil {
		return nil, err
	}
	v := 1
	var out []repositorio.FechamentoInfo2
	for td, em := range d.fechou {
		out = append(out, repositorio.FechamentoInfo2{TurmaDisciplinaID: td, PeriodoID: d.per, FechadoEm: em, PerfilVersao: &v, PerfilEfetivo: bruto})
	}
	return out, nil
}

func (d composicao) ChamadaDaTurma(context.Context, uuid.UUID) ([]repositorio.ChamadaDoAluno, error) {
	return d.viva, nil
}

func (d composicao) FrequenciasFechadasDaTurma(context.Context, uuid.UUID) ([]repositorio.FrequenciaFechadaDaTurma, error) {
	return d.congeladas, nil
}

func (d composicao) carregar(t *testing.T) *apuracao.Turma {
	t.Helper()
	tm, err := apuracao.Carregar(context.Background(), d, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

func viva(aluno, per uuid.UUID, td *uuid.UUID, aulas, inj, just int) repositorio.ChamadaDoAluno {
	return repositorio.ChamadaDoAluno{AlunoID: aluno, PeriodoID: per, TurmaDisciplinaID: td, Aulas: aulas, Injustificadas: inj, Justificadas: just}
}

func congelada(aluno, td, per uuid.UUID, escopo dominio.EscopoFrequencia, aulas, inj, just int) repositorio.FrequenciaFechadaDaTurma {
	return repositorio.FrequenciaFechadaDaTurma{TurmaDisciplinaID: td, PeriodoID: per, FrequenciaFechada: dominio.FrequenciaFechada{
		AlunoID: aluno, Escopo: escopo, Aulas: aulas, FaltasInjustificadas: inj, FaltasJustificadas: just}}
}

func confere(t *testing.T, nome string, got calculo.ContagemChamada, aulas, faltas, just int) {
	t.Helper()
	if got.Aulas != aulas || got.Faltas.Total != faltas || got.Faltas.Justificadas != just {
		t.Errorf("%s: %d aulas, %d faltas (%d justificadas); esperava %d, %d (%d)", nome, got.Aulas, got.Faltas.Total, got.Faltas.Justificadas, aulas, faltas, just)
	}
}

var manha = time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)

// CT-M8b-09 (D-76 A, decisão do responsável de 2026-11-15) TestRegenciaVariosFechamentosNaoSomam: na turma com regente cada disciplina
// fechada grava a sua linha de escopo turma. A apuração escolhe UMA (a do fechamento mais recente, quando todas
// fecharam) e nunca soma: 49 aulas, e não 98.
func TestRegenciaVariosFechamentosNaoSomam(t *testing.T) {
	aluno, per := uuid.New(), uuid.New()
	lp, mat := uuid.New(), uuid.New()
	base := composicao{per: per, tds: []uuid.UUID{lp, mat}}

	t.Run("CT-M8b-09 só LP fechou: a parte da turma é ao vivo, com a correção", func(t *testing.T) {
		d := base
		d.fechou = map[uuid.UUID]time.Time{lp: manha}
		d.viva = []repositorio.ChamadaDoAluno{viva(aluno, per, nil, 49, 2, 0)} // depois da correção: 2 faltas
		d.congeladas = []repositorio.FrequenciaFechadaDaTurma{congelada(aluno, lp, per, dominio.EscopoTurma, 49, 3, 0)}
		tm := d.carregar(t)
		confere(t, "linha de LP", tm.ChamadaDaLinha(aluno, lp, 0), 49, 2, 0)
		confere(t, "linha de MAT", tm.ChamadaDaLinha(aluno, mat, 0), 49, 2, 0)
		confere(t, "total", tm.ChamadaTotal(aluno, 0), 49, 2, 0)
	})

	t.Run("CT-M8b-09 as duas fecharam: vale a última, e as linhas não se somam", func(t *testing.T) {
		d := base
		d.fechou = map[uuid.UUID]time.Time{lp: manha, mat: manha.Add(5 * 24 * time.Hour)}
		d.viva = []repositorio.ChamadaDoAluno{viva(aluno, per, nil, 49, 3, 0)} // depois: uma presença virou F
		d.congeladas = []repositorio.FrequenciaFechadaDaTurma{
			congelada(aluno, lp, per, dominio.EscopoTurma, 49, 3, 0),  // LP fechou antes da correção do dia 12
			congelada(aluno, mat, per, dominio.EscopoTurma, 49, 2, 0), // MAT fechou depois dela
		}
		tm := d.carregar(t)
		confere(t, "linha de LP", tm.ChamadaDaLinha(aluno, lp, 0), 49, 2, 0)
		confere(t, "linha de MAT", tm.ChamadaDaLinha(aluno, mat, 0), 49, 2, 0)
		confere(t, "total", tm.ChamadaTotal(aluno, 0), 49, 2, 0)
		anual := tm.ChamadaTotalAnual(aluno)
		confere(t, "total anual", anual, 49, 2, 0)
		if f := tm.FrequenciaTotalAnual(aluno); f == nil || f.String() != "95.9" {
			t.Errorf("frequência total anual = %v, esperava 95,9", f)
		}
	})

	t.Run("CT-M8b-09 empate no fechado_em: a primeira disciplina na ordem do quadro", func(t *testing.T) {
		d := base
		d.fechou = map[uuid.UUID]time.Time{lp: manha, mat: manha}
		d.congeladas = []repositorio.FrequenciaFechadaDaTurma{
			congelada(aluno, lp, per, dominio.EscopoTurma, 49, 1, 0),
			congelada(aluno, mat, per, dominio.EscopoTurma, 49, 4, 0),
		}
		// Repetido, para a escolha não depender da ordem do mapa de fechamentos.
		for i := 0; i < 20; i++ {
			tm := d.carregar(t)
			confere(t, "total", tm.ChamadaTotal(aluno, 0), 49, 1, 0)
		}
	})

	t.Run("CT-M8b-09 aluno sem linha no fechamento escolhido: sem aula, e não a de outra disciplina", func(t *testing.T) {
		outro := uuid.New()
		d := base
		d.fechou = map[uuid.UUID]time.Time{lp: manha, mat: manha.Add(time.Hour)}
		d.congeladas = []repositorio.FrequenciaFechadaDaTurma{congelada(outro, lp, per, dominio.EscopoTurma, 49, 1, 0)}
		tm := d.carregar(t)
		confere(t, "total", tm.ChamadaTotal(outro, 0), 0, 0, 0)
	})
}

// CT-M8b-12 / 2.2 TestComposicaoDaTotal: a total soma as aulas próprias de todos os vínculos com aula, ativos ou
// não, e as da turma uma vez; a linha de uma disciplina leva as próprias mais as da turma.
func TestComposicaoDaTotal(t *testing.T) {
	aluno, per := uuid.New(), uuid.New()
	lp, mat, antiga := uuid.New(), uuid.New(), uuid.New() // "antiga" é um vínculo desativado, fora de Disciplinas
	d := composicao{per: per, tds: []uuid.UUID{lp, mat}}
	d.viva = []repositorio.ChamadaDoAluno{
		viva(aluno, per, &lp, 20, 2, 0),
		viva(aluno, per, &mat, 20, 0, 1),
		viva(aluno, per, &antiga, 10, 1, 0),
		viva(aluno, per, nil, 49, 3, 0),
	}
	tm := d.carregar(t)
	confere(t, "LP", tm.ChamadaDaLinha(aluno, lp, 0), 69, 5, 0)
	confere(t, "MAT", tm.ChamadaDaLinha(aluno, mat, 0), 69, 4, 1)
	confere(t, "total (conta o vínculo desativado)", tm.ChamadaTotal(aluno, 0), 99, 7, 1)
	confere(t, "LP no ano", tm.ChamadaDaLinhaAnual(aluno, lp), 69, 5, 0)
	if f := tm.FrequenciaTotalAnual(aluno); f == nil || f.String() != "92.9" {
		t.Errorf("frequência total = %v, esperava 92,9", f)
	}
	// Aluno sem nenhuma aula: nulo, nunca 0%.
	if f := tm.FrequenciaTotalAnual(uuid.New()); f != nil {
		t.Errorf("sem aula dada, a frequência deveria ser nula, veio %s", f)
	}
}

// CT-M8b-03 TestParteFechadaEParteAoVivo: a disciplina fechada lê a contagem congelada (a chamada ao vivo dela é
// ignorada); a aberta, a ao vivo. A total soma as duas partes, cada uma como o seu fechamento a deixa.
func TestParteFechadaEParteAoVivo(t *testing.T) {
	aluno, per := uuid.New(), uuid.New()
	lp, mat := uuid.New(), uuid.New()
	d := composicao{per: per, tds: []uuid.UUID{lp, mat}, fechou: map[uuid.UUID]time.Time{mat: manha}}
	d.viva = []repositorio.ChamadaDoAluno{
		viva(aluno, per, &mat, 21, 1, 0), // depois: uma falta virou P e uma aula entrou
		viva(aluno, per, &lp, 20, 1, 0),  // aberta: ao vivo
	}
	d.congeladas = []repositorio.FrequenciaFechadaDaTurma{congelada(aluno, mat, per, dominio.EscopoDisciplina, 20, 2, 0)}
	tm := d.carregar(t)
	confere(t, "MAT congelada", tm.ChamadaDaLinha(aluno, mat, 0), 20, 2, 0)
	confere(t, "LP ao vivo", tm.ChamadaDaLinha(aluno, lp, 0), 20, 1, 0)
	confere(t, "total", tm.ChamadaTotal(aluno, 0), 40, 3, 0)
	if f := tm.FrequenciaTotalAnual(aluno); f == nil || f.String() != "92.5" {
		t.Errorf("frequência total = %v, esperava 92,5", f)
	}
	// A célula leva a chamada da linha, e a total só quando o chamador a pede.
	c := tm.Celula(aluno, mat, apuracao.OpcoesCelula{})
	if c.Linha.Frequencia == nil || c.Linha.Frequencia.String() != "90" || c.Linha.FrequenciaTotal != nil {
		t.Errorf("célula sem total: linha %v, total %v", c.Linha.Frequencia, c.Linha.FrequenciaTotal)
	}
	c = tm.Celula(aluno, mat, apuracao.OpcoesCelula{TotalNoResultado: true})
	if c.Linha.FrequenciaTotal == nil || c.Linha.FrequenciaTotal.String() != "92.5" {
		t.Errorf("célula com total: %v, esperava 92,5", c.Linha.FrequenciaTotal)
	}
}

// TestSemDisciplinasNemPeriodos: sem disciplina ativa a parte da turma é ao vivo, e sem período a total é zero.
func TestSemDisciplinasNemPeriodos(t *testing.T) {
	aluno, per := uuid.New(), uuid.New()
	d := composicao{per: per}
	d.viva = []repositorio.ChamadaDoAluno{viva(aluno, per, nil, 10, 1, 0)}
	tm := d.carregar(t)
	confere(t, "total sem disciplina ativa", tm.ChamadaTotal(aluno, 0), 10, 1, 0)
	if f := tm.FrequenciaTotalAnual(aluno); f == nil || f.String() != "90" {
		t.Errorf("frequência = %v, esperava 90", f)
	}
}
