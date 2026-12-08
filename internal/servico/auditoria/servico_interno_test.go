package auditoria

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

func TestResumirNavegador(t *testing.T) {
	casos := []struct{ nome, ua, quer string }{
		{"CT-M7b Chrome no Android", "Mozilla/5.0 (Linux; Android 14; SM-S911B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36", "Chrome 131 · Android"},
		{"CT-M7b Edge no Windows", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/130.0.0.0 Safari/537.36 Edg/130.0.2849.80", "Edge 130 · Windows"},
		{"CT-M7b Firefox no Linux", "Mozilla/5.0 (X11; Linux x86_64; rv:132.0) Gecko/20100101 Firefox/132.0", "Firefox 132 · Linux"},
		{"CT-M7b Safari no iPhone", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1", "Safari 17 · iOS"},
		{"CT-M7b vazio", "", ""},
		{"CT-M7b desconhecido", "curl/8.0", "Desconhecido"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := ResumirNavegador(c.ua); got != c.quer {
				t.Errorf("= %q, esperava %q", got, c.quer)
			}
		})
	}
}

func TestCelulaSegura(t *testing.T) {
	for _, c := range []struct{ in, quer string }{
		{"=HIPERLINK(\"x\")", "'=HIPERLINK(\"x\")"}, {"+1", "'+1"}, {"-1", "'-1"}, {"@a", "'@a"},
		{"normal", "normal"}, {"", ""}, {`{"a":1}`, `{"a":1}`},
	} {
		if got := celulaSegura(c.in); got != c.quer {
			t.Errorf("celulaSegura(%q) = %q, esperava %q", c.in, got, c.quer)
		}
	}
}

// armazemNulo só existe para construir o serviço: os caminhos testados aqui falham antes do banco.
type armazemNulo struct{}

func (armazemNulo) Dados() Dados { return nil }
func (armazemNulo) EmTransacao(context.Context, func(Dados) error) error {
	return errors.New("sem banco")
}

func TestVerificacaoEmAndamentoEPerfis(t *testing.T) {
	cat := CatalogoPadrao()
	pol := NovaPolitica(cat)
	motor, err := NovoMotor([]byte(SegredoDesenvolvimento), cat, pol, gravadorNuloTeste{}, nil, ConfigFila{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = motor.Encerrar(context.Background()) })
	s, err := NovoServico(armazemNulo{}, motor, pol, cat, []byte(SegredoDesenvolvimento), nil)
	if err != nil {
		t.Fatal(err)
	}
	admin := dominio.Ator{UsuarioID: uuid.New(), Perfil: dominio.PerfilAdministrador}

	t.Run("CT-M7b verificação já em andamento responde 409 VERIFICACAO_EM_ANDAMENTO", func(t *testing.T) {
		s.verificando.Store(true)
		defer s.verificando.Store(false)
		_, err := s.VerificarIntegridade(context.Background(), admin, "")
		var e *dominio.Erro
		if !errors.As(err, &e) || e.Codigo != "VERIFICACAO_EM_ANDAMENTO" || e.Tipo != dominio.TipoConflito {
			t.Fatalf("erro = %v", err)
		}
	})
	t.Run("CT-M7b cadeia desconhecida responde FILTRO_INVALIDO antes de travar", func(t *testing.T) {
		_, err := s.VerificarIntegridade(context.Background(), admin, "outra")
		var e *dominio.Erro
		if !errors.As(err, &e) || e.Codigo != "FILTRO_INVALIDO" {
			t.Fatalf("erro = %v", err)
		}
		if s.verificando.Load() {
			t.Error("a trava não pode ficar ocupada")
		}
	})
	t.Run("CT-M7b professor e instrutor recebem 404 em toda operação de leitura", func(t *testing.T) {
		for _, p := range []dominio.Perfil{dominio.PerfilProfessor, dominio.PerfilInstrutor} {
			ator := dominio.Ator{UsuarioID: uuid.New(), Perfil: p}
			if _, err := s.Listar(context.Background(), ator, Filtro{}); !errors.Is(err, dominio.ErrNaoEncontrado) {
				t.Errorf("%s Listar: %v", p, err)
			}
			if _, err := s.Detalhar(context.Background(), ator, uuid.New()); !errors.Is(err, dominio.ErrNaoEncontrado) {
				t.Errorf("%s Detalhar: %v", p, err)
			}
			if _, err := s.VerificarIntegridade(context.Background(), ator, ""); !errors.Is(err, dominio.ErrNaoEncontrado) {
				t.Errorf("%s Verificar: %v", p, err)
			}
			if _, err := s.LerConfiguracao(context.Background(), ator); !errors.Is(err, dominio.ErrNaoEncontrado) {
				t.Errorf("%s LerConfiguracao: %v", p, err)
			}
			if err := ExigirAlteracao(ator); !errors.Is(err, dominio.ErrNaoEncontrado) {
				t.Errorf("%s ExigirAlteracao: %v", p, err)
			}
		}
		coord := dominio.Ator{UsuarioID: uuid.New(), Perfil: dominio.PerfilCoordenacao}
		if err := ExigirAlteracao(coord); !errors.Is(err, dominio.ErrProibido) {
			t.Errorf("a coordenação vê, mas não altera (403): %v", err)
		}
		if err := ExigirAlteracao(admin); err != nil {
			t.Errorf("administração altera: %v", err)
		}
	})
}

type gravadorNuloTeste struct{}

func (gravadorNuloTeste) InserirAuditoriaLote(context.Context, []dominio.RegistroAuditoria) error {
	return nil
}
func (gravadorNuloTeste) RegistrarAuditoria(context.Context, dominio.RegistroAuditoria) error {
	return nil
}
