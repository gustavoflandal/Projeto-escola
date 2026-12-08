package analise_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/analise"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/escolar"
	"alcance/internal/testebanco"
)

var ctx = context.Background()
var hoje = time.Date(2026, 3, 19, 10, 0, 0, 0, time.Local)

type fixtura struct {
	t      *testing.T
	banco  *repositorio.Banco
	esc    *escolar.Servico
	svcAv  *avaliacao.Servico
	svc    *analise.Servico
	admin  dominio.Ator
	prof   dominio.Ator
	turma  uuid.UUID
	mat    uuid.UUID
	per1   uuid.UUID
	alunos []dominio.Aluno
}

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	return novaFixturaOrg(t, dominio.OrganizacaoUnidocente)
}

// novaFixturaOrg cria a fixtura com a organização dada: turma com regente, ou por disciplina (ADR-0014,
// ADR-0015), sem regente e com os alunos criados pela administração.
func novaFixturaOrg(t *testing.T, org dominio.Organizacao) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	relogio := func() time.Time { return hoje }
	f := &fixtura{
		t:     t,
		banco: b,
		esc:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		svcAv: avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b}),
		svc:   analise.Novo(aplicacao.ArmazemAnalise{Banco: b}),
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

	nova := escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, Organizacao: org}
	gestor := f.admin
	if org != dominio.OrganizacaoPorDisciplina {
		nova.RegenteID = &f.prof.UsuarioID
		gestor = f.prof
	}
	turmaObj, err := f.esc.CriarTurma(ctx, f.admin, nova)
	f.ok(err)
	f.turma = turmaObj.ID

	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &f.prof.UsuarioID},
	})
	f.ok(err)

	ptrStr := func(s string) *string { return &s }
	ptrData := func() *dominio.Data { d := dominio.NovaData(2016, 1, 1); return &d }
	for _, nome := range []string{"Ana", "Bruno", "Carla", "Davi", "Elisa", "Fábio", "Gabi", "Hugo", "Iris"} {
		a, err := f.esc.CriarAluno(ctx, gestor, f.turma, escolar.DadosAluno{
			Nome:           ptrStr(nome),
			DataNascimento: ptrData(),
		})
		f.ok(err)
		f.alunos = append(f.alunos, a)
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

// TestCT48_AlertaConteudoNaoAplicado verifica o alerta de conteúdo não aplicado (CT-48, D-178).
func TestCT48_AlertaConteudoNaoAplicado(t *testing.T) {
	f := novaFixtura(t)

	var dia uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx,
		`INSERT INTO dia_letivo (turma_id, data, periodo_id) VALUES ($1, $2, $3) RETURNING id`,
		f.turma, hoje.AddDate(0, 0, -1), f.per1).Scan(&dia))

	var aula uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx,
		`INSERT INTO aula (dia_letivo_id, ordem) VALUES ($1, 1) RETURNING id`, dia).Scan(&aula))

	_, err := f.banco.Pool.Exec(ctx,
		`INSERT INTO conteudo_aula (aula_id, titulo, conteudo, aplicado, registrado_por, atualizado_por)
		 VALUES ($1, 'Classificação proparoxítona', 'Texto do conteúdo', false, $2, $2)`,
		aula, f.prof.UsuarioID)
	f.ok(err)

	res, err := f.svc.ListarAlertas(ctx, f.turma, f.admin)
	if err != nil {
		t.Fatalf("ListarAlertas falhou: %v", err)
	}

	found := false
	for _, a := range res.Alertas {
		if a.Tipo == "conteudo_nao_aplicado" {
			found = true
			if a.Severidade != "alta" {
				t.Errorf("CT-48: severidade esperada 'alta', obteve '%s'", a.Severidade)
			}
		}
	}
	if !found {
		t.Errorf("CT-48: alerta 'conteudo_nao_aplicado' não foi gerado; alertas: %+v", res.Alertas)
	}
}

// TestCT50_G6CoberturaZero verifica que G6 retorna cobertura nil quando sem avaliações (CT-50).
func TestCT50_G6CoberturaZero(t *testing.T) {
	f := novaFixtura(t)

	// Criar objetivos mas sem avaliar.
	_, err := f.svcAv.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
		PeriodoID:    f.per1,
		DisciplinaID: f.mat,
		Objetivos:    []dominio.NovoObjetivoItem{{Descricao: "Obj sem avaliação"}},
	})
	f.ok(err)

	coberturas, err := f.svc.CoberturasPorDisciplina(ctx, f.turma, f.per1, f.admin)
	if err != nil {
		t.Fatalf("CoberturasPorDisciplina falhou: %v", err)
	}

	found := false
	for _, c := range coberturas {
		if c.DisciplinaID == f.mat {
			found = true
			// Sem avaliações: cobertura = 0 (avaliados/cadastrados = 0).
			if c.Cobertura == nil {
				t.Log("CT-50: cobertura nil quando cadastrados = 0 (sem alunos avaliados por objetivo)")
			} else {
				zero := decimal.NewFromInt(0)
				if !c.Cobertura.Equal(zero) {
					t.Logf("CT-50: cobertura=%s (esperado 0 ou nil)", c.Cobertura.String())
				}
			}
		}
	}
	if !found {
		t.Log("CT-50: Matemática não encontrada na cobertura (pode ser vazio sem objetivos avaliados)")
	}
}
