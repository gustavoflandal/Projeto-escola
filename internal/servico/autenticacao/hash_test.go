package autenticacao

import (
	"strings"
	"testing"
)

func TestHashSenha(t *testing.T) {
	h, err := GerarHashSenha("Giz-e-Lousa-2026")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("formato PHC inesperado: %s", h)
	}
	outro, _ := GerarHashSenha("Giz-e-Lousa-2026")
	if outro == h {
		t.Error("o sal deveria tornar cada hash único")
	}
	if ok, err := ConferirSenha("Giz-e-Lousa-2026", h); err != nil || !ok {
		t.Errorf("senha correta não conferiu: %v", err)
	}
	if ok, _ := ConferirSenha("giz-e-lousa-2026", h); ok {
		t.Error("senha diferente conferiu")
	}
}

func TestConferirSenhaHashInvalido(t *testing.T) {
	invalidos := []string{
		"",
		"texto-qualquer",
		"$bcrypt$v=19$m=1,t=1,p=1$c2Fs$aGFzaA",
		"$argon2id$v=18$m=19456,t=2,p=1$c2Fs$aGFzaA",
		"$argon2id$v=19$m=x,t=2,p=1$c2Fs$aGFzaA",
		"$argon2id$v=19$m=19456,t=2,p=1$***$aGFzaA",
		"$argon2id$v=19$m=19456,t=2,p=1$c2Fs$***",
	}
	for _, h := range invalidos {
		if _, err := ConferirSenha("x", h); err == nil {
			t.Errorf("hash %q deveria ser recusado", h)
		}
	}
}

func TestTokens(t *testing.T) {
	a, _ := tokenAleatorio()
	b, _ := tokenAleatorio()
	if len(a) != 43 || a == b {
		t.Fatalf("token deveria ter 43 caracteres (32 bytes) e ser único: %q %q", a, b)
	}
	if len(HashToken(a)) != 32 || string(HashToken(a)) == string(HashToken(b)) {
		t.Fatal("hash do token deveria ter 32 bytes e ser distinto")
	}
}
