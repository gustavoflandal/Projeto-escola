package escolar_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/escolar"
	"alcance/internal/testebanco"
)

// fixtura monta a escola mínima da matriz de autorização (docs/arquitetura/marcos/m1-estrutura-escolar.md, seção 1).
type fixtura struct {
	t                                         *testing.T
	banco                                     *repositorio.Banco
	svc                                       *escolar.Servico
	admin, coord, regente, ingles, semVinculo dominio.Ator
	ano                                       dominio.AnoLetivo
	turma                                     uuid.UUID
	mat, li, geo                              uuid.UUID // disciplinas
}

var ctx = context.Background()

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	hoje := time.Date(2026, 10, 26, 10, 0, 0, 0, time.Local)
	f := &fixtura{t: t, banco: b, svc: escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, func() time.Time { return hoje })}
	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.coord = f.usuario("Coordenação", dominio.PerfilCoordenacao)
	f.regente = f.usuario("Regente", dominio.PerfilProfessor)
	f.ingles = f.usuario("Especialista", dominio.PerfilProfessor)
	f.semVinculo = f.usuario("Sem vínculo", dominio.PerfilProfessor)

	discs, err := b.Repos().Disciplinas(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	porNome := map[string]uuid.UUID{}
	for _, d := range discs {
		porNome[d.Nome] = d.ID
	}
	f.mat, f.li, f.geo = porNome["Matemática"], porNome["Língua Inglesa"], porNome["Geografia"]

	f.ano, err = f.svc.CriarAnoLetivo(ctx, f.admin, ano2026())
	if err != nil {
		t.Fatal(err)
	}
	turma, err := f.svc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &f.regente.UsuarioID})
	if err != nil {
		t.Fatal(err)
	}
	f.turma = turma.ID
	reg, ing := f.regente.UsuarioID, f.ingles.UsuarioID
	if _, err := f.svc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &reg},
		{DisciplinaID: f.geo, ProfessorID: &reg},
		{DisciplinaID: f.li, ProfessorID: &ing},
	}); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixtura) usuario(nome string, perfil dominio.Perfil) dominio.Ator {
	f.t.Helper()
	hash, _ := autenticacao.GerarHashSenha("Senha-de-teste-123")
	id, err := f.banco.Repos().CriarUsuario(ctx, dominio.Usuario{
		Nome: nome, Email: uuid.NewString()[:8] + "@escola.br", Perfil: perfil, Ativo: true}, hash)
	if err != nil {
		f.t.Fatal(err)
	}
	return dominio.Ator{UsuarioID: id, Perfil: perfil, IP: "10.0.0.1"}
}

func ano2026() dominio.AnoLetivo {
	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	p := func(n int) *int { return &n }
	return dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24), DiasPrevistos: p(49)},
		{Numero: 2, Inicio: d(4, 27), Fim: d(7, 10), DiasPrevistos: p(53)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2), DiasPrevistos: p(48)},
		{Numero: 4, Inicio: d(10, 5), Fim: d(12, 18), DiasPrevistos: p(52)},
	}}
}

func ptr[T any](v T) *T { return &v }

func data(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }

func (f *fixtura) aluno(nome string) dominio.Aluno {
	f.t.Helper()
	a, err := f.svc.CriarAluno(ctx, f.regente, f.turma, escolar.DadosAluno{Nome: ptr(nome), DataNascimento: ptr(dominio.NovaData(2016, 3, 1))})
	if err != nil {
		f.t.Fatal(err)
	}
	return a
}

// esperar compara o erro com o resultado esperado: "" (sucesso), "404" ou "403".
func esperar(t *testing.T, nome string, err error, esperado string) {
	t.Helper()
	switch esperado {
	case "":
		if err != nil {
			t.Errorf("%s: esperava sucesso, recebeu %v", nome, err)
		}
	case "404":
		if !errors.Is(err, dominio.ErrNaoEncontrado) {
			t.Errorf("%s: esperava 404, recebeu %v", nome, err)
		}
	case "403":
		if !errors.Is(err, dominio.ErrProibido) {
			t.Errorf("%s: esperava 403, recebeu %v", nome, err)
		}
	}
}

