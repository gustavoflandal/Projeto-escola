package boletim_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/escolar"
)

// Memória de cálculo por instrumento no boletim (M9a, T7; RF-NOT-08; contrato do M9, 9.6): cada situação do
// instrumento para o aluno, a mista reduzida e o HTML.

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// instrumento cadastra um instrumento no vínculo de Matemática do 4ºB.
func (f *fixtura) instrumento(td, periodo uuid.UUID, ref, peso, maximo string, politica dominio.PoliticaAusencia, dia int) uuid.UUID {
	f.t.Helper()
	id := uuid.New()
	f.ok(f.banco.Repos().CriarInstrumento(ctx, dominio.Instrumento{ID: id, TurmaDisciplinaID: td, PeriodoID: periodo, Tipo: dominio.TipoProva,
		Referencia: ref, Descricao: "Prova " + ref, Peso: dec(peso), ValorMaximo: dec(maximo), Data: dominio.NovaData(2026, time.March, dia),
		Politica: politica, CriadoPor: f.prof.UsuarioID, CriadoEm: hoje.Add(time.Duration(dia) * time.Minute)}))
	return id
}

func (f *fixtura) lancamento(instrumento uuid.UUID, aluno dominio.Aluno, n dominio.NotaLancada) {
	f.t.Helper()
	n.ID, n.InstrumentoID, n.AlunoID, n.LancadoPor = uuid.New(), instrumento, aluno.ID, f.prof.UsuarioID
	f.ok(f.banco.Repos().GravarNota(ctx, n))
}

func (f *fixtura) modalidade(td, periodo uuid.UUID, m dominio.ModalidadeAvaliacao, pesos *dominio.PesosMista) {
	f.t.Helper()
	_, err := f.banco.Repos().GravarModalidadePeriodo(ctx, dominio.ModalidadePeriodo{TurmaDisciplinaID: td, PeriodoID: periodo,
		Modalidade: m, Pesos: pesos, AlteradoPor: f.admin.UsuarioID})
	f.ok(err)
}

