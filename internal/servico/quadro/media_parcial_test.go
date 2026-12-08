package quadro_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
)

// prepararMediaParcial deixa o período 1 fechado (nota 10,0) e o período 2 aberto,
// com 3 objetivos cadastrados e Ana com A, A, NA: razão exata 6,6667, arredondada 6,7.
func (f *fixtura) prepararMediaParcial() {
	f.t.Helper()
	objs1, err := f.svcAv.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
		PeriodoID: f.per1, DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "B1 1"}, {Descricao: "B1 2"}},
	})
	f.ok(err)
	for _, al := range f.alunos {
		_, err := f.svcAv.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{
			TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1,
			Alteracoes: []dominio.AlteracaoAvaliacao{
				{ObjetivoTurmaID: objs1[0].ID, AlunoID: al.ID, Estado: "A"},
				{ObjetivoTurmaID: objs1[1].ID, AlunoID: al.ID, Estado: "A"},
			},
		})
		f.ok(err)
	}
	_, err = f.svcAv.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.per1)
	f.ok(err)

	objs2, err := f.svcAv.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
		PeriodoID: f.per2, DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "B2 1"}, {Descricao: "B2 2"}, {Descricao: "B2 3"}},
	})
	f.ok(err)
	_, err = f.svcAv.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{
		TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per2,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs2[0].ID, AlunoID: f.alunos[0].ID, Estado: "A"},
			{ObjetivoTurmaID: objs2[1].ID, AlunoID: f.alunos[0].ID, Estado: "A"},
			{ObjetivoTurmaID: objs2[2].ID, AlunoID: f.alunos[0].ID, Estado: "NA"},
		},
	})
	f.ok(err)
}

// definirCriterioMedia muda o critério da média anual no perfil de avaliação do ano (desde o M8 o
// critério é do perfil, e não da escola). Vale para os períodos abertos; os fechados trazem o
// critério do instantâneo.
func (f *fixtura) definirCriterioMedia(c dominio.CriterioMediaAnual) {
	f.t.Helper()
	_, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET criterio_media_anual = $1`, string(c))
	f.ok(err)
}

// Defeito do M8 (T3, ADR-0009 item 5): com nota_exata, o período aberto entra na
// média parcial pela razão exata. A nota do período exibida continua arredondada.
func TestM8T3_MediaParcialQuadro(t *testing.T) {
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
			f.prepararMediaParcial()
			f.definirCriterioMedia(c.criterio)

			q, err := f.svc.MontarQuadro(ctx, f.turma, f.admin)
			f.ok(err)
			achou := false
			for _, cel := range q.Celulas {
				if cel.AlunoID != f.alunos[0].ID {
					continue
				}
				achou = true
				if cel.Notas[1] == nil || !cel.Notas[1].Equal(decimal.RequireFromString("6.7")) {
					t.Errorf("nota exibida do período aberto deve continuar 6,7, obteve %v", cel.Notas[1])
				}
				if cel.MediaAnual == nil || !cel.MediaAnual.Equal(decimal.RequireFromString(c.media)) {
					t.Errorf("média parcial esperada %s, obteve %v", c.media, cel.MediaAnual)
				}
			}
			if !achou {
				t.Fatal("célula da Ana não encontrada")
			}
		})
	}
}

// prepararPar deixa o período 1 fechado com a1 de c1 objetivos atingidos e o
// período 2 aberto com a2 de c2, para a Ana. Os demais alunos ficam com tudo A.
// Devolve uma função que fecha o período 2.
func (f *fixtura) prepararPar(a1, c1, a2, c2 int) (fecharPer2 func()) {
	f.t.Helper()
	lancar := func(per uuid.UUID, atingidos, cadastrados int) {
		itens := make([]dominio.NovoObjetivoItem, cadastrados)
		for i := range itens {
			itens[i] = dominio.NovoObjetivoItem{Descricao: fmt.Sprintf("Objetivo %d", i+1)}
		}
		objs, err := f.svcAv.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
			PeriodoID: per, DisciplinaID: f.mat, Objetivos: itens,
		})
		f.ok(err)
		var alts []dominio.AlteracaoAvaliacao
		for k, al := range f.alunos {
			for i, o := range objs {
				estado := dominio.EstadoAvaliacao("A")
				if k == 0 && i >= atingidos {
					estado = "NA"
				}
				alts = append(alts, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: o.ID, AlunoID: al.ID, Estado: estado})
			}
		}
		_, err = f.svcAv.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{
			TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: per, Alteracoes: alts,
		})
		f.ok(err)
	}
	lancar(f.per1, a1, c1)
	_, err := f.svcAv.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.per1)
	f.ok(err)
	lancar(f.per2, a2, c2)
	return func() {
		f.t.Helper()
		_, err := f.svcAv.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.per2)
		f.ok(err)
	}
}

func (f *fixtura) mediaDaAna() *decimal.Decimal {
	f.t.Helper()
	q, err := f.svc.MontarQuadro(ctx, f.turma, f.admin)
	f.ok(err)
	for _, cel := range q.Celulas {
		if cel.AlunoID == f.alunos[0].ID && cel.DisciplinaID == f.mat {
			return cel.MediaAnual
		}
	}
	f.t.Fatal("célula da Ana não encontrada")
	return nil
}

// Achado do guardiao-calculo na T3: a exata do período aberto precisa ter as mesmas
// 4 casas da gravada no fechamento. 1/3 fechado (3,3333) + 11/12 aberto: com 16
// dígitos a média sairia (3,3333 + 9,1666…)/2 = 6,24998 → 6,2; com 4 casas,
// (3,3333 + 9,1667)/2 = 6,25 → 6,3, o mesmo valor de depois do fechamento.
func TestM8T3_MediaParcialQuadroIgualAposFechamento(t *testing.T) {
	casos := []struct {
		nome           string
		a1, c1, a2, c2 int
		media          string
	}{
		{"M8-T3 1/3 fechado + 11/12 aberto = 6,3", 1, 3, 11, 12, "6.3"},
		{"M8-T3 1/3 fechado + 5/12 aberto = 3,8", 1, 3, 5, 12, "3.8"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			f := novaFixtura(t)
			fechar := f.prepararPar(c.a1, c.c1, c.a2, c.c2)
			f.definirCriterioMedia(dominio.MediaNotaExata)

			antes := f.mediaDaAna()
			if antes == nil || !antes.Equal(decimal.RequireFromString(c.media)) {
				t.Fatalf("média parcial esperada %s, obteve %v", c.media, antes)
			}
			fechar()
			depois := f.mediaDaAna()
			if depois == nil || !depois.Equal(*antes) {
				t.Fatalf("a média mudou ao fechar o período 2: antes %v, depois %v", antes, depois)
			}
		})
	}
}

// D-63: a média anual com nota_exata usa a fração exata de cada período, aberto ou
// fechado. Com a exata de 4 casas gravada no fechamento, estes pares davam 6,0 e 4,9.
func TestD63_MediaExataQuadro(t *testing.T) {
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
			fechar := f.prepararPar(c.a1, c.c1, c.a2, c.c2)
			f.definirCriterioMedia(dominio.MediaNotaExata)

			if m := f.mediaDaAna(); m == nil || !m.Equal(decimal.RequireFromString(c.media)) {
				t.Fatalf("com o período 2 aberto: esperada %s, obteve %v", c.media, m)
			}
			fechar()
			if m := f.mediaDaAna(); m == nil || !m.Equal(decimal.RequireFromString(c.media)) {
				t.Fatalf("com os dois períodos fechados: esperada %s, obteve %v", c.media, m)
			}
		})
	}
}
