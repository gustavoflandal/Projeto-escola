package perfilavaliacao_test

import (
	"encoding/json"
	"errors"
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/perfilavaliacao"
)

// TestPerfilDaTurmaIgualAoPerfilDoAno: o PerfilDaTurma (um comando SQL, com jsonb_agg) e o
// PerfilDoAno (leitura pelas colunas) refazem a mesma leitura de dois jeitos. Sobre um perfil rico
// (tabela de faixas, conceitos, ajuste limitado e ajustes por série com conceitos nulos, "[]" e
// lista), os dois precisam devolver exatamente o mesmo perfil. Achado da revisão da T8/T9.
func TestPerfilDaTurmaIgualAoPerfilDoAno(t *testing.T) {
	f := novaFixtura(t)
	_, err := f.esc.AlterarTurma(ctx, f.admin, f.turma,
		escolar.AlteracaoTurma{Serie: escolar.SerieDefinida(&dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4})})
	if err != nil {
		t.Fatal(err)
	}

	c := f.perfil(f.ano.ID).Corpo
	c.Escala = perfilavaliacao.Escala{Minima: num("1"), Maxima: num("5"), CasasDecimais: ptr(2)}
	c.Conversao = perfilavaliacao.Conversao{Forma: "tabela", Faixas: []perfilavaliacao.FaixaDTO{
		{PercentualDe: *num("0"), Nota: *num("1")},
		{PercentualDe: *num("40.5"), Nota: *num("2.5")},
		{PercentualDe: *num("62.25"), Nota: *num("4")},
		{PercentualDe: *num("90"), Nota: *num("5")},
	}}
	c.CriterioDenominador = "avaliados"
	c.CriterioMediaAnual = "nota_arredondada"
	c.Aprovacao = perfilavaliacao.Aprovacao{Nota: num("3.5"), Base: ptr("exata"), PermiteReprovacao: ptr(true)}
	c.Frequencia = perfilavaliacao.Frequencia{Minima: num("82.5"), FaltaJustificadaConta: ptr(false)}
	c.Expressao = perfilavaliacao.Expressao{Forma: ptr("numero_e_conceito"), Conceitos: []perfilavaliacao.ConceitoDTO{
		{NotaDe: *num("1"), Rotulo: "Inicial"}, {NotaDe: *num("3.5"), Rotulo: "Alcançado \"pleno\""}}}
	c.AjusteNotaFinal = perfilavaliacao.AjusteNotaFinal{Modo: ptr("limitado"), Limite: num("0.5")}
	c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{
		{Nome: "1º ciclo", Nivel: "fundamental", AnoDe: 1, AnoAte: 3,
			Aprovacao: perfilavaliacao.Aprovacao{PermiteReprovacao: ptr(false)},
			Expressao: perfilavaliacao.Expressao{Forma: ptr("conceito"), Conceitos: []perfilavaliacao.ConceitoDTO{
				{NotaDe: *num("1"), Rotulo: "No alcanzó"}, {NotaDe: *num("3"), Rotulo: "Alcanzado"}}}},
		{Nome: "Médio", Nivel: "medio", AnoDe: 1, AnoAte: 3, Aprovacao: perfilavaliacao.Aprovacao{Nota: num("3"), Base: ptr("exibida")},
			Expressao:       perfilavaliacao.Expressao{Forma: ptr("numero"), Conceitos: []perfilavaliacao.ConceitoDTO{}}, // "[]": substitui por lista vazia
			AjusteNotaFinal: perfilavaliacao.AjusteNotaFinal{Modo: ptr("livre")}},
		{Nome: "Final", Nivel: "fundamental", AnoDe: 4, AnoAte: 9, Aprovacao: perfilavaliacao.Aprovacao{Nota: num("4.25")},
			AjusteNotaFinal: perfilavaliacao.AjusteNotaFinal{Modo: ptr("limitado"), Limite: num("1")}}, // conceitos nulos: herda
	}
	if _, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, c); err != nil {
		var e *dominio.Erro
		if errors.As(err, &e) {
			t.Fatalf("%v: %v", err, e.Campos)
		}
		t.Fatal(err)
	}

	r := f.banco.Repos()
	doAno, err := r.PerfilDoAno(ctx, f.ano.ID)
	if err != nil {
		t.Fatal(err)
	}
	daTurma, err := r.PerfilDaTurma(ctx, f.turma)
	if err != nil {
		t.Fatal(err)
	}

	// A comparação é pelo JSON: distingue nulo de "[]" e vê o valor de cada decimal sem depender da
	// escala interna dele (6 e 6,00 são o mesmo número).
	a, errA := json.Marshal(doAno)
	b, errB := json.Marshal(daTurma.Perfil)
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}
	if string(a) != string(b) {
		t.Errorf("PerfilDaTurma difere do PerfilDoAno\n  do ano:   %s\n  da turma: %s", a, b)
	}
	// O perfil rico de fato exercita o que se quer comparar.
	if len(doAno.AjustesSerie) != 3 || len(doAno.Faixas) != 4 || len(doAno.Conceitos) != 2 || doAno.LimiteAjuste == nil {
		t.Fatalf("perfil de teste pobre: %+v", doAno)
	}
	var nulos, vazios int
	for _, aj := range doAno.AjustesSerie {
		switch {
		case aj.Conceitos == nil:
			nulos++
		case len(aj.Conceitos) == 0:
			vazios++
		}
	}
	if nulos != 1 || vazios != 1 {
		t.Errorf("conceitos de ajuste: %d nulos e %d vazios, esperava 1 e 1", nulos, vazios)
	}
	if daTurma.Serie == nil || daTurma.Serie.Ano != 4 {
		t.Errorf("série da turma: %+v", daTurma.Serie)
	}
}
