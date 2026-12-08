package escolar_test

import (
	"errors"
	"testing"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/perfilavaliacao"

	"github.com/shopspring/decimal"
)

func codigoDe(err error, codigo string) bool {
	return errors.Is(err, dominio.NovoErro(dominio.TipoRegraViolada, codigo, ""))
}

// comAjustesPorSerie dá ao perfil do ano da fixtura dois ajustes por série: "1º ciclo" (1º ao 3º
// ano) e "Final" (4º ao 9º ano), ambos do ensino fundamental.
func (f *fixtura) comAjustesPorSerie() {
	f.t.Helper()
	// O perfil só aceita ajustes por série quando as turmas ativas do ano já têm série.
	if _, err := f.mudarSerie(&dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4}); err != nil {
		f.t.Fatal(err)
	}
	perf := perfilavaliacao.Novo(aplicacao.ArmazemPerfil{Banco: f.banco})
	p, err := perf.Obter(ctx, f.admin, f.ano.ID)
	if err != nil {
		f.t.Fatal(err)
	}
	c := p.Corpo
	nota := perfilavaliacao.NovoNumero(decimal.RequireFromString("4.5"))
	c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{
		{Nome: "1º ciclo", Nivel: "fundamental", AnoDe: 1, AnoAte: 3,
			Aprovacao: perfilavaliacao.Aprovacao{PermiteReprovacao: ptr(false)}},
		{Nome: "Final", Nivel: "fundamental", AnoDe: 4, AnoAte: 9,
			Aprovacao: perfilavaliacao.Aprovacao{Nota: nota}},
	}
	if _, err := perf.Atualizar(ctx, f.admin, f.ano.ID, c); err != nil {
		var e *dominio.Erro
		if errors.As(err, &e) {
			f.t.Fatalf("%v: %v", err, e.Campos)
		}
		f.t.Fatal(err)
	}
}

func (f *fixtura) mudarSerie(s *dominio.Serie) (dominio.Turma, error) {
	return f.svc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: escolar.SerieDefinida(s)})
}

// TestSerieDaTurmaValidaOFormato: nível e ano da série têm 400 por campo (10.5).
func TestSerieDaTurmaValidaOFormato(t *testing.T) {
	f := novaFixtura(t)
	casos := []struct {
		nome  string
		serie dominio.Serie
		campo string
	}{
		{"nível desconhecido", dominio.Serie{Nivel: "superior", Ano: 4}, "serie.nivel"},
		{"ano zero", dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 0}, "serie.ano"},
		{"ano acima de 9", dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 10}, "serie.ano"},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			s := k.serie
			_, err := f.mudarSerie(&s)
			var e *dominio.Erro
			if !errors.Is(err, dominio.ErrValidacao) || !errors.As(err, &e) || e.Campos[k.campo] == "" {
				t.Fatalf("esperava 400 no campo %s: %v", k.campo, err)
			}
		})
	}
	// Sem ajustes por série, a série é opcional: define e limpa.
	tm, err := f.mudarSerie(&dominio.Serie{Nivel: dominio.NivelMedio, Ano: 2})
	if err != nil || tm.Serie == nil || tm.Serie.Ano != 2 {
		t.Fatalf("define a série: %+v %v", tm.Serie, err)
	}
	tm, err = f.mudarSerie(nil)
	if err != nil || tm.Serie != nil {
		t.Fatalf("limpa a série: %+v %v", tm.Serie, err)
	}
}

// TestSerieObrigatoriaComAjustesPorSerie: com o perfil do ano tendo ajustes por série, a turma ativa
// precisa de série (SERIE_OBRIGATORIA); uma série coberta por um ajuste é aceita.
func TestSerieObrigatoriaComAjustesPorSerie(t *testing.T) {
	f := novaFixtura(t)
	f.comAjustesPorSerie()
	if _, err := f.mudarSerie(nil); !codigoDe(err, "SERIE_OBRIGATORIA") {
		t.Fatalf("limpar a série com ajustes no perfil: %v", err)
	}
	if tm, err := f.mudarSerie(&dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4}); err != nil || tm.Serie == nil {
		t.Fatalf("série coberta pelo ajuste: %+v %v", tm.Serie, err)
	}
	// Turma inativa não exige série.
	if _, err := f.svc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Ativa: ptr(false), Serie: escolar.SerieDefinida(nil)}); err != nil {
		t.Fatalf("turma inativa sem série: %v", err)
	}
}