// Matriz de autorização do M1 (ADR-0004, CT-20, CT-22): cada operação × cada papel.
func TestMatrizDeAutorizacao(t *testing.T) {
	f := novaFixtura(t)
	aluno := f.aluno("Aluno Um")
	dias, _ := f.svc.IncluirDias(ctx, f.regente, f.turma, escolar.NovosDias{Datas: []dominio.Data{data(3, 2)}})
	if dias.Criados != 1 {
		t.Fatal("fixtura: dia não criado")
	}
	cal, _ := f.svc.Calendario(ctx, f.regente, f.turma, 0)
	dia := cal.Dias[0].ID

	papeis := []struct {
		nome string
		ator dominio.Ator
	}{{"admin", f.admin}, {"coordenação", f.coord}, {"regente", f.regente}, {"especialista", f.ingles}, {"sem vínculo", f.semVinculo}}

	operacoes := []struct {
		nome      string
		executar  func(dominio.Ator) error
		esperados [5]string // admin, coordenação, regente, especialista, sem vínculo
	}{
		{"ver turma", func(a dominio.Ator) error { _, err := f.svc.Turma(ctx, a, f.turma); return err },
			[5]string{"", "", "", "", "404"}},
		{"listar alunos", func(a dominio.Ator) error { _, err := f.svc.Alunos(ctx, a, f.turma, false); return err },
			[5]string{"", "", "", "", "404"}},
		{"incluir aluno", func(a dominio.Ator) error {
			_, err := f.svc.CriarAluno(ctx, a, f.turma, escolar.DadosAluno{Nome: ptr("Novo " + uuid.NewString()[:4]), DataNascimento: ptr(dominio.NovaData(2016, 1, 1))})
			return err
		}, [5]string{"", "403", "", "403", "404"}},
		{"alterar aluno", func(a dominio.Ator) error {
			_, err := f.svc.AlterarAluno(ctx, a, aluno.ID, escolar.DadosAluno{Observacoes: ptr("ok")})
			return err
		}, [5]string{"", "403", "", "403", "404"}},
		{"ver responsáveis", func(a dominio.Ator) error { _, err := f.svc.Responsaveis(ctx, a, aluno.ID); return err },
			[5]string{"", "", "", "", "404"}},
		{"ver calendário", func(a dominio.Ator) error { _, err := f.svc.Calendario(ctx, a, f.turma, 0); return err },
			[5]string{"", "", "", "", "404"}},
		{"incluir dias", func(a dominio.Ator) error {
			_, err := f.svc.IncluirDias(ctx, a, f.turma, escolar.NovosDias{Datas: []dominio.Data{data(3, 3)}})
			return err
		}, [5]string{"", "403", "", "403", "404"}},
		{"alterar dia", func(a dominio.Ator) error {
			_, err := f.svc.AlterarDia(ctx, a, dia, escolar.AlteracaoDia{Letivo: ptr(true)})
			return err
		}, [5]string{"", "403", "", "403", "404"}},
		{"renomear turma", func(a dominio.Ator) error {
			_, err := f.svc.AlterarTurma(ctx, a, f.turma, escolar.AlteracaoTurma{Nome: ptr("4ºB")})
			return err
		}, [5]string{"", "403", "", "403", "404"}},
		{"trocar regente", func(a dominio.Ator) error {
			_, err := f.svc.AlterarTurma(ctx, a, f.turma, escolar.AlteracaoTurma{RegenteID: ptr(f.regente.UsuarioID)})
			return err
		}, [5]string{"", "403", "403", "403", "404"}},
		{"definir vínculos", func(a dominio.Ator) error {
			reg, ing := f.regente.UsuarioID, f.ingles.UsuarioID
			_, err := f.svc.DefinirVinculos(ctx, a, f.turma, []escolar.VinculoNovo{
				{DisciplinaID: f.mat, ProfessorID: &reg}, {DisciplinaID: f.geo, ProfessorID: &reg}, {DisciplinaID: f.li, ProfessorID: &ing}})
			return err
		}, [5]string{"", "403", "403", "403", "403"}},
		{"alterar escola", func(a dominio.Ator) error {
			e, _ := f.svc.Escola(ctx)
			_, err := f.svc.AtualizarEscola(ctx, a, e)
			return err
		}, [5]string{"", "403", "403", "403", "403"}},
	}

	for _, op := range operacoes {
		for i, p := range papeis {
			esperar(t, op.nome+" / "+p.nome, op.executar(p.ator), op.esperados[i])
		}
	}

	t.Run("CT-20: identificador inexistente responde 404, como turma alheia", func(t *testing.T) {
		_, err := f.svc.Turma(ctx, f.admin, uuid.New())
		esperar(t, "turma inexistente", err, "404")
		_, err = f.svc.AlterarAluno(ctx, f.admin, uuid.New(), escolar.DadosAluno{})
		esperar(t, "aluno inexistente", err, "404")
	})
}

func TestVisibilidadeDeTurmas(t *testing.T) {
	f := novaFixtura(t)
	contar := func(a dominio.Ator) int {
		ts, err := f.svc.Turmas(ctx, a, nil, dominio.Paginacao{})
		if err != nil {
			t.Fatal(err)
		}
		if ts.Total != len(ts.Itens) {
			t.Fatalf("total %d diferente dos itens %d", ts.Total, len(ts.Itens))
		}
		return len(ts.Itens)
	}
	if contar(f.semVinculo) != 0 || contar(f.ingles) != 1 || contar(f.coord) != 1 {
		t.Fatal("visibilidade errada: sem vínculo vê 0; especialista e coordenação veem 1")
	}

	resumo, err := f.svc.ResumoTurmas(ctx, f.ingles)
	if err != nil || len(resumo) != 1 {
		t.Fatalf("resumo do especialista: %v %v", resumo, err)
	}
	if r := resumo[0]; r.Regente || len(r.Disciplinas) != 1 || r.Disciplinas[0].ID != f.li {
		t.Errorf("especialista deveria atuar só em Língua Inglesa, sem regência: %+v", r)
	}
	resumo, _ = f.svc.ResumoTurmas(ctx, f.regente)
	if r := resumo[0]; !r.Regente || len(r.Disciplinas) != 2 {
		t.Errorf("regente deveria atuar em Matemática e Geografia: %+v", r)
	}
	resumo, _ = f.svc.ResumoTurmas(ctx, f.coord)
	if len(resumo[0].Disciplinas) != 3 {
		t.Errorf("coordenação deveria ver as 3 disciplinas: %+v", resumo[0])
	}
}

