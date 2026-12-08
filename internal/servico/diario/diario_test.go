package diario_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/testebanco"
)

var ctx = context.Background()

// Hoje nos testes: sexta-feira, 6 de março de 2026.
var hoje = time.Date(2026, 3, 6, 10, 0, 0, 0, time.Local)

func data(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }

func ptr[T any](v T) *T { return &v }

// fixtura: 4ºB com regente (Matemática da regente, Inglês do especialista) e
// 7ºA por disciplina (Matemática da Laura, Português do Otávio), com dias
// letivos de 2 a 6 de março (seg. a sex.).
type fixtura struct {
	t                                         *testing.T
	banco                                     *repositorio.Banco
	esc                                       *escolar.Servico
	svc                                       *diario.Servico
	admin, coord, regente, ingles, semVinculo dominio.Ator
	laura, otavio                             dominio.Ator
	turma, turma7                             uuid.UUID
	mat, li, lp                               uuid.UUID
	alunos, alunos7                           []dominio.Aluno
}

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	relogio := func() time.Time { return hoje }
	f := &fixtura{t: t, banco: b, esc: escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		svc: diario.Novo(aplicacao.ArmazemDiario{Banco: b}, relogio)}
	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.coord = f.usuario("Coordenação", dominio.PerfilCoordenacao)
	f.regente = f.usuario("Regente", dominio.PerfilProfessor)
	f.ingles = f.usuario("Especialista", dominio.PerfilProfessor)
	f.semVinculo = f.usuario("Sem vínculo", dominio.PerfilProfessor)
	f.laura = f.usuario("Laura", dominio.PerfilProfessor)
	f.otavio = f.usuario("Otávio", dominio.PerfilProfessor)

	discs, _ := b.Repos().Disciplinas(ctx, false)
	por := map[string]uuid.UUID{}
	for _, d := range discs {
		por[d.Nome] = d.ID
	}
	f.mat, f.li, f.lp = por["Matemática"], por["Língua Inglesa"], por["Língua Portuguesa"]

	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	ano, err := f.esc.CriarAnoLetivo(ctx, f.admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)}, {Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)}, {Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)}}})
	f.ok(err)

	t4, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &f.regente.UsuarioID})
	f.ok(err)
	f.turma = t4.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &f.regente.UsuarioID}, {DisciplinaID: f.li, ProfessorID: &f.ingles.UsuarioID}})
	f.ok(err)

	t7, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "7ºA", Turno: dominio.TurnoManha, Organizacao: dominio.OrganizacaoPorDisciplina})
	f.ok(err)
	f.turma7 = t7.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma7, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &f.laura.UsuarioID}, {DisciplinaID: f.lp, ProfessorID: &f.otavio.UsuarioID}})
	f.ok(err)

	for _, turma := range []uuid.UUID{f.turma, f.turma7} {
		_, err = f.esc.IncluirDias(ctx, f.admin, turma, escolar.NovosDias{Datas: []dominio.Data{
			d(3, 2), d(3, 3), d(3, 4), d(3, 5), d(3, 6), d(3, 9)}})
		f.ok(err)
	}
	for _, n := range []string{"Ana", "Bruno", "Carla"} {
		a, err := f.esc.CriarAluno(ctx, f.regente, f.turma, escolar.DadosAluno{Nome: ptr(n), DataNascimento: ptr(dominio.NovaData(2016, 1, 1))})
		f.ok(err)
		f.alunos = append(f.alunos, a)
	}
	for _, n := range []string{"Davi", "Elisa"} {
		a, err := f.esc.CriarAluno(ctx, f.coord, f.turma7, escolar.DadosAluno{Nome: ptr(n), DataNascimento: ptr(dominio.NovaData(2013, 1, 1))})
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
	hash, _ := autenticacao.GerarHashSenha("Senha-de-teste-123")
	id, err := f.banco.Repos().CriarUsuario(ctx, dominio.Usuario{Nome: nome, Email: uuid.NewString()[:8] + "@escola.br", Perfil: perfil, Ativo: true}, hash)
	f.ok(err)
	return dominio.Ator{UsuarioID: id, Perfil: perfil, IP: "10.0.0.1"}
}

