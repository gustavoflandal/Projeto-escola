package dominio_test

import (
	"testing"

	"alcance/internal/dominio"
)

func TestEnumeracoesDeNotas(t *testing.T) {
	for _, m := range dominio.Modalidades() {
		if !m.Valida() {
			t.Errorf("%s deveria ser válida", m)
		}
	}
	if dominio.ModalidadeAvaliacao("prova").Valida() || dominio.ModalidadeAvaliacao("").Valida() {
		t.Error("modalidade desconhecida aceita")
	}
	casos := []struct {
		m              dominio.ModalidadeAvaliacao
		objetivos, nts bool
	}{
		{dominio.ModalidadeObjetivos, true, false},
		{dominio.ModalidadeNotas, false, true},
		{dominio.ModalidadeMista, true, true},
	}
	for _, c := range casos {
		if c.m.AceitaObjetivos() != c.objetivos || c.m.AceitaNotas() != c.nts {
			t.Errorf("%s: objetivos %v notas %v", c.m, c.m.AceitaObjetivos(), c.m.AceitaNotas())
		}
	}
	for _, tp := range dominio.TiposInstrumento() {
		if !tp.Valido() {
			t.Errorf("tipo %s deveria ser válido", tp)
		}
	}
	// M9b: a recuperação e o exame são tipos válidos, mas não comuns; um tipo desconhecido não é nada disso.
	for _, tp := range []dominio.TipoInstrumento{dominio.TipoRecuperacao, dominio.TipoExame} {
		if !tp.Valido() || tp.Comum() {
			t.Errorf("%s: válido e não comum", tp)
		}
	}
	if !dominio.TipoProva.Comum() || dominio.TipoInstrumento("quiz").Valido() || dominio.TipoInstrumento("quiz").Comum() {
		t.Error("tipos comuns e desconhecidos")
	}
	if !dominio.AusenciaZero.Valida() || !dominio.AusenciaFora.Valida() || dominio.PoliticaAusencia("meia").Valida() {
		t.Error("política de ausência")
	}
}
