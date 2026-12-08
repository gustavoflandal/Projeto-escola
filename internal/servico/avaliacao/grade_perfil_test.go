package avaliacao_test

import (
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// notaDaGrade devolve a nota e o conceito do aluno na lista de notas da grade ou do lote.
func notaDaGrade(t *testing.T, notas []dominio.NotaAluno, aluno uuid.UUID) dominio.NotaAluno {
	t.Helper()
	for _, n := range notas {
		if n.AlunoID == aluno {
			return n
		}
	}
	t.Fatalf("aluno %s sem nota na grade", aluno)
	return dominio.NotaAluno{}
}

func texto(n *dominio.NotaAluno) string {
	if n.Nota == nil {
		return "—"
	}
	return n.Nota.String()
}

// TestGradeUsaOPerfil (T10, ponto 11): a nota ao vivo da grade e a do lote vêm do perfil efetivo:
// critério do denominador, escala e conceito. Ana tem 2 A, 1 NA e 1 NAV em 4 objetivos: com
// "avaliados", 2 ÷ 3 de 5 = 3,3 ("Bom"); com "cadastrados", 2 ÷ 4 de 5 = 2,5 ("Insuficiente").
func TestGradeUsaOPerfil(t *testing.T) {
	casos := []struct {
		nome, criterio, nota, conceito string
	}{
		{"avaliados", "avaliados", "3.3", "Bom"},
		{"cadastrados", "cadastrados", "2.5", "Insuficiente"},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			f := novaFixtura(t)
			if _, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET escala_maxima = 5, nota_aprovacao = 3,
				criterio_denominador = $1, expressao = 'numero_e_conceito',
				conceitos = '[{"notaDe":0,"rotulo":"Insuficiente"},{"notaDe":3,"rotulo":"Bom"}]'`, k.criterio); err != nil {
				t.Fatal(err)
			}
			objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj 1", "Obj 2", "Obj 3", "Obj 4")
			ana := f.alunos[0].ID
			res, err := f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{
				TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1,
				Alteracoes: []dominio.AlteracaoAvaliacao{
					{ObjetivoTurmaID: objs[0].ID, AlunoID: ana, Estado: dominio.EstadoA},
					{ObjetivoTurmaID: objs[1].ID, AlunoID: ana, Estado: dominio.EstadoA},
					{ObjetivoTurmaID: objs[2].ID, AlunoID: ana, Estado: dominio.EstadoNA},
				}})
			f.ok(err)
			n := notaDaGrade(t, res.NotasPorAluno, ana)
			if texto(&n) != k.nota || n.Conceito != k.conceito {
				t.Errorf("lote: nota %s, conceito %q; esperava %s e %q", texto(&n), n.Conceito, k.nota, k.conceito)
			}
			// Bruno, sem avaliação, não tem nota (e não tem conceito).
			if b := notaDaGrade(t, res.NotasPorAluno, f.alunos[1].ID); b.Nota != nil || b.Conceito != "" {
				t.Errorf("sem avaliação não há nota nem conceito: %+v", b)
			}

			g, err := f.svc.ListarAvaliacoes(ctx, f.regente, f.turma, f.mat, f.per1)
			f.ok(err)
			n = notaDaGrade(t, g.NotasPorAluno, ana)
			if texto(&n) != k.nota || n.Conceito != k.conceito || g.Criterio != k.criterio {
				t.Errorf("grade: nota %s, conceito %q, critério %s; esperava %s, %q e %s", texto(&n), n.Conceito, g.Criterio, k.nota, k.conceito, k.criterio)
			}
		})
	}
}

// TestGradeDoPeriodoFechadoUsaOInstantaneo: depois do fechamento, a grade mostra a nota pelo perfil
// do fechamento, mesmo que o perfil atual mude (período fechado: instantâneo; contrato do M8, 5.2).
func TestGradeDoPeriodoFechadoUsaOInstantaneo(t *testing.T) {
	f := novaFixtura(t)
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj 1", "Obj 2")
	var alt []dominio.AlteracaoAvaliacao
	for _, a := range f.alunos {
		alt = append(alt,
			dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoA},
			dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[1].ID, AlunoID: a.ID, Estado: dominio.EstadoNA})
	}
	_, err := f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1, Alteracoes: alt})
	f.ok(err)
	_, err = f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1) // escala 0 a 10: 1 de 2 = 5
	f.ok(err)

	// O perfil muda de escala depois do fechamento.
	_, err = f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET escala_maxima = 100, casas_decimais = 2, nota_aprovacao = 60`)
	f.ok(err)
	g, err := f.svc.ListarAvaliacoes(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	if n := notaDaGrade(t, g.NotasPorAluno, f.alunos[0].ID); texto(&n) != "5" {
		t.Errorf("período fechado: nota %s, esperava 5 (escala do instantâneo)", texto(&n))
	}
	// O período aberto usa o perfil atual (escala 0 a 100).
	objs2 := f.criarObjetivos(f.regente, f.turma, f.mat, f.per2, "Obj B2 1", "Obj B2 2")
	_, err = f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per2,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs2[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoA},
			{ObjetivoTurmaID: objs2[1].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoNA}}})
	f.ok(err)
	g, err = f.svc.ListarAvaliacoes(ctx, f.regente, f.turma, f.mat, f.per2)
	f.ok(err)
	if n := notaDaGrade(t, g.NotasPorAluno, f.alunos[0].ID); texto(&n) != "50" {
		t.Errorf("período aberto: nota %s, esperava 50 (escala atual)", texto(&n))
	}
}