func (f *fixtura) todos(alunos []dominio.Aluno, e dominio.EstadoChamada) []diario.MarcacaoNova {
	var ms []diario.MarcacaoNova
	for _, a := range alunos {
		ms = append(ms, diario.MarcacaoNova{AlunoID: a.ID, Estado: e})
	}
	return ms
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

func TestChamadaDaTurmaComRegente(t *testing.T) {
	f := novaFixtura(t)
	dia, err := f.svc.Dia(ctx, f.regente, f.turma, data(3, 2))
	f.ok(err)
	if len(dia.Aulas) != 1 || len(dia.Alunos) != 3 || !dia.Aulas[0].Lancar || dia.Aulas[0].Situacao != dominio.ChamadaPendente ||
		dia.Aulas[0].Disciplina != nil || dia.Aulas[0].Professor == nil || *dia.Periodo != 1 || dia.Aulas[0].Totais.SemMarcacao != 3 {
		t.Fatalf("dia da turma com regente: %+v", dia)
	}

	a, err := f.svc.GravarChamada(ctx, f.regente, f.turma, data(3, 2), 1, f.todos(f.alunos, dominio.Presente))
	f.ok(err)
	if a.Situacao != dominio.ChamadaCompleta || a.Totais.Presentes != 3 || f.auditorias("chamada") != 3 {
		t.Fatalf("todos presentes: %+v, auditoria %d", a, f.auditorias("chamada"))
	}
	// CT-31: reenviar não duplica nem audita.
	_, err = f.svc.GravarChamada(ctx, f.regente, f.turma, data(3, 2), 1, f.todos(f.alunos, dominio.Presente))
	f.ok(err)
	var linhas int
	f.ok(f.banco.Pool.QueryRow(ctx, "SELECT count(*) FROM chamada").Scan(&linhas))
	if linhas != 3 || f.auditorias("chamada") != 3 {
		t.Errorf("CT-31: %d linhas e %d auditorias", linhas, f.auditorias("chamada"))
	}

	// FJ exige justificativa; P descarta a justificativa enviada.
	_, err = f.svc.GravarChamada(ctx, f.regente, f.turma, data(3, 2), 1, []diario.MarcacaoNova{{AlunoID: f.alunos[1].ID, Estado: dominio.FaltaJustificada, Justificativa: ptr("  ")}})
	var e *dominio.Erro
	if !errors.As(err, &e) || e.Campos["marcacoes.0.justificativa"] == "" {
		t.Errorf("FJ sem justificativa: %v", err)
	}
	a, err = f.svc.GravarChamada(ctx, f.regente, f.turma, data(3, 2), 1, []diario.MarcacaoNova{
		{AlunoID: f.alunos[1].ID, Estado: dominio.FaltaJustificada, Justificativa: ptr(" Declaração apresentada pela família ")},
		{AlunoID: f.alunos[2].ID, Estado: dominio.Presente, Justificativa: ptr("ignorada")}})
	f.ok(err)
	if a.Totais.Justificadas != 1 || a.Totais.Presentes != 2 || f.auditorias("chamada") != 4 {
		t.Errorf("só a alteração é auditada: %+v, %d", a.Totais, f.auditorias("chamada"))
	}
	for _, m := range a.Marcacoes {
		if m.AlunoID == f.alunos[1].ID && (m.Justificativa == nil || *m.Justificativa != "Declaração apresentada pela família") {
			t.Errorf("justificativa aparada: %+v", m)
		}
		if m.AlunoID == f.alunos[2].ID && m.Justificativa != nil {
			t.Errorf("P não guarda justificativa: %+v", m)
		}
	}
	_, err = f.svc.GravarChamada(ctx, f.regente, f.turma, data(3, 2), 1, []diario.MarcacaoNova{{AlunoID: f.alunos[0].ID, Estado: "X"}, {AlunoID: f.alunos[0].ID, Estado: dominio.Falta}})
	if !errors.As(err, &e) || e.Campos["marcacoes.0.estado"] == "" || e.Campos["marcacoes.1.alunoId"] == "" {
		t.Errorf("estado inválido e aluno repetido: %v", err)
	}
}

// Matriz de permissões do M2 (seção 2 do contrato; CT-20, CT-22).
func TestPermissoesDaChamada(t *testing.T) {
	f := novaFixtura(t)
	marcar := func(a dominio.Ator, turma uuid.UUID, aula int, alunos []dominio.Aluno) error {
		_, err := f.svc.GravarChamada(ctx, a, turma, data(3, 2), aula, f.todos(alunos, dominio.Presente))
		return err
	}
	esperar(t, "CT-22: especialista na turma com regente", marcar(f.ingles, f.turma, 1, f.alunos), dominio.ErrProibido)
	esperar(t, "coordenação só lê", marcar(f.coord, f.turma, 1, f.alunos), dominio.ErrProibido)
	esperar(t, "CT-20: sem vínculo", marcar(f.semVinculo, f.turma, 1, f.alunos), dominio.ErrNaoEncontrado)
	esperar(t, "administração lança", marcar(f.admin, f.turma, 1, f.alunos), nil)
	esperar(t, "regente sem vínculo no 7ºA", marcar(f.regente, f.turma7, 1, f.alunos7), dominio.ErrNaoEncontrado)

	if dia, _ := f.svc.Dia(ctx, f.ingles, f.turma, data(3, 2)); len(dia.Aulas) != 1 || dia.Aulas[0].Lancar {
		t.Errorf("especialista lê sem lançar: %+v", dia.Aulas)
	}
	if _, err := f.svc.Dia(ctx, f.semVinculo, f.turma, data(3, 2)); !errors.Is(err, dominio.ErrNaoEncontrado) {
		t.Errorf("sem vínculo não lê: %v", err)
	}

	// Turma desativada (D-19): só a administração lança.
	_, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Ativa: ptr(false)})
	f.ok(err)
	esperar(t, "turma inativa", marcar(f.regente, f.turma, 1, f.alunos), codigo("TURMA_INATIVA"))
	if dia, _ := f.svc.Dia(ctx, f.regente, f.turma, data(3, 2)); dia.Aulas[0].Lancar {
		t.Error("turma inativa: lancar falso para o regente")
	}
	esperar(t, "admin na turma inativa", marcar(f.admin, f.turma, 1, f.alunos), nil)
}