func TestVinculos(t *testing.T) {
	f := novaFixtura(t)
	reg := f.regente.UsuarioID
	turma, err := f.svc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{{DisciplinaID: f.mat, ProfessorID: &reg}, {DisciplinaID: f.li}})
	if err != nil {
		t.Fatal(err)
	}
	// Ordem do boletim: Língua Inglesa (2) antes de Matemática (5).
	if len(turma.Disciplinas) != 2 || turma.Disciplinas[0].DisciplinaID != f.li || turma.Disciplinas[0].Professor != nil ||
		turma.Disciplinas[1].Professor == nil || turma.Disciplinas[1].Professor.ID != reg {
		t.Fatalf("esperava Inglês a definir e Matemática com o regente: %+v", turma.Disciplinas)
	}
	if ts, _ := f.svc.Turmas(ctx, f.ingles, nil, dominio.Paginacao{}); len(ts.Itens) != 0 {
		t.Error("o especialista sem vínculo ativo deixa de ver a turma")
	}
	var inativos int
	_ = f.banco.Pool.QueryRow(ctx, "SELECT count(*) FROM turma_disciplina WHERE NOT ativo").Scan(&inativos)
	if inativos != 1 {
		t.Errorf("Geografia deveria ficar inativa (desativação lógica), inativos = %d", inativos)
	}
	coord := f.coord.UsuarioID
	_, err = f.svc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{{DisciplinaID: f.mat, ProfessorID: &coord}})
	if !errors.Is(err, dominio.NovoErro(dominio.TipoRegraViolada, "PROFESSOR_INVALIDO", "")) {
		t.Errorf("coordenação não pode ser professor do vínculo: %v", err)
	}
	_, err = f.svc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{{DisciplinaID: f.mat}, {DisciplinaID: f.mat}})
	if !errors.Is(err, dominio.ErrRegraViolada) {
		t.Errorf("disciplina repetida deveria ser recusada: %v", err)
	}
}

func TestCriarTurma(t *testing.T) {
	f := novaFixtura(t)
	_, err := f.svc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "4ºb", Turno: dominio.TurnoTarde, RegenteID: &f.regente.UsuarioID})
	if !errors.Is(err, repositorio.ErrTurmaDuplicada) {
		t.Errorf("nome repetido no ano (sem distinguir maiúsculas) deveria dar TURMA_DUPLICADA: %v", err)
	}
	_, err = f.svc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "5ºA", Turno: dominio.TurnoTarde, RegenteID: &f.coord.UsuarioID})
	if !errors.Is(err, dominio.NovoErro(dominio.TipoRegraViolada, "REGENTE_INVALIDO", "")) {
		t.Errorf("regente precisa ser professor: %v", err)
	}
	_, err = f.svc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "", Turno: "noite", RegenteID: &f.regente.UsuarioID})
	var e *dominio.Erro
	if !errors.As(err, &e) || e.Campos["nome"] == "" || e.Campos["turno"] == "" {
		t.Errorf("esperava erros de campo em nome e turno: %v", err)
	}
}

func TestAnosLetivos(t *testing.T) {
	f := novaFixtura(t)
	if _, err := f.svc.CriarAnoLetivo(ctx, f.admin, ano2026()); !errors.Is(err, repositorio.ErrAnoLetivoDuplicado) {
		t.Errorf("ano repetido: %v", err)
	}
	sobreposto := ano2026()
	sobreposto.Ano = 2027
	for i := range sobreposto.Periodos {
		b := &sobreposto.Periodos[i]
		b.Inicio = dominio.NovaData(2027, b.Inicio.Month(), b.Inicio.Day())
		b.Fim = dominio.NovaData(2027, b.Fim.Month(), b.Fim.Day())
	}
	sobreposto.Periodos[1].Inicio = dominio.NovaData(2027, 4, 1) // antes do fim do 1º
	if _, err := f.svc.CriarAnoLetivo(ctx, f.admin, sobreposto); !errors.Is(err, dominio.ErrRegraViolada) {
		t.Errorf("bimestres sobrepostos: %v", err)
	}
	// M8: de 2 a 6 períodos. Três períodos dentro do ano são aceitos; um só é recusado.
	tres := ano2026()
	tres.Ano, tres.Periodos = 2028, tres.Periodos[:3]
	for i := range tres.Periodos {
		b := &tres.Periodos[i]
		b.Inicio = dominio.NovaData(2028, b.Inicio.Month(), b.Inicio.Day())
		b.Fim = dominio.NovaData(2028, b.Fim.Month(), b.Fim.Day())
	}
	if _, err := f.svc.CriarAnoLetivo(ctx, f.admin, tres); err != nil {
		t.Errorf("três períodos são aceitos: %v", err)
	}
	um := ano2026()
	um.Ano, um.Periodos = 2031, um.Periodos[:1]
	if _, err := f.svc.CriarAnoLetivo(ctx, f.admin, um); !errors.Is(err, dominio.ErrRegraViolada) {
		t.Errorf("um período: %v", err)
	}
	dias := ano2026()
	dias.Ano = 2029
	for i := range dias.Periodos {
		b := &dias.Periodos[i]
		b.Inicio = dominio.NovaData(2029, b.Inicio.Month(), b.Inicio.Day())
		b.Fim = dominio.NovaData(2029, b.Fim.Month(), b.Fim.Day())
	}
	dias.Periodos[2].DiasPrevistos = ptr(250)
	_, err := f.svc.CriarAnoLetivo(ctx, f.admin, dias)
	var ev *dominio.Erro
	if !errors.As(err, &ev) || ev.Campos["periodos.3.diasPrevistos"] == "" {
		t.Errorf("o erro deve apontar o campo exato (periodos.3.diasPrevistos): %v", err)
	}

	t.Run("alterar datas que deixariam dias sem bimestre é recusado", func(t *testing.T) {
		if _, err := f.svc.IncluirDias(ctx, f.regente, f.turma, escolar.NovosDias{Datas: []dominio.Data{data(4, 24)}}); err != nil {
			t.Fatal(err)
		}
		novo := ano2026().Periodos
		novo[0].Fim = data(4, 20)
		_, err := f.svc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, novo)
		if !errors.Is(err, dominio.NovoErro(dominio.TipoRegraViolada, "DIAS_FORA_DOS_PERIODOS", "")) {
			t.Fatalf("esperava DIAS_FORA_DOS_PERIODOS: %v", err)
		}
		novo[0].Fim, novo[0].DiasPrevistos = data(4, 24), ptr(50)
		ano, err := f.svc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, novo)
		if err != nil || *ano.Periodos[0].DiasPrevistos != 50 {
			t.Fatalf("alteração válida falhou: %v", err)
		}
	})
}

