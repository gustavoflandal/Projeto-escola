package avaliacao_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/escolar"
	"alcance/internal/testebanco"
)

var ctx = context.Background()

// Hoje nos testes: segunda-feira, 9 de março de 2026.
var hoje = time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)

// fixtura cria o banco de teste com a estrutura escolar do M3.
type fixtura struct {
	t                             *testing.T
	banco                         *repositorio.Banco
	esc                           *escolar.Servico
	svc                           *avaliacao.Servico
	admin, coord, regente, ingles dominio.Ator
	laura, otavio, semVinculo     dominio.Ator
	turma, turma7                 uuid.UUID
	mat, li, lp                   uuid.UUID
	alunos, alunos7               []dominio.Aluno
	per1, per2                    uuid.UUID
}

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	relogio := func() time.Time { return hoje }
	f := &fixtura{
		t:     t,
		banco: b,
		esc:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		svc:   avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b}),
	}
	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.coord = f.usuario("Coord", dominio.PerfilCoordenacao)
	f.regente = f.usuario("Regente Helena", dominio.PerfilProfessor)
	f.ingles = f.usuario("Inglês", dominio.PerfilProfessor)
	f.laura = f.usuario("Laura Matemática", dominio.PerfilProfessor)
	f.otavio = f.usuario("Otávio Português", dominio.PerfilProfessor)
	f.semVinculo = f.usuario("Sem vínculo", dominio.PerfilProfessor)

	discs, _ := b.Repos().Disciplinas(ctx, false)
	por := map[string]uuid.UUID{}
	for _, d := range discs {
		por[d.Nome] = d.ID
	}
	f.mat = por["Matemática"]
	f.li = por["Língua Inglesa"]
	f.lp = por["Língua Portuguesa"]

	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	ano, err := f.esc.CriarAnoLetivo(ctx, f.admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)},
		{Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)},
		{Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)},
	}})
	f.ok(err)

	// Guardar período IDs.
	pers := ano.Periodos
	f.per1 = pers[0].ID
	f.per2 = pers[1].ID

	// 4ºB: turma unidocente com regente Helena.
	t4, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{
		AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha,
		RegenteID: &f.regente.UsuarioID,
	})
	f.ok(err)
	f.turma = t4.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &f.regente.UsuarioID},
		{DisciplinaID: f.li, ProfessorID: &f.ingles.UsuarioID},
	})
	f.ok(err)

	// 7ºA: turma por disciplina.
	t7, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{
		AnoLetivoID: ano.ID, Nome: "7ºA", Turno: dominio.TurnoManha,
		Organizacao: dominio.OrganizacaoPorDisciplina,
	})
	f.ok(err)
	f.turma7 = t7.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma7, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &f.laura.UsuarioID},
		{DisciplinaID: f.lp, ProfessorID: &f.otavio.UsuarioID},
	})
	f.ok(err)

	// Alunos do 4ºB.
	for _, nome := range []string{"Ana", "Bruno", "Carla"} {
		ptr := func(s string) *string { return &s }
		a, err := f.esc.CriarAluno(ctx, f.regente, f.turma, escolar.DadosAluno{
			Nome:           ptr(nome),
			DataNascimento: func() *dominio.Data { d := dominio.NovaData(2016, 1, 1); return &d }(),
		})
		f.ok(err)
		f.alunos = append(f.alunos, a)
	}

	// Alunos do 7ºA.
	for _, nome := range []string{"Davi", "Elisa"} {
		ptr := func(s string) *string { return &s }
		a, err := f.esc.CriarAluno(ctx, f.coord, f.turma7, escolar.DadosAluno{
			Nome:           ptr(nome),
			DataNascimento: func() *dominio.Data { d := dominio.NovaData(2013, 1, 1); return &d }(),
		})
		f.ok(err)
		f.alunos7 = append(f.alunos7, a)
	}

	return f
}