func TestRegrasDeDataEAluno(t *testing.T) {
	f := novaFixtura(t)
	gravar := func(d dominio.Data, aula int, ms []diario.MarcacaoNova) error {
		_, err := f.svc.GravarChamada(ctx, f.regente, f.turma, d, aula, ms)
		return err
	}
	todos := f.todos(f.alunos, dominio.Presente)
	esperar(t, "data futura", gravar(data(3, 9), 1, todos), codigo("DATA_FUTURA"))
	esperar(t, "fora do calendário", gravar(data(2, 27), 1, todos), codigo("DIA_NAO_CADASTRADO"))
	esperar(t, "aula inexistente", gravar(data(3, 2), 2, todos), codigo("AULA_INEXISTENTE"))

	cal, err := f.esc.Calendario(ctx, f.regente, f.turma, 1)
	f.ok(err)
	for _, d := range cal.Dias {
		if d.Data.Equal(data(3, 3).Time) {
			_, err = f.esc.AlterarDia(ctx, f.regente, d.ID, escolar.AlteracaoDia{Letivo: ptr(false), MotivoNaoLetivo: ptr("Reunião")})
			f.ok(err)
		}
	}
	esperar(t, "CT-33: dia não letivo", gravar(data(3, 3), 1, todos), codigo("DIA_NAO_LETIVO"))
	if dia, _ := f.svc.Dia(ctx, f.regente, f.turma, data(3, 3)); len(dia.Aulas) != 0 || dia.DiaLetivo.Letivo || !dia.DiaLetivo.Cadastrado {
		t.Errorf("dia não letivo sem aulas: %+v", dia)
	}
	if dia, _ := f.svc.Dia(ctx, f.regente, f.turma, data(3, 9)); len(dia.Aulas) != 1 || dia.Aulas[0].Lancar {
		t.Errorf("dia futuro aparece, mas sem lançar: %+v", dia.Aulas)
	}

	// CT-34 e CT-35: um aluno de outra turma derruba o lote inteiro.
	lote := append(f.todos(f.alunos, dominio.Presente), diario.MarcacaoNova{AlunoID: f.alunos7[0].ID, Estado: dominio.Presente})
	esperar(t, "CT-35", gravar(data(3, 2), 1, lote), codigo("ALUNO_FORA_DA_CHAMADA"))
	if dia, _ := f.svc.Dia(ctx, f.regente, f.turma, data(3, 2)); dia.Aulas[0].Situacao != dominio.ChamadaPendente {
		t.Error("CT-35: nada deveria ter sido gravado")
	}

	// Aluno que saiu em 4/3 está na chamada de 3/3 (não letivo) e 2/3, mas não na de 5/3.
	f.ok(f.esc.DesativarAluno(ctx, f.regente, f.alunos[2].ID, ptr(data(3, 4))))
	if dia, _ := f.svc.Dia(ctx, f.regente, f.turma, data(3, 2)); len(dia.Alunos) != 3 {
		t.Errorf("antes da saída: %d alunos", len(dia.Alunos))
	}
	if dia, _ := f.svc.Dia(ctx, f.regente, f.turma, data(3, 5)); len(dia.Alunos) != 2 {
		t.Errorf("depois da saída: %d alunos", len(dia.Alunos))
	}
	esperar(t, "aluno que já saiu", gravar(data(3, 5), 1, []diario.MarcacaoNova{{AlunoID: f.alunos[2].ID, Estado: dominio.Presente}}), codigo("ALUNO_FORA_DA_CHAMADA"))
}

