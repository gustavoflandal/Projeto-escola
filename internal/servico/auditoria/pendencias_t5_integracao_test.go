package auditoria_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
	"alcance/internal/servico/auditoria"
)

func TestSeladoComOutroSegredoERecusadoDentroDoRepositorio(t *testing.T) {
	// re-Minor 2: a conferência do segredo e da cabeça acontece dentro de SelarPendentes, sob a
	// trava; quem chama o repositório direto (sem passar pelo Selador) também é recusado.
	a := novoAmbiente(t, auditoria.ConfigFila{})
	cadeiaCom20(t, a)
	ctx := context.Background()
	a.inserir(t, 1, nil)
	outro := auditoria.IDSegredo([]byte("outro-segredo-0123456789abcdef-xyz"))
	chamou := false
	_, _, err := a.r.SelarPendentes(ctx, dominio.CadeiaPermanente, 10, outro, time.Now(),
		func(dominio.CabecaCadeia, dominio.RegistroAuditoria) (dominio.Selo, error) {
			chamou = true
			return dominio.Selo{}, errors.New("não deveria selar")
		})
	if !errors.Is(err, dominio.ErrSegredoDiferente) || chamou {
		t.Fatalf("segredo diferente: err=%v chamou=%v", err, chamou)
	}
	if _, err := a.banco.Pool.Exec(ctx, `DELETE FROM auditoria_cadeia WHERE cadeia = 'permanente'`); err != nil {
		t.Fatal(err)
	}
	_, _, err = a.r.SelarPendentes(ctx, dominio.CadeiaPermanente, 10, auditoria.IDSegredo(segredo), time.Now(),
		func(dominio.CabecaCadeia, dominio.RegistroAuditoria) (dominio.Selo, error) {
			return dominio.Selo{}, errors.New("não deveria selar")
		})
	if !errors.Is(err, dominio.ErrCabecaAusente) {
		t.Fatalf("cabeça ausente: %v", err)
	}
}

func TestCadeiaPermanenteVaziaSemCabecaESemGeneseEQuebrada(t *testing.T) {
	// re-Minor 3.
	a := novoAmbiente(t, auditoria.ConfigFila{})
	t.Run("cadeia nova, gênese ainda sem selo, não é quebra", func(t *testing.T) {
		res := a.verificar(t, dominio.CadeiaPermanente)
		if res.Quebra != nil {
			t.Fatalf("cadeia nova não deveria estar quebrada: %+v", res.Quebra)
		}
	})
	t.Run("sem cabeça e sem gênese", func(t *testing.T) {
		a.adulterar(t, func(tx pgx.Tx) {
			exec(t, tx, `DELETE FROM auditoria WHERE cadeia = 'permanente'`)
			exec(t, tx, `DELETE FROM auditoria_cadeia WHERE cadeia = 'permanente'`)
		})
		res := a.verificar(t, dominio.CadeiaPermanente)
		if res.Situacao != auditoria.SituacaoQuebrada || res.Quebra == nil || res.Quebra.Motivo != auditoria.MotivoGeneseInvalida {
			t.Errorf("trilha esvaziada deveria ser quebrada: %+v", res)
		}
	})
}

func TestLoteReenviadoNaoDuplicaNemFalha(t *testing.T) {
	// re-Minor 4: uma confirmação ambígua leva ao reenvio do mesmo lote.
	a := novoAmbiente(t, auditoria.ConfigFila{})
	ctx := context.Background()
	var lote []dominio.RegistroAuditoria
	for i := 0; i < 7; i++ {
		p, ok, err := a.motor.PrepararComErro(dominio.RegistroAuditoria{
			Tela: "alunos", Acao: dominio.AcaoAcesso, Entidade: "turma", EntidadeID: ptr(uuid.New()),
			OcorridoEm: time.Now().Add(time.Duration(i) * time.Millisecond),
		})
		if err != nil || !ok {
			t.Fatalf("preparar: %v %v", ok, err)
		}
		lote = append(lote, p)
	}
	if err := a.r.InserirAuditoriaLote(ctx, lote); err != nil {
		t.Fatal(err)
	}
	if err := a.r.InserirAuditoriaLote(ctx, lote); err != nil {
		t.Fatalf("o reenvio do mesmo lote não pode falhar: %v", err)
	}
	// Lote misto: metade já gravada, metade nova, com um repetido dentro do próprio lote.
	novo, _, _ := a.motor.PrepararComErro(dominio.RegistroAuditoria{Tela: "alunos", Acao: dominio.AcaoAcesso, Entidade: "turma"})
	misto := append(append([]dominio.RegistroAuditoria(nil), lote[:3]...), novo, novo)
	if err := a.r.InserirAuditoriaLote(ctx, misto); err != nil {
		t.Fatalf("lote misto: %v", err)
	}
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE cadeia = 'acesso' AND acao = 'acesso'`); n != 8 {
		t.Errorf("registros de acesso = %d, esperava 8 (7 + 1 novo)", n)
	}
	a.selar(t)
	if res := a.verificar(t, dominio.CadeiaAcesso); res.Situacao != auditoria.SituacaoIntegra {
		t.Errorf("cadeia de acesso: %+v", res)
	}
}
