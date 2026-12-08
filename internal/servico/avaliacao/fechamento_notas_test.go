package avaliacao_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
)

// Fechamento por notas e mista, no pacote do serviço de avaliação (M9a, T6; contrato do M9, 3.8 e 6.3). Os casos
// de ponta a ponta com o serviço de notas (CT-M9-46, 47 e 51) estão em servico/notas; aqui o serviço é conferido
// sozinho, com os dados montados pelo repositório.

// prepararNotas define a modalidade do período de Matemática no 4ºB e cadastra um instrumento (peso 1, máximo
// 10, ausência fora) com a nota dos dois primeiros alunos, deixando o terceiro pendente.
func (f *fixtura) prepararNotas(periodo uuid.UUID, modalidade dominio.ModalidadeAvaliacao) (instrumento uuid.UUID) {
	f.t.Helper()
	r := f.banco.Repos()
	td, err := r.BuscarTurmaDisciplina(ctx, f.turma, f.mat)
	f.ok(err)
	var pesos *dominio.PesosMista
	if modalidade == dominio.ModalidadeMista {
		pesos = &dominio.PesosMista{Objetivos: decimal.RequireFromString("0.5"), Notas: decimal.RequireFromString("0.5")}
	}
	_, err = r.GravarModalidadePeriodo(ctx, dominio.ModalidadePeriodo{TurmaDisciplinaID: td, PeriodoID: periodo,
		Modalidade: modalidade, Pesos: pesos, AlteradoPor: f.admin.UsuarioID})
	f.ok(err)
	instrumento = uuid.New()
	f.ok(r.CriarInstrumento(ctx, dominio.Instrumento{ID: instrumento, TurmaDisciplinaID: td, PeriodoID: periodo, Tipo: dominio.TipoProva,
		Referencia: "P1", Descricao: "Prova 1", Peso: decimal.NewFromInt(1), ValorMaximo: decimal.NewFromInt(10),
		Data: dominio.NovaData(2026, time.March, 10), Politica: dominio.AusenciaFora, CriadoPor: f.admin.UsuarioID, CriadoEm: hoje}))
	for i, v := range []string{"7", "8"} {
		valor := decimal.RequireFromString(v)
		f.ok(r.GravarNota(ctx, dominio.NotaLancada{ID: uuid.New(), InstrumentoID: instrumento, AlunoID: f.alunos[i].ID, Valor: &valor,
			LancadoPor: f.regente.UsuarioID}))
	}
	return instrumento
}

func (f *fixtura) dispensar(instrumento uuid.UUID, aluno dominio.Aluno) {
	f.t.Helper()
	f.ok(f.banco.Repos().GravarNota(ctx, dominio.NotaLancada{ID: uuid.New(), InstrumentoID: instrumento, AlunoID: aluno.ID,
		Dispensado: true, LancadoPor: f.regente.UsuarioID}))
}

func TestFechamentoPorNotasNoServicoDeAvaliacao(t *testing.T) {
	f := novaFixtura(t)
	inst := f.prepararNotas(f.per1, dominio.ModalidadeNotas)

	pend, err := f.svc.ConsultarPendenciasFechamento(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	if pend.Modalidade != "notas" || len(pend.PendenciasNAV) != 0 || pend.Totais.NotasPendentes != 1 || len(pend.PendenciasNotas) != 1 ||
		pend.PendenciasNotas[0].InstrumentoID != inst || pend.PendenciasNotas[0].Alunos[0].ID != f.alunos[2].ID {
		t.Fatalf("pendências: %+v", pend)
	}
	_, err = f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	esperar(t, "NOTA_PENDENTE", err, codigo("NOTA_PENDENTE"))

	f.dispensar(inst, f.alunos[2])
	fech, err := f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	if len(fech.NotasFechadas) != 3 {
		t.Fatalf("todo aluno ativo tem linha: %d", len(fech.NotasFechadas))
	}
	for _, n := range fech.NotasFechadas {
		if n.Modalidade != "notas" {
			t.Errorf("modalidade congelada: %+v", n)
		}
		switch n.AlunoID {
		case f.alunos[0].ID:
			if n.Nota == nil || n.Nota.String() != "7" || n.NotasNumerador.String() != "7" || n.NotasDenominador.String() != "10" ||
				n.InstrumentosAvaliados != 1 || n.Percentual == nil || *n.Percentual != "70.0" {
				t.Errorf("Ana: %+v", n)
			}
		case f.alunos[2].ID:
			if n.Nota != nil || n.NotasNumerador != nil || n.InstrumentosAvaliados != 0 || n.Percentual != nil {
				t.Errorf("a dispensada fica sem nota: %+v", n)
			}
		}
	}

	// Fechado: as pendências mostram a modalidade congelada, e a coordenação reabre.
	pend, err = f.svc.ConsultarPendenciasFechamento(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	if pend.Situacao != "fechado" || pend.Modalidade != "notas" {
		t.Errorf("pendências do fechado: %+v", pend)
	}
	f.ok(f.svc.ReabrirPeriodo(ctx, f.coord, fech.ID))
}

func TestFechamentoDaMistaNoServicoDeAvaliacao(t *testing.T) {
	f := novaFixtura(t)
	inst := f.prepararNotas(f.per2, dominio.ModalidadeMista)
	f.dispensar(inst, f.alunos[2])
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per2, "Frações")

	// Sem avaliar o objetivo, a pendência dos objetivos vem antes da de notas.
	_, err := f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per2)
	esperar(t, "NAV_PENDENTE", err, codigo("NAV_PENDENTE"))
	alteracoes := make([]dominio.AlteracaoAvaliacao, 0, 3)
	for _, a := range f.alunos {
		alteracoes = append(alteracoes, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoA})
	}
	_, err = f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per2, Alteracoes: alteracoes})
	f.ok(err)

	fech, err := f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per2)
	f.ok(err)
	for _, n := range fech.NotasFechadas {
		if n.Modalidade != "mista" || n.PesoObjetivos == nil || n.PesoNotas == nil {
			t.Errorf("mista congela os pesos: %+v", n)
		}
		// Ana: objetivos 100% e notas 70% → 85% → 8,5.
		if n.AlunoID == f.alunos[0].ID && (n.Nota == nil || n.Nota.String() != "8.5") {
			t.Errorf("Ana na mista: %+v", n.Nota)
		}
		// A dispensada fica só com os objetivos: 100% → 10.
		if n.AlunoID == f.alunos[2].ID && (n.Nota == nil || n.Nota.String() != "10" || n.NotasNumerador != nil) {
			t.Errorf("composição reduzida: %+v", n)
		}
	}
	pend, err := f.svc.ConsultarPendenciasFechamento(ctx, f.regente, f.turma, f.mat, f.per2)
	f.ok(err)
	if pend.Modalidade != "mista" || pend.Situacao != "fechado" {
		t.Errorf("pendências da mista fechada: %+v", pend)
	}
}

// CT-M9-42: o período por notas não recebe A/NA/NAV.
func TestObjetivosEmPeriodoPorNotasNoServicoDeAvaliacao(t *testing.T) {
	f := novaFixtura(t)
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Frações")
	f.prepararNotas(f.per1, dominio.ModalidadeNotas)
	_, err := f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1,
		Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoA}}})
	esperar(t, "CT-M9-42", err, codigo("MODALIDADE_INCOMPATIVEL"))
	if n := f.auditorias("avaliacao"); n != 0 {
		t.Errorf("nada auditado: %d", n)
	}
}