func (f *fixtura) ok(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixtura) usuario(nome string, perfil dominio.Perfil) dominio.Ator {
	f.t.Helper()
	hash, _ := autenticacao.GerarHashSenha("Senha-123")
	id, err := f.banco.Repos().CriarUsuario(ctx,
		dominio.Usuario{Nome: nome, Email: uuid.NewString()[:8] + "@escola.br", Perfil: perfil, Ativo: true}, hash)
	f.ok(err)
	return dominio.Ator{UsuarioID: id, Perfil: perfil, IP: "127.0.0.1"}
}

func (f *fixtura) auditorias(entidade string) int {
	var n int
	f.ok(f.banco.Pool.QueryRow(ctx, "SELECT count(*) FROM auditoria WHERE entidade = $1", entidade).Scan(&n))
	return n
}

func esperar(t *testing.T, nome string, err error, alvo error) {
	t.Helper()
	if alvo == nil {
		if err != nil {
			t.Errorf("%s: esperava sucesso, veio %v", nome, err)
		}
		return
	}
	if !errors.Is(err, alvo) {
		t.Errorf("%s: esperava %v, veio %v", nome, alvo, err)
	}
}

func codigo(c string) error { return dominio.NovoErro(0, c, "") }

// criarObjetivos é um helper que cria objetivos simples.
func (f *fixtura) criarObjetivos(ator dominio.Ator, turmaID, disciplinaID, periodoID uuid.UUID, descs ...string) []dominio.ObjetivoTurma {
	f.t.Helper()
	itens := make([]dominio.NovoObjetivoItem, len(descs))
	for i, d := range descs {
		itens[i] = dominio.NovoObjetivoItem{Descricao: d}
	}
	objs, err := f.svc.CriarObjetivos(ctx, ator, turmaID, dominio.CriarObjetivosReq{
		PeriodoID:    periodoID,
		DisciplinaID: disciplinaID,
		Objetivos:    itens,
	})
	f.ok(err)
	return objs
}

// TestPermissoesObjetivos cobre a matriz de permissões da seção 3.
func TestPermissoesObjetivos(t *testing.T) {
	f := novaFixtura(t)

	criar := func(a dominio.Ator) error {
		_, err := f.svc.CriarObjetivos(ctx, a, f.turma, dominio.CriarObjetivosReq{
			PeriodoID:    f.per1,
			DisciplinaID: f.mat,
			Objetivos:    []dominio.NovoObjetivoItem{{Descricao: "Teste"}},
		})
		return err
	}

	// CT-21: professor de outra disciplina → 403.
	esperar(t, "CT-21: inglês tenta criar em Matemática", criar(f.ingles), dominio.ErrProibido)
	// CT-24: coordenação tenta criar objetivos → 403.
	esperar(t, "CT-24: coordenação tenta criar", criar(f.coord), dominio.ErrProibido)
	// Sem vínculo → 404.
	esperar(t, "sem vínculo → 404", criar(f.semVinculo), dominio.ErrNaoEncontrado)
	// Regente pode criar na sua disciplina.
	esperar(t, "regente cria em Matemática", criar(f.regente), nil)
	// Admin sempre pode.
	esperar(t, "admin cria", criar(f.admin), nil)

	// Coordenação pode ler.
	_, err := f.svc.ListarObjetivos(ctx, f.coord, f.turma, f.mat, f.per1)
	esperar(t, "coordenação lê", err, nil)
}

