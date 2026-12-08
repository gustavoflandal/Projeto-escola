package dominio

import (
	"errors"
	"fmt"
	"testing"
)

func TestValidarPoliticaSenha(t *testing.T) {
	casos := []struct {
		nome   string
		senha  string
		email  string
		aceita bool
	}{
		{"menos de 10 caracteres", "Abc12345!", "ana@escola.br", false},
		{"exatamente 10 caracteres, incomum", "Lousa-Verde", "ana@escola.br", true},
		{"10 caracteres contados em runas (acentos)", "çãéíõúàâêô", "ana@escola.br", true},
		{"senha comum ignora maiúsculas", "MinhaSenha123", "ana@escola.br", false},
		{"senha comum com espaços nas pontas", "  1234567890 ", "ana@escola.br", false},
		{"contém o usuário do e-mail", "danielle-2026!", "danielle@escola.br", false},
		{"usuário de e-mail curto não é verificado", "ana-quadro-verde", "ana@escola.br", true},
		{"um único caractere repetido", "zzzzzzzzzzzz", "ana@escola.br", false},
		{"frase longa", "a professora chega cedo", "danielle@escola.br", true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := ValidarPoliticaSenha(c.senha, c.email)
			if c.aceita && err != nil {
				t.Fatalf("esperava aceitar, recebeu %v", err)
			}
			if !c.aceita {
				if err == nil {
					t.Fatal("esperava recusar")
				}
				if err.Codigo != "SENHA_FRACA" || err.Campos["novaSenha"] == "" {
					t.Fatalf("erro sem código ou campo: %+v", err)
				}
			}
		})
	}
}

func TestErroIs(t *testing.T) {
	e := NovoErro(TipoNaoEncontrado, "TURMA_NAO_ENCONTRADA", "Turma não encontrada.")
	embrulhado := fmt.Errorf("buscar turma: %w", e)

	if !errors.Is(embrulhado, ErrNaoEncontrado) {
		t.Error("deveria casar com o erro genérico do mesmo tipo")
	}
	if errors.Is(embrulhado, ErrProibido) {
		t.Error("não deveria casar com outro tipo")
	}
	if !errors.Is(embrulhado, NovoErro(TipoNaoEncontrado, "TURMA_NAO_ENCONTRADA", "")) {
		t.Error("deveria casar pelo código")
	}
	if errors.Is(embrulhado, NovoErro(TipoNaoEncontrado, "OUTRO", "")) {
		t.Error("não deveria casar com código diferente")
	}
}

func TestComCampoNaoAlteraOriginal(t *testing.T) {
	base := NovoErro(TipoValidacao, "X", "x")
	c := base.ComCampo("a", "msg")
	if base.Campos != nil {
		t.Fatal("o erro original foi alterado")
	}
	if c.Campos["a"] != "msg" {
		t.Fatal("campo não acrescentado")
	}
}

func TestPerfilValido(t *testing.T) {
	for _, p := range []Perfil{PerfilProfessor, PerfilCoordenacao, PerfilAdministrador} {
		if !p.Valido() {
			t.Errorf("%s deveria ser válido", p)
		}
	}
	if Perfil("regente").Valido() {
		t.Error("regente não é perfil")
	}
}
