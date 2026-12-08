package usuarios_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/usuarios"
	"alcance/internal/testebanco"
)

var ctx = context.Background()

func ptr[T any](v T) *T { return &v }

func TestAdministracaoDeUsuarios(t *testing.T) {
	b := testebanco.Novo(t)
	svc := usuarios.Novo(aplicacao.ArmazemUsuarios{Banco: b})
	auth := autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b}, nil, autenticacao.Config{}, nil)

	temp, err := auth.CriarAdministrador(ctx, "Secretaria", "secretaria@escola.br")
	if err != nil {
		t.Fatal(err)
	}
	login, _ := auth.Entrar(ctx, "secretaria@escola.br", temp, autenticacao.Origem{})
	admin := dominio.Ator{UsuarioID: login.Usuario.ID, Perfil: dominio.PerfilAdministrador}

	var prof dominio.Usuario
	t.Run("criar devolve senha temporária e exige troca no primeiro acesso", func(t *testing.T) {
		u, senha, err := svc.Criar(ctx, admin, usuarios.Alteracao{Nome: ptr("Danielle"), Email: ptr(" Danielle@Escola.br "), Perfil: ptr(dominio.PerfilProfessor)})
		if err != nil {
			t.Fatal(err)
		}
		if len(senha) != 16 || u.Email != "danielle@escola.br" || !u.TrocarSenha {
			t.Fatalf("usuário criado: %+v senha %q", u, senha)
		}
		l, err := auth.Entrar(ctx, "danielle@escola.br", senha, autenticacao.Origem{})
		if err != nil || !l.Usuario.TrocarSenha {
			t.Fatalf("a senha temporária deveria funcionar e exigir troca: %v", err)
		}
		prof = u
	})

	t.Run("validação e e-mail repetido", func(t *testing.T) {
		_, _, err := svc.Criar(ctx, admin, usuarios.Alteracao{Nome: ptr(""), Email: ptr("x"), Perfil: ptr(dominio.Perfil("regente"))})
		var e *dominio.Erro
		if !errors.As(err, &e) || e.Campos["nome"] == "" || e.Campos["email"] == "" || e.Campos["perfil"] == "" {
			t.Fatalf("esperava erros nos três campos: %v", err)
		}
		_, _, err = svc.Criar(ctx, admin, usuarios.Alteracao{Nome: ptr("Outra"), Email: ptr("DANIELLE@escola.br"), Perfil: ptr(dominio.PerfilProfessor)})
		if !errors.Is(err, dominio.ErrConflito) {
			t.Fatalf("esperava EMAIL_EM_USO: %v", err)
		}
	})

	t.Run("coordenação lista, mas não cria", func(t *testing.T) {
		coord := dominio.Ator{UsuarioID: prof.ID, Perfil: dominio.PerfilCoordenacao}
		if lista, err := svc.Listar(ctx, coord, false, "", dominio.Paginacao{}); err != nil || len(lista.Itens) != 2 || lista.Total != 2 {
			t.Fatalf("listar: %v %v", lista, err)
		}
		if _, _, err := svc.Criar(ctx, coord, usuarios.Alteracao{}); !errors.Is(err, dominio.ErrProibido) {
			t.Fatalf("coordenação não cria: %v", err)
		}
		if _, err := svc.Listar(ctx, dominio.Ator{Perfil: dominio.PerfilProfessor}, false, "", dominio.Paginacao{}); !errors.Is(err, dominio.ErrProibido) {
			t.Fatal("professor não lista usuários")
		}
	})

	t.Run("desativar encerra as sessões", func(t *testing.T) {
		senha, err := svc.NovaSenhaTemporaria(ctx, admin, prof.ID)
		if err != nil {
			t.Fatal(err)
		}
		l, _ := auth.Entrar(ctx, "danielle@escola.br", senha, autenticacao.Origem{})
		if _, err := svc.Alterar(ctx, admin, prof.ID, usuarios.Alteracao{Ativo: ptr(false)}); err != nil {
			t.Fatal(err)
		}
		if _, err := auth.Autenticar(ctx, l.Token); !errors.Is(err, autenticacao.ErrSessaoInvalida) {
			t.Fatal("a sessão da conta desativada deveria cair")
		}
		if _, err := svc.NovaSenhaTemporaria(ctx, admin, prof.ID); !errors.Is(err, dominio.ErrRegraViolada) {
			t.Fatal("conta inativa não recebe senha temporária")
		}
		if lista, _ := svc.Listar(ctx, admin, false, "", dominio.Paginacao{}); len(lista.Itens) != 1 {
			t.Fatal("inativos ficam fora da lista padrão")
		}
	})

	t.Run("proteções do administrador", func(t *testing.T) {
		if _, err := svc.Alterar(ctx, admin, admin.UsuarioID, usuarios.Alteracao{Ativo: ptr(false)}); !errors.Is(err, dominio.NovoErro(dominio.TipoRegraViolada, "AUTO_DESATIVACAO", "")) {
			t.Fatalf("auto desativação: %v", err)
		}
		if _, err := svc.Alterar(ctx, admin, admin.UsuarioID, usuarios.Alteracao{Perfil: ptr(dominio.PerfilProfessor)}); !errors.Is(err, dominio.NovoErro(dominio.TipoRegraViolada, "ULTIMO_ADMINISTRADOR", "")) {
			t.Fatalf("último administrador: %v", err)
		}
	})

	t.Run("dois administradores rebaixando um ao outro: sem deadlock e sem ficar sem admin", func(t *testing.T) {
		for rodada := 0; rodada < 8; rodada++ {
			outro, _, err := svc.Criar(ctx, admin, usuarios.Alteracao{Nome: ptr("Admin 2"), Email: ptr(fmt.Sprintf("adm%d@escola.br", rodada)), Perfil: ptr(dominio.PerfilAdministrador)})
			if err != nil {
				t.Fatal(err)
			}
			outroAtor := dominio.Ator{UsuarioID: outro.ID, Perfil: dominio.PerfilAdministrador}
			var wg sync.WaitGroup
			erros := make(chan error, 2)
			for _, par := range [][2]dominio.Ator{{admin, outroAtor}, {outroAtor, admin}} {
				wg.Add(1)
				go func(quem, alvo dominio.Ator) {
					defer wg.Done()
					_, err := svc.Alterar(ctx, quem, alvo.UsuarioID, usuarios.Alteracao{Perfil: ptr(dominio.PerfilProfessor)})
					erros <- err
				}(par[0], par[1])
			}
			wg.Wait()
			close(erros)
			for err := range erros {
				var e *dominio.Erro
				if err != nil && !errors.As(err, &e) {
					t.Fatalf("rodada %d: erro inesperado (deadlock vira 500): %v", rodada, err)
				}
			}
			pagina, _ := svc.Listar(ctx, admin, false, "", dominio.Paginacao{})
			lista := pagina.Itens
			admins := 0
			for _, u := range lista {
				if u.Perfil == dominio.PerfilAdministrador {
					admins++
				}
			}
			if admins == 0 {
				t.Fatalf("rodada %d: a escola ficou sem administrador", rodada)
			}
			// Restaura: o admin original volta a ser o único, para a próxima rodada.
			for _, u := range lista {
				if u.Perfil == dominio.PerfilAdministrador && u.ID != admin.UsuarioID {
					_, _ = svc.Alterar(ctx, dominio.Ator{UsuarioID: u.ID, Perfil: dominio.PerfilAdministrador}, admin.UsuarioID, usuarios.Alteracao{Perfil: ptr(dominio.PerfilAdministrador)})
					_, _ = svc.Alterar(ctx, admin, u.ID, usuarios.Alteracao{Ativo: ptr(false)})
				}
			}
		}
	})

	t.Run("auditoria sem senha nem hash", func(t *testing.T) {
		var n, comHash int
		_ = b.Pool.QueryRow(ctx, "SELECT count(*), count(*) FILTER (WHERE valor_novo::text ILIKE '%argon2%') FROM auditoria WHERE entidade = 'usuario'").Scan(&n, &comHash)
		if n < 4 || comHash != 0 {
			t.Fatalf("registros %d, com hash %d", n, comHash)
		}
	})
}

