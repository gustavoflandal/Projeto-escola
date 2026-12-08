package analise_test

import (
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/escolar"
)

// TestMatrizG3 (RF-ANA-01, H-506): a matriz objetivo × aluno traz os objetivos e os alunos ativos na
// ordem, o estado de cada célula (NAV para o não avaliado) e a taxa de êxito do objetivo.
func TestMatrizG3(t *testing.T) {
	f := novaFixtura(t)
	objs, err := f.svcAv.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
		PeriodoID: f.per1, DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}, {Descricao: "Decimais"}},
	})
	f.ok(err)
	// Ana atinge o primeiro, Bruno não; o segundo não foi avaliado.
	_, err = f.svcAv.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{
		TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoA},
			{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos[1].ID, Estado: dominio.EstadoNA},
		}})
	f.ok(err)

	m, err := f.svc.MatrizObjetivoAluno(ctx, f.turma, f.mat, f.per1, f.admin)
	f.ok(err)
	if m.PeriodoNumero != 1 || len(m.Objetivos) != 2 || len(m.Alunos) != len(f.alunos) || len(m.Celulas) != 2*len(f.alunos) {
		t.Fatalf("matriz: período %d, %d objetivos, %d alunos, %d células", m.PeriodoNumero, len(m.Objetivos), len(m.Alunos), len(m.Celulas))
	}
	estados := map[string]int{}
	for _, c := range m.Celulas {
		estados[c.Estado]++
		if c.ObjetivoTurmaID == objs[0].ID && c.TaxaExito == nil {
			t.Errorf("o objetivo avaliado deveria ter taxa de êxito")
		}
		if c.ObjetivoTurmaID == objs[1].ID && c.TaxaExito != nil {
			t.Errorf("o objetivo não avaliado não tem taxa: %s", c.TaxaExito)
		}
	}
	if estados["A"] != 1 || estados["NA"] != 1 || estados["NAV"] != 2*len(f.alunos)-2 {
		t.Errorf("estados das células: %v", estados)
	}
	if c := m.Celulas[0]; c.TaxaExito == nil || c.TaxaExito.String() != "0.5" {
		t.Errorf("taxa do primeiro objetivo = %v, esperava 0,5 (1 de 2)", c.TaxaExito)
	}

	// Disciplina fora da turma e período inexistente são recusados; sem vínculo, 404.
	if _, err := f.svc.MatrizObjetivoAluno(ctx, f.turma, uuid.New(), f.per1, f.admin); err == nil {
		t.Error("disciplina fora da turma deveria ser recusada")
	}
	if _, err := f.svc.MatrizObjetivoAluno(ctx, f.turma, f.mat, uuid.New(), f.admin); err == nil {
		t.Error("período inexistente deveria ser recusado")
	}
	if _, err := f.svc.MatrizObjetivoAluno(ctx, f.turma, f.mat, f.per1, dominio.Ator{UsuarioID: uuid.New(), Perfil: dominio.PerfilProfessor}); err == nil {
		t.Error("sem vínculo deveria ser recusado")
	}
}

// TestRegistroEmAtraso: 3 ou mais dias letivos sem chamada geram o alerta de registro em atraso.
func TestRegistroEmAtraso(t *testing.T) {
	f := novaFixtura(t)
	dias := []dominio.Data{dominio.NovaData(2026, 3, 2), dominio.NovaData(2026, 3, 3), dominio.NovaData(2026, 3, 4)}
	_, err := f.esc.IncluirDias(ctx, f.prof, f.turma, escolar.NovosDias{Datas: dias})
	f.ok(err)
	res, err := f.svc.ListarAlertas(ctx, f.turma, f.admin)
	f.ok(err)
	alertas := res.Alertas
	achou := false
	for _, a := range alertas {
		if a.Tipo == "registro_em_atraso" && a.Severidade == "media" {
			achou = true
		}
	}
	if !achou {
		t.Errorf("3 dias sem chamada deveriam gerar o alerta de registro em atraso: %+v", alertas)
	}
}