func TestTurmaPorDisciplinaComGradeHoraria(t *testing.T) {
	f := novaFixtura(t)
	if dia, _ := f.svc.Dia(ctx, f.laura, f.turma7, data(3, 2)); len(dia.Aulas) != 0 {
		t.Fatalf("sem grade, sem aulas: %+v", dia.Aulas)
	}
	grade := diario.NovaGrade{VigenteDesde: data(3, 2), Itens: []diario.ItemGradeNovo{
		{DiaSemana: 1, Ordem: 1, DisciplinaID: f.mat}, {DiaSemana: 1, Ordem: 2, DisciplinaID: f.mat}, {DiaSemana: 1, Ordem: 3, DisciplinaID: f.lp},
		{DiaSemana: 2, Ordem: 1, DisciplinaID: f.lp}}}
	_, err := f.svc.SalvarGradeHoraria(ctx, f.laura, f.turma7, grade)
	esperar(t, "professor não cadastra a grade", err, dominio.ErrProibido)
	_, err = f.svc.SalvarGradeHoraria(ctx, f.regente, f.turma, grade)
	esperar(t, "turma com regente", err, codigo("TURMA_COM_REGENTE"))
	_, err = f.svc.SalvarGradeHoraria(ctx, f.coord, f.turma7, diario.NovaGrade{VigenteDesde: data(3, 2), Itens: []diario.ItemGradeNovo{{DiaSemana: 1, Ordem: 1, DisciplinaID: f.li}}})
	esperar(t, "disciplina fora da turma", err, codigo("DISCIPLINA_FORA_DA_TURMA"))
	_, err = f.svc.SalvarGradeHoraria(ctx, f.coord, f.turma7, diario.NovaGrade{VigenteDesde: data(1, 5), Itens: []diario.ItemGradeNovo{
		{DiaSemana: 7, Ordem: 1, DisciplinaID: f.mat}, {DiaSemana: 1, Ordem: 13, DisciplinaID: f.mat}, {DiaSemana: 2, Ordem: 1, DisciplinaID: f.mat}, {DiaSemana: 2, Ordem: 1, DisciplinaID: f.lp}}})
	var e *dominio.Erro
	if !errors.As(err, &e) || e.Campos["vigenteDesde"] == "" || e.Campos["itens.0.diaSemana"] == "" || e.Campos["itens.1.ordem"] == "" || e.Campos["itens.3.ordem"] == "" {
		t.Errorf("validação da grade: %v", err)
	}
	g, err := f.svc.SalvarGradeHoraria(ctx, f.coord, f.turma7, grade)
	f.ok(err)
	if g.VigenteDesde == nil || len(g.Itens) != 4 || len(g.Versoes) != 1 || f.auditorias("grade_horaria") != 1 {
		t.Fatalf("grade gravada: %+v", g)
	}

	dia, err := f.svc.Dia(ctx, f.laura, f.turma7, data(3, 2))
	f.ok(err)
	if len(dia.Aulas) != 3 || !dia.Aulas[0].Lancar || !dia.Aulas[1].Lancar || dia.Aulas[2].Lancar ||
		dia.Aulas[0].Disciplina.ID != f.mat || dia.Aulas[2].Professor.ID != f.otavio.UsuarioID {
		t.Fatalf("aulas da segunda para a Laura: %+v", dia.Aulas)
	}
	gravar := func(a dominio.Ator, aula int) error {
		_, err := f.svc.GravarChamada(ctx, a, f.turma7, data(3, 2), aula, f.todos(f.alunos7, dominio.Presente))
		return err
	}
	esperar(t, "Laura na aula de Português", gravar(f.laura, 3), dominio.ErrProibido)
	esperar(t, "Laura na aula de Matemática", gravar(f.laura, 1), nil)
	esperar(t, "Otávio na aula de Português", gravar(f.otavio, 3), nil)
	esperar(t, "coordenação não lança", gravar(f.coord, 2), dominio.ErrProibido)
	esperar(t, "aula fora da grade", gravar(f.laura, 4), codigo("AULA_INEXISTENTE"))

	// Nova versão na mesma data troca a 1ª aula de segunda; a aula já gravada não muda.
	grade.Itens[0].DisciplinaID = f.lp
	_, err = f.svc.SalvarGradeHoraria(ctx, f.coord, f.turma7, grade)
	f.ok(err)
	dia, _ = f.svc.Dia(ctx, f.laura, f.turma7, data(3, 2))
	if dia.Aulas[0].Disciplina.ID != f.mat || !dia.Aulas[0].Lancar {
		t.Errorf("a aula gravada guarda a disciplina do dia (ADR-0015): %+v", dia.Aulas[0])
	}
	dia, _ = f.svc.Dia(ctx, f.laura, f.turma7, data(3, 9))
	if len(dia.Aulas) != 3 || dia.Aulas[0].Disciplina.ID != f.lp {
		t.Errorf("a grade nova vale nas aulas ainda não gravadas: %+v", dia.Aulas)
	}
	if gh, _ := f.svc.GradeHoraria(ctx, f.laura, f.turma7, ptr(data(3, 1))); gh.VigenteDesde != nil || len(gh.Itens) != 0 || len(gh.Versoes) != 1 {
		t.Errorf("antes da vigência não há grade: %+v", gh)
	}
}

