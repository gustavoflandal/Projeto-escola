package repositorio

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

var errUsuarioNaoEncontrado = dominio.NovoErro(dominio.TipoNaoEncontrado, "USUARIO_NAO_ENCONTRADO", "Usuário não encontrado.")

// ErrEmailEmUso é devolvido quando o e-mail já pertence a outra conta (RN-10).
var ErrEmailEmUso = dominio.NovoErro(dominio.TipoConflito, "EMAIL_EM_USO", "Já existe uma conta com este e-mail.")

const colunasUsuario = `id, nome, email, perfil, ativo, trocar_senha, falhas_login, bloqueado_ate, ultimo_acesso, senha_hash`

func lerUsuario(row pgx.Row) (dominio.Usuario, string, error) {
	var u dominio.Usuario
	var hash string
	err := row.Scan(&u.ID, &u.Nome, &u.Email, &u.Perfil, &u.Ativo, &u.TrocarSenha,
		&u.FalhasLogin, &u.BloqueadoAte, &u.UltimoAcesso, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Usuario{}, "", errUsuarioNaoEncontrado
	}
	if err != nil {
		return dominio.Usuario{}, "", fmt.Errorf("ler usuário: %w", err)
	}
	return u, hash, nil
}

// UsuarioPorEmail busca a conta pelo e-mail, sem distinguir maiúsculas.
func (r *Repos) UsuarioPorEmail(ctx context.Context, email string) (dominio.Usuario, string, error) {
	return lerUsuario(r.ex.QueryRow(ctx,
		`SELECT `+colunasUsuario+` FROM usuario WHERE lower(email) = lower($1)`, email))
}

// UsuarioPorID busca a conta pelo identificador.
func (r *Repos) UsuarioPorID(ctx context.Context, id uuid.UUID) (dominio.Usuario, string, error) {
	return lerUsuario(r.ex.QueryRow(ctx,
		`SELECT `+colunasUsuario+` FROM usuario WHERE id = $1`, id))
}

// UsuarioPorEmailTravado busca a conta e trava a linha até o fim da transação.
// Serializa as tentativas de login da mesma conta: cada uma vê o contador de
// falhas já atualizado pela anterior (ADR-0010).
func (r *Repos) UsuarioPorEmailTravado(ctx context.Context, email string) (dominio.Usuario, string, error) {
	return lerUsuario(r.ex.QueryRow(ctx,
		`SELECT `+colunasUsuario+` FROM usuario WHERE lower(email) = lower($1) FOR UPDATE`, email))
}

// UsuarioPorIDTravado busca a conta pelo identificador, travando a linha.
func (r *Repos) UsuarioPorIDTravado(ctx context.Context, id uuid.UUID) (dominio.Usuario, string, error) {
	return lerUsuario(r.ex.QueryRow(ctx,
		`SELECT `+colunasUsuario+` FROM usuario WHERE id = $1 FOR UPDATE`, id))
}

