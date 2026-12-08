package dominio

import (
	_ "embed"
	"strings"
	"unicode/utf8"
)

// TamanhoMinimoSenha é exigido pela especificação ("Segurança › Autenticação").
const TamanhoMinimoSenha = 10

// senhasComuns é uma lista local de senhas vazadas ou óbvias. A verificação é
// offline de propósito: a escola pode operar sem internet.
//
//go:embed senhas_comuns.txt
var senhasComunsTxt string

var senhasComuns = func() map[string]struct{} {
	m := map[string]struct{}{}
	for _, l := range strings.Split(senhasComunsTxt, "\n") {
		l = strings.TrimSpace(strings.ToLower(l))
		if l != "" && !strings.HasPrefix(l, "#") {
			m[l] = struct{}{}
		}
	}
	return m
}()

// ErrSenhaFraca é devolvido quando a nova senha não atende à política.
var ErrSenhaFraca = NovoErro(TipoRegraViolada, "SENHA_FRACA", "A senha não atende à política de segurança.")

// ValidarPoliticaSenha confere tamanho mínimo, lista de senhas comuns e
// semelhança com o e-mail. Devolve nil quando a senha é aceitável.
func ValidarPoliticaSenha(senha, email string) *Erro {
	if utf8.RuneCountInString(senha) < TamanhoMinimoSenha {
		return ErrSenhaFraca.ComCampo("novaSenha", "Use pelo menos 10 caracteres.")
	}
	normal := strings.ToLower(strings.TrimSpace(senha))
	if _, comum := senhasComuns[normal]; comum {
		return ErrSenhaFraca.ComCampo("novaSenha", "Esta senha é muito comum. Escolha outra.")
	}
	if usuario, _, ok := strings.Cut(strings.ToLower(email), "@"); ok && len(usuario) >= 4 && strings.Contains(normal, usuario) {
		return ErrSenhaFraca.ComCampo("novaSenha", "A senha não pode conter o seu e-mail.")
	}
	if todosIguais(normal) {
		return ErrSenhaFraca.ComCampo("novaSenha", "A senha não pode repetir um único caractere.")
	}
	return nil
}

func todosIguais(s string) bool {
	primeira, _ := utf8.DecodeRuneInString(s)
	for _, r := range s {
		if r != primeira {
			return false
		}
	}
	return true
}