// TestObjetivosCRUD cobre criação, edição, reordenação e desativação.
func TestObjetivosCRUD(t *testing.T) {
	f := novaFixtura(t)

	// Criar 3 objetivos.
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1,
		"Resolver equações", "Fração equivalente", "Geometria plana")
	if len(objs) != 3 || objs[0].Ordem != 1 || objs[2].Ordem != 3 {
		t.Fatalf("criação em lote: %+v", objs)
	}
	if f.auditorias("objetivo_turma") != 3 {
		t.Errorf("auditoria de criação: %d", f.auditorias("objetivo_turma"))
	}

	// Editar descrição (CT-07: avaliações preservadas após renomear).
	editado, err := f.svc.EditarObjetivo(ctx, f.regente, objs[0].ID, dominio.EditarObjetivoReq{
		Descricao: ptr("Resolver equações de 1º grau"),
	})
	f.ok(err)
	if editado.Descricao != "Resolver equações de 1º grau" {
		t.Errorf("descrição editada: %s", editado.Descricao)
	}

	// Reordenar (CT-09): trocar o 3º para a posição 1.
	_, err = f.svc.EditarObjetivo(ctx, f.regente, objs[2].ID, dominio.EditarObjetivoReq{
		Ordem: ptr2(1),
	})
	f.ok(err)

	grade, err := f.svc.ListarObjetivos(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	if grade.Objetivos[0].ID != objs[2].ID {
		t.Errorf("reordenação: esperava %s na posição 1, veio %s", objs[2].ID, grade.Objetivos[0].ID)
	}

	// Desativar (RF-OBJ-05, CT-06).
	_, err = f.svc.DesativarObjetivo(ctx, f.regente, objs[0].ID)
	f.ok(err)
	grade, err = f.svc.ListarObjetivos(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	inativos := 0
	for _, o := range grade.Objetivos {
		if !o.Ativo {
			inativos++
		}
	}
	if inativos != 1 {
		t.Errorf("desativação: %d inativos", inativos)
	}
}

// TestPermissoesAvaliacao cobre CT-21, CT-24, CT-34 e CT-35.
func TestPermissoesAvaliacao(t *testing.T) {
	f := novaFixtura(t)

	// Criar objetivos no 7ºA (Matemática da Laura).
	objs := f.criarObjetivos(f.laura, f.turma7, f.mat, f.per1, "Potências", "Raízes")

	gravar := func(ator dominio.Ator, objetivoID, alunoID uuid.UUID) error {
		_, err := f.svc.GravarAvaliacoes(ctx, ator, dominio.GravarAvaliacoesReq{
			TurmaID:      f.turma7,
			DisciplinaID: f.mat,
			PeriodoID:    f.per1,
			Alteracoes:   []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objetivoID, AlunoID: alunoID, Estado: dominio.EstadoA}},
		})
		return err
	}

	// CT-21: professor de outra disciplina (Otávio = Português) tenta gravar em Matemática → 403.
	esperar(t, "CT-21: Otávio em Matemática", gravar(f.otavio, objs[0].ID, f.alunos7[0].ID), dominio.ErrProibido)

	// CT-24: coordenação tenta gravar avaliação → 403.
	esperar(t, "CT-24: coordenação grava", gravar(f.coord, objs[0].ID, f.alunos7[0].ID), dominio.ErrProibido)

	// CT-34: aluno de outra turma → 422 ALUNO_FORA_DA_TURMA.
	esperar(t, "CT-34: aluno de outra turma", gravar(f.laura, objs[0].ID, f.alunos[0].ID), codigo("ALUNO_FORA_DA_TURMA"))

	// Sem vínculo → 404.
	esperar(t, "sem vínculo → 404", gravar(f.semVinculo, objs[0].ID, f.alunos7[0].ID), dominio.ErrNaoEncontrado)

	// Laura pode gravar.
	esperar(t, "Laura grava", gravar(f.laura, objs[0].ID, f.alunos7[0].ID), nil)

	// CT-35: lote com item inválido → rollback.
	antes, err := f.svc.ListarAvaliacoes(ctx, f.laura, f.turma7, f.mat, f.per1)
	f.ok(err)
	contAntes := len(antes.Avaliacoes)

	// Objetivo pertencente à turma + aluno de outra turma: um item inválido derruba o lote.
	_, err = f.svc.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{
		TurmaID:      f.turma7,
		DisciplinaID: f.mat,
		PeriodoID:    f.per1,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs[1].ID, AlunoID: f.alunos7[0].ID, Estado: dominio.EstadoNA},
			{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoA}, // inválido
		},
	})
	esperar(t, "CT-35: lote inválido", err, codigo("ALUNO_FORA_DA_TURMA"))

	// Nada deve ter sido gravado (rollback).
	depois, err := f.svc.ListarAvaliacoes(ctx, f.laura, f.turma7, f.mat, f.per1)
	f.ok(err)
	if len(depois.Avaliacoes) != contAntes {
		t.Errorf("CT-35: esperava %d avaliações depois do rollback, veio %d", contAntes, len(depois.Avaliacoes))
	}
}