func TestAlunos(t *testing.T) {
	f := novaFixtura(t)
	davi := f.aluno("Davi Souza")
	alvaro := f.aluno("Álvaro Lima")
	erica := f.aluno("Érica Nunes")
	bruno := f.aluno("bruno Alves")
	if davi.Numero != 1 || bruno.Numero != 4 {
		t.Fatalf("sem número informado, deveria receber o próximo livre: %d, %d", davi.Numero, bruno.Numero)
	}

	t.Run("CT-30: número duplicado entre ativos dá 409", func(t *testing.T) {
		_, err := f.svc.AlterarAluno(ctx, f.regente, erica.ID, escolar.DadosAluno{Numero: ptr(1)})
		if !errors.Is(err, repositorio.ErrAlunoNumeroDuplicado) {
			t.Fatalf("esperava ALUNO_NUMERO_DUPLICADO: %v", err)
		}
	})

	t.Run("RF-TUR-04 e CT-09: renumeração alfabética pt-BR mantém a identidade", func(t *testing.T) {
		lista, err := f.svc.RenumerarAlunos(ctx, f.regente, f.turma)
		if err != nil {
			t.Fatal(err)
		}
		esperado := []uuid.UUID{alvaro.ID, bruno.ID, davi.ID, erica.ID} // acentos e maiúsculas ignorados
		for i, a := range lista {
			if a.ID != esperado[i] || a.Numero != i+1 {
				t.Fatalf("posição %d: %s (nº %d)", i+1, a.Nome, a.Numero)
			}
		}
	})

	t.Run("CT-08: desativar preserva o aluno, libera o número e não mexe nos demais", func(t *testing.T) {
		if err := f.svc.DesativarAluno(ctx, f.regente, bruno.ID, ptr(data(5, 10))); err != nil {
			t.Fatal(err)
		}
		ativos, _ := f.svc.Alunos(ctx, f.regente, f.turma, false)
		todos, _ := f.svc.Alunos(ctx, f.regente, f.turma, true)
		if len(ativos) != 3 || len(todos) != 4 {
			t.Fatalf("ativos %d, todos %d", len(ativos), len(todos))
		}
		saiu := todos[3]
		if saiu.ID != bruno.ID || saiu.Ativo || saiu.DataSaida == nil || saiu.DataSaida.String() != "2026-05-10" {
			t.Fatalf("desativação errada: %+v", saiu)
		}
		novo, err := f.svc.CriarAluno(ctx, f.regente, f.turma, escolar.DadosAluno{Numero: ptr(2), Nome: ptr("Carla"), DataNascimento: ptr(dominio.NovaData(2016, 1, 1))})
		if err != nil || novo.Numero != 2 {
			t.Fatalf("o número do aluno desativado deveria ficar livre: %v", err)
		}
		if _, err := f.svc.AlterarAluno(ctx, f.regente, bruno.ID, escolar.DadosAluno{Nome: ptr("X")}); !errors.Is(err, dominio.ErrRegraViolada) {
			t.Errorf("aluno desativado não pode ser alterado: %v", err)
		}
	})

	t.Run("validação de campos", func(t *testing.T) {
		_, err := f.svc.CriarAluno(ctx, f.regente, f.turma, escolar.DadosAluno{Nome: ptr(" "), DataNascimento: ptr(dominio.NovaData(2030, 1, 1))})
		var e *dominio.Erro
		if !errors.As(err, &e) || e.Campos["nome"] == "" || e.Campos["dataNascimento"] == "" {
			t.Fatalf("esperava erros em nome e dataNascimento: %v", err)
		}
	})
}

func TestNumeracaoSobConcorrencia(t *testing.T) {
	f := novaFixtura(t)
	var wg sync.WaitGroup
	erros := make(chan error, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := f.svc.CriarAluno(ctx, f.regente, f.turma, escolar.DadosAluno{Nome: ptr("Aluno " + uuid.NewString()[:6]), DataNascimento: ptr(dominio.NovaData(2016, 1, 1))})
			erros <- err
		}(i)
	}
	wg.Wait()
	close(erros)
	for err := range erros {
		if err != nil {
			t.Fatalf("inclusões paralelas não podem colidir no número: %v", err)
		}
	}
	lista, _ := f.svc.Alunos(ctx, f.regente, f.turma, false)
	for i, a := range lista {
		if a.Numero != i+1 {
			t.Fatalf("numeração deveria ser 1..10 sem buracos: posição %d tem %d", i+1, a.Numero)
		}
	}
}

