package notas_test

import (
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/notas"
)

// Os 404 primeiro (contrato do M9, 12.3; ADR-0004; checklist-autorizacao): quem não tem vínculo recebe 404 em
// toda operação; quem tem vínculo e não pode recebe 403.

func TestNotasProfessorSemVinculo404(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	i := f.instrumento(0, "P1", "1", "10", "fora")
	req := novoInstrumento(f.mat, f.per[0], "P2", "1", "10", "fora", f.dataNoPeriodo(0))
	copia := notas.CopiarInstrumentosReq{
		Origem:  notas.OrigemCopia{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[0]},
		Destino: notas.DestinoCopia{DisciplinaID: f.mat, PeriodoID: f.per[0]},
	}
	// "outra" tem vínculo só com a 8ºB: para o 7ºA é como quem não tem vínculo nenhum.
	for _, ator := range []dominio.Ator{f.sem, f.outra} {
		_, err := f.svc.ConsultarGrade(ctx, ator, f.turma, f.mat, f.per[0])
		quer404(t, "GET /notas", err)
		_, err = f.svc.ListarInstrumentos(ctx, ator, f.turma, f.mat, f.per[0], false)
		quer404(t, "GET /instrumentos", err)
		_, err = f.svc.ConsultarModalidades(ctx, ator, f.turma, f.mat)
		quer404(t, "GET /modalidades", err)
		_, err = f.svc.AlterarModalidades(ctx, ator, f.turma, f.mat, alteracaoModalidade(f.per[1], "notas"))
		quer404(t, "PUT /modalidades", err)
		_, err = f.lancar(ator, 0, nota(i, f.alunos[0], "7"))
		quer404(t, "PUT /notas", err)
		_, err = f.svc.CriarInstrumento(ctx, ator, f.turma, req)
		quer404(t, "POST /instrumentos", err)
		_, err = f.svc.CopiarInstrumentos(ctx, ator, f.turma, copia)
		quer404(t, "POST /instrumentos/copiar", err)
		_, err = f.svc.EditarInstrumento(ctx, ator, i, notas.EditarInstrumentoReq{Peso: texto("2")})
		quer404(t, "PATCH /instrumentos", err)
	}
	if n := f.contar(`SELECT count(*) FROM nota_lancada`); n != 0 {
		t.Errorf("nada foi gravado: %d", n)
	}
}

func TestInstrumentoDeOutraTurma404(t *testing.T) {
	f := novaFixtura(t)
	_, err := f.svc.AlterarModalidades(ctx, f.admin, f.turmaB, f.mat, alteracaoModalidade(f.per[0], "notas"))
	f.ok(err)
	ib, err := f.svc.CriarInstrumento(ctx, f.outra, f.turmaB, novoInstrumento(f.mat, f.per[0], "B1", "1", "10", "fora", f.dataNoPeriodo(0)))
	f.ok(err)

	// Laura não tem vínculo com a 8ºB: o instrumento de lá, e um id que não existe, dão o mesmo 404.
	_, err = f.svc.EditarInstrumento(ctx, f.laura, ib.ID, notas.EditarInstrumentoReq{Peso: texto("2")})
	e1 := quer(t, "instrumento de outra turma", err, dominio.TipoNaoEncontrado, "INSTRUMENTO_NAO_ENCONTRADO")
	_, err = f.svc.EditarInstrumento(ctx, f.laura, uuid.New(), notas.EditarInstrumentoReq{Peso: texto("2")})
	e2 := quer(t, "instrumento inexistente", err, dominio.TipoNaoEncontrado, "INSTRUMENTO_NAO_ENCONTRADO")
	if e1 != nil && e2 != nil && e1.Mensagem != e2.Mensagem {
		t.Errorf("a resposta não pode revelar a existência: %q e %q", e1.Mensagem, e2.Mensagem)
	}
	if n := f.auditorias("instrumento", dominio.AcaoAlteracao); n != 0 {
		t.Errorf("nada foi alterado: %d", n)
	}
}

