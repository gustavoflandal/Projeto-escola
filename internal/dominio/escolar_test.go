package dominio

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDataJSON(t *testing.T) {
	d := NovaData(2026, time.February, 9)
	b, err := json.Marshal(struct {
		D Data  `json:"d"`
		P *Data `json:"p"`
	}{D: d})
	if err != nil || string(b) != `{"d":"2026-02-09","p":null}` {
		t.Fatalf("serialização: %s %v", b, err)
	}
	var lida Data
	if err := json.Unmarshal([]byte(`"2026-12-18"`), &lida); err != nil || lida.String() != "2026-12-18" {
		t.Fatalf("leitura: %v %v", lida, err)
	}
	for _, invalido := range []string{`"18/12/2026"`, `"2026-13-01"`, `20261218`, `""`} {
		if err := json.Unmarshal([]byte(invalido), &lida); err == nil {
			t.Errorf("%s deveria ser recusado", invalido)
		}
	}
	if _, err := LerData("2026-02-30"); err == nil {
		t.Error("30 de fevereiro não existe")
	}
}

func TestPeriodoContem(t *testing.T) {
	b := Periodo{Inicio: NovaData(2026, 2, 9), Fim: NovaData(2026, 4, 24)}
	casos := map[string]bool{"2026-02-09": true, "2026-04-24": true, "2026-03-15": true, "2026-02-08": false, "2026-04-25": false}
	for s, esperado := range casos {
		d, _ := LerData(s)
		if b.Contem(d) != esperado {
			t.Errorf("%s: esperava %v", s, esperado)
		}
	}
}

func TestTurnoEAtor(t *testing.T) {
	for _, tu := range []Turno{TurnoManha, TurnoTarde, TurnoIntegral} {
		if !tu.Valido() {
			t.Errorf("%s deveria ser válido", tu)
		}
	}
	if Turno("noite").Valido() {
		t.Error("noite não é turno")
	}
	if !(Ator{Perfil: PerfilAdministrador}).EhAdmin() || (Ator{Perfil: PerfilCoordenacao}).EhAdmin() {
		t.Error("EhAdmin")
	}
	if !(Ator{Perfil: PerfilCoordenacao}).VeEscolaToda() || (Ator{Perfil: PerfilProfessor}).VeEscolaToda() {
		t.Error("VeEscolaToda")
	}
}
