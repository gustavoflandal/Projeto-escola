// Package usuarios implementa a administração de contas (RF-ADM-01, H-103):
// listar, criar com senha temporária e troca obrigatória (RF-AUT-04), alterar,
// ativar ou desativar e gerar nova senha temporária.
package usuarios

import (
	"context"
	"net/mail"
	"strings"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/autorizacao"
)

// Dados de que o serviço precisa.
type Dados interface {
	Usuarios(ctx context.Context, incluirInativos bool, busca string, pag dominio.Paginacao) ([]dominio.Usuario, int, error)
	UsuarioPorIDTravado(ctx context.Context, id uuid.UUID) (dominio.Usuario, string, error)
	CriarUsuario(ctx context.Context, u dominio.Usuario, senhaHash string) (uuid.UUID, error)
	AtualizarCadastroUsuario(ctx context.Context, u dominio.Usuario) error
	AtualizarSenha(ctx context.Context, id uuid.UUID, senhaHash string, trocarSenha bool) error
	RemoverSessoesDoUsuario(ctx context.Context, usuarioID uuid.UUID) error
	ContarAdministradoresAtivos(ctx context.Context) (int, error)
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
}

// Armazem dá acesso aos dados, fora ou dentro de uma transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico administra as contas.
type Servico struct{ armazem Armazem }

// Novo cria o serviço.
func Novo(a Armazem) *Servico { return &Servico{armazem: a} }

// Listar devolve as contas, paginadas e com busca por nome ou e-mail (ADR-0013).
// Administração e coordenação (que só lê).
func (s *Servico) Listar(ctx context.Context, ator dominio.Ator, incluirInativos bool, busca string, pag dominio.Paginacao) (dominio.Pagina[dominio.Usuario], error) {
	if err := autorizacao.ExigirLeituraDaEscola(ator); err != nil {
		return dominio.Pagina[dominio.Usuario]{}, err
	}
	pag = pag.Normalizar()
	busca = strings.TrimSpace(busca)
	if len([]rune(busca)) > 100 {
		busca = string([]rune(busca)[:100])
	}
	us, total, err := s.armazem.Dados().Usuarios(ctx, incluirInativos, busca, pag)
	if err != nil {
		return dominio.Pagina[dominio.Usuario]{}, err
	}
	if us == nil {
		us = []dominio.Usuario{}
	}
	return dominio.Pagina[dominio.Usuario]{Itens: us, Total: total, Pagina: pag.Pagina, TamanhoPagina: pag.TamanhoPagina}, nil
}

// Dados de criação e alteração (PATCH: só os enviados).
type Alteracao struct {
	Nome   *string         `json:"nome"`
	Email  *string         `json:"email"`
	Perfil *dominio.Perfil `json:"perfil"`
	Ativo  *bool           `json:"ativo"`
}

func validar(u *dominio.Usuario, alt Alteracao, criacao bool) error {
	campos := map[string]string{}
	if alt.Nome != nil || criacao {
		u.Nome = strings.TrimSpace(deref(alt.Nome))
		if u.Nome == "" || len([]rune(u.Nome)) > 120 {
			campos["nome"] = "Informe o nome (até 120 caracteres)."
		}
	}
	if alt.Email != nil || criacao {
		u.Email = strings.ToLower(strings.TrimSpace(deref(alt.Email)))
		if a, err := mail.ParseAddress(u.Email); err != nil || a.Address != u.Email || len(u.Email) > 254 {
			campos["email"] = "E-mail inválido."
		}
	}
	if alt.Perfil != nil || criacao {
		u.Perfil = deref(alt.Perfil)
		if !u.Perfil.Valido() {
			campos["perfil"] = "Escolha professor, coordenação ou administrador."
		}
	}
	if alt.Ativo != nil {
		u.Ativo = *alt.Ativo
	}
	if len(campos) == 0 {
		return nil
	}
	e := dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", "Confira os campos destacados.")
	for k, m := range campos {
		e = e.ComCampo(k, m)
	}
	return e
}

func auditoria(ator dominio.Ator, id uuid.UUID, acao dominio.AcaoAuditoria, antes, depois any) dominio.RegistroAuditoria {
	return ator.NovoRegistro("usuario", id, acao, antes, depois)
}

// publico é o que vai para a auditoria: nunca hash nem senha.
func publico(u dominio.Usuario) map[string]any {
	return map[string]any{"nome": u.Nome, "email": u.Email, "perfil": u.Perfil, "ativo": u.Ativo}
}