// CriarUsuario insere uma conta e devolve o identificador gerado.
func (r *Repos) CriarUsuario(ctx context.Context, u dominio.Usuario, senhaHash string) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx,
		`INSERT INTO usuario (nome, email, senha_hash, perfil, ativo, trocar_senha)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		u.Nome, u.Email, senhaHash, u.Perfil, u.Ativo, u.TrocarSenha).Scan(&id)
	if ehUnicidade(err) {
		return uuid.Nil, ErrEmailEmUso
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("criar usuário: %w", err)
	}
	return id, nil
}

// semAcento normaliza texto no SQL (sem depender da extensão unaccent).
const semAcento = `translate(lower(%s), 'áàâãäéèêëíìîïóòôõöúùûüçñ', 'aaaaaeeeeiiiiooooouuuucn')`

// Usuarios lista as contas por nome, com busca opcional por nome ou e-mail e
// paginação (ADR-0013). Com pag.TamanhoPagina = 0, devolve todas.
func (r *Repos) Usuarios(ctx context.Context, incluirInativos bool, busca string, pag dominio.Paginacao) ([]dominio.Usuario, int, error) {
	limite, deslocamento := any(nil), 0
	if pag.TamanhoPagina > 0 {
		limite, deslocamento = pag.TamanhoPagina, pag.Deslocamento()
	}
	// Curingas do LIKE na busca valem como texto (\ é o escape padrão do PostgreSQL).
	busca = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(busca)
	filtro := fmt.Sprintf(semAcento, "nome") + ` LIKE '%' || ` + fmt.Sprintf(semAcento, "$2") + ` || '%' OR lower(email) LIKE '%' || lower($2) || '%'`
	rows, err := r.ex.Query(ctx, `SELECT `+colunasUsuario+`, count(*) OVER () FROM usuario
		WHERE (ativo OR $1) AND ($2 = '' OR `+filtro+`)
		ORDER BY ativo DESC, lower(nome), id LIMIT $3 OFFSET $4`, incluirInativos, busca, limite, deslocamento)
	if err != nil {
		return nil, 0, fmt.Errorf("listar usuários: %w", err)
	}
	defer rows.Close()
	var us []dominio.Usuario
	total := 0
	for rows.Next() {
		var u dominio.Usuario
		var hash string
		if err := rows.Scan(&u.ID, &u.Nome, &u.Email, &u.Perfil, &u.Ativo, &u.TrocarSenha,
			&u.FalhasLogin, &u.BloqueadoAte, &u.UltimoAcesso, &hash, &total); err != nil {
			return nil, 0, fmt.Errorf("ler usuário: %w", err)
		}
		us = append(us, u)
	}
	return us, total, rows.Err()
}

// AtualizarCadastroUsuario grava nome, e-mail, perfil e situação.
func (r *Repos) AtualizarCadastroUsuario(ctx context.Context, u dominio.Usuario) error {
	_, err := r.ex.Exec(ctx, `UPDATE usuario SET nome = $2, email = $3, perfil = $4, ativo = $5 WHERE id = $1`,
		u.ID, u.Nome, u.Email, u.Perfil, u.Ativo)
	if ehUnicidade(err) {
		return ErrEmailEmUso
	}
	if err != nil {
		return fmt.Errorf("atualizar usuário: %w", err)
	}
	return nil
}

// ContarAdministradoresAtivos conta as contas de administrador ativas, travando-as.
func (r *Repos) ContarAdministradoresAtivos(ctx context.Context) (int, error) {
	rows, err := r.ex.Query(ctx, `SELECT id FROM usuario WHERE perfil = 'administrador' AND ativo ORDER BY id FOR UPDATE`)
	if err != nil {
		return 0, fmt.Errorf("contar administradores: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	return len(ids), err
}

// RegistrarFalhaLogin grava o contador de falhas e, se houver, o fim do bloqueio.
func (r *Repos) RegistrarFalhaLogin(ctx context.Context, id uuid.UUID, falhas int, bloqueadoAte *time.Time) error {
	_, err := r.ex.Exec(ctx,
		`UPDATE usuario SET falhas_login = $2, bloqueado_ate = $3 WHERE id = $1`, id, falhas, bloqueadoAte)
	if err != nil {
		return fmt.Errorf("registrar falha de login: %w", err)
	}
	return nil
}

// RegistrarLoginSucesso zera as falhas e grava data e origem do acesso (RF-AUT-06).
func (r *Repos) RegistrarLoginSucesso(ctx context.Context, id uuid.UUID, agora time.Time, ip string) error {
	_, err := r.ex.Exec(ctx,
		`UPDATE usuario SET falhas_login = 0, bloqueado_ate = NULL, ultimo_acesso = $2, ultimo_ip = $3 WHERE id = $1`,
		id, agora, ipOuNulo(ip))
	if err != nil {
		return fmt.Errorf("registrar login: %w", err)
	}
	return nil
}

// AtualizarSenha troca o hash, define a obrigação de troca e desfaz qualquer bloqueio.
func (r *Repos) AtualizarSenha(ctx context.Context, id uuid.UUID, senhaHash string, trocarSenha bool) error {
	_, err := r.ex.Exec(ctx,
		`UPDATE usuario SET senha_hash = $2, trocar_senha = $3, falhas_login = 0, bloqueado_ate = NULL WHERE id = $1`,
		id, senhaHash, trocarSenha)
	if err != nil {
		return fmt.Errorf("atualizar senha: %w", err)
	}
	return nil
}