func TestResponsaveis(t *testing.T) {
	f := novaFixtura(t)
	ana := f.aluno("Ana")
	beto := f.aluno("Beto")

	mae, err := f.svc.AdicionarResponsavel(ctx, f.regente, ana.ID, escolar.DadosResponsavel{
		Nome: ptr("Maria"), Parentesco: ptr("mãe"), Telefone: ptr("(41) 99999-0000"), Email: ptr("Maria@Familia.com"), Principal: ptr(true)})
	if err != nil {
		t.Fatal(err)
	}
	t.Run("irmãos reaproveitam o cadastro pelo e-mail", func(t *testing.T) {
		irmao, err := f.svc.AdicionarResponsavel(ctx, f.regente, beto.ID, escolar.DadosResponsavel{
			Nome: ptr("Maria S."), Email: ptr("maria@familia.com"), Principal: ptr(true)})
		if err != nil || irmao.ID != mae.ID {
			t.Fatalf("deveria reaproveitar o responsável: %v %v", irmao.ID, err)
		}
	})
	t.Run("um único principal por aluno", func(t *testing.T) {
		if _, err := f.svc.AdicionarResponsavel(ctx, f.regente, ana.ID, escolar.DadosResponsavel{Nome: ptr("João"), Principal: ptr(true)}); err != nil {
			t.Fatal(err)
		}
		lista, _ := f.svc.Responsaveis(ctx, f.regente, ana.ID)
		principais := 0
		for _, p := range lista {
			if p.Principal {
				principais++
			}
		}
		if len(lista) != 2 || principais != 1 || lista[0].Nome != "João" {
			t.Fatalf("esperava 2 responsáveis com João como único principal: %+v", lista)
		}
	})
	t.Run("D-07: o especialista não vê telefone nem e-mail", func(t *testing.T) {
		lista, err := f.svc.Responsaveis(ctx, f.ingles, ana.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range lista {
			if p.Telefone != nil || p.Email != nil || p.Nome == "" {
				t.Fatalf("contatos expostos ao especialista: %+v", p)
			}
		}
		lista, _ = f.svc.Responsaveis(ctx, f.coord, ana.ID)
		if lista[1].Email == nil {
			t.Error("a coordenação vê os contatos")
		}
	})
	t.Run("remover o último vínculo desativa o responsável", func(t *testing.T) {
		if err := f.svc.RemoverResponsavel(ctx, f.regente, ana.ID, mae.ID); err != nil {
			t.Fatal(err)
		}
		var ativo bool
		_ = f.banco.Pool.QueryRow(ctx, "SELECT ativo FROM responsavel WHERE id = $1", mae.ID).Scan(&ativo)
		if !ativo {
			t.Fatal("ainda tem o irmão: continua ativo")
		}
		_ = f.svc.RemoverResponsavel(ctx, f.regente, beto.ID, mae.ID)
		_ = f.banco.Pool.QueryRow(ctx, "SELECT ativo FROM responsavel WHERE id = $1", mae.ID).Scan(&ativo)
		if ativo {
			t.Fatal("sem nenhum aluno, deveria ficar inativo")
		}
	})
	t.Run("e-mail inválido", func(t *testing.T) {
		_, err := f.svc.AdicionarResponsavel(ctx, f.regente, ana.ID, escolar.DadosResponsavel{Nome: ptr("X"), Email: ptr("nao-e-email")})
		var e *dominio.Erro
		if !errors.As(err, &e) || e.Campos["email"] == "" {
			t.Fatalf("esperava erro em email: %v", err)
		}
	})
}

func TestCalendario(t *testing.T) {
	f := novaFixtura(t)
	intervalo := escolar.NovosDias{}
	intervalo.Intervalo = &struct {
		Inicio     dominio.Data `json:"inicio"`
		Fim        dominio.Data `json:"fim"`
		DiasSemana []int        `json:"diasSemana"`
	}{Inicio: data(2, 9), Fim: data(2, 22)} // duas semanas: 10 dias úteis

	r, err := f.svc.IncluirDias(ctx, f.regente, f.turma, intervalo)
	if err != nil || r.Criados != 10 || r.Ignorados != 0 {
		t.Fatalf("lote de segunda a sexta: %+v %v", r, err)
	}
	t.Run("idempotente: repetir não duplica", func(t *testing.T) {
		r, err := f.svc.IncluirDias(ctx, f.regente, f.turma, intervalo)
		if err != nil || r.Criados != 0 || r.Ignorados != 10 {
			t.Fatalf("repetição: %+v %v", r, err)
		}
	})
	t.Run("data fora dos bimestres recusa o lote inteiro", func(t *testing.T) {
		_, err := f.svc.IncluirDias(ctx, f.regente, f.turma, escolar.NovosDias{Datas: []dominio.Data{data(3, 3), data(7, 15)}})
		var e *dominio.Erro
		if !errors.As(err, &e) || e.Codigo != "DATA_FORA_DOS_PERIODOS" || e.Campos["2026-07-15"] == "" {
			t.Fatalf("esperava DATA_FORA_DOS_PERIODOS com a data: %v", err)
		}
		cal, _ := f.svc.Calendario(ctx, f.regente, f.turma, 0)
		if len(cal.Dias) != 10 {
			t.Fatal("nada do lote recusado pode ser gravado")
		}
	})
	t.Run("RF-CAL-04: totais por bimestre contra o previsto", func(t *testing.T) {
		cal, err := f.svc.Calendario(ctx, f.ingles, f.turma, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(cal.Dias) != 10 || len(cal.Totais) != 4 || cal.Totais[0].Letivos != 10 || *cal.Totais[0].Previstos != 49 {
			t.Fatalf("totais: %+v", cal.Totais)
		}
	})
	t.Run("RF-CAL-05: dia não letivo exige motivo e sai do total", func(t *testing.T) {
		cal, _ := f.svc.Calendario(ctx, f.regente, f.turma, 0)
		dia := cal.Dias[0].ID
		if _, err := f.svc.AlterarDia(ctx, f.regente, dia, escolar.AlteracaoDia{Letivo: ptr(false)}); !errors.Is(err, dominio.ErrValidacao) {
			t.Fatalf("sem motivo deveria falhar: %v", err)
		}
		if _, err := f.svc.AlterarDia(ctx, f.regente, dia, escolar.AlteracaoDia{Letivo: ptr(false), MotivoNaoLetivo: ptr("Carnaval")}); err != nil {
			t.Fatal(err)
		}
		cal, _ = f.svc.Calendario(ctx, f.regente, f.turma, 0)
		if cal.Totais[0].Letivos != 9 {
			t.Fatalf("o dia não letivo sai do total: %d", cal.Totais[0].Letivos)
		}
	})
	t.Run("RF-CAL-03: correção do bimestre só para o vizinho", func(t *testing.T) {
		cal, _ := f.svc.Calendario(ctx, f.regente, f.turma, 0)
		dia := cal.Dias[1].ID
		if _, err := f.svc.AlterarDia(ctx, f.regente, dia, escolar.AlteracaoDia{PeriodoNumero: ptr(3)}); !errors.Is(err, dominio.ErrValidacao) {
			t.Fatalf("do 1º para o 3º deveria falhar: %v", err)
		}
		d, err := f.svc.AlterarDia(ctx, f.regente, dia, escolar.AlteracaoDia{PeriodoNumero: ptr(2)})
		if err != nil || d.PeriodoNumero != 2 {
			t.Fatalf("correção para o vizinho: %+v %v", d, err)
		}
	})
	t.Run("remover a data", func(t *testing.T) {
		cal, _ := f.svc.Calendario(ctx, f.regente, f.turma, 0)
		if err := f.svc.RemoverDia(ctx, f.regente, cal.Dias[2].ID); err != nil {
			t.Fatal(err)
		}
		depois, _ := f.svc.Calendario(ctx, f.regente, f.turma, 0)
		if len(depois.Dias) != 9 {
			t.Fatal("a data deveria ter sido removida")
		}
	})
}

func TestAlterarTurma(t *testing.T) {
	f := novaFixtura(t)
	tm, err := f.svc.AlterarTurma(ctx, f.regente, f.turma, escolar.AlteracaoTurma{Nome: ptr("4º ano B"), Turno: ptr(dominio.TurnoTarde)})
	if err != nil || tm.Nome != "4º ano B" || tm.Turno != dominio.TurnoTarde || !tm.SouRegente {
		t.Fatalf("regente renomeia e muda o turno: %+v %v", tm, err)
	}
	outro := f.usuario("Outro regente", dominio.PerfilProfessor)
	tm, err = f.svc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{RegenteID: ptr(outro.UsuarioID), Ativa: ptr(false)})
	if err != nil || tm.Regente.ID != outro.UsuarioID || tm.Ativa {
		t.Fatalf("admin troca o regente e desativa: %+v %v", tm, err)
	}
	if _, err := f.svc.Turma(ctx, f.regente, f.turma); err != nil {
		t.Error("o antigo regente ainda leciona Matemática: continua vendo a turma")
	}
	if r, _ := f.svc.ResumoTurmas(ctx, outro); len(r) != 0 {
		t.Error("turma inativa não aparece no seletor de contexto")
	}
	if _, err := f.svc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Turno: ptr(dominio.Turno("noite"))}); !errors.Is(err, dominio.ErrValidacao) {
		t.Errorf("turno inválido: %v", err)
	}
}