// Criar cadastra a conta com senha temporária, mostrada uma única vez; a troca
// no primeiro acesso é obrigatória (RF-AUT-04). Só administrador.
func (s *Servico) Criar(ctx context.Context, ator dominio.Ator, alt Alteracao) (dominio.Usuario, string, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return dominio.Usuario{}, "", err
	}
	u := dominio.Usuario{Ativo: true, TrocarSenha: true}
	if err := validar(&u, alt, true); err != nil {
		return dominio.Usuario{}, "", err
	}
	senha, hash, err := autenticacao.SenhaTemporaria()
	if err != nil {
		return dominio.Usuario{}, "", err
	}
	err = s.armazem.EmTransacao(ctx, func(d Dados) error {
		if u.ID, err = d.CriarUsuario(ctx, u, hash); err != nil {
			return err
		}
		return d.RegistrarAuditoria(ctx, auditoria(ator, u.ID, dominio.AcaoCadastro, nil, publico(u)))
	})
	if err != nil {
		return dominio.Usuario{}, "", err
	}
	return u, senha, nil
}

var (
	errAutoDesativacao     = dominio.NovoErro(dominio.TipoRegraViolada, "AUTO_DESATIVACAO", "Você não pode desativar a sua própria conta.")
	errUltimoAdministrador = dominio.NovoErro(dominio.TipoRegraViolada, "ULTIMO_ADMINISTRADOR", "A escola precisa de pelo menos um administrador ativo.")
)

// Alterar muda nome, e-mail, perfil ou situação. Desativar ou mudar o perfil
// encerra as sessões da conta. Só administrador.
func (s *Servico) Alterar(ctx context.Context, ator dominio.Ator, id uuid.UUID, alt Alteracao) (dominio.Usuario, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return dominio.Usuario{}, err
	}
	var resultado dominio.Usuario
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		// Trava primeiro os administradores, sempre na mesma ordem, e só depois a
		// conta alvo: evita deadlock entre dois administradores rebaixando um ao outro.
		if alt.Perfil != nil || alt.Ativo != nil {
			if _, err := d.ContarAdministradoresAtivos(ctx); err != nil {
				return err
			}
		}
		antes, _, err := d.UsuarioPorIDTravado(ctx, id)
		if err != nil {
			return err
		}
		u := antes
		if err := validar(&u, alt, false); err != nil {
			return err
		}
		if id == ator.UsuarioID && !u.Ativo {
			return errAutoDesativacao
		}
		perdeAdmin := antes.Perfil == dominio.PerfilAdministrador && antes.Ativo &&
			(u.Perfil != dominio.PerfilAdministrador || !u.Ativo)
		if perdeAdmin {
			n, err := d.ContarAdministradoresAtivos(ctx)
			if err != nil {
				return err
			}
			if n <= 1 {
				return errUltimoAdministrador
			}
		}
		if err := d.AtualizarCadastroUsuario(ctx, u); err != nil {
			return err
		}
		if (antes.Ativo && !u.Ativo) || antes.Perfil != u.Perfil {
			if err := d.RemoverSessoesDoUsuario(ctx, id); err != nil {
				return err
			}
		}
		resultado = u
		return d.RegistrarAuditoria(ctx, auditoria(ator, id, dominio.AcaoAlteracao, publico(antes), publico(u)))
	})
	return resultado, err
}

// NovaSenhaTemporaria gera nova senha temporária, força a troca e encerra as
// sessões da conta. Só administrador.
func (s *Servico) NovaSenhaTemporaria(ctx context.Context, ator dominio.Ator, id uuid.UUID) (string, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return "", err
	}
	senha, hash, err := autenticacao.SenhaTemporaria()
	if err != nil {
		return "", err
	}
	err = s.armazem.EmTransacao(ctx, func(d Dados) error {
		u, _, err := d.UsuarioPorIDTravado(ctx, id)
		if err != nil {
			return err
		}
		if !u.Ativo {
			return dominio.NovoErro(dominio.TipoRegraViolada, "USUARIO_INATIVO", "Reative a conta antes de gerar uma senha.")
		}
		if err := d.AtualizarSenha(ctx, id, hash, true); err != nil {
			return err
		}
		if err := d.RemoverSessoesDoUsuario(ctx, id); err != nil {
			return err
		}
		return d.RegistrarAuditoria(ctx, auditoria(ator, id, dominio.AcaoAlteracao, nil,
			map[string]any{"senha": "temporaria_gerada", "trocarSenha": true}))
	})
	if err != nil {
		return "", err
	}
	return senha, nil
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