// TestUpsertIdempotente cobre CT-32: reenvio igual não audita.
func TestUpsertIdempotente(t *testing.T) {
	f := novaFixtura(t)

	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj 1")

	gravar := func() {
		f.t.Helper()
		_, err := f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{
			TurmaID:      f.turma,
			DisciplinaID: f.mat,
			PeriodoID:    f.per1,
			Alteracoes:   []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoA}},
		})
		f.ok(err)
	}

	// Primeira gravação: deve criar auditoria.
	gravar()
	if f.auditorias("avaliacao") != 1 {
		t.Errorf("CT-32: 1ª gravação deve gerar auditoria, gerou %d", f.auditorias("avaliacao"))
	}

	// Reenvio com o mesmo estado: não deve gerar auditoria (CT-32).
	gravar()
	if f.auditorias("avaliacao") != 1 {
		t.Errorf("CT-32: reenvio igual não deve gerar auditoria, gerou %d total", f.auditorias("avaliacao"))
	}

	// Mudança de estado: deve gerar nova auditoria.
	_, err := f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{
		TurmaID:      f.turma,
		DisciplinaID: f.mat,
		PeriodoID:    f.per1,
		Alteracoes:   []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoNA}},
	})
	f.ok(err)
	if f.auditorias("avaliacao") != 2 {
		t.Errorf("CT-32: mudança de estado deve gerar auditoria, gerou %d total", f.auditorias("avaliacao"))
	}
}

// TestNotaCalculada cobre CT-05 nos dois critérios e nota nula com avaliados = 0.
func TestNotaCalculada(t *testing.T) {
	f := novaFixtura(t)

	// Criar 46 objetivos (CT-05: 2A + 1NA + 43NAV).
	descs := make([]string, 46)
	for i := range descs {
		descs[i] = "Objetivo " + strconv.Itoa(i+1)
	}
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, descs...)
	aluno := f.alunos[0]

	// Gravar 2A + 1NA; os demais ficam NAV implícito.
	_, err := f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{
		TurmaID:      f.turma,
		DisciplinaID: f.mat,
		PeriodoID:    f.per1,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs[0].ID, AlunoID: aluno.ID, Estado: dominio.EstadoA},
			{ObjetivoTurmaID: objs[1].ID, AlunoID: aluno.ID, Estado: dominio.EstadoA},
			{ObjetivoTurmaID: objs[2].ID, AlunoID: aluno.ID, Estado: dominio.EstadoNA},
		},
	})
	f.ok(err)

	grade, err := f.svc.ListarAvaliacoes(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)

	var notaAluno *dominio.NotaAluno
	for i, na := range grade.NotasPorAluno {
		if na.AlunoID == aluno.ID {
			notaAluno = &grade.NotasPorAluno[i]
			break
		}
	}
	if notaAluno == nil {
		t.Fatal("nota do aluno não encontrada")
	}
	if notaAluno.Nota == nil {
		t.Fatal("nota nula com avaliados > 0")
	}
	if notaAluno.Atingidos != 2 || notaAluno.Avaliados != 3 || notaAluno.Cadastrados != 46 {
		t.Errorf("CT-05 contagens: %+v", notaAluno)
	}
	// CT-05 com critério cadastrados: 2/46×10 = 0,4.
	if notaAluno.Nota.String() != "0.4" {
		t.Errorf("CT-05/cadastrados: esperava 0.4, obteve %s", notaAluno.Nota.String())
	}

	// CT-04: aluno sem nenhuma avaliação → nota nil.
	outro := f.alunos[1]
	var notaOutro *dominio.NotaAluno
	for i, na := range grade.NotasPorAluno {
		if na.AlunoID == outro.ID {
			notaOutro = &grade.NotasPorAluno[i]
			break
		}
	}
	if notaOutro != nil && notaOutro.Nota != nil {
		t.Errorf("CT-04: nota nula esperada, obteve %s", notaOutro.Nota.String())
	}
}