// Turma por disciplina (ADR-0014): sem regente; a coordenação gere; cada
// professor só lê os dados da turma e atua na sua disciplina.
func TestTurmaPorDisciplina(t *testing.T) {
	f := novaFixtura(t)
	regraRegente := dominio.NovoErro(dominio.TipoRegraViolada, "REGENTE_INVALIDO", "")

	_, err := f.svc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "7ºA", Turno: dominio.TurnoManha,
		Organizacao: dominio.OrganizacaoPorDisciplina, RegenteID: &f.regente.UsuarioID})
	if !errors.Is(err, regraRegente) {
		t.Errorf("turma por disciplina não aceita regente: %v", err)
	}
	_, err = f.svc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "5ºA", Turno: dominio.TurnoManha})
	if !errors.Is(err, regraRegente) {
		t.Errorf("turma com regente exige o regente: %v", err)
	}
	_, err = f.svc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "5ºB", Turno: dominio.TurnoManha,
		Organizacao: "outra", RegenteID: &f.regente.UsuarioID})
	if !errors.Is(err, dominio.ErrValidacao) {
		t.Errorf("organização desconhecida: %v", err)
	}

	tm, err := f.svc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "7ºA", Turno: dominio.TurnoManha,
		Organizacao: dominio.OrganizacaoPorDisciplina})
	if err != nil || tm.Regente != nil || tm.Organizacao != dominio.OrganizacaoPorDisciplina {
		t.Fatalf("criar turma por disciplina: %+v %v", tm, err)
	}
	ing := f.ingles.UsuarioID
	if _, err := f.svc.DefinirVinculos(ctx, f.admin, tm.ID, []escolar.VinculoNovo{{DisciplinaID: f.li, ProfessorID: &ing}}); err != nil {
		t.Fatal(err)
	}

	novo := escolar.DadosAluno{Nome: ptr("Aluno do 7º"), DataNascimento: ptr(dominio.NovaData(2013, 5, 1))}
	_, err = f.svc.CriarAluno(ctx, f.ingles, tm.ID, novo)
	esperar(t, "professor da turma por disciplina não cadastra aluno", err, "403")
	_, err = f.svc.CriarAluno(ctx, f.regente, tm.ID, novo)
	esperar(t, "professor sem vínculo não enxerga a turma", err, "404")
	a, err := f.svc.CriarAluno(ctx, f.coord, tm.ID, novo)
	esperar(t, "coordenação cadastra aluno na turma por disciplina", err, "")
	_, err = f.svc.AlterarAluno(ctx, f.coord, a.ID, escolar.DadosAluno{Nome: ptr("Aluno do 7º ano")})
	esperar(t, "coordenação altera aluno", err, "")
	_, err = f.svc.AlterarTurma(ctx, f.coord, tm.ID, escolar.AlteracaoTurma{Nome: ptr("7º ano A")})
	esperar(t, "coordenação renomeia a turma por disciplina", err, "")
	_, err = f.svc.AlterarTurma(ctx, f.coord, tm.ID, escolar.AlteracaoTurma{Organizacao: ptr(dominio.OrganizacaoUnidocente)})
	esperar(t, "só a administração muda a organização", err, "403")

	// Na turma com regente, a coordenação continua só lendo.
	_, err = f.svc.CriarAluno(ctx, f.coord, f.turma, novo)
	esperar(t, "coordenação não cadastra na turma com regente", err, "403")

	r, _ := f.svc.ResumoTurmas(ctx, f.coord)
	gerir := map[string]bool{}
	for _, x := range r {
		gerir[x.Nome] = x.Gerir
	}
	if !gerir["7º ano A"] || gerir["4ºB"] {
		t.Errorf("gerir no resumo da coordenação: %+v", gerir)
	}
	r, _ = f.svc.ResumoTurmas(ctx, f.ingles)
	for _, x := range r {
		if x.Gerir {
			t.Errorf("especialista não gere turma alguma: %+v", x)
		}
	}
	if lida, _ := f.svc.Turma(ctx, f.coord, tm.ID); !lida.Gerir {
		t.Error("GET da turma deveria informar gerir = true à coordenação")
	}

	// Mudança de organização pelo administrador.
	_, err = f.svc.AlterarTurma(ctx, f.admin, tm.ID, escolar.AlteracaoTurma{Organizacao: ptr(dominio.OrganizacaoUnidocente)})
	if !errors.Is(err, regraRegente) {
		t.Errorf("passar a ter regente exige indicar o regente: %v", err)
	}
	tm, err = f.svc.AlterarTurma(ctx, f.admin, tm.ID, escolar.AlteracaoTurma{Organizacao: ptr(dominio.OrganizacaoUnidocente), RegenteID: &ing})
	if err != nil || tm.Regente == nil || tm.Regente.ID != ing {
		t.Fatalf("passar a ter regente: %+v %v", tm, err)
	}
	tm, err = f.svc.AlterarTurma(ctx, f.admin, tm.ID, escolar.AlteracaoTurma{Organizacao: ptr(dominio.OrganizacaoPorDisciplina)})
	if err != nil || tm.Regente != nil {
		t.Fatalf("voltar a ser por disciplina remove o regente: %+v %v", tm, err)
	}

	// O banco garante a coerência mesmo sem o serviço (ADR-0014, item 4).
	if _, err := f.banco.Repos().CriarTurma(ctx, f.ano.ID, "9ºZ", dominio.TurnoManha, dominio.OrganizacaoPorDisciplina, &ing); err == nil {
		t.Error("o banco deveria recusar regente em turma por disciplina")
	}
	if _, err := f.banco.Repos().CriarTurma(ctx, f.ano.ID, "9ºY", dominio.TurnoManha, dominio.OrganizacaoUnidocente, nil); err == nil {
		t.Error("o banco deveria recusar turma com regente sem regente")
	}
}