func TestBoletimMemoriaPorInstrumento(t *testing.T) {
	f := novaFixtura(t)
	td, err := f.banco.Repos().BuscarTurmaDisciplina(ctx, f.turma, f.mat)
	f.ok(err)
	nome, nasc := "João", dominio.NovaData(2016, 2, 2)
	joao, err := f.esc.CriarAluno(ctx, f.prof, f.turma, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc})
	f.ok(err)
	maria := f.aluno
	valor := func(v string) dominio.NotaLancada { d := dec(v); return dominio.NotaLancada{Valor: &d} }

	// 1º período por notas. Para a Maria: P1 7/10 (nota), P2 ausente (fora), P3 ausente (zero), P4 dispensada, P5 sem
	// lançamento (pendente) e P6 que ninguém fez (não aplicada). O João fez P2, P3, P4 e P5.
	f.modalidade(td, f.per1, dominio.ModalidadeNotas, nil)
	p1 := f.instrumento(td, f.per1, "P1", "2", "10", dominio.AusenciaFora, 10)
	p2 := f.instrumento(td, f.per1, "P2", "1", "10", dominio.AusenciaFora, 11)
	p3 := f.instrumento(td, f.per1, "P3", "1", "10", dominio.AusenciaZero, 12)
	p4 := f.instrumento(td, f.per1, "P4", "1", "10", dominio.AusenciaFora, 13)
	p5 := f.instrumento(td, f.per1, "P5", "1", "10", dominio.AusenciaFora, 14)
	f.instrumento(td, f.per1, "P6", "1", "10", dominio.AusenciaFora, 15)
	f.lancamento(p1, maria, valor("7"))
	f.lancamento(p1, joao, valor("9"))
	f.lancamento(p2, maria, dominio.NotaLancada{Ausente: true})
	f.lancamento(p2, joao, valor("8"))
	f.lancamento(p3, maria, dominio.NotaLancada{Ausente: true})
	f.lancamento(p3, joao, valor("6"))
	f.lancamento(p4, maria, dominio.NotaLancada{Dispensado: true})
	f.lancamento(p4, joao, valor("5"))
	f.lancamento(p5, joao, valor("4"))
	// 2º período mista 0,5/0,5, sem objetivo cadastrado: só as notas entram (composição reduzida).
	f.modalidade(td, f.per2, dominio.ModalidadeMista, &dominio.PesosMista{Objetivos: dec("0.5"), Notas: dec("0.5")})
	m1 := f.instrumento(td, f.per2, "", "1", "20", dominio.AusenciaFora, 20)
	f.lancamento(m1, maria, valor("15"))

	dados, err := f.svc.MontarBoletim(ctx, f.turma, maria.ID, f.admin)
	f.ok(err)
	var disc = dados.Disciplinas[0]
	for _, d := range dados.Disciplinas {
		if d.ID == f.mat {
			disc = d
		}
	}
	m := disc.MemoriaNotas[0]
	if m == nil {
		t.Fatal("o 1º período por notas tem memória")
	}
	quer := map[string]struct {
		situacao string
		entra    bool
	}{"P1": {"nota", true}, "P2": {"ausente", false}, "P3": {"ausente", true}, "P4": {"dispensado", false}, "P5": {"pendente", false}, "P6": {"nao_aplicado", false}}
	if len(m.Instrumentos) != 6 {
		t.Fatalf("instrumentos: %d", len(m.Instrumentos))
	}
	for _, i := range m.Instrumentos {
		if q := quer[i.Referencia]; i.Situacao != q.situacao || i.Entra != q.entra {
			t.Errorf("%s: %+v, esperava %+v", i.Referencia, i, q)
		}
	}
	// (7 × 2 + 0 × 1) ÷ 3 em décimos: 7/10 peso 2 e a ausência zero peso 1 → (1,4 + 0) ÷ 3 = 46,7%; avaliados: 2 de 5.
	if m.PercentualNotas == nil || m.PercentualNotas.String() != "46.7" || m.InstrumentosAvaliados != 2 || m.InstrumentosAplicados != 5 {
		t.Errorf("percentual e cobertura: %+v", m)
	}
	mi := disc.MemoriaNotas[1]
	if mi == nil || !mi.ComposicaoReduzida || mi.ParcelaObjetivos != nil || mi.Pesos == nil || mi.PercentualNotas == nil || mi.PercentualNotas.String() != "75" {
		t.Errorf("mista reduzida: %+v", mi)
	}
	if disc.MemoriaNotas[2] != nil || disc.Modalidades[2] != "objetivos" {
		t.Errorf("o 3º período é por objetivos: %v %v", disc.Modalidades, disc.MemoriaNotas[2])
	}

	var html strings.Builder
	f.ok(boletim.GerarHTML(dados, &html))
	for _, q := range []string{
		"Matemática, 1º período, avaliação por notas:", "P1: 7 de 10 (peso 2)", "P2: ausente, fora do cálculo", "P3: ausente, vale zero (peso 1)",
		"P4: dispensado, fora do cálculo", "P5: sem nota lançada, fora do cálculo", "P6: não aplicado a nenhum aluno, fora do cálculo",
		"Percentual das notas: 46,7% (2 de 5 instrumentos avaliados).", "Matemática, 2º período, avaliação mista (objetivos e notas):",
		"Prova : 15 de 20", "Mista: objetivos com nota —", "Composição reduzida: só uma das partes tinha avaliação.",
	} {
		if !strings.Contains(html.String(), q) {
			t.Errorf("o HTML não tem %q", q)
		}
	}
}

// Sem nenhum instrumento avaliado, a memória diz que não há percentual, e o boletim fica sem nota (—).
func TestBoletimMemoriaSemInstrumentoAvaliado(t *testing.T) {
	f := novaFixtura(t)
	td, err := f.banco.Repos().BuscarTurmaDisciplina(ctx, f.turma, f.mat)
	f.ok(err)
	f.modalidade(td, f.per1, dominio.ModalidadeNotas, nil)
	f.instrumento(td, f.per1, "P1", "1", "10", dominio.AusenciaFora, 10)
	dados, err := f.svc.MontarBoletim(ctx, f.turma, f.aluno.ID, f.admin)
	f.ok(err)
	var html strings.Builder
	f.ok(boletim.GerarHTML(dados, &html))
	if !strings.Contains(html.String(), "Nenhum instrumento avaliado: sem nota nas avaliações.") {
		t.Error("a memória deve dizer que nenhum instrumento foi avaliado")
	}
	for _, d := range dados.Disciplinas {
		if d.ID == f.mat && d.Notas[0] != nil {
			t.Errorf("sem instrumento avaliado a nota é nula: %v", d.Notas[0])
		}
	}
}