func TestNotasProfessorDeOutraDisciplina403(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	i := f.instrumento(0, "P1", "1", "10", "fora")

	// Otávio tem vínculo com a turma (Língua Portuguesa), mas não com Matemática (CT-21).
	_, err := f.lancar(f.otavio, 0, nota(i, f.alunos[0], "7"))
	quer403(t, "CT-21 lançar nota", err)
	_, err = f.svc.CriarInstrumento(ctx, f.otavio, f.turma, novoInstrumento(f.mat, f.per[0], "P2", "1", "10", "fora", f.dataNoPeriodo(0)))
	quer403(t, "criar instrumento", err)
	_, err = f.svc.EditarInstrumento(ctx, f.otavio, i, notas.EditarInstrumentoReq{Peso: texto("2")})
	quer403(t, "editar instrumento", err)
	_, err = f.svc.CopiarInstrumentos(ctx, f.otavio, f.turma, notas.CopiarInstrumentosReq{
		Origem:  notas.OrigemCopia{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[0]},
		Destino: notas.DestinoCopia{DisciplinaID: f.mat, PeriodoID: f.per[0]}})
	quer403(t, "copiar para a disciplina alheia", err)
	if n := f.contar(`SELECT count(*) FROM nota_lancada`); n != 0 {
		t.Errorf("nada foi gravado: %d", n)
	}
}

func TestNotasCoordenacao403(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	i := f.instrumento(0, "P1", "1", "10", "fora")
	_, err := f.lancar(f.coord, 0, nota(i, f.alunos[0], "7"))
	quer403(t, "CT-24 coordenação lança nota", err)
	_, err = f.svc.CriarInstrumento(ctx, f.coord, f.turma, novoInstrumento(f.mat, f.per[0], "P2", "1", "10", "fora", f.dataNoPeriodo(0)))
	quer403(t, "coordenação cria instrumento", err)
	_, err = f.svc.EditarInstrumento(ctx, f.coord, i, notas.EditarInstrumentoReq{Peso: texto("2")})
	quer403(t, "coordenação edita instrumento", err)
	// A coordenação lê tudo.
	if _, err := f.svc.ConsultarGrade(ctx, f.coord, f.turma, f.mat, f.per[0]); err != nil {
		t.Errorf("a coordenação lê a grade: %v", err)
	}
	if _, err := f.svc.ListarInstrumentos(ctx, f.coord, f.turma, f.mat, f.per[0], false); err != nil {
		t.Errorf("a coordenação lê os instrumentos: %v", err)
	}
}

// Provisório da D-87: o professor só vê a modalidade; a administração e a coordenação escolhem.
func TestModalidadeProfessor403(t *testing.T) {
	f := novaFixtura(t)
	for _, ator := range []dominio.Ator{f.laura, f.otavio} {
		_, err := f.svc.AlterarModalidades(ctx, ator, f.turma, f.mat, alteracaoModalidade(f.per[0], "notas"))
		quer403(t, "professor altera a modalidade", err)
	}
	if n := f.contar(`SELECT count(*) FROM modalidade_periodo`); n != 0 {
		t.Errorf("nada foi gravado: %d", n)
	}
	for _, ator := range []dominio.Ator{f.coord, f.admin} {
		if _, err := f.svc.AlterarModalidades(ctx, ator, f.turma, f.mat, alteracaoModalidade(f.per[0], "notas")); err != nil {
			t.Errorf("a coordenação e a administração escolhem: %v", err)
		}
	}
}

// CT-34 e CT-35: aluno de outra turma no lote é 422, e nada é gravado.
func TestNotasAlunoDeOutraTurma422(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	i := f.instrumento(0, "P1", "1", "10", "fora")
	_, err := f.lancar(f.laura, 0, nota(i, f.alunos[0], "7"), nota(i, f.alunoB, "7"))
	e := quer(t, "CT-34 aluno de outra turma", err, dominio.TipoRegraViolada, "ALUNO_FORA_DA_TURMA")
	if e != nil && e.Campos["alteracoes.1.alunoId"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}
	if n := f.contar(`SELECT count(*) FROM nota_lancada`); n != 0 {
		t.Errorf("CT-35 nada gravado: %d", n)
	}
}

