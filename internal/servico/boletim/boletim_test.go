package boletim_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/escolar"
	"alcance/internal/testebanco"
)

var ctx = context.Background()
var hoje = time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)

type fixtura struct {
	t     *testing.T
	banco *repositorio.Banco
	esc   *escolar.Servico
	svc   *boletim.Servico
	admin dominio.Ator
	prof  dominio.Ator
	turma uuid.UUID
	mat   uuid.UUID
	per1  uuid.UUID
	per2  uuid.UUID
	aluno dominio.Aluno
}

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	relogio := func() time.Time { return hoje }
	f := &fixtura{
		t:     t,
		banco: b,
		esc:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		svc:   boletim.Novo(aplicacao.ArmazemBoletim{Banco: b}),
	}

	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.prof = f.usuario("Prof", dominio.PerfilProfessor)

	discs, _ := b.Repos().Disciplinas(ctx, false)
	for _, d := range discs {
		if d.Nome == "Matemática" {
			f.mat = d.ID
		}
	}

	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	ano, err := f.esc.CriarAnoLetivo(ctx, f.admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)},
		{Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)},
		{Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)},
	}})
	f.ok(err)
	f.per1 = ano.Periodos[0].ID
	f.per2 = ano.Periodos[1].ID

	turmaObj, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{
		AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha,
		RegenteID: &f.prof.UsuarioID,
	})
	f.ok(err)
	f.turma = turmaObj.ID

	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &f.prof.UsuarioID},
	})
	f.ok(err)

	ptrStr := func(s string) *string { return &s }
	ptrData := func() *dominio.Data { d := dominio.NovaData(2016, 1, 1); return &d }
	a, err := f.esc.CriarAluno(ctx, f.prof, f.turma, escolar.DadosAluno{
		Nome:           ptrStr("Maria"),
		DataNascimento: ptrData(),
	})
	f.ok(err)
	f.aluno = a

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

// TestBoletimAlunoExistente verifica que o boletim é montado corretamente.
func TestBoletimAlunoExistente(t *testing.T) {
	f := novaFixtura(t)

	dados, err := f.svc.MontarBoletim(ctx, f.turma, f.aluno.ID, f.admin)
	if err != nil {
		t.Fatalf("MontarBoletim falhou: %v", err)
	}

	if dados.Aluno.Nome != "Maria" {
		t.Errorf("nome do aluno esperado 'Maria', obteve '%s'", dados.Aluno.Nome)
	}
	if dados.AnoLetivo != 2026 {
		t.Errorf("ano letivo esperado 2026, obteve %d", dados.AnoLetivo)
	}
	if len(dados.Disciplinas) == 0 {
		t.Error("esperado pelo menos uma disciplina no boletim")
	}
}

// TestCT45_NotaNulaBoletim verifica que nota nula é representada como nil no JSON (CT-45).
func TestCT45_NotaNulaBoletim(t *testing.T) {
	f := novaFixtura(t)

	dados, err := f.svc.MontarBoletim(ctx, f.turma, f.aluno.ID, f.admin)
	if err != nil {
		t.Fatalf("MontarBoletim falhou: %v", err)
	}

	for _, disc := range dados.Disciplinas {
		for i, nota := range disc.Notas {
			if nota != nil {
				t.Errorf("CT-45: bimestre %d sem avaliações deveria ter nota nil, obteve %s", i+1, nota.String())
			}
		}
	}
}

// TestCT52_HTMLSemDadoFinanceiro verifica que o HTML não contém dado financeiro (CT-52).
func TestCT52_HTMLSemDadoFinanceiro(t *testing.T) {
	dados := boletim.DadosBoletim{
		Escola:    boletim.DadosEscola{Nome: "Escola Teste"},
		AnoLetivo: 2026,
		Turma:     "4ºB",
		Aluno: boletim.DadosAluno{
			ID:     uuid.New(),
			Nome:   "Maria",
			Numero: 1,
		},
		GeradoEm: time.Now(),
	}

	var buf bytes.Buffer
	if err := boletim.GerarHTML(dados, &buf); err != nil {
		t.Fatalf("GerarHTML falhou: %v", err)
	}
	html := buf.String()

	proibidos := []string{"mensalidade", "parcela", "saldo", "financeiro", "inadimplência"}
	for _, p := range proibidos {
		if strings.Contains(strings.ToLower(html), p) {
			t.Errorf("CT-52: HTML contém dado financeiro: '%s'", p)
		}
	}
}

// TestHTMLConfidencial verifica que o HTML contém a marca de confidencialidade.
func TestHTMLConfidencial(t *testing.T) {
	dados := boletim.DadosBoletim{
		Escola:    boletim.DadosEscola{Nome: "Escola Exemplo"},
		AnoLetivo: 2026,
		Turma:     "4ºB",
		Aluno: boletim.DadosAluno{
			ID:     uuid.New(),
			Nome:   "João",
			Numero: 5,
		},
		GeradoEm: time.Now(),
	}

	var buf bytes.Buffer
	if err := boletim.GerarHTML(dados, &buf); err != nil {
		t.Fatalf("GerarHTML falhou: %v", err)
	}

	if !strings.Contains(buf.String(), "CONFIDENCIAL") {
		t.Error("HTML não contém marca de confidencialidade")
	}
}

// TestHTMLNotaNulaExibeDash verifica que nota nil exibe "—" no HTML.
func TestHTMLNotaNulaExibeDash(t *testing.T) {
	dados := boletim.DadosBoletim{
		Escola:    boletim.DadosEscola{Nome: "Escola"},
		AnoLetivo: 2026,
		Turma:     "4ºB",
		Aluno:     boletim.DadosAluno{ID: uuid.New(), Nome: "Aluno", Numero: 1},
		Disciplinas: []boletim.DisciplinaBoletim{
			{ID: uuid.New(), Nome: "Matemática"},
		},
		GeradoEm: time.Now(),
	}

	var buf bytes.Buffer
	if err := boletim.GerarHTML(dados, &buf); err != nil {
		t.Fatalf("GerarHTML falhou: %v", err)
	}

	if !strings.Contains(buf.String(), "—") {
		t.Error("HTML deveria conter '—' para nota nula")
	}
}