// TestPerfilIndisponivelNaoCalcula (ponto 5): o serviço nunca calcula com um perfil de reserva. Sem perfil
// no ano, a grade, o lote e o fechamento recusam com 404 PERFIL_NAO_ENCONTRADO; com um instantâneo
// inválido num período fechado, a grade recusa em vez de cair no perfil atual.
func TestPerfilIndisponivelNaoCalcula(t *testing.T) {
	f := novaFixtura(t)
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj 1")
	var alt []dominio.AlteracaoAvaliacao
	for _, a := range f.alunos {
		alt = append(alt, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoA})
	}
	req := dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1, Alteracoes: alt}
	_, err := f.svc.GravarAvaliacoes(ctx, f.regente, req)
	f.ok(err)
	_, err = f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)

	// Instantâneo inválido no período fechado: a grade não calcula.
	_, err = f.banco.Pool.Exec(ctx, `UPDATE fechamento SET perfil_efetivo = '{"formato": 9}'::jsonb`)
	f.ok(err)
	if _, err := f.svc.ListarAvaliacoes(ctx, f.regente, f.turma, f.mat, f.per1); err == nil {
		t.Error("a grade de um período com instantâneo inválido deveria ser erro")
	}

	// Sem perfil no ano, nada se calcula nos períodos abertos.
	_, err = f.banco.Pool.Exec(ctx, `DELETE FROM perfil_avaliacao`)
	f.ok(err)
	objs2 := f.criarObjetivos(f.regente, f.turma, f.mat, f.per2, "Obj B2")
	req2 := dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per2,
		Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs2[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoA}}}
	_, err = f.svc.GravarAvaliacoes(ctx, f.regente, req2)
	esperar(t, "lote sem perfil", err, codigo("PERFIL_NAO_ENCONTRADO"))
	_, err = f.svc.ListarAvaliacoes(ctx, f.regente, f.turma, f.mat, f.per2)
	esperar(t, "grade sem perfil", err, codigo("PERFIL_NAO_ENCONTRADO"))
	_, err = f.svc.DesativarObjetivo(ctx, f.regente, objs2[0].ID) // sem objetivo ativo, não há NAV pendente
	f.ok(err)
	_, err = f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per2)
	esperar(t, "fechamento sem perfil", err, codigo("PERFIL_NAO_ENCONTRADO"))
}