func TestConteudo(t *testing.T) {
	f := novaFixtura(t)
	c, err := f.svc.GravarConteudo(ctx, f.regente, f.turma, data(3, 2), 1, diario.NovoConteudo{Texto: " Frações equivalentes ", DisciplinaIDs: []uuid.UUID{f.mat, f.mat}})
	f.ok(err)
	if c.Texto != "Frações equivalentes" || len(c.Disciplinas) != 1 || c.Disciplinas[0].ID != f.mat || f.auditorias("conteudo_aula") != 1 {
		t.Fatalf("conteúdo gravado: %+v", c)
	}
	_, err = f.svc.GravarConteudo(ctx, f.regente, f.turma, data(3, 2), 1, diario.NovoConteudo{Texto: "Frações equivalentes e simplificação"})
	f.ok(err)
	_, err = f.svc.GravarConteudo(ctx, f.regente, f.turma, data(3, 4), 1, diario.NovoConteudo{Texto: "Leitura compartilhada"})
	f.ok(err)
	_, err = f.svc.GravarConteudo(ctx, f.ingles, f.turma, data(3, 4), 1, diario.NovoConteudo{Texto: "x"})
	esperar(t, "especialista não registra o conteúdo do dia", err, dominio.ErrProibido)
	_, err = f.svc.GravarConteudo(ctx, f.regente, f.turma, data(3, 5), 1, diario.NovoConteudo{Texto: "x", DisciplinaIDs: []uuid.UUID{f.lp}})
	esperar(t, "disciplina fora da turma", err, codigo("DISCIPLINA_FORA_DA_TURMA"))
	_, err = f.svc.GravarConteudo(ctx, f.regente, f.turma, data(3, 5), 1, diario.NovoConteudo{Texto: ""})
	esperar(t, "texto vazio", err, dominio.ErrValidacao)

	l, err := f.svc.Conteudos(ctx, f.ingles, f.turma, 1, "", nil)
	f.ok(err)
	if len(l) != 2 || l[0].Data.Day() != 2 || l[1].Data.Day() != 4 {
		t.Fatalf("lista em ordem cronológica: %+v", l)
	}
	if l, _ := f.svc.Conteudos(ctx, f.regente, f.turma, 1, "SIMPLIFICACAO", nil); len(l) != 1 {
		t.Errorf("busca sem acento nem maiúsculas: %+v", l)
	}
	if l, _ := f.svc.Conteudos(ctx, f.regente, f.turma, 1, "%", nil); len(l) != 0 {
		t.Errorf("curinga vale como texto: %+v", l)
	}
	if l, _ := f.svc.Conteudos(ctx, f.regente, f.turma, 0, "", &f.mat); len(l) != 0 {
		t.Errorf("a segunda gravação tirou a disciplina: %+v", l)
	}
	if f.auditorias("conteudo_aula") != 3 {
		t.Errorf("auditoria do conteúdo: %d", f.auditorias("conteudo_aula"))
	}

	// Turma por disciplina: a disciplina é a da aula.
	_, err = f.svc.SalvarGradeHoraria(ctx, f.coord, f.turma7, diario.NovaGrade{VigenteDesde: data(3, 2), Itens: []diario.ItemGradeNovo{{DiaSemana: 1, Ordem: 1, DisciplinaID: f.mat}}})
	f.ok(err)
	_, err = f.svc.GravarConteudo(ctx, f.laura, f.turma7, data(3, 2), 1, diario.NovoConteudo{Texto: "Potências", DisciplinaIDs: []uuid.UUID{f.mat}})
	esperar(t, "sem disciplinas na turma por disciplina", err, dominio.ErrValidacao)
	_, err = f.svc.GravarConteudo(ctx, f.laura, f.turma7, data(3, 2), 1, diario.NovoConteudo{Texto: "Potências"})
	f.ok(err)
	if l, _ := f.svc.Conteudos(ctx, f.coord, f.turma7, 1, "", &f.mat); len(l) != 1 || l[0].Disciplina == nil || l[0].Disciplina.ID != f.mat {
		t.Errorf("filtro pela disciplina da aula: %+v", l)
	}
}

