package testebanco_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/testebanco"
)

// Leituras e gravações do M9a no repositório (contrato do M9, 6.1). A regra de negócio é do serviço;
// aqui se confere o SQL.

func uid(t *testing.T, s string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestRepositorioModalidadePorPeriodo(t *testing.T) {
	banco := testebanco.Novo(t)
	s := semear19(t, banco, true)
	ctx := context.Background()
	r := banco.Repos()
	td, per, usuario := uid(t, s.td), uid(t, s.periodo), uid(t, s.usuario)

	if m, err := r.ModalidadeDoPeriodo(ctx, td, per); err != nil || m != nil {
		t.Fatalf("sem linha: %v %v", m, err)
	}
	id, err := r.GravarModalidadePeriodo(ctx, dominio.ModalidadePeriodo{TurmaDisciplinaID: td, PeriodoID: per,
		Modalidade: dominio.ModalidadeMista, Pesos: &dominio.PesosMista{Objetivos: decimal.RequireFromString("0.3"),
			Notas: decimal.RequireFromString("0.7")}, AlteradoPor: usuario})
	if err != nil {
		t.Fatal(err)
	}
	// regravar é idempotente e mantém o id
	id2, err := r.GravarModalidadePeriodo(ctx, dominio.ModalidadePeriodo{TurmaDisciplinaID: td, PeriodoID: per,
		Modalidade: dominio.ModalidadeNotas, AlteradoPor: usuario})
	if err != nil || id2 != id {
		t.Fatalf("regravar: %v %v %v", id, id2, err)
	}
	m, err := r.ModalidadeDoPeriodo(ctx, td, per)
	if err != nil || m == nil || m.Modalidade != dominio.ModalidadeNotas || m.Pesos != nil || m.ID != id {
		t.Fatalf("lida: %+v %v", m, err)
	}
	todas, err := r.ModalidadesDaTurma(ctx, uid(t, s.turma))
	if err != nil || len(todas) != 1 {
		t.Fatalf("da turma: %v %v", todas, err)
	}
	// mista de volta com pesos
	if _, err = r.GravarModalidadePeriodo(ctx, dominio.ModalidadePeriodo{TurmaDisciplinaID: td, PeriodoID: per,
		Modalidade: dominio.ModalidadeMista, Pesos: &dominio.PesosMista{Objetivos: decimal.RequireFromString("0.4"),
			Notas: decimal.RequireFromString("0.6")}, AlteradoPor: usuario}); err != nil {
		t.Fatal(err)
	}
	if m, _ = r.ModalidadeDoPeriodo(ctx, td, per); m == nil || m.Pesos == nil || !m.Pesos.Objetivos.Equal(decimal.RequireFromString("0.4")) {
		t.Fatalf("mista: %+v", m)
	}
}

func TestRepositorioModalidadesEmUso(t *testing.T) {
	banco := testebanco.Novo(t)
	s := semear19(t, banco, true)
	ctx := context.Background()
	r := banco.Repos()
	ano := uid(t, s.ano)

	// Turma ativa, um vínculo, um período, sem linha: vale a padrão informada.
	uso, err := r.ModalidadesEmUso(ctx, ano, dominio.ModalidadeNotas)
	if err != nil || len(uso) != 1 || uso[0] != dominio.ModalidadeNotas {
		t.Fatalf("sem linha: %v %v", uso, err)
	}
	// Com a linha cobrindo o único período, a padrão não conta.
	if _, err := r.GravarModalidadePeriodo(ctx, dominio.ModalidadePeriodo{TurmaDisciplinaID: uid(t, s.td),
		PeriodoID: uid(t, s.periodo), Modalidade: dominio.ModalidadeObjetivos, AlteradoPor: uid(t, s.usuario)}); err != nil {
		t.Fatal(err)
	}
	uso, err = r.ModalidadesEmUso(ctx, ano, dominio.ModalidadeNotas)
	if err != nil || len(uso) != 1 || uso[0] != dominio.ModalidadeObjetivos {
		t.Fatalf("com linha: %v %v", uso, err)
	}
	// Turma desativada não conta.
	if _, err := banco.Pool.Exec(ctx, `UPDATE turma SET ativa = false WHERE id = $1`, s.turma); err != nil {
		t.Fatal(err)
	}
	if uso, err = r.ModalidadesEmUso(ctx, ano, dominio.ModalidadeNotas); err != nil || len(uso) != 0 {
		t.Fatalf("turma desativada: %v %v", uso, err)
	}
}

func TestRepositorioInstrumentosENotas(t *testing.T) {
	banco := testebanco.Novo(t)
	s := semear19(t, banco, true)
	ctx := context.Background()
	r := banco.Repos()
	td, per, usuario, aluno, turma := uid(t, s.td), uid(t, s.periodo), uid(t, s.usuario), uid(t, s.aluno), uid(t, s.turma)
	dec := decimal.RequireFromString

	criado := time.Date(2031, 2, 1, 8, 0, 0, 0, time.UTC)
	novo := func(ref string, peso, maximo string) dominio.Instrumento {
		criado = criado.Add(time.Minute)
		return dominio.Instrumento{ID: uuid.New(), TurmaDisciplinaID: td, PeriodoID: per, Tipo: dominio.TipoProva, Referencia: ref,
			Descricao: "Prova " + ref, Peso: dec(peso), ValorMaximo: dec(maximo), Data: dominio.NovaData(2031, 3, 10),
			Politica: dominio.AusenciaFora, CriadoPor: usuario, CriadoEm: criado}
	}
	p1, p2, p3 := novo("P1", "2", "10"), novo("", "1", "100"), novo("P3", "1", "10")
	for _, i := range []dominio.Instrumento{p1, p2, p3} {
		if err := r.CriarInstrumento(ctx, i); err != nil {
			t.Fatal(err)
		}
	}
	lidos, err := r.InstrumentosDoVinculo(ctx, td, per, false)
	if err != nil || len(lidos) != 3 {
		t.Fatalf("do vínculo: %d %v", len(lidos), err)
	}
	if da, err := r.InstrumentosDaTurma(ctx, turma); err != nil || len(da) != 3 {
		t.Fatalf("da turma: %d %v", len(da), err)
	}
	if lidos[1].Referencia != "" || lidos[0].Referencia != "P1" || !lidos[0].Peso.Equal(dec("2")) {
		t.Errorf("campos do instrumento: %+v", lidos)
	}

	// Sem nenhuma nota, os três estão "sem nota" e nenhum gera pendência.
	if sem, err := r.InstrumentosSemNota(ctx, td, per); err != nil || len(sem) != 3 {
		t.Fatalf("sem nota: %d %v", len(sem), err)
	}
	if pend, err := r.PendenciasNotas(ctx, td, per); err != nil || len(pend) != 0 {
		t.Fatalf("pendências sem nota: %d %v", len(pend), err)
	}
	if ex, err := r.ExisteLancamentoNoPeriodo(ctx, td, per); err != nil || ex {
		t.Fatalf("lançamento sem nota: %v %v", ex, err)
	}

	// Segundo aluno ativo e um inativo.
	var a2, a3 string
	if err := banco.Pool.QueryRow(ctx, `INSERT INTO aluno (turma_id, numero, nome, data_nascimento) VALUES ($1, 2, 'Aluno 2', '2017-01-01') RETURNING id`, s.turma).Scan(&a2); err != nil {
		t.Fatal(err)
	}
	if err := banco.Pool.QueryRow(ctx, `INSERT INTO aluno (turma_id, numero, nome, data_nascimento, ativo, data_saida) VALUES ($1, 3, 'Aluno 3', '2017-01-01', false, '2031-03-01') RETURNING id`, s.turma).Scan(&a3); err != nil {
		t.Fatal(err)
	}

	v := dec("7.5")
	if err := r.GravarNota(ctx, dominio.NotaLancada{ID: uuid.New(), InstrumentoID: p1.ID, AlunoID: aluno, Valor: &v, LancadoPor: usuario}); err != nil {
		t.Fatal(err)
	}
	if err := r.GravarNota(ctx, dominio.NotaLancada{ID: uuid.New(), InstrumentoID: p2.ID, AlunoID: aluno, Ausente: true, LancadoPor: usuario}); err != nil {
		t.Fatal(err)
	}
	if ex, _ := r.ExisteLancamentoNoPeriodo(ctx, td, per); !ex {
		t.Error("com nota lançada deve haver lançamento")
	}
	// P1 é aplicado (nota do aluno 1): o aluno 2 ativo está pendente; o inativo, não. P2 (só ausência) e
	// P3 (nada) não são aplicados.
	pend, err := r.PendenciasNotas(ctx, td, per)
	if err != nil || len(pend) != 1 || pend[0].Instrumento.ID != p1.ID || len(pend[0].Alunos) != 1 || pend[0].Alunos[0].ID.String() != a2 {
		t.Fatalf("pendências: %+v %v", pend, err)
	}
	if sem, _ := r.InstrumentosSemNota(ctx, td, per); len(sem) != 2 {
		t.Errorf("sem nota: %d", len(sem))
	}
	// dispensar o aluno 2 em P1 zera a pendência
	if err := r.GravarNota(ctx, dominio.NotaLancada{ID: uuid.New(), InstrumentoID: p1.ID, AlunoID: uid(t, a2), Dispensado: true, LancadoPor: usuario}); err != nil {
		t.Fatal(err)
	}
	if pend, _ = r.PendenciasNotas(ctx, td, per); len(pend) != 0 {
		t.Errorf("pendências: %+v", pend)
	}

	notas, err := r.NotasDaTurma(ctx, turma)
	if err != nil || len(notas) != 3 {
		t.Fatalf("notas da turma: %d %v", len(notas), err)
	}
	if nv, err := r.NotasDoVinculo(ctx, td, per); err != nil || len(nv) != 3 {
		t.Fatalf("notas do vínculo: %d %v", len(nv), err)
	}
	if ni, err := r.NotasDosInstrumentos(ctx, []uuid.UUID{p1.ID}); err != nil || len(ni) != 2 {
		t.Fatalf("notas do instrumento: %d %v", len(ni), err)
	}
	if n, err := r.ContarLancamentosDoInstrumento(ctx, p1.ID); err != nil || n != 2 {
		t.Fatalf("contagem: %d %v", n, err)
	}
	// regravar a mesma célula troca a situação (ON CONFLICT) e mantém uma linha
	v2 := dec("9")
	if err := r.GravarNota(ctx, dominio.NotaLancada{ID: uuid.New(), InstrumentoID: p1.ID, AlunoID: aluno, Valor: &v2, LancadoPor: usuario}); err != nil {
		t.Fatal(err)
	}
	if n, _ := r.ContarLancamentosDoInstrumento(ctx, p1.ID); n != 2 {
		t.Errorf("regravar não pode duplicar: %d", n)
	}
	if acima, err := r.AlunosComNotaAcima(ctx, p1.ID, dec("8")); err != nil || len(acima) != 1 || acima[0] != aluno {
		t.Fatalf("acima do máximo: %v %v", acima, err)
	}
	if acima, _ := r.AlunosComNotaAcima(ctx, p1.ID, dec("9")); len(acima) != 0 {
		t.Errorf("igual ao máximo não é acima: %v", acima)
	}

	// apagar volta a pendente
	if err := r.ApagarNota(ctx, p1.ID, aluno); err != nil {
		t.Fatal(err)
	}
	if n, _ := r.ContarLancamentosDoInstrumento(ctx, p1.ID); n != 1 {
		t.Errorf("depois de apagar: %d", n)
	}

	// edição e desativação lógica
	b, err := r.BuscarInstrumento(ctx, p3.ID, true)
	if err != nil || b == nil {
		t.Fatalf("buscar: %v %v", b, err)
	}
	b.Descricao, b.Referencia, b.Ativo = "Outra", "", false
	if err := r.AtualizarInstrumento(ctx, *b, usuario); err != nil {
		t.Fatal(err)
	}
	if b, _ = r.BuscarInstrumento(ctx, p3.ID, false); b.Ativo || b.Descricao != "Outra" || b.AtualizadoPor == nil || b.AtualizadoEm == nil {
		t.Errorf("depois de atualizar: %+v", b)
	}
	if ativos, _ := r.InstrumentosDoVinculo(ctx, td, per, false); len(ativos) != 2 {
		t.Errorf("ativos: %d", len(ativos))
	}
	if todos, _ := r.InstrumentosDoVinculo(ctx, td, per, true); len(todos) != 3 {
		t.Errorf("com inativos: %d", len(todos))
	}
	if nada, err := r.BuscarInstrumento(ctx, uuid.New(), false); err != nil || nada != nil {
		t.Errorf("inexistente: %v %v", nada, err)
	}
	if err := r.AtualizarInstrumento(ctx, dominio.Instrumento{ID: uuid.New(), Tipo: dominio.TipoProva, Descricao: "x", Peso: dec("1"),
		ValorMaximo: dec("10"), Data: dominio.NovaData(2031, 3, 10), Politica: dominio.AusenciaFora}, usuario); err == nil {
		t.Error("atualizar instrumento inexistente deveria falhar")
	}
	lote, err := r.InstrumentosParaLancar(ctx, td, per, []uuid.UUID{p1.ID, p2.ID, uuid.New()})
	if err != nil || len(lote) != 2 {
		t.Fatalf("instrumentos do lote: %d %v", len(lote), err)
	}
	// O filtro do vínculo e do período está no SQL (T10 do M9a): com outro vínculo ou outro período, nada volta.
	if alheio, err := r.InstrumentosParaLancar(ctx, uuid.New(), per, []uuid.UUID{p1.ID, p2.ID}); err != nil || len(alheio) != 0 {
		t.Errorf("instrumentos de outro vínculo: %d %v", len(alheio), err)
	}
	if alheio, err := r.InstrumentosParaLancar(ctx, td, uuid.New(), []uuid.UUID{p1.ID, p2.ID}); err != nil || len(alheio) != 0 {
		t.Errorf("instrumentos de outro período: %d %v", len(alheio), err)
	}
	if err := r.TravarVinculoParaLancar(ctx, td); err != nil {
		t.Errorf("travar o vínculo: %v", err)
	}
	if err := r.TravarVinculoParaLancar(ctx, uuid.New()); err == nil {
		t.Error("travar vínculo inexistente deveria falhar")
	}
}
