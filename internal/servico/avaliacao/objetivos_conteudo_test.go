package avaliacao_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
)

// TestObjetivoNasceVinculadoAoConteudo: o objetivo criado a partir de um
// conteúdo diário fica vinculado a ele na mesma transação; conteúdo
// inexistente no período recusa a criação e não deixa objetivo órfão.
func TestObjetivoNasceVinculadoAoConteudo(t *testing.T) {
	f := novaFixtura(t)
	dia := diario.Novo(aplicacao.ArmazemDiario{Banco: f.banco}, func() time.Time { return hoje })
	data := dominio.NovaData(2026, time.March, 9)

	_, err := f.esc.IncluirDias(ctx, f.admin, f.turma, escolar.NovosDias{Datas: []dominio.Data{data}})
	f.ok(err)
	_, err = dia.GravarConteudo(ctx, f.regente, f.turma, data, 1, diario.NovoConteudo{
		Texto: "Frações equivalentes", DisciplinaIDs: []uuid.UUID{f.mat},
	})
	f.ok(err)

	objs, err := f.svc.CriarObjetivos(ctx, f.regente, f.turma, dominio.CriarObjetivosReq{
		PeriodoID: f.per1, DisciplinaID: f.mat,
		Conteudo:  &dominio.ConteudoRef{Data: data, Ordem: 1},
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Reconhecer frações equivalentes"}},
	})
	f.ok(err)

	lista, err := dia.Conteudos(ctx, f.regente, f.turma, 1, "", nil)
	f.ok(err)
	if len(lista) != 1 || len(lista[0].ObjetivoIDs) != 1 || lista[0].ObjetivoIDs[0] != objs[0].ID {
		t.Fatalf("conteúdo deveria listar o objetivo criado, veio %+v", lista)
	}

	// Conteúdo que não existe: erro e nenhum objetivo novo.
	antes, _ := f.svc.ListarObjetivos(ctx, f.regente, f.turma, f.mat, f.per1)
	_, err = f.svc.CriarObjetivos(ctx, f.regente, f.turma, dominio.CriarObjetivosReq{
		PeriodoID: f.per1, DisciplinaID: f.mat,
		Conteudo:  &dominio.ConteudoRef{Data: data, Ordem: 2},
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Órfão"}},
	})
	esperar(t, "conteúdo inexistente", err, codigo("CONTEUDO_NAO_ENCONTRADO"))
	depois, _ := f.svc.ListarObjetivos(ctx, f.regente, f.turma, f.mat, f.per1)
	if len(depois.Objetivos) != len(antes.Objetivos) {
		t.Fatalf("a criação deveria ter sido desfeita (%d → %d)", len(antes.Objetivos), len(depois.Objetivos))
	}
}
