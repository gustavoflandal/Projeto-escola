package dominio

import (
	"time"

	"github.com/google/uuid"
)

// Perfil é o papel de escola do usuário. "Regente" não é perfil: é a relação
// com uma turma (turma.regente_id), ver docs/arquitetura/modelo-de-dados.md.
type Perfil string

const (
	PerfilProfessor     Perfil = "professor"
	PerfilCoordenacao   Perfil = "coordenacao"
	PerfilAdministrador Perfil = "administrador"
	PerfilInstrutor     Perfil = "instrutor"
)

// Valido informa se o perfil pertence à enumeração.
func (p Perfil) Valido() bool {
	switch p {
	case PerfilProfessor, PerfilCoordenacao, PerfilAdministrador, PerfilInstrutor:
		return true
	}
	return false
}

// Usuario é a conta de acesso. O hash da senha nunca sai do repositório
// junto com esta estrutura.
type Usuario struct {
	ID           uuid.UUID
	Nome         string
	Email        string
	Perfil       Perfil
	Ativo        bool
	TrocarSenha  bool
	FalhasLogin  int
	BloqueadoAte *time.Time
	UltimoAcesso *time.Time
}

// Sessao é uma sessão autenticada. O token em claro só existe no cookie.
type Sessao struct {
	UsuarioID       uuid.UUID
	CSRF            string
	CriadaEm        time.Time
	UltimaAtividade time.Time
}

// RecuperacaoSenha é um pedido de redefinição de senha (link de 30 minutos, uso único).
type RecuperacaoSenha struct {
	UsuarioID uuid.UUID
	ExpiraEm  time.Time
	UsadoEm   *time.Time
}