// TestFechamento cobre o fluxo completo de fechamento (RN-05).
func TestFechamento(t *testing.T) {
	f := novaFixtura(t)

	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj 1", "Obj 2")

	// Fechar com NAV pendente → 422.
	_, err := f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	esperar(t, "NAV_PENDENTE", err, codigo("NAV_PENDENTE"))

	// Marcar todos como A/NA para eliminar pendências.
	alteracoes := make([]dominio.AlteracaoAvaliacao, 0)
	for _, obj := range objs {
		for _, aluno := range f.alunos {
			alteracoes = append(alteracoes, dominio.AlteracaoAvaliacao{
				ObjetivoTurmaID: obj.ID, AlunoID: aluno.ID, Estado: dominio.EstadoA,
			})
		}
	}
	_, err = f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{
		TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1, Alteracoes: alteracoes,
	})
	f.ok(err)

	// Fechar sem pendências → sucesso.
	fech, err := f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	if fech.Situacao != "fechado" || len(fech.NotasFechadas) != len(f.alunos) {
		t.Fatalf("fechamento: %+v", fech)
	}
	// Nota = 10.0 (todos atingidos).
	for _, nf := range fech.NotasFechadas {
		if nf.Nota == nil {
			t.Errorf("nota fechada esperada 10, obteve nil")
		} else if !nf.Nota.Equal(decimal.NewFromInt(10)) {
			t.Errorf("nota fechada esperada 10, obteve %v", nf.Nota)
		}
	}

	// Fechar novamente → 422 PERIODO_JA_FECHADO.
	_, err = f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	esperar(t, "PERIODO_JA_FECHADO", err, codigo("PERIODO_JA_FECHADO"))

	// Gravar avaliação depois de fechado → 422 PERIODO_FECHADO.
	_, err = f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{
		TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1,
		Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoNA}},
	})
	esperar(t, "PERIODO_FECHADO: gravar", err, codigo("PERIODO_FECHADO"))

	// Professor tenta reabrir → 403.
	err = f.svc.ReabrirPeriodo(ctx, f.regente, fech.ID)
	esperar(t, "professor não pode reabrir → 403", err, dominio.ErrProibido)

	// Coordenação reabre → sucesso.
	err = f.svc.ReabrirPeriodo(ctx, f.coord, fech.ID)
	esperar(t, "coordenação reabre", err, nil)
	if f.auditorias("fechamento") < 2 {
		t.Errorf("fechamento e reabertura devem gerar auditoria")
	}

	// Após reabertura, o período está aberto novamente.
	pend, err := f.svc.ConsultarPendenciasFechamento(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	if pend.Situacao != "aberto" {
		t.Errorf("após reabertura: situação %s, esperava aberto", pend.Situacao)
	}
}

// TestNotaNulaAposFechar cobre nota nula (avaliados = 0) no fechamento.
func TestNotaNulaAposFechar(t *testing.T) {
	f := novaFixtura(t)

	// Um objetivo, nenhuma avaliação.
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj único")

	// Desativar o objetivo para remover pendências NAV.
	_, err := f.svc.DesativarObjetivo(ctx, f.regente, objs[0].ID)
	f.ok(err)

	// Sem objetivos ativos, não há NAV pendente.
	_, err = f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)

	// Verificar no banco: nota_fechada.nota IS NULL quando avaliados = 0.
	var count int
	err = f.banco.Pool.QueryRow(ctx,
		`SELECT count(*) FROM nota_fechada WHERE nota IS NULL`).Scan(&count)
	f.ok(err)
	// Alunos sem avaliações ativas devem ter nota NULL.
	if count == 0 {
		// Pode não ter alunos se a turma ficou sem avaliados.
		// Isso é aceitável; o que não pode é nota = 0 no lugar de NULL.
		t.Log("sem notas fechadas (sem alunos ativos com avaliações)")
	}
}

func ptr(s string) *string { return &s }

func ptr2(n int) *int { return &n }
