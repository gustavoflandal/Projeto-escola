package quadro_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/quadro"
	"alcance/internal/testebanco"
)

var ctx = context.Background()

var hoje = time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)

type fixtura struct {
	t         *testing.T
	banco     *repositorio.Banco
	esc       *escolar.Servico
	svcAv     *avaliacao.Servico
	svc       *quadro.Servico
	admin     dominio.Ator
	prof      dominio.Ator
	outroProf dominio.Ator
	turma     uuid.UUID
	mat       uuid.UUID
	per1      uuid.UUID
	per2      uuid.UUID
	per3      uuid.UUID
	per4      uuid.UUID
	alunos    []dominio.Aluno
}

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	relogio := func() time.Time { return hoje }
	f := &fixtura{
		t:     t,
		banco: b,
		esc:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		svcAv: avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b}),
		svc:   quadro.Novo(aplicacao.ArmazemQuadro{Banco: b}),
	}

	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.prof = f.usuario("Prof", dominio.PerfilProfessor)
	f.outroProf = f.usuario("OutroProf", dominio.PerfilProfessor)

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
	f.per3 = ano.Periodos[2].ID
	f.per4 = ano.Periodos[3].ID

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
	for _, nome := range []string{"Ana", "Bruno", "Carla"} {
		a, err := f.esc.CriarAluno(ctx, f.prof, f.turma, escolar.DadosAluno{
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

// CT-36 integração: quadro com períodos fechados e abertos.
func TestCT36_QuadroMistoFechadoAberto(t *testing.T) {
	f := novaFixtura(t)

	// Criar objetivos no período 1 e avaliar os alunos.
	objs1, err := f.svcAv.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
		PeriodoID:    f.per1,
		DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{
			{Descricao: "Obj 1"},
			{Descricao: "Obj 2"},
		},
	})
	f.ok(err)

	// Avaliar alunos no período 1.
	for _, al := range f.alunos {
		_, err := f.svcAv.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{
			TurmaID:      f.turma,
			DisciplinaID: f.mat,
			PeriodoID:    f.per1,
			Alteracoes: []dominio.AlteracaoAvaliacao{
				{ObjetivoTurmaID: objs1[0].ID, AlunoID: al.ID, Estado: "A"},
				{ObjetivoTurmaID: objs1[1].ID, AlunoID: al.ID, Estado: "A"},
			},
		})
		f.ok(err)
	}

	// Fechar o período 1.
	_, err = f.svcAv.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.per1)
	f.ok(err)

	// Criar objetivos no período 2 (aberto) e avaliar parcialmente.
	objs2, err := f.svcAv.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
		PeriodoID:    f.per2,
		DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{
			{Descricao: "Obj B2 1"},
			{Descricao: "Obj B2 2"},
		},
	})
	f.ok(err)

	_, err = f.svcAv.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{
		TurmaID:      f.turma,
		DisciplinaID: f.mat,
		PeriodoID:    f.per2,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs2[0].ID, AlunoID: f.alunos[0].ID, Estado: "A"},
			{ObjetivoTurmaID: objs2[1].ID, AlunoID: f.alunos[0].ID, Estado: "NA"},
		},
	})
	f.ok(err)

	// Montar o quadro.
	q, err := f.svc.MontarQuadro(ctx, f.turma, f.admin)
	if err != nil {
		t.Fatalf("CT-36: MontarQuadro falhou: %v", err)
	}

	if len(q.Celulas) == 0 {
		t.Fatal("CT-36: esperado pelo menos uma célula")
	}

	// Verificar que o período 1 fechado tem nota e o 2 aberto (Ana) tem nota calculada.
	for _, cel := range q.Celulas {
		if cel.AlunoID == f.alunos[0].ID {
			// Período 1 fechado: 2A/2 = 10,0.
			if cel.Notas[0] == nil {
				t.Errorf("CT-36: nota B1 de Ana esperada não-nil (bimestre fechado)")
			}
			// Período 2 aberto: 1A/2 cadastrados = 5,0.
			if cel.Notas[1] == nil {
				t.Errorf("CT-36: nota B2 de Ana esperada não-nil (bimestre aberto com avaliação)")
			}
			// Resultado deve ser em_curso (períodos abertos).
			if cel.Resultado.Situacao == "" {
				t.Errorf("CT-36: situação não preenchida")
			}
		}
		// Períodos 3 e 4 sem avaliações → nil.
		if cel.Notas[2] != nil {
			t.Errorf("CT-36: nota B3 deveria ser nil, obteve %s", cel.Notas[2].String())
		}
		if cel.Notas[3] != nil {
			t.Errorf("CT-36: nota B4 deveria ser nil, obteve %s", cel.Notas[3].String())
		}
	}
}

// CT-37 integração: aluno sem chamada tem frequência nil.
func TestCT37_AlunoSemChamadaFrequenciaNil(t *testing.T) {
	f := novaFixtura(t)

	q, err := f.svc.MontarQuadro(ctx, f.turma, f.admin)
	if err != nil {
		t.Fatalf("CT-37: MontarQuadro falhou: %v", err)
	}

	for _, cel := range q.Celulas {
		if cel.FrequenciaAnual != nil {
			t.Errorf("CT-37: sem chamadas, frequência deveria ser nil, obteve %s", cel.FrequenciaAnual.String())
		}
	}
}

// CT-51 integração: professor de outra disciplina acessa medias → 404.
func TestCT51_ProfSemVinculoRecebe404(t *testing.T) {
	f := novaFixtura(t)

	// outroProf não tem vínculo com f.turma.
	_, err := f.svc.MontarQuadro(ctx, f.turma, f.outroProf)
	if err == nil {
		t.Fatal("CT-51: esperado erro 404, não obteve erro")
	}
	var e *dominio.Erro
	if ok := errorAs(err, &e); !ok || e.Tipo != dominio.TipoNaoEncontrado {
		t.Errorf("CT-51: esperado TipoNaoEncontrado, obteve %v", err)
	}
}

func errorAs(err error, target **dominio.Erro) bool {
	var e *dominio.Erro
	if ok := func() bool {
		for e2 := err; e2 != nil; {
			if ee, ok2 := e2.(*dominio.Erro); ok2 {
				e = ee
				return true
			}
			break
		}
		return false
	}(); ok {
		*target = e
		return true
	}
	return false
}