// Paginação e busca da lista de usuários (ADR-0013).
func TestUsuariosPaginadosComBusca(t *testing.T) {
	b := testebanco.Novo(t)
	svc := usuarios.Novo(aplicacao.ArmazemUsuarios{Banco: b})
	auth := autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b}, nil, autenticacao.Config{}, nil)
	temp, err := auth.CriarAdministrador(ctx, "Secretaria", "secretaria@escola.br")
	if err != nil {
		t.Fatal(err)
	}
	login, _ := auth.Entrar(ctx, "secretaria@escola.br", temp, autenticacao.Origem{})
	admin := dominio.Ator{UsuarioID: login.Usuario.ID, Perfil: dominio.PerfilAdministrador}
	for _, n := range []string{"Joana Antunes", "Júlia Brito", "Mário Cunha", "Otávio Dias"} {
		email := fmt.Sprintf("%s@escola.br", map[string]string{"Joana Antunes": "joana", "Júlia Brito": "julia", "Mário Cunha": "mario", "Otávio Dias": "otavio"}[n])
		if _, _, err := svc.Criar(ctx, admin, usuarios.Alteracao{Nome: ptr(n), Email: ptr(email), Perfil: ptr(dominio.PerfilProfessor)}); err != nil {
			t.Fatal(err)
		}
	}

	p1, err := svc.Listar(ctx, admin, false, "", dominio.Paginacao{Pagina: 1, TamanhoPagina: 2})
	if err != nil || p1.Total != 5 || len(p1.Itens) != 2 || p1.Itens[0].Nome != "Joana Antunes" {
		t.Fatalf("página 1: %+v %v", p1, err)
	}
	p3, _ := svc.Listar(ctx, admin, false, "", dominio.Paginacao{Pagina: 3, TamanhoPagina: 2})
	if p3.Total != 5 || len(p3.Itens) != 1 || p3.Itens[0].Nome != "Secretaria" {
		t.Fatalf("página 3: %+v", p3)
	}
	casos := map[string]int{
		"mario":     1, // sem acento encontra "Mário"
		"JÚLIA":     1, // sem distinguir maiúsculas
		"ju":        1,
		"escola.br": 5, // busca também no e-mail
		"  ":        5, // só espaços: sem filtro
		"zzz":       0,
		"%":         0, // curinga do LIKE não vale como texto qualquer
	}
	for busca, esperado := range casos {
		p, err := svc.Listar(ctx, admin, false, busca, dominio.Paginacao{})
		if err != nil || p.Total != esperado || len(p.Itens) != esperado {
			t.Errorf("busca %q: esperava %d, veio %d (%v)", busca, esperado, p.Total, err)
		}
	}
}
