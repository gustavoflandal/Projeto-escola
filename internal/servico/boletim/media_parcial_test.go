package boletim_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/avaliacao"
)

// Defeito do M8 (T3, ADR-0009 item 5): período 1 fechado (10,0) e período 2 aberto
// com A, A, NA em 3 objetivos (exata 6,6667, arredondada 6,7).
func TestM8T3_MediaParcialBoletim(t *testing.T) {
	casos := []struct {
		nome     string
		criterio dominio.CriterioMediaAnual
		media    string
	}{
		{"M8-T3 nota_exata usa a razão exata do período aberto: (10+6,6667)/2 = 8,3", dominio.MediaNotaExata, "8.3"},
		{"M8-T3 nota_arredondada segue a arredondada do período aberto: (10+6,7)/2 = 8,4", dominio.MediaNotaArredondada, "8.4"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			f := novaFixtura(t)
			av := avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: f.banco})
			per2 := f.per2

			objs1, err := av.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
				PeriodoID: f.per1, DisciplinaID: f.mat,
				Objetivos: []dominio.NovoObjetivoItem{{Descricao: "B1 1"}, {Descricao: "B1 2"}},
			})
			f.ok(err)
			_, err = av.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{
				TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1,
				Alteracoes: []dominio.AlteracaoAvaliacao{
					{ObjetivoTurmaID: objs1[0].ID, AlunoID: f.aluno.ID, Estado: "A"},
					{ObjetivoTurmaID: objs1[1].ID, AlunoID: f.aluno.ID, Estado: "A"},
				},
			})
			f.ok(err)
			_, err = av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.per1)
			f.ok(err)

			objs2, err := av.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
				PeriodoID: per2, DisciplinaID: f.mat,
				Objetivos: []dominio.NovoObjetivoItem{{Descricao: "B2 1"}, {Descricao: "B2 2"}, {Descricao: "B2 3"}},
			})
			f.ok(err)
			_, err = av.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{
				TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: per2,
				Alteracoes: []dominio.AlteracaoAvaliacao{
					{ObjetivoTurmaID: objs2[0].ID, AlunoID: f.aluno.ID, Estado: "A"},
					{ObjetivoTurmaID: objs2[1].ID, AlunoID: f.aluno.ID, Estado: "A"},
					{ObjetivoTurmaID: objs2[2].ID, AlunoID: f.aluno.ID, Estado: "NA"},
				},
			})
			f.ok(err)

			f.definirCriterioMedia(c.criterio)

			dados, err := f.svc.MontarBoletim(ctx, f.turma, f.aluno.ID, f.admin)
			f.ok(err)
			achou := false
			for _, d := range dados.Disciplinas {
				if d.ID != f.mat {
					continue
				}
				achou = true
				if d.Notas[1] == nil || !d.Notas[1].Equal(decimal.RequireFromString("6.7")) {
					t.Errorf("nota exibida do período aberto deve continuar 6,7, obteve %v", d.Notas[1])
				}
				if d.MediaAnual == nil || !d.MediaAnual.Equal(decimal.RequireFromString(c.media)) {
					t.Errorf("média parcial esperada %s, obteve %v", c.media, d.MediaAnual)
				}
			}
			if !achou {
				t.Fatal("disciplina não encontrada no boletim")
			}
		})
	}
}

// Achado do guardiao-calculo na T3: com 1/3 fechado (3,3333) e 11/12 aberto, a média
// parcial do boletim é 6,3 (exata em 4 casas, como a gravada) e não muda ao fechar o
// período 2. Com 16 dígitos no período aberto, sairia 6,2.
func TestM8T3_MediaParcialBoletimIgualAposFechamento(t *testing.T) {
	f := novaFixtura(t)
	av := avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: f.banco})
	lancar := func(per uuid.UUID, atingidos, cadastrados int) { f.lancar(av, per, atingidos, cadastrados) }
	media := f.mediaDoAluno

	lancar(f.per1, 1, 3)
	_, err := av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.per1)
	f.ok(err)
	lancar(f.per2, 11, 12)
	f.definirCriterioMedia(dominio.MediaNotaExata)

	antes := media()
	if antes == nil || !antes.Equal(decimal.RequireFromString("6.3")) {
		t.Fatalf("média parcial esperada 6,3, obteve %v", antes)
	}
	_, err = av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.per2)
	f.ok(err)
	if depois := media(); depois == nil || !depois.Equal(*antes) {
		t.Fatalf("a média mudou ao fechar o período 2: antes %v, depois %v", antes, depois)
	}
}