// TestSerieTravadaDepoisDaPrimeiraAvaliacao: com o perfil travado, a série só muda dentro da mesma
// faixa de ajuste (SERIE_TRAVADA); uma série sem ajuste que a cubra conta como "nenhum" (5.3).
func TestSerieTravadaDepoisDaPrimeiraAvaliacao(t *testing.T) {
	f := novaFixtura(t)
	f.comAjustesPorSerie()
	if _, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET travado_em = now() WHERE ano_letivo_id = $1`, f.ano.ID); err != nil {
		t.Fatal(err)
	}
	if tm, err := f.mudarSerie(&dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 6}); err != nil || tm.Serie.Ano != 6 {
		t.Fatalf("mesma faixa de ajuste (4 a 9): %+v %v", tm.Serie, err)
	}
	if _, err := f.mudarSerie(&dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 2}); !codigoDe(err, "SERIE_TRAVADA") {
		t.Fatalf("outra faixa de ajuste: %v", err)
	}
	if _, err := f.mudarSerie(&dominio.Serie{Nivel: dominio.NivelMedio, Ano: 1}); !codigoDe(err, "SERIE_TRAVADA") {
		t.Fatalf("série sem ajuste que a cubra: %v", err)
	}
	// Sem mexer na série, o resto da turma continua editável com o perfil travado.
	if _, err := f.svc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Nome: ptr("4º ano B")}); err != nil {
		t.Fatalf("renomear com o perfil travado: %v", err)
	}
}

// TestMudarQuantidadeDePeriodos (10.3): acrescenta e remove períodos do fim; PERIODO_EM_USO com dia
// letivo no período a remover; PERFIL_TRAVADO depois da primeira avaliação. Sobe a versão do perfil
// e audita.
func TestMudarQuantidadeDePeriodos(t *testing.T) {
	f := novaFixtura(t)
	base := ano2026().Periodos

	// Período 4 em uso (dia letivo em novembro): não sai.
	if _, err := f.svc.IncluirDias(ctx, f.regente, f.turma, escolar.NovosDias{Datas: []dominio.Data{data(11, 3)}}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, base[:3]); !codigoDe(err, "PERIODO_EM_USO") {
		t.Fatalf("remover período em uso: %v", err)
	}
	if _, err := f.banco.Pool.Exec(ctx, `DELETE FROM dia_letivo WHERE data = '2026-11-03'`); err != nil {
		t.Fatal(err)
	}

	ano, err := f.svc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, base[:3])
	if err != nil || len(ano.Periodos) != 3 {
		t.Fatalf("remover o 4º período: %d períodos, %v", len(ano.Periodos), err)
	}
	ano, err = f.svc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, base)
	if err != nil || len(ano.Periodos) != 4 {
		t.Fatalf("acrescentar o 4º período: %d períodos, %v", len(ano.Periodos), err)
	}
	var versao, auditorias int
	if err := f.banco.Pool.QueryRow(ctx, `SELECT versao FROM perfil_avaliacao WHERE ano_letivo_id = $1`, f.ano.ID).Scan(&versao); err != nil {
		t.Fatal(err)
	}
	if err := f.banco.Pool.QueryRow(ctx, `SELECT count(*) FROM auditoria WHERE entidade = 'perfil_avaliacao' AND acao = 'alteracao'`).Scan(&auditorias); err != nil {
		t.Fatal(err)
	}
	if versao != 3 || auditorias != 2 {
		t.Errorf("duas mudanças de quantidade: versão %d (esperava 3) e %d auditorias (esperava 2)", versao, auditorias)
	}

	if _, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET travado_em = now() WHERE ano_letivo_id = $1`, f.ano.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, base[:3]); !codigoDe(err, "PERFIL_TRAVADO") {
		t.Fatalf("mudar a quantidade com o perfil travado: %v", err)
	}
}