func TestGradeMensalEPendencias(t *testing.T) {
	f := novaFixtura(t)
	for _, d := range []int{2, 3, 4} {
		ms := f.todos(f.alunos, dominio.Presente)
		if d == 3 {
			ms[0].Estado = dominio.Falta
		}
		_, err := f.svc.GravarChamada(ctx, f.regente, f.turma, data(3, d), 1, ms)
		f.ok(err)
		_, err = f.svc.GravarConteudo(ctx, f.regente, f.turma, data(3, d), 1, diario.NovoConteudo{Texto: "Aula"})
		f.ok(err)
	}
	_, err := f.svc.GravarChamada(ctx, f.regente, f.turma, data(3, 5), 1, f.todos(f.alunos[:1], dominio.FaltaJustificada))
	if err == nil {
		t.Fatal("FJ sem justificativa deveria falhar")
	}
	_, err = f.svc.GravarChamada(ctx, f.regente, f.turma, data(3, 5), 1, []diario.MarcacaoNova{{AlunoID: f.alunos[0].ID, Estado: dominio.FaltaJustificada, Justificativa: ptr("Declaração da família")}})
	f.ok(err)

	g, err := f.svc.GradeMensal(ctx, f.ingles, f.turma, "2026-03", nil)
	f.ok(err)
	// Até hoje (6/3): dias 2 a 6; o 9 é futuro.
	if len(g.Aulas) != 5 || len(g.Alunos) != 3 || len(g.TotaisPorAula) != 5 {
		t.Fatalf("grade mensal: %d aulas, %d alunos", len(g.Aulas), len(g.Alunos))
	}
	ana := g.Alunos[0]
	if ana.Totais != (diario.Totais{Presentes: 2, Faltas: 1, Justificadas: 1}) || ana.Estados[4] != nil || *ana.Estados[1] != dominio.Falta {
		t.Errorf("linha da Ana: %+v", ana)
	}
	if g.TotaisPorAula[0] != (diario.Totais{Presentes: 3}) || g.Aulas[3].Situacao != dominio.ChamadaParcial || g.Aulas[4].Situacao != dominio.ChamadaPendente {
		t.Errorf("colunas: %+v %+v", g.TotaisPorAula, g.Aulas)
	}
	if _, err := f.svc.GradeMensal(ctx, f.coord, f.turma7, "2026-03", nil); !errors.Is(err, dominio.ErrValidacao) {
		t.Errorf("turma por disciplina exige a disciplina: %v", err)
	}
	if _, err := f.svc.GradeMensal(ctx, f.coord, f.turma, "março", nil); !errors.Is(err, dominio.ErrValidacao) {
		t.Errorf("mês inválido: %v", err)
	}

	// Pendências: dia 5 tem chamada (parcial), mas sem conteúdo; dia 6 sem nada.
	p, err := f.svc.Pendencias(ctx, f.regente, dominio.Paginacao{})
	f.ok(err)
	if p.Total != 2 || p.Itens[0].Data.Day() != 6 || !p.Itens[0].SemChamada || !p.Itens[0].SemConteudo ||
		p.Itens[1].Data.Day() != 5 || p.Itens[1].SemChamada || !p.Itens[1].SemConteudo {
		t.Fatalf("pendências da regente: %+v", p.Itens)
	}
	if p, _ := f.svc.Pendencias(ctx, f.ingles, dominio.Paginacao{}); p.Total != 0 {
		t.Errorf("especialista não lança chamada na turma com regente: %+v", p)
	}
	_, err = f.svc.SalvarGradeHoraria(ctx, f.coord, f.turma7, diario.NovaGrade{VigenteDesde: data(3, 2), Itens: []diario.ItemGradeNovo{
		{DiaSemana: 1, Ordem: 1, DisciplinaID: f.mat}, {DiaSemana: 5, Ordem: 1, DisciplinaID: f.lp}}})
	f.ok(err)
	if p, _ := f.svc.Pendencias(ctx, f.laura, dominio.Paginacao{}); p.Total != 1 || p.Itens[0].Disciplina.ID != f.mat || p.Itens[0].Turma.Nome != "7ºA" {
		t.Errorf("Laura vê só a sua aula: %+v", p.Itens)
	}
	if p, _ := f.svc.Pendencias(ctx, f.coord, dominio.Paginacao{Pagina: 2, TamanhoPagina: 2}); p.Total != 4 || len(p.Itens) != 2 {
		t.Errorf("coordenação vê todas as turmas, paginadas: %+v", p)
	}
	// D-18: dia sem registro histórico não é pendência.
	_, err = f.banco.Pool.Exec(ctx, "UPDATE dia_letivo SET sem_registro_historico = true WHERE data = '2026-03-06'")
	f.ok(err)
	if p, _ := f.svc.Pendencias(ctx, f.regente, dominio.Paginacao{}); p.Total != 1 {
		t.Errorf("D-18: %+v", p.Itens)
	}
}