// Paginação das turmas (ADR-0013).
func TestTurmasPaginadas(t *testing.T) {
	f := novaFixtura(t)
	for _, n := range []string{"1ºA", "2ºA", "3ºA", "5ºA"} {
		if _, err := f.svc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: n, Turno: dominio.TurnoTarde, RegenteID: &f.regente.UsuarioID}); err != nil {
			t.Fatal(err)
		}
	}
	p1, err := f.svc.Turmas(ctx, f.admin, nil, dominio.Paginacao{Pagina: 1, TamanhoPagina: 2})
	if err != nil || p1.Total != 5 || len(p1.Itens) != 2 || p1.Itens[0].Nome != "1ºA" {
		t.Fatalf("página 1: %+v %v", p1, err)
	}
	p3, _ := f.svc.Turmas(ctx, f.admin, nil, dominio.Paginacao{Pagina: 3, TamanhoPagina: 2})
	if p3.Total != 5 || len(p3.Itens) != 1 || p3.Itens[0].Nome != "5ºA" {
		t.Fatalf("página 3: %+v", p3)
	}
	alem, _ := f.svc.Turmas(ctx, f.admin, nil, dominio.Paginacao{Pagina: 9, TamanhoPagina: 2})
	if len(alem.Itens) != 0 || alem.Itens == nil {
		t.Errorf("página além do fim: lista vazia (não nula): %+v", alem)
	}
	padrao, _ := f.svc.Turmas(ctx, f.admin, nil, dominio.Paginacao{TamanhoPagina: 1000})
	if padrao.TamanhoPagina != 100 || padrao.Pagina != 1 {
		t.Errorf("tamanho limitado a 100 e página mínima 1: %+v", padrao)
	}
	if p, _ := f.svc.Turmas(ctx, f.ingles, nil, dominio.Paginacao{}); p.Total != 1 {
		t.Errorf("o total respeita o alcance do professor: %+v", p)
	}
}