// lancar cria `cadastrados` objetivos no período e avalia o aluno com A nos
// `atingidos` primeiros e NA nos demais.
func (f *fixtura) lancar(av *avaliacao.Servico, per uuid.UUID, atingidos, cadastrados int) {
	f.t.Helper()
	itens := make([]dominio.NovoObjetivoItem, cadastrados)
	for i := range itens {
		itens[i] = dominio.NovoObjetivoItem{Descricao: fmt.Sprintf("Objetivo %d", i+1)}
	}
	objs, err := av.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
		PeriodoID: per, DisciplinaID: f.mat, Objetivos: itens,
	})
	f.ok(err)
	alts := make([]dominio.AlteracaoAvaliacao, len(objs))
	for i, o := range objs {
		estado := dominio.EstadoAvaliacao("A")
		if i >= atingidos {
			estado = "NA"
		}
		alts[i] = dominio.AlteracaoAvaliacao{ObjetivoTurmaID: o.ID, AlunoID: f.aluno.ID, Estado: estado}
	}
	_, err = av.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{
		TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: per, Alteracoes: alts,
	})
	f.ok(err)
}

// mediaDoAluno devolve a média anual de Matemática no boletim do aluno.
func (f *fixtura) mediaDoAluno() *decimal.Decimal {
	f.t.Helper()
	dados, err := f.svc.MontarBoletim(ctx, f.turma, f.aluno.ID, f.admin)
	f.ok(err)
	for _, d := range dados.Disciplinas {
		if d.ID == f.mat {
			return d.MediaAnual
		}
	}
	f.t.Fatal("disciplina não encontrada no boletim")
	return nil
}

// D-63: a média anual do boletim com nota_exata usa a fração exata de cada período,
// aberto ou fechado. Com a exata de 4 casas gravada, estes pares davam 6,0 e 4,9.
func TestD63_MediaExataBoletim(t *testing.T) {
	casos := []struct {
		nome           string
		a1, c1, a2, c2 int
		media          string
	}{
		{"D-63 15/53 fechado + 39/43 = 5,9", 15, 53, 39, 43, "5.9"},
		{"D-63 1/47 fechado + 37/39 = 4,8", 1, 47, 37, 39, "4.8"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			f := novaFixtura(t)
			av := avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: f.banco})
			f.lancar(av, f.per1, c.a1, c.c1)
			_, err := av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.per1)
			f.ok(err)
			f.lancar(av, f.per2, c.a2, c.c2)
			f.definirCriterioMedia(dominio.MediaNotaExata)

			if m := f.mediaDoAluno(); m == nil || !m.Equal(decimal.RequireFromString(c.media)) {
				t.Fatalf("com o período 2 aberto: esperada %s, obteve %v", c.media, m)
			}
			_, err = av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.per2)
			f.ok(err)
			if m := f.mediaDoAluno(); m == nil || !m.Equal(decimal.RequireFromString(c.media)) {
				t.Fatalf("com os dois períodos fechados: esperada %s, obteve %v", c.media, m)
			}
		})
	}
}

// definirCriterioMedia muda o critério da média anual no perfil de avaliação do ano (desde o M8 o
// critério é do perfil, e não da escola). Vale para os períodos abertos; os fechados trazem o
// critério do instantâneo.
func (f *fixtura) definirCriterioMedia(c dominio.CriterioMediaAnual) {
	f.t.Helper()
	_, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET criterio_media_anual = $1`, string(c))
	f.ok(err)
}