// Achados da revisão de segurança do M2 (docs/qualidade/revisoes/2026-10-26-seguranca-m2.md).
func TestRevisaoDeSegurancaM2(t *testing.T) {
	f := novaFixtura(t)
	motivo := "Declaração apresentada pela família"
	_, err := f.svc.GravarChamada(ctx, f.regente, f.turma, data(3, 2), 1, []diario.MarcacaoNova{
		{AlunoID: f.alunos[0].ID, Estado: dominio.FaltaJustificada, Justificativa: &motivo}})
	f.ok(err)

	// A auditoria não guarda o texto da justificativa.
	var novo string
	f.ok(f.banco.Pool.QueryRow(ctx, "SELECT valor_novo::text FROM auditoria WHERE entidade = 'chamada'").Scan(&novo))
	if strings.Contains(novo, "Declaração") || !strings.Contains(novo, `"temJustificativa": true`) {
		t.Errorf("auditoria da chamada: %s", novo)
	}

	// O motivo só aparece para quem lança, gere, coordena ou administra.
	motivoVisto := func(a dominio.Ator) bool {
		dia, err := f.svc.Dia(ctx, a, f.turma, data(3, 2))
		f.ok(err)
		return dia.Aulas[0].Marcacoes[0].Justificativa != nil && dia.Aulas[0].Marcacoes[0].Estado == dominio.FaltaJustificada
	}
	if !motivoVisto(f.regente) || !motivoVisto(f.coord) || !motivoVisto(f.admin) || motivoVisto(f.ingles) {
		t.Error("motivo visível só para regente, coordenação e administração")
	}

	// Quem mudou de perfil (regente promovida a coordenação) deixa de lançar.
	promovida := dominio.Ator{UsuarioID: f.regente.UsuarioID, Perfil: dominio.PerfilCoordenacao}
	_, err = f.svc.GravarChamada(ctx, promovida, f.turma, data(3, 2), 1, f.todos(f.alunos, dominio.Presente))
	esperar(t, "regente com perfil de coordenação", err, dominio.ErrProibido)
	if dia, _ := f.svc.Dia(ctx, promovida, f.turma, data(3, 2)); dia.Aulas[0].Lancar {
		t.Error("lancar deveria ser falso para quem mudou de perfil")
	}

	// Lote vazio é recusado e não cria a aula.
	_, err = f.svc.GravarChamada(ctx, f.regente, f.turma, data(3, 4), 1, nil)
	esperar(t, "lote vazio", err, dominio.ErrValidacao)
	var aulas int
	f.ok(f.banco.Pool.QueryRow(ctx, "SELECT count(*) FROM aula a JOIN dia_letivo d ON d.id = a.dia_letivo_id WHERE d.data = '2026-03-04'").Scan(&aulas))
	if aulas != 0 {
		t.Error("lote vazio não deveria criar a aula")
	}

	// Conteúdo reenviado sem mudança não gera auditoria.
	for range 2 {
		_, err = f.svc.GravarConteudo(ctx, f.regente, f.turma, data(3, 2), 1, diario.NovoConteudo{Texto: "Frações", DisciplinaIDs: []uuid.UUID{f.mat}})
		f.ok(err)
	}
	if f.auditorias("conteudo_aula") != 1 {
		t.Errorf("conteúdo idempotente: %d auditorias", f.auditorias("conteudo_aula"))
	}

	// Regravar a grade da mesma data é auditado como alteração, com o estado anterior.
	g := diario.NovaGrade{VigenteDesde: data(3, 2), Itens: []diario.ItemGradeNovo{{DiaSemana: 1, Ordem: 1, DisciplinaID: f.mat}}}
	_, err = f.svc.SalvarGradeHoraria(ctx, f.coord, f.turma7, g)
	f.ok(err)
	g.Itens[0].DisciplinaID = f.lp
	_, err = f.svc.SalvarGradeHoraria(ctx, f.coord, f.turma7, g)
	f.ok(err)
	var acao, anterior string
	f.ok(f.banco.Pool.QueryRow(ctx, "SELECT acao::text, valor_anterior::text FROM auditoria WHERE entidade = 'grade_horaria' ORDER BY ocorrido_em DESC, id DESC LIMIT 1").Scan(&acao, &anterior))
	if acao != "alteracao" || !strings.Contains(anterior, f.mat.String()) {
		t.Errorf("auditoria da grade: %s %s", acao, anterior)
	}
}

// "Hoje" é a data no fuso da escola, não a do servidor em UTC.
func TestHojeNoFusoDaEscola(t *testing.T) {
	noite := time.Date(2026, 3, 6, 0, 30, 0, 0, time.UTC) // 21h30 de 5/3 em Brasília
	if d := dominio.DataDe(noite); d.String() != "2026-03-05" {
		t.Errorf("data no fuso da escola: %s", d)
	}
}