func TestAlterarResponsavel(t *testing.T) {
	f := novaFixtura(t)
	a := f.aluno("Ana")
	p, _ := f.svc.AdicionarResponsavel(ctx, f.regente, a.ID, escolar.DadosResponsavel{Nome: ptr("Maria"), Telefone: ptr("123")})
	alt, err := f.svc.AlterarResponsavel(ctx, f.regente, a.ID, p.ID, escolar.DadosResponsavel{Telefone: ptr(""), Parentesco: ptr("avó"), Principal: ptr(true)})
	if err != nil || alt.Telefone != nil || alt.Parentesco != "avó" || !alt.Principal {
		t.Fatalf("alteração: %+v %v", alt, err)
	}
	if _, err := f.svc.AlterarResponsavel(ctx, f.regente, a.ID, uuid.New(), escolar.DadosResponsavel{}); !errors.Is(err, dominio.ErrNaoEncontrado) {
		t.Errorf("responsável de outro aluno: %v", err)
	}
	if _, err := f.svc.AlterarResponsavel(ctx, f.ingles, a.ID, p.ID, escolar.DadosResponsavel{Nome: ptr("X")}); !errors.Is(err, dominio.ErrProibido) {
		t.Errorf("especialista não altera: %v", err)
	}
}

func TestEscola(t *testing.T) {
	f := novaFixtura(t)
	e, err := f.svc.Escola(ctx)
	if err != nil || e.Nome != "Escola" || e.PermitirAulaExtra {
		t.Fatalf("padrões da escola: %+v %v", e, err)
	}
	e.Nome, e.CNPJ, e.PermitirAulaExtra = "Escola Municipal Exemplo", "12.345.678/0001-90", true
	if _, err := f.svc.AtualizarEscola(ctx, f.admin, e); err != nil {
		t.Fatal(err)
	}
	if e2, _ := f.svc.Escola(ctx); e2.Nome != "Escola Municipal Exemplo" || e2.CNPJ != "12.345.678/0001-90" || !e2.PermitirAulaExtra {
		t.Fatalf("não gravou: %+v", e2)
	}
	// Os critérios de avaliação (média mínima, frequência, casas, denominador e média anual) não são mais
	// da escola: moram no perfil de avaliação do ano letivo (M8, T10).
	e.Nome = ""
	_, err = f.svc.AtualizarEscola(ctx, f.admin, e)
	var ev *dominio.Erro
	if !errors.As(err, &ev) || ev.Campos["nome"] == "" {
		t.Fatalf("esperava erro de campo no nome: %v", err)
	}
}

func TestDisciplinas(t *testing.T) {
	f := novaFixtura(t)
	ds, _ := f.svc.Disciplinas(ctx, false)
	if len(ds) != 8 || ds[0].Nome != "Língua Portuguesa" || ds[7].Nome != "Ciências" {
		t.Fatalf("semente com as 8 disciplinas do boletim, em ordem: %+v", ds)
	}
	if _, err := f.svc.CriarDisciplina(ctx, f.admin, escolar.AlteracaoDisciplina{Nome: ptr("matemática")}); !errors.Is(err, repositorio.ErrDisciplinaDuplicada) {
		t.Errorf("nome repetido: %v", err)
	}
	nova, err := f.svc.CriarDisciplina(ctx, f.admin, escolar.AlteracaoDisciplina{Nome: ptr("Ensino Religioso"), AreaConhecimento: ptr("Ensino Religioso"), Ordem: ptr(9)})
	if err != nil || !nova.Ativa {
		t.Fatal(err)
	}
	if _, err := f.svc.AlterarDisciplina(ctx, f.admin, nova.ID, escolar.AlteracaoDisciplina{Ativa: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if ds, _ := f.svc.Disciplinas(ctx, false); len(ds) != 8 {
		t.Error("disciplina inativa não aparece por padrão")
	}
	if _, err := f.svc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{{DisciplinaID: nova.ID}}); !errors.Is(err, dominio.ErrRegraViolada) {
		t.Errorf("disciplina inativa não pode ser vinculada: %v", err)
	}
	if _, err := f.svc.CriarDisciplina(ctx, f.coord, escolar.AlteracaoDisciplina{Nome: ptr("X")}); !errors.Is(err, autorizacao.ErrSemPermissao) {
		t.Errorf("coordenação não cria disciplina: %v", err)
	}
}

func TestToda_EscritaEAuditada(t *testing.T) {
	f := novaFixtura(t)
	a := f.aluno("Auditado")
	_, _ = f.svc.AlterarAluno(ctx, f.regente, a.ID, escolar.DadosAluno{Nome: ptr("Auditado Silva")})
	_ = f.svc.DesativarAluno(ctx, f.regente, a.ID, nil)
	var n int
	_ = f.banco.Pool.QueryRow(ctx, `SELECT count(*) FROM auditoria WHERE entidade = 'aluno' AND entidade_id = $1`, a.ID).Scan(&n)
	if n != 3 {
		t.Fatalf("criar, alterar e desativar deveriam gerar 3 registros; gerou %d", n)
	}
	var antes, depois string
	_ = f.banco.Pool.QueryRow(ctx, `SELECT valor_anterior->>'nome', valor_novo->>'nome' FROM auditoria
		WHERE entidade = 'aluno' AND entidade_id = $1 AND acao = 'alteracao'`, a.ID).Scan(&antes, &depois)
	if antes != "Auditado" || depois != "Auditado Silva" {
		t.Errorf("auditoria sem valor anterior e novo: %q → %q", antes, depois)
	}
}