// T10 do M9a: um instrumento de outra turma no lote é 422, mesmo quando a professora também ensina naquela
// turma. A conferência é contra o vínculo do lote (turma × disciplina × período), e não contra "o ator tem
// vínculo com a turma do instrumento". A mensagem é a mesma de um id que não existe, e nada é gravado nem auditado.
func TestNotasInstrumentoDeOutraTurma422(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	_, err := f.esc.DefinirVinculos(ctx, f.admin, f.turmaB, []escolar.VinculoNovo{{DisciplinaID: f.mat, ProfessorID: &f.laura.UsuarioID}})
	f.ok(err)
	_, err = f.svc.AlterarModalidades(ctx, f.admin, f.turmaB, f.mat, alteracaoModalidade(f.per[0], "notas"))
	f.ok(err)
	doOitavo, err := f.svc.CriarInstrumento(ctx, f.laura, f.turmaB, novoInstrumento(f.mat, f.per[0], "B1", "1", "10", "fora", f.dataNoPeriodo(0)))
	f.ok(err)

	_, err = f.lancar(f.laura, 0, nota(doOitavo.ID, f.alunos[0], "7"))
	alheio := quer(t, "instrumento do 8ºB no lote do 7ºA", err, dominio.TipoRegraViolada, "INSTRUMENTO_FORA_DO_CONTEXTO")
	_, err = f.lancar(f.laura, 0, nota(uuid.New(), f.alunos[0], "7"))
	inexistente := quer(t, "instrumento inexistente", err, dominio.TipoRegraViolada, "INSTRUMENTO_FORA_DO_CONTEXTO")
	if alheio != nil && inexistente != nil && alheio.Campos["alteracoes.0.instrumentoId"] != inexistente.Campos["alteracoes.0.instrumentoId"] {
		t.Errorf("a mensagem não pode distinguir o instrumento alheio do inexistente: %v × %v", alheio.Campos, inexistente.Campos)
	}
	if n := f.contar(`SELECT count(*) FROM nota_lancada`); n != 0 {
		t.Errorf("nada gravado: %d", n)
	}
	if n := f.auditorias("nota_lancada", dominio.AcaoCadastro); n != 0 {
		t.Errorf("nada auditado: %d", n)
	}
}

// D-19: turma desativada é só leitura, exceto para a administração.
func TestNotasTurmaInativa(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	i := f.instrumento(0, "P1", "1", "10", "fora")
	_, err := f.banco.Pool.Exec(ctx, `UPDATE turma SET ativa = false WHERE id = $1`, f.turma)
	f.ok(err)
	_, err = f.lancar(f.laura, 0, nota(i, f.alunos[0], "7"))
	quer(t, "professor lança em turma desativada", err, dominio.TipoProibido, "TURMA_INATIVA")
	_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.mat, f.per[0], "P2", "1", "10", "fora", f.dataNoPeriodo(0)))
	quer(t, "professor cria instrumento em turma desativada", err, dominio.TipoProibido, "TURMA_INATIVA")
	_, err = f.svc.AlterarModalidades(ctx, f.coord, f.turma, f.mat, alteracaoModalidade(f.per[1], "notas"))
	quer(t, "coordenação altera modalidade em turma desativada", err, dominio.TipoProibido, "TURMA_INATIVA")
	if _, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0]); err != nil {
		t.Errorf("a leitura continua: %v", err)
	}
	if _, err := f.lancar(f.admin, 0, nota(i, f.alunos[0], "7")); err != nil {
		t.Errorf("a administração lança: %v", err)
	}
}

// O aluno inativo aceita lançamento (como a grade de objetivos), mas a nota dele não entra na média da turma.
func TestNotaDeAlunoInativo(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	i := f.instrumento(0, "P1", "1", "10", "fora")
	_, err := f.lancar(f.laura, 0, nota(i, f.alunos[0], "8"), nota(i, f.alunos[1], "4"))
	f.ok(err)
	_, err = f.banco.Pool.Exec(ctx, `UPDATE aluno SET ativo = false, data_saida = '2026-03-01' WHERE id = $1`, f.alunos[1].ID)
	f.ok(err)
	g, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	if len(g.Alunos) != 3 || len(g.MediasPorAluno) != 2 {
		t.Errorf("a grade lista os três, mas só calcula os ativos: %d alunos, %d médias", len(g.Alunos), len(g.MediasPorAluno))
	}
	if m := g.MediaPorInstrumento[0]; txt(m.Media) != "8.0" || m.Lancados != 1 {
		t.Errorf("a nota do inativo não entra na média da turma: %+v", m)
	}
	// o lançamento para o aluno inativo é aceito
	if _, err := f.lancar(f.laura, 0, nota(i, f.alunos[1], "5")); err != nil {
		t.Errorf("lançar para o inativo: %v", err)
	}
}