// Aula extra fora da grade (D-25), configurável por escola.
func TestAulaExtra(t *testing.T) {
	f := novaFixtura(t)
	_, err := f.svc.SalvarGradeHoraria(ctx, f.coord, f.turma7, diario.NovaGrade{VigenteDesde: data(3, 2), Itens: []diario.ItemGradeNovo{
		{DiaSemana: 5, Ordem: 1, DisciplinaID: f.lp}, {DiaSemana: 5, Ordem: 2, DisciplinaID: f.mat}}})
	f.ok(err)
	criar := func(a dominio.Ator, turma uuid.UUID, d dominio.Data, disc uuid.UUID) (diario.AulaDoDia, error) {
		return f.svc.CriarAulaExtra(ctx, a, turma, d, disc)
	}
	_, err = criar(f.laura, f.turma7, data(3, 6), f.mat)
	esperar(t, "padrão desligado", err, codigo("AULA_EXTRA_DESATIVADA"))

	e, err := f.esc.Escola(ctx)
	f.ok(err)
	if e.PermitirAulaExtra {
		t.Fatal("o padrão deveria ser desligado")
	}
	e.PermitirAulaExtra = true
	_, err = f.esc.AtualizarEscola(ctx, f.admin, e)
	f.ok(err)

	_, err = criar(f.regente, f.turma, data(3, 6), f.mat)
	esperar(t, "turma com regente", err, codigo("TURMA_COM_REGENTE"))
	_, err = criar(f.laura, f.turma7, data(3, 6), f.lp)
	esperar(t, "outra disciplina", err, dominio.ErrProibido)
	_, err = criar(f.coord, f.turma7, data(3, 6), f.mat)
	esperar(t, "coordenação não lança", err, dominio.ErrProibido)
	_, err = criar(f.laura, f.turma7, data(3, 6), f.li)
	esperar(t, "disciplina fora da turma", err, codigo("DISCIPLINA_FORA_DA_TURMA"))
	_, err = criar(f.laura, f.turma7, data(3, 9), f.mat)
	esperar(t, "data futura", err, codigo("DATA_FUTURA"))

	a, err := criar(f.laura, f.turma7, data(3, 6), f.mat)
	f.ok(err)
	if a.Ordem != 3 || !a.Extra || !a.Lancar || a.Disciplina.ID != f.mat || f.auditorias("aula") != 1 {
		t.Fatalf("aula extra: %+v", a)
	}
	dia, _ := f.svc.Dia(ctx, f.otavio, f.turma7, data(3, 6))
	if len(dia.Aulas) != 3 || dia.Aulas[0].Extra || !dia.Aulas[2].Extra || dia.Aulas[2].Lancar {
		t.Errorf("dia com a aula extra: %+v", dia.Aulas)
	}
	// Vazia, é pendência; e pode ser excluída por quem a lança.
	if p, _ := f.svc.Pendencias(ctx, f.laura, dominio.Paginacao{}); !slices.ContainsFunc(p.Itens, func(x diario.Pendencia) bool { return x.Ordem == 3 }) {
		t.Errorf("aula extra vazia deveria ser pendência: %+v", p.Itens)
	}
	esperar(t, "excluir aula da grade", f.svc.RemoverAulaExtra(ctx, f.laura, f.turma7, data(3, 6), 2), codigo("AULA_DA_GRADE"))
	esperar(t, "outro professor exclui", f.svc.RemoverAulaExtra(ctx, f.otavio, f.turma7, data(3, 6), 3), dominio.ErrProibido)
	_, err = f.svc.GravarChamada(ctx, f.laura, f.turma7, data(3, 6), 3, f.todos(f.alunos7, dominio.Presente))
	f.ok(err)
	esperar(t, "excluir aula com chamada", f.svc.RemoverAulaExtra(ctx, f.laura, f.turma7, data(3, 6), 3), codigo("AULA_COM_REGISTRO"))

	b, err := criar(f.laura, f.turma7, data(3, 6), f.mat)
	f.ok(err)
	if b.Ordem != 4 {
		t.Errorf("a segunda extra recebe a ordem seguinte: %d", b.Ordem)
	}
	f.ok(f.svc.RemoverAulaExtra(ctx, f.laura, f.turma7, data(3, 6), 4))
	if dia, _ := f.svc.Dia(ctx, f.laura, f.turma7, data(3, 6)); len(dia.Aulas) != 3 || f.auditorias("aula") != 3 {
		t.Errorf("exclusão da extra vazia: %d aulas, %d auditorias", len(dia.Aulas), f.auditorias("aula"))
	}
}
