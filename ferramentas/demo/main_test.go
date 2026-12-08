package main

import "testing"

// A trava que protege o DROP SCHEMA (revisão de segurança do M1).
func TestConfigDemo(t *testing.T) {
	recusadas := []string{
		"postgres://u:p@h/alcance",
		"postgres://u:p@h/x_demo?dbname=alcance",   // caminho engana, parâmetro manda
		"postgres://u:p@h/x_demo?database=alcance", // idem
		"host=h dbname=alcance application_name=x_demo",
		"::não é url::",
	}
	for _, u := range recusadas {
		if _, err := configDemo(u, "desenvolvimento"); err == nil {
			t.Errorf("deveria recusar %q", u)
		}
	}
	if _, err := configDemo("postgres://u:p@h/alcance_demo", "desenvolvimento"); err != nil {
		t.Errorf("banco de demonstração válido recusado: %v", err)
	}
	if _, err := configDemo("postgres://u:p@h/alcance_demo", "producao"); err == nil {
		t.Error("em produção a demonstração nunca roda")
	}
}

// A semeadura de prova (8ºA) só roda em alcance_demo, e em nenhum outro banco *_demo (contrato do M9, 10.7).
func TestDemoNotasSoNoAlcanceDemo(t *testing.T) {
	if !semearNotasNoBanco("alcance_demo") {
		t.Error("em alcance_demo a semeadura de notas deve rodar")
	}
	for _, outro := range []string{"alcance_equiv_demo", "x_demo", "alcance_demo2", "Alcance_demo", "alcance", ""} {
		if semearNotasNoBanco(outro) {
			t.Errorf("a semeadura de notas não deve rodar em %q", outro)
		}
	}
}

// O seed de volume (D-91) tem a mesma trava da semeadura de notas: só em alcance_demo.
func TestDemoVolumeSoNoAlcanceDemo(t *testing.T) {
	if !semearVolumeNoBanco("alcance_demo") {
		t.Error("em alcance_demo o seed de volume deve rodar")
	}
	for _, outro := range []string{"alcance_equiv_demo", "x_demo", "alcance_demo2", "Alcance_demo", "alcance", ""} {
		if semearVolumeNoBanco(outro) {
			t.Errorf("o seed de volume não deve rodar em %q", outro)
		}
	}
}
